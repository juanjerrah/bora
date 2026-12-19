import type { SwipeDecision, User } from '@bora/api-client';
import { create } from 'zustand';

import { ApiError, call } from '@/shared/api/call';
import { authApi, useSession } from '@/shared/session';
import { refreshUserData, trackWrites } from '@/shared/userData';

/** Uma decisão a enviar; null desfaz a anterior. */
type Change = { placeId: string; decision: SwipeDecision | null; user: User };

/** `offline` avisa na tela que há escolhas esperando a internet. */
export const useSwipeSync = create<{ offline: boolean }>(() => ({ offline: false }));

const retryMs = 4000;
const maxAttempts = 5;

// Uma por vez e na ordem: adicionar e desfazer o mesmo passeio não podem se cruzar no caminho.
const queue: Change[] = [];
let sending: Promise<void> | null = null;

/** Põe a decisão na fila de envio. O arrasto não espera a rede. */
export function sendSwipe(placeId: string, decision: SwipeDecision | null): Promise<void> {
  const { user } = useSession.getState();
  if (!user) return Promise.resolve();
  queue.push({ placeId, decision, user });
  if (!sending) {
    sending = run().finally(() => {
      sending = null;
    });
    trackWrites(sending);
  }
  return sending;
}

async function run() {
  let refused = false;
  for (let attempt = 1; queue.length; ) {
    const change = queue[0]!;
    try {
      if (belongsToSession(change)) await send(change);
    } catch (e) {
      const status = e instanceof ApiError ? e.status : 0;
      const offline = status === 0;
    useSwipeSync.setState({ offline });
      // Sem internet, espera o quanto for; erro do servidor tem limite, para não travar a fila.
      if (offline || ((status >= 500 || status === 401) && attempt < maxAttempts)) {
        if (!offline) attempt += 1;
        await new Promise((resolve) => setTimeout(resolve, retryMs));
        continue;
      }
      refused = true; // ex.: o passeio saiu do ar
    }
    attempt = 1;
    queue.shift();
  }
  useSwipeSync.setState({ offline: false });
  void refreshUserData('itinerary', ...(refused ? (['deck', 'swipe'] as const) : []));
}

/** Escolha feita sem conta segue para a conta em que a pessoa entrou; a de outra conta, não. */
function belongsToSession({ user }: Change) {
  const now = useSession.getState().user;
  return !!now && (now.id === user.id || user.anonymous);
}

function send({ placeId, decision }: Change) {
  const params = { path: { place_id: placeId } };
  return decision
    ? call(authApi.PUT('/v1/discover/swipes/{place_id}', { params, body: { decision } }))
    : call(authApi.DELETE('/v1/discover/swipes/{place_id}', { params }));
}
