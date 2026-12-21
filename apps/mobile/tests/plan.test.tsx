import type { Deck, DayPeriod, Destination, Itinerary, ItineraryItem, Place } from '@bora/api-client';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import * as Location from 'expo-location';
import { screen as routerScreen } from 'expo-router/testing-library';
import { Alert, Linking } from 'react-native';
import * as Maps from 'react-native-maps';

import { applySwipe, applyUndo, keepOrder, type LocalDeck } from '@/modules/discover/deck';
import { reorder } from '@/modules/itinerary/plan';
import { queryClient } from '@/shared/api/queryClient';

import { anonymousUser, fakeApi, makeSession, makeUser, problem } from './fakeApi';
import { openApp, store } from './openApp';

const device = (Location as unknown as { __device: { granted: boolean; canAskAgain: boolean } }).__device;
const animateCamera = (Maps as unknown as { __animateCamera: jest.Mock }).__animateCamera;
const path = () => (routerScreen as unknown as { getPathname(): string }).getPathname();
const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const enabled = (name: string) =>
  waitFor(() => expect(screen.getByRole('button', { name }).props.accessibilityState.disabled).toBe(false));

/** O baralho ignora toques enquanto o card sai; espera o próximo chegar ao topo. */
async function decide(name: string, counter: string) {
  await press(name);
  expect(await screen.findByText(counter)).toBeTruthy();
}

const rio: Destination = {
  id: 'rio', name: 'Rio de Janeiro', kind: 'city', country_code: 'BR', country_name: 'Brasil', region_name: 'Rio de Janeiro',
  region_code: 'RJ', code: 'RIO', tagline: '', places_count: 3, cover_photo: null,
};
const makePlace = (id: string, name: string): Place => ({
  id, name, destination_id: 'rio', kind: 'Mirante', neighborhood: 'Urca', categories: ['viewpoints'], description: `Sobre ${name}.`,
  duration_min: 60, duration_max: 120, best_time: 'sunset', full_day: false, lat: -22.9, lng: -43.2, photos: [], rating_avg: null, rating_count: 0,
});
const cristo = makePlace('p1', 'Cristo');
const ipanema = makePlace('p2', 'Ipanema');
const museu = makePlace('p3', 'Museu');
const all = [cristo, ipanema, museu];

/** Uma API pequena que guarda as decisões, como a de verdade. */
let decisions: Record<string, 'add' | 'skip'>;
function deckNow(): Deck {
  const count = (d: string) => Object.values(decisions).filter((v) => v === d).length;
  return {
    total: all.length, seen: Object.keys(decisions).length, added: count('add'), skipped: count('skip'),
    places: all.filter((p) => !decisions[p.id]),
  };
}
const item = (place: Place, day: number | null, period: DayPeriod | null): ItineraryItem => ({ place, day, period });
const itinerary = (days: number, ...items: ItineraryItem[]): Itinerary => ({
  id: 'i1', destination: rio, days, month: null, free_time: null, items,
});

beforeEach(() => {
  fakeApi.reset();
  queryClient.clear();
  store.clear();
  decisions = {};
  Object.assign(device, { granted: false, canAskAgain: true });
  fakeApi.routes['GET /v1/catalog/destinations/rio'] = () => ({ status: 200, body: { ...rio, climate: [] } });
  fakeApi.routes['GET /v1/discover/decks/rio'] = () => ({ status: 200, body: deckNow() });
  fakeApi.routes['GET /v1/itinerary/itineraries'] = () => ({ status: 200, body: { itineraries: [] } });
  fakeApi.routes['GET /v1/itinerary/itineraries/rio'] = () => problem(404, 'not_found');
  for (const p of all) {
    const route = `/v1/discover/swipes/${p.id}`;
    fakeApi.routes[`GET ${route}`] = () => ({ status: 200, body: { decision: decisions[p.id] ?? null } });
    fakeApi.routes[`PUT ${route}`] = ({ body }) => {
      decisions[p.id] = (body as { decision: 'add' | 'skip' }).decision;
      return { status: 204 };
    };
    fakeApi.routes[`DELETE ${route}`] = () => {
      delete decisions[p.id];
      return { status: 204 };
    };
    fakeApi.routes[`GET /v1/catalog/places/${p.id}`] = () => ({
      status: 200, body: { ...p, destination_name: 'Rio de Janeiro', about: 'Sobre.', tips: [], season_months: [1] },
    });
  }
});

test('baralho: adicionar, pular, desfazer e o fim, tudo chegando à API na ordem', async () => {
  fakeApi.routes['POST /v1/discover/decks/rio/restart'] = () => {
    decisions = Object.fromEntries(Object.entries(decisions).filter(([, d]) => d === 'add'));
    return { status: 204 };
  };
  await openApp(anonymousUser, '/descobrir/rio');
  expect(await screen.findByText('1 de 3')).toBeTruthy();
  expect(screen.getByRole('button', { name: 'Desfazer' }).props.accessibilityState.disabled).toBe(true);

  await press('Adicionar ao roteiro');
  expect(await screen.findByText('2 de 3')).toBeTruthy();
  expect(await button('Meu roteiro, 1 passeio')).toBeTruthy();
  await press('Desfazer');
  expect(await screen.findByText('1 de 3')).toBeTruthy();
  expect(await button('Ver detalhes: Cristo')).toBeTruthy();

  await decide('Adicionar ao roteiro', '2 de 3');
  await decide('Pular passeio', '3 de 3');
  await press('Pular passeio');
  expect(await screen.findByText('Você viu todos os passeios')).toBeTruthy();
  expect(screen.getByText('3 passeios vistos · 1 no roteiro')).toBeTruthy();
  await waitFor(() => expect(decisions).toEqual({ p1: 'add', p2: 'skip', p3: 'skip' }));
  expect(fakeApi.calls.filter((c) => c.route.includes('/swipes/')).map((c) => c.route.split(' ')[0] + c.route.slice(-2))).toEqual([
    'PUTp1', 'DELETEp1', 'PUTp1', 'PUTp2', 'PUTp3',
  ]);

  await press('Recomeçar com os pulados');
  expect(await screen.findByText('2 de 3')).toBeTruthy();
  expect(await button('Ver detalhes: Ipanema')).toBeTruthy();
});

test('sem internet, o baralho segue e a fila envia quando ela volta', async () => {
  const put = fakeApi.routes['PUT /v1/discover/swipes/p1']!;
  fakeApi.routes['PUT /v1/discover/swipes/p1'] = () => {
    throw new TypeError('Network request failed');
  };
  await openApp(makeUser(), '/descobrir/rio');
  await screen.findByText('1 de 3');
  jest.useFakeTimers();
  try {
    await decide('Adicionar ao roteiro', '2 de 3');
    await decide('Adicionar ao roteiro', '3 de 3');
    expect(await screen.findByText(/Suas escolhas serão enviadas/)).toBeTruthy();
    expect(decisions).toEqual({});
    fakeApi.routes['PUT /v1/discover/swipes/p1'] = put;
    await act(async () => jest.advanceTimersByTimeAsync(4100));
    expect(decisions).toEqual({ p1: 'add', p2: 'add' });
    expect(screen.queryByText(/Suas escolhas serão enviadas/)).toBeNull();
  } finally {
    jest.useRealTimers();
  }
});

test('detalhes abertos pelo baralho: decidir volta ao próximo card', async () => {
  await openApp(makeUser(), '/descobrir/rio');
  await press('Ver detalhes: Cristo');
  expect(path()).toBe('/passeio/p1');
  await enabled('Pular');
  await press('Pular');
  await waitFor(() => expect(path()).toBe('/descobrir/rio'));
  expect(await screen.findByText('2 de 3')).toBeTruthy();
});

test('detalhes abertos por fora do baralho mostram como ficou', async () => {
  await openApp(makeUser(), '/passeio/p3');
  await enabled('Adicionar ao roteiro');
  await press('Adicionar ao roteiro');
  expect(await button('No seu roteiro')).toBeTruthy();
  await waitFor(() => expect(decisions.p3).toBe('add'));
  await press('Remover');
  await waitFor(() => expect(decisions.p3).toBe('skip'));
  expect(await button('Adicionar ao roteiro')).toBeTruthy();
});

test.each(['/roteiro/rio', '/roteiro/rio/mapa'])('sem conta, %s mostra o convite ao login', async (url) => {
  await openApp(anonymousUser, url);
  expect(await screen.findByText('Entre para ver seu roteiro')).toBeTruthy();
  expect(fakeApi.count('GET /v1/itinerary/itineraries/rio')).toBe(0);
});

test('ao entrar numa conta que já existia, recarrega depois da união', async () => {
  const anon = makeSession(anonymousUser);
  await openApp(anonymousUser);
  const { openSession } = jest.requireActual<typeof import('@/shared/session')>('@/shared/session');
  const spy = jest.spyOn(queryClient, 'invalidateQueries');
  jest.useFakeTimers();
  try {
    await act(() => openSession(makeSession(makeUser({ id: anon.user.id })))); // mesma conta: nada a unir
    await act(async () => jest.advanceTimersByTimeAsync(6000));
    expect(spy).not.toHaveBeenCalled();
    await act(() => openSession(anon));
    await act(() => openSession(makeSession(makeUser({ id: 'outra' }))));
    await act(async () => jest.advanceTimersByTimeAsync(6000));
    expect(spy).toHaveBeenCalledTimes(2);
  } finally {
    jest.useRealTimers();
    spy.mockRestore();
  }
});

test('roteiro: escolher dia e período, trocar de dia, criar e remover dia', async () => {
  let now = itinerary(1, item(cristo, 1, 'morning'), item(ipanema, null, null));
  fakeApi.routes['GET /v1/itinerary/itineraries/rio'] = () => ({ status: 200, body: now });
  fakeApi.routes['PUT /v1/itinerary/itineraries/rio/items/p2'] = () => {
    now = itinerary(2, item(cristo, 1, 'morning'), item(ipanema, 2, 'night'));
    return { status: 200, body: now };
  };
  fakeApi.routes['DELETE /v1/itinerary/itineraries/rio/days/2'] = () => {
    now = itinerary(1, item(cristo, 1, 'morning'), item(ipanema, null, null));
    return { status: 200, body: now };
  };
  await openApp(makeUser(), '/roteiro/rio');
  expect(await screen.findByText('Rio de Janeiro · 2 passeios')).toBeTruthy();
  expect(screen.getByText('Manhã')).toBeTruthy();
  expect(screen.getByText('Ainda sem dia')).toBeTruthy();
  expect(screen.queryByText(/Remover o dia/)).toBeNull(); // há um dia só

  await press('Escolher dia: Ipanema');
  await fireEvent.press(await screen.findByRole('checkbox', { name: 'Novo dia 2' }));
  await fireEvent.press(screen.getByRole('checkbox', { name: 'Noite' }));
  await press('Salvar');
  // Abre o dia em que o passeio caiu.
  expect(await button('Remover o dia 2')).toBeTruthy();
  expect(screen.getByText('Noite')).toBeTruthy();
  expect(screen.queryByText('Cristo')).toBeNull();
  expect(fakeApi.calls.find((c) => c.route.startsWith('PUT'))?.body).toEqual({ day: 2, period: 'night' });

  const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
  await press('Remover o dia 2');
  await act(async () => alert.mock.calls[0]?.[2]?.[1]?.onPress?.());
  expect(await screen.findByText('Ainda sem dia')).toBeTruthy();
  expect(screen.getByText('Cristo')).toBeTruthy();
});

test('roteiro: reordenar muda a tela na hora; se a API recusa, avisa e volta', async () => {
  const now = itinerary(1, item(cristo, 1, 'morning'), item(ipanema, 1, 'sunset'));
  fakeApi.routes['GET /v1/itinerary/itineraries/rio'] = () => ({ status: 200, body: now });
  let release: () => void = () => undefined;
  const gate = new Promise<void>((r) => (release = r));
  fakeApi.routes['PUT /v1/itinerary/itineraries/rio/items/p1'] = async () => {
    await gate;
    return problem(500, 'internal');
  };
  await openApp(makeUser(), '/roteiro/rio');
  const names = () => screen.getAllByRole('button', { name: /^Mover / }).map((b) => b.props.accessibilityLabel as string);
  await screen.findByText('Cristo');
  expect(names()).toEqual(['Mover Cristo', 'Mover Ipanema']);
  await fireEvent(await button('Mover Cristo'), 'accessibilityAction', { nativeEvent: { actionName: 'down' } });
  await waitFor(() => expect(names()).toEqual(['Mover Ipanema', 'Mover Cristo']));
  expect(screen.getAllByText('Pôr do sol')).toHaveLength(2);
  await act(async () => release());
  await waitFor(() => expect(names()).toEqual(['Mover Cristo', 'Mover Ipanema']));
  expect(await screen.findByText(/Algo deu errado/)).toBeTruthy();
  expect(fakeApi.calls.find((c) => c.route.startsWith('PUT'))?.body).toEqual({ day: 1, index: 1 });
});

test('lista de roteiros leva ao roteiro; vazio, convida a descobrir', async () => {
  fakeApi.routes['GET /v1/itinerary/itineraries'] = () => ({
    status: 200, body: { itineraries: [{ id: 'i1', destination: rio, days: 2, places_count: 3, unscheduled_count: 1 }] },
  });
  await openApp(makeUser(), '/roteiros');
  await press('Rio de Janeiro, 3 passeios · 2 dias, 1 ainda sem dia');
  expect(path()).toBe('/roteiro/rio');
  expect(await screen.findByText('Seu roteiro está vazio')).toBeTruthy();
  await press('Descobrir passeios');
  expect(path()).toBe('/descobrir/rio');
});

test('mapa: pinos por dia, filtro, próximo ponto e como chegar', async () => {
  const body = itinerary(3, item(cristo, 1, 'morning'), item(ipanema, 1, 'sunset'), item(museu, null, null));
  fakeApi.routes['GET /v1/itinerary/itineraries/rio'] = () => ({ status: 200, body });
  const open = jest.spyOn(Linking, 'openURL').mockResolvedValue(undefined);
  await openApp(makeUser(), '/roteiro/rio/mapa');
  expect(await button('Pino Cristo')).toBeTruthy();
  expect(screen.getByTestId('rota-2')).toBeTruthy();
  expect(screen.getByText('Dia 1 · Manhã')).toBeTruthy();
  expect(screen.queryByText('Dia 2')).toBeNull(); // dia vazio não vira filtro
  await press('Próximo ponto');
  expect(await screen.findByText('Dia 1 · Pôr do sol')).toBeTruthy();
  await press('Sem dia');
  expect(screen.queryByRole('button', { name: 'Pino Cristo' })).toBeNull();
  expect(screen.getByText('Museu')).toBeTruthy();
  await press('Como chegar');
  expect(open).toHaveBeenCalledWith(expect.stringContaining('-22.9,-43.2'));
});

test('mapa: "Minha localização" pede a permissão, mostra o ponto e centraliza nele', async () => {
  fakeApi.routes['GET /v1/itinerary/itineraries/rio'] = () => ({ status: 200, body: itinerary(1, item(cristo, 1, 'morning')) });
  await openApp(makeUser(), '/roteiro/rio/mapa');
  await button('Pino Cristo');
  expect(screen.queryByTestId('minha-localizacao')).toBeNull();
  animateCamera.mockClear();
  await press('Minha localização');
  expect(await screen.findByTestId('minha-localizacao')).toBeTruthy();
  await waitFor(() => expect(animateCamera).toHaveBeenCalledWith({ center: { latitude: -22.95, longitude: -43.2 } }, expect.anything()));
});

test('mapa: com a localização bloqueada, o botão leva aos ajustes', async () => {
  device.canAskAgain = false;
  fakeApi.routes['GET /v1/itinerary/itineraries/rio'] = () => ({ status: 200, body: itinerary(1, item(cristo, 1, 'morning')) });
  const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
  const settings = jest.spyOn(Linking, 'openSettings').mockResolvedValue(undefined);
  await openApp(makeUser(), '/roteiro/rio/mapa');
  await press('Minha localização');
  await waitFor(() => expect(alert).toHaveBeenCalled());
  alert.mock.calls.at(-1)![2]!.find((b) => b.text === 'Abrir ajustes')!.onPress!();
  expect(settings).toHaveBeenCalled();
  expect(screen.queryByTestId('minha-localizacao')).toBeNull();
});

/** Abre o mapa a partir do Meu roteiro e troca a ordem do dia, sem salvar. */
async function changeOnMap() {
  const body = itinerary(1, item(cristo, 1, 'morning'), item(ipanema, 1, 'sunset'));
  fakeApi.routes['GET /v1/itinerary/itineraries/rio'] = () => ({ status: 200, body });
  await openApp(makeUser(), '/roteiro/rio');
  await press('Ver no mapa');
  await press('Opções de Cristo');
  await press('↓ Descer');
  expect(await screen.findByText('Ordem do dia 1 alterada.')).toBeTruthy();
}

test('mapa: salvar as mudanças grava e volta ao roteiro, sem perguntar', async () => {
  const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
  alert.mockClear();
  const saved = itinerary(1, item(ipanema, 1, 'morning'), item(cristo, 1, 'sunset'));
  fakeApi.routes['PUT /v1/itinerary/itineraries/rio/plan'] = () => ({ status: 200, body: saved });
  await changeOnMap();
  await press('Salvar');
  await waitFor(() => expect(path()).toBe('/roteiro/rio'));
  expect(fakeApi.count('PUT /v1/itinerary/itineraries/rio/plan')).toBe(1);
  expect(alert).not.toHaveBeenCalled();
});

test('mapa: sair com mudanças pergunta uma vez; "Sair sem salvar" sai', async () => {
  const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
  alert.mockClear();
  await changeOnMap();
  await press('Voltar');
  await waitFor(() => expect(alert).toHaveBeenCalledTimes(1));
  expect(path()).toBe('/roteiro/rio/mapa');
  await act(async () => alert.mock.calls[0]![2]!.find((b) => b.text === 'Sair sem salvar')!.onPress!());
  await waitFor(() => expect(path()).toBe('/roteiro/rio'));
  expect(alert).toHaveBeenCalledTimes(1);
});

test('regras locais do baralho e da ordem do dia', () => {
  const deck: LocalDeck = { total: 3, seen: 0, added: 0, skipped: 0, places: all, history: [] };
  const swiped = applySwipe(applySwipe(deck, 'p1', 'add'), 'p2', 'skip');
  expect(swiped).toMatchObject({ seen: 2, added: 1, skipped: 1, places: [museu] });
  expect(applySwipe(swiped, 'p1', 'add')).toBe(swiped);
  expect(applyUndo(applyUndo(swiped))).toEqual(deck);
  expect(applyUndo(deck)).toBe(deck);

  const day = [item(cristo, 1, 'morning'), item(ipanema, 1, 'afternoon'), item(museu, 1, 'night')];
  const show = (items: ItineraryItem[]) => items.map((i) => `${i.place.id}/${i.period}`).join(' ');
  expect(show(reorder(day, 'p1', 2))).toBe('p2/afternoon p3/night p1/night');
  expect(show(reorder(day, 'p3', 0))).toBe('p3/morning p1/morning p2/afternoon');
  expect(show(reorder(day, 'p2', 1))).toBe('p1/morning p2/afternoon p3/night');
  expect(reorder(day, 'x', 0)).toBe(day);
});

describe('cidade sem passeios', () => {
  const empty: Deck = { total: 0, seen: 0, added: 0, skipped: 0, places: [] };
  let now: Deck;
  let loads: () => { status: number; body?: unknown };
  beforeEach(() => {
    now = { ...empty, loading: { status: 'idle' } };
    loads = () => {
      now = { ...empty, loading: { status: 'running', stage: 'searching' } };
      return { status: 204 };
    };
    fakeApi.routes['GET /v1/discover/decks/rio'] = () => ({ status: 200, body: now });
    fakeApi.routes['POST /v1/discover/decks/rio/load'] = () => loads();
  });
  const loadCount = () => fakeApi.count('POST /v1/discover/decks/rio/load');

  test('abrir o baralho pede os passeios uma vez e mostra o andamento até os cards chegarem', async () => {
    await openApp(anonymousUser, '/descobrir/rio');
    expect(await screen.findByText('Montando os passeios de Rio de Janeiro')).toBeTruthy();
    expect(await screen.findByText(/conferindo cada um no mapa/)).toBeTruthy();
    expect(screen.queryByText('0 de 0')).toBeNull();
    now = { ...empty, total: 1, places: [cristo], loading: { status: 'running', stage: 'photos' } };
    expect(await button(/Ver detalhes: Cristo/)).toBeTruthy();
    expect(loadCount()).toBe(1);

    // Viu o único que chegou: os outros estão a caminho, e não "você viu todos".
    now = { ...empty, total: 1, seen: 1, skipped: 1, loading: { status: 'running', stage: 'photos' } };
    await press('Pular passeio');
    expect(await screen.findByText('Mais passeios a caminho')).toBeTruthy();
    now = { ...empty, total: 1, seen: 1, skipped: 1 };
    expect(await screen.findByText('Você viu todos os passeios', undefined, { timeout: 6_000 })).toBeTruthy();
  }, 20_000);

  test('falha oferece tentar de novo, e o limite do dia é explicado', async () => {
    now = { ...empty, loading: { status: 'failed' } };
    loads = () => problem(429, 'daily_limit');
    await openApp(anonymousUser, '/descobrir/rio');
    expect(await screen.findByText('Não deu para montar os passeios desta cidade')).toBeTruthy();
    expect(loadCount()).toBe(0);
    await press('Tentar de novo');
    expect(await screen.findByText(/Muitas cidades novas/)).toBeTruthy();
    expect(loadCount()).toBe(1);
  });

  test('o card do topo não troca quando chegam passeios mais populares', () => {
    expect(keepOrder([ipanema, cristo], [museu, cristo, ipanema]).map((p) => p.name)).toEqual(['Ipanema', 'Cristo', 'Museu']);
  });
});
