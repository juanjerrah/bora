import { useLocalSearchParams, useRouter } from 'expo-router';
import { useRef, useState } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { Button, colors, EmptyState, hitTarget, Icon, type IconName, radius, shadows, Skeleton, spacing, Text } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { useDestination } from '@/shared/catalog';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';

import { decide, type LocalDeck, remaining, undoLast, useDeck, useRestart } from './deck';
import { Preparing } from './Preparing';
import { SwipeStack, type SwipeStackHandle } from './SwipeStack';
import { useSwipeSync } from './swipeQueue';

/** Descobrir: o baralho de passeios de um destino (RF-20 a RF-23). */
export function DeckScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { id } = useLocalSearchParams<{ id: string }>();
  const city = useDestination(id);
  const deck = useDeck(id);
  const offline = useSwipeSync((s) => s.offline);
  const stack = useRef<SwipeStackHandle>(null);
  // O último desfeito: o card dele volta pelo lado por onde saiu.
  const [undone, setUndone] = useState<{ placeId: string; decision: 'add' | 'skip' }>();

  const data = deck.data;
  const last = data?.history.at(-1);
  const openItinerary = () => router.push({ pathname: '/roteiro/[id]', params: { id } });
  const undo = () => {
    if (!last) return;
    setUndone({ placeId: last.place.id, decision: last.decision });
    undoLast(id, last);
  };

  return (
    <SafeAreaView style={styles.safe} edges={['top', 'bottom']}>
      <View style={styles.bar}>
        <BackButton />
        <View style={styles.heading}>
          <Text variant="heading" accessibilityRole="header" numberOfLines={1}>
            {city.data?.name ?? ' '}
          </Text>
          <Text variant="caption" color="muted" numberOfLines={1}>
            {city.data?.country_name ?? ' '}
          </Text>
        </View>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={t('deck.itinerary', { count: data?.added ?? 0 })}
          onPress={openItinerary}
          style={({ pressed }) => [styles.itinerary, pressed && styles.pressed]}
        >
          <Icon name="map" size={22} color={colors.primary} />
          {data?.added ? (
            <View style={styles.badge}>
              <Text variant="micro" style={styles.badgeText}>
                {data.added}
              </Text>
            </View>
          ) : null}
        </Pressable>
      </View>

      {data?.total ? (
        <View style={styles.progress}>
          <View style={styles.track} accessible={false}>
            <View style={[styles.fill, { width: `${Math.round((data.seen / data.total) * 100)}%` }]} />
          </View>
          <Text variant="label" color="muted">
            {t('deck.counter', { current: Math.min(data.seen + 1, data.total), total: data.total })}
          </Text>
        </View>
      ) : null}
      {offline ? (
        <Text variant="caption" color="danger" align="center" accessibilityRole="alert" style={styles.offline}>
          {t('deck.saving')}
        </Text>
      ) : null}

      <View style={styles.body}>
        {data?.places.length ? (
          <SwipeStack
            ref={stack}
            places={data.places}
            returning={undone}
            onDecide={(place, decision) => {
              setUndone(undefined);
              decide(place, decision);
            }}
            onDetails={(place) => router.push({ pathname: '/passeio/[id]', params: { id: place.id, from: 'deck' } })}
          />
        ) : data?.loading ? (
          <Preparing loading={data.loading} destinationId={id} city={city.data?.name} started={data.total > 0} />
        ) : data && !remaining(data) ? (
          <Done deck={data} destinationId={id} onItinerary={openItinerary} />
        ) : deck.error ? (
          <LoadError error={deck.error} onRetry={() => void deck.refetch()} />
        ) : (
          <Skeleton height={420} radius={radius.xxl} />
        )}
      </View>

      <View style={styles.actions}>
        <RoundButton icon="close" label={t('deck.skip')} disabled={!data?.places.length} onPress={() => stack.current?.swipe('skip')} />
        <RoundButton icon="undo" label={t('deck.undo')} small disabled={!last} onPress={undo} />
        <RoundButton icon="heart" label={t('deck.add')} primary disabled={!data?.places.length} onPress={() => stack.current?.swipe('add')} />
      </View>
      <View style={styles.hints} accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
        <Text variant="label" color="muted">
          {t('deck.hintSkip')}
        </Text>
        <Text variant="label" color="muted">
          {t('deck.hintAdd')}
        </Text>
      </View>
    </SafeAreaView>
  );
}

function Done({ deck, destinationId, onItinerary }: { deck: LocalDeck; destinationId: string; onItinerary: () => void }) {
  const { t } = useTranslation();
  const restart = useRestart(destinationId);
  return (
    <EmptyState
      icon="check"
      title={t('deck.doneTitle')}
      message={`${t('deck.doneSeen', { count: deck.total })} · ${t('deck.doneAdded', { count: deck.added })}`}
      action={
        <View style={styles.doneActions}>
          <Button label={t('deck.seeItinerary')} size="lg" fullWidth onPress={onItinerary} />
          {deck.skipped ? <Button label={t('deck.restart')} variant="ghost" loading={restart.isPending} onPress={() => restart.mutate()} /> : null}
          {restart.error ? <LoadError error={restart.error} onRetry={() => restart.mutate()} /> : null}
        </View>
      }
    />
  );
}

type RoundButtonProps = { icon: IconName; label: string; primary?: boolean; small?: boolean; disabled?: boolean; onPress: () => void };

function RoundButton({ icon, label, primary, small, disabled, onPress }: RoundButtonProps) {
  const color = primary ? colors.onPrimary : small ? colors.muted : colors.inkSecondary;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: !!disabled }}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [styles.round, small && styles.small, primary && styles.primary, disabled && styles.disabled, pressed && styles.pressed]}
    >
      <Icon name={icon} size={small ? 20 : 28} strokeWidth={small ? 2 : 2.4} color={color} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.surface },
  bar: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: spacing.sm, paddingHorizontal: spacing.lg, paddingTop: spacing.sm },
  heading: { flex: 1, alignItems: 'center' },
  itinerary: { width: hitTarget, height: hitTarget, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center', backgroundColor: colors.primarySoft },
  badge: {
    position: 'absolute',
    top: -6,
    right: -6,
    minWidth: 22,
    height: 22,
    paddingHorizontal: 5,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.pill,
    borderWidth: 2,
    borderColor: colors.surface,
    backgroundColor: colors.primary,
  },
  badgeText: { color: colors.onPrimary },
  progress: { flexDirection: 'row', alignItems: 'center', gap: spacing.md, paddingHorizontal: spacing.xl, paddingTop: spacing.md },
  track: { flex: 1, height: 6, borderRadius: radius.pill, backgroundColor: colors.divider, overflow: 'hidden' },
  fill: { height: 6, borderRadius: radius.pill, backgroundColor: colors.primary },
  offline: { paddingHorizontal: spacing.xl, paddingTop: spacing.sm },
  body: { flex: 1, justifyContent: 'center', paddingHorizontal: spacing.xl, paddingTop: spacing.lg, paddingBottom: spacing.xxxl },
  doneActions: { gap: spacing.sm },
  actions: { flexDirection: 'row', alignItems: 'center', justifyContent: 'center', gap: spacing.xxl },
  round: {
    width: 68,
    height: 68,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.pill,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface,
    boxShadow: shadows.soft,
  },
  small: { width: 48, height: 48, boxShadow: 'none' },
  primary: { borderWidth: 0, backgroundColor: colors.primary, boxShadow: shadows.primary },
  disabled: { opacity: 0.4 },
  pressed: { opacity: 0.7 },
  hints: { flexDirection: 'row', justifyContent: 'center', gap: spacing.xxl, paddingTop: spacing.lg, paddingBottom: spacing.md },
});
