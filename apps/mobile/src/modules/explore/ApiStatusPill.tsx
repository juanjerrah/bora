import { StyleSheet, View } from 'react-native';

import { colors, radius, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { type ApiStatus, useApiStatus } from '@/shared/api/useApiStatus';

const dot: Record<ApiStatus, string> = {
  checking: colors.subtle,
  online: colors.primary,
  degraded: '#C77700',
  offline: '#B42318',
};

const label = {
  checking: 'dev.apiChecking',
  online: 'dev.apiOnline',
  degraded: 'dev.apiDegraded',
  offline: 'dev.apiOffline',
} as const;

/** Só aparece em desenvolvimento: mostra se a API local responde. */
export function ApiStatusPill() {
  const { t } = useTranslation();
  const status = useApiStatus();
  return (
    <View style={styles.pill} accessibilityLiveRegion="polite">
      <View style={[styles.dot, { backgroundColor: dot[status] }]} />
      <Text variant="label" color="inkSecondary">
        {t(label[status])}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  pill: {
    flexDirection: 'row',
    alignItems: 'center',
    alignSelf: 'flex-start',
    gap: spacing.sm,
    paddingVertical: 6,
    paddingHorizontal: spacing.md,
    borderRadius: radius.pill,
    borderWidth: 1,
    borderColor: colors.border,
  },
  dot: { width: 8, height: 8, borderRadius: 4 },
});
