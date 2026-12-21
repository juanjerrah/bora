import type { BestTime, DayPeriod, ItineraryItem, Place } from '@bora/api-client';

/** Períodos na ordem do dia (RF-31). */
export const periods: DayPeriod[] = ['morning', 'afternoon', 'sunset', 'night'];

/** O maior número de dias de um roteiro (RF-40). */
export const maxDays = 14;

/** Passeios de um dia, na ordem; null são os "Ainda sem dia". */
export const itemsOf = (items: ItineraryItem[], day: number | null) => items.filter((i) => i.day === day);

const rank = (p: DayPeriod | null) => (p ? periods.indexOf(p) : -1);

/**
 * Período de um passeio que chega a um dia, pelo melhor horário do catálogo. "Qualquer hora" vai
 * para a manhã ou a tarde, a que tiver menos passeios. É a regra da API (domain.suggest).
 */
export function suggestPeriod(bestTime: BestTime, day: ItineraryItem[]): DayPeriod {
  switch (bestTime) {
    case 'early_morning':
    case 'morning':
      return 'morning';
    case 'midday':
    case 'afternoon':
      return 'afternoon';
    case 'sunset':
      return 'sunset';
    case 'night':
      return 'night';
  }
  const count = (p: DayPeriod) => day.filter((i) => i.period === p).length;
  return count('afternoon') < count('morning') ? 'afternoon' : 'morning';
}

/**
 * Põe um passeio num dia (null é "Ainda sem dia"), na posição `index`. Sem posição, ele vai para
 * depois do último do mesmo período. Se cair entre períodos que não são o dele, fica com o do
 * vizinho. É a mesma regra da API (domain.Itinerary.Move), para a tela não esperar.
 */
export function moveTo(items: ItineraryItem[], placeId: string, day: number | null, index?: number): ItineraryItem[] {
  const item = items.find((i) => i.place.id === placeId);
  if (!item) return items;
  const rest = items.filter((i) => i !== item);
  const target = itemsOf(rest, day);
  let period: DayPeriod | null = null;
  if (day !== null) period = item.day === day && item.period ? item.period : suggestPeriod(item.place.best_time, target);
  let at = target.length;
  if (index !== undefined) {
    at = Math.min(Math.max(index, 0), target.length);
    const before = target[at - 1]?.period ?? null;
    const after = target[at]?.period ?? null;
    if (period && before && rank(period) < rank(before)) period = before;
    else if (period && after && rank(period) > rank(after)) period = after;
  } else if (day !== null) {
    while (at > 0 && rank(target[at - 1]!.period) > rank(period)) at -= 1;
  }
  target.splice(at, 0, { ...item, day, period });
  return [...rest.filter((i) => i.day !== day), ...target];
}

/** Muda a posição de um passeio dentro do dia dele. */
export const reorder = (items: ItineraryItem[], placeId: string, index: number) =>
  moveTo(items, placeId, items.find((i) => i.place.id === placeId)?.day ?? null, index);

/** Adiciona um passeio novo no fim de um dia. */
export function addTo(items: ItineraryItem[], place: Place, day: number): ItineraryItem[] {
  return moveTo([...items, { place, day: null, period: null }], place.id, day);
}

/** Os dias como a API os grava: cada passeio com dia, na ordem. */
export const toPlan = (items: ItineraryItem[], days: number) =>
  Array.from({ length: days }, (_, i) => i + 1).flatMap((day) =>
    itemsOf(items, day).map((i) => ({ place_id: i.place.id, day, period: i.period ?? suggestPeriod(i.place.best_time, []) })),
  );

/** Dá para já ter ido? O roteiro guarda só o mês, sem o ano (P-05): vale o mês atual e o anterior. */
export function mayHaveGone(month: number | null, now = new Date()): boolean {
  const current = now.getMonth() + 1;
  return month === current || month === (current === 1 ? 12 : current - 1);
}

type Point = { lat: number; lng: number };

/** Distância em metros pela linha reta. */
export function distanceM(a: Point, b: Point): number {
  const r = 6_371_000;
  const rad = Math.PI / 180;
  const dLat = (b.lat - a.lat) * rad;
  const dLng = (b.lng - a.lng) * rad;
  const h = Math.sin(dLat / 2) ** 2 + Math.cos(a.lat * rad) * Math.cos(b.lat * rad) * Math.sin(dLng / 2) ** 2;
  return 2 * r * Math.asin(Math.sqrt(h));
}

/** Trecho estimado pela linha reta (P-03): a pé até 1,5 km, depois de carro. É a regra da API (domain.Travel). */
export function estimateLeg(a: Point, b: Point): { mode: 'walk' | 'car'; minutes: number } {
  const m = distanceM(a, b);
  if (m <= 1500) return { mode: 'walk', minutes: Math.max(1, Math.round(m / 80)) };
  return { mode: 'car', minutes: Math.round(3 + (m / 1000) * 3) };
}
