import type { Interest } from '@bora/api-client';
import { useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { Button, ChoiceChip, spacing, Text, TextField } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';
import { useSession } from '@/shared/session';

import { saveProfile } from './actions';
import { FormError } from './FormError';
import { StepScreen } from './StepScreen';
import { useSubmit } from './useSubmit';

/** Os 10 interesses do cadastro, na ordem do design (RF-05). */
const interests: Interest[] = [
  'beaches', 'nature', 'museums', 'food', 'viewpoints', 'history', 'street_art', 'nightlife', 'adventure', 'shopping',
];
const minInterests = 3;

type Props = {
  step?: 3;
  title: string;
  submitLabel: string;
  onBack?: () => void;
  onSaved?: () => void;
};

/** Nome e interesses: terceiro passo do cadastro e também a edição no perfil (RF-07). */
export function ProfileForm({ step, title, submitLabel, onBack, onSaved }: Props) {
  const { t } = useTranslation();
  const user = useSession((s) => s.user);
  const [name, setName] = useState(user?.name ?? '');
  const [picks, setPicks] = useState<Interest[]>(user?.interests ?? []);
  const { busy, error, submit } = useSubmit();

  const hasName = name.trim().length > 0;
  const enough = picks.length >= minInterests;
  const status = !enough
    ? t('auth.profile.picked', { picked: picks.length, min: minInterests })
    : hasName
      ? t('auth.profile.ready', { count: picks.length })
      : t('auth.profile.missingName');

  const save = () =>
    submit(async () => {
      await saveProfile({ name: name.trim(), interests: picks });
      onSaved?.();
    });

  return (
    <StepScreen
      step={step}
      title={title}
      onBack={onBack}
      footer={
        <>
          <Text variant="label" color="muted" align="center" accessibilityLiveRegion="polite">
            {status}
          </Text>
          <FormError messageKey={error} />
          <Button label={submitLabel} size="lg" fullWidth disabled={!hasName || !enough} loading={busy} onPress={save} />
        </>
      }
    >
      <View style={styles.name}>
        <TextField
          label={t('auth.profile.name')}
          hideLabel
          placeholder={t('auth.profile.name')}
          value={name}
          onChangeText={setName}
          maxLength={80}
          autoComplete="given-name"
          textContentType="givenName"
          returnKeyType="done"
        />
      </View>
      <Text variant="heading" accessibilityRole="header">
        {t('auth.profile.interestsTitle')}
      </Text>
      <Text variant="bodySmall" color="muted" style={styles.help}>
        {t('auth.profile.interestsHelp')}
      </Text>
      <View style={styles.chips}>
        {interests.map((i) => {
          const on = picks.includes(i);
          return (
            <ChoiceChip
              key={i}
              label={t(`interests.${i}`)}
              selected={on}
              onPress={() => setPicks(on ? picks.filter((p) => p !== i) : [...picks, i])}
            />
          );
        })}
      </View>
    </StepScreen>
  );
}

const styles = StyleSheet.create({
  name: { marginTop: 18, marginBottom: 26 },
  help: { marginTop: spacing.xs },
  chips: { marginTop: spacing.md, flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
});
