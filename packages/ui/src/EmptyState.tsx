import type { ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { Icon, type IconName } from './Icon';
import { Text } from './Text';
import { colors, radius, spacing } from './tokens';

export type EmptyStateProps = {
  icon: IconName;
  title: string;
  message?: string;
  action?: ReactNode;
};

/** Estado vazio no padrão do fim do baralho ("Você viu todos os passeios"). */
export function EmptyState({ icon, title, message, action }: EmptyStateProps) {
  return (
    <View style={styles.box}>
      <View style={styles.badge}>
        <Icon name={icon} size={34} strokeWidth={2.2} color={colors.primary} />
      </View>
      <Text variant="title" align="center" style={styles.title}>
        {title}
      </Text>
      {message ? (
        <Text color="muted" align="center">
          {message}
        </Text>
      ) : null}
      {action ? <View style={styles.action}>{action}</View> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  box: {
    alignItems: 'center',
    justifyContent: 'center',
    gap: spacing.md,
    padding: spacing.xxxl,
    borderRadius: radius.xxl,
    backgroundColor: colors.surfaceAlt,
  },
  badge: {
    width: 72,
    height: 72,
    borderRadius: radius.pill,
    backgroundColor: colors.primarySoft,
    alignItems: 'center',
    justifyContent: 'center',
  },
  title: { fontSize: 22, lineHeight: 27 },
  action: { marginTop: spacing.sm, alignSelf: 'stretch' },
});
