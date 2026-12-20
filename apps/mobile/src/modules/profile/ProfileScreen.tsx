import type { User } from '@bora/api-client';
import { useQuery } from '@tanstack/react-query';
import { useFocusEffect, useRouter } from 'expo-router';
import { type ReactNode, useCallback } from 'react';
import { Alert, Linking, StyleSheet, View } from 'react-native';

import { Button, Chip, colors, radius, Skeleton, spacing, Text } from '@bora/ui';

import { appVersion, supportEmail } from '@/shared/config';
import { useTranslation } from '@/shared/i18n';
import { LoadError } from '@/shared/LoadError';
import { rewardsQuery } from '@/shared/rewards';
import { Screen } from '@/shared/Screen';
import { signOut, useSession } from '@/shared/session';

import { Preferences } from './Preferences';
import { Badges, LevelCard } from './RewardsSection';
import { Row } from './Row';

/** Perfil. `itineraries` são os roteiros da pessoa, que vêm do módulo itinerary pela rota (RF-35). */
export function ProfileScreen({ itineraries }: { itineraries: ReactNode }) {
  const { t } = useTranslation();
  const router = useRouter();
  const user = useSession((s) => s.user);
  const hasAccount = !!user && !user.anonymous;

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
      {hasAccount ? (
        <Account user={user} itineraries={itineraries} />
      ) : (
        <View style={styles.card}>
          <Text variant="heading">{t('profile.guestTitle')}</Text>
          <Text color="muted">{t('profile.guestMessage')}</Text>
          <View style={styles.action}>
            <Button label={t('profile.signIn')} fullWidth onPress={() => router.push('/entrar')} />
          </View>
        </View>
      )}
      <Preferences />
      {hasAccount || supportEmail ? (
        <View>
          <Text variant="heading" accessibilityRole="header">
            {t(hasAccount ? 'profile.account' : 'profile.help')}
          </Text>
          {hasAccount ? <Row icon="shield" label={t('profile.privacy')} onPress={() => router.push('/privacidade')} /> : null}
          {supportEmail ? (
            <Row icon="help" label={t('profile.help')} onPress={() => void Linking.openURL(`mailto:${supportEmail}`).catch(() => undefined)} />
          ) : null}
          {hasAccount ? <Row icon="logOut" label={t('profile.signOut')} danger onPress={confirmSignOut} /> : null}
        </View>
      ) : null}
      <Text variant="caption" color="muted" align="center">
        {t('profile.version', { version: appVersion })}
      </Text>
    </Screen>
  );
}

function Account({ user, itineraries }: { user: User; itineraries: ReactNode }) {
  const { t } = useTranslation();
  const router = useRouter();
  const { data: rewards, error, refetch } = useQuery(rewardsQuery());
  // Roteiros e avaliações mudam os números: recalcula a cada volta ao perfil.
  useFocusEffect(useCallback(() => void refetch({ cancelRefetch: false }), [refetch]));
  const edit = () => router.push('/editar-perfil');
  return (
    <>
      <View style={styles.who}>
        <View style={styles.avatar} accessible={false}>
          <Text variant="title" color="onPrimary">
            {user.name.slice(0, 1).toUpperCase()}
          </Text>
        </View>
        <View style={styles.flex}>
          <Text variant="heading">{user.name}</Text>
          {user.email ? (
            <Text variant="bodySmall" color="muted" numberOfLines={1}>
              {user.email}
            </Text>
          ) : null}
          {rewards ? (
            <View style={styles.pill}>
              <Chip
                icon="star"
                tone="primary"
                label={t('levels.current', { level: rewards.level.number, name: t(`levels.names.${rewards.level.number}`) })}
              />
            </View>
          ) : null}
        </View>
      </View>
      {rewards ? <LevelCard rewards={rewards} /> : error ? <LoadError error={error} onRetry={() => void refetch()} /> : <Skeleton height={120} radius={radius.xl} />}
      {itineraries}
      {rewards ? <Badges badges={rewards.badges} /> : null}
      <View style={styles.section}>
        <Text variant="heading" accessibilityRole="header">
          {t('profile.interests')}
        </Text>
        <View style={styles.wrap}>
          {user.interests.map((i) => (
            <Chip key={i} label={t(`interests.${i}`)} tone="primary" />
          ))}
        </View>
        <Button label={t('profile.edit')} variant="secondary" fullWidth onPress={edit} />
      </View>
    </>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  card: { gap: spacing.xs, padding: spacing.xl, borderRadius: radius.xl, backgroundColor: colors.surfaceAlt },
  action: { marginTop: spacing.md },
  who: { flexDirection: 'row', alignItems: 'center', gap: spacing.lg },
  avatar: { width: 68, height: 68, borderRadius: 34, alignItems: 'center', justifyContent: 'center', backgroundColor: colors.primary },
  pill: { marginTop: spacing.sm },
  section: { gap: spacing.md },
  wrap: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
});
