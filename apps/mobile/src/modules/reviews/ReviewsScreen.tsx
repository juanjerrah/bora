import type { ReportReason, Review, ReviewSummary } from '@bora/api-client';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { Alert, FlatList, ScrollView, StyleSheet, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { Button, ChoiceChip, colors, EmptyState, fontFamily, radius, screenPadding, Skeleton, spacing, Stars, Text } from '@bora/ui';

import { errorKey } from '@/shared/api/call';
import { BackButton } from '@/shared/BackButton';
import { usePlace } from '@/shared/catalog';
import { formatRating } from '@/shared/format';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';
import { Sheet } from '@/shared/Sheet';

import { type Filter, filters, useDeleteReview, useHasAccount, useHelpful, useMyReview, useReport, useReviews } from './queries';
import { ReviewCard } from './ReviewCard';

const reasons: ReportReason[] = ['offensive', 'spam', 'privacy', 'other'];

/** Avaliações de um passeio: resumo, filtros e lista (RF-53). */
export function ReviewsScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { id } = useLocalSearchParams<{ id: string }>();
  const [filter, setFilter] = useState<Filter>('all');
  const [reporting, setReporting] = useState<Review>();
  const hasAccount = useHasAccount();
  const { data: place } = usePlace(id);
  const { data, error, refetch, hasNextPage, isFetchingNextPage, fetchNextPage } = useReviews(id, filter);
  const mine = useMyReview(id).data?.review;
  const helpful = useHelpful(id);
  const remove = useDeleteReview(id);
  const report = useReport();

  // Ler é livre; participar pede conta (P-07).
  const withAccount = (run: () => void) => () => (hasAccount ? run() : router.push('/entrar'));
  const rate = withAccount(() => router.push({ pathname: '/avaliar/[id]', params: { id } }));
  const warn = (e: unknown) => Alert.alert(t(errorKey(e)));
  const confirmDelete = () =>
    Alert.alert(t('reviews.deleteTitle'), t('reviews.deleteMessage'), [
      { text: t('common.cancel'), style: 'cancel' },
      { text: t('reviews.delete'), style: 'destructive', onPress: () => remove.mutate(undefined, { onError: warn }) },
    ]);
  const sendReport = (review: Review, reason: ReportReason) => {
    setReporting(undefined);
    report.mutate(
      { id: review.id, reason },
      { onSuccess: () => Alert.alert(t('reviews.reportedTitle'), t('reviews.reportedMessage')), onError: warn },
    );
  };
  const card = (review: Review) => (
    <ReviewCard
      review={review}
      onHelpful={withAccount(() => helpful.mutate(review, { onError: warn }))}
      onReport={withAccount(() => setReporting(review))}
      onEdit={rate}
      onDelete={confirmDelete}
    />
  );

  const summary = data?.pages[0]?.summary;
  const list = data?.pages.flatMap((p) => p.reviews) ?? [];
  return (
    <SafeAreaView style={styles.safe}>
      <View style={styles.bar}>
        <BackButton />
      </View>
      <FlatList
        data={list}
        keyExtractor={(r) => r.id}
        renderItem={({ item }) => card(item)}
        contentContainerStyle={styles.content}
        onEndReached={() => hasNextPage && !isFetchingNextPage && void fetchNextPage()}
        ListHeaderComponent={
          <View style={styles.header}>
            <View>
              <Text variant="display" accessibilityRole="header">
                {t('reviews.title')}
              </Text>
              {place ? <Text color="muted">{place.name}</Text> : null}
            </View>
            {/* Fora do ar, a própria avaliação não vem na lista: aparece aqui, para dar para editar. */}
            {mine && mine.status !== 'published' ? card(mine) : null}
            {summary?.count ? (
              <>
                <Summary summary={summary} />
                <ScrollView horizontal showsHorizontalScrollIndicator={false} style={styles.bleed} contentContainerStyle={styles.filters}>
                  {filters.map((f) => (
                    <ChoiceChip key={f} label={t(`reviews.filters.${f}`)} selected={f === filter} onPress={() => setFilter(f)} />
                  ))}
                </ScrollView>
              </>
            ) : null}
          </View>
        }
        ListEmptyComponent={
          error ? (
            <LoadError error={error} onRetry={() => void refetch()} />
          ) : !data ? (
            <View style={styles.header}>
              <Skeleton height={110} radius={radius.lg} />
              <Skeleton height={110} radius={radius.lg} />
            </View>
          ) : summary?.count ? (
            <Text color="muted" align="center" style={styles.none}>
              {t('reviews.noneInFilter')}
            </Text>
          ) : mine ? undefined : (
            <EmptyState icon="star" title={t('reviews.emptyTitle')} message={t('reviews.emptyMessage')} />
          )
        }
      />
      <View style={styles.footer}>
        <Button label={t(mine ? 'reviews.editMine' : 'reviews.cta')} icon="star" size="lg" fullWidth onPress={rate} />
      </View>
      {reporting ? (
        <Sheet onClose={() => setReporting(undefined)}>
          <View>
            <Text variant="heading" accessibilityRole="header">
              {t('reviews.reportTitle')}
            </Text>
            <Text variant="bodySmall" color="muted">
              {t('reviews.reportHelp')}
            </Text>
          </View>
          <View style={styles.reasons}>
            {reasons.map((r) => (
              <Button key={r} label={t(`reviews.reasons.${r}`)} variant="secondary" size="lg" fullWidth onPress={() => sendReport(reporting, r)} />
            ))}
          </View>
        </Sheet>
      ) : null}
    </SafeAreaView>
  );
}

function Summary({ summary }: { summary: ReviewSummary }) {
  const { t, i18n } = useTranslation();
  const average = summary.average ?? 0;
  return (
    <View style={styles.summary}>
      <View style={styles.average}>
        <Text style={styles.big}>{formatRating(average, i18n.language)}</Text>
        <Stars value={average} />
        <Text variant="caption" color="muted">
          {t('place.ratings', { count: summary.count })}
        </Text>
      </View>
      <View style={styles.bars}>
        {[5, 4, 3, 2, 1].map((n) => {
          const share = Math.round(((summary.stars[n - 1] ?? 0) / summary.count) * 100);
          return (
            <View key={n} style={styles.barRow} accessible accessibilityLabel={`${t('reviews.starsOf', { count: n })}: ${share}%`}>
              <Text variant="micro" color="muted" style={styles.barStar}>
                {n}
              </Text>
              <View style={styles.track}>
                <View style={[styles.fill, { width: `${share}%` }]} />
              </View>
              <Text variant="caption" color="muted" align="right" style={styles.share}>
                {share}%
              </Text>
            </View>
          );
        })}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.surface },
  bar: { paddingHorizontal: spacing.sm, paddingTop: spacing.sm },
  content: { paddingHorizontal: screenPadding, paddingTop: spacing.sm, paddingBottom: spacing.xxl },
  header: { gap: spacing.xl },
  bleed: { marginHorizontal: -screenPadding },
  filters: { gap: spacing.sm, paddingHorizontal: screenPadding },
  none: { paddingVertical: spacing.xxxl },
  footer: { paddingHorizontal: screenPadding, paddingVertical: spacing.md, borderTopWidth: 1, borderTopColor: colors.border },
  reasons: { gap: spacing.sm },
  summary: { flexDirection: 'row', alignItems: 'center', gap: spacing.xl, padding: spacing.lg, borderRadius: radius.xl, backgroundColor: colors.surfaceAlt },
  average: { alignItems: 'center', gap: spacing.xs },
  big: { fontFamily: fontFamily.extrabold, fontSize: 42, lineHeight: 48 },
  bars: { flex: 1, gap: 6 },
  barRow: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm },
  barStar: { width: 10 },
  track: { flex: 1, height: 7, borderRadius: radius.pill, overflow: 'hidden', backgroundColor: colors.border },
  fill: { height: 7, borderRadius: radius.pill, backgroundColor: colors.star },
  share: { width: 38 },
});
