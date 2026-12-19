import type { Destination } from '@bora/api-client';
import { useRouter } from 'expo-router';
import { useEffect, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, TextInput, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { colors, fontFamily, hitTarget, Icon, radius, screenPadding, Skeleton, spacing, Text, tintAt, tints } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';

import { destinationHref, whereIs } from './links';
import { splitMatch } from './match';
import { useCountries, useSearch } from './queries';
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
    router.push(destinationHref(d));
  }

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

        {!results?.length ? <Countries onOpen={(id, title) => router.push({ pathname: '/destinos', params: { parent: id, title } })} /> : null}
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

function Countries({ onOpen }: { onOpen: (id: string, name: string) => void }) {
  const { t } = useTranslation();
  const { data } = useCountries();
  // É um atalho: se falhar, a busca continua funcionando sem ele.
  if (!data?.length) return null;
  return (
    <Section title={t('search.byCountry')}>
      <View style={styles.grid}>
        {data.map((c, i) => (
          <Pressable
            key={c.id}
            accessibilityRole="button"
            accessibilityLabel={`${c.name}: ${c.cities.join(', ')}`}
            onPress={() => onOpen(c.id, c.name)}
            style={({ pressed }) => [styles.country, { backgroundColor: tints[tintAt(i)].tint }, pressed && styles.pressed]}
          >
            <Text variant="bodyStrong">{c.name}</Text>
            <Text variant="caption" color="inkSecondary" numberOfLines={2}>
              {c.cities.join(', ')}
            </Text>
          </Pressable>
        ))}
      </View>
    </Section>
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
  grid: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.md },
  country: { flexBasis: '46%', flexGrow: 1, minHeight: 84, padding: 14, borderRadius: radius.lg, gap: spacing.xs },
  pressed: { opacity: 0.75 },
});
