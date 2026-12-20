import type { UserPhoto } from '@bora/api-client';
import { useRef, useState } from 'react';

import { errorKey } from '@/shared/api/call';

import { maxPhotos, photoUri, PhotosUnavailable, pickPhotos, uploadPhoto } from './photos';

export type FormPhoto = { key: string; uri: string; id?: string; state: 'sending' | 'ready' | 'failed' };

/** Fotos do formulário: cada uma é enviada assim que é escolhida. */
export function usePhotoUploads(initial: UserPhoto[]) {
  const [photos, setPhotos] = useState<FormPhoto[]>(() =>
    initial.map((p) => ({ key: p.id, uri: photoUri(p.thumb_url), id: p.id, state: 'ready' })),
  );
  const [error, setError] = useState<string>();
  const next = useRef(0);

  const change = (key: string, to: Partial<FormPhoto>) => setPhotos((list) => list.map((p) => (p.key === key ? { ...p, ...to } : p)));

  const send = async ({ key, uri }: Pick<FormPhoto, 'key' | 'uri'>) => {
    setError(undefined);
    change(key, { state: 'sending' });
    try {
      const { id } = await uploadPhoto(uri);
      change(key, { id, state: 'ready' });
    } catch (e) {
      change(key, { state: 'failed' });
      setError(errorKey(e));
    }
  };

  const add = async () => {
    setError(undefined);
    try {
      const uris = await pickPhotos(maxPhotos - photos.length);
      const added = uris.map((uri): FormPhoto => ({ key: `nova-${next.current++}`, uri, state: 'sending' }));
      setPhotos((list) => [...list, ...added]);
      await Promise.all(added.map(send));
    } catch (e) {
      setError(e instanceof PhotosUnavailable ? 'reviews.photosUnavailable' : 'errors.generic');
    }
  };

  const remove = (key: string) => {
    setError(undefined);
    setPhotos((list) => list.filter((p) => p.key !== key));
  };

  return { photos, error, add, retry: send, remove };
}
