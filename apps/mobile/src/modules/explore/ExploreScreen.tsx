import { Pressable, StyleSheet, View } from 'react-native';

import { colors, EmptyState, Icon, radius, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { Screen } from '@/shared/Screen';

import { ApiStatusPill } from './ApiStatusPill';

export function ExploreScreen() {
  const { t } = useTranslation();
  return (
    <Screen>
      <View style={styles.top}>
        {__DEV__ ? <ApiStatusPill /> : <View />}
        <Text variant="heading" style={styles.logo} accessibilityRole="header">
          bora
        </Text>
      </View>

      <View>
        <Text color="muted" style={styles.greeting}>
          {t('explore.greeting')}
        </Text>
        <Text variant="display" accessibilityRole="header">
          {t('explore.title')}
        </Text>
      </View>

      <Pressable
        accessibilityRole="search"
        accessibilityLabel={t('explore.searchPlaceholder')}
        style={({ pressed }) => [styles.search, pressed && styles.pressed]}
      >
        <Icon name="search" size={22} strokeWidth={2.2} color={colors.primary} />
        <Text color="muted">{t('explore.searchPlaceholder')}</Text>
      </Pressable>

      <EmptyState icon="compass" title={t('explore.comingSoonTitle')} message={t('explore.comingSoonMessage')} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  top: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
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
});
