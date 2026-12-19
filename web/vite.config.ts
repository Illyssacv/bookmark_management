import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Dev: forward API calls to the Go server so the browser sees one origin (no CORS needed).
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: { '/v1': 'http://localhost:8080' },
  },
})
