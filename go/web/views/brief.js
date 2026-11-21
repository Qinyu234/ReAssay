// brief 视图：左会话列表、中消息流、右工具事件检查器。
//
// 所有数字都来自 /api/sessions 或 /api/chain；没有接口的东西只留灰色
// 「未接线」。切换会话只切 hidden，不重建列表，也不动中栏滚动位置。

import { el, middleEllipsis } from "../dom.js";

const CHAIN_LIMIT = 500;
const ARG_HEAD_LINES = 6;
const RESULT_HEAD_LINES = 1;
const FAILURE_RE = /^\s*(?:error|err|failed|failure|fatal|panic)(?:\b|:)/i;

function markNumber(node, source) {
  if (!node) return;
  node.setAttribute("data-num", "");
  node.setAttribute("data-source", source);
}

function clearNumber(node) {
  if (!node) return;
  node.removeAttribute("data-num");
  node.removeAttribute("data-source");
}

function errorBlock(err, options = {}) {
  const code = el(
    "span",
    { class: "error-code" },
    err && err.status ? String(err.status) : "ERR",
  );
  if (err && err.status) markNumber(code, options.source || "http");
  const block = el(
    "div",
    { class: "error-block", "data-emphasis": "critical" },
    el("span", { class: "dot" }),
    code,
    el("span", { class: "error-msg" }, (err && err.message) || "请求失败"),
  );
  if (options.slot) block.setAttribute("data-focus-slot", "problem");
  if (options.onRetry) {
    const retry = el("button", { class: "retry-btn", type: "button" }, "重试");
    retry.addEventListener("click", options.onRetry);
    block.append(retry);
  }
  return block;
}

function pad2(value) {
  return String(value).padStart(2, "0");
}

function absoluteTime(ms) {
  const date = new Date(ms);
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(
    date.getHours(),
  )}:${pad2(date.getMinutes())}`;
}

// 相对时间：刚刚 / N 分钟 / N 小时 / N 天；超过 7 天给 MM-DD HH:mm。
function relativeTime(ms) {
  if (!Number.isFinite(ms) || ms <= 0) return "—";
  const delta = Math.max(0, Date.now() - ms);
  const minutes = Math.floor(delta / 60000);
  if (minutes < 1) return "刚刚";
  if (minutes < 60) return `${minutes} 分钟`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} 小时`;
  const days = Math.floor(hours / 24);
  if (days <= 7) return `${days} 天`;
  const date = new Date(ms);
  return `${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(
    date.getHours(),
  )}:${pad2(date.getMinutes())}`;
}

function oneLine(text, limit = 120) {
  const flat = String(text == null ? "" : text).replace(/\s+/g, " ").trim();
  if (flat.length <= limit) return flat;
  return `${flat.slice(0, limit - 1)}…`;
}

function firstLine(text) {
  const raw = String(text == null ? "" : text).replace(/\r\n?/g, "\n");
  for (const line of raw.split("\n")) {
    const trimmed = line.trim();
    if (trimmed) return trimmed;
  }
  return "";
}

function splitLines(text) {
  const raw = String(text == null ? "" : text).replace(/\r\n?/g, "\n");
  if (!raw) return [];
  const lines = raw.split("\n");
  if (lines.length && lines[lines.length - 1] === "") lines.pop();
  return lines;
}

function parseArguments(raw) {
  if (typeof raw !== "string") return { ok: false, value: String(raw ?? "") };
  try {
    return { ok: true, value: JSON.parse(raw) };
  } catch {
    return { ok: false, value: raw };
  }
}

function argumentSummary(raw) {
  const parsed = parseArguments(raw);
  if (!parsed.ok) return oneLine(String(raw || ""), 110) || "—";
  const value = parsed.value;
  if (value && typeof value === "object" && !Array.isArray(value)) {
    if (typeof value.path === "string" && value.path) return oneLine(value.path, 110);
    if (typeof value.script === "string" && value.script) return oneLine(value.script, 110);
    if (typeof value.command === "string" && value.command) {
      return oneLine(value.command, 110);
    }
  }
  let compact;
  try {
    compact = JSON.stringify(value);
  } catch {
    compact = String(value);
  }
  return oneLine(compact || "—", 110);
}

function prettyJSON(raw) {
  const parsed = parseArguments(raw);
  if (!parsed.ok) return { ok: false, text: String(raw || ""), value: null };
  try {
    const text = JSON.stringify(parsed.value, null, 2);
    return { ok: true, text: text == null ? "null" : text, value: parsed.value };
  } catch {
    return { ok: false, text: String(raw || ""), value: null };
  }
}

function isFailureContent(content) {
  return FAILURE_RE.test(String(content || ""));
}

function sortEvents(events) {
  return (events || [])
    .map((event, index) => ({ event, index }))
    .sort((a, b) => {
      const at = Number(a.event.time) || 0;
      const bt = Number(b.event.time) || 0;
      if (at !== bt) return at - bt;
      const as = Number(a.event.seq);
      const bs = Number(b.event.seq);
      if (Number.isFinite(as) && Number.isFinite(bs) && as !== bs) return as - bs;
      return a.index - b.index;
    })
    .map((item) => item.event);
}

function recordPaths(record) {
  const seen = new Set();
  const out = [];
  for (const pair of (record && record.pairs) || []) {
    const side = pair && pair.forward;
    if (!side) continue;
    for (const path of [side.path, side.src, side.dst]) {
      if (!path || seen.has(path)) continue;
      seen.add(path);
      out.push(path);
    }
  }
  return out;
}

function hasInverse(record) {
  return Boolean(
    record &&
      (record.pairs || []).some((pair) => pair && pair.inverse && pair.inverse.kind),
  );
}

function indexCalls(events) {
  const calls = [];
  const byID = new Map();
  for (const event of events) {
    if (event.type !== "message" || event.role !== "assistant") continue;
    for (const call of event.tool_calls || []) {
      const info = { call, event, result: null, orphan: false };
      calls.push(info);
      if (call.id && !byID.has(call.id)) byID.set(call.id, info);
    }
  }
  for (const event of events) {
    if (event.type !== "message" || event.role !== "tool") continue;
    const info = event.tool_call_id ? byID.get(event.tool_call_id) : null;
    if (info && !info.result) info.result = event;
  }
  return calls;
}

// 查询串里可选 tool=<call_id>，让截图脚本能直接落在某个工具事件上。
// 应用骨架会重写 hash 里的状态，所以这个键只放在 search 里；它只作为本视图的
// 初始选区，不参与 URL 状态同步。
function initialToolSelection() {
  const query = new URLSearchParams(window.location.search).get("tool");
  if (query) return query;
  const raw = window.location.hash.replace(/^#/, "");
  const mark = raw.indexOf("?");
  if (mark < 0) return "";
  return new URLSearchParams(raw.slice(mark + 1)).get("tool") || "";
}

export function mount(root, ctx) {
  root.textContent = "";

  let sessions = [];
  let sessionsLoading = true;
  let sessionsError = null;

  let currentSession = ctx.state.session || "";
  let selectedTool = initialToolSelection() || "";
  let autoSelected = false;
  let inspectorKey = "";
  let lastCritical = false;

  let chain = [];
  let chainLoaded = false;
  let chainLoading = false;
  let chainError = null;
  let chainToken = 0;
  let chainTimer = 0;

  const cache = new Map();

  // --- 左：会话列表 -------------------------------------------------------

  const sessionCount = el("span", { class: "pane-sub" }, "…");
  const sessionList = el("div", {
    class: "session-list",
    role: "group",
    "aria-label": "会话列表",
  });
  const left = el(
    "aside",
    { class: "pane left", "data-panel": "left" },
    el(
      "div",
      { class: "pane-head" },
      el("span", { class: "pane-title" }, "会话"),
      sessionCount,
    ),
    sessionList,
  );

  // --- 中：消息流 + 输入框 -------------------------------------------------

  const streamTitle = el("span", { class: "brief-stream-title" }, "—");
  const streamCount = el("span", { class: "pane-sub" }, "");
  const emptyPane = el(
    "div",
    { class: "stream-scroll empty-stream" },
    el("p", { class: "empty" }, "选择会话"),
  );
  const streamViewport = el("div", { class: "brief-streams" }, emptyPane);
  const ask = el("input", {
    class: "brief-ask",
    type: "text",
    placeholder: "未接线",
    disabled: true,
    "aria-disabled": "true",
    "data-unwired": "需要 POST /api/ask",
    "data-text-disabled": "",
    title: "需要 POST /api/ask",
  });
  const center = el(
    "section",
    { class: "pane center brief-center", "data-panel": "center" },
    el(
      "div",
      { class: "pane-head brief-center-head" },
      el("span", { class: "pane-title" }, "消息流"),
      streamTitle,
      streamCount,
    ),
    streamViewport,
    el("div", { class: "brief-askbar" }, ask),
  );

  // --- 右：检查器 ---------------------------------------------------------

  const inspectorSub = el("span", { class: "pane-sub" }, "—");
  const inspectorScroll = el("div", { class: "inspector-scroll" });
  const right = el(
    "aside",
    { class: "pane right", "data-panel": "right" },
    el(
      "div",
      { class: "pane-head" },
      el("span", { class: "pane-title" }, "检查器"),
      inspectorSub,
    ),
    inspectorScroll,
  );

  root.append(left, center, right);

  // --- 会话列表 -----------------------------------------------------------

  function sessionEntry(id) {
    if (!cache.has(id)) {
      cache.set(id, {
        id,
        data: null,
        error: null,
        loading: false,
        built: false,
        dom: null,
        calls: [],
        toolCount: 0,
        loadToken: 0,
      });
    }
    return cache.get(id);
  }

  function updateSessionSelection() {
    for (const row of sessionList.querySelectorAll(".session-row")) {
      const current = row.dataset.session === currentSession;
      row.classList.toggle("current", current);
      row.classList.toggle("selected", current);
      row.setAttribute("data-emphasis", current ? "active" : "passive");
      if (current) {
        row.setAttribute("data-focus-slot", "selection");
        row.setAttribute("aria-current", "true");
      } else {
        row.removeAttribute("data-focus-slot");
        row.removeAttribute("aria-current");
      }
    }
  }

  function renderSessions() {
    sessionList.textContent = "";
    if (sessionsLoading) {
      sessionList.append(el("p", { class: "empty" }, "…"));
      sessionCount.textContent = "…";
      clearNumber(sessionCount);
      return;
    }
    if (sessionsError) {
      sessionList.append(
        errorBlock(sessionsError, {
          source: "sessions",
          onRetry: () => loadSessions(),
        }),
      );
      sessionCount.textContent = "—";
      clearNumber(sessionCount);
      return;
    }
    if (!sessions.length) {
      sessionList.append(el("p", { class: "empty" }, "没有会话"));
      sessionCount.textContent = "0";
      markNumber(sessionCount, "sessions");
      return;
    }

    sessionCount.textContent = String(sessions.length);
    markNumber(sessionCount, "sessions");

    for (const session of sessions) {
      const title = el(
        "span",
        { class: "session-title", title: session.title || session.id },
        session.title || session.id,
      );
      const time = el(
        "span",
        { class: "session-time", title: absoluteTime(session.time) },
        relativeTime(session.time),
      );
      markNumber(time, "sessions");
      const row = el(
        "button",
        {
          class: "session-row",
          type: "button",
          "data-session": session.id,
          "data-emphasis": "passive",
        },
        title,
        time,
      );
      row.addEventListener("click", () => ctx.select("session", session.id));
      sessionList.append(row);
    }
    updateSessionSelection();
  }

  async function loadSessions() {
    if (sessionsLoading && sessions.length) return;
    sessionsLoading = true;
    sessionsError = null;
    renderSessions();
    try {
      const data = await ctx.api.sessions();
      sessions = Array.isArray(data) ? data : [];
    } catch (err) {
      sessionsError = err;
      sessions = [];
    } finally {
      sessionsLoading = false;
      renderSessions();
    }

    if (!currentSession && sessions.length && !autoSelected) {
      autoSelected = true;
      ctx.select("session", sessions[0].id);
    } else if (currentSession) {
      showCurrentSession();
    } else if (!sessions.length) {
      showEmptySession("没有会话");
      renderInspector();
    }
  }

  // --- 中：消息流 ---------------------------------------------------------

  function ensureSessionLoaded(id) {
    const entry = sessionEntry(id);
    if (entry.loading || entry.data || entry.error) return entry;
    entry.loading = true;
    const token = ++entry.loadToken;

    (async () => {
      try {
        const data = await ctx.api.session(id);
        if (token !== entry.loadToken) return;
        entry.data = data;
        entry.error = null;
        entry.calls = indexCalls(sortEvents(data.events || []));
        entry.toolCount = entry.calls.length;
      } catch (err) {
        if (token !== entry.loadToken) return;
        entry.error = err;
        entry.data = null;
        entry.calls = [];
        entry.toolCount = 0;
      } finally {
        if (token !== entry.loadToken) return;
        entry.loading = false;
        if (id === currentSession) {
          buildSessionStream(entry);
          showCurrentSession();
          renderInspector();
        }
      }
    })();
    return entry;
  }

  function retrySession(id) {
    const entry = sessionEntry(id);
    const top = entry.dom ? entry.dom.scrollTop : 0;
    entry.loading = true;
    entry.error = null;
    entry.data = null;
    entry.calls = [];
    entry.toolCount = 0;
    entry.loadToken++;
    buildSessionStream(entry);
    showCurrentSession();
    if (id === currentSession) renderInspector();
    const token = ++entry.loadToken;
    (async () => {
      try {
        const data = await ctx.api.session(id);
        if (token !== entry.loadToken) return;
        entry.data = data;
        entry.calls = indexCalls(sortEvents(data.events || []));
        entry.toolCount = entry.calls.length;
      } catch (err) {
        if (token !== entry.loadToken) return;
        entry.error = err;
      } finally {
        if (token !== entry.loadToken) return;
        entry.loading = false;
        if (id === currentSession) {
          buildSessionStream(entry);
          entry.dom.scrollTop = top;
          showCurrentSession();
          renderInspector();
        }
      }
    })();
  }

  function buildSessionStream(entry) {
    if (!entry.dom) entry.dom = el("div", { class: "stream-scroll" });
    const top = entry.built ? entry.dom.scrollTop : 0;
    entry.dom.textContent = "";

    if (entry.loading) {
      entry.dom.append(el("p", { class: "empty" }, "…"));
    } else if (entry.error) {
      entry.dom.append(
        errorBlock(entry.error, {
          source: "sessions",
          slot: true,
          onRetry: () => retrySession(entry.id),
        }),
      );
    } else if (entry.data) {
      entry.dom.append(buildEvents(entry));
    } else {
      entry.dom.append(el("p", { class: "empty" }, "—"));
    }

    if (!entry.dom.isConnected) streamViewport.append(entry.dom);
    if (entry.built) entry.dom.scrollTop = top;
    entry.built = true;
  }

  function buildEvents(entry) {
    const events = sortEvents((entry.data && entry.data.events) || []);
    const callByID = new Map();
    for (const info of entry.calls) {
      if (info.call.id && !callByID.has(info.call.id)) callByID.set(info.call.id, info);
    }

    const inner = el("div", { class: "stream-inner" });
    if (!events.length) {
      inner.append(el("p", { class: "empty" }, "没有事件"));
      return inner;
    }

    for (const event of events) {
      if (event.type === "message" && event.role === "user") {
        inner.append(
          el(
            "article",
            { class: "msg-user" },
            el("div", { class: "msg-role" }, "用户"),
            el("div", { class: "msg-body" }, event.content || "—"),
          ),
        );
        continue;
      }

      if (event.type === "message" && event.role === "assistant") {
        const block = el("article", { class: "msg-assistant" });
        if (event.content) {
          block.append(
            el("div", { class: "msg-role" }, "助手"),
            el("div", { class: "msg-body" }, event.content),
          );
        }
        for (const call of event.tool_calls || []) {
          block.append(renderToolCall(call));
        }
        if (!block.childNodes.length) {
          block.append(el("div", { class: "msg-role" }, "助手"), el("div", { class: "msg-body" }, "—"));
        }
        inner.append(block);
        continue;
      }

      if (event.type === "message" && event.role === "tool") {
        const info = event.tool_call_id ? callByID.get(event.tool_call_id) : null;
        inner.append(renderToolResult(event, info));
        continue;
      }

      if (event.type === "todo") {
        inner.append(renderTodo(event));
        continue;
      }

      inner.append(renderGeneric(event));
    }
    return inner;
  }

  function renderToolCall(call) {
    const parsed = parseArguments(call.arguments);
    const invalid = !parsed.ok;
    const summary = argumentSummary(call.arguments);
    const row = el(
      "button",
      {
        class: "tool-row",
        type: "button",
        "data-emphasis": "passive",
        "data-call-id": call.id || "",
        "aria-pressed": "false",
        title: invalid ? "参数不是合法 JSON" : call.arguments || "",
      },
      el("span", { class: "tool-name" }, call.name || "tool"),
      el("span", { class: "tool-arg" }, summary),
    );
    row.addEventListener("click", () => {
      if (!call.id) return;
      ctx.select("tool", call.id);
    });
    return row;
  }

  function renderToolResult(event, info) {
    const failed = isFailureContent(event.content);
    const text = firstLine(event.content) || "—";
    const name = info && info.call && info.call.name ? info.call.name : "tool";
    const row = el(
      "div",
      {
        class: `tool-result${failed ? " is-failed" : ""}`,
        title: failed
          ? `失败判定：首行以 Error 开头（接口没有显式状态字段）\n${event.content || ""}`
          : event.content || "",
      },
      el("span", { class: "dot" }),
      el("span", { class: "result-name" }, `↳ ${name}`),
      el("span", { class: "result-text" }, text),
    );
    if (failed) {
      row.append(el("span", { class: "result-word" }, "失败"));
    }
    return row;
  }

  function renderTodo(event) {
    const items = Array.isArray(event.items) ? event.items : [];
    const counts = { pending: 0, in_progress: 0, done: 0 };
    for (const item of items) {
      if (item.status in counts) counts[item.status] += 1;
    }

    const countBadge = (value, label) => {
      const node = el("span", { class: "todo-count" }, `${value} ${label}`);
      markNumber(node, "sessions");
      return node;
    };

    const summary = el(
      "summary",
      { class: "todo-summary" },
      el("span", { class: "todo-caret" }),
      el("span", { class: "todo-label" }, "TODO"),
      countBadge(counts.pending, "待办"),
      countBadge(counts.in_progress, "进行"),
      countBadge(counts.done, "完成"),
    );

    const list = el("ul", { class: "todo-list" });
    if (!items.length) {
      list.append(el("li", { class: "empty" }, "空清单"));
    }
    for (const item of items) {
      const mark = item.status === "done" ? "☑" : item.status === "in_progress" ? "▸" : "☐";
      list.append(
        el(
          "li",
          { class: `todo-item is-${item.status || "pending"}` },
          el("span", { class: "todo-mark" }, mark),
          el("span", { class: "todo-text" }, item.content || "—"),
        ),
      );
    }

    return el(
      "details",
      { class: "todo-block" },
      summary,
      list,
    );
  }

  function renderGeneric(event) {
    const type = event.type || "event";
    const body = event.content || event.role || "";
    return el(
      "div",
      { class: "notice-row" },
      el("span", { class: "notice-label" }, type),
      el("span", { class: "notice-text" }, body || "—"),
    );
  }

  function showCurrentSession() {
    if (!currentSession) {
      showEmptySession();
      return;
    }
    const entry = ensureSessionLoaded(currentSession);
    if (!entry.dom) buildSessionStream(entry);

    for (const child of streamViewport.children) {
      child.hidden = child !== entry.dom;
    }
    if (!entry.dom.isConnected) streamViewport.append(entry.dom);
    entry.dom.hidden = false;

    if (entry.data) {
      streamTitle.textContent = entry.data.title || currentSession;
      streamTitle.title = entry.data.title || currentSession;
      const count = el("span", {}, `${(entry.data.events || []).length} 事件`);
      markNumber(count, "sessions");
      streamCount.textContent = "";
      streamCount.append(count);
    } else {
      streamTitle.textContent = currentSession;
      streamTitle.title = currentSession;
      streamCount.textContent = "";
      clearNumber(streamCount);
    }
    updateToolSelection();
  }

  function showEmptySession(message) {
    for (const child of streamViewport.children) child.hidden = true;
    emptyPane.hidden = false;
    emptyPane.firstElementChild.textContent = message || "选择会话";
    streamTitle.textContent = "—";
    streamTitle.title = "";
    streamCount.textContent = "";
    clearNumber(streamCount);
  }

  // --- 链与对账 -----------------------------------------------------------

  function setChain(records) {
    chain = Array.isArray(records) ? records.filter((record) => record && record.call) : [];
    chainLoaded = true;
  }

  function mergeRecord(record) {
    if (!record || !Number.isFinite(Number(record.seq)) || !record.call) return;
    const seq = Number(record.seq);
    const index = chain.findIndex((item) => Number(item.seq) === seq);
    if (index >= 0) chain[index] = record;
    else chain.push(record);
  }

  function findChainRecord(callID, resultEvent) {
    if (!chainLoaded || !callID) return null;
    const matches = chain.filter((record) => record.call === callID);
    if (!matches.length) return null;
    if (resultEvent && Number.isFinite(Number(resultEvent.fs_seq)) && resultEvent.fs_seq) {
      const exact = matches.find((record) => Number(record.seq) === Number(resultEvent.fs_seq));
      if (exact) return exact;
    }
    return matches.slice().sort((a, b) => Number(a.seq) - Number(b.seq))[0];
  }

  async function loadChain() {
    const token = ++chainToken;
    chainLoading = true;
    chainError = null;
    renderInspector();
    try {
      const data = await ctx.api.chain({ limit: CHAIN_LIMIT });
      if (token !== chainToken) return;
      setChain((data && data.records) || []);
    } catch (err) {
      if (token !== chainToken) return;
      chainError = err;
      chainLoaded = false;
    } finally {
      if (token === chainToken) {
        chainLoading = false;
        renderInspector();
      }
    }
  }

  function retryChain() {
    loadChain();
  }

  function scheduleChainReload() {
    clearTimeout(chainTimer);
    chainTimer = setTimeout(() => loadChain(), 80);
  }

  // --- 右：检查器 ---------------------------------------------------------

  function findSelectedCall(entry) {
    if (!entry || !entry.calls || !selectedTool) return null;
    return entry.calls.find((info) => info.call && info.call.id === selectedTool) || null;
  }

  function inspectKey() {
    return selectedTool ? `tool:${selectedTool}` : `session:${currentSession}`;
  }

  function setInspectorSub(text, title) {
    inspectorSub.textContent = text || "—";
    inspectorSub.title = title || text || "";
  }

  function renderInspector() {
    const nextKey = inspectKey();
    const keepTop = nextKey === inspectorKey ? inspectorScroll.scrollTop : 0;
    const active = document.activeElement;
    const focusKey =
      active && inspectorScroll.contains(active) ? active.getAttribute("data-focus-id") : "";

    inspectorScroll.textContent = "";
    const entry = currentSession ? sessionEntry(currentSession) : null;

    if (!currentSession) {
      setInspectorSub("—");
      inspectorScroll.append(el("p", { class: "empty" }, "未选择会话"));
    } else if (selectedTool) {
      const info = findSelectedCall(entry);
      if (!info) {
        setInspectorSub(middleEllipsis(selectedTool, 34), selectedTool);
        if (entry && entry.loading) {
          inspectorScroll.append(el("p", { class: "empty" }, "…"));
        } else {
          inspectorScroll.append(el("p", { class: "empty" }, "找不到这条工具事件"));
        }
      } else {
        setInspectorSub(middleEllipsis(info.call.id || selectedTool, 34), info.call.id || selectedTool);
        renderToolInspector(info);
      }
    } else {
      setInspectorSub(currentSession, currentSession);
      renderOverview(entry);
    }

    inspectorKey = nextKey;
    inspectorScroll.scrollTop = keepTop;
    if (focusKey) {
      const again = inspectorScroll.querySelector(`[data-focus-id="${focusKey}"]`);
      if (again) again.focus({ preventScroll: true });
    }

    const critical = Boolean(
      selectedTool &&
        entry &&
        entry.data &&
        chainLoaded &&
        !chainError &&
        !findChainRecord(
          selectedTool,
          (findSelectedCall(entry) || {}).result,
        ),
    );
    if (critical !== lastCritical) {
      lastCritical = critical;
      window.dispatchEvent(
        new CustomEvent("reassay:critical", {
          detail: { mode: "brief", critical },
        }),
      );
    }
  }

  function renderOverview(entry) {
    if (!entry) {
      inspectorScroll.append(el("p", { class: "empty" }, "—"));
      return;
    }
    if (entry.loading) {
      inspectorScroll.append(el("p", { class: "empty" }, "…"));
      return;
    }
    if (entry.error) {
      inspectorScroll.append(
        errorBlock(entry.error, {
          source: "sessions",
          slot: true,
          onRetry: () => retrySession(entry.id),
        }),
      );
      return;
    }
    if (!entry.data) {
      inspectorScroll.append(el("p", { class: "empty" }, "—"));
      return;
    }

    const events = entry.data.events || [];
    const calls = entry.calls || [];
    const hits = chainLoaded && !chainError
      ? calls.filter((info) => findChainRecord(info.call.id, info.result)).length
      : null;

    const metric = (label, value, source, title) => {
      const row = el(
        "div",
        { class: "metric-row", title: title || "" },
        el("span", { class: "metric-label" }, label),
        el("span", { class: "metric-value" }, value),
      );
      if (source) {
        const valueNode = row.querySelector(".metric-value");
        markNumber(valueNode, source);
      }
      return row;
    };

    const card = el(
      "section",
      { class: "card overview-card" },
      el("div", { class: "card-head" }, el("span", {}, "会话概况")),
      el(
        "div",
        { class: "metric-list" },
        metric("事件", String(events.length), "sessions"),
        metric("tool 调用", String(calls.length), "sessions"),
        metric(
          "链记录命中",
          hits == null ? "…" : String(hits),
          hits == null ? "" : "chain",
          chainError ? "链读取失败，命中数未知" : "tool_call_id 与链记录 call 相同的数量",
        ),
      ),
    );
    inspectorScroll.append(card);

    if (chainLoading) {
      inspectorScroll.append(el("p", { class: "empty" }, "…"));
    } else if (chainError) {
      inspectorScroll.append(
        errorBlock(chainError, { source: "chain", onRetry: retryChain }),
      );
    }

    const id = el("div", { class: "overview-id" }, currentSession);
    id.title = currentSession;
    inspectorScroll.append(id);
  }

  function renderToolInspector(info) {
    const call = info.call || {};
    const result = info.result || null;
    const record = findChainRecord(call.id, result);

    // 1. 工具名 + call_id。
    inspectorScroll.append(
      el(
        "section",
        { class: "card" },
        el(
          "div",
          { class: "card-head" },
          el("span", {}, "工具"),
          el(
            "span",
            { class: "card-meta" },
            result ? "有结果" : "无结果",
          ),
        ),
        el(
          "div",
          { class: "tool-identity" },
          el("div", { class: "tool-name-strong" }, call.name || "tool"),
          el("div", { class: "call-id", title: call.id || "" }, call.id || "—"),
        ),
      ),
    );

    // 2. 参数：合法 JSON 格式化；默认只展开前 6 行。
    const args = prettyJSON(call.arguments);
    const argLines = splitLines(args.text);
    const argCard = el(
      "section",
      { class: "card" },
      el(
        "div",
        { class: "card-head" },
        el("span", {}, "参数"),
        argMeta(argLines.length),
      ),
    );
    if (!args.ok) {
      argCard.title = "参数不是合法 JSON";
    }
    const ar = renderFoldBody(argLines, ARG_HEAD_LINES);
    argCard.append(...ar.nodes);
    if (ar.toggle) {
      const button = el("button", {
        class: "fold-btn",
        type: "button",
        "data-focus-id": "fold-arguments",
        "aria-expanded": "false",
      });
      const sync = () => {
        const open = ar.isExpanded();
        button.textContent = open ? "收起" : `展开 +${ar.hiddenCount} 行`;
        button.setAttribute("aria-expanded", String(open));
        if (open) clearNumber(button);
        else markNumber(button, "sessions");
      };
      sync();
      button.addEventListener("click", () => {
        ar.toggle();
        sync();
      });
      argCard.append(button);
    }
    inspectorScroll.append(argCard);

    // 3. 结果：默认折叠；首行作为摘要。
    inspectorScroll.append(renderResultCard(result));

    // 4. 对账：这是 §⑤ 的核心。
    inspectorScroll.append(renderReconcileCard(call, result));

    // 5. 可逆性五项。
    inspectorScroll.append(renderReversibility(record));

    // 6. 多路径时列出全部路径。
    if (record) {
      const paths = recordPaths(record);
      if (paths.length > 1) {
        const list = el("ul", { class: "path-list" });
        for (const path of paths) {
          list.append(el("li", { class: "path-item", title: path }, path));
        }
        inspectorScroll.append(
          el(
            "section",
            { class: "card" },
            el("div", { class: "card-head" }, el("span", {}, "路径")),
            list,
          ),
        );
      }
    }
  }

  function argMeta(count) {
    const node = el("span", { class: "card-meta" }, `${count} 行`);
    markNumber(node, "sessions");
    return node;
  }

  function renderFoldBody(lines, headLimit) {
    const nodes = [];
    let expanded = false;
    const pre = el("pre", { class: "fold-pre" });
    const visible = () => {
      const shown = expanded ? lines : lines.slice(0, headLimit);
      pre.textContent = shown.length ? shown.join("\n") : "—";
    };
    visible();
    nodes.push(pre);

    const hiddenCount = Math.max(0, lines.length - headLimit);
    if (!hiddenCount) {
      return { nodes, toggle: null, hiddenCount, isExpanded: () => false };
    }

    return {
      nodes,
      hiddenCount,
      isExpanded: () => expanded,
      toggle() {
        expanded = !expanded;
        visible();
      },
    };
  }

  function renderResultCard(result) {
    const content = result ? String(result.content || "") : "";
    const lines = splitLines(content);
    const card = el("section", { class: "card" });
    const meta = el("span", { class: "card-meta" }, result ? `${lines.length} 行` : "—");
    if (result) markNumber(meta, "sessions");
    card.append(el("div", { class: "card-head" }, el("span", {}, "结果"), meta));

    if (!result) {
      card.append(el("p", { class: "empty" }, "没有 tool 结果"));
      return card;
    }
    if (!content) {
      card.append(el("p", { class: "empty" }, "—"));
      return card;
    }

    const preview = el("p", { class: "result-preview", title: content }, firstLine(content) || "—");

    if (lines.length > RESULT_HEAD_LINES) {
      card.append(preview);
      const pre = el("pre", { class: "fold-pre", hidden: true }, content);
      const button = el("button", {
        class: "fold-btn",
        type: "button",
        "data-focus-id": "fold-result",
        "aria-expanded": "false",
      });
      const more = Math.max(0, lines.length - 1);
      let open = false;
      const sync = () => {
        button.textContent = open ? "收起" : `展开 +${more} 行`;
        button.setAttribute("aria-expanded", String(open));
        if (open) clearNumber(button);
        else markNumber(button, "sessions");
      };
      sync();
      button.addEventListener("click", () => {
        open = !open;
        pre.hidden = !open;
        preview.hidden = open;
        sync();
      });
      card.append(pre, button);
    } else {
      card.append(el("pre", { class: "fold-pre" }, content));
    }
    return card;
  }

  function renderReconcileCard(call, result) {
    const card = el(
      "section",
      { class: "card reconcile-card" },
      el("div", { class: "card-head" }, el("span", {}, "对账")),
    );

    if (chainLoading || (!chainLoaded && !chainError)) {
      card.append(el("p", { class: "empty" }, "…"));
      return card;
    }
    if (chainError) {
      card.append(
        errorBlock(chainError, { source: "chain", onRetry: retryChain }),
      );
      return card;
    }

    const record = findChainRecord(call.id, result);
    if (record) {
      const link = el(
        "button",
        {
          class: "chain-link",
          type: "button",
          "data-focus-id": "chain-link",
          title: record.cmd || `链记录 #${record.seq}`,
        },
        `chain #${record.seq}`,
      );
      markNumber(link, "chain");
      link.addEventListener("click", () => ctx.select("seq", record.seq));
      card.append(el("div", { class: "reconcile-ok" }, link));
      return card;
    }

    const flag = el(
      "div",
      {
        class: "no-chain",
        "data-emphasis": "critical",
        "data-focus-slot": "problem",
        title: "模型声称了，链里没有",
      },
      el("span", { class: "dot" }),
      el("span", {}, "NO CHAIN RECORD"),
    );
    card.append(flag, el("p", { class: "no-chain-note" }, "模型声称了，链里没有"));
    return card;
  }

  function renderReversibility(record) {
    const paths = record ? recordPaths(record) : [];
    const reversible = record && hasInverse(record) ? "可逆" : "—";
    const list = el("dl", { class: "rev-list" });

    const add = (label, valueNode, note) => {
      list.append(
        el("dt", { title: note || "" }, label),
        el("dd", { title: note || "" }, valueNode),
      );
    };

    const pathNode = el("span", {}, record ? String(paths.length) : "—");
    if (record) markNumber(pathNode, "chain");
    add("改动路径数", pathNode, "链记录 pairs 里去重后的路径数");

    add(
      "可逆性",
      el("span", {}, reversible),
      "记录里有 inverse 才判为可逆；没有就写 —，不猜",
    );

    const restore = el("span", {}, record ? `#${record.seq}` : "—");
    if (record) markNumber(restore, "chain");
    add("恢复点", restore, "链上的 seq");

    add("需要确认", el("span", {}, "否"), "审批往返未接线，当前恒为否");

    add("diff", el("span", {}, "—"), "需要 GET /api/diff");

    return el(
      "section",
      { class: "card" },
      el("div", { class: "card-head" }, el("span", {}, "可逆性")),
      list,
    );
  }

  // --- 订阅与生命周期 -----------------------------------------------------

  const offState = ctx.on("state", () => {
    const state = ctx.state;
    const nextSession = state.session || "";
    const selection = state.selection;
    let nextTool = selectedTool;
    if (selection && selection.kind === "tool") {
      nextTool = String(selection.id || "");
    } else if (selection && selection.kind === "session") {
      nextTool = "";
    } else if (!selection && selection !== null) {
      nextTool = "";
    }

    const sessionChanged = nextSession !== currentSession;
    const toolChanged = nextTool !== selectedTool;
    currentSession = nextSession;
    selectedTool = nextTool;

    if (sessionChanged) {
      updateSessionSelection();
      updateToolSelection();
      if (currentSession) showCurrentSession();
      else showEmptySession();
      renderInspector();
      return;
    }
    if (toolChanged) {
      updateToolSelection();
      renderInspector();
      return;
    }
    // 模式切换只切 hidden，不重建中栏，也不动滚动位置。
  });

  function updateToolSelection() {
    for (const row of streamViewport.querySelectorAll(".tool-row")) {
      const selected = Boolean(selectedTool) && row.dataset.callId === selectedTool;
      row.classList.toggle("selected", selected);
      row.setAttribute("data-emphasis", selected ? "active" : "passive");
      row.setAttribute("aria-pressed", String(selected));
    }
  }

  // 列表内 ↑↓ 移动焦点；Enter 由 button 自己触发；Esc 清选区。
  sessionList.addEventListener("keydown", (event) => {
    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
    const rows = [...sessionList.querySelectorAll(".session-row")];
    if (!rows.length) return;
    event.preventDefault();
    let index = rows.indexOf(document.activeElement);
    if (index < 0) index = rows.findIndex((row) => row.classList.contains("selected"));
    const step = event.key === "ArrowDown" ? 1 : -1;
    const next =
      index < 0 ? 0 : Math.min(rows.length - 1, Math.max(0, index + step));
    rows[next].focus();
  });

  root.addEventListener("keydown", (event) => {
    if (event.key !== "Escape") return;
    event.preventDefault();
    selectedTool = "";
    updateToolSelection();
    renderInspector();
    ctx.select("clear", "");
  });

  renderSessions();
  renderInspector();
  loadSessions();
  loadChain();

  return {
    update(event) {
      if (!event) return;
      if (event.type === "gap") {
        scheduleChainReload();
        return;
      }
      if (event.type === "chain/record" && event.data) {
        mergeRecord(event.data);
        // SSE 只更新右栏对账结果：不碰中栏的滚动位置与焦点，也不重建列表。
        renderInspector();
      }
    },
    destroy() {
      offState();
      clearTimeout(chainTimer);
      chainToken++;
      for (const entry of cache.values()) entry.loadToken++;
      root.textContent = "";
    },
  };
}
