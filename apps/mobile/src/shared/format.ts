const oneDecimal = (n: number, lang: string) => (Math.round(n * 10) / 10).toLocaleString(lang, { maximumFractionDigits: 1 });

/** "650 m" ou "2,4 km". */
export function formatDistance(meters: number, lang: string): string {
  if (meters < 995) return `${Math.max(10, Math.round(meters / 10) * 10)} m`;
  return `${oneDecimal(meters / 1000, lang)} km`;
}

function oneDuration(minutes: number): string {
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  if (!h) return `${m} min`;
  return m ? `${h} h ${m}` : `${h} h`;
}

/** "45 min", "2–3 h" ou "45 min–1 h 30". */
export function formatDuration(min: number, max: number): string {
  if (min === max) return oneDuration(min);
  if (max < 60) return `${min}–${max} min`;
  if (min >= 60 && min % 60 === 0 && max % 60 === 0) return `${min / 60}–${max / 60} h`;
  return `${oneDuration(min)}–${oneDuration(max)}`;
}

/** "4,3". */
export const formatRating = (n: number, lang: string) => n.toLocaleString(lang, { minimumFractionDigits: 1, maximumFractionDigits: 1 });

/** Nota do Google Maps, sempre com a origem: "4,6 no Google (1.234)". */
export const googleRatingParts = (g: { rating: number; count: number }, lang: string) => ({
  rating: formatRating(g.rating, lang),
  count: g.count.toLocaleString(lang),
});

/** Há quanto tempo, como chave de tradução: o Hermes não tem Intl.RelativeTimeFormat. */
export function timeAgo(date: string, now = Date.now()): { key: string; count: number } {
  const days = Math.max(0, Math.floor((now - Date.parse(date)) / 86_400_000));
  if (days < 1) return { key: 'ago.today', count: 0 };
  if (days < 7) return { key: 'ago.days', count: days };
  if (days < 30) return { key: 'ago.weeks', count: Math.floor(days / 7) };
  if (days < 365) return { key: 'ago.months', count: Math.floor(days / 30) };
  return { key: 'ago.years', count: Math.floor(days / 365) };
}
