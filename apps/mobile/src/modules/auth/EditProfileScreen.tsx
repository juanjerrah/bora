import { useRouter } from 'expo-router';

import { useTranslation } from '@/shared/i18n';

import { ProfileForm } from './ProfileForm';

export function EditProfileScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const close = () => router.back();
  return <ProfileForm title={t('auth.profile.editTitle')} submitLabel={t('common.save')} onBack={close} onSaved={close} />;
}
