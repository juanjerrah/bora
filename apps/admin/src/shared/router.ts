import { useMemo, useSyncExternalStore } from 'react';

/** Rotas no hash (#/cidades/…): o painel é estático e não precisa de regra no servidor. */
function subscribe(l: () => void) {
  window.addEventListener('hashchange', l);
  return () => window.removeEventListener('hashchange', l);
}

export function useRoute() {
  const hash = useSyncExternalStore(subscribe, () => window.location.hash);
  return useMemo(() => {
    const [path = '', query = ''] = hash.replace(/^#\/?/, '').split('?');
    const [section = '', id = ''] = path.split('/');
    return { section, id, query: new URLSearchParams(query) };
  }, [hash]);
}

export function href(path: string, query: Record<string, string | undefined> = {}) {
  const q = new URLSearchParams(Object.entries(query).filter((e): e is [string, string] => !!e[1])).toString();
  return `#/${path}${q ? `?${q}` : ''}`;
}

export function go(to: string) {
  window.location.hash = to;
}
