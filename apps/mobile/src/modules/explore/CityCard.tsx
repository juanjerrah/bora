import type { Destination } from '@bora/api-client';
import { Pressable, StyleSheet, View } from 'react-native';

import { colors, radius, spacing, Text, type TintName } from '@bora/ui';

import { PlacePhoto } from '@/shared/PlacePhoto';

/** Card de cidade de "Populares": foto de capa (ou ilustração, sem foto), nome e "RJ · Praia e cidade". */
export function CityCard({ city, tint, onPress }: { city: Destination; tint: TintName; onPress: () => void }) {
  const detail = [city.region_code, city.tagline].filter(Boolean).join(' · ');
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={[city.name, detail].filter(Boolean).join(', ')}
      onPress={onPress}
      style={({ pressed }) => [styles.card, pressed && styles.pressed]}
    >
      <PlacePhoto photo={city.cover_photo ?? undefined} seed={city.id} tint={tint} style={styles.art} />
      <View style={styles.body}>
        <Text variant="bodyStrong" numberOfLines={1}>
          {city.name}
        </Text>
        <Text variant="caption" color="muted" numberOfLines={1}>
          {detail}
        </Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  card: {
    width: 148,
    height: 176,
    borderRadius: radius.xl,
    overflow: 'hidden',
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface,
  },
  pressed: { opacity: 0.85 },
  art: { flex: 1 },
  body: { paddingHorizontal: spacing.md, paddingVertical: 10, gap: spacing.xxs },
});
