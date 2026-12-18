import createClient, { type Client } from 'openapi-fetch';

import type { components, paths } from './schema';

export type { components, paths };
export type Liveness = components['schemas']['Liveness'];
export type Readiness = components['schemas']['Readiness'];
export type Problem = components['schemas']['Problem'];

export type BoraClient = Client<paths>;

/** Cria o cliente tipado da API do Bora (gerado do OpenAPI em services/api/openapi). */
export function createBoraClient(baseUrl: string, init?: { headers?: Record<string, string> }): BoraClient {
  return createClient<paths>({ baseUrl, headers: init?.headers });
}
