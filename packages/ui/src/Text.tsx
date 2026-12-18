import { Text as RNText, type TextProps as RNTextProps, type TextStyle } from 'react-native';

import { colors, fontFamily, typography, type TypographyVariant } from './tokens';

export type TextProps = RNTextProps & {
  variant?: TypographyVariant;
  color?: keyof typeof colors;
  align?: TextStyle['textAlign'];
};

/** Texto com a tipografia do Bora. Use `variant` em vez de fontSize/fontWeight soltos. */
export function Text({ variant = 'body', color = 'ink', align, style, ...rest }: TextProps) {
  const t = typography[variant];
  return (
    <RNText
      {...rest}
      style={[
        {
          fontFamily: fontFamily[t.weight],
          fontSize: t.fontSize,
          lineHeight: t.lineHeight,
          letterSpacing: 'letterSpacing' in t ? t.letterSpacing : undefined,
          color: colors[color],
          textAlign: align,
        },
        style,
      ]}
    />
  );
}
