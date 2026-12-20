import type { ReactNode } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';

import { colors, Icon, type IconName, radius, spacing, Text } from '@bora/ui';

type Props = { icon: IconName; label: string; value?: string; danger?: boolean; right?: ReactNode; onPress?: () => void };

/** Linha de Preferências e Conta: ícone, nome e, à direita, o valor, um controle ou a seta. */
export function Row({ icon, label, value, danger, right, onPress }: Props) {
  const color = danger ? colors.danger : colors.primary;
  const content = (
    <>
      <View style={[styles.icon, danger && styles.iconDanger]}>
        <Icon name={icon} size={20} color={color} />
      </View>
      <Text variant="bodyStrong" color={danger ? 'danger' : 'ink'} style={styles.label}>
        {label}
      </Text>
      {value ? <Text color="muted">{value}</Text> : null}
      {right ?? (onPress ? <Icon name="chevronRight" size={20} color={colors.subtle} /> : null)}
    </>
  );
  if (!onPress) return <View style={styles.row}>{content}</View>;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={value ? `${label}: ${value}` : label}
      onPress={onPress}
      style={({ pressed }) => [styles.row, pressed && styles.pressed]}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    minHeight: 60,
    paddingVertical: spacing.sm,
    borderBottomWidth: 1,
    borderBottomColor: colors.divider,
  },
  pressed: { opacity: 0.6 },
  icon: { width: 38, height: 38, borderRadius: radius.sm, alignItems: 'center', justifyContent: 'center', backgroundColor: colors.primarySoft },
  iconDanger: { backgroundColor: colors.dangerSurface },
  label: { flex: 1 },
});
