import type { Destination } from '@bora/api-client';

/** Cidade abre a própria tela; estado e país abrem a lista de cidades deles. */
export function destinationHref({ id, kind, name }: Pick<Destination, 'id' | 'kind' | 'name'>) {
  return kind === 'city'
    ? ({ pathname: '/destino/[id]', params: { id } } as const)
    : ({ pathname: '/destinos', params: { parent: id, title: name } } as const);
}

/** Cidade com o estado ou, sem ele, o país: "Acre, Brasil". */
export function whereIs(d: Pick<Destination, 'kind' | 'name' | 'region_name' | 'country_name'>): string {
  const region = d.kind === 'city' && d.region_name !== d.name ? d.region_name : '';
  return [region, d.kind === 'country' ? '' : d.country_name].filter(Boolean).join(', ');
}
