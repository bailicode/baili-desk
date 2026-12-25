/**
 * MCP / REST AI 接入桥接（AgentBridge）与 Skill 安装器 API 封装。
 *
 * 桌面端通过 Wails 运行时调用 Go 侧 app.App 绑定方法；
 * 浏览器预览模式（无 Wails 运行时）下返回结构一致的本地演示状态，
 * 且绝不静态导入 @/api/preview*（遵循 check-conventions Rule 13）。
 */
import {
  AllocateAgentBridgePort,
  GetAgentBridgeStatus,
  GetAgentBridgeToken,
  InspectSkillInstallDirs,
  InstallBundledSkill,
  ListSkillInstallTargets,
  OpenAgentBridgeDocs,
  PickSkillInstallDir,
  RetryAgentBridgeBind,
  RotateAgentBridgeToken,
  SaveAgentBridgeConfig,
} from '../../wailsjs/go/app/App'
import { isWailsRuntime } from '@/api/backend'
import type {
  AgentBridgeConfig,
  AgentBridgeStatus,
  ExposeConfig,
  SkillInstallResult,
  SkillInstallTarget,
  ToolSummary,
} from '@/types/agentBridge'

function defaultExpose(): ExposeConfig {
  return {
    notes: true,
    trendshift: true,
    ainews: true,
    todo: true,
    invest: false,
  }
}

const PREVIEW_TOOLS: ToolSummary[] = [
  { name: 'bailidesk_overview', module: 'core', description: 'Overview of enabled modules & stats', restPath: '/api/v1/overview' },
  { name: 'bailidesk_search', module: 'core', description: 'Cross-module keyword search', restPath: '/api/v1/search' },
  { name: 'bailidesk_notes_list', module: 'notes', description: 'List recent notes', restPath: '/api/v1/notes' },
  { name: 'bailidesk_note_get', module: 'notes', description: 'Read note body and assets', restPath: '/api/v1/notes/{id}' },
  { name: 'bailidesk_notes_tags', module: 'notes', description: 'List note tags', restPath: '/api/v1/notes/tags' },
  { name: 'bailidesk_trends_boards', module: 'trendshift', description: 'List GitHub trend boards', restPath: '/api/v1/trends/boards' },
  { name: 'bailidesk_trends_list', module: 'trendshift', description: 'List trend repositories', restPath: '/api/v1/trends/items' },
  { name: 'bailidesk_trends_repo', module: 'trendshift', description: 'Inspect single repository detail', restPath: '/api/v1/trends/repo' },
  { name: 'bailidesk_favorites_list', module: 'trendshift', description: 'List saved trend favorites', restPath: '/api/v1/favorites' },
  { name: 'bailidesk_ainews_items', module: 'ainews', description: 'Query AI news feed items', restPath: '/api/v1/ainews/items' },
  { name: 'bailidesk_ainews_daily', module: 'ainews', description: 'Read AI daily brief', restPath: '/api/v1/ainews/daily' },
  { name: 'bailidesk_ainews_hot', module: 'ainews', description: 'Read hot AI stories', restPath: '/api/v1/ainews/hot' },
  { name: 'bailidesk_ainews_resets', module: 'ainews', description: 'Read AI quota reset events', restPath: '/api/v1/ainews/resets' },
  { name: 'bailidesk_todos_list', module: 'todo', description: 'List tasks and stats', restPath: '/api/v1/todos' },
  { name: 'bailidesk_checkins_list', module: 'todo', description: 'List check-in goals and records', restPath: '/api/v1/checkins' },
  { name: 'bailidesk_countdowns_list', module: 'todo', description: 'List countdown reminders', restPath: '/api/v1/countdowns' },
  { name: 'bailidesk_invest_overview', module: 'invest', description: 'Read holdings & report summaries', restPath: '/api/v1/invest/overview' },
  { name: 'bailidesk_stock_research', module: 'invest', description: 'Read stock AI research & watchlist', restPath: '/api/v1/invest/stock-research' },
]

function buildPreviewStatus(cfg?: AgentBridgeConfig): AgentBridgeStatus {
  const config: AgentBridgeConfig = cfg
    ? { ...cfg, expose: { ...cfg.expose } }
    : {
        enabled: true,
        port: 23618,
        portPinned: true,
        authEnabled: false,
        readOnly: true,
        expose: defaultExpose(),
      }
  const appModules: ExposeConfig = {
    notes: true,
    trendshift: true,
    ainews: true,
    todo: true,
    invest: true,
  }
  const effectiveExpose: ExposeConfig = {
    notes: config.expose.notes && appModules.notes,
    trendshift: config.expose.trendshift && appModules.trendshift,
    ainews: config.expose.ainews && appModules.ainews,
    todo: config.expose.todo && appModules.todo,
    invest: config.expose.invest && appModules.invest,
  }
  const baseUrl = `http://127.0.0.1:${config.port}`
  const tools = PREVIEW_TOOLS.filter((tool) => {
    if (tool.module === 'core') return true
    return effectiveExpose[tool.module as keyof ExposeConfig]
  })
  return {
    config,
    effectiveExpose,
    appModules,
    running: config.enabled,
    boundPort: config.enabled ? config.port : 0,
    baseUrl,
    mcpUrl: `${baseUrl}/mcp`,
    docsUrl: `${baseUrl}/docs`,
    openApiUrl: `${baseUrl}/openapi.json`,
    hasToken: true,
    tokenPreview: 'bd_preview••••••••9a1f',
    autoAllocatedPort: false,
    lastError: '',
    tools,
  }
}

let previewToken = 'bd_preview_token_only_for_browser_demo_9a1f'
let previewConfig: AgentBridgeConfig | undefined
const previewInstalledCustomDirs = new Set<string>()

function normalizePreviewDir(dir: string): string {
  const clean = dir.trim().replace(/[\\/]+$/, '')
  return clean.replace(/[\\/]+bailidesk$/i, '').replace(/\\/g, '/').toLowerCase()
}

export async function getAgentBridgeStatus(): Promise<AgentBridgeStatus> {
  if (!isWailsRuntime()) return buildPreviewStatus(previewConfig)
  const raw = await GetAgentBridgeStatus()
  return raw as unknown as AgentBridgeStatus
}

export async function saveAgentBridgeConfig(cfg: AgentBridgeConfig): Promise<AgentBridgeStatus> {
  if (!isWailsRuntime()) {
    previewConfig = { ...cfg, expose: { ...cfg.expose } }
    return buildPreviewStatus(previewConfig)
  }
  const raw = await SaveAgentBridgeConfig(cfg as never)
  return raw as unknown as AgentBridgeStatus
}

export async function retryAgentBridgeBind(): Promise<AgentBridgeStatus> {
  if (!isWailsRuntime()) return buildPreviewStatus(previewConfig)
  const raw = await RetryAgentBridgeBind()
  return raw as unknown as AgentBridgeStatus
}

export async function allocateAgentBridgePort(): Promise<AgentBridgeStatus> {
  if (!isWailsRuntime()) {
    const base = buildPreviewStatus(previewConfig)
    const nextPort = base.config.port + 1
    previewConfig = { ...base.config, port: nextPort, portPinned: true }
    const next = buildPreviewStatus(previewConfig)
    return { ...next, autoAllocatedPort: true }
  }
  const raw = await AllocateAgentBridgePort()
  return raw as unknown as AgentBridgeStatus
}

export async function getAgentBridgeToken(): Promise<string> {
  if (!isWailsRuntime()) return previewToken
  return await GetAgentBridgeToken()
}

export async function rotateAgentBridgeToken(): Promise<string> {
  if (!isWailsRuntime()) {
    previewToken = `bd_preview_${Math.random().toString(16).slice(2, 10)}_rotated`
    return previewToken
  }
  return await RotateAgentBridgeToken()
}

export async function listSkillInstallTargets(): Promise<SkillInstallTarget[]> {
  if (!isWailsRuntime()) {
    return [
      {
        id: 'agents',
        label: 'Universal Agents',
        rootDir: '~/.agents/skills',
        installDir: '~/.agents/skills/bailidesk',
        rootExists: true,
        installed: false,
        installedVersion: '',
        bundledVersion: '1.0.0',
        needsUpdate: false,
      },
      {
        id: 'claude',
        label: 'Claude Code',
        rootDir: '~/.claude/skills',
        installDir: '~/.claude/skills/bailidesk',
        rootExists: true,
        installed: true,
        installedVersion: '0.9.0',
        bundledVersion: '1.0.0',
        needsUpdate: true,
      },
      {
        id: 'codex',
        label: 'Codex',
        rootDir: '~/.codex/skills',
        installDir: '~/.codex/skills/bailidesk',
        rootExists: false,
        installed: false,
        installedVersion: '',
        bundledVersion: '1.0.0',
        needsUpdate: false,
      },
      {
        id: 'cursor',
        label: 'Cursor',
        rootDir: '~/.cursor/skills',
        installDir: '~/.cursor/skills/bailidesk',
        rootExists: true,
        installed: true,
        installedVersion: '1.0.0',
        bundledVersion: '1.0.0',
        needsUpdate: false,
      },
      {
        id: 'windsurf',
        label: 'Windsurf',
        rootDir: '~/.windsurf/skills',
        installDir: '~/.windsurf/skills/bailidesk',
        rootExists: false,
        installed: false,
        installedVersion: '',
        bundledVersion: '1.0.0',
        needsUpdate: false,
      },
      {
        id: 'workbuddy',
        label: 'WorkBuddy (~/.workbuddy/skills)',
        rootDir: '~/.workbuddy/skills',
        installDir: '~/.workbuddy/skills/bailidesk',
        rootExists: false,
        installed: false,
        installedVersion: '',
        bundledVersion: '1.0.0',
        needsUpdate: false,
      },
      {
        id: 'workbuddy-ai',
        label: 'WorkBuddy AI (~/.workbuddy-ai/skills)',
        rootDir: '~/.workbuddy-ai/skills',
        installDir: '~/.workbuddy-ai/skills/bailidesk',
        rootExists: false,
        installed: false,
        installedVersion: '',
        bundledVersion: '1.0.0',
        needsUpdate: false,
      },
    ]
  }
  const raw = await ListSkillInstallTargets()
  return Array.isArray(raw) ? (raw as unknown as SkillInstallTarget[]) : []
}

export async function inspectSkillInstallDirs(dirs: string[]): Promise<SkillInstallTarget[]> {
  if (!isWailsRuntime()) {
    const seen = new Set<string>()
    const out: SkillInstallTarget[] = []
    for (const rawDir of dirs) {
      const clean = rawDir.trim().replace(/[\\/]+$/, '')
      if (!clean) continue
      const rootDir = clean.replace(/[\\/]+bailidesk$/i, '')
      const key = normalizePreviewDir(rootDir)
      if (seen.has(key)) continue
      seen.add(key)
      const installed = previewInstalledCustomDirs.has(key)
      out.push({
        id: `custom-${out.length + 1}`,
        label: '',
        rootDir,
        installDir: `${rootDir}/bailidesk`,
        rootExists: true,
        installed,
        installedVersion: installed ? '1.0.0' : '',
        bundledVersion: '1.0.0',
        needsUpdate: false,
      })
    }
    return out
  }
  const raw = await InspectSkillInstallDirs(dirs)
  return Array.isArray(raw) ? (raw as unknown as SkillInstallTarget[]) : []
}

export async function pickSkillInstallDir(): Promise<string> {
  if (!isWailsRuntime()) return ''
  return await PickSkillInstallDir()
}

export async function installBundledSkill(dirs: string[]): Promise<SkillInstallResult> {
  if (!isWailsRuntime()) {
    for (const d of dirs) {
      previewInstalledCustomDirs.add(normalizePreviewDir(d))
    }
    return {
      results: dirs.map((dir) => ({
        targetDir: dir,
        installDir: `${dir.replace(/[\\/]+$/, '')}/bailidesk`,
        ok: true,
        filesWritten: ['SKILL.md', 'scripts/bailidesk_query.py'],
      })),
    }
  }
  const raw = await InstallBundledSkill(dirs)
  return raw as unknown as SkillInstallResult
}

export async function openAgentBridgeDocs(): Promise<void> {
  if (!isWailsRuntime()) {
    window.open(buildPreviewStatus(previewConfig).docsUrl, '_blank', 'noopener,noreferrer')
    return
  }
  await OpenAgentBridgeDocs()
}
