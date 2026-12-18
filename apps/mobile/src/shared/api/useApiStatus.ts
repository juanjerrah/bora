import { useEffect, useState } from 'react';

import { api } from './client';

export type ApiStatus = 'checking' | 'online' | 'degraded' | 'offline';

/** Consulta /readyz uma vez. Usado só em desenvolvimento, para ver se a API local responde. */
export function useApiStatus(): ApiStatus {
  const [status, setStatus] = useState<ApiStatus>('checking');
  useEffect(() => {
    let alive = true;
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 4000);
    api
      .GET('/readyz', { signal: controller.signal })
      .then(({ data, error, response }) => {
        if (!alive) return;
        if (data?.status === 'ok') setStatus('online');
        else if (error || response.status === 503) setStatus('degraded');
        else setStatus('offline');
      })
      .catch(() => alive && setStatus('offline'))
      .finally(() => clearTimeout(timer));
    return () => {
      alive = false;
      controller.abort();
    };
  }, []);
  return status;
}
