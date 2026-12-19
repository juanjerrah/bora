import { type DimensionValue, View } from 'react-native';

import { colors, radius } from './tokens';

export type SkeletonProps = { width?: DimensionValue; height: number; radius?: number };

/** Bloco cinza no lugar do que ainda está carregando. */
export function Skeleton({ width = '100%', height, radius: r = radius.sm }: SkeletonProps) {
  return <View style={{ width, height, borderRadius: r, backgroundColor: colors.divider }} accessible={false} />;
}
