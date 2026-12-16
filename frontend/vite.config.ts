import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { readFileSync } from 'node:fs'
import { fileURLToPath, URL } from 'node:url'

// A skin is chosen at build time with VITE_SKIN=<name>. Every skin directory
// under src/skins exports the same icon surface, may override design tokens,
// and declares its branding in skin.json.
const skin = process.env.VITE_SKIN || 'default'
const skinDir = fileURLToPath(new URL(`./src/skins/${skin}`, import.meta.url))
const skinConfig = JSON.parse(
  readFileSync(fileURLToPath(new URL(`./src/skins/${skin}/skin.json`, import.meta.url)), 'utf8'),
)

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    {
      name: 'skin-branding',
      transformIndexHtml(html) {
        return html.replace(
          /<title>.*?<\/title>/,
          `<title>${skinConfig.htmlTitle ?? skinConfig.appName}</title>`,
        )
      },
    },
  ],
  resolve: {
    alias: {
      '@skin': skinDir,
    },
  },
  define: {
    __APP_NAME__: JSON.stringify(skinConfig.appName),
    __APP_TAGLINE__: JSON.stringify(skinConfig.tagline ?? skinConfig.appName),
    __APP_LOGO_LETTER__: JSON.stringify(skinConfig.logoLetter ?? skinConfig.appName.slice(0, 1)),
    __APP_BRAND_UPPERCASE__: JSON.stringify(skinConfig.brandUppercase ?? true),
    __APP_BINARY__: JSON.stringify(skinConfig.binary ?? skinConfig.appName),
    __APP_MCP__: JSON.stringify(skinConfig.mcpServer ?? skinConfig.binary ?? skinConfig.appName),
  },
})
