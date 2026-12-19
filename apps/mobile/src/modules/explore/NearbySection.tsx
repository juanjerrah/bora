import type { NearbyPlace } from '@bora/api-client';
import { useRouter } from 'expo-router';
import { Pressable, ScrollView, StyleSheet, View } from 'react-native';

import { Button, colors, radius, screenPadding, Skeleton, spacing, Text } from '@bora/ui';

import { formatDistance } from '@/shared/format';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';
import { PlacePhoto } from '@/shared/PlacePhoto';
import type { Position } from '@/shared/useLocation';

import { useNearby } from './queries';

/** "Perto de você": passeios por distância em linha reta, com o tempo estimado (RF-12, P-03). */
export function NearbySection({ position, onRetry }: { position?: Position; onRetry: () => void }) {
  const { t } = useTranslation();
  const router = useRouter();
  const nearby = useNearby(position);
  return (
    <View style={styles.section}>
      <View>
        <Text variant="heading" accessibilityRole="header">
          {t('explore.nearTitle')}
        </Text>
        <Text variant="caption" color="muted">
          {t('explore.nearHelp')}
        </Text>
      </View>
      {!position ? (
        <View style={styles.notice}>
          <Text color="muted">{t('explore.nearFailed')}</Text>
          <Button label={t('common.retry')} variant="secondary" onPress={onRetry} />
        </View>
      ) : nearby.isPending ? (
        <Skeleton height={84} radius={radius.lg} />
      ) : nearby.isError ? (
        <LoadError error={nearby.error} onRetry={() => void nearby.refetch()} />
      ) : !nearby.data.length ? (
        <Text color="muted">{t('explore.nearEmpty')}</Text>
      ) : (
        <ScrollView horizontal showsHorizontalScrollIndicator={false} style={styles.bleed} contentContainerStyle={styles.cards}>
          {nearby.data.map((p) => (
            <NearbyCard key={p.id} place={p} onPress={() => router.push({ pathname: '/passeio/[id]', params: { id: p.id } })} />
          ))}
        </ScrollView>
      )}
    </View>
  );
}

function NearbyCard({ place, onPress }: { place: NearbyPlace; onPress: () => void }) {
  const { t, i18n } = useTranslation();
  const travel = t(place.travel_mode === 'walk' ? 'place.walk' : 'place.car', { minutes: place.travel_minutes });
  const distance = `${formatDistance(place.distance_m, i18n.language)} · ${travel}`;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${place.name}, ${place.kind}, ${distance}`}
      onPress={onPress}
      style={({ pressed }) => [styles.card, pressed && styles.pressed]}
    >
      <PlacePhoto photo={place.photos[0]} seed={place.id} style={styles.thumb} />
      <View style={styles.text}>
        <Text variant="bodyStrong" numberOfLines={1}>
          {place.name}
        </Text>
        <Text variant="caption" color="muted" numberOfLines={1}>
          {place.kind}
        </Text>
        <Text variant="micro" color="primary" numberOfLines={1}>
          {distance}
        </Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  section: { gap: spacing.md },
  notice: { gap: spacing.md, alignItems: 'flex-start' },
  bleed: { marginHorizontal: -screenPadding },
  cards: { paddingHorizontal: screenPadding, gap: spacing.md },
  card: {
    width: 236,
    height: 84,
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    padding: 10,
    borderRadius: radius.lg,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface,
  },
  pressed: { opacity: 0.85 },
  thumb: { width: 62, height: 62, borderRadius: radius.md },
  text: { flex: 1, gap: spacing.xxs },
});
