# Bora

App de roteiros de viagem com swipe. Monorepo com o app (Expo / React Native), a API (Go)
e a infraestrutura local.

```
apps/
  mobile/          App Expo (dev build, TypeScript, Expo Router)
  admin/           Painel admin (próximas fases)
services/
  api/             API REST e worker em Go
    cmd/api/         processo da API · cmd/api/wiring = raiz de composição
    cmd/worker/      processo do worker (outbox, eventos, carga por IA)
    internal/modules/  identity, catalog, discover, itinerary, refine,
                       reviews, rewards, media, notifications
    internal/platform/ config, http, health, postgres, redis, rabbitmq, eventos
    openapi/         contrato REST (fonte do cliente TypeScript)
packages/
  ui/              Tokens de design e componentes base
  api-client/      Cliente TypeScript gerado do OpenAPI
  events/          Contratos dos eventos entre módulos (JSON Schema)
infra/
  docker-compose.yml  PostgreSQL+PostGIS, Redis, RabbitMQ, MailHog
```

## Primeiros passos

Precisa de: Node 22+, pnpm 10, Go 1.24+, Docker, e Android Studio ou Xcode para o dev build.

```bash
make setup      # pnpm install + go mod tidy (gera o go.sum — faça commit dele)
make up         # sobe PostgreSQL, Redis, RabbitMQ e MailHog
make migrate    # extensões + um schema por módulo
make api        # http://localhost:8080/healthz e /readyz
```

App:

```bash
cp .env.example apps/mobile/.env      # ajuste EXPO_PUBLIC_API_URL
cd apps/mobile
npx expo run:android                  # ou run:ios — gera e instala o dev build
pnpm start                            # Metro, com o dev build já instalado
```

Em desenvolvimento, a tela Explorar mostra um selo com o estado da API local
(online, dependências fora, fora do ar).

Painéis locais: RabbitMQ em http://localhost:15672 (bora/bora) · MailHog em http://localhost:8025.

`make help` lista todos os comandos.

## Arquitetura (P-31)

Monólito modular no back e no app. **Nenhum módulo importa outro.**

- **Go:** módulos falam por eventos (outbox no PostgreSQL → exchange `bora.events` no RabbitMQ)
  ou por portas ligadas só em `cmd/api/wiring`. Cada módulo tem o próprio schema; sem JOIN nem
  FK entre schemas. `internal/platform` não conhece módulos.
- **App:** `src/app` (rotas) é a raiz de composição. `src/modules/<nome>` só importa a si mesmo
  e `src/shared`; de fora, um módulo só entra pelo `index.ts`.

As regras quebram o build:

| Onde | Como | Rodar |
| --- | --- | --- |
| Go | `internal/archtest` (lê `go list` e as migrações SQL) | `go test ./...` |
| App | `eslint-plugin-boundaries` (`apps/mobile/eslint.config.js`) | `pnpm lint` |

## Migrações

[goose](https://github.com/pressly/goose), uma pasta por módulo
(`internal/modules/<m>/migrations`), com tabela de versão própria (`goose_<m>`). A primeira
migração de cada módulo cria o schema e a tabela `outbox`. Extensões (PostGIS, pg_trgm) ficam em
`internal/platform/migrations`.

## Cliente da API

O OpenAPI em `services/api/openapi/openapi.yaml` é a fonte. Depois de mudar o contrato:

```bash
make client     # regera packages/api-client/src/schema.ts
```

O CI falha se o cliente estiver desatualizado.

## CI

`.github/workflows/ci.yml`: vet, testes e golangci-lint no Go; migrações sobem, descem e sobem
num PostgreSQL+PostGIS de verdade; typecheck, lint (com a regra de dependência), cliente em dia
e bundle do app no TypeScript; validação do Docker Compose.
