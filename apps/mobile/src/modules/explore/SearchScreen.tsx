import type { Destination, Explore } from '@bora/api-client';
import { useRouter } from 'expo-router';
import { useEffect, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, TextInput, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { colors, fontFamily, hitTarget, Icon, radius, screenPadding, Skeleton, spacing, Text, tintAt } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';
import { PlacePhoto } from '@/shared/PlacePhoto';

import { destinationHref, whereIs } from './links';
import { splitMatch } from './match';
import { countSearchHit, useExplore, useSearch } from './queries';
import { addRecentSearch, loadRecentSearches, useRecentSearches } from './recentSearches';

const debounceMs = 250;

function useDebounced(value: string) {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(value), debounceMs);
    return () => clearTimeout(timer);
  }, [value]);
  return settled;
}

export function SearchScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const [text, setText] = useState('');
  const typed = text.trim();
  const q = useDebounced(typed);
  const search = useSearch(q);
  const recent = useRecentSearches((s) => s.items);
  const searching = typed.length >= 2;
  // Enquanto a pessoa digita, a lista anterior fica na tela; some só quando o campo esvazia.
  const results = searching ? search.data : undefined;
  const settled = q === typed && !search.isPlaceholderData && !search.isFetching;

  useEffect(() => {
    void loadRecentSearches();
  }, []);

  function open(d: Destination) {
    void addRecentSearch(d);
    if (d.kind === 'city') countSearchHit(d.id);
    router.push(destinationHref(d));
  }
  const go = (d: Destination) => router.push(destinationHref(d));

  return (
    <SafeAreaView style={styles.safe} edges={['top']}>
      <View style={styles.bar}>
        <BackButton />
        <View style={styles.field}>
          <Icon name="search" size={20} strokeWidth={2.2} color={colors.primary} />
          <TextInput
            autoFocus
            value={text}
            onChangeText={setText}
            placeholder={t('explore.searchPlaceholder')}
            placeholderTextColor={colors.muted}
            accessibilityLabel={t('explore.searchPlaceholder')}
            autoCorrect={false}
            returnKeyType="search"
            maxLength={80}
            style={styles.input}
          />
          {text ? (
            <Pressable accessibilityRole="button" accessibilityLabel={t('search.clear')} onPress={() => setText('')} style={styles.clear}>
              <Icon name="close" size={18} strokeWidth={2.4} color={colors.muted} />
            </Pressable>
          ) : null}
        </View>
      </View>
      <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled" keyboardDismissMode="on-drag">
        {searching ? (
          search.isError && settled ? (
            <LoadError error={search.error} onRetry={() => void search.refetch()} />
          ) : results?.length ? (
            <Section title={t('search.results')}>
              {results.map((d) => (
                <Result key={d.id} destination={d} query={typed} onPress={() => open(d)} />
              ))}
            </Section>
          ) : settled && results ? (
            <View accessibilityLiveRegion="polite" style={styles.none}>
              <Text variant="subheading">{t('search.emptyTitle', { query: typed })}</Text>
              <Text color="muted">{t('search.emptyMessage')}</Text>
            </View>
          ) : (
            <View style={styles.skeleton}>
              <Skeleton height={52} />
              <Skeleton height={52} />
              <Skeleton height={52} />
            </View>
          )
        ) : null}

        {!searching && recent.length ? (
          <Section title={t('search.recent')}>
            <View style={styles.chips}>
              {recent.map((r) => (
                <Pressable
                  key={r.id}
                  accessibilityRole="button"
                  onPress={() => router.push(destinationHref(r))}
                  style={({ pressed }) => [styles.chip, pressed && styles.pressed]}
                >
                  <Icon name="clock" size={15} strokeWidth={2.2} color={colors.muted} />
                  <Text variant="label">{r.name}</Text>
                </Pressable>
              ))}
            </View>
          </Section>
        ) : null}

        {!searching ? <Discover onOpen={go} /> : null}
      </ScrollView>
    </SafeAreaView>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <View style={styles.section}>
      <Text variant="micro" color="muted" style={styles.overline} accessibilityRole="header">
        {title}
      </Text>
      {children}
    </View>
  );
}

function Result({ destination: d, query, onPress }: { destination: Destination; query: string; onPress: () => void }) {
  const { t } = useTranslation();
  const detail = [t(`search.${d.kind}`), whereIs(d)].filter(Boolean).join(' · ');
  const [before, match, after] = splitMatch(d.name, query);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${d.name}, ${detail}`}
      onPress={onPress}
      style={({ pressed }) => [styles.result, pressed && styles.pressed]}
    >
      <View style={styles.pin}>
        <Icon name="pin" size={20} strokeWidth={2.2} color={colors.primary} />
      </View>
      <View style={styles.flex}>
        <Text numberOfLines={1} style={styles.name}>
          {before}
          <Text color="primary" variant="bodyStrong">
            {match}
          </Text>
          {after}
        </Text>
        <Text variant="caption" color="muted" numberOfLines={1}>
          {detail}
        </Text>
      </View>
    </Pressable>
  );
}

/** Antes de digitar: os destinos em alta e as principais cidades de cada região do mundo. */
function Discover({ onOpen }: { onOpen: (d: Destination) => void }) {
  const { t } = useTranslation();
  const { data } = useExplore();
  // É um atalho: se falhar, a busca continua funcionando sem ele.
  if (!data) return null;
  return (
    <>
      {data.trending.length ? <Trending list={data.trending} onOpen={onOpen} /> : null}
      {data.regions.length ? (
        <View style={styles.section}>
          <View>
            <Text variant="heading" accessibilityRole="header">
              {t('search.world')}
            </Text>
            <Text variant="caption" color="muted">
              {t('search.worldHelp')}
            </Text>
          </View>
          {data.regions.map((region, i) => (
            <Region key={region.code} region={region} tint={tintAt(i)} onOpen={onOpen} />
          ))}
        </View>
      ) : null}
    </>
  );
}

function Trending({ list, onOpen }: { list: Destination[]; onOpen: (d: Destination) => void }) {
  const { t } = useTranslation();
  return (
    <View>
      <View style={styles.titleRow}>
        <Icon name="trending" size={20} strokeWidth={2.2} color={colors.primary} />
        <Text variant="heading" accessibilityRole="header">
          {t('search.trending')}
        </Text>
      </View>
      <Text variant="caption" color="muted" style={styles.help}>
        {t('search.trendingHelp')}
      </Text>
      {list.map((d, i) => {
        const about = [d.country_name, d.tagline].filter(Boolean).join(' · ');
        return (
          <Pressable
            key={d.id}
            accessibilityRole="button"
            accessibilityLabel={`${i + 1}. ${d.name}, ${about}`}
            onPress={() => onOpen(d)}
            style={({ pressed }) => [styles.trend, pressed && styles.pressed]}
          >
            <Text variant="bodyStrong" color="muted" style={styles.rank}>
              {i + 1}
            </Text>
            <PlacePhoto photo={d.cover_photo ?? undefined} seed={d.id} style={styles.trendThumb} />
            <View style={styles.flex}>
              <Text numberOfLines={1} style={styles.name}>
                {d.name}
              </Text>
              <Text variant="caption" color="muted" numberOfLines={1}>
                {about}
              </Text>
            </View>
            <Icon name="chevronRight" size={20} color={colors.subtle} />
          </Pressable>
        );
      })}
    </View>
  );
}

type RegionProps = { region: Explore['regions'][number]; tint: ReturnType<typeof tintAt>; onOpen: (d: Destination) => void };

function Region({ region, tint, onOpen }: RegionProps) {
  const { t } = useTranslation();
  return (
    <View style={styles.region}>
      <Text variant="micro" color="primary" style={styles.overline} accessibilityRole="header">
        {t(`worldRegions.${region.code}`)}
      </Text>
      <View style={styles.grid}>
        {region.cities.map((c) => (
          <Pressable
            key={c.id}
            accessibilityRole="button"
            accessibilityLabel={`${c.name}, ${c.country_name}`}
            onPress={() => onOpen(c)}
            style={({ pressed }) => [styles.city, pressed && styles.pressed]}
          >
            <PlacePhoto photo={c.cover_photo ?? undefined} seed={c.id} tint={tint} style={styles.cityThumb} />
            <View style={styles.flex}>
              <Text variant="label" numberOfLines={1}>
                {c.name}
              </Text>
              <Text variant="caption" color="muted" numberOfLines={1}>
                {c.country_name}
              </Text>
            </View>
          </Pressable>
        ))}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.surface },
  flex: { flex: 1 },
  bar: { flexDirection: 'row', alignItems: 'center', gap: spacing.xs, paddingLeft: spacing.sm, paddingRight: screenPadding, paddingVertical: spacing.md },
  field: {
    flex: 1,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    height: 52,
    paddingLeft: 14,
    borderRadius: radius.lg - 2,
    borderWidth: 2,
    borderColor: colors.primary,
  },
  input: { flex: 1, height: '100%', fontFamily: fontFamily.semibold, fontSize: 16, color: colors.ink },
  clear: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center' },
  content: { paddingHorizontal: screenPadding, paddingBottom: spacing.xxxl, gap: spacing.xxl },
  section: { gap: spacing.sm },
  overline: { textTransform: 'uppercase', letterSpacing: 0.6 },
  none: { gap: spacing.xs },
  skeleton: { gap: spacing.md },
  result: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    minHeight: 68,
    borderBottomWidth: 1,
    borderBottomColor: colors.divider,
  },
  pin: { width: 42, height: 42, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center', backgroundColor: colors.primarySoft },
  name: { fontFamily: fontFamily.semibold },
  chips: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
  chip: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    minHeight: hitTarget,
    paddingHorizontal: 14,
    borderRadius: radius.pill,
    borderWidth: 1,
    borderColor: colors.border,
  },
  titleRow: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm },
  help: { marginTop: spacing.xxs, marginBottom: spacing.xs },
  trend: { flexDirection: 'row', alignItems: 'center', gap: 14, minHeight: 64, borderBottomWidth: 1, borderBottomColor: colors.divider },
  rank: { width: 18, fontSize: 14 },
  trendThumb: { width: 46, height: 46, borderRadius: radius.md },
  region: { gap: 10, marginTop: spacing.sm },
  grid: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
  city: {
    flexBasis: '47%',
    flexGrow: 1,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    minHeight: 56,
    paddingLeft: spacing.sm,
    paddingRight: 10,
    borderRadius: radius.lg,
    backgroundColor: colors.surfaceAlt,
  },
  cityThumb: { width: 36, height: 36, borderRadius: radius.md - 2 },
  pressed: { opacity: 0.75 },
});
