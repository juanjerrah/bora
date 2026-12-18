// Package health expõe /healthz (o processo está vivo) e /readyz (as dependências respondem).
package health

import (
	"context"
	"net/http"
	"sort"
	"sync"
	"time"

	"bora/services/api/internal/platform/httpx"
)

// Checker verifica uma dependência externa.
type Checker interface {
	Name() string
	Check(ctx context.Context) error
}

// CheckerFunc adapta uma função a Checker.
type CheckerFunc struct {
	N  string
	Fn func(ctx context.Context) error
}

func (c CheckerFunc) Name() string                    { return c.N }
func (c CheckerFunc) Check(ctx context.Context) error { return c.Fn(ctx) }

// CheckResult é o resultado de uma verificação.
type CheckResult struct {
	Status    string `json:"status"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

// Report é o corpo de /readyz.
type Report struct {
	Status  string                 `json:"status"`
	Version string                 `json:"version"`
	Checks  map[string]CheckResult `json:"checks"`
}

// Liveness é o corpo de /healthz.
type Liveness struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Uptime  string `json:"uptime"`
}

// Registry guarda os checkers e serve os endpoints.
type Registry struct {
	version  string
	started  time.Time
	timeout  time.Duration
	checkers []Checker
}

// NewRegistry cria um registro vazio.
func NewRegistry(version string) *Registry {
	return &Registry{version: version, started: time.Now(), timeout: 2 * time.Second}
}

// Add inclui um checker.
func (r *Registry) Add(c ...Checker) { r.checkers = append(r.checkers, c...) }

// Names lista os checkers registrados, em ordem.
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.checkers))
	for _, c := range r.checkers {
		out = append(out, c.Name())
	}
	sort.Strings(out)
	return out
}

// Run executa todos os checkers em paralelo, cada um com seu limite de tempo.
func (r *Registry) Run(ctx context.Context) Report {
	rep := Report{Status: "ok", Version: r.version, Checks: make(map[string]CheckResult, len(r.checkers))}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, c := range r.checkers {
		wg.Add(1)
		go func(c Checker) {
			defer wg.Done()
			cctx, cancel := context.WithTimeout(ctx, r.timeout)
			defer cancel()
			start := time.Now()
			err := c.Check(cctx)
			res := CheckResult{Status: "ok", LatencyMS: time.Since(start).Milliseconds()}
			if err != nil {
				res.Status = "down"
				res.Error = err.Error()
			}
			mu.Lock()
			rep.Checks[c.Name()] = res
			if err != nil {
				rep.Status = "degraded"
			}
			mu.Unlock()
		}(c)
	}
	wg.Wait()
	return rep
}

// Register liga GET /healthz e GET /readyz no mux.
func (r *Registry) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, Liveness{
			Status:  "ok",
			Version: r.version,
			Uptime:  time.Since(r.started).Round(time.Second).String(),
		})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, req *http.Request) {
		rep := r.Run(req.Context())
		status := http.StatusOK
		if rep.Status != "ok" {
			status = http.StatusServiceUnavailable
		}
		httpx.JSON(w, status, rep)
	})
}
