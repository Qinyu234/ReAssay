// 入口：URL/localStorage 状态、顶栏、SSE、切换模式、挂载三个视图。

import { api, connectEvents } from "./api.js";
import { middleEllipsis } from "./dom.js";
import { mount as mountEdit } from "./views/edit.js";
import { mount as mountBrief } from "./views/brief.js";
import { mount as mountAssay } from "./views/assay.js";
import { mount as mountSetup } from "./views/setup.js";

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
    pendingMark.title = "问题槽已被错误占用；另有 1 条未入链的记录";
  } else {
    pendingMark.classList.remove("overflow");
    pendingWord.textContent = "未入链";
    clearNumber(pendingWord);
    pendingMark.dataset.emphasis = "attention";
    pendingMark.hidden = critical || !pending;
    pendingMark.title = "上一次写没有入链（pending.json）：世界可能已被改动而链上没有记录";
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

// --- 补账（POST /api/sync） ------------------------------------------------
//
// 人工/IDE 的改动，若中间没有外部程序跑过，链是看不见的。补账把它补进去：
// 服务端拿「上次补账时的基准」与现在比对，有差别就写一条链记录。
// 界面只负责说清发生了什么，不编数字：没有在按钮上写「有 3 处未记录」这种东西，
// 因为那要么靠 mtime 猜、要么每次加载读全盘，两个都不该放在首页。
const backfillBtn = document.getElementById("backfill");
const backfillWord = document.getElementById("backfill-word");
const BACKFILL_IDLE = "补账";
let backfillBusy = false;
let backfillTimer = 0;

function summarizeSync(result) {
  const parts = [];
  if (result.changed) parts.push(`${result.changed} 改`);
  if (result.added) parts.push(`${result.added} 增`);
  if (result.removed) parts.push(`${result.removed} 删`);
  const detail = parts.length ? parts.join(" ") : `${result.pairs} 个路径`;
  return `已写入链 #${result.seq}：${detail}（人工/IDE）。撤销会回到补账之前。`;
}

// 没有基线时，第一次补账只是「从此刻开始记账」，之前发生过的改动不会被记下来。
// 这句话必须提前说，不能等点完才说。
async function loadSyncStatus() {
  try {
    const status = await api.syncStatus();
    if (!status || status.baseline) return;
    if (backfillWord.textContent !== BACKFILL_IDLE) return;
    backfillBtn.title = "还没有基线：第一次补账只建立基准，之前发生过的改动不记入链。";
  } catch {
    // 查不到状态不影响补账本身：按钮仍然可用，服务端会自己判断。
  }
}

backfillBtn.addEventListener("click", async () => {
  if (backfillBusy) return;
  backfillBusy = true;
  backfillBtn.disabled = true;
  clearTimeout(backfillTimer);
  backfillWord.textContent = "补账中";
  try {
    const result = await api.sync();
    if (result.created) {
      backfillWord.textContent = "已建基线";
      backfillBtn.title = "从此刻开始记账。之前发生过的改动无从知道，所以这一次不写链记录。";
    } else if (!result.pairs) {
      backfillWord.textContent = "无变化";
      backfillBtn.title = "世界与上次补账的基准一致，没有写链记录。";
    } else {
      backfillWord.textContent = "已补账";
      backfillBtn.title = summarizeSync(result);
      // SSE 也会送这条记录；这里主动取一次，是为了断线时界面也立刻对。
      if (result.seq) {
        try {
          const record = await api.record(result.seq);
          noteChainRecord(record);
          const payload = { type: "chain/record", data: record };
          for (const fn of listeners.event) fn(payload);
          for (const view of views) view.update(payload);
        } catch (err) {
          console.error("补账后取记录失败", err);
        }
      }
    }
  } catch (err) {
    backfillWord.textContent = "补账失败";
    backfillBtn.title = (err && err.message) || "补账失败";
  } finally {
    backfillBusy = false;
    backfillBtn.disabled = false;
    await loadWorkspace();
    backfillTimer = setTimeout(() => {
      backfillWord.textContent = BACKFILL_IDLE;
      backfillBtn.title =
        "把人工/IDE 的改动补进指令链：与上次补账的基准比较，有差别就写一条链记录。";
    }, 6000);
  }
});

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

const setup = mountSetup(document.getElementById("setup-panel"), makeCtx());
document.getElementById("setup-open")?.addEventListener("click", () => setup.open());

loadWorkspace();
loadSyncStatus();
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
