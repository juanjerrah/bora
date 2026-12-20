import { fakeApi } from './fakeApi';

// O cliente da API guarda o fetch ao ser criado; por isso a troca vem antes dos imports.
globalThis.fetch = ((input: Request) => fakeApi.handle(input)) as typeof fetch;

jest.mock('expo-secure-store', () => {
  const store = new Map<string, string>();
  return {
    __store: store,
    getItem: jest.fn((k: string) => store.get(k) ?? null),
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

jest.mock('react-native-worklets', () => jest.requireActual('react-native-worklets/src/mock'));
jest.mock('react-native-reanimated', () => jest.requireActual('react-native-reanimated/mock'));

/** Mapa sem a parte nativa: os pinos viram botões com o nome do passeio. */
jest.mock('react-native-maps', () => {
  const React = jest.requireActual<typeof import('react')>('react');
  const { Pressable, View } = jest.requireActual<typeof import('react-native')>('react-native');
  const animateCamera = jest.fn();
  const MapView = ({ children, ref, showsUserLocation }: { children?: React.ReactNode; ref?: React.Ref<unknown>; showsUserLocation?: boolean }) => {
    React.useImperativeHandle(ref, () => ({ fitToCoordinates: jest.fn(), animateCamera }));
    return React.createElement(View, null, children, showsUserLocation ? React.createElement(View, { testID: 'minha-localizacao' }) : null);
  };
  const Marker = ({ children, onPress, accessibilityLabel }: { children?: React.ReactNode; onPress?: () => void; accessibilityLabel?: string }) =>
    React.createElement(Pressable, { accessibilityRole: 'button', accessibilityLabel: `Pino ${accessibilityLabel}`, onPress }, children);
  const Polyline = ({ coordinates }: { coordinates: unknown[] }) => React.createElement(View, { testID: `rota-${coordinates.length}` });
  return { __esModule: true, __animateCamera: animateCamera, default: MapView, Marker, Polyline };
});
