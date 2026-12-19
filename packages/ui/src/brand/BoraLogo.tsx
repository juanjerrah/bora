import Svg, { Path } from 'react-native-svg';

import { colors } from '../tokens';
import { LOGO, LOGO_PIECES, SYMBOL_BOX, type LogoPieceId } from './logo-geometry';

/**
 * Logo do Bora (card + "ora") e símbolo (só o card).
 * variant:
 *  - 'color'   sobre branco ou névoa (padrão)
 *  - 'reverse' sobre petróleo (#0F766E) ou foto com véu
 *  - 'mono'    uma cor (tinta), para impressão ou fundos neutros
 * Tamanho mínimo: logo com 24 px de altura; símbolo com 20 px.
 */
export type BoraLogoVariant = 'color' | 'reverse' | 'mono';

type Fill = { fill: string; opacity?: number };

const LOGO_FILLS: Record<BoraLogoVariant, Record<LogoPieceId, Fill>> = {
  color: {
    back: { fill: colors.brandMint },
    front: { fill: colors.primary },
    b: { fill: colors.surface },
    o: { fill: colors.primary },
    r: { fill: colors.primary },
    a: { fill: colors.primary },
  },
  reverse: {
    back: { fill: colors.surface, opacity: 0.38 },
    front: { fill: colors.surface },
    b: { fill: colors.primary },
    o: { fill: colors.surface },
    r: { fill: colors.surface },
    a: { fill: colors.surface },
  },
  mono: {
    back: { fill: colors.ink, opacity: 0.28 },
    front: { fill: colors.ink },
    b: { fill: colors.surface },
    o: { fill: colors.ink },
    r: { fill: colors.ink },
    a: { fill: colors.ink },
  },
};

const ALL: LogoPieceId[] = ['back', 'front', 'b', 'o', 'r', 'a'];
const SYMBOL: LogoPieceId[] = ['back', 'front', 'b'];

type Props = {
  /** Altura em px. O logo não deve ficar abaixo de 24. */
  height: number;
  variant?: BoraLogoVariant;
  /** Texto para leitores de tela. */
  accessibilityLabel?: string;
};

function Pieces({ ids, variant }: { ids: LogoPieceId[]; variant: BoraLogoVariant }) {
  return (
    <>
      {ids.map((id) => {
        const { fill, opacity } = LOGO_FILLS[variant][id];
        return <Path key={id} d={LOGO_PIECES[id].d} fill={fill} fillOpacity={opacity ?? 1} />;
      })}
    </>
  );
}

export function BoraLogo({ height, variant = 'color', accessibilityLabel = 'Bora' }: Props) {
  const width = (LOGO.width / LOGO.height) * height;
  return (
    <Svg
      width={width}
      height={height}
      viewBox={`0 0 ${LOGO.width} ${LOGO.height}`}
      accessible
      accessibilityRole="image"
      accessibilityLabel={accessibilityLabel}
    >
      <Pieces ids={ALL} variant={variant} />
    </Svg>
  );
}

export function BoraSymbol({ height, variant = 'color', accessibilityLabel = 'Bora' }: Props) {
  const [x, y, w, h] = SYMBOL_BOX;
  return (
    <Svg
      width={(w / h) * height}
      height={height}
      viewBox={`${x} ${y} ${w} ${h}`}
      accessible
      accessibilityRole="image"
      accessibilityLabel={accessibilityLabel}
    >
      <Pieces ids={SYMBOL} variant={variant} />
    </Svg>
  );
}
