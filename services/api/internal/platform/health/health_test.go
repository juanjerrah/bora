package health_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"bora/services/api/internal/platform/health"
)

func newServer(checkers ...health.Checker) *httptest.Server {
	reg := health.NewRegistry("test")
	reg.Add(checkers...)
	mux := http.NewServeMux()
	reg.Register(mux)
	return httptest.NewServer(mux)
}

func ok(name string) health.Checker {
	return health.CheckerFunc{N: name, Fn: func(context.Context) error { return nil }}
}

func TestHealthzSempreOK(t *testing.T) {
	srv := newServer(health.CheckerFunc{N: "postgres", Fn: func(context.Context) error { return errors.New("fora") }})
	defer srv.Close()
	res, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, quero 200", res.StatusCode)
	}
}

func TestReadyzTudoOK(t *testing.T) {
	srv := newServer(ok("postgres"), ok("redis"), ok("rabbitmq"))
	defer srv.Close()
	res, err := http.Get(srv.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var rep health.Report
	if err := json.NewDecoder(res.Body).Decode(&rep); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK || rep.Status != "ok" || len(rep.Checks) != 3 {
		t.Fatalf("got %d %+v", res.StatusCode, rep)
	}
}

func TestReadyzDegradado(t *testing.T) {
	srv := newServer(ok("postgres"), health.CheckerFunc{N: "redis", Fn: func(context.Context) error { return errors.New("connection refused") }})
	defer srv.Close()
	res, err := http.Get(srv.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var rep health.Report
	_ = json.NewDecoder(res.Body).Decode(&rep)
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, quero 503", res.StatusCode)
	}
	if rep.Checks["redis"].Status != "down" || rep.Checks["postgres"].Status != "ok" {
		t.Fatalf("checks = %+v", rep.Checks)
	}
}
