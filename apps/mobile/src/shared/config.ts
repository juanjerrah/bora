import Constants from 'expo-constants';

/** URL da API. Defina EXPO_PUBLIC_API_URL no .env (veja .env.example na raiz). */
export const apiUrl = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080';

export const appVersion = Constants.expoConfig?.version ?? '0.0.0';

/** Client IDs do Google. Sem o do tipo Web, o login com Google fica desligado. */
export const googleWebClientId = process.env.EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID || undefined;
export const googleIosClientId = process.env.EXPO_PUBLIC_GOOGLE_IOS_CLIENT_ID || undefined;

/** Páginas legais (RF-06). Sem URL, o texto aparece sem link. */
export const termsUrl = process.env.EXPO_PUBLIC_TERMS_URL || undefined;
export const privacyUrl = process.env.EXPO_PUBLIC_PRIVACY_URL || undefined;
