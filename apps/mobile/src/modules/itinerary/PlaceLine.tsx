import type { Place } from '@bora/api-client';
import type { ReactNode } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';

import { colors, radius, spacing, Text } from '@bora/ui';

import { formatDuration } from '@/shared/format';
import { useTranslation } from '@/shared/i18n';
import { PlacePhoto } from '@/shared/PlacePhoto';

type Props = { place: Place; dashed?: boolean; onPress: () => void; children: ReactNode; footer?: ReactNode };

/** Passeio no roteiro: foto, nome, bairro e duração; à direita, a ação; embaixo, `footer`. */
export function PlaceLine({ place, dashed, onPress, children, footer }: Props) {
  const { t } = useTranslation();
  const time = place.full_day ? t('place.fullDay') : formatDuration(place.duration_min, place.duration_max);
  const about = [place.neighborhood, time].filter(Boolean).join(' · ');
  return (
    <View style={[styles.box, dashed && styles.dashed]}>
      <View style={styles.row}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`${place.name}, ${about}`}
          onPress={onPress}
          style={({ pressed }) => [styles.main, pressed && styles.pressed]}
        >
          <PlacePhoto photo={place.photos[0]} seed={place.id} style={styles.thumb} />
          <View style={styles.text}>
            <Text variant="bodyStrong" numberOfLines={1}>
              {place.name}
            </Text>
            <Text variant="caption" color="muted" numberOfLines={1}>
              {about}
            </Text>
          </View>
        </Pressable>
        {children}
      </View>
      {footer}
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', alignItems: 'center' },
  box: { borderRadius: radius.lg, borderWidth: 1, borderColor: colors.border, backgroundColor: colors.surface },
  dashed: { borderWidth: 1.5, borderStyle: 'dashed', borderColor: '#C9D3D1' },
  main: { flex: 1, flexDirection: 'row', alignItems: 'center', gap: spacing.md, padding: 10 },
  pressed: { opacity: 0.7 },
  thumb: { width: 52, height: 52, borderRadius: radius.md },
  text: { flex: 1, gap: spacing.xxs },
});
