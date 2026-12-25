#!/usr/bin/env python3
"""Unit and integration tests for skills/bailidesk/scripts/bailidesk_query.py."""

from __future__ import annotations

import datetime as dt
import http.server
import importlib.util
import json
import os
import socket
import sqlite3
import subprocess
import sys
import tempfile
import threading
import unittest
import urllib.parse
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent
SCRIPT_PATH = REPO_ROOT / "skills" / "bailidesk" / "scripts" / "bailidesk_query.py"
SKILL_MD_PATH = REPO_ROOT / "skills" / "bailidesk" / "SKILL.md"


def load_query_module():
    spec = importlib.util.spec_from_file_location("bailidesk_query", SCRIPT_PATH)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def get_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def create_fixture_db(
    db_path: Path,
    *,
    modules_cfg: dict[str, Any] | None = None,
    bridge_cfg: dict[str, Any] | None = None,
) -> None:
    conn = sqlite3.connect(str(db_path))
    cur = conn.cursor()

    cur.executescript(
        """
        CREATE TABLE settings (
            k TEXT PRIMARY KEY,
            v TEXT NOT NULL,
            updated_at TIMESTAMP NOT NULL
        );

        CREATE TABLE secrets (
            name TEXT PRIMARY KEY,
            ciphertext BLOB NOT NULL,
            nonce BLOB NOT NULL,
            updated_at TIMESTAMP NOT NULL
        );

        CREATE TABLE journal (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT,
            body TEXT,
            tags TEXT,
            created_at TIMESTAMP NOT NULL,
            updated_at TIMESTAMP NOT NULL,
            deleted_at TIMESTAMP
        );

        CREATE TABLE snapshots (
            source TEXT NOT NULL,
            snapshot_date DATE NOT NULL,
            rank INTEGER NOT NULL,
            repo TEXT NOT NULL,
            repo_url TEXT NOT NULL,
            score BIGINT,
            stars BIGINT,
            forks BIGINT,
            watchers BIGINT,
            stars_gained BIGINT,
            forks_gained BIGINT,
            language TEXT,
            description TEXT,
            repo_created_at TIMESTAMP,
            tags TEXT,
            period_label TEXT,
            best_ranking INTEGER,
            featured_count INTEGER,
            contributors INTEGER,
            license_name TEXT,
            mention_platforms TEXT,
            like_count INTEGER,
            bookmark_count INTEGER,
            trendshift_repo_id BIGINT,
            captured_at TIMESTAMP,
            PRIMARY KEY (source, snapshot_date, repo)
        );

        CREATE TABLE repo_profiles (
            repo TEXT PRIMARY KEY,
            repo_url TEXT NOT NULL,
            description_zh TEXT,
            problem_solved_zh TEXT,
            first_seen_at DATE,
            first_seen_source TEXT,
            profile_updated_at DATE,
            raw_description TEXT
        );

        CREATE TABLE favorites (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            repo TEXT NOT NULL UNIQUE,
            source TEXT NOT NULL DEFAULT '',
            repo_url TEXT NOT NULL DEFAULT '',
            language TEXT NOT NULL DEFAULT '',
            description TEXT NOT NULL DEFAULT '',
            description_zh TEXT NOT NULL DEFAULT '',
            problem_solved_zh TEXT NOT NULL DEFAULT '',
            tags TEXT NOT NULL DEFAULT '[]',
            stars INTEGER NOT NULL DEFAULT 0,
            forks INTEGER NOT NULL DEFAULT 0,
            score INTEGER NOT NULL DEFAULT 0,
            note TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL
        );

        CREATE TABLE ainews_cache (
            cache_key TEXT PRIMARY KEY,
            body BLOB NOT NULL,
            etag TEXT NOT NULL DEFAULT '',
            fetched_at INTEGER NOT NULL,
            expires_at INTEGER NOT NULL
        );

        CREATE TABLE todos (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            parent_id INTEGER NOT NULL DEFAULT 0,
            title TEXT NOT NULL,
            done INTEGER NOT NULL DEFAULT 0,
            status TEXT NOT NULL DEFAULT 'todo',
            created_at INTEGER NOT NULL,
            done_at INTEGER NOT NULL DEFAULT 0,
            order_no INTEGER NOT NULL DEFAULT 0,
            note TEXT NOT NULL DEFAULT '',
            due_at INTEGER NOT NULL DEFAULT 0,
            priority INTEGER NOT NULL DEFAULT 1,
            dropped_at INTEGER NOT NULL DEFAULT 0,
            frozen_at INTEGER NOT NULL DEFAULT 0,
            failed_at INTEGER NOT NULL DEFAULT 0,
            started_at INTEGER NOT NULL DEFAULT 0,
            focus_sec INTEGER NOT NULL DEFAULT 0,
            focus_total_sec INTEGER NOT NULL DEFAULT 0
        );

        CREATE TABLE checkin_goals (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            duration_days INTEGER NOT NULL,
            start_day TEXT NOT NULL,
            end_day TEXT NOT NULL,
            created_at INTEGER NOT NULL,
            archived_at INTEGER NOT NULL DEFAULT 0,
            renew_count INTEGER NOT NULL DEFAULT 0
        );

        CREATE TABLE checkin_records (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            goal_id INTEGER NOT NULL,
            day TEXT NOT NULL,
            day_start INTEGER NOT NULL,
            at INTEGER NOT NULL,
            backfill INTEGER NOT NULL DEFAULT 0,
            streak INTEGER NOT NULL DEFAULT 1,
            stone INTEGER NOT NULL DEFAULT 0,
            cultivation INTEGER NOT NULL DEFAULT 0,
            stone_ledger_id INTEGER NOT NULL DEFAULT 0,
            cultivation_ledger_id INTEGER NOT NULL DEFAULT 0,
            UNIQUE(goal_id, day)
        );

        CREATE TABLE countdowns (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            category TEXT NOT NULL,
            calendar_type TEXT NOT NULL,
            all_day INTEGER NOT NULL DEFAULT 1,
            target_year INTEGER NOT NULL,
            target_month INTEGER NOT NULL,
            target_day INTEGER NOT NULL,
            target_leap INTEGER NOT NULL DEFAULT 0,
            time_of_day TEXT NOT NULL DEFAULT '',
            start_solar_date TEXT NOT NULL,
            recurrence_json TEXT NOT NULL,
            reminders_json TEXT NOT NULL,
            pinned INTEGER NOT NULL DEFAULT 0,
            note TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL,
            updated_at INTEGER NOT NULL,
            archived_at INTEGER NOT NULL DEFAULT 0
        );

        CREATE TABLE invest_holdings (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            platform TEXT NOT NULL,
            code TEXT NOT NULL,
            name TEXT NOT NULL,
            asset_type TEXT NOT NULL,
            buy_date TEXT NOT NULL,
            principal REAL NOT NULL,
            shares REAL NOT NULL DEFAULT 0,
            share_basis TEXT NOT NULL DEFAULT 'nav',
            current_balance REAL NOT NULL,
            nav REAL NOT NULL DEFAULT 0,
            nav_date TEXT NOT NULL DEFAULT '',
            note TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL,
            updated_at INTEGER NOT NULL,
            archived_at INTEGER NOT NULL DEFAULT 0
        );

        CREATE TABLE invest_snapshots (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            holding_id INTEGER NOT NULL,
            date TEXT NOT NULL,
            balance REAL NOT NULL,
            nav REAL NOT NULL DEFAULT 0,
            daily_profit REAL NOT NULL DEFAULT 0,
            cumulative_profit REAL NOT NULL DEFAULT 0,
            source TEXT NOT NULL DEFAULT 'manual',
            created_at INTEGER NOT NULL,
            UNIQUE(holding_id, date)
        );

        CREATE TABLE invest_reports (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            holding_id INTEGER NOT NULL,
            kind TEXT NOT NULL,
            title TEXT NOT NULL,
            content TEXT NOT NULL,
            created_at INTEGER NOT NULL
        );

        CREATE TABLE invest_stock_master (
            code TEXT PRIMARY KEY,
            name TEXT NOT NULL,
            exchange TEXT NOT NULL,
            board TEXT NOT NULL,
            secid TEXT NOT NULL,
            price REAL NOT NULL DEFAULT 0,
            change_pct REAL NOT NULL DEFAULT 0,
            fetched_at INTEGER NOT NULL,
            industry TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE invest_stock_watchlist (
            code TEXT PRIMARY KEY,
            created_at INTEGER NOT NULL
        );

        CREATE TABLE stock_ai_analyses (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            code TEXT NOT NULL,
            name TEXT NOT NULL,
            mode TEXT NOT NULL DEFAULT 'quick',
            model_name TEXT NOT NULL DEFAULT '',
            focus TEXT NOT NULL DEFAULT '',
            price_at_analysis REAL NOT NULL DEFAULT 0,
            change_at_analysis REAL NOT NULL DEFAULT 0,
            pe_at_analysis REAL NOT NULL DEFAULT 0,
            pb_at_analysis REAL NOT NULL DEFAULT 0,
            sentiment_at_time REAL NOT NULL DEFAULT 0,
            decision_json TEXT NOT NULL DEFAULT '{}',
            content TEXT NOT NULL,
            debate_log TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL
        );

        CREATE TABLE stock_ai_followups (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            analysis_id INTEGER NOT NULL,
            role TEXT NOT NULL,
            content TEXT NOT NULL,
            model_name TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL
        );

        CREATE TABLE stock_policy_digests (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            kind TEXT NOT NULL,
            title TEXT NOT NULL,
            source_ref TEXT NOT NULL DEFAULT '',
            impacts_json TEXT NOT NULL DEFAULT '[]',
            content TEXT NOT NULL,
            model_name TEXT NOT NULL DEFAULT '',
            created_at INTEGER NOT NULL
        );
        """
    )

    now_ts = int(dt.datetime.now(tz=dt.timezone.utc).timestamp())
    today = dt.date.today()
    yesterday = today - dt.timedelta(days=1)

    if modules_cfg is not None:
        cur.execute(
            "INSERT INTO settings(k, v, updated_at) VALUES(?, ?, ?)",
            ("modules", json.dumps(modules_cfg), now_ts),
        )
    if bridge_cfg is not None:
        cur.execute(
            "INSERT INTO settings(k, v, updated_at) VALUES(?, ?, ?)",
            ("agentbridge.config", json.dumps(bridge_cfg), now_ts),
        )

    # Secret row that MUST NEVER be read.
    cur.execute(
        "INSERT INTO secrets(name, ciphertext, nonce, updated_at) VALUES(?, ?, ?, ?)",
        ("ai.apiKey", b"SUPER_SECRET_CIPHERTEXT_DO_NOT_READ", b"123456789012", now_ts),
    )

    # Notes: one with int timestamps, one with ISO string timestamp, one soft-deleted.
    cur.execute(
        "INSERT INTO journal(title, body, tags, created_at, updated_at, deleted_at) VALUES(?, ?, ?, ?, ?, NULL)",
        ("MCP 架构笔记", "BailiDesk MCP " + ("A" * 250), json.dumps(["MCP", "架构"]), now_ts - 100, now_ts - 10),
    )
    cur.execute(
        "INSERT INTO journal(title, body, tags, created_at, updated_at, deleted_at) VALUES(?, ?, ?, ?, ?, NULL)",
        ("ISO Timestamp Note", "Testing string timestamp parsing", json.dumps(["MCP", "测试"]), "2026-12-20 08:30:00", "2026-12-21 09:45:00"),
    )
    cur.execute(
        "INSERT INTO journal(title, body, tags, created_at, updated_at, deleted_at) VALUES(?, ?, ?, ?, ?, ?)",
        ("已删除笔记", "回收站内容", json.dumps(["trash"]), now_ts - 500, now_ts - 400, now_ts - 300),
    )

    # TrendShift snapshots + repo_profiles
    cur.execute(
        """
        INSERT INTO snapshots(source, snapshot_date, rank, repo, repo_url, score, stars, forks, stars_gained, forks_gained,
                              language, description, tags, period_label, license_name, mention_platforms)
        VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        """,
        (
            "trendshift",
            "2026-12-24",
            1,
            "acme/mcp-studio",
            "https://github.com/acme/mcp-studio",
            980,
            12000,
            800,
            450,
            30,
            "Go",
            "Local MCP bridge studio",
            json.dumps(["mcp", "agent"]),
            "daily",
            "MIT",
            json.dumps(["github", "x"]),
        ),
    )
    cur.execute(
        """
        INSERT INTO snapshots(source, snapshot_date, rank, repo, repo_url, score, stars, forks, stars_gained, forks_gained,
                              language, description, tags, period_label, license_name, mention_platforms)
        VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        """,
        (
            "trendshift",
            "2026-12-24",
            2,
            "openai/old-tool",
            "https://github.com/openai/old-tool",
            500,
            8000,
            400,
            100,
            10,
            "Python",
            "Classic CLI tool",
            json.dumps(["cli"]),
            "daily",
            "Apache-2.0",
            json.dumps(["github"]),
        ),
    )
    cur.execute(
        "INSERT INTO repo_profiles(repo, repo_url, description_zh, problem_solved_zh, first_seen_at, first_seen_source, profile_updated_at, raw_description) VALUES(?, ?, ?, ?, ?, ?, ?, ?)",
        ("acme/mcp-studio", "https://github.com/acme/mcp-studio", "本地 MCP 调试工作台", "解决本地 Agent 接入难题", "2026-12-24", "trendshift", "2026-12-24", "Local MCP bridge studio"),
    )
    cur.execute(
        "INSERT INTO repo_profiles(repo, repo_url, description_zh, problem_solved_zh, first_seen_at, first_seen_source, profile_updated_at, raw_description) VALUES(?, ?, ?, ?, ?, ?, ?, ?)",
        ("openai/old-tool", "https://github.com/openai/old-tool", "经典工具", "命令行批处理", "2026-12-01", "trendshift", "2026-12-24", "Classic CLI tool"),
    )

    # Favorites
    cur.execute(
        "INSERT INTO favorites(repo, source, repo_url, language, description, description_zh, problem_solved_zh, tags, stars, forks, score, note, created_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
        ("acme/mcp-studio", "trendshift", "https://github.com/acme/mcp-studio", "Go", "Local MCP bridge studio", "本地 MCP 调试工作台", "解决接入", json.dumps(["mcp", "go"]), 12000, 800, 980, "重点关注", now_ts),
    )

    # AI News cache: fresh items, stale daily, dailies list, hot topics, story, resets
    cur.execute(
        "INSERT INTO ainews_cache(cache_key, body, etag, fetched_at, expires_at) VALUES(?, ?, ?, ?, ?)",
        (
            "/api/v1/items?by=published&lang=zh&limit=30&mode=featured&window=24h",
            json.dumps({"items": [
                {"id": "1", "title": "MCP 2.0 发布", "category": "tooling"},
                {"id": "2", "title": "新模型评测", "category": "models"},
            ]}).encode("utf-8"),
            '"e1"',
            now_ts - 60,
            now_ts + 3600,  # fresh
        ),
    )
    cur.execute(
        "INSERT INTO ainews_cache(cache_key, body, etag, fetched_at, expires_at) VALUES(?, ?, ?, ?, ?)",
        (
            "/api/v1/dailies/latest?lang=zh",
            json.dumps({"report": {"date": "2026-12-24", "title": "AI 日报"}}).encode("utf-8"),
            '"e2"',
            now_ts - 7200,
            now_ts - 3600,  # stale
        ),
    )
    cur.execute(
        "INSERT INTO ainews_cache(cache_key, body, etag, fetched_at, expires_at) VALUES(?, ?, ?, ?, ?)",
        (
            "/api/v1/dailies?lang=zh&limit=30",
            json.dumps({"items": [{"date": "2026-12-24"}, {"date": "2026-12-23"}]}).encode("utf-8"),
            '"e3"',
            now_ts - 60,
            now_ts + 3600,
        ),
    )
    cur.execute(
        "INSERT INTO ainews_cache(cache_key, body, etag, fetched_at, expires_at) VALUES(?, ?, ?, ?, ?)",
        (
            "/api/v1/hot-topics?lang=zh",
            json.dumps({"items": [{"id": "story-1", "title": "Agent 协议热点"}]}).encode("utf-8"),
            '"e4"',
            now_ts - 60,
            now_ts + 3600,
        ),
    )
    cur.execute(
        "INSERT INTO ainews_cache(cache_key, body, etag, fetched_at, expires_at) VALUES(?, ?, ?, ?, ?)",
        (
            "/api/v1/stories/story-1?lang=zh",
            json.dumps({"story": {"id": "story-1", "summary": "事件综述"}}).encode("utf-8"),
            '"e5"',
            now_ts - 60,
            now_ts + 3600,
        ),
    )
    cur.execute(
        "INSERT INTO ainews_cache(cache_key, body, etag, fetched_at, expires_at) VALUES(?, ?, ?, ?, ?)",
        (
            "/api/v1/codex-resets/recent",
            json.dumps({"events": [{"id": "r1", "provider": "codex"}]}).encode("utf-8"),
            '"e6"',
            now_ts - 60,
            now_ts + 3600,
        ),
    )

    # Todos
    cur.execute(
        "INSERT INTO todos(title, done, status, created_at, order_no, note, priority) VALUES(?, ?, ?, ?, ?, ?, ?)",
        ("完成 MCP 集成测试", 0, "todo", now_ts, 200, "重点验 401 防绕过", 2),
    )
    cur.execute(
        "INSERT INTO todos(title, done, status, created_at, done_at, order_no, note, priority) VALUES(?, ?, ?, ?, ?, ?, ?, ?)",
        ("写 ADR-0012", 1, "done", now_ts - 3600, now_ts - 1800, 100, "", 1),
    )

    # Check-ins
    cur.execute(
        "INSERT INTO checkin_goals(title, duration_days, start_day, end_day, created_at, archived_at, renew_count) VALUES(?, ?, ?, ?, ?, 0, 1)",
        ("每日阅读", 30, yesterday.isoformat(), (today + dt.timedelta(days=28)).isoformat(), now_ts),
    )
    gid_active = cur.lastrowid
    cur.execute(
        "INSERT INTO checkin_records(goal_id, day, day_start, at, backfill, streak) VALUES(?, ?, ?, ?, 0, 1)",
        (gid_active, yesterday.isoformat(), now_ts - 86400, now_ts - 86400),
    )
    cur.execute(
        "INSERT INTO checkin_records(goal_id, day, day_start, at, backfill, streak) VALUES(?, ?, ?, ?, 0, 2)",
        (gid_active, today.isoformat(), now_ts, now_ts),
    )
    cur.execute(
        "INSERT INTO checkin_goals(title, duration_days, start_day, end_day, created_at, archived_at) VALUES(?, ?, ?, ?, ?, ?)",
        ("旧打卡目标", 7, "2026-11-01", "2026-11-07", now_ts - 500000, now_ts - 10000),
    )

    # Countdowns
    next_week = today + dt.timedelta(days=7)
    cur.execute(
        "INSERT INTO countdowns(title, category, calendar_type, all_day, target_year, target_month, target_day, start_solar_date, recurrence_json, reminders_json, pinned, note, created_at, updated_at, archived_at) VALUES(?, ?, ?, 1, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, 0)",
        ("发版截止日", "work", "solar", next_week.year, next_week.month, next_week.day, next_week.isoformat(), json.dumps({"type": "none"}), json.dumps([{"offsetSec": 86400}]), "v1.0.0 里程碑", now_ts, now_ts),
    )
    cur.execute(
        "INSERT INTO countdowns(title, category, calendar_type, all_day, target_year, target_month, target_day, start_solar_date, recurrence_json, reminders_json, pinned, note, created_at, updated_at, archived_at) VALUES(?, ?, ?, 1, 2026, 10, 1, '2026-10-01', '{}', '[]', 0, '', ?, ?, ?)",
        ("已归档纪念日", "life", "solar", now_ts - 500000, now_ts - 10000, now_ts - 5000),
    )

    # Investment & Stock Research
    cur.execute(
        "INSERT INTO invest_holdings(platform, code, name, asset_type, buy_date, principal, shares, share_basis, current_balance, nav, nav_date, note, created_at, updated_at, archived_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)",
        ("天天基金", "000001", "华夏成长", "mixed", "2026-01-10", 10000.0, 5000.0, "nav", 11200.0, 2.24, "2026-12-23", "定投持仓", now_ts, now_ts),
    )
    hid = cur.lastrowid
    cur.execute(
        "INSERT INTO invest_snapshots(holding_id, date, balance, nav, daily_profit, cumulative_profit, source, created_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?)",
        (hid, "2026-12-23", 11200.0, 2.24, 150.0, 1200.0, "provider", now_ts),
    )
    cur.execute(
        "INSERT INTO invest_reports(holding_id, kind, title, content, created_at) VALUES(?, ?, ?, ?, ?)",
        (hid, "holding_review", "持仓季度复盘", "稳健增长，继续持有。", now_ts),
    )
    cur.execute(
        "INSERT INTO invest_stock_master(code, name, exchange, board, secid, price, change_pct, fetched_at, industry) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)",
        ("600519", "贵州茅台", "SH", "主板", "1.600519", 1600.0, 1.25, now_ts, "白酒"),
    )
    cur.execute(
        "INSERT INTO invest_stock_watchlist(code, created_at) VALUES(?, ?)",
        ("600519", now_ts),
    )
    cur.execute(
        "INSERT INTO stock_ai_analyses(code, name, mode, model_name, focus, price_at_analysis, change_at_analysis, pe_at_analysis, pb_at_analysis, sentiment_at_time, decision_json, content, created_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
        ("600519", "贵州茅台", "deep", "gpt-5", "估值", 1580.0, 0.5, 25.0, 8.0, 62.0, json.dumps({"action": "hold"}), "现金流稳定，关注渠道库存。", now_ts),
    )
    aid = cur.lastrowid
    cur.execute(
        "INSERT INTO stock_ai_followups(analysis_id, role, content, model_name, created_at) VALUES(?, ?, ?, ?, ?)",
        (aid, "user", "分红率如何？", "", now_ts + 10),
    )
    cur.execute(
        "INSERT INTO stock_ai_followups(analysis_id, role, content, model_name, created_at) VALUES(?, ?, ?, ?, ?)",
        (aid, "assistant", "近三年分红率稳定提升。", "gpt-5", now_ts + 20),
    )
    cur.execute(
        "INSERT INTO stock_policy_digests(kind, title, source_ref, impacts_json, content, model_name, created_at) VALUES(?, ?, ?, ?, ?, ?, ?)",
        ("policy", "消费支持政策", "Xinhua", json.dumps([{"sector": "白酒"}]), "提振内需。", "gpt-5", now_ts),
    )

    conn.commit()
    conn.close()


class MockServerHandler(http.server.BaseHTTPRequestHandler):
    auth_mode = "ok"  # "ok" or "401"
    expected_token = ""
    last_requests: list[dict[str, Any]] = []

    def log_message(self, format: str, *args: Any) -> None:  # noqa: A002
        return

    def _send_json(self, code: int, payload: dict[str, Any]) -> None:
        raw = json.dumps(payload, ensure_ascii=False).encode("utf-8")
        self.send_response(code)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_GET(self) -> None:  # noqa: N802
        parsed = urllib.parse.urlparse(self.path)
        if parsed.path == "/health":
            self._send_json(200, {"status": "ok", "app": "BailiDesk"})
            return

        MockServerHandler.last_requests.append(
            {
                "path": parsed.path,
                "query": dict(urllib.parse.parse_qsl(parsed.query)),
                "auth": self.headers.get("Authorization", ""),
                "clientId": self.headers.get("X-BailiDesk-Client-Id", ""),
            }
        )

        if MockServerHandler.auth_mode == "401":
            self._send_json(401, {"error": "unauthorized"})
            return

        if MockServerHandler.expected_token:
            if self.headers.get("Authorization") != f"Bearer {MockServerHandler.expected_token}":
                self._send_json(401, {"error": "invalid token"})
                return

        self._send_json(
            200,
            {
                "path": parsed.path,
                "query": dict(urllib.parse.parse_qsl(parsed.query)),
                "ok": True,
            },
        )


def run_cli(*args: str, env_extra: dict[str, str] | None = None) -> tuple[int, dict[str, Any]]:
    env = os.environ.copy()
    env.pop("BAILIDESK_API_TOKEN", None)
    if env_extra:
        env.update(env_extra)
    proc = subprocess.run(
        [sys.executable, str(SCRIPT_PATH), *args],
        capture_output=True,
        text=True,
        encoding="utf-8",
        env=env,
        timeout=15,
    )
    try:
        data = json.loads(proc.stdout)
    except json.JSONDecodeError as exc:
        raise AssertionError(
            f"CLI did not output valid JSON (rc={proc.returncode}).\nSTDOUT:\n{proc.stdout}\nSTDERR:\n{proc.stderr}"
        ) from exc
    return proc.returncode, data


class BailiDeskSkillTest(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.TemporaryDirectory()
        self.tmp_dir = Path(self.tmp.name)
        self.db_path = self.tmp_dir / "baili-desk.db"
        self.runtime_path = self.tmp_dir / "mcp-runtime.json"
        create_fixture_db(self.db_path)

    def tearDown(self) -> None:
        self.tmp.cleanup()

    def _start_mock_server(self, *, auth_mode: str = "ok", expected_token: str = ""):
        MockServerHandler.auth_mode = auth_mode
        MockServerHandler.expected_token = expected_token
        MockServerHandler.last_requests = []
        server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), MockServerHandler)
        port = server.server_address[1]
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        return port

    def test_skill_md_frontmatter_and_glossary(self) -> None:
        content = SKILL_MD_PATH.read_text(encoding="utf-8")
        self.assertIn("name: bailidesk", content)
        self.assertIn("version: 1.0.0", content)
        for phrase in [
            "Favorites vs Watchlist",
            "Holding Analysis Report vs Stock AI Research Record",
            "Board vs Market Segment vs Industry vs Concept Theme",
            "Note tags vs Repo tags",
            "bailidesk_overview",
            "bailidesk_stock_research",
        ]:
            self.assertIn(phrase, content)

    def test_online_rest_mode_with_runtime_file_and_token(self) -> None:
        port = self._start_mock_server(expected_token="bd_test_secret")
        self.runtime_path.write_text(
            json.dumps({"baseUrl": f"http://127.0.0.1:{port}", "port": port}),
            encoding="utf-8",
        )

        rc, data = run_cli(
            "--db",
            str(self.db_path),
            "--runtime-file",
            str(self.runtime_path),
            "--token",
            "bd_test_secret",
            "notes",
            "--q",
            "MCP",
            "--tag",
            "架构",
            "--limit",
            "5",
        )
        self.assertEqual(rc, 0)
        self.assertEqual(data["source"], "local_api")
        self.assertEqual(data["path"], "/api/v1/notes")
        self.assertEqual(data["query"]["q"], "MCP")
        self.assertEqual(data["query"]["tag"], "架构")
        self.assertEqual(data["query"]["limit"], "5")
        self.assertEqual(MockServerHandler.last_requests[-1]["clientId"], "bailidesk-skill")
        self.assertEqual(MockServerHandler.last_requests[-1]["auth"], "Bearer bd_test_secret")

        # Also test env BAILIDESK_API_TOKEN and additional routes.
        rc, data = run_cli(
            "trends",
            "--source",
            "trendshift",
            "--only-new",
            "--db",
            str(self.db_path),
            "--runtime-file",
            str(self.runtime_path),
            env_extra={"BAILIDESK_API_TOKEN": "bd_test_secret"},
        )
        self.assertEqual(rc, 0)
        self.assertEqual(data["source"], "local_api")
        self.assertEqual(data["path"], "/api/v1/trends")
        self.assertEqual(data["query"]["onlyNew"], "true")

        rc, data = run_cli(
            "--db",
            str(self.db_path),
            "--runtime-file",
            str(self.runtime_path),
            "--token",
            "bd_test_secret",
            "note",
            "42",
            "--max-chars",
            "1234",
        )
        self.assertEqual(rc, 0)
        self.assertEqual(data["path"], "/api/v1/notes/42")
        self.assertEqual(data["query"]["maxChars"], "1234")

    def test_401_anti_bypass_does_not_fallback_to_sqlite(self) -> None:
        port = self._start_mock_server(auth_mode="401")
        self.runtime_path.write_text(
            json.dumps({"baseUrl": f"http://127.0.0.1:{port}", "port": port}),
            encoding="utf-8",
        )
        rc, data = run_cli(
            "--db",
            str(self.db_path),
            "--runtime-file",
            str(self.runtime_path),
            "notes",
        )
        self.assertNotEqual(rc, 0)
        self.assertEqual(data["error"], "AUTH_REQUIRED")
        self.assertEqual(data["source"], "local_api")
        self.assertNotIn("items", data)

    def test_offline_fallback_when_server_not_running(self) -> None:
        dead_port = get_free_port()
        self.runtime_path.write_text(
            json.dumps({"baseUrl": f"http://127.0.0.1:{dead_port}", "port": dead_port}),
            encoding="utf-8",
        )
        rc, data = run_cli(
            "--db",
            str(self.db_path),
            "--runtime-file",
            str(self.runtime_path),
            "notes",
        )
        self.assertEqual(rc, 0)
        self.assertEqual(data["source"], "sqlite_offline")
        self.assertEqual(data["total"], 2)

    def test_offline_notes_and_truncation_and_tags(self) -> None:
        rc, data = run_cli("--offline", "--db", str(self.db_path), "notes", "--tag", "MCP")
        self.assertEqual(rc, 0)
        self.assertEqual(data["total"], 2)
        titles = {it["title"] for it in data["items"]}
        self.assertEqual(titles, {"MCP 架构笔记", "ISO Timestamp Note"})
        # Both int and ISO string timestamps parse to positive unix seconds.
        for it in data["items"]:
            self.assertGreater(it["createdAt"], 0)
            self.assertGreater(it["updatedAt"], 0)

        rc, deleted = run_cli("--offline", "--db", str(self.db_path), "notes", "--include-deleted")
        self.assertEqual(rc, 0)
        self.assertEqual(deleted["total"], 1)
        self.assertEqual(deleted["items"][0]["title"], "已删除笔记")

        rc, detail = run_cli("--offline", "--db", str(self.db_path), "note", "1", "--max-chars", "50")
        self.assertEqual(rc, 0)
        self.assertTrue(detail["note"]["truncated"])
        self.assertEqual(len(detail["note"]["body"]), 50)
        self.assertGreater(detail["note"]["totalChars"], 200)

        rc, tags = run_cli("--offline", "--db", str(self.db_path), "note-tags")
        self.assertEqual(rc, 0)
        tag_map = {t["tag"]: t["count"] for t in tags["tags"]}
        self.assertEqual(tag_map["MCP"], 2)
        self.assertNotIn("trash", tag_map)

    def test_offline_trends_and_favorites(self) -> None:
        rc, boards = run_cli("--offline", "--db", str(self.db_path), "trends-boards")
        self.assertEqual(rc, 0)
        self.assertEqual(boards["boards"][0]["source"], "trendshift")
        self.assertEqual(boards["boards"][0]["itemCount"], 2)

        rc, trends = run_cli("--offline", "--db", str(self.db_path), "trends", "--only-new", "--language", "Go")
        self.assertEqual(rc, 0)
        self.assertEqual(trends["total"], 1)
        self.assertEqual(trends["items"][0]["repo"], "acme/mcp-studio")
        self.assertEqual(trends["items"][0]["descriptionZh"], "本地 MCP 调试工作台")

        rc, repo = run_cli("--offline", "--db", str(self.db_path), "trends-repo", "acme/mcp-studio")
        self.assertEqual(rc, 0)
        self.assertTrue(repo["isFavorite"])
        self.assertEqual(len(repo["history"]), 1)

        rc, favs = run_cli("--offline", "--db", str(self.db_path), "favorites", "--q", "重点关注")
        self.assertEqual(rc, 0)
        self.assertEqual(favs["total"], 1)
        self.assertEqual(favs["items"][0]["repo"], "acme/mcp-studio")

    def test_offline_ainews_cache_fresh_and_stale(self) -> None:
        rc, items = run_cli("--offline", "--db", str(self.db_path), "ainews-items", "--category", "tooling", "--limit", "5")
        self.assertEqual(rc, 0)
        self.assertEqual(items["source"], "sqlite_offline_cache")
        self.assertFalse(items["stale"])
        self.assertIsNotNone(items["fetchedAt"])
        self.assertIsNotNone(items["expiresAt"])
        self.assertEqual(len(items["data"]["items"]), 1)
        self.assertEqual(items["data"]["items"][0]["title"], "MCP 2.0 发布")

        rc, daily = run_cli("--offline", "--db", str(self.db_path), "ainews-daily", "--refresh")
        self.assertEqual(rc, 0)
        self.assertEqual(daily["source"], "sqlite_offline_cache")
        self.assertTrue(daily["stale"])
        self.assertTrue(daily["refreshIgnored"])
        self.assertEqual(daily["data"]["report"]["date"], "2026-12-24")

        rc, dlist = run_cli("--offline", "--db", str(self.db_path), "ainews-daily", "--date", "list")
        self.assertEqual(rc, 0)
        self.assertEqual(len(dlist["data"]["items"]), 2)

        rc, hot = run_cli("--offline", "--db", str(self.db_path), "ainews-hot")
        self.assertEqual(rc, 0)
        self.assertEqual(hot["data"]["items"][0]["id"], "story-1")

        rc, story = run_cli("--offline", "--db", str(self.db_path), "ainews-hot", "--story-id", "story-1")
        self.assertEqual(rc, 0)
        self.assertEqual(story["data"]["story"]["summary"], "事件综述")

        rc, resets = run_cli("--offline", "--db", str(self.db_path), "ainews-resets", "--provider", "codex", "--recent-only")
        self.assertEqual(rc, 0)
        self.assertEqual(resets["data"]["events"][0]["provider"], "codex")

    def test_offline_todos_checkins_countdowns(self) -> None:
        rc, todos = run_cli("--offline", "--db", str(self.db_path), "todos", "--status", "todo")
        self.assertEqual(rc, 0)
        self.assertEqual(todos["total"], 1)
        self.assertEqual(todos["stats"]["total"], 2)
        self.assertEqual(todos["stats"]["done"], 1)

        rc, checkins = run_cli("--offline", "--db", str(self.db_path), "checkins")
        self.assertEqual(rc, 0)
        self.assertEqual(checkins["total"], 1)
        self.assertEqual(checkins["items"][0]["currentStreak"], 2)
        self.assertEqual(checkins["items"][0]["bestStreak"], 2)

        rc, checkins_all = run_cli("--offline", "--db", str(self.db_path), "checkins", "--include-archived")
        self.assertEqual(rc, 0)
        self.assertEqual(checkins_all["total"], 2)

        rc, cds = run_cli("--offline", "--db", str(self.db_path), "countdowns")
        self.assertEqual(rc, 0)
        self.assertEqual(cds["total"], 1)
        self.assertEqual(cds["items"][0]["daysRemaining"], 7)

        rc, cds_all = run_cli("--offline", "--db", str(self.db_path), "countdowns", "--include-archived")
        self.assertEqual(rc, 0)
        self.assertEqual(cds_all["total"], 2)

    def test_invest_default_blocked_and_opt_in_enabled(self) -> None:
        # Default: invest MUST be blocked.
        for cmd in (("invest-overview",), ("stock-research",)):
            rc, err = run_cli("--offline", "--db", str(self.db_path), *cmd)
            self.assertNotEqual(rc, 0)
            self.assertEqual(err["error"], "MODULE_DISABLED")
            self.assertEqual(err["module"], "invest")

        # Overview hides invest when disabled.
        rc, ov = run_cli("--offline", "--db", str(self.db_path), "overview")
        self.assertEqual(rc, 0)
        self.assertNotIn("invest", ov)

        # Opt-in via bridge expose=true AND modules.invest=true.
        inv_db = self.tmp_dir / "invest-on.db"
        create_fixture_db(
            inv_db,
            modules_cfg={"notes": True, "trendshift": True, "ainews": True, "todo": True, "invest": True},
            bridge_cfg={"enabled": True, "expose": {"invest": True}},
        )
        rc, inv = run_cli("--offline", "--db", str(inv_db), "invest-overview")
        self.assertEqual(rc, 0)
        self.assertEqual(inv["totals"]["principal"], 10000.0)
        self.assertEqual(inv["totals"]["currentBalance"], 11200.0)
        self.assertEqual(inv["totals"]["dailyProfit"], 150.0)
        self.assertEqual(inv["latestReports"][0]["title"], "持仓季度复盘")

        rc, sr = run_cli("--offline", "--db", str(inv_db), "stock-research", "--code", "SH600519")
        self.assertEqual(rc, 0)
        self.assertEqual(len(sr["analyses"]), 1)
        self.assertEqual(len(sr["analyses"][0]["followups"]), 2)
        self.assertEqual(sr["watchlist"][0]["code"], "600519")
        self.assertEqual(sr["policyDigests"][0]["title"], "消费支持政策")

        # If app module invest=false, even expose.invest=true MUST remain blocked.
        inv_app_off_db = self.tmp_dir / "invest-app-off.db"
        create_fixture_db(
            inv_app_off_db,
            modules_cfg={"notes": True, "invest": False},
            bridge_cfg={"enabled": True, "expose": {"invest": True}},
        )
        rc, err = run_cli("--offline", "--db", str(inv_app_off_db), "invest-overview")
        self.assertNotEqual(rc, 0)
        self.assertEqual(err["error"], "MODULE_DISABLED")

    def test_module_disabled_bridge_disabled_and_auth_enabled_offline(self) -> None:
        # modules.notes=false blocks notes and search --modules notes.
        notes_off_db = self.tmp_dir / "notes-off.db"
        create_fixture_db(notes_off_db, modules_cfg={"notes": False})
        rc, err = run_cli("--offline", "--db", str(notes_off_db), "notes")
        self.assertNotEqual(rc, 0)
        self.assertEqual(err["error"], "MODULE_DISABLED")
        self.assertEqual(err["module"], "notes")

        rc, err = run_cli("--offline", "--db", str(notes_off_db), "search", "MCP", "--modules", "notes")
        self.assertNotEqual(rc, 0)
        self.assertEqual(err["error"], "MODULE_DISABLED")

        # agentbridge.config.enabled=false returns BRIDGE_DISABLED.
        disabled_db = self.tmp_dir / "bridge-off.db"
        create_fixture_db(disabled_db, bridge_cfg={"enabled": False})
        rc, err = run_cli("--offline", "--db", str(disabled_db), "overview")
        self.assertNotEqual(rc, 0)
        self.assertEqual(err["error"], "BRIDGE_DISABLED")

        # agentbridge.config.authEnabled=true returns AUTH_REQUIRED offline without override.
        auth_db = self.tmp_dir / "auth-on.db"
        create_fixture_db(auth_db, bridge_cfg={"enabled": True, "authEnabled": True})
        rc, err = run_cli("--offline", "--db", str(auth_db), "notes")
        self.assertNotEqual(rc, 0)
        self.assertEqual(err["error"], "AUTH_REQUIRED")

        # Explicit --allow-offline-auth succeeds.
        rc, ok = run_cli("--offline", "--allow-offline-auth", "--db", str(auth_db), "notes")
        self.assertEqual(rc, 0)
        self.assertEqual(ok["total"], 2)

    def test_secrets_table_never_accessed(self) -> None:
        src = SCRIPT_PATH.read_text(encoding="utf-8")
        self.assertNotIn("FROM secrets", src)
        self.assertNotIn("from secrets", src.lower())

        mod = load_query_module()
        accessed_tables: set[str] = set()

        def authorizer(action, arg1, arg2, dbname, source):
            if action == sqlite3.SQLITE_READ and arg1:
                accessed_tables.add(arg1)
            return sqlite3.SQLITE_OK

        inv_db = self.tmp_dir / "audit.db"
        create_fixture_db(
            inv_db,
            modules_cfg={"notes": True, "trendshift": True, "ainews": True, "todo": True, "invest": True},
            bridge_cfg={"enabled": True, "expose": {"invest": True}},
        )
        conn = mod.open_sqlite_ro(inv_db)
        conn.set_authorizer(authorizer)
        try:
            eff = mod.load_offline_policy(conn, "", False)
            mod.offline_overview(conn, eff)
            mod.offline_search(conn, eff, query="MCP")
            mod.offline_notes_list(conn)
            mod.offline_note_get(conn, 1)
            mod.offline_note_tags(conn)
            mod.offline_trends_boards(conn)
            mod.offline_trends_list(conn)
            mod.offline_trends_repo(conn, "acme/mcp-studio")
            mod.offline_favorites_list(conn)
            mod.offline_ainews_items(conn)
            mod.offline_ainews_daily(conn)
            mod.offline_ainews_hot(conn)
            mod.offline_ainews_resets(conn)
            mod.offline_todos_list(conn)
            mod.offline_checkins_list(conn)
            mod.offline_countdowns_list(conn)
            mod.offline_invest_overview(conn)
            mod.offline_stock_research(conn)
        finally:
            conn.close()

        self.assertNotIn("secrets", accessed_tables)


if __name__ == "__main__":
    unittest.main(verbosity=2)
