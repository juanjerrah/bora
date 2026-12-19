import { AppleAuthenticationButton, AppleAuthenticationButtonStyle, AppleAuthenticationButtonType } from 'expo-apple-authentication';
import { useRouter } from 'expo-router';
import { Pressable, StyleSheet, View } from 'react-native';

import { Button, colors, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

import { FormError } from './FormError';
import { GoogleLogo } from './GoogleLogo';
import { appleAvailable, googleAvailable, signInWithApple, signInWithGoogle } from './providers';
import { useSubmit } from './useSubmit';

const providerHeight = 52;
const providerRadius = 16;

/** Formas de entrar: e-mail sempre; Google e Apple só onde funcionam neste aparelho. */
export function SignInOptions() {
  const { t } = useTranslation();
  const router = useRouter();
  const { busy, error, submit } = useSubmit();
  return (
    <View style={styles.box}>
      <Button label={t('auth.withEmail')} icon="mail" size="lg" fullWidth disabled={busy} onPress={() => router.push('/entrar/email')} />
      {googleAvailable || appleAvailable ? (
        <View style={styles.row}>
          {googleAvailable ? (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={t('auth.withGoogle')}
              disabled={busy}
              onPress={() => submit(signInWithGoogle)}
              style={({ pressed }) => [styles.google, (pressed || busy) && styles.dim]}
            >
              <GoogleLogo />
              <Text variant="bodyStrong">Google</Text>
            </Pressable>
          ) : null}
          {appleAvailable ? (
            <AppleAuthenticationButton
              buttonType={AppleAuthenticationButtonType.CONTINUE}
              buttonStyle={AppleAuthenticationButtonStyle.BLACK}
              cornerRadius={providerRadius}
              style={styles.provider}
              onPress={() => submit(signInWithApple)}
            />
          ) : null}
        </View>
      ) : null}
      <FormError messageKey={error} />
    </View>
  );
}

const styles = StyleSheet.create({
  box: { gap: 10, alignSelf: 'stretch' },
  row: { flexDirection: 'row', gap: 10 },
  provider: { flex: 1, height: providerHeight },
  google: {
    flex: 1,
    height: providerHeight,
    flexDirection: 'row',
    gap: spacing.sm,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: providerRadius,
    borderWidth: 1.5,
    borderColor: colors.outline,
    backgroundColor: colors.surface,
  },
  dim: { opacity: 0.85 },
});
