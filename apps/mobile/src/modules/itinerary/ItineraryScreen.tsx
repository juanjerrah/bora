import type { Itinerary, ItineraryItem } from '@bora/api-client';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { type ReactNode, useState } from 'react';
import { Alert, Pressable, StyleSheet, View } from 'react-native';
import { ScrollView } from 'react-native-gesture-handler';
import { SafeAreaView } from 'react-native-safe-area-context';

import { Button, colors, EmptyState, fontFamily, hitTarget, Icon, radius, screenPadding, shadows, Skeleton, spacing, Text } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { useTranslation } from '@/shared/i18n';
import { useItinerary } from '@/shared/itinerary';
import { LoadError } from '@/shared/LoadError';
import { useMyRatings } from '@/shared/reviews';

import { DaySheet } from './DaySheet';
import { PlaceLine } from './PlaceLine';
import { itemsOf, maxDays, mayHaveGone } from './plan';
import { type ItineraryChange, useChangeItinerary } from './queries';
import { RateLine } from './RateLine';
import { ReorderList } from './ReorderList';

/** Meu roteiro num destino: dias, períodos e "Ainda sem dia" (RF-30 e RF-31). */
export function ItineraryScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { id } = useLocalSearchParams<{ id: string }>();
  const { data, error, refetch } = useItinerary(id);
  const discover = () => router.navigate({ pathname: '/descobrir/[id]', params: { id } });
  return (
    <SafeAreaView style={styles.safe} edges={['top', 'bottom']}>
      <View style={styles.bar}>
        <BackButton />
      </View>
      <ScrollView contentContainerStyle={styles.content}>
        <View>
          <Text variant="display" accessibilityRole="header">
            {t('itinerary.mine')}
          </Text>
          {data ? (
            <Text variant="bodySmall" color="muted">
              {data.destination.name} · {t('destination.places', { count: data.items.length })}
            </Text>
          ) : null}
        </View>
        {data?.items.length ? (
          <Plan itinerary={data} onDiscover={discover} />
        ) : error && !data ? (
          <LoadError error={error} onRetry={() => void refetch()} />
        ) : data === undefined ? (
          <View style={styles.list}>
            <Skeleton height={48} radius={radius.lg} />
            <Skeleton height={74} radius={radius.lg} />
            <Skeleton height={74} radius={radius.lg} />
          </View>
        ) : (
          <EmptyState
            icon="heart"
            title={t('itinerary.detailEmptyTitle')}
            message={t('itinerary.detailEmptyMessage')}
            action={<Button label={t('itinerary.discover')} size="lg" fullWidth onPress={discover} />}
          />
        )}
      </ScrollView>
    </SafeAreaView>
  );
}

function Plan({ itinerary, onDiscover }: { itinerary: Itinerary; onDiscover: () => void }) {
  const { t } = useTranslation();
  const router = useRouter();
  const { destination, days, items, month } = itinerary;
  const ratings = useMyRatings();
  const change = useChangeItinerary(destination.id);
  const [picked, setPicked] = useState(1);
  const [choosing, setChoosing] = useState<ItineraryItem>();
  const day = Math.min(picked, days);
  const ofDay = itemsOf(items, day);
  const noDay = itemsOf(items, null);

  const openPlace = (placeId: string) => router.push({ pathname: '/passeio/[id]', params: { id: placeId } });
  const rate = (placeId: string) => router.push({ pathname: '/avaliar/[id]', params: { id: placeId, from: 'roteiro' } });
  // Em todas as linhas ou em nenhuma: a lista arrastável conta com linhas da mesma altura.
  const rateLine = ({ id, name }: ItineraryItem['place']) =>
    mayHaveGone(month) ? <RateLine name={name} rating={ratings[id]} onPress={() => rate(id)} /> : undefined;
  const move = (item: ItineraryItem, index: number) =>
    change.mutate({ type: 'move', placeId: item.place.id, day: item.day, index });
  const apply = (c: ItineraryChange) =>
    change.mutate(c, {
      // Mostra o dia em que o passeio caiu.
      onSuccess: () => c.type === 'move' && c.day && setPicked(c.day),
    });
  const removeDay = () => {
    const remove = () => change.mutate({ type: 'removeDay', day });
    if (!ofDay.length) return remove();
    Alert.alert(t('itinerary.removeDayTitle', { day }), t('itinerary.removeDayMessage'), [
      { text: t('common.cancel'), style: 'cancel' },
      { text: t('itinerary.remove'), style: 'destructive', onPress: remove },
    ]);
  };

  return (
    <>
      <PlanCards itinerary={itinerary} onRefine={() => router.push({ pathname: '/roteiro/[id]/refinar', params: { id: destination.id } })} />

      <View style={styles.tabs} accessibilityRole="tablist">
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.tabList}>
          {Array.from({ length: days }, (_, i) => i + 1).map((d) => (
            <Pressable
              key={d}
              accessibilityRole="tab"
              accessibilityState={{ selected: d === day }}
              onPress={() => setPicked(d)}
              style={[styles.tab, d === day && styles.tabOn]}
            >
              <Text variant="bodyStrong" color={d === day ? 'primary' : 'muted'} style={styles.tabText}>
                {t('itinerary.day', { day: d })}
              </Text>
            </Pressable>
          ))}
        </ScrollView>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={t('itinerary.addDay')}
          accessibilityState={{ disabled: days >= maxDays }}
          disabled={days >= maxDays || change.isPending}
          onPress={() => change.mutate({ type: 'addDay' }, { onSuccess: (it) => setPicked(it.days) })}
          style={({ pressed }) => [styles.addDay, (pressed || days >= maxDays) && styles.dim]}
        >
          <Icon name="plus" size={20} strokeWidth={2.4} color={colors.primary} />
        </Pressable>
      </View>

      {change.error ? <LoadError error={change.error} onRetry={() => change.mutate(change.variables)} /> : null}

      {ofDay.length ? (
        <ReorderList
          key={day}
          items={ofDay}
          keyOf={(i) => i.place.id}
          gap={spacing.md}
          onMove={move}
          renderItem={(item, index, grip) => (
            <View style={styles.item}>
              <Text variant="micro" color="primary" style={styles.period}>
                {item.period ? t(`periods.${item.period}`) : ''}
              </Text>
              <View style={styles.flex}>
                <PlaceLine place={item.place} onPress={() => openPlace(item.place.id)} footer={rateLine(item.place)}>
                  {grip(
                    <Handle
                      name={item.place.name}
                      onPress={() => setChoosing(item)}
                      onUp={index > 0 ? () => move(item, index - 1) : undefined}
                      onDown={index < ofDay.length - 1 ? () => move(item, index + 1) : undefined}
                    />,
                  )}
                </PlaceLine>
              </View>
            </View>
          )}
        />
      ) : (
        <Text color="muted">{t('itinerary.dayEmpty', { day })}</Text>
      )}
      {days > 1 ? (
        <View style={styles.removeDay}>
          <Button label={t('itinerary.removeDay', { day })} variant="ghost" disabled={change.isPending} onPress={removeDay} />
        </View>
      ) : null}

      {noDay.length ? (
        <View style={styles.list}>
          <Text variant="subheading" color="muted" accessibilityRole="header">
            {t('itinerary.noDay')}
          </Text>
          {noDay.map((item) => (
            <PlaceLine key={item.place.id} place={item.place} dashed onPress={() => openPlace(item.place.id)}>
              <Pressable
                accessibilityRole="button"
                accessibilityLabel={`${t('itinerary.chooseDay')}: ${item.place.name}`}
                onPress={() => setChoosing(item)}
                style={({ pressed }) => [styles.choose, pressed && styles.dim]}
              >
                <Text variant="micro" color="primary" style={styles.chooseText}>
                  {t('itinerary.chooseDay')}
                </Text>
              </Pressable>
            </PlaceLine>
          ))}
        </View>
      ) : null}

      <View style={styles.actions}>
        <View style={styles.flex}>
          <Button
            label={t('itinerary.onMap')}
            icon="map"
            variant="secondary"
            size="lg"
            fullWidth
            onPress={() => router.push({ pathname: '/roteiro/[id]/mapa', params: { id: destination.id } })}
          />
        </View>
        <View style={styles.flex}>
          <Button label={t('itinerary.discoverMore')} size="lg" fullWidth onPress={onDiscover} />
        </View>
      </View>

      {choosing ? (
        <DaySheet
          item={choosing}
          days={days}
          currentDay={day}
          rating={ratings[choosing.place.id]}
          onChange={apply}
          onRate={() => {
            setChoosing(undefined);
            rate(choosing.place.id);
          }}
          onClose={() => setChoosing(undefined)}
        />
      ) : null}
    </>
  );
}

/** Otimizar com IA pede ao menos 3 passeios (design: Otimizar · 0). */
const minToOptimize = 3;

/**
 * Os dois caminhos: Refinar (grátis, só regras) e Otimizar com IA (Pro). O Refinar mostra a viagem
 * gravada depois de refinado. O Otimizar ainda não existe: avisa que vem aí.
 */
function PlanCards({ itinerary: { month, days, free_time, items }, onRefine }: { itinerary: Itinerary; onRefine: () => void }) {
  const { t } = useTranslation();
  const refined = month && free_time ? `${t('refine.trip', { count: days, month: t(`months.${month}`) })} · ${t(`freeTimes.${free_time}`)}` : undefined;
  const few = items.length < minToOptimize;
  const soon = () => Alert.alert(t('itinerary.optimizeSoonTitle'), t('itinerary.optimizeSoonMessage'));
  return (
    <View style={styles.cards}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`${t('itinerary.refine')}, ${t('itinerary.free')}: ${refined ?? t('itinerary.refineText')}`}
        onPress={onRefine}
        style={({ pressed }) => [styles.card, styles.refine, pressed && styles.dim]}
      >
        <View style={[styles.badge, styles.badgeFree]}>
          <Text variant="micro" style={styles.badgeFreeText}>
            {t('itinerary.free')}
          </Text>
        </View>
        <Text variant="subheading">{t('itinerary.refine')}</Text>
        <Text variant="micro" color="inkSecondary" style={styles.cardText}>
          {refined ?? t('itinerary.refineText')}
        </Text>
      </Pressable>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`${t('itinerary.optimize')}, ${t('itinerary.pro')}: ${t(few ? 'itinerary.optimizeFew' : 'itinerary.optimizeText')}`}
        accessibilityState={{ disabled: few }}
        disabled={few}
        onPress={soon}
        style={({ pressed }) => [styles.card, few ? styles.optimizeOff : styles.optimize, pressed && styles.dim]}
      >
        <View style={[styles.badge, few ? styles.badgeOff : styles.badgePro]}>
          <Text variant="micro" style={few ? styles.badgeOffText : styles.badgeProText}>
            {t('itinerary.pro')}
          </Text>
        </View>
        <Text variant="subheading" color={few ? 'muted' : 'onPrimary'}>
          {t('itinerary.optimize')}
        </Text>
        <Text variant="micro" style={[styles.cardText, { color: few ? colors.inkSecondary : '#E3F3F0' }]}>
          {t(few ? 'itinerary.optimizeFew' : 'itinerary.optimizeText')}
        </Text>
      </Pressable>
    </View>
  );
}

type HandleProps = { name: string; onPress: () => void; onUp?: () => void; onDown?: () => void };

/** Alça do passeio: arrastar reordena, tocar abre "Escolher dia". O leitor de tela ganha ações. */
function Handle({ name, onPress, onUp, onDown }: HandleProps): ReactNode {
  const { t } = useTranslation();
  const actions = [
    onUp && { name: 'up', label: t('itinerary.moveUp'), run: onUp },
    onDown && { name: 'down', label: t('itinerary.moveDown'), run: onDown },
  ].filter((a) => !!a);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={t('itinerary.move', { name })}
      accessibilityHint={t('itinerary.moveHint')}
      accessibilityActions={actions.map(({ name: n, label }) => ({ name: n, label }))}
      onAccessibilityAction={(e) => actions.find((a) => a.name === e.nativeEvent.actionName)?.run()}
      onPress={onPress}
      style={({ pressed }) => [styles.handle, pressed && styles.dim]}
    >
      <Icon name="grip" size={20} strokeWidth={3} color={colors.subtle} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  safe: { flex: 1, backgroundColor: colors.surface },
  bar: { paddingHorizontal: spacing.sm, paddingTop: spacing.sm },
  content: { gap: spacing.xl, paddingHorizontal: screenPadding, paddingTop: spacing.sm, paddingBottom: spacing.xxxl },
  list: { gap: spacing.md },
  cards: { flexDirection: 'row', gap: 10 },
  card: { flex: 1, gap: 6, padding: spacing.md, borderRadius: radius.lg },
  refine: { borderWidth: 1, borderColor: colors.infoBorder, backgroundColor: colors.infoSurface },
  optimize: { backgroundColor: colors.primary },
  optimizeOff: { backgroundColor: colors.surfaceAlt },
  cardText: { fontFamily: fontFamily.regular, lineHeight: 16 },
  badge: { alignSelf: 'flex-start', height: 22, justifyContent: 'center', paddingHorizontal: spacing.sm, borderRadius: radius.pill },
  badgeFree: { backgroundColor: colors.surface },
  badgeFreeText: { color: '#0F5F58', fontSize: 11 },
  // O selo PRO usa o fundo Sol claro com texto Sol (nota "planos" do design).
  badgePro: { backgroundColor: '#FFE3D6' },
  badgeProText: { color: '#B4451F', fontSize: 11, letterSpacing: 0.3 },
  badgeOff: { backgroundColor: colors.surface },
  badgeOffText: { color: colors.muted, fontSize: 11, letterSpacing: 0.3 },
  tabs: { flexDirection: 'row', alignItems: 'center', gap: spacing.xs, padding: spacing.xs, borderRadius: radius.lg, backgroundColor: colors.surfaceAlt },
  tabList: { flexGrow: 1, gap: spacing.xs },
  tab: { flexGrow: 1, minWidth: 76, height: hitTarget, alignItems: 'center', justifyContent: 'center', paddingHorizontal: spacing.md, borderRadius: radius.sm },
  tabOn: { backgroundColor: colors.surface, boxShadow: shadows.soft },
  tabText: { fontSize: 14 },
  addDay: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center' },
  dim: { opacity: 0.5 },
  item: { flexDirection: 'row', alignItems: 'center', gap: spacing.md },
  period: { width: 62 },
  handle: { width: hitTarget, height: 64, alignItems: 'center', justifyContent: 'center' },
  removeDay: { alignItems: 'flex-start', marginLeft: -spacing.lg, marginTop: -spacing.md },
  choose: { minHeight: hitTarget, justifyContent: 'center', paddingHorizontal: spacing.md },
  chooseText: { fontSize: 13 },
  actions: { flexDirection: 'row', gap: 10 },
});
