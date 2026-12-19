import type { Photo } from '@bora/api-client';
import { Image } from 'expo-image';
import { type StyleProp, StyleSheet, View, type ViewStyle } from 'react-native';

import { Horizon, tintFor, type TintName } from '@bora/ui';

import { appVersion } from './config';

// A Wikimedia recusa (403) o User-Agent padrão do Android; este identifica o app.
const headers = { 'User-Agent': `Bora/${appVersion}` };

type Props = {
  photo?: Photo;
  /** Identificador do passeio ou cidade: define a cor da ilustração de fundo. */
  seed: string;
  /** Cor da ilustração, quando quem chama já escolheu. */
  tint?: TintName;
  size?: 'thumb' | 'full';
  label?: string;
  style?: StyleProp<ViewStyle>;
};

/** Foto de um passeio ou cidade sobre a ilustração, que aparece enquanto carrega ou quando não há foto. */
export function PlacePhoto({ photo, seed, tint, size = 'thumb', label, style }: Props) {
  return (
    <View style={[styles.box, style]}>
      <Horizon tint={tint ?? tintFor(seed)} style={StyleSheet.absoluteFill} />
      {photo ? (
        <Image
          source={{ uri: size === 'thumb' ? photo.thumb_url : photo.url, headers }}
          style={StyleSheet.absoluteFill}
          contentFit="cover"
          transition={200}
          recyclingKey={photo.id}
          accessible={!!label}
          accessibilityLabel={label}
        />
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({ box: { overflow: 'hidden' } });
