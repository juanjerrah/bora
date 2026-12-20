import { useMutation } from '@tanstack/react-query';
import { openBrowserAsync } from 'expo-web-browser';
import { Alert, ScrollView, StyleSheet, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { Button, colors, radius, screenPadding, spacing, Text } from '@bora/ui';

import { errorKey } from '@/shared/api/call';
import { BackButton } from '@/shared/BackButton';
import { privacyUrl, termsUrl } from '@/shared/config';
import { useTranslation } from '@/shared/i18n';

import { deleteAccount } from './actions';
import { Row } from './Row';

/** Privacidade e dados: o que guardamos, páginas legais e excluir a conta (RF-64, RNF-04). */
export function PrivacyScreen() {
  const { t } = useTranslation();
  const remove = useMutation({ mutationFn: deleteAccount });
  const confirm = () =>
    Alert.alert(t('privacy.deleteTitle'), t('privacy.deleteConfirm'), [
      { text: t('common.cancel'), style: 'cancel' },
      { text: t('privacy.deleteForever'), style: 'destructive', onPress: () => remove.mutate() },
    ]);
  return (
    <SafeAreaView style={styles.safe}>
      <View style={styles.bar}>
        <BackButton />
      </View>
      <ScrollView contentContainerStyle={styles.content}>
        <Text variant="display" accessibilityRole="header">
          {t('profile.privacy')}
        </Text>
        <View style={styles.section}>
          <Text variant="heading" accessibilityRole="header">
            {t('privacy.keepTitle')}
          </Text>
          {['keepAccount', 'keepTrips', 'keepReviews', 'keepLocation'].map((k) => (
            <Text key={k} color="inkSecondary">
              • {t(`privacy.${k}`)}
            </Text>
          ))}
        </View>
        {termsUrl || privacyUrl ? (
          <View>
            {termsUrl ? <Row icon="info" label={t('auth.legal.terms')} onPress={() => void openBrowserAsync(termsUrl!)} /> : null}
            {privacyUrl ? <Row icon="shield" label={t('auth.legal.privacy')} onPress={() => void openBrowserAsync(privacyUrl!)} /> : null}
          </View>
        ) : null}
        <View style={styles.danger}>
          <Text variant="heading" color="danger" accessibilityRole="header">
            {t('privacy.deleteAccount')}
          </Text>
          <Text color="inkSecondary">{t('privacy.deleteHelp')}</Text>
          {remove.error ? (
            <Text variant="label" color="danger" accessibilityRole="alert" accessibilityLiveRegion="assertive">
              {t(errorKey(remove.error))}
            </Text>
          ) : null}
          <Button label={t('privacy.deleteAction')} variant="secondary" size="lg" fullWidth loading={remove.isPending} onPress={confirm} />
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.surface },
  bar: { paddingHorizontal: spacing.sm, paddingTop: spacing.sm },
  content: { gap: spacing.xxl, paddingHorizontal: screenPadding, paddingTop: spacing.sm, paddingBottom: spacing.xxxl },
  section: { gap: spacing.sm },
  danger: { gap: spacing.md, padding: spacing.lg, borderRadius: radius.xl, borderWidth: 1, borderColor: colors.dangerBorder, backgroundColor: colors.dangerSurface },
});
