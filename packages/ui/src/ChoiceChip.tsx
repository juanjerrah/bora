import { Pressable, StyleSheet } from 'react-native';

import { Icon } from './Icon';
import { Text } from './Text';
import { colors, hitTarget, radius, spacing } from './tokens';

export type ChoiceChipProps = { label: string; selected: boolean; onPress: () => void };

/** Chip que liga e desliga, para escolher vários (interesses, filtros). */
export function ChoiceChip({ label, selected, onPress }: ChoiceChipProps) {
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityLabel={label}
      accessibilityState={{ checked: selected }}
      onPress={onPress}
      style={({ pressed }) => [styles.base, selected && styles.on, pressed && styles.pressed]}
    >
      {selected ? <Icon name="check" size={16} strokeWidth={3} color={colors.onPrimary} /> : null}
      <Text variant="bodyStrong" style={[styles.label, selected && styles.labelOn]}>
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    minHeight: hitTarget,
    paddingHorizontal: spacing.lg,
    borderRadius: radius.pill,
    borderWidth: 1.5,
    borderColor: colors.outline,
    backgroundColor: colors.surface,
  },
  on: { backgroundColor: colors.primary, borderColor: colors.primary },
  pressed: { opacity: 0.85 },
  label: { fontSize: 14 },
  labelOn: { color: colors.onPrimary },
});
