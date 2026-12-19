import { useRouter } from 'expo-router';
import type { ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { Button, colors, Icon, radius, shadows, spacing, Text, tints } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { Screen } from '@/shared/Screen';

const placeholders = [
  { tint: tints.mint.tint, title: 140, subtitle: 90 },
  { tint: tints.peach.tint, title: 116, subtitle: 100 },
  { tint: tints.periwinkle.tint, title: 154, subtitle: 82 },
];

/** Convite ao login de quem está explorando sem conta (P-07). `signIn` são os botões de entrar. */
export function ItinerarySignInScreen({ signIn }: { signIn: ReactNode }) {
  const { t } = useTranslation();
  const router = useRouter();
  return (
    <Screen>
      <Text variant="display" accessibilityRole="header">
        {t('itinerary.title')}
      </Text>
      <View style={styles.preview} accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
        {placeholders.map((p) => (
          <View key={p.title} style={styles.row}>
            <View style={[styles.thumb, { backgroundColor: p.tint }]} />
            <View style={styles.lines}>
              <View style={[styles.line, { width: p.title }]} />
              <View style={[styles.line, styles.thin, { width: p.subtitle }]} />
            </View>
          </View>
        ))}
        <View style={styles.lock}>
          <Icon name="lock" size={26} strokeWidth={2.2} color={colors.onPrimary} />
        </View>
      </View>
      <View style={styles.copy}>
        <Text variant="title">{t('itinerary.signInTitle')}</Text>
        <Text color="muted">{t('itinerary.signInMessage')}</Text>
      </View>
      <View style={styles.actions}>
        {signIn}
        <Button label={t('auth.keepExploring')} variant="ghost" onPress={() => router.navigate('/')} />
      </View>
      <Text variant="caption" color="muted" align="center">
        {t('itinerary.signInNote')}
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  preview: { gap: 10, justifyContent: 'center' },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    height: 60,
    paddingHorizontal: spacing.md,
    borderRadius: radius.lg,
    borderWidth: 1,
    borderColor: colors.border,
    opacity: 0.7,
  },
  thumb: { width: 44, height: 44, borderRadius: radius.md },
  lines: { gap: spacing.sm },
  line: { height: 10, borderRadius: radius.pill, backgroundColor: colors.border },
  thin: { height: 8, backgroundColor: colors.divider },
  lock: {
    position: 'absolute',
    alignSelf: 'center',
    width: 60,
    height: 60,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.pill,
    backgroundColor: colors.primary,
    boxShadow: shadows.primary,
  },
  copy: { gap: 10 },
  actions: { gap: spacing.xs },
});
