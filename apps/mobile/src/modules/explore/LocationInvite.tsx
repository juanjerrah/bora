import { StyleSheet, View } from 'react-native';

import { Button, colors, Icon, radius, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

type Props = { blocked: boolean; busy: boolean; onAllow: () => void; onDismiss: () => void };

/** Explica para que serve a localização antes de o sistema pedir a permissão (RF-11, RNF-04). */
export function LocationInvite({ blocked, busy, onAllow, onDismiss }: Props) {
  const { t } = useTranslation();
  return (
    <View style={styles.card}>
      <View style={styles.row}>
        <View style={styles.badge}>
          <Icon name="navigation" size={22} strokeWidth={2.2} color={colors.primary} />
        </View>
        <View style={styles.text}>
          <Text variant="subheading">{t('explore.inviteTitle')}</Text>
          <Text variant="bodySmall" color="inkSecondary">
            {blocked ? t('explore.inviteBlocked') : t('explore.inviteMessage')}
          </Text>
        </View>
      </View>
      <View style={styles.actions}>
        <Button label={blocked ? t('explore.openSettings') : t('explore.allow')} loading={busy} onPress={onAllow} />
        <Button label={t('explore.notNow')} variant="ghost" onPress={onDismiss} />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    gap: spacing.lg,
    padding: spacing.lg,
    borderRadius: radius.xl,
    borderWidth: 1,
    borderColor: colors.infoBorder,
    backgroundColor: colors.infoSurface,
  },
  row: { flexDirection: 'row', gap: spacing.md },
  badge: {
    width: 44,
    height: 44,
    borderRadius: radius.md,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.surface,
  },
  text: { flex: 1, gap: spacing.xs },
  actions: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
});
