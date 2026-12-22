/**
 * 投资管理数据层：Wails 运行时走 Go 后端，浏览器预览按需动态加载 preview-investLedger。
 */
import {
  LedgerAddHolding,
  LedgerAddSnapshot,
  LedgerArchiveHolding,
  LedgerDeleteReport,
  LedgerGenerateReport,
  LedgerHistory,
  LedgerListReports,
  LedgerLookupAsset,
  LedgerOverview,
  LedgerRefreshDaily,
  LedgerUpdateHolding,
} from '../../wailsjs/go/app/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import type {
  AssetLookup,
  HistoryResult,
  HoldingInput,
  Overview,
  RefreshResult,
  Report,
  SnapshotInput,
} from '@/types/investLedger'

const LEDGER_EVENT = 'invest-ledger:updated'

async function loadPreview() {
  return (await import('@/api/preview-investLedger')).previewInvestLedgerService
}

export async function lookupAsset(code: string, assetType: string): Promise<AssetLookup> {
  if (isWailsRuntime()) return (await LedgerLookupAsset(code, assetType)) as unknown as AssetLookup
  return (await loadPreview()).lookupAsset(code, assetType)
}

export async function loadLedgerOverview(): Promise<Overview> {
  if (isWailsRuntime()) return (await LedgerOverview()) as unknown as Overview
  return (await loadPreview()).loadOverview()
}

export async function addHolding(input: HoldingInput): Promise<number> {
  if (isWailsRuntime()) return await LedgerAddHolding(input as never)
  return (await loadPreview()).addHolding(input)
}

export async function updateHolding(id: number, input: HoldingInput): Promise<void> {
  if (isWailsRuntime()) {
    await LedgerUpdateHolding(id, input as never)
    return
  }
  ;(await loadPreview()).updateHolding(id, input)
}

export async function archiveHolding(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await LedgerArchiveHolding(id)
    return
  }
  ;(await loadPreview()).archiveHolding(id)
}

export async function addSnapshot(id: number, input: SnapshotInput): Promise<void> {
  if (isWailsRuntime()) {
    await LedgerAddSnapshot(id, input as never)
    return
  }
  ;(await loadPreview()).addSnapshot(id, input)
}

export async function refreshDaily(): Promise<RefreshResult> {
  if (isWailsRuntime()) return (await LedgerRefreshDaily()) as unknown as RefreshResult
  return (await loadPreview()).refreshDaily()
}

export async function loadHistory(id: number, limit = 0): Promise<HistoryResult> {
  if (isWailsRuntime()) return (await LedgerHistory(id, limit)) as unknown as HistoryResult
  return (await loadPreview()).loadHistory(id)
}

export async function generateReport(id: number, withAI: boolean, focus: string): Promise<Report> {
  if (isWailsRuntime()) return (await LedgerGenerateReport(id, withAI, focus)) as unknown as Report
  return (await loadPreview()).generateReport(id, withAI, focus)
}

export async function listReports(id: number): Promise<Report[]> {
  if (isWailsRuntime()) return (await LedgerListReports(id)) as unknown as Report[]
  return (await loadPreview()).listReports(id)
}

export async function deleteReport(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await LedgerDeleteReport(id)
    return
  }
  ;(await loadPreview()).deleteReport(id)
}

/** 订阅投资管理变更事件；返回取消订阅函数。 */
export function subscribeLedgerEvents(handler: () => void): () => void {
  if (isWailsRuntime()) return EventsOn(LEDGER_EVENT, handler)
  window.addEventListener(LEDGER_EVENT, handler)
  return () => window.removeEventListener(LEDGER_EVENT, handler)
}
