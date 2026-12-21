// Package wiring é a raiz de composição do comando cities.
package wiring

import (
	"bora/services/api/internal/modules/catalog"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/module"
)

// Catalog cria o módulo que recebe a lista de cidades.
func Catalog(deps module.Deps, cfg config.Config) *catalog.Module {
	return catalog.New(deps, cfg.Catalog)
}
