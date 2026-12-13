import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
  plugins: [svelte()],
  // Vitest transforms in SSR mode by default; prefer the browser Svelte build so
  // DOM tests can use mount() while explicit svelte/server imports still work.
  resolve: {
    conditions: ['browser'],
  },
  server: {
    host: '127.0.0.1',
    proxy: {
      '/api': 'http://127.0.0.1:8002',
      '/healthz': 'http://127.0.0.1:8002',
    },
  },
});
