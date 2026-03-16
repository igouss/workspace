import preact from '@preact/preset-vite';
import checker from 'vite-plugin-checker';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [
    preact(),
    checker({ typescript: true }),
  ],
  base: '/workspace/',
  build: {
    outDir: 'dist',
  },
  server: {
    allowedHosts: ['fedora.mist-walleye.ts.net'],
    proxy: {
      '/workspace/api': {
        target: 'http://localhost:7690',
        ws: true,
      },
    },
  },
});
