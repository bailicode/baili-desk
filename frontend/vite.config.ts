import { readdirSync, readFileSync } from 'node:fs'
import { stripTypeScriptTypes } from 'node:module'
import { fileURLToPath, URL } from 'node:url'
import { join } from 'node:path'

import vue from '@vitejs/plugin-vue'
import { defineConfig, type Plugin } from 'vite'

const I18N_VIRTUAL_PREFIX = 'virtual:i18n/'
const I18N_RESOLVED_PREFIX = '\0virtual:i18n/'
const LOCALES_DIR = fileURLToPath(new URL('./src/i18n/locales', import.meta.url))
const SUPPORTED_I18N_LOCALES = ['zh-CN', 'en', 'ja'] as const

/**
 * 将 src/i18n/locales/*.ts 按语言拆分为 3 个独立虚拟模块，
 * 运行时仅加载当前激活语言，避免 3,204 条三语全量词典常驻 V8 堆。
 * 原有 locales/*.ts 源码格式保持不变，不破坏单测校验。
 */
function splitI18nLocalesPlugin(): Plugin {
  const buildLocaleDict = async (locale: string): Promise<Record<string, string>> => {
    const out: Record<string, string> = {}
    const files = readdirSync(LOCALES_DIR)
      .filter((f) => f.endsWith('.ts'))
      .sort()
    for (const file of files) {
      const code = readFileSync(join(LOCALES_DIR, file), 'utf8')
      const stripped = stripTypeScriptTypes(code, { mode: 'strip' })
      const dataUrl = `data:text/javascript;base64,${Buffer.from(stripped, 'utf8').toString('base64')}`
      const mod = (await import(dataUrl)) as Record<string, unknown>
      for (const value of Object.values(mod)) {
        if (!value || typeof value !== 'object') continue
        for (const [key, entry] of Object.entries(value as Record<string, Record<string, string>>)) {
          if (!entry || typeof entry !== 'object') continue
          out[key] = entry[locale] ?? entry['zh-CN'] ?? key
        }
      }
    }
    return out
  }

  return {
    name: 'baili-split-i18n-locales',
    resolveId(id) {
      if (id.startsWith(I18N_VIRTUAL_PREFIX)) {
        const loc = id.slice(I18N_VIRTUAL_PREFIX.length)
        if ((SUPPORTED_I18N_LOCALES as readonly string[]).includes(loc)) {
          return `${I18N_RESOLVED_PREFIX}${loc}`
        }
      }
      return undefined
    },
    async load(id) {
      if (!id.startsWith(I18N_RESOLVED_PREFIX)) return undefined
      const loc = id.slice(I18N_RESOLVED_PREFIX.length)
      const dict = await buildLocaleDict(loc)
      return `export default ${JSON.stringify(dict)};`
    },
    handleHotUpdate(ctx) {
      const normalized = ctx.file.replace(/\\/g, '/')
      if (!normalized.includes('/src/i18n/locales/')) return undefined
      const modules = []
      for (const loc of SUPPORTED_I18N_LOCALES) {
        const mod = ctx.server.moduleGraph.getModuleById(`${I18N_RESOLVED_PREFIX}${loc}`)
        if (mod) {
          ctx.server.moduleGraph.invalidateModule(mod)
          modules.push(mod)
        }
      }
      return modules.length > 0 ? modules : undefined
    },
  }
}

// https://vitejs.dev/config/
export default defineConfig({
  base: './',
  plugins: [splitI18nLocalesPlugin(), vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  build: {
    target: 'esnext',
    outDir: '../internal/web/dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 900,
    rolldownOptions: {
      output: {
        comments: { legal: false },
        manualChunks(id) {
          const norm = id.replace(/\\/g, '/')
          if (norm.startsWith(I18N_RESOLVED_PREFIX)) {
            return `i18n-${norm.slice(I18N_RESOLVED_PREFIX.length)}`
          }
          if (norm.includes('node_modules/echarts') || norm.includes('node_modules/zrender')) {
            return 'echarts'
          }
          if (norm.includes('node_modules/lunar-javascript')) {
            return 'lunar'
          }
          if (norm.includes('node_modules/markdown-it')) {
            return 'markdown'
          }
          if (
            norm.includes('node_modules/vue') ||
            norm.includes('node_modules/pinia') ||
            norm.includes('commonjsHelpers')
          ) {
            return 'vue-vendor'
          }
          return undefined
        },
      },
    },
  },
  server: {
    port: 34115,
    strictPort: false,
  },
})
