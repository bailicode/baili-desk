<script setup lang="ts">
/**
 * MCP / AI 接入（AgentBridge）与 bailidesk Skill 一键安装面板。
 *
 * 4 个卡片分区（Voicebox 风格）：
 *   1. 本地服务状态与鉴权（启停、固定端口、冲突诊断、Bearer 令牌、只读安全边界）
 *   2. 模块暴露权限（5 模块勾选，受父级 appModules ADR-0009 联动约束）
 *   3. 接入你的 AI Agent（MCP JSON、Claude CLI、Stdio 回退、工具列表与 /docs）
 *   4. 一键安装 bailidesk Skill（探测主流 Agent 目录 + 自定义目录 + 逐项结果回显）
 */
import { computed, onMounted, reactive, ref } from 'vue'
import { ElInputNumber, ElMessage, ElMessageBox } from 'element-plus'
import 'element-plus/es/components/input-number/style/css'
import {
  ArrowDown,
  CircleCheckFilled,
  CopyDocument,
  Download,
  FolderAdd,
  Hide,
  Link,
  Lock,
  Refresh,
  View,
  WarningFilled,
} from '@element-plus/icons-vue'

import { copyText } from '@/api/backend'
import {
  allocateAgentBridgePort,
  getAgentBridgeStatus,
  getAgentBridgeToken,
  inspectSkillInstallDirs,
  installBundledSkill,
  listSkillInstallTargets,
  openAgentBridgeDocs,
  pickSkillInstallDir,
  retryAgentBridgeBind,
  rotateAgentBridgeToken,
  saveAgentBridgeConfig,
} from '@/api/agentBridge'
import { useI18n } from '@/i18n'
import type {
  AgentBridgeConfig,
  AgentBridgeModuleKey,
  AgentBridgeStatus,
  ExposeConfig,
  SkillInstallItemResult,
  SkillInstallTarget,
} from '@/types/agentBridge'

const props = defineProps<{
  /** 来自 SettingsView 当前表单的模块开关（ADR-0009 实时联动禁用提示） */
  appModules?: Partial<ExposeConfig>
}>()

const { t } = useI18n()

const MODULE_ORDER: AgentBridgeModuleKey[] = [
  'notes',
  'trendshift',
  'ainews',
  'todo',
  'invest',
]

const loading = ref(false)
const saving = ref(false)
const resolvingConflict = ref(false)
const tokenVisible = ref(false)
const tokenLoading = ref(false)
const tokenRotating = ref(false)
const revealedToken = ref('')
const stdioExpanded = ref(false)
const toolFilter = ref('')

const status = ref<AgentBridgeStatus | null>(null)
const draft = reactive<AgentBridgeConfig>({
  enabled: true,
  port: 23618,
  portPinned: false,
  authEnabled: false,
  readOnly: true,
  expose: {
    notes: true,
    trendshift: true,
    ainews: true,
    todo: true,
    invest: false,
  },
})

const CUSTOM_SKILL_DIRS_KEY = 'wb-agent-custom-skill-dirs'

function normalizeDirKey(dir: string): string {
  return dir.trim().replace(/[\\/]+$/, '').replace(/\\/g, '/').toLowerCase()
}

function readStoredCustomSkillDirs(): string[] {
  try {
    const raw = localStorage.getItem(CUSTOM_SKILL_DIRS_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed.filter((x): x is string => typeof x === 'string' && x.trim().length > 0) : []
  } catch {
    return []
  }
}

function writeStoredCustomSkillDirs(dirs: string[]): void {
  try {
    const seen = new Set<string>()
    const clean: string[] = []
    for (const d of dirs) {
      const trimmed = d.trim()
      if (!trimmed) continue
      const key = normalizeDirKey(trimmed)
      if (seen.has(key)) continue
      seen.add(key)
      clean.push(trimmed)
    }
    localStorage.setItem(CUSTOM_SKILL_DIRS_KEY, JSON.stringify(clean))
  } catch {
    /* ignore storage failures */
  }
}

function formatCustomTargets(items: SkillInstallTarget[]): SkillInstallTarget[] {
  return items.map((item) => ({
    ...item,
    label: item.label || t('settings.agent.skill.customBadge'),
  }))
}

const skillTargets = ref<SkillInstallTarget[]>([])
const customTargets = ref<SkillInstallTarget[]>([])
const selectedDirs = ref<string[]>([])
const loadingSkills = ref(false)
const installingSkills = ref(false)
const lastInstallResults = ref<SkillInstallItemResult[]>([])

function errText(err: unknown): string {
  return err instanceof Error ? err.message : String(err)
}

function syncDraftFromStatus(s: AgentBridgeStatus): void {
  status.value = s
  draft.enabled = s.config.enabled
  draft.port = s.config.port || 23618
  draft.portPinned = s.config.portPinned
  draft.authEnabled = s.config.authEnabled
  draft.readOnly = s.config.readOnly
  draft.expose = { ...s.config.expose }
}

const serviceBadge = computed<'running' | 'conflict' | 'error' | 'stopped'>(() => {
  const s = status.value
  if (!s) return 'stopped'
  if (s.running) return 'running'
  if (s.conflict) return 'conflict'
  if (s.lastError) return 'error'
  return 'stopped'
})

const serviceBadgeLabel = computed(() => {
  if (serviceBadge.value === 'running') return t('settings.agent.status.running')
  if (serviceBadge.value === 'conflict') return t('settings.agent.status.conflict')
  if (serviceBadge.value === 'error') return t('settings.agent.status.error')
  return t('settings.agent.status.stopped')
})

const activePort = computed(() => {
  if (status.value?.running && status.value.boundPort > 0) return status.value.boundPort
  return draft.port || status.value?.config.port || 23618
})

const effectiveBaseUrl = computed(() => status.value?.baseUrl || `http://127.0.0.1:${activePort.value}`)
const effectiveMcpUrl = computed(() => status.value?.mcpUrl || `${effectiveBaseUrl.value}/mcp`)
const effectiveDocsUrl = computed(() => status.value?.docsUrl || `${effectiveBaseUrl.value}/docs`)
const effectiveOpenApiUrl = computed(() => status.value?.openApiUrl || `${effectiveBaseUrl.value}/openapi.json`)

function isParentModuleEnabled(key: AgentBridgeModuleKey): boolean {
  if (props.appModules && typeof props.appModules[key] === 'boolean') {
    return Boolean(props.appModules[key])
  }
  if (status.value?.appModules && typeof status.value.appModules[key] === 'boolean') {
    return Boolean(status.value.appModules[key])
  }
  return true
}

const effectiveExposeCount = computed(() =>
  MODULE_ORDER.filter((k) => isParentModuleEnabled(k) && draft.expose[k]).length,
)

const snippetTokenValue = computed(() => revealedToken.value || '<YOUR_TOKEN>')
const usingTokenPlaceholder = computed(() => draft.authEnabled && !revealedToken.value)

const mcpJsonSnippet = computed(() => {
  const serverCfg: Record<string, unknown> = {
    type: 'http',
    url: effectiveMcpUrl.value,
  }
  if (draft.authEnabled) {
    serverCfg.headers = {
      Authorization: `Bearer ${snippetTokenValue.value}`,
    }
  }
  return JSON.stringify(
    {
      mcpServers: {
        bailidesk: serverCfg,
      },
    },
    null,
    2,
  )
})

const claudeCliSnippet = computed(() => {
  const base = `claude mcp add --transport http bailidesk ${effectiveMcpUrl.value}`
  if (draft.authEnabled) {
    return `${base} --header "Authorization: Bearer ${snippetTokenValue.value}"`
  }
  return base
})

const stdioSnippet = computed(() => {
  const args = ['-y', 'mcp-remote', effectiveMcpUrl.value]
  if (draft.authEnabled) {
    args.push('--header', `Authorization:Bearer ${snippetTokenValue.value}`)
  }
  return JSON.stringify(
    {
      mcpServers: {
        bailidesk: {
          command: 'npx',
          args,
        },
      },
    },
    null,
    2,
  )
})

const aiPromptSnippet = computed(() => {
  const authNote = draft.authEnabled
    ? t('settings.agent.install.aiPromptAuthBearer', { token: snippetTokenValue.value })
    : t('settings.agent.install.aiPromptAuthNone')
  const stdioCmd = draft.authEnabled
    ? `npx -y mcp-remote ${effectiveMcpUrl.value} --header "Authorization:Bearer ${snippetTokenValue.value}"`
    : `npx -y mcp-remote ${effectiveMcpUrl.value}`
  return t('settings.agent.install.aiPromptTemplate', {
    mcpUrl: effectiveMcpUrl.value,
    baseUrl: effectiveBaseUrl.value,
    docsUrl: effectiveDocsUrl.value,
    authNote,
    mcpJson: mcpJsonSnippet.value,
    stdioCmd,
  })
})

const filteredTools = computed(() => {
  const list = status.value?.tools ?? []
  const q = toolFilter.value.trim().toLowerCase()
  if (!q) return list
  return list.filter(
    (item) =>
      item.name.toLowerCase().includes(q) ||
      item.module.toLowerCase().includes(q) ||
      item.description.toLowerCase().includes(q) ||
      item.restPath.toLowerCase().includes(q),
  )
})

const allSkillTargets = computed(() => {
  const seen = new Set<string>()
  const merged: SkillInstallTarget[] = []
  for (const item of [...skillTargets.value, ...customTargets.value]) {
    const key = normalizeDirKey(item.rootDir)
    if (seen.has(key)) continue
    seen.add(key)
    merged.push(item)
  }
  return merged
})

const bundledVersion = computed(
  () => skillTargets.value[0]?.bundledVersion || customTargets.value[0]?.bundledVersion || '1.0.0',
)

const isSelectedDir = (rootDir: string): boolean => {
  const key = normalizeDirKey(rootDir)
  return selectedDirs.value.some((d) => normalizeDirKey(d) === key)
}

const isAllSelected = computed(
  () =>
    allSkillTargets.value.length > 0 &&
    allSkillTargets.value.every((item) => isSelectedDir(item.rootDir)),
)

async function refreshCustomTargets(dirs: string[], builtInRoots?: Set<string>): Promise<void> {
  const uniqueDirs: string[] = []
  const seen = new Set<string>()
  for (const dir of dirs) {
    const trimmed = dir.trim()
    if (!trimmed) continue
    const key = normalizeDirKey(trimmed)
    if (seen.has(key) || (builtInRoots && builtInRoots.has(key))) continue
    seen.add(key)
    uniqueDirs.push(trimmed)
  }
  if (uniqueDirs.length === 0) {
    customTargets.value = []
    writeStoredCustomSkillDirs([])
    return
  }
  const probed = await inspectSkillInstallDirs(uniqueDirs)
  const filtered = builtInRoots
    ? probed.filter((item) => !builtInRoots.has(normalizeDirKey(item.rootDir)))
    : probed
  customTargets.value = formatCustomTargets(filtered)
  writeStoredCustomSkillDirs(customTargets.value.map((item) => item.rootDir))
}

async function loadStatus(): Promise<void> {
  loading.value = true
  try {
    const s = await getAgentBridgeStatus()
    syncDraftFromStatus(s)
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.loadFailed', { error: errText(err) }))
  } finally {
    loading.value = false
  }
}

async function loadSkillTargets(preserveSelection = false): Promise<void> {
  loadingSkills.value = true
  try {
    const customDirs = customTargets.value.length > 0
      ? customTargets.value.map((item) => item.rootDir)
      : readStoredCustomSkillDirs()
    const [targets] = await Promise.all([
      listSkillInstallTargets(),
      Promise.resolve(),
    ])
    skillTargets.value = targets
    const builtInRoots = new Set(targets.map((item) => normalizeDirKey(item.rootDir)))
    if (customDirs.length > 0) {
      await refreshCustomTargets(customDirs, builtInRoots)
    }
    if (!preserveSelection) {
      const defaults = allSkillTargets.value
        .filter((item) => item.rootExists || item.needsUpdate)
        .map((item) => item.rootDir)
      selectedDirs.value = defaults.length > 0 ? defaults : targets.slice(0, 1).map((x) => x.rootDir)
    }
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.loadFailed', { error: errText(err) }))
  } finally {
    loadingSkills.value = false
  }
}

async function onSaveConfig(): Promise<void> {
  const port = Math.trunc(Number(draft.port))
  if (!Number.isFinite(port) || port < 1024 || port > 65535) {
    ElMessage.warning(t('settings.agent.msg.invalidPort'))
    return
  }
  saving.value = true
  try {
    const payload: AgentBridgeConfig = {
      enabled: draft.enabled,
      port,
      portPinned: true,
      authEnabled: draft.authEnabled,
      readOnly: true,
      expose: { ...draft.expose },
    }
    const next = await saveAgentBridgeConfig(payload)
    syncDraftFromStatus(next)
    ElMessage.success(t('settings.agent.msg.saved'))
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.saveFailed', { error: errText(err) }))
  } finally {
    saving.value = false
  }
}

async function onRetryBind(): Promise<void> {
  resolvingConflict.value = true
  try {
    const next = await retryAgentBridgeBind()
    syncDraftFromStatus(next)
    if (next.running) {
      ElMessage.success(t('settings.agent.msg.retryOk', { port: next.boundPort || next.config.port }))
    } else {
      ElMessage.warning(t('settings.agent.msg.retryStillConflict', { port: next.config.port }))
    }
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.actionFailed', { error: errText(err) }))
  } finally {
    resolvingConflict.value = false
  }
}

async function onAllocatePort(): Promise<void> {
  resolvingConflict.value = true
  try {
    const next = await allocateAgentBridgePort()
    syncDraftFromStatus(next)
    ElMessage.success(t('settings.agent.msg.allocated', { port: next.boundPort || next.config.port }))
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.actionFailed', { error: errText(err) }))
  } finally {
    resolvingConflict.value = false
  }
}

async function ensureTokenLoaded(): Promise<boolean> {
  if (revealedToken.value) return true
  tokenLoading.value = true
  try {
    revealedToken.value = await getAgentBridgeToken()
    return Boolean(revealedToken.value)
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.tokenLoadFailed', { error: errText(err) }))
    return false
  } finally {
    tokenLoading.value = false
  }
}

async function onToggleTokenVisibility(): Promise<void> {
  if (tokenVisible.value) {
    tokenVisible.value = false
    return
  }
  const ok = await ensureTokenLoaded()
  if (ok) tokenVisible.value = true
}

async function onCopyToken(): Promise<void> {
  const ok = await ensureTokenLoaded()
  if (!ok) return
  await onCopyText(revealedToken.value)
}

async function onRotateToken(): Promise<void> {
  try {
    await ElMessageBox.confirm(
      t('settings.agent.status.rotateConfirmBody'),
      t('settings.agent.status.rotateConfirmTitle'),
      {
        type: 'warning',
        confirmButtonText: t('settings.agent.status.rotateToken'),
        cancelButtonText: t('common.cancel'),
      },
    )
  } catch {
    return
  }
  tokenRotating.value = true
  try {
    const nextToken = await rotateAgentBridgeToken()
    revealedToken.value = nextToken
    tokenVisible.value = true
    const s = await getAgentBridgeStatus()
    syncDraftFromStatus(s)
    ElMessage.success(t('settings.agent.msg.tokenRotated'))
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.actionFailed', { error: errText(err) }))
  } finally {
    tokenRotating.value = false
  }
}

async function onCopyText(text: string): Promise<void> {
  try {
    await copyText(text)
    ElMessage.success(t('settings.agent.msg.copied'))
  } catch {
    ElMessage.error(t('settings.agent.msg.copyFailed'))
  }
}

async function onOpenDocs(): Promise<void> {
  try {
    await openAgentBridgeDocs()
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.openDocsFailed', { error: errText(err) }))
  }
}

function toggleSelectAllSkills(): void {
  if (isAllSelected.value) {
    selectedDirs.value = []
  } else {
    selectedDirs.value = allSkillTargets.value.map((item) => item.rootDir)
  }
}

function toggleSkillDir(rootDir: string, checked: boolean): void {
  const key = normalizeDirKey(rootDir)
  if (checked) {
    if (!isSelectedDir(rootDir)) {
      selectedDirs.value = [...selectedDirs.value, rootDir]
    }
  } else {
    selectedDirs.value = selectedDirs.value.filter((d) => normalizeDirKey(d) !== key)
  }
}

async function onAddCustomSkillDir(): Promise<void> {
  try {
    const picked = (await pickSkillInstallDir()).trim()
    if (!picked) return
    const [probed] = formatCustomTargets(await inspectSkillInstallDirs([picked]))
    if (!probed) return
    const probedKey = normalizeDirKey(probed.rootDir)
    const exists = allSkillTargets.value.some(
      (item) => normalizeDirKey(item.rootDir) === probedKey,
    )
    if (exists) {
      if (!isSelectedDir(probed.rootDir)) {
        selectedDirs.value = [...selectedDirs.value, probed.rootDir]
      }
      ElMessage.info(t('settings.agent.msg.customDirExists'))
      return
    }
    customTargets.value = [...customTargets.value, probed]
    writeStoredCustomSkillDirs(customTargets.value.map((item) => item.rootDir))
    selectedDirs.value = [...selectedDirs.value, probed.rootDir]
    ElMessage.success(t('settings.agent.msg.customDirAdded', { path: probed.rootDir }))
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.actionFailed', { error: errText(err) }))
  }
}

async function onInstallSkills(): Promise<void> {
  if (selectedDirs.value.length === 0) {
    ElMessage.warning(t('settings.agent.msg.selectOneDir'))
    return
  }
  installingSkills.value = true
  try {
    const res = await installBundledSkill(selectedDirs.value)
    const results = Array.isArray(res?.results) ? res.results : []
    lastInstallResults.value = results
    const ok = results.filter((r) => r.ok).length
    const fail = results.length - ok
    if (fail === 0) {
      ElMessage.success(t('settings.agent.msg.installAllOk', { count: ok }))
    } else {
      ElMessage.warning(t('settings.agent.msg.installPartial', { ok, fail }))
    }
    await loadSkillTargets(true)
  } catch (err) {
    ElMessage.error(t('settings.agent.msg.actionFailed', { error: errText(err) }))
  } finally {
    installingSkills.value = false
  }
}

function moduleLabel(mod: string): string {
  if (mod === 'core') return t('settings.agent.install.coreModule')
  if (MODULE_ORDER.includes(mod as AgentBridgeModuleKey)) {
    return t(`settings.agent.expose.${mod}.label`)
  }
  return mod
}

onMounted(() => {
  void Promise.all([loadStatus(), loadSkillTargets()])
})
</script>

<template>
  <div class="space-y-5">
    <el-skeleton v-if="loading && !status" :rows="8" animated />

    <template v-else>
      <!-- 卡片 1：服务状态、端口固定/冲突诊断与鉴权 -->
      <section class="wb-card p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-sm font-semibold text-c-strong">
                {{ t('settings.agent.status.title') }}
              </h2>
              <span class="agent-state-pill" :class="`is-${serviceBadge}`">
                <span class="agent-state-dot" aria-hidden="true" />
                <span>{{ serviceBadgeLabel }}</span>
              </span>
              <el-tag v-if="draft.portPinned" size="small" type="info" effect="plain">
                {{ t('settings.agent.status.pinnedBadge') }}
              </el-tag>
              <el-tag size="small" type="success" effect="plain">
                {{ t('settings.agent.status.readOnlyBadge') }}
              </el-tag>
            </div>
            <p class="mt-1 text-xs leading-relaxed text-c-placeholder">
              {{ t('settings.agent.status.desc') }}
            </p>
          </div>

          <div class="flex shrink-0 items-center gap-2">
            <span class="text-[11px] text-c-muted">
              {{ draft.enabled ? t('settings.agent.status.enable') : t('settings.agent.status.disable') }}
            </span>
            <el-switch v-model="draft.enabled" @change="onSaveConfig" />
          </div>
        </div>

        <!-- 端口配置与快捷操作 -->
        <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-c-border bg-c-bg p-3.5">
          <div class="flex flex-wrap items-center gap-2.5">
            <span class="text-xs font-medium text-c-secondary">
              {{ t('settings.agent.status.portLabel') }}
            </span>
            <el-input-number
              v-model="draft.port"
              size="small"
              :min="1024"
              :max="65535"
              :step="1"
              controls-position="right"
              class="!w-32"
            />
            <span class="text-[11px] text-c-placeholder">
              {{ t('settings.agent.status.portHint') }}
            </span>
          </div>

          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <el-button size="small" :loading="loading" :icon="Refresh" @click="loadStatus">
              {{ t('common.refresh') }}
            </el-button>
            <el-button
              size="small"
              plain
              :icon="Link"
              :disabled="!status?.running"
              @click="onOpenDocs"
            >
              {{ t('settings.agent.status.openDocs') }}
            </el-button>
            <el-button size="small" type="primary" :loading="saving" @click="onSaveConfig">
              {{ t('settings.agent.status.saveApply') }}
            </el-button>
          </div>
        </div>

        <!-- MCP 端点摘要条 -->
        <div class="mt-2.5 flex flex-wrap items-center gap-2 text-[11.5px] text-c-muted">
          <span>{{ t('settings.agent.status.endpointLabel') }}:</span>
          <code class="agent-code-pill">{{ effectiveMcpUrl }}</code>
          <el-button size="small" text :icon="CopyDocument" @click="onCopyText(effectiveMcpUrl)">
            {{ t('settings.agent.install.copyBtn') }}
          </el-button>
        </div>

        <!-- 首次启动自动分配新端口提示 -->
        <div
          v-if="status?.autoAllocatedPort"
          role="status"
          class="mt-3 flex items-start gap-2 rounded-lg border border-sky-500/35 bg-sky-500/10 p-3 text-xs leading-relaxed text-sky-400"
        >
          <el-icon class="mt-0.5 shrink-0"><CircleCheckFilled /></el-icon>
          <span>{{ t('settings.agent.status.autoAllocatedBanner', { port: status.boundPort || status.config.port }) }}</span>
        </div>

        <!-- 固定端口冲突警告卡片 -->
        <div
          v-if="status?.conflict"
          role="alert"
          class="mt-3 space-y-2.5 rounded-lg border border-amber-500/40 bg-amber-500/10 p-3.5 text-xs"
        >
          <div class="flex items-start gap-2 font-medium text-amber-400">
            <el-icon class="mt-0.5 shrink-0"><WarningFilled /></el-icon>
            <span>{{ t('settings.agent.status.conflictTitle', { port: status.conflict.port }) }}</span>
          </div>
          <p v-if="status.conflict.message" class="text-[11.5px] leading-relaxed text-c-secondary">
            {{ status.conflict.message }}
          </p>
          <div class="grid gap-2 rounded-md border border-c-border bg-c-bg p-2.5 font-mono text-[11px] sm:grid-cols-2">
            <div>
              <span class="text-c-muted">{{ t('settings.agent.status.conflictPid') }}: </span>
              <span class="text-c-strong">{{ status.conflict.pid || '-' }}</span>
            </div>
            <div>
              <span class="text-c-muted">{{ t('settings.agent.status.conflictProcess') }}: </span>
              <span class="text-c-strong">{{ status.conflict.process || '-' }}</span>
            </div>
            <div v-if="status.conflict.path" class="break-all sm:col-span-2">
              <span class="text-c-muted">{{ t('settings.agent.status.conflictPath') }}: </span>
              <span class="text-c-secondary">{{ status.conflict.path }}</span>
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <el-button size="small" :loading="resolvingConflict" @click="onRetryBind">
              {{ t('settings.agent.status.retryOriginalPort') }}
            </el-button>
            <el-button size="small" type="warning" :loading="resolvingConflict" @click="onAllocatePort">
              {{ t('settings.agent.status.allocateNewPort') }}
            </el-button>
          </div>
        </div>

        <!-- 其他启动错误 -->
        <div
          v-else-if="status?.lastError"
          role="alert"
          class="mt-3 rounded-lg border border-rose-500/35 bg-rose-500/10 p-3 text-xs leading-relaxed text-rose-400"
        >
          {{ status.lastError }}
        </div>

        <!-- Bearer Token 鉴权区域 -->
        <div class="mt-4 rounded-lg border border-c-border-soft bg-c-bg p-3.5">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-1.5 text-xs font-medium text-c-strong">
                <el-icon :size="13"><Lock /></el-icon>
                <span>{{ t('settings.agent.status.authTitle') }}</span>
              </div>
              <p class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
                {{ t('settings.agent.status.authDesc') }}
              </p>
            </div>
            <el-switch v-model="draft.authEnabled" size="small" @change="onSaveConfig" />
          </div>

          <div class="mt-3 flex flex-wrap items-center gap-2">
            <span class="text-[11px] text-c-muted">{{ t('settings.agent.status.tokenLabel') }}:</span>
            <code class="agent-code-pill max-w-full break-all">
              {{
                tokenVisible && revealedToken
                  ? revealedToken
                  : status?.tokenPreview || t('settings.agent.status.tokenMissing')
              }}
            </code>
            <el-button
              size="small"
              text
              :loading="tokenLoading"
              :icon="tokenVisible ? Hide : View"
              @click="onToggleTokenVisibility"
            >
              {{ tokenVisible ? t('settings.agent.status.hideToken') : t('settings.agent.status.showToken') }}
            </el-button>
            <el-button size="small" text :icon="CopyDocument" @click="onCopyToken">
              {{ t('settings.agent.status.copyToken') }}
            </el-button>
            <el-button
              size="small"
              text
              type="warning"
              :loading="tokenRotating"
              @click="onRotateToken"
            >
              {{ t('settings.agent.status.rotateToken') }}
            </el-button>
          </div>
        </div>

        <!-- 安全边界说明 -->
        <p class="mt-3 rounded-md border border-c-border-soft bg-c-bg px-3 py-2 text-[11px] leading-relaxed text-c-muted">
          {{ t('settings.agent.status.securityNote') }}
        </p>
      </section>

      <!-- 卡片 2：模块暴露权限 -->
      <section class="wb-card p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-sm font-semibold text-c-strong">
                {{ t('settings.agent.expose.title') }}
              </h2>
              <el-tag size="small" type="info" effect="plain">
                {{ t('settings.agent.expose.activeCount', { enabled: effectiveExposeCount, total: MODULE_ORDER.length }) }}
              </el-tag>
            </div>
            <p class="mt-1 text-xs leading-relaxed text-c-placeholder">
              {{ t('settings.agent.expose.desc') }}
            </p>
          </div>
          <el-button size="small" type="primary" plain :loading="saving" @click="onSaveConfig">
            {{ t('settings.agent.status.saveApply') }}
          </el-button>
        </div>

        <div class="mt-4 grid gap-2.5 sm:grid-cols-2">
          <div
            v-for="mod in MODULE_ORDER"
            :key="mod"
            class="agent-expose-card"
            :class="{
              'is-disabled': !isParentModuleEnabled(mod),
              'is-sensitive': mod === 'invest',
            }"
          >
            <el-checkbox
              v-model="draft.expose[mod]"
              :disabled="!isParentModuleEnabled(mod)"
              class="mt-0.5"
            />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="text-[13px] font-medium text-c-strong">
                  {{ t(`settings.agent.expose.${mod}.label`) }}
                </span>
                <el-tag v-if="mod === 'invest'" size="small" type="warning" effect="plain">
                  {{ t('settings.agent.expose.sensitiveTag') }}
                </el-tag>
                <el-tag v-if="!isParentModuleEnabled(mod)" size="small" type="info" effect="plain">
                  {{ t('settings.agent.expose.parentOffTag') }}
                </el-tag>
              </div>
              <p class="mt-0.5 text-[11px] leading-relaxed text-c-placeholder">
                {{ t(`settings.agent.expose.${mod}.desc`) }}
              </p>
              <p v-if="!isParentModuleEnabled(mod)" class="mt-1 text-[11px] text-amber-400">
                {{ t('settings.agent.expose.parentOffHint') }}
              </p>
            </div>
          </div>
        </div>
      </section>

      <!-- 卡片 3：接入你的 AI Agent（Voicebox 风格复制卡片 + 生效工具列表） -->
      <section class="wb-card p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <h2 class="text-sm font-semibold text-c-strong">
              {{ t('settings.agent.install.title') }}
            </h2>
            <p class="mt-1 text-xs leading-relaxed text-c-placeholder">
              {{ t('settings.agent.install.desc') }}
            </p>
          </div>
          <el-button size="small" plain :icon="Link" :disabled="!status?.running" @click="onOpenDocs">
            {{ t('settings.agent.status.openDocs') }}
          </el-button>
        </div>

        <div class="mt-4 space-y-3">
          <!-- 自然语言一键安装 Prompt（丢给 AI 即可配置） -->
          <div class="agent-snippet-card">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-1.5 text-xs font-semibold text-c-strong">
                  <span>{{ t('settings.agent.install.aiPromptTitle') }}</span>
                  <el-tag size="small" type="success" effect="plain">
                    {{ t('settings.agent.install.aiPromptBadge') }}
                  </el-tag>
                </div>
                <div class="mt-0.5 text-[11px] text-c-placeholder">
                  {{ t('settings.agent.install.aiPromptDesc') }}
                </div>
              </div>
              <div class="flex shrink-0 items-center gap-1.5">
                <el-button
                  v-if="usingTokenPlaceholder"
                  size="small"
                  text
                  type="warning"
                  :loading="tokenLoading"
                  @click="ensureTokenLoaded"
                >
                  {{ t('settings.agent.install.revealForSnippet') }}
                </el-button>
                <el-button size="small" type="primary" :icon="CopyDocument" @click="onCopyText(aiPromptSnippet)">
                  {{ t('settings.agent.install.copyBtn') }}
                </el-button>
              </div>
            </div>
            <pre class="agent-code-block whitespace-pre-wrap"><code>{{ aiPromptSnippet }}</code></pre>
            <p v-if="usingTokenPlaceholder" class="mt-1.5 text-[11px] text-amber-400">
              {{ t('settings.agent.install.authHeaderHint') }}
            </p>
          </div>

          <!-- HTTP MCP JSON -->
          <div class="agent-snippet-card">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="min-w-0">
                <div class="text-xs font-semibold text-c-strong">
                  {{ t('settings.agent.install.httpJsonTitle') }}
                </div>
                <div class="mt-0.5 text-[11px] text-c-placeholder">
                  {{ t('settings.agent.install.httpJsonDesc') }}
                </div>
              </div>
              <div class="flex shrink-0 items-center gap-1.5">
                <el-button
                  v-if="usingTokenPlaceholder"
                  size="small"
                  text
                  type="warning"
                  :loading="tokenLoading"
                  @click="ensureTokenLoaded"
                >
                  {{ t('settings.agent.install.revealForSnippet') }}
                </el-button>
                <el-button size="small" :icon="CopyDocument" @click="onCopyText(mcpJsonSnippet)">
                  {{ t('settings.agent.install.copyBtn') }}
                </el-button>
              </div>
            </div>
            <pre class="agent-code-block"><code>{{ mcpJsonSnippet }}</code></pre>
            <p v-if="usingTokenPlaceholder" class="mt-1.5 text-[11px] text-amber-400">
              {{ t('settings.agent.install.authHeaderHint') }}
            </p>
          </div>

          <!-- Claude Code CLI -->
          <div class="agent-snippet-card">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="min-w-0">
                <div class="text-xs font-semibold text-c-strong">
                  {{ t('settings.agent.install.claudeCliTitle') }}
                </div>
                <div class="mt-0.5 text-[11px] text-c-placeholder">
                  {{ t('settings.agent.install.claudeCliDesc') }}
                </div>
              </div>
              <el-button size="small" :icon="CopyDocument" @click="onCopyText(claudeCliSnippet)">
                {{ t('settings.agent.install.copyBtn') }}
              </el-button>
            </div>
            <pre class="agent-code-block"><code>{{ claudeCliSnippet }}</code></pre>
          </div>

          <!-- 旧版 Stdio 回退（折叠） -->
          <div class="rounded-lg border border-c-border-soft bg-c-bg">
            <button
              type="button"
              class="flex w-full items-center justify-between gap-2 px-3.5 py-2.5 text-left text-xs font-medium text-c-secondary transition-colors hover:text-c-strong"
              :aria-expanded="stdioExpanded"
              @click="stdioExpanded = !stdioExpanded"
            >
              <span>{{ t('settings.agent.install.stdioToggle') }}</span>
              <el-icon class="agent-chev" :class="{ 'is-open': stdioExpanded }" :size="12">
                <ArrowDown />
              </el-icon>
            </button>
            <el-collapse-transition>
              <div v-show="stdioExpanded" class="border-t border-c-border-soft px-3.5 pb-3.5 pt-2.5">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <p class="text-[11px] text-c-placeholder">
                    {{ t('settings.agent.install.stdioDesc') }}
                  </p>
                  <el-button size="small" :icon="CopyDocument" @click="onCopyText(stdioSnippet)">
                    {{ t('settings.agent.install.copyBtn') }}
                  </el-button>
                </div>
                <pre class="agent-code-block"><code>{{ stdioSnippet }}</code></pre>
              </div>
            </el-collapse-transition>
          </div>
        </div>

        <!-- 生效工具列表与 REST API 概览 -->
        <div class="mt-4 border-t border-c-border-soft pt-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="text-xs font-semibold text-c-strong">
              {{ t('settings.agent.install.toolsTitle', { count: status?.tools?.length ?? 0 }) }}
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <span class="hidden text-[11px] text-c-muted sm:inline">
                {{ t('settings.agent.install.openApiLabel') }}:
              </span>
              <code class="agent-code-pill hidden sm:inline">{{ effectiveOpenApiUrl }}</code>
              <el-input
                v-model="toolFilter"
                size="small"
                clearable
                class="!w-48"
                :placeholder="t('settings.agent.install.toolsFilterPh')"
              />
            </div>
          </div>

          <div
            v-if="filteredTools.length === 0"
            class="mt-3 rounded-lg border border-c-border-soft bg-c-bg p-4 text-center text-xs text-c-placeholder"
          >
            {{ t('settings.agent.install.toolsEmpty') }}
          </div>
          <div v-else class="mt-3 grid max-h-72 gap-1.5 overflow-auto pr-1 sm:grid-cols-2">
            <div
              v-for="tool in filteredTools"
              :key="tool.name"
              class="rounded-md border border-c-border-soft bg-c-bg px-3 py-2"
            >
              <div class="flex items-center justify-between gap-2">
                <code class="truncate font-mono text-[11.5px] font-semibold text-c-strong">
                  {{ tool.name }}
                </code>
                <span class="shrink-0 rounded bg-c-fill px-1.5 py-0.5 text-[10px] text-c-muted">
                  {{ moduleLabel(tool.module) }}
                </span>
              </div>
              <p class="mt-0.5 line-clamp-1 text-[11px] text-c-placeholder" :title="tool.description">
                {{ tool.description }}
              </p>
              <code class="mt-1 block truncate font-mono text-[10.5px] text-brand-400">
                GET {{ tool.restPath }}
              </code>
            </div>
          </div>
        </div>
      </section>

      <!-- 卡片 4：一键安装 bailidesk Skill -->
      <section class="wb-card p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-sm font-semibold text-c-strong">
                {{ t('settings.agent.skill.title') }}
              </h2>
              <el-tag size="small" type="info" effect="plain">
                {{ t('settings.agent.skill.bundledVer', { version: bundledVersion }) }}
              </el-tag>
            </div>
            <p class="mt-1 text-xs leading-relaxed text-c-placeholder">
              {{ t('settings.agent.skill.desc') }}
            </p>
          </div>
          <el-button
            size="small"
            text
            :icon="Refresh"
            :loading="loadingSkills"
            @click="loadSkillTargets(true)"
          >
            {{ t('common.refresh') }}
          </el-button>
        </div>

        <div
          v-if="allSkillTargets.length === 0"
          class="mt-4 rounded-lg border border-c-border-soft bg-c-bg p-4 text-center text-xs text-c-placeholder"
        >
          {{ t('settings.agent.skill.emptyTargets') }}
        </div>

        <div v-else class="mt-4 space-y-2">
          <div
            v-for="target in allSkillTargets"
            :key="target.rootDir"
            class="agent-skill-row"
            :class="{ 'is-selected': isSelectedDir(target.rootDir) }"
          >
            <el-checkbox
              :model-value="isSelectedDir(target.rootDir)"
              @change="(val: string | number | boolean) => toggleSkillDir(target.rootDir, Boolean(val))"
            />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="text-[13px] font-medium text-c-strong">{{ target.label }}</span>
                <el-tag
                  size="small"
                  :type="target.rootExists ? 'info' : 'info'"
                  :effect="target.rootExists ? 'light' : 'plain'"
                >
                  {{
                    target.rootExists
                      ? t('settings.agent.skill.detectedBadge')
                      : t('settings.agent.skill.willCreateBadge')
                  }}
                </el-tag>
                <el-tag v-if="target.needsUpdate" size="small" type="warning" effect="plain">
                  {{ t('settings.agent.skill.updateAvailableBadge', { version: target.installedVersion || '?' }) }}
                </el-tag>
                <el-tag v-else-if="target.installed" size="small" type="success" effect="plain">
                  {{ t('settings.agent.skill.installedBadge', { version: target.installedVersion || target.bundledVersion }) }}
                </el-tag>
                <el-tag v-else size="small" type="info" effect="plain">
                  {{ t('settings.agent.skill.notInstalledBadge') }}
                </el-tag>
              </div>
              <code class="mt-0.5 block truncate font-mono text-[11px] text-c-muted" :title="target.installDir">
                {{ target.installDir }}
              </code>
            </div>
          </div>
        </div>

        <div class="mt-4 flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <el-button size="small" plain :icon="FolderAdd" @click="onAddCustomSkillDir">
              {{ t('settings.agent.skill.addCustomDir') }}
            </el-button>
            <el-button
              v-if="allSkillTargets.length > 1"
              size="small"
              text
              @click="toggleSelectAllSkills"
            >
              {{ t('settings.agent.skill.selectAll') }}
            </el-button>
          </div>
          <el-button
            size="small"
            type="primary"
            :icon="Download"
            :loading="installingSkills"
            :disabled="selectedDirs.length === 0"
            @click="onInstallSkills"
          >
            {{ t('settings.agent.skill.installSelected', { count: selectedDirs.length }) }}
          </el-button>
        </div>

        <!-- 安装结果回显 -->
        <div
          v-if="lastInstallResults.length > 0"
          class="mt-4 space-y-1.5 rounded-lg border border-c-border bg-c-bg p-3 text-xs"
        >
          <div class="font-medium text-c-secondary">
            {{ t('settings.agent.skill.resultTitle') }}
          </div>
          <div
            v-for="item in lastInstallResults"
            :key="item.targetDir"
            class="flex flex-wrap items-start gap-2 text-[11.5px]"
          >
            <el-icon
              class="mt-0.5 shrink-0"
              :class="item.ok ? 'text-emerald-400' : 'text-rose-400'"
            >
              <CircleCheckFilled v-if="item.ok" />
              <WarningFilled v-else />
            </el-icon>
            <div class="min-w-0 flex-1">
              <code class="break-all font-mono text-c-strong">{{ item.installDir || item.targetDir }}</code>
              <span v-if="item.ok" class="ml-2 text-emerald-400">
                {{ t('settings.agent.skill.resultFiles', { count: item.filesWritten?.length ?? 0 }) }}
              </span>
              <span v-else class="ml-2 text-rose-400">
                {{ item.error || 'failed' }}
              </span>
            </div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.agent-state-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 20px;
  padding: 0 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  line-height: 1;
}

.agent-state-dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background: currentColor;
}

.agent-state-pill.is-running {
  background: rgb(var(--ac-emerald-500) / 0.14);
  color: rgb(var(--ac-emerald-400));
}

.agent-state-pill.is-conflict {
  background: rgb(var(--ac-amber-500) / 0.16);
  color: rgb(var(--ac-amber-400));
}

.agent-state-pill.is-error {
  background: rgb(var(--ac-rose-500) / 0.14);
  color: rgb(var(--ac-rose-400));
}

.agent-state-pill.is-stopped {
  background: var(--c-fill);
  color: var(--c-muted);
}

.agent-code-pill {
  display: inline-block;
  border: 1px solid var(--c-border);
  border-radius: 5px;
  background: var(--c-surface-3);
  padding: 2px 7px;
  color: var(--c-strong);
  font-family: 'Cascadia Mono', 'JetBrains Mono', Consolas, ui-monospace, monospace;
  font-size: 11px;
}

.agent-expose-card {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  border: 1px solid var(--c-border);
  border-radius: 8px;
  background: var(--c-bg);
  padding: 10px 12px;
  transition: border-color 140ms ease, background-color 140ms ease;
}

.agent-expose-card:hover:not(.is-disabled) {
  border-color: var(--c-border-strong);
}

.agent-expose-card.is-sensitive:not(.is-disabled) {
  border-color: rgb(var(--ac-amber-500) / 0.28);
}

.agent-expose-card.is-disabled {
  opacity: 0.68;
}

.agent-snippet-card {
  border: 1px solid var(--c-border);
  border-radius: 8px;
  background: var(--c-bg);
  padding: 12px 14px;
}

.agent-code-block {
  margin-top: 8px;
  overflow-x: auto;
  border: 1px solid var(--c-border-soft);
  border-radius: 6px;
  background: var(--c-surface-3);
  padding: 10px 12px;
  color: var(--c-strong);
  font-family: 'Cascadia Mono', 'JetBrains Mono', Consolas, ui-monospace, monospace;
  font-size: 11.5px;
  line-height: 1.5;
  white-space: pre;
}

.agent-chev {
  transition: transform 160ms ease;
}

.agent-chev.is-open {
  transform: rotate(180deg);
}

.agent-skill-row {
  display: flex;
  align-items: center;
  gap: 10px;
  border: 1px solid var(--c-border);
  border-radius: 8px;
  background: var(--c-bg);
  padding: 10px 12px;
  transition: border-color 140ms ease, background-color 140ms ease;
}

.agent-skill-row:hover {
  border-color: var(--c-border-strong);
}

.agent-skill-row.is-selected {
  border-color: rgb(var(--ac-brand-500) / 0.42);
  background: var(--c-surface-2);
}
</style>
