import type { Review } from '@bora/api-client';
import { Image } from 'expo-image';
import { useState } from 'react';
import { Pressable, ScrollView, StyleSheet, View } from 'react-native';

import { Button, colors, hitTarget, Icon, radius, spacing, Stars, Text, tintFor, tints } from '@bora/ui';

import { timeAgo } from '@/shared/format';
import { useTranslation } from '@/shared/i18n';

import { photoUri } from './photos';
import { PhotoViewer } from './PhotoViewer';
import { isGood } from './tags';

type Props = { review: Review; onHelpful: () => void; onReport: () => void; onEdit: () => void; onDelete: () => void };

/** Uma avaliação. Na própria, editar e excluir; nas dos outros, "Útil" e denunciar (RF-53, P-13). */
export function ReviewCard({ review, onHelpful, onReport, onEdit, onDelete }: Props) {
  const { t } = useTranslation();
  const [open, setOpen] = useState<number>();
  const { key, count } = timeAgo(review.created_at);
  const name = review.author || t('reviews.someone');
  const good = isGood(review.rating);
  return (
    <View style={styles.card}>
      <View style={styles.top}>
        <View style={[styles.avatar, { backgroundColor: tints[tintFor(review.id)].tint }]} accessible={false}>
          <Text variant="subheading">{name.slice(0, 1).toUpperCase()}</Text>
        </View>
        <View style={styles.flex}>
          <Text variant="bodyStrong">{review.mine ? t('reviews.you', { name }) : name}</Text>
          <Text variant="caption" color="muted">
            {t(key, { count })}
          </Text>
        </View>
        <Stars value={review.rating} label={t('reviews.starsOf', { count: review.rating })} />
      </View>
      {review.status !== 'published' ? (
        <Text variant="label" color="danger">
          {t(`reviews.status.${review.status}`)}
        </Text>
      ) : null}
      {review.tags.length ? (
        <View style={styles.tags}>
          {review.tags.map((tag) => (
            <Text key={tag} variant="micro" color={good ? 'primary' : 'danger'} style={[styles.tag, good ? styles.good : styles.bad]}>
              {t(`reviews.tags.${tag}`)}
            </Text>
          ))}
        </View>
      ) : null}
      {review.text ? <Text color="inkSecondary">{review.text}</Text> : null}
      {review.photos.length ? (
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.photos}>
          {review.photos.map((p, i) => (
            <Pressable
              key={p.id}
              accessibilityRole="imagebutton"
              accessibilityLabel={t('reviews.photoBy', { index: i + 1, name })}
              onPress={() => setOpen(i)}
            >
              <Image source={{ uri: photoUri(p.thumb_url) }} style={styles.photo} contentFit="cover" transition={200} recyclingKey={p.id} />
            </Pressable>
          ))}
        </ScrollView>
      ) : null}
      <View style={styles.actions}>
        {review.mine ? (
          <>
            <Button label={t('reviews.edit')} variant="ghost" onPress={onEdit} />
            <Button label={t('reviews.delete')} variant="ghost" onPress={onDelete} />
          </>
        ) : (
          <>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={t('reviews.helpful', { count: review.helpful_count })}
              accessibilityState={{ selected: review.helpful }}
              onPress={onHelpful}
              style={({ pressed }) => [styles.helpful, review.helpful && styles.helpfulOn, pressed && styles.dim]}
            >
              <Icon name="thumbsUp" size={17} color={review.helpful ? colors.primary : colors.muted} />
              <Text variant="label" color={review.helpful ? 'primary' : 'muted'}>
                {t('reviews.helpful', { count: review.helpful_count })}
              </Text>
            </Pressable>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={t('reviews.reportOf', { name })}
              onPress={onReport}
              style={({ pressed }) => [styles.report, pressed && styles.dim]}
            >
              <Icon name="flag" size={17} color={colors.muted} />
              <Text variant="label" color="muted">
                {t('reviews.report')}
              </Text>
            </Pressable>
          </>
        )}
      </View>
      {open !== undefined ? <PhotoViewer photos={review.photos} index={open} author={name} onClose={() => setOpen(undefined)} /> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  card: { gap: spacing.md, paddingVertical: spacing.xl, borderBottomWidth: 1, borderBottomColor: colors.divider },
  top: { flexDirection: 'row', alignItems: 'center', gap: spacing.md },
  avatar: { width: 42, height: 42, borderRadius: 21, alignItems: 'center', justifyContent: 'center' },
  tags: { flexDirection: 'row', flexWrap: 'wrap', gap: 6 },
  tag: { paddingHorizontal: 10, paddingVertical: 5, borderRadius: radius.pill, overflow: 'hidden' },
  good: { backgroundColor: colors.primarySoft },
  bad: { backgroundColor: colors.dangerSoft },
  photos: { gap: spacing.sm },
  photo: { width: 84, height: 84, borderRadius: radius.md, backgroundColor: colors.surfaceAlt },
  actions: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  helpful: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    minHeight: hitTarget,
    paddingHorizontal: 14,
    borderRadius: radius.pill,
    borderWidth: 1,
    borderColor: colors.outline,
  },
  helpfulOn: { borderColor: colors.primary, backgroundColor: colors.primarySoft },
  report: { flexDirection: 'row', alignItems: 'center', gap: 6, minHeight: hitTarget, paddingLeft: spacing.md },
  dim: { opacity: 0.6 },
});
