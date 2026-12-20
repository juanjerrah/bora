import { MyItineraries } from '@/modules/itinerary';
import { ProfileScreen } from '@/modules/profile';

/** O perfil mostra os roteiros, que são de outro módulo: os dois se juntam aqui na raiz. */
export default function ProfileRoute() {
  return <ProfileScreen itineraries={<MyItineraries />} />;
}
