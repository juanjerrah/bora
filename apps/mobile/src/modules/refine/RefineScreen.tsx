import type { Analysis, Itinerary } from '@bora/api-client';
import { Redirect, Stack, useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { type ReactNode, useCallback, useState } from 'react';
import { BackHandler, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { Button, colors, hitTarget, Icon, radius, screenPadding, Skeleton, spacing, Text } from '@bora/ui';

import { BackButton } from '@/shared/BackButton';
import { setDaysDraft } from '@/shared/daysDraft';
import { useTranslation } from '@/shared/i18n';
import { useItinerary } from '@/shared/itinerary';
import { LoadError } from '@/shared/LoadError';

import { AnalysisStep } from './AnalysisStep';
import { FreeTimeStep } from './FreeTimeStep';
import { useAnalysis } from './queries';
import { type Change, type TripDraft } from './trip';
import { WhenStep } from './WhenStep';

const steps = [1, 2, 3] as const;
type Step = (typeof steps)[number];

/** Refinar roteiro: quando, tempo livre e análise (RF-40 a RF-46). Os dias se montam no mapa, que grava tudo (RF-47). */
export function RefineScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { data, error, refetch } = useItinerary(id);
  if (data?.items.length) return <Refine key={data.id} itinerary={data} />;
  // Sem passeios não há o que refinar: o roteiro vazio já convida a descobrir.
  if (data !== undefined) return <Redirect href={{ pathname: '/roteiro/[id]', params: { id } }} />;
  return (
    <SafeAreaView style={styles.safe}>
      <View style={styles.header}>
        <BackButton />
      </View>
      <View style={styles.content}>
        {error ? <LoadError error={error} onRetry={() => void refetch()} /> : <Skeleton height={220} radius={radius.lg} />}
      </View>
    </SafeAreaView>
  );
}

function Refine({ itinerary }: { itinerary: Itinerary }) {
  const { t } = useTranslation();
  const router = useRouter();
  const { destination, items, days, month, free_time } = itinerary;
  const [step, setStep] = useState<Step>(1);
  const [trip, setTrip] = useState<TripDraft>(() => ({ month: month ?? new Date().getMonth() + 1, days, freeTime: free_time ?? 'full_day' }));
  const [changes, setChanges] = useState<Change[]>([]);
  // Os dias montados vão para o mapa como rascunho: lá a pessoa ajusta e salva.
  const buildDays = (analysis: Analysis) => {
    setDaysDraft({
      destinationId: destination.id,
      trip: { month: trip.month, days: trip.days, free_time: trip.freeTime },
      changes: changes.map((c) => ({ remove: c.remove?.id, add: c.add?.id })),
      items: draftItems(analysis),
      suggestions: analysis.suggestions,
    });
    router.push({ pathname: '/roteiro/[id]/mapa', params: { id: destination.id, from: 'refinar' } });
  };
  const update = (over: Partial<TripDraft>) => setTrip((now) => ({ ...now, ...over }));
  const back = useCallback(() => setStep((s) => (s === 3 ? 2 : 1)), []);

  // O voltar do Android anda um passo, como o da tela. Só vale com ela à frente.
  useFocusEffect(
    useCallback(() => {
      if (step === 1) return;
      const sub = BackHandler.addEventListener('hardwareBackPress', () => {
        back();
        return true;
      });
      return () => sub.remove();
    }, [step, back]),
  );

  const frame = { step, onBack: back, subtitle: `${destination.name}, ${destination.country_name} · ${t('destination.places', { count: items.length })}` };

  if (step === 1) {
    return (
      <Frame {...frame} footer={<Button label={t('refine.next')} size="lg" onPress={() => setStep(2)} />}>
        <WhenStep itinerary={itinerary} trip={trip} onChange={update} />
      </Frame>
    );
  }
  if (step === 2) {
    return (
      <Frame {...frame} footer={<Button label={t('refine.analyze')} size="lg" onPress={() => setStep(3)} />}>
        <FreeTimeStep value={trip.freeTime} onChange={(freeTime) => update({ freeTime })} />
      </Frame>
    );
  }
  return (
    <Review itinerary={itinerary} trip={trip} changes={changes}>
      {(analysis, ready) => (
        <Frame
          {...frame}
          footer={
            <Button
              label={t('refine.buildDays')}
              icon="map"
              size="lg"
              disabled={!ready}
              onPress={() => analysis.data && buildDays(analysis.data)}
            />
          }
        >
          {analysis.data ? (
            <AnalysisStep
              analysis={analysis.data}
              stale={analysis.isPlaceholderData}
              changes={changes}
              onTrip={update}
              onChange={(c) => setChanges((now) => [...now, c])}
              onUndo={() => setChanges((now) => now.slice(0, -1))}
              onEdit={() => setStep(1)}
            />
          ) : analysis.error ? (
            <LoadError error={analysis.error} onRetry={() => void analysis.refetch()} />
          ) : (
            <View style={styles.loading}>
              <Skeleton height={72} radius={radius.lg} />
              <Skeleton height={64} radius={radius.lg} />
              <Skeleton height={96} radius={radius.lg} />
              <Skeleton height={96} radius={radius.lg} />
            </View>
          )}
        </Frame>
      )}
    </Review>
  );
}

/** Os passeios como ficariam: os dias que as regras montaram e, sem dia, o resto. */
function draftItems({ items, plan }: Analysis) {
  const byId = new Map(items.map((i) => [i.place.id, i.place]));
  const planned = plan.flatMap((s) => {
    const place = byId.get(s.place_id);
    return place ? [{ place, day: s.day, period: s.period }] : [];
  });
  const rest = items.filter((i) => !plan.some((s) => s.place_id === i.place.id)).map((i) => ({ place: i.place, day: null, period: null }));
  return [...planned, ...rest];
}

type ReviewProps = {
  itinerary: Itinerary;
  trip: TripDraft;
  changes: Change[];
  children: (analysis: ReturnType<typeof useAnalysis>, ready: boolean) => ReactNode;
};

/** Pede a análise só quando o passo 3 está aberto. */
function Review({ itinerary, trip, changes, children }: ReviewProps) {
  const analysis = useAnalysis(itinerary, trip, changes);
  return children(analysis, !!analysis.data && !analysis.isPlaceholderData);
}

type FrameProps = { step: Step; subtitle: string; onBack: () => void; footer: ReactNode; children: ReactNode };

/** Moldura dos três passos: voltar, título, progresso e ação fixa embaixo. */
function Frame({ step, subtitle, onBack, footer, children }: FrameProps) {
  const { t } = useTranslation();
  const progress = t('refine.step', { step, total: steps.length });
  return (
    <SafeAreaView style={styles.safe}>
      {/* No iOS, arrastar para voltar sairia do Refinar e perderia as mudanças. */}
      <Stack.Screen options={{ gestureEnabled: step === 1 }} />
      <View style={styles.header}>
        {step === 1 ? (
          <BackButton />
        ) : (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={t('common.back')}
            onPress={onBack}
            style={({ pressed }) => [styles.back, pressed && styles.pressed]}
          >
            <Icon name="arrowLeft" size={22} strokeWidth={2.2} />
          </Pressable>
        )}
        <View style={styles.flex}>
          <Text variant="heading" accessibilityRole="header">
            {t('refine.title')}
          </Text>
          <Text variant="caption" color="muted" numberOfLines={1}>
            {subtitle}
          </Text>
        </View>
        <Text variant="label" color="muted" accessible={false}>
          {progress}
        </Text>
      </View>
      <View style={styles.bars} accessible accessibilityRole="progressbar" accessibilityLabel={progress}>
        {steps.map((i) => (
          <View key={i} style={[styles.bar, i <= step && styles.barOn]} />
        ))}
      </View>
      {/* A chave faz cada passo começar do alto. */}
      <ScrollView key={step} contentContainerStyle={styles.content}>
        {children}
      </ScrollView>
      <View style={styles.footer}>{footer}</View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  safe: { flex: 1, backgroundColor: colors.surface },
  header: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm, paddingTop: spacing.sm, paddingLeft: spacing.sm, paddingRight: screenPadding },
  back: { width: hitTarget, height: hitTarget, alignItems: 'center', justifyContent: 'center' },
  pressed: { opacity: 0.7 },
  bars: { flexDirection: 'row', gap: 6, marginTop: spacing.md, marginHorizontal: screenPadding },
  bar: { flex: 1, height: 5, borderRadius: radius.pill, backgroundColor: colors.border },
  barOn: { backgroundColor: colors.primary },
  content: { paddingHorizontal: screenPadding, paddingTop: spacing.xxl, paddingBottom: spacing.xxl },
  loading: { gap: spacing.md },
  footer: { gap: spacing.sm, paddingHorizontal: screenPadding, paddingVertical: 14, borderTopWidth: 1, borderTopColor: colors.border },
});
