import { mkdirSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { defineConfig, type Plugin } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// The Go embed needs web/dist to exist before the first frontend build. Vite
// empties the directory, so put the tracked placeholder back after each build.
const distPlaceholder: Plugin = {
  name: 'moneypot-dist-placeholder',
  closeBundle() {
    const dist = fileURLToPath(new URL('./dist', import.meta.url));
    mkdirSync(dist, { recursive: true });
    writeFileSync(new URL('./dist/.gitkeep', import.meta.url), '');
  },
};

export default defineConfig({
  plugins: [svelte(), distPlaceholder],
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
