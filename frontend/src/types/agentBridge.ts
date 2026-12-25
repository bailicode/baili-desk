/**
 * MCP / REST AI 接入桥接（AgentBridge）与 Skill 安装器数据类型。
 *
 * 与 Go 侧 internal/agentbridge 的导出结构体字段一一对应。
 */

export type AgentBridgeModuleKey = 'notes' | 'trendshift' | 'ainews' | 'todo' | 'invest'

export interface ExposeConfig {
  notes: boolean
  trendshift: boolean
  ainews: boolean
  todo: boolean
  invest: boolean
}

export interface AgentBridgeConfig {
  enabled: boolean
  port: number
  portPinned: boolean
  authEnabled: boolean
  readOnly: boolean
  expose: ExposeConfig
}

export interface PortConflict {
  port: number
  pid: number
  process: string
  path?: string
  message: string
}

export interface ToolSummary {
  name: string
  module: string
  description: string
  restPath: string
}

export interface AgentBridgeStatus {
  config: AgentBridgeConfig
  effectiveExpose: ExposeConfig
  appModules: ExposeConfig
  running: boolean
  boundPort: number
  baseUrl: string
  mcpUrl: string
  docsUrl: string
  openApiUrl: string
  hasToken: boolean
  tokenPreview: string
  autoAllocatedPort: boolean
  lastError: string
  conflict?: PortConflict
  tools: ToolSummary[]
}

export interface SkillInstallTarget {
  id: string
  label: string
  rootDir: string
  installDir: string
  rootExists: boolean
  installed: boolean
  installedVersion: string
  bundledVersion: string
  needsUpdate: boolean
}

export interface SkillInstallItemResult {
  targetDir: string
  installDir: string
  ok: boolean
  error?: string
  filesWritten?: string[]
}

export interface SkillInstallResult {
  results: SkillInstallItemResult[]
}
