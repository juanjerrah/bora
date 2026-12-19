import type { Photo } from '@bora/api-client';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Image } from 'expo-image';
import { StyleSheet } from 'react-native';

import { DeckPhotos } from '@/modules/discover/DeckPhotos';

jest.mock('expo-image', () => {
  const React = jest.requireActual<typeof import('react')>('react');
  const { View } = jest.requireActual<typeof import('react-native')>('react-native');
  const MockImage = ({ source, ...props }: { source: { uri: string } }) => React.createElement(View, { ...props, testID: source.uri });
  return { Image: Object.assign(MockImage, { prefetch: jest.fn(async () => true) }) };
});

const photos = ['a', 'b', 'c', 'd', 'e'].map(
  (id): Photo => ({
    id, url: `full-${id}`, thumb_url: `thumb-${id}`, page_url: '', width: 1280, height: 800, source: 'wikimedia',
    author: '', license: 'CC0', license_url: '', credit_required: false,
  }),
);
const prefetch = jest.mocked(Image.prefetch);
const deck = (index: number, depth = 0) => <DeckPhotos photos={photos} index={index} seed="p1" depth={depth} />;
/** As fotos montadas, de baixo para cima; as escondidas entre parênteses. */
const layers = () =>
  screen.getAllByTestId(/^full-/).map((l) => {
    const id = (l.props.testID as string).slice(5);
    return StyleSheet.flatten(l.parent?.props.style).opacity === 0 ? `(${id})` : id;
  });

beforeEach(() => prefetch.mockClear());

test('no topo, a próxima foto já está montada e a anterior fica por baixo', async () => {
  await render(deck(0));
  expect(layers()).toEqual(['a', '(b)']);
  await screen.rerender(deck(1));
  expect(layers()).toEqual(['a', 'b', '(c)']);
  await screen.rerender(deck(2));
  expect(layers()).toEqual(['b', 'c', '(d)']);
  await screen.rerender(deck(1));
  expect(layers()).toEqual(['a', 'b', '(c)']);
});

test('as outras fotos só são baixadas depois da que está à vista, e menos nos cards de baixo', async () => {
  await render(deck(0, 2));
  expect(layers()).toEqual(['a']);
  await fireEvent(screen.getByTestId('full-a'), 'load');
  expect(prefetch).not.toHaveBeenCalled();

  await screen.rerender(deck(0, 1));
  expect(layers()).toEqual(['a']);
  expect(prefetch.mock.lastCall?.[0]).toEqual(['full-b']);

  await screen.rerender(deck(0, 0));
  expect(prefetch.mock.lastCall?.[0]).toEqual(['full-b', 'full-c', 'full-d', 'full-e']);
  expect(prefetch).toHaveBeenCalledTimes(2);
});

test('a foto que falhou não deixa a anterior no lugar dela', async () => {
  await render(deck(0));
  await fireEvent(screen.getByTestId('full-b'), 'error');
  expect(layers()).toEqual(['a', '(b)']);
  await screen.rerender(deck(1));
  expect(layers()).toEqual(['(a)', 'b', '(c)']);
});
