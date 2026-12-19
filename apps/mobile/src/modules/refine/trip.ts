import type { FreeTime, Place } from '@bora/api-client';

/** Tempos livres na ordem da tela (RF-41). */
export const freeTimes: FreeTime[] = ['full_day', 'morning', 'afternoon', 'night'];

/** O maior número de dias de uma viagem (RF-40). */
export const maxDays = 14;

/** A viagem que a pessoa está descrevendo. */
export type TripDraft = { month: number; days: number; freeTime: FreeTime };

/** Mudança aceita na análise e ainda não gravada: tirar, adicionar ou trocar um pelo outro. */
export type Change = { remove?: Place; add?: Place };

/** O que falta tirar e pôr no roteiro gravado para ele ficar como a pessoa pediu. */
export function pending(changes: Change[]): { remove: string[]; add: string[] } {
  const remove = new Set<string>();
  const add = new Set<string>();
  for (const c of changes) {
    if (c.remove) {
      add.delete(c.remove.id);
      remove.add(c.remove.id);
    }
    if (c.add) {
      remove.delete(c.add.id);
      add.add(c.add.id);
    }
  }
  return { remove: [...remove], add: [...add] };
}

/** Meses seguidos viram intervalos [início, fim]: [1, 2, 11, 12] é [[11, 2]], porque dezembro emenda em janeiro. */
export function seasonRanges(months: number[]): [number, number][] {
  const has = (m: number) => months.includes(((m + 11) % 12) + 1);
  const starts = months.filter((m) => !has(m - 1)).sort((a, b) => a - b);
  return starts.map((start) => {
    let end = start;
    while (has(end + 1)) end += 1;
    return [start, ((end - 1) % 12) + 1];
  });
}
