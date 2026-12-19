import { useQuery } from '@tanstack/react-query';

import { call } from './api/call';
import { api } from './api/client';
import { useLanguage } from './i18n/useLanguage';

/** Uma cidade, com a mesma chave em todos os módulos para reaproveitar a leitura. */
export function useDestination(id: string) {
  const lang = useLanguage();
  return useQuery({
    queryKey: ['destination', lang, id],
    queryFn: () => call(api.GET('/v1/catalog/destinations/{id}', { params: { path: { id }, query: { lang } } })),
  });
}
