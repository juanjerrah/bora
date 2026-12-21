import type { Interest, Place } from '@bora/api-client';
import { useEffect, useRef, useState } from 'react';
import { Image, StyleSheet, View } from 'react-native';
import { type MapMarker, Marker } from 'react-native-maps';
import Svg, { Path } from 'react-native-svg';

import { colors, Icon, type IconName, radius, Text } from '@bora/ui';

import { localPhoto } from '@/shared/PlacePhoto';

const categoryIcons: Record<Interest, IconName> = {
  beaches: 'umbrella',
  nature: 'tree',
  museums: 'museum',
  food: 'fork',
  viewpoints: 'mountain',
  history: 'castle',
  street_art: 'palette',
  nightlife: 'moon',
  adventure: 'compass',
  shopping: 'bag',
};

/** Espaço em volta da gota para o selo, que passa da borda. */
const side = 8;
const above = 6;

type Props = {
  place: Place;
  color: string;
  label: string;
  selected: boolean;
  compact: boolean;
  zIndex: number;
  onPress: () => void;
};

/**
 * Marcador em gota: a ponta no lugar, a foto no círculo, o número do passeio no selo e a cor do dia.
 * Sem foto, ou enquanto ela não chega, o círculo mostra o ícone da categoria.
 */
export function DropPin({ place, color, label, selected, compact, zIndex, onPress }: Props) {
  const marker = useRef<MapMarker>(null);
  const photo = place.photos[0];
  const [file, setFile] = useState<string>();
  const [loaded, setLoaded] = useState(false);
  const category = place.categories[0];
  // Medidas do design: gota de 48×60 e círculo de 3/4 da largura, no centro da cabeça.
  const width = selected ? 56 : compact ? 34 : 44;
  const height = width * 1.25;
  const circle = width * 0.75;

  const photoId = photo?.id;
  useEffect(() => {
    if (!photo) return;
    let active = true;
    void localPhoto(photo, 'thumb').then((uri) => {
      if (active) setFile(uri);
    });
    return () => {
      active = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- a foto é a mesma enquanto o id for o mesmo
  }, [photoId]);

  // O Android desenha o marcador como imagem e só a refaz por alguns quadros depois de montar. A foto
  // chega mais tarde, então cada mudança pede o redesenho: na hora e quando o layout já assentou.
  const look = `${color}${label}${width}${loaded}`;
  const [drawn, setDrawn] = useState('');
  useEffect(() => {
    marker.current?.redraw();
    const timer = setTimeout(() => {
      marker.current?.redraw();
      setDrawn(look);
    }, 300);
    return () => clearTimeout(timer);
  }, [look]);

  return (
    <Marker
      ref={marker}
      coordinate={{ latitude: place.lat, longitude: place.lng }}
      anchor={{ x: 0.5, y: 1 }}
      zIndex={zIndex}
      tracksViewChanges={drawn !== look}
      onPress={onPress}
      accessibilityLabel={place.name}
    >
      {/* Sem collapsable={false} o Android descarta esta View e mede o marcador só pela gota. */}
      <View collapsable={false} style={{ width: width + side * 2, height: height + above }}>
        <Svg width={width} height={height} viewBox="0 0 48 60" style={styles.drop}>
          <Path
            d="M24 58C20 52 3 36 3 23.5a21 21 0 0 1 42 0C45 36 28 52 24 58z"
            fill={color}
            stroke={colors.surface}
            strokeWidth={2.5}
            strokeLinejoin="round"
          />
        </Svg>
        <View
          style={[
            styles.circle,
            {
              left: side + width / 8,
              top: above + width * 0.1146,
              width: circle,
              height: circle,
              borderRadius: circle / 2,
              borderColor: loaded ? colors.surface : color,
              backgroundColor: color,
            },
          ]}
        >
          {loaded ? null : (
            <Icon name={category ? categoryIcons[category] : 'pin'} size={Math.round(width * 0.4)} strokeWidth={2.4} color={colors.onPrimary} />
          )}
          {file ? (
            <Image
              testID={`foto-${place.id}`}
              source={{ uri: file }}
              style={StyleSheet.absoluteFill}
              fadeDuration={0}
              onLoad={() => setLoaded(true)}
              accessibilityIgnoresInvertColors
            />
          ) : null}
        </View>
        <View style={[styles.badge, { backgroundColor: color }]}>
          <Text variant="micro" style={styles.badgeText}>
            {label}
          </Text>
        </View>
      </View>
    </Marker>
  );
}

const styles = StyleSheet.create({
  drop: { position: 'absolute', left: side, top: above },
  circle: { position: 'absolute', alignItems: 'center', justifyContent: 'center', overflow: 'hidden', borderWidth: 2 },
  badge: {
    position: 'absolute',
    top: 0,
    right: 0,
    minWidth: 21,
    height: 21,
    paddingHorizontal: 4,
    borderRadius: radius.pill,
    borderWidth: 2,
    borderColor: colors.surface,
    alignItems: 'center',
    justifyContent: 'center',
  },
  badgeText: { color: colors.onPrimary, fontSize: 11, lineHeight: 14 },
});
