import { Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

/** Mensagem de erro lida em voz alta assim que aparece. `messageKey` nulo não mostra nada. */
export function FormError({ messageKey }: { messageKey: string | null }) {
  const { t } = useTranslation();
  if (!messageKey) return null;
  return (
    <Text variant="label" color="danger" accessibilityRole="alert" accessibilityLiveRegion="assertive">
      {t(messageKey)}
    </Text>
  );
}
