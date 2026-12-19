import { useRouter } from 'expo-router';
import { Alert, StyleSheet, View } from 'react-native';

import { Button, colors, radius, spacing, Text } from '@bora/ui';

import { appVersion } from '@/shared/config';
import { useTranslation } from '@/shared/i18n';
import { Screen } from '@/shared/Screen';
import { signOut, useSession } from '@/shared/session';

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
  const router = useRouter();
  const user = useSession((s) => s.user);

  const confirmSignOut = () =>
    Alert.alert(t('profile.signOutTitle'), t('profile.signOutMessage'), [
      { text: t('common.cancel'), style: 'cancel' },
      { text: t('profile.signOut'), style: 'destructive', onPress: () => void signOut() },
    ]);

  return (
    <Screen>
      <Text variant="display" accessibilityRole="header">
        {t('profile.title')}
      </Text>
      {user && !user.anonymous ? (
        <View style={styles.card}>
          <Text variant="heading">{user.name}</Text>
          {user.email ? <Text color="muted">{user.email}</Text> : null}
          <Text variant="bodySmall" color="inkSecondary">
            {user.interests.map((i) => t(`interests.${i}`)).join(' · ')}
          </Text>
          <View style={styles.action}>
            <Button label={t('profile.edit')} variant="secondary" fullWidth onPress={() => router.push('/editar-perfil')} />
          </View>
        </View>
      ) : (
        <View style={styles.card}>
          <Text variant="heading">{t('profile.guestTitle')}</Text>
          <Text color="muted">{t('profile.guestMessage')}</Text>
          <View style={styles.action}>
            <Button label={t('profile.signIn')} fullWidth onPress={() => router.push('/entrar')} />
          </View>
        </View>
      )}
      <View>
        <Row label={t('profile.language')} value={t('profile.languageName')} />
        <Row label={t('profile.version')} value={appVersion} />
      </View>
      {user && !user.anonymous ? <Button label={t('profile.signOut')} variant="ghost" onPress={confirmSignOut} /> : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  card: { gap: spacing.xs, padding: spacing.xl, borderRadius: radius.xl, backgroundColor: colors.surfaceAlt },
  action: { marginTop: spacing.md },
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
