import type { Destination } from '@bora/api-client';
import { Pressable, StyleSheet, View } from 'react-native';

import { colors, Icon, radius, spacing, Text, tintFor, tints } from '@bora/ui';

import { whereIs } from './links';

type Props = { destination: Destination; rank?: number; onPress: () => void };

/** Linha de cidade: posição, selo com a sigla, nome e onde fica. */
export function DestinationRow({ destination: d, rank, onPress }: Props) {
  const where = whereIs(d);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={[rank, d.name, where].filter(Boolean).join(', ')}
      onPress={onPress}
      style={({ pressed }) => [styles.row, pressed && styles.pressed]}
    >
      {rank ? (
        <Text variant="bodyStrong" color="muted" style={styles.rank}>
          {rank}
        </Text>
      ) : null}
      <View style={[styles.badge, { backgroundColor: tints[tintFor(d.id)].tint }]}>
        <Text variant="micro">{d.code || d.name.slice(0, 3).toUpperCase()}</Text>
      </View>
      <View style={styles.flex}>
        <Text variant="bodyStrong" numberOfLines={1}>
          {d.name}
        </Text>
        <Text variant="caption" color="muted" numberOfLines={1}>
          {where}
        </Text>
      </View>
      <Icon name="chevronRight" size={20} color={colors.subtle} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    minHeight: 66,
    borderBottomWidth: 1,
    borderBottomColor: colors.divider,
  },
  pressed: { opacity: 0.7 },
  rank: { width: 22, textAlign: 'center' },
  badge: { width: 46, height: 46, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center' },
});
