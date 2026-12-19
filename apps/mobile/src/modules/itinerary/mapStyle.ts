import type { MapStyleElement } from 'react-native-maps';

import { colors, mapColors } from '@bora/ui';

const rule = (featureType: string, elementType: string, ...stylers: object[]): MapStyleElement => ({ featureType, elementType, stylers });
const hidden = { visibility: 'off' };

/**
 * Cores do Bora no Google Maps: terreno, relevo e quadras em cinza, parques em verde, água azul, ruas brancas e rodovias em laranja claro.
 * Só vale no Android; o mapa da Apple não aceita estilo. Numa mesma regra, a última vence.
 */
export const mapStyle: MapStyleElement[] = [
  rule('all', 'labels.icon', hidden),
  rule('all', 'labels.text.fill', { color: colors.inkSecondary }),
  rule('all', 'labels.text.stroke', { color: colors.surface }),

  rule('landscape', 'geometry', { color: mapColors.land }),
  rule('landscape.natural.landcover', 'geometry', { color: mapColors.relief }),
  rule('landscape.natural.terrain', 'geometry', { color: mapColors.relief }),
  rule('administrative', 'geometry.stroke', { color: colors.subtle }),
  rule('administrative.land_parcel', 'all', hidden),
  rule('administrative.locality', 'labels.text.fill', { color: colors.ink }),

  // O Android ignora showsPointsOfInterests: os lugares do Google são escondidos aqui.
  rule('poi', 'labels', hidden),
  rule('poi', 'geometry', { color: mapColors.block }),
  rule('poi.park', 'geometry', { color: mapColors.park }),
  rule('transit', 'labels', hidden),
  rule('transit', 'geometry', { color: colors.subtle }),

  rule('road', 'geometry.fill', { color: colors.surface }),
  rule('road', 'geometry.stroke', { color: colors.outline }),
  rule('road.highway', 'geometry.fill', { color: mapColors.highway }),
  rule('road.highway', 'geometry.stroke', { color: mapColors.highwayEdge }),

  rule('water', 'geometry', { color: mapColors.water }),
  rule('water', 'labels.text.fill', { color: mapColors.waterText }),
  rule('water', 'labels.text.stroke', hidden),
];
