import type { Itinerary } from '@bora/api-client';
import { keepPreviousData, useQuery } from '@tanstack/react-query';

import { call } from '@/shared/api/call';
import { useLanguage } from '@/shared/i18n/useLanguage';
import { authApi } from '@/shared/session';
import { useUserKey } from '@/shared/userData';

import { type Change, pending, type TripDraft } from './trip';

/**
 * Análise do roteiro para a viagem, contando as mudanças ainda não aplicadas. A resposta leva a
 * viagem que a gerou: enquanto a próxima não chega, a tela segue coerente com a anterior.
 */
export function useAnalysis({ destination, items }: Itinerary, trip: TripDraft, changes: Change[]) {
  const lang = useLanguage();
  const { remove, add } = pending(changes);
  return useQuery({
    // Os passeios do roteiro entram na chave: mudou o roteiro, a análise é outra.
    queryKey: useUserKey('itinerary', 'analysis', destination.id, lang, trip, remove, add, items.map((i) => i.place.id)),
    queryFn: async () => {
      const query = { month: trip.month, days: trip.days, free_time: trip.freeTime, remove, add, lang };
      const params = { path: { destination_id: destination.id }, query };
      return { trip, ...(await call(authApi.GET('/v1/refine/itineraries/{destination_id}', { params }))) };
    },
    placeholderData: keepPreviousData,
  });
}
