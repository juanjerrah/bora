import { call } from '@/shared/api/call';
import { queryClient } from '@/shared/api/queryClient';
import { authApi, signOut } from '@/shared/session';

/** Exclui a conta no servidor e só então sai dela no aparelho (RF-64). */
export async function deleteAccount() {
  await call(authApi.DELETE('/v1/identity/me'));
  await signOut();
  queryClient.removeQueries({ queryKey: ['me'] });
}
