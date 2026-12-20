import { useRouter } from 'expo-router';
import { StyleSheet, View } from 'react-native';

import { Button, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

import { ItineraryCard } from './ItineraryListScreen';
import { useItineraries } from './queries';

/** Os dois primeiros roteiros, para o perfil (RF-35). Sem nenhum, não ocupa espaço. */
export function MyItineraries() {
  const { t } = useTranslation();
  const router = useRouter();
  const { data } = useItineraries();
  if (!data?.length) return null;
  return (
    <View style={styles.section}>
      <View style={styles.title}>
        <Text variant="heading" accessibilityRole="header">
          {t('itinerary.myList')}
        </Text>
        {data.length > 2 ? <Button label={t('explore.seeAll')} variant="ghost" onPress={() => router.navigate('/roteiros')} /> : null}
      </View>
      {data.slice(0, 2).map((it) => (
        <ItineraryCard key={it.id} itinerary={it} />
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  section: { gap: spacing.md },
  title: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
});
