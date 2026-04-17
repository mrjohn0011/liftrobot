import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/robot':    { target: 'ws://localhost:8000', ws: true },
      '/ui':       { target: 'ws://localhost:8000', ws: true },
      '/registry': 'http://localhost:8000',
      '/cam/stream': { target: 'ws://localhost:8000', ws: true },
    },
  },
})
