import { queryClient } from './api/queryClient';
import { useSession } from './session';

/**
 * Leituras que dependem de quem usa o app (baralho, roteiro, avaliações). A chave leva o id da conta, para
 * uma nunca ver os dados da outra, e a área, para um módulo avisar o outro sem importá-lo.
 */
export type UserArea = 'deck' | 'swipe' | 'itinerary' | 'reviews' | 'rewards';

export const userKey = (area: UserArea, ...rest: unknown[]) => ['me', area, useSession.getState().user?.id, ...rest];

/** userKey para usar em componentes: muda junto com a conta. */
export function useUserKey(area: UserArea, ...rest: unknown[]) {
  useSession((s) => s.user?.id);
  return userKey(area, ...rest);
}

/** Recarrega o que está na tela e marca o resto como velho. Sem área, vale para tudo. */
export function refreshUserData(...areas: UserArea[]) {
  const keys = areas.length ? areas.map((a) => ['me', a]) : [['me']];
  return Promise.all(keys.map((queryKey) => queryClient.invalidateQueries({ queryKey })));
}

let writes: Promise<unknown> | null = null;

/** Registra o envio em andamento, para as leituras esperarem por ele. */
export function trackWrites(sending: Promise<unknown>) {
  writes = sending;
  void sending.finally(() => {
    if (writes === sending) writes = null;
  });
}

/** Espera o que falta enviar, por um tempo. Devolve false se ainda sobrou algo na fila. */
export async function writesSettled(timeoutMs = 3000): Promise<boolean> {
  if (!writes) return true;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<false>((resolve) => {
    timer = setTimeout(() => resolve(false), timeoutMs);
  });
  const settled = await Promise.race([writes.then(() => true), late]);
  clearTimeout(timer);
  return settled;
}

/**
 * Ao entrar numa conta que já existia, a API move o que a pessoa escolheu sem conta por um
 * evento, que leva um instante. Recarrega depois dele (P-07).
 */
export function watchAccountMerge() {
  return useSession.subscribe(({ user }, { user: before }) => {
    if (!before?.anonymous || !user || user.anonymous || user.id === before.id) return;
    for (const ms of [1500, 5000]) setTimeout(() => void refreshUserData(), ms);
  });
}
