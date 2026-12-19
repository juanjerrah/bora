import type { Photo } from '@bora/api-client';
import { useEffect, useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { PhotoImage, PlacePhoto, prefetchPhotos } from '@/shared/PlacePhoto';

type Props = {
  photos: Photo[];
  index: number;
  seed: string;
  /** Posição do card na pilha: 0 é o topo. Quanto mais fundo, menos fotos ele adianta. */
  depth: number;
};

/**
 * As fotos de um card, trocadas sem espera. No topo, a anterior e a próxima ficam montadas e
 * prontas, e as outras só baixadas: são no máximo três fotos por card na tela.
 */
export function DeckPhotos({ photos, index, seed, depth }: Props) {
  const [settled, setSettled] = useState(false);
  const [failed, setFailed] = useState<string[]>([]);
  const current = photos[index];
  const currentFailed = !!current && failed.includes(current.id);

  // Só depois da foto à vista, para não disputar a rede com ela.
  useEffect(() => {
    if (!settled || depth > 1) return;
    prefetchPhotos(photos.slice(1, depth === 0 ? undefined : 2), 'full');
  }, [settled, depth, photos]);

  const reach = depth === 0 ? 1 : 0;
  return (
    <>
      <PlacePhoto seed={seed} style={StyleSheet.absoluteFill} />
      {photos.map((photo, i) => {
        if (Math.abs(i - index) > reach) return null;
        // A anterior continua por baixo da atual: se esta ainda não chegou, não se vê o fundo.
        const shown = i === index || (i < index && !currentFailed);
        // A que falhou enquanto estava escondida é tentada de novo quando chega a vez dela.
        const retry = i === index && currentFailed;
        return (
          // No iOS, mudar qualquer prop da imagem a recarrega: por isso quem esconde é a View.
          <View key={retry ? `${photo.id}-retry` : photo.id} style={[StyleSheet.absoluteFill, !shown && styles.hidden]}>
            <PhotoImage
              photo={photo}
              size="full"
              priority={i === 0 ? 'high' : 'normal'}
              onLoad={() => {
                if (i === index) setSettled(true);
              }}
              onError={() => {
                if (i === index) setSettled(true);
                setFailed((f) => (f.includes(photo.id) ? f : [...f, photo.id]));
              }}
            />
          </View>
        );
      })}
    </>
  );
}

const styles = StyleSheet.create({ hidden: { opacity: 0 } });
