import type { Analysis, AnalysisItem, Place } from '@bora/api-client';
import { useRouter } from 'expo-router';
import { Pressable, StyleSheet, View } from 'react-native';

import { Button, colors, hitTarget, Icon, type IconName, radius, spacing, Text } from '@bora/ui';

import { formatDuration } from '@/shared/format';
import { useTranslation } from '@/shared/i18n';
import { PlacePhoto } from '@/shared/PlacePhoto';

import { type Change, seasonRanges, type TripDraft } from './trip';

type Status = AnalysisItem['status'];

const tones: Record<Status, { bg: string; fg: string; icon: IconName }> = {
  fits: { bg: colors.primarySoft, fg: colors.primary, icon: 'check' },
  adjust: { bg: colors.dangerSoft, fg: colors.danger, icon: 'exclamation' },
  no: { bg: colors.divider, fg: colors.inkSecondary, icon: 'close' },
};
const statuses = Object.keys(tones) as Status[];

type Props = {
  /** A análise com a viagem que a gerou. */
  analysis: Analysis & { trip: TripDraft };
  /** Uma análise mais nova está a caminho. */
  stale: boolean;
  changes: Change[];
  onTrip: (over: Partial<TripDraft>) => void;
  onChange: (c: Change) => void;
  onUndo: () => void;
  onEdit: () => void;
};

/** Passo 3: o que combina, os alertas com ações, a capacidade e as sugestões (RF-42 a RF-46). */
export function AnalysisStep({ analysis, stale, changes, onTrip, onChange, onUndo, onEdit }: Props) {
  const { t } = useTranslation();
  const { items, capacity, suggestions, trip } = analysis;
  const month = t(`months.${trip.month}`);
  const needFullDay = items.filter((i) => i.reason === 'needs_full_day').map((i) => i.place.name);
  return (
    <View style={[styles.step, stale && styles.stale]} pointerEvents={stale ? 'none' : 'auto'} accessibilityState={{ busy: stale }}>
      <View style={styles.trip}>
        <View style={styles.flex}>
          <Text variant="subheading">{t('refine.trip', { count: trip.days, month })}</Text>
          <Text variant="caption" color="muted">
            {t(`freeTimes.${trip.freeTime}`)}
          </Text>
        </View>
        <Button label={t('refine.edit')} variant="secondary" onPress={onEdit} />
      </View>
      <View style={styles.counts}>
        {statuses.map((s) => (
          <View key={s} accessible style={[styles.count, { backgroundColor: tones[s].bg }]}>
            <Text variant="title" style={{ color: tones[s].fg }}>
              {items.filter((i) => i.status === s).length}
            </Text>
            <Text variant="micro" style={{ color: tones[s].fg }}>
              {t(`refine.counts.${s}`)}
            </Text>
          </View>
        ))}
      </View>

      {items
        .filter((i) => i.reason === 'out_of_season')
        .map((item) => (
          <SeasonAlert key={item.place.id} item={item} month={month} onTrip={onTrip} onChange={onChange} />
        ))}
      {needFullDay.length ? (
        <View style={styles.alert}>
          <Text variant="heading" accessibilityRole="header">
            {t('refine.fullDayTitle', { time: t(`refine.timeShort.${trip.freeTime}`) })}
          </Text>
          <Text variant="bodySmall" color="inkSecondary">
            {t('refine.fullDayText', { count: needFullDay.length, names: joined(needFullDay, t('refine.and')) })}
          </Text>
          <Button label={t('refine.haveFullDays')} onPress={() => onTrip({ freeTime: 'full_day' })} />
        </View>
      ) : null}

      {items.length ? (
        <View style={styles.section}>
          <Text variant="subheading" accessibilityRole="header">
            {t('refine.places')}
          </Text>
          {items.map((item) => (
            <PlaceVerdict key={item.place.id} item={item} month={month} onChange={onChange} />
          ))}
        </View>
      ) : null}

      {changes.length ? (
        <View style={styles.changes}>
          <View style={styles.flex}>
            {changes.map((c, i) => (
              <Text key={i} variant="caption" color="muted">
                {c.remove && c.add
                  ? t('refine.swapped', { from: c.remove.name, to: c.add.name })
                  : t(c.add ? 'refine.added' : 'refine.removed', { name: (c.add ?? c.remove)?.name })}
              </Text>
            ))}
          </View>
          <Button label={t('refine.undo')} variant="ghost" onPress={onUndo} />
        </View>
      ) : null}

      <CapacityBox capacity={capacity} days={trip.days} />

      {suggestions.length ? (
        <View style={styles.section}>
          <View>
            <Text variant="subheading" accessibilityRole="header">
              {t('refine.suggestions', { month })}
            </Text>
            <Text variant="caption" color="muted">
              {t('refine.suggestionsHelp')}
            </Text>
          </View>
          {suggestions.map((p) => (
            <Suggestion key={p.id} place={p} onAdd={() => onChange({ add: p })} />
          ))}
        </View>
      ) : null}
    </View>
  );
}

/** "Valparaíso, Farellones e Viña del Mar". */
function joined(names: string[], and: string) {
  return names.length < 2 ? names.join('') : `${names.slice(0, -1).join(', ')} ${and} ${names.at(-1)}`;
}

/** "Temporada: junho a setembro", ou vazio para o que funciona o ano todo. */
function useSeason() {
  const { t } = useTranslation();
  return (months: number[]) => {
    if (!months.length || months.length === 12) return '';
    const ranges = seasonRanges(months).map(([from, to]) =>
      from === to ? t(`months.${from}`) : t('refine.seasonRange', { from: t(`months.${from}`), to: t(`months.${to}`) }),
    );
    return t('refine.season', { season: joined(ranges, t('refine.and')) });
  };
}

type ItemProps = { item: AnalysisItem; month: string; onChange: (c: Change) => void };

/** Alerta de passeio fora de temporada: mudar o mês, trocar ou remover (RF-45). */
function SeasonAlert({ item, month, onTrip, onChange }: ItemProps & { onTrip: Props['onTrip'] }) {
  const { t } = useTranslation();
  const season = useSeason();
  const { place, alternative, suggested_month: better } = item;
  return (
    <View style={styles.alert}>
      <View style={styles.kicker}>
        <Icon name="alert" size={18} strokeWidth={2.2} color={colors.danger} />
        <Text variant="micro" color="danger" style={styles.kickerText}>
          {t('refine.seasonKicker')}
        </Text>
      </View>
      <Text variant="heading" accessibilityRole="header">
        {t('refine.seasonTitle', { name: place.name, month })}
      </Text>
      <Text variant="bodySmall" color="inkSecondary">
        {season(item.season_months)}
      </Text>
      {better ? (
        <Button label={t('refine.changeMonth', { month: t(`months.${better}`) })} onPress={() => onTrip({ month: better })} />
      ) : null}
      {alternative ? (
        <Button label={t('refine.swap', { name: alternative.name })} variant="secondary" onPress={() => onChange({ remove: place, add: alternative })} />
      ) : null}
      <Button
        label={t('itinerary.removePlace')}
        accessibilityLabel={t('refine.removeNamed', { name: place.name })}
        variant="ghost"
        onPress={() => onChange({ remove: place })}
      />
    </View>
  );
}

/** Um passeio do roteiro com o resultado e o motivo (RF-42). */
function PlaceVerdict({ item, month, onChange }: ItemProps) {
  const { t } = useTranslation();
  const season = useSeason();
  const { place, status, reason, reason_text, alternative } = item;
  const tone = tones[status];
  const why = [reason_text || t(`refine.reasons.${reason}`, { month }), season(item.season_months)].filter(Boolean).join(' · ');
  // Fora de temporada, as ações estão no alerta.
  const actions = status === 'no' && reason !== 'out_of_season';
  return (
    <View style={styles.place}>
      <PlacePhoto photo={place.photos[0]} seed={place.id} style={styles.thumb} />
      <View style={styles.placeText}>
        <View style={styles.placeTop}>
          <View style={styles.flex}>
            <Text variant="bodyStrong">{place.name}</Text>
            <Text variant="caption" color="muted">
              {aboutPlace(place, t('place.fullDay'))}
            </Text>
          </View>
          <View style={[styles.badge, { backgroundColor: tone.bg }]}>
            <Icon name={tone.icon} size={13} strokeWidth={3} color={tone.fg} />
            <Text variant="micro" style={{ color: tone.fg }}>
              {t(`refine.status.${status}`)}
            </Text>
          </View>
        </View>
        <Text variant="caption" color="inkSecondary">
          {why}
        </Text>
        {actions ? (
          <View style={styles.placeActions}>
            {alternative ? (
              <Button label={t('refine.swap', { name: alternative.name })} variant="ghost" onPress={() => onChange({ remove: place, add: alternative })} />
            ) : null}
            <Button
              label={t('itinerary.remove')}
              accessibilityLabel={t('refine.removeNamed', { name: place.name })}
              variant="ghost"
              onPress={() => onChange({ remove: place })}
            />
          </View>
        ) : null}
      </View>
    </View>
  );
}

const aboutPlace = (p: Place, fullDay: string) =>
  [p.kind, p.full_day ? fullDay : formatDuration(p.duration_min, p.duration_max)].filter(Boolean).join(' · ');

/** Dias que o roteiro pede contra os da viagem (RF-44). */
function CapacityBox({ capacity: { days_needed: needed, free_days: free }, days }: { capacity: Analysis['capacity']; days: number }) {
  const { t } = useTranslation();
  const missing = free < 0;
  const title = missing ? t('refine.missing', { count: -free }) : free ? t('refine.free', { count: free }) : t('refine.exact');
  const text = missing ? t('refine.missingText', { count: needed }) : needed ? t('refine.usedText', { count: needed, days }) : t('refine.noneFits');
  return (
    <View style={[styles.capacity, missing && styles.capacityMissing]}>
      <Text variant="subheading" color={missing ? 'danger' : 'primary'}>
        {title}
      </Text>
      <Text variant="bodySmall" color="inkSecondary">
        {text}
      </Text>
    </View>
  );
}

/** Sugestão para os dias livres: tocar abre os detalhes; o "+" adiciona (RF-46). */
function Suggestion({ place, onAdd }: { place: Place; onAdd: () => void }) {
  const { t } = useTranslation();
  const router = useRouter();
  return (
    <View style={styles.suggestion}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`${t('deck.details')}: ${place.name}`}
        onPress={() => router.push({ pathname: '/passeio/[id]', params: { id: place.id } })}
        style={({ pressed }) => [styles.suggestionMain, pressed && styles.pressed]}
      >
        <PlacePhoto photo={place.photos[0]} seed={place.id} style={styles.thumb} />
        <View style={styles.flex}>
          <Text variant="bodyStrong" numberOfLines={1}>
            {place.name}
          </Text>
          <Text variant="caption" color="muted" numberOfLines={1}>
            {aboutPlace(place, t('place.fullDay'))}
          </Text>
        </View>
      </Pressable>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={t('refine.addNamed', { name: place.name })}
        onPress={onAdd}
        style={({ pressed }) => [styles.add, pressed && styles.pressed]}
      >
        <Icon name="plus" size={20} strokeWidth={2.4} color={colors.primary} />
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  step: { gap: spacing.lg },
  stale: { opacity: 0.6 },
  pressed: { opacity: 0.7 },
  trip: { flexDirection: 'row', alignItems: 'center', gap: spacing.md, paddingVertical: 14, paddingHorizontal: spacing.lg, borderRadius: radius.lg, backgroundColor: colors.surfaceAlt },
  counts: { flexDirection: 'row', gap: spacing.sm },
  count: { flex: 1, padding: 10, borderRadius: radius.md },
  alert: { gap: 10, padding: spacing.lg, borderRadius: radius.lg, borderWidth: 1, borderColor: colors.dangerBorder, backgroundColor: colors.dangerSurface },
  kicker: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm },
  kickerText: { flex: 1, textTransform: 'uppercase', letterSpacing: 0.4 },
  section: { gap: 10, marginTop: spacing.sm },
  place: { flexDirection: 'row', gap: spacing.md, padding: spacing.md, borderRadius: radius.lg, borderWidth: 1, borderColor: colors.border },
  thumb: { width: 48, height: 48, borderRadius: radius.md },
  placeText: { flex: 1, gap: 6 },
  placeTop: { flexDirection: 'row', alignItems: 'flex-start', gap: spacing.sm },
  badge: { flexDirection: 'row', alignItems: 'center', gap: spacing.xs, minHeight: 26, paddingHorizontal: 9, borderRadius: radius.pill },
  placeActions: { alignItems: 'flex-start', marginLeft: -spacing.lg },
  changes: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm },
  capacity: { gap: spacing.xs, padding: spacing.lg, borderRadius: radius.lg, backgroundColor: colors.infoSurface },
  capacityMissing: { backgroundColor: colors.dangerSurface },
  suggestion: { flexDirection: 'row', alignItems: 'center', gap: spacing.md, padding: spacing.md, borderRadius: radius.lg, backgroundColor: colors.surfaceAlt },
  suggestionMain: { flex: 1, flexDirection: 'row', alignItems: 'center', gap: spacing.md },
  add: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center', borderRadius: radius.pill, backgroundColor: colors.surface },
});
