import type { Rewards } from '@bora/api-client';
import { StyleSheet, View } from 'react-native';

import { colors, radius } from '@bora/ui';

import { useTranslation } from './i18n';

/** Barra do nível atual até o próximo. No último nível, cheia. */
export function LevelProgress({ rewards: { points, level } }: { rewards: Rewards }) {
  const { t } = useTranslation();
  const done = level.next === null ? 1 : (points - level.from) / (level.next - level.from);
  return (
    <View
      style={styles.track}
      accessible
      accessibilityRole="progressbar"
      accessibilityLabel={t('levels.progress')}
      accessibilityValue={{ min: 0, max: 100, now: Math.round(done * 100) }}
    >
      <View style={[styles.fill, { width: `${Math.round(done * 100)}%` }]} />
    </View>
  );
}

const styles = StyleSheet.create({
  track: { height: 8, borderRadius: radius.pill, overflow: 'hidden', backgroundColor: colors.border },
  fill: { height: 8, borderRadius: radius.pill, backgroundColor: colors.primary },
});
