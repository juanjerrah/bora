import type { Itinerary, ItineraryItem } from '@bora/api-client';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useRef, useState } from 'react';
import { ActivityIndicator, Alert, Linking, Platform, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import MapView, { Marker, Polyline } from 'react-native-maps';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import { Button, colors, dayColors, EmptyState, hitTarget, Icon, type IconName, radius, shadows, spacing, Text, unscheduledColor } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { mapsAvailable } from '@/shared/config';
import { useTranslation } from '@/shared/i18n';
import { useItinerary } from '@/shared/itinerary';
import { LoadError } from '@/shared/LoadError';
import { PlacePhoto } from '@/shared/PlacePhoto';
import { useLocation } from '@/shared/useLocation';

import { mapStyle } from './mapStyle';
import { itemsOf } from './plan';

const colorOf = (day: number | null) => (day === null ? unscheduledColor : dayColors[(day - 1) % dayColors.length]!);
const at = ({ place }: ItineraryItem) => ({ latitude: place.lat, longitude: place.lng });

/** Mapa do roteiro em tela cheia (RF-34). */
export function MapScreen() {
  const { t } = useTranslation();
  const { id } = useLocalSearchParams<{ id: string }>();
  const { data, error, refetch } = useItinerary(id);
  if (data?.items.length && mapsAvailable) return <ItineraryMap itinerary={data} />;
  return (
    <SafeAreaView style={styles.plain}>
      <BackButton />
      {!mapsAvailable ? (
        <EmptyState icon="map" title={t('map.unavailableTitle')} message={t('map.unavailableMessage')} />
      ) : error && !data ? (
        <LoadError error={error} onRetry={() => void refetch()} />
      ) : data !== undefined ? (
        <EmptyState icon="map" title={t('itinerary.detailEmptyTitle')} message={t('itinerary.detailEmptyMessage')} />
      ) : null}
    </SafeAreaView>
  );
}

/** 'all', um dia ou null para "Sem dia". */
type Filter = 'all' | number | null;

function ItineraryMap({ itinerary: { destination, days, items } }: { itinerary: Itinerary }) {
  const { t } = useTranslation();
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const map = useRef<MapView>(null);
  const [filter, setFilter] = useState<Filter>('all');
  const [selectedId, setSelectedId] = useState<string>();
  const { enabled: canLocate, state: location, locate } = useLocation();
  const [locating, setLocating] = useState(false);

  const dayList = Array.from({ length: days }, (_, i) => i + 1).filter((d) => itemsOf(items, d).length);
  const noDay = itemsOf(items, null);
  // Na ordem da viagem: dia 1, dia 2…, e no fim os sem dia.
  const pins = [...dayList.flatMap((d) => itemsOf(items, d).map((item, i) => ({ item, label: String(i + 1) }))), ...noDay.map((item) => ({ item, label: '•' }))];
  const shown = filter === 'all' ? pins : pins.filter((p) => p.item.day === filter);
  const index = Math.max(0, shown.findIndex((p) => p.item.place.id === selectedId));
  const selected = shown[index]?.item;

  const fit = (list = shown, animated = true) =>
    map.current?.fitToCoordinates(list.map((p) => at(p.item)), {
      edgePadding: { top: insets.top + 150, bottom: insets.bottom + 230, left: 60, right: 80 },
      animated,
    });
  const select = (item: ItineraryItem | undefined) => {
    if (!item) return;
    setSelectedId(item.place.id);
    map.current?.animateCamera({ center: at(item) }, { duration: 300 });
  };
  const pick = (f: Filter) => {
    setFilter(f);
    setSelectedId(undefined);
    fit(f === 'all' ? pins : pins.filter((p) => p.item.day === f));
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

  const first = at(pins[0]!.item);
  return (
    <View style={styles.flex}>
      <MapView
        ref={map}
        style={StyleSheet.absoluteFill}
        initialRegion={{ ...first, latitudeDelta: 0.15, longitudeDelta: 0.15 }}
        onMapReady={() => fit(shown, false)}
        userInterfaceStyle="light"
        customMapStyle={mapStyle}
        toolbarEnabled={false}
        showsCompass={false}
        showsPointsOfInterests={false}
        showsUserLocation={location?.permission === 'granted'}
        showsMyLocationButton={false}
      >
        {dayList
          .filter((d) => (filter === 'all' || filter === d) && itemsOf(items, d).length > 1)
          .map((d) => (
            <Polyline key={d} coordinates={itemsOf(items, d).map(at)} strokeColor={colorOf(d)} strokeWidth={3} lineDashPattern={[6, 8]} />
          ))}
        {shown.map(({ item, label }) => (
          <Pin key={item.place.id} item={item} label={label} selected={item === selected} onPress={() => select(item)} />
        ))}
      </MapView>

      <View style={[styles.top, { paddingTop: insets.top + spacing.sm }]} pointerEvents="box-none">
        <View style={styles.bar}>
          <BackButton />
          <View style={styles.flex}>
            <Text variant="subheading" accessibilityRole="header">
              {t('map.title')}
            </Text>
            <Text variant="caption" color="muted" numberOfLines={1}>
              {destination.name} · {t('destination.places', { count: items.length })}
            </Text>
          </View>
        </View>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} style={styles.bleed} contentContainerStyle={styles.chips}>
          <FilterChip label={t('map.all')} on={filter === 'all'} onPress={() => pick('all')} />
          {dayList.map((d) => (
            <FilterChip key={d} label={t('itinerary.day', { day: d })} dot={colorOf(d)} on={filter === d} onPress={() => pick(d)} />
          ))}
          {noDay.length ? <FilterChip label={t('map.noDay')} dot={colorOf(null)} on={filter === null} onPress={() => pick(null)} /> : null}
        </ScrollView>
        <View style={styles.tools} pointerEvents="box-none">
          <Tool icon="navigation" label={t('map.fit')} onPress={() => fit()} />
          {canLocate ? <Tool icon="locate" label={t('map.myLocation')} busy={locating} onPress={() => void goToMe()} /> : null}
        </View>
      </View>

      {selected ? (
        <View style={[styles.card, { bottom: insets.bottom + spacing.md }]}>
          <View style={styles.row}>
            <PlacePhoto photo={selected.place.photos[0]} seed={selected.place.id} style={styles.thumb} />
            <View style={styles.flex}>
              <View style={[styles.tag, { backgroundColor: `${colorOf(selected.day)}1F` }]}>
                <Text variant="micro" style={{ color: colorOf(selected.day) }}>
                  {selected.day && selected.period
                    ? `${t('itinerary.day', { day: selected.day })} · ${t(`periods.${selected.period}`)}`
                    : t('itinerary.noDay')}
                </Text>
              </View>
              <Text variant="heading" numberOfLines={1}>
                {selected.place.name}
              </Text>
              <Text variant="caption" color="muted" numberOfLines={1}>
                {[selected.place.kind, selected.place.neighborhood].filter(Boolean).join(' · ')}
              </Text>
            </View>
            {shown.length > 1 ? (
              <View style={styles.arrows}>
                <Arrow icon="chevronLeft" label={t('map.previous')} onPress={() => select(shown.at(index - 1)?.item)} />
                <Arrow icon="chevronRight" label={t('map.next')} onPress={() => select(shown[(index + 1) % shown.length]?.item)} />
              </View>
            ) : null}
          </View>
          <View style={styles.row}>
            <View style={styles.flex}>
              <Button
                label={t('map.details')}
                fullWidth
                onPress={() => router.push({ pathname: '/passeio/[id]', params: { id: selected.place.id } })}
              />
            </View>
            <View style={styles.flex}>
              <Button label={t('map.directions')} icon="navigation" variant="secondary" fullWidth onPress={() => void openDirections(selected)} />
            </View>
          </View>
        </View>
      ) : null}
    </View>
  );
}

/** "Como chegar" abre o app de mapas do celular (P-03). */
function openDirections({ place: { lat, lng } }: ItineraryItem) {
  return Linking.openURL(
    Platform.OS === 'ios'
      ? `https://maps.apple.com/?daddr=${lat},${lng}`
      : `https://www.google.com/maps/dir/?api=1&destination=${lat},${lng}`,
  ).catch(() => undefined);
}

type PinProps = { item: ItineraryItem; label: string; selected: boolean; onPress: () => void };

function Pin({ item, label, selected, onPress }: PinProps) {
  const color = colorOf(item.day);
  // O Android desenha o pino como imagem. Redesenhar sempre pesa; basta logo depois de mudar.
  const look = `${color}${label}${selected}`;
  const [drawn, setDrawn] = useState('');
  useEffect(() => {
    const timer = setTimeout(() => setDrawn(look), 500);
    return () => clearTimeout(timer);
  }, [look]);
  const size = selected ? 46 : 36;
  return (
    <Marker
      coordinate={at(item)}
      anchor={{ x: 0.5, y: 0.5 }}
      zIndex={selected ? 2 : 1}
      tracksViewChanges={drawn !== look}
      onPress={onPress}
      accessibilityLabel={item.place.name}
    >
      <View style={styles.pinBox}>
        <View style={[styles.pin, { width: size, height: size, backgroundColor: color }]}>
          <Text variant="bodyStrong" style={styles.pinText}>
            {label}
          </Text>
        </View>
      </View>
    </Marker>
  );
}

function FilterChip({ label, dot, on, onPress }: { label: string; dot?: string; on: boolean; onPress: () => void }) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ selected: on }}
      hitSlop={4}
      onPress={onPress}
      style={[styles.chip, on && styles.chipOn]}
    >
      {dot ? <View style={[styles.dot, { backgroundColor: dot }]} /> : null}
      <Text variant="bodyStrong" color={on ? 'onPrimary' : 'ink'} style={styles.chipText}>
        {label}
      </Text>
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

function Arrow({ icon, label, onPress }: { icon: IconName; label: string; onPress: () => void }) {
  return (
    <Pressable accessibilityRole="button" accessibilityLabel={label} hitSlop={4} onPress={onPress} style={({ pressed }) => [styles.arrow, pressed && styles.pressed]}>
      <Icon name={icon} size={18} strokeWidth={2.4} color={colors.inkSecondary} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  plain: { flex: 1, gap: spacing.lg, paddingHorizontal: spacing.lg, backgroundColor: colors.surface },
  pressed: { opacity: 0.7 },
  top: { position: 'absolute', left: 0, right: 0, top: 0, paddingHorizontal: spacing.lg, gap: 10 },
  bar: { flexDirection: 'row', alignItems: 'center', gap: 10, minHeight: 56, paddingHorizontal: 6, paddingVertical: spacing.xs, borderRadius: radius.lg, backgroundColor: colors.surface, boxShadow: shadows.card },
  bleed: { marginHorizontal: -spacing.lg, flexGrow: 0 },
  chips: { gap: spacing.sm, paddingHorizontal: spacing.lg, paddingBottom: spacing.xs },
  chip: { flexDirection: 'row', alignItems: 'center', gap: 7, height: 40, paddingHorizontal: 14, borderRadius: radius.pill, backgroundColor: colors.surface, boxShadow: shadows.soft },
  chipOn: { backgroundColor: colors.ink },
  chipText: { fontSize: 14 },
  dot: { width: 12, height: 12, borderRadius: radius.pill, borderWidth: 2, borderColor: colors.surface },
  tools: { alignItems: 'flex-end', gap: spacing.sm },
  tool: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center', borderRadius: radius.md, backgroundColor: colors.surface, boxShadow: shadows.soft },
  card: { position: 'absolute', left: spacing.md, right: spacing.md, gap: spacing.md, padding: 14, borderRadius: radius.xxl - 4, backgroundColor: colors.surface, boxShadow: shadows.card },
  row: { flexDirection: 'row', gap: spacing.sm },
  thumb: { width: 68, height: 68, borderRadius: radius.lg - 2, marginRight: spacing.xs },
  tag: { alignSelf: 'flex-start', paddingHorizontal: 9, paddingVertical: spacing.xs, borderRadius: radius.pill, marginBottom: spacing.xxs },
  arrows: { flexDirection: 'row' },
  arrow: { width: 36, height: hitTarget, alignItems: 'center', justifyContent: 'center' },
  pinBox: { width: 50, height: 50, alignItems: 'center', justifyContent: 'center' },
  pin: { alignItems: 'center', justifyContent: 'center', borderRadius: radius.pill, borderWidth: 3, borderColor: colors.surface },
  pinText: { color: colors.onPrimary, fontSize: 14 },
});
