import { useRouter } from 'expo-router';
import { Pressable, StyleSheet } from 'react-native';

import { colors, hitTarget, Icon, shadows } from '@bora/ui';

import { useTranslation } from './i18n';

/** Volta uma tela. Aberta por link, sem tela anterior, volta para o Início. */
export function BackButton({ floating }: { floating?: boolean }) {
  const { t } = useTranslation();
  const router = useRouter();
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={t('common.back')}
      onPress={() => (router.canGoBack() ? router.back() : router.replace('/'))}
      style={({ pressed }) => [styles.button, floating && styles.floating, pressed && styles.pressed]}
    >
      <Icon name="arrowLeft" size={22} strokeWidth={2.2} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  button: { width: hitTarget, height: hitTarget, borderRadius: hitTarget / 2, alignItems: 'center', justifyContent: 'center' },
  floating: { backgroundColor: colors.surface, boxShadow: shadows.soft },
  pressed: { opacity: 0.7 },
});
