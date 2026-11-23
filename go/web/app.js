import { api, connectEvents } from "./api.js";
import { mount as mountEdit } from "./views/edit.js";
import { mount as mountBrief } from "./views/brief.js";
import { mount as mountAssay } from "./views/assay.js";
import { mount as mountSetup } from "./views/setup.js";

const MODES = ["edit", "brief", "assay"];
const DENSITIES = ["comfortable", "default", "compact"];
const MODE_KEY = "reassay.mode";
const DENSITY_KEY = "reassay.density";

const checking = new URLSearchParams(window.location.search).has("check");
const desktop = typeof window.runtime !== "undefined";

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
    return;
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
    workspace: params.get("ws") || "",
    project: params.get("project") || "",
    experiment: params.get("experiment") || "",
    path: params.get("path") || "",
    session: params.get("session") || "",
    seq: params.get("seq") || "",
    tool: params.get("tool") || "",
    config: params.get("config") || "",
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
  workspace: initial.workspace,
  project: initial.project,
  experiment: initial.experiment,
  path: initial.path,
  session: initial.session,
  seq: initial.seq,
  tool: initial.tool,
  config: initial.config,
  selection: null,
};

const listeners = { state: new Set(), event: new Set() };
const views = [];

function snapshot() {
  return Object.freeze({
    mode: state.mode,
    workspace: state.workspace,
    project: state.project,
    experiment: state.experiment,
    path: state.path,
    session: state.session,
    seq: state.seq,
    tool: state.tool,
    config: state.config,
    selection: state.selection ? Object.freeze({ ...state.selection }) : null,
    density: state.density,
  });
}

function writeURL() {
  const params = new URLSearchParams();
  params.set("density", state.density);
  if (state.workspace) params.set("ws", state.workspace);
  if (state.project) params.set("project", state.project);
  if (state.experiment) params.set("experiment", state.experiment);
  if (state.path) params.set("path", state.path);
  if (state.session) params.set("session", state.session);
  if (state.seq) params.set("seq", state.seq);
  if (state.tool) params.set("tool", state.tool);
  if (state.config) params.set("config", state.config);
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
  if (kind === "workspace" || kind === "project" || kind === "experiment") {
    const next = String(id || "");
    if (state[kind] === next) return;
    state[kind] = next;
    applySlotValue(kind);
    writeURL();
    emitState();
    return;
  }
  if (kind === "file") {
    state.path = String(id || "");
    state.selection = { kind: "file", id: state.path };
  } else if (kind === "line") {
    state.selection = { kind: "line", id: Number(id) };
  } else if (kind === "session") {
    state.session = String(id || "");
    state.tool = "";
    state.selection = { kind: "session", id: state.session };
  } else if (kind === "seq") {
    state.seq = String(id || "");
    state.selection = { kind: "seq", id: state.seq };
  } else if (kind === "tool") {
    state.tool = String(id || "");
    state.selection = { kind: "tool", id: state.tool };
  } else if (kind === "config") {
    state.config = String(id || "");
    state.selection = { kind: "config", id: state.config };
  } else if (kind === "clear") {
    state.tool = "";
    state.config = "";
    state.selection = null;
  } else {
    state.selection = { kind: String(kind), id };
  }
  writeURL();
  emitState();
}

function applyDensity() {
  document.body.dataset.density = state.density;
  writeStored(DENSITY_KEY, state.density);
}

function setDensity(density) {
  if (!DENSITIES.includes(density) || density === state.density) return;
  state.density = density;
  applyDensity();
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
    setDensity,
    createObject(kind) {
      return createSlotObject(kind);
    },
    on(name, fn) {
      const set = listeners[name];
      if (!set) return () => {};
      set.add(fn);
      return () => set.delete(fn);
    },
  };
}

const SLOT_KINDS = ["workspace", "project", "experiment"];
const SLOT_NAMES = {
  workspace: "Workspace",
  project: "Project",
  experiment: "Experiment",
};
const SLOT_TITLES = {
  workspace: "Workspace：选中后 Edit 左栏显示文件树",
  project: "Project：选中后 Brief 显示该 Project 的标记",
  experiment: "Experiment：选中后 Assay 显示实验 chip",
};
const slotSelects = new Map();
const slotObjects = { workspace: [], project: [], experiment: [] };
const slotSignatures = { workspace: "", project: "", experiment: "" };
const slotAutoSelected = { workspace: false, project: false, experiment: false };
for (const kind of SLOT_KINDS) {
  slotSelects.set(kind, document.getElementById(`slot-${kind}`));
}

function applySlotValue(kind) {
  const node = slotSelects.get(kind);
  if (!node) return;
  const id = state[kind];
  if (!id) {
    node.value = "";
    node.dataset.objectId = "";
    return;
  }
  if (![...node.options].some((option) => option.value === id)) {
    node.append(new Option(`${id}（不存在）`, id));
  }
  node.value = id;
  node.dataset.objectId = id;
}

function renderSlot(kind, objects, err) {
  const node = slotSelects.get(kind);
  if (!node) return;
  const label = SLOT_NAMES[kind];
  const previous = node.value || state[kind];
  node.textContent = "";
  node.append(new Option(`未选择 ${label}`, ""));
  for (const object of Array.isArray(objects) ? objects : []) {
    if (!object || !object.id) continue;
    const option = new Option(object.name || object.id, object.id);
    option.title = `${label}：${object.name || object.id}`;
    node.append(option);
  }
  if (previous) {
    if (![...node.options].some((option) => option.value === previous)) {
      node.append(new Option(`${previous}（不存在）`, previous));
    }
    node.value = previous;
  }
  if (err) {
    node.disabled = true;
    node.dataset.unwired = "GET /api/objects";
    node.dataset.textDisabled = "";
    node.title = `读取 ${label} 失败：GET /api/objects（${(err && err.message) || "请求失败"}）`;
  } else {
    node.disabled = false;
    delete node.dataset.unwired;
    delete node.dataset.textDisabled;
    node.title = SLOT_TITLES[kind];
  }
  node.dataset.objectId = node.value;
}

function maybeAutoSelectSlot(kind, objects) {
  if (slotAutoSelected[kind]) return;
  if (state[kind]) {
    slotAutoSelected[kind] = true;
    return;
  }
  if (!Array.isArray(objects) || objects.length !== 1) return;
  const only = objects[0];
  if (!only || !only.id) return;
  slotAutoSelected[kind] = true;
  select(kind, only.id);
}

async function loadSlot(kind) {
  const node = slotSelects.get(kind);
  try {
    const data = await api.objects(kind);
    const objects = data && Array.isArray(data.objects) ? data.objects : [];
    const signature = JSON.stringify(objects.map((object) => [object.id, object.name]));
    slotObjects[kind] = objects;
    if (signature !== slotSignatures[kind] || !node || node.disabled) {
      slotSignatures[kind] = signature;
      renderSlot(kind, objects, null);
    }
    maybeAutoSelectSlot(kind, objects);
  } catch (err) {
    renderSlot(kind, slotObjects[kind], err);
  }
}

function loadSlots() {
  for (const kind of SLOT_KINDS) loadSlot(kind);
}

function showSlotError(kind, err) {
  const node = slotSelects.get(kind);
  if (!node) return;
  node.title = `${SLOT_NAMES[kind]} 新建失败：${(err && err.message) || "请求失败"}`;
}

async function defaultWorkspaceRoot() {
  try {
    const ws = await api.workspace();
    return (ws && ws.root) || "";
  } catch {
    return "";
  }
}

async function createSlotObject(kind) {
  const label = SLOT_NAMES[kind];
  const rawName = window.prompt(`新建 ${label} 名称`, "");
  if (rawName === null) return null;
  const name = rawName.trim();
  const payload = { kind, name };
  if (!name) {
    const err = { status: 0, message: "名称不能为空" };
    showSlotError(kind, err);
    throw err;
  }
  if (kind === "workspace") {
    const rawRoot = window.prompt("Workspace 根目录", await defaultWorkspaceRoot());
    if (rawRoot === null) return null;
    const root = rawRoot.trim();
    if (!root) {
      const err = { status: 0, message: "根目录不能为空" };
      showSlotError(kind, err);
      throw err;
    }
    payload.root = root;
  }
  let created;
  try {
    created = await api.createObject(payload);
  } catch (err) {
    showSlotError(kind, err);
    throw err;
  }
  slotSignatures[kind] = "";
  await loadSlot(kind);
  if (created && created.id) select(kind, created.id);
  return created;
}

for (const kind of SLOT_KINDS) {
  const node = slotSelects.get(kind);
  if (!node) continue;
  node.addEventListener("change", () => select(kind, node.value));
  const add = document.querySelector(`[data-slot-add="${kind}"]`);
  if (add) {
    add.addEventListener("click", () => {
      createSlotObject(kind).catch(() => {});
    });
  }
}

const statusMenu = document.getElementById("status-menu");
const statusSummary = document.getElementById("status-summary");
const statusWord = document.getElementById("status-word");
const chainHead = document.getElementById("chain-head");
const chainHash = document.getElementById("chain-hash");
const streamWord = document.getElementById("stream-word");
const pendingWord = document.getElementById("pending-word");
const backfillBtn = document.getElementById("backfill");

let head = 0;
let headHash = "";
let pending = false;
let streamUp = false;

function streamText() {
  if (checking) return "检查";
  if (desktop) return "桌面轮询";
  return streamUp ? "已连接" : "断线";
}

function renderStatus() {
  const offline = !checking && !desktop && !streamUp;
  const word = pending ? "未入账" : offline ? "离线" : "已入链";
  statusWord.textContent = word;
  statusMenu.dataset.pending = pending ? "true" : "false";
  statusMenu.dataset.offline = offline ? "true" : "false";
  statusSummary.title = `${word} · 链头 #${head} · 哈希 ${
    headHash ? headHash.slice(0, 8) : "空"
  } · 事件流 ${streamText()} · 未入账 ${pending ? "是" : "否"}`;
  chainHead.textContent = `#${head}`;
  chainHead.setAttribute("data-num", "");
  chainHead.setAttribute("data-source", "workspace");
  chainHead.title = `链头 seq ${head}`;
  chainHash.textContent = headHash ? headHash.slice(0, 8) : "—";
  chainHash.title = headHash || "链为空";
  streamWord.textContent = streamText();
  pendingWord.textContent = pending ? "是" : "否";
}

function renderWorkspace(ws) {
  head = Number(ws.chain && ws.chain.head) || 0;
  headHash = (ws.chain && ws.chain.hash) || "";
  pending = Boolean(ws.chain && ws.chain.pending);
  document.body.dataset.pending = pending ? "true" : "false";
  renderStatus();
}

function renderWorkspaceError(err) {
  chainHead.textContent = err.status ? `读取失败 ${err.status}` : "读取失败";
  chainHead.removeAttribute("data-num");
  chainHead.removeAttribute("data-source");
  chainHead.title = err.message || "读取 /api/workspace 失败";
  chainHash.textContent = "—";
  chainHash.title = chainHead.title;
  renderStatus();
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
    renderStatus();
  }
}

let backfillBusy = false;
let backfillTimer = 0;
const BACKFILL_IDLE = "补账";

function summarizeSync(result) {
  const parts = [];
  if (result.changed) parts.push(`${result.changed} 改`);
  if (result.added) parts.push(`${result.added} 增`);
  if (result.removed) parts.push(`${result.removed} 删`);
  const detail = parts.length ? parts.join(" ") : `${result.pairs} 个路径`;
  return `已写入链 #${result.seq}：${detail}（人工/IDE）。撤销会回到补账之前。`;
}

async function loadSyncStatus() {
  try {
    const status = await api.syncStatus();
    if (!status || status.baseline) return;
    if (backfillBtn.textContent !== BACKFILL_IDLE) return;
    backfillBtn.title = "还没有基线：第一次补账只建立基准，之前发生过的改动不记入链。";
  } catch {
    return;
  }
}

backfillBtn.addEventListener("click", async () => {
  if (backfillBusy) return;
  backfillBusy = true;
  backfillBtn.disabled = true;
  clearTimeout(backfillTimer);
  backfillBtn.textContent = "补账中";
  try {
    const result = await api.sync();
    if (result.created) {
      backfillBtn.textContent = "已建基线";
      backfillBtn.title = "从此刻开始记账。之前发生过的改动无从知道，所以这一次不写链记录。";
    } else if (!result.pairs) {
      backfillBtn.textContent = "无变化";
      backfillBtn.title = "世界与上次补账的基准一致，没有写链记录。";
    } else {
      backfillBtn.textContent = "已补账";
      backfillBtn.title = summarizeSync(result);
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
    backfillBtn.textContent = "补账失败";
    backfillBtn.title = (err && err.message) || "补账失败";
  } finally {
    backfillBusy = false;
    backfillBtn.disabled = false;
    await loadWorkspace();
    backfillTimer = setTimeout(() => {
      backfillBtn.textContent = BACKFILL_IDLE;
      backfillBtn.title =
        "把人工/IDE 的改动补进指令链：与上次补账的基准比较，有差别就写一条链记录。";
    }, 6000);
  }
});

document.addEventListener("click", (event) => {
  if (!statusMenu.open) return;
  if (!statusMenu.contains(event.target)) statusMenu.open = false;
});

const appRoots = new Map();
for (const mode of MODES) {
  appRoots.set(mode, document.getElementById(`view-${mode}`));
}

const modeButtons = [...document.querySelectorAll(".modes [data-mode]")];

function applyMode() {
  for (const mode of MODES) {
    appRoots.get(mode).hidden = mode !== state.mode;
  }
  for (const button of modeButtons) {
    button.setAttribute("aria-selected", String(button.dataset.mode === state.mode));
  }
  writeStored(MODE_KEY, state.mode);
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

applyMode();
applyDensity();
writeURL();

views.push(mountEdit(appRoots.get("edit"), makeCtx()));
views.push(mountBrief(appRoots.get("brief"), makeCtx()));
views.push(mountAssay(appRoots.get("assay"), makeCtx()));

const setup = mountSetup(document.getElementById("setup-panel"), makeCtx());
document.getElementById("setup-open")?.addEventListener("click", () => setup.open());

if (!desktop) loadWorkspace();
loadSlots();
loadSyncStatus();
writeURL();
renderStatus();

let events = { close() {} };
if (!checking) {
  if (desktop) {
    let lastHead = head;
    let lastPending = pending;
    let first = true;
    const tick = async () => {
      try {
        const ws = await api.workspace();
        const nextHead = Number(ws.chain && ws.chain.head) || 0;
        const nextPending = Boolean(ws.chain && ws.chain.pending);
        renderWorkspace(ws);
        if (!first && (nextHead !== lastHead || nextPending !== lastPending)) {
          const payload = { type: "gap", data: {}, seq: 0 };
          for (const view of views) {
            try {
              view.update(payload);
            } catch (err) {
              console.error("desktop gap failed", err);
            }
          }
        }
        lastHead = nextHead;
        lastPending = nextPending;
        if (!first) loadSlots();
        first = false;
      } catch (err) {
        renderWorkspaceError(err);
      }
    };
    tick();
    const poll = window.setInterval(tick, 2000);
    window.addEventListener("pagehide", () => window.clearInterval(poll), { once: true });
  } else {
    events = connectEvents({
      open() {
        streamUp = true;
        renderStatus();
      },
      error() {
        streamUp = false;
        renderStatus();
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
        loadSlots();
        for (const view of views) {
          try {
            view.update({ type: "gap", data: {}, seq: 0 });
          } catch (err) {
            console.error("view gap failed", err);
          }
        }
      },
    });
  }
}

window.addEventListener("pagehide", () => {
  events.close();
});

if (checking) {
  import("./checks.js").catch((err) => console.error("checks.js 未就绪", err));
}
