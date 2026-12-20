import { Pressable, StyleSheet } from 'react-native';

import { colors, Icon, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

type Props = { name: string; rating?: number; onPress: () => void };

/** "Já foi? Avaliar" embaixo do passeio ou, depois de avaliado, a nota dada (RF-32). */
export function RateLine({ name, rating, onPress }: Props) {
  const { t } = useTranslation();
  const label = rating ? t('itinerary.rated', { rating }) : t('itinerary.rateSeal');
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${label}: ${name}`}
      onPress={onPress}
      style={({ pressed }) => [styles.line, pressed && styles.pressed]}
    >
      <Icon name="star" size={16} filled={!!rating} color={rating ? colors.star : colors.primary} />
      <Text variant="label" color={rating ? 'muted' : 'primary'}>
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  line: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    minHeight: 44,
    paddingHorizontal: spacing.md,
    borderTopWidth: 1,
    borderTopColor: colors.divider,
  },
  pressed: { opacity: 0.6 },
});
