import type { Problem } from '@bora/api-client';

const timeoutMs = 15_000;

/** Erro da API com o `code` estável do Problem, ou "offline" quando não houve resposta. */
export class ApiError extends Error {
  constructor(
    readonly code: string,
    readonly status = 0,
  ) {
    super(code);
    this.name = 'ApiError';
  }
}

type Result<T> = { data?: T; error?: Problem; response: Response };

/** Espera a resposta e devolve os dados, ou lança ApiError. */
export async function call<T>(request: Promise<Result<T>>, limitMs = timeoutMs): Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const timeout = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new ApiError('offline')), limitMs);
  });
  try {
    const { data, error, response } = await Promise.race([request, timeout]);
    if (!response.ok) throw new ApiError(error?.code ?? 'internal', response.status);
    return data as T;
  } catch (e) {
    throw e instanceof ApiError ? e : new ApiError('offline');
  } finally {
    clearTimeout(timer);
  }
}

const known = ['offline', 'rate_limited', 'daily_limit', 'otp_invalid', 'otp_expired', 'invalid_token', 'provider_unavailable', 'unauthorized', 'not_found', 'invalid_image'];

/** Chave de tradução da mensagem para mostrar à pessoa. */
export function errorKey(e: unknown): string {
  return e instanceof ApiError && known.includes(e.code) ? `errors.${e.code}` : 'errors.generic';
}
