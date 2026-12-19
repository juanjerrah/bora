import { useTranslation } from '@/shared/i18n';

import { ProfileForm } from './ProfileForm';

/** Último passo do cadastro. Sem voltar: a conta já existe. */
export function OnboardingScreen() {
  const { t } = useTranslation();
  return <ProfileForm step={3} title={t('auth.profile.title')} submitLabel={t('auth.profile.submit')} />;
}
