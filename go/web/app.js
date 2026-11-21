// 入口：URL/localStorage 状态、顶栏、SSE、切换模式、挂载三个视图。

import { api, connectEvents } from "./api.js";
import { middleEllipsis } from "./dom.js";
import { mount as mountEdit } from "./views/edit.js";
import { mount as mountBrief } from "./views/brief.js";
import { mount as mountAssay } from "./views/assay.js";

const MODES = ["edit", "brief", "assay"];
// 检查模式（?check=1）下不连 SSE：长连接会让无头浏览器永远等不到「网络空闲」，
// 而不变量（§8）是对**当前快照**的断言，实时流只会让它变得不确定。
const checking = new URLSearchParams(window.location.search).has("check");
const DENSITIES = ["comfortable", "default", "compact"];
const MODE_KEY = "reassay.mode";
const DENSITY_KEY = "reassay.density";

function readStored(key) {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeStored(key, value) {
  try {
    window.localStorage.setItem(key, value);
  } catch {
    /* 存不下就算了：URL 才是当前状态的来源。 */
  }
}

function readLocation() {
  const raw = window.location.hash.replace(/^#/, "");
  const mark = raw.indexOf("?");
  const modePart = mark < 0 ? raw : raw.slice(0, mark);
  const params = new URLSearchParams(mark < 0 ? "" : raw.slice(mark + 1));
  return {
    mode: MODES.includes(modePart) ? modePart : null,
    density: params.get("density"),
    path: params.get("path") || "",
    session: params.get("session") || "",
    seq: params.get("seq") || "",
  };
}

const initial = readLocation();
const state = {
  mode: MODES.includes(initial.mode)
    ? initial.mode
    : MODES.includes(readStored(MODE_KEY))
      ? readStored(MODE_KEY)
      : "edit",
  density: DENSITIES.includes(initial.density)
    ? initial.density
    : DENSITIES.includes(readStored(DENSITY_KEY))
      ? readStored(DENSITY_KEY)
      : "default",
  path: initial.path,
  session: initial.session,
  seq: initial.seq,
  selection: null,
};

const listeners = { state: new Set(), event: new Set() };
const views = [];

function snapshot() {
  return Object.freeze({
    mode: state.mode,
    path: state.path,
    session: state.session,
    seq: state.seq,
    selection: state.selection ? Object.freeze({ ...state.selection }) : null,
    density: state.density,
  });
}

function writeURL() {
  const params = new URLSearchParams();
  params.set("density", state.density);
  if (state.path) params.set("path", state.path);
  if (state.session) params.set("session", state.session);
  if (state.seq) params.set("seq", state.seq);
  const next = `#${state.mode}?${params.toString()}`;
  if (window.location.hash !== next) {
    window.history.replaceState(null, "", next);
  }
}

function emitState() {
  const snap = snapshot();
  for (const fn of listeners.state) fn(snap);
}

function select(kind, id) {
  if (kind === "file") {
    state.path = String(id || "");
    state.selection = { kind: "file", id: state.path };
  } else if (kind === "line") {
    state.selection = { kind: "line", id: Number(id) };
  } else if (kind === "session") {
    state.session = String(id || "");
    state.selection = { kind: "session", id: state.session };
  } else if (kind === "seq") {
    state.seq = String(id || "");
    state.selection = { kind: "seq", id: state.seq };
  } else if (kind === "clear") {
    state.selection = null;
  } else {
    state.selection = { kind: String(kind), id };
  }
  writeURL();
  emitState();
}

function makeCtx() {
  return {
    api,
    get state() {
      return snapshot();
    },
    select,
    on(name, fn) {
      const set = listeners[name];
      if (!set) return () => {};
      set.add(fn);
      return () => set.delete(fn);
    },
  };
}

// --- 顶栏 -----------------------------------------------------------------

const wsRoot = document.getElementById("ws-root");
const chainHead = document.getElementById("chain-head");
const chainHash = document.getElementById("chain-hash");
const pendingMark = document.getElementById("pending");
const pendingWord = pendingMark.querySelector(".pending-word");
const streamMark = document.getElementById("stream");
const streamWord = streamMark.querySelector(".stream-word");
const criticalModes = new Set();

let head = 0;
let headHash = "";
let pending = false;

function markNumber(node, source) {
  node.setAttribute("data-num", "");
  node.setAttribute("data-source", source);
}

function clearNumber(node) {
  node.removeAttribute("data-num");
  node.removeAttribute("data-source");
}

// 两个焦点槽：问题槽只放一个（Critical 优先于 Attention），选中槽由视图自己
// 用蓝竖条表达。问题槽被错误占用时，未对账的 Attention 收成灰色计数。
function renderProblemSlot() {
  const critical = criticalModes.size > 0;
  pendingMark.setAttribute("data-focus-slot", "problem");
  if (critical && pending) {
    pendingMark.hidden = false;
    pendingMark.classList.add("overflow");
    pendingMark.dataset.emphasis = "passive";
    pendingWord.textContent = "+1";
    markNumber(pendingWord, "workspace");
    pendingMark.title = "问题槽已被错误占用；另有 1 条未对账记录";
  } else {
    pendingMark.classList.remove("overflow");
    pendingWord.textContent = "未对账";
    clearNumber(pendingWord);
    pendingMark.dataset.emphasis = "attention";
    pendingMark.hidden = critical || !pending;
    pendingMark.title = "链上存在未对账记录（pending.json）";
  }
}

window.addEventListener("reassay:critical", (event) => {
  const detail = event.detail || {};
  if (detail.critical) criticalModes.add(detail.mode || "unknown");
  else criticalModes.delete(detail.mode || "unknown");
  renderProblemSlot();
});

function renderChain() {
  chainHead.textContent = `#${head}`;
  markNumber(chainHead, "workspace");
  chainHash.textContent = headHash ? headHash.slice(0, 8) : "—";
  chainHash.title = headHash || "链为空";
  renderProblemSlot();
}

function renderStream(connected) {
  // 检查模式不连事件流，就别显示「断线」——那会让截图看起来像出了故障。
  if (checking) {
    streamMark.classList.remove("is-down");
    streamWord.textContent = "检查";
    streamMark.title = "检查模式（?check=1）不连事件流";
    return;
  }
  streamMark.classList.toggle("is-down", !connected);
  streamWord.textContent = connected ? "SSE" : "断线";
  streamMark.title = connected
    ? "事件流已连接：/api/events"
    : "事件流断线：将带 after 重连";
}

function renderWorkspace(ws) {
  const root = ws.root || "";
  wsRoot.textContent = middleEllipsis(root);
  wsRoot.title = root;
  wsRoot.classList.remove("is-error");
  clearNumber(wsRoot);
  head = Number(ws.chain && ws.chain.head) || 0;
  headHash = (ws.chain && ws.chain.hash) || "";
  pending = Boolean(ws.chain && ws.chain.pending);
  document.body.dataset.pending = pending ? "true" : "false";
  renderChain();
}

function renderWorkspaceError(err) {
  wsRoot.textContent = err.status ? `读取失败 ${err.status}` : "读取失败";
  wsRoot.title = err.message || "";
  wsRoot.classList.add("is-error");
  if (err.status) markNumber(wsRoot, "workspace");
  else clearNumber(wsRoot);
}

async function loadWorkspace() {
  try {
    renderWorkspace(await api.workspace());
  } catch (err) {
    renderWorkspaceError(err);
  }
}

function noteChainRecord(record) {
  if (!record || !Number.isFinite(record.seq)) return;
  if (record.seq >= head) {
    head = record.seq;
    if (record.hash) headHash = record.hash;
    renderChain();
    chainHead.setAttribute("data-source", "events");
  }
}

// --- 模式与密度 -----------------------------------------------------------

const appRoots = new Map();
for (const mode of MODES) {
  appRoots.set(mode, document.getElementById(`view-${mode}`));
}

const modeButtons = [...document.querySelectorAll(".modes [data-mode]")];
const densityButtons = [...document.querySelectorAll(".density [data-density]")];

function applyMode() {
  for (const mode of MODES) {
    appRoots.get(mode).hidden = mode !== state.mode;
  }
  for (const button of modeButtons) {
    button.setAttribute("aria-selected", String(button.dataset.mode === state.mode));
  }
  writeStored(MODE_KEY, state.mode);
}

function applyDensity() {
  document.body.dataset.density = state.density;
  for (const button of densityButtons) {
    button.setAttribute("aria-pressed", String(button.dataset.density === state.density));
  }
  writeStored(DENSITY_KEY, state.density);
}

for (const button of modeButtons) {
  button.addEventListener("click", () => {
    const mode = button.dataset.mode;
    if (!MODES.includes(mode) || mode === state.mode) return;
    state.mode = mode;
    applyMode();
    writeURL();
    emitState();
  });
}

for (const button of densityButtons) {
  button.addEventListener("click", () => {
    const density = button.dataset.density;
    if (!DENSITIES.includes(density) || density === state.density) return;
    state.density = density;
    applyDensity();
    writeURL();
    emitState();
  });
}

// --- 启动 -----------------------------------------------------------------

applyMode();
applyDensity();
writeURL();

views.push(mountEdit(appRoots.get("edit"), makeCtx()));
views.push(mountBrief(appRoots.get("brief"), makeCtx()));
views.push(mountAssay(appRoots.get("assay"), makeCtx()));

loadWorkspace();
writeURL();
renderStream(false);

const events = checking ? { close() {} } : connectEvents({
  open() {
    renderStream(true);
  },
  error() {
    renderStream(false);
  },
  event(payload) {
    if (payload.type === "chain/record") noteChainRecord(payload.data);
    for (const fn of listeners.event) fn(payload);
    for (const view of views) {
      try {
        view.update(payload);
      } catch (err) {
        console.error("view update failed", err);
      }
    }
  },
  gap() {
    loadWorkspace();
    for (const view of views) {
      try {
        view.update({ type: "gap", data: {}, seq: 0 });
      } catch (err) {
        console.error("view gap failed", err);
      }
    }
  },
});

window.addEventListener("pagehide", () => events.close());

// ?check=1 时加载检查器；checks.js 由另一个 agent 提供，缺席时不能白屏。
if (checking) {
  import("./checks.js").catch((err) => console.error("checks.js 未就绪", err));
}
