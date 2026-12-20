import * as SecureStore from 'expo-secure-store';
import { create } from 'zustand';

import { i18n, initI18n, type Language, supportedLanguages, systemLanguage } from './i18n';

/** Escolhas que valem para o aparelho, com ou sem conta (RF-63). */
type Preferences = {
  /** null segue o idioma do celular. */
  language: Language | null;
  /** "Usar minha localização". Desligada, o app age como se não tivesse a permissão. */
  location: boolean;
};

const storageKey = 'bora.preferences';

export const usePreferences = create<Preferences>(() => ({ language: null, location: true }));

/** Lê as escolhas e liga o idioma. A leitura não espera nada: a primeira tela já sai certa. */
export function restorePreferences() {
  try {
    const saved = JSON.parse(SecureStore.getItem(storageKey) ?? '{}') as Partial<Preferences>;
    usePreferences.setState({
      language: supportedLanguages.find((l) => l === saved.language) ?? null,
      location: saved.location !== false,
    });
  } catch {
    // Conteúdo ilegível: fica com o padrão.
  }
  initI18n(usePreferences.getState().language ?? systemLanguage());
}

function save(change: Partial<Preferences>) {
  usePreferences.setState(change);
  const { language, location } = usePreferences.getState();
  // Sem o armazenamento, a escolha ainda vale até fechar o app.
  void SecureStore.setItemAsync(storageKey, JSON.stringify({ language, location })).catch(() => undefined);
}

export function setLanguage(language: Language | null) {
  save({ language });
  return i18n.changeLanguage(language ?? systemLanguage());
}

export const setLocationEnabled = (location: boolean) => save({ location });
