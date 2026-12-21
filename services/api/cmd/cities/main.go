// Comando cities cadastra as cidades do mundo para a carga sob demanda. A lista é do GeoNames
// (https://www.geonames.org, CC BY 4.0).
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bora/services/api/cmd/cities/wiring"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/logging"
	"bora/services/api/internal/platform/module"
	"bora/services/api/internal/platform/postgres"
)

const base = "https://download.geonames.org/export/dump/"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "cities:", err)
		os.Exit(1)
	}
}

func run() error {
	least := flag.Int("min", 5000, "população mínima: 500, 1000, 5000 ou 15000")
	flag.Parse()
	cfg, err := config.Load("")
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	name := fmt.Sprintf("cities%d", *least)
	archive, err := download(ctx, name+".zip")
	if err != nil {
		return err
	}
	admin1, err := download(ctx, "admin1CodesASCII.txt")
	if err != nil {
		return err
	}
	files, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	cities, err := files.Open(name + ".txt")
	if err != nil {
		return err
	}
	defer func() { _ = cities.Close() }()

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	deps := module.Deps{Log: logging.New(cfg.LogLevel, cfg.LogFormat, "cities"), DB: db}
	added, err := wiring.Catalog(deps, cfg).ImportCities(ctx, cities, bytes.NewReader(admin1))
	if err != nil {
		return err
	}
	fmt.Printf("%d cidades novas\n", added)
	return nil
}

func download(ctx context.Context, file string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+file, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s respondeu %d", req.URL, res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, 100<<20))
}
