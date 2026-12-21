# Bora — atalhos do monorepo. `make help` lista os comandos.

# Variáveis da API vindas do .env da raiz (opcional). Só estas são exportadas,
# para o .env da raiz não sobrepor o apps/mobile/.env do Expo.
-include .env
export BORA_ENV DATABASE_URL REDIS_URL RABBITMQ_URL LOG_LEVEL LOG_FORMAT
export AUTH_SECRET OTP_PER_IP_HOUR GOOGLE_CLIENT_IDS APPLE_CLIENT_IDS
export SMTP_ADDR SMTP_FROM SMTP_USERNAME SMTP_PASSWORD ADMIN_EMAILS
export ANTHROPIC_API_KEY CATALOG_MODEL CATALOG_EFFORT CATALOG_USER_AGENT UNSPLASH_ACCESS_KEY PEXELS_API_KEY
export CATALOG_CITIES_PER_DAY GOOGLE_PLACES_API_KEY
# Portas publicadas no host, caso 5432/6379 já estejam ocupadas.
export POSTGRES_PORT REDIS_PORT

# A API e o worker leem o mesmo HTTP_ADDR; aqui cada um recebe a própria porta.
API_ADDR    ?= $(or $(HTTP_ADDR),:8080)
WORKER_ADDR ?= :8082
DATABASE_URL ?= postgres://bora:bora@localhost:5432/bora?sslmode=disable
REDIS_URL    ?= redis://localhost:6379/0

API_DIR     := services/api
PNPM        ?= $(shell command -v pnpm 2>/dev/null || echo corepack pnpm)
COMPOSE     := docker compose -f infra/docker-compose.yml
COMPOSE_ALL := $(COMPOSE) --profile app

GOOSE_VERSION ?= v3.30.2
GOOSE   := go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
MODULES := $(notdir $(wildcard $(API_DIR)/internal/modules/*))
VERSION ?= dev

# Alvo opcional de `make logs s=postgres` e `make psql`.
s ?=

.DEFAULT_GOAL := help

##@ Ajuda

.PHONY: help
help: ## Lista os comandos
	@awk 'BEGIN {FS = ":.*## "} \
		/^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)} \
		/^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}' $(firstword $(MAKEFILE_LIST))

##@ Preparação

.PHONY: setup env
setup: ## Instala dependências (pnpm install + go mod tidy)
	$(PNPM) install
	cd $(API_DIR) && go mod tidy

env: ## Cria .env e apps/mobile/.env a partir do exemplo (não sobrescreve)
	@for f in .env apps/mobile/.env; do \
		if [ -e $$f ]; then echo "$$f já existe"; else cp .env.example $$f && echo "$$f criado"; fi; \
	done

##@ Docker

.PHONY: up up-all down restart ps logs reset docker-build psql redis-cli
up: ## Sobe PostgreSQL, Redis, RabbitMQ e MailHog
	$(COMPOSE) up -d --wait

up-all: $(API_DIR)/go.sum ## Sobe a infra + API e worker em contêiner (com migrações)
	$(MAKE) up
	$(MAKE) migrate
	$(COMPOSE_ALL) up -d --build

down: ## Derruba os contêineres (mantém os dados)
	$(COMPOSE_ALL) down

restart: down up ## Reinicia a infra

ps: ## Mostra o estado dos contêineres
	$(COMPOSE_ALL) ps

logs: ## Acompanha os logs (ex.: make logs s=postgres)
	$(COMPOSE_ALL) logs -f --tail=100 $(s)

reset: ## APAGA os volumes (banco, filas, cache): make reset CONFIRM=1
	@[ "$(CONFIRM)" = "1" ] || { echo "Isso apaga todos os dados locais. Rode: make reset CONFIRM=1"; exit 1; }
	$(COMPOSE_ALL) down -v

docker-build: $(API_DIR)/go.sum ## Constrói as imagens da API e do worker
	$(COMPOSE_ALL) build --build-arg VERSION=$(VERSION)

psql: ## Abre o psql no banco local
	$(COMPOSE) exec postgres psql -U bora -d bora

redis-cli: ## Abre o redis-cli
	$(COMPOSE) exec redis redis-cli

$(API_DIR)/go.sum:
	cd $(API_DIR) && go mod tidy

##@ Banco (goose)

# $(call goose,<pasta>,<nome>,<comando>): cada pasta tem a própria tabela de versão.
goose = cd $(API_DIR) && $(GOOSE) -dir $(1) -table goose_$(2) postgres "$$DATABASE_URL" $(3)
# A barra final separa os comandos quando usada dentro de foreach.
define goose_module
$(call goose,internal/modules/$(1)/migrations,$(1),$(2))

endef

.PHONY: migrate migrate-down migrate-status migrate-new
migrate migrate-down migrate-status: export DATABASE_URL := $(DATABASE_URL)

migrate: ## Aplica as migrações (extensões + módulos)
	$(call goose,internal/platform/migrations,platform,up)
	$(foreach m,$(MODULES),$(call goose_module,$(m),up))

migrate-down: ## Desfaz TODAS as migrações (apaga os schemas): CONFIRM=1
	@[ "$(CONFIRM)" = "1" ] || { echo "Isso apaga os schemas e seus dados. Rode: make migrate-down CONFIRM=1"; exit 1; }
	$(foreach m,$(MODULES),$(call goose_module,$(m),down-to 0))
	$(call goose,internal/platform/migrations,platform,down-to 0)

migrate-status: ## Mostra o estado das migrações
	$(call goose,internal/platform/migrations,platform,status)
	$(foreach m,$(MODULES),$(call goose_module,$(m),status))

migrate-new: ## Cria migração: make migrate-new m=catalog n=add_city
	@[ -n "$(m)" ] && [ -n "$(n)" ] || { echo "Uso: make migrate-new m=<modulo> n=<nome>"; exit 1; }
	@[ -d "$(API_DIR)/internal/modules/$(m)" ] || { echo "Módulo desconhecido: $(m) (opções: $(MODULES))"; exit 1; }
	cd $(API_DIR) && $(GOOSE) -s -dir internal/modules/$(m)/migrations create $(n) sql

.PHONY: cities
min ?= 5000
cities: ## Cadastra as cidades do mundo para a carga sob demanda (ex.: make cities min=1000)
	cd $(API_DIR) && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/cities -min $(min)

##@ Rodar

.PHONY: api worker dev admin mobile android ios
api: ## Roda a API (http://localhost:8080)
	cd $(API_DIR) && HTTP_ADDR=$(API_ADDR) go run ./cmd/api

worker: ## Roda o worker (health em :8082)
	cd $(API_DIR) && HTTP_ADDR=$(WORKER_ADDR) go run ./cmd/worker

dev: up migrate ## Infra + migrações + API e worker juntos (Ctrl+C encerra)
	$(MAKE) -j2 api worker

admin: ## Painel do catálogo em http://localhost:5173 (precisa da API no ar)
	$(PNPM) admin

mobile: ## Inicia o Metro (dev build já instalado)
	$(PNPM) mobile

android: ## Gera e instala o dev build no Android
	$(PNPM) --filter @bora/mobile android

ios: ## Gera e instala o dev build no iOS (só macOS)
	$(PNPM) --filter @bora/mobile ios

##@ Build e qualidade

.PHONY: build test test-integration test-race cover vet fmt lint lint-go lint-js typecheck check doctor client client-check clean
build: ## Compila API e worker em services/api/bin
	cd $(API_DIR) && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/ ./cmd/api ./cmd/worker

test: ## Testes Go (inclui as regras de arquitetura) e do app
	cd $(API_DIR) && go test ./...
	$(PNPM) test

test-integration: ## Testes com PostgreSQL e Redis de verdade (precisa de make up)
	cd $(API_DIR) && BORA_TEST_DATABASE_URL="$(DATABASE_URL)" BORA_TEST_REDIS_URL="$(REDIS_URL)" go test -count=1 ./internal/modules/identity/ ./internal/modules/catalog/ ./cmd/api/wiring/

test-race: ## Testes Go com detector de corrida
	cd $(API_DIR) && go test -race -count=1 ./...

cover: ## Testes Go com relatório de cobertura em coverage/
	mkdir -p coverage
	cd $(API_DIR) && go test -coverprofile=$(CURDIR)/coverage/go.out ./...
	cd $(API_DIR) && go tool cover -html=$(CURDIR)/coverage/go.out -o $(CURDIR)/coverage/go.html

vet: ## go vet
	cd $(API_DIR) && go vet ./...

fmt: ## Formata o código Go
	cd $(API_DIR) && golangci-lint fmt

lint: lint-go lint-js ## Lint de Go e TypeScript

lint-go: ## golangci-lint
	cd $(API_DIR) && golangci-lint run

lint-js: ## ESLint (inclui a regra de dependência do app)
	$(PNPM) lint

typecheck: ## tsc em todos os pacotes
	$(PNPM) typecheck

client: ## Regera o cliente TypeScript a partir do OpenAPI
	$(PNPM) api-client:generate

client-check: ## Falha se o cliente estiver desatualizado
	$(PNPM) api-client:check

check: vet test lint typecheck client-check ## Tudo o que o CI valida (sem banco)

doctor: ## expo-doctor no app
	$(PNPM) --filter @bora/mobile doctor

clean: ## Remove binários e cobertura
	rm -rf $(API_DIR)/bin coverage
