import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  // The content policy refuses inlined files, so keep them separate.
  build: { assetsInlineLimit: 0 },
  server: {
    port: 5173,
    strictPort: true,
    proxy: { '/api': { target: 'http://localhost:3042', ws: true } },
  },
  test: { environment: 'jsdom', setupFiles: './src/test-setup.ts', restoreMocks: true, unstubGlobals: true },
})
