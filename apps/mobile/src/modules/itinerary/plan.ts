import type { DayPeriod, ItineraryItem } from '@bora/api-client';

/** Períodos na ordem do dia (RF-31). */
export const periods: DayPeriod[] = ['morning', 'afternoon', 'sunset', 'night'];

/** O maior número de dias de um roteiro (RF-40). */
export const maxDays = 14;

/** Passeios de um dia, na ordem; null são os "Ainda sem dia". */
export const itemsOf = (items: ItineraryItem[], day: number | null) => items.filter((i) => i.day === day);

/**
 * Muda a posição de um passeio dentro do dia dele. Se ele passa por cima de outro período, fica
 * com o do vizinho. É a mesma regra da API (domain.Itinerary.Move), para a tela não esperar.
 */
export function reorder(items: ItineraryItem[], placeId: string, index: number): ItineraryItem[] {
  const item = items.find((i) => i.place.id === placeId);
  if (!item) return items;
  const day = itemsOf(items, item.day).filter((i) => i !== item);
  const before = day[index - 1]?.period;
  const after = day[index]?.period;
  let period = item.period;
  if (period && before && periods.indexOf(period) < periods.indexOf(before)) period = before;
  else if (period && after && periods.indexOf(period) > periods.indexOf(after)) period = after;
  day.splice(index, 0, { ...item, period });
  return [...items.filter((i) => i.day !== item.day), ...day];
}

/** Dá para já ter ido? O roteiro guarda só o mês, sem o ano (P-05): vale o mês atual e o anterior. */
export function mayHaveGone(month: number | null, now = new Date()): boolean {
  const current = now.getMonth() + 1;
  return month === current || month === (current === 1 ? 12 : current - 1);
}
