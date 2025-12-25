import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    host: '0.0.0.0',
    port: 3000,
  },
  build: {
    // Wails expects the build output in dist by default, which is Vite's default too.
    emptyOutDir: true,
    outDir: 'dist',
    assetsDir: '', // Keep assets in root if possible or default 'assets'
    rollupOptions: {
      output: {
        entryFileNames: `assets/[name].js`,
        chunkFileNames: `assets/[name].js`,
        assetFileNames: `assets/[name].[ext]`
      }
    }
  }
})
