import { keepPreviousData, useInfiniteQuery, useQuery } from '@tanstack/react-query';

import { call } from '@/shared/api/call';
import { api } from '@/shared/api/client';
import { useLanguage } from '@/shared/i18n/useLanguage';

import type { Position } from './useLocation';

export function useHome(country: string | undefined) {
  const lang = useLanguage();
  return useQuery({
    queryKey: ['home', lang, country],
    queryFn: () => call(api.GET('/v1/catalog/home', { params: { query: { lang, country } } })),
    placeholderData: keepPreviousData,
  });
}

/** A posição vai arredondada (cerca de 100 m): basta para a lista e não guarda o ponto exato. */
export function useNearby(at: Position | undefined) {
  const lang = useLanguage();
  const lat = at && Number(at.lat.toFixed(3));
  const lng = at && Number(at.lng.toFixed(3));
  return useQuery({
    queryKey: ['nearby', lang, lat, lng],
    queryFn: () => call(api.GET('/v1/catalog/nearby', { params: { query: { lang, lat: lat!, lng: lng! } } })),
    enabled: !!at,
    select: (d) => d.places,
  });
}

export function useSearch(q: string) {
  const lang = useLanguage();
  return useQuery({
    queryKey: ['search', lang, q.toLowerCase()],
    queryFn: () => call(api.GET('/v1/catalog/search', { params: { query: { lang, q } } })),
    enabled: q.length >= 2,
    select: (d) => d.destinations,
    placeholderData: keepPreviousData,
  });
}

export function useCountries() {
  const lang = useLanguage();
  return useQuery({
    queryKey: ['countries', lang],
    queryFn: () => call(api.GET('/v1/catalog/countries', { params: { query: { lang } } })),
    select: (d) => d.countries,
  });
}

export type DestinationFilter = { world?: true; country?: string; parent?: string };

export function useDestinations(filter: DestinationFilter) {
  const lang = useLanguage();
  return useQuery({
    queryKey: ['destinations', lang, filter],
    queryFn: () => call(api.GET('/v1/catalog/destinations', { params: { query: { lang, ...filter } } })),
    select: (d) => d.destinations,
  });
}

export function useDestination(id: string) {
  const lang = useLanguage();
  return useQuery({
    queryKey: ['destination', lang, id],
    queryFn: () => call(api.GET('/v1/catalog/destinations/{id}', { params: { path: { id }, query: { lang } } })),
  });
}

const pageSize = 20;

export function usePlaces(id: string) {
  const lang = useLanguage();
  return useInfiniteQuery({
    queryKey: ['places', lang, id],
    queryFn: ({ pageParam }) =>
      call(
        api.GET('/v1/catalog/destinations/{id}/places', {
          params: { path: { id }, query: { lang, limit: pageSize, offset: pageParam } },
        }),
      ),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => (pages.length * pageSize < last.total ? pages.length * pageSize : undefined),
    select: (d) => d.pages.flatMap((p) => p.places),
  });
}
