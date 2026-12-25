import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig(({ mode }) => {
  const port = loadEnv(mode, './backend', 'API_PORT').API_PORT || '8080'
  if (!/^\d+$/.test(port) || Number(port) < 1 || Number(port) > 65535) {
    throw new Error('Проверь API_PORT в backend/.env (1–65535)')
  }

  return {
    plugins: [react()],
    server: {
      port: 5173,
      strictPort: true,
      proxy: {
        '^/api(?:/|\\?|$)': `http://127.0.0.1:${port}`,
      },
      fs: {
        deny: ['.env', '.env.*', '*.{crt,pem}', '**/.git/**', '**/backend/**'],
      },
      watch: { ignored: ['**/backend/**'] },
    },
  }
})
