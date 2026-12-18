// Package archtest garante as regras do monólito modular (P-31) a cada `go test ./...`.
//
// Regras:
//  1. Um módulo (internal/modules/X) não importa outro módulo (internal/modules/Y).
//  2. internal/platform não importa nenhum módulo.
//  3. Só a raiz de composição (cmd/*/wiring) importa módulos.
//  4. As migrações de um módulo só citam o próprio schema (sem FK nem JOIN entre schemas).
//  5. Todo módulo tem migração que cria o próprio schema.
package archtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

const modPath = "bora/services/api"

var (
	modulesPrefix  = modPath + "/internal/modules/"
	platformPrefix = modPath + "/internal/platform"
	wiringRe       = regexp.MustCompile(`^` + regexp.QuoteMeta(modPath) + `/cmd/[^/]+/wiring$`)
)

type pkg struct {
	ImportPath   string
	Imports      []string
	TestImports  []string
	XTestImports []string
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func listPackages(t *testing.T) []pkg {
	t.Helper()
	cmd := exec.Command("go", "list", "-json", "./...")
	cmd.Dir = repoRoot(t)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go list: %v\n%s", err, stderr.String())
	}
	var pkgs []pkg
	dec := json.NewDecoder(&out)
	for {
		var p pkg
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// moduleOf devolve o nome do módulo de um import path, ou "" se não for módulo.
func moduleOf(importPath string) string {
	if !strings.HasPrefix(importPath, modulesPrefix) {
		return ""
	}
	rest := strings.TrimPrefix(importPath, modulesPrefix)
	return strings.SplitN(rest, "/", 2)[0]
}

// Violations aplica as regras 1–3 e devolve as violações encontradas.
func Violations(pkgs []pkg) []string {
	var v []string
	for _, p := range pkgs {
		imports := append(append(append([]string{}, p.Imports...), p.TestImports...), p.XTestImports...)
		self := moduleOf(p.ImportPath)
		for _, imp := range imports {
			target := moduleOf(imp)
			if target == "" {
				continue
			}
			switch {
			case self != "" && target != self:
				v = append(v, fmt.Sprintf("módulo %q importa o módulo %q (%s → %s); use evento ou porta ligada em cmd/api/wiring", self, target, p.ImportPath, imp))
			case self != "":
				// importação dentro do mesmo módulo: ok
			case strings.HasPrefix(p.ImportPath, platformPrefix):
				v = append(v, fmt.Sprintf("platform importa módulo: %s → %s", p.ImportPath, imp))
			case !wiringRe.MatchString(p.ImportPath):
				v = append(v, fmt.Sprintf("só cmd/*/wiring pode importar módulos: %s → %s", p.ImportPath, imp))
			}
		}
	}
	sort.Strings(v)
	return v
}

func TestRegrasDeDependencia(t *testing.T) {
	for _, msg := range Violations(listPackages(t)) {
		t.Error(msg)
	}
}

// A própria regra precisa pegar violações; este teste garante que ela não ficou cega.
func TestRegraPegaViolacao(t *testing.T) {
	fake := []pkg{
		{ImportPath: modulesPrefix + "itinerary", Imports: []string{modulesPrefix + "catalog"}},
		{ImportPath: modulesPrefix + "itinerary/internal/store", Imports: []string{modulesPrefix + "itinerary"}},
		{ImportPath: platformPrefix + "/health", Imports: []string{modulesPrefix + "identity"}},
		{ImportPath: modPath + "/cmd/api", Imports: []string{modulesPrefix + "identity"}},
		{ImportPath: modPath + "/cmd/api/wiring", Imports: []string{modulesPrefix + "identity"}},
	}
	got := Violations(fake)
	if len(got) != 3 {
		t.Fatalf("quero 3 violações, achei %d: %v", len(got), got)
	}
}

func moduleNames(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repoRoot(t), "internal", "modules"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}

func TestMigracoesSoCitamOProprioSchema(t *testing.T) {
	names := moduleNames(t)
	if len(names) == 0 {
		t.Fatal("nenhum módulo encontrado")
	}
	schemaRef := regexp.MustCompile(`(?i)\b(` + strings.Join(names, "|") + `)\s*\.\s*[a-z_"]`)
	for _, m := range names {
		dir := filepath.Join(repoRoot(t), "internal", "modules", m, "migrations")
		files, _ := filepath.Glob(filepath.Join(dir, "*.sql"))
		if len(files) == 0 {
			t.Errorf("módulo %q não tem migrações em %s", m, dir)
			continue
		}
		createsSchema := false
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			sql := stripComments(string(b))
			if regexp.MustCompile(`(?i)create\s+schema\s+(if\s+not\s+exists\s+)?` + m + `\b`).MatchString(sql) {
				createsSchema = true
			}
			for _, ref := range schemaRef.FindAllStringSubmatch(sql, -1) {
				if !strings.EqualFold(ref[1], m) {
					t.Errorf("%s cita o schema %q de outro módulo (sem JOIN/FK entre schemas)", rel(t, f), ref[1])
				}
			}
		}
		if !createsSchema {
			t.Errorf("módulo %q: nenhuma migração cria o schema %q", m, m)
		}
	}
}

func stripComments(sql string) string {
	var b strings.Builder
	for _, line := range strings.Split(sql, "\n") {
		if i := strings.Index(line, "--"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

func rel(t *testing.T, p string) string {
	r, err := filepath.Rel(repoRoot(t), p)
	if err != nil {
		return p
	}
	return r
}
