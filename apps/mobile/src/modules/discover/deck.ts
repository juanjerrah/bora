import type { Deck, Place, SwipeDecision } from '@bora/api-client';
import { useMutation, useQuery } from '@tanstack/react-query';
import { useEffect } from 'react';

import { ApiError, call } from '@/shared/api/call';
import { queryClient } from '@/shared/api/queryClient';
import { useLanguage } from '@/shared/i18n/useLanguage';
import { authApi } from '@/shared/session';
import { userKey, useUserKey, writesSettled } from '@/shared/userData';

import { sendSwipe } from './swipeQueue';

/** O baralho na tela: o da API mais o que já foi decidido aqui, para desfazer. */
export type LocalDeck = Deck & { history: { place: Place; decision: SwipeDecision }[] };

/** Com menos que isto na mão, busca o próximo lote. */
const refillAt = 5;

export const remaining = (d: Deck) => Math.max(0, d.total - d.seen);

/** Tira o passeio do baralho e conta a decisão. Devolve o mesmo objeto se ele não está à mão. */
export function applySwipe(d: LocalDeck, placeId: string, decision: SwipeDecision): LocalDeck {
  const place = d.places.find((p) => p.id === placeId);
  if (!place) return d;
  const add = decision === 'add';
  return {
    ...d,
    seen: d.seen + 1,
    added: d.added + (add ? 1 : 0),
    skipped: d.skipped + (add ? 0 : 1),
    places: d.places.filter((p) => p !== place),
    history: [...d.history, { place, decision }],
  };
}

/** Devolve ao topo o último passeio decidido. */
export function applyUndo(d: LocalDeck): LocalDeck {
  const last = d.history.at(-1);
  if (!last) return d;
  const add = last.decision === 'add';
  return {
    ...d,
    seen: Math.max(0, d.seen - 1),
    added: Math.max(0, d.added - (add ? 1 : 0)),
    skipped: Math.max(0, d.skipped - (add ? 0 : 1)),
    places: [last.place, ...d.places.filter((p) => p.id !== last.place.id)],
    history: d.history.slice(0, -1),
  };
}

/** Baralho de um destino, com o próximo lote buscado antes de acabar (RNF-02). */
export function useDeck(destinationId: string) {
  const lang = useLanguage();
  const key = useUserKey('deck', destinationId, lang);
  const query = useQuery({
    queryKey: key,
    queryFn: async (): Promise<LocalDeck> => {
      // A API só sabe do que já chegou a ela: ler antes traria de volta passeios decididos.
      if (!(await writesSettled(15_000))) throw new ApiError('offline');
      const params = { path: { destination_id: destinationId }, query: { lang } };
      const deck = await call(authApi.GET('/v1/discover/decks/{destination_id}', { params }));
      return { ...deck, history: queryClient.getQueryData<LocalDeck>(key)?.history ?? [] };
    },
  });
  const { data, isFetching, isError, refetch } = query;
  const low = !!data && data.places.length <= refillAt && data.places.length < remaining(data);
  useEffect(() => {
    if (low && !isFetching && !isError) void refetch();
  }, [low, isFetching, isError, refetch]);
  return query;
}

function updateDeck(destinationId: string, change: (d: LocalDeck) => LocalDeck): boolean {
  const queryKey = userKey('deck', destinationId);
  // Uma leitura que saiu antes desta decisão chegaria com o passeio de volta.
  void queryClient.cancelQueries({ queryKey });
  let changed = false;
  queryClient.setQueriesData<LocalDeck>({ queryKey }, (d) => {
    const next = d && change(d);
    changed ||= next !== d;
    return next;
  });
  return changed;
}

/** Adiciona ao roteiro ou pula, no baralho ou nos detalhes. A tela muda na hora. */
export function decide(place: Pick<Place, 'id' | 'destination_id'>, decision: SwipeDecision) {
  const inHand = updateDeck(place.destination_id, (d) => applySwipe(d, place.id, decision));
  queryClient.setQueryData(userKey('swipe', place.id), { decision });
  const sent = sendSwipe(place.id, decision);
  // Decidido fora do baralho, ou já visto antes: só a API sabe a contagem certa.
  if (!inHand) void sent.then(() => queryClient.invalidateQueries({ queryKey: userKey('deck', place.destination_id) }));
}

/** Desfaz a última decisão do baralho (RF-21). */
export function undoLast(destinationId: string, last: LocalDeck['history'][number]) {
  updateDeck(destinationId, applyUndo);
  queryClient.setQueryData(userKey('swipe', last.place.id), { decision: null });
  void sendSwipe(last.place.id, null);
}

/** Traz os pulados de volta; o roteiro fica como está (RF-23). */
export function useRestart(destinationId: string) {
  return useMutation({
    mutationFn: async () => {
      if (!(await writesSettled(15_000))) throw new ApiError('offline');
      await call(
        authApi.POST('/v1/discover/decks/{destination_id}/restart', { params: { path: { destination_id: destinationId } } }),
      );
    },
    onSuccess: () => {
      updateDeck(destinationId, (d) => ({ ...d, history: [] }));
      void queryClient.invalidateQueries({ queryKey: userKey('swipe') });
      return queryClient.invalidateQueries({ queryKey: userKey('deck', destinationId) });
    },
  });
}

/** Se o passeio está no roteiro, foi pulado ou ainda não foi visto. */
export function useDecision(placeId: string) {
  return useQuery({
    queryKey: useUserKey('swipe', placeId),
    queryFn: async () => {
      if (!(await writesSettled())) throw new ApiError('offline');
      return call(authApi.GET('/v1/discover/swipes/{place_id}', { params: { path: { place_id: placeId } } }));
    },
  });
}
