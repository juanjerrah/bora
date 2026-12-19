import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// A API não libera CORS: em desenvolvimento o painel a chama pela própria origem, via proxy.
// Publicado, ele precisa ficar atrás do mesmo domínio da API.
const proxy = { '/v1': process.env.API_URL || 'http://localhost:8080' };

export default defineConfig({
  plugins: [react()],
  server: { port: 5173, proxy },
  preview: { port: 5173, proxy },
});
