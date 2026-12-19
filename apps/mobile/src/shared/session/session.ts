import type { Session, User } from '@bora/api-client';
import * as SecureStore from 'expo-secure-store';
import { create } from 'zustand';

import { api } from '../api/client';
import { ApiError, call } from '../api/call';

/**
 * Sessão da pessoa, anônima ou com conta. O refresh token fica no Keychain/Keystore;
 * o token de acesso, curto, só na memória.
 */
type SessionState = { status: 'loading' | 'signedOut' | 'signedIn'; user: User | null };

export const useSession = create<SessionState>(() => ({ status: 'loading', user: null }));

const storageKey = 'bora.session';
/** Renova um pouco antes de vencer, para o token não expirar no caminho. */
const renewBeforeMs = 30_000;

let refreshToken: string | null = null;
let access: { token: string; expiresAt: number } | null = null;
let refreshing: Promise<void> | null = null;
let writes: Promise<unknown> = Promise.resolve();

/** Grava em fila: duas escritas fora de ordem deixariam um refresh token já trocado. */
function persist(): Promise<unknown> {
  const { user } = useSession.getState();
  const value = refreshToken && user ? JSON.stringify({ refreshToken, user }) : null;
  writes = writes
    .then(() => (value ? SecureStore.setItemAsync(storageKey, value) : SecureStore.deleteItemAsync(storageKey)))
    .catch(() => undefined); // sem o armazenamento, a sessão ainda vale até fechar o app
  return writes;
}

function clear() {
  refreshToken = null;
  access = null;
  useSession.setState({ status: 'signedOut', user: null });
  return persist();
}

/** Passa a usar a sessão que a API acabou de abrir ou renovar. */
export async function openSession(s: Session): Promise<void> {
  refreshToken = s.refresh_token;
  access = { token: s.access_token, expiresAt: Date.now() + s.expires_in * 1000 };
  useSession.setState({ status: 'signedIn', user: s.user });
  await persist();
}

/** Atualiza os dados da conta depois de editar o perfil. */
export async function setUser(user: User): Promise<void> {
  if (!refreshToken) return;
  useSession.setState({ user });
  await persist();
}

/** Lê a sessão guardada ao abrir o app. Funciona sem conexão; os dados se atualizam depois. */
export async function restoreSession(): Promise<void> {
  try {
    const raw = await SecureStore.getItemAsync(storageKey);
    const saved = raw ? (JSON.parse(raw) as { refreshToken?: string; user?: User }) : null;
    if (saved?.refreshToken && saved.user) {
      refreshToken = saved.refreshToken;
      useSession.setState({ status: 'signedIn', user: saved.user });
      refresh().catch(() => undefined);
      return;
    }
  } catch {
    // Conteúdo ilegível (ex.: backup restaurado em outro aparelho): começa do zero.
  }
  useSession.setState({ status: 'signedOut', user: null });
}

/** Uma renovação por vez: o refresh token só pode ser trocado uma vez. */
function refresh(): Promise<void> {
  refreshing ??= doRefresh().finally(() => {
    refreshing = null;
  });
  return refreshing;
}

async function doRefresh() {
  const used = refreshToken;
  if (!used) return;
  try {
    const s = await call(api.POST('/v1/identity/refresh', { body: { refresh_token: used } }));
    // Se a pessoa entrou ou saiu enquanto a resposta vinha, a sessão nova prevalece.
    if (refreshToken === used) await openSession(s);
  } catch (e) {
    // Só a recusa da API encerra a sessão; falta de conexão, não.
    if (e instanceof ApiError && e.status === 401) {
      if (refreshToken === used) await clear();
      return;
    }
    throw e;
  }
}

/** Token de acesso válido, ou null sem sessão. Lança ApiError("offline") se não der para renovar. */
export async function getAccessToken(): Promise<string | null> {
  if (!refreshToken) return null;
  if (!access || access.expiresAt - renewBeforeMs < Date.now()) await refresh();
  return access?.token ?? null;
}

/** A API recusou o token de acesso: a próxima chamada renova. */
export function invalidateAccessToken() {
  access = null;
}

/** Sai da conta. Encerrar no servidor é "se der": sem conexão, a pessoa sai do mesmo jeito. */
export async function signOut(): Promise<void> {
  const token = refreshToken;
  await clear();
  if (token) await call(api.POST('/v1/identity/logout', { body: { refresh_token: token } })).catch(() => undefined);
}
