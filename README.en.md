<div align="center">

<p>
  <img src="./assets/readme/hero.en.svg" width="100%" alt="Baili Workbench BailiDesk — Local-first, pluggable cross-platform desktop workbench" />
</p>

<p>
  <strong><a href="https://github.com/bailicode/baili-desk/releases">Download</a></strong> ·
  <strong><a href="https://desk.bailicode.com">Website</a></strong> ·
  <strong><a href="https://desk-docs.bailicode.com/en/">Online Manual</a></strong> ·
  <strong><a href="https://github.com/bailicode/baili-desk/issues">Issues</a></strong>
</p>

<p>
  <a href="https://github.com/bailicode/baili-desk/stargazers"><img src="https://img.shields.io/github/stars/bailicode/baili-desk?style=flat-square&logo=github" alt="GitHub Stars" /></a>
  <a href="https://github.com/bailicode/baili-desk/actions/workflows/verify.yml"><img src="https://img.shields.io/github/actions/workflow/status/bailicode/baili-desk/verify.yml?style=flat-square&label=CI" alt="Verify" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-Apache--2.0-F0A32A?style=flat-square" alt="License: Apache-2.0" /></a>
  &nbsp;&nbsp;
  <a href="./README.md">简体中文</a> · <strong>English</strong> · <a href="./README.ja.md">日本語</a>
</p>

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/english-v2_compressed.gif" />
  <source media="(prefers-color-scheme: light)" srcset="./assets/readme/english-v2_compressed.gif" />
  <img src="./manual/public/images/en/home-dashboard.webp" alt="Baili Workbench home dashboard real-app screenshot" width="100%" />
</picture>

<p><sub>Automatically adapts to GitHub dark/light preview · In-app Dark / Light / Sunrise-Sunset auto theme switching</sub></p>

</div>

---

## Why BailiDesk?

Instead of juggling 30 browser tabs and a pile of separate desktop clients that each charge monthly subscriptions and idle with hundreds of MB of RAM, **Baili Workbench (BailiDesk)** uses **Go + Wails v2 + Vue 3** to consolidate your daily tools into one native desktop workbench — with data that stays solely on your machine.

| Dimension | Scattered Tools / Browser Tabs | Traditional Electron Apps | **Baili Workbench · BailiDesk** |
| :--- | :--- | :--- | :--- |
| **Runtime** | Multi-tab memory bloat | Bundled full Chromium engine | **Native system WebView + single Go binary** |
| **Data & Privacy** | Spread across clouds, forced sign-up | Mostly tied to account sync | **100% local-first**, single workbench DB in `~/.bailidesk/` |
| **Bloat Control** | More tools mean more context switches | Everything loads; cannot trim | **8 pluggable business modules** — hide now, unload Go services on restart ([ADR-0009](./docs/adr/0009-pluggable-modules.md)) |
| **Cross-Tool Flow** | Manual copy-paste of links | Siloed apps rarely connect | **`Ctrl+K` global hub**, one-click news / Board repo to Note or TODO |
| **Cost & Backup** | Multiple monthly subscriptions | Restricted free tiers | **Free & Apache-2.0 open source**, built-in live hot backups |

> Online user manual: [https://desk-docs.bailicode.com/en/](https://desk-docs.bailicode.com/en/) (full module guides, shortcut cheat sheet and high-resolution real-app screenshots; accessible directly from the Status Bar, `Ctrl+K` Command Palette and "About" page).

---

## Real-App Showcase

> Every screenshot is captured from the live running client. Click any module title to jump straight to its online manual page.

<table>
  <tr>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/en/modules/dashboard">Global Command Palette (Ctrl+K)</a></b><br />
      <sub>Jump between pages, create Notes and TODOs, and search across Notes / TODOs / Favorites / AI News / holdings.</sub><br /><br />
      <img src="./manual/public/images/en/command-palette.webp" alt="Global Command Palette" />
    </td>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/en/modules/ai-news">AI News &amp; Quota Reset Monitoring</a></b><br />
      <sub>Connects directly to AIHOT editor's picks, Top 10 hot-event timelines, daily/weekly/monthly reports and AI coding quota alerts.</sub><br /><br />
      <img src="./manual/public/images/en/ainews-hot.webp" alt="AI News hot events" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/en/modules/github-trends">GitHub Boards &amp; Repo Atlas</a></b><br />
      <sub>Built-in collector for TrendShift's 6 periodic Boards, historical rank deltas, multi-model AI summaries, Repo Atlas and Favorites.</sub><br /><br />
      <img src="./manual/public/images/en/trend-atlas.webp" alt="GitHub Repo Atlas" />
    </td>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/en/modules/todo">TODO, Check-ins, Countdowns &amp; Cultivation</a></b><br />
      <sub>List/board/tree tasks, focus timer, solar/lunar Countdowns, habit heatmaps, Spirit Stone &amp; Cultivation Ledger and Badge Wall.</sub><br /><br />
      <img src="./manual/public/images/en/todo-board.webp" alt="TODO Board" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/en/modules/notes">Freeform Markdown Notes</a></b><br />
      <sub>Live preview, automatic TOC, full-text Tag search, isolated local Note Asset storage and one-click conversion from news and Boards.</sub><br /><br />
      <img src="./manual/public/images/en/notes-editor.webp" alt="Markdown Notes editor" />
    </td>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/en/modules/investment">Investment Management &amp; Stock Research Desk</a></b><br />
      <sub>Cross-platform holdings &amp; NAV snapshots, Market Barometer, sector heatmap, stock screener and AI research records with return tracking.</sub><br /><br />
      <img src="./manual/public/images/en/stock-detail.webp" alt="Stock Research Desk" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/en/modules/health">Health Management &amp; Multi-Screen Forced Breaks</a></b><br />
      <sub>Staggered sedentary/hydration/eye-care schedules, multi-monitor forced lock with global key blocking, idle reset and 7-day stats.</sub><br /><br />
      <img src="./manual/public/images/en/health-overview.webp" alt="Health Management overview" />
    </td>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/en/modules/music">Music Module &amp; DLNA Casting</a></b><br />
      <sub>Music discovery, immersive Word Lyrics, Playback Resume across restarts, hideable persistent bottom Player Bar and LAN DLNA casting.</sub><br /><br />
      <img src="./manual/public/images/en/music-player.webp" alt="Music player page" />
    </td>
  </tr>
</table>

<details>
<summary><b>Expand to view: System Tools (Processes / Traffic), Light Theme &amp; Pluggable Module Settings</b></summary>

<br />

<table>
  <tr>
    <td width="50%"><b>Process Monitoring with AI Software-Name Annotations</b><br /><img src="./manual/public/images/en/system-processes.webp" alt="Process monitoring" /></td>
    <td width="50%"><b>Physical NIC Real-Time Traffic &amp; TCP Connections</b><br /><img src="./manual/public/images/en/system-traffic.webp" alt="Traffic monitoring" /></td>
  </tr>
  <tr>
    <td width="50%"><b>Light Paper Theme</b><br /><img src="./manual/public/images/en/theme-light.webp" alt="Light paper theme" /></td>
    <td width="50%"><b>Pluggable Modules &amp; Workspace Settings</b><br /><img src="./manual/public/images/en/settings-workspace.webp" alt="Pluggable module settings" /></td>
  </tr>
</table>

</details>

<details>
<summary><b>Expand to view: Full Capability List of All 10 Navigation Groups</b></summary>

<br />

Eight business groups in the left navigation can be toggled independently (entry hides immediately and backend services fully unload on next launch; see [ADR-0009](./docs/adr/0009-pluggable-modules.md)). "Home Dashboard" and "System Management" remain always visible:

| Group | Pages and capabilities |
| --- | --- |
| **Home Dashboard** | Daily poem, today's TODOs, check-in progress, imminent Countdowns, AI news brief, Now Playing Card, Market Barometer snapshot, and whole-machine plus workbench resource usage (Working Set memory / CPU / GPU) |
| **AI News** | Latest AI news, today's AI daily, hot AI event tracking, and model / quota reset monitoring (desktop push notifications supported; connects directly to the AIHOT public API with caching) |
| **TODO** | Hierarchical tasks and focus timing, statistics reports, standalone habit check-ins (make-up check-ins / milestone credits), solar &amp; lunar Countdowns (with custom recurrence and multi-tier tray alerts; see [ADR-0011](./docs/adr/0011-countdown-module.md)), calendar overview, cultivation Realms / Spirit Stones / Cultivation Ledger, Reward redemption and Badge Wall |
| **Notes** | Freeform Markdown notes, Tag search, local Note Asset management (`notes/assets/`), Recycle Bin, and cross-module "Convert to Note" integration |
| **Investment Management** | Holdings management and return tracking, historical NAV snapshots, Holding Analysis Reports; read-only Stock Market research workbench (Market Barometer, market segments &amp; concept themes, 7×24 news feed, market-wide screener, Watchlist, Stock Research Desk and Stock AI Research Records) |
| **Health Management** | Multi-task scheduling for sedentary / hydration / eye-care and custom reminders (interval cycles / daily fixed times), staggered multiple alarms to prevent chained breaks, forced multi-monitor screen lock and global keyboard interception, lock-screen media handling, 3 built-in chimes and custom audio, smart idle-detection reset, and last-7-day break statistics |
| **Music Module** | Music discovery, player page (Word Lyrics), Playlists, search, Liked Tracks, persistent bottom Player Bar, Playback Resume across restarts, and LAN DLNA casting |
| **GitHub Boards** | TrendShift's six Boards (daily / weekly / monthly / yearly / live mentions / GitHub trending) + Repo Atlas + repo Favorites; built-in Go collector, multi-model AI Chinese interpretations and historical ranking context |
| **System Tools** | Deduplicated physical NIC real-time traffic waveforms and per-process TCP connections, process monitoring (AI Chinese software-name annotation), port usage, GPU monitoring and hardware specs |
| **System Management** | General Settings (multi-model AI candidates and rate-limit failover, module toggling, automatic sunrise/sunset theme switching, AI news notifications, workbench hot backup and restore), About |

</details>

---

## Download & 2-Minute Quick Start

Visit [**GitHub Releases**](https://github.com/bailicode/baili-desk/releases) to download prebuilt packages for your platform (**Windows / macOS / Linux × 2 architectures, 6 targets and 10 artifacts in total**):

| Platform | Architecture | Recommended Installer | Portable / Archive |
| :--- | :--- | :--- | :--- |
| **Windows** | `amd64` (x64) / `arm64` | `BailiDesk-windows-<arch>-Setup.exe` | `BailiDesk-windows-<arch>.zip` |
| **macOS** | `arm64` (Apple Silicon M series) / `amd64` (Intel) | `BailiDesk-macos-<arch>.dmg` | `BailiDesk-macos-<arch>.zip` |
| **Linux** | `amd64` (x86_64) / `arm64` (aarch64) | — | `BailiDesk-linux-<arch>.tar.gz` (binary, `BailiDesk.desktop` and icons) |

### First-Launch Notes

- **Windows**: requires WebView2 Runtime (included with Windows 11). Installer and portable builds share `%USERPROFILE%\.bailidesk\`; uninstalling preserves your data.
- **macOS**: current builds are not Apple-notarized. If Gatekeeper blocks first launch, right-click and choose "Open", or run once in Terminal:
  ```bash
  xattr -cr /Applications/BailiDesk.app
  ```
- **Linux**: make sure `libgtk-3` and `libwebkit2gtk-4.1` are installed before running (Ubuntu / Debian):
  ```bash
  sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0
  # On older Ubuntu / Debian without the t64 package name, use libgtk-3-0 instead
  ```
- **Automatic updates**: enabled by default; checks GitHub for the latest stable release ~10s after launch and every 6 hours. After confirmation it downloads, verifies with the release's `SHA256SUMS.txt`, installs for the current platform, and restarts. Disable anytime under **General Settings → Workspace & UI**.

### 2-Minute Quick Start

1. **Press `Ctrl+K` (`⌘K` on macOS)**: jump between pages, create a Note or TODO, search across the entire workbench DB, or open the online manual.
2. **Trim your workbench**: under `System Management → General Settings → Workspace & UI`, toggle off modules you don't need — entries vanish immediately and their backend services unload on the next launch.
3. **Connect an AI model (optional)**: under `General Settings → AI Models`, add any OpenAI-compatible / Anthropic / Gemini key to unlock AI Board summaries, software-name annotations and Stock AI Research Records. All core local features work fully without a key.

---

## Local-First Architecture & Cross-Module Flow

<p align="center">
  <img src="./assets/readme/workbench-flow.en.svg" width="100%" alt="Baili Workbench cross-module workflow and local-first storage loop diagram" />
</p>

- **Zero uploads, zero accounts**: all personal data, API keys and login credentials live exclusively on your machine under `~/.bailidesk/` (`%USERPROFILE%\.bailidesk\` on Windows) — never in the installation directory. This project collects and uploads zero user data.
- **Zero-downtime hot backups**: uses SQLite `VACUUM INTO` to hot-export a complete ZIP (workbench DB + `config.yaml` + `notes/assets/`) in the background without interrupting your work.
- **Safe rollback restore**: restore uses a startup staging-and-replace mechanism and keeps a safe rollback copy in case you need to revert.

<details>
<summary><b>Expand to view: ~/.bailidesk/ local directory layout & config load priority</b></summary>

<br />

All mutable data lives in the current user's home directory `~/.bailidesk/` (on Windows, `%USERPROFILE%\.bailidesk\`):

```text
~/.bailidesk/
├── baili-desk.db              # workbench DB: settings / secrets / Notes / TODO / Cultivation / check-ins / Countdowns / investments / Favorites / Boards
├── config.yaml                # local config (the Settings page writes back the trendshift and db sections)
├── process-names.zh.json      # cache of Chinese process names
├── notes/assets/              # local image assets referenced by Notes
├── backups/                   # exported workbench hot backups and staging area for restore
├── logs/                      # baili-desk.log / crash.log / startup.log
└── .migration.json            # marker for automatic legacy-layout migration
```

Configuration load order (later entries override earlier ones):

1. Built-in defaults;
2. Config file: explicitly specified with `--config`; otherwise searched in order at `~/.bailidesk/config.yaml` → `./config.yaml` → `./configs/config.yaml`;
3. Environment variables (prefix `BAILI_WORK_`, levels joined with `_`, for example `BAILI_WORK_DB_SQLITEPATH`).

On first launch, if `~/.bailidesk/config.yaml` is missing or empty, the app generates it from the embedded template `internal/config/config.example.yaml`. Runtime preferences such as the interface theme, module toggles, AI candidates and encryption keys are persisted uniformly in the workbench DB's `settings` / `secrets` tables.

</details>

---

## Essential Shortcuts

| Action / Shortcut | Behavior |
| --- | --- |
| `Ctrl + K` / `⌘K` | Open the global Command Palette (jump to pages, create a Note / TODO, cross-module search) |
| `Ctrl + B` / `⌘B` | Collapse / expand the left navigation sidebar (hover popover submenus when collapsed) |
| `Ctrl + W` / `⌘W` / middle mouse button | Close the current or a specified tab (the Dashboard is pinned and cannot be closed) |
| `Ctrl + ,` / `⌘,` | Quickly open "System Management → General Settings" |
| `Ctrl + Tab` / `Ctrl + 1..9` | Switch to the previous / next tab or to a tab by index |
| Right-click a tab / drag | Close current / others / all / left / right; drag to reorder |

---

## FAQ

<details>
<summary><b>Do unused modules (like Investments or Music) keep consuming background memory?</b></summary>

No. Once you toggle off a module under "System Management → General Settings", its sidebar entry hides immediately and the Go backend skips initializing its services and background tasks on the next launch (see [ADR-0009](./docs/adr/0009-pluggable-modules.md)). Existing data is safely preserved and never deleted.

</details>

<details>
<summary><b>Can I use BailiDesk without configuring an AI API key?</b></summary>

Yes. The Dashboard, TODO / check-ins / Countdowns, Markdown Notes, Health forced breaks, Music &amp; DLNA casting, system monitors, basic quotes and Board browsing all work without an AI key. Your configured key is only called when you trigger AI Board interpretations, in-depth stock research or software-name annotations.

</details>

<details>
<summary><b>How do I migrate my data to a new computer?</b></summary>

Click "Export Hot Backup" in Settings to create a ZIP archive. Install BailiDesk on the new machine, import that ZIP and restart (or copy the `~/.bailidesk/` directory directly).

</details>

<details>
<summary><b>macOS says "developer cannot be verified" or "app is damaged". How do I fix it?</b></summary>

Current release binaries are not Apple-notarized yet. Right-click the app and choose "Open", or run `xattr -cr /Applications/BailiDesk.app` once in Terminal to launch normally.

</details>

---

## Developer Guide

<details>
<summary><b>Expand to view: Tech stack, building from source, CLI flags, UI topology & extension guide</b></summary>

### Tech Stack

The desktop side is **Go + Wails v2** (`github.com/wailsapp/wails/v2` v2.17.3); CLI / config / logging use `spf13/cobra`, `spf13/viper` and `rs/zerolog`, and the local workbench DB is pure-Go, CGO-free `modernc.org/sqlite` (with `samber/lo`). The frontend is **Vue 3** (`<script setup lang="ts">`) + Pinia + Vite, with Element Plus (registered on demand in `src/plugins/element-plus.ts`), TailwindCSS and ECharts for UI and visualization.

### Prerequisites

- **Go 1.26+** (matching `go 1.26.12` in `go.mod`)
- **Node.js 18+** (CI uses Node 22)
- **Wails CLI v2.17.3** (must match `go.mod` exactly):
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3
  ```
- **Platform system dependencies**:
  - **Windows**: WebView2 Runtime (included with Windows 11)
  - **macOS**: Xcode Command Line Tools (`xcode-select --install`); supports Apple Silicon (`arm64`) and Intel (`amd64`)
  - **Linux**: GTK3 and WebKit2GTK 4.1 development libraries (Ubuntu 24.04 / Debian: `sudo apt install pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.1-dev`); build with `-tags webkit2_41`

### Development and Build

```bash
# Development mode (hot reload; double-click scripts/dev.cmd on Windows, or run ./scripts/dev.sh on macOS / Linux)
wails dev

# Build the production app (double-click scripts/build.cmd on Windows, or run ./scripts/build.sh on macOS / Linux)
# Windows / macOS:
wails build
# macOS: specify the Apple Silicon / Intel architecture:
wails build -platform darwin/arm64
CGO_CFLAGS="-arch x86_64" CGO_LDFLAGS="-arch x86_64" wails build -platform darwin/amd64
# Linux (WebKit2GTK 4.1):
wails build -tags webkit2_41

# Full local self-check (convention gates + go vet/test + vue-tsc + test + vite build)
./scripts/check.ps1
```

### Frontend-Only Build and Browser Preview

```bash
cd frontend
npm install
npm run build      # output goes to ../internal/web/dist for Go embed
npm run dev        # pure browser preview mode (automatically enables api/preview-*.ts fallback data)
```

> The frontend Vite `outDir` points to `../internal/web/dist` because `go:embed` does not support `..` paths.

### Five-Zone Desktop UI Topology & View Caching

```text
┌────────────┬──────────────────────────────────────────────────────────────┐
│            │ TabBar         multi-tabs + right-click menu + drag reorder  │
│ AppSidebar ├──────────────────────────────────────────────────────────────┤
│ brand row +│ ViewContainer  content area (weighted KeepAlive cache)       │
│ 2-level nav│                                                              │
│ focus timer│              [Ctrl+K] CommandPalette overlay                 │
│            ├──────────────────────────────────────────────────────────────┤
│            │ PlayerBar      global bottom bar (hideable, keeps playing)   │
├────────────┴──────────────────────────────────────────────────────────────┤
│ AppStatusBar  current view / machine resources / player toggle / tray     │
└───────────────────────────────────────────────────────────────────────────┘
```

The view container uses a weighted `<KeepAlive>` budget with idle hibernation (`touchWeightedTabCache` / `evictIdleTabs` in `ViewContainer.vue`), paired with `useTabActive` to pause polling and dispose ECharts instances when switching away; unsaved drafts are protected by `stores/drafts.ts`.

### Command-Line Arguments

```bash
BailiDesk --help                 # show available commands
BailiDesk --config ./my.yaml     # specify a config file
BailiDesk --debug                # debug mode (log level lowered to debug)
BailiDesk version                # print version information
```

### Online Manual & Official Packaging / Release

- **Online manual**: source lives in `manual/` (VitePress) and auto-deploys on push to `main` via [cf-pages-manual.yml](./.github/workflows/cf-pages-manual.yml) to Cloudflare Pages ([desk-docs.bailicode.com](https://desk-docs.bailicode.com)), alongside [pages.yml](./.github/workflows/pages.yml) for GitHub Pages dual deployment.
- **CI official packaging**: automated via GitHub Actions ([.github/workflows/build.yml](./.github/workflows/build.yml)), covering Windows / macOS / Linux × 2 architectures (6 targets, 10 artifacts).
- **Tag-based release**: `git tag v1.1.0 && git push origin v1.1.0` automatically builds all 6 targets and creates a GitHub Release with all 10 assets uploaded.
- **Local Windows installer**: run `scripts\dev.cmd build installer` (or `make package`); requires Inno Setup 6 (`iscc`) with `build/installer.iss`. Outputs include `SHA256SUMS.txt` (`build/bin/` for the app, `build/Output/` for the installer).

### Extension Guide

- **Adding a page**: create a component in `frontend/src/views/` → register it for lazy loading in `frontend/src/views/registry.ts` via `defineAsyncComponent` → declare a page node with the same `viewKey` in `internal/navigation/defaults.go` or the corresponding module's `Nodes()` (if adding a top-level module, also register it in `internal/modules`; see [ADR-0009](./docs/adr/0009-pluggable-modules.md)). An unregistered `viewKey` falls back to `PlaceholderView` instead of a blank screen; add any newly used Element Plus components / icons to `frontend/src/plugins/element-plus.ts`.
- **Adding a Go API**: add an exported method to `*App` under `internal/app/` → run `wails generate module` to sync `frontend/wailsjs/` → call the binding from a wrapper in `frontend/src/api/`. **Do not** use `fetch` to connect directly to the local service.

### GitHub Boards (TrendShift) Module

There are 8 pages under the "GitHub Boards" group in the sidebar:

- **6 periodic Boards** (all sharing `TrendListView.vue`): daily (`trend-daily`), weekly (`trend-weekly`), monthly (`trend-monthly`), yearly (`trend-yearly`), live mentions (`trend-live-mentions`) and GitHub trending (`trend-github-trending`);
- **Repo Atlas** (`trend-atlas`) and **Favorites** (`trend-favorites`).

Data pipeline: the built-in Go collector `internal/collector` scrapes TrendShift's six Boards into the workbench DB's `snapshots` table, AI interpretations go into the `repo_profiles` table, and `internal/trendshift` reads the workbench DB directly to compute historical context (`is_new`, `times_listed`, `prev_rank`, `rank_change`, `last_seen_date`).

### Specifications and Reference Documents

Domain terminology is in [docs/GLOSSARY.md](./docs/GLOSSARY.md), and architecture decisions are in [docs/adr/](./docs/adr/).

</details>

---

## Community, License & Compliance

- Author: **Baili (bailicode)** · Product homepage: [desk.bailicode.com](https://desk.bailicode.com) · Email: [hi@bailicode.com](mailto:hi@bailicode.com)
- Found a bug or have a module idea? Open a [GitHub Issue](https://github.com/bailicode/baili-desk/issues); report security vulnerabilities privately following [SECURITY.md](./.github/SECURITY.md).
- **Open-source license**: this project's self-developed source code is licensed under [**Apache License 2.0**](./LICENSE) (`Copyright 2026 Baili (bailicode)`). Redistributions or derivative works must retain the [**NOTICE**](./NOTICE) attribution statement under Section 4(d); the names "Baili", "Baili Workbench" and "BailiDesk" and original icons belong to the author under Section 6.
- **Third-party boundaries**: complete third-party copyrights, upstream `NOTICE` excerpts and API terms boundaries live in [**THIRD_PARTY_NOTICES.md**](./THIRD_PARTY_NOTICES.md). External data is fetched only on demand from the user's machine; this repository never hosts, mirrors or redistributes third-party raw data.
- **Disclaimer**: this software is free, open source and provided "AS IS"; market quotes and AI research analysis **absolutely do not constitute any investment advice**, health reminders **do not constitute any medical diagnosis or treatment advice**, and strict screen lock / process termination involve high-privilege system operations — use with care. Full terms are in [**DISCLAIMER.md**](./DISCLAIMER.md) (also available offline anytime on "System Management → About").

<div align="center">

<br />

<a href="https://www.star-history.com/#bailicode/baili-desk&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date" />
    <img alt="BailiDesk Star History Chart" src="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date" width="600" />
  </picture>
</a>

</div>

<br />

<details>
<summary><b>Expand to view: Referenced projects, external data source boundaries & full disclaimer principles</b></summary>

### 1. Projects Referenced and Used for Inspiration

| Project | License | Notes |
| --- | --- | --- |
| [Health Reminder (Health Office Assistant)](https://github.com/kaima2022/Health-reminder) | MIT (`Copyright (c) 2025 健康办公助手项目组`) | The product ideas and interaction design of this project's Health Management module — multi-task scheduling, full-screen forced breaks, strict mode, idle-detection reset and media handling — were informed by this project. The code was independently rewritten in Go + Wails + Vue 3; no original source code or audio assets were copied. |
| [NeteaseCloudMusicApiEnhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced) | MIT | Used only as a selection reference for the music module in [ADR-0003](./docs/adr/0003-go-direct-netease-api.md); neither its code nor a Node.js runtime was introduced. |

### 2. External Data Sources and Third-Party Services

All external services below are only requested on demand from the user's local machine at runtime. This repository does not host, mirror or redistribute any third-party raw data:

| Source / Service | Corresponding Module | License and Usage Boundaries |
| --- | --- | --- |
| [AIHOT](https://aihot.news/) ([Usage Rules](https://aihot.news/terms)) | AI News, daily / weekly / monthly reports, hot events and quota resets | Follows the AIHOT Public Usage Rules (non-open-source data): **free for personal / public-welfare non-commercial use and internal organizational use**; **any external commercial product, paid service, public mirror or model training requires prior written authorization** (source attribution alone does not constitute commercial authorization). The client complies with gzip, ETag/304, Cache-Control and rate-limit rules, and preserves the original source attributions and the AIHOT specification link. |
| [TrendShift](https://trendshift.io/) ([Terms of Service](https://trendshift.io/tos)) | GitHub Boards (six Board snapshots and Repo Atlas) | Board rankings, trend analyses and curation are TrendShift's intellectual property; use is limited to low-frequency local refreshes and local storage for personal browsing and research, and **public mirroring, resale or redistribution of raw Board data is prohibited**. The copyright of each open-source repository belongs to its respective maintainers. |
| [zread.ai](https://zread.ai/) | Repo AI interpretation briefs and outbound links | Follows `robots.txt` (`use=reference, ai-train=no`); on-demand live previews only, with no local persistence and no use for model training, and full-text links to the original site are preserved. |
| [Shiquan / chinese-poetry-api](https://github.com/palemoky/chinese-poetry-api) ([poetry.palemoky.com](https://poetry.palemoky.com/)) | Dashboard "Daily Poem" card | Only low-frequency HTTP GET requests are made to the online random-poem API; its GPL-3.0 server source code is neither embedded nor linked. The underlying classical poetry data comes from [chinese-poetry](https://github.com/chinese-poetry/chinese-poetry). |
| [GitHub REST API](https://api.github.com/) | Fallback metadata when manually Favoriting a repo by URL | Complies with the GitHub Terms of Service and unauthenticated rate limits (60 requests per hour). |
| Eastmoney / Tiantian Fund / Sina Finance / Tencent Finance | Investment Management, A-share Stock Market and financial news | Public web quote and news endpoints; original data copyright belongs to the respective data providers and exchanges; **for personal viewing and research only, commercial redistribution is prohibited; the data is provided for reference only and does not constitute any investment advice**. |
| NetEase Cloud Music (via [chaunsin/netease-cloud-music](https://github.com/chaunsin/netease-cloud-music)) | Online music playback and LAN DLNA casting | The dependency library is MIT-licensed, but its author explicitly states **"for personal study only, and never for commercial or illegal purposes"**; only users logging in to their own accounts are supported for online playback, with no offline downloads and no bypassing of copyright / VIP restrictions. |
| [ipwho.is](https://ipwho.is/) / [ipapi.co](https://ipapi.co/) + the NOAA solar position algorithm | Automatic sunrise/sunset theme switching | Only coarse latitude/longitude is queried and cached locally, within the free-tier limits; the NOAA solar position formula is in the public domain. |

### 3. Open-Source Licenses and Brand Statement

- **License boundary**: the [Apache License 2.0](./LICENSE) covers only this project's original source code and **does not apply to** the third-party online data, website content, audio streams or external services described above. All Go / frontend open-source dependencies compiled into the binary are under MIT / Apache-2.0 / BSD permissive licenses (see [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)).
- **Trademarks and personal IP protection**: under Section 6 of Apache-2.0, the names "Baili", "Baili Workbench" and "BailiDesk" and the original icons are owned by the author **Baili (bailicode)**. Modified redistributions must retain [NOTICE](./NOTICE) and must not be released or promoted in the name of the official project.

### 4. Disclaimer Core Principles

For the full terms, please read **[DISCLAIMER.md](./DISCLAIMER.md)** (the complete text is also available offline at any time on the "System Management → About" page inside the app). Using this software means you understand and agree to the following core principles:

1. **Provided "AS IS"**: this software is free, open source and provided "AS IS", without any express or implied warranty; any direct or indirect loss arising from the use of or inability to use this software is the sole responsibility of the user.
2. **Third-party interfaces and non-commercial boundaries**: the open-source license does not constitute commercial authorization for third-party data interfaces. The integrated AIHOT, TrendShift, financial quote and NetEase Cloud Music services are all governed by their own terms; if you intend to use them commercially or redistribute them publicly, first obtain written authorization from the corresponding service provider or remove the relevant modules.
3. **No investment or medical advice**: stock / fund quotes, technical indicators and AI research analysis may be delayed or inaccurate and **absolutely do not constitute any investment advice**; Health Management reminders are daily aids only and **do not constitute any medical diagnosis or treatment advice**.
4. **Risks of high-privilege system operations**: Health Management's strict screen lock (the global keyboard hook `WH_KEYBOARD_LL`) and System Tools' process termination both involve system-level operations; use them carefully in non-critical workflows and confirm the consequences yourself.
5. **Local data and privacy**: all personal data, API keys and login credentials are stored only on your machine in `~/.bailidesk/`; this project does not collect or upload user data. Please protect your local machine and perform regular hot backups.
6. **Infringement feedback and contact**: if any rights holder considers a reference or interface call in this project inappropriate, please contact **[hi@bailicode.com](mailto:hi@bailicode.com)** or file a [GitHub Issue](https://github.com/bailicode/baili-desk/issues). We will correct it or take it down as soon as possible after verification.

</details>
