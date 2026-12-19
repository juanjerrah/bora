import type { ReactNode } from 'react';
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { colors, hitTarget, Icon, radius, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

const steps = [1, 2, 3] as const;

type Props = {
  /** Passo do cadastro; sem ele, a barra de progresso some. */
  step?: (typeof steps)[number];
  title: string;
  subtitle?: ReactNode;
  onBack?: () => void;
  footer: ReactNode;
  children: ReactNode;
};

/** Moldura dos passos de entrar: voltar, progresso, título e ação fixa embaixo. */
export function StepScreen({ step, title, subtitle, onBack, footer, children }: Props) {
  const { t } = useTranslation();
  return (
    <SafeAreaView style={styles.safe}>
      <KeyboardAvoidingView style={styles.safe} behavior={Platform.OS === 'ios' ? 'padding' : 'height'}>
        <View style={styles.header}>
          {onBack ? (
            <Pressable accessibilityRole="button" accessibilityLabel={t('common.back')} onPress={onBack} style={styles.side}>
              <Icon name="arrowLeft" size={22} />
            </Pressable>
          ) : (
            <View style={styles.side} />
          )}
          {step ? (
            <>
              <View
                style={styles.bars}
                accessible
                accessibilityRole="progressbar"
                accessibilityLabel={t('auth.step', { step, total: steps.length })}
              >
                {steps.map((i) => (
                  <View key={i} style={[styles.bar, i <= step && styles.barOn]} />
                ))}
              </View>
              <Text variant="label" color="muted" align="right" style={styles.count} accessible={false}>
                {t('auth.step', { step, total: steps.length })}
              </Text>
            </>
          ) : null}
        </View>
        <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
          <Text variant="display" accessibilityRole="header" style={styles.title}>
            {title}
          </Text>
          {subtitle ? (
            <Text color="muted" style={styles.subtitle}>
              {subtitle}
            </Text>
          ) : null}
          {children}
        </ScrollView>
        <View style={styles.footer}>{footer}</View>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.surface },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
    paddingTop: spacing.md,
    paddingHorizontal: spacing.lg,
    minHeight: hitTarget + spacing.md,
  },
  side: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center' },
  bars: { flex: 1, flexDirection: 'row', gap: 6 },
  bar: { flex: 1, height: 5, borderRadius: radius.pill, backgroundColor: colors.border },
  barOn: { backgroundColor: colors.primary },
  count: { minWidth: hitTarget, paddingRight: spacing.xs },
  content: { paddingHorizontal: spacing.xxl, paddingTop: spacing.xxl, paddingBottom: spacing.xxl },
  title: { fontSize: 28, lineHeight: 34, letterSpacing: -0.6 },
  subtitle: { marginTop: spacing.sm },
  footer: { paddingHorizontal: spacing.xxl, paddingTop: spacing.md, paddingBottom: spacing.xl, gap: spacing.sm },
});
