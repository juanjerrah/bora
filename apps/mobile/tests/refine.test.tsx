import type { Analysis, AnalysisItem, Destination, Itinerary, Place } from '@bora/api-client';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { screen as routerScreen } from 'expo-router/testing-library';
import { BackHandler } from 'react-native';

import { pending, seasonRanges } from '@/modules/refine/trip';
import { queryClient } from '@/shared/api/queryClient';

import { anonymousUser, fakeApi, makeUser, problem } from './fakeApi';
import { openApp, store } from './openApp';

const path = () => (routerScreen as unknown as { getPathname(): string }).getPathname();
const press = async (name: string | RegExp) => fireEvent.press(await screen.findByRole('button', { name }));
const pick = async (name: string | RegExp) => fireEvent.press(await screen.findByRole('radio', { name }));

const santiago: Destination = {
  id: 'scl', name: 'Santiago', kind: 'city', country_code: 'CL', country_name: 'Chile', region_name: '', region_code: '',
  code: 'SCL', tagline: '', places_count: 4, cover_photo: null,
};
const makePlace = (id: string, name: string, full_day: boolean): Place => ({
  id, name, full_day, destination_id: 'scl', kind: 'Passeio', neighborhood: '', categories: ['nature'], description: '', duration_min: 120,
  duration_max: 180, best_time: 'morning', lat: -33.4, lng: -70.6, photos: [], rating_avg: null, rating_count: 0,
});
const neve = makePlace('neve', 'Valle Nevado', true);
const trilha = makePlace('trilha', 'El Morado', true);
const vinicola = makePlace('vinicola', 'Concha y Toro', false);
const mercado = makePlace('mercado', 'Mercado Central', false);
const all = [neve, trilha, vinicola, mercado];
const snow = [6, 7, 8, 9];

let saved: Itinerary;
const saveOf = (ids: string[], over: Partial<Itinerary> = {}): Itinerary => ({
  id: 'i1', destination: santiago, days: 3, month: null, free_time: null,
  items: ids.map((id, i) => ({ place: all.find((p) => p.id === id)!, day: i + 1, period: 'morning' })), ...over,
});

/** As regras do servidor, só com o que estes testes usam. */
function analyze(query: URLSearchParams): Analysis {
  const month = Number(query.get('month'));
  const days = Number(query.get('days'));
  const fullDay = query.get('free_time') === 'full_day';
  const ids = saved.items.map((i) => i.place.id).concat(query.getAll('add')).filter((id) => !query.getAll('remove').includes(id));
  const items = ids.map((id): AnalysisItem => {
    const place = all.find((p) => p.id === id)!;
    const season_months = place === neve ? snow : [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12];
    const base = { place, season_months, reason_text: '', suggested_month: null, alternative: null };
    if (!season_months.includes(month)) {
      return { ...base, status: 'no', reason: 'out_of_season', suggested_month: 7, alternative: ids.includes('trilha') ? null : trilha };
    }
    if (place.full_day && !fullDay) return { ...base, status: 'no', reason: 'needs_full_day', alternative: ids.includes('mercado') ? null : mercado };
    if (place.full_day) return { ...base, status: 'fits', reason: 'takes_full_day' };
    if (!fullDay) return { ...base, status: 'adjust', reason: 'poor_period', reason_text: 'Abre só mais tarde' };
    return { ...base, status: 'fits', reason: 'good_fit' };
  });
  const needed = items.filter((i) => i.status !== 'no').length;
  return { items, capacity: { days_needed: needed, free_days: days - needed }, suggestions: ids.includes('mercado') || needed >= days ? [] : [mercado] };
}

const analysisRoute = 'GET /v1/refine/itineraries/scl';
const tripRoute = 'PUT /v1/itinerary/itineraries/scl/trip';

beforeEach(() => {
  fakeApi.reset();
  queryClient.clear();
  store.clear();
  saved = saveOf(['neve', 'vinicola']);
  const climate = Array.from({ length: 12 }, (_, i) => ({ month: i + 1, temp_min_c: i, temp_max_c: i + 20, rain: 'low', text: `Clima ${i + 1}` }));
  fakeApi.routes['GET /v1/catalog/destinations/scl'] = () => ({ status: 200, body: { ...santiago, climate } });
  fakeApi.routes['GET /v1/itinerary/itineraries/scl'] = () => ({ status: 200, body: saved });
  fakeApi.routes['GET /v1/itinerary/itineraries'] = () => ({ status: 200, body: { itineraries: [] } });
  fakeApi.routes[analysisRoute] = ({ query }) => ({ status: 200, body: analyze(query) });
});

/** Do roteiro à análise, com mês e tempo livre escolhidos. */
async function review(month: string, time: RegExp) {
  await openApp(makeUser(), '/roteiro/scl');
  await press(/^Refinar roteiro/);
  expect(path()).toBe('/roteiro/scl/refinar');
  await pick(month);
  await press('Continuar');
  await pick(time);
  await press('Analisar roteiro');
}

test('do convite à análise; trocar, adicionar, desfazer e aplicar', async () => {
  fakeApi.routes[tripRoute] = () => {
    saved = saveOf(['trilha', 'vinicola'], { days: 4, month: 1, free_time: 'full_day' });
    return { status: 200, body: saved };
  };
  await openApp(makeUser(), '/roteiro/scl');
  await press('Refinar roteiro: Diga quando vai e quanto tempo tem por dia: a gente avisa o que faz sentido.');
  expect(await screen.findByText('Santiago, Chile · 2 passeios')).toBeTruthy();
  await pick('janeiro');
  expect(await screen.findByText('Em janeiro, de 0 a 20 °C. Clima 1')).toBeTruthy();
  await press('Mais um dia');
  await press('Continuar');
  await press('Analisar roteiro');

  expect(await screen.findByText('Valle Nevado está fora de temporada em janeiro')).toBeTruthy();
  expect(screen.getByText('Temporada: junho a setembro')).toBeTruthy();
  expect(screen.getByText('4 dias em janeiro')).toBeTruthy();
  expect(screen.getByText('Sobram 3 dias livres')).toBeTruthy();

  await press('Trocar por El Morado');
  expect(await screen.findByText('Valle Nevado trocado por El Morado')).toBeTruthy();
  await waitFor(() => expect(screen.queryByText(/fora de temporada/)).toBeNull());
  expect(screen.getByText('Sobram 2 dias livres')).toBeTruthy();
  await press('Adicionar Mercado Central ao roteiro');
  expect(await screen.findByText('Sobra 1 dia livre')).toBeTruthy();
  await press('Desfazer');
  expect(await screen.findByText('Sobram 2 dias livres')).toBeTruthy();
  expect(screen.queryByText(/adicionado ao roteiro/)).toBeNull();

  await waitFor(() => expect(screen.getByRole('button', { name: 'Aplicar ao roteiro' }).props.accessibilityState.disabled).toBe(false));
  await press('Aplicar ao roteiro');
  await waitFor(() => expect(path()).toBe('/roteiro/scl'));
  expect(fakeApi.calls.find((c) => c.route === tripRoute)?.body).toEqual({
    month: 1, days: 4, free_time: 'full_day', changes: [{ remove: 'neve', add: 'trilha' }],
  });
  expect(await screen.findByText('4 dias em janeiro · Dia inteiro')).toBeTruthy();
  expect(screen.getByText('El Morado')).toBeTruthy();
});

test('mudar a viagem para a temporada resolve o alerta', async () => {
  await review('janeiro', /^Dia inteiro/);
  await press('Mudar a viagem para julho');
  expect(await screen.findByText('3 dias em julho')).toBeTruthy();
  expect(screen.queryByText(/está fora de temporada/)).toBeNull();
  expect(screen.getByText('Reserve um dia só para ele · Temporada: junho a setembro')).toBeTruthy();
});

test('só manhãs: o passeio de dia inteiro pede dias inteiros, e o aviso resolve', async () => {
  await review('julho', /^Só manhãs/);
  expect(await screen.findByText('Passeio de dia inteiro não cabe em só manhãs')).toBeTruthy();
  expect(screen.getByText(/^Valle Nevado leva o dia inteiro/)).toBeTruthy();
  expect(screen.getByText('Abre só mais tarde')).toBeTruthy();
  expect(screen.getByRole('button', { name: 'Trocar por Mercado Central' })).toBeTruthy();
  await press('Tenho dias inteiros livres');
  await waitFor(() => expect(screen.queryByText(/não cabe em/)).toBeNull());
  expect(screen.getByText('Dia inteiro')).toBeTruthy();
});

test('viagem mais curta que o roteiro: avisa, e a análise diz quantos dias faltam', async () => {
  await openApp(makeUser(), '/roteiro/scl/refinar');
  await pick('julho');
  expect(screen.queryByText(/em diante voltam/)).toBeNull();
  await press('Menos um dia');
  await press('Menos um dia');
  expect(screen.getByText('Os passeios do dia 2 em diante voltam para “Ainda sem dia”.')).toBeTruthy();
  expect(screen.getByRole('button', { name: 'Menos um dia' }).props.accessibilityState.disabled).toBe(true);
  await press('Continuar');
  await press('Analisar roteiro');
  expect(await screen.findByText('Falta 1 dia')).toBeTruthy();
});

test('remover tudo e aplicar volta ao roteiro vazio', async () => {
  saved = saveOf(['neve']);
  fakeApi.routes[tripRoute] = () => {
    saved = saveOf([], { month: 1, free_time: 'full_day' });
    return { status: 200, body: saved };
  };
  await review('janeiro', /^Dia inteiro/);
  await press('Remover Valle Nevado do roteiro');
  expect(await screen.findByText('Nenhum passeio do roteiro combina com esta viagem ainda.')).toBeTruthy();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Aplicar ao roteiro' }).props.accessibilityState.disabled).toBe(false));
  await press('Aplicar ao roteiro');
  expect(await screen.findByText('Seu roteiro está vazio')).toBeTruthy();
  expect(path()).toBe('/roteiro/scl');
});

test('se aplicar falha, a tela avisa e as mudanças continuam lá', async () => {
  fakeApi.routes[tripRoute] = () => problem(500, 'internal');
  await review('janeiro', /^Dia inteiro/);
  await press('Remover Valle Nevado do roteiro');
  await screen.findByText('Valle Nevado removido do roteiro');
  await waitFor(() => expect(screen.getByRole('button', { name: 'Aplicar ao roteiro' }).props.accessibilityState.disabled).toBe(false));
  await press('Aplicar ao roteiro');
  expect(await screen.findByText(/Algo deu errado/)).toBeTruthy();
  expect(path()).toBe('/roteiro/scl/refinar');
  expect(screen.getByText('Valle Nevado removido do roteiro')).toBeTruthy();
});

test('voltar anda um passo, no botão e no Android', async () => {
  const listen = jest.spyOn(BackHandler, 'addEventListener');
  await review('janeiro', /^Dia inteiro/);
  await screen.findByText(/está fora de temporada/);
  await press('Voltar');
  expect(await screen.findByText('Quanto tempo livre por dia?')).toBeTruthy();
  const handler = listen.mock.calls.filter(([event]) => event === 'hardwareBackPress').at(-1)![1] as () => boolean;
  await act(async () => void handler());
  expect(await screen.findByText('Quando você vai?')).toBeTruthy();
  expect(screen.getByRole('radio', { name: 'janeiro' }).props.accessibilityState.checked).toBe(true);
  listen.mockRestore();
});

test('a viagem gravada volta preenchida', async () => {
  saved = saveOf(['vinicola'], { days: 6, month: 10, free_time: 'afternoon' });
  await openApp(makeUser(), '/roteiro/scl');
  await press('Refinar roteiro: 6 dias em outubro · Só tardes');
  expect((await screen.findByRole('radio', { name: 'outubro' })).props.accessibilityState.checked).toBe(true);
  expect(screen.getByText('6')).toBeTruthy();
  await press('Continuar');
  expect((await screen.findByRole('radio', { name: /^Só tardes/ })).props.accessibilityState.checked).toBe(true);
});

test('sem conta, o Refinar mostra o convite ao login; sem passeios, o roteiro vazio', async () => {
  await openApp(anonymousUser, '/roteiro/scl/refinar');
  expect(await screen.findByText('Entre para ver seu roteiro')).toBeTruthy();
  saved = saveOf([]);
  queryClient.clear();
  await openApp(makeUser(), '/roteiro/scl/refinar');
  expect(await screen.findByText('Seu roteiro está vazio')).toBeTruthy();
  expect(fakeApi.count(analysisRoute)).toBe(0);
});

test('temporadas e mudanças pendentes', () => {
  expect(seasonRanges([6, 7, 8, 9])).toEqual([[6, 9]]);
  expect(seasonRanges([1, 2, 3, 11, 12])).toEqual([[11, 3]]);
  expect(seasonRanges([4])).toEqual([[4, 4]]);
  expect(seasonRanges([12])).toEqual([[12, 12]]);
  expect(seasonRanges([10, 3, 4])).toEqual([[3, 4], [10, 10]]);

  expect(pending([{ remove: neve, add: trilha }, { add: mercado }])).toEqual({ remove: ['neve'], add: ['trilha', 'mercado'] });
  expect(pending([{ remove: neve, add: trilha }, { remove: trilha }])).toEqual({ remove: ['neve', 'trilha'], add: [] });
  expect(pending([{ remove: neve }, { add: neve }])).toEqual({ remove: [], add: ['neve'] });
});
