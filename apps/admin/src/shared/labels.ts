import type { BestTime, Interest, Locale, ReportReason, ReviewStatus, ReviewTag } from '@bora/api-client';

export const locales: Record<Locale, string> = { 'pt-BR': 'Português', 'en-US': 'Inglês', 'es-ES': 'Espanhol' };

export const categories: Record<Interest, string> = {
  beaches: 'Praias',
  nature: 'Natureza',
  museums: 'Museus',
  food: 'Comida',
  viewpoints: 'Mirantes',
  history: 'História',
  street_art: 'Arte de rua',
  nightlife: 'Vida noturna',
  adventure: 'Aventura',
  shopping: 'Compras',
};

export const bestTimes: Record<BestTime, string> = {
  early_morning: 'Começo da manhã',
  morning: 'Manhã',
  midday: 'Meio do dia',
  afternoon: 'Tarde',
  sunset: 'Pôr do sol',
  night: 'Noite',
  any: 'Qualquer hora',
};

export const statuses: Record<ReviewStatus, string> = { draft: 'Rascunho', approved: 'No ar', rejected: 'Rejeitado' };

export const periods = { full_day: 'Dia inteiro', morning: 'Manhã', afternoon: 'Tarde', night: 'Noite' } as const;
export const fits = { fits: 'Encaixa', adjust: 'Com ajuste', no: 'Não encaixa' } as const;
export const confidences = { high: 'alta', medium: 'média', low: 'baixa' } as const;
export const months = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez'];
export const rains = { low: 'pouca', medium: 'média', high: 'muita' } as const;

export const reviewTags: Record<ReviewTag, string> = {
  great_view: 'Vista incrível',
  worth_it: 'Vale a visita',
  good_photos: 'Bom para fotos',
  easy_access: 'Fácil de chegar',
  short_lines: 'Pouca fila',
  kid_friendly: 'Bom com crianças',
  long_lines: 'Fila longa',
  crowded: 'Muito cheio',
  overpriced: 'Caro pelo que oferece',
  hard_access: 'Difícil de chegar',
  little_info: 'Pouca informação',
  poorly_kept: 'Mal conservado',
};

export const reportReasons: Record<ReportReason, string> = {
  offensive: 'Ofensiva',
  spam: 'Propaganda ou golpe',
  privacy: 'Expõe alguém',
  other: 'Outro motivo',
};

const fields: Record<string, string> = {
  geo: 'coordenada',
  duration: 'duração',
  best_time: 'melhor horário',
  season: 'temporada',
  period_fit: 'encaixe por período',
  texts: 'textos',
};

export function warning(code: string): string {
  const known: Record<string, string> = {
    geo_missing: 'Sem coordenada',
    geo_unverified: 'Coordenada só da IA: confira no mapa',
    far_from_city: 'A mais de 60 km da cidade',
    no_photos: 'Sem foto',
    missing_translation: 'Falta tradução',
  };
  const field = code.replace('low_confidence_', '');
  return known[code] ?? `Confiança baixa: ${fields[field] ?? field}`;
}
