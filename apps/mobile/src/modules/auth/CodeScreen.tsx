import { useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { Button, spacing, Text } from '@bora/ui';

import { ApiError } from '@/shared/api/call';
import { useTranslation } from '@/shared/i18n';

import { requestCode, verifyCode } from './actions';
import { CodeInput } from './CodeInput';
import { FormError } from './FormError';
import { StepScreen } from './StepScreen';
import { useSubmit } from './useSubmit';

const defaultResendAfter = 30;

/** Segundos até um instante, atualizados a cada segundo. Usa o relógio: em segundo plano o timer para. */
function useCountdown(initial: number) {
  const [until, setUntil] = useState(() => Date.now() + initial * 1000);
  const [left, setLeft] = useState(initial);
  useEffect(() => {
    const tick = () => setLeft(Math.max(0, Math.ceil((until - Date.now()) / 1000)));
    tick();
    const timer = setInterval(tick, 1000);
    return () => clearInterval(timer);
  }, [until]);
  return { left, restart: (seconds: number) => setUntil(Date.now() + seconds * 1000) };
}

export function CodeScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { email = '', resendAfter } = useLocalSearchParams<{ email: string; resendAfter: string }>();
  const { left, restart } = useCountdown(Number(resendAfter) || defaultResendAfter);
  const [code, setCode] = useState('');
  const [rejected, setRejected] = useState(false);
  const { busy, error, submit, clearError } = useSubmit();
  const full = code.length === 6;

  const confirm = () =>
    submit(async () => {
      try {
        // Ao abrir a sessão, as rotas protegidas em src/app/_layout levam à próxima tela.
        await verifyCode(email, code);
      } catch (e) {
        setRejected(e instanceof ApiError && e.code.startsWith('otp_'));
        throw e;
      }
    });

  const resend = () =>
    submit(async () => {
      const { resend_after } = await requestCode(email);
      setCode('');
      setRejected(false);
      restart(resend_after);
    });

  return (
    <StepScreen
      step={2}
      title={t('auth.code.title')}
      subtitle={t('auth.code.subtitle', { email })}
      onBack={() => router.back()}
      footer={
        <Button label={t('auth.code.submit')} size="lg" fullWidth disabled={!full} loading={busy} onPress={confirm} />
      }
    >
      <View style={styles.change}>
        <Button label={t('auth.code.changeEmail')} variant="ghost" onPress={() => router.back()} />
      </View>
      <View style={styles.form}>
        <CodeInput
          label={t('auth.code.label')}
          value={code}
          invalid={rejected}
          onChange={(v) => {
            setCode(v);
            setRejected(false);
            clearError();
          }}
        />
        <FormError messageKey={error} />
        <View style={styles.resend}>
          <Text variant="caption" color="muted" style={styles.spam}>
            {t('auth.code.spam')}
          </Text>
          {left > 0 ? (
            <Text variant="label" color="muted">
              {t('auth.code.resendIn', { time: `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}` })}
            </Text>
          ) : (
            <Button label={t('auth.code.resend')} variant="ghost" disabled={busy} onPress={resend} />
          )}
        </View>
      </View>
    </StepScreen>
  );
}

const styles = StyleSheet.create({
  change: { alignSelf: 'flex-start', marginLeft: -spacing.lg },
  form: { marginTop: spacing.md, gap: spacing.md },
  resend: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: spacing.sm, minHeight: 44 },
  spam: { flexShrink: 1 },
});
