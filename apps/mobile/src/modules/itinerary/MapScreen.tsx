import type { Itinerary, ItineraryItem, Place } from '@bora/api-client';
import { useLocalSearchParams, usePreventRemove, useRouter } from 'expo-router';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import { ActivityIndicator, Alert, Linking, Platform, Pressable, StyleSheet, useWindowDimensions, View } from 'react-native';
import { ScrollView } from 'react-native-gesture-handler';
import MapView, { Polyline } from 'react-native-maps';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import { Button, colors, dayColors, EmptyState, hitTarget, Icon, type IconName, radius, shadows, spacing, Text, unscheduledColor } from '@bora/ui';

import { errorKey } from '@/shared/api/call';
import { BackButton } from '@/shared/BackButton';
import { mapsAvailable } from '@/shared/config';
import { type DaysDraft, setDaysDraft, useDaysDraft } from '@/shared/daysDraft';
import { useTranslation } from '@/shared/i18n';
import { useItinerary } from '@/shared/itinerary';
import { LoadError } from '@/shared/LoadError';
import { PlacePhoto } from '@/shared/PlacePhoto';
import { Sheet } from '@/shared/Sheet';
import { useLocation } from '@/shared/useLocation';

import { DropPin } from './DropPin';
import { mapStyle } from './mapStyle';
import { addTo, estimateLeg, itemsOf, moveTo, toPlan } from './plan';
import { useSaveDays } from './queries';
import { ReorderList } from './ReorderList';

const colorOf = (day: number | null) => (day === null ? unscheduledColor : dayColors[(day - 1) % dayColors.length]!);
const at = ({ place }: ItineraryItem) => ({ latitude: place.lat, longitude: place.lng });
const daysOf = (n: number) => Array.from({ length: n }, (_, i) => i + 1);

/**
 * Seu roteiro por dias, no mapa (RF-34). Vem do Refinar, com os dias que as regras montaram e
 * ainda não gravados, ou do Meu roteiro, com os dias como estão. Nada é gravado até "Salvar".
 */
export function MapScreen() {
  const { t } = useTranslation();
  const { id, from } = useLocalSearchParams<{ id: string; from?: string }>();
  const { data, error, refetch } = useItinerary(id);
  const stored = useDaysDraft((s) => s.draft);
  const draft = from === 'refinar' && stored?.destinationId === id ? stored : undefined;
  if (data && (draft || data.items.length)) return <DaysMap itinerary={data} draft={draft} />;
  return (
    <SafeAreaView style={styles.plain}>
      <BackButton />
      {error && !data ? (
        <LoadError error={error} onRetry={() => void refetch()} />
      ) : data !== undefined ? (
        <EmptyState icon="map" title={t('itinerary.detailEmptyTitle')} message={t('itinerary.detailEmptyMessage')} />
      ) : null}
    </SafeAreaView>
  );
}

/** 'all' é "Todos"; um número é o dia. */
type Shown = 'all' | number;
type Snapshot = { items: ItineraryItem[]; added: Place[] };

function DaysMap({ itinerary, draft }: { itinerary: Itinerary; draft?: DaysDraft }) {
  const { t } = useTranslation();
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { height } = useWindowDimensions();
  const map = useRef<MapView>(null);
  const { destination } = itinerary;
  const days = draft ? draft.trip.days : itinerary.days;
  const month = draft ? draft.trip.month : itinerary.month;
  const initial = draft ? draft.items : itinerary.items;

  const [items, setItems] = useState(initial);
  const [added, setAdded] = useState<Place[]>([]);
  const [previous, setPrevious] = useState<Snapshot>();
  const [toast, setToast] = useState<string>();
  const [view, setView] = useState<Shown>('all');
  const [selectedId, setSelectedId] = useState<string>();
  const [menuId, setMenuId] = useState<string>();
  const [collapsed, setCollapsed] = useState(false);
  const [topHeight, setTopHeight] = useState(150);
  const { enabled: canLocate, state: location, locate } = useLocation();
  const [locating, setLocating] = useState(false);

  // Salvar ou descartar libera a saída; o aviso de mudanças perdidas não vale mais.
  const [leaving, setLeaving] = useState(false);
  const dirty = items !== initial;
  const allowLeaving = usePreventRemove(dirty && !leaving, ({ repeat }) => {
    Alert.alert(t('days.discardTitle'), t('days.discardMessage'), [
      { text: t('days.keep'), style: 'cancel' },
      {
        text: t('days.discard'),
        style: 'destructive',
        onPress: () => {
          setLeaving(true);
          repeat();
        },
      },
    ]);
  });
  const save = useSaveDays(destination.id, () => {
    setLeaving(true);
    allowLeaving();
    if (draft) {
      setDaysDraft(undefined);
      router.dismissTo({ pathname: '/roteiro/[id]', params: { id: destination.id } });
    } else {
      router.back();
    }
  });

  useEffect(() => {
    if (!toast) return;
    const timer = setTimeout(() => setToast(undefined), 8000);
    return () => clearTimeout(timer);
  }, [toast]);

  const sheetHeight = !mapsAvailable ? height - topHeight : collapsed ? 116 + insets.bottom : Math.round(height * 0.46);
  const dayList = daysOf(days);
  const noDay = itemsOf(items, null);
  const shown = view === 'all' ? items : itemsOf(items, view);
  const selected = items.find((i) => i.place.id === selectedId);
  const menuItem = items.find((i) => i.place.id === menuId);
  const suggestions = (draft?.suggestions ?? []).filter((s) => !items.some((i) => i.place.id === s.id));
  const total = items.length;

  const commit = (next: ItineraryItem[], message: string, nextAdded = added) => {
    setPrevious({ items, added });
    setItems(next);
    setAdded(nextAdded);
    setToast(message);
    setMenuId(undefined);
  };
  const undo = () => {
    if (!previous) return;
    setItems(previous.items);
    setAdded(previous.added);
    setPrevious(undefined);
    setToast(undefined);
  };
  const move = (placeId: string, day: number | null, index?: number) => {
    const item = items.find((i) => i.place.id === placeId);
    if (!item) return;
    const next = moveTo(items, placeId, day, index);
    const name = item.place.name;
    const message =
      item.day === day && day !== null
        ? t('days.reordered', { day })
        : day === null
          ? t('days.toNoDay', { name })
          : t('days.movedTo', { name, day });
    commit(next, message);
  };
  const add = (place: Place, day: number) => {
    commit(addTo(items, place, day), t('days.added', { name: place.name, day }), [...added, place]);
    setSelectedId(place.id);
  };

  const fit = (list: ItineraryItem[], animated = true) => {
    const points = (list.length ? list : items).map(at);
    if (!points.length) return;
    if (points.length === 1) {
      map.current?.animateCamera({ center: points[0], zoom: 14 }, { duration: animated ? 300 : 0 });
      return;
    }
    map.current?.fitToCoordinates(points, { edgePadding: { top: 40, bottom: 40, left: 56, right: 56 }, animated });
  };
  const pick = (v: Shown) => {
    setView(v);
    setCollapsed(false);
    const list = v === 'all' ? items : itemsOf(items, v);
    setSelectedId(v === 'all' ? undefined : list[0]?.place.id);
    fit(list);
  };
  const select = (item: ItineraryItem) => {
    setSelectedId(item.place.id);
    map.current?.animateCamera({ center: at(item) }, { duration: 300 });
  };
  const goToMe = async () => {
    setLocating(true);
    const { permission, position } = await locate().finally(() => setLocating(false));
    if (position) {
      map.current?.animateCamera({ center: { latitude: position.lat, longitude: position.lng } }, { duration: 300 });
    } else if (permission === 'granted') {
      Alert.alert(t('explore.nearFailed'));
    } else if (permission === 'blocked') {
      Alert.alert(t('map.myLocation'), t('explore.inviteBlocked'), [
        { text: t('explore.notNow'), style: 'cancel' },
        { text: t('explore.openSettings'), onPress: () => void Linking.openSettings() },
      ]);
    }
  };
  const onSave = () =>
    save.mutate({
      plan: toPlan(items, days),
      trip: draft && { ...draft.trip, changes: [...draft.changes, ...added.map((p) => ({ add: p.id }))] },
    });

  const tripLabel = month ? t('refine.trip', { count: days, month: t(`months.${month}`) }) : t('itinerary.days', { count: days });
  const countLabel = (day: number) => {
    const n = itemsOf(items, day).length;
    return n ? t('destination.places', { count: n }) : t('days.free');
  };
  const rowOf = (item: ItineraryItem, index: number, grip?: (handle: ReactNode) => ReactNode) => (
    <StopRow
      item={item}
      index={index}
      selected={item.place.id === selectedId}
      onPress={() => select(item)}
      onMore={() => setMenuId(item.place.id)}
      grip={grip}
    />
  );
  const dayRows = (day: number) => {
    const list = itemsOf(items, day);
    if (!list.length) return null;
    return (
      <ReorderList
        key={`${day}-${list.map((i) => i.place.id).join()}`}
        items={list}
        keyOf={(i) => i.place.id}
        gap={spacing.sm}
        onMove={(item, to) => move(item.place.id, day, to)}
        renderItem={(item, index, grip) => rowOf(item, index, grip)}
      />
    );
  };

  const showLeg = mapsAvailable && view !== 'all' && selected?.day === view && !toast;
  const floating = sheetHeight + spacing.md;

  return (
    <View style={styles.flex}>
      {mapsAvailable ? (
        <MapView
          ref={map}
          style={StyleSheet.absoluteFill}
          initialRegion={{ latitude: items[0]?.place.lat ?? 0, longitude: items[0]?.place.lng ?? 0, latitudeDelta: 0.2, longitudeDelta: 0.2 }}
          onMapReady={() => fit(shown, false)}
          mapPadding={{ top: topHeight, bottom: sheetHeight, left: 0, right: 0 }}
          userInterfaceStyle="light"
          customMapStyle={mapStyle}
          toolbarEnabled={false}
          showsCompass={false}
          showsPointsOfInterests={false}
          showsUserLocation={location?.permission === 'granted'}
          showsMyLocationButton={false}
          accessibilityLabel={view === 'all' ? t('days.mapAll', { count: days }) : t('days.mapDay', { day: view })}
        >
          {dayList
            .filter((d) => (view === 'all' || view === d) && itemsOf(items, d).length > 1)
            .map((d) => (
              <Polyline key={d} coordinates={itemsOf(items, d).map(at)} strokeColor={colorOf(d)} strokeWidth={3} lineDashPattern={[6, 8]} />
            ))}
          {shown.map((item) => (
            <DropPin
              key={item.place.id}
              place={item.place}
              color={colorOf(item.day)}
              label={item.day === null ? '•' : String(itemsOf(items, item.day).indexOf(item) + 1)}
              selected={item.place.id === selectedId}
              compact={view === 'all'}
              zIndex={item.place.id === selectedId ? 3 : item.day === null ? 1 : 2}
              onPress={() => select(item)}
            />
          ))}
        </MapView>
      ) : null}

      <View
        style={[styles.top, { paddingTop: insets.top + spacing.sm }, !mapsAvailable && styles.topPlain]}
        pointerEvents="box-none"
        onLayout={(e) => setTopHeight(Math.round(e.nativeEvent.layout.height))}
      >
        <View style={styles.bar}>
          <BackButton />
          <View style={styles.flex}>
            <Text variant="subheading" accessibilityRole="header">
              {t('days.title')}
            </Text>
            <Text variant="caption" color="muted" numberOfLines={1}>
              {[destination.name, tripLabel, t('destination.places', { count: total })].join(' · ')}
            </Text>
          </View>
        </View>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} style={styles.bleed} contentContainerStyle={styles.chips}>
          <DayChip label={t('days.all')} sub={t('itinerary.days', { count: days })} on={view === 'all'} onPress={() => pick('all')} />
          {dayList.map((d) => (
            <DayChip key={d} label={t('itinerary.day', { day: d })} sub={countLabel(d)} dot={colorOf(d)} on={view === d} onPress={() => pick(d)} />
          ))}
        </ScrollView>
        {mapsAvailable ? (
          <View style={styles.tools} pointerEvents="box-none">
            <Tool icon="navigation" label={t('map.fit')} onPress={() => fit(shown)} />
            {canLocate ? <Tool icon="locate" label={t('map.myLocation')} busy={locating} onPress={() => void goToMe()} /> : null}
          </View>
        ) : null}
      </View>

      {showLeg && selected ? <LegCard items={itemsOf(items, view)} item={selected} bottom={floating} /> : null}

      <View style={[styles.sheet, { height: sheetHeight }]}>
        {mapsAvailable ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={collapsed ? t('days.openList') : t('days.closeList')}
            onPress={() => setCollapsed((c) => !c)}
            style={styles.handleBox}
          >
            <View style={styles.handle} />
          </Pressable>
        ) : null}
        <View style={styles.sheetHead}>
          <View style={styles.flex}>
            <Text variant="heading" accessibilityRole="header">
              {view === 'all'
                ? t('days.allTitle')
                : itemsOf(items, view).length
                  ? t('itinerary.day', { day: view })
                  : `${t('itinerary.day', { day: view })} · ${t('days.free')}`}
            </Text>
            <Text variant="caption" color="muted">
              {t(view === 'all' ? 'days.hintAll' : 'days.hintDay')}
            </Text>
          </View>
          <Button label={t('common.save')} loading={save.isPending} disabled={!draft && !dirty} onPress={onSave} />
        </View>
        {save.error ? (
          <Text variant="bodySmall" color="danger" accessibilityRole="alert" style={styles.error}>
            {t(errorKey(save.error))}
          </Text>
        ) : null}
        <ScrollView contentContainerStyle={[styles.list, { paddingBottom: insets.bottom + spacing.xl }]}>
          {view === 'all' ? (
            <>
              {dayList.map((d) => (
                <View key={d} style={styles.group}>
                  <DayHead day={d} sub={countLabel(d)} />
                  {dayRows(d) ?? (
                    <Text variant="bodySmall" color="muted" style={styles.empty}>
                      {t('days.emptyAll')}
                    </Text>
                  )}
                </View>
              ))}
              {noDay.length ? (
                <View style={styles.group}>
                  <DayHead day={null} sub={t('destination.places', { count: noDay.length })} />
                  {noDay.map((item, i) => (
                    <View key={item.place.id}>{rowOf(item, i)}</View>
                  ))}
                </View>
              ) : null}
            </>
          ) : (
            (dayRows(view) ?? (
              <View style={styles.group}>
                <Text variant="bodySmall" color="muted" style={styles.empty}>
                  {t(suggestions.length ? 'days.emptyDay' : 'days.emptyAll')}
                </Text>
                {suggestions.map((place) => (
                  <Suggestion key={place.id} place={place} day={view} onAdd={() => add(place, view)} />
                ))}
              </View>
            ))
          )}
        </ScrollView>
      </View>

      {toast ? (
        <View style={[styles.toast, { bottom: floating }]} accessibilityRole="alert" accessibilityLiveRegion="polite">
          <Text variant="bodySmall" style={styles.toastText}>
            {toast}
          </Text>
          {previous ? (
            <Pressable accessibilityRole="button" onPress={undo} hitSlop={4} style={styles.toastAction}>
              <Text variant="bodyStrong" style={styles.toastActionText}>
                {t('refine.undo')}
              </Text>
            </Pressable>
          ) : null}
        </View>
      ) : null}

      {menuItem ? (
        <MoveSheet
          item={menuItem}
          items={items}
          days={days}
          onMove={(day, index) => move(menuItem.place.id, day, index)}
          onOpen={() => {
            setMenuId(undefined);
            router.push({ pathname: '/passeio/[id]', params: { id: menuItem.place.id } });
          }}
          onClose={() => setMenuId(undefined)}
        />
      ) : null}
    </View>
  );
}

/** Minutos como "12 min" ou "1h05". */
function duration(minutes: number) {
  return minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)}h${String(minutes % 60).padStart(2, '0')}`;
}

/** O trecho até o passeio escolhido, estimado em linha reta, e "Como chegar" no app de mapas. */
function LegCard({ items, item, bottom }: { items: ItineraryItem[]; item: ItineraryItem; bottom: number }) {
  const { t } = useTranslation();
  const before = items[items.indexOf(item) - 1];
  const leg = before && estimateLeg(before.place, item.place);
  return (
    <View style={[styles.leg, { bottom, borderLeftColor: colorOf(item.day) }]} accessibilityRole="summary" accessibilityLabel={t('days.legTo', { name: item.place.name })}>
      <View style={styles.flex}>
        <Text variant="label" numberOfLines={1}>
          {before ? before.place.name : t('days.firstOfDay')} → {item.place.name}
        </Text>
        <Text variant="bodyStrong" style={{ color: colorOf(item.day) }}>
          {leg ? t(`days.${leg.mode}`, { time: duration(leg.minutes) }) : item.period ? t(`periods.${item.period}`) : ''}
        </Text>
        <Text variant="caption" color="muted" numberOfLines={1}>
          {t(before ? 'days.straight' : 'days.fromHere')}
        </Text>
      </View>
      <Pressable
        accessibilityRole="link"
        accessibilityLabel={t('days.directionsTo', { name: item.place.name })}
        onPress={() => void openDirections(item.place, before?.place)}
        style={({ pressed }) => [styles.legButton, pressed && styles.pressed]}
      >
        <Icon name="navigation" size={16} strokeWidth={2.4} color={colors.onPrimary} />
        <Text variant="label" style={styles.legButtonText}>
          {t('map.directions')}
        </Text>
      </Pressable>
    </View>
  );
}

/** "Como chegar" abre o app de mapas do celular (P-03), que é grátis. */
function openDirections(to: Place, from?: Place) {
  const origin = from ? `&origin=${from.lat},${from.lng}` : '';
  const saddr = from ? `&saddr=${from.lat},${from.lng}` : '';
  return Linking.openURL(
    Platform.OS === 'ios'
      ? `https://maps.apple.com/?daddr=${to.lat},${to.lng}${saddr}`
      : `https://www.google.com/maps/dir/?api=1&destination=${to.lat},${to.lng}${origin}`,
  ).catch(() => undefined);
}

type StopRowProps = {
  item: ItineraryItem;
  index: number;
  selected: boolean;
  onPress: () => void;
  onMore: () => void;
  grip?: (handle: ReactNode) => ReactNode;
};

/** Um passeio na lista: alça, número, foto, nome, período e o menu ⋯. */
function StopRow({ item: { place, day, period }, index, selected, onPress, onMore, grip }: StopRowProps) {
  const { t } = useTranslation();
  const when = place.full_day ? t('place.fullDay') : period ? t(`periods.${period}`) : '';
  const about = [when, place.kind].filter(Boolean).join(' · ');
  return (
    <View style={[styles.row, selected && styles.rowOn]}>
      {grip ? (
        grip(
          <View accessible accessibilityLabel={t('days.drag', { name: place.name })} style={styles.grip}>
            <Icon name="grip" size={18} strokeWidth={3} color={colors.subtle} />
          </View>,
        )
      ) : (
        <View style={styles.gripSpace} />
      )}
      <Pressable accessibilityRole="button" accessibilityLabel={`${place.name}, ${about}`} onPress={onPress} style={styles.rowMain}>
        <View style={[styles.number, { backgroundColor: colorOf(day) }]}>
          <Text variant="micro" style={styles.numberText}>
            {day === null ? '•' : index + 1}
          </Text>
        </View>
        <PlacePhoto photo={place.photos[0]} seed={place.id} style={styles.rowThumb} />
        <View style={styles.flex}>
          <Text variant="bodyStrong" numberOfLines={1}>
            {place.name}
          </Text>
          <Text variant="caption" color="muted" numberOfLines={1}>
            {about}
          </Text>
        </View>
      </Pressable>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={t('days.more', { name: place.name })}
        onPress={onMore}
        style={({ pressed }) => [styles.more, pressed && styles.pressed]}
      >
        <Icon name="more" size={20} strokeWidth={3} color={colors.inkSecondary} />
      </Pressable>
    </View>
  );
}

function DayHead({ day, sub }: { day: number | null; sub: string }) {
  const { t } = useTranslation();
  return (
    <View style={styles.dayHead} accessibilityRole="header">
      <View style={[styles.dot, { backgroundColor: colorOf(day) }]} />
      <Text variant="bodyStrong">{day === null ? t('itinerary.noDay') : t('itinerary.day', { day })}</Text>
      <Text variant="caption" color="muted">
        {sub}
      </Text>
    </View>
  );
}

function Suggestion({ place, day, onAdd }: { place: Place; day: number; onAdd: () => void }) {
  const { t } = useTranslation();
  return (
    <View style={[styles.suggestion, { borderColor: colorOf(day) }]}>
      <PlacePhoto photo={place.photos[0]} seed={place.id} style={styles.rowThumb} />
      <View style={styles.flex}>
        <Text variant="micro" color="primary">
          {t('days.suggestion')}
        </Text>
        <Text variant="bodyStrong" numberOfLines={1}>
          {place.name}
        </Text>
        <Text variant="caption" color="muted" numberOfLines={1}>
          {[place.kind, place.neighborhood].filter(Boolean).join(' · ')}
        </Text>
      </View>
      <Button label={t('days.add')} variant="secondary" accessibilityLabel={t('days.addNamed', { name: place.name, day })} onPress={onAdd} />
    </View>
  );
}

type MoveSheetProps = {
  item: ItineraryItem;
  items: ItineraryItem[];
  days: number;
  onMove: (day: number | null, index?: number) => void;
  onOpen: () => void;
  onClose: () => void;
};

/** O menu ⋯ de um passeio: subir, descer, levar a outro dia ou abrir o passeio. */
function MoveSheet({ item, items, days, onMove, onOpen, onClose }: MoveSheetProps) {
  const { t } = useTranslation();
  const day = itemsOf(items, item.day);
  const index = day.indexOf(item);
  const where =
    item.day === null ? t('itinerary.noDay') : t('days.where', { day: item.day, index: index + 1, count: day.length });
  return (
    <Sheet onClose={onClose}>
      <View style={styles.menuHead}>
        <Text variant="heading" accessibilityRole="header">
          {item.place.name}
        </Text>
        <Text variant="caption" color="muted">
          {where}
        </Text>
      </View>
      {item.day !== null ? (
        <View style={styles.menuRow}>
          <View style={styles.flex}>
            <Button label={t('days.up')} variant="secondary" fullWidth disabled={index <= 0} onPress={() => onMove(item.day, index - 1)} />
          </View>
          <View style={styles.flex}>
            <Button
              label={t('days.down')}
              variant="secondary"
              fullWidth
              disabled={index >= day.length - 1}
              onPress={() => onMove(item.day, index + 1)}
            />
          </View>
        </View>
      ) : null}
      <View style={styles.menuDays}>
        <Text variant="label" color="muted">
          {t('days.moveToDay')}
        </Text>
        <View style={styles.menuChips}>
          {[...daysOf(days), null].map((d) => {
            const here = d === item.day;
            return (
              <Pressable
                key={d ?? 'none'}
                accessibilityRole="button"
                accessibilityState={{ disabled: here }}
                disabled={here}
                onPress={() => onMove(d)}
                style={({ pressed }) => [styles.menuChip, here && styles.menuChipHere, pressed && styles.pressed]}
              >
                <View style={[styles.dot, { backgroundColor: colorOf(d) }]} />
                <Text variant="label" color={here ? 'muted' : 'ink'}>
                  {d === null ? t('itinerary.noDay') : t('itinerary.day', { day: d })}
                </Text>
              </Pressable>
            );
          })}
        </View>
      </View>
      <Button label={t('days.seePlace')} variant="ghost" onPress={onOpen} />
    </Sheet>
  );
}

function DayChip({ label, sub, dot, on, onPress }: { label: string; sub: string; dot?: string; on: boolean; onPress: () => void }) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ selected: on }}
      accessibilityLabel={`${label}, ${sub}`}
      hitSlop={4}
      onPress={onPress}
      style={[styles.chip, on && styles.chipOn]}
    >
      {dot ? <View style={[styles.dot, { backgroundColor: dot }]} /> : null}
      <View>
        <Text variant="label" color={on ? 'onPrimary' : 'ink'}>
          {label}
        </Text>
        <Text variant="caption" style={{ color: on ? colors.border : colors.muted }}>
          {sub}
        </Text>
      </View>
    </Pressable>
  );
}

function Tool({ icon, label, busy = false, onPress }: { icon: IconName; label: string; busy?: boolean; onPress: () => void }) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ busy }}
      disabled={busy}
      onPress={onPress}
      style={({ pressed }) => [styles.tool, pressed && styles.pressed]}
    >
      {busy ? <ActivityIndicator color={colors.ink} /> : <Icon name={icon} size={20} strokeWidth={2.4} />}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  plain: { flex: 1, gap: spacing.lg, paddingHorizontal: spacing.lg, backgroundColor: colors.surface },
  pressed: { opacity: 0.7 },
  top: { position: 'absolute', left: 0, right: 0, top: 0, paddingHorizontal: spacing.lg, gap: 10 },
  topPlain: { backgroundColor: colors.surface, paddingBottom: spacing.sm },
  bar: { flexDirection: 'row', alignItems: 'center', gap: 10, minHeight: 56, paddingHorizontal: 6, paddingVertical: spacing.xs, borderRadius: radius.lg, backgroundColor: colors.surface, boxShadow: shadows.card },
  bleed: { marginHorizontal: -spacing.lg, flexGrow: 0 },
  chips: { gap: spacing.sm, paddingHorizontal: spacing.lg, paddingBottom: spacing.xs },
  chip: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm, minHeight: hitTarget, paddingHorizontal: 14, paddingVertical: 6, borderRadius: radius.md, backgroundColor: colors.surface, boxShadow: shadows.soft },
  chipOn: { backgroundColor: colors.ink },
  dot: { width: 12, height: 12, borderRadius: radius.pill, borderWidth: 2, borderColor: colors.surface },
  tools: { alignItems: 'flex-end', gap: spacing.sm },
  tool: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center', borderRadius: radius.md, backgroundColor: colors.surface, boxShadow: shadows.soft },
  leg: {
    position: 'absolute',
    left: spacing.lg,
    right: spacing.lg,
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    padding: spacing.md,
    borderLeftWidth: 4,
    borderRadius: radius.lg,
    backgroundColor: colors.surface,
    boxShadow: shadows.card,
  },
  legButton: { flexDirection: 'row', alignItems: 'center', gap: 6, minHeight: hitTarget, paddingHorizontal: spacing.md, borderRadius: radius.sm, backgroundColor: colors.primary },
  legButtonText: { color: colors.onPrimary },
  sheet: {
    position: 'absolute',
    left: 0,
    right: 0,
    bottom: 0,
    borderTopLeftRadius: radius.xxl,
    borderTopRightRadius: radius.xxl,
    backgroundColor: colors.surface,
    boxShadow: shadows.card,
  },
  handleBox: { height: 28, alignItems: 'center', justifyContent: 'center' },
  handle: { width: 44, height: 5, borderRadius: radius.pill, backgroundColor: colors.outline },
  sheetHead: { flexDirection: 'row', alignItems: 'center', gap: spacing.md, paddingHorizontal: spacing.xl, paddingTop: spacing.xs, paddingBottom: spacing.md },
  error: { paddingHorizontal: spacing.xl, paddingBottom: spacing.sm },
  list: { gap: spacing.lg, paddingHorizontal: spacing.lg },
  group: { gap: spacing.sm },
  empty: { paddingHorizontal: spacing.xs },
  dayHead: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm, paddingHorizontal: spacing.xs },
  row: { flexDirection: 'row', alignItems: 'center', minHeight: 64, paddingRight: spacing.xs, borderRadius: radius.lg, borderWidth: 1, borderColor: colors.border, backgroundColor: colors.surface },
  rowOn: { borderColor: colors.primary, backgroundColor: colors.infoSurface },
  grip: { width: 36, height: 62, alignItems: 'center', justifyContent: 'center' },
  gripSpace: { width: 12 },
  rowMain: { flex: 1, flexDirection: 'row', alignItems: 'center', gap: 10, paddingVertical: spacing.sm },
  number: { width: 22, height: 22, borderRadius: radius.pill, alignItems: 'center', justifyContent: 'center' },
  numberText: { color: colors.onPrimary },
  rowThumb: { width: 44, height: 44, borderRadius: radius.sm },
  more: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center' },
  suggestion: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    padding: 10,
    borderRadius: radius.lg,
    borderWidth: 1.5,
    borderStyle: 'dashed',
    backgroundColor: colors.surfaceAlt,
  },
  toast: {
    position: 'absolute',
    left: spacing.lg,
    right: spacing.lg,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    paddingVertical: spacing.sm,
    paddingLeft: spacing.lg,
    paddingRight: spacing.sm,
    borderRadius: radius.lg,
    backgroundColor: colors.ink,
    boxShadow: shadows.card,
  },
  toastText: { flex: 1, color: colors.onPrimary },
  toastAction: { minHeight: hitTarget, justifyContent: 'center', paddingHorizontal: spacing.md },
  toastActionText: { color: '#8CC9BD' },
  menuHead: { gap: spacing.xxs },
  menuRow: { flexDirection: 'row', gap: 10 },
  menuDays: { gap: spacing.sm },
  menuChips: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
  menuChip: { flexDirection: 'row', alignItems: 'center', gap: 6, minHeight: hitTarget, paddingHorizontal: 14, borderRadius: radius.pill, borderWidth: 1.5, borderColor: colors.outline },
  menuChipHere: { borderColor: colors.border, backgroundColor: colors.surfaceAlt },
});
