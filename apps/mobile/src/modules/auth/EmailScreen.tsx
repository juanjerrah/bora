import { useRouter } from 'expo-router';
import { useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { Button, colors, Icon, radius, spacing, Text, TextField } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

import { isEmail, requestCode } from './actions';
import { FormError } from './FormError';
import { StepScreen } from './StepScreen';
import { useSubmit } from './useSubmit';

export function EmailScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [tried, setTried] = useState(false);
  const { busy, error, submit, clearError } = useSubmit();
  const invalid = tried && !isEmail(email);

  const send = () => {
    setTried(true);
    if (!isEmail(email)) return;
    void submit(async () => {
      const address = email.trim();
      const { resend_after } = await requestCode(address);
      router.push({ pathname: '/entrar/codigo', params: { email: address, resendAfter: String(resend_after) } });
    });
  };

  return (
    <StepScreen
      step={1}
      title={t('auth.email.title')}
      subtitle={t('auth.email.subtitle')}
      onBack={() => router.back()}
      footer={<Button label={t('auth.email.submit')} size="lg" fullWidth loading={busy} onPress={send} />}
    >
      <View style={styles.form}>
        <TextField
          label={t('auth.email.label')}
          placeholder={t('auth.email.placeholder')}
          value={email}
          onChangeText={(v) => {
            setEmail(v);
            clearError();
          }}
          onSubmitEditing={send}
          invalid={invalid}
          autoFocus
          autoCapitalize="none"
          autoCorrect={false}
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          returnKeyType="send"
        />
        <FormError messageKey={invalid ? 'auth.email.invalid' : error} />
        <View style={styles.hint}>
          <Icon name="lock" size={18} color={colors.primary} />
          <Text variant="caption" color="inkSecondary" style={styles.hintText}>
            {t('auth.email.hint')}
          </Text>
        </View>
      </View>
    </StepScreen>
  );
}

const styles = StyleSheet.create({
  form: { marginTop: spacing.xxl + spacing.xs, gap: spacing.sm },
  hint: {
    flexDirection: 'row',
    gap: 10,
    marginTop: spacing.sm,
    padding: spacing.md,
    borderRadius: radius.md,
    backgroundColor: colors.surfaceAlt,
  },
  hintText: { flex: 1 },
});
