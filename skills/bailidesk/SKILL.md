---
name: bailidesk
version: 1.0.0
description: Read-only access to the user's local BailiDesk workbench (notes, GitHub/TrendShift trends, favorites, AI news cache, todos, check-ins, countdowns, and opt-in investment/stock research) via MCP tools, local REST API, or zero-network offline SQLite fallback.
---

# BailiDesk Workbench Skill

Use this skill whenever the user asks about their personal BailiDesk data — notes, saved repos/favorites, TrendShift/GitHub trending snapshots, AI news & quota resets, todos, check-in habits, countdowns, or (when explicitly enabled) investment holdings and A-share AI research records.

All operations are **strictly read-only**. BailiDesk never exposes encrypted credentials or API keys (`secrets` table is hard-isolated).

## 3-Tier Priority Routing

Always follow this exact priority order:

1. **Tier 1 — Native MCP tools (preferred when available)**  
   If `bailidesk_*` MCP tools (for example `bailidesk_overview`, `bailidesk_notes_list`, `bailidesk_search`) are already present in your tool context, **call them directly**. Do **NOT** shell out to the Python script.

2. **Tier 2 — Local REST API via `scripts/bailidesk_query.py`**  
   If no `bailidesk_*` MCP tools are registered, run:
   ```bash
   python3 scripts/bailidesk_query.py <subcommand> [options]
   ```
   *(On Windows, use `python scripts/bailidesk_query.py ...` if `python3` is unavailable.)*  
   The script discovers the running desktop app from `~/.bailidesk/mcp-runtime.json` (falling back to the configured port in `agentbridge.config`, default `23618`), probes `GET /health`, and queries `http://127.0.0.1:<port>/api/v1/...`. Responses carry `"source": "local_api"`.  
   If Bearer authentication is enabled, pass `--token <tok>` or set `BAILIDESK_API_TOKEN`.

3. **Tier 3 — Offline read-only SQLite fallback**  
   If BailiDesk is **not running** (connection refused or probe timeout), or when `--offline` is passed, the script opens `~/.bailidesk/baili-desk.db` using `file:<path>?mode=ro` with **zero outbound network calls**.
   - AI news queries return cached payloads marked `"source": "sqlite_offline_cache"` with `fetchedAt`, `expiresAt`, `stale`, and a hint to launch BailiDesk for fresh data.
   - **Anti-bypass enforcement:**
     - If BailiDesk IS running and returns HTTP `401`, the script emits `{"error": "AUTH_REQUIRED"}` and exits non-zero. It **never** falls back to SQLite.
     - Offline, if `agentbridge.config.enabled` is `false`, the script emits `{"error": "BRIDGE_DISABLED"}` and exits non-zero.
     - Offline, if `agentbridge.config.authEnabled` is `true`, the script emits `{"error": "AUTH_REQUIRED"}` and exits non-zero unless `--allow-offline-auth` (or a token override) is explicitly provided.
     - Per-module permissions follow `effectiveExpose(mod) = appModules[mod] && bridgeExpose[mod]`. Default exposure is `notes=true`, `trendshift=true`, `ainews=true`, `todo=true`, `invest=false`. Disabled modules return `{"error": "MODULE_DISABLED"}`.

## Global Script Flags

Place global flags before or after the subcommand:

| Flag | Purpose |
| --- | --- |
| `--offline` | Skip probing the local REST API and query SQLite read-only directly |
| `--db <path>` | Override SQLite DB path (default `~/.bailidesk/baili-desk.db`) |
| `--runtime-file <path>` | Override runtime discovery JSON (default `~/.bailidesk/mcp-runtime.json`) |
| `--token <tok>` | Bearer token (fallback env: `BAILIDESK_API_TOKEN`) |
| `--allow-offline-auth` | Explicit opt-in to read offline SQLite when `authEnabled=true` |

## 18 Read-Only Subcommands

| # | Subcommand & Arguments | MCP Tool | REST Path | Module |
| --- | --- | --- | --- | --- |
| 1 | `overview` | `bailidesk_overview` | `GET /api/v1/overview` | all enabled |
| 2 | `search <query> [--modules m1,m2] [--limit N]` | `bailidesk_search` | `GET /api/v1/search` | enabled / requested |
| 3 | `notes [--q STR] [--tag TAG] [--include-deleted] [--limit N]` | `bailidesk_notes_list` | `GET /api/v1/notes` | `notes` |
| 4 | `note <id> [--max-chars N]` *(default 20000, sets `truncated`)* | `bailidesk_note_get` | `GET /api/v1/notes/{id}` | `notes` |
| 5 | `note-tags` | `bailidesk_notes_tags` | `GET /api/v1/notes/tags` | `notes` |
| 6 | `trends-boards` | `bailidesk_trends_boards` | `GET /api/v1/trends/boards` | `trendshift` |
| 7 | `trends [--source S] [--q STR] [--language L] [--tag T] [--only-new] [--limit N]` | `bailidesk_trends_list` | `GET /api/v1/trends` | `trendshift` |
| 8 | `trends-repo <owner/name>` | `bailidesk_trends_repo` | `GET /api/v1/trends/repo` | `trendshift` |
| 9 | `favorites [--q STR] [--limit N]` | `bailidesk_favorites_list` | `GET /api/v1/favorites` | `trendshift` |
| 10 | `ainews-items [--mode M] [--window W] [--category C] [--q STR] [--lang L] [--limit N] [--refresh]` | `bailidesk_ainews_items` | `GET /api/v1/ainews/items` | `ainews` |
| 11 | `ainews-daily [--date YYYY-MM-DD\|list] [--lang L] [--refresh]` | `bailidesk_ainews_daily` | `GET /api/v1/ainews/daily` | `ainews` |
| 12 | `ainews-hot [--story-id ID] [--lang L] [--refresh]` | `bailidesk_ainews_hot` | `GET /api/v1/ainews/hot` | `ainews` |
| 13 | `ainews-resets [--provider P] [--recent-only] [--refresh]` | `bailidesk_ainews_resets` | `GET /api/v1/ainews/resets` | `ainews` |
| 14 | `todos [--status S] [--q STR] [--limit N]` | `bailidesk_todos_list` | `GET /api/v1/todos` | `todo` |
| 15 | `checkins [--include-archived]` | `bailidesk_checkins_list` | `GET /api/v1/checkins` | `todo` |
| 16 | `countdowns [--q STR] [--include-archived]` | `bailidesk_countdowns_list` | `GET /api/v1/countdowns` | `todo` |
| 17 | `invest-overview` | `bailidesk_invest_overview` | `GET /api/v1/invest/overview` | `invest` *(default off)* |
| 18 | `stock-research [--code CODE] [--limit N]` | `bailidesk_stock_research` | `GET /api/v1/stock/research` | `invest` *(default off)* |

## Domain Glossary (Do Not Confuse)

- **Favorites vs Watchlist**:
  - **Favorites** (`favorites` subcommand / `favorites` table): saved **GitHub open-source repositories** (`owner/name`) from TrendShift / GitHub trending boards, with repo snapshots and user notes.
  - **Watchlist** (inside `stock-research` / `invest_stock_watchlist` table): tracked **A-share stocks** by ticker code (e.g., `600519`). Never answer a stock watchlist question with GitHub favorites or vice versa.
- **Holding Analysis Report vs Stock AI Research Record**:
  - **Holding Analysis Report** (`invest_reports`, returned by `invest-overview`): portfolio/fund/asset holding reports tied to an `invest_holdings.id` entry in the user's ledger.
  - **Stock AI Research Record** (`stock_ai_analyses` + `stock_ai_followups`, returned by `stock-research`): AI equity deep-dives, decision cards, follow-up Q&A threads, and policy digests tied to a market ticker `code`.
- **Board vs Market Segment vs Industry vs Concept Theme**:
  - **Board** (`board`): listing board classification on stock master (e.g., 主板, 创业板, 科创板, 北交所).
  - **Market Segment** (`exchange`): exchange venue (`SH`, `SZ`, `BJ`).
  - **Industry** (`industry`): official sector/industry grouping of a stock.
  - **Concept Theme**: thematic/event-driven concept tag (separate from static industry; appears in policy digests/AI analyses).
  - *(Also note: `trends-boards` refers to TrendShift/GitHub ranking **boards** such as daily/weekly/monthly snapshots, unrelated to stock listing boards.)*
- **Note tags vs Repo tags**:
  - **Note tags** (`note-tags` / `journal.tags`): user-authored Markdown note tags.
  - **Repo tags** (`trends --tag` / `snapshots.tags` / `favorites.tags`): repository topic tags captured from GitHub / TrendShift.

## Recipes

### 1. Morning Brief
Gather today's AI news, trending repos, active todos, and upcoming countdowns:
```bash
python3 scripts/bailidesk_query.py overview
python3 scripts/bailidesk_query.py ainews-daily
python3 scripts/bailidesk_query.py trends --only-new --limit 10
python3 scripts/bailidesk_query.py todos --status todo --limit 20
python3 scripts/bailidesk_query.py countdowns
```
If `ainews-daily` returns `"source": "sqlite_offline_cache"` with `"stale": true`, tell the user the timestamp and mention starting BailiDesk to refresh.

### 2. Note + Trends Cross-Research
Connect personal notes with open-source tools already trending or favorited:
```bash
python3 scripts/bailidesk_query.py search "MCP" --modules notes,trendshift --limit 10
python3 scripts/bailidesk_query.py note <id> --max-chars 20000
python3 scripts/bailidesk_query.py trends --q "agent" --limit 15
python3 scripts/bailidesk_query.py trends-repo owner/name
python3 scripts/bailidesk_query.py favorites --q "agent"
```
Check `"truncated": true` on `note <id>` and explicitly notify the user if content was truncated.

### 3. Todo + Check-in + Countdown Planning
Build a realistic daily/weekly plan:
```bash
python3 scripts/bailidesk_query.py todos --limit 50
python3 scripts/bailidesk_query.py checkins
python3 scripts/bailidesk_query.py countdowns
```
Combine overdue/upcoming `due_at` tasks, active streak goals not yet checked in today, and pinned/nearest countdowns.
