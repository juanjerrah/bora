import type { Interest } from '@bora/api-client';

import { api } from '@/shared/api/client';
import { call } from '@/shared/api/call';
import { i18n, type Language } from '@/shared/i18n';
import { authApi, openSession, setUser } from '@/shared/session';

/** "Explorar sem conta": cria a conta anônima no servidor (P-07). */
export async function startAnonymous() {
  await openSession(await call(api.POST('/v1/identity/anonymous')));
}

export function requestCode(email: string) {
  return call(api.POST('/v1/identity/otp', { body: { email, locale: i18n.language as Language } }));
}

// Entrar usa authApi de propósito: o token da conta anônima, se houver, vai junto
// e a API une os dados dela à conta.
export async function verifyCode(email: string, code: string) {
  await openSession(await call(authApi.POST('/v1/identity/otp/verify', { body: { email, code } })));
}

export async function signInWithIdToken(provider: 'google' | 'apple', idToken: string, name?: string) {
  const body = { id_token: idToken, name };
  const path = provider === 'google' ? '/v1/identity/google' : '/v1/identity/apple';
  await openSession(await call(authApi.POST(path, { body })));
}

export async function saveProfile(profile: { name: string; interests: Interest[] }) {
  await setUser(await call(authApi.PATCH('/v1/identity/me', { body: profile })));
}

/** Mesma regra do design; quem decide de verdade é a API. */
export function isEmail(value: string) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(value.trim());
}
