import { useState } from 'react';
import { Pressable, StyleSheet, Switch, View } from 'react-native';

import { colors, hitTarget, Icon, Text } from '@bora/ui';

import { type Language, supportedLanguages, useTranslation } from '@/shared/i18n';
import { setLanguage, setLocationEnabled, usePreferences } from '@/shared/preferences';
import { Sheet } from '@/shared/Sheet';
import { useLocation } from '@/shared/useLocation';

import { Row } from './Row';

/** Cada idioma no próprio idioma, para quem caiu num que não lê. */
const names: Record<Language, string> = { 'pt-BR': 'Português', 'en-US': 'English', 'es-ES': 'Español' };

/** Localização e idioma, guardados no aparelho (RF-63). */
export function Preferences() {
  const { t } = useTranslation();
  const language = usePreferences((p) => p.language);
  const { state, allow } = useLocation();
  const [choosing, setChoosing] = useState(false);

  const toggleLocation = (on: boolean) => {
    setLocationEnabled(on);
    if (on) allow(); // pede a permissão, ou abre os ajustes se ela foi bloqueada
  };
  const choose = (l: Language | null) => {
    setChoosing(false);
    void setLanguage(l);
  };
  return (
    <View>
      <Text variant="heading" accessibilityRole="header">
        {t('profile.preferences')}
      </Text>
      <Row
        icon="navigation"
        label={t('profile.useLocation')}
        right={
          <Switch
            accessibilityLabel={t('profile.useLocation')}
            value={state?.permission === 'granted'}
            onValueChange={toggleLocation}
            trackColor={{ true: colors.primary, false: colors.outline }}
            thumbColor={colors.surface}
          />
        }
      />
      <Row
        icon="globe"
        label={t('profile.language')}
        value={language ? names[language] : t('profile.systemLanguage')}
        onPress={() => setChoosing(true)}
      />
      {choosing ? (
        <Sheet onClose={() => setChoosing(false)}>
          <Text variant="heading" accessibilityRole="header">
            {t('profile.language')}
          </Text>
          <View accessibilityRole="radiogroup">
            {[null, ...supportedLanguages].map((l) => (
              <Pressable
                key={l ?? 'system'}
                accessibilityRole="radio"
                accessibilityLabel={l ? names[l] : t('profile.systemLanguage')}
                accessibilityState={{ checked: l === language }}
                onPress={() => choose(l)}
                style={({ pressed }) => [styles.option, pressed && styles.pressed]}
              >
                <Text variant={l === language ? 'bodyStrong' : 'body'}>{l ? names[l] : t('profile.systemLanguage')}</Text>
                {l === language ? <Icon name="check" size={20} strokeWidth={2.6} color={colors.primary} /> : null}
              </Pressable>
            ))}
          </View>
        </Sheet>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  option: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', minHeight: hitTarget + 8 },
  pressed: { opacity: 0.6 },
});
