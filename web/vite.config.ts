import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const { VITE_ADMIN_API_PROXY_TARGET: adminTarget } = loadEnv(mode, process.cwd())
  const rewrite = (path: string) => path.replace(/^\/api/, '')
  return {
    plugins: [vue()],
    server: {
      proxy: {
        ...(adminTarget
          ? { '^/api/admin(?:/|$)': { target: adminTarget, changeOrigin: true, rewrite } }
          : {}),
        '/api': {
          target: 'http://localhost:8080',
          changeOrigin: true,
          rewrite,
        },
      },
    },
  }
})
