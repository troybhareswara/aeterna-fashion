import { defineConfig } from 'astro/config';
import svelte from '@astrojs/svelte';

export default defineConfig({
  output: 'static',
  integrations: [svelte()],
  server: {
    host: 'localhost',
    port: 4321
  },
  vite: {
    server: {
      proxy: {
        '/api': 'http://127.0.0.1:8080'
      }
    },
    preview: {
      proxy: {
        '/api': 'http://127.0.0.1:8080'
      }
    }
  }
});
