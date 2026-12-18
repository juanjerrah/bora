import { StyleSheet, View } from 'react-native';

import { Icon, type IconName } from './Icon';
import { Text } from './Text';
import { colors, radius, spacing } from './tokens';

export type ChipProps = {
  label: string;
  icon?: IconName;
  tone?: 'neutral' | 'primary';
};

/** Etiqueta curta: duração, melhor horário, "Você está no Brasil". */
export function Chip({ label, icon, tone = 'neutral' }: ChipProps) {
  const isPrimary = tone === 'primary';
  return (
    <View style={[styles.base, isPrimary ? styles.primary : styles.neutral]}>
      {icon ? <Icon name={icon} size={15} strokeWidth={2.2} color={colors.primary} /> : null}
      <Text variant="label" style={{ color: isPrimary ? colors.primary : colors.ink }}>
        {label}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  base: {
    flexDirection: 'row',
    alignItems: 'center',
    alignSelf: 'flex-start',
    gap: 6,
    height: 32,
    paddingHorizontal: spacing.md,
    borderRadius: radius.pill,
  },
  neutral: { backgroundColor: colors.surfaceAlt },
  primary: { backgroundColor: colors.primarySoft },
});
