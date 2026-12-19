// Package module define o contrato que todo módulo do back cumpre.
//
// Regras do monólito modular (P-31), checadas em internal/archtest:
//   - um módulo nunca importa outro módulo;
//   - internal/platform nunca importa módulos;
//   - só a raiz de composição (cmd/*/wiring) importa módulos;
//   - cada módulo tem o próprio schema no PostgreSQL, sem JOIN nem FK para outro schema.
package module

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"bora/services/api/internal/platform/messaging"
)

// Deps são as dependências de infraestrutura que a raiz de composição entrega a cada módulo.
type Deps struct {
	Log   *slog.Logger
	DB    *pgxpool.Pool
	Cache *redis.Client
}

// Module é o que a raiz de composição sabe sobre um módulo.
type Module interface {
	// Name é também o nome do schema do módulo no PostgreSQL.
	Name() string
	// RegisterRoutes liga as rotas REST do módulo (prefixo /v1/<nome>).
	RegisterRoutes(mux *http.ServeMux)
}

// Subscriber é o módulo que consome eventos de outros. O worker liga as filas.
type Subscriber interface {
	Subscriptions() []messaging.Subscription
}

// WithModule devolve uma cópia de Deps com o logger marcado com o nome do módulo.
func (d Deps) WithModule(name string) Deps {
	if d.Log != nil {
		d.Log = d.Log.With("module", name)
	}
	return d
}
