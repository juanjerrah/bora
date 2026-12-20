import { useState } from 'react';
import { StyleSheet, TextInput, type TextInputProps, View } from 'react-native';

import { Text } from './Text';
import { colors, fontFamily, radius, spacing } from './tokens';

export type TextFieldProps = Omit<TextInputProps, 'style'> & {
  label: string;
  /** Esconde o rótulo na tela; o leitor de tela continua lendo. */
  hideLabel?: boolean;
  invalid?: boolean;
};

export function TextField({ label, hideLabel, invalid, onFocus, onBlur, ...rest }: TextFieldProps) {
  const [focused, setFocused] = useState(false);
  return (
    <View style={styles.box}>
      {hideLabel ? null : (
        <Text variant="bodySmall" style={styles.label} accessible={false}>
          {label}
        </Text>
      )}
      <TextInput
        accessibilityLabel={label}
        placeholderTextColor={colors.muted}
        {...rest}
        onFocus={(e) => {
          setFocused(true);
          onFocus?.(e);
        }}
        onBlur={(e) => {
          setFocused(false);
          onBlur?.(e);
        }}
        style={[styles.input, rest.multiline && styles.multiline, focused && styles.focused, invalid && styles.invalid]}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  box: { gap: spacing.sm },
  label: { fontFamily: fontFamily.bold },
  input: {
    height: 56,
    paddingHorizontal: spacing.lg,
    borderRadius: radius.lg - 2,
    borderWidth: 2,
    borderColor: colors.border,
    backgroundColor: colors.surface,
    fontFamily: fontFamily.semibold,
    fontSize: 16,
    color: colors.ink,
  },
  multiline: {
    height: undefined,
    minHeight: 120,
    paddingVertical: spacing.md,
    fontFamily: fontFamily.regular,
    fontSize: 15,
    lineHeight: 21,
    textAlignVertical: 'top',
  },
  focused: { borderColor: colors.primary },
  invalid: { borderColor: colors.danger },
});
