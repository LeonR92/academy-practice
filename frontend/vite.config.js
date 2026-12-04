import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [tailwindcss(), svelte()],
  build: {
    // Output goes into the Go module so go:embed can bundle it.
    outDir: '../backend/internal/web/dist',
    emptyOutDir: true,
  },
  server: {
    // Forward API calls to the Go backend, so no CORS setup is needed.
    proxy: { '/api': 'http://localhost:8080' },
  },
})
