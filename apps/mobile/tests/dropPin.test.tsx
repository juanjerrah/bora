import type { Place } from '@bora/api-client';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { Image as ExpoImage } from 'expo-image';
import * as Maps from 'react-native-maps';

import { Icon } from '@bora/ui';

import { DropPin } from '@/modules/itinerary/DropPin';

const redraw = (Maps as unknown as { __redraw: jest.Mock }).__redraw;
jest.mock('@bora/ui', () => {
  const ui = jest.requireActual<typeof import('@bora/ui')>('@bora/ui');
  return { ...ui, Icon: jest.fn(() => null) };
});
const icon = Icon as unknown as jest.Mock;
jest.mock('expo-image', () => ({ Image: Object.assign(() => null, { getCachePathAsync: jest.fn(), prefetch: jest.fn() }) }));
const cache = ExpoImage as unknown as { getCachePathAsync: jest.Mock; prefetch: jest.Mock };
const lastIcon = () => (icon.mock.calls.at(-1)?.[0] as { name: string } | undefined)?.name;

const photo = { id: 'f1', url: 'https://f/a.jpg', thumb_url: 'https://f/t.jpg' } as Place['photos'][number];
const place = (over: Partial<Place>) => ({ id: 'p1', name: 'Cristo', lat: -22.9, lng: -43.2, categories: ['museums'], photos: [], ...over }) as Place;
const pin = (p: Place) => <DropPin place={p} color="#0F766E" label="1" selected={false} compact={false} zIndex={2} onPress={jest.fn()} />;

beforeEach(() => {
  icon.mockClear();
  redraw.mockClear();
  cache.getCachePathAsync.mockReset().mockResolvedValueOnce(null).mockResolvedValue('/cache/f1');
  cache.prefetch.mockReset().mockResolvedValue(true);
});

test('sem foto, mostra o ícone da categoria', async () => {
  await render(pin(place({})));
  expect(lastIcon()).toBe('museum');
  expect(screen.queryByTestId('foto-p1')).toBeNull();
});

test('sem foto nem categoria, mostra o pino', async () => {
  await render(pin(place({ categories: [] })));
  expect(lastIcon()).toBe('pin');
});

test('com foto, o ícone fica até ela chegar e o marcador é redesenhado', async () => {
  await render(pin(place({ photos: [photo] })));
  expect(lastIcon()).toBe('museum');
  const image = await screen.findByTestId('foto-p1');
  // A Wikimedia recusa quem não se identifica: a foto é baixada com o cabeçalho e o pin usa o arquivo.
  expect(cache.prefetch).toHaveBeenCalledWith('https://f/t.jpg', expect.objectContaining({ headers: { 'User-Agent': expect.stringMatching(/^Bora\//) } }));
  expect(image.props.source).toEqual({ uri: 'file:///cache/f1' });
  redraw.mockClear();
  icon.mockClear();
  await fireEvent(image, 'load');
  expect(redraw).toHaveBeenCalledWith('Cristo');
  expect(icon).not.toHaveBeenCalled();
});

test('se a foto não baixa, o ícone continua', async () => {
  cache.prefetch.mockResolvedValue(false);
  await render(pin(place({ photos: [photo] })));
  await waitFor(() => expect(cache.prefetch).toHaveBeenCalled());
  expect(screen.queryByTestId('foto-p1')).toBeNull();
  expect(lastIcon()).toBe('museum');
});
