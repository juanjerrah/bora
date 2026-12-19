import { SignInOptions } from '@/modules/auth';
import { ItineraryListScreen, ItinerarySignInScreen } from '@/modules/itinerary';
import { useSession } from '@/shared/session';

/** Roteiros pedem conta (P-07). Os botões de entrar vêm do módulo auth, juntados aqui na raiz. */
export default function ItinerariesRoute() {
  const anonymous = useSession((s) => s.user?.anonymous ?? true);
  return anonymous ? <ItinerarySignInScreen signIn={<SignInOptions />} /> : <ItineraryListScreen />;
}
