import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// Vite loads its configuration through a default export.
export default defineConfig({
  plugins: [react()],
  build: {
    rolldownOptions: {
      output: {
        // Libraries change less often than the dashboard, so keeping them in
        // their own chunks lets browsers reuse them across releases.
        codeSplitting: {
          groups: [
            {
              name: 'react',
              test: /node_modules[\\/](react|react-dom|react-router|scheduler)[\\/]/,
            },
            {
              name: 'chakra',
              test: /node_modules[\\/](@chakra-ui|@ark-ui|@zag-js|@emotion|@floating-ui|@internationalized|@pandacss)[\\/]/,
            },
            { name: 'vendor', test: /node_modules[\\/]/ },
          ],
        },
      },
    },
  },
  server: {
    proxy: {
      // The Go server's CrossOriginProtection compares Origin with Host when
      // Sec-Fetch-Site is absent, so the proxy keeps the browser's Host header
      // (no changeOrigin) to make proxied requests look same-origin.
      '/api': { target: 'http://127.0.0.1:18091' },
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/setupTests.ts'],
    restoreMocks: true,
  },
});
