import type { Photo } from '@bora/api-client';
import { Image, type ImageProps } from 'expo-image';
import { type StyleProp, StyleSheet, View, type ViewStyle } from 'react-native';

import { Horizon, tintFor, type TintName } from '@bora/ui';

import { apiUrl, appVersion } from './config';

// A Wikimedia recusa (403) o User-Agent padrão do Android; este identifica o app.
const headers = { 'User-Agent': `Bora/${appVersion}` };

type Size = 'thumb' | 'full';
/** As fotos do Google vêm como um caminho da nossa API, que redireciona para o endereço do momento. */
const uriOf = (photo: Photo, size: Size) => {
  const uri = size === 'thumb' ? photo.thumb_url : photo.url;
  return uri.startsWith('/') ? `${apiUrl}${uri}` : uri;
};

type Props = {
  photo?: Photo;
  /** Identificador do passeio ou cidade: define a cor da ilustração de fundo. */
  seed: string;
  /** Cor da ilustração, quando quem chama já escolheu. */
  tint?: TintName;
  size?: Size;
  label?: string;
  style?: StyleProp<ViewStyle>;
};

/** Foto de um passeio ou cidade sobre a ilustração, que aparece enquanto carrega ou quando não há foto. */
export function PlacePhoto({ photo, seed, tint, size = 'thumb', label, style }: Props) {
  return (
    <View style={[styles.box, style]}>
      <Horizon tint={tint ?? tintFor(seed)} style={StyleSheet.absoluteFill} />
      {photo ? <PhotoImage photo={photo} size={size} label={label} /> : null}
    </View>
  );
}

type PhotoImageProps = { photo: Photo; size: Size; label?: string } & Pick<ImageProps, 'priority' | 'onLoad' | 'onError'>;

/** Só a foto, sem a ilustração, ocupando todo o espaço de quem a contém. */
export function PhotoImage({ photo, size, label, ...rest }: PhotoImageProps) {
  return (
    <Image
      source={{ uri: uriOf(photo, size), headers }}
      style={StyleSheet.absoluteFill}
      contentFit="cover"
      transition={200}
      recyclingKey={photo.id}
      accessible={!!label}
      accessibilityLabel={label}
      {...rest}
    />
  );
}

/** Baixa as fotos para o cache do aparelho. Uma falha não importa: a foto é buscada de novo ao ser mostrada. */
export function prefetchPhotos(photos: Photo[], size: Size) {
  if (!photos.length) return;
  Image.prefetch(photos.map((p) => uriOf(p, size)), { cachePolicy: 'disk', headers }).catch(() => undefined);
}

/**
 * Endereço da foto já baixada no aparelho, para quem não pode usar o expo-image (o pin do mapa). O Image
 * do React Native não manda o User-Agent no Android, e a Wikimedia responde 403. Vazio se não deu.
 */
export async function localPhoto(photo: Photo, size: Size): Promise<string | undefined> {
  const uri = uriOf(photo, size);
  try {
    let path = await Image.getCachePathAsync(uri);
    if (!path && (await Image.prefetch(uri, { cachePolicy: 'disk', headers }))) path = await Image.getCachePathAsync(uri);
    if (!path) return undefined;
    return path.startsWith('file://') ? path : `file://${path}`;
  } catch {
    return undefined;
  }
}

const styles = StyleSheet.create({ box: { overflow: 'hidden' } });
