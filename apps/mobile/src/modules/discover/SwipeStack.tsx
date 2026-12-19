import type { Place, SwipeDecision } from '@bora/api-client';
import { type Ref, useEffect, useImperativeHandle, useRef } from 'react';
import { StyleSheet, useWindowDimensions, View } from 'react-native';
import { GestureDetector, usePanGesture } from 'react-native-gesture-handler';
import Animated, { type SharedValue, useAnimatedReaction, useAnimatedStyle, useReducedMotion, useSharedValue, withTiming } from 'react-native-reanimated';
import { scheduleOnRN } from 'react-native-worklets';

import { colors, motion, radius, shadows } from '@bora/ui';

import { DeckCard } from './DeckCard';

/** Um arrasto rápido decide antes de chegar à distância. */
const flickVelocity = 900;

export type SwipeStackHandle = { swipe(decision: SwipeDecision): void };

type Props = {
  places: Place[];
  /** Passeio que volta por "desfazer" e o lado por onde ele tinha saído. */
  returning?: { placeId: string; decision: SwipeDecision };
  onDecide: (place: Place, decision: SwipeDecision) => void;
  onDetails: (place: Place) => void;
  ref?: Ref<SwipeStackHandle>;
};

/** O card do topo, que se arrasta, e os próximos por baixo, já com a foto carregada. */
export function SwipeStack({ places, returning, onDecide, onDetails, ref }: Props) {
  // De 0 a 1 conforme o card do topo sai: o de baixo cresce até o lugar dele.
  const progress = useSharedValue(0);
  const top = useRef<SwipeStackHandle>(null);
  useImperativeHandle(ref, () => ({ swipe: (decision) => top.current?.swipe(decision) }), []);
  return (
    <View style={styles.stack}>
      {places
        .slice(0, 3)
        .map((place, i) => (
          <StackedCard
            key={place.id}
            ref={i === 0 ? top : undefined}
            place={place}
            depth={i}
            progress={progress}
            enterFrom={returning?.placeId === place.id ? returning.decision : undefined}
            onDecide={(decision) => onDecide(place, decision)}
            onDetails={() => onDetails(place)}
          />
        ))
        .reverse()}
    </View>
  );
}

type CardProps = {
  place: Place;
  depth: number;
  progress: SharedValue<number>;
  enterFrom?: SwipeDecision;
  onDecide: (decision: SwipeDecision) => void;
  onDetails: () => void;
  ref?: Ref<SwipeStackHandle>;
};

function StackedCard({ place, depth, progress, enterFrom, onDecide, onDetails, ref }: CardProps) {
  const isTop = depth === 0;
  const { width } = useWindowDimensions();
  const still = useReducedMotion();
  const away = width * 1.3;
  const x = useSharedValue(enterFrom && !still ? (enterFrom === 'add' ? away : -away) : 0);
  const leaving = useRef(false);

  useEffect(() => {
    x.set(withTiming(0, { duration: motion.swipeOutMs }));
  }, [x]);

  useAnimatedReaction(
    () => (isTop ? Math.min(Math.abs(x.get()) / motion.swipeThreshold, 1) : null),
    (p) => {
      if (p !== null) progress.set(p);
    },
  );

  const swipe = (decision: SwipeDecision) => {
    if (leaving.current) return; // dois toques seguidos não decidem duas vezes
    leaving.current = true;
    if (still) {
      onDecide(decision);
      return;
    }
    x.set(
      withTiming(decision === 'add' ? away : -away, { duration: motion.swipeOutMs }, (finished) => {
        'worklet';
        if (finished) scheduleOnRN(onDecide, decision);
      }),
    );
  };
  useImperativeHandle(ref, () => ({ swipe }));

  const pan = usePanGesture({
    enabled: isTop,
    activeOffsetX: [-12, 12],
    onUpdate: (e) => {
      'worklet';
      x.set(e.translationX);
    },
    onDeactivate: (e) => {
      'worklet';
      const far = Math.abs(e.translationX) > motion.swipeThreshold;
      const flick = Math.abs(e.velocityX) > flickVelocity && e.velocityX * e.translationX > 0;
      if (!e.canceled && (far || flick)) scheduleOnRN(swipe, e.translationX > 0 ? 'add' : 'skip');
      else x.set(withTiming(0, { duration: 180 }));
    },
  });

  const style = useAnimatedStyle(() => {
    if (isTop) return { transform: [{ translateX: x.get() }, { translateY: 0 }, { rotate: `${x.get() / 18}deg` }, { scale: 1 }] };
    const p = progress.get();
    return { transform: [{ translateX: 0 }, { translateY: 26 - 26 * p }, { rotate: '0deg' }, { scale: 0.94 + 0.06 * p }] };
  });

  return (
    <GestureDetector gesture={pan}>
      <Animated.View
        style={[styles.card, style]}
        pointerEvents={isTop ? 'auto' : 'none'}
        accessibilityElementsHidden={!isTop}
        importantForAccessibility={isTop ? 'auto' : 'no-hide-descendants'}
      >
        <DeckCard place={place} depth={depth} x={x} onDetails={onDetails} />
      </Animated.View>
    </GestureDetector>
  );
}

const styles = StyleSheet.create({
  stack: { flex: 1 },
  card: { ...StyleSheet.absoluteFill, borderRadius: radius.xxl, backgroundColor: colors.surface, boxShadow: shadows.card },
});
