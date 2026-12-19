import type { ItinerarySummary } from '@bora/api-client';
import { useRouter } from 'expo-router';
import { Pressable, StyleSheet, View } from 'react-native';

import { Button, colors, EmptyState, Icon, radius, Skeleton, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';
import { PlacePhoto } from '@/shared/PlacePhoto';
import { Screen } from '@/shared/Screen';

import { useItineraries } from './queries';

/** Roteiros da pessoa, um por destino (P-05). */
export function ItineraryListScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { data, error, refetch } = useItineraries();
  return (
    <Screen>
      <Text variant="display" accessibilityRole="header">
        {t('itinerary.title')}
      </Text>
      {data?.length ? (
        data.map((it) => (
          <ItineraryCard key={it.id} itinerary={it} onPress={() => router.push({ pathname: '/roteiro/[id]', params: { id: it.destination.id } })} />
        ))
      ) : data ? (
        <EmptyState
          icon="map"
          title={t('itinerary.emptyTitle')}
          message={t('itinerary.emptyMessage')}
          action={<Button label={t('itinerary.emptyAction')} size="lg" fullWidth onPress={() => router.navigate('/')} />}
        />
      ) : error ? (
        <LoadError error={error} onRetry={() => void refetch()} />
      ) : (
        <>
          <Skeleton height={96} radius={radius.lg} />
          <Skeleton height={96} radius={radius.lg} />
        </>
      )}
    </Screen>
  );
}

function ItineraryCard({ itinerary: it, onPress }: { itinerary: ItinerarySummary; onPress: () => void }) {
  const { t } = useTranslation();
  const size = `${t('destination.places', { count: it.places_count })} · ${t('itinerary.days', { count: it.days })}`;
  const state = it.unscheduled_count ? t('itinerary.unscheduledCount', { count: it.unscheduled_count }) : t('itinerary.allScheduled');
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${it.destination.name}, ${size}, ${state}`}
      onPress={onPress}
      style={({ pressed }) => [styles.card, pressed && styles.pressed]}
    >
      <PlacePhoto photo={it.destination.cover_photo ?? undefined} seed={it.destination.id} style={styles.thumb} />
      <View style={styles.text}>
        <Text variant="subheading" numberOfLines={1}>
          {it.destination.name}
        </Text>
        <Text variant="caption" color="muted">
          {size}
        </Text>
        <Text variant="micro" color={it.unscheduled_count ? 'danger' : 'primary'}>
          {state}
        </Text>
      </View>
      <Icon name="chevronRight" size={20} color={colors.subtle} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  card: { flexDirection: 'row', alignItems: 'center', gap: spacing.md, padding: spacing.md, borderRadius: radius.lg, borderWidth: 1, borderColor: colors.border },
  pressed: { opacity: 0.75 },
  thumb: { width: 72, height: 72, borderRadius: radius.md },
  text: { flex: 1, gap: spacing.xxs },
});
