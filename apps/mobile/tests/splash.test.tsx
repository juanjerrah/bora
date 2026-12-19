import { screen, waitFor } from '@testing-library/react-native';

import { signOut, useSession } from '@/shared/session';

import { fakeApi, makeUser } from './fakeApi';
import { openApp, store } from './openApp';

const tagline = 'Roteiros de viagem, um passeio por vez.';

beforeEach(async () => {
  fakeApi.reset();
  await signOut();
  store.clear();
});

test('o splash cobre o app ao abrir e sai quando a animação termina', async () => {
  await openApp(makeUser());
  expect(useSession.getState().status).toBe('signedIn');
  expect(screen.getByText(tagline)).toBeTruthy();
  await waitFor(() => expect(screen.queryByText(tagline)).toBeNull(), { timeout: 5000 });
  expect(await screen.findByText('Para onde vamos?')).toBeTruthy();
});
