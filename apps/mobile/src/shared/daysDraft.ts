import type { FreeTime, ItineraryItem, Place, TripChange } from '@bora/api-client';
import { create } from 'zustand';

/**
 * Os dias que o Refinar montou, a caminho do mapa. Nada está gravado ainda: quem grava a viagem,
 * as mudanças e os dias juntos é o "Salvar" do mapa.
 */
export type DaysDraft = {
  destinationId: string;
  trip: { month: number; days: number; free_time: FreeTime };
  changes: TripChange[];
  /** Os passeios como ficariam: com dia os montados, sem dia os que não couberam. */
  items: ItineraryItem[];
  /** Sugestões para os dias livres. */
  suggestions: Place[];
};

export const useDaysDraft = create<{ draft?: DaysDraft }>(() => ({}));

export const setDaysDraft = (draft?: DaysDraft) => useDaysDraft.setState({ draft });
