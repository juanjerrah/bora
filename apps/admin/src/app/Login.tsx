import { useMutation } from '@tanstack/react-query';
import { useState, type FormEvent } from 'react';

import { call, openSession, publicApi } from '../shared/session';
import { ErrorBox, Field } from '../shared/ui';

export function Login() {
  const [email, setEmail] = useState('');
  const [code, setCode] = useState('');
  const send = useMutation({
    mutationFn: () => call(publicApi.POST('/v1/identity/otp', { body: { email: email.trim(), locale: 'pt-BR' } })),
  });
  const verify = useMutation({
    mutationFn: () => call(publicApi.POST('/v1/identity/otp/verify', { body: { email: email.trim(), code: code.trim() } })),
    onSuccess: openSession,
  });
  const sent = send.isSuccess;

  function submit(e: FormEvent) {
    e.preventDefault();
    if (sent) verify.mutate();
    else send.mutate();
  }

  return (
    <main className="center">
      <form className="card login" onSubmit={submit}>
        <img className="logo" src="/bora-logo-cor.svg" alt="Bora" />
        <h1>Painel do catálogo</h1>
        {sent ? (
          <Field label={`Código enviado para ${email.trim()}`}>
            <input
              key="code"
              autoFocus
              required
              inputMode="numeric"
              autoComplete="one-time-code"
              pattern="[0-9]{6}"
              maxLength={6}
              value={code}
              onChange={(e) => setCode(e.target.value)}
            />
          </Field>
        ) : (
          <Field label="E-mail">
            <input key="email" autoFocus required type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
        )}
        <ErrorBox error={sent ? verify.error : send.error} />
        <button className="primary" disabled={send.isPending || verify.isPending}>
          {sent ? 'Entrar' : 'Receber código'}
        </button>
        {sent && (
          <button type="button" className="link" onClick={() => { send.reset(); verify.reset(); setCode(''); }}>
            Usar outro e-mail
          </button>
        )}
      </form>
    </main>
  );
}
