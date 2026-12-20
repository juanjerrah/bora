import type { Problem, UserPhoto } from '@bora/api-client';
import { requireOptionalNativeModule } from 'expo';

import { ApiError, call } from '@/shared/api/call';
import { apiUrl } from '@/shared/config';
import { getAccessToken } from '@/shared/session/session';

export const maxPhotos = 6;
/** O servidor guarda até 1600 px; mandar mais só gastaria os dados da pessoa. */
const maxSide = 1600;

/** Endereço completo de uma foto, que a API devolve relativo a ela. */
export const photoUri = (path: string) => (path.startsWith('/') ? `${apiUrl}${path}` : path);

/** Esta versão do app foi gerada antes de existir o envio de fotos. */
export class PhotosUnavailable extends Error {}

/**
 * Pacotes com parte nativa, carregados só na hora: num app gerado antes deles, o resto continua
 * abrindo. A pergunta vem antes do `require` porque um que falha fecha o app, mesmo dentro de um `try`.
 */
function native() {
  const present = ['ExponentImagePicker', 'ExpoImageManipulator', 'FileSystem'].every((name) => requireOptionalNativeModule(name));
  if (!present) throw new PhotosUnavailable();
  /* eslint-disable @typescript-eslint/no-require-imports */
  return {
    picker: require('expo-image-picker') as typeof import('expo-image-picker'),
    manipulator: require('expo-image-manipulator') as typeof import('expo-image-manipulator'),
    files: require('expo-file-system') as typeof import('expo-file-system'),
  };
  /* eslint-enable @typescript-eslint/no-require-imports */
}

/** Abre as fotos do aparelho. O seletor do sistema não precisa de permissão. */
export async function pickPhotos(limit: number): Promise<string[]> {
  const { picker } = native();
  const result = await picker.launchImageLibraryAsync({
    mediaTypes: ['images'],
    allowsMultipleSelection: limit > 1,
    selectionLimit: limit,
    orderedSelection: true,
  });
  // Nem todo Android respeita o limite do seletor.
  return (result.assets ?? []).map((a) => a.uri).slice(0, limit);
}

/** Reduz a foto, o que também descarta o local e a data gravados nela, e envia. */
export async function uploadPhoto(uri: string): Promise<UserPhoto> {
  const { manipulator, files } = native();
  const original = await manipulator.ImageManipulator.manipulate(uri).renderAsync();
  const side = Math.max(original.width, original.height);
  const size = original.width >= original.height ? { width: maxSide } : { height: maxSide };
  const image = side > maxSide ? await manipulator.ImageManipulator.manipulate(original).resize(size).renderAsync() : original;
  const saved = await image.saveAsync({ format: manipulator.SaveFormat.JPEG, compress: 0.8 });
  const body = await new files.File(saved.uri).arrayBuffer();
  return call(send(body), 60_000);
}

async function send(body: ArrayBuffer) {
  const token = await getAccessToken();
  if (!token) throw new ApiError('unauthorized', 401);
  const response = await fetch(`${apiUrl}/v1/media/photos`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'image/jpeg' },
    body,
  });
  const json: unknown = await response.json().catch(() => undefined);
  return response.ok ? { data: json as UserPhoto, response } : { error: json as Problem | undefined, response };
}
