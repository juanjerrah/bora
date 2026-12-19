import { Stack } from 'expo-router';

import { colors } from '@bora/ui';

import { SignInOptions } from '@/modules/auth';
import { ItinerarySignInScreen } from '@/modules/itinerary';
import { useSession } from '@/shared/session';

/** Meu roteiro e o mapa pedem conta (P-07): sem ela, o convite ao login entra no lugar. */
export default function ItineraryLayout() {
  const anonymous = useSession((s) => s.user?.anonymous ?? true);
  if (anonymous) return <ItinerarySignInScreen signIn={<SignInOptions />} />;
  return <Stack screenOptions={{ headerShown: false, contentStyle: { backgroundColor: colors.surface } }} />;
}
