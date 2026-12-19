import type { Itinerary } from '@bora/api-client';
import { useQuery } from '@tanstack/react-query';

import { ApiError, call } from './api/call';
import { queryClient } from './api/queryClient';
import { useLanguage } from './i18n/useLanguage';
import { authApi } from './session';
import { useUserKey, writesSettled } from './userData';

/** Chave do roteiro de um destino, a mesma em todos os módulos. */
export function useItineraryKey(destinationId: string) {
  const lang = useLanguage();
  return useUserKey('itinerary', destinationId, lang);
}

/** Roteiro de um destino. Quem ainda não escolheu nada recebe null. */
export function useItinerary(destinationId: string) {
  const lang = useLanguage();
  return useQuery({
    queryKey: useItineraryKey(destinationId),
    queryFn: async (): Promise<Itinerary | null> => {
      await writesSettled(); // os últimos swipes podem estar a caminho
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

/** Guarda a resposta de uma mudança, que já é o roteiro como ficou, e recarrega a lista. */
export function storeItinerary(key: ReturnType<typeof useItineraryKey>, itinerary: Itinerary) {
  queryClient.setQueryData(key, itinerary);
  void queryClient.invalidateQueries({ queryKey: key.slice(0, 3).concat('list') });
}
