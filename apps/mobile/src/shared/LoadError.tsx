import { StyleSheet, View } from 'react-native';

import { Button, colors, radius, spacing, Text } from '@bora/ui';

import { errorKey } from './api/call';
import { useTranslation } from './i18n';

/** Aviso de que a leitura falhou, com o botão de tentar de novo. */
export function LoadError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const { t } = useTranslation();
  return (
    <View style={styles.box} accessibilityRole="alert">
      <Text color="danger">{t(errorKey(error))}</Text>
      <Button label={t('common.retry')} variant="secondary" onPress={onRetry} />
    </View>
  );
}

const styles = StyleSheet.create({
  box: { gap: spacing.md, padding: spacing.lg, borderRadius: radius.lg, backgroundColor: colors.dangerSurface },
});
