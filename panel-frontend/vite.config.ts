import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    port: parseInt(process.env.PANEL_FRONTEND_PORT || '5173', 10),
  },
  define: {
    'import.meta.env.VITE_ABLY_FRONTEND_ACCESS_API_KEY': JSON.stringify(
      process.env.ABLY_FRONTEND_ACCESS_API_KEY || process.env.VITE_ABLY_FRONTEND_ACCESS_API_KEY || ''
    ),
    'import.meta.env.VITE_API_BASE_URL': JSON.stringify(
      process.env.PANEL_BACKEND_URL || 'http://localhost:8080'
    ),
  },
})

