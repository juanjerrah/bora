import type { Itinerary } from '@bora/api-client';
import { keepPreviousData, useMutation, useQuery } from '@tanstack/react-query';

import { call } from '@/shared/api/call';
import { useLanguage } from '@/shared/i18n/useLanguage';
import { storeItinerary, useItineraryKey } from '@/shared/itinerary';
import { authApi } from '@/shared/session';
import { refreshUserData, useUserKey } from '@/shared/userData';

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

/**
 * Aplicar ao roteiro: grava mês, dias, tempo livre e as mudanças (RF-47). onDone sai da tela antes
 * de o roteiro novo ser guardado, porque ele pode ter ficado vazio e a tela não existe sem passeios.
 */
export function useApplyTrip(destinationId: string, onDone: () => void) {
  const lang = useLanguage();
  const key = useItineraryKey(destinationId);
  return useMutation({
    scope: { id: `itinerary-${destinationId}` },
    mutationFn: ({ trip, changes }: { trip: TripDraft; changes: Change[] }) =>
      call(
        authApi.PUT('/v1/itinerary/itineraries/{destination_id}/trip', {
          params: { path: { destination_id: destinationId }, query: { lang } },
          body: {
            month: trip.month,
            days: trip.days,
            free_time: trip.freeTime,
            changes: changes.map((c) => ({ remove: c.remove?.id, add: c.add?.id })),
          },
        }),
      ),
    onSuccess: (itinerary, { changes }) => {
      onDone();
      storeItinerary(key, itinerary);
      if (changes.length) void refreshUserData('deck', 'swipe');
    },
  });
}
