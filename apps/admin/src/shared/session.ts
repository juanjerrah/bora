import { createBoraClient, type Problem, type Session, type User } from '@bora/api-client';
import { useSyncExternalStore } from 'react';

/** Erro da API com o `code` estável do Problem, ou "offline" quando não houve resposta. */
export class ApiError extends Error {
  constructor(
    readonly code: string,
    readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

type Result<T> = { data?: T; error?: Problem; response: Response };

/** Espera a resposta e devolve os dados, ou lança ApiError com a mensagem da API. */
export async function call<T>(request: Promise<Result<T>>): Promise<T> {
  const result = await request.catch(() => {
    throw new ApiError('offline', 0, 'Sem resposta da API. Ela está no ar?');
  });
  if (!result.response.ok) {
    throw new ApiError(
      result.error?.code ?? 'internal',
      result.response.status,
      result.error?.title ?? 'A API não respondeu como esperado',
    );
  }
  return result.data as T;
}

const base = window.location.origin;
/** Sem token: só para entrar e renovar. */
export const publicApi = createBoraClient(base);
/** Com o token de quem entrou. */
export const api = createBoraClient(base);

// O refresh token fica no sessionStorage: cada aba tem a sua sessão, que acaba ao fechá-la.
// Dividido entre abas, uma delas reusaria um token já trocado e a API encerraria a sessão.
const key = 'bora.admin.refresh';
const renewBeforeMs = 30_000;

type State = { status: 'loading' | 'signedOut' | 'signedIn'; user: User | null };
let state: State = { status: sessionStorage.getItem(key) ? 'loading' : 'signedOut', user: null };
let access: { token: string; expiresAt: number } | null = null;
let refreshing: Promise<void> | null = null;
const listeners = new Set<() => void>();

function set(next: State) {
  state = next;
  listeners.forEach((l) => l());
}

export function useSession(): State {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => state,
  );
}

export function openSession(s: Session) {
  sessionStorage.setItem(key, s.refresh_token);
  access = { token: s.access_token, expiresAt: Date.now() + s.expires_in * 1000 };
  set({ status: 'signedIn', user: s.user });
}

function clear() {
  sessionStorage.removeItem(key);
  access = null;
  set({ status: 'signedOut', user: null });
}

/** Uma renovação por vez: o refresh token só pode ser trocado uma vez. */
export function refresh(): Promise<void> {
  refreshing ??= (async () => {
    const token = sessionStorage.getItem(key);
    if (!token) return clear();
    try {
      openSession(await call(publicApi.POST('/v1/identity/refresh', { body: { refresh_token: token } })));
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return clear();
      throw e;
    }
  })().finally(() => {
    refreshing = null;
  });
  return refreshing;
}

export async function signOut() {
  const token = sessionStorage.getItem(key);
  clear();
  if (token) await publicApi.POST('/v1/identity/logout', { body: { refresh_token: token } }).catch(() => undefined);
}

api.use({
  async onRequest({ request }) {
    if (!access || access.expiresAt - renewBeforeMs < Date.now()) await refresh();
    if (access) request.headers.set('Authorization', `Bearer ${access.token}`);
    return request;
  },
  onResponse({ response }) {
    if (response.status === 401) access = null;
    return undefined;
  },
});
