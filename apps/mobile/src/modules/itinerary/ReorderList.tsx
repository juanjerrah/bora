import { type ReactNode, useLayoutEffect, useState } from 'react';
import { View } from 'react-native';
import { GestureDetector, usePanGesture } from 'react-native-gesture-handler';
import Animated, { type SharedValue, useAnimatedStyle, useSharedValue, withTiming } from 'react-native-reanimated';
import { scheduleOnRN } from 'react-native-worklets';

import { colors, radius, shadows } from '@bora/ui';

type Props<T> = {
  items: T[];
  keyOf: (item: T) => string;
  gap: number;
  onMove: (item: T, to: number) => void;
  /** `grip` embrulha o que se segura para arrastar. */
  renderItem: (item: T, index: number, grip: (handle: ReactNode) => ReactNode) => ReactNode;
};

/** Linha sendo arrastada (-1 = nenhuma), quanto andou e onde cairia. */
type Drag = { from: SharedValue<number>; offset: SharedValue<number>; to: SharedValue<number> };

/** Lista curta que se reordena arrastando. Todas as linhas têm a mesma altura, medida na primeira. */
export function ReorderList<T>({ items, keyOf, gap, onMove, renderItem }: Props<T>) {
  const [height, setHeight] = useState(0);
  const from = useSharedValue(-1);
  const offset = useSharedValue(0);
  const to = useSharedValue(-1);
  const order = items.map(keyOf).join();

  // A nova ordem já veio desenhada no lugar: as linhas param de se deslocar no mesmo instante.
  useLayoutEffect(() => {
    from.set(-1);
    offset.set(0);
    to.set(-1);
  }, [order, from, offset, to]);

  return (
    <View style={{ gap }}>
      {items.map((item, index) => (
        <Row
          key={keyOf(item)}
          index={index}
          count={items.length}
          step={height + gap}
          drag={{ from, offset, to }}
          onHeight={index === 0 ? setHeight : undefined}
          onDrop={(target) => onMove(item, target)}
          render={(grip) => renderItem(item, index, grip)}
        />
      ))}
    </View>
  );
}

type RowProps = {
  index: number;
  count: number;
  step: number;
  drag: Drag;
  onHeight?: (height: number) => void;
  onDrop: (index: number) => void;
  render: (grip: (handle: ReactNode) => ReactNode) => ReactNode;
};

function Row({ index, count, step, drag: { from, offset, to }, onHeight, onDrop, render }: RowProps) {
  const pan = usePanGesture({
    enabled: count > 1 && step > 0,
    activeOffsetY: [-4, 4],
    onActivate: () => {
      'worklet';
      from.set(index);
      to.set(index);
      offset.set(0);
    },
    onUpdate: (e) => {
      'worklet';
      const y = Math.min(Math.max(e.translationY, -index * step), (count - 1 - index) * step);
      offset.set(y);
      to.set(index + Math.round(y / step));
    },
    onDeactivate: (e) => {
      'worklet';
      const target = e.canceled ? index : to.get();
      offset.set(
        withTiming((target - index) * step, { duration: 120 }, (finished) => {
          'worklet';
          if (!finished) return;
          if (target === index) from.set(-1);
          else scheduleOnRN(onDrop, target);
        }),
      );
    },
  });

  const style = useAnimatedStyle(() => {
    const active = from.get();
    if (active === index) return { zIndex: 2, transform: [{ translateY: offset.get() }, { scale: 1.02 }], boxShadow: shadows.card };
    let shift = 0;
    if (active >= 0) {
      if (index > active && index <= to.get()) shift = -step;
      else if (index < active && index >= to.get()) shift = step;
    }
    return { zIndex: 1, transform: [{ translateY: active >= 0 ? withTiming(shift, { duration: 120 }) : 0 }, { scale: 1 }], boxShadow: 'none' };
  });

  return (
    <Animated.View
      onLayout={onHeight && ((e) => onHeight(e.nativeEvent.layout.height))}
      style={[{ borderRadius: radius.lg, backgroundColor: colors.surface }, style]}
    >
      {render((handle) => (
        <GestureDetector gesture={pan}>
          <View collapsable={false}>{handle}</View>
        </GestureDetector>
      ))}
    </Animated.View>
  );
}
