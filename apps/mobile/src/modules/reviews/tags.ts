import type { ReviewTag } from '@bora/api-client';

const good: ReviewTag[] = ['great_view', 'worth_it', 'good_photos', 'easy_access', 'short_lines', 'kid_friendly'];
const bad: ReviewTag[] = ['long_lines', 'crowded', 'overpriced', 'hard_access', 'little_info', 'poorly_kept'];

export const isGood = (rating: number) => rating >= 4;

/** As etiquetas que combinam com a nota (RF-51). */
export const tagsFor = (rating: number) => (isGood(rating) ? good : bad);
