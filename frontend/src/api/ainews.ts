/**
 * AI 新闻数据访问层：Wails 运行时全部经由自动生成的 Go 绑定调用 internal/ainews，
 * 禁止前端直接 fetch 外部或本地服务；浏览器预览数据按需动态加载。
 */
import {
  AINewsGetDaily,
  AINewsGetPeriod,
  AINewsGetResets,
  AINewsGetStory,
  AINewsHotTopics,
  AINewsListDailies,
  AINewsListItems,
  AINewsListPeriods,
} from '../../wailsjs/go/app/App'
import type { ainews as GoAINewsModels } from '../../wailsjs/go/models'
import { copyText, isWailsRuntime, openExternal } from '@/api/backend'
import type {
  AINewsDailiesResult,
  AINewsDailyResult,
  AINewsHotTopicsResult,
  AINewsItemsResult,
  AINewsLang,
  AINewsListItemsOptions,
  AINewsPeriodListResult,
  AINewsPeriodReportResult,
  AINewsResetProvider,
  AINewsResetsResult,
  AINewsStoryResult,
} from '@/types/ainews'
import { safeNewsUrl } from '@/utils/ainews'

async function loadPreview() {
  return import('@/api/preview-ainews')
}

export async function listAINewsItems(opts: AINewsListItemsOptions = {}): Promise<AINewsItemsResult> {
  if (!isWailsRuntime()) {
    return (await loadPreview()).previewAINewsItems(opts)
  }
  const payload = {
    mode: opts.mode ?? 'selected',
    category: opts.category ?? '',
    window: opts.window ?? '7d',
    by: opts.by ?? 'timeline',
    query: opts.query ?? '',
    limit: opts.limit ?? 30,
    cursor: opts.cursor ?? '',
    lang: opts.lang ?? 'zh',
    forceRefresh: opts.forceRefresh ?? false,
  } as unknown as GoAINewsModels.ListItemsOptions
  const raw = await AINewsListItems(payload)
  return raw as unknown as AINewsItemsResult
}

export async function fetchAINewsHotTopics(
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsHotTopicsResult> {
  if (!isWailsRuntime()) {
    return (await loadPreview()).previewAINewsHotTopics()
  }
  const raw = await AINewsHotTopics(lang, forceRefresh)
  return raw as unknown as AINewsHotTopicsResult
}

export async function fetchAINewsStory(
  publicId: string,
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsStoryResult> {
  if (!isWailsRuntime()) {
    return (await loadPreview()).previewAINewsStory(publicId)
  }
  const raw = await AINewsGetStory(publicId, lang, forceRefresh)
  return raw as unknown as AINewsStoryResult
}

export async function listAINewsDailies(
  limit = 30,
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsDailiesResult> {
  if (!isWailsRuntime()) {
    return (await loadPreview()).previewAINewsDailies()
  }
  const raw = await AINewsListDailies(limit, lang, forceRefresh)
  return raw as unknown as AINewsDailiesResult
}

export async function fetchAINewsDaily(
  date = '',
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsDailyResult> {
  if (!isWailsRuntime()) {
    return (await loadPreview()).previewAINewsDaily(date)
  }
  const raw = await AINewsGetDaily(date, lang, forceRefresh)
  return raw as unknown as AINewsDailyResult
}

export async function listAINewsPeriods(
  kind: 'weekly' | 'monthly',
  limit = 12,
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsPeriodListResult> {
  if (!isWailsRuntime()) {
    return (await loadPreview()).previewAINewsPeriods(kind)
  }
  const raw = await AINewsListPeriods(kind, limit, lang, forceRefresh)
  return raw as unknown as AINewsPeriodListResult
}

export async function fetchAINewsPeriod(
  kind: 'weekly' | 'monthly',
  id = '',
  lang: AINewsLang = 'zh',
  forceRefresh = false,
): Promise<AINewsPeriodReportResult> {
  if (!isWailsRuntime()) {
    return (await loadPreview()).previewAINewsPeriod(kind, id)
  }
  const raw = await AINewsGetPeriod(kind, id, lang, forceRefresh)
  return raw as unknown as AINewsPeriodReportResult
}

export async function fetchAINewsResets(
  provider: AINewsResetProvider,
  recentOnly = true,
  forceRefresh = false,
): Promise<AINewsResetsResult> {
  if (!isWailsRuntime()) {
    return (await loadPreview()).previewAINewsResets(provider, recentOnly)
  }
  const raw = await AINewsGetResets(provider, recentOnly, forceRefresh)
  return raw as unknown as AINewsResetsResult
}

/** 安全打开外部资讯链接（仅放行 http/https）。 */
export async function openNewsLink(rawUrl: string | null | undefined): Promise<boolean> {
  const safe = safeNewsUrl(rawUrl)
  if (!safe) return false
  if (isWailsRuntime()) {
    await openExternal(safe)
  } else {
    window.open(safe, '_blank', 'noopener,noreferrer')
  }
  return true
}

/** 复制安全链接到剪贴板。 */
export async function copyNewsLink(rawUrl: string | null | undefined): Promise<boolean> {
  const safe = safeNewsUrl(rawUrl)
  if (!safe) return false
  await copyText(safe)
  return true
}
