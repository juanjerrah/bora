import { StyleSheet, View } from 'react-native';

import { Icon } from './Icon';
import { colors } from './tokens';

export type StarsProps = { value: number; size?: number; label?: string };

/** Nota de 1 a 5 em estrelas, só para ler. `label` é o que o leitor de tela diz. */
export function Stars({ value, size = 16, label }: StarsProps) {
  return (
    <View style={styles.row} accessible={!!label} accessibilityLabel={label}>
      {[1, 2, 3, 4, 5].map((n) => {
        const on = n <= Math.round(value);
        return <Icon key={n} name="star" size={size} filled={on} color={on ? colors.star : colors.outline} />;
      })}
    </View>
  );
}

const styles = StyleSheet.create({ row: { flexDirection: 'row', gap: 2 } });
