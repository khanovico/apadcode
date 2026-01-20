/* eslint-env node */
import process from 'node:process'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    port: parseInt(process.env.PANEL_FRONTEND_PORT || '5173', 10),
  },
  define: {
    'import.meta.env.VITE_API_BASE_URL': JSON.stringify(
      process.env.PANEL_BACKEND_URL ||
        process.env.VITE_API_BASE_URL ||
        process.env.VITE_PORTAL_BACKEND_URL ||
        process.env.VITE_PANEL_BACKEND_URL ||
        'http://localhost:8080'
    ),
  },
})
