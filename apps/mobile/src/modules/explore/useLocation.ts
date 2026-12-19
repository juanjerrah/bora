import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import * as Location from 'expo-location';
import { getLocales } from 'expo-localization';
import { Linking } from 'react-native';

export type Position = { lat: number; lng: number };

/**
 * ask: ainda não pedimos ou dá para pedir de novo; blocked: só pelos ajustes do celular;
 * granted: liberada, com a posição quando o aparelho conseguiu uma.
 */
type State = { permission: 'ask' | 'blocked' | 'granted'; position?: Position; country?: string };

const key = ['location'];

async function read(): Promise<State> {
  const { granted, canAskAgain } = await Location.getForegroundPermissionsAsync();
  if (!granted) return { permission: canAskAgain ? 'ask' : 'blocked' };
  const found =
    (await Location.getLastKnownPositionAsync({ maxAge: 10 * 60_000, requiredAccuracy: 1000 }).catch(() => null)) ??
    (await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced }).catch(() => null));
  if (!found) return { permission: 'granted' }; // GPS desligado ou sem sinal
  const { latitude, longitude } = found.coords;
  const address = await Location.reverseGeocodeAsync({ latitude, longitude }).catch(() => []);
  return {
    permission: 'granted',
    position: { lat: latitude, lng: longitude },
    country: address[0]?.isoCountryCode?.toUpperCase() || undefined,
  };
}

/** Localização só com o app aberto, e só depois de a pessoa permitir (RF-11). */
export function useLocation() {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: key,
    queryFn: read,
    // Sem posição, confere de novo a cada volta ao app: a pessoa pode ter liberado nos ajustes.
    staleTime: (q) => (q.state.data?.position ? 5 * 60_000 : 0),
    retry: false,
  });
  const allow = useMutation({
    mutationFn: async () => {
      if (query.data?.permission === 'blocked') await Linking.openSettings();
      else await Location.requestForegroundPermissionsAsync();
    },
    onSettled: () => client.invalidateQueries({ queryKey: key }),
  });
  return {
    checking: query.isPending,
    state: query.data,
    /** País de onde a pessoa está ou, sem localização, o da região do aparelho. */
    country: query.data?.country ?? getLocales()[0]?.regionCode?.toUpperCase() ?? undefined,
    allow: () => allow.mutate(),
    allowing: allow.isPending,
    retry: () => void query.refetch(),
  };
}
