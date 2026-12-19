import { StyleSheet, TextInput, View } from 'react-native';

import { colors, radius, spacing, Text } from '@bora/ui';

const length = 6;

type Props = { value: string; onChange: (code: string) => void; invalid: boolean; label: string };

/** Seis caixas com um único campo invisível por cima: colar e o preenchimento automático funcionam. */
export function CodeInput({ value, onChange, invalid, label }: Props) {
  const active = Math.min(value.length, length - 1);
  return (
    <View style={styles.row}>
      {Array.from({ length }, (_, i) => (
        <View
          key={i}
          style={[
            styles.box,
            !!value[i] && styles.filled,
            i === active && styles.active,
            invalid && styles.invalid,
          ]}
        >
          <Text variant="title">{value[i] ?? ''}</Text>
        </View>
      ))}
      <TextInput
        accessibilityLabel={label}
        style={styles.input}
        value={value}
        onChangeText={(v) => onChange(v.replace(/\D/g, '').slice(0, length))}
        autoFocus
        caretHidden
        keyboardType="number-pad"
        textContentType="oneTimeCode"
        autoComplete="one-time-code"
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', gap: spacing.sm, height: 60 },
  box: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.md,
    borderWidth: 2,
    borderColor: colors.border,
    backgroundColor: colors.surfaceAlt,
  },
  filled: { backgroundColor: colors.surface, borderColor: colors.outline },
  active: { borderColor: colors.primary },
  invalid: { borderColor: colors.danger, backgroundColor: colors.dangerSurface },
  // Quase transparente, não totalmente: no iOS um campo com opacidade 0 não recebe toque.
  input: { ...StyleSheet.absoluteFill, opacity: 0.02, fontSize: 16 },
});
