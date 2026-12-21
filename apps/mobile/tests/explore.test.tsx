import type { Destination, Photo, PlaceDetail } from '@bora/api-client';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { screen as routerScreen } from 'expo-router/testing-library';
import * as Localization from 'expo-localization';
import * as Location from 'expo-location';
import { Linking } from 'react-native';

import { splitMatch } from '@/modules/explore/match';
import { useRecentSearches } from '@/modules/explore/recentSearches';
import { queryClient } from '@/shared/api/queryClient';
import { formatDistance, formatDuration } from '@/shared/format';

import { fakeApi, makeUser, problem } from './fakeApi';
import { openApp, store } from './openApp';

const device = (Location as unknown as { __device: { granted: boolean; canAskAgain: boolean } }).__device;
const settings = (Localization as unknown as { __settings: { regionCode: string; timeZone: string } }).__settings;
const path = () => (routerScreen as unknown as { getPathname(): string }).getPathname();
const button = (name: string | RegExp) => screen.findByRole('button', { name });

function city(id: string, name: string, over: Partial<Destination> = {}): Destination {
  return {
    id, name, kind: 'city', country_code: 'BR', country_name: 'Brasil', region_name: 'Rio de Janeiro', region_code: 'RJ',
    code: 'RIO', tagline: 'Praia e cidade', places_count: 1, cover_photo: null, ...over,
  };
}
const photo = (id: string, author: string): Photo => ({
  id, author, url: `https://f/${id}`, thumb_url: `https://f/t/${id}`, page_url: `https://f/p/${id}`, width: 10, height: 10,
  source: 'wikimedia', license: 'CC BY-SA 4.0', license_url: 'https://cc', credit_required: true,
});
const place: PlaceDetail = {
  id: 'p1', destination_id: 'rio', destination_name: 'Rio de Janeiro', name: 'Cristo Redentor', kind: 'Monumento',
  neighborhood: 'Corcovado', categories: ['viewpoints'], description: 'A estátua.', about: 'Foi inaugurada em 1931.',
  tips: ['Vá cedo', 'Veja a previsão'], duration_min: 120, duration_max: 180, best_time: 'early_morning', full_day: false,
  lat: -22.95, lng: -43.21, photos: [photo('1', 'Ana'), photo('2', 'Bia')], rating_avg: null, rating_count: 0, season_months: [1],
};
const rio = city('rio', 'Rio de Janeiro');
const paris = city('paris', 'Paris', { country_name: 'França', country_code: 'FR', region_name: '', region_code: '', code: 'PAR' });
const ok = (body: unknown) => () => ({ status: 200, body });

const open = (url?: string) => openApp(makeUser(), url);

beforeEach(() => {
  fakeApi.reset();
  queryClient.clear();
  store.clear();
  useRecentSearches.setState({ items: [], loaded: false });
  Object.assign(device, { granted: false, canAskAgain: true });
  Object.assign(settings, { regionCode: 'BR', timeZone: 'America/Sao_Paulo' });
  fakeApi.routes['GET /v1/catalog/home'] = ok({
    country: { code: 'BR', name: 'Brasil', locative: 'no Brasil' }, popular: [rio], world: [paris, rio],
  });
  fakeApi.routes['GET /v1/catalog/countries'] = ok({ countries: [{ id: 'br', code: 'BR', name: 'Brasil', cities: ['Rio de Janeiro'] }] });
  fakeApi.routes['GET /v1/catalog/nearby'] = ok({ places: [{ ...place, distance_m: 648, travel_mode: 'walk', travel_minutes: 8 }] });
  fakeApi.routes['GET /v1/catalog/places/p1'] = ok(place);
});

test('Início sem localização: listas do país do aparelho e o convite; permitir mostra "Perto de você"', async () => {
  await open();
  expect(await screen.findByText('Populares no Brasil')).toBeTruthy();
  expect(screen.getByText('Mais visitadas do mundo')).toBeTruthy();
  expect(screen.getAllByText('Brasil')).toHaveLength(2); // selo do topo e linha do Rio
  expect(screen.queryByText('Você está no Brasil')).toBeNull();
  const home = fakeApi.calls.find((c) => c.route === 'GET /v1/catalog/home')!;
  expect([home.query.get('country'), home.query.get('lang')]).toEqual(['BR', 'pt-BR']);
  expect(fakeApi.count('GET /v1/catalog/nearby')).toBe(0);

  await fireEvent.press(await button('Permitir localização'));
  expect(await screen.findByText('650 m · 8 min a pé')).toBeTruthy();
  expect(screen.getByText('Você está no Brasil')).toBeTruthy();
  expect(screen.queryByText('Descubra o que está perto')).toBeNull();
});

test.each([
  ['US', 'America/Sao_Paulo', 'BR'],
  ['US', 'America/New_York', 'US'],
  ['BR', 'Europe/Paris', 'BR'],
])('sem localização, região %s e fuso %s pedem as listas de %s', async (regionCode, timeZone, country) => {
  Object.assign(settings, { regionCode, timeZone });
  await open();
  await screen.findByText('Mais visitadas do mundo');
  expect(fakeApi.calls.find((c) => c.route === 'GET /v1/catalog/home')!.query.get('country')).toBe(country);
});

test('card de "Populares" mostra a foto de capa da cidade', async () => {
  fakeApi.routes['GET /v1/catalog/home'] = ok({
    country: { code: 'BR', name: 'Brasil', locative: 'no Brasil' }, popular: [{ ...rio, cover_photo: photo('9', 'Ana') }], world: [],
  });
  await open();
  await screen.findByText('Populares no Brasil');
  const covers = screen.container.queryAll((node) => JSON.stringify(node.props.source ?? '').includes('https://f/t/9'));
  expect(covers.length).toBeGreaterThan(0);
});

test('"Agora não" fecha o convite; bloqueada, o botão abre os ajustes', async () => {
  device.canAskAgain = false;
  const settings = jest.spyOn(Linking, 'openSettings').mockResolvedValue(undefined);
  await open();
  await fireEvent.press(await button('Abrir ajustes'));
  await waitFor(() => expect(settings).toHaveBeenCalled());
  await fireEvent.press(await button('Agora não'));
  expect(screen.queryByText('Descubra o que está perto')).toBeNull();
});

test('sem conexão, o Início avisa e carrega ao tentar de novo', async () => {
  const home = fakeApi.routes['GET /v1/catalog/home']!;
  delete fakeApi.routes['GET /v1/catalog/home'];
  await open();
  expect(await screen.findByText(/Sem conexão/)).toBeTruthy();
  fakeApi.routes['GET /v1/catalog/home'] = home;
  await fireEvent.press(await button('Tentar de novo'));
  expect(await screen.findByText('Populares no Brasil')).toBeTruthy();
});

test('busca: resultado, cidade, passeio e a busca recente guardada', async () => {
  fakeApi.routes['GET /v1/catalog/search'] = ({ query }) => ({ status: 200, body: { destinations: query.get('q') === 'rio' ? [rio] : [] } });
  fakeApi.routes['GET /v1/catalog/destinations/rio'] = ok({ ...rio, climate: [] });
  fakeApi.routes['GET /v1/catalog/destinations/rio/places'] = ok({ total: 1, places: [place] });
  await open();
  await fireEvent.press(await screen.findByRole('search'));
  expect(path()).toBe('/busca');
  expect(await screen.findByText('Explore por país')).toBeTruthy();

  const field = screen.getByLabelText('Busque uma cidade ou país', { exact: true });
  await fireEvent.changeText(field, 'xyz');
  expect(await screen.findByText('Não achamos “xyz”')).toBeTruthy();
  await fireEvent.changeText(field, 'rio');
  await fireEvent.press(await button(/Rio de Janeiro, Cidade · Brasil/));
  expect(path()).toBe('/destino/rio');
  await waitFor(() => expect(JSON.parse(store.get('bora.recentSearches')!)).toEqual([{ id: 'rio', kind: 'city', name: 'Rio de Janeiro' }]));

  await fireEvent.press(await button(/Cristo Redentor/));
  expect(path()).toBe('/passeio/p1');
  expect(await screen.findByText('Foi inaugurada em 1931.')).toBeTruthy();
});

test('detalhes: dados, crédito da foto, e nada de nota sem avaliação', async () => {
  await open('/passeio/p1');
  expect(await screen.findByText('Corcovado, Rio de Janeiro')).toBeTruthy();
  for (const text of ['Mirantes', '2–3 h', 'Começo da manhã', 'Vá cedo', 'Foto: Ana · CC BY-SA 4.0', '1/2']) {
    expect(screen.getByText(text)).toBeTruthy();
  }
  expect(screen.queryByText(/avaliaç/)).toBeNull();
});

test('passeio que saiu do ar explica em vez de oferecer nova tentativa', async () => {
  fakeApi.routes['GET /v1/catalog/places/p1'] = () => problem(404, 'not_found');
  await open('/passeio/p1');
  expect(await screen.findByText('Este passeio não está mais disponível.')).toBeTruthy();
  expect(fakeApi.count('GET /v1/catalog/places/p1')).toBe(1);
});

test('"Ver todas" pede a lista certa', async () => {
  fakeApi.routes['GET /v1/catalog/destinations'] = ok({ destinations: [paris] });
  await open();
  await fireEvent.press(await button('Ver todas: Mais visitadas do mundo'));
  expect(path()).toBe('/destinos');
  expect(await button('1, Paris, França')).toBeTruthy();
  expect(fakeApi.calls.at(-1)?.query.get('world')).toBe('true');
  await act(async () => undefined);
});

test('formatos e trecho encontrado', () => {
  expect([648, 996, 2400, 3].map((m) => formatDistance(m, 'pt-BR'))).toEqual(['650 m', '1 km', '2,4 km', '10 m']);
  expect([[45, 45], [30, 45], [60, 120], [45, 90], [90, 120]].map(([a, b]) => formatDuration(a!, b!))).toEqual([
    '45 min', '30–45 min', '1–2 h', '45 min–1 h 30', '1 h 30–2 h',
  ]);
  expect(splitMatch('São Paulo', 'sao')).toEqual(['', 'São', ' Paulo']);
  expect(splitMatch('Rio de Janeiro', 'jan')).toEqual(['Rio de ', 'Jan', 'eiro']);
  expect(splitMatch('Londres', 'london')).toEqual(['Londres', '', '']);
});
