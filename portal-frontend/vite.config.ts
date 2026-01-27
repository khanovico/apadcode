/* eslint-env node */
import process from 'node:process'
import path from 'node:path'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src'),
      '@ui': path.resolve(__dirname, 'src/ui'),
      '@modules': path.resolve(__dirname, 'src/modules'),
      '@consts': path.resolve(__dirname, 'src/consts'),
      '@state': path.resolve(__dirname, 'src/state'),
      '@lib': path.resolve(__dirname, 'src/lib'),
    },
  },
  server: {
    port: parseInt(process.env.PORTAL_FRONTEND_PORT || '5173', 10),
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
