/** Sem acento e em minúsculas, letra por letra, para as posições baterem com o texto original. */
const fold = (s: string) => Array.from(s, (c) => c.normalize('NFD')[0]!.toLowerCase());

/** Parte o nome em antes, trecho digitado e depois. Só conta começo de palavra. */
export function splitMatch(name: string, query: string): [string, string, string] {
  const letters = Array.from(name);
  const n = fold(name);
  const q = fold(query.trim());
  if (q.length) {
    for (let i = 0; i + q.length <= n.length; i += 1) {
      if ((i === 0 || n[i - 1] === ' ') && q.every((c, j) => n[i + j] === c)) {
        const part = (from: number, to?: number) => letters.slice(from, to).join('');
        return [part(0, i), part(i, i + q.length), part(i + q.length)];
      }
    }
  }
  return [name, '', ''];
}
