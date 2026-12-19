import type { ConfigContext, ExpoConfig } from 'expo/config';

/**
 * Parte do app.json e acrescenta o que depende do ambiente: no iOS, o login com Google
 * volta para o app por um esquema de URL feito do client ID invertido; no Android, o mapa
 * precisa da chave do Google Maps.
 */
export default ({ config }: ConfigContext): ExpoConfig => {
  const clientId = process.env.EXPO_PUBLIC_GOOGLE_IOS_CLIENT_ID;
  const plugins = [...(config.plugins ?? [])];
  if (clientId) {
    const iosUrlScheme = `com.googleusercontent.apps.${clientId.replace(/\.apps\.googleusercontent\.com$/, '')}`;
    plugins.push(['@react-native-google-signin/google-signin', { iosUrlScheme }]);
  }
  // O mapa do Android é o do Google e só abre com chave; no iOS, o da Apple não pede nada.
  const mapsKey = process.env.GOOGLE_MAPS_ANDROID_API_KEY || undefined;
  plugins.push(['react-native-maps', { androidGoogleMapsApiKey: mapsKey }]);
  return {
    ...config,
    name: config.name ?? 'Bora',
    slug: config.slug ?? 'bora',
    plugins,
    extra: { ...config.extra, androidMaps: !!mapsKey },
  };
};
