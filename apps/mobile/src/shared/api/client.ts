import { createBoraClient } from '@bora/api-client';

import { apiUrl } from '../config';

/** Cliente único da API, tipado a partir do OpenAPI. */
export const api = createBoraClient(apiUrl);
