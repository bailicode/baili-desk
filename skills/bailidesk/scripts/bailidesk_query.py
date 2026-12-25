#!/usr/bin/env python3
"""Dual-mode read-only query CLI for the BailiDesk workbench.

Priority:
1. If BailiDesk desktop app is running (probed via mcp-runtime.json /health or
   configured port), call local REST API at http://127.0.0.1:<port>/api/v1/...
   and return JSON with "source": "local_api". HTTP 401 never falls back to DB.
2. If BailiDesk is not running (or --offline is set), open ~/.bailidesk/baili-desk.db
   in read-only URI mode (file:<path>?mode=ro) with zero outbound network calls.

Strictly read-only. Never reads encrypted credentials or keys.
Pure Python 3 standard library.
"""

from __future__ import annotations

import argparse
import datetime as dt
import json
import os
import sqlite3
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path
from typing import Any, Optional

# Ensure UTF-8 stdout/stderr on Windows consoles/pipes.
if hasattr(sys.stdout, "reconfigure"):
    try:
        sys.stdout.reconfigure(encoding="utf-8")
    except Exception:
        pass
if hasattr(sys.stderr, "reconfigure"):
    try:
        sys.stderr.reconfigure(encoding="utf-8")
    except Exception:
        pass

DEFAULT_PORT = 23618
DEFAULT_MAX_CHARS = 20000
DEFAULT_PROBE_TIMEOUT = 1.5
DEFAULT_API_TIMEOUT = 8.0
CLIENT_ID = "bailidesk-skill"

DEFAULT_EXPOSE = {
    "notes": True,
    "trendshift": True,
    "ainews": True,
    "todo": True,
    "invest": False,
}

# Allowed loopback hosts for local API requests (prevents unintended outbound calls).
ALLOWED_LOOPBACK_HOSTS = {"127.0.0.1", "localhost", "::1"}


class QueryError(Exception):
    """Structured error emitted as JSON."""

    def __init__(
        self,
        code: str,
        message: str,
        *,
        source: str = "cli",
        exit_code: int = 2,
        extra: Optional[dict[str, Any]] = None,
    ) -> None:
        super().__init__(message)
        self.code = code
        self.message = message
        self.source = source
        self.exit_code = exit_code
        self.extra = extra or {}

    def to_dict(self) -> dict[str, Any]:
        payload: dict[str, Any] = {
            "error": self.code,
            "message": self.message,
            "source": self.source,
        }
        payload.update(self.extra)
        return payload


# ---------------------------------------------------------------------------
# Generic helpers
# ---------------------------------------------------------------------------


def emit_json(data: Any) -> None:
    sys.stdout.write(json.dumps(data, ensure_ascii=False, indent=2) + "\n")


def parse_json_list(raw: Any) -> list[Any]:
    if raw is None:
        return []
    if isinstance(raw, list):
        return raw
    s = str(raw).strip()
    if not s:
        return []
    try:
        val = json.loads(s)
        return val if isinstance(val, list) else []
    except Exception:
        return []


def parse_json_dict(raw: Any) -> dict[str, Any]:
    if raw is None:
        return {}
    if isinstance(raw, dict):
        return raw
    s = str(raw).strip()
    if not s:
        return {}
    try:
        val = json.loads(s)
        return val if isinstance(val, dict) else {}
    except Exception:
        return {}


def parse_ts(val: Any) -> int:
    """Convert SQLite TIMESTAMP values (int, float, numeric str, ISO datetime) to unix seconds."""
    if val is None or isinstance(val, bool):
        return 0
    if isinstance(val, (int, float)):
        return int(val)
    s = str(val).strip()
    if not s:
        return 0
    # Numeric string (e.g. "1735000000")
    try:
        return int(float(s))
    except ValueError:
        pass
    # ISO / SQLite datetime string
    normalized = s.replace("Z", "+00:00")
    for fmt in (None, "%Y-%m-%d %H:%M:%S", "%Y-%m-%dT%H:%M:%S", "%Y-%m-%d"):
        try:
            if fmt is None:
                parsed = dt.datetime.fromisoformat(normalized)
            else:
                parsed = dt.datetime.strptime(normalized, fmt)
            if parsed.tzinfo is None:
                parsed = parsed.replace(tzinfo=dt.timezone.utc)
            return int(parsed.timestamp())
        except ValueError:
            continue
    return 0


def iso_utc(unix_sec: int) -> Optional[str]:
    if not unix_sec or unix_sec <= 0:
        return None
    return dt.datetime.fromtimestamp(unix_sec, tz=dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def escape_like(value: str) -> str:
    return value.replace("\\", "\\\\").replace("%", "\\%").replace("_", "\\_")


def clamp(val: int, lo: int, hi: int) -> int:
    return max(lo, min(hi, val))


def excerpt(text: str, max_chars: int = 120) -> str:
    s = " ".join((text or "").split())
    if len(s) <= max_chars:
        return s
    return s[:max_chars] + "..."


def normalize_stock_code(code: str) -> str:
    c = (code or "").strip().upper()
    for prefix in ("SH", "SZ", "BJ", "SH.", "SZ.", "BJ."):
        if c.startswith(prefix) and len(c) > len(prefix) and c[len(prefix) :].isdigit():
            c = c[len(prefix) :]
            break
    for suffix in (".SH", ".SZ", ".BJ"):
        if c.endswith(suffix):
            c = c[: -len(suffix)]
            break
    return c


def default_bailidesk_dir() -> Path:
    return Path.home() / ".bailidesk"


def open_sqlite_ro(db_path: Path) -> sqlite3.Connection:
    if not db_path.exists():
        raise QueryError(
            "DB_NOT_FOUND",
            f"SQLite database not found: {db_path}",
            source="sqlite_offline",
            extra={"dbPath": str(db_path)},
        )
    resolved = db_path.resolve().as_posix()
    encoded = urllib.parse.quote(resolved, safe="/:")
    uri = f"file:{encoded}?mode=ro"
    try:
        conn = sqlite3.connect(uri, uri=True, timeout=5.0)
        conn.row_factory = sqlite3.Row
        return conn
    except sqlite3.Error as exc:
        raise QueryError(
            "DB_OPEN_FAILED",
            f"Failed to open SQLite database read-only: {exc}",
            source="sqlite_offline",
            extra={"dbPath": str(db_path)},
        ) from exc


def table_exists(conn: sqlite3.Connection, name: str) -> bool:
    row = conn.execute(
        "SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?",
        (name,),
    ).fetchone()
    return row is not None


def get_setting(conn: sqlite3.Connection, key: str) -> Optional[str]:
    if not table_exists(conn, "settings"):
        return None
    row = conn.execute("SELECT v FROM settings WHERE k = ?", (key,)).fetchone()
    if row is None:
        return None
    return row["v"]


# ---------------------------------------------------------------------------
# Online discovery & REST client
# ---------------------------------------------------------------------------


def validate_loopback_base_url(raw: str) -> Optional[str]:
    if not raw:
        return None
    parsed = urllib.parse.urlparse(raw.strip())
    if parsed.scheme != "http":
        return None
    if not parsed.hostname or parsed.hostname.lower() not in ALLOWED_LOOPBACK_HOSTS:
        return None
    if not parsed.port:
        return None
    host = f"[{parsed.hostname}]" if ":" in parsed.hostname else parsed.hostname
    return f"http://{host}:{parsed.port}"


def discover_base_url(runtime_path: Path, db_path: Path) -> Optional[str]:
    # 1. Runtime discovery file written by BailiDesk when running.
    if runtime_path.exists():
        try:
            info = json.loads(runtime_path.read_text(encoding="utf-8"))
            if isinstance(info, dict):
                base = validate_loopback_base_url(str(info.get("baseUrl", "")))
                if base:
                    return base
                port = info.get("port")
                if isinstance(port, int) and 1 <= port <= 65535:
                    return f"http://127.0.0.1:{port}"
        except Exception:
            pass

    # 2. Fallback: read configured port from settings key 'agentbridge.config' in DB.
    if db_path.exists():
        try:
            conn = open_sqlite_ro(db_path)
            try:
                raw = get_setting(conn, "agentbridge.config")
                cfg = parse_json_dict(raw)
                port = cfg.get("port")
                if isinstance(port, int) and 1 <= port <= 65535:
                    return f"http://127.0.0.1:{port}"
            finally:
                conn.close()
        except QueryError:
            pass

    # 3. Default port.
    return f"http://127.0.0.1:{DEFAULT_PORT}"


def probe_health(base_url: str, timeout: float = DEFAULT_PROBE_TIMEOUT) -> bool:
    req = urllib.request.Request(
        f"{base_url}/health",
        method="GET",
        headers={
            "Accept": "application/json",
            "X-BailiDesk-Client-Id": CLIENT_ID,
        },
    )
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            if 200 <= resp.status < 300:
                body = resp.read().decode("utf-8", errors="replace")
                if not body.strip():
                    return True
                try:
                    data = json.loads(body)
                    if isinstance(data, dict):
                        app = str(data.get("app", "")).lower()
                        status = str(data.get("status", "")).lower()
                        if app and app != "bailidesk":
                            return False
                        if status in ("ok", "healthy", "up", "running", ""):
                            return True
                    return True
                except json.JSONDecodeError:
                    return False
            return False
    except urllib.error.HTTPError as exc:
        # 401/403 from a loopback server means something answered — treat as running only if JSON says BailiDesk.
        try:
            data = json.loads(exc.read().decode("utf-8", errors="replace"))
            if isinstance(data, dict) and str(data.get("app", "")).lower() == "bailidesk":
                return True
        except Exception:
            pass
        return False
    except (urllib.error.URLError, OSError, TimeoutError):
        return False


def build_rest_request(args: argparse.Namespace) -> tuple[str, dict[str, str]]:
    cmd = args.command
    params: dict[str, str] = {}

    if cmd == "overview":
        return "/api/v1/overview", params
    if cmd == "search":
        params["q"] = args.query
        if args.modules:
            params["modules"] = args.modules
        if args.limit is not None:
            params["limit"] = str(args.limit)
        return "/api/v1/search", params
    if cmd == "notes":
        if args.q:
            params["q"] = args.q
        if args.tag:
            params["tag"] = args.tag
        if args.include_deleted:
            params["includeDeleted"] = "true"
        if args.limit is not None:
            params["limit"] = str(args.limit)
        return "/api/v1/notes", params
    if cmd == "note":
        if args.max_chars is not None:
            params["maxChars"] = str(args.max_chars)
        return f"/api/v1/notes/{urllib.parse.quote(str(args.id), safe='')}", params
    if cmd == "note-tags":
        return "/api/v1/notes/tags", params
    if cmd == "trends-boards":
        return "/api/v1/trends/boards", params
    if cmd == "trends":
        if args.source:
            params["source"] = args.source
        if args.q:
            params["q"] = args.q
        if args.language:
            params["language"] = args.language
        if args.tag:
            params["tag"] = args.tag
        if args.only_new:
            params["onlyNew"] = "true"
        if args.limit is not None:
            params["limit"] = str(args.limit)
        return "/api/v1/trends", params
    if cmd == "trends-repo":
        params["repo"] = args.repo
        return "/api/v1/trends/repo", params
    if cmd == "favorites":
        if args.q:
            params["q"] = args.q
        if args.limit is not None:
            params["limit"] = str(args.limit)
        return "/api/v1/favorites", params
    if cmd == "ainews-items":
        if args.mode:
            params["mode"] = args.mode
        if args.window:
            params["window"] = args.window
        if args.category:
            params["category"] = args.category
        if args.q:
            params["q"] = args.q
        if args.lang:
            params["lang"] = args.lang
        if args.limit is not None:
            params["limit"] = str(args.limit)
        if args.refresh:
            params["refresh"] = "true"
        return "/api/v1/ainews/items", params
    if cmd == "ainews-daily":
        if args.date:
            params["date"] = args.date
        if args.lang:
            params["lang"] = args.lang
        if args.refresh:
            params["refresh"] = "true"
        return "/api/v1/ainews/daily", params
    if cmd == "ainews-hot":
        if args.story_id:
            params["storyId"] = args.story_id
        if args.lang:
            params["lang"] = args.lang
        if args.refresh:
            params["refresh"] = "true"
        return "/api/v1/ainews/hot", params
    if cmd == "ainews-resets":
        if args.provider:
            params["provider"] = args.provider
        if args.recent_only:
            params["recentOnly"] = "true"
        if args.refresh:
            params["refresh"] = "true"
        return "/api/v1/ainews/resets", params
    if cmd == "todos":
        if args.status:
            params["status"] = args.status
        if args.q:
            params["q"] = args.q
        if args.limit is not None:
            params["limit"] = str(args.limit)
        return "/api/v1/todos", params
    if cmd == "checkins":
        if args.include_archived:
            params["includeArchived"] = "true"
        return "/api/v1/checkins", params
    if cmd == "countdowns":
        if args.q:
            params["q"] = args.q
        if args.include_archived:
            params["includeArchived"] = "true"
        return "/api/v1/countdowns", params
    if cmd == "invest-overview":
        return "/api/v1/invest/overview", params
    if cmd == "stock-research":
        if args.code:
            params["code"] = args.code
        if args.limit is not None:
            params["limit"] = str(args.limit)
        return "/api/v1/stock/research", params

    raise QueryError("UNKNOWN_COMMAND", f"Unknown subcommand: {cmd}")


def call_local_api(
    base_url: str,
    path: str,
    params: dict[str, str],
    token: str,
    timeout: float = DEFAULT_API_TIMEOUT,
) -> dict[str, Any]:
    url = f"{base_url}{path}"
    if params:
        url += "?" + urllib.parse.urlencode(params)
    headers = {
        "Accept": "application/json",
        "X-BailiDesk-Client-Id": CLIENT_ID,
    }
    if token:
        headers["Authorization"] = f"Bearer {token}"

    req = urllib.request.Request(url, method="GET", headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            try:
                payload = json.loads(raw) if raw.strip() else {}
            except json.JSONDecodeError as exc:
                raise QueryError(
                    "INVALID_API_RESPONSE",
                    f"Local API returned invalid JSON: {exc}",
                    source="local_api",
                ) from exc
            if isinstance(payload, dict):
                payload["source"] = "local_api"
                return payload
            return {"source": "local_api", "data": payload}
    except urllib.error.HTTPError as exc:
        body_text = exc.read().decode("utf-8", errors="replace")
        body_json: dict[str, Any] = {}
        try:
            parsed = json.loads(body_text)
            if isinstance(parsed, dict):
                body_json = parsed
        except Exception:
            pass

        msg = str(body_json.get("error") or body_json.get("message") or exc.reason or f"HTTP {exc.code}")
        if exc.code == 401:
            # Anti-bypass: NEVER fall back to SQLite when a running server rejects auth.
            raise QueryError(
                "AUTH_REQUIRED",
                msg or "BailiDesk API requires a valid Bearer token.",
                source="local_api",
                extra={"status": 401},
            ) from exc
        if exc.code == 403:
            err_code = "MODULE_DISABLED" if "disabled" in msg.lower() else "FORBIDDEN"
            raise QueryError(
                err_code,
                msg,
                source="local_api",
                extra={"status": 403},
            ) from exc
        raise QueryError(
            "API_ERROR",
            msg,
            source="local_api",
            extra={"status": exc.code},
        ) from exc
    except (urllib.error.URLError, OSError, TimeoutError) as exc:
        raise QueryError(
            "API_UNREACHABLE",
            f"Failed calling local BailiDesk API: {exc}",
            source="local_api",
        ) from exc


# ---------------------------------------------------------------------------
# Offline SQLite mode (read-only URI, zero network calls)
# ---------------------------------------------------------------------------


def load_offline_policy(
    conn: sqlite3.Connection,
    token: str,
    allow_offline_auth: bool,
) -> dict[str, bool]:
    """Enforce agentbridge.config.enabled, authEnabled, and effectiveExpose offline."""
    app_modules = parse_json_dict(get_setting(conn, "modules"))
    bridge_cfg = parse_json_dict(get_setting(conn, "agentbridge.config"))

    # If explicitly disabled, block offline access.
    if bridge_cfg.get("enabled") is False:
        raise QueryError(
            "BRIDGE_DISABLED",
            "BailiDesk Agent Bridge is disabled in settings (agentbridge.config.enabled=false).",
            source="sqlite_offline",
        )

    # Anti-bypass: respect authEnabled even when app is closed.
    if bridge_cfg.get("authEnabled") is True and not allow_offline_auth and not token:
        raise QueryError(
            "AUTH_REQUIRED",
            "BailiDesk Agent Bridge requires authentication (authEnabled=true). "
            "Start BailiDesk and pass --token / BAILIDESK_API_TOKEN, or pass --allow-offline-auth explicitly.",
            source="sqlite_offline",
        )

    bridge_expose = parse_json_dict(bridge_cfg.get("expose"))
    effective: dict[str, bool] = {}
    for mod, default_val in DEFAULT_EXPOSE.items():
        app_on = bool(app_modules.get(mod, True))
        bridge_on = bool(bridge_expose.get(mod, default_val))
        effective[mod] = app_on and bridge_on
    return effective


def require_module(effective: dict[str, bool], mod: str) -> None:
    if not effective.get(mod, False):
        raise QueryError(
            "MODULE_DISABLED",
            f"Module '{mod}' is disabled by app settings or Agent Bridge exposure policy.",
            source="sqlite_offline",
            extra={"module": mod},
        )


# ---- Notes ----


def offline_notes_list(
    conn: sqlite3.Connection,
    *,
    q: str = "",
    tag: str = "",
    include_deleted: bool = False,
    limit: int = 20,
) -> dict[str, Any]:
    limit = clamp(limit, 1, 100)
    if not table_exists(conn, "journal"):
        return {"source": "sqlite_offline", "items": [], "total": 0}

    where = "deleted_at IS NOT NULL" if include_deleted else "deleted_at IS NULL"
    args: list[Any] = []
    if q.strip():
        like = f"%{escape_like(q.strip())}%"
        where += " AND (COALESCE(title,'') LIKE ? ESCAPE '\\' OR COALESCE(body,'') LIKE ? ESCAPE '\\')"
        args.extend([like, like])

    # Check whether deleted_at column exists (older DB compatibility).
    cols = {r["name"] for r in conn.execute("PRAGMA table_info(journal)").fetchall()}
    has_deleted_at = "deleted_at" in cols
    if not has_deleted_at:
        if include_deleted:
            return {"source": "sqlite_offline", "items": [], "total": 0}
        where = "1=1"
        args = []
        if q.strip():
            like = f"%{escape_like(q.strip())}%"
            where = "(COALESCE(title,'') LIKE ? ESCAPE '\\' OR COALESCE(body,'') LIKE ? ESCAPE '\\')"
            args.extend([like, like])

    del_expr = "deleted_at" if has_deleted_at else "NULL AS deleted_at"
    rows = conn.execute(
        f"SELECT id, COALESCE(title,'') AS title, COALESCE(body,'') AS body, "
        f"COALESCE(tags,'[]') AS tags, created_at, updated_at, {del_expr} "
        f"FROM journal WHERE {where} ORDER BY updated_at DESC, id DESC",
        args,
    ).fetchall()

    tag_filter = tag.strip()
    items: list[dict[str, Any]] = []
    for r in rows:
        tags = [str(t) for t in parse_json_list(r["tags"]) if str(t).strip()]
        if tag_filter and tag_filter not in tags:
            continue
        items.append(
            {
                "id": r["id"],
                "title": r["title"],
                "tags": tags,
                "excerpt": excerpt(r["body"], 120),
                "createdAt": parse_ts(r["created_at"]),
                "updatedAt": parse_ts(r["updated_at"]),
                "deletedAt": parse_ts(r["deleted_at"]),
            }
        )
    total = len(items)
    return {
        "source": "sqlite_offline",
        "items": items[:limit],
        "total": total,
    }


def offline_note_get(conn: sqlite3.Connection, note_id: int, max_chars: int = DEFAULT_MAX_CHARS) -> dict[str, Any]:
    if not table_exists(conn, "journal"):
        raise QueryError("NOT_FOUND", f"Note {note_id} not found", source="sqlite_offline")
    max_chars = max(1, max_chars)
    cols = {r["name"] for r in conn.execute("PRAGMA table_info(journal)").fetchall()}
    has_deleted_at = "deleted_at" in cols
    del_expr = "deleted_at" if has_deleted_at else "NULL AS deleted_at"
    where = "id = ? AND deleted_at IS NULL" if has_deleted_at else "id = ?"
    row = conn.execute(
        f"SELECT id, COALESCE(title,'') AS title, COALESCE(body,'') AS body, "
        f"COALESCE(tags,'[]') AS tags, created_at, updated_at, {del_expr} "
        f"FROM journal WHERE {where}",
        (note_id,),
    ).fetchone()
    if row is None:
        raise QueryError("NOT_FOUND", f"Note {note_id} not found", source="sqlite_offline")

    body = str(row["body"] or "")
    total_chars = len(body)
    truncated = total_chars > max_chars
    if truncated:
        body = body[:max_chars]

    return {
        "source": "sqlite_offline",
        "note": {
            "id": row["id"],
            "title": row["title"],
            "body": body,
            "tags": [str(t) for t in parse_json_list(row["tags"]) if str(t).strip()],
            "createdAt": parse_ts(row["created_at"]),
            "updatedAt": parse_ts(row["updated_at"]),
            "deletedAt": parse_ts(row["deleted_at"]),
            "totalChars": total_chars,
            "truncated": truncated,
        },
    }


def offline_note_tags(conn: sqlite3.Connection) -> dict[str, Any]:
    if not table_exists(conn, "journal"):
        return {"source": "sqlite_offline", "tags": []}
    cols = {r["name"] for r in conn.execute("PRAGMA table_info(journal)").fetchall()}
    where = "deleted_at IS NULL" if "deleted_at" in cols else "1=1"
    rows = conn.execute(f"SELECT COALESCE(tags,'[]') AS tags FROM journal WHERE {where}").fetchall()
    counts: dict[str, int] = {}
    for r in rows:
        for t in parse_json_list(r["tags"]):
            ts = str(t).strip()
            if ts:
                counts[ts] = counts.get(ts, 0) + 1
    tags = [{"tag": k, "count": v} for k, v in sorted(counts.items(), key=lambda kv: (-kv[1], kv[0]))]
    return {"source": "sqlite_offline", "tags": tags}


# ---- TrendShift / GitHub Trends & Favorites ----


def offline_trends_boards(conn: sqlite3.Connection) -> dict[str, Any]:
    if not table_exists(conn, "snapshots"):
        return {"source": "sqlite_offline", "boards": []}
    rows = conn.execute(
        """
        SELECT source,
               MAX(snapshot_date) AS latest_date,
               COUNT(DISTINCT snapshot_date) AS date_count,
               COUNT(*) AS total_rows
        FROM snapshots
        GROUP BY source
        ORDER BY source ASC
        """
    ).fetchall()
    boards = []
    for r in rows:
        latest = str(r["latest_date"] or "")
        item_count = conn.execute(
            "SELECT COUNT(*) FROM snapshots WHERE source = ? AND snapshot_date = ?",
            (r["source"], latest),
        ).fetchone()[0]
        boards.append(
            {
                "source": r["source"],
                "latestDate": latest,
                "dateCount": int(r["date_count"]),
                "itemCount": int(item_count),
                "totalRows": int(r["total_rows"]),
            }
        )
    return {"source": "sqlite_offline", "boards": boards}


def _row_to_trend_item(r: sqlite3.Row) -> dict[str, Any]:
    return {
        "source": r["source"],
        "snapshotDate": str(r["snapshot_date"] or ""),
        "rank": int(r["rank"] or 0),
        "repo": r["repo"],
        "repoUrl": r["repo_url"],
        "score": r["score"],
        "stars": r["stars"],
        "forks": r["forks"],
        "starsGained": r["stars_gained"],
        "forksGained": r["forks_gained"],
        "language": r["language"] or "",
        "description": r["description"] or "",
        "descriptionZh": r["description_zh"] or "",
        "problemSolvedZh": r["problem_solved_zh"] or "",
        "firstSeenAt": str(r["first_seen_at"] or ""),
        "tags": [str(t) for t in parse_json_list(r["tags"]) if str(t).strip()],
        "periodLabel": r["period_label"] or "",
        "licenseName": r["license_name"] or "",
        "mentionPlatforms": [str(m) for m in parse_json_list(r["mention_platforms"]) if str(m).strip()],
    }


def offline_trends_list(
    conn: sqlite3.Connection,
    *,
    source: str = "",
    q: str = "",
    language: str = "",
    tag: str = "",
    only_new: bool = False,
    limit: int = 25,
) -> dict[str, Any]:
    limit = clamp(limit, 1, 100)
    if not table_exists(conn, "snapshots"):
        return {"source": "sqlite_offline", "items": [], "total": 0}

    has_profiles = table_exists(conn, "repo_profiles")
    # Pick latest snapshot_date per requested source (or across all sources).
    if source.strip():
        latest_row = conn.execute(
            "SELECT MAX(snapshot_date) AS d FROM snapshots WHERE source = ?",
            (source.strip(),),
        ).fetchone()
        latest_date = str(latest_row["d"] or "") if latest_row and latest_row["d"] else ""
        if not latest_date:
            return {"source": "sqlite_offline", "items": [], "total": 0}
        date_filter = "s.source = ? AND s.snapshot_date = ?"
        args: list[Any] = [source.strip(), latest_date]
    else:
        date_filter = (
            "s.snapshot_date = (SELECT MAX(s2.snapshot_date) FROM snapshots s2 WHERE s2.source = s.source)"
        )
        args = []

    if has_profiles:
        sql = f"""
            SELECT s.source, s.snapshot_date, s.rank, s.repo, s.repo_url,
                   s.score, s.stars, s.forks, s.stars_gained, s.forks_gained,
                   s.language, s.description, s.tags, s.period_label, s.license_name,
                   s.mention_platforms,
                   COALESCE(p.description_zh, '') AS description_zh,
                   COALESCE(p.problem_solved_zh, '') AS problem_solved_zh,
                   COALESCE(p.first_seen_at, '') AS first_seen_at
            FROM snapshots s
            LEFT JOIN repo_profiles p ON p.repo = s.repo
            WHERE {date_filter}
            ORDER BY s.source ASC, s.rank ASC
        """
    else:
        sql = f"""
            SELECT s.source, s.snapshot_date, s.rank, s.repo, s.repo_url,
                   s.score, s.stars, s.forks, s.stars_gained, s.forks_gained,
                   s.language, s.description, s.tags, s.period_label, s.license_name,
                   s.mention_platforms,
                   '' AS description_zh,
                   '' AS problem_solved_zh,
                   '' AS first_seen_at
            FROM snapshots s
            WHERE {date_filter}
            ORDER BY s.source ASC, s.rank ASC
        """

    rows = conn.execute(sql, args).fetchall()
    ql = q.strip().lower()
    lang_l = language.strip().lower()
    tag_l = tag.strip().lower()

    items: list[dict[str, Any]] = []
    for r in rows:
        item = _row_to_trend_item(r)
        if lang_l and item["language"].lower() != lang_l:
            continue
        if tag_l and not any(t.lower() == tag_l for t in item["tags"]):
            continue
        if only_new and item["firstSeenAt"] != item["snapshotDate"]:
            continue
        if ql:
            hay = " ".join(
                [
                    item["repo"],
                    item["description"],
                    item["descriptionZh"],
                    item["problemSolvedZh"],
                    " ".join(item["tags"]),
                ]
            ).lower()
            if ql not in hay:
                continue
        items.append(item)

    total = len(items)
    return {
        "source": "sqlite_offline",
        "items": items[:limit],
        "total": total,
    }


def offline_trends_repo(conn: sqlite3.Connection, repo: str) -> dict[str, Any]:
    repo_name = repo.strip()
    if not repo_name:
        raise QueryError("INVALID_ARGUMENT", "repo argument is required (owner/name)", source="sqlite_offline")

    profile: Optional[dict[str, Any]] = None
    if table_exists(conn, "repo_profiles"):
        pr = conn.execute(
            "SELECT repo, repo_url, COALESCE(description_zh,'') AS description_zh, "
            "COALESCE(problem_solved_zh,'') AS problem_solved_zh, "
            "COALESCE(first_seen_at,'') AS first_seen_at, "
            "COALESCE(first_seen_source,'') AS first_seen_source, "
            "COALESCE(profile_updated_at,'') AS profile_updated_at, "
            "COALESCE(raw_description,'') AS raw_description "
            "FROM repo_profiles WHERE repo = ?",
            (repo_name,),
        ).fetchone()
        if pr is not None:
            profile = {
                "repo": pr["repo"],
                "repoUrl": pr["repo_url"],
                "descriptionZh": pr["description_zh"],
                "problemSolvedZh": pr["problem_solved_zh"],
                "firstSeenAt": str(pr["first_seen_at"]),
                "firstSeenSource": pr["first_seen_source"],
                "profileUpdatedAt": str(pr["profile_updated_at"]),
                "rawDescription": pr["raw_description"],
            }

    history: list[dict[str, Any]] = []
    if table_exists(conn, "snapshots"):
        rows = conn.execute(
            """
            SELECT source, snapshot_date, rank, repo, repo_url,
                   score, stars, forks, stars_gained, forks_gained,
                   language, description, tags, period_label, license_name,
                   mention_platforms
            FROM snapshots
            WHERE repo = ?
            ORDER BY snapshot_date DESC, source ASC
            LIMIT 30
            """,
            (repo_name,),
        ).fetchall()
        for r in rows:
            history.append(
                {
                    "source": r["source"],
                    "snapshotDate": str(r["snapshot_date"] or ""),
                    "rank": int(r["rank"] or 0),
                    "repo": r["repo"],
                    "repoUrl": r["repo_url"],
                    "score": r["score"],
                    "stars": r["stars"],
                    "forks": r["forks"],
                    "starsGained": r["stars_gained"],
                    "forksGained": r["forks_gained"],
                    "language": r["language"] or "",
                    "description": r["description"] or "",
                    "tags": [str(t) for t in parse_json_list(r["tags"]) if str(t).strip()],
                    "periodLabel": r["period_label"] or "",
                    "licenseName": r["license_name"] or "",
                    "mentionPlatforms": [str(m) for m in parse_json_list(r["mention_platforms"]) if str(m).strip()],
                }
            )

    favorite: Optional[dict[str, Any]] = None
    if table_exists(conn, "favorites"):
        fr = conn.execute(
            "SELECT repo, source, repo_url, language, description, description_zh, "
            "problem_solved_zh, tags, stars, forks, score, note, created_at "
            "FROM favorites WHERE repo = ?",
            (repo_name,),
        ).fetchone()
        if fr is not None:
            favorite = {
                "repo": fr["repo"],
                "source": fr["source"],
                "repoUrl": fr["repo_url"],
                "language": fr["language"],
                "description": fr["description"],
                "descriptionZh": fr["description_zh"],
                "problemSolvedZh": fr["problem_solved_zh"],
                "tags": [str(t) for t in parse_json_list(fr["tags"]) if str(t).strip()],
                "stars": fr["stars"],
                "forks": fr["forks"],
                "score": fr["score"],
                "note": fr["note"],
                "createdAt": parse_ts(fr["created_at"]),
            }

    if profile is None and not history and favorite is None:
        raise QueryError("NOT_FOUND", f"Repository '{repo_name}' not found in local database", source="sqlite_offline")

    return {
        "source": "sqlite_offline",
        "repo": repo_name,
        "profile": profile,
        "latest": history[0] if history else None,
        "history": history,
        "isFavorite": favorite is not None,
        "favorite": favorite,
    }


def offline_favorites_list(conn: sqlite3.Connection, *, q: str = "", limit: int = 50) -> dict[str, Any]:
    limit = clamp(limit, 1, 200)
    if not table_exists(conn, "favorites"):
        return {"source": "sqlite_offline", "items": [], "total": 0}

    rows = conn.execute(
        "SELECT repo, source, repo_url, language, description, description_zh, "
        "problem_solved_zh, tags, stars, forks, score, note, created_at "
        "FROM favorites ORDER BY id DESC"
    ).fetchall()
    ql = q.strip().lower()
    items: list[dict[str, Any]] = []
    for r in rows:
        item = {
            "repo": r["repo"],
            "source": r["source"],
            "repoUrl": r["repo_url"],
            "language": r["language"],
            "description": r["description"],
            "descriptionZh": r["description_zh"],
            "problemSolvedZh": r["problem_solved_zh"],
            "tags": [str(t) for t in parse_json_list(r["tags"]) if str(t).strip()],
            "stars": r["stars"],
            "forks": r["forks"],
            "score": r["score"],
            "note": r["note"],
            "createdAt": parse_ts(r["created_at"]),
        }
        if ql:
            hay = " ".join(
                [
                    item["repo"],
                    item["description"],
                    item["descriptionZh"],
                    item["problemSolvedZh"],
                    item["note"],
                    " ".join(item["tags"]),
                ]
            ).lower()
            if ql not in hay:
                continue
        items.append(item)
    return {"source": "sqlite_offline", "items": items[:limit], "total": len(items)}


# ---- AI News (offline SQLite cache ONLY — zero network calls) ----


def _decode_cache_body(raw_body: Any) -> Any:
    if raw_body is None:
        return None
    if isinstance(raw_body, (bytes, bytearray, memoryview)):
        text = bytes(raw_body).decode("utf-8", errors="replace")
    else:
        text = str(raw_body)
    try:
        return json.loads(text)
    except json.JSONDecodeError:
        return {"raw": text}


def _offline_ainews_envelope(
    row: Optional[sqlite3.Row],
    *,
    refresh: bool = False,
    data_override: Any = None,
    has_override: bool = False,
    extra: Optional[dict[str, Any]] = None,
) -> dict[str, Any]:
    now_unix = int(dt.datetime.now(tz=dt.timezone.utc).timestamp())
    hint = (
        "BailiDesk is not running. Showing local SQLite cache with zero network calls; "
        "start BailiDesk to fetch fresh AI news."
    )
    if refresh:
        hint = "Offline mode ignores --refresh (zero network calls). Start BailiDesk to refresh AI news."

    if row is None:
        out: dict[str, Any] = {
            "source": "sqlite_offline_cache",
            "cacheKey": None,
            "fetchedAt": None,
            "expiresAt": None,
            "stale": True,
            "refreshIgnored": bool(refresh),
            "hint": "No matching AI news cache entry found locally. Start BailiDesk to fetch AI news.",
            "data": data_override if has_override else None,
        }
        if extra:
            out.update(extra)
        return out

    fetched_at = parse_ts(row["fetched_at"])
    expires_at = parse_ts(row["expires_at"])
    stale = now_unix >= expires_at if expires_at > 0 else True
    data = data_override if has_override else _decode_cache_body(row["body"])
    out = {
        "source": "sqlite_offline_cache",
        "cacheKey": row["cache_key"],
        "fetchedAt": iso_utc(fetched_at),
        "expiresAt": iso_utc(expires_at),
        "stale": stale,
        "refreshIgnored": bool(refresh),
        "hint": hint,
        "data": data,
    }
    if extra:
        out.update(extra)
    return out


def _pick_cache_row(conn: sqlite3.Connection, prefix: str, required_params: Optional[dict[str, str]] = None) -> Optional[sqlite3.Row]:
    if not table_exists(conn, "ainews_cache"):
        return None
    rows = conn.execute(
        "SELECT cache_key, body, etag, fetched_at, expires_at "
        "FROM ainews_cache WHERE cache_key LIKE ? ORDER BY fetched_at DESC",
        (prefix + "%",),
    ).fetchall()
    if not rows:
        return None
    if not required_params:
        return rows[0]

    # Prefer rows whose query params match all requested filters.
    best_match: Optional[sqlite3.Row] = None
    best_score = -1
    for r in rows:
        key = str(r["cache_key"])
        parsed = urllib.parse.urlparse(key)
        qp = urllib.parse.parse_qs(parsed.query)
        score = 0
        for k, v in required_params.items():
            if not v:
                continue
            vals = qp.get(k, [])
            if vals and vals[0].lower() == v.lower():
                score += 1
        if score > best_score:
            best_score = score
            best_match = r
    return best_match if best_match is not None else rows[0]


def offline_ainews_items(
    conn: sqlite3.Connection,
    *,
    mode: str = "",
    window: str = "",
    category: str = "",
    q: str = "",
    lang: str = "",
    limit: int = 30,
    refresh: bool = False,
) -> dict[str, Any]:
    row = _pick_cache_row(
        conn,
        "/api/v1/items",
        {"mode": mode, "window": window, "category": category, "lang": lang},
    )
    if row is None:
        return _offline_ainews_envelope(None, refresh=refresh)

    decoded = _decode_cache_body(row["body"])
    if isinstance(decoded, dict) and isinstance(decoded.get("items"), list):
        items = decoded["items"]
        if category.strip():
            cat_l = category.strip().lower()
            items = [it for it in items if isinstance(it, dict) and str(it.get("category", "")).lower() == cat_l]
        if q.strip():
            ql = q.strip().lower()
            items = [
                it
                for it in items
                if isinstance(it, dict)
                and ql in json.dumps(it, ensure_ascii=False).lower()
            ]
        decoded = dict(decoded)
        decoded["items"] = items[: clamp(limit, 1, 100)]
    return _offline_ainews_envelope(row, refresh=refresh, data_override=decoded, has_override=True)


def offline_ainews_daily(
    conn: sqlite3.Connection,
    *,
    date: str = "",
    lang: str = "",
    refresh: bool = False,
) -> dict[str, Any]:
    d = date.strip()
    if d.lower() == "list":
        row = _pick_cache_row(conn, "/api/v1/dailies?", {"lang": lang})
        if row is None:
            row = _pick_cache_row(conn, "/api/v1/dailies", {"lang": lang})
    elif d:
        row = _pick_cache_row(conn, f"/api/v1/dailies/{d}", {"lang": lang})
    else:
        row = _pick_cache_row(conn, "/api/v1/dailies/latest", {"lang": lang})
        if row is None:
            # Fallback to any cached dated daily.
            row = _pick_cache_row(conn, "/api/v1/dailies/20", {"lang": lang})
    return _offline_ainews_envelope(row, refresh=refresh)


def offline_ainews_hot(
    conn: sqlite3.Connection,
    *,
    story_id: str = "",
    lang: str = "",
    refresh: bool = False,
) -> dict[str, Any]:
    sid = story_id.strip()
    if sid:
        row = _pick_cache_row(conn, f"/api/v1/stories/{urllib.parse.quote(sid, safe='')}", {"lang": lang})
    else:
        row = _pick_cache_row(conn, "/api/v1/hot-topics", {"lang": lang})
    return _offline_ainews_envelope(row, refresh=refresh)


def offline_ainews_resets(
    conn: sqlite3.Connection,
    *,
    provider: str = "",
    recent_only: bool = False,
    refresh: bool = False,
) -> dict[str, Any]:
    provider_paths = {
        "codex": "/api/v1/codex-resets",
        "antigravity": "/api/v1/antigravity-resets",
        "claude": "/api/v1/claude-resets",
        "grok-bot": "/api/v1/grok-bot-resets",
    }
    p = provider.strip().lower()
    if p and p in provider_paths:
        base = provider_paths[p]
        row = _pick_cache_row(conn, base + "/recent") if recent_only else None
        if row is None:
            row = _pick_cache_row(conn, base)
        return _offline_ainews_envelope(row, refresh=refresh, extra={"provider": p})

    # If no specific provider requested, return latest cached entry across providers.
    candidates: list[sqlite3.Row] = []
    for prov, base in provider_paths.items():
        r = _pick_cache_row(conn, base + "/recent") if recent_only else None
        if r is None:
            r = _pick_cache_row(conn, base)
        if r is not None:
            candidates.append(r)
    if not candidates:
        return _offline_ainews_envelope(None, refresh=refresh)
    candidates.sort(key=lambda r: parse_ts(r["fetched_at"]), reverse=True)
    return _offline_ainews_envelope(candidates[0], refresh=refresh)


# ---- Todos / Check-ins / Countdowns ----


def offline_todos_list(
    conn: sqlite3.Connection,
    *,
    status: str = "",
    q: str = "",
    limit: int = 50,
) -> dict[str, Any]:
    limit = clamp(limit, 1, 200)
    if not table_exists(conn, "todos"):
        return {"source": "sqlite_offline", "items": [], "stats": {}, "total": 0}

    cols = {r["name"] for r in conn.execute("PRAGMA table_info(todos)").fetchall()}
    status_expr = "status" if "status" in cols else "CASE WHEN done = 1 THEN 'done' ELSE 'todo' END AS status"
    note_expr = "note" if "note" in cols else "'' AS note"
    due_expr = "due_at" if "due_at" in cols else "0 AS due_at"
    prio_expr = "priority" if "priority" in cols else "1 AS priority"
    focus_expr = "focus_total_sec" if "focus_total_sec" in cols else "0 AS focus_total_sec"

    rows = conn.execute(
        f"SELECT id, parent_id, title, done, {status_expr}, created_at, done_at, "
        f"order_no, {note_expr}, {due_expr}, {prio_expr}, {focus_expr} "
        f"FROM todos ORDER BY order_no DESC, id DESC"
    ).fetchall()

    stats: dict[str, int] = {"total": 0, "todo": 0, "in_progress": 0, "done": 0, "dropped": 0, "frozen": 0}
    sf = status.strip().lower()
    ql = q.strip().lower()
    items: list[dict[str, Any]] = []
    for r in rows:
        st = str(r["status"] or ("done" if r["done"] else "todo"))
        stats["total"] += 1
        stats[st] = stats.get(st, 0) + 1
        if sf and st.lower() != sf:
            continue
        title = str(r["title"] or "")
        note = str(r["note"] or "")
        if ql and ql not in (title + " " + note).lower():
            continue
        items.append(
            {
                "id": r["id"],
                "parentId": int(r["parent_id"] or 0),
                "title": title,
                "done": bool(r["done"]),
                "status": st,
                "createdAt": parse_ts(r["created_at"]),
                "doneAt": parse_ts(r["done_at"]),
                "orderNo": int(r["order_no"] or 0),
                "note": note,
                "dueAt": parse_ts(r["due_at"]),
                "priority": int(r["priority"] or 1),
                "focusTotalSec": int(r["focus_total_sec"] or 0),
            }
        )
    return {
        "source": "sqlite_offline",
        "items": items[:limit],
        "total": len(items),
        "stats": stats,
    }


def _compute_streaks(days_set: set[str]) -> tuple[int, int]:
    if not days_set:
        return 0, 0
    sorted_days = sorted(days_set)
    best = 0
    cur = 0
    prev_date: Optional[dt.date] = None
    for d in sorted_days:
        try:
            cd = dt.date.fromisoformat(d)
        except ValueError:
            continue
        if prev_date is not None and (cd - prev_date).days == 1:
            cur += 1
        else:
            cur = 1
        best = max(best, cur)
        prev_date = cd

    today = dt.date.today()
    anchor = today if today.isoformat() in days_set else (today - dt.timedelta(days=1))
    current = 0
    while anchor.isoformat() in days_set:
        current += 1
        anchor -= dt.timedelta(days=1)
    return current, best


def offline_checkins_list(conn: sqlite3.Connection, *, include_archived: bool = False) -> dict[str, Any]:
    if not table_exists(conn, "checkin_goals"):
        return {"source": "sqlite_offline", "items": [], "total": 0}

    where = "1=1" if include_archived else "archived_at = 0"
    goals = conn.execute(
        f"SELECT id, title, duration_days, start_day, end_day, created_at, archived_at, "
        f"COALESCE(renew_count, 0) AS renew_count "
        f"FROM checkin_goals WHERE {where} ORDER BY archived_at ASC, id DESC"
    ).fetchall()

    records_by_goal: dict[int, list[dict[str, Any]]] = {}
    if table_exists(conn, "checkin_records"):
        rec_rows = conn.execute(
            "SELECT id, goal_id, day, at, backfill, streak FROM checkin_records ORDER BY day DESC"
        ).fetchall()
        for rr in rec_rows:
            gid = int(rr["goal_id"])
            records_by_goal.setdefault(gid, []).append(
                {
                    "id": rr["id"],
                    "day": rr["day"],
                    "at": parse_ts(rr["at"]),
                    "backfill": bool(rr["backfill"]),
                    "streak": int(rr["streak"] or 1),
                }
            )

    items = []
    for g in goals:
        gid = int(g["id"])
        recs = records_by_goal.get(gid, [])
        days_set = {r["day"] for r in recs}
        cur_streak, best_streak = _compute_streaks(days_set)
        items.append(
            {
                "id": gid,
                "title": g["title"],
                "durationDays": int(g["duration_days"] or 0),
                "startDay": g["start_day"],
                "endDay": g["end_day"],
                "createdAt": parse_ts(g["created_at"]),
                "archivedAt": parse_ts(g["archived_at"]),
                "renewCount": int(g["renew_count"] or 0),
                "completedDays": len(days_set),
                "currentStreak": cur_streak,
                "bestStreak": best_streak,
                "latestDay": recs[0]["day"] if recs else "",
                "recentRecords": recs[:14],
            }
        )
    return {"source": "sqlite_offline", "items": items, "total": len(items)}


def offline_countdowns_list(
    conn: sqlite3.Connection,
    *,
    q: str = "",
    include_archived: bool = False,
) -> dict[str, Any]:
    if not table_exists(conn, "countdowns"):
        return {"source": "sqlite_offline", "items": [], "total": 0}

    where = "1=1" if include_archived else "archived_at = 0"
    rows = conn.execute(
        f"SELECT id, title, category, calendar_type, all_day, target_year, target_month, target_day, "
        f"target_leap, time_of_day, start_solar_date, recurrence_json, reminders_json, pinned, note, "
        f"created_at, updated_at, archived_at "
        f"FROM countdowns WHERE {where} ORDER BY archived_at ASC, pinned DESC, start_solar_date ASC"
    ).fetchall()

    today = dt.date.today()
    ql = q.strip().lower()
    items = []
    for r in rows:
        title = str(r["title"] or "")
        note = str(r["note"] or "")
        if ql and ql not in (title + " " + note).lower():
            continue
        start_solar = str(r["start_solar_date"] or "")
        days_remaining: Optional[int] = None
        if start_solar:
            try:
                days_remaining = (dt.date.fromisoformat(start_solar) - today).days
            except ValueError:
                pass
        items.append(
            {
                "id": r["id"],
                "title": title,
                "category": r["category"],
                "calendarType": r["calendar_type"],
                "allDay": bool(r["all_day"]),
                "targetYear": int(r["target_year"] or 0),
                "targetMonth": int(r["target_month"] or 0),
                "targetDay": int(r["target_day"] or 0),
                "targetLeap": bool(r["target_leap"]),
                "timeOfDay": r["time_of_day"] or "",
                "startSolarDate": start_solar,
                "daysRemaining": days_remaining,
                "recurrence": parse_json_dict(r["recurrence_json"]),
                "reminders": parse_json_list(r["reminders_json"]),
                "pinned": bool(r["pinned"]),
                "note": note,
                "createdAt": parse_ts(r["created_at"]),
                "updatedAt": parse_ts(r["updated_at"]),
                "archivedAt": parse_ts(r["archived_at"]),
            }
        )
    return {"source": "sqlite_offline", "items": items, "total": len(items)}


# ---- Investment & Stock Research (sensitive, default disabled) ----


def offline_invest_overview(conn: sqlite3.Connection) -> dict[str, Any]:
    holdings: list[dict[str, Any]] = []
    by_type: dict[str, float] = {}
    total_principal = 0.0
    total_balance = 0.0
    total_daily = 0.0
    has_snapshots = table_exists(conn, "invest_snapshots")

    if table_exists(conn, "invest_holdings"):
        rows = conn.execute(
            "SELECT id, platform, code, name, asset_type, buy_date, principal, shares, share_basis, "
            "current_balance, nav, COALESCE(nav_date,'') AS nav_date, note, created_at, updated_at "
            "FROM invest_holdings WHERE archived_at = 0 ORDER BY updated_at DESC"
        ).fetchall()
        for r in rows:
            daily_profit = 0.0
            if has_snapshots:
                sr = conn.execute(
                    "SELECT daily_profit FROM invest_snapshots WHERE holding_id = ? "
                    "ORDER BY CASE WHEN source = 'provider' THEN 0 ELSE 1 END, date DESC, id DESC LIMIT 1",
                    (r["id"],),
                ).fetchone()
                if sr is not None:
                    daily_profit = float(sr["daily_profit"] or 0.0)
            principal = float(r["principal"] or 0.0)
            balance = float(r["current_balance"] or 0.0)
            profit = balance - principal
            profit_rate = (profit / principal) if principal > 0 else 0.0
            asset_type = str(r["asset_type"] or "other")
            total_principal += principal
            total_balance += balance
            total_daily += daily_profit
            by_type[asset_type] = by_type.get(asset_type, 0.0) + balance
            holdings.append(
                {
                    "id": r["id"],
                    "platform": r["platform"],
                    "code": r["code"],
                    "name": r["name"],
                    "assetType": asset_type,
                    "buyDate": r["buy_date"],
                    "principal": principal,
                    "shares": float(r["shares"] or 0.0),
                    "shareBasis": r["share_basis"],
                    "currentBalance": balance,
                    "nav": float(r["nav"] or 0.0),
                    "navDate": r["nav_date"],
                    "dailyProfit": daily_profit,
                    "totalProfit": profit,
                    "profitRate": profit_rate,
                    "note": r["note"],
                    "updatedAt": parse_ts(r["updated_at"]),
                }
            )

    latest_reports: list[dict[str, Any]] = []
    if table_exists(conn, "invest_reports"):
        rr = conn.execute(
            "SELECT id, holding_id, kind, title, content, created_at "
            "FROM invest_reports ORDER BY created_at DESC, id DESC LIMIT 20"
        ).fetchall()
        for r in rr:
            latest_reports.append(
                {
                    "id": r["id"],
                    "holdingId": r["holding_id"],
                    "kind": r["kind"],
                    "title": r["title"],
                    "excerpt": excerpt(str(r["content"] or ""), 200),
                    "createdAt": parse_ts(r["created_at"]),
                }
            )

    total_profit = total_balance - total_principal
    allocation = [
        {
            "assetType": k,
            "balance": v,
            "ratio": (v / total_balance) if total_balance > 0 else 0.0,
        }
        for k, v in sorted(by_type.items(), key=lambda kv: -kv[1])
    ]

    return {
        "source": "sqlite_offline",
        "totals": {
            "principal": total_principal,
            "currentBalance": total_balance,
            "dailyProfit": total_daily,
            "totalProfit": total_profit,
            "profitRate": (total_profit / total_principal) if total_principal > 0 else 0.0,
        },
        "allocation": allocation,
        "holdings": holdings,
        "latestReports": latest_reports,
    }


def offline_stock_research(
    conn: sqlite3.Connection,
    *,
    code: str = "",
    limit: int = 20,
) -> dict[str, Any]:
    limit = clamp(limit, 1, 100)
    norm_code = normalize_stock_code(code)

    analyses: list[dict[str, Any]] = []
    if table_exists(conn, "stock_ai_analyses"):
        if norm_code:
            rows = conn.execute(
                "SELECT id, code, name, mode, model_name, focus, price_at_analysis, change_at_analysis, "
                "pe_at_analysis, pb_at_analysis, sentiment_at_time, decision_json, content, created_at "
                "FROM stock_ai_analyses WHERE code = ? ORDER BY created_at DESC, id DESC LIMIT ?",
                (norm_code, limit),
            ).fetchall()
        else:
            rows = conn.execute(
                "SELECT id, code, name, mode, model_name, focus, price_at_analysis, change_at_analysis, "
                "pe_at_analysis, pb_at_analysis, sentiment_at_time, decision_json, content, created_at "
                "FROM stock_ai_analyses ORDER BY created_at DESC, id DESC LIMIT ?",
                (limit,),
            ).fetchall()

        has_followups = table_exists(conn, "stock_ai_followups")
        for r in rows:
            followups = []
            if has_followups:
                fr = conn.execute(
                    "SELECT id, analysis_id, role, content, model_name, created_at "
                    "FROM stock_ai_followups WHERE analysis_id = ? ORDER BY id ASC",
                    (r["id"],),
                ).fetchall()
                followups = [
                    {
                        "id": f["id"],
                        "role": f["role"],
                        "content": f["content"],
                        "modelName": f["model_name"],
                        "createdAt": parse_ts(f["created_at"]),
                    }
                    for f in fr
                ]
            analyses.append(
                {
                    "id": r["id"],
                    "code": r["code"],
                    "name": r["name"],
                    "mode": r["mode"],
                    "modelName": r["model_name"],
                    "focus": r["focus"],
                    "priceAtAnalysis": float(r["price_at_analysis"] or 0.0),
                    "changeAtAnalysis": float(r["change_at_analysis"] or 0.0),
                    "peAtAnalysis": float(r["pe_at_analysis"] or 0.0),
                    "pbAtAnalysis": float(r["pb_at_analysis"] or 0.0),
                    "sentimentAtTime": float(r["sentiment_at_time"] or 0.0),
                    "decision": parse_json_dict(r["decision_json"]),
                    "content": r["content"],
                    "createdAt": parse_ts(r["created_at"]),
                    "followups": followups,
                }
            )

    policy_digests: list[dict[str, Any]] = []
    if table_exists(conn, "stock_policy_digests"):
        pr = conn.execute(
            "SELECT id, kind, title, source_ref, impacts_json, content, model_name, created_at "
            "FROM stock_policy_digests ORDER BY created_at DESC, id DESC LIMIT ?",
            (limit,),
        ).fetchall()
        for r in pr:
            policy_digests.append(
                {
                    "id": r["id"],
                    "kind": r["kind"],
                    "title": r["title"],
                    "sourceRef": r["source_ref"],
                    "impacts": parse_json_list(r["impacts_json"]),
                    "content": r["content"],
                    "modelName": r["model_name"],
                    "createdAt": parse_ts(r["created_at"]),
                }
            )

    watchlist: list[dict[str, Any]] = []
    if table_exists(conn, "invest_stock_watchlist"):
        has_master = table_exists(conn, "invest_stock_master")
        if has_master:
            wr = conn.execute(
                "SELECT w.code, w.created_at, COALESCE(m.name,'') AS name, "
                "COALESCE(m.exchange,'') AS exchange, COALESCE(m.board,'') AS board, "
                "COALESCE(m.industry,'') AS industry, COALESCE(m.price,0) AS price, "
                "COALESCE(m.change_pct,0) AS change_pct "
                "FROM invest_stock_watchlist w "
                "LEFT JOIN invest_stock_master m ON m.code = w.code "
                "ORDER BY w.created_at DESC"
            ).fetchall()
            for r in wr:
                if norm_code and r["code"] != norm_code:
                    continue
                watchlist.append(
                    {
                        "code": r["code"],
                        "name": r["name"],
                        "exchange": r["exchange"],
                        "board": r["board"],
                        "industry": r["industry"],
                        "price": float(r["price"] or 0.0),
                        "changePct": float(r["change_pct"] or 0.0),
                        "createdAt": parse_ts(r["created_at"]),
                    }
                )
        else:
            wr = conn.execute(
                "SELECT code, created_at FROM invest_stock_watchlist ORDER BY created_at DESC"
            ).fetchall()
            for r in wr:
                if norm_code and r["code"] != norm_code:
                    continue
                watchlist.append(
                    {
                        "code": r["code"],
                        "createdAt": parse_ts(r["created_at"]),
                    }
                )

    return {
        "source": "sqlite_offline",
        "analyses": analyses,
        "policyDigests": policy_digests,
        "watchlist": watchlist,
    }


# ---- Overview & Search ----


def offline_overview(conn: sqlite3.Connection, effective: dict[str, bool]) -> dict[str, Any]:
    summary: dict[str, Any] = {
        "source": "sqlite_offline",
        "effectiveExpose": effective,
    }

    if effective["notes"]:
        notes = offline_notes_list(conn, limit=5)
        summary["notes"] = {
            "total": notes["total"],
            "recent": notes["items"],
        }

    if effective["trendshift"]:
        boards = offline_trends_boards(conn)
        favs = offline_favorites_list(conn, limit=1)
        summary["trendshift"] = {
            "boards": boards["boards"],
            "favoritesCount": favs["total"],
        }

    if effective["ainews"]:
        cache_count = 0
        latest_fetched = None
        if table_exists(conn, "ainews_cache"):
            row = conn.execute("SELECT COUNT(*) AS cnt, MAX(fetched_at) AS latest FROM ainews_cache").fetchone()
            cache_count = int(row["cnt"] or 0)
            latest_fetched = iso_utc(parse_ts(row["latest"]))
        summary["ainews"] = {
            "cacheEntries": cache_count,
            "latestFetchedAt": latest_fetched,
            "offlineCacheOnly": True,
        }

    if effective["todo"]:
        todos = offline_todos_list(conn, limit=5)
        checkins = offline_checkins_list(conn)
        countdowns = offline_countdowns_list(conn)
        summary["todo"] = {
            "stats": todos["stats"],
            "checkinsActive": checkins["total"],
            "countdownsActive": countdowns["total"],
        }

    if effective["invest"]:
        inv = offline_invest_overview(conn)
        sr = offline_stock_research(conn, limit=5)
        summary["invest"] = {
            "holdingsCount": len(inv["holdings"]),
            "totals": inv["totals"],
            "watchlistCount": len(sr["watchlist"]),
            "analysesCount": len(sr["analyses"]),
        }

    return summary


def offline_search(
    conn: sqlite3.Connection,
    effective: dict[str, bool],
    *,
    query: str,
    modules_csv: str = "",
    limit: int = 10,
) -> dict[str, Any]:
    limit = clamp(limit, 1, 20)
    q = query.strip()
    if not q:
        raise QueryError("INVALID_ARGUMENT", "search query cannot be empty", source="sqlite_offline")

    if modules_csv.strip():
        requested = [m.strip().lower() for m in modules_csv.split(",") if m.strip()]
        for m in requested:
            if m in DEFAULT_EXPOSE:
                require_module(effective, m)
    else:
        requested = [m for m, on in effective.items() if on]

    results: dict[str, Any] = {}
    if "notes" in requested and effective["notes"]:
        results["notes"] = offline_notes_list(conn, q=q, limit=limit)["items"]
    if "trendshift" in requested and effective["trendshift"]:
        results["trends"] = offline_trends_list(conn, q=q, limit=limit)["items"]
        results["favorites"] = offline_favorites_list(conn, q=q, limit=limit)["items"]
    if "ainews" in requested and effective["ainews"]:
        ai_res = offline_ainews_items(conn, q=q, limit=limit)
        data = ai_res.get("data")
        if isinstance(data, dict) and isinstance(data.get("items"), list):
            results["ainews"] = data["items"][:limit]
        else:
            results["ainews"] = []
    if "todo" in requested and effective["todo"]:
        results["todos"] = offline_todos_list(conn, q=q, limit=limit)["items"]
        results["countdowns"] = offline_countdowns_list(conn, q=q)["items"][:limit]
    if "invest" in requested and effective["invest"]:
        sr = offline_stock_research(conn, limit=50)
        ql = q.lower()
        inv = offline_invest_overview(conn)
        results["holdings"] = [
            h for h in inv["holdings"] if ql in (h["name"] + " " + h["code"] + " " + h["note"]).lower()
        ][:limit]
        results["stockAnalyses"] = [
            a
            for a in sr["analyses"]
            if ql in (a["code"] + " " + a["name"] + " " + a["content"]).lower()
        ][:limit]

    return {
        "source": "sqlite_offline",
        "query": q,
        "modules": requested,
        "results": results,
    }


def dispatch_offline(args: argparse.Namespace, db_path: Path, token: str) -> dict[str, Any]:
    conn = open_sqlite_ro(db_path)
    try:
        effective = load_offline_policy(conn, token, bool(args.allow_offline_auth))
        cmd = args.command

        if cmd == "overview":
            return offline_overview(conn, effective)
        if cmd == "search":
            return offline_search(conn, effective, query=args.query, modules_csv=args.modules or "", limit=args.limit or 10)
        if cmd == "notes":
            require_module(effective, "notes")
            return offline_notes_list(
                conn,
                q=args.q or "",
                tag=args.tag or "",
                include_deleted=bool(args.include_deleted),
                limit=args.limit or 20,
            )
        if cmd == "note":
            require_module(effective, "notes")
            return offline_note_get(conn, int(args.id), int(args.max_chars or DEFAULT_MAX_CHARS))
        if cmd == "note-tags":
            require_module(effective, "notes")
            return offline_note_tags(conn)
        if cmd == "trends-boards":
            require_module(effective, "trendshift")
            return offline_trends_boards(conn)
        if cmd == "trends":
            require_module(effective, "trendshift")
            return offline_trends_list(
                conn,
                source=args.source or "",
                q=args.q or "",
                language=args.language or "",
                tag=args.tag or "",
                only_new=bool(args.only_new),
                limit=args.limit or 25,
            )
        if cmd == "trends-repo":
            require_module(effective, "trendshift")
            return offline_trends_repo(conn, args.repo)
        if cmd == "favorites":
            require_module(effective, "trendshift")
            return offline_favorites_list(conn, q=args.q or "", limit=args.limit or 50)
        if cmd == "ainews-items":
            require_module(effective, "ainews")
            return offline_ainews_items(
                conn,
                mode=args.mode or "",
                window=args.window or "",
                category=args.category or "",
                q=args.q or "",
                lang=args.lang or "",
                limit=args.limit or 30,
                refresh=bool(args.refresh),
            )
        if cmd == "ainews-daily":
            require_module(effective, "ainews")
            return offline_ainews_daily(
                conn,
                date=args.date or "",
                lang=args.lang or "",
                refresh=bool(args.refresh),
            )
        if cmd == "ainews-hot":
            require_module(effective, "ainews")
            return offline_ainews_hot(
                conn,
                story_id=args.story_id or "",
                lang=args.lang or "",
                refresh=bool(args.refresh),
            )
        if cmd == "ainews-resets":
            require_module(effective, "ainews")
            return offline_ainews_resets(
                conn,
                provider=args.provider or "",
                recent_only=bool(args.recent_only),
                refresh=bool(args.refresh),
            )
        if cmd == "todos":
            require_module(effective, "todo")
            return offline_todos_list(
                conn,
                status=args.status or "",
                q=args.q or "",
                limit=args.limit or 50,
            )
        if cmd == "checkins":
            require_module(effective, "todo")
            return offline_checkins_list(conn, include_archived=bool(args.include_archived))
        if cmd == "countdowns":
            require_module(effective, "todo")
            return offline_countdowns_list(
                conn,
                q=args.q or "",
                include_archived=bool(args.include_archived),
            )
        if cmd == "invest-overview":
            require_module(effective, "invest")
            return offline_invest_overview(conn)
        if cmd == "stock-research":
            require_module(effective, "invest")
            return offline_stock_research(conn, code=args.code or "", limit=args.limit or 20)

        raise QueryError("UNKNOWN_COMMAND", f"Unknown subcommand: {cmd}", source="sqlite_offline")
    finally:
        conn.close()


# ---------------------------------------------------------------------------
# Argument parser
# ---------------------------------------------------------------------------


def build_parser() -> argparse.ArgumentParser:
    common = argparse.ArgumentParser(add_help=False)
    common.add_argument("--offline", action="store_true", default=argparse.SUPPRESS, help="Query SQLite read-only directly")
    common.add_argument("--db", default=argparse.SUPPRESS, help="Path to baili-desk.db")
    common.add_argument("--runtime-file", default=argparse.SUPPRESS, help="Path to mcp-runtime.json")
    common.add_argument("--token", default=argparse.SUPPRESS, help="Bearer token (or BAILIDESK_API_TOKEN)")
    common.add_argument(
        "--allow-offline-auth",
        action="store_true",
        default=argparse.SUPPRESS,
        help="Explicitly allow offline SQLite read when authEnabled=true",
    )

    parser = argparse.ArgumentParser(
        prog="bailidesk_query.py",
        description="Read-only dual-mode query CLI for BailiDesk.",
        parents=[common],
    )
    sub = parser.add_subparsers(dest="command", required=True)

    sub.add_parser("overview", parents=[common], help="Cross-module workbench overview")

    p_search = sub.add_parser("search", parents=[common], help="Search across enabled modules")
    p_search.add_argument("query")
    p_search.add_argument("--modules", default=None)
    p_search.add_argument("--limit", type=int, default=None)

    p_notes = sub.add_parser("notes", parents=[common], help="List notes")
    p_notes.add_argument("--q", default=None)
    p_notes.add_argument("--tag", default=None)
    p_notes.add_argument("--include-deleted", action="store_true")
    p_notes.add_argument("--limit", type=int, default=None)

    p_note = sub.add_parser("note", parents=[common], help="Get a single note by ID")
    p_note.add_argument("id", type=int)
    p_note.add_argument("--max-chars", type=int, default=None)

    sub.add_parser("note-tags", parents=[common], help="List note tags with counts")
    sub.add_parser("trends-boards", parents=[common], help="List TrendShift/GitHub boards")

    p_trends = sub.add_parser("trends", parents=[common], help="List trending repos")
    p_trends.add_argument("--source", default=None)
    p_trends.add_argument("--q", default=None)
    p_trends.add_argument("--language", default=None)
    p_trends.add_argument("--tag", default=None)
    p_trends.add_argument("--only-new", action="store_true")
    p_trends.add_argument("--limit", type=int, default=None)

    p_repo = sub.add_parser("trends-repo", parents=[common], help="Get repo profile and history")
    p_repo.add_argument("repo")

    p_fav = sub.add_parser("favorites", parents=[common], help="List favorited GitHub repos")
    p_fav.add_argument("--q", default=None)
    p_fav.add_argument("--limit", type=int, default=None)

    p_ai_items = sub.add_parser("ainews-items", parents=[common], help="List AI news items")
    p_ai_items.add_argument("--mode", default=None)
    p_ai_items.add_argument("--window", default=None)
    p_ai_items.add_argument("--category", default=None)
    p_ai_items.add_argument("--q", default=None)
    p_ai_items.add_argument("--lang", default=None)
    p_ai_items.add_argument("--limit", type=int, default=None)
    p_ai_items.add_argument("--refresh", action="store_true")

    p_ai_daily = sub.add_parser("ainews-daily", parents=[common], help="Get AI news daily report")
    p_ai_daily.add_argument("--date", default=None)
    p_ai_daily.add_argument("--lang", default=None)
    p_ai_daily.add_argument("--refresh", action="store_true")

    p_ai_hot = sub.add_parser("ainews-hot", parents=[common], help="Get AI hot topics or story timeline")
    p_ai_hot.add_argument("--story-id", default=None)
    p_ai_hot.add_argument("--lang", default=None)
    p_ai_hot.add_argument("--refresh", action="store_true")

    p_ai_resets = sub.add_parser("ainews-resets", parents=[common], help="Get AI quota reset events")
    p_ai_resets.add_argument("--provider", default=None)
    p_ai_resets.add_argument("--recent-only", action="store_true")
    p_ai_resets.add_argument("--refresh", action="store_true")

    p_todos = sub.add_parser("todos", parents=[common], help="List todos and stats")
    p_todos.add_argument("--status", default=None)
    p_todos.add_argument("--q", default=None)
    p_todos.add_argument("--limit", type=int, default=None)

    p_checkins = sub.add_parser("checkins", parents=[common], help="List check-in goals and streaks")
    p_checkins.add_argument("--include-archived", action="store_true")

    p_countdowns = sub.add_parser("countdowns", parents=[common], help="List countdowns")
    p_countdowns.add_argument("--q", default=None)
    p_countdowns.add_argument("--include-archived", action="store_true")

    sub.add_parser("invest-overview", parents=[common], help="Investment ledger overview (sensitive)")

    p_stock = sub.add_parser("stock-research", parents=[common], help="Stock AI research records (sensitive)")
    p_stock.add_argument("--code", default=None)
    p_stock.add_argument("--limit", type=int, default=None)

    return parser


def main(argv: Optional[list[str]] = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    # Fill defaults for global flags suppressed during subparser merge.
    if not hasattr(args, "offline"):
        args.offline = False
    if not hasattr(args, "allow_offline_auth"):
        args.allow_offline_auth = False

    base_dir = default_bailidesk_dir()
    db_path = Path(getattr(args, "db", str(base_dir / "baili-desk.db"))).expanduser()
    runtime_path = Path(getattr(args, "runtime_file", str(base_dir / "mcp-runtime.json"))).expanduser()
    token = str(getattr(args, "token", "") or os.environ.get("BAILIDESK_API_TOKEN", "")).strip()

    try:
        if not args.offline:
            base_url = discover_base_url(runtime_path, db_path)
            if base_url and probe_health(base_url):
                rest_path, rest_params = build_rest_request(args)
                result = call_local_api(base_url, rest_path, rest_params, token)
                emit_json(result)
                return 0

        result = dispatch_offline(args, db_path, token)
        emit_json(result)
        return 0
    except QueryError as exc:
        emit_json(exc.to_dict())
        return exc.exit_code


if __name__ == "__main__":
    raise SystemExit(main())
