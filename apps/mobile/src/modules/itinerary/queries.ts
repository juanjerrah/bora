import type { Itinerary, ItineraryMove, PlanStop, Trip } from '@bora/api-client';
import { useMutation, useQuery } from '@tanstack/react-query';

import { call } from '@/shared/api/call';
import { queryClient } from '@/shared/api/queryClient';
import { useLanguage } from '@/shared/i18n/useLanguage';
import { storeItinerary, useItineraryKey } from '@/shared/itinerary';
import { authApi } from '@/shared/session';
import { refreshUserData, useUserKey, writesSettled } from '@/shared/userData';

import { reorder } from './plan';

export function useItineraries() {
  const lang = useLanguage();
  return useQuery({
    queryKey: useUserKey('itinerary', 'list', lang),
    queryFn: async () => {
      await writesSettled(); // os últimos swipes podem estar a caminho
      return call(authApi.GET('/v1/itinerary/itineraries', { params: { query: { lang } } }));
    },
    select: (d) => d.itineraries,
  });
}

export type ItineraryChange =
  | ({ type: 'move'; placeId: string } & ItineraryMove)
  | { type: 'remove'; placeId: string }
  | { type: 'addDay' }
  | { type: 'removeDay'; day: number };

/** Muda o roteiro, uma mudança por vez. A resposta da API já é o roteiro como ficou. */
export function useChangeItinerary(destinationId: string) {
  const lang = useLanguage();
  const key = useItineraryKey(destinationId);
  return useMutation({
    scope: { id: `itinerary-${destinationId}` },
    mutationFn: (c: ItineraryChange): Promise<Itinerary> => {
      const path = { destination_id: destinationId };
      const query = { lang };
      switch (c.type) {
        case 'move': {
          const { type: _type, placeId, ...body } = c;
          const params = { path: { ...path, place_id: placeId }, query };
          return call(authApi.PUT('/v1/itinerary/itineraries/{destination_id}/items/{place_id}', { params, body }));
        }
        case 'remove':
          return call(
            authApi.DELETE('/v1/itinerary/itineraries/{destination_id}/items/{place_id}', {
              params: { path: { ...path, place_id: c.placeId }, query },
            }),
          );
        case 'addDay':
          return call(authApi.POST('/v1/itinerary/itineraries/{destination_id}/days', { params: { path, query } }));
        case 'removeDay':
          return call(
            authApi.DELETE('/v1/itinerary/itineraries/{destination_id}/days/{day}', { params: { path: { ...path, day: c.day }, query } }),
          );
      }
    },
    onMutate: async (c) => {
      await queryClient.cancelQueries({ queryKey: key });
      // Só o arrasto muda a tela antes da resposta: sem isso a linha voltaria ao lugar e pularia.
      if (c.type !== 'move' || c.index === undefined) return;
      const { placeId, index } = c;
      queryClient.setQueryData<Itinerary | null>(key, (it) => it && { ...it, items: reorder(it.items, placeId, index) });
    },
    onSuccess: (it, c) => {
      storeItinerary(key, it);
      if (c.type === 'remove') void refreshUserData('deck', 'swipe');
    },
    onError: () => queryClient.invalidateQueries({ queryKey: key }),
  });
}

/**
 * Grava os dias montados no mapa. Com `trip`, vindo do Refinar, grava junto a viagem e as
 * mudanças aceitas (RF-47); sem ela, só os dias.
 */
export function useSaveDays(destinationId: string, onDone: () => void) {
  const lang = useLanguage();
  const key = useItineraryKey(destinationId);
  return useMutation({
    scope: { id: `itinerary-${destinationId}` },
    mutationFn: ({ plan, trip }: { plan: PlanStop[]; trip?: Omit<Trip, 'plan'> }) => {
      const params = { path: { destination_id: destinationId }, query: { lang } };
      return call(
        trip
          ? authApi.PUT('/v1/itinerary/itineraries/{destination_id}/trip', { params, body: { ...trip, plan } })
          : authApi.PUT('/v1/itinerary/itineraries/{destination_id}/plan', { params, body: { plan } }),
      );
    },
    // Sai da tela antes de guardar: o Refinar, logo atrás, não existe com o roteiro vazio.
    onSuccess: (itinerary, { trip }) => {
      onDone();
      storeItinerary(key, itinerary);
      if (trip?.changes.length) void refreshUserData('deck', 'swipe');
    },
  });
}
