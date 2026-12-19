import type { FreeTime } from '@bora/api-client';
import { Pressable, StyleSheet, View } from 'react-native';

import { colors, radius, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

import { freeTimes } from './trip';

/** Passo 2: tempo livre por dia (RF-41). */
export function FreeTimeStep({ value, onChange }: { value: FreeTime; onChange: (v: FreeTime) => void }) {
  const { t } = useTranslation();
  return (
    <View style={styles.step}>
      <View style={styles.intro}>
        <Text variant="title" accessibilityRole="header">
          {t('refine.timeTitle')}
        </Text>
        <Text color="muted">{t('refine.timeHelp')}</Text>
      </View>
      <View style={styles.list} accessibilityRole="radiogroup">
        {freeTimes.map((time) => {
          const on = time === value;
          const label = t(`freeTimes.${time}`);
          const hint = t(`refine.timeHints.${time}`);
          return (
            <Pressable
              key={time}
              accessibilityRole="radio"
              accessibilityLabel={`${label}. ${hint}`}
              accessibilityState={{ checked: on }}
              onPress={() => onChange(time)}
              style={({ pressed }) => [styles.option, on && styles.optionOn, pressed && styles.pressed]}
            >
              <View style={[styles.ring, on && styles.ringOn]} />
              <View style={styles.flex}>
                <Text variant="subheading">{label}</Text>
                <Text variant="caption" color="muted">
                  {hint}
                </Text>
              </View>
            </Pressable>
          );
        })}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1, gap: spacing.xxs },
  step: { gap: 22 },
  intro: { gap: 6 },
  list: { gap: 10 },
  option: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 14,
    padding: spacing.lg,
    borderRadius: radius.lg,
    borderWidth: 2,
    borderColor: colors.border,
    backgroundColor: colors.surface,
  },
  optionOn: { borderColor: colors.primary, backgroundColor: colors.infoSurface },
  pressed: { opacity: 0.8 },
  ring: { width: 22, height: 22, borderRadius: 11, borderWidth: 2, borderColor: colors.outline, backgroundColor: colors.surface },
  ringOn: { borderWidth: 7, borderColor: colors.primary },
});
