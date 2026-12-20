import type { PlaceDetail, Review, ReviewTag, Rewards } from '@bora/api-client';
import { useQuery } from '@tanstack/react-query';
import { Image } from 'expo-image';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { ActivityIndicator, KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { Button, ChoiceChip, colors, hitTarget, Icon, radius, screenPadding, Skeleton, spacing, Text, TextField } from '@bora/ui';

import { errorKey } from '@/shared/api/call';
import { usePlace } from '@/shared/catalog';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';
import { PlacePhoto } from '@/shared/PlacePhoto';
import { rewardsQuery } from '@/shared/rewards';

import { maxPhotos } from './photos';
import { PublishedView } from './PublishedView';
import { useMyReview, useSaveReview } from './queries';
import { isGood, tagsFor } from './tags';
import { type FormPhoto, usePhotoUploads } from './usePhotoUploads';

const maxText = 500;

export type Published = { review: Review; before?: Rewards; after?: Rewards };

/** Avaliar passeio, ou editar a avaliação que já existe (RF-51). */
export function RateScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { id, from } = useLocalSearchParams<{ id: string; from?: string }>();
  const place = usePlace(id);
  const mine = useMyReview(id);
  // Os pontos de antes, para a tela final mostrar quanto a avaliação valeu.
  useQuery(rewardsQuery());
  const [published, setPublished] = useState<Published>();
  const close = () => (router.canGoBack() ? router.back() : router.replace('/'));
  const error = (!place.data && place.error) || (!mine.data && mine.error);

  return (
    <SafeAreaView style={styles.safe}>
      {published && place.data ? (
        <PublishedView place={place.data} {...published} fromItinerary={from === 'roteiro'} onClose={close} />
      ) : (
        <>
          <View style={styles.bar}>
            <Pressable accessibilityRole="button" accessibilityLabel={t('reviews.close')} onPress={close} style={styles.close}>
              <Icon name="close" size={22} strokeWidth={2.2} />
            </Pressable>
            <Text variant="heading" accessibilityRole="header">
              {t(mine.data?.review ? 'reviews.editTitle' : 'reviews.rateTitle')}
            </Text>
          </View>
          {place.data && mine.data ? (
            <RateForm place={place.data} mine={mine.data.review} onLater={close} onPublished={setPublished} />
          ) : error ? (
            <View style={styles.content}>
              <LoadError error={error} onRetry={() => void Promise.all([place.refetch(), mine.refetch()])} />
            </View>
          ) : (
            <View style={styles.content}>
              <Skeleton height={76} radius={radius.lg} />
              <Skeleton height={120} radius={radius.lg} />
            </View>
          )}
        </>
      )}
    </SafeAreaView>
  );
}

type FormProps = { place: PlaceDetail; mine: Review | null; onLater: () => void; onPublished: (p: Published) => void };

function RateForm({ place, mine, onLater, onPublished }: FormProps) {
  const { t } = useTranslation();
  const [rating, setRating] = useState(mine?.rating ?? 0);
  const [tags, setTags] = useState<ReviewTag[]>(mine?.tags ?? []);
  const [text, setText] = useState(mine?.text ?? '');
  const { photos, error: photoError, add, retry, remove } = usePhotoUploads(mine?.photos ?? []);
  const save = useSaveReview(place.id);

  const rate = (n: number) => {
    if (isGood(n) !== isGood(rating)) setTags([]); // cada lado tem as suas etiquetas
    setRating(n);
  };
  const sending = photos.some((p) => p.state === 'sending');
  const failed = photos.some((p) => p.state === 'failed');
  const publish = () =>
    save.mutate(
      { rating, tags, text, photo_ids: photos.flatMap((p) => p.id ?? []) },
      { onSuccess: onPublished },
    );
  const status = photoError ?? (save.error ? errorKey(save.error) : undefined);

  return (
    <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === 'ios' ? 'padding' : 'height'}>
      <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
        <View style={styles.place}>
          <PlacePhoto photo={place.photos[0]} seed={place.id} style={styles.thumb} />
          <View style={styles.flex}>
            <Text variant="subheading" numberOfLines={2}>
              {place.name}
            </Text>
            <Text variant="caption" color="muted" numberOfLines={1}>
              {[place.neighborhood, place.destination_name].filter(Boolean).join(', ')}
            </Text>
          </View>
        </View>

        <View style={styles.rating}>
          <Text variant="title" accessibilityRole="header">
            {t('reviews.how')}
          </Text>
          <View style={styles.stars} accessibilityRole="radiogroup">
            {[1, 2, 3, 4, 5].map((n) => (
              <Pressable
                key={n}
                accessibilityRole="radio"
                accessibilityLabel={t('reviews.starsOf', { count: n })}
                accessibilityState={{ checked: n === rating }}
                onPress={() => rate(n)}
                style={styles.star}
              >
                <Icon name="star" size={38} strokeWidth={1.6} filled={n <= rating} color={n <= rating ? colors.star : colors.subtle} />
              </Pressable>
            ))}
          </View>
          <Text variant="bodyStrong" color={rating ? 'ink' : 'muted'} accessibilityLiveRegion="polite">
            {t(`reviews.words.${rating}`)}
          </Text>
        </View>

        {rating ? (
          <View style={styles.section}>
            <Text variant="subheading" accessibilityRole="header">
              {t(isGood(rating) ? 'reviews.whatWasGood' : 'reviews.whatWasBad')}
            </Text>
            <View style={styles.wrap}>
              {tagsFor(rating).map((tag) => {
                const on = tags.includes(tag);
                return (
                  <ChoiceChip
                    key={tag}
                    label={t(`reviews.tags.${tag}`)}
                    selected={on}
                    onPress={() => setTags(on ? tags.filter((x) => x !== tag) : [...tags, tag])}
                  />
                );
              })}
            </View>
          </View>
        ) : null}

        <View style={styles.section}>
          <TextField
            label={t('reviews.text')}
            placeholder={t('reviews.textPlaceholder')}
            value={text}
            onChangeText={setText}
            maxLength={maxText}
            multiline
          />
          <Text variant="caption" color="muted" align="right">
            {text.length} / {maxText}
          </Text>
        </View>

        <View style={styles.section}>
          <View style={styles.between}>
            <Text variant="subheading" accessibilityRole="header">
              {t('reviews.photos')}
            </Text>
            <Text variant="caption" color="muted">
              {t('reviews.photoCount', { count: photos.length, max: maxPhotos })}
            </Text>
          </View>
          <View style={styles.wrap}>
            {photos.map((p, i) => (
              <PhotoTile key={p.key} photo={p} index={i + 1} onRetry={() => void retry(p)} onRemove={() => remove(p.key)} />
            ))}
            {photos.length < maxPhotos ? (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel={t('reviews.addPhotos')}
                onPress={() => void add()}
                style={({ pressed }) => [styles.tile, styles.add, pressed && styles.dim]}
              >
                <Icon name="camera" size={24} color={colors.primary} />
                <Text variant="micro" color="primary">
                  {t('reviews.add')}
                </Text>
              </Pressable>
            ) : null}
          </View>
          {failed ? (
            <Text variant="caption" color="danger">
              {t('reviews.photoFailed')}
            </Text>
          ) : null}
        </View>

        <View style={styles.note}>
          <Icon name="info" size={18} color={colors.primary} />
          <Text variant="caption" color="inkSecondary" style={styles.flex}>
            {t('reviews.note')}
          </Text>
        </View>
      </ScrollView>
      <View style={styles.footer}>
        {status ? (
          <Text variant="label" color="danger" accessibilityRole="alert" accessibilityLiveRegion="assertive">
            {t(status)}
          </Text>
        ) : null}
        <View style={styles.buttons}>
          <Button label={t(mine ? 'common.cancel' : 'reviews.later')} variant="secondary" size="lg" onPress={onLater} />
          <View style={styles.flex}>
            <Button
              label={t(sending ? 'reviews.sendingPhotos' : mine ? 'reviews.saveEdit' : 'reviews.publish')}
              size="lg"
              fullWidth
              disabled={!rating || sending || failed}
              loading={save.isPending}
              onPress={publish}
            />
          </View>
        </View>
      </View>
    </KeyboardAvoidingView>
  );
}

type TileProps = { photo: FormPhoto; index: number; onRetry: () => void; onRemove: () => void };

function PhotoTile({ photo, index, onRetry, onRemove }: TileProps) {
  const { t } = useTranslation();
  return (
    <View style={styles.tile}>
      <Image source={{ uri: photo.uri }} style={styles.image} contentFit="cover" accessible accessibilityLabel={t('reviews.photo', { index })} />
      {photo.state === 'sending' ? (
        <View style={styles.cover}>
          <ActivityIndicator color={colors.onPrimary} accessibilityLabel={t('reviews.sendingPhotos')} />
        </View>
      ) : photo.state === 'failed' ? (
        <Pressable accessibilityRole="button" accessibilityLabel={t('reviews.retryPhoto', { index })} onPress={onRetry} style={styles.cover}>
          <Icon name="undo" size={24} color={colors.onPrimary} />
        </Pressable>
      ) : null}
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={t('reviews.removePhoto', { index })}
        hitSlop={8}
        onPress={onRemove}
        style={styles.remove}
      >
        <Icon name="close" size={14} strokeWidth={3} color={colors.onPrimary} />
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  safe: { flex: 1, backgroundColor: colors.surface },
  bar: { flexDirection: 'row', alignItems: 'center', gap: spacing.xs, paddingHorizontal: spacing.sm, paddingVertical: spacing.sm },
  close: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center' },
  content: { gap: spacing.xxl, paddingHorizontal: screenPadding, paddingTop: spacing.sm, paddingBottom: spacing.xxl },
  place: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    padding: spacing.md,
    borderRadius: radius.lg,
    backgroundColor: colors.surfaceAlt,
  },
  thumb: { width: 52, height: 52, borderRadius: radius.md },
  rating: { alignItems: 'center', gap: spacing.sm },
  stars: { flexDirection: 'row' },
  star: { width: 54, height: 54, alignItems: 'center', justifyContent: 'center' },
  section: { gap: spacing.md },
  wrap: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
  between: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  tile: { width: 76, height: 76, borderRadius: radius.md },
  image: { flex: 1, borderRadius: radius.md, backgroundColor: colors.surfaceAlt },
  add: { alignItems: 'center', justifyContent: 'center', gap: spacing.xxs, borderWidth: 1.5, borderStyle: 'dashed', borderColor: colors.outline },
  cover: {
    ...StyleSheet.absoluteFill,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.md,
    backgroundColor: 'rgba(21, 32, 31, 0.5)',
  },
  remove: {
    position: 'absolute',
    top: -6,
    right: -6,
    width: 26,
    height: 26,
    borderRadius: 13,
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 2,
    borderColor: colors.surface,
    backgroundColor: colors.inkSecondary,
  },
  dim: { opacity: 0.7 },
  note: { flexDirection: 'row', gap: spacing.sm, padding: spacing.md, borderRadius: radius.md, backgroundColor: colors.infoSurface },
  footer: { gap: spacing.sm, paddingHorizontal: screenPadding, paddingVertical: spacing.md, borderTopWidth: 1, borderTopColor: colors.border },
  buttons: { flexDirection: 'row', gap: 10 },
});
