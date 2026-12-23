import { computed, readonly, ref, shallowRef, type App } from 'vue'

import type { MenuNode } from '@/types/baili-desk'
import {
  browserLanguageCandidates,
  dateLocaleFor,
  detectSystemLocale,
  formatMessage,
  normalizeLocaleMode,
  resolveLocale,
  type SupportedLocale,
} from '@/utils/locale'
import type { MessageDict, MessageParams } from './types'

const LOCALE_STORAGE_KEY = 'wb-locale'
const SYSTEM_LOCALE_CACHE_KEY = 'wb-locale-system'

function detectInitialLocale(): SupportedLocale {
  let savedMode = 'auto'
  let cachedSystem = ''
  try {
    savedMode = localStorage.getItem(LOCALE_STORAGE_KEY) ?? 'auto'
    cachedSystem = localStorage.getItem(SYSTEM_LOCALE_CACHE_KEY) ?? ''
  } catch {
    /* ignore */
  }
  const sys = detectSystemLocale(
    [cachedSystem, ...browserLanguageCandidates()],
    'en',
  )
  return resolveLocale(normalizeLocaleMode(savedMode), sys)
}

/** 当前生效语言的响应式真相源；由 useLocaleStore 驱动更新。 */
const activeLocaleRef = ref<SupportedLocale>(detectInitialLocale())

/** 仅保存当前已激活的单语词典，避免三语 9,600+ 条字符串同时常驻 V8 堆。 */
const activeDict = shallowRef<Record<string, string>>({})
/** 运行时动态注册的扩展词条（registerMessages）。 */
const extraDict = shallowRef<Record<string, string>>({})

let loadedLocale: SupportedLocale | null = null
let loadSeq = 0

async function importLocaleDict(loc: SupportedLocale): Promise<Record<string, string>> {
  switch (loc) {
    case 'zh-CN':
      return (await import('virtual:i18n/zh-CN')).default
    case 'en':
      return (await import('virtual:i18n/en')).default
    case 'ja':
      return (await import('virtual:i18n/ja')).default
  }
}

/**
 * 按需加载指定语言包并替换内存中的词典（同时只常驻 1 种语言）。
 */
export async function loadLocale(loc: SupportedLocale): Promise<void> {
  if (loadedLocale === loc && Object.keys(activeDict.value).length > 0) {
    activeLocaleRef.value = loc
    return
  }
  const seq = ++loadSeq
  const dict = await importLocaleDict(loc)
  if (seq !== loadSeq) return
  loadedLocale = loc
  activeDict.value = dict
  activeLocaleRef.value = loc
}

export function registerMessages(dict: MessageDict): void {
  const next: Record<string, string> = { ...extraDict.value }
  const loc = activeLocaleRef.value
  for (const [key, entry] of Object.entries(dict)) {
    next[key] = entry[loc] ?? entry['zh-CN'] ?? key
  }
  extraDict.value = next
}

export function getAllMessages(): Readonly<Record<string, string>> {
  return { ...activeDict.value, ...extraDict.value }
}

export function setActiveLocale(locale: SupportedLocale): void {
  activeLocaleRef.value = locale
}

export function getCurrentLocale(): SupportedLocale {
  return activeLocaleRef.value
}

export function getDateLocale(): string {
  return dateLocaleFor(activeLocaleRef.value)
}

export const activeLocale = readonly(activeLocaleRef)

function lookup(key: string): string | undefined {
  return extraDict.value[key] ?? activeDict.value[key]
}

/**
 * 响应式翻译函数：在模板与 computed 中调用时自动追踪语言切换。
 */
export function t(key: string, params?: MessageParams): string {
  void activeLocaleRef.value
  const raw = lookup(key)
  if (raw === undefined) return key
  return params ? formatMessage(raw, params) : raw
}

/**
 * 判断应用标题是否为默认标题（未由用户自定义）；默认标题随语言自动切换。
 */
export function localizedAppTitle(rawTitle?: string): string {
  const trimmed = (rawTitle ?? '').trim()
  if (
    trimmed === '我的工作台' ||
    trimmed === 'My Workbench' ||
    trimmed === 'マイワークベンチ'
  ) {
    return t('app.personalDefaultTitle')
  }
  if (
    !trimmed ||
    trimmed === '百里工作台' ||
    trimmed === '百里觅码工作台' ||
    trimmed === 'Baili Workbench' ||
    trimmed === '百里ワークベンチ'
  ) {
    return t('app.title')
  }
  return trimmed
}

/**
 * 按导航节点 viewKey / id 实时翻译导航标题，兼容任意自定义节点回退原 label。
 */
export function translateNavLabel(node: Pick<MenuNode, 'id' | 'viewKey' | 'label'>): string {
  void activeLocaleRef.value
  if (node.viewKey) {
    const viewKeyId = `nav.view.${node.viewKey}`
    if (lookup(viewKeyId) !== undefined) return t(viewKeyId)
  }
  const idKey = `nav.id.${node.id}`
  if (lookup(idKey) !== undefined) return t(idKey)
  return node.label
}

/**
 * 按导航节点 viewKey 实时翻译悬停描述，回退原 description。
 */
export function translateNavDescription(node: Pick<MenuNode, 'id' | 'viewKey' | 'description'>): string {
  void activeLocaleRef.value
  if (node.viewKey) {
    const descKey = `nav.desc.${node.viewKey}`
    if (lookup(descKey) !== undefined) return t(descKey)
  }
  return node.description ?? ''
}

export function translateViewTitle(viewKey: string, fallback = ''): string {
  void activeLocaleRef.value
  const key = `nav.view.${viewKey}`
  if (lookup(key) !== undefined) return t(key)
  return fallback
}

export function translateViewDescription(viewKey: string, fallback = ''): string {
  void activeLocaleRef.value
  const key = `nav.desc.${viewKey}`
  if (lookup(key) !== undefined) return t(key)
  return fallback
}

export function useI18n() {
  const dateLocale = computed(() => dateLocaleFor(activeLocaleRef.value))
  return {
    t,
    locale: activeLocale,
    dateLocale,
    translateNavLabel,
    translateNavDescription,
    translateViewTitle,
    translateViewDescription,
  }
}

export function installI18n(app: App): void {
  app.config.globalProperties.$t = t
}

declare module 'vue' {
  interface ComponentCustomProperties {
    $t: typeof t
  }
}
