import { focusManager, QueryClient } from '@tanstack/react-query';
import { AppState, Platform } from 'react-native';

import { ApiError } from './call';

/** Cache de leitura da API. O catálogo muda pouco; recarrega ao voltar para o app. */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5 * 60_000,
      // 4xx não muda se repetir; falta de conexão, talvez.
      retry: (failures, e) => failures < 1 && (!(e instanceof ApiError) || e.status === 0 || e.status >= 500),
      retryDelay: 500,
    },
  },
});

if (Platform.OS !== 'web') {
  focusManager.setEventListener((setFocused) => {
    const sub = AppState.addEventListener('change', (state) => setFocused(state === 'active'));
    return () => sub.remove();
  });
}
