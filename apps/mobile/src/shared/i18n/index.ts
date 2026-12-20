import { getLocales } from 'expo-localization';
import { createInstance } from 'i18next';
import { initReactI18next } from 'react-i18next';

import enUS from './locales/en-US.json';
import esES from './locales/es-ES.json';
import ptBR from './locales/pt-BR.json';

export const supportedLanguages = ['pt-BR', 'en-US', 'es-ES'] as const;
export type Language = (typeof supportedLanguages)[number];

/** Sem tradução para o idioma do sistema, o app cai para inglês (P-14). */
export const fallbackLanguage: Language = 'en-US';

/** Escolhe o idioma pelo sistema: qualquer português vira pt-BR, qualquer espanhol vira es-ES. */
export function pickLanguage(languageCodes: readonly (string | null | undefined)[]): Language {
  for (const code of languageCodes) {
    const lang = code?.toLowerCase().split(/[-_]/)[0];
    if (lang === 'pt') return 'pt-BR';
    if (lang === 'es') return 'es-ES';
    if (lang === 'en') return 'en-US';
  }
  return fallbackLanguage;
}

export const i18n = createInstance();

export const systemLanguage = () => pickLanguage(getLocales().map((l) => l.languageCode));

export function initI18n(language = systemLanguage()) {
  if (i18n.isInitialized) return i18n;
  void i18n.use(initReactI18next).init({
    resources: {
      'pt-BR': { translation: ptBR },
      'en-US': { translation: enUS },
      'es-ES': { translation: esES },
    },
    lng: language,
    fallbackLng: fallbackLanguage,
    supportedLngs: supportedLanguages,
    interpolation: { escapeValue: false },
  });
  return i18n;
}

export { useTranslation } from 'react-i18next';
