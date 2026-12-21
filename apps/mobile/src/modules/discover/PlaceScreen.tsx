import type { PlaceDetail, SwipeDecision } from '@bora/api-client';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { Linking, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Button, Chip, colors, Icon, type IconName, radius, screenPadding, Skeleton, spacing, Text } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { ApiError } from '@/shared/api/call';
import { usePlace } from '@/shared/catalog';
import { formatDuration, formatRating, googleRatingParts } from '@/shared/format';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';

import { decide, useDecision } from './deck';
import { Gallery, galleryHeight } from './Gallery';

const sheetOverlap = 28;

/** Detalhes do passeio (RF-24), com Pular e Adicionar. */
export function PlaceScreen() {
  const { t } = useTranslation();
  const insets = useSafeAreaInsets();
  const { id, from } = useLocalSearchParams<{ id: string; from?: string }>();
  const { data: place, error, refetch } = usePlace(id);
  return (
    <View style={styles.screen}>
      <ScrollView contentContainerStyle={styles.content}>
        <Gallery photos={place?.photos ?? []} seed={id} bottomInset={sheetOverlap} />
        <View style={styles.sheet}>
          {place ? (
            <>
              <View style={styles.chips}>
                {place.categories.map((c) => (
                  <Chip key={c} label={t(`interests.${c}`)} tone="primary" />
                ))}
              </View>
              <View style={styles.heading}>
                <Text variant="title" accessibilityRole="header">
                  {place.name}
                </Text>
                <View style={styles.where}>
                  <Icon name="pin" size={16} strokeWidth={2.2} color={colors.muted} />
                  <Text variant="bodySmall" color="muted" style={styles.flex}>
                    {[place.neighborhood, place.destination_name].filter(Boolean).join(', ')}
                  </Text>
                </View>
                <Rating place={place} />
                {place.google ? <GoogleRating google={place.google} /> : null}
              </View>
              <View style={styles.facts}>
                <Fact
                  icon="clock"
                  label={t('place.duration')}
                  value={place.full_day ? t('place.fullDay') : formatDuration(place.duration_min, place.duration_max)}
                />
                <Fact icon="sun" label={t('place.bestTime')} value={t(`bestTimes.${place.best_time}`)} />
              </View>
              <View style={styles.section}>
                <Text variant="subheading" accessibilityRole="header">
                  {t('place.about')}
                </Text>
                <Text color="inkSecondary">{place.about}</Text>
              </View>
              {place.tips.length ? (
                <View style={styles.section}>
                  <Text variant="subheading" accessibilityRole="header">
                    {t('place.tips')}
                  </Text>
                  {place.tips.map((tip, i) => (
                    <View key={tip} style={styles.tip}>
                      <View style={styles.number}>
                        <Text variant="micro" color="primary">
                          {i + 1}
                        </Text>
                      </View>
                      <Text color="inkSecondary" style={styles.flex}>
                        {tip}
                      </Text>
                    </View>
                  ))}
                </View>
              ) : null}
            </>
          ) : error instanceof ApiError && error.status === 404 ? (
            <Text variant="subheading" align="center" style={styles.gone}>
              {t('place.gone')}
            </Text>
          ) : error ? (
            <LoadError error={error} onRetry={() => void refetch()} />
          ) : (
            <View style={styles.section}>
              <Skeleton width={90} height={32} radius={radius.pill} />
              <Skeleton width="70%" height={28} />
              <Skeleton height={76} />
              <Skeleton height={90} />
            </View>
          )}
        </View>
      </ScrollView>
      <View style={[styles.back, { top: insets.top + spacing.sm }]}>
        <BackButton floating />
      </View>
      {place ? <Actions place={place} fromDeck={from === 'deck'} /> : null}
    </View>
  );
}

/** Nota e total, que abrem a lista de avaliações (RF-24). Sem nenhuma, o convite para ser a primeira. */
function Rating({ place: { id, rating_avg: average, rating_count: count } }: { place: PlaceDetail }) {
  const { t, i18n } = useTranslation();
  const router = useRouter();
  const rated = average !== null && count > 0;
  const total = t('place.ratings', { count });
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={rated ? `${formatRating(average, i18n.language)}, ${total}` : t('place.firstReview')}
      onPress={() => router.push({ pathname: '/avaliacoes/[id]', params: { id } })}
      style={({ pressed }) => [styles.rating, pressed && styles.pressed]}
    >
      <Icon name="star" size={18} filled={rated} color={colors.star} />
      {rated ? <Text variant="bodyStrong">{formatRating(average, i18n.language)}</Text> : null}
      <Text variant="bodySmall" color="muted">
        {rated ? total : t('place.firstReview')}
      </Text>
      <Icon name="chevronRight" size={16} color={colors.subtle} />
    </Pressable>
  );
}

/** A nota do Google Maps, à parte da nossa, abre o lugar lá. */
function GoogleRating({ google }: { google: NonNullable<PlaceDetail['google']> }) {
  const { t, i18n } = useTranslation();
  return (
    <Pressable
      accessibilityRole="link"
      onPress={() => void Linking.openURL(google.url).catch(() => undefined)}
      style={({ pressed }) => [styles.rating, pressed && styles.pressed]}
    >
      <Text variant="bodySmall" color="muted">
        {t('place.google', googleRatingParts(google, i18n.language))}
      </Text>
      <Icon name="chevronRight" size={16} color={colors.subtle} />
    </Pressable>
  );
}

/** Pular e Adicionar. Vindo do baralho, decidir volta para ele; senão, a tela mostra como ficou. */
function Actions({ place, fromDeck }: { place: PlaceDetail; fromDeck: boolean }) {
  const { t } = useTranslation();
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { data, isPending } = useDecision(place.id);
  const added = data?.decision === 'add';
  const choose = (decision: SwipeDecision, leave: boolean) => {
    decide(place, decision);
    if (leave && router.canGoBack()) router.back();
  };
  return (
    <View style={[styles.actions, { paddingBottom: insets.bottom + spacing.md }]}>
      {added ? (
        <>
          <Button label={t('deck.remove')} variant="secondary" size="lg" onPress={() => choose('skip', false)} />
          <View style={styles.flex}>
            <Button
              label={t('deck.added')}
              icon="check"
              size="lg"
              fullWidth
              onPress={() => router.push({ pathname: '/roteiro/[id]', params: { id: place.destination_id } })}
            />
          </View>
        </>
      ) : (
        <>
          <Button label={t('deck.skipShort')} icon="close" variant="secondary" size="lg" disabled={isPending} onPress={() => choose('skip', true)} />
          <View style={styles.flex}>
            <Button label={t('deck.add')} icon="heart" size="lg" fullWidth disabled={isPending} onPress={() => choose('add', fromDeck)} />
          </View>
        </>
      )}
    </View>
  );
}

function Fact({ icon, label, value }: { icon: IconName; label: string; value: string }) {
  return (
    <View style={styles.fact} accessible accessibilityLabel={`${label}: ${value}`}>
      <Icon name={icon} size={20} strokeWidth={2.2} color={colors.primary} />
      <View style={styles.flex}>
        <Text variant="caption" color="muted">
          {label}
        </Text>
        <Text variant="bodyStrong">{value}</Text>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  screen: { flex: 1, backgroundColor: colors.surface },
  content: { paddingBottom: spacing.xxxl },
  actions: {
    flexDirection: 'row',
    gap: 10,
    paddingHorizontal: screenPadding,
    paddingTop: 14,
    borderTopWidth: 1,
    borderTopColor: colors.border,
    backgroundColor: colors.surface,
  },
  back: { position: 'absolute', left: spacing.lg },
  sheet: {
    marginTop: -sheetOverlap,
    minHeight: galleryHeight,
    padding: screenPadding,
    paddingTop: spacing.xxl,
    gap: spacing.xl,
    borderTopLeftRadius: radius.xxl,
    borderTopRightRadius: radius.xxl,
    backgroundColor: colors.surface,
  },
  chips: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: spacing.sm },
  rating: { flexDirection: 'row', alignItems: 'center', alignSelf: 'flex-start', gap: spacing.xs, minHeight: 44 },
  pressed: { opacity: 0.6 },
  heading: { gap: spacing.xs },
  where: { flexDirection: 'row', alignItems: 'center', gap: spacing.xs },
  facts: { flexDirection: 'row', gap: spacing.md },
  fact: {
    flex: 1,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    padding: 14,
    borderRadius: radius.lg,
    backgroundColor: colors.surfaceAlt,
  },
  section: { gap: spacing.md },
  tip: { flexDirection: 'row', gap: spacing.md },
  number: { width: 24, height: 24, borderRadius: 12, alignItems: 'center', justifyContent: 'center', backgroundColor: colors.primarySoft },
  gone: { marginTop: spacing.xxxl },
});
