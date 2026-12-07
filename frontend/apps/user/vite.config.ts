import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import { dirname, resolve } from 'path'
import { fileURLToPath } from 'url'

const __dirname = dirname(fileURLToPath(import.meta.url))

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@app':            resolve(__dirname, 'src/app'),
      '@features':       resolve(__dirname, 'src/features'),
      '@pages':          resolve(__dirname, 'src/pages'),
      '@eiger/shared':   resolve(__dirname, '../../packages/shared/src'),
      '@eiger/gen':      resolve(__dirname, '../../gen/src'),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: ['src/test-setup.ts'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'lcov'],
    },
  },
})
