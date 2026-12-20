import type { Badge, Rewards } from '@bora/api-client';
import { StyleSheet, View } from 'react-native';

import { colors, Icon, type IconName, radius, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { LevelProgress } from '@/shared/LevelProgress';

/** "Rumo ao nível 4" e os números da pessoa (RF-60, RF-61). */
export function LevelCard({ rewards }: { rewards: Rewards }) {
  const { t } = useTranslation();
  const { points, level, stats } = rewards;
  return (
    <>
      <View style={styles.level}>
        <View style={styles.between}>
          <Text variant="subheading">
            {level.next === null ? t('levels.topTitle') : t('levels.toward', { level: level.number + 1 })}
          </Text>
          <Text variant="label" color="primary">
            {level.next === null ? t('levels.points', { count: points }) : `${points} / ${level.next}`}
          </Text>
        </View>
        <LevelProgress rewards={rewards} />
        <Text variant="caption" color="inkSecondary">
          {t('levels.help')}
        </Text>
      </View>
      <View style={styles.stats}>
        <Stat value={stats.reviews} label={t('profile.statReviews', { count: stats.reviews })} />
        <Stat value={stats.itinerary_places} label={t('profile.statPlaces', { count: stats.itinerary_places })} />
        <Stat value={stats.countries} label={t('profile.statCountries', { count: stats.countries })} />
      </View>
    </>
  );
}

function Stat({ value, label }: { value: number; label: string }) {
  return (
    <View style={styles.stat} accessible accessibilityLabel={`${value} ${label}`}>
      <Text variant="title">{value}</Text>
      <Text variant="caption" color="muted" align="center">
        {label}
      </Text>
    </View>
  );
}

const icons: Record<Badge['id'], IconName> = { first_match: 'heart', ready_itinerary: 'map', sunset_hunter: 'sunset', backpacker: 'globe' };

/** Conquistas, com quanto falta para cada uma (RF-62). */
export function Badges({ badges }: { badges: Badge[] }) {
  const { t } = useTranslation();
  return (
    <View style={styles.section}>
      <View style={styles.between}>
        <Text variant="heading" accessibilityRole="header">
          {t('profile.badges')}
        </Text>
        <Text variant="label" color="muted">
          {t('profile.badgeCount', { count: badges.filter((b) => b.earned_at).length, total: badges.length })}
        </Text>
      </View>
      <View style={styles.badges}>
        {badges.map((b) => {
          const earned = !!b.earned_at;
          const state = earned ? t('badges.earned') : `${b.progress} / ${b.target}`;
          const name = t(`badges.${b.id}.name`);
          const how = t(`badges.${b.id}.how`);
          return (
            <View key={b.id} style={[styles.badge, earned && styles.badgeOn]} accessible accessibilityLabel={`${name}. ${how}. ${state}`}>
              <View style={[styles.badgeIcon, earned && styles.badgeIconOn]}>
                <Icon name={icons[b.id]} size={22} color={earned ? colors.onPrimary : colors.subtle} />
              </View>
              <Text variant="bodyStrong">{name}</Text>
              <Text variant="caption" color="muted" style={styles.how}>
                {how}
              </Text>
              <Text variant="micro" color={earned ? 'primary' : 'muted'}>
                {state}
              </Text>
            </View>
          );
        })}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  section: { gap: spacing.md },
  between: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', gap: spacing.md },
  level: {
    gap: spacing.md,
    padding: spacing.lg,
    borderRadius: radius.xl,
    borderWidth: 1,
    borderColor: colors.infoBorder,
    backgroundColor: colors.infoSurface,
  },
  stats: { flexDirection: 'row', gap: 10 },
  stat: { flex: 1, alignItems: 'center', paddingVertical: 14, paddingHorizontal: spacing.xs, borderRadius: radius.lg, backgroundColor: colors.surfaceAlt },
  badges: { flexDirection: 'row', flexWrap: 'wrap', gap: 10 },
  badge: { flexBasis: '46%', flexGrow: 1, gap: spacing.xs, padding: 14, borderRadius: radius.lg, borderWidth: 1, borderColor: colors.border },
  badgeOn: { borderColor: colors.infoBorder, backgroundColor: colors.infoSurface },
  badgeIcon: {
    width: 42,
    height: 42,
    borderRadius: 21,
    marginBottom: spacing.xs,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.surfaceAlt,
  },
  badgeIconOn: { backgroundColor: colors.primary },
  how: { flexGrow: 1 },
});
