import { useEffect } from 'react';
import { StyleSheet, View, useWindowDimensions, type TextStyle } from 'react-native';
import Animated, {
  Easing,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withDelay,
  withSequence,
  withTiming,
  type SharedValue,
} from 'react-native-reanimated';
import Svg, { Path } from 'react-native-svg';
import { LOGO, LOGO_PIECES, SYMBOL_BOX, type LogoPieceId } from './logo-geometry';

/**
 * Splash animado do Bora (~2,6 s):
 *  0,20 s  os cards entram da direita como um swipe, passam um pouco e voltam
 *  0,65 s  o card de trás encaixa
 *  0,90 s  o "b" aparece no card
 *  1,25 s  "o", "r", "a" saem de trás do card (130 ms entre cada letra)
 *  2,05 s  a frase sobe e aparece
 * Com "reduzir movimento" ligado, mostra o estado final direto.
 * Referência visual: aplicacoes/splash-animado.html
 */

const BRAND = '#0F766E';
const BRAND_SOFT = '#E3F3F0';
export const SPLASH_TOTAL_MS = 2650;

type Props = {
  /** Chamado quando a animação termina (ou logo, com "reduzir movimento"). */
  onFinish?: () => void;
  /** Altura do logo em px. Padrão 72. */
  logoHeight?: number;
  tagline?: string;
  /** Família da fonte já carregada (ex.: 'PlusJakartaSans_600SemiBold'). */
  taglineFontFamily?: string;
};

const swipeEase = Easing.bezier(0.3, 0.6, 0.25, 1);
const settleEase = Easing.bezier(0.2, 0.8, 0.2, 1);
const popEase = Easing.bezier(0.3, 1.6, 0.5, 1);
const lettersEase = Easing.bezier(0.2, 0.9, 0.25, 1.15);
const fadeEase = Easing.bezier(0, 0, 0.58, 1);

function Piece({ id, color, opacity = 1 }: { id: LogoPieceId; color: string; opacity?: number }) {
  const [x, y, w, h] = LOGO_PIECES[id].box;
  return (
    <Svg width="100%" height="100%" viewBox={`${x} ${y} ${w} ${h}`}>
      <Path d={LOGO_PIECES[id].d} fill={color} fillOpacity={opacity} />
    </Svg>
  );
}

/** Caixa da peça em px, relativa a uma origem (em unidades do logo). */
function boxStyle(id: LogoPieceId, s: number, ox = 0, oy = 0) {
  const [x, y, w, h] = LOGO_PIECES[id].box;
  return { position: 'absolute' as const, left: (x - ox) * s, top: (y - oy) * s, width: w * s, height: h * s };
}

function useLetterStyle(progress: SharedValue<number>, opacity: SharedValue<number>, s: number) {
  return useAnimatedStyle(() => ({
    opacity: opacity.value,
    transform: [
      { translateX: (1 - progress.value) * -520 * s },
      { scale: 0.55 + 0.45 * progress.value },
    ],
  }));
}

export function BoraSplash({ onFinish, logoHeight = 72, tagline = 'Roteiros de viagem, um passeio por vez.', taglineFontFamily }: Props) {
  const { width: screenWidth } = useWindowDimensions();
  const reduceMotion = useReducedMotion();
  const s = logoHeight / LOGO.height; // px por unidade do logo
  const startX = Math.max(5200 * s, screenWidth);
  const r = reduceMotion;

  const cardsX = useSharedValue(r ? 0 : startX);
  const cardsY = useSharedValue(r ? 0 : -700 * s);
  const cardsRot = useSharedValue(r ? 0 : 26);
  const backX = useSharedValue(r ? 0 : 600 * s);
  const backOpacity = useSharedValue(r ? 1 : 0);
  const bScale = useSharedValue(r ? 1 : 0.3);
  const bOpacity = useSharedValue(r ? 1 : 0);
  const oP = useSharedValue(r ? 1 : 0);
  const rP = useSharedValue(r ? 1 : 0);
  const aP = useSharedValue(r ? 1 : 0);
  const oO = useSharedValue(r ? 1 : 0);
  const rO = useSharedValue(r ? 1 : 0);
  const aO = useSharedValue(r ? 1 : 0);
  const tagY = useSharedValue(r ? 0 : 12);
  const tagOpacity = useSharedValue(r ? 1 : 0);

  useEffect(() => {
    if (!r) {
      // Swipe: 68% do tempo até passar do ponto, o resto voltando (950 ms no total).
      cardsX.value = withDelay(200, withSequence(
        withTiming(-260 * s, { duration: 646, easing: swipeEase }),
        withTiming(0, { duration: 304, easing: swipeEase }),
      ));
      cardsY.value = withDelay(200, withTiming(0, { duration: 646, easing: swipeEase }));
      cardsRot.value = withDelay(200, withSequence(
        withTiming(-6, { duration: 646, easing: swipeEase }),
        withTiming(0, { duration: 304, easing: swipeEase }),
      ));
      backX.value = withDelay(650, withTiming(0, { duration: 700, easing: settleEase }));
      backOpacity.value = withDelay(650, withTiming(1, { duration: 700, easing: settleEase }));
      bScale.value = withDelay(900, withTiming(1, { duration: 420, easing: popEase }));
      bOpacity.value = withDelay(900, withTiming(1, { duration: 420, easing: popEase }));
      ([[oP, oO, 1250], [rP, rO, 1380], [aP, aO, 1510]] as const).forEach(([p, o, delay]) => {
        p.value = withDelay(delay, withTiming(1, { duration: 560, easing: lettersEase }));
        o.value = withDelay(delay, withTiming(1, { duration: 196, easing: lettersEase })); // opaca aos 35%
      });
      tagY.value = withDelay(2050, withTiming(0, { duration: 600, easing: fadeEase }));
      tagOpacity.value = withDelay(2050, withTiming(1, { duration: 600, easing: fadeEase }));
    }
    const timer = setTimeout(() => onFinish?.(), r ? 400 : SPLASH_TOTAL_MS);
    return () => clearTimeout(timer);
    // A animação roda uma vez, na montagem.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const cardsStyle = useAnimatedStyle(() => ({
    transform: [
      { translateX: cardsX.value },
      { translateY: cardsY.value },
      { rotate: `${cardsRot.value}deg` },
    ],
  }));
  const backStyle = useAnimatedStyle(() => ({ opacity: backOpacity.value, transform: [{ translateX: backX.value }] }));
  const bStyle = useAnimatedStyle(() => ({ opacity: bOpacity.value, transform: [{ scale: bScale.value }] }));
  const oStyle = useLetterStyle(oP, oO, s);
  const rStyle = useLetterStyle(rP, rO, s);
  const aStyle = useLetterStyle(aP, aO, s);
  const tagStyle = useAnimatedStyle(() => ({ opacity: tagOpacity.value, transform: [{ translateY: tagY.value }] }));

  const [sx, sy, sw, sh] = SYMBOL_BOX;
  const taglineStyle: TextStyle = taglineFontFamily ? { fontFamily: taglineFontFamily } : { fontWeight: '600' };

  return (
    <View style={styles.root} accessible accessibilityRole="image" accessibilityLabel="Bora">
      <View style={styles.center}>
        <View style={{ width: LOGO.width * s, height: LOGO.height * s }}>
          {/* Letras primeiro: ficam por baixo dos cards e "saem de trás" deles. */}
          <Animated.View style={[boxStyle('o', s), oStyle]}><Piece id="o" color="#FFFFFF" /></Animated.View>
          <Animated.View style={[boxStyle('r', s), rStyle]}><Piece id="r" color="#FFFFFF" /></Animated.View>
          <Animated.View style={[boxStyle('a', s), aStyle]}><Piece id="a" color="#FFFFFF" /></Animated.View>
          <Animated.View style={[{ position: 'absolute', left: sx * s, top: sy * s, width: sw * s, height: sh * s }, cardsStyle]}>
            <Animated.View style={[boxStyle('back', s, sx, sy), backStyle]}><Piece id="back" color="#FFFFFF" opacity={0.38} /></Animated.View>
            <View style={boxStyle('front', s, sx, sy)}><Piece id="front" color="#FFFFFF" /></View>
            <Animated.View style={[boxStyle('b', s, sx, sy), bStyle]}><Piece id="b" color={BRAND} /></Animated.View>
          </Animated.View>
        </View>
      </View>
      <Animated.Text style={[styles.tagline, taglineStyle, tagStyle]}>{tagline}</Animated.Text>
    </View>
  );
}

const styles = StyleSheet.create({
  root: { ...StyleSheet.absoluteFill, backgroundColor: BRAND },
  center: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  tagline: { marginBottom: 56, textAlign: 'center', fontSize: 15, lineHeight: 22, color: BRAND_SOFT },
});
