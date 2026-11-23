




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

  let actionBusy = "";
  let actionError = null;
  let actionNotice = null;
  let actionNoticeTimer = 0;
  let actionOfferNew = false;
  let focusComposerAfterSelect = false;

  let configurations = [];
  let configurationsLoading = true;
  let configurationsError = null;
  let configurationsLoaded = false;
  let composerSessionID = "";
  let composerSelection = null;
  let composerTouched = false;
  let composerBusy = false;
  let composerError = null;
  let composerNotice = "";

  const cache = new Map();

  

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

  

  const streamTitle = el("span", { class: "brief-stream-title" }, "—");
  const streamCount = el("span", { class: "pane-sub" }, "");
  const emptyPane = el(
    "div",
    { class: "stream-scroll empty-stream" },
    el("p", { class: "empty" }, "选择会话"),
  );
  const streamViewport = el("div", { class: "brief-streams" }, emptyPane);

  const composerInput = el("textarea", {
    class: "composer-input",
    rows: "3",
    placeholder: "输入消息，Ctrl+Enter 发送",
    "aria-label": "消息内容",
    spellcheck: "false",
  });
  const composerConfig = el("select", {
    class: "composer-config",
    "aria-label": "配置",
  });
  const composerSend = el(
    "button",
    {
      class: "text-btn composer-send",
      type: "submit",
      "data-primary": true,
      "aria-label": "发送消息",
    },
    "发送",
  );
  const composerHint = el("div", { class: "composer-hint" }, "");
  const composerStatus = el("div", {
    class: "composer-status",
    role: "status",
    "aria-live": "polite",
  });
  const composerForm = el(
    "form",
    { class: "composer", "aria-label": "发送消息" },
    composerInput,
    el("div", { class: "composer-bar" }, composerConfig, composerSend),
    el("div", { class: "composer-meta" }, composerHint, composerStatus),
  );

  composerForm.addEventListener("submit", (event) => {
    event.preventDefault();
    sendPrompt();
  });
  composerInput.addEventListener("input", () => syncComposer());
  composerInput.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return;
    event.preventDefault();
    sendPrompt();
  });
  composerConfig.addEventListener("change", () => selectComposerConfiguration());

  const center = el(
    "section",
    { class: "pane center brief-center", "data-panel": "center" },
    el(
      "div",
      { class: "pane-head brief-center-head" },
      el("span", { class: "pane-title" }, "会话日志"),
      streamTitle,
      streamCount,
    ),
    streamViewport,
    composerForm,
  );

  

  const inspectorSub = el("span", { class: "pane-sub" }, "—");
  const actionBar = el("div", { class: "brief-actions" });
  const actionStatus = el("div", { class: "brief-action-status" });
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
    actionBar,
    actionStatus,
    inspectorScroll,
  );

  root.append(left, center, right);

  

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

  function numberValue(value) {
    const number = Number(value);
    return Number.isFinite(number) ? number : 0;
  }

  function formatCount(value) {
    return String(Math.max(0, Math.round(value)));
  }

  function sessionKilled(entry) {
    return Boolean(
      entry &&
        entry.data &&
        (entry.data.events || []).some((event) => event && event.type === "kill"),
    );
  }

  function sessionKindLabel(kind) {
    if (kind === "root") return "主会话";
    if (kind === "subagent") return "子代理";
    return kind || "—";
  }

  function aggregateUsage(events) {
    const usage = {
      input: 0,
      cached: 0,
      cacheWrite: 0,
      output: 0,
      reasoning: 0,
      cost: 0,
      ms: 0,
      ttft: 0,
      priceVersion: "",
      priced: null,
    };
    for (const event of events || []) {
      if (!event) continue;
      const assistant = event.type === "message" && event.role === "assistant";
      const compact = event.type === "compact";
      if (!assistant && !compact) continue;
      usage.input += numberValue(event.input);
      usage.cached += numberValue(event.cached);
      usage.cacheWrite += numberValue(event.cache_write);
      usage.output += numberValue(event.output);
      usage.reasoning += numberValue(event.reasoning);
      usage.cost += numberValue(event.cost_usd);
      usage.ms += numberValue(event.ms);
      usage.ttft += numberValue(event.ttft_ms);
      if (event.price_version) usage.priceVersion = String(event.price_version);
      const tokens =
        numberValue(event.input) +
        numberValue(event.cached) +
        numberValue(event.cache_write) +
        numberValue(event.output);
      if (tokens > 0) {
        if (event.priced === false) usage.priced = false;
        else if (event.priced === true && usage.priced !== false) usage.priced = true;
      }
    }
    return usage;
  }

  function usageMetric(label, value, source) {
    const valueNode = el("span", { class: "metric-value" }, value);
    if (source) markNumber(valueNode, source);
    return el(
      "div",
      { class: "metric-row" },
      el("span", { class: "metric-label" }, label),
      valueNode,
    );
  }

  function renderUsageCard(events) {
    const usage = aggregateUsage(events);
    const total = usage.input + usage.cached + usage.cacheWrite + usage.output;
    const priced =
      usage.priced === null
        ? usage.cost > 0 || Boolean(usage.priceVersion)
        : usage.priced;
    const generated =
      usage.ms > usage.ttft && usage.ttft > 0
        ? usage.output / ((usage.ms - usage.ttft) / 1000)
        : null;
    const overall = usage.ms > 0 ? usage.output / (usage.ms / 1000) : null;
    const rate = (value) =>
      value == null || !Number.isFinite(value) ? "—" : value.toFixed(1);

    return el(
      "section",
      { class: "card overview-card usage-card" },
      el(
        "div",
        { class: "card-head" },
        el("span", {}, "Token / 成本"),
        el(
          "span",
          { class: "card-meta" },
          usage.priceVersion ? `价格表 ${usage.priceVersion}` : "价格表 —",
        ),
      ),
      el(
        "div",
        { class: "metric-list" },
        usageMetric("输入", formatCount(usage.input), "sessions"),
        usageMetric("缓存读", formatCount(usage.cached), "sessions"),
        usageMetric("缓存写", formatCount(usage.cacheWrite), "sessions"),
        usageMetric("输出", formatCount(usage.output), "sessions"),
        usageMetric("其中推理", formatCount(usage.reasoning), "sessions"),
        usageMetric("总 token", formatCount(total), "sessions"),
        usageMetric(
          "成本",
          priced ? `$${usage.cost.toFixed(6)}` : "未计价",
          priced ? "sessions" : "",
        ),
        usageMetric("生成 TPS", rate(generated), generated == null ? "" : "sessions"),
        usageMetric("总 TPS", rate(overall), overall == null ? "" : "sessions"),
      ),
    );
  }

  function renderSessionHeader(entry) {
    const data = entry.data || {};
    const killed = sessionKilled(entry);
    const kind = data.kind || (data.parent ? "subagent" : "root");
    const parent = data.parent || "";
    const rows = el("div", { class: "metric-list" });
    const row = (label, value) => {
      rows.append(
        el(
          "div",
          { class: "metric-row" },
          el("span", { class: "metric-label" }, label),
          el("span", { class: "metric-value" }, value),
        ),
      );
    };
    row("类型", sessionKindLabel(kind));
    row("深度", data.depth == null ? "—" : String(data.depth));
    const parentValue = parent
      ? el("button", { class: "header-link", type: "button" }, parent)
      : el("span", {}, "—");
    if (parent) {
      parentValue.addEventListener("click", () => ctx.select("session", parent));
    }
    rows.append(
      el(
        "div",
        { class: "metric-row" },
        el("span", { class: "metric-label" }, "父会话"),
        parentValue,
      ),
    );
    row("provider", data.provider || "—");
    row("model", data.model || "—");

    const head = el(
      "div",
      { class: "card-head" },
      el("span", {}, "会话详情"),
      killed
        ? el("span", { class: "kill-marker" }, "已终止")
        : el("span", { class: "card-meta" }, "运行中"),
    );
    return el(
      "section",
      { class: "card overview-card session-head", "data-emphasis": killed ? "critical" : "normal" },
      head,
      rows,
    );
  }

  function renderCompactEvent(event) {
    const info = event.compact || {};
    const from = info.from_seq == null ? "—" : String(info.from_seq);
    const to = info.to_seq == null ? "—" : String(info.to_seq);
    const keep = info.keep_last == null ? "—" : String(info.keep_last);
    const text = String(info.summary || event.content || "").trim();
    const card = el(
      "section",
      { class: "compact-card", "data-emphasis": "warning" },
      el(
        "div",
        { class: "compact-head" },
        el("span", { class: "compact-title" }, "压缩摘要"),
        el("span", { class: "card-meta" }, `seq ${from} → ${to} · 保留最近 ${keep} 条`),
      ),
    );
    if (text) {
      if (splitLines(text).length > 8) {
        card.append(
          el(
            "details",
            { class: "compact-summary" },
            el("summary", {}, "摘要正文"),
            el("pre", { class: "compact-text" }, text),
          ),
        );
      } else {
        card.append(el("pre", { class: "compact-text" }, text));
      }
    } else {
      card.append(el("pre", { class: "compact-text" }, "—"));
    }
    if (event.warning) {
      card.append(
        el(
          "div",
          { class: "compact-warning", role: "alert" },
          el("span", { class: "dot" }),
          el("span", {}, `警告：${event.warning}`),
        ),
      );
    }
    return card;
  }

  function renderChildAgent(event) {
    const spawn = event.type === "spawn";
    const child = event.child || "";
    const usage = event.usage && typeof event.usage === "object" ? event.usage : null;
    const card = el(
      "section",
      { class: "child-card", "data-emphasis": "agent" },
      el(
        "div",
        { class: "child-head" },
        el("span", { class: "child-title" }, spawn ? "子代理" : "子代理结果"),
        el("span", { class: "card-meta" }, event.seq == null ? "" : `#${event.seq}`),
      ),
    );
    if (child) {
      const open = el(
        "button",
        { class: "child-open", type: "button", title: child },
        `子会话 ${child}`,
      );
      open.addEventListener("click", () => ctx.select("session", child));
      card.append(open);
    }
    const rows = el("div", { class: "metric-list" });
    const row = (label, value) => {
      rows.append(
        el(
          "div",
          { class: "metric-row" },
          el("span", { class: "metric-label" }, label),
          el("span", { class: "metric-value" }, value),
        ),
      );
    };
    if (event.persona) row("persona", event.persona);
    if (event.depth != null) row("深度", String(event.depth));
    if (event.capability) row("能力", event.capability);
    if (usage) {
      const fields = [
        ["输入", usage.input],
        ["缓存读", usage.cached],
        ["缓存写", usage.cache_write],
        ["输出", usage.output],
        ["推理", usage.reasoning],
      ];
      for (const [label, value] of fields) {
        if (value != null && numberValue(value) !== 0) row(label, formatCount(numberValue(value)));
      }
    } else {
      const fields = [
        ["输入", event.input],
        ["缓存读", event.cached],
        ["缓存写", event.cache_write],
        ["输出", event.output],
        ["推理", event.reasoning],
      ];
      for (const [label, value] of fields) {
        if (value != null && numberValue(value) !== 0) row(label, formatCount(numberValue(value)));
      }
    }
    if (rows.childNodes.length) card.append(rows);
    if (event.content) card.append(el("pre", { class: "child-text" }, event.content));
    if (event.warning) {
      card.append(
        el(
          "div",
          { class: "compact-warning", role: "alert" },
          el("span", { class: "dot" }),
          el("span", {}, `警告：${event.warning}`),
        ),
      );
    }
    return card;
  }

  function focusComposer() {
    if (composerInput && !composerInput.disabled) composerInput.focus();
  }

  function configurationKey(id, revision) {
    return `${id}|${revision}`;
  }

  function findConfiguration(id) {
    return configurations.find((item) => item && item.id === id) || null;
  }

  function normalizeConfiguration(ref) {
    if (!ref || !ref.id) return null;
    const config = findConfiguration(ref.id);
    let revision = config ? numberValue(config.latestRevision) : 0;
    if (!revision) revision = numberValue(ref.revision);
    return { id: ref.id, revision };
  }

  function configurationDisplay(ref) {
    const config = findConfiguration(ref.id);
    const name = config && config.name ? config.name : ref.id;
    const revision = ref.revision || (config ? config.latestRevision : "");
    return `${name} · rev ${revision || "—"}`;
  }

  function findBoundConfiguration(entry) {
    const events = (entry && entry.data && entry.data.events) || [];
    for (let index = events.length - 1; index >= 0; index -= 1) {
      const event = events[index];
      if (!event) continue;
      if (event.configuration) {
        return {
          id: event.configuration,
          revision: numberValue(event.configuration_revision),
        };
      }
      if (event.type === "context") return null;
    }
    return null;
  }

  function renderConfigurationOptions() {
    composerConfig.textContent = "";
    if (configurationsLoading && !configurations.length) {
      composerConfig.append(new Option("配置读取中…", ""));
      composerConfig.disabled = true;
      return;
    }
    composerConfig.disabled = Boolean(composerBusy);
    composerConfig.append(new Option("不绑定配置", ""));
    const seen = new Set();
    for (const config of configurations) {
      if (!config || !config.id) continue;
      const revision = numberValue(config.latestRevision);
      const key = configurationKey(config.id, revision);
      seen.add(key);
      composerConfig.append(
        new Option(`${config.name || config.id} · rev ${revision}`, key),
      );
    }
    if (composerSelection && !seen.has(configurationKey(composerSelection.id, composerSelection.revision))) {
      composerConfig.append(
        new Option(
          `${composerSelection.id} · rev ${composerSelection.revision || "—"}（当前）`,
          configurationKey(composerSelection.id, composerSelection.revision),
        ),
      );
    }
    composerConfig.value = composerSelection
      ? configurationKey(composerSelection.id, composerSelection.revision)
      : "";
  }

  function selectComposerConfiguration() {
    const value = composerConfig.value;
    if (!value) {
      composerSelection = null;
      composerTouched = true;
      syncComposer();
      return;
    }
    const mark = value.lastIndexOf("|");
    if (mark < 0) {
      composerSelection = null;
      composerTouched = true;
      syncComposer();
      return;
    }
    composerSelection = {
      id: value.slice(0, mark),
      revision: numberValue(value.slice(mark + 1)),
    };
    composerTouched = true;
    syncComposer();
  }

  function renderComposerStatus() {
    composerStatus.textContent = "";
    composerStatus.removeAttribute("data-emphasis");
    if (composerError) {
      composerStatus.setAttribute("data-emphasis", "critical");
      composerStatus.append(errorBlock(composerError, { source: "sessions" }));
      return;
    }
    if (composerBusy) {
      composerStatus.append(el("span", { class: "composer-note" }, "发送中…"));
      return;
    }
    if (composerNotice) {
      composerStatus.append(el("span", { class: "composer-note" }, composerNotice));
    }
  }

  function syncComposer() {
    const entry = currentSession ? sessionEntry(currentSession) : null;
    const bound = normalizeConfiguration(findBoundConfiguration(entry));
    if (composerSessionID !== currentSession) {
      composerSessionID = currentSession;
      composerTouched = false;
      composerSelection = bound;
    } else if (!composerTouched && !composerSelection && bound) {
      composerSelection = bound;
    }
    if (composerSelection) composerSelection = normalizeConfiguration(composerSelection);
    if (composerNotice && composerInput.value.trim() !== "") composerNotice = "";
    renderConfigurationOptions();

    const killed = sessionKilled(entry);
    const ready = Boolean(
      currentSession && entry && entry.data && !entry.loading && !entry.error && !killed,
    );
    composerInput.disabled = !currentSession || killed || composerBusy;
    composerSend.disabled =
      !ready || composerBusy || Boolean(actionBusy) || composerInput.value.trim() === "";
    composerSend.textContent = composerBusy ? "发送中…" : "发送";

    let hint = "";
    if (!currentSession) hint = "未选择会话";
    else if (killed) hint = "会话已终止，请新建会话";
    else if (composerSelection) hint = `配置 ${configurationDisplay(composerSelection)}`;
    else hint = "未绑定配置，使用 mcpserver 默认模型";
    composerHint.textContent = hint;
    composerHint.setAttribute("data-tone", killed ? "critical" : "normal");
    composerHint.title = configurationsError
      ? configurationsError.message || "配置列表读取失败"
      : "";
    renderComposerStatus();
  }

  function sendPrompt() {
    if (composerBusy || actionBusy) return;
    if (!currentSession) return;
    const prompt = composerInput.value.trim();
    if (!prompt) {
      focusComposer();
      return;
    }
    const id = currentSession;
    const entry = sessionEntry(id);
    if (sessionKilled(entry)) {
      composerError = { status: 409, message: "会话已终止，请新建会话" };
      syncComposer();
      return;
    }
    const payload = { prompt };
    if (composerSelection) {
      payload.configuration = {
        id: composerSelection.id,
        revision: composerSelection.revision,
      };
    }
    composerBusy = true;
    composerError = null;
    composerNotice = "";
    syncComposer();
    renderActions();
    (async () => {
      try {
        await ctx.api.sendSession(id, payload);
        if (currentSession === id) {
          composerNotice = "已发送";
          composerInput.value = "";
          retrySession(id, { scrollBottom: true });
        }
        loadSessions();
      } catch (err) {
        if (err && err.status === 409) {
          if (currentSession === id) {
            composerError = { status: 409, message: "会话已终止，请新建会话" };
            retrySession(id);
          }
          loadSessions();
        } else {
          if (currentSession === id) {
            composerError = err || { status: 0, message: "发送失败" };
          }
        }
      } finally {
        composerBusy = false;
        syncComposer();
        renderActions();
        if (currentSession === id) focusComposer();
      }
    })();
  }

  function setActionNotice(text, tone, offerNew) {
    if (actionNoticeTimer) window.clearTimeout(actionNoticeTimer);
    actionNoticeTimer = 0;
    actionNotice = { text, tone: tone || "normal" };
    actionOfferNew = Boolean(offerNew);
    if (!actionOfferNew) {
      actionNoticeTimer = window.setTimeout(() => {
        actionNotice = null;
        actionNoticeTimer = 0;
        renderActions();
      }, 6000);
    }
    renderActions();
  }

  function createNewSession() {
    if (actionBusy) return;
    actionBusy = "create";
    actionError = null;
    actionNotice = null;
    actionOfferNew = false;
    renderActions();
    syncComposer();
    (async () => {
      try {
        const data = await ctx.api.createSession({});
        const id = data && (data.id || (data.session && data.session.id));
        if (!id) throw { status: 0, message: "服务未返回会话 id" };
        await loadSessions();
        focusComposerAfterSelect = true;
        ctx.select("session", id);
        focusComposer();
        setActionNotice("已新建会话。", "normal", false);
      } catch (err) {
        actionError = err || { status: 0, message: "新建会话失败" };
      } finally {
        actionBusy = "";
        renderActions();
        syncComposer();
      }
    })();
  }

  function compactCurrentSession() {
    if (actionBusy || composerBusy) return;
    if (!currentSession) return;
    const entry = sessionEntry(currentSession);
    if (!entry.data || entry.loading || entry.error || sessionKilled(entry)) return;
    if (!window.confirm("压缩会追加一条摘要事件，保留最近 6 条。继续？")) return;
    const id = currentSession;
    actionBusy = "compact";
    actionError = null;
    actionNotice = null;
    actionOfferNew = false;
    renderActions();
    syncComposer();
    (async () => {
      try {
        const result = await ctx.api.compactSession(id, {
          keep_last: 6,
          max_tokens: 1200,
        });
        if (currentSession === id) {
          retrySession(id);
          const warning = result && result.warning ? String(result.warning) : "";
          actionNotice = warning
            ? { text: `压缩完成，但返回警告：${warning}`, tone: "warning" }
            : { text: "压缩完成，摘要事件已追加。", tone: "normal" };
          actionOfferNew = false;
        }
        loadSessions();
      } catch (err) {
        if (currentSession === id) {
          actionError = err || { status: 0, message: "压缩失败" };
        }
      } finally {
        actionBusy = "";
        renderActions();
        syncComposer();
      }
    })();
  }

  function clearCurrentSession() {
    if (actionBusy || composerBusy) return;
    if (!currentSession) return;
    const entry = sessionEntry(currentSession);
    if (!entry.data || entry.loading || entry.error || sessionKilled(entry)) return;
    if (
      !window.confirm(
        "终止会话（清空上下文）后不能再追加事件或发送消息；历史记录保留，不会被删除。继续？",
      )
    ) {
      return;
    }
    const id = currentSession;
    actionBusy = "clear";
    actionError = null;
    actionNotice = null;
    actionOfferNew = false;
    renderActions();
    syncComposer();
    (async () => {
      try {
        const result = await ctx.api.clearSession(id, { reason: "用户清空" });
        const already = Boolean(result && result.already);
        if (currentSession === id) {
          retrySession(id);
          actionNotice = {
            text: already
              ? "会话已经终止。"
              : "会话已经终止；历史记录保留，未删除。",
            tone: already ? "normal" : "warning",
          };
          actionOfferNew = true;
        }
        loadSessions();
      } catch (err) {
        if (currentSession === id) {
          actionError = err || { status: 0, message: "终止会话失败" };
        }
      } finally {
        actionBusy = "";
        renderActions();
        syncComposer();
      }
    })();
  }

  function renderActions() {
    actionBar.textContent = "";
    actionStatus.textContent = "";
    const entry = currentSession ? sessionEntry(currentSession) : null;
    const ready = Boolean(entry && entry.data && !entry.loading && !entry.error);
    const killed = sessionKilled(entry);
    const busy = Boolean(actionBusy);
    const blocked = !ready || killed || busy || composerBusy;

    const compact = el(
      "button",
      {
        class: "text-btn",
        type: "button",
        title: "追加一条压缩摘要，保留最近 6 条",
        disabled: blocked,
      },
      actionBusy === "compact" ? "压缩中" : "压缩",
    );
    compact.addEventListener("click", compactCurrentSession);

    const clear = el(
      "button",
      {
        class: "text-btn",
        type: "button",
        title: "终止会话（清空上下文），保留历史记录",
        disabled: blocked,
      },
      actionBusy === "clear" ? "终止中…" : "终止会话",
    );
    clear.addEventListener("click", clearCurrentSession);

    const create = el(
      "button",
      {
        class: "text-btn",
        type: "button",
        "data-primary": true,
        title: "新建空白会话",
        disabled: busy,
      },
      actionBusy === "create" ? "新建中…" : "新建会话",
    );
    create.addEventListener("click", createNewSession);

    actionBar.append(compact, clear, create);

    if (actionError) {
      actionStatus.append(errorBlock(actionError, { source: "sessions" }));
      return;
    }
    if (!actionNotice) return;
    const notice = el(
      "div",
      { class: "brief-action-notice", "data-tone": actionNotice.tone || "normal" },
      el("span", { class: "dot" }),
      el("span", { class: "brief-action-text" }, actionNotice.text),
    );
    if (actionOfferNew) {
      const offer = el(
        "button",
        { class: "text-btn", type: "button" },
        "新建会话",
      );
      offer.addEventListener("click", createNewSession);
      notice.append(offer);
    }
    actionStatus.append(notice);
  }

  function loadConfigurations() {
    if (configurationsLoaded) return;
    configurationsLoading = true;
    syncComposer();
    (async () => {
      try {
        const data = await ctx.api.configurations();
        configurations = Array.isArray(data && data.configurations) ? data.configurations : [];
        configurationsError = null;
        configurationsLoaded = true;
      } catch (err) {
        configurations = [];
        configurationsError = err;
      } finally {
        configurationsLoading = false;
        syncComposer();
      }
    })();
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

  function retrySession(id, options = {}) {
    const entry = sessionEntry(id);
    const top = entry.dom ? entry.dom.scrollTop : 0;
    const scrollBottom = Boolean(options.scrollBottom);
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
          entry.dom.scrollTop = scrollBottom ? entry.dom.scrollHeight : top;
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

      if (event.type === "compact") {
        inner.append(renderCompactEvent(event));
        continue;
      }

      if (event.type === "spawn" || event.type === "result") {
        inner.append(renderChildAgent(event));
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
    renderActions();
    syncComposer();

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

    inspectorScroll.append(renderSessionHeader(entry));
    inspectorScroll.append(renderUsageCard(events));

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

    
    inspectorScroll.append(renderResultCard(result));

    
    inspectorScroll.append(renderReconcileCard(call, result));

    
    inspectorScroll.append(renderReversibility(record));

    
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
      el("span", {}, "链上没有记录"),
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
      if (actionNoticeTimer) {
        window.clearTimeout(actionNoticeTimer);
        actionNoticeTimer = 0;
      }
      actionError = null;
      actionNotice = null;
      actionOfferNew = false;
      composerError = null;
      composerNotice = "";
      updateSessionSelection();
      updateToolSelection();
      if (currentSession) showCurrentSession();
      else showEmptySession();
      renderInspector();
      if (focusComposerAfterSelect) {
        focusComposerAfterSelect = false;
        focusComposer();
      }
      return;
    }
    if (toolChanged) {
      updateToolSelection();
      renderInspector();
      return;
    }
    
  });

  function updateToolSelection() {
    for (const row of streamViewport.querySelectorAll(".tool-row")) {
      const selected = Boolean(selectedTool) && row.dataset.callId === selectedTool;
      row.classList.toggle("selected", selected);
      row.setAttribute("data-emphasis", selected ? "active" : "passive");
      row.setAttribute("aria-pressed", String(selected));
    }
  }

  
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
  syncComposer();
  loadSessions();
  loadChain();
  loadConfigurations();

  return {
    update(event) {
      if (!event) return;
      if (event.type === "gap") {
        scheduleChainReload();
        return;
      }
      if (event.type === "chain/record" && event.data) {
        mergeRecord(event.data);
        
        renderInspector();
      }
    },
    destroy() {
      offState();
      clearTimeout(chainTimer);
      if (actionNoticeTimer) clearTimeout(actionNoticeTimer);
      chainToken++;
      for (const entry of cache.values()) entry.loadToken++;
      root.textContent = "";
    },
  };
}
