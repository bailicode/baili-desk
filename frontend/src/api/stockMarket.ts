/**
 * 股票市场与投研工作台数据层：
 * - Wails 桌面运行时走 Go 后端绑定（wailsjs/go/app/App + EventsOn）；
 * - 浏览器预览模拟器已拆至 preview-stockMarket.ts 并按需动态加载，不进入桌面端启动包。
 */
import {
  LedgerOverview as GoLedgerOverview,
  StockMarketAnalyzeDailyPolicy as GoAnalyzeDailyPolicy,
  StockMarketAnalyzeNewsItem as GoAnalyzeNewsItem,
  StockMarketBarometer as GoBarometer,
  StockMarketDeepProfile as GoDeepProfile,
  StockMarketDeleteAIAnalysis as GoDeleteAIAnalysis,
  StockMarketDeletePolicyDigest as GoDeletePolicyDigest,
  StockMarketDetail as GoDetail,
  StockMarketFollowupAI as GoFollowupAI,
  StockMarketGetAIAnalysis as GoGetAIAnalysis,
  StockMarketHoldingPrefill as GoHoldingPrefill,
  StockMarketIndustries as GoIndustries,
  StockMarketIndustryStocks as GoIndustryStocks,
  StockMarketList as GoList,
  StockMarketListAIAnalyses as GoListAIAnalyses,
  StockMarketNews as GoNews,
  StockMarketOverview as GoOverview,
  StockMarketPolicyDigests as GoPolicyDigests,
  StockMarketRefresh as GoRefresh,
  StockMarketRunAIAnalysis as GoRunAIAnalysis,
  StockMarketSectorStocks as GoSectorStocks,
  StockMarketSectors as GoSectors,
  StockMarketWatchSet as GoWatchSet,
  StockMarketWatchlist as GoWatchlist,
} from '../../wailsjs/go/app/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import {
  extractPortfolioStockCodes,
  filterAndPaginateStocks,
  normalizeSentimentWeight,
  type StockMarketFilters,
} from '@/utils/stock-market'
import type {
  KLinePeriod,
  MarketBarometer,
  NewsCategory,
  NewsFeedResult,
  PolicyDigest,
  SectorOverview,
  SectorType,
  StockAIAnalysis,
  StockAIAnalysisDetail,
  StockAIFollowup,
  StockAIMode,
  StockAIProgressEvent,
  StockDeepProfile,
  StockHoldingPrefill,
  StockIndustryGroup,
  StockMarketListResult,
  StockMarketOverview,
  StockMarketRefreshResult,
  StockRow,
} from '@/types/stockMarket'

const AI_PROGRESS_EVENT = 'stock:ai-progress'

async function loadPreview() {
  return import('./preview-stockMarket')
}

// ---------------------------------------------------------------------------
// Go -> TS 轻量归一化（防 Go nil slice 序列化为 null，并统一情绪因子权重 0-100 口径）
// ---------------------------------------------------------------------------

function normalizeBarometer(raw: unknown): MarketBarometer {
  const b = raw as MarketBarometer
  return {
    ...b,
    indices: b.indices ?? [],
    globalIndices: b.globalIndices ?? [],
    breadth: {
      ...b.breadth,
      distribution: b.breadth?.distribution ?? [],
      marketFlows: b.breadth?.marketFlows ?? [],
    },
    sentiment: {
      ...b.sentiment,
      factors: (b.sentiment?.factors ?? []).map((f) => ({
        ...f,
        weight: normalizeSentimentWeight(f.weight),
      })),
    },
    limitUpLadder: b.limitUpLadder ?? [],
    leadIndustries: b.leadIndustries ?? [],
    lagIndustries: b.lagIndustries ?? [],
    leadConcepts: b.leadConcepts ?? [],
    topInflowSectors: b.topInflowSectors ?? [],
    history: (b.history ?? []).map((h) => ({ ...h, leadSectors: h.leadSectors ?? [] })),
    sources: b.sources ?? [],
    warnings: b.warnings ?? [],
  }
}

function normalizeSectors(raw: unknown): SectorOverview {
  const s = raw as SectorOverview
  return {
    ...s,
    industries: s.industries ?? [],
    concepts: s.concepts ?? [],
    sources: s.sources ?? [],
    warnings: s.warnings ?? [],
  }
}

function normalizeNewsFeed(raw: unknown): NewsFeedResult {
  const n = raw as NewsFeedResult
  return {
    ...n,
    items: (n.items ?? []).map((it) => ({
      ...it,
      relatedSectors: it.relatedSectors ?? [],
      relatedStocks: it.relatedStocks ?? [],
    })),
    sources: n.sources ?? [],
    warnings: n.warnings ?? [],
  }
}

function normalizePolicyDigest(raw: unknown): PolicyDigest {
  const d = raw as PolicyDigest
  return {
    ...d,
    impacts: (d.impacts ?? []).map((imp) => ({
      ...imp,
      stocks: imp.stocks ?? [],
    })),
  }
}

function normalizeDeepProfile(raw: unknown): StockDeepProfile {
  const p = raw as StockDeepProfile
  return {
    ...p,
    concepts: p.concepts ?? [],
    kline: p.kline ?? [],
    technical: {
      ...p.technical,
      signals: p.technical?.signals ?? [],
    },
    valuation: {
      ...p.valuation,
      history: p.valuation?.history ?? [],
    },
    financials: p.financials ?? [],
    capitalFlow: p.capitalFlow ?? [],
    notices: p.notices ?? [],
    news: p.news ?? [],
    warnings: p.warnings ?? [],
  }
}

function normalizeAIAnalysis(raw: unknown): StockAIAnalysis {
  const a = raw as StockAIAnalysis
  return {
    ...a,
    decision: {
      score: a.decision?.score ?? 0,
      rating: a.decision?.rating ?? '中性震荡',
      trend: a.decision?.trend ?? '',
      valuationLevel: a.decision?.valuationLevel ?? '',
      riskLevel: a.decision?.riskLevel ?? '中',
      supportLevels: a.decision?.supportLevels ?? [],
      resistanceLevels: a.decision?.resistanceLevels ?? [],
      oneLineThesis: a.decision?.oneLineThesis ?? '',
      catalysts: a.decision?.catalysts ?? [],
      risks: a.decision?.risks ?? [],
    },
  }
}

// ---------------------------------------------------------------------------
// 导出 API：全市场主表、关注与持仓预填
// ---------------------------------------------------------------------------

export async function loadStockMarketOverview(): Promise<StockMarketOverview> {
  if (isWailsRuntime()) return (await GoOverview()) as unknown as StockMarketOverview
  return (await loadPreview()).previewLoadStockMarketOverview()
}

export async function listStocks(
  exchange: string,
  board: string,
  industry: string,
  capTier: string,
  moveTier: string,
  keyword: string,
  sortBy: string,
  onlyWatched: boolean,
  page: number,
  pageSize: number,
  hideInactive = true,
  onlyPortfolio = false,
): Promise<StockMarketListResult> {
  if (isWailsRuntime()) {
    if (onlyPortfolio) {
      const overview = await GoLedgerOverview()
      const codes = extractPortfolioStockCodes(overview?.holdings)
      if (codes.length === 0) {
        return { rows: [], total: 0, page, pageSize, fetchedAt: 0 }
      }
      const settled = await Promise.allSettled(codes.map((code) => GoDetail(code)))
      const heldRows: StockRow[] = []
      let fetchedAt = 0
      for (const result of settled) {
        if (result.status !== 'fulfilled' || !result.value) continue
        const row = { ...(result.value as unknown as StockRow), inPortfolio: true }
        if (row.fetchedAt > fetchedAt) fetchedAt = row.fetchedAt
        heldRows.push(row)
      }
      const filters: StockMarketFilters = {
        exchange, board, industry, capTier, moveTier, keyword, onlyWatched, onlyPortfolio: true, hideInactive,
      }
      return {
        ...filterAndPaginateStocks(heldRows, filters, sortBy, page, pageSize),
        fetchedAt,
      }
    }
    const res = (await GoList(
      exchange, board, industry, capTier, moveTier, keyword, sortBy, onlyWatched, page, pageSize, hideInactive,
    )) as unknown as StockMarketListResult
    return { ...res, rows: res.rows ?? [] }
  }
  return (await loadPreview()).previewListStocks(
    exchange, board, industry, capTier, moveTier, keyword, sortBy, onlyWatched, page, pageSize, hideInactive, onlyPortfolio,
  )
}

export async function loadStockDetail(code: string): Promise<StockRow> {
  if (isWailsRuntime()) return (await GoDetail(code)) as unknown as StockRow
  return (await loadPreview()).previewLoadStockDetail(code)
}

export async function loadStockIndustries(exchange: string, board: string, onlyWatched: boolean): Promise<StockIndustryGroup[]> {
  if (isWailsRuntime()) {
    return ((await GoIndustries(exchange, board, onlyWatched)) ?? []) as unknown as StockIndustryGroup[]
  }
  return (await loadPreview()).previewLoadStockIndustries(exchange, board, onlyWatched)
}

export async function loadIndustryStocks(
  industry: string, exchange: string, board: string, onlyWatched: boolean, limit: number,
): Promise<StockRow[]> {
  if (isWailsRuntime()) {
    return ((await GoIndustryStocks(industry, exchange, board, onlyWatched, limit)) ?? []) as unknown as StockRow[]
  }
  return (await loadPreview()).previewLoadIndustryStocks(industry, exchange, board, onlyWatched, limit)
}

export async function loadWatchlist(): Promise<string[]> {
  if (isWailsRuntime()) return ((await GoWatchlist()) ?? []) as unknown as string[]
  return (await loadPreview()).previewLoadWatchlist()
}

export async function setWatch(code: string, watched: boolean): Promise<void> {
  if (isWailsRuntime()) {
    await GoWatchSet(code, watched)
    return
  }
  ;(await loadPreview()).previewSetWatch(code, watched)
}

export async function refreshStocks(): Promise<StockMarketRefreshResult> {
  if (isWailsRuntime()) return (await GoRefresh()) as unknown as StockMarketRefreshResult
  return (await loadPreview()).previewRefreshStocks()
}

export async function prefillForHolding(code: string): Promise<StockHoldingPrefill> {
  if (isWailsRuntime()) return (await GoHoldingPrefill(code)) as unknown as StockHoldingPrefill
  return (await loadPreview()).previewPrefillForHolding(code)
}

// ---------------------------------------------------------------------------
// 导出 API：股市晴雨表、板块轮动、7×24 快讯与政策解读
// ---------------------------------------------------------------------------

export async function loadMarketBarometer(force = false): Promise<MarketBarometer> {
  if (isWailsRuntime()) return normalizeBarometer(await GoBarometer(force))
  return (await loadPreview()).previewLoadMarketBarometer()
}

export async function loadMarketSectors(force = false): Promise<SectorOverview> {
  if (isWailsRuntime()) return normalizeSectors(await GoSectors(force))
  return (await loadPreview()).previewLoadMarketSectors()
}

export async function loadSectorStocks(
  sectorType: SectorType | string,
  key: string,
  name: string,
  limit = 50,
): Promise<StockRow[]> {
  if (isWailsRuntime()) {
    return ((await GoSectorStocks(sectorType, key, name, limit)) ?? []) as unknown as StockRow[]
  }
  return (await loadPreview()).previewLoadSectorStocks(sectorType, key, name, limit)
}

export async function loadMarketNews(
  category: NewsCategory | string = 'all',
  onlyHighlight = false,
  force = false,
): Promise<NewsFeedResult> {
  if (isWailsRuntime()) return normalizeNewsFeed(await GoNews(category, onlyHighlight, force))
  return (await loadPreview()).previewLoadMarketNews(category, onlyHighlight)
}

export async function analyzeDailyPolicy(): Promise<PolicyDigest> {
  if (isWailsRuntime()) return normalizePolicyDigest(await GoAnalyzeDailyPolicy())
  return (await loadPreview()).previewAnalyzeDailyPolicy()
}

export async function analyzeNewsItem(newsID: string): Promise<PolicyDigest> {
  if (isWailsRuntime()) return normalizePolicyDigest(await GoAnalyzeNewsItem(newsID))
  return (await loadPreview()).previewAnalyzeNewsItem(newsID)
}

export async function listPolicyDigests(limit = 20): Promise<PolicyDigest[]> {
  if (isWailsRuntime()) {
    const list = (await GoPolicyDigests(limit)) ?? []
    return list.map((d) => normalizePolicyDigest(d))
  }
  return (await loadPreview()).previewListPolicyDigests(limit)
}

export async function deletePolicyDigest(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoDeletePolicyDigest(id)
    return
  }
  ;(await loadPreview()).previewDeletePolicyDigest(id)
}

// ---------------------------------------------------------------------------
// 导出 API：个股深度研究台 + 双模式 AI 股票分析 + 多轮追问
// ---------------------------------------------------------------------------

export async function loadStockDeepProfile(
  code: string,
  period: KLinePeriod = 'day',
  force = false,
): Promise<StockDeepProfile> {
  if (isWailsRuntime()) return normalizeDeepProfile(await GoDeepProfile(code, period, force))
  return (await loadPreview()).previewLoadStockDeepProfile(code, period)
}

export async function runStockAIAnalysis(
  code: string,
  mode: StockAIMode = 'quick',
  focus = '',
): Promise<StockAIAnalysis> {
  if (isWailsRuntime()) return normalizeAIAnalysis(await GoRunAIAnalysis(code, mode, focus))
  return (await loadPreview()).previewRunStockAIAnalysis(code, mode, focus)
}

export async function listStockAIAnalyses(code = '', limit = 50): Promise<StockAIAnalysis[]> {
  if (isWailsRuntime()) {
    const list = (await GoListAIAnalyses(code, limit)) ?? []
    return list.map((a) => normalizeAIAnalysis(a))
  }
  return (await loadPreview()).previewListStockAIAnalyses(code, limit)
}

export async function getStockAIAnalysis(id: number): Promise<StockAIAnalysisDetail> {
  if (isWailsRuntime()) {
    const raw = (await GoGetAIAnalysis(id)) as unknown as StockAIAnalysisDetail
    return {
      analysis: normalizeAIAnalysis(raw.analysis),
      followups: raw.followups ?? [],
    }
  }
  return (await loadPreview()).previewGetStockAIAnalysis(id)
}

export async function followupStockAI(analysisId: number, question: string): Promise<StockAIFollowup> {
  if (isWailsRuntime()) return (await GoFollowupAI(analysisId, question)) as unknown as StockAIFollowup
  return (await loadPreview()).previewFollowupStockAI(analysisId, question)
}

export async function deleteStockAIAnalysis(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoDeleteAIAnalysis(id)
    return
  }
  ;(await loadPreview()).previewDeleteStockAIAnalysis(id)
}

/** 订阅 AI 股票分析实时进度事件（桌面端走 Wails EventsOn，浏览器预览走 CustomEvent）。 */
export function subscribeStockAIProgress(
  handler: (event: StockAIProgressEvent) => void,
): () => void {
  if (isWailsRuntime()) {
    return EventsOn(AI_PROGRESS_EVENT, (payload: unknown) => {
      if (payload && typeof payload === 'object') {
        handler(payload as StockAIProgressEvent)
      }
    })
  }
  if (typeof window === 'undefined') return () => {}
  const listener = (ev: Event): void => {
    const detail = (ev as CustomEvent<StockAIProgressEvent>).detail
    if (detail) handler(detail)
  }
  window.addEventListener(AI_PROGRESS_EVENT, listener)
  return () => window.removeEventListener(AI_PROGRESS_EVENT, listener)
}
