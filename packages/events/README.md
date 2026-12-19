# @bora/events

Contratos dos eventos que os módulos trocam pelo RabbitMQ (exchange `bora.events`, tipo topic).

- `schemas/envelope.schema.json` — envelope comum (o Go espelha em `services/api/internal/platform/events`).
- Cada evento novo ganha `schemas/<módulo>/<nome>.v<N>.schema.json` com o formato do `payload`.

Regras:

- Nome: `<módulo>.<fato_no_passado>.v<versão>` — ex.: `itinerary.item_added.v1`, `reviews.review_approved.v1`.
- Evento publicado não muda. Mudança que quebra vira `v2`, e os dois convivem até ninguém mais ler o `v1`.
- O módulo grava o evento no próprio `outbox` na mesma transação da mudança; o worker publica.
- Dado que só o consumidor pode ver (ex.: o código de login) vai no objeto `secret` do payload: o worker o apaga do outbox depois de publicar.
- A entrega é "pelo menos uma vez": quem consome precisa aceitar o mesmo evento repetido.
