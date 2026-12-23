import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

test('HomeView places TODO and AI News side-by-side above NowPlayingCard for first-screen visibility', () => {
  const src = readSrc('src/views/HomeView.vue')
  const tplMatch = src.match(/<template>([\s\S]*?)<\/template>/)
  assert.ok(tplMatch, 'HomeView.vue must contain a <template> block')
  const tpl = tplMatch[1]

  const poemIdx = tpl.indexOf('<PoemCard')
  const todoIdx = tpl.indexOf('<DashboardTodoCard')
  const newsIdx = tpl.indexOf('<DashboardAINewsCard')
  const musicIdx = tpl.indexOf('<NowPlayingCard')
  const stockIdx = tpl.indexOf('<DashboardStockCard')

  assert.ok(poemIdx >= 0 && todoIdx >= 0 && newsIdx >= 0 && musicIdx >= 0, 'all core dashboard cards must exist')
  assert.ok(poemIdx < todoIdx, 'PoemCard must appear before DashboardTodoCard')
  assert.ok(todoIdx < musicIdx, 'DashboardTodoCard must appear before NowPlayingCard to stay above the fold')
  assert.ok(newsIdx < musicIdx, 'DashboardAINewsCard must appear before NowPlayingCard to stay above the fold')
  assert.ok(musicIdx < stockIdx, 'NowPlayingCard must appear before DashboardStockCard')

  assert.match(
    tpl,
    /<section[^>]*lg:grid-cols-2[^>]*>\s*<DashboardTodoCard\s*\/>\s*<DashboardAINewsCard\s*\/>\s*<\/section>/,
    'DashboardTodoCard and DashboardAINewsCard must share a side-by-side 2-column first-screen row',
  )
})

test('PoemCard defaults to collapsed classic excerpt and expands full poem on demand', () => {
  const src = readSrc('src/components/baili-desk/PoemCard.vue')
  assert.match(src, /import\s+\{\s*selectPoemExcerpt\s*\}\s+from\s+['"]@\/utils\/poem-excerpt['"]/)
  assert.match(src, /const\s+expanded\s*=\s*ref\(false\)/, 'PoemCard must default to collapsed state')
  assert.match(src, /expanded\.value\s*=\s*false/, 'PoemCard must collapse when loading a new poem')
  const localeSrc = readSrc('src/i18n/locales/dashboard.ts')
  assert.match(src, /poem\.expandBtn|展开全诗/, 'PoemCard must provide an explicit expand button for reading the full poem')
  assert.match(src, /poem\.collapseBtn|收起全诗/, 'PoemCard must provide a collapse button once expanded')
  assert.match(localeSrc, /展开全诗/, 'dashboard i18n must define expand label')
  assert.match(localeSrc, /收起全诗/, 'dashboard i18n must define collapse label')
})

test('First-screen TODO and AI News lists enforce bounded max-height budgets', () => {
  const todoSrc = readSrc('src/components/baili-desk/DashboardTodoCard.vue')
  const todoMax = todoSrc.match(/\.dash-list\s*\{[^}]*max-height:\s*(\d+)px/)
  assert.ok(todoMax && Number(todoMax[1]) <= 220, 'DashboardTodoCard .dash-list max-height must stay <= 220px')

  const newsSrc = readSrc('src/components/baili-desk/DashboardAINewsCard.vue')
  const newsMax = newsSrc.match(/\.dash-list\s*\{[^}]*max-height:\s*(\d+)px/)
  assert.ok(newsMax && Number(newsMax[1]) <= 200, 'DashboardAINewsCard .dash-list max-height must stay <= 200px')
})

test('HomeView gates dashboard cards, trend charts, and runtime tiles on module visibility', () => {
  const src = readSrc('src/views/HomeView.vue')
  for (const [name, viewKey] of [
    ['showTodoCard', 'todo'],
    ['showCheckinCard', 'todo-checkin'],
    ['showMusicCard', 'music-discover'],
    ['showTrendSection', 'trend-daily'],
    ['showToolsSection', 'system-ports'],
  ]) {
    assert.match(
      src,
      new RegExp(`const\\s+${name}\\s*=\\s*computed\\([\\s\\S]*?findByViewKey\\('${viewKey}'\\)`),
      `HomeView.vue must define ${name} backed by navStore.findByViewKey('${viewKey}')`,
    )
  }
  assert.match(
    src,
    /v-if="showTrendSection\s*&&\s*pulseMeta"/,
    'HomeView.vue must gate trend snapshot freshness on showTrendSection',
  )
  assert.match(
    src,
    /appStore\.modulesRevision/,
    'HomeView.vue must watch appStore.modulesRevision to refresh on module toggle',
  )
})

test('MainLayout and AppStatusBar gate music controls and traffic hint on module visibility', () => {
  const mainSrc = readSrc('src/layouts/MainLayout.vue')
  assert.match(
    mainSrc,
    /const\s+showMusicModule\s*=\s*computed\([\s\S]*?findByViewKey\('music-discover'\)/,
    'MainLayout.vue must gate music shell on music-discover',
  )
  assert.match(
    mainSrc,
    /<template\s+v-if="showMusicModule">\s*<PlayerBar\b/,
    'MainLayout.vue must wrap <PlayerBar> with v-if="showMusicModule"',
  )

  const barSrc = readSrc('src/components/layout/AppStatusBar.vue')
  assert.match(
    barSrc,
    /const\s+showMusicControls\s*=\s*computed\([\s\S]*?findByViewKey\('music-discover'\)/,
    'AppStatusBar.vue must gate music controls on music-discover',
  )
  assert.match(
    barSrc,
    /if\s*\(\s*navStore\.findByViewKey\('system-traffic'\)\s*\)\s*\{\s*lines\.push\(t\('statusBar\.openTraffic'\)\)/,
    'AppStatusBar.vue must gate statusBar.openTraffic hint on system-traffic',
  )
})
