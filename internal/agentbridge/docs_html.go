package agentbridge

// offlineDocsHTML is a 100% self-contained, zero-external-URL interactive API
// explorer served at GET /docs. It dynamically loads /openapi.json from the
// same loopback origin and supports Bearer token entry, search, Try-it-out,
// and copy-as-curl.
const offlineDocsHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>BailiDesk Agent Bridge API Docs</title>
<style>
  :root {
    --bg: #0f172a;
    --panel: #1e293b;
    --panel-2: #0b1220;
    --border: #334155;
    --text: #e2e8f0;
    --muted: #94a3b8;
    --accent: #38bdf8;
    --green: #22c55e;
    --amber: #f59e0b;
    --red: #ef4444;
  }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", system-ui, sans-serif;
    background: var(--bg);
    color: var(--text);
    line-height: 1.5;
  }
  header {
    padding: 18px 24px;
    border-bottom: 1px solid var(--border);
    background: var(--panel-2);
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
  }
  header h1 { margin: 0; font-size: 18px; letter-spacing: 0.2px; }
  .badge {
    font-size: 11px;
    padding: 2px 8px;
    border-radius: 999px;
    border: 1px solid var(--border);
    color: var(--muted);
  }
  .badge.ok { color: var(--green); border-color: rgba(34,197,94,.45); }
  .badge.off { color: var(--amber); border-color: rgba(245,158,11,.45); }
  .controls {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    padding: 14px 24px;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
  }
  input, button {
    font: inherit;
    font-size: 13px;
    padding: 7px 10px;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: var(--panel-2);
    color: var(--text);
  }
  input { min-width: 220px; }
  button {
    cursor: pointer;
    background: #1d4ed8;
    border-color: #2563eb;
    color: #fff;
  }
  button.secondary {
    background: var(--panel-2);
    border-color: var(--border);
    color: var(--text);
  }
  button:hover { opacity: 0.92; }
  main { max-width: 1100px; margin: 0 auto; padding: 20px 24px 60px; }
  .card {
    background: var(--panel);
    border: 1px solid var(--border);
    border-radius: 10px;
    margin-bottom: 14px;
    overflow: hidden;
  }
  .card-head {
    padding: 12px 16px;
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    cursor: pointer;
  }
  .method {
    font-size: 11px;
    font-weight: 700;
    padding: 2px 7px;
    border-radius: 5px;
    background: rgba(56,189,248,.16);
    color: var(--accent);
    letter-spacing: .5px;
  }
  .path { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 13px; }
  .summary { color: var(--muted); font-size: 12px; flex: 1 1 260px; }
  .card-body {
    border-top: 1px solid var(--border);
    padding: 14px 16px;
    display: none;
    background: var(--panel-2);
  }
  .card.open .card-body { display: block; }
  .params { display: grid; grid-template-columns: repeat(auto-fill, minmax(230px, 1fr)); gap: 10px; margin-bottom: 12px; }
  .param label { display: block; font-size: 12px; color: var(--muted); margin-bottom: 4px; }
  .param input { width: 100%; min-width: 0; }
  .actions { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 10px; }
  pre {
    margin: 0;
    padding: 12px;
    background: #020617;
    border: 1px solid var(--border);
    border-radius: 8px;
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 12px;
    max-height: 360px;
    overflow: auto;
    white-space: pre-wrap;
    word-break: break-word;
  }
  .empty { color: var(--muted); text-align: center; padding: 40px 0; }
</style>
</head>
<body>
<header>
  <div style="display:flex;align-items:center;gap:10px;flex-wrap:wrap">
    <h1>BailiDesk Local Agent Bridge</h1>
    <span class="badge ok">Read-Only</span>
    <span class="badge" id="verBadge">v-</span>
    <span class="badge" id="mcpBadge">MCP /mcp</span>
  </div>
  <div style="font-size:12px;color:var(--muted)" id="originLabel"></div>
</header>

<div class="controls">
  <input id="searchInput" type="search" placeholder="Search path, tool, module, description..." />
  <input id="tokenInput" type="password" placeholder="Optional Bearer token (bd_...)" />
  <button class="secondary" id="refreshBtn" type="button">Reload Spec</button>
  <a href="/openapi.json" target="_blank" style="color:var(--accent);font-size:13px;align-self:center;text-decoration:none">openapi.json</a>
</div>

<main id="list"><div class="empty">Loading OpenAPI specification...</div></main>

<script>
(function () {
  var origin = window.location.origin;
  document.getElementById("originLabel").textContent = origin;
  var endpoints = [];

  function esc(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function buildURL(ep, values) {
    var path = ep.path;
    var query = [];
    (ep.op.parameters || []).forEach(function (p) {
      var val = (values[p.name] || "").trim();
      if (p.in === "path") {
        path = path.replace("{" + p.name + "}", encodeURIComponent(val));
      } else if (val !== "") {
        query.push(encodeURIComponent(p.name) + "=" + encodeURIComponent(val));
      }
    });
    return origin + path + (query.length ? "?" + query.join("&") : "");
  }

  function buildCurl(url) {
    var tok = document.getElementById("tokenInput").value.trim();
    var cmd = 'curl -sS "' + url.replace(/"/g, '\\"') + '"';
    if (tok) cmd += ' -H "Authorization: Bearer ' + tok.replace(/"/g, '\\"') + '"';
    return cmd;
  }

  function render() {
    var q = document.getElementById("searchInput").value.trim().toLowerCase();
    var container = document.getElementById("list");
    var filtered = endpoints.filter(function (ep) {
      if (!q) return true;
      var hay = [
        ep.path,
        ep.op.operationId || "",
        ep.op.summary || "",
        (ep.op.tags || []).join(" "),
        ep.op["x-mcpTool"] || ""
      ].join(" ").toLowerCase();
      return hay.indexOf(q) >= 0;
    });
    if (!filtered.length) {
      container.innerHTML = '<div class="empty">No matching endpoints.</div>';
      return;
    }
    container.innerHTML = "";
    filtered.forEach(function (ep, idx) {
      var card = document.createElement("div");
      card.className = "card";
      var enabled = ep.op["x-moduleEnabled"] !== false;
      var mod = (ep.op.tags && ep.op.tags[0]) || "core";
      var params = ep.op.parameters || [];

      var head = document.createElement("div");
      head.className = "card-head";
      head.innerHTML =
        '<span class="method">GET</span>' +
        '<span class="path">' + esc(ep.path) + '</span>' +
        '<span class="badge ' + (enabled ? "ok" : "off") + '">' + esc(mod) + (enabled ? "" : " (disabled)") + '</span>' +
        '<span class="summary">' + esc(ep.op.summary || "") + '</span>';
      head.addEventListener("click", function () {
        card.classList.toggle("open");
      });

      var body = document.createElement("div");
      body.className = "card-body";
      var inputs = {};

      if (params.length) {
        var grid = document.createElement("div");
        grid.className = "params";
        params.forEach(function (p) {
          var wrap = document.createElement("div");
          wrap.className = "param";
          var label = document.createElement("label");
          label.textContent = p.name + (p.required ? " *" : "") + " (" + p.in + ")";
          var inp = document.createElement("input");
          inp.placeholder = p.description || "";
          inp.dataset.param = p.name;
          if (p.schema && p.schema.default != null && p.in === "query") {
            inp.value = String(p.schema.default);
          }
          inputs[p.name] = inp;
          wrap.appendChild(label);
          wrap.appendChild(inp);
          grid.appendChild(wrap);
        });
        body.appendChild(grid);
      }

      var actions = document.createElement("div");
      actions.className = "actions";
      var runBtn = document.createElement("button");
      runBtn.type = "button";
      runBtn.textContent = "Try it out";
      var curlBtn = document.createElement("button");
      curlBtn.type = "button";
      curlBtn.className = "secondary";
      curlBtn.textContent = "Copy curl";
      var out = document.createElement("pre");
      out.textContent = "Response will appear here.";

      function collect() {
        var vals = {};
        Object.keys(inputs).forEach(function (k) { vals[k] = inputs[k].value; });
        return vals;
      }

      runBtn.addEventListener("click", function () {
        var url = buildURL(ep, collect());
        var headers = {};
        var tok = document.getElementById("tokenInput").value.trim();
        if (tok) headers["Authorization"] = "Bearer " + tok;
        out.textContent = "Fetching " + url + " ...";
        fetch(url, { headers: headers })
          .then(function (r) {
            return r.text().then(function (txt) {
              var pretty = txt;
              try { pretty = JSON.stringify(JSON.parse(txt), null, 2); } catch (e) {}
              out.textContent = "HTTP " + r.status + "\n\n" + pretty;
            });
          })
          .catch(function (err) {
            out.textContent = "Error: " + err.message;
          });
      });

      curlBtn.addEventListener("click", function () {
        var cmd = buildCurl(buildURL(ep, collect()));
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(cmd).then(function () {
            curlBtn.textContent = "Copied!";
            setTimeout(function () { curlBtn.textContent = "Copy curl"; }, 1200);
          });
        } else {
          out.textContent = cmd;
        }
      });

      actions.appendChild(runBtn);
      actions.appendChild(curlBtn);
      body.appendChild(actions);
      body.appendChild(out);

      if (idx === 0) card.classList.add("open");
      card.appendChild(head);
      card.appendChild(body);
      container.appendChild(card);
    });
  }

  function loadSpec() {
    fetch("/openapi.json")
      .then(function (r) { return r.json(); })
      .then(function (spec) {
        document.getElementById("verBadge").textContent = "v" + ((spec.info && spec.info.version) || "?");
        endpoints = [];
        var paths = spec.paths || {};
        Object.keys(paths).forEach(function (p) {
          if (paths[p].get) endpoints.push({ path: p, op: paths[p].get });
        });
        render();
      })
      .catch(function (err) {
        document.getElementById("list").innerHTML = '<div class="empty">Failed to load spec: ' + esc(err.message) + '</div>';
      });
  }

  document.getElementById("searchInput").addEventListener("input", render);
  document.getElementById("refreshBtn").addEventListener("click", loadSpec);
  loadSpec();
})();
</script>
</body>
</html>
`
