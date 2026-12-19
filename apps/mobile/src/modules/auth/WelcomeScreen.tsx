import { useRouter } from 'expo-router';
import * as WebBrowser from 'expo-web-browser';
import { useEffect, useRef } from 'react';
import { ScrollView, StyleSheet, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { Button, colors, spacing, Text } from '@bora/ui';

import { privacyUrl, termsUrl } from '@/shared/config';
import { useTranslation } from '@/shared/i18n';
import { useSession } from '@/shared/session';

import { startAnonymous } from './actions';
import { FormError } from './FormError';
import { SignInOptions } from './SignInOptions';
import { useSubmit } from './useSubmit';
import { WelcomeArt } from './WelcomeArt';

function LegalLink({ label, url }: { label: string; url?: string }) {
  return (
    <Text
      variant="micro"
      accessibilityRole={url ? 'link' : undefined}
      onPress={url ? () => void WebBrowser.openBrowserAsync(url) : undefined}
    >
      {label}
    </Text>
  );
}

export function WelcomeScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const exploring = useSession((s) => s.status === 'signedIn');
  const { busy, error, submit } = useSubmit();

  // Quem está sem conta pode voltar a esta tela para entrar, então as rotas protegidas não
  // a tiram daqui; é preciso navegar, e só depois que a sessão liberou as abas.
  const startedHere = useRef(false);
  useEffect(() => {
    if (exploring && startedHere.current) router.replace('/');
  }, [exploring, router]);

  const explore = () =>
    submit(async () => {
      startedHere.current = true;
      await startAnonymous();
    });

  return (
    <SafeAreaView style={styles.safe}>
      <ScrollView contentContainerStyle={styles.content}>
        <Text variant="title" style={styles.logo}>
          bora
        </Text>
        <WelcomeArt />
        <View style={styles.copy}>
          <Text variant="display" accessibilityRole="header">
            {t('auth.welcome.title')}
          </Text>
          <Text color="muted">{t('auth.welcome.subtitle')}</Text>
        </View>
        <View style={styles.actions}>
          <SignInOptions />
          {exploring ? (
            <Button label={t('auth.keepExploring')} variant="ghost" onPress={() => router.back()} />
          ) : (
            <Button label={t('auth.explore')} variant="ghost" loading={busy} onPress={explore} />
          )}
          <FormError messageKey={error} />
        </View>
        <Text variant="micro" color="muted" align="center" style={styles.legal}>
          {t('auth.legal.before')} <LegalLink label={t('auth.legal.terms')} url={termsUrl} /> {t('auth.legal.and')}{' '}
          <LegalLink label={t('auth.legal.privacy')} url={privacyUrl} />.
        </Text>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.surface },
  content: { flexGrow: 1, paddingHorizontal: spacing.xxl, paddingVertical: spacing.xl, gap: spacing.lg },
  logo: { color: colors.primary },
  copy: { gap: 10 },
  actions: { gap: spacing.xs },
  legal: { fontFamily: 'PlusJakartaSans_400Regular', paddingHorizontal: spacing.sm, lineHeight: 18 },
});
