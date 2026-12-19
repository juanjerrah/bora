import type { ConfigContext, ExpoConfig } from 'expo/config';

/**
 * Parte do app.json e acrescenta o que depende do ambiente: no iOS, o login com Google
 * volta para o app por um esquema de URL feito do client ID invertido.
 */
export default ({ config }: ConfigContext): ExpoConfig => {
  const clientId = process.env.EXPO_PUBLIC_GOOGLE_IOS_CLIENT_ID;
  const plugins = [...(config.plugins ?? [])];
  if (clientId) {
    const iosUrlScheme = `com.googleusercontent.apps.${clientId.replace(/\.apps\.googleusercontent\.com$/, '')}`;
    plugins.push(['@react-native-google-signin/google-signin', { iosUrlScheme }]);
  }
  return { ...config, name: config.name ?? 'Bora', slug: config.slug ?? 'bora', plugins };
};
