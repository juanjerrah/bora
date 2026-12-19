import { fakeApi } from './fakeApi';

// O cliente da API guarda o fetch ao ser criado; por isso a troca vem antes dos imports.
globalThis.fetch = ((input: Request) => fakeApi.handle(input)) as typeof fetch;

jest.mock('expo-secure-store', () => {
  const store = new Map<string, string>();
  return {
    __store: store,
    getItemAsync: jest.fn(async (k: string) => store.get(k) ?? null),
    setItemAsync: jest.fn(async (k: string, v: string) => void store.set(k, v)),
    deleteItemAsync: jest.fn(async (k: string) => void store.delete(k)),
  };
});

jest.mock('expo-localization', () => ({ getLocales: () => [{ languageCode: 'pt', regionCode: 'BR' }] }));

/** Cada teste muda o que o aparelho responde. Começa sem permissão, podendo pedir. */
jest.mock('expo-location', () => {
  const device = { granted: false, canAskAgain: true, position: { latitude: -22.95, longitude: -43.2 }, country: 'BR' };
  const permission = async () => ({ granted: device.granted, canAskAgain: device.canAskAgain });
  return {
    __device: device,
    Accuracy: { Balanced: 3 },
    getForegroundPermissionsAsync: jest.fn(permission),
    requestForegroundPermissionsAsync: jest.fn(async () => {
      device.granted = true;
      return permission();
    }),
    getLastKnownPositionAsync: jest.fn(async () => null),
    getCurrentPositionAsync: jest.fn(async () => ({ coords: device.position })),
    reverseGeocodeAsync: jest.fn(async () => [{ isoCountryCode: device.country }]),
  };
});
