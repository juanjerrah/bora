import type { Itinerary, Place, Review, ReviewDraft, Rewards } from '@bora/api-client';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { screen as routerScreen } from 'expo-router/testing-library';
import { Alert } from 'react-native';

import { mayHaveGone } from '@/modules/itinerary/plan';
import { pickPhotos, uploadPhoto } from '@/modules/reviews/photos';
import { queryClient } from '@/shared/api/queryClient';
import { timeAgo } from '@/shared/format';
import { i18n } from '@/shared/i18n';
import { restorePreferences, setLanguage, setLocationEnabled, usePreferences } from '@/shared/preferences';

import { anonymousUser, fakeApi, makeUser, problem } from './fakeApi';
import { openApp, store } from './openApp';

jest.mock('@/modules/reviews/photos', () => ({
  ...jest.requireActual('@/modules/reviews/photos'),
  pickPhotos: jest.fn(),
  uploadPhoto: jest.fn(),
}));

const path = () => (routerScreen as unknown as { getPathname(): string }).getPathname();
const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const disabled = async (name: string) => (await button(name)).props.accessibilityState.disabled;

const cristo: Place = {
  id: 'p1', name: 'Cristo', destination_id: 'rio', kind: 'Mirante', neighborhood: 'Cosme Velho', categories: ['viewpoints'], description: '',
  duration_min: 60, duration_max: 120, best_time: 'sunset', full_day: false, lat: -22.9, lng: -43.2, photos: [], rating_avg: 4.3, rating_count: 2,
};
const makeReview = (over: Partial<Review>): Review => ({
  id: 'r1', place_id: 'p1', author: 'Bia', mine: false, rating: 4, tags: [], text: '', photos: [], status: 'published', helpful_count: 0,
  helpful: false, created_at: new Date().toISOString(), ...over,
});
const photo = { id: 'f1', url: '/v1/media/photos/f1', thumb_url: '/v1/media/photos/f1/thumb', width: 900, height: 600 };

/** Uma API pequena que guarda as avaliações, como a de verdade. */
let reviews: Review[];
const mine = () => reviews.find((r) => r.mine) ?? null;
const rewards = (): Rewards => {
  const live = reviews.filter((r) => r.mine && r.status === 'published');
  const points = 13 + live.reduce((n, r) => n + (r.photos.length ? 2 : 1), 0);
  return {
    points,
    level: points >= 15 ? { number: 3, from: 15, next: 30 } : { number: 2, from: 5, next: 15 },
    stats: { reviews: live.length, itinerary_places: 3, countries: 1 },
    badges: [
      { id: 'first_match', progress: 1, target: 1, earned_at: '2026-12-01T00:00:00Z' },
      { id: 'backpacker', progress: 1, target: 3, earned_at: null },
    ],
  };
};
const heldText = 'www.';

beforeEach(async () => {
  fakeApi.reset();
  queryClient.clear();
  store.clear();
  restorePreferences(); // sem nada guardado, volta ao padrão
  await i18n.changeLanguage('pt-BR');
  jest.restoreAllMocks();
  reviews = [makeReview({ id: 'r1', rating: 5, tags: ['great_view'], text: 'Vá cedo', photos: [photo] }), makeReview({ id: 'r2', author: 'Caio', rating: 2 })];
  const ok = (body: unknown) => () => ({ status: 200, body });
  fakeApi.routes['GET /v1/catalog/places/p1'] = ok({ ...cristo, destination_name: 'Rio', about: 'Sobre.', tips: [], season_months: [1] });
  fakeApi.routes['GET /v1/discover/swipes/p1'] = ok({ decision: null });
  fakeApi.routes['GET /v1/itinerary/itineraries'] = ok({ itineraries: [] });
  fakeApi.routes['GET /v1/rewards/me'] = () => ({ status: 200, body: rewards() });
  fakeApi.routes['GET /v1/reviews/mine'] = () => ({ status: 200, body: { reviews: mine() ? [{ place_id: 'p1', rating: mine()!.rating }] : [] } });
  fakeApi.routes['GET /v1/reviews/places/p1/mine'] = () => ({ status: 200, body: { review: mine() } });
  fakeApi.routes['GET /v1/reviews/places/p1'] = ({ query }) => {
    const live = reviews.filter((r) => r.status === 'published');
    const shown = query.get('filter') === 'critical' ? live.filter((r) => r.rating <= 3) : live;
    const stars = [1, 2, 3, 4, 5].map((n) => live.filter((r) => r.rating === n).length);
    const average = live.length ? live.reduce((n, r) => n + r.rating, 0) / live.length : null;
    return { status: 200, body: { summary: { average, count: live.length, stars }, total: shown.length, reviews: shown } };
  };
  fakeApi.routes['PUT /v1/reviews/places/p1/mine'] = ({ body }) => {
    const d = body as ReviewDraft;
    const saved = makeReview({
      id: 'minha', mine: true, author: 'Ana', rating: d.rating, tags: d.tags, text: d.text,
      photos: d.photo_ids.map((id) => ({ ...photo, id })), status: d.text.includes(heldText) ? 'pending' : 'published',
    });
    reviews = [saved, ...reviews.filter((r) => !r.mine)];
    return { status: 200, body: saved };
  };
  fakeApi.routes['DELETE /v1/reviews/places/p1/mine'] = () => {
    reviews = reviews.filter((r) => !r.mine);
    return { status: 204 };
  };
});

test('avaliar: estrelas, etiquetas da nota, fotos e os pontos ganhos', async () => {
  jest.mocked(pickPhotos).mockResolvedValue(['file:///a.jpg', 'file:///b.jpg']);
  jest.mocked(uploadPhoto).mockResolvedValueOnce(photo).mockRejectedValueOnce(new Error('sem rede')).mockResolvedValueOnce({ ...photo, id: 'f2' });
  await openApp(makeUser(), '/avaliar/p1');
  expect(await screen.findByText('Toque nas estrelas')).toBeTruthy();
  expect(await disabled('Publicar avaliação')).toBe(true);

  await fireEvent.press(screen.getByRole('radio', { name: '2 estrelas' }));
  await fireEvent.press(screen.getByRole('checkbox', { name: 'Fila longa' }));
  await fireEvent.press(screen.getByRole('radio', { name: '5 estrelas' })); // trocar de lado limpa as etiquetas
  expect(screen.getByText('Incrível!')).toBeTruthy();
  expect(screen.queryByText('Fila longa')).toBeNull();
  await fireEvent.press(screen.getByRole('checkbox', { name: 'Vista incrível' }));
  await fireEvent.changeText(screen.getByLabelText('Conte como foi (opcional)'), 'Lindo');

  await press('Adicionar fotos');
  expect(await screen.findByText(/Uma foto não foi enviada/)).toBeTruthy();
  expect(await disabled('Publicar avaliação')).toBe(true);
  await press('Enviar a foto 2 de novo');
  await waitFor(async () => expect(await disabled('Publicar avaliação')).toBe(false));
  await press('Publicar avaliação');

  expect(await screen.findByText('Avaliação publicada!')).toBeTruthy();
  expect(fakeApi.calls.find((c) => c.route === 'PUT /v1/reviews/places/p1/mine')?.body).toEqual({
    rating: 5, tags: ['great_view'], text: 'Lindo', photo_ids: ['f1', 'f2'],
  });
  expect(screen.getByText('+2 pontos')).toBeTruthy();
  expect(screen.getByText(/Você chegou ao nível 3: Nômade!.*Faltam 15 pontos para o nível 4/)).toBeTruthy();
  await press('Ver avaliações do passeio');
  await waitFor(() => expect(path()).toBe('/avaliacoes/p1'));
  expect(await screen.findByText('Ana (você)')).toBeTruthy();
});

test('texto suspeito fica em análise e não promete pontos', async () => {
  await openApp(makeUser(), '/avaliar/p1');
  await fireEvent.press(await screen.findByRole('radio', { name: '4 estrelas' }));
  await fireEvent.changeText(screen.getByLabelText('Conte como foi (opcional)'), 'veja www.exemplo.com');
  await press('Publicar avaliação');
  expect(await screen.findByText('Avaliação em análise')).toBeTruthy();
  expect(screen.queryByText(/ponto/)).toBeNull();
  await press('Ver avaliações do passeio');
  expect(await screen.findByText(/Só você vê por enquanto/)).toBeTruthy();
});

test('lista: resumo, filtro, útil, denúncia, editar e excluir a própria', async () => {
  const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
  reviews.push(makeReview({ id: 'minha', mine: true, author: 'Ana', rating: 5 }));
  fakeApi.routes['PUT /v1/reviews/r1/helpful'] = () => ({ status: 204 });
  fakeApi.routes['PUT /v1/reviews/r2/report'] = () => ({ status: 204 });
  await openApp(makeUser(), '/passeio/p1');
  await press('4,3, 2 avaliações');
  await waitFor(() => expect(path()).toBe('/avaliacoes/p1'));
  expect(await screen.findByText('4,0')).toBeTruthy();
  expect(screen.getByLabelText('5 estrelas: 67%')).toBeTruthy();
  expect(screen.getByText('Vá cedo')).toBeTruthy();

  await fireEvent.press(screen.getByRole('imagebutton', { name: 'Foto 1 de Bia' }));
  await press('Fechar');

  const helpful = (await screen.findAllByRole('button', { name: 'Útil · 0' }))[0]!;
  await fireEvent.press(helpful);
  expect(await button('Útil · 1')).toBeTruthy();
  await waitFor(() => expect(fakeApi.count('PUT /v1/reviews/r1/helpful')).toBe(1));

  await press('Denunciar a avaliação de Caio');
  await press('Propaganda ou golpe');
  await waitFor(() => expect(alert).toHaveBeenCalledWith('Obrigado por avisar', expect.any(String)));
  expect(fakeApi.calls.find((c) => c.route.endsWith('/report'))?.body).toEqual({ reason: 'spam' });

  await fireEvent.press(screen.getByRole('checkbox', { name: 'Críticas' }));
  await waitFor(() => expect(screen.queryByText('Bia')).toBeNull());
  expect(screen.getByText('Caio')).toBeTruthy();
  await fireEvent.press(screen.getByRole('checkbox', { name: 'Todas' }));

  expect(await button('Editar minha avaliação')).toBeTruthy();
  await press('Excluir');
  await act(async () => alert.mock.calls.at(-1)?.[2]?.[1]?.onPress?.());
  expect(await button('Já foi? Avalie este passeio')).toBeTruthy();
  expect(fakeApi.count('DELETE /v1/reviews/places/p1/mine')).toBe(1);
});

test('sem conta: lê as avaliações, mas participar leva a entrar', async () => {
  await openApp(anonymousUser, '/avaliacoes/p1');
  expect(await screen.findByText('Bia')).toBeTruthy();
  expect(fakeApi.count('GET /v1/reviews/places/p1/mine')).toBe(0);
  await press('Já foi? Avalie este passeio');
  await waitFor(() => expect(path()).toBe('/entrar'));
});

test('roteiro: no mês da viagem, convida a avaliar e depois mostra a nota', async () => {
  const month = new Date().getMonth() + 1;
  const destination = {
    id: 'rio', name: 'Rio de Janeiro', kind: 'city', country_code: 'BR', country_name: 'Brasil', region_name: 'Rio de Janeiro',
    region_code: 'RJ', code: 'RIO', tagline: '', places_count: 1, cover_photo: null,
  } as Itinerary['destination'];
  const itinerary: Itinerary = { id: 'i1', destination, days: 1, month, free_time: 'full_day', items: [{ place: cristo, day: 1, period: 'sunset' }] };
  fakeApi.routes['GET /v1/itinerary/itineraries/rio'] = () => ({ status: 200, body: itinerary });
  await openApp(makeUser(), '/roteiro/rio');
  await press('Já foi? Avaliar: Cristo');
  await waitFor(() => expect(path()).toBe('/avaliar/p1'));
  await fireEvent.press(await screen.findByRole('radio', { name: '4 estrelas' }));
  await press('Publicar avaliação');
  await press('Voltar ao roteiro');
  await waitFor(() => expect(path()).toBe('/roteiro/rio'));
  expect(await button('Sua nota: 4: Cristo')).toBeTruthy();
});

test('perfil: nível, números, conquistas e preferências', async () => {
  await openApp(makeUser(), '/perfil');
  expect(await screen.findByText('Nível 2 · Viajante')).toBeTruthy();
  expect(screen.getByText('13 / 15')).toBeTruthy();
  expect(screen.getByLabelText('3 passeios no roteiro')).toBeTruthy();
  expect(screen.getByText('1 de 2')).toBeTruthy();
  expect(screen.getByLabelText(/Mochilão.*1 \/ 3/)).toBeTruthy();

  await press('Idioma: Idioma do celular');
  await fireEvent.press(await screen.findByRole('radio', { name: 'English' }));
  expect(await screen.findByText('Preferences')).toBeTruthy();
  expect(JSON.parse(store.get('bora.preferences')!)).toEqual({ language: 'en-US', location: true });
  await act(async () => void (await setLanguage(null)));
  expect(i18n.language).toBe('pt-BR');

  const toggle = () => screen.getByLabelText('Usar minha localização');
  expect(toggle().props.value).toBe(false); // ainda sem a permissão do sistema
  await fireEvent(toggle(), 'valueChange', true);
  await waitFor(() => expect(toggle().props.value).toBe(true));
  await fireEvent(toggle(), 'valueChange', false);
  await waitFor(() => expect(toggle().props.value).toBe(false));
  expect(usePreferences.getState().location).toBe(false);
});

test('com a localização desligada, o Início não pede nem mostra "Perto de você"', async () => {
  setLocationEnabled(false);
  fakeApi.routes['GET /v1/catalog/home'] = () => ({ status: 200, body: { country: null, popular: [], world: [] } });
  await openApp(makeUser());
  expect(await screen.findByText('Destinos a caminho')).toBeTruthy();
  expect(screen.queryByText('Descubra o que está perto')).toBeNull();
  expect(screen.queryByText('Perto de você')).toBeNull();
});

test('excluir conta: confirma, avisa se falhar e volta para a entrada', async () => {
  const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
  const confirm = async () => {
    await press('Excluir minha conta');
    await act(async () => alert.mock.calls.at(-1)?.[2]?.[1]?.onPress?.());
  };
  await openApp(makeUser(), '/perfil');
  await press('Privacidade e dados');
  await waitFor(() => expect(path()).toBe('/privacidade'));
  fakeApi.routes['DELETE /me'] = () => problem(500, 'internal');
  await confirm();
  expect(await screen.findByText(/Algo deu errado/)).toBeTruthy();
  expect(path()).toBe('/privacidade');

  fakeApi.routes['DELETE /me'] = () => ({ status: 204 });
  fakeApi.routes['POST /logout'] = () => ({ status: 204 });
  await confirm();
  await waitFor(() => expect(path()).toBe('/entrar'));
  expect(store.has('bora.session')).toBe(false);
});

test('há quanto tempo e quando já dá para ter ido', () => {
  const now = Date.parse('2026-12-19T12:00:00Z');
  const ago = (d: string) => Object.values(timeAgo(d, now)).join(' ');
  expect([ago('2026-12-19T01:00:00Z'), ago('2026-12-16T00:00:00Z'), ago('2026-12-01T00:00:00Z'), ago('2026-09-01T00:00:00Z'), ago('2024-01-01T00:00:00Z')]).toEqual([
    'ago.today 0', 'ago.days 3', 'ago.weeks 2', 'ago.months 3', 'ago.years 2',
  ]);
  const january = new Date(2027, 0, 10);
  expect([1, 12, 11, 2, null].map((m) => mayHaveGone(m, january))).toEqual([true, true, false, false, false]);
});
