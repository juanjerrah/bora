import type { User } from '@bora/api-client';
import { act } from '@testing-library/react-native';
import { renderRouter } from 'expo-router/testing-library';
import * as SecureStore from 'expo-secure-store';

import { restoreSession, useSession } from '@/shared/session';

import { fakeApi, makeSession } from './fakeApi';

/** O que está guardado no aparelho. */
export const store = (SecureStore as unknown as { __store: Map<string, string> }).__store;

/** Abre o app do zero; com `user`, como quem já tinha entrado antes. */
export async function openApp(user?: User, initialUrl = '/') {
  if (user) {
    const s = makeSession(user);
    store.set('bora.session', JSON.stringify({ refreshToken: s.refresh_token, user }));
    fakeApi.routes['POST /refresh'] = () => ({ status: 200, body: makeSession(user) });
  }
  useSession.setState({ status: 'loading', user: null });
  await renderRouter('./src/app', { initialUrl });
  await act(restoreSession);
}
