import type { PlaceDetail } from '@bora/api-client';
import { useRouter } from 'expo-router';
import { ScrollView, StyleSheet, View } from 'react-native';

import { Button, colors, Icon, radius, screenPadding, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { LevelProgress } from '@/shared/LevelProgress';

import type { Published } from './RateScreen';

type Props = Published & { place: PlaceDetail; fromItinerary: boolean; onClose: () => void };

/** Depois de publicar: agradece e mostra quanto a avaliação valeu (RF-60). */
export function PublishedView({ place, review, before, after, fromItinerary, onClose }: Props) {
  const { t } = useTranslation();
  const router = useRouter();
  const live = review.status === 'published';
  const gained = before && after ? after.points - before.points : 0;
  const levelUp = !!before && !!after && after.level.number > before.level.number;
  return (
    <ScrollView contentContainerStyle={styles.content}>
      <View style={styles.badge}>
        <Icon name={live ? 'check' : 'clock'} size={36} strokeWidth={2.6} color={colors.primary} />
      </View>
      <View style={styles.copy}>
        <Text variant="title" align="center" accessibilityRole="header" accessibilityLiveRegion="polite">
          {t(live ? 'reviews.doneTitle' : 'reviews.heldTitle')}
        </Text>
        <Text color="muted" align="center">
          {t(live ? 'reviews.doneMessage' : 'reviews.heldMessage', { place: place.name })}
        </Text>
      </View>
      {live && after ? (
        <View style={styles.points}>
          <View style={styles.between}>
            <Text variant="heading" color="primary">
              {gained > 0 ? t('reviews.gained', { count: gained }) : t('levels.points', { count: after.points })}
            </Text>
            {after.level.next !== null ? (
              <Text variant="label" color="muted">
                {after.points} / {after.level.next}
              </Text>
            ) : null}
          </View>
          <LevelProgress rewards={after} />
          <Text variant="bodySmall" color="inkSecondary">
            {levelUp ? `${t('levels.reached', { level: after.level.number, name: t(`levels.names.${after.level.number}`) })} ` : ''}
            {review.photos.length ? '' : `${t('levels.photosWorthMore')} `}
            {after.level.next !== null ? t('levels.missing', { count: after.level.next - after.points, level: after.level.number + 1 }) : t('levels.top')}
          </Text>
        </View>
      ) : null}
      <View style={styles.actions}>
        <Button label={t(fromItinerary ? 'reviews.backToItinerary' : 'reviews.finish')} size="lg" fullWidth onPress={onClose} />
        <Button
          label={t('reviews.seeAll')}
          variant="ghost"
          onPress={() => router.dismissTo({ pathname: '/avaliacoes/[id]', params: { id: place.id } })}
        />
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  content: { flexGrow: 1, justifyContent: 'center', gap: spacing.xxl, padding: screenPadding },
  badge: {
    alignSelf: 'center',
    width: 84,
    height: 84,
    borderRadius: radius.pill,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.primarySoft,
  },
  copy: { gap: spacing.sm },
  points: { gap: spacing.md, padding: spacing.lg, borderRadius: radius.xl, backgroundColor: colors.infoSurface },
  between: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  actions: { gap: spacing.sm, alignItems: 'center' },
});
