import { useQuery } from '@tanstack/react-query';

import { call } from './api/call';
import { authApi, useSession } from './session';
import { useUserKey } from './userData';

/** A nota que a pessoa deu a cada passeio, por id. Sem conta, vazio. */
export function useMyRatings(): Record<string, number> {
  const hasAccount = useSession((s) => !!s.user && !s.user.anonymous);
  const { data } = useQuery({
    queryKey: useUserKey('reviews', 'ratings'),
    queryFn: () => call(authApi.GET('/v1/reviews/mine')),
    enabled: hasAccount,
  });
  return Object.fromEntries((data?.reviews ?? []).map((r) => [r.place_id, r.rating]));
}
