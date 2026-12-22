import { defineStore } from 'pinia'
import { computed, ref, shallowRef } from 'vue'
import type { Language } from 'element-plus/es/locale'

import { GetLocale, GetSystemLocale, SetLocale, isWailsRuntime } from '@/api/backend'
import { loadLocale, setActiveLocale, t } from '@/i18n'
import {
  LOCALE_MODES,
  browserLanguageCandidates,
  detectSystemLocale,
  matchSupportedLocale,
  normalizeLocaleMode,
  resolveLocale,
  type LocaleMode,
  type SupportedLocale,
} from '@/utils/locale'

const STORAGE_KEY = 'wb-locale'
const STORAGE_SYS_KEY = 'wb-locale-system'

async function importElLocale(loc: SupportedLocale): Promise<Language> {
  switch (loc) {
    case 'zh-CN':
      return (await import('element-plus/es/locale/lang/zh-cn')).default
    case 'en':
      return (await import('element-plus/es/locale/lang/en')).default
    case 'ja':
      return (await import('element-plus/es/locale/lang/ja')).default
  }
}

function readCachedMode(): LocaleMode | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? normalizeLocaleMode(raw) : null
  } catch {
    return null
  }
}

function readCachedSystemLocale(): SupportedLocale | null {
  try {
    return matchSupportedLocale(localStorage.getItem(STORAGE_SYS_KEY))
  } catch {
    return null
  }
}

function writeStorage(key: string, value: string): void {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* ignore */
  }
}

function applyDocumentLocale(loc: SupportedLocale): void {
  if (typeof document === 'undefined') return
  document.documentElement.lang = loc
  document.title = t('app.title')
}

/**
 * 界面语言 store：四态（auto 跟随系统 / zh-CN / en / ja）的单一真相源。
 * 按需加载当前生效的词典与 Element Plus 语言包，内存中始终只常驻 1 种语言。
 */
export const useLocaleStore = defineStore('locale', () => {
  const browserFallback = detectSystemLocale(browserLanguageCandidates(), 'en')
  const mode = ref<LocaleMode>(readCachedMode() ?? 'auto')
  const systemLocale = ref<SupportedLocale>(readCachedSystemLocale() ?? browserFallback)
  const elLocale = shallowRef<Language | undefined>(undefined)

  const locale = computed<SupportedLocale>(() => resolveLocale(mode.value, systemLocale.value))

  let langListenerBound = false
  let commitSeq = 0

  async function loadAndCommit(): Promise<void> {
    const seq = ++commitSeq
    const resolved = locale.value
    const [, elPkg] = await Promise.all([loadLocale(resolved), importElLocale(resolved)])
    if (seq !== commitSeq) return
    elLocale.value = elPkg
    setActiveLocale(resolved)
    applyDocumentLocale(resolved)
  }

  async function syncBackend(nextMode: LocaleMode): Promise<void> {
    if (!isWailsRuntime()) return
    try {
      await SetLocale(nextMode)
    } catch {
      /* 预览或旧版运行时静默忽略 */
    }
  }

  function setMode(next: LocaleMode): void {
    if (!LOCALE_MODES.includes(next)) return
    const changed = mode.value !== next
    mode.value = next
    writeStorage(STORAGE_KEY, next)
    void loadAndCommit()
    if (changed || isWailsRuntime()) {
      void syncBackend(next)
    }
  }

  function onBrowserLanguageChange(): void {
    if (isWailsRuntime()) return
    const nextSys = detectSystemLocale(browserLanguageCandidates(), 'en')
    systemLocale.value = nextSys
    writeStorage(STORAGE_SYS_KEY, nextSys)
    void loadAndCommit()
  }

  async function init(): Promise<void> {
    // 1) 本地缓存 + 浏览器语言立刻确定并等待单语包就绪，确保首屏挂载零闪烁
    const cachedMode = readCachedMode()
    mode.value = cachedMode ?? 'auto'
    const browserSys = detectSystemLocale(browserLanguageCandidates(), 'en')
    systemLocale.value = isWailsRuntime() ? (readCachedSystemLocale() ?? browserSys) : browserSys
    await loadAndCommit()

    // 2) 桌面端向 Go 侧读取权威系统显示语言与持久化语言模式
    if (isWailsRuntime()) {
      try {
        const [osLoc, storedMode] = await Promise.all([
          GetSystemLocale().catch(() => ''),
          GetLocale().catch(() => ''),
        ])
        const resolvedSys = matchSupportedLocale(osLoc) ?? browserSys
        const prevLoc = locale.value
        systemLocale.value = resolvedSys
        writeStorage(STORAGE_SYS_KEY, resolvedSys)

        if (storedMode && cachedMode === null) {
          const normalized = normalizeLocaleMode(storedMode)
          mode.value = normalized
          writeStorage(STORAGE_KEY, normalized)
        }
        if (locale.value !== prevLoc) {
          await loadAndCommit()
        }
        void syncBackend(mode.value)
      } catch {
        /* 保持当前判定 */
      }
    }

    if (!langListenerBound && typeof window !== 'undefined') {
      langListenerBound = true
      window.addEventListener('languagechange', onBrowserLanguageChange)
    }
  }

  function dispose(): void {
    if (langListenerBound && typeof window !== 'undefined') {
      window.removeEventListener('languagechange', onBrowserLanguageChange)
      langListenerBound = false
    }
  }

  return {
    mode,
    systemLocale,
    locale,
    elLocale,
    init,
    setMode,
    dispose,
  }
})
