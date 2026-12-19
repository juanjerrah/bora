import type { DayPeriod, ItineraryItem } from '@bora/api-client';
import { useState } from 'react';
import { Modal, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Button, ChoiceChip, colors, radius, spacing, Text } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

import { maxDays, periods } from './plan';
import type { ItineraryChange } from './queries';

type Props = {
  item: ItineraryItem;
  days: number;
  /** Dia aberto na tela, sugerido para quem ainda não tem um. */
  currentDay: number;
  onChange: (c: ItineraryChange) => void;
  onClose: () => void;
};

/** Folha "Escolher dia": dia, período, deixar sem dia ou tirar do roteiro (RF-31). */
export function DaySheet({ item, days, currentDay, onChange, onClose }: Props) {
  const { t } = useTranslation();
  const insets = useSafeAreaInsets();
  const [day, setDay] = useState(item.day ?? currentDay);
  // Sem escolha, a API usa o melhor horário do passeio.
  const [period, setPeriod] = useState<DayPeriod | undefined>(item.period ?? undefined);
  const { id: placeId, name, best_time } = item.place;
  const apply = (c: ItineraryChange) => {
    onChange(c);
    onClose();
  };
  return (
    <Modal transparent animationType="slide" statusBarTranslucent navigationBarTranslucent onRequestClose={onClose}>
      <Pressable style={styles.backdrop} accessibilityRole="button" accessibilityLabel={t('common.cancel')} onPress={onClose} />
      <View style={[styles.sheet, { paddingBottom: insets.bottom + spacing.lg }]} accessibilityViewIsModal>
        <View>
          <Text variant="heading" accessibilityRole="header" numberOfLines={2}>
            {name}
          </Text>
          <Text variant="caption" color="muted">
            {t('itinerary.bestAt', { time: t(`bestTimes.${best_time}`) })}
          </Text>
        </View>
        <View style={styles.group}>
          <Text variant="subheading">{t('itinerary.which')}</Text>
          <ScrollView horizontal showsHorizontalScrollIndicator={false} style={styles.bleed} contentContainerStyle={styles.chips}>
            {Array.from({ length: Math.min(days + 1, maxDays) }, (_, i) => i + 1).map((d) => (
              <ChoiceChip
                key={d}
                label={t(d > days ? 'itinerary.newDay' : 'itinerary.day', { day: d })}
                selected={d === day}
                onPress={() => setDay(d)}
              />
            ))}
          </ScrollView>
        </View>
        <View style={styles.group}>
          <Text variant="subheading">{t('itinerary.when')}</Text>
          <View style={styles.wrap}>
            {periods.map((p) => (
              <ChoiceChip
                key={p}
                label={t(`periods.${p}`)}
                selected={p === period}
                onPress={() => setPeriod(p === period ? undefined : p)}
              />
            ))}
          </View>
        </View>
        <Button label={t('common.save')} size="lg" onPress={() => apply({ type: 'move', placeId, day, period })} />
        <View style={styles.more}>
          {item.day !== null ? (
            <Button label={t('itinerary.leaveNoDay')} variant="ghost" onPress={() => apply({ type: 'move', placeId, day: null })} />
          ) : null}
          <Button label={t('itinerary.removePlace')} variant="ghost" onPress={() => apply({ type: 'remove', placeId })} />
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, backgroundColor: 'rgba(21, 32, 31, 0.4)' },
  sheet: {
    gap: spacing.xl,
    marginTop: -radius.xxl,
    padding: spacing.xl,
    paddingTop: spacing.xxl,
    borderTopLeftRadius: radius.xxl,
    borderTopRightRadius: radius.xxl,
    backgroundColor: colors.surface,
  },
  group: { gap: spacing.md },
  bleed: { marginHorizontal: -spacing.xl },
  chips: { gap: spacing.sm, paddingHorizontal: spacing.xl },
  wrap: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
  more: { alignItems: 'center' },
});
