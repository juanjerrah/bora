import Svg, { Path } from 'react-native-svg';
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

export const LOGO_FILLS: Record<BoraLogoVariant, Record<LogoPieceId, Fill>> = {
  color: {
    back: { fill: '#8CC9BD' },
    front: { fill: '#0F766E' },
    b: { fill: '#FFFFFF' },
    o: { fill: '#0F766E' },
    r: { fill: '#0F766E' },
    a: { fill: '#0F766E' },
  },
  reverse: {
    back: { fill: '#FFFFFF', opacity: 0.38 },
    front: { fill: '#FFFFFF' },
    b: { fill: '#0F766E' },
    o: { fill: '#FFFFFF' },
    r: { fill: '#FFFFFF' },
    a: { fill: '#FFFFFF' },
  },
  mono: {
    back: { fill: '#15201F', opacity: 0.28 },
    front: { fill: '#15201F' },
    b: { fill: '#FFFFFF' },
    o: { fill: '#15201F' },
    r: { fill: '#15201F' },
    a: { fill: '#15201F' },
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
