import { useRouter } from 'expo-router';
import { useState } from 'react';
import { Pressable, ScrollView, StyleSheet, View } from 'react-native';

import { Chip, colors, EmptyState, hitTarget, Icon, radius, screenPadding, Skeleton, spacing, Text, tintAt } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';
import { Screen } from '@/shared/Screen';
import { useSession } from '@/shared/session';

import { ApiStatusPill } from './ApiStatusPill';
import { CityCard } from './CityCard';
import { DestinationRow } from './DestinationRow';
import { LocationInvite } from './LocationInvite';
import { destinationHref } from './links';
import { NearbySection } from './NearbySection';
import { useHome } from './queries';
import { useLocation } from './useLocation';

const worldShown = 5;

export function ExploreScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const name = useSession((s) => s.user?.name);
  const location = useLocation();
  const [dismissed, setDismissed] = useState(false);
  const home = useHome(location.country);
  const { country, popular = [], world = [] } = home.data ?? {};
  const permission = location.state?.permission;
  const popularTitle = country ? t('explore.popular', { place: country.locative }) : '';

  return (
    <Screen>
      <View style={styles.top}>
        {country ? (
          // Sem localização, o país vem da região do aparelho: mostra o nome, sem afirmar onde a pessoa está.
          <Chip
            icon="pin"
            tone="primary"
            label={location.state?.country === country.code ? t('explore.youAreIn', { place: country.locative }) : country.name}
          />
        ) : (
          <View />
        )}
        <Text variant="heading" style={styles.logo}>
          bora
        </Text>
      </View>

      <View>
        <Text color="muted" style={styles.greeting}>
          {name ? t('explore.greetingName', { name }) : t('explore.greeting')}
        </Text>
        <Text variant="display" accessibilityRole="header">
          {t('explore.title')}
        </Text>
      </View>

      <Pressable
        accessibilityRole="search"
        accessibilityLabel={t('explore.searchPlaceholder')}
        onPress={() => router.push('/busca')}
        style={({ pressed }) => [styles.search, pressed && styles.pressed]}
      >
        <Icon name="search" size={22} strokeWidth={2.2} color={colors.primary} />
        <Text color="muted">{t('explore.searchPlaceholder')}</Text>
      </Pressable>

      {permission === 'granted' ? (
        <NearbySection position={location.state?.position} onRetry={location.retry} />
      ) : permission && !dismissed ? (
        <LocationInvite
          blocked={permission === 'blocked'}
          busy={location.allowing}
          onAllow={location.allow}
          onDismiss={() => setDismissed(true)}
        />
      ) : null}

      {home.isPending ? <HomeSkeleton /> : null}
      {home.isError && !home.data ? <LoadError error={home.error} onRetry={() => void home.refetch()} /> : null}
      {home.data && !popular.length && !world.length ? (
        <EmptyState icon="compass" title={t('explore.emptyTitle')} message={t('explore.emptyMessage')} />
      ) : null}

      {popular.length ? (
        <View style={styles.section}>
          <SectionTitle
            title={popularTitle}
            onAll={() => router.push({ pathname: '/destinos', params: { country: country!.code, title: popularTitle } })}
          />
          <ScrollView horizontal showsHorizontalScrollIndicator={false} style={styles.bleed} contentContainerStyle={styles.cards}>
            {popular.map((c, i) => (
              <CityCard key={c.id} city={c} tint={tintAt(i)} onPress={() => router.push(destinationHref(c))} />
            ))}
          </ScrollView>
        </View>
      ) : null}

      {world.length ? (
        <View style={styles.section}>
          <SectionTitle
            title={t('explore.world')}
            onAll={() => router.push({ pathname: '/destinos', params: { world: '1', title: t('explore.world') } })}
          />
          <View>
            {world.slice(0, worldShown).map((c, i) => (
              <DestinationRow key={c.id} destination={c} rank={i + 1} onPress={() => router.push(destinationHref(c))} />
            ))}
          </View>
        </View>
      ) : null}

      {__DEV__ ? <ApiStatusPill /> : null}
    </Screen>
  );
}

function SectionTitle({ title, onAll }: { title: string; onAll: () => void }) {
  const { t } = useTranslation();
  return (
    <View style={styles.sectionTitle}>
      <Text variant="heading" accessibilityRole="header" style={styles.flex}>
        {title}
      </Text>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={t('explore.seeAllOf', { title })}
        onPress={onAll}
        style={({ pressed }) => [styles.all, pressed && styles.pressed]}
      >
        <Text variant="label" color="primary">
          {t('explore.seeAll')}
        </Text>
      </Pressable>
    </View>
  );
}

function HomeSkeleton() {
  return (
    <View style={styles.section}>
      <Skeleton width={180} height={22} />
      <View style={styles.skeletonCards}>
        <Skeleton width={148} height={176} radius={radius.xl} />
        <Skeleton width={148} height={176} radius={radius.xl} />
      </View>
      <Skeleton width={220} height={22} />
      <Skeleton height={62} />
      <Skeleton height={62} />
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  top: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', minHeight: 32 },
  logo: { fontSize: 20, fontFamily: 'PlusJakartaSans_800ExtraBold', letterSpacing: -0.5, color: colors.primary },
  greeting: { marginBottom: spacing.xs },
  search: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    height: 56,
    paddingHorizontal: 18,
    borderRadius: radius.lg,
    backgroundColor: colors.surfaceAlt,
    borderWidth: 1,
    borderColor: colors.border,
  },
  pressed: { opacity: 0.85 },
  section: { gap: spacing.md },
  sectionTitle: { flexDirection: 'row', alignItems: 'center', gap: spacing.md },
  all: { minHeight: hitTarget, justifyContent: 'center' },
  /** A lista horizontal passa por baixo da margem da tela. */
  bleed: { marginHorizontal: -screenPadding },
  cards: { paddingHorizontal: screenPadding, gap: spacing.md },
  skeletonCards: { flexDirection: 'row', gap: spacing.md, overflow: 'hidden' },
});
