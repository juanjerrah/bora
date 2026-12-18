import { useRouter } from 'expo-router';

import { Button, EmptyState, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { Screen } from '@/shared/Screen';

export function ItineraryListScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  return (
    <Screen>
      <Text variant="display" accessibilityRole="header">
        {t('itinerary.title')}
      </Text>
      <EmptyState
        icon="map"
        title={t('itinerary.emptyTitle')}
        message={t('itinerary.emptyMessage')}
        action={<Button label={t('itinerary.emptyAction')} size="lg" fullWidth onPress={() => router.navigate('/')} />}
      />
    </Screen>
  );
}
