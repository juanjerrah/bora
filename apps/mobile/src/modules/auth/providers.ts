import { isRunningInExpoGo } from 'expo';
import * as AppleAuthentication from 'expo-apple-authentication';
import { Platform } from 'react-native';

import { googleIosClientId, googleWebClientId } from '@/shared/config';

import { signInWithIdToken } from './actions';

/**
 * O módulo nativo do Google não existe no Expo Go, e importá-lo lá derruba o app;
 * por isso o require só acontece ao entrar.
 */
export const googleAvailable =
  !isRunningInExpoGo() && !!googleWebClientId && (Platform.OS !== 'ios' || !!googleIosClientId);

/** No Android, a Apple exige um fluxo web com servidor público; fica para depois do deploy (P-27). */
export const appleAvailable = Platform.OS === 'ios';

/** Entra com o Google. Devolve false se a pessoa desistiu. */
export async function signInWithGoogle(): Promise<boolean> {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { GoogleSignin } = require('@react-native-google-signin/google-signin') as typeof import('@react-native-google-signin/google-signin');
  GoogleSignin.configure({ webClientId: googleWebClientId, iosClientId: googleIosClientId });
  await GoogleSignin.hasPlayServices({ showPlayServicesUpdateDialog: true });
  const res = await GoogleSignin.signIn();
  if (res.type !== 'success') return false;
  if (!res.data.idToken) throw new Error('O Google não devolveu o ID token');
  await signInWithIdToken('google', res.data.idToken, res.data.user.givenName ?? undefined);
  return true;
}

/** Entra com a Apple. Devolve false se a pessoa desistiu. */
export async function signInWithApple(): Promise<boolean> {
  const { FULL_NAME, EMAIL } = AppleAuthentication.AppleAuthenticationScope;
  try {
    const cred = await AppleAuthentication.signInAsync({ requestedScopes: [FULL_NAME, EMAIL] });
    if (!cred.identityToken) throw new Error('A Apple não devolveu o ID token');
    await signInWithIdToken('apple', cred.identityToken, cred.fullName?.givenName ?? undefined);
    return true;
  } catch (e) {
    if ((e as { code?: string }).code === 'ERR_REQUEST_CANCELED') return false;
    throw e;
  }
}
