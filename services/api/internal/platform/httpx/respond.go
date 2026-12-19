package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
)

// maxBody limita o corpo JSON das requisições.
const maxBody = 64 << 10

// JSON escreve v como JSON com o status informado.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Problem é o corpo de erro padrão da API (RFC 9457, simplificado).
type Problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
	// Code é estável e serve para o app decidir a mensagem; title e detail são para gente.
	Code string `json:"code,omitempty"`
}

// Error responde com um Problem.
func Error(w http.ResponseWriter, status int, title, detail string) {
	writeProblem(w, Problem{Type: "about:blank", Title: title, Status: status, Detail: detail})
}

// ErrorCode responde com um Problem que traz um código estável.
func ErrorCode(w http.ResponseWriter, status int, code, title string) {
	writeProblem(w, Problem{Type: "about:blank", Title: title, Status: status, Code: code})
}

func writeProblem(w http.ResponseWriter, p Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// Decode lê o corpo JSON em v. Se falhar, já responde 400 e devolve false.
func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	err := dec.Decode(v)
	if err == nil {
		if _, extra := dec.Token(); !errors.Is(extra, io.EOF) {
			err = errors.New("conteúdo depois do JSON")
		}
	}
	if err != nil {
		ErrorCode(w, http.StatusBadRequest, "invalid_request", "Corpo JSON inválido")
		return false
	}
	return true
}

// ClientIP devolve o IP da conexão. X-Forwarded-For é ignorado de propósito: sem um
// proxy confiável na frente (P-27) qualquer um poderia forjá-lo e driblar os limites.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// NotFound responde 404 com o código padrão.
func NotFound(w http.ResponseWriter) {
	ErrorCode(w, http.StatusNotFound, "not_found", "Não encontrado")
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// IsUUID diz se s é um UUID em minúsculas, o formato dos ids da API.
func IsUUID(s string) bool { return uuidRe.MatchString(s) }

// PathUUID lê um id do caminho. Se não for um UUID, já responde 404 e devolve false.
func PathUUID(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	id := r.PathValue(name)
	if !IsUUID(id) {
		NotFound(w)
		return "", false
	}
	return id, true
}
