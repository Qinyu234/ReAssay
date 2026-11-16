import { invoke } from "@tauri-apps/api/core";
import { open } from "@tauri-apps/plugin-dialog";
import "./styles.css";

type ViewId = "edit" | "assay" | "brief";

type WorkspaceInfo = { root: string };
type RecordRow = { seq: number; kind: string; payload: string };
type VerifyReport = {
  instructions: number;
  decisions: number;
  reads: number;
  external_events: number;
  outbound_events: number;
  denials: number;
  matched: boolean;
};
type ScriptReport = { ok: boolean; stopped_at: number | null; log: string[] };
type DiffReport = {
  matched: boolean;
  first_difference: string | null;
  present_left: boolean | null;
  present_right: boolean | null;
  files_left: number;
  files_right: number;
};

const state = {
  root: "" as string,
  path: "" as string,
  tipSeq: 0 as number,
  tipHash: "" as string,
  view: "edit" as ViewId,
};

const app = document.querySelector("#app");
if (!app) {
  throw new Error("#app missing");
}

app.innerHTML = `
  <header class="topbar">
    <div class="brand">ReAssay<span>chain is truth · views are folds</span></div>
    <nav class="views" role="tablist" aria-label="Views">
      <button type="button" data-view="edit" aria-selected="true">Edit</button>
      <button type="button" data-view="assay" aria-selected="false">Assay</button>
      <button type="button" data-view="brief" aria-selected="false">Brief</button>
    </nav>
    <div class="workspace-controls">
      <code id="root-label">(no workspace)</code>
      <button type="button" class="action" id="btn-open">Open</button>
      <button type="button" class="action primary" id="btn-init">Init</button>
    </div>
  </header>

  <section id="edit" class="pane" role="tabpanel">
    <aside class="file-tree">
      <h2>Paths</h2>
      <div class="tree-actions">
        <button type="button" class="action" id="btn-new" disabled>New</button>
        <button type="button" class="action danger" id="btn-delete" disabled>Delete</button>
        <button type="button" class="action" id="btn-refresh" disabled>Refresh</button>
      </div>
      <ul id="path-list"></ul>
    </aside>
    <div class="editor-shell">
      <div class="editor-meta">
        <div class="path" id="current-path">select a path</div>
        <div class="tip" id="tip-label">tip —</div>
        <button type="button" class="action" id="btn-save" disabled>Save</button>
        <button type="button" class="action" id="btn-undo" disabled>Undo tip</button>
      </div>
      <textarea id="editor" spellcheck="false" placeholder="Protected contents. Save appends a stored event."></textarea>
      <div class="script-bar">
        <div class="row">
          <button type="button" class="action primary" id="btn-run" disabled>Run script</button>
          <button type="button" class="action" id="btn-plan" disabled>Plan</button>
          <button type="button" class="action" id="btn-verify" disabled>Verify</button>
          <span class="status" id="edit-status"></span>
        </div>
        <div class="grants">
          <label><input type="checkbox" id="grant-net" /> net</label>
          <label><input type="checkbox" id="grant-rust" /> rust</label>
          <label><input type="checkbox" id="grant-sql" /> sql</label>
          <label><input type="checkbox" id="grant-model" /> model</label>
          <label><input type="checkbox" id="grant-confidential" /> confidential</label>
          <label class="pid">permission_id <input type="text" id="permission-id" name="permission_id" placeholder="root" spellcheck="false" autocomplete="off" /></label>
        </div>
        <textarea id="script" spellcheck="false" placeholder="echo hello > note.txt"></textarea>
      </div>
    </div>
    <aside class="margin-rail">
      <h2>Margin</h2>
      <div id="margin-notes"></div>
    </aside>
  </section>

  <section id="assay" class="pane" role="tabpanel" hidden>
    <div class="evidence">
      <h2>Assay</h2>
      <p class="lede">Read-only evidence. No scores, no winners — restorable or incomparable, and the first byte difference.</p>
      <div class="actions">
        <button type="button" class="action primary" id="btn-projection">Projection</button>
        <button type="button" class="action" id="btn-records">Records</button>
        <button type="button" class="action" id="btn-verify-assay">Verify</button>
        <button type="button" class="action" id="btn-compare">Compare roots</button>
        <button type="button" class="action" id="btn-trial">First difference</button>
        <button type="button" class="action" id="btn-pick-right">Pick other…</button>
        <button type="button" class="action" id="btn-objects-grep" disabled>Objects grep</button>
        <button type="button" class="action" id="btn-tool-map" disabled>Tool map</button>
      </div>
      <div class="stream" id="evidence-stream"></div>
    </div>
    <aside class="assay-side">
      <p>Compare another workspace (same machine paths).</p>
      <label for="compare-right">Other root</label>
      <input id="compare-right" placeholder="D:\\path\\to\\other" />
      <label for="objects-needle" style="margin-top:1rem;display:block">CAS needle</label>
      <input id="objects-needle" placeholder="search objects/" autocomplete="off" spellcheck="false" />
      <p style="margin-top:1rem">UI never stores truth. Every row is fold(chain) or a command result.</p>
    </aside>
  </section>

  <section id="brief" class="pane" role="tabpanel" hidden>
    <header class="brief-top">
      <div>
        <h2>Brief</h2>
        <p class="lede" id="brief-lede">构建态：在点状网格上做模块／架构设计。运行态：看阻塞落在哪。</p>
      </div>
      <div class="brief-mode" role="tablist" aria-label="Brief 态">
        <button type="button" data-brief-mode="build" aria-selected="true">构建</button>
        <button type="button" data-brief-mode="runtime" aria-selected="false">运行</button>
      </div>
      <div class="status" id="brief-status"></div>
    </header>
    <div class="brief-shell" data-mode="build">
      <aside class="brief-rail brief-rail-left" aria-label="Brief 调参">
        <h3>调参</h3>
        <label for="brief-filter">节点过滤</label>
        <input id="brief-filter" placeholder="kind / seq / 关键字" />
        <label for="brief-layout">布局</label>
        <select id="brief-layout">
          <option value="linear" selected>链序（过渡）</option>
          <option value="compact">紧凑</option>
        </select>
        <p class="rail-note" id="brief-rail-note">构建：网格上摆模块与端口。调参不写链。</p>
      </aside>
      <div class="brief-center">
        <div class="brief-toolbar">
          <button type="button" class="action primary" id="btn-brief-refresh">刷新 fold</button>
          <button type="button" class="action" id="btn-brief-fit" disabled title="占位：适应画布">适应画布</button>
        </div>
        <div class="n8n-canvas" id="brief-canvas"></div>
      </div>
      <aside class="brief-rail brief-rail-right" aria-label="Brief 操作">
        <h3 id="brief-ops-title">设计</h3>
        <p class="rail-note" id="brief-selection">未选中模块。点画布节点查看端口与说明。</p>
        <div id="brief-ops" class="brief-ops" hidden>
          <button type="button" class="action" id="btn-brief-retry" disabled title="运行态：重试写链未裁">重试（待裁）</button>
          <button type="button" class="action" id="btn-brief-advance" disabled title="推进写盘未裁（D1）">推进（待裁）</button>
        </div>
        <pre class="brief-inspect" id="brief-inspect"></pre>
      </aside>
    </div>
  </section>
`;

const rootLabel = $("#root-label");
const pathList = $("#path-list");
const currentPath = $("#current-path");
const tipLabel = $("#tip-label");
const editor = $("#editor") as HTMLTextAreaElement;
const scriptBox = $("#script") as HTMLTextAreaElement;
const editStatus = $("#edit-status");
const marginNotes = $("#margin-notes");
const evidenceStream = $("#evidence-stream");
const briefCanvas = $("#brief-canvas");
const briefStatus = $("#brief-status");
const briefFilter = $("#brief-filter") as HTMLInputElement;
const briefLayout = $("#brief-layout") as HTMLSelectElement;
const briefSelection = $("#brief-selection");
const briefOps = $("#brief-ops");
const briefInspect = $("#brief-inspect");
const compareRight = $("#compare-right") as HTMLInputElement;

type BriefItem = {
  id: string;
  seq: number;
  kind: string;
  payload: string;
  tip: boolean;
};

type BriefEdge = { from_node: string; to_node: string; from: string; to: string };

let briefItems: BriefItem[] = [];
let briefEdges: BriefEdge[] = [];
let briefSelectedId: string | null = null;
let briefMode: "build" | "runtime" = "build";
let briefSource: "port_graph" | "chain_fold" | "" = "";

const briefLede = $("#brief-lede");
const briefRailNote = $("#brief-rail-note");
const briefOpsTitle = $("#brief-ops-title");
const briefShell = $(".brief-shell");

function setBriefMode(mode: "build" | "runtime") {
  briefMode = mode;
  briefShell.dataset.mode = mode;
  for (const btn of document.querySelectorAll<HTMLButtonElement>("[data-brief-mode]")) {
    btn.setAttribute("aria-selected", String(btn.dataset.briefMode === mode));
  }
  if (mode === "build") {
    briefLede.textContent =
      "构建态：点状网格上做模块／架构／瓶装式设计（参照 n8n）。图是 fold，不是本地工程文件。";
    briefRailNote.textContent = "构建：摆模块与端口。调参只影响投影，不写链。";
    briefOpsTitle.textContent = "设计";
  } else {
    briefLede.textContent =
      "运行态：同一画布上看阻塞落在哪一模块／边上。不另存第二真相。";
    briefRailNote.textContent = "运行：过滤阻塞与证据。调参不写链。";
    briefOpsTitle.textContent = "阻塞／操作";
  }
  renderBriefCanvas();
}

for (const btn of document.querySelectorAll<HTMLButtonElement>("[data-brief-mode]")) {
  btn.addEventListener("click", () => {
    const mode = btn.dataset.briefMode;
    if (mode === "build" || mode === "runtime") {
      setBriefMode(mode);
    }
  });
}

function $(selector: string): HTMLElement {
  const el = document.querySelector(selector);
  if (!(el instanceof HTMLElement)) {
    throw new Error(`missing ${selector}`);
  }
  return el;
}

function setStatus(el: HTMLElement, text: string) {
  el.textContent = text;
}

function requireRoot(): string {
  if (!state.root) {
    throw new Error("open or init a workspace first");
  }
  return state.root;
}

function setView(view: ViewId) {
  state.view = view;
  for (const id of ["edit", "assay", "brief"] as ViewId[]) {
    const pane = document.querySelector(`#${id}`);
    if (pane instanceof HTMLElement) {
      pane.hidden = id !== view;
    }
  }
  document.querySelectorAll(".views button").forEach((btn) => {
    if (btn instanceof HTMLButtonElement) {
      btn.setAttribute("aria-selected", String(btn.dataset.view === view));
    }
  });
}

function setRoot(root: string) {
  state.root = root;
  rootLabel.textContent = root || "(no workspace)";
  const enabled = Boolean(root);
  for (const id of [
    "btn-new",
    "btn-delete",
    "btn-refresh",
    "btn-save",
    "btn-undo",
    "btn-run",
    "btn-plan",
    "btn-verify",
    "btn-projection",
    "btn-records",
    "btn-verify-assay",
    "btn-compare",
    "btn-trial",
    "btn-pick-right",
    "btn-objects-grep",
    "btn-tool-map",
    "btn-brief-refresh",
  ]) {
    const btn = document.querySelector(`#${id}`);
    if (btn instanceof HTMLButtonElement) {
      btn.disabled = !enabled;
    }
  }
}

function selectedGrants(): string[] {
  const grants: string[] = [];
  for (const id of [
    "grant-net",
    "grant-rust",
    "grant-sql",
    "grant-model",
    "grant-confidential",
  ]) {
    const el = document.querySelector(`#${id}`);
    if (el instanceof HTMLInputElement && el.checked) {
      grants.push(id.replace("grant-", ""));
    }
  }
  return grants;
}

function selectedPermissionId(): string | null {
  const el = document.querySelector("#permission-id");
  if (!(el instanceof HTMLInputElement)) return null;
  const v = el.value.trim();
  return v.length > 0 ? v : null;
}

async function refreshTip() {
  const root = requireRoot();
  const json = await invoke<string>("projection_json", { root });
  const parsed = JSON.parse(json) as { tip?: { seq: number; hash: string } };
  state.tipSeq = parsed.tip?.seq ?? 0;
  state.tipHash = parsed.tip?.hash ?? "";
  const short = state.tipHash ? state.tipHash.slice(0, 12) : "—";
  tipLabel.textContent = `tip ${state.tipSeq} · ${short}`;
}

async function refreshPaths() {
  const root = requireRoot();
  const paths = await invoke<string[]>("list_paths", { root });
  pathList.innerHTML = "";
  if (paths.length === 0) {
    const empty = document.createElement("li");
    empty.innerHTML = `<button type="button" disabled style="color:var(--muted)">empty</button>`;
    pathList.appendChild(empty);
  }
  for (const path of paths) {
    const li = document.createElement("li");
    const btn = document.createElement("button");
    btn.type = "button";
    btn.textContent = path;
    btn.setAttribute("aria-current", path === state.path ? "true" : "false");
    btn.addEventListener("click", () => void openPath(path));
    li.appendChild(btn);
    pathList.appendChild(li);
  }
}

async function openPath(path: string) {
  const root = requireRoot();
  const text = await invoke<string>("read_path", { root, path });
  state.path = path;
  currentPath.textContent = path;
  editor.value = text;
  await refreshMargin();
  await refreshPaths();
}

async function refreshMargin() {
  const root = requireRoot();
  const records = await invoke<RecordRow[]>("list_records", { root });
  marginNotes.innerHTML = "";
  const related = records
    .filter((row) => {
      if (row.kind === "denial") return true;
      if (!state.path) return false;
      return row.payload.includes(state.path);
    })
    .slice(-16)
    .reverse();
  if (related.length === 0) {
    marginNotes.innerHTML = `<div class="note"><div class="meta">empty</div>No margin facts yet. Denials and path-touching records land here.</div>`;
    return;
  }
  for (const row of related) {
    const note = document.createElement("div");
    note.className = row.kind === "denial" ? "note denial" : "note";
    note.innerHTML = `<div class="meta">seq ${row.seq} · ${escapeHtml(row.kind)}</div>${escapeHtml(row.payload)}`;
    marginNotes.appendChild(note);
  }
}

async function refreshWorkspace() {
  await refreshTip();
  await refreshPaths();
  await refreshMargin();
  if (state.path) {
    try {
      await openPath(state.path);
    } catch {
      state.path = "";
      currentPath.textContent = "select a path";
      editor.value = "";
    }
  }
}

function pushEvidence(title: string, body: string, tone: "ok" | "bad" | "neutral" = "neutral") {
  const article = document.createElement("article");
  article.innerHTML = `<header><span>${escapeHtml(title)}</span><span>${new Date().toLocaleTimeString()}</span></header>`;
  const pre = document.createElement("pre");
  pre.className = tone === "neutral" ? "" : tone;
  pre.textContent = body;
  article.appendChild(pre);
  evidenceStream.prepend(article);
}

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

document.querySelectorAll(".views button").forEach((btn) => {
  btn.addEventListener("click", () => {
    const view = (btn as HTMLButtonElement).dataset.view as ViewId;
    setView(view);
    if (view === "brief" && state.root) {
      void refreshBrief();
    }
  });
});

$("#btn-open").addEventListener("click", async () => {
  try {
    const selected = await open({ directory: true, multiple: false });
    if (typeof selected !== "string") return;
    const info = await invoke<WorkspaceInfo>("workspace_open", { root: selected });
    setRoot(info.root);
    state.path = "";
    currentPath.textContent = "select a path";
    editor.value = "";
    setStatus(editStatus, "opened");
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-init").addEventListener("click", async () => {
  try {
    const selected = await open({ directory: true, multiple: false });
    if (typeof selected !== "string") return;
    const info = await invoke<WorkspaceInfo>("workspace_init", { root: selected });
    setRoot(info.root);
    state.path = "";
    currentPath.textContent = "select a path";
    editor.value = "";
    setStatus(editStatus, "initialized");
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-refresh").addEventListener("click", async () => {
  try {
    await refreshWorkspace();
    setStatus(editStatus, "refreshed");
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-new").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    const path = window.prompt("New relative path");
    if (!path) return;
    const seq = await invoke<number>("write_path", {
      root,
      path,
      content: "",
    });
    state.path = path;
    editor.value = "";
    currentPath.textContent = path;
    setStatus(editStatus, `created seq=${seq}`);
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-delete").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    if (!state.path) {
      setStatus(editStatus, "select a path first");
      return;
    }
    if (!window.confirm(`Delete ${state.path}? Appends rm stored event.`)) return;
    const seq = await invoke<number>("remove_path", { root, path: state.path });
    setStatus(editStatus, `deleted seq=${seq}`);
    state.path = "";
    currentPath.textContent = "select a path";
    editor.value = "";
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-save").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    if (!state.path) {
      const path = window.prompt("Path to write (relative)");
      if (!path) return;
      state.path = path;
    }
    const seq = await invoke<number>("write_path", {
      root,
      path: state.path,
      content: editor.value,
    });
    setStatus(editStatus, `saved seq=${seq}`);
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-undo").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    await refreshTip();
    if (state.tipSeq === 0) {
      setStatus(editStatus, "nothing to undo");
      return;
    }
    const applied = await invoke<number>("undo_seq", { root, seq: state.tipSeq });
    setStatus(editStatus, `undo applied=${applied}`);
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-run").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    const report = await invoke<ScriptReport>("run_script", {
      args: {
        root,
        script: scriptBox.value,
        grants: selectedGrants(),
        permission_id: selectedPermissionId(),
      },
    });
    setStatus(
      editStatus,
      report.ok ? "script ok" : `stopped_at=${report.stopped_at ?? "?"}`,
    );
    pushEvidence("script", report.log.join("\n") || "(empty log)", report.ok ? "ok" : "bad");
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-plan").addEventListener("click", async () => {
  try {
    const rendered = await invoke<string>("plan_script", { script: scriptBox.value });
    setStatus(editStatus, "plan + port-graph compiled");
    pushEvidence("plan", rendered);
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

async function doVerify(target: HTMLElement) {
  const root = requireRoot();
  const report = await invoke<VerifyReport>("verify_workspace", { root });
  const body = JSON.stringify(report, null, 2);
  setStatus(target, report.matched ? "verify matched" : "verify mismatched");
  pushEvidence("verify", body, report.matched ? "ok" : "bad");
}

$("#btn-verify").addEventListener("click", () => {
  void doVerify(editStatus).catch((err) => setStatus(editStatus, String(err)));
});

$("#btn-verify-assay").addEventListener("click", () => {
  void doVerify(editStatus).catch((err) => pushEvidence("verify error", String(err), "bad"));
});

$("#btn-projection").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    const json = await invoke<string>("projection_json", { root });
    pushEvidence("projection", json);
  } catch (err) {
    pushEvidence("projection error", String(err), "bad");
  }
});

$("#btn-records").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    const rows = await invoke<RecordRow[]>("list_records", { root });
    const body = rows.map((row) => `${row.seq}\t${row.kind}\t${row.payload}`).join("\n");
    pushEvidence("records", body || "(empty)");
  } catch (err) {
    pushEvidence("records error", String(err), "bad");
  }
});

$("#btn-compare").addEventListener("click", async () => {
  try {
    const left = requireRoot();
    const right = compareRight.value.trim();
    if (!right) {
      pushEvidence("compare", "set the other root path first", "bad");
      return;
    }
    const json = await invoke<string>("compare_roots", { left, right });
    const tone = json.includes("incomparable") ? "bad" : "ok";
    pushEvidence("compare", json, tone);
  } catch (err) {
    pushEvidence("compare error", String(err), "bad");
  }
});

$("#btn-trial").addEventListener("click", async () => {
  try {
    const left = requireRoot();
    const right = compareRight.value.trim() || left;
    const diff = await invoke<DiffReport>("trial_diff", { left, right });
    pushEvidence("first_difference", JSON.stringify(diff, null, 2), diff.matched ? "ok" : "bad");
  } catch (err) {
    pushEvidence("trial error", String(err), "bad");
  }
});

$("#btn-pick-right").addEventListener("click", async () => {
  try {
    const selected = await open({ directory: true, multiple: false });
    if (typeof selected === "string") {
      compareRight.value = selected;
    }
  } catch (err) {
    pushEvidence("pick error", String(err), "bad");
  }
});

const objectsNeedle = $("#objects-needle") as HTMLInputElement;

$("#btn-objects-grep").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    const needle = objectsNeedle.value.trim();
    if (!needle) {
      pushEvidence("objects-grep", "set a CAS needle first", "bad");
      return;
    }
    const hits = await invoke<string[]>("objects_grep", { root, needle });
    pushEvidence("objects-grep", hits.join("\n") || "(no hits)");
  } catch (err) {
    pushEvidence("objects-grep error", String(err), "bad");
  }
});

$("#btn-tool-map").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    const rows = await invoke<
      { tool: string; argv_digest: string; seq: number }[]
    >("tool_map_list", { root });
    const body = rows
      .map((r) => `${r.tool}\t${r.argv_digest.slice(0, 12)}\t${r.seq}`)
      .join("\n");
    pushEvidence("tool-map", body || "(empty)");
  } catch (err) {
    pushEvidence("tool-map error", String(err), "bad");
  }
});

function filteredBriefItems(): BriefItem[] {
  const q = briefFilter.value.trim().toLowerCase();
  if (!q) {
    return briefItems;
  }
  return briefItems.filter(
    (item) =>
      item.id.toLowerCase().includes(q) ||
      item.kind.toLowerCase().includes(q) ||
      String(item.seq).includes(q) ||
      item.payload.toLowerCase().includes(q),
  );
}

function selectBriefNode(id: string | null) {
  briefSelectedId = id;
  const item = briefItems.find((n) => n.id === id) ?? null;
  for (const node of briefCanvas.querySelectorAll(".n8n-node")) {
    const el = node as HTMLElement;
    el.classList.toggle("selected", el.dataset.id === id);
  }
  if (!item) {
    briefSelection.textContent =
      "未选中节点。点画布上的模块查看详情与可执行操作。";
    briefOps.hidden = true;
    briefInspect.textContent = "";
    return;
  }
  briefSelection.textContent = item.tip
    ? `已选 tip · ${item.id}`
    : `已选 ${item.kind || "node"} · ${item.id}`;
  briefOps.hidden = false;
  briefInspect.textContent = item.payload;
}

function renderBriefCanvas() {
  const items = filteredBriefItems();
  const compact = briefLayout.value === "compact";
  const dx = compact ? 168 : 220;
  const nodeW = compact ? 140 : 180;
  const stageW = Math.max(640, 120 + Math.max(items.length, 1) * dx);
  const stageH = Math.max(briefCanvas.clientHeight || 0, 420);
  const y = Math.max(96, Math.floor(stageH / 2) - 52);
  const x0 = 48;
  const pos = new Map<string, { x: number; y: number }>();

  briefCanvas.innerHTML = "";
  const stage = document.createElement("div");
  stage.className = "n8n-stage";
  stage.style.width = `${stageW}px`;
  stage.style.height = `${stageH}px`;

  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("class", "n8n-wires");
  svg.setAttribute("viewBox", `0 0 ${stageW} ${stageH}`);
  svg.setAttribute("width", String(stageW));
  svg.setAttribute("height", String(stageH));

  for (let i = 0; i < items.length; i += 1) {
    const item = items[i];
    const x = x0 + i * dx;
    pos.set(item.id, { x, y });
    const node = document.createElement("div");
    node.className = item.tip ? "n8n-node tip" : "n8n-node";
    if (
      briefMode === "runtime" &&
      briefSource === "port_graph" &&
      !item.tip &&
      i === items.length - 1
    ) {
      node.classList.add("blocked");
    }
    if (item.id === briefSelectedId) {
      node.classList.add("selected");
    }
    node.dataset.id = item.id;
    node.style.left = `${x}px`;
    node.style.top = `${y}px`;
    node.style.width = `${nodeW}px`;
    const title = item.tip ? "tip" : item.kind || item.id;
    node.innerHTML = `
      <span class="port in" aria-hidden="true"></span>
      <div class="head"><span class="dot"></span>${escapeHtml(title)}</div>
      <div class="body">${escapeHtml(item.payload)}</div>
      <span class="port out" aria-hidden="true"></span>
    `;
    node.addEventListener("click", () => selectBriefNode(item.id));
    stage.appendChild(node);
  }

  const wires =
    briefEdges.length > 0
      ? briefEdges
      : items.slice(1).map((item, i) => ({
          from_node: items[i].id,
          to_node: item.id,
          from: "",
          to: "",
        }));
  for (const edge of wires) {
    const a = pos.get(edge.from_node);
    const b = pos.get(edge.to_node);
    if (!a || !b) {
      continue;
    }
    const x1 = a.x + nodeW;
    const x2 = b.x;
    const mid = (x1 + x2) / 2;
    const cy = a.y + 52;
    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    path.setAttribute("d", `M ${x1} ${cy} C ${mid} ${cy}, ${mid} ${cy}, ${x2} ${cy}`);
    svg.appendChild(path);
  }

  stage.appendChild(svg);
  briefCanvas.appendChild(stage);
  if (
    briefSelectedId !== null &&
    !items.some((item) => item.id === briefSelectedId)
  ) {
    selectBriefNode(null);
  }
}

async function refreshBrief() {
  try {
    const root = requireRoot();
    const script = scriptBox.value.trim();
    const snap = await invoke<{
      tip: { seq: number; hash: string };
      source?: string;
      nodes: Array<{
        id?: string;
        seq?: number;
        ordinal?: number | null;
        kind?: string;
        label?: string;
        payload?: string;
      }>;
      edges?: BriefEdge[];
      note: string;
    }>("brief_snapshot", { root, script: script || null });

    briefSource =
      snap.source === "port_graph" || snap.source === "chain_fold"
        ? snap.source
        : "";
    briefEdges = snap.edges ?? [];
    briefItems = [
      {
        id: "tip",
        seq: snap.tip.seq,
        kind: "tip",
        payload: `seq ${snap.tip.seq}\n${snap.tip.hash}`,
        tip: true,
      },
      ...snap.nodes.slice(0, 24).map((n, i) => ({
        id: n.id ?? `seq${n.seq ?? i}`,
        seq: n.seq ?? n.ordinal ?? i,
        kind: n.kind ?? n.label?.split(" ")[0] ?? "node",
        payload: n.payload ?? n.label ?? "",
        tip: false,
      })),
    ];
    renderBriefCanvas();
    briefStatus.textContent = snap.note;
  } catch (err) {
    briefStatus.textContent = String(err);
  }
}

$("#btn-brief-refresh").addEventListener("click", () => {
  void refreshBrief();
});
briefFilter.addEventListener("input", () => renderBriefCanvas());
briefLayout.addEventListener("change", () => renderBriefCanvas());

document.addEventListener("keydown", (event) => {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
    event.preventDefault();
    if (!($("#btn-save") as HTMLButtonElement).disabled) {
      $("#btn-save").click();
    }
  }
});

setView("edit");
setRoot("");
