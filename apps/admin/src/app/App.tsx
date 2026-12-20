import { useEffect, useState } from 'react';

import { CityEditor, PlaceEditor, ReviewQueue } from '../modules/catalog-editor';
import { CitiesPage } from '../modules/ingestion';
import { ModerationPage } from '../modules/moderation';
import { href, useRoute } from '../shared/router';
import { refresh, signOut, useSession } from '../shared/session';
import { ErrorBox } from '../shared/ui';
import { Login } from './Login';

export function App() {
  const { status, user } = useSession();
  const [error, setError] = useState<unknown>(null);

  useEffect(() => {
    if (status === 'loading') refresh().catch(setError);
  }, [status]);

  if (status === 'loading') {
    return <main className="center">{error ? <ErrorBox error={error} /> : <p className="muted">Entrando…</p>}</main>;
  }
  if (status === 'signedOut') return <Login />;
  if (!user?.admin) {
    return (
      <main className="center">
        <h1>Esta conta não tem acesso</h1>
        <p className="muted">Inclua {user?.email} em ADMIN_EMAILS, reinicie a API e entre de novo.</p>
        <button onClick={() => void signOut()}>Sair</button>
      </main>
    );
  }
  return (
    <>
      <Header email={user.email ?? ''} />
      <main className="page">
        <Page />
      </main>
    </>
  );
}

function Header({ email }: { email: string }) {
  const { section } = useRoute();
  const link = (to: string, label: string) => (
    <a href={href(to)} aria-current={(section || 'cidades') === to ? 'page' : undefined}>
      {label}
    </a>
  );
  return (
    <header className="top">
      <img className="logo" src="/bora-logo-cor.svg" alt="Bora" />
      <nav>
        {link('cidades', 'Cidades')}
        {link('passeios', 'Revisão')}
        {link('avaliacoes', 'Moderação')}
      </nav>
      <span className="muted">{email}</span>
      <button onClick={() => void signOut()}>Sair</button>
    </header>
  );
}

function Page() {
  const { section, id } = useRoute();
  if (section === 'passeios') return id ? <PlaceEditor key={id} id={id} /> : <ReviewQueue />;
  if (section === 'avaliacoes') return <ModerationPage />;
  if (section === 'cidades' && id) return <CityEditor key={id} id={id} />;
  return <CitiesPage />;
}
