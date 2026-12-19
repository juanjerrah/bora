import { createBoraClient } from '@bora/api-client';

import { apiUrl } from '../config';

/**
 * Cliente da API sem token, tipado a partir do OpenAPI. Para rotas que dependem de quem
 * chama, use `authApi` em shared/session.
 */
export const api = createBoraClient(apiUrl);
