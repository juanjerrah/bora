import type { Photo } from '@bora/api-client';
import { openBrowserAsync } from 'expo-web-browser';
import { useState } from 'react';
import { FlatList, Pressable, StyleSheet, useWindowDimensions, View } from 'react-native';

import { colors, radius, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { PlacePhoto } from '@/shared/PlacePhoto';

export const galleryHeight = 300;

type Props = { photos: Photo[]; seed: string; bottomInset: number };

/** Fotos de borda a borda, uma por vez, com o crédito e o link da licença (P-24). */
export function Gallery({ photos, seed, bottomInset }: Props) {
  const { t } = useTranslation();
  const { width } = useWindowDimensions();
  const [index, setIndex] = useState(0);
  if (!photos.length) return <PlacePhoto seed={seed} style={{ width, height: galleryHeight }} />;
  const current = photos[Math.min(index, photos.length - 1)]!;
  const credit = current.author
    ? t('place.credit', { author: current.author, license: current.license })
    : t('place.creditNoAuthor', { license: current.license });
  return (
    <View>
      <FlatList
        horizontal
        pagingEnabled
        data={photos}
        keyExtractor={(p) => p.id}
        showsHorizontalScrollIndicator={false}
        getItemLayout={(_, i) => ({ length: width, offset: width * i, index: i })}
        onScroll={(e) => setIndex(Math.round(e.nativeEvent.contentOffset.x / width))}
        scrollEventThrottle={64}
        renderItem={({ item, index: i }) => (
          <PlacePhoto
            photo={item}
            seed={seed}
            size="full"
            label={t('place.photoOf', { index: i + 1, total: photos.length })}
            style={{ width, height: galleryHeight }}
          />
        )}
      />
      <View style={[styles.overlay, { bottom: bottomInset + spacing.md }]} pointerEvents="box-none">
        <Pressable
          accessibilityRole="link"
          hitSlop={10}
          onPress={() => void openBrowserAsync(current.page_url)}
          style={[styles.pill, styles.credit]}
        >
          <Text variant="caption" numberOfLines={1} style={styles.text}>
            {credit}
          </Text>
        </Pressable>
        {photos.length > 1 ? (
          <View style={styles.pill} accessible={false}>
            <Text variant="caption" style={styles.text}>
              {Math.min(index, photos.length - 1) + 1}/{photos.length}
            </Text>
          </View>
        ) : null}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  overlay: { position: 'absolute', left: spacing.lg, right: spacing.lg, flexDirection: 'row', justifyContent: 'space-between', gap: spacing.md },
  pill: { paddingHorizontal: 10, paddingVertical: spacing.xs, borderRadius: radius.pill, backgroundColor: 'rgba(21, 32, 31, 0.62)' },
  credit: { flexShrink: 1 },
  text: { color: colors.onPrimary },
});
