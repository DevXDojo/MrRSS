import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import { fileURLToPath, URL } from 'node:url';
import { renderPage } from './seo.js';

export default defineConfig({
  plugins: [vue(), { name: 'mrrss-pages', transformIndexHtml: renderPage }],
  build: {
    rollupOptions: {
      input: ['index.html', 'en/index.html'],
    },
  },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 3000,
  },
});
