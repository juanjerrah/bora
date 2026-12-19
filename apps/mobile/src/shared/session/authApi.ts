import { createBoraClient } from '@bora/api-client';

import { apiUrl } from '../config';
import { getAccessToken, invalidateAccessToken } from './session';

/** Cliente da API com o token de quem está usando o app. Sem sessão, chama sem token. */
export const authApi = createBoraClient(apiUrl);

authApi.use({
  async onRequest({ request }) {
    const token = await getAccessToken();
    if (token) request.headers.set('Authorization', `Bearer ${token}`);
    return request;
  },
  onResponse({ response }) {
    if (response.status === 401) invalidateAccessToken();
    return undefined;
  },
});
