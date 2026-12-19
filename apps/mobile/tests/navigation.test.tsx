import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { screen as routerScreen } from 'expo-router/testing-library';
import { Alert } from 'react-native';

import { queryClient } from '@/shared/api/queryClient';
import { signOut } from '@/shared/session';

import { anonymousUser, fakeApi, makeSession, makeUser, newUser, problem } from './fakeApi';
import { openApp as open, store } from './openApp';

// O expo-router acrescenta estes métodos ao `screen`, mas os tipos dele não os mostram aqui.
// É uma função porque ele troca o `screen` a cada renderRouter.
type RouteState = { routes: { name: string; state?: RouteState }[] };
const router = () => routerScreen as unknown as { getPathname(): string; getRouterState(): RouteState | undefined };

const press = async (name: string) => fireEvent.press(await screen.findByRole('button', { name }));
const path = () => router().getPathname();

async function typeEmailAndCode(email: string, code: string) {
  await fireEvent.changeText(await screen.findByLabelText('E-mail'), email);
  await press('Enviar código');
  await waitFor(() => expect(path()).toBe('/entrar/codigo'));
  await fireEvent.changeText(await screen.findByLabelText('Código de verificação'), code);
  await press('Confirmar');
}

beforeEach(async () => {
  fakeApi.reset();
  queryClient.clear();
  await signOut();
  fakeApi.reset();
  store.clear();
  fakeApi.routes['POST /otp'] = () => ({ status: 202, body: { resend_after: 30, expires_in: 600 } });
});

test('primeiro acesso: e-mail, código, cadastro e Explorar', async () => {
  fakeApi.routes['POST /otp/verify'] = () => ({ status: 200, body: makeSession(newUser) });
  fakeApi.routes['PATCH /me'] = ({ body }) => ({ status: 200, body: makeUser(body as object) });
  await open();
  expect(path()).toBe('/entrar');

  await press('Continuar com e-mail');
  await press('Enviar código');
  expect(await screen.findByText(/precisa ter o formato/)).toBeTruthy();
  expect(fakeApi.count('POST /otp')).toBe(0);

  await typeEmailAndCode(' ana@email.com ', '123456');
  expect(fakeApi.calls.find((c) => c.route === 'POST /otp')?.body).toEqual({ email: 'ana@email.com', locale: 'pt-BR' });
  await waitFor(() => expect(path()).toBe('/cadastro'));

  await fireEvent.changeText(screen.getByLabelText('Seu nome'), 'Ana');
  for (const i of ['Gastronomia', 'Praias', 'História']) await fireEvent.press(screen.getByRole('checkbox', { name: i }));
  await press('Começar a explorar');
  await waitFor(() => expect(path()).toBe('/'));
  expect(fakeApi.calls.find((c) => c.route === 'PATCH /me')?.body).toEqual({ name: 'Ana', interests: ['food', 'beaches', 'history'] });
  expect(await screen.findByText('Olá, Ana')).toBeTruthy();
});

test('código incorreto mostra o erro e deixa tentar de novo', async () => {
  fakeApi.routes['POST /otp/verify'] = () => problem(422, 'otp_invalid');
  await open();
  await press('Continuar com e-mail');
  await typeEmailAndCode('ana@email.com', '000000');
  expect(await screen.findByText(/Código incorreto/)).toBeTruthy();
  fakeApi.routes['POST /otp/verify'] = () => ({ status: 200, body: makeSession(makeUser()) });
  await fireEvent.changeText(screen.getByLabelText('Código de verificação'), '123456');
  expect(screen.queryByText(/Código incorreto/)).toBeNull();
  await press('Confirmar');
  await waitFor(() => expect(path()).toBe('/'));
});

test('sem conta: explora, é convidada em Roteiros e entra levando o token anônimo', async () => {
  const anon = makeSession(anonymousUser);
  fakeApi.routes['POST /anonymous'] = () => ({ status: 201, body: anon });
  fakeApi.routes['POST /otp/verify'] = () => ({ status: 200, body: makeSession(makeUser()) });
  await open();
  await press('Explorar sem conta');
  await waitFor(() => expect(path()).toBe('/'));

  await fireEvent.press(await screen.findByText('Roteiros'));
  expect(await screen.findByText('Entre para ver seu roteiro')).toBeTruthy();
  await press('Continuar com e-mail');
  await waitFor(() => expect(path()).toBe('/entrar/email'));
  await typeEmailAndCode('ana@email.com', '123456');
  await waitFor(() => expect(path()).not.toContain('/entrar'));
  expect(fakeApi.calls.find((c) => c.route === 'POST /otp/verify')?.auth).toBe(`Bearer ${anon.access_token}`);
  // As abas não podem ficar empilhadas duas vezes: "voltar" mostraria o app por baixo dele mesmo.
  expect(router().getRouterState()?.routes[0]?.state?.routes.map((r) => r.name)).toEqual(['(tabs)']);
});

test('sem conexão, "Explorar sem conta" avisa e continua na tela', async () => {
  await open();
  await press('Explorar sem conta');
  expect(await screen.findByText(/Sem conexão/)).toBeTruthy();
  expect(path()).toBe('/entrar');
});

test('cadastro pela metade volta para o cadastro ao reabrir o app', async () => {
  await open(newUser);
  await waitFor(() => expect(path()).toBe('/cadastro'));
});

test('com conta: edita o perfil e sai', async () => {
  fakeApi.routes['PATCH /me'] = ({ body }) => ({ status: 200, body: makeUser(body as object) });
  fakeApi.routes['POST /logout'] = () => ({ status: 204 });
  await open(makeUser());
  await waitFor(() => expect(path()).toBe('/'));
  await fireEvent.press(await screen.findByText('Perfil'));
  await press('Editar nome e interesses');
  await waitFor(() => expect(path()).toBe('/editar-perfil'));
  await fireEvent.changeText(screen.getByLabelText('Seu nome'), 'Bia');
  await press('Salvar');
  await waitFor(() => expect(path()).toBe('/perfil'));
  expect(await screen.findByText('Bia')).toBeTruthy();

  const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
  await press('Sair da conta');
  await act(async () => alert.mock.calls[0]?.[2]?.[1]?.onPress?.());
  await waitFor(() => expect(path()).toBe('/entrar'));
  expect(fakeApi.count('POST /logout')).toBe(1);
});
