import { useLocalSearchParams, useRouter } from 'expo-router';
import { FlatList, StyleSheet, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { colors, screenPadding, Skeleton, spacing, Text } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';

import { DestinationRow } from './DestinationRow';
import { destinationHref } from './links';
import { useDestinations } from './queries';

type Params = { title?: string; world?: string; country?: string; parent?: string };

/** Cidades de uma lista do Início ("Ver todas"), de um país ou de um estado. */
export function DestinationsScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { title, world, country, parent } = useLocalSearchParams<Params>();
  const list = useDestinations(world ? { world: true } : country ? { country } : { parent });
  return (
    <SafeAreaView style={styles.safe} edges={['top']}>
      <View style={styles.bar}>
        <BackButton />
      </View>
      <FlatList
        data={list.data ?? []}
        keyExtractor={(d) => d.id}
        renderItem={({ item, index }) => (
          <DestinationRow destination={item} rank={world ? index + 1 : undefined} onPress={() => router.push(destinationHref(item))} />
        )}
        contentContainerStyle={styles.content}
        ListHeaderComponent={
          <Text variant="title" accessibilityRole="header" style={styles.title}>
            {title ?? t('explore.world')}
          </Text>
        }
        ListEmptyComponent={
          list.isPending ? (
            <View style={styles.skeleton}>
              <Skeleton height={54} />
              <Skeleton height={54} />
              <Skeleton height={54} />
            </View>
          ) : list.isError ? (
            <LoadError error={list.error} onRetry={() => void list.refetch()} />
          ) : (
            <Text color="muted">{t('destination.none')}</Text>
          )
        }
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.surface },
  bar: { paddingHorizontal: spacing.sm, paddingTop: spacing.sm },
  content: { paddingHorizontal: screenPadding, paddingBottom: spacing.xxxl },
  title: { marginVertical: spacing.md },
  skeleton: { gap: spacing.md },
});
