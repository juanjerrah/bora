import type { ReportReason, Review, ReviewDraft, ReviewPage } from '@bora/api-client';
import { type InfiniteData, keepPreviousData, useInfiniteQuery, useMutation, useQuery } from '@tanstack/react-query';

import { call } from '@/shared/api/call';
import { queryClient } from '@/shared/api/queryClient';
import { rewardsQuery } from '@/shared/rewards';
import { authApi, useSession } from '@/shared/session';
import { refreshUserData, userKey, useUserKey } from '@/shared/userData';

export const filters = ['all', 'photos', 'five', 'critical'] as const;
export type Filter = (typeof filters)[number];

const pageSize = 20;

export const useHasAccount = () => useSession((s) => !!s.user && !s.user.anonymous);

/** Avaliações de um passeio, em páginas (RF-53). */
export function useReviews(placeId: string, filter: Filter) {
  return useInfiniteQuery({
    queryKey: useUserKey('reviews', 'place', placeId, filter),
    initialPageParam: 0,
    placeholderData: keepPreviousData, // ao trocar o filtro, o resumo continua na tela
    queryFn: ({ pageParam }) =>
      call(
        authApi.GET('/v1/reviews/places/{place_id}', {
          params: { path: { place_id: placeId }, query: { filter, limit: pageSize, offset: pageParam } },
        }),
      ),
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, p) => n + p.reviews.length, 0);
      return last.reviews.length && loaded < last.total ? loaded : undefined;
    },
  });
}

/** A avaliação da pessoa sobre o passeio, mesmo em análise. Sem conta, nem pergunta. */
export function useMyReview(placeId: string) {
  return useQuery({
    queryKey: useUserKey('reviews', 'mine', placeId),
    queryFn: () => call(authApi.GET('/v1/reviews/places/{place_id}/mine', { params: { path: { place_id: placeId } } })),
    enabled: useHasAccount(),
  });
}

/** A nota do passeio chega ao catálogo por um evento, que leva um instante. */
function refreshAfterChange() {
  setTimeout(() => void queryClient.invalidateQueries({ queryKey: ['place'] }), 3000);
  return refreshUserData('reviews', 'rewards');
}

/** Os pontos não podem impedir a avaliação: sem eles, a tela só não os mostra. */
const rewardsNow = (staleTime: number) => queryClient.fetchQuery({ ...rewardsQuery(), staleTime }).catch(() => undefined);

/** Publica ou edita, e devolve também os pontos de antes e de depois. */
export function useSaveReview(placeId: string) {
  return useMutation({
    mutationFn: async (body: ReviewDraft) => {
      const before = await rewardsNow(Infinity);
      const review = await call(authApi.PUT('/v1/reviews/places/{place_id}/mine', { params: { path: { place_id: placeId } }, body }));
      queryClient.setQueryData(userKey('reviews', 'mine', placeId), { review });
      return { review, before, after: await rewardsNow(0) };
    },
    onSuccess: () => void refreshAfterChange(),
  });
}

export function useDeleteReview(placeId: string) {
  return useMutation({
    mutationFn: () => call(authApi.DELETE('/v1/reviews/places/{place_id}/mine', { params: { path: { place_id: placeId } } })),
    onSuccess: refreshAfterChange,
  });
}

/** Marca ou desmarca "Útil". A tela muda na hora; se a API recusar, volta ao que ela diz. */
export function useHelpful(placeId: string) {
  const key = useUserKey('reviews', 'place', placeId);
  return useMutation({
    scope: { id: `helpful-${placeId}` },
    mutationFn: ({ id, helpful }: Review) => {
      const params = { path: { id } };
      return call(helpful ? authApi.DELETE('/v1/reviews/{id}/helpful', { params }) : authApi.PUT('/v1/reviews/{id}/helpful', { params }));
    },
    onMutate: async ({ id }) => {
      await queryClient.cancelQueries({ queryKey: key });
      const flip = (r: Review): Review =>
        r.id === id ? { ...r, helpful: !r.helpful, helpful_count: r.helpful_count + (r.helpful ? -1 : 1) } : r;
      queryClient.setQueriesData<InfiniteData<ReviewPage>>({ queryKey: key }, (d) =>
        d && { ...d, pages: d.pages.map((p) => ({ ...p, reviews: p.reviews.map(flip) })) },
      );
    },
    onError: () => queryClient.invalidateQueries({ queryKey: key }),
  });
}

export function useReport() {
  return useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: ReportReason }) =>
      call(authApi.PUT('/v1/reviews/{id}/report', { params: { path: { id } }, body: { reason } })),
    // Com denúncias suficientes, a avaliação já saiu do ar.
    onSuccess: () => refreshUserData('reviews'),
  });
}
