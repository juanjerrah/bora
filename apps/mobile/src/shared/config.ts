import Constants, { ExecutionEnvironment } from 'expo-constants';
import { Platform } from 'react-native';

/** URL da API. Defina EXPO_PUBLIC_API_URL no .env (veja .env.example na raiz). */
export const apiUrl = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080';

export const appVersion = Constants.expoConfig?.version ?? '0.0.0';

/** No Android, abrir o mapa sem a chave do Google derruba o app. O Expo Go já traz a dele. */
export const mapsAvailable =
  Platform.OS !== 'android' ||
  Constants.executionEnvironment === ExecutionEnvironment.StoreClient ||
  Constants.expoConfig?.extra?.androidMaps === true;

/** Client IDs do Google. Sem o do tipo Web, o login com Google fica desligado. */
export const googleWebClientId = process.env.EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID || undefined;
export const googleIosClientId = process.env.EXPO_PUBLIC_GOOGLE_IOS_CLIENT_ID || undefined;

/** Endereço da Ajuda no perfil. Sem ele, o item não aparece. */
export const supportEmail = process.env.EXPO_PUBLIC_SUPPORT_EMAIL || undefined;

/** Páginas legais (RF-06). Sem URL, o texto aparece sem link. */
export const termsUrl = process.env.EXPO_PUBLIC_TERMS_URL || undefined;
export const privacyUrl = process.env.EXPO_PUBLIC_PRIVACY_URL || undefined;
