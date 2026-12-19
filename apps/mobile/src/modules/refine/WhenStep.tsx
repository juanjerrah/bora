import type { Itinerary } from '@bora/api-client';
import { Pressable, StyleSheet, View } from 'react-native';

import { colors, Icon, type IconName, radius, spacing, Text } from '@bora/ui';

import { useDestination } from '@/shared/catalog';
import { useTranslation } from '@/shared/i18n';

import { maxDays, type TripDraft } from './trip';

const rows = [
  [1, 2, 3, 4],
  [5, 6, 7, 8],
  [9, 10, 11, 12],
];

type Props = { itinerary: Itinerary; trip: TripDraft; onChange: (over: Partial<TripDraft>) => void };

/** Passo 1: mês da viagem, com o clima dele, e número de dias (RF-40). */
export function WhenStep({ itinerary: { destination, items }, trip, onChange }: Props) {
  const { t } = useTranslation();
  const { data } = useDestination(destination.id);
  const climate = data?.climate.find((c) => c.month === trip.month);
  const cut = items.some((i) => (i.day ?? 0) > trip.days);
  return (
    <View style={styles.step}>
      <View style={styles.intro}>
        <Text variant="title" accessibilityRole="header">
          {t('refine.whenTitle')}
        </Text>
        <Text color="muted">{t('refine.whenHelp')}</Text>
      </View>

      <View style={styles.group}>
        <Text variant="bodyStrong">{t('refine.month')}</Text>
        <View style={styles.months} accessibilityRole="radiogroup">
          {rows.map((row) => (
            <View key={row[0]} style={styles.row}>
              {row.map((m) => (
                <Pressable
                  key={m}
                  accessibilityRole="radio"
                  accessibilityLabel={t(`months.${m}`)}
                  accessibilityState={{ checked: m === trip.month }}
                  onPress={() => onChange({ month: m })}
                  style={({ pressed }) => [styles.month, m === trip.month && styles.monthOn, pressed && styles.pressed]}
                >
                  <Text variant="bodyStrong" color={m === trip.month ? 'onPrimary' : 'ink'} style={styles.monthText}>
                    {t(`monthsShort.${m}`)}
                  </Text>
                </Pressable>
              ))}
            </View>
          ))}
        </View>
        {climate ? (
          <View style={styles.note}>
            <Icon name="sun" size={18} strokeWidth={2.2} color={colors.primary} />
            <Text variant="bodySmall" color="inkSecondary" style={styles.flex}>
              {t('refine.climate', {
                month: t(`months.${trip.month}`),
                min: climate.temp_min_c,
                max: climate.temp_max_c,
                text: climate.text,
              })}
            </Text>
          </View>
        ) : null}
      </View>

      <View style={styles.group}>
        <Text variant="bodyStrong">{t('refine.howMany', { place: destination.name })}</Text>
        <View style={styles.stepper}>
          <StepButton icon="minus" label={t('refine.less')} disabled={trip.days <= 1} onPress={() => onChange({ days: trip.days - 1 })} />
          <View style={styles.days} accessible accessibilityLiveRegion="polite" accessibilityLabel={t('itinerary.days', { count: trip.days })}>
            <Text variant="title">{trip.days}</Text>
            <Text variant="caption" color="muted">
              {t('refine.dayWord', { count: trip.days })}
            </Text>
          </View>
          <StepButton icon="plus" label={t('refine.more')} disabled={trip.days >= maxDays} onPress={() => onChange({ days: trip.days + 1 })} />
        </View>
        {cut ? (
          <Text variant="caption" color="danger">
            {t('refine.cut', { day: trip.days + 1 })}
          </Text>
        ) : null}
      </View>
    </View>
  );
}

function StepButton({ icon, label, disabled, onPress }: { icon: IconName; label: string; disabled: boolean; onPress: () => void }) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled }}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [styles.stepButton, pressed && styles.pressed, disabled && styles.disabled]}
    >
      <Icon name={icon} size={20} strokeWidth={2.4} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  step: { gap: spacing.xxl },
  intro: { gap: 6 },
  group: { gap: 10 },
  months: { gap: spacing.sm },
  row: { flexDirection: 'row', gap: spacing.sm },
  month: {
    flex: 1,
    height: 46,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.md,
    borderWidth: 1.5,
    borderColor: colors.border,
    backgroundColor: colors.surface,
  },
  monthOn: { borderColor: colors.primary, backgroundColor: colors.primary },
  monthText: { fontSize: 14 },
  pressed: { opacity: 0.7 },
  disabled: { opacity: 0.4 },
  note: { flexDirection: 'row', gap: spacing.sm, paddingVertical: spacing.md, paddingHorizontal: 14, borderRadius: radius.md, backgroundColor: colors.surfaceAlt },
  stepper: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', padding: spacing.sm, borderRadius: radius.lg, borderWidth: 1, borderColor: colors.border },
  days: { alignItems: 'center' },
  stepButton: { width: 48, height: 48, alignItems: 'center', justifyContent: 'center', borderRadius: radius.md, backgroundColor: colors.surfaceAlt },
});
