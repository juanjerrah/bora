import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import * as Location from 'expo-location';
import { getCalendars, getLocales } from 'expo-localization';
import { Linking } from 'react-native';

import { usePreferences } from './preferences';

export type Position = { lat: number; lng: number };

/**
 * ask: ainda não pedimos ou dá para pedir de novo; blocked: só pelos ajustes do celular;
 * granted: liberada, com a posição quando o aparelho conseguiu uma.
 */
type State = { permission: 'ask' | 'blocked' | 'granted'; position?: Position; country?: string };

const key = ['location'];

const brazilZones =
  /^America\/(Noronha|Belem|Fortaleza|Recife|Araguaina|Maceio|Bahia|Sao_Paulo|Campo_Grande|Cuiaba|Santarem|Porto_Velho|Boa_Vista|Manaus|Eirunepe|Rio_Branco)$/;

/**
 * Palpite do país enquanto a localização não responde. Muita gente no Brasil usa o celular com a
 * região "Estados Unidos"; o fuso horário mostra que a pessoa está aqui.
 */
function deviceCountry(): string | undefined {
  if (brazilZones.test(getCalendars()[0]?.timeZone ?? '')) return 'BR';
  return getLocales()[0]?.regionCode?.toUpperCase() ?? undefined;
}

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

/**
 * Localização só com o app aberto, e só depois de a pessoa permitir (RF-11). Desligada nas
 * preferências, `state` fica vazio e nada é lido do aparelho (RF-63).
 */
export function useLocation() {
  const client = useQueryClient();
  const enabled = usePreferences((p) => p.location);
  const query = useQuery({
    queryKey: key,
    queryFn: read,
    enabled,
    // Sem posição, confere de novo a cada volta ao app: a pessoa pode ter liberado nos ajustes.
    staleTime: (q) => (q.state.data?.position ? 5 * 60_000 : 0),
    retry: false,
  });
  const allow = useMutation({
    mutationFn: async () => {
      const { granted, canAskAgain } = await Location.getForegroundPermissionsAsync();
      if (granted) return;
      if (!canAskAgain) await Linking.openSettings();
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
  const state = enabled ? query.data : undefined;
  return {
    enabled,
    checking: query.isPending,
    state,
    /** País de onde a pessoa está ou, sem localização, o palpite pelo aparelho. */
    country: state?.country ?? deviceCountry(),
    allow: () => allow.mutate(),
    allowing: allow.isPending,
    locate,
    retry: () => void query.refetch(),
  };
}
