/** Bora · tokens da marca (gerado a partir do guia da marca). */

export const brandColors = {
  /** Petróleo: Cor principal: logo, ação principal, fundos de marca. Texto branco sobre ela 5,4:1. */
  brand: '#0F766E',
  /** Petróleo escuro: Texto sobre fundos claros de marca, estado pressionado. */
  brandDeep: '#0F5F58',
  /** Menta: Card de trás do logo e ilustrações. Nunca para texto. */
  brandMint: '#8CC9BD',
  /** Menta clara: Fundos suaves, selos e chips. */
  brandSoft: '#E3F3F0',
  /** Sol: Destaque de marca só em formas (pontos, carimbos, detalhes). Texto sobre ele em ink (6,5:1). Nunca texto sobre branco (2,6:1). */
  sun: '#FF7A50',
  /** Sol texto: Quando o laranja precisa ser texto (5,5:1 sobre branco). */
  sunText: '#B4451F',
  /** Tinta: Texto principal e logo em uma cor. */
  ink: '#15201F',
  /** Névoa: Fundo neutro de painéis. */
  surfaceMuted: '#F4F7F6',
  /** Branco: Fundo base. */
  surface: '#FFFFFF',
} as const;

export const brandFont = {
  regular: 'PlusJakartaSans_400Regular',
  medium: 'PlusJakartaSans_500Medium',
  semibold: 'PlusJakartaSans_600SemiBold',
  bold: 'PlusJakartaSans_700Bold',
  extrabold: 'PlusJakartaSans_800ExtraBold',
} as const;

export const brandType = {
  display: { fontFamily: brandFont.extrabold, fontSize: 56, lineHeight: 60, letterSpacing: -1.12 },
  title: { fontFamily: brandFont.extrabold, fontSize: 28, lineHeight: 34, letterSpacing: -0.56 },
  subtitle: { fontFamily: brandFont.bold, fontSize: 18, lineHeight: 24, letterSpacing: 0 },
  body: { fontFamily: brandFont.regular, fontSize: 15, lineHeight: 22, letterSpacing: 0 },
  caption: { fontFamily: brandFont.semibold, fontSize: 13, lineHeight: 18, letterSpacing: 0 },
} as const;

export const brandTagline = 'Roteiros de viagem, um passeio por vez.';
