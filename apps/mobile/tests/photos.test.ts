import * as ImagePicker from 'expo-image-picker';

import { photoUri, PhotosUnavailable, pickPhotos, uploadPhoto } from '@/modules/reviews/photos';
import { openSession } from '@/shared/session';

import { makeSession, makeUser } from './fakeApi';

const mockDevice = { width: 4000, height: 3000, native: true };
const mockResized = jest.fn();

jest.mock('expo', () => {
  const expo = jest.requireActual<typeof import('expo')>('expo');
  const wanted = ['ExponentImagePicker', 'ExpoImageManipulator', 'FileSystem'];
  return {
    ...expo,
    requireOptionalNativeModule: (name: string) =>
      wanted.includes(name) ? (mockDevice.native ? {} : null) : expo.requireOptionalNativeModule(name),
  };
});
jest.mock('expo-image-picker', () => ({ launchImageLibraryAsync: jest.fn() }));
jest.mock('expo-image-manipulator', () => ({
  SaveFormat: { JPEG: 'jpeg' },
  ImageManipulator: {
    manipulate: () => {
      const image = { width: mockDevice.width, height: mockDevice.height, saveAsync: async () => ({ uri: 'file:///menor.jpg' }) };
      const context = { resize: (size: unknown) => (mockResized(size), context), renderAsync: async () => image };
      return context;
    },
  },
}));
jest.mock('expo-file-system', () => ({
  File: function (path: string) {
    return { arrayBuffer: async () => new TextEncoder().encode(path).buffer };
  },
}));

let sent: { url: string; init: RequestInit }[];
const answer = (status: number, body: unknown) => {
  globalThis.fetch = (async (url: string, init: RequestInit) => {
    sent.push({ url, init });
    return new Response(JSON.stringify(body), { status });
  }) as unknown as typeof fetch;
};

beforeEach(async () => {
  sent = [];
  mockResized.mockClear();
  Object.assign(mockDevice, { width: 4000, height: 3000, native: true });
  jest.mocked(ImagePicker.launchImageLibraryAsync).mockReset();
  await openSession(makeSession(makeUser(), { access_token: 'token' }));
});

test('envia a foto reduzida, como JPEG e com o token', async () => {
  answer(201, { id: 'f1' });
  expect(await uploadPhoto('file:///a.heic')).toEqual({ id: 'f1' });
  expect(mockResized).toHaveBeenCalledWith({ width: 1600 });
  expect(sent[0]?.url).toMatch(/\/v1\/media\/photos$/);
  expect(sent[0]?.init).toMatchObject({ method: 'POST', headers: { Authorization: 'Bearer token', 'Content-Type': 'image/jpeg' } });
  expect((sent[0]?.init.body as ArrayBuffer).byteLength).toBe('file:///menor.jpg'.length);

  Object.assign(mockDevice, { width: 3000, height: 4000 });
  await uploadPhoto('file:///b.jpg');
  expect(mockResized).toHaveBeenLastCalledWith({ height: 1600 });

  Object.assign(mockDevice, { width: 800, height: 600 });
  await uploadPhoto('file:///c.jpg');
  expect(mockResized).toHaveBeenCalledTimes(2); // a pequena vai como está
});

test('a recusa da API chega com o código dela', async () => {
  answer(422, { code: 'invalid_image' });
  await expect(uploadPhoto('file:///a.jpg')).rejects.toMatchObject({ code: 'invalid_image', status: 422 });
});

test('escolher fotos respeita o limite, e cancelar não traz nada', async () => {
  const pick = jest.mocked(ImagePicker.launchImageLibraryAsync);
  pick.mockResolvedValueOnce({ canceled: false, assets: ['a', 'b', 'c'].map((uri) => ({ uri, width: 1, height: 1 })) });
  expect(await pickPhotos(2)).toEqual(['a', 'b']);
  pick.mockResolvedValueOnce({ canceled: true, assets: null });
  expect(await pickPhotos(2)).toEqual([]);
});

test('num app gerado sem a parte nativa, avisa em vez de quebrar', async () => {
  mockDevice.native = false;
  await expect(pickPhotos(1)).rejects.toBeInstanceOf(PhotosUnavailable);
  expect(ImagePicker.launchImageLibraryAsync).not.toHaveBeenCalled();
});

test('endereço relativo ganha o da API; completo fica como veio', () => {
  expect(photoUri('/v1/media/photos/x')).toMatch(/^http.+\/v1\/media\/photos\/x$/);
  expect(photoUri('https://cdn/x.jpg')).toBe('https://cdn/x.jpg');
});
