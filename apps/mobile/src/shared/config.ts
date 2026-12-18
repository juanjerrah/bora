import Constants from 'expo-constants';

/** URL da API. Defina EXPO_PUBLIC_API_URL no .env (veja .env.example na raiz). */
export const apiUrl = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080';

export const appVersion = Constants.expoConfig?.version ?? '0.0.0';
