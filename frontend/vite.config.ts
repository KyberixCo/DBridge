import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { fileURLToPath, URL } from 'node:url'

// A skin is chosen at build time with VITE_SKIN=<name>. Every skin directory
// under src/skins exports the same icon surface and may override design tokens.
const skin = process.env.VITE_SKIN || 'default'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      '@skin': fileURLToPath(new URL(`./src/skins/${skin}`, import.meta.url)),
    },
  },
})
