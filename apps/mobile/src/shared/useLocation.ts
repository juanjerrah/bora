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

/** A última posição conhecida, se ainda serve, ou uma nova. Vazio com GPS desligado ou sem sinal. */
async function findPosition(lastKnown: Location.LocationLastKnownOptions): Promise<Position | undefined> {
  const found =
    (await Location.getLastKnownPositionAsync(lastKnown).catch(() => null)) ??
    (await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced }).catch(() => null));
  return found ? { lat: found.coords.latitude, lng: found.coords.longitude } : undefined;
}

async function read(): Promise<State> {
  const { granted, canAskAgain } = await Location.getForegroundPermissionsAsync();
  if (!granted) return { permission: canAskAgain ? 'ask' : 'blocked' };
  const position = await findPosition({ maxAge: 10 * 60_000, requiredAccuracy: 1000 });
  if (!position) return { permission: 'granted' };
  const address = await Location.reverseGeocodeAsync({ latitude: position.lat, longitude: position.lng }).catch(() => []);
  return {
    permission: 'granted',
    position,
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
  /** Onde a pessoa está agora, pedindo a permissão se ainda der. Recusar o pedido devolve 'ask'. */
  const locate = async (): Promise<State> => {
    const before = await Location.getForegroundPermissionsAsync();
    if (!before.granted) {
      if (!before.canAskAgain) return { permission: 'blocked' };
      const { granted } = await Location.requestForegroundPermissionsAsync();
      // Quem usa a permissão na tela não precisa esperar o GPS responder.
      if (granted) client.setQueryData<State>(key, { permission: 'granted' });
      void client.invalidateQueries({ queryKey: key });
      if (!granted) return { permission: 'ask' };
    }
    return { permission: 'granted', position: await findPosition({ maxAge: 30_000, requiredAccuracy: 100 }) };
  };
  return {
    checking: query.isPending,
    state: query.data,
    /** País de onde a pessoa está ou, sem localização, o da região do aparelho. */
    country: query.data?.country ?? getLocales()[0]?.regionCode?.toUpperCase() ?? undefined,
    allow: () => allow.mutate(),
    allowing: allow.isPending,
    locate,
    retry: () => void query.refetch(),
  };
}
