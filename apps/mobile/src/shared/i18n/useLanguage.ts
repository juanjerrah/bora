import { useTranslation } from 'react-i18next';

import type { Language } from './index';

/** Idioma em uso, para pedir os textos do catálogo à API. */
export function useLanguage(): Language {
  return useTranslation().i18n.language as Language;
}
