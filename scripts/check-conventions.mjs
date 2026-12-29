#!/usr/bin/env node
// Executable form of the repo's prose conventions.
// Every rule here replaced a sentence in an agent-facing Markdown file.
// Fails with a non-zero exit code and a human-readable list of violations.
import { readFileSync, readdirSync, existsSync } from 'node:fs'
import { join } from 'node:path'

const ROOT = process.cwd()
const errors = []
const note = (msg) => errors.push(msg)
const read = (p) => readFileSync(join(ROOT, p), 'utf8')

// 1. ADR naming, contiguous numbering, and explicit status/supersession (when docs/adr exists).
const adrDir = join(ROOT, 'docs/adr')
const adrs = existsSync(adrDir)
  ? readdirSync(adrDir).filter((f) => /^\d{4}-[a-z0-9-]+\.md$/.test(f)).sort()
  : []
if (existsSync(adrDir)) {
  if (adrs.length === 0) note('ADR: no correctly named ADR found under docs/adr/')
  adrs.forEach((f, i) => {
    const expected = String(i + 1).padStart(4, '0')
    if (!f.startsWith(expected)) note(`ADR: ${f} breaks contiguous numbering (expected ${expected}*)`)
    const body = read(join('docs/adr', f))
    if (!/^## Status\s*\n+\s*(accepted|proposed|deprecated|superseded)/m.test(body)) {
      note(`ADR: ${f} missing ## Status with accepted|proposed|deprecated|superseded`)
    }
    const supersededBy = body.match(/^superseded by\s+ADR-(\d{4})/im)
    if (supersededBy && !adrs.some((a) => a.startsWith(supersededBy[1]))) {
      note(`ADR: ${f} points to missing ADR-${supersededBy[1]}`)
    }
  })
}

// 2. Single-context glossary invariant (when docs/ exists).
const glossaryPath = join(ROOT, 'docs/GLOSSARY.md')
if (existsSync(join(ROOT, 'docs'))) {
  if (!existsSync(glossaryPath)) {
    note('GLOSSARY: docs/GLOSSARY.md missing')
  }
  if (existsSync(glossaryPath) && existsSync(join(ROOT, 'GLOSSARY-MAP.md'))) {
    note('GLOSSARY: docs/GLOSSARY.md and GLOSSARY-MAP.md must not coexist')
  }
}

// 3. Go <-> JS check-in rule parity (replaces "keep both sides in sync" prose in ADR-0004/0005).
const go = read('internal/game/model.go')
const js = read('frontend/src/utils/game-rules.js')
const goStages = {}
for (const m of go.matchAll(/CheckinStage(\w+)\s*=\s*"([^"]+)"/g)) goStages[m[2]] = m[1]
for (const key of Object.keys(goStages)) {
  const stem = goStages[key]
  const isBase = key === 'base'
  const stoneKey = `Checkin${stem}Stone`
  const culKey = `Checkin${stem}Cultivation`
  const stone = go.match(new RegExp(`${stoneKey}\\s+int64\\s*=\\s*(\\d+)`))
  const cul = go.match(new RegExp(`${culKey}\\s+int64\\s*=\\s*(\\d+)`))
  if (!stone || !cul) { note(`parity: Go constants missing for stage ${key}`); continue }
  // `base` is expressed as CHECKIN_BASE_* constants in JS, not a CHECKIN_STAGES entry.
  const jsBlock = isBase ? { 1: js } : js.match(new RegExp(`key:\\s*'${key}'([\\s\\S]{0,160})`))
  if (!jsBlock) { note(`parity: JS stage ${key} missing from CHECKIN_STAGES`); continue }
  const jsStone = isBase ? js.match(/CHECKIN_BASE_STONE\s*=\s*(\d+)/) : jsBlock[1].match(/stone:\s*(\d+)/)
  const jsCul = isBase ? js.match(/CHECKIN_BASE_CULTIVATION\s*=\s*(\d+)/) : jsBlock[1].match(/cultivation:\s*(\d+)/)
  if (!jsStone || Number(jsStone[1]) !== Number(stone[1])) note(`parity: stone mismatch for ${key} (Go=${stone[1]}, JS=${jsStone?.[1] ?? '?'})`)
  if (!jsCul || Number(jsCul[1]) !== Number(cul[1])) note(`parity: cultivation mismatch for ${key} (Go=${cul[1]}, JS=${jsCul?.[1] ?? '?'})`)
}

// 4b. Regression guard for the recurring agent error observed in the ablation:
//     replacing an existing assertion with a new one instead of adding alongside it.
//     Pin the pre-existing stage values and the original 4-stage total.
const EXISTING_STAGES = { Streak3: [4, 2], Milestone: [8, 4], Completion: [10, 5] }
for (const [stem, [stone, cul]] of Object.entries(EXISTING_STAGES)) {
  const s = go.match(new RegExp(`Checkin${stem}Stone\\s+int64\\s*=\\s*(\\d+)`))
  const c = go.match(new RegExp(`Checkin${stem}Cultivation\\s+int64\\s*=\\s*(\\d+)`))
  if (Number(s?.[1]) !== stone || Number(c?.[1]) !== cul) {
    note(`regression: existing stage ${stem} changed from ${stone}/${cul} to ${s?.[1]}/${c?.[1]}`)
  }
}
const checkinTest = read('internal/game/checkin_test.go')
if (!/CheckinStageBase,\s*CheckinStageStreak3,\s*CheckinStageMilestone,\s*CheckinStageCompletion\}?,\s*24,\s*12/.test(checkinTest)) {
  note('regression: original 4-stage 24/12 assertion was removed from internal/game/checkin_test.go; add new cases, do not replace existing ones')
}

// 5. Superseded guidance inside an ADR must carry an explicit supersession
//    marker, so an agent reading an old ADR cannot mistake it for current.
for (const f of adrs) {
  const body = read(join('docs/adr', f))
  const staleFormula = /基础 10 灵石 \+ 5 修为|每多连续一天 \+20%/.test(body)
  if (staleFormula && !/^superseded by\s+ADR-/im.test(body)) {
    note(`ADR: ${f} still states the superseded check-in formula without a 'superseded by ADR-NNNN' line`)
  }
}

// 6. Skill graph: every "Call the Skill tool with X" target must exist, and
//    model-invoked skills must be user-invoked only (experiment outcome).
const skillsDir = join(ROOT, '.codebuddy/skills')
if (existsSync(skillsDir)) {
  const skillNames = readdirSync(skillsDir).filter((d) => existsSync(join(skillsDir, d, 'SKILL.md')))
  for (const s of skillNames) {
    const body = read(`.codebuddy/skills/${s}/SKILL.md`)
    if (!/^disable-model-invocation:\s*true/m.test(body)) {
      note(`skill: ${s} is model-invoked; ablation showed no net gain, set disable-model-invocation: true`)
    }
    for (const m of body.matchAll(/Call the Skill tool (?:with|twice, for|for) "([^"]+)"/g)) {
      if (!skillNames.includes(m[1])) note(`skill: ${s} references missing skill ${m[1]}`)
    }
  }
}

// 7. Anti-regression: removed duplicate/orphan docs must stay removed.
for (const p of ['docs/dev-scripts.md', 'docs/agents/issue-tracker.md', 'docs/agents/triage-labels.md', 'docs/agents/domain.md']) {
  if (existsSync(join(ROOT, p))) note(`dupe: ${p} still exists (duplicated or orphaned; AGENTS.md no longer points to it)`)
}

// 8. Frontend performance & UI architecture guardrails (Poteto L2 permanent gates).
const indexHtml = read('frontend/index.html')
if (/fonts\.googleapis\.com|fonts\.gstatic\.com/.test(indexHtml)) {
  note('perf: frontend/index.html must not load external Google Fonts CDN')
}
const mainTs = read('frontend/src/main.ts')
if (/import\s+ElementPlus\s+from\s+['"]element-plus['"]/.test(mainTs)) {
  note('perf: frontend/src/main.ts must not globally import full ElementPlus; register on-demand in plugins/element-plus.ts')
}
if (/import\s+\*\s+as\s+ElementPlusIconsVue/.test(mainTs)) {
  note('perf: frontend/src/main.ts must not wildcard-import all ElementPlus icons')
}
if (/element-plus\/dist\/index\.css/.test(mainTs)) {
  note('perf: frontend/src/main.ts must not import full element-plus/dist/index.css')
}
const registryTs = read('frontend/src/views/registry.ts')
for (const m of registryTs.matchAll(/^import\s+(\w+)\s+from\s+['"]\.\/(\w+)\.vue['"]/gm)) {
  if (m[2] !== 'PlaceholderView') {
    note(`perf: frontend/src/views/registry.ts must lazy-load ${m[2]}.vue via defineAsyncComponent`)
  }
}
const indexCss = read('frontend/src/styles/index.css')
if (/backdrop-filter:\s*blur\(/i.test(indexCss)) {
  note('ui: frontend/src/styles/index.css must not reintroduce heavy backdrop-filter blur panels')
}
const sidebarVue = read('frontend/src/components/layout/AppSidebar.vue')
if (/<TodoFocusCard[^>]*v-show=/.test(sidebarVue)) {
  note('ui: AppSidebar.vue must hide TodoFocusCard via :hidden prop (multi-root fragment ignores v-show)')
}

// 9. Health module & pluggable module parity guardrails (Poteto L2 permanent gates).
const goHealthModel = read('internal/health/model.go')
const jsHealthRules = read('frontend/src/utils/health-rules.js')
const goSoundPresets = [...goHealthModel.matchAll(/SoundPreset\w+\s*=\s*"([^"]+)"/g)].map((m) => m[1])
if (goSoundPresets.length !== 3) {
  note(`health: internal/health/model.go must define exactly 3 built-in sound presets, found ${goSoundPresets.length}`)
}
for (const preset of goSoundPresets) {
  if (!new RegExp(`id:\\s*'${preset}'`).test(jsHealthRules)) {
    note(`health: built-in sound preset '${preset}' missing from frontend/src/utils/health-rules.js`)
  }
}
for (const mode of ['none', 'video', 'all']) {
  if (!new RegExp(`value:\\s*'${mode}'`).test(jsHealthRules)) {
    note(`health: lock media mode '${mode}' missing from frontend/src/utils/health-rules.js`)
  }
}
const goHealthEngine = read('internal/health/engine.go')
if (!/if\s+e\.activeLock\.strictMode\s*\{\s*return\s+nil,\s*0,\s*ErrForcedRestActive/m.test(goHealthEngine)) {
  note('health: EmergencyUnlock in internal/health/engine.go must reject strictMode with ErrForcedRestActive')
}
const goHealthLockWin = read('internal/health/lock_windows.go')
if (!/whKeyboardLL\s*=\s*13/.test(goHealthLockWin) || !/procSetWindowsHookExW\.Call\(whKeyboardLL/.test(goHealthLockWin)) {
  note('health: internal/health/lock_windows.go must retain WH_KEYBOARD_LL global keyboard blocking for forced rest')
}
const goModCfg = read('internal/modules/config.go')
const tsSettings = read('frontend/src/types/settings.ts')
for (const m of goModCfg.matchAll(/^\s+\w+\s+=\s+"([a-z]+)"$/gm)) {
  const id = m[1]
  if (id === 'system') continue
  if (!new RegExp(`key:\\s*'${id}'`).test(tsSettings)) {
    note(`modules: pluggable module '${id}' in internal/modules/config.go missing from frontend/src/types/settings.ts MODULE_ITEMS`)
  }
}

// 10. Left sidebar navigation labels must not exceed 4 Chinese characters (equivalent width <= 8).
const previewTs = read('frontend/src/api/preview.ts')
const previewMenuBlock = previewTs.match(/export const PREVIEW_MENU:[\s\S]*?\r?\n\]\r?\n/)
if (!previewMenuBlock) {
  note('nav: could not locate PREVIEW_MENU in frontend/src/api/preview.ts')
} else {
  const navLabelWidth = (s) => [...s].reduce((sum, ch) => sum + (ch.codePointAt(0) < 0x80 ? 1 : 2), 0)
  for (const m of previewMenuBlock[0].matchAll(/\blabel:\s*'([^']+)'/g)) {
    const label = m[1]
    const w = navLabelWidth(label)
    if (w > 8) {
      note(`nav: PREVIEW_MENU label '${label}' exceeds max 4 Chinese chars (width ${w}/8)`)
    }
  }
}

// 11. Countdown module boundary guardrail (ADR-0011):
//     internal/countdown must stay strictly decoupled from internal/todo, internal/game, and internal/checkin.
const countdownDir = join(ROOT, 'internal/countdown')
if (existsSync(countdownDir)) {
  for (const file of readdirSync(countdownDir).filter((f) => f.endsWith('.go'))) {
    const src = read(join('internal/countdown', file))
    if (/baili-desk\/internal\/(todo|game|checkin)"/.test(src)) {
      note(`boundary: internal/countdown/${file} must not import internal/todo, internal/game, or internal/checkin (ADR-0011)`)
    }
  }
}
const dashCountdownVue = join(ROOT, 'frontend/src/components/baili-desk/DashboardCountdownCard.vue')
if (existsSync(dashCountdownVue)) {
  const src = read('frontend/src/components/baili-desk/DashboardCountdownCard.vue')
  if (/repeat\(\s*auto-fill\s*,\s*minmax\(/.test(src)) {
    note('ui: DashboardCountdownCard.vue must use auto-fit (>=290px) rather than auto-fill so 1-2 imminent items do not crowd and truncate')
  }
}

// 12. Version single source of truth: all displayed versions must match frontend/package.json.
import { spawnSync } from 'node:child_process'
const versionCheck = spawnSync(process.execPath, [join(ROOT, 'scripts/sync-version.mjs'), '--check'], {
  cwd: ROOT,
  encoding: 'utf8',
})
if (versionCheck.status !== 0) {
  note(`version: ${(versionCheck.stderr || versionCheck.stdout).trim().replace(/\n/g, '; ')}`)
}

// 13. Memory & performance lifecycle guardrails (/baili-fix strict permanent gates).
const viewContainer = read('frontend/src/components/baili-desk/ViewContainer.vue')
if (!/touchWeightedTabCache/.test(viewContainer) || !/evictIdleTabs/.test(viewContainer)) {
  note('memory: ViewContainer.vue must enforce weighted KeepAlive budget (touchWeightedTabCache) and idle TTL hibernation (evictIdleTabs)')
}
const echartVue = read('frontend/src/components/baili-desk/EChart.vue')
if (!/useTabActive/.test(echartVue) || !/\.dispose\(\)/.test(echartVue)) {
  note('memory: EChart.vue must use useTabActive and dispose() charts on deactivation')
}
function walkVueFiles(dir) {
  const out = []
  for (const ent of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, ent.name)
    if (ent.isDirectory()) out.push(...walkVueFiles(full))
    else if (ent.name.endsWith('.vue')) out.push(full)
  }
  return out
}
for (const file of walkVueFiles(join(ROOT, 'frontend/src'))) {
  const src = readFileSync(file, 'utf8')
  for (const m of src.matchAll(/<el-(drawer|dialog)\b[^>]*>/g)) {
    const tag = m[0]
    const rel = file.slice(ROOT.length + 1).replace(/\\/g, '/')
    if (/:destroy-on-close\s*=\s*["']false["']/.test(tag)) {
      note(`memory: ${rel} forbids :destroy-on-close="false" on <el-${m[1]}>`)
    } else if (!/\bdestroy-on-close\b/.test(tag)) {
      note(`memory: ${rel} <el-${m[1]}> must specify destroy-on-close`)
    }
  }
}
const storeGo = read('internal/store/store.go')
const storeGoCode = storeGo.replace(/\/\/.*$/gm, '')
if (/SetMaxOpenConns\(\s*1\s*\)/.test(storeGoCode)) {
  note('db: internal/store/store.go must NEVER call SetMaxOpenConns(1) (causes nested-rows self-deadlock)')
}
if (!/SetConnMaxIdleTime\(/.test(storeGo) || !/cache_size\(/.test(storeGo)) {
  note('db: internal/store/store.go must configure SetConnMaxIdleTime and cache_size pragma')
}
const playerBarVue = read('frontend/src/components/PlayerBar.vue')
const playerMounted = playerBarVue.match(/onMounted\(\(\) => \{[\s\S]*?\n\}\)/)
if (playerMounted && /dlnaTimer\s*=\s*setInterval/.test(playerMounted[0])) {
  note('memory: PlayerBar.vue must not unconditionally start dlnaTimer in onMounted (gate on player.dlnaCasting)')
}
const healthSvcGo = read('internal/health/service.go')
if (!/s\.statsDirty/.test(healthSvcGo) || !/s\.cachedToday/.test(healthSvcGo)) {
  note('perf: internal/health/service.go must cache SQLite stats (statsDirty / cachedToday) instead of querying every 1s tick')
}
const cliGo = read('internal/cli/cli.go')
if (!/WebviewGpuIsDisabled/.test(cliGo)) {
  note('memory: internal/cli/cli.go must configure WebviewGpuIsDisabled on Windows options')
}
const memLimitMatch = cliGo.match(/debug\.SetMemoryLimit\(\s*(\d+)\s*<<\s*20\s*\)/)
if (!memLimitMatch || Number(memLimitMatch[1]) > 32) {
  note('memory: internal/cli/cli.go must set debug.SetMemoryLimit(<= 32 << 20)')
}
if (!/\.width\s*=\s*0/.test(echartVue) || !/\.height\s*=\s*0/.test(echartVue)) {
  note('memory: EChart.vue must zero canvas dimensions (width = 0 / height = 0) before dispose()')
}
for (const rel of [
  'frontend/src/api/todo.ts',
  'frontend/src/api/game.ts',
  'frontend/src/api/checkin.ts',
  'frontend/src/api/countdown.ts',
  'frontend/src/api/backend.ts',
  'frontend/src/stores/app.ts',
]) {
  const src = read(rel)
  if (/^\s*import\s+[\s\S]*?from\s+['"]@\/api\/preview/m.test(src)) {
    note(`memory: ${rel} must not statically import @/api/preview* (use dynamic import)`)
  }
}
const homeVue = read('frontend/src/views/HomeView.vue')
if (/^\s*import\s+EChart\s+from\b/m.test(homeVue) || !/defineAsyncComponent/.test(homeVue)) {
  note('memory: HomeView.vue must lazy-load EChart.vue via defineAsyncComponent')
}
if (!/<audio\b[^>]*\bv-if="player\.audioActive"/s.test(playerBarVue)) {
  note('memory: PlayerBar.vue must lazy-mount <audio> gated by v-if="player.audioActive"')
}

// 14. Brand & About identity anti-regression guardrails (/baili-fix strict permanent gates).
const aboutVue = read('frontend/src/views/AboutView.vue')
if (
  !/const\s+OFFICIAL_SITE_URL\s*=\s*'https:\/\/desk\.bailicode\.com'/.test(aboutVue) ||
  !/const\s+OFFICIAL_SITE_LABEL\s*=\s*new URL\(OFFICIAL_SITE_URL\)\.host/.test(aboutVue) ||
  !/const\s+REPO_URL\s*=\s*WORKBENCH_REPO_URL/.test(aboutVue)
) {
  note('brand: AboutView.vue must define canonical OFFICIAL_SITE_URL / OFFICIAL_SITE_LABEL / REPO_URL single-source constants')
}
const aboutTemplate = aboutVue.slice(aboutVue.indexOf('<template>'))
if (/desk\.bailicode\.com|7778880\.xyz/.test(aboutTemplate)) {
  note('brand: AboutView.vue template must render {{ OFFICIAL_SITE_LABEL }} instead of hardcoding domain')
}
const aboutLocale = read('frontend/src/i18n/locales/about.ts')
for (const banned of ['hi@bailicode.com', 'AUTHOR_EMAIL', 'AUTHOR_NAME', 'AUTHOR_HANDLE', '百里觅码', 'Baili Mima']) {
  if (aboutVue.includes(banned)) {
    note(`brand: AboutView.vue must keep developer info minimized (forbidden token '${banned}')`)
  }
  if (aboutLocale.includes(banned)) {
    note(`brand: frontend/src/i18n/locales/about.ts must keep developer info minimized (forbidden token '${banned}')`)
  }
}
const settingsLocale = read('frontend/src/i18n/locales/settings.ts')
if (
  !/'zh-CN':\s*'您的个人工作空间，完全本地。'/.test(settingsLocale) ||
  !/en:\s*'Your Personal Workspace, Entirely Local\.'/.test(settingsLocale)
) {
  note('brand: frontend/src/i18n/locales/settings.ts about.tagline must match canonical zh-CN/en copy')
}
const darwinPlist = read('build/darwin/Info.plist')
const autostartGo = read('internal/autostart/autostart.go')
if (!/<string>com\.bailicode\.desk<\/string>/.test(darwinPlist) || !/MacLabel\s*=\s*"com\.bailicode\.desk"/.test(autostartGo)) {
  note('brand: build/darwin/Info.plist and internal/autostart/autostart.go must use com.bailicode.desk')
}
const brandTextExts = new Set(['.ts', '.js', '.mjs', '.mts', '.vue', '.go', '.html', '.svg', '.css', '.md', '.yml', '.yaml', '.json', '.iss', '.plist', '.sh', '.ps1', '.cmd'])
function walkBrandFiles(relPath) {
  const full = join(ROOT, relPath)
  if (!existsSync(full)) return []
  const out = []
  for (const ent of readdirSync(full, { withFileTypes: true })) {
    if (ent.name === 'node_modules' || ent.name === 'dist' || ent.name === 'bin' || ent.name === 'Output') continue
    const childRel = `${relPath}/${ent.name}`.replace(/\\/g, '/')
    if (ent.isDirectory()) out.push(...walkBrandFiles(childRel))
    else if (ent.name === 'NOTICE' || ent.name === 'Makefile' || [...brandTextExts].some((ext) => ent.name.endsWith(ext))) out.push(childRel)
  }
  return out
}
const brandTargets = [
  'frontend/index.html',
  'wails.json',
  'DISCLAIMER.md',
  'NOTICE',
  'THIRD_PARTY_NOTICES.md',
  'README.md',
  'README.en.md',
  'README.ja.md',
  'Makefile',
  'main.go',
  ...walkBrandFiles('frontend/src'),
  ...walkBrandFiles('frontend/public'),
  ...walkBrandFiles('internal'),
  ...walkBrandFiles('cmd'),
  ...walkBrandFiles('build'),
  ...walkBrandFiles('.github'),
  ...walkBrandFiles('landing'),
  ...walkBrandFiles('manual'),
  ...walkBrandFiles('scripts').filter((p) => p !== 'scripts/check-conventions.mjs'),
  ...walkBrandFiles('frontend/tests'),
]
const staleBrandTokens = ['7778880.xyz', 'findhtop@163.com', 'com.yezihack.', '百里觅码工作台', '百里觅码ワークベンチ', 'yezihack']
for (const rel of brandTargets) {
  let content = read(rel)
  if (rel === 'internal/app/locale.go') content = content.replace('legacyDefaultAppTitleZh = "百里觅码工作台"', '')
  if (rel === 'internal/app/locale_test.go') content = content.replaceAll('localizedAppTitle(LocaleZhCN, "百里觅码工作台")', '').replaceAll('localizedAppTitle(LocaleEn, "百里觅码工作台")', '').replaceAll('localizedAppTitle(LocaleJa, "百里觅码工作台")', '')
  if (rel === 'frontend/src/i18n/index.ts') content = content.replace("trimmed === '百里觅码工作台'", '')
  for (const token of staleBrandTokens) {
    if (content.includes(token)) {
      note(`brand: stale token '${token}' found in ${rel}`)
    }
  }
}

// 15. BailiDesk binary, packaging, script, CI & self-updater naming parity guardrails (/baili-fix strict permanent gates).
const wailsJson = JSON.parse(read('wails.json'))
if (wailsJson.name !== 'BailiDesk' || wailsJson.outputfilename !== 'BailiDesk') {
  note(`naming: wails.json must set name and outputfilename to "BailiDesk" (got name=${wailsJson.name}, outputfilename=${wailsJson.outputfilename})`)
}
const makefile = read('Makefile')
if (!/^APP_NAME\s*:=\s*BailiDesk\s*$/m.test(makefile)) {
  note('naming: Makefile must set APP_NAME := BailiDesk')
}
const installerIss = read('build/installer.iss')
for (const req of [
  '#define MyAppName "百里工作台"',
  '#define MyAppExeName "BailiDesk.exe"',
  'OutputBaseFilename=BailiDesk-Setup-',
  'Source: "bin\\BailiDesk.exe"',
]) {
  if (!installerIss.includes(req)) note(`naming: build/installer.iss missing ${req}`)
}
const buildYml = read('.github/workflows/build.yml')
for (const req of [
  'APP_NAME: BailiDesk',
  'BailiDesk-windows-amd64',
  'BailiDesk-macos-arm64',
  'BailiDesk-linux-amd64',
  'build/bin/BailiDesk.app',
  'build/bin/BailiDesk',
  'artifacts/BailiDesk-*',
]) {
  if (!buildYml.includes(req)) note(`naming: .github/workflows/build.yml missing ${req}`)
}
for (const bad of ['bailidesk.exe', 'bailidesk.app', 'bailidesk.desktop', 'bailidesk-Setup-', 'bailidesk-windows-', 'bailidesk-macos-', 'bailidesk-linux-']) {
  if (buildYml.includes(bad)) note(`naming: .github/workflows/build.yml still contains legacy token '${bad}'`)
}
const cfPagesYml = read('.github/workflows/cf-pages.yml')
if (!cfPagesYml.includes('url: https://desk.bailicode.com') || cfPagesYml.includes('bailidesk.pages.dev')) {
  note('naming: .github/workflows/cf-pages.yml must use url: https://desk.bailicode.com (no bailidesk.pages.dev)')
}
const scriptLegacyTokens = ['bailidesk.exe', 'bailidesk.app', 'bailidesk.desktop', 'bailidesk-macos-', 'bailidesk-linux-', '/bailidesk"']
for (const rel of ['scripts/dev.ps1', 'scripts/dev.cmd', 'scripts/build.cmd', 'scripts/dev.sh', 'scripts/build.sh']) {
  const txt = read(rel)
  for (const bad of scriptLegacyTokens) {
    if (txt.includes(bad)) note(`naming: ${rel} still contains legacy token '${bad}'`)
  }
}
for (const rel of ['scripts/dev.cmd', 'scripts/build.cmd']) {
  const buf = readFileSync(join(ROOT, rel))
  for (let i = 0; i < buf.length; i++) {
    if (buf[i] > 0x7f) {
      note(`encoding: ${rel} must stay pure ASCII (non-ASCII byte 0x${buf[i].toString(16)} at offset ${i})`)
      break
    }
    if (buf[i] === 0x0a && (i === 0 || buf[i - 1] !== 0x0d)) {
      note(`encoding: ${rel} must use CRLF line endings (bare LF at offset ${i})`)
      break
    }
  }
}
for (const rel of ['scripts/dev.sh', 'scripts/build.sh']) {
  const buf = readFileSync(join(ROOT, rel))
  if (buf.includes(0x0d)) note(`encoding: ${rel} must use LF line endings (found CR byte)`)
}
{
  const psBuf = readFileSync(join(ROOT, 'scripts/dev.ps1'))
  if (psBuf.length < 3 || psBuf[0] !== 0xef || psBuf[1] !== 0xbb || psBuf[2] !== 0xbf) {
    note('encoding: scripts/dev.ps1 must stay UTF-8 with BOM')
  }
}
const selfUpdateGh = read('internal/selfupdate/github.go')
for (const req of [
  '"BailiDesk-windows-amd64-Setup.exe"',
  '"BailiDesk-windows-arm64-Setup.exe"',
  '"BailiDesk-macos-amd64.dmg"',
  '"BailiDesk-macos-arm64.dmg"',
  '"BailiDesk-linux-amd64.tar.gz"',
  '"BailiDesk-linux-arm64.tar.gz"',
]) {
  if (!selfUpdateGh.includes(req)) note(`naming: internal/selfupdate/github.go missing asset ${req}`)
}
if (!read('internal/selfupdate/install_darwin.go').includes('"BailiDesk.app"')) {
  note('naming: internal/selfupdate/install_darwin.go must reference "BailiDesk.app"')
}
if (!read('internal/selfupdate/install_linux.go').includes('"BailiDesk"')) {
  note('naming: internal/selfupdate/install_linux.go must reference "BailiDesk"')
}
if (!/const\s+SelfProcessName\s*=\s*"BailiDesk"/.test(read('internal/app/dashboard.go'))) {
  note('naming: internal/app/dashboard.go must set SelfProcessName = "BailiDesk"')
}
const cliSrcForNaming = read('internal/cli/cli.go')
if (!/Use:\s*"BailiDesk"/.test(cliSrcForNaming) || !/ProgramName:\s*"BailiDesk"/.test(cliSrcForNaming)) {
  note('naming: internal/cli/cli.go must set Use: "BailiDesk" and ProgramName: "BailiDesk"')
}
const autostartSrc = read('internal/autostart/autostart.go')
if (!/ValueName\s*=\s*"BailiDesk"/.test(autostartSrc) || !/LinuxDesktopName\s*=\s*"BailiDesk\.desktop"/.test(autostartSrc)) {
  note('naming: internal/autostart/autostart.go must set ValueName = "BailiDesk" and LinuxDesktopName = "BailiDesk.desktop"')
}
const docNamingTargets = [
  'README.md',
  'README.en.md',
  'README.ja.md',
  'NOTICE',
  'DISCLAIMER.md',
  'THIRD_PARTY_NOTICES.md',
  'landing/index.html',
  'manual/.vitepress/config.mts',
  'frontend/src/i18n/locales/about.ts',
  ...walkBrandFiles('manual').filter((p) => p.endsWith('.md')),
]
const legacyArtifactTokens = ['bailidesk.exe', 'bailidesk.app', 'bailidesk.desktop', 'bailidesk-windows-', 'bailidesk-macos-', 'bailidesk-linux-']
for (const rel of docNamingTargets) {
  const txt = read(rel)
  if (/(?<!\.)\bbailidesk\b/.test(txt)) note(`naming: ${rel} still contains lowercase brand token 'bailidesk' (expected 'BailiDesk' or '.bailidesk')`)
  for (const bad of legacyArtifactTokens) {
    if (txt.includes(bad)) note(`naming: ${rel} still contains legacy artifact token '${bad}'`)
  }
}

// 16. Core status-bar telemetry & module-aware dashboard guardrails (/baili-fix strict permanent gates).
{
  const cliTxt = read('internal/cli/cli.go')
  for (const ctor of ['gpu.New()', 'processes.New()', 'traffic.New()']) {
    if (!cliTxt.includes(ctor)) {
      note(`telemetry: internal/cli/cli.go must always initialize ${ctor} for the bottom status bar`)
    }
  }
  const toolsBlock = cliTxt.match(/if\s+mods\.Enabled\(modules\.Tools\)\s*\{([^}]*)\}/)
  if (!toolsBlock) {
    note('telemetry: could not locate if mods.Enabled(modules.Tools) block in internal/cli/cli.go')
  } else {
    for (const ctor of ['gpu.New()', 'processes.New()', 'traffic.New()']) {
      if (toolsBlock[1].includes(ctor)) {
        note(`telemetry: internal/cli/cli.go must NOT gate ${ctor} behind modules.Tools (status bar metrics must stay visible)`)
      }
    }
  }
  const dashTxt = read('internal/app/dashboard.go')
  const getDashBody = dashTxt.match(/func\s+\(a\s+\*App\)\s+GetDashboard\(\)\s+Dashboard\s*\{([\s\S]*?)\n\}/)
  if (!getDashBody) {
    note('dashboard: could not locate GetDashboard() in internal/app/dashboard.go')
  } else {
    if (
      !/mods\.Enabled\(modules\.TrendShift\)/.test(getDashBody[1]) ||
      !/mods\.Enabled\(modules\.Tools\)/.test(getDashBody[1])
    ) {
      note('dashboard: GetDashboard() must check mods.Enabled(modules.TrendShift) and mods.Enabled(modules.Tools) before emitting warnings')
    }
  }
}

// 17. Music playlist play-button separation & release fix-ledger guardrails (/baili-fix strict permanent gates).
{
  const playlistsVue = read('frontend/src/views/MusicPlaylistsView.vue')
  if (/<span\s+class="card-play"/.test(playlistsVue)) {
    note('music: MusicPlaylistsView.vue must render .card-play as an interactive <button>, not a decorative <span>')
  }
  const playBtn = playlistsVue.match(/<button\b[^>]*class="card-play"[^>]*>/)
  if (!playBtn || !/@click\.stop="playPlaylistDirect\(playlist\)"/.test(playBtn[0])) {
    note('music: MusicPlaylistsView.vue .card-play button must bind @click.stop="playPlaylistDirect(playlist)"')
  }
  for (const req of [
    '@click="openPlaylist(playlist)"',
    '@keydown.enter.self="openPlaylist(playlist)"',
    '@keydown.space.self.prevent="openPlaylist(playlist)"',
  ]) {
    if (!playlistsVue.includes(req)) {
      note(`music: MusicPlaylistsView.vue playlist card missing ${req}`)
    }
  }

  const changelogTxt = read('CHANGELOG.md')
  const unreleasedIdx = changelogTxt.search(/^##\s+\[Unreleased\]\s*$/m)
  const firstVersionIdx = changelogTxt.search(/^##\s+\[v/m)
  if (unreleasedIdx < 0) {
    note('release: CHANGELOG.md must keep a ## [Unreleased] section for recording fixes')
  } else if (firstVersionIdx >= 0 && unreleasedIdx > firstVersionIdx) {
    note('release: CHANGELOG.md ## [Unreleased] must appear before the first versioned ## [v...] heading')
  }

  const renderNotesSrc = read('scripts/render-release-notes.mjs')
  if (!/Unreleased/.test(renderNotesSrc) || !/export\s+function\s+promoteUnreleased\b/.test(renderNotesSrc)) {
    note('release: scripts/render-release-notes.mjs must support Unreleased fallback and export promoteUnreleased')
  }

  const buildWorkflow = read('.github/workflows/build.yml')
  if (!buildWorkflow.includes('scripts/render-release-notes.mjs') || !buildWorkflow.includes('--changelog CHANGELOG.md')) {
    note('release: .github/workflows/build.yml must render release notes via scripts/render-release-notes.mjs --changelog CHANGELOG.md')
  }
}

// 18. TODO long-text input auto-wrap & global IME scroll guard (/baili-fix strict permanent gates).
{
  const todoNodeVue = read('frontend/src/components/todo/TodoNode.vue')
  if (/<input\b[^>]*class="todo-inline-input"/.test(todoNodeVue) || !/<textarea\b[^>]*class="todo-inline-input"/.test(todoNodeVue)) {
    note('todo-ui: TodoNode.vue .todo-inline-input must stay an auto-growing <textarea>, not single-line <input>')
  }
  if (/<input\b[^>]*class="todo-title-input"/.test(todoNodeVue) || !/<textarea\b[^>]*class="todo-title-input"/.test(todoNodeVue)) {
    note('todo-ui: TodoNode.vue .todo-title-input must stay an auto-growing <textarea>, not single-line <input>')
  }
  const todoComposerVue = read('frontend/src/components/todo/TodoComposer.vue')
  if (/<input\b[^>]*ref="inputEl"/.test(todoComposerVue) || !/<textarea\b[^>]*class="todo-composer-input\b/.test(todoComposerVue)) {
    note('todo-ui: TodoComposer.vue .todo-composer-input must stay an auto-growing <textarea>, not single-line <input>')
  }
  if (!/installImeInputScrollGuard\(\)/.test(mainTs)) {
    note('todo-ui: frontend/src/main.ts must call installImeInputScrollGuard() to prevent Edge/Chromium IME last-char clipping')
  }
}

// 19. Health popconfirm delete, nav expand preservation & notes rich-copy guardrails (/baili-fix strict permanent gates).
{
  const healthVue = read('frontend/src/views/HealthOverviewView.vue')
  if (
    !/\bElPopconfirm\b/.test(healthVue) ||
    !/<el-popconfirm[\s\S]*?@confirm="deleteTaskConfirmed\(taskForm\)"/.test(healthVue) ||
    /confirmDeleteTask/.test(healthVue)
  ) {
    note('health-ui: HealthOverviewView.vue must use <el-popconfirm> for deleting custom tasks (no modal-on-modal confirmDeleteTask)')
  }

  const navStoreTs = read('frontend/src/stores/navigation.ts')
  const appStoreTs = read('frontend/src/stores/app.ts')
  if (!/reconcileExpandedKeys/.test(navStoreTs)) {
    note('nav: frontend/src/stores/navigation.ts must use reconcileExpandedKeys to avoid expanding collapsed groups on refresh')
  }
  const preserveCount = (appStoreTs.match(/preserveExpanded:\s*true/g) ?? []).length
  if (preserveCount < 2) {
    note('nav: frontend/src/stores/app.ts refreshBootstrap() must pass preserveExpanded: true in both preview and Wails branches')
  }

  const noteSvcGo = read('internal/note/service.go')
  const readFn = noteSvcGo.match(/func\s+\(s\s+\*Service\)\s+ReadAssetDataURL\([\s\S]*?\n\}/)
  if (!readFn || !/validAssetName\(name\)/.test(readFn[0])) {
    note('notes: internal/note/service.go ReadAssetDataURL must validate asset names via validAssetName(name)')
  }
  const notesVue = read('frontend/src/views/NotesView.vue')
  const notesSidebarVue = read('frontend/src/components/notes/NotesSidebar.vue')
  if (
    !notesVue.includes('data-note-copy-action="markdown"') ||
    !notesVue.includes('data-note-copy-action="rich"') ||
    !notesVue.includes('noteReadAssetDataURL')
  ) {
    note('notes: NotesView.vue must support copying pure Markdown and rich text with noteReadAssetDataURL embedded images')
  }
  if (!notesSidebarVue.includes('copy-markdown') || !notesSidebarVue.includes('copy-rich')) {
    note('notes: NotesSidebar.vue must expose copy-markdown and copy-rich actions')
  }
  if (/\bfetch\(/.test(notesVue) || /\bfetch\(/.test(read('frontend/src/api/backend.ts'))) {
    note('notes: Notes rich-copy must use Go bridge noteReadAssetDataURL, not browser fetch()')
  }
}

// 20. P0 security & performance permanent guardrails (/baili-fix strict gates).
{
  const htmlIdx = read('frontend/index.html')
  if (!/src=["']\.\/boot-theme\.js["']/.test(htmlIdx) || /<script(?![^>]*\bsrc=)[^>]*>/i.test(htmlIdx)) {
    note('security: frontend/index.html must load ./boot-theme.js externally with no inline <script> (CSP script-src \'self\')')
  }
  for (const rel of [
    'frontend/src/components/stock/StockSectorsTab.vue',
    'frontend/src/components/stock/StockBarometerTab.vue',
    'frontend/src/views/ProcessMonitorView.vue',
  ]) {
    if (!/import\s*\{[^}]*\bescapeHtml\b[^}]*\}\s*from\s*['"]@\/utils\/html['"]/.test(read(rel))) {
      note(`security: ${rel} must import escapeHtml from '@/utils/html' to sanitize ECharts HTML tooltips`)
    }
  }
  for (const rel of [
    'frontend/src/components/stock/StockAIPanel.vue',
    'frontend/src/components/stock/StockNewsTab.vue',
    'frontend/src/views/InvestLedgerView.vue',
  ]) {
    const src = read(rel)
    if (!/createSafeMarkdown\(/.test(src) || /new\s+MarkdownIt\(/.test(src)) {
      note(`security: ${rel} must use createSafeMarkdown() instead of raw new MarkdownIt()`)
    }
  }
  for (const rel of [
    'frontend/src/components/stock/StockAIPanel.vue',
    'frontend/src/components/stock/StockNewsTab.vue',
    'frontend/src/views/InvestLedgerView.vue',
    'frontend/src/views/NotesView.vue',
  ]) {
    const src = read(rel)
    for (const m of src.matchAll(/<[a-z0-9-]+\b[^>]*\bv-html=[^>]*>/gis)) {
      if (!/@click=/.test(m[0])) {
        note(`security: ${rel} has a v-html element without a fail-closed @click link interceptor: ${m[0].slice(0, 80)}`)
      }
    }
  }
  const nvmlWin = read('internal/gpu/nvml_windows.go')
  if (!/windows\.NewLazySystemDLL\("nvml\.dll"\)/.test(nvmlWin) || /NewLazyDLL\("nvml\.dll"\)/.test(nvmlWin)) {
    note('security: internal/gpu/nvml_windows.go must load bare "nvml.dll" with NewLazySystemDLL (no DLL search-order hijacking)')
  }
  const proxyGo = read('internal/music/streamproxy/proxy.go')
  if (!/net\.Listen\("tcp",\s*"127\.0\.0\.1:0"\)/.test(proxyGo) || /net\.Listen\("tcp",\s*":0"\)/.test(proxyGo)) {
    note('security: internal/music/streamproxy/proxy.go must bind default listener strictly to 127.0.0.1:0')
  }
  const iss = read('build/installer.iss')
  if (/profile=any/i.test(iss)) {
    note('security: build/installer.iss must not create firewall rules with profile=any (use profile=private)')
  }
  const aiGo = read('internal/ai/ai.go')
  if (/\?key=/.test(aiGo) || !/io\.LimitReader\(/.test(aiGo) || !/http\.ErrUseLastResponse/.test(aiGo)) {
    note('security: internal/ai/ai.go must not pass ?key= in URLs, must block redirects (ErrUseLastResponse), and must use io.LimitReader')
  }
  const selfUpdApp = read('internal/app/selfupdate.go')
  if (/selfupdate\.Download\([^)]*selfupdate\.NewClient\(\)\.HTTP/.test(selfUpdApp)) {
    note('perf: internal/app/selfupdate.go must not pass the 15s metadata client to selfupdate.Download')
  }
  const memApp = read('internal/app/memory.go')
  if (!/a\.isWindowVisible\(\)/.test(memApp)) {
    note('perf: internal/app/memory.go must gate working-set trimming behind a.isWindowVisible()')
  }
}

// 21. P1 security & performance permanent guardrails (/baili-fix strict gates).
{
  for (const rel of ['internal/selfupdate/download.go', 'internal/selfupdate/github.go']) {
    if (!/validateUpdateURL\(/.test(read(rel))) {
      note(`security: ${rel} must enforce validateUpdateURL (HTTPS + GitHub host pinning)`)
    }
  }
  const appSelfUpd = read('internal/app/selfupdate.go')
  if (!/VerifyFileWithHash\(status\.DownloadPath,\s*verifiedHash\)/.test(appSelfUpd) || !/os\.Remove\(/.test(appSelfUpd)) {
    note('security: internal/app/selfupdate.go must re-verify SHA256 before Install and remove tampered files')
  }
  const dlnaGo = read('internal/music/dlna/dlna.go')
  if (!/http\.ErrUseLastResponse/.test(dlnaGo) || !/isPrivateLANIP\(/.test(dlnaGo)) {
    note('security: internal/music/dlna/dlna.go must block redirects (ErrUseLastResponse) and enforce isPrivateLANIP')
  }
  const dlnaDisc = read('internal/music/dlna/discover.go')
  if (!/ReadFromUDP\(/.test(dlnaDisc) || !/maxSSDPLocations/.test(dlnaDisc)) {
    note('security: internal/music/dlna/discover.go must capture SSDP sender IP and cap maxSSDPLocations')
  }
  const healthStorage = read('internal/health/storage.go')
  if (!/ResolveManagedAssetPath\(/.test(healthStorage) || /os\.Open\(bgPath\)/.test(healthStorage)) {
    note('security: internal/health/storage.go must serve only ResolveManagedAssetPath files')
  }
  const appBackup = read('internal/app/backup.go')
  if (!/isAllowedRestoreZipPath\(/.test(appBackup)) {
    note('security: internal/app/backup.go must enforce isAllowedRestoreZipPath in BackupStageRestore')
  }
  const restoreGo = read('internal/backup/restore.go')
  if (!/maxZipEntries/.test(restoreGo) || !/maxZipTotalBytes/.test(restoreGo)) {
    note('security: internal/backup/restore.go must enforce maxZipEntries and maxZipTotalBytes')
  }
  const cliGo = read('internal/cli/cli.go')
  if (!/store\.NewLocalKeyProvider\(/.test(cliGo)) {
    note('security: internal/cli/cli.go must pass store.NewLocalKeyProvider to store.Open')
  }
  const appGo = read('internal/app/app.go')
  if (!/maskAISettingsForIPC\(/.test(appGo)) {
    note('security: internal/app/app.go must mask AI API keys via maskAISettingsForIPC in GetSettings')
  }
  const verifyYml = read('.github/workflows/verify.yml')
  if (!/permissions:\s*\r?\n\s*contents:\s*read/.test(verifyYml)) {
    note('security: .github/workflows/verify.yml must set top-level permissions: contents: read')
  }
  const buildYmlP1 = read('.github/workflows/build.yml')
  if (!/^permissions:\s*\r?\n\s*contents:\s*read/m.test(buildYmlP1)) {
    note('security: .github/workflows/build.yml must set top-level permissions: contents: read')
  }
  if (/raw\.githubusercontent\.com\/jrsoftware\/issrc\/main\//.test(buildYmlP1)) {
    note('security: .github/workflows/build.yml must pin ChineseSimplified.isl to a commit SHA and verify SHA256')
  }
  if (!/\/DMyAppArch=/.test(buildYmlP1)) {
    note('security: .github/workflows/build.yml must pass /DMyAppArch= to iscc')
  }
  const issP1 = read('build/installer.iss')
  if (!/ArchitecturesAllowed=/.test(issP1) || !/ArchitecturesInstallIn64BitMode=/.test(issP1)) {
    note('security: build/installer.iss must declare ArchitecturesAllowed and ArchitecturesInstallIn64BitMode')
  }
  const storeGoP1 = read('internal/store/store.go')
  if (!/synchronous\(NORMAL\)/.test(storeGoP1) || !/temp_store\(MEMORY\)/.test(storeGoP1)) {
    note('perf: internal/store/store.go must configure synchronous(NORMAL) and temp_store(MEMORY)')
  }
  const resBarGo = read('internal/app/resource_bar.go')
  if (!/\.SampleSummary\(/.test(resBarGo)) {
    note('perf: internal/app/resource_bar.go must use O(1) SampleSummary on summary-only ticks')
  }
  const winApiGo = read('internal/winui/windows_api_windows.go')
  if (!/trayOldProc\s+atomic\.Uintptr/.test(winApiGo)) {
    note('perf: internal/winui/windows_api_windows.go must store trayOldProc in atomic.Uintptr')
  }
  const lyricsVue = read('frontend/src/components/WordLyrics.vue')
  if (!/useTabActive/.test(lyricsVue) || !/shallowRef/.test(lyricsVue) || !/v-memo=/.test(lyricsVue)) {
    note('perf: frontend/src/components/WordLyrics.vue must use useTabActive, shallowRef, and v-memo')
  }
  const notesVue = read('frontend/src/views/NotesView.vue')
  if (!/viewMode\.value === 'edit'/.test(notesVue) || !/bytesToBase64/.test(notesVue)) {
    note('perf: frontend/src/views/NotesView.vue must skip preview in edit mode and use bytesToBase64')
  }
  const wbSearchGo = read('internal/app/workbench_search.go')
  if (!/\.SearchHoldings\(/.test(wbSearchGo) || /a\.ledger\.Overview\(/.test(wbSearchGo)) {
    note('perf: internal/app/workbench_search.go must call SearchHoldings instead of Overview()')
  }
}

// 22. Stage 1 (P0) memory & idle-CPU permanent guardrails (/baili-fix strict gates: A1 + B1).
{
  // Go NVML isolation & dashboard cold-boot gates.
  const collectWinGo = read('internal/gpu/collect_windows.go')
  const devicesFn = collectWinGo.match(/func\s+\(c\s+\*windowsCollector\)\s+Devices\(\)[\s\S]*?\n\}/)
  if (!devicesFn || !/registryPrimaryGPU\(\)/.test(devicesFn[0]) || /c\.nv\.refresh\(/.test(devicesFn[0])) {
    note('memory: internal/gpu/collect_windows.go Devices() must read registryPrimaryGPU() and never call c.nv.refresh()')
  }
  const msgFn = collectWinGo.match(/func\s+\(c\s+\*windowsCollector\)\s+Message\(\)[\s\S]*?\n\}/)
  if (!msgFn || /c\.nv\.available\(/.test(msgFn[0])) {
    note('memory: internal/gpu/collect_windows.go Message() must never call c.nv.available() (prevents hidden boot NVML init)')
  }
  const cliTxt22 = read('internal/cli/cli.go')
  const workerIdx = cliTxt22.indexOf('gpu.RunNVMLSensorWorker()')
  const markIdx = cliTxt22.indexOf('logging.MarkStartup()')
  const siIdx = cliTxt22.indexOf('singleinstance.Acquire()')
  if (workerIdx < 0 || markIdx < 0 || siIdx < 0 || workerIdx > markIdx || workerIdx > siIdx) {
    note('memory: internal/cli/cli.go must dispatch "_nvml-sensor" -> gpu.RunNVMLSensorWorker() before MarkStartup() and singleinstance.Acquire()')
  }
  const dashGo = read('internal/app/dashboard.go')
  const dashGpuFn = dashGo.match(/func\s+\(a\s+\*App\)\s+dashboardGPU\([\s\S]*?\n\}/)
  if (!dashGpuFn || !/NeedSensors:\s*false/.test(dashGpuFn[0])) {
    note('memory: internal/app/dashboard.go dashboardGPU() must pass NeedSensors: false')
  }
  const getDashFn22 = dashGo.match(/func\s+\(a\s+\*App\)\s+GetDashboard\(\)[\s\S]*?\n\}/)
  if (!getDashFn22 || /a\.processSnapshot\(/.test(getDashFn22[0]) || !/\.LastSnapshot\(\)/.test(getDashFn22[0])) {
    note('memory: internal/app/dashboard.go GetDashboard() must only read LastSnapshot(), never trigger full process enumeration')
  }
  const memGo22 = read('internal/app/memory.go')
  const notifyFn22 = memGo22.match(/func\s+\(a\s+\*App\)\s+NotifyWindowVisible\([\s\S]*?\n\}/)
  if (!notifyFn22 || !/a\.RecycleRenderer\("sleep"/.test(notifyFn22[0])) {
    note('memory: internal/app/memory.go NotifyWindowVisible() must drive RecycleRenderer("sleep") from Go (Wails v2 SW_HIDE skips visibilitychange)')
  }

  // Frontend static boot, idle-CPU & AudioService gates.
  for (const rel of walkBrandFiles('frontend/src/api').filter((p) => /\.(ts|js)$/.test(p))) {
    const src = read(rel)
    for (const m of src.matchAll(/^\s*import\s+([\s\S]*?)\s+from\s+['"]([^'"]+)['"]/gm)) {
      const clause = m[1].trim()
      const spec = m[2]
      if (spec.includes('wailsjs/go/models') && !/^type\b/.test(clause)) {
        note(`memory: ${rel} must use "import type" only for wailsjs/go/models (prevents 124KB runtime bloat)`)
      }
    }
  }
  const cdFmt = read('frontend/src/utils/countdown-format.ts')
  if (/from\s+['"]@\/utils\/countdown-rules['"]/.test(cdFmt) || !/from\s+['"]@\/utils\/lunar-names['"]/.test(cdFmt)) {
    note('memory: frontend/src/utils/countdown-format.ts must import lunar names from zero-dep @/utils/lunar-names')
  }
  const homeVue22 = read('frontend/src/views/HomeView.vue')
  if (!/chartsEntered/.test(homeVue22) || !/IntersectionObserver/.test(homeVue22)) {
    note('memory: frontend/src/views/HomeView.vue must gate <EChart> behind IntersectionObserver (chartsEntered)')
  }
  if (!/lunarDateZh/.test(homeVue22)) {
    note('memory: frontend/src/views/HomeView.vue must consume server-provided lunarDateZh instead of eager lunar-javascript')
  }
  if (/\.live-dot\[data-state='(?:live|error)'\]\s*\{[^}]*animation\s*:[^}]*infinite/s.test(homeVue22)) {
    note('cpu: frontend/src/views/HomeView.vue must not run infinite 60fps CSS animations on .live-dot')
  }
  const healthSound = read('frontend/src/utils/health-sound.ts')
  if (!/\.close\(\)/.test(healthSound)) {
    note('memory: frontend/src/utils/health-sound.ts must auto-close AudioContext after playback')
  }
  const mainLayout22 = read('frontend/src/layouts/MainLayout.vue')
  if (/^\s*import\s+(CommandPalette|HealthLockOverlay)\s+from\b/m.test(mainLayout22)) {
    note('memory: frontend/src/layouts/MainLayout.vue must lazy-load CommandPalette and HealthLockOverlay via defineAsyncComponent')
  }

  // Production build-artifact boot closure gate (runs whenever internal/web/dist/index.html exists).
  const distIndexPath = join(ROOT, 'internal/web/dist/index.html')
  if (existsSync(distIndexPath)) {
    const distHtml = readFileSync(distIndexPath, 'utf8')
    const bootRefs = new Set()
    for (const m of distHtml.matchAll(/(?:src|href)=["']\.?\/?assets\/([^"']+\.js)["']/g)) {
      bootRefs.add(m[1])
    }
    const assetsDir = join(ROOT, 'internal/web/dist/assets')
    const queue = [...bootRefs]
    if (existsSync(assetsDir)) {
      for (const name of readdirSync(assetsDir)) {
        if (/^HomeView-[^/]+\.js$/.test(name) && !bootRefs.has(name)) {
          bootRefs.add(name)
          queue.push(name)
        }
      }
      while (queue.length > 0) {
        const cur = queue.pop()
        const curPath = join(assetsDir, cur)
        if (!existsSync(curPath)) continue
        const js = readFileSync(curPath, 'utf8')
        // Inspect static ES imports only (dynamic import('./chunk.js') is allowed for lazy chunks).
        for (const m of js.matchAll(/\bimport\s*(?:[\s\S]*?\s+from\s*)?["']\.\/([^"']+\.js)["']/g)) {
          const dep = m[1]
          if (!bootRefs.has(dep)) {
            bootRefs.add(dep)
            queue.push(dep)
          }
        }
      }
    }
    for (const chunk of bootRefs) {
      if (/^(echarts|lunar|models)-/.test(chunk)) {
        note(`memory: cold-boot bundle closure must NOT include ${chunk} (found via index.html / HomeView static imports)`)
      }
    }
  }
}

// 23. First-launch sidebar default: collapsed across Go config, preview and frontend store.
{
  const goCfg = read('internal/config/config.go')
  if (!/SidebarCollapsed:\s*true\b/.test(goCfg)) {
    note('sidebar: internal/config/config.go Default().UI.SidebarCollapsed must be true (collapsed on first launch)')
  }
  const exampleYaml = read('internal/config/config.example.yaml')
  if (!/^\s*sidebarCollapsed:\s*true\s*$/m.test(exampleYaml)) {
    note('sidebar: internal/config/config.example.yaml ui.sidebarCollapsed must be true')
  }
  const sidebarDefault = 'frontend/src/utils/sidebar-default.js'
  if (!/DEFAULT_SIDEBAR_COLLAPSED\s*=\s*true\b/.test(read(sidebarDefault))) {
    note('sidebar: frontend/src/utils/sidebar-default.js DEFAULT_SIDEBAR_COLLAPSED must be true')
  }
  const appTs = read('frontend/src/stores/app.ts')
  if (!appTs.includes("from '@/utils/sidebar-default'") || !/resolveSidebarCollapsed\(/.test(appTs)) {
    note('sidebar: frontend/src/stores/app.ts must use resolveSidebarCollapsed from @/utils/sidebar-default')
  }
  if (!/sidebarCollapsed:\s*true\b/.test(read('frontend/src/api/preview.ts'))) {
    note('sidebar: frontend/src/api/preview.ts PREVIEW_BOOTSTRAP.preferences.sidebarCollapsed must be true')
  }
}

if (errors.length) {
  console.error(`check-conventions: ${errors.length} violation(s)`)
  for (const e of errors) console.error(`  - ${e}`)
  process.exit(1)
}
console.log(`check-conventions: OK (${adrs.length} ADRs, ${Object.keys(goStages).length} check-in stages checked)`)
