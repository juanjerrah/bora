/**
 * Tokens de design do Bora, tirados das telas do Claude Design
 * ("App de roteiros de viagem com swipe"). Toda cor, espaço, raio e tipo
 * usado no app deve vir daqui.
 */

export const colors = {
  primary: '#0F766E',
  primarySoft: '#E3F3F0',
  /** Menta: card de trás do logo e ilustrações. Nunca em texto. */
  brandMint: '#8CC9BD',
  onPrimary: '#FFFFFF',

  ink: '#15201F',
  inkSecondary: '#3F4B49',
  muted: '#5E6B69',
  subtle: '#9AA6A4',

  surface: '#FFFFFF',
  surfaceAlt: '#F4F7F6',
  border: '#E7ECEB',
  divider: '#EEF2F1',
  /** Contorno de botão e chip sobre fundo branco */
  outline: '#D5DDDB',

  /** Estrelas das avaliações */
  star: '#C77A0A',

  infoSurface: '#F1F8F7',
  infoBorder: '#CFE7E2',

  danger: '#8A3B0B',
  dangerSurface: '#FFF8EB',
  /** Selo "Ajustar" e contorno dos alertas */
  dangerSoft: '#FEF3C7',
  dangerBorder: '#F3D9A4',
} as const;

/** Cor de cada dia no mapa do roteiro, todas com contraste para texto branco. Depois da última, repete. */
export const dayColors = ['#0F766E', '#4C5BB5', '#A8326B', '#B3401F', '#2B6CB0', '#6B3FA0', '#3F6212'] as const;
/** Passeio "Ainda sem dia" no mapa. */
export const unscheduledColor = '#9A5B07';

/** Fundo do mapa do roteiro. Ruas brancas e pinos precisam se destacar sobre todas elas. */
export const mapColors = {
  land: '#DDE1E0',
  /** Hospitais, escolas e outras quadras especiais */
  block: '#D0D5D4',
  /** Morros e vegetação natural */
  relief: '#D0D5D4',
  park: '#A3CC90',
  water: '#7DB9E8',
  waterText: '#1F4E79',
  highway: '#F8D3AE',
  highwayEdge: '#E5B082',
} as const;

/** Pares fundo/relevo usados nos cards de cidade e passeio (ilustração enquanto não há foto). */
export const tints = {
  mint: { tint: '#DCEFEA', tone: '#8CC9BD' },
  periwinkle: { tint: '#E4E8F7', tone: '#A9B4E2' },
  peach: { tint: '#FCE8D8', tone: '#EDB48F' },
  sand: { tint: '#F6E9C9', tone: '#DDBF7A' },
  lilac: { tint: '#E9E3F3', tone: '#BFAFDC' },
  sage: { tint: '#E2F0DC', tone: '#A9CF98' },
} as const;
export type TintName = keyof typeof tints;

export const spacing = {
  xxs: 2,
  xs: 4,
  sm: 8,
  md: 12,
  lg: 16,
  xl: 20,
  xxl: 24,
  xxxl: 32,
} as const;

/** Margem lateral padrão das telas. */
export const screenPadding = spacing.xl;

export const radius = {
  sm: 12,
  md: 14,
  lg: 18,
  xl: 22,
  xxl: 28,
  pill: 999,
} as const;

/** Nomes das fontes carregadas por @expo-google-fonts/plus-jakarta-sans. */
export const fontFamily = {
  regular: 'PlusJakartaSans_400Regular',
  medium: 'PlusJakartaSans_500Medium',
  semibold: 'PlusJakartaSans_600SemiBold',
  bold: 'PlusJakartaSans_700Bold',
  extrabold: 'PlusJakartaSans_800ExtraBold',
} as const;
export type FontWeightName = keyof typeof fontFamily;

type TypeStyle = {
  fontSize: number;
  lineHeight: number;
  weight: FontWeightName;
  letterSpacing?: number;
};

export const typography = {
  /** "Para onde vamos?" */
  display: { fontSize: 30, lineHeight: 35, weight: 'extrabold', letterSpacing: -0.8 },
  /** Nome do passeio no card do swipe */
  title: { fontSize: 24, lineHeight: 29, weight: 'extrabold', letterSpacing: -0.5 },
  /** Títulos de seção ("Populares no Brasil") */
  heading: { fontSize: 18, lineHeight: 23, weight: 'bold' },
  subheading: { fontSize: 16, lineHeight: 21, weight: 'bold' },
  body: { fontSize: 15, lineHeight: 21, weight: 'regular' },
  bodyStrong: { fontSize: 15, lineHeight: 21, weight: 'bold' },
  bodySmall: { fontSize: 14, lineHeight: 20, weight: 'regular' },
  caption: { fontSize: 13, lineHeight: 17, weight: 'regular' },
  label: { fontSize: 13, lineHeight: 17, weight: 'semibold' },
  micro: { fontSize: 12, lineHeight: 16, weight: 'bold' },
} as const satisfies Record<string, TypeStyle>;
export type TypographyVariant = keyof typeof typography;

/** Sombras em sintaxe CSS (prop boxShadow do React Native). */
export const shadows = {
  card: '0 14px 34px rgba(21, 32, 31, 0.12)',
  soft: '0 8px 20px rgba(21, 32, 31, 0.08)',
  primary: '0 10px 22px rgba(15, 118, 110, 0.28)',
} as const;

/** Alvo mínimo de toque. */
export const hitTarget = 44;

export const motion = {
  /** Saída do card do swipe */
  swipeOutMs: 260,
  /** Distância (px) que decide pular/adicionar */
  swipeThreshold: 110,
} as const;

export const tokens = { colors, tints, spacing, screenPadding, radius, fontFamily, typography, shadows, hitTarget, motion };
export type Tokens = typeof tokens;
