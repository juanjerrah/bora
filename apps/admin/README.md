# apps/admin — painel do catálogo (P-19)

Vite + React. `make admin` abre em http://localhost:5173 e repassa `/v1` para a API local
(mude com `API_URL`). Entra quem tem o e-mail em `ADMIN_EMAILS`, com código por e-mail.

Um módulo não importa outro, como no app:

- `ingestion` — cidades, pedido de carga por IA e andamento (P-22, P-23)
- `catalog-editor` — revisão e edição de cidades, passeios, fotos e traduções
- `moderation` — denúncias e avaliações sinalizadas (P-13), numa próxima fase
