import type { Itinerary, ItineraryMove } from '@bora/api-client';
import { useMutation, useQuery } from '@tanstack/react-query';

import { ApiError, call } from '@/shared/api/call';
import { queryClient } from '@/shared/api/queryClient';
import { useLanguage } from '@/shared/i18n/useLanguage';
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

/** Roteiro de um destino. Quem ainda não escolheu nada recebe null. */
export function useItinerary(destinationId: string) {
  const lang = useLanguage();
  return useQuery({
    queryKey: useUserKey('itinerary', destinationId, lang),
    queryFn: async (): Promise<Itinerary | null> => {
      await writesSettled();
      const params = { path: { destination_id: destinationId }, query: { lang } };
      try {
        return await call(authApi.GET('/v1/itinerary/itineraries/{destination_id}', { params }));
      } catch (e) {
        if (e instanceof ApiError && e.status === 404) return null;
        throw e;
      }
    },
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
  const key = useUserKey('itinerary', destinationId, lang);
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
      queryClient.setQueryData(key, it);
      void queryClient.invalidateQueries({ queryKey: key.slice(0, 3).concat('list') });
      if (c.type === 'remove') void refreshUserData('deck', 'swipe');
    },
    onError: () => queryClient.invalidateQueries({ queryKey: key }),
  });
}
