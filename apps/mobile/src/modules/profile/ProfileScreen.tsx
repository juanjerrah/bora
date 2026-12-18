import { StyleSheet, View } from 'react-native';

import { colors, spacing, Text } from '@bora/ui';

import { appVersion } from '@/shared/config';
import { useTranslation } from '@/shared/i18n';
import { Screen } from '@/shared/Screen';

function Row({ label, value }: { label: string; value: string }) {
  return (
    <View style={styles.row}>
      <Text>{label}</Text>
      <Text color="muted">{value}</Text>
    </View>
  );
}

export function ProfileScreen() {
  const { t } = useTranslation();
  return (
    <Screen>
      <Text variant="display" accessibilityRole="header">
        {t('profile.title')}
      </Text>
      <View>
        <Row label={t('profile.language')} value={t('profile.languageName')} />
        <Row label={t('profile.version')} value={appVersion} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    minHeight: 56,
    paddingVertical: spacing.md,
    borderBottomWidth: 1,
    borderBottomColor: colors.divider,
  },
});
