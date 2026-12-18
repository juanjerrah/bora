import { Link, Stack } from 'expo-router';
import { StyleSheet, View } from 'react-native';

import { colors, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

export default function NotFound() {
  const { t } = useTranslation();
  return (
    <View style={styles.box}>
      <Stack.Screen options={{ headerShown: false }} />
      <Text variant="title">{t('notFound.title')}</Text>
      <Link href="/" style={styles.link}>
        <Text variant="bodyStrong" style={{ color: colors.primary }}>
          {t('notFound.action')}
        </Text>
      </Link>
    </View>
  );
}

const styles = StyleSheet.create({
  box: { flex: 1, alignItems: 'center', justifyContent: 'center', gap: spacing.lg, backgroundColor: colors.surface },
  link: { padding: spacing.md },
});
