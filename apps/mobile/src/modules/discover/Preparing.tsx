import type { DeckLoading } from '@bora/api-client';
import { ActivityIndicator, View } from 'react-native';

import { Button, colors, EmptyState } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';

import { useLoadDeck } from './deck';

type Props = {
  loading: DeckLoading;
  destinationId: string;
  city?: string;
  /** Já saíram alguns passeios, e a pessoa viu todos antes de os outros chegarem. */
  started: boolean;
};

/** No lugar dos cards, enquanto os passeios de uma cidade nova são montados. */
export function Preparing({ loading, destinationId, city, started }: Props) {
  const { t } = useTranslation();
  const load = useLoadDeck(destinationId, loading);
  if (load.error) return <LoadError error={load.error} onRetry={() => load.mutate()} />;
  if (loading.status === 'failed' && !load.isPending) {
    return (
      <EmptyState
        icon="info"
        title={t('deck.failedTitle')}
        message={t('deck.failedMessage')}
        action={<Button label={t('common.retry')} size="lg" fullWidth onPress={() => load.mutate()} />}
      />
    );
  }
  const stage = t(`deck.stages.${loading.stage ?? 'searching'}`);
  return (
    <View accessibilityLiveRegion="polite">
      <EmptyState
        icon="search"
        title={started ? t('deck.moreTitle') : t('deck.preparingTitle', { city: city ?? '…' })}
        message={started ? stage : `${stage}\n\n${t('deck.preparingHelp')}`}
        action={<ActivityIndicator color={colors.primary} />}
      />
    </View>
  );
}
