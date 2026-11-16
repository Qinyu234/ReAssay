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
      </div>
      <div class="stream" id="evidence-stream"></div>
    </div>
    <aside class="assay-side">
      <p>Compare another workspace (same machine paths).</p>
      <label for="compare-right">Other root</label>
      <input id="compare-right" placeholder="D:\\path\\to\\other" />
      <p style="margin-top:1rem">UI never stores truth. Every row is fold(chain) or a command result.</p>
    </aside>
  </section>

  <section id="brief" class="pane" role="tabpanel" hidden>
    <h2>Brief</h2>
    <p class="lede">n8n-shaped canvas: modules with trigger/end ports; edges = condition handoff. Graph is fold(chain) only — never persisted as UI state.</p>
    <div class="actions">
      <button type="button" class="action primary" id="btn-brief-refresh">Refresh fold</button>
    </div>
    <div class="n8n-canvas" id="brief-canvas"></div>
    <div class="status" id="brief-status"></div>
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
const compareRight = $("#compare-right") as HTMLInputElement;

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
  for (const id of ["grant-net", "grant-rust", "grant-sql", "grant-model"]) {
    const el = document.querySelector(`#${id}`);
    if (el instanceof HTMLInputElement && el.checked) {
      grants.push(id.replace("grant-", ""));
    }
  }
  return grants;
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
      args: { root, script: scriptBox.value, grants: selectedGrants() },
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
    setStatus(editStatus, "plan compiled");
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

async function refreshBrief() {
  try {
    const root = requireRoot();
    const snap = await invoke<{
      tip: { seq: number; hash: string };
      nodes: Array<{ seq: number; kind: string; payload: string }>;
      note: string;
    }>("brief_snapshot", { root });

    const items = [
      {
        seq: snap.tip.seq,
        kind: "tip",
        payload: `seq ${snap.tip.seq}\n${snap.tip.hash}`,
        tip: true,
      },
      ...snap.nodes.slice(0, 8).map((n) => ({ ...n, tip: false })),
    ];

    const stageW = Math.max(960, 120 + items.length * 220);
    const stageH = 420;
    const y = 150;
    const x0 = 48;
    const dx = 220;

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
      const node = document.createElement("div");
      node.className = item.tip ? "n8n-node tip" : "n8n-node";
      node.style.left = `${x}px`;
      node.style.top = `${y}px`;
      const title = item.tip ? "tip" : `${item.kind} · ${item.seq}`;
      node.innerHTML = `
        <span class="port in" aria-hidden="true"></span>
        <div class="head"><span class="dot"></span>${escapeHtml(title)}</div>
        <div class="body">${escapeHtml(item.payload)}</div>
        <span class="port out" aria-hidden="true"></span>
      `;
      stage.appendChild(node);

      if (i > 0) {
        const x1 = x0 + (i - 1) * dx + 180;
        const x2 = x;
        const mid = (x1 + x2) / 2;
        const cy = y + 52;
        const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
        path.setAttribute(
          "d",
          `M ${x1} ${cy} C ${mid} ${cy}, ${mid} ${cy}, ${x2} ${cy}`,
        );
        svg.appendChild(path);
      }
    }

    stage.appendChild(svg);
    briefCanvas.appendChild(stage);
    briefStatus.textContent = snap.note;
  } catch (err) {
    briefStatus.textContent = String(err);
  }
}

$("#btn-brief-refresh").addEventListener("click", () => {
  void refreshBrief();
});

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
