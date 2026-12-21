# Bora

App de roteiros de viagem com swipe. Monorepo com o app (Expo / React Native), a API (Go)
e a infraestrutura local.

```
apps/
  mobile/          App Expo (dev build, TypeScript, Expo Router)
  admin/           Painel (Vite + React): carga por IA, revisão do catálogo e moderação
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

Precisa de: Node 22+, pnpm 10, Go 1.25+, Docker, e Android Studio ou Xcode para o dev build.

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

## Login e sessão

Sem senha: e-mail + código de 6 dígitos, Google ou Apple. Quem explora sem conta recebe uma conta
anônima no servidor; ao entrar, ela vira a conta (mesmo id) ou é unida à que já existia, e o evento
`identity.anonymous_merged.v1` avisa os outros módulos (P-07).

- **Código:** a API grava `identity.otp_requested.v1` no outbox → o worker publica → a fila
  `email.otp` envia. Em desenvolvimento o e-mail cai no MailHog (http://localhost:8025).
- **Tokens:** acesso (JWT, 15 min) e refresh (30 dias, trocado a cada uso; reusar um token antigo
  encerra a sessão). No app, `src/shared/session` guarda e renova; use `authApi` para chamar a API
  como a pessoa logada.
- **Rotas novas na API:** embrulhe com `authn.Require` (aceita conta anônima) ou
  `authn.RequireAccount` (responde 403 `account_required`).
- **Telas protegidas no app:** as regras ficam em `src/app/_layout.tsx` (`Stack.Protected`).

Fora de `BORA_ENV=local`, a API só sobe com `AUTH_SECRET` próprio.

Para ligar os provedores (variáveis em `.env.example`):

- **Google:** crie no Google Cloud os client IDs Web, Android (com o SHA-1 do dev build) e iOS.
  O Web vai em `GOOGLE_CLIENT_IDS` (API) e `EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID` (app). Precisa do dev
  build: no Expo Go o botão não aparece.
- **Apple:** ative "Sign in with Apple" no App ID `app.bora.mobile`. Só no iOS por enquanto.

## Catálogo

O catálogo (cidades, passeios e fotos) é carregado por IA e só aparece no app depois de revisado.

```bash
# no .env: ADMIN_EMAILS=voce@exemplo.com e, para a carga real, ANTHROPIC_API_KEY
make dev        # API e worker, já com as 103 cidades cadastradas como rascunho
make admin      # http://localhost:5173 — entre com o e-mail de ADMIN_EMAILS
```

1. Em **Cidades**, selecione e clique em **Carregar**. Para cada cidade o worker pede ao Claude a lista
   de passeios, confere cada um na Wikipedia (texto, coordenada, Wikidata), pede os textos e atributos
   em lotes de 8 e busca fotos livres no Wikimedia Commons (e no Unsplash e Pexels, se houver chave).
2. Em **Revisão**, aprove, corrija ou rejeite. Os avisos apontam o que conferir (coordenada só da IA,
   longe da cidade, sem foto, confiança baixa).
3. Abra a cidade e marque **Aprovada para o app**. Ela aparece quando também tem um passeio aprovado.

- **Sem `ANTHROPIC_API_KEY`** o worker usa a amostra do repositório: 103 cidades, 53 delas do
  Nordeste, com 4 a 12 passeios cada. Parte das coordenadas do Nordeste vem do OpenStreetMap (ODbL, exige crédito).
- **Países e estados:** todos os da ISO 3166 já estão no banco; cada um só aparece no app quando tem uma cidade publicada.
- **Custo:** o painel mostra os tokens de cada carga. Comece por uma cidade para medir.
- **Repetir a carga é seguro:** só acrescenta passeios que faltam e fotos a rascunhos sem foto.
- **Prompts e esquemas** têm versão, em `internal/modules/catalog/internal/generate/prompts`.
- **Wikimedia:** limita o ritmo dos pedidos; as fotos de uma cidade levam alguns minutos. Ponha um
  contato do projeto em `CATALOG_USER_AGENT`, como eles pedem.
- **Publicar o painel:** `pnpm --filter @bora/admin build` gera arquivos estáticos, que precisam ficar no
  mesmo domínio da API (ela não libera CORS).

## Descobrir e roteiro

- **Baralho** (`discover`): um por destino, em lotes de 20. Vêm antes os passeios com mais categorias
  entre os interesses da pessoa; no empate, os mais populares. As decisões do app vão para uma fila e
  são enviadas uma a uma, na ordem; sem internet, esperam.
- **Roteiro** (`itinerary`): um por destino. O que se adiciona entra em "Ainda sem dia"; mover para o dia
  seguinte ao último cria esse dia (até 14).
- **Entre os módulos:** adicionar e remover passam por portas ligadas em `cmd/api/wiring/ports.go`, para o
  roteiro já estar certo na resposta. A união da conta anônima chega por evento, e é o worker que a faz.
- **Sem conta** dá para usar o baralho. O roteiro e o mapa pedem login.
- **Mapa no Android:** precisa de uma chave do Maps SDK for Android em `GOOGLE_MAPS_ANDROID_API_KEY`
  (`apps/mobile/.env`), **antes** de gerar o dev build. Sem ela, a tela avisa que o mapa está
  indisponível. No iOS usa o Apple Maps, sem chave.

Gestos, animações e mapa têm parte nativa: um dev build gerado antes deles não abre o app atual.

## Refinar

A pessoa diz o mês, os dias e o tempo livre por dia; a API responde o que combina, o que pede ajuste e o
que não faz sentido, com trocas e sugestões (P-21). Sem IA na hora: são regras sobre os atributos do catálogo.

- **Regras** em `internal/modules/refine/internal/domain`, sem banco nem rede, com testes de tabela. Pesam
  nesta ordem: temporada, dia inteiro, encaixe no período.
- **Capacidade:** passeio de dia inteiro ocupa um dia; os demais, meio. Com só manhãs, tardes ou noites
  livres, cabe um por dia. O que não faz sentido não conta.
- **Com o dia inteiro livre**, o `adjust` do catálogo ("ocupa só parte do dia") vira "Combina", e o texto
  segue como motivo.
- **Sugestões:** só o que combina e cabe nos dias livres; o que a pessoa pulou no baralho vai para o fim.
- `GET /v1/refine/itineraries/{destination_id}` só analisa. Quem grava é o roteiro, em
  `PUT /v1/itinerary/itineraries/{destination_id}/trip`; até lá as trocas ficam no app e dá para desfazer.

## Avaliações e Perfil

- **Avaliar** (`reviews`): uma avaliação por pessoa e passeio, com nota, etiquetas, texto e até 6 fotos.
  Ler é livre; avaliar, votar e denunciar pedem conta. Aparece só o primeiro nome.
- **Moderação (P-13):** texto com palavrão, link ou contato fica em análise. Com 3 pessoas denunciando, a
  avaliação sai do ar. As duas filas estão em **Moderação**, no painel.
- **Fotos** (`media`): o app reduz e envia para `POST /v1/media/photos`; a API reduz de novo, apaga os dados
  embutidos (como o local) e guarda no PostgreSQL. Foto que não entra em nenhuma avaliação é apagada
  depois de um dia, no próximo envio da pessoa. Ver DT-04 em `docs/divida-tecnica.md`.
- **Nota do passeio:** `reviews.stats_updated.v1` leva a média ao catálogo, que guarda uma cópia.
- **Pontos e níveis** (`rewards`): 1 ponto por avaliação no ar, 2 com foto (P-11). Não são guardados: a API
  calcula na hora. Os níveis começam em 0, 5, 15, 30, 60 e 100 (P-26). Conquista ganha não se perde.
- **Excluir conta:** `DELETE /v1/identity/me` apaga a conta e publica `identity.account_deleted.v1`; cada
  módulo apaga o que guarda da pessoa. **Módulo novo que guarde dados por `user_id` precisa ouvir esse
  evento**, além de `identity.anonymous_merged.v1` se aceitar conta anônima.
- **Preferências** (idioma e localização) ficam no aparelho.

Escolher fotos tem parte nativa: num dev build gerado antes disso o app abre e avalia, só não envia fotos.

## Testes

```bash
make test               # Go e app, sem infraestrutura
make test-integration   # login, catálogo, baralho, roteiro, Refinar, avaliações e exclusão de conta com PostgreSQL e Redis de verdade (precisa de make up)
```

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
