import { StyleSheet, type StyleProp, View, type ViewStyle } from 'react-native';
import Svg, { Circle, Path } from 'react-native-svg';

import { tints, type TintName } from './tokens';

const names = Object.keys(tints) as TintName[];

/** Escolhe sempre a mesma cor para a mesma cidade ou passeio. */
export function tintFor(key: string): TintName {
  let sum = 0;
  for (let i = 0; i < key.length; i += 1) sum = (sum * 31 + key.charCodeAt(i)) % 9973;
  return names[sum % names.length]!;
}

/** Cor pela posição na lista, para vizinhos não repetirem. */
export const tintAt = (index: number): TintName => names[index % names.length]!;

export type HorizonProps = { tint: TintName; style?: StyleProp<ViewStyle> };

/** Ilustração de horizonte dos cards de cidade, e de passeio enquanto não há foto. */
export function Horizon({ tint, style }: HorizonProps) {
  const { tint: back, tone } = tints[tint];
  return (
    <View style={[{ backgroundColor: back }, style]} accessible={false} pointerEvents="none">
      <Svg style={StyleSheet.absoluteFill} width="100%" height="100%" viewBox="0 0 148 120" preserveAspectRatio="xMidYMax slice">
        <Circle cx="108" cy="38" r="14" fill="#FFFFFF" opacity={0.75} />
        <Path d="M0 120V78c22-16 42-16 62-2s38 12 52-4 26-12 34-6v54z" fill={tone} opacity={0.5} />
        <Path d="M0 120V96c26-12 54-10 78 0s48 8 70-2v26z" fill={tone} />
      </Svg>
    </View>
  );
}
