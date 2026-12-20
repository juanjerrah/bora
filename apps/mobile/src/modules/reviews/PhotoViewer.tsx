import type { UserPhoto } from '@bora/api-client';
import { Image } from 'expo-image';
import { FlatList, Modal, Pressable, StyleSheet, useWindowDimensions, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { colors, hitTarget, Icon, spacing } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

import { photoUri } from './photos';

type Props = { photos: UserPhoto[]; index: number; author: string; onClose: () => void };

/** Fotos de uma avaliação em tela cheia, uma por vez. */
export function PhotoViewer({ photos, index, author, onClose }: Props) {
  const { t } = useTranslation();
  const { width, height } = useWindowDimensions();
  const insets = useSafeAreaInsets();
  return (
    <Modal animationType="fade" transparent statusBarTranslucent navigationBarTranslucent onRequestClose={onClose}>
      <View style={styles.screen} accessibilityViewIsModal>
        <FlatList
          horizontal
          pagingEnabled
          data={photos}
          keyExtractor={(p) => p.id}
          initialScrollIndex={index}
          showsHorizontalScrollIndicator={false}
          getItemLayout={(_, i) => ({ length: width, offset: width * i, index: i })}
          renderItem={({ item, index: i }) => (
            <Image
              source={{ uri: photoUri(item.url) }}
              placeholder={{ uri: photoUri(item.thumb_url) }}
              placeholderContentFit="contain"
              contentFit="contain"
              style={{ width, height }}
              accessible
              accessibilityLabel={t('reviews.photoBy', { index: i + 1, name: author })}
            />
          )}
        />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={t('reviews.close')}
          onPress={onClose}
          style={[styles.close, { top: insets.top + spacing.sm }]}
        >
          <Icon name="close" size={24} strokeWidth={2.4} color={colors.onPrimary} />
        </Pressable>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: '#000000' },
  close: {
    position: 'absolute',
    right: spacing.lg,
    width: hitTarget,
    height: hitTarget,
    borderRadius: hitTarget / 2,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: 'rgba(0, 0, 0, 0.5)',
  },
});
