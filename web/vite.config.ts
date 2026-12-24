import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import path from 'node:path'
import fs from 'node:fs'

// Serve ../data directly during `vite dev` AND copy ../data into dist/data on `vite build`
// so the built dist/ folder is 100% self-contained for GitHub Pages / Cloudflare Pages.
function syncDataPlugin() {
  const rootDataDir = path.resolve(__dirname, '../data')
  return {
    name: 'sync-data-dir',
    configureServer(server: any) {
      server.middlewares.use('/data', (req: any, res: any, next: any) => {
        const cleanPath = decodeURIComponent((req.url || '/').split('?')[0])
        const filePath = path.join(rootDataDir, cleanPath)
        if (fs.existsSync(filePath) && fs.statSync(filePath).isFile()) {
          res.setHeader('Content-Type', filePath.endsWith('.json') ? 'application/json; charset=utf-8' : 'text/plain; charset=utf-8')
          res.setHeader('Cache-Control', 'no-cache')
          fs.createReadStream(filePath).pipe(res)
          return
        }
        next()
      })
    },
    closeBundle() {
      const targetDir = path.resolve(__dirname, 'dist/data')
      if (fs.existsSync(rootDataDir)) {
        fs.cpSync(rootDataDir, targetDir, { recursive: true })
      }
    }
  }
}

export default defineConfig({
  base: './',
  plugins: [vue(), tailwindcss(), syncDataPlugin()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src')
    }
  },
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080'
    }
  }
})
