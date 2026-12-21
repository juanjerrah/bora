import type { Place } from '@bora/api-client';
import { useState } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import Animated, { type SharedValue, useAnimatedStyle } from 'react-native-reanimated';

import { Chip, colors, Icon, motion, radius, spacing, Text } from '@bora/ui';

import { formatDuration, googleRatingParts } from '@/shared/format';
import { useTranslation } from '@/shared/i18n';

import { DeckPhotos } from './DeckPhotos';

type Props = {
  place: Place;
  /** Posição na pilha: 0 é o card do topo. */
  depth: number;
  /** Quanto o card foi arrastado: mostra os carimbos ADICIONAR e PULAR. */
  x: SharedValue<number>;
  onDetails: () => void;
};

/** Um passeio no baralho (RF-22). Tocar nos lados da foto troca a foto. */
export function DeckCard({ place, depth, x, onDetails }: Props) {
  const { t, i18n } = useTranslation();
  const [index, setIndex] = useState(0);
  const photo = place.photos[index];
  const many = place.photos.length > 1;
  const add = useAnimatedStyle(() => ({ opacity: Math.min(Math.max(x.get() / motion.swipeThreshold, 0), 1) }));
  const skip = useAnimatedStyle(() => ({ opacity: Math.min(Math.max(-x.get() / motion.swipeThreshold, 0), 1) }));
  return (
    <View style={styles.card}>
      <View style={styles.photo}>
        <DeckPhotos photos={place.photos} index={index} seed={place.id} depth={depth} />
        {many ? (
          <View style={styles.sides}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={t('deck.previousPhoto')}
              disabled={index === 0}
              onPress={() => setIndex(index - 1)}
              style={styles.flex}
            />
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={t('deck.nextPhoto')}
              disabled={index === place.photos.length - 1}
              onPress={() => setIndex(index + 1)}
              style={styles.flex}
            />
          </View>
        ) : null}
        <View style={styles.top} pointerEvents="box-none">
          {many ? (
            <View style={styles.bars} pointerEvents="none">
              {place.photos.map((p, i) => (
                <View key={p.id} style={[styles.bar, i === index && styles.barOn]} />
              ))}
            </View>
          ) : null}
          <View style={styles.tags} pointerEvents="box-none">
            <View style={styles.kind} pointerEvents="none">
              <Text variant="label" numberOfLines={1}>
                {place.kind}
              </Text>
            </View>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`${t('deck.details')}: ${place.name}`}
              onPress={onDetails}
              style={({ pressed }) => [styles.details, pressed && styles.pressed]}
            >
              <Icon name="info" size={18} />
              <Text variant="label">{t('deck.details')}</Text>
            </Pressable>
          </View>
        </View>
        <Animated.View style={[styles.stamp, styles.addStamp, add]} pointerEvents="none" accessible={false}>
          <Text variant="heading" color="primary" style={styles.stampText}>
            {t('deck.addStamp')}
          </Text>
        </Animated.View>
        <Animated.View style={[styles.stamp, styles.skipStamp, skip]} pointerEvents="none" accessible={false}>
          <Text variant="heading" color="inkSecondary" style={styles.stampText}>
            {t('deck.skipStamp')}
          </Text>
        </Animated.View>
        {photo ? (
          <View style={styles.credit} pointerEvents="none">
            <Text variant="caption" numberOfLines={1} style={styles.creditText}>
              {photo.author ? t('place.credit', { author: photo.author, license: photo.license }) : t('place.creditNoAuthor', { license: photo.license })}
            </Text>
          </View>
        ) : null}
      </View>
      <View style={styles.text}>
        <Text variant="title" numberOfLines={2}>
          {place.name}
        </Text>
        {place.neighborhood ? (
          <View style={styles.where}>
            <Icon name="pin" size={16} color={colors.muted} />
            <Text variant="bodySmall" color="muted" numberOfLines={1} style={styles.flex}>
              {place.neighborhood}
            </Text>
          </View>
        ) : null}
        <Text variant="bodySmall" color="inkSecondary" numberOfLines={3}>
          {place.description}
        </Text>
        <View style={styles.chips}>
          <Chip icon="clock" label={place.full_day ? t('place.fullDay') : formatDuration(place.duration_min, place.duration_max)} />
          <Chip icon="sun" label={t(`bestTimes.${place.best_time}`)} />
          {place.google ? <Chip icon="star" label={t('place.google', googleRatingParts(place.google, i18n.language))} /> : null}
        </View>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  card: { flex: 1, borderRadius: radius.xxl, backgroundColor: colors.surface, overflow: 'hidden' },
  photo: { flex: 1, minHeight: 140, backgroundColor: colors.surfaceAlt },
  sides: { ...StyleSheet.absoluteFill, flexDirection: 'row' },
  top: { position: 'absolute', left: spacing.lg, right: spacing.md, top: spacing.md, gap: spacing.sm },
  bars: { flexDirection: 'row', gap: spacing.xs },
  bar: { flex: 1, height: 4, borderRadius: radius.pill, backgroundColor: 'rgba(255, 255, 255, 0.5)' },
  barOn: { backgroundColor: colors.surface },
  tags: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: spacing.sm },
  kind: { flexShrink: 1, height: 32, paddingHorizontal: spacing.md, borderRadius: radius.pill, backgroundColor: colors.surface, justifyContent: 'center' },
  details: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    height: 44,
    paddingLeft: 10,
    paddingRight: 14,
    borderRadius: radius.pill,
    backgroundColor: 'rgba(255, 255, 255, 0.92)',
  },
  pressed: { opacity: 0.7 },
  stamp: { position: 'absolute', top: 84, paddingHorizontal: 14, paddingVertical: 6, borderWidth: 3, borderRadius: radius.sm, backgroundColor: 'rgba(255, 255, 255, 0.9)' },
  addStamp: { left: 18, borderColor: colors.primary, transform: [{ rotate: '-10deg' }] },
  skipStamp: { right: 18, borderColor: colors.inkSecondary, transform: [{ rotate: '10deg' }] },
  stampText: { fontSize: 20, letterSpacing: 1 },
  credit: { position: 'absolute', left: spacing.md, bottom: spacing.sm, maxWidth: '80%', paddingHorizontal: spacing.sm, paddingVertical: spacing.xxs, borderRadius: radius.pill, backgroundColor: 'rgba(21, 32, 31, 0.5)' },
  creditText: { color: colors.onPrimary, fontSize: 11, lineHeight: 15 },
  text: { gap: spacing.sm, paddingHorizontal: spacing.xl, paddingTop: 18, paddingBottom: spacing.xl },
  where: { flexDirection: 'row', alignItems: 'center', gap: spacing.xs },
  chips: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm, marginTop: spacing.xs },
});
