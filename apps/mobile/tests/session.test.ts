import * as SecureStore from 'expo-secure-store';

import { ApiError, call } from '@/shared/api/call';
import { authApi, openSession, restoreSession, signOut, useSession } from '@/shared/session';

import { fakeApi, makeSession, makeUser, problem } from './fakeApi';

const store = (SecureStore as unknown as { __store: Map<string, string> }).__store;
const saved = () => JSON.parse(store.get('bora.session') ?? 'null') as { refreshToken: string } | null;
const me = () => call(authApi.GET('/v1/identity/me'));

beforeEach(async () => {
  fakeApi.reset();
  await signOut();
  fakeApi.reset();
  store.clear();
});

test('usa o token guardado na memória e grava só o de refresh', async () => {
  fakeApi.routes['GET /me'] = () => ({ status: 200, body: makeUser() });
  const s = makeSession(makeUser());
  await openSession(s);
  await me();
  expect(fakeApi.calls).toEqual([expect.objectContaining({ route: 'GET /me', auth: `Bearer ${s.access_token}` })]);
  expect(saved()?.refreshToken).toBe(s.refresh_token);
  expect(store.get('bora.session')).not.toContain(s.access_token);
});

test('token vencido: chamadas simultâneas renovam uma vez só', async () => {
  const next = makeSession(makeUser({ name: 'Ana Maria' }));
  fakeApi.routes['POST /refresh'] = () => ({ status: 200, body: next });
  fakeApi.routes['GET /me'] = () => ({ status: 200, body: makeUser() });
  await openSession(makeSession(makeUser(), { expires_in: 10 }));
  await Promise.all([me(), me(), me()]);
  expect(fakeApi.count('POST /refresh')).toBe(1);
  expect(fakeApi.calls.filter((c) => c.route === 'GET /me').map((c) => c.auth)).toEqual(
    Array(3).fill(`Bearer ${next.access_token}`),
  );
  expect(saved()?.refreshToken).toBe(next.refresh_token);
  expect(useSession.getState().user?.name).toBe('Ana Maria');
});

test('sem conexão a sessão continua; recusada pela API, termina', async () => {
  await openSession(makeSession(makeUser(), { expires_in: 0 }));
  await expect(me()).rejects.toEqual(new ApiError('offline'));
  fakeApi.routes['POST /refresh'] = () => problem(503, 'internal');
  await expect(me()).rejects.toBeInstanceOf(ApiError);
  expect(useSession.getState().status).toBe('signedIn');

  fakeApi.routes['POST /refresh'] = () => problem(401, 'unauthorized');
  fakeApi.routes['GET /me'] = () => problem(401, 'unauthorized');
  await expect(me()).rejects.toMatchObject({ code: 'unauthorized' });
  expect(useSession.getState()).toEqual({ status: 'signedOut', user: null });
  expect(saved()).toBeNull();
});

test('entrar durante uma renovação: a sessão nova prevalece', async () => {
  let release: () => void = () => undefined;
  const gate = new Promise<void>((r) => (release = r));
  fakeApi.routes['POST /refresh'] = async () => {
    await gate;
    return { status: 200, body: makeSession(makeUser({ name: 'Antiga' })) };
  };
  fakeApi.routes['GET /me'] = () => ({ status: 200, body: makeUser() });
  await openSession(makeSession(makeUser({ name: 'Antiga' }), { expires_in: 0 }));
  const pending = me();
  const fresh = makeSession(makeUser({ name: 'Nova' }));
  await openSession(fresh);
  release();
  await pending;
  expect(useSession.getState().user?.name).toBe('Nova');
  expect(saved()?.refreshToken).toBe(fresh.refresh_token);
});

test('ao abrir o app: sem rede usa os dados guardados; conteúdo ilegível recomeça', async () => {
  store.set('bora.session', JSON.stringify({ refreshToken: 'r', user: makeUser({ name: 'Guardada' }) }));
  await restoreSession();
  expect(useSession.getState()).toMatchObject({ status: 'signedIn', user: { name: 'Guardada' } });
  await signOut();
  store.set('bora.session', '{quebrado');
  await restoreSession();
  expect(useSession.getState().status).toBe('signedOut');
});

test('sair limpa o aparelho mesmo sem conexão', async () => {
  await openSession(makeSession(makeUser()));
  await signOut();
  expect(saved()).toBeNull();
  expect(useSession.getState().status).toBe('signedOut');
});
