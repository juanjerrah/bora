import type { Destination } from '@bora/api-client';
import * as SecureStore from 'expo-secure-store';
import { create } from 'zustand';

export type Recent = Pick<Destination, 'id' | 'kind' | 'name'>;

const key = 'bora.recentSearches';
const limit = 6;

/** Últimos destinos abertos pela busca, guardados só no aparelho (RF-14). */
export const useRecentSearches = create<{ items: Recent[]; loaded: boolean }>(() => ({ items: [], loaded: false }));

export async function loadRecentSearches(): Promise<void> {
  if (useRecentSearches.getState().loaded) return;
  let saved: Recent[] = [];
  try {
    saved = JSON.parse((await SecureStore.getItemAsync(key)) ?? '[]') as Recent[];
  } catch {
    // Ilegível: começa vazio.
  }
  // Uma busca feita enquanto a leitura terminava continua na frente.
  useRecentSearches.setState((s) => (s.loaded ? s : { items: merge(s.items, saved), loaded: true }));
}

function merge(first: Recent[], rest: Recent[]) {
  return [...first, ...rest.filter((r) => !first.some((f) => f.id === r.id))].slice(0, limit);
}

export async function addRecentSearch({ id, kind, name }: Destination): Promise<void> {
  await loadRecentSearches();
  const items = merge([{ id, kind, name }], useRecentSearches.getState().items);
  useRecentSearches.setState({ items });
  await SecureStore.setItemAsync(key, JSON.stringify(items)).catch(() => undefined);
}
