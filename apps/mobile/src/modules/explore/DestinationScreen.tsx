import type { Place } from '@bora/api-client';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { ActivityIndicator, FlatList, Pressable, StyleSheet, View } from 'react-native';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import { Button, colors, radius, screenPadding, Skeleton, spacing, Text } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { useDestination } from '@/shared/catalog';
import { formatDuration } from '@/shared/format';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';
import { PlacePhoto } from '@/shared/PlacePhoto';

import { whereIs } from './links';
import { usePlaces } from './queries';

/** Cidade com os passeios publicados e a entrada do baralho. */
export function DestinationScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { id } = useLocalSearchParams<{ id: string }>();
  const city = useDestination(id);
  const places = usePlaces(id);
  const error = city.error ?? (places.data ? null : places.error);
  const retry = () => {
    if (city.isError) void city.refetch();
    if (places.isError) void places.refetch();
  };
  return (
    <SafeAreaView style={styles.safe} edges={['top']}>
      <View style={styles.bar}>
        <BackButton />
      </View>
      <FlatList
        data={error ? [] : places.data}
        keyExtractor={(p) => p.id}
        renderItem={({ item }) => (
          <PlaceRow place={item} onPress={() => router.push({ pathname: '/passeio/[id]', params: { id: item.id } })} />
        )}
        onEndReached={() => {
          if (places.hasNextPage && !places.isFetchingNextPage) void places.fetchNextPage();
        }}
        contentContainerStyle={styles.content}
        ListHeaderComponent={
          city.data && !error ? (
            <View style={styles.header}>
              <Text variant="display" accessibilityRole="header">
                {city.data.name}
              </Text>
              <Text color="muted">{[whereIs(city.data), city.data.tagline].filter(Boolean).join(' · ')}</Text>
              {city.data.places_count ? (
                <View style={styles.things}>
                  <Text variant="heading" accessibilityRole="header">
                    {t('destination.things')}
                  </Text>
                  <Text variant="caption" color="muted">
                    {t('destination.places', { count: city.data.places_count })}
                  </Text>
                </View>
              ) : null}
            </View>
          ) : undefined
        }
        ListEmptyComponent={
          error ? (
            <LoadError error={error} onRetry={retry} />
          ) : places.isPending ? (
            <View style={styles.skeleton}>
              <Skeleton height={92} />
              <Skeleton height={92} />
              <Skeleton height={92} />
            </View>
          ) : (
            // Só chega aqui a cidade carregada sob demanda: o baralho monta os passeios.
            <Text color="inkSecondary" style={styles.empty}>
              {t('destination.empty')}
            </Text>
          )
        }
        ListFooterComponent={places.isFetchingNextPage ? <ActivityIndicator color={colors.primary} /> : undefined}
      />
      {places.data && !error ? (
        <View style={[styles.footer, { paddingBottom: insets.bottom + spacing.md }]}>
          <Button
            label={t('deck.start')}
            icon="heart"
            size="lg"
            fullWidth
            onPress={() => router.push({ pathname: '/descobrir/[id]', params: { id } })}
          />
        </View>
      ) : null}
    </SafeAreaView>
  );
}

function PlaceRow({ place, onPress }: { place: Place; onPress: () => void }) {
  const { t } = useTranslation();
  const time = place.full_day ? t('place.fullDay') : formatDuration(place.duration_min, place.duration_max);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${place.name}, ${place.kind}, ${time}`}
      onPress={onPress}
      style={({ pressed }) => [styles.row, pressed && styles.pressed]}
    >
      <PlacePhoto photo={place.photos[0]} seed={place.id} style={styles.thumb} />
      <View style={styles.text}>
        <Text variant="bodyStrong" numberOfLines={1}>
          {place.name}
        </Text>
        <Text variant="caption" color="muted" numberOfLines={2}>
          {place.description}
        </Text>
        <Text variant="micro" color="primary" numberOfLines={1}>
          {place.kind} · {time}
        </Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.surface },
  bar: { paddingHorizontal: spacing.sm, paddingTop: spacing.sm },
  content: { paddingHorizontal: screenPadding, paddingBottom: spacing.xxxl },
  header: { gap: spacing.xs, marginTop: spacing.md },
  things: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'baseline', marginTop: spacing.lg, marginBottom: spacing.xs },
  footer: { paddingHorizontal: screenPadding, paddingTop: spacing.md, borderTopWidth: 1, borderTopColor: colors.border },
  empty: { marginTop: spacing.lg },
  skeleton: { gap: spacing.md, marginTop: spacing.lg },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    paddingVertical: spacing.md,
    borderBottomWidth: 1,
    borderBottomColor: colors.divider,
  },
  pressed: { opacity: 0.75 },
  thumb: { width: 84, height: 84, borderRadius: radius.lg },
  text: { flex: 1, gap: spacing.xxs },
});
