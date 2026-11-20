import { invoke } from "@tauri-apps/api/core";
import { open } from "@tauri-apps/plugin-dialog";
import "./styles.css";

type ViewId = "edit" | "assay" | "brief";

type WorkspaceInfo = { root: string };
type BootHints = { root: string | null; view: string | null; path: string | null };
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
type DiffReport = {
  matched: boolean;
  first_difference: string | null;
  present_left: boolean | null;
  present_right: boolean | null;
  files_left: number;
  files_right: number;
};
type AccountRow = { id: number; name: string; root: boolean };
type ProjectRow = { name: string; root: string; owner: number };
type WorkspaceStatus = { accounts: AccountRow[]; project: ProjectRow | null };
type SpecRow = { id: string; sentence: string; source: string | null };
type DesignState = {
  specs: SpecRow[];
  design_missing: string[];
  landing_missing: string[];
};
type ReferenceView = { forward: string[]; reverse: string[] };
type PresetReport = {
  exec_seq: number;
  verify_seq: number;
  verified: boolean;
  failures: string[];
};
type Blockage = {
  id: string;
  kind: "design" | "landing" | "permission" | "verify" | string;
  label: string;
  reason: string;
  templates: string[];
  specId?: string | null;
};
type AclState = {
  id: number;
  name: string;
  root: boolean;
  rights: string[];
  accounts: AccountRow[];
};
type CardAction = {
  label: string;
  primary?: boolean;
  run: () => void | Promise<void>;
};

const state = {
  root: "" as string,
  path: "" as string,
  tipSeq: 0 as number,
  tipHash: "" as string,
  view: "edit" as ViewId,
  /// Identity comes from `workspace_status` (`accounts[0].id`), never from local input.
  userId: "0" as string,
  overlay: "" as "" | "register" | "project",
};

const app = document.querySelector("#app");
if (!app) {
  throw new Error("#app missing");
}

app.innerHTML = `
  <header class="titlebar">
    <div class="titlebar-left">
      <span class="app-mark" aria-hidden="true">R</span>
      <nav class="menubar" role="menubar" aria-label="Menu">
        <button type="button" data-menu="file">File</button>
        <button type="button" data-menu="view">View</button>
        <button type="button" data-menu="go">Go</button>
      </nav>
      <span class="ws-name" id="root-label" title="workspace root">(no workspace)</span>
    </div>
    <button type="button" class="commandcenter" id="btn-quickopen">
      <span id="commandcenter-label">Search files and commands</span><kbd>Ctrl P</kbd>
    </button>
    <div class="titlebar-right">
      <span class="pill" id="verify-pill" title="last verify result">verify —</span>
    </div>
  </header>

  <div class="menus" id="menus" hidden>
    <div class="menu-pop" data-menu="file" hidden>
      <button type="button" id="btn-open">Open Folder…</button>
      <button type="button" id="btn-init">New Workspace…</button>
      <hr />
      <button type="button" id="btn-new">New File…</button>
      <button type="button" id="btn-save">Save<kbd>Ctrl S</kbd></button>
      <button type="button" id="btn-undo">Undo Tip</button>
      <hr />
      <button type="button" id="btn-delete">Delete File…</button>
      <button type="button" id="btn-close-tab">Close Tab<kbd>Ctrl W</kbd></button>
    </div>
    <div class="menu-pop" data-menu="view" hidden>
      <button type="button" data-command="toggle-sidebar">Toggle Sidebar<kbd>Ctrl B</kbd></button>
      <button type="button" data-command="palette">Command Palette…<kbd>Ctrl Shift P</kbd></button>
      <hr />
      <button type="button" data-command="view-edit">Edit</button>
      <button type="button" data-command="view-assay">Assay</button>
      <button type="button" data-command="view-brief">Brief</button>
    </div>
    <div class="menu-pop" data-menu="go" hidden>
      <button type="button" data-command="quickopen">Go to File…<kbd>Ctrl P</kbd></button>
      <button type="button" data-command="view-assay">Go to Assay</button>
      <button type="button" data-command="view-brief">Go to Brief</button>
    </div>
  </div>

  <div class="workbench">
    <nav class="activitybar" aria-label="Activity">
      <button type="button" data-activity="edit" aria-selected="true" title="Edit — text and code">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 4h7l2 2h7v14H4z" /></svg>
      </button>
      <button type="button" data-activity="assay" aria-selected="false" title="Assay — audit, A/B, statistics">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 19V5m0 14h16M8 15l3-4 3 2 4-6" /></svg>
      </button>
      <button type="button" data-activity="brief" aria-selected="false" title="Brief — workflow, modules, runtime">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 6h6v5H5zM13 13h6v5h-6zM11 8.5h4v4.5" /></svg>
      </button>
    </nav>

    <aside class="sidebar" id="sidebar">
      <header class="sidebar-head">
        <span id="sidebar-title">EXPLORER</span>
        <div class="sidebar-actions">
          <button type="button" id="btn-tree-new" title="New File">+</button>
          <button type="button" id="btn-refresh" title="Refresh">⟳</button>
          <button type="button" id="btn-tree-collapse" title="Collapse folders">⊟</button>
        </div>
      </header>
      <section class="sidebar-section" id="section-open">
        <button type="button" class="section-toggle" data-section="open" aria-expanded="true">OPEN EDITORS</button>
        <ul id="open-editors"></ul>
      </section>
      <section class="sidebar-section grow" id="section-tree">
        <button type="button" class="section-toggle" data-section="tree" aria-expanded="true">WORKSPACE</button>
        <div class="tree-filter-row">
          <input id="tree-filter" placeholder="Filter paths" autocomplete="off" spellcheck="false" />
        </div>
        <div id="path-tree" class="path-tree" role="tree" aria-label="Paths"></div>
      </section>

    </aside>

    <main class="center">
      <section id="edit" class="pane" role="tabpanel">
        <div class="tabs" id="tabs" role="tablist"></div>
        <div class="breadcrumbs" id="breadcrumbs"></div>
        <div class="editor-shell" id="editor-shell">
          <div class="gutter" id="gutter" aria-hidden="true"></div>
          <textarea id="editor" spellcheck="false" autocomplete="off"></textarea>
          <div class="welcome" id="welcome">
            <h1>ReAssay</h1>
            <p class="welcome-sub">Open a folder to start.</p>
            <div class="welcome-actions">
              <button type="button" class="welcome-primary" id="btn-welcome-open">Open Folder</button>
              <button type="button" id="btn-welcome-init">New Workspace</button>
            </div>
            <ul class="welcome-keys">
              <li><span>Open folder</span><kbd>Ctrl K Ctrl O</kbd></li>
              <li><span>Go to file</span><kbd>Ctrl P</kbd></li>
              <li><span>Command palette</span><kbd>Ctrl Shift P</kbd></li>
              <li><span>Save (appends a record)</span><kbd>Ctrl S</kbd></li>
            </ul>

          </div>
        </div>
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
        <p class="lede" id="brief-lede">Modules and ports. The canvas is the same in build and run.</p>
      </div>
      <div class="brief-mode" role="tablist" aria-label="Brief mode">
        <button type="button" data-brief-mode="build" aria-selected="true">Build</button>
        <button type="button" data-brief-mode="runtime" aria-selected="false">Run</button>
      </div>
      <div class="status" id="brief-status"></div>
    </header>
    <div class="brief-shell" data-mode="build">
      <aside class="brief-rail brief-rail-left" aria-label="Brief params">

        <section class="design-stage" id="design-stage">
          <h3>DESIGN</h3>
          <div class="design-add">
            <input id="spec-input" placeholder="When …, … shall … ." autocomplete="off" spellcheck="false" />
            <button type="button" class="action primary" id="btn-spec-add">Add requirement</button>
          </div>
          <div class="status" id="spec-status"></div>
          <ul class="spec-list" id="spec-list"></ul>

          <button type="button" class="action" id="btn-preset-run">Run preset</button>
        </section>
      </aside>
      <div class="brief-center">
        <div class="brief-toolbar">
          <button type="button" class="action primary" id="btn-brief-refresh">Refresh fold</button>
          <button type="button" class="action" id="btn-brief-fit" disabled title="placeholder: fit canvas">Fit canvas</button>
        </div>
        <div class="n8n-canvas" id="brief-canvas"></div>
      </div>
      <aside class="brief-rail brief-rail-right" aria-label="Brief blockages">
        <div class="rail-head">
          <h3>Blockages</h3>
          <button type="button" class="chip" id="btn-new-requirement">+ New requirement</button>
        </div>
        <ul class="blockage-list" id="blockage-list"></ul>

        <pre class="brief-inspect" id="brief-inspect"></pre>
      <section class="brief-dialogue" id="brief-dialogue">
        <header class="dialogue-head">
          <select id="dialogue-name" aria-label="Dialogue"></select>
          <button type="button" class="action" id="btn-dialogue-new">New</button>
          <button type="button" class="action" id="btn-dialogue-fork">Fork</button>
          <span class="status" id="dialogue-status"></span>
        </header>
        <div class="dialogue-log" id="dialogue-log"></div>
        <div class="dialogue-composer">
          <textarea id="dialogue-input" spellcheck="false" placeholder="Ask the agent. Enter sends, Shift+Enter adds a line."></textarea>
          <button type="button" class="action primary" id="btn-dialogue-send">Send</button>
        </div>
      </section>
      </aside>
    </div>
  </section>
    </main>
  </div>

  <footer class="statusbar">
    <div class="status-left">
      <span class="status-item" id="current-path">no file</span>
      <span class="status-item status-msg" id="edit-status"></span>
    </div>
    <div class="status-right">
      <span class="status-item" id="status-position">Ln 1, Col 1</span>
    </div>
  </footer>

  <!-- Internal read-back points. They stay in the DOM so the views can be derived from the chain,
       but a person never has to read a tip hash, a user_id, a reference index or a layout flag. -->
  <div id="internal-only" hidden>
    <span id="tip-label"></span>
    <span id="user-label"></span>
    <ul id="ref-forward"></ul>
    <ul id="ref-reverse"></ul>
    <input id="brief-filter" />
    <select id="brief-layout"><option value="linear">linear</option><option value="compact">compact</option></select>
    <span id="brief-rail-note"></span>
    <div class="gate" id="gate-design" data-ok="false"><span class="badge"></span><span class="detail"></span></div>
    <div class="gate" id="gate-landing" data-ok="false"><span class="badge"></span><span class="detail"></span></div>
  </div>

  <div id="margin-notes" hidden></div>

  <div class="palette" id="palette" hidden>
    <div class="palette-box">
      <input id="palette-input" autocomplete="off" spellcheck="false" />
      <ul id="palette-list" role="listbox"></ul>
    </div>
  </div>

  <div id="overlay" class="overlay" hidden></div>
`;
document.body.insertAdjacentHTML(
  "beforeend",
  `
  <aside class="card-surface" id="card-surface" role="dialog" aria-modal="false" aria-labelledby="card-title" aria-hidden="true">
    <header class="card-head">
      <span class="card-kind" id="card-kind"></span>
      <h2 id="card-title"></h2>
      <button type="button" class="card-close" id="card-close" aria-label="Close card">×</button>
    </header>
    <div class="card-body" id="card-body"></div>
    <footer class="card-actions" id="card-actions"></footer>
  </aside>
`,
);

const rootLabel = $("#root-label");
const pathTree = $("#path-tree");
const currentPath = $("#current-path");
const tipLabel = $("#tip-label");
const userLabel = $("#user-label");
const refForward = $("#ref-forward");
const refReverse = $("#ref-reverse");
const overlay = $("#overlay");
const specInput = $("#spec-input") as HTMLInputElement;
const specStatus = $("#spec-status");
const specList = $("#spec-list");
const gateDesign = $("#gate-design");
const gateLanding = $("#gate-landing");
const presetBtn = $("#btn-preset-run") as HTMLButtonElement;
const blockageList = $("#blockage-list");
const newRequirementBtn = $("#btn-new-requirement") as HTMLButtonElement;

const cardSurface = $("#card-surface");
const cardKind = $("#card-kind");
const cardTitle = $("#card-title");
const cardBody = $("#card-body");
const cardActions = $("#card-actions");
const cardClose = $("#card-close") as HTMLButtonElement;

/// `user_id` is an interface argument: every command carries it, the kernel fills no default.
/// There is exactly one source for its value — `accounts[0].id` read back from `workspace_status`.
function userId(): string {
  return state.userId;
}
const editor = $("#editor") as HTMLTextAreaElement;
const editStatus = $("#edit-status");
const marginNotes = $("#margin-notes");
const evidenceStream = $("#evidence-stream");
const briefCanvas = $("#brief-canvas");
const briefStatus = $("#brief-status");
const briefFilter = $("#brief-filter") as HTMLInputElement;
const briefLayout = $("#brief-layout") as HTMLSelectElement;
const briefSelection = $("#brief-selection");
const briefInspect = $("#brief-inspect");
const compareRight = $("#compare-right") as HTMLInputElement;

const tabsEl = $("#tabs");
const breadcrumbsEl = $("#breadcrumbs");
const gutterEl = $("#gutter");
const paletteEl = $("#palette");
const paletteInput = $("#palette-input") as HTMLInputElement;
const paletteList = $("#palette-list");
const menusEl = $("#menus");
const welcomeEl = $("#welcome");
const sidebarEl = $("#sidebar");
const openEditorsEl = $("#open-editors");
const treeFilter = $("#tree-filter") as HTMLInputElement;
const statusPosition = $("#status-position");
const verifyPill = $("#verify-pill");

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
let briefSource: "port_graph" | "chain_fold" | "" = "";
let blockages: Blockage[] = [];

const briefLede = $("#brief-lede");
const briefRailNote = $("#brief-rail-note");
const briefShell = $(".brief-shell");

function setBriefMode(mode: "build" | "runtime") {
  briefShell.dataset.mode = mode;
  for (const btn of document.querySelectorAll<HTMLButtonElement>("[data-brief-mode]")) {
    btn.setAttribute("aria-selected", String(btn.dataset.briefMode === mode));
  }
  if (mode === "build") {
    briefLede.textContent =
      "Build mode: modules / architecture / bottled design on a dotted grid (n8n-style). The graph is a fold, not local project files.";
    briefRailNote.textContent = "Build: place modules and ports. Params only affect the projection, never the chain.";
  } else {
    briefLede.textContent =
      "Runtime mode: same canvas; blockages come only from the chain fold (design gate / landing gate / denial / verify), never guessed from position.";
    briefRailNote.textContent = "Run: filter evidence. Never writes the chain, never adds state the chain does not have.";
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
  document.querySelectorAll("[data-activity]").forEach((btn) => {
    if (btn instanceof HTMLButtonElement) {
      btn.setAttribute("aria-selected", String(btn.dataset.activity === view));
    }
  });
  // Assay and Brief carry their own rails; the explorer would steal the width.
  const workbench = view === "edit";
  sidebarEl.hidden = !workbench;
  const shell = document.querySelector(".workbench");
  if (shell instanceof HTMLElement) {
    shell.classList.toggle("no-sidebar", !workbench);
  }
}

function setRoot(root: string) {
  state.root = root;
  rootLabel.textContent = root || "(no workspace)";
  rootLabel.title = root || "no workspace";
  welcomeEl.hidden = Boolean(root);
  const enabled = Boolean(root);
  for (const id of [
    "btn-new",
    "btn-delete",
    "btn-refresh",
    "btn-save",
    "btn-undo",
    "btn-projection",
    "btn-records",
    "btn-verify-assay",
    "btn-compare",
    "btn-trial",
    "btn-pick-right",
    "btn-objects-grep",
    "btn-tool-map",
    "btn-brief-refresh",
    "btn-spec-add",
    "btn-preset-run",
    "btn-new-requirement",
  ]) {
    const btn = document.querySelector(`#${id}`);
    if (btn instanceof HTMLButtonElement) {
      btn.disabled = !enabled;
    }
  }
}

async function refreshTip() {
  const root = requireRoot();
  const json = await invoke<string>("projection_json", { root, userId: userId() });
  const parsed = JSON.parse(json) as { tip?: { seq: number; hash: string } };
  state.tipSeq = parsed.tip?.seq ?? 0;
  state.tipHash = parsed.tip?.hash ?? "";
  const short = state.tipHash ? state.tipHash.slice(0, 12) : "—";
  tipLabel.textContent = `tip ${state.tipSeq} · ${short}`;
}

type TreeNode = {
  name: string;
  path: string;
  isFile: boolean;
  children: TreeNode[];
  childMap: Map<string, TreeNode>;
};

/// Expanded state is view state, not a chain fact: it lives only in this Set, never written to disk or localStorage.
const expandedFolders = new Set<string>();
let treeFocusedPath: string | null = null;
let pendingTreeFocus = false;
let treeRoot: TreeNode | null = null;
let treeNodes = new Map<string, TreeNode>();

function newTreeNode(name: string, path: string): TreeNode {
  return { name, path, isFile: false, children: [], childMap: new Map() };
}

/// Fold the flat strings from `list_paths` into a tree on `/`; directories are implicit prefixes.
/// When the same path is both a prefix and a file, the node stays a file but keeps its children.
function buildTree(paths: string[]): TreeNode {
  const root = newTreeNode("", "");
  for (const path of paths) {
    const parts = path.split("/").filter((part) => part.length > 0);
    let node = root;
    let prefix = "";
    parts.forEach((part, index) => {
      prefix = prefix ? `${prefix}/${part}` : part;
      let child = node.childMap.get(part);
      if (!child) {
        child = newTreeNode(part, prefix);
        node.childMap.set(part, child);
        node.children.push(child);
      }
      if (index === parts.length - 1) {
        child.isFile = true;
      }
      node = child;
    });
  }
  sortTree(root);
  return root;
}

function isFolderLike(node: TreeNode): boolean {
  return !node.isFile || node.children.length > 0;
}

/// VS Code default: directories first, then case-insensitive name order.
function sortTree(node: TreeNode) {
  node.children.sort((left, right) => {
    const leftFolder = isFolderLike(left);
    const rightFolder = isFolderLike(right);
    if (leftFolder !== rightFolder) {
      return leftFolder ? -1 : 1;
    }
    return left.name.toLowerCase().localeCompare(right.name.toLowerCase());
  });
  for (const child of node.children) {
    sortTree(child);
  }
}

function expandAncestors(path: string) {
  const parts = path.split("/").filter((part) => part.length > 0);
  let prefix = "";
  for (let index = 0; index < parts.length - 1; index += 1) {
    prefix = prefix ? `${prefix}/${parts[index]}` : parts[index];
    expandedFolders.add(prefix);
  }
}

function toggleFolder(path: string) {
  if (expandedFolders.has(path)) {
    expandedFolders.delete(path);
  } else {
    expandedFolders.add(path);
  }
  renderTree();
}

function treeRowFor(path: string): HTMLElement | null {
  const rows = pathTree.querySelectorAll<HTMLElement>(".tree-row");
  for (const row of rows) {
    if (row.dataset.path === path) {
      return row;
    }
  }
  return null;
}

function visibleTreeRows(): HTMLElement[] {
  return Array.from(pathTree.querySelectorAll<HTMLElement>(".tree-row"));
}

function focusTreeRow(row: HTMLElement) {
  const path = row.dataset.path ?? null;
  treeFocusedPath = path;
  for (const other of visibleTreeRows()) {
    other.tabIndex = other === row ? 0 : -1;
  }
  row.focus();
}

function focusPathRow(path: string) {
  const row = treeRowFor(path);
  if (row) {
    focusTreeRow(row);
  }
}

function moveTreeFocus(delta: number) {
  const rows = visibleTreeRows();
  if (rows.length === 0) {
    return;
  }
  const current = rows.findIndex((row) => row.dataset.path === treeFocusedPath);
  const next = Math.max(0, Math.min(rows.length - 1, (current < 0 ? 0 : current) + delta));
  focusTreeRow(rows[next]);
}

function nearestVisiblePath(path: string): string | null {
  let candidate: string | null = path;
  while (candidate) {
    if (treeRowFor(candidate)) {
      return candidate;
    }
    const slash = candidate.lastIndexOf("/");
    candidate = slash > 0 ? candidate.slice(0, slash) : null;
  }
  return null;
}

function renderTree() {
  const wasFocused = pathTree.contains(document.activeElement);
  pathTree.innerHTML = "";
  treeNodes = new Map();
  if (!treeRoot || treeRoot.children.length === 0) {
    const empty = document.createElement("div");
    empty.className = "tree-empty";
    empty.textContent = "empty";
    pathTree.appendChild(empty);
    return;
  }

  const rows: HTMLElement[] = [];
  const walk = (nodes: TreeNode[], depth: number) => {
    for (const node of nodes) {
      treeNodes.set(node.path, node);
      const row = treeRow(node, depth);
      pathTree.appendChild(row);
      rows.push(row);
      if (isFolderLike(node) && expandedFolders.has(node.path)) {
        walk(node.children, depth + 1);
      }
    }
  };
  walk(treeRoot.children, 0);

  let target = treeFocusedPath;
  if (!target || !rows.some((row) => row.dataset.path === target)) {
    target = treeFocusedPath ? nearestVisiblePath(treeFocusedPath) : rows[0]?.dataset.path ?? null;
  }
  for (const row of rows) {
    row.tabIndex = row.dataset.path === target ? 0 : -1;
  }
  if ((wasFocused || pendingTreeFocus) && target) {
    const row = rows.find((item) => item.dataset.path === target);
    if (row) {
      treeFocusedPath = target;
      row.focus();
      if (pendingTreeFocus) {
        row.scrollIntoView({ block: "nearest" });
      }
    }
  }
  pendingTreeFocus = false;
}

function treeRow(node: TreeNode, depth: number): HTMLElement {
  const row = document.createElement("div");
  row.className = "tree-row";
  row.setAttribute("role", "treeitem");
  row.setAttribute("aria-level", String(depth + 1));
  row.dataset.path = node.path;
  row.tabIndex = -1;
  row.style.paddingLeft = `${4 + depth * 8}px`;
  const folderLike = isFolderLike(node);
  const open = expandedFolders.has(node.path);
  if (!node.isFile) {
    row.setAttribute("aria-expanded", String(open));
  }
  if (node.isFile && node.path === state.path) {
    row.setAttribute("aria-current", "true");
    row.classList.add("active");
  }

  const twisty = document.createElement("span");
  twisty.className = "twisty";
  twisty.setAttribute("aria-hidden", "true");
  twisty.textContent = "▸";
  if (!folderLike) {
    twisty.classList.add("spacer");
  } else if (open) {
    twisty.classList.add("open");
  }
  if (folderLike) {
    twisty.addEventListener("click", (event) => {
      event.stopPropagation();
      focusTreeRow(row);
      toggleFolder(node.path);
    });
  }

  const glyph = document.createElement("span");
  glyph.className = node.isFile ? "glyph file" : "glyph folder";
  glyph.setAttribute("aria-hidden", "true");
  glyph.textContent = node.isFile ? "▤" : "▣";

  const name = document.createElement("span");
  name.className = "name";
  name.textContent = node.name;

  row.append(twisty, glyph, name);
  row.addEventListener("click", () => {
    focusTreeRow(row);
    if (node.isFile) {
      void openPath(node.path);
    } else {
      toggleFolder(node.path);
    }
  });
  return row;
}

pathTree.addEventListener("focusin", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLElement)) {
    return;
  }
  const row = target.closest<HTMLElement>(".tree-row");
  if (!row) {
    return;
  }
  treeFocusedPath = row.dataset.path ?? null;
  for (const other of visibleTreeRows()) {
    other.tabIndex = other === row ? 0 : -1;
  }
});

pathTree.addEventListener("keydown", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLElement)) {
    return;
  }
  const row = target.closest<HTMLElement>(".tree-row");
  if (!row) {
    return;
  }
  const path = row.dataset.path ?? "";
  const node = treeNodes.get(path);
  if (!node) {
    return;
  }
  const rows = visibleTreeRows();
  switch (event.key) {
    case "ArrowDown":
      event.preventDefault();
      moveTreeFocus(1);
      break;
    case "ArrowUp":
      event.preventDefault();
      moveTreeFocus(-1);
      break;
    case "Home":
      event.preventDefault();
      if (rows[0]) {
        focusTreeRow(rows[0]);
      }
      break;
    case "End":
      event.preventDefault();
      if (rows.length > 0) {
        focusTreeRow(rows[rows.length - 1]);
      }
      break;
    case "ArrowRight": {
      event.preventDefault();
      if (node.isFile) {
        break;
      }
      if (!expandedFolders.has(path)) {
        expandedFolders.add(path);
        renderTree();
      } else {
        const child = node.children[0];
        if (child) {
          focusPathRow(child.path);
        }
      }
      break;
    }
    case "ArrowLeft": {
      event.preventDefault();
      if (!node.isFile && expandedFolders.has(path)) {
        expandedFolders.delete(path);
        renderTree();
      } else {
        const slash = path.lastIndexOf("/");
        if (slash > 0) {
          focusPathRow(path.slice(0, slash));
        }
      }
      break;
    }
    case "Enter":
    case " ":
      event.preventDefault();
      if (node.isFile) {
        void openPath(path);
      } else {
        toggleFolder(path);
      }
      break;
    default:
      break;
  }
});

let allPaths: string[] = [];

async function refreshPaths() {
  const root = requireRoot();
  const paths = await invoke<string[]>("list_paths", { root, userId: userId() });
  allPaths = paths;
  const needle = treeFilter.value.trim().toLowerCase();
  const shown = needle ? paths.filter((path) => path.toLowerCase().includes(needle)) : paths;
  treeRoot = buildTree(shown);
  if (state.path) {
    expandAncestors(state.path);
  }
  renderTree();
}

async function refreshReferences() {
  const root = requireRoot();
  refForward.innerHTML = "";
  refReverse.innerHTML = "";
  if (!state.path) {
    renderReferenceList(refForward, []);
    renderReferenceList(refReverse, []);
    return;
  }
  const view = await invoke<ReferenceView>("references_of", {
    root,
    userId: userId(),
    path: state.path,
  });
  renderReferenceList(refForward, view.forward);
  renderReferenceList(refReverse, view.reverse);
}

function renderReferenceList(list: HTMLElement, paths: string[]) {
  list.innerHTML = "";
  if (paths.length === 0) {
    const empty = document.createElement("li");
    empty.className = "ref-empty";
    empty.textContent = "no references";
    list.appendChild(empty);
    return;
  }
  for (const path of paths) {
    const li = document.createElement("li");
    const btn = document.createElement("button");
    btn.type = "button";
    btn.textContent = path;
    btn.addEventListener("click", () => void openPath(path));
    li.appendChild(btn);
    list.appendChild(li);
  }
}

/// Open documents hold the text last read from the kernel; `saved` is what the world says, so the
/// dirty dot is a comparison, never a second copy of the truth.
type Doc = { saved: string; text: string };
const docs = new Map<string, Doc>();

async function openPath(path: string, options: { reload?: boolean } = {}) {
  const root = requireRoot();
  const previous = state.path;
  if (previous && docs.has(previous)) {
    docs.get(previous)!.text = editor.value;
  }
  const existing = docs.get(path);
  if (existing && !options.reload) {
    state.path = path;
    currentPath.textContent = path;
    editor.value = existing.text;
  } else {
    const text = await invoke<string>("read_path", { root, userId: userId(), path });
    docs.set(path, { saved: text, text });
    state.path = path;
    currentPath.textContent = path;
    editor.value = text;
  }
  expandAncestors(path);
  treeFocusedPath = path;
  pendingTreeFocus = true;
  renderTabs();
  renderBreadcrumbs();
  renderGutter();
  renderOpenEditors();
  updateDirty();
  updatePosition();
  await refreshMargin();
  await refreshPaths();
  await refreshReferences();
}

function activeDoc(): Doc | null {
  return docs.get(state.path) ?? null;
}

function isDirty(): boolean {
  const doc = activeDoc();
  return doc !== null && doc.text !== doc.saved;
}

function renderTabs() {
  tabsEl.innerHTML = "";
  for (const path of docs.keys()) {
    const tab = document.createElement("div");
    tab.className = "tab";
    tab.setAttribute("role", "tab");
    tab.setAttribute("aria-selected", String(path === state.path));
    const dirty = path === state.path && isDirty();
    const dot = document.createElement("span");
    dot.className = dirty ? "tab-dot dirty" : "tab-dot";
    const label = document.createElement("span");
    label.className = "tab-label";
    const parts = path.split("/");
    label.textContent = parts[parts.length - 1] ?? path;
    label.title = path;
    const close = document.createElement("button");
    close.type = "button";
    close.className = "tab-close";
    close.textContent = "×";
    close.title = "Close (Ctrl+W)";
    close.addEventListener("click", (event) => {
      event.stopPropagation();
      void closeTab(path);
    });
    tab.append(dot, label, close);
    tab.addEventListener("click", () => void openPath(path).catch((err) => setStatus(editStatus, String(err))));
    tabsEl.appendChild(tab);
  }
}

function renderOpenEditors() {
  openEditorsEl.innerHTML = "";
  if (docs.size === 0) {
    openEditorsEl.innerHTML = `<li class="side-empty">no open editors</li>`;
    return;
  }
  for (const path of docs.keys()) {
    const li = document.createElement("li");
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = path === state.path ? "side-row active" : "side-row";
    const parts = path.split("/");
    btn.textContent = parts[parts.length - 1] ?? path;
    btn.title = path;
    btn.addEventListener("click", () => void openPath(path));
    li.appendChild(btn);
    openEditorsEl.appendChild(li);
  }
}

function renderBreadcrumbs() {
  breadcrumbsEl.innerHTML = "";
  if (!state.path) {
    breadcrumbsEl.classList.add("empty");
    return;
  }
  breadcrumbsEl.classList.remove("empty");
  const parts = state.path.split("/");
  parts.forEach((part, index) => {
    if (index > 0) {
      const sep = document.createElement("span");
      sep.className = "crumb-sep";
      sep.textContent = "›";
      breadcrumbsEl.appendChild(sep);
    }
    const crumb = document.createElement("span");
    crumb.className = "crumb";
    crumb.textContent = part;
    breadcrumbsEl.appendChild(crumb);
  });
}

/// The gutter is derived from the buffer, never stored: one number per line, no second model.
function renderGutter() {
  const lines = editor.value.length === 0 ? 1 : editor.value.split("\n").length;
  let out = "";
  for (let line = 1; line <= lines; line += 1) {
    out += `<span>${line}</span>`;
  }
  gutterEl.innerHTML = out;
  gutterEl.scrollTop = editor.scrollTop;
}

function updateDirty() {
  const dirty = isDirty();
  const parts = state.path.split("/");
  const name = parts[parts.length - 1] ?? state.path;
  document.title = state.path ? `${dirty ? "● " : ""}${name} — ReAssay` : "ReAssay";
  renderTabs();
}

async function closeTab(path: string) {
  if (path === state.path && isDirty()) {
    if (!window.confirm(`Discard unsaved changes in ${path}?`)) return;
  }
  const order = [...docs.keys()];
  const index = order.indexOf(path);
  docs.delete(path);
  if (path === state.path) {
    const next = order[index + 1] ?? order[index - 1] ?? "";
    if (next && docs.has(next)) {
      await openPath(next);
    } else {
      state.path = "";
      editor.value = "";
      currentPath.textContent = "no file";
      gutterEl.innerHTML = "";
      renderTabs();
      renderBreadcrumbs();
      renderOpenEditors();
      await refreshReferences();
      await refreshMargin();
    }
  } else {
    renderTabs();
    renderOpenEditors();
  }
  updateDirty();
}

function updatePosition() {
  const upto = editor.value.slice(0, editor.selectionStart);
  const line = upto.split("\n").length;
  const col = upto.length - upto.lastIndexOf("\n");
  statusPosition.textContent = `Ln ${line}, Col ${col}`;
}

// Keep the number column aligned with the textarea's scroll and caret.
editor.addEventListener("scroll", () => {
  gutterEl.scrollTop = editor.scrollTop;
});
editor.addEventListener("input", () => {
  const doc = activeDoc();
  if (doc) {
    doc.text = editor.value;
  }
  renderGutter();
  updateDirty();
  updatePosition();
});
editor.addEventListener("keyup", updatePosition);
editor.addEventListener("click", updatePosition);

async function refreshMargin() {
  const root = requireRoot();
  const records = await invoke<RecordRow[]>("list_records", { root, userId: userId() });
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
      // A dirty buffer is the user's; a clean one is just the world's copy, so only that one reloads.
      await openPath(state.path, { reload: !isDirty() });
    } catch {
      state.path = "";
      currentPath.textContent = "no file";
      editor.value = "";
      await refreshReferences();
    }
  } else {
    await refreshReferences();
  }
  // Accounts and project also have a single source of truth: re-read from commands on every refresh, never cached.
  await refreshWorkspaceStatus();
}

/// Read-back points for F21 / F22: show the register page before registration; after registration,
/// show the project page when there is no `project.json`. On success keep no local state — write only
/// command results into the DOM.
async function refreshWorkspaceStatus() {
  if (!state.root) {
    return;
  }
  const status = await invoke<WorkspaceStatus>("workspace_status", {
    root: state.root,
    userId: userId(),
  });
  if (status.accounts.length === 0) {
    state.userId = "0";
    userLabel.textContent = "user —";
    userLabel.title = "not registered yet: after registration this shows name · id";
    rootLabel.textContent = state.root;
    rootLabel.title = state.root;
    showRegisterOverlay();
    return;
  }
  const account = status.accounts[0];
  state.userId = String(account.id);
  userLabel.textContent = `${account.name} · ${account.id}`;
  userLabel.title = `user_id=${state.userId} is sent with every command`;
  if (!status.project) {
    rootLabel.textContent = state.root;
    rootLabel.title = state.root;
    showProjectOverlay();
    return;
  }
  hideOverlay();
  // The top bar shows the project name; the raw `\\?\C:\…` path stays in title.
  rootLabel.textContent = status.project.name;
  rootLabel.title = status.project.root;
  await loadDesign();
}

function hideOverlay() {
  overlay.hidden = true;
  overlay.innerHTML = "";
  state.overlay = "";
}

function showRegisterOverlay() {
  if (state.overlay === "register") {
    return;
  }
  renderOverlay(
    "register",
    "Register the root account",
    "This workspace has no account yet. The first account is root — it cannot be recreated.",
    "Your name",
    "Register root",
  );
}

function showProjectOverlay() {
  if (state.overlay === "project") {
    return;
  }
  renderOverlay(
    "project",
    "Name your project",
    "A project is the workspace root plus a name and an owner. This writes project.json and a project/1 decision.",
    "Project name",
    "Create project",
  );
}

function renderOverlay(
  kind: "register" | "project",
  title: string,
  lede: string,
  label: string,
  action: string,
) {
  state.overlay = kind;
  overlay.hidden = false;
  overlay.innerHTML = `
    <div class="overlay-card" role="dialog" aria-modal="true" aria-label="${escapeHtml(title)}">
      <h2>${escapeHtml(title)}</h2>
      <p class="lede">${escapeHtml(lede)}</p>
      <label for="overlay-input">${escapeHtml(label)}</label>
      <input id="overlay-input" autocomplete="off" spellcheck="false" />
      <div class="overlay-actions">
        <button type="button" class="action primary" id="overlay-submit">${escapeHtml(action)}</button>
      </div>
      <div class="status" id="overlay-status"></div>
    </div>
  `;
  const input = overlay.querySelector("#overlay-input");
  const submitBtn = overlay.querySelector("#overlay-submit");
  const status = overlay.querySelector("#overlay-status");
  if (
    !(input instanceof HTMLInputElement) ||
    !(submitBtn instanceof HTMLButtonElement) ||
    !(status instanceof HTMLElement)
  ) {
    throw new Error("overlay markup incomplete");
  }

  const submit = async () => {
    const name = input.value.trim();
    if (!name) {
      setStatus(status, "name required");
      return;
    }
    submitBtn.disabled = true;
    try {
      if (kind === "register") {
        await invoke<AccountRow>("register_root", { root: requireRoot(), name });
      } else {
        await invoke<ProjectRow>("project_create", {
          root: requireRoot(),
          userId: userId(),
          name,
        });
      }
      // Keep no local state: after registration the user_id has changed, so only the re-read accounts[0] may speak.
      await refreshWorkspaceStatus();
      if (overlay.hidden) {
        await refreshWorkspace();
      }
    } catch (err) {
      setStatus(status, String(err));
      submitBtn.disabled = false;
      await refreshWorkspaceStatus().catch(() => {});
    }
  };
  submitBtn.addEventListener("click", () => void submit());
  input.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      void submit();
    }
  });
  input.focus();
}

/// F24 / F25 / F26: design state comes entirely from `design_state`; the gates are never evaluated locally.
async function loadDesign() {
  if (!state.root) {
    return;
  }
  try {
    const design = await invoke<DesignState>("design_state", {
      root: state.root,
      userId: userId(),
    });
    renderDesign(design);
  } catch (err) {
    setStatus(specStatus, String(err));
  }
}

function renderDesign(design: DesignState) {
  specList.innerHTML = "";
  if (design.specs.length === 0) {
    const empty = document.createElement("li");
    empty.className = "spec-empty";
    empty.textContent = "no requirements";
    specList.appendChild(empty);
  }
  for (const spec of design.specs) {
    const li = document.createElement("li");
    li.className = "spec";
    const head = document.createElement("div");
    head.className = "spec-head";
    const id = document.createElement("span");
    id.className = "spec-id";
    id.textContent = spec.id;
    head.appendChild(id);

    const chips = document.createElement("div");
    chips.className = "spec-chips";
    for (const label of ["BUILD", "REFER", "REUSE"]) {
      const chip = document.createElement("button");
      chip.type = "button";
      chip.className = "chip";
      chip.textContent = label;
      const active = spec.source === label;
      chip.setAttribute("aria-pressed", String(active));
      if (active) {
        chip.classList.add("active");
      }
      chip.addEventListener("click", () => void decideSource(spec.id, label));
      chips.appendChild(chip);
    }

    const sentence = document.createElement("div");
    sentence.className = "spec-sentence";
    sentence.textContent = spec.sentence;
    li.append(head, sentence, chips);
    specList.appendChild(li);
  }
  const hasSpecs = design.specs.length > 0;
  renderGate(gateDesign, "design gate", design.design_missing, hasSpecs);
  renderGate(gateLanding, "landing gate", design.landing_missing, hasSpecs);
}

function renderGate(el: HTMLElement, label: string, missing: string[], hasSpecs: boolean) {
  const ok = hasSpecs && missing.length === 0;
  el.dataset.ok = String(ok);
  const badge = el.querySelector(".badge");
  const detail = el.querySelector(".detail");
  if (badge instanceof HTMLElement) {
    badge.textContent = label;
  }
  if (detail instanceof HTMLElement) {
    detail.textContent = ok ? "pass" : missing.length > 0 ? missing.join(", ") : "no design";
  }
}

async function decideSource(specId: string, source: string) {
  try {
    const root = requireRoot();
    await invoke<void>("source_decide", {
      root,
      userId: userId(),
      specId,
      source,
      note: "ui",
    });
    setStatus(specStatus, `${specId} → ${source}`);
    await refreshWorkspaceStatus();
  } catch (err) {
    setStatus(specStatus, String(err));
  }
}

async function addSpec() {
  const sentence = specInput.value.trim();
  if (!sentence) {
    setStatus(specStatus, "write a requirement sentence first");
    return;
  }
  try {
    const root = requireRoot();
    const added = await invoke<SpecRow>("spec_add", {
      root,
      userId: userId(),
      sentence,
    });
    specInput.value = "";
    setStatus(specStatus, `${added.id} recorded`);
    await refreshWorkspaceStatus();
  } catch (err) {
    // The rejection is the kernel's own wording: vague modality, duplicates and ungrammatical sentences all show here verbatim.
    setStatus(specStatus, String(err));
  }
}

/// Script execution moved from the Edit footer to a card: this only opens the run template.
function runPreset() {
  openRunCard();
}

$("#btn-spec-add").addEventListener("click", () => void addSpec());
presetBtn.addEventListener("click", () => runPreset());
specInput.addEventListener("keydown", (event) => {
  if (event.key === "Enter") {
    void addSpec();
  }
});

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
    const info = await invoke<WorkspaceInfo>("workspace_open", { root: selected, userId: userId() });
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
    const info = await invoke<WorkspaceInfo>("workspace_init", { root: selected, userId: userId() });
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
      userId: userId(),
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
    const seq = await invoke<number>("remove_path", { root, userId: userId(), path: state.path });
    setStatus(editStatus, `deleted seq=${seq}`);
    state.path = "";
    currentPath.textContent = "select a path";
    editor.value = "";
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

$("#btn-save").addEventListener("click", () => void saveActive());

/// Save appends a record, so the tab becomes clean only after the kernel answered with a seq.
async function saveActive() {
  try {
    const root = requireRoot();
    const path = state.path || window.prompt("Path to write (relative)") || "";
    if (!path) return;
    if (!docs.has(path)) {
      docs.set(path, { saved: editor.value, text: editor.value });
      state.path = path;
      currentPath.textContent = path;
    }
    const content = editor.value;
    const seq = await invoke<number>("write_path", {
      root,
      userId: userId(),
      path,
      content,
    });
    const doc = docs.get(path)!;
    doc.saved = content;
    doc.text = content;
    setStatus(editStatus, `saved seq=${seq}`);
    renderTabs();
    renderOpenEditors();
    updateDirty();
    await refreshTip();
    await refreshMargin();
    await refreshPaths();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
}

$("#btn-undo").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    await refreshTip();
    if (state.tipSeq === 0) {
      setStatus(editStatus, "nothing to undo");
      return;
    }
    const applied = await invoke<number>("undo_seq", { root, userId: userId(), seq: state.tipSeq });
    setStatus(editStatus, `undo applied=${applied}`);
    await refreshWorkspace();
  } catch (err) {
    setStatus(editStatus, String(err));
  }
});

async function doVerify(target: HTMLElement) {
  const root = requireRoot();
  const report = await invoke<VerifyReport>("verify_workspace", { root, userId: userId() });
  const body = JSON.stringify(report, null, 2);
  setStatus(target, report.matched ? "verify matched" : "verify mismatched");
  verifyPill.textContent = report.matched ? "verify matched" : "verify mismatch";
  verifyPill.title = `${report.instructions} instructions · ${report.denials} denials`;
  pushEvidence("verify", body, report.matched ? "ok" : "bad");
}

$("#btn-verify-assay").addEventListener("click", () => {
  void doVerify(editStatus).catch((err) => pushEvidence("verify error", String(err), "bad"));
});

$("#btn-projection").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    const json = await invoke<string>("projection_json", { root, userId: userId() });
    pushEvidence("projection", json);
  } catch (err) {
    pushEvidence("projection error", String(err), "bad");
  }
});

$("#btn-records").addEventListener("click", async () => {
  try {
    const root = requireRoot();
    const rows = await invoke<RecordRow[]>("list_records", { root, userId: userId() });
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
    const json = await invoke<string>("compare_roots", { left, right, userId: userId() });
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
    const diff = await invoke<DiffReport>("trial_diff", { left, right, userId: userId() });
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
    const hits = await invoke<string[]>("objects_grep", { root, userId: userId(), needle });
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
    >("tool_map_list", { root, userId: userId() });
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
  // Ports come only from the PortGraph; the chain-record fallback has no ports to speak of, so none are claimed.
  const hasPorts = briefSource === "port_graph";
  if (!item) {
    briefSelection.textContent =
      "No node selected. Click a module on the canvas to see its ports and description.";
    briefInspect.textContent = "";
    return;
  }
  briefSelection.textContent = item.tip
    ? `selected tip · ${item.id}`
    : `selected ${item.kind || "node"} · ${item.id}`;
  const lines = [item.payload];
  if (hasPorts) {
    const nodeId = item.id;
    lines.push("", "ports");
    lines.push(`in   ${nodeId}/trigger:in`);
    for (const edge of briefEdges.filter((e) => e.from_node === nodeId)) {
      lines.push(`out  ${edge.from}`);
    }
  } else {
    lines.push("", "ports — none (canvas comes from a chain-record fold, not a PortGraph)");
  }
  briefInspect.textContent = lines.join("\n");
}

function renderBriefCanvas() {
  const items = filteredBriefItems();
  // Blockages match nodes only by ids folded from the chain (`spec:S01` and so on), never by position.
  const blockedIds = new Set(blockages.map((blockage) => blockage.id));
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
    const blocked = blockedIds.has(item.id);
    if (blocked) {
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
      ${blocked ? '<span class="blocked-badge">blocked</span>' : ""}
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

let cardOpener: HTMLElement | null = null;

function openCard(spec: {
  kind: string;
  title: string;
  body: HTMLElement;
  actions: CardAction[];
}) {
  if (!cardSurface.classList.contains("open")) {
    const active = document.activeElement;
    cardOpener = active instanceof HTMLElement && active !== document.body ? active : null;
  }
  const topbar = document.querySelector(".topbar");
  if (topbar instanceof HTMLElement) {
    cardSurface.style.top = `${Math.round(topbar.getBoundingClientRect().bottom)}px`;
  }
  cardKind.textContent = spec.kind;
  cardTitle.textContent = spec.title;
  cardBody.innerHTML = "";
  cardBody.appendChild(spec.body);
  cardActions.innerHTML = "";
  cardActions.hidden = spec.actions.length === 0;
  for (const action of spec.actions) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = action.primary ? "action primary" : "action";
    button.textContent = action.label;
    button.addEventListener("click", () => {
      void action.run();
    });
    cardActions.appendChild(button);
  }
  cardSurface.classList.add("open");
  cardSurface.setAttribute("aria-hidden", "false");
  cardClose.focus();
}

function closeCard() {
  if (!cardSurface.classList.contains("open")) {
    return;
  }
  cardSurface.classList.remove("open");
  cardSurface.setAttribute("aria-hidden", "true");
  const opener = cardOpener;
  cardOpener = null;
  if (opener && opener.isConnected) {
    opener.focus();
    return;
  }
  // After an action the card makes the right rail re-read the fold, so the original row may be gone — find it again by data-id.
  const openerId = opener?.dataset.id;
  if (openerId) {
    const replacement = Array.from(
      document.querySelectorAll<HTMLElement>(".blockage[data-id]"),
    ).find((element) => element.dataset.id === openerId);
    replacement?.focus();
  }
}

cardClose.addEventListener("click", closeCard);
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && cardSurface.classList.contains("open")) {
    event.preventDefault();
    closeCard();
  }
});

function cardStatusLine(): HTMLElement {
  const status = document.createElement("div");
  status.className = "status card-status";
  return status;
}

function setCardStatus(el: HTMLElement, text: string, bad = false) {
  el.textContent = text;
  el.classList.toggle("bad", bad);
}

/// After any card action: re-read the fold and write the new tip seq back into the Brief status line.
async function afterCardAction(message: string) {
  const seq = await refreshBrief();
  await refreshWorkspaceStatus();
  setStatus(briefStatus, seq === null ? message : `${message} · seq ${seq}`);
}

function renderBlockageList() {
  blockageList.innerHTML = "";
  if (blockages.length === 0) {
    const empty = document.createElement("li");
    empty.className = "blockage-empty";
    empty.textContent = "no blockages in the chain";
    blockageList.appendChild(empty);
    return;
  }
  for (const blockage of blockages) {
    const li = document.createElement("li");
    const button = document.createElement("button");
    button.type = "button";
    button.className = "blockage";
    button.dataset.id = blockage.id;
    const kind = document.createElement("span");
    kind.className = `blockage-kind ${blockage.kind}`;
    kind.textContent = blockage.kind;
    const label = document.createElement("span");
    label.className = "blockage-label";
    label.textContent = blockage.label;
    const reason = document.createElement("span");
    reason.className = "blockage-reason";
    reason.textContent = blockage.reason;
    button.append(kind, label, reason);
    button.addEventListener("click", () => openBlockageCard(blockage));
    li.appendChild(button);
    blockageList.appendChild(li);
  }
}

function openBlockageCard(blockage: Blockage) {
  if (blockage.kind === "permission") {
    void openPermitCard(blockage);
  } else if (blockage.kind === "verify") {
    openRunCard(blockage);
  } else if (blockage.kind === "design" || blockage.kind === "landing") {
    openAskCard(blockage);
  } else {
    openInspectCard(blockage);
  }
}

/// ask template: a requirement has no source decision yet → BUILD / REFER / REUSE goes into the chain.
function openAskCard(blockage: Blockage) {
  const specId = blockage.specId;
  const body = document.createElement("div");
  body.className = "card-form";
  const sentence = document.createElement("p");
  sentence.className = "card-lede";
  const specItem = specId ? briefItems.find((item) => item.id === `spec:${specId}`) : undefined;
  sentence.textContent = specItem?.payload ?? blockage.label;
  const label = document.createElement("label");
  label.textContent = "Reason (one line, recorded with source/1)";
  const note = document.createElement("input");
  note.id = "card-note";
  note.placeholder = "why this shape / evidence";
  note.autocomplete = "off";
  note.spellcheck = false;
  const status = cardStatusLine();
  body.append(sentence, label, note, status);

  const choose = async (source: string) => {
    if (!specId) {
      setCardStatus(status, "no spec id on this blockage", true);
      return;
    }
    try {
      setCardStatus(status, `writing ${source}…`);
      await invoke<void>("source_decide", {
        root: requireRoot(),
        userId: userId(),
        specId,
        source,
        note: note.value.trim() || `ui ${source.toLowerCase()}`,
      });
      await afterCardAction(`${specId} → ${source}`);
      closeCard();
    } catch (err) {
      setCardStatus(status, String(err), true);
    }
  };

  openCard({
    kind: "ask",
    title: specId ? `ask · ${specId}` : "ask",
    body,
    actions: [
      { label: "BUILD", primary: true, run: () => choose("BUILD") },
      { label: "REFER", run: () => choose("REFER") },
      { label: "REUSE", run: () => choose("REUSE") },
      { label: "Inspect", run: () => openInspectCard(blockage) },
    ],
  });
}

/// ask template (new requirement): the sentence goes through spec_add; the card holds no local "requirement list".
function openNewRequirementCard() {
  const body = document.createElement("div");
  body.className = "card-form";
  const lede = document.createElement("p");
  lede.className = "card-lede";
  lede.textContent = "Write one FRETish requirement; the kernel rejects vague modality, duplicates and ungrammatical sentences.";
  const label = document.createElement("label");
  label.textContent = "Requirement sentence";
  const input = document.createElement("input");
  input.id = "card-sentence";
  input.placeholder = "When …, … shall … .";
  input.autocomplete = "off";
  input.spellcheck = false;
  const status = cardStatusLine();
  body.append(lede, label, input, status);

  openCard({
    kind: "ask",
    title: "ask · new requirement",
    body,
    actions: [
      {
        label: "Add requirement",
        primary: true,
        run: async () => {
          const text = input.value.trim();
          if (!text) {
            setCardStatus(status, "write a requirement sentence first", true);
            return;
          }
          try {
            const added = await invoke<SpecRow>("spec_add", {
              root: requireRoot(),
              userId: userId(),
              sentence: text,
            });
            await afterCardAction(`${added.id} recorded`);
            closeCard();
          } catch (err) {
            setCardStatus(status, String(err), true);
          }
        },
      },
    ],
  });
  input.focus();
}

/// permit template: reads the caller's acl (accounts, root flag, actions); saving goes through set_rights.
async function openPermitCard(blockage: Blockage) {
  const root = requireRoot();
  let acl: AclState;
  try {
    acl = await invoke<AclState>("acl_state", { root, userId: userId() });
  } catch (err) {
    const body = document.createElement("div");
    body.className = "card-form";
    const status = cardStatusLine();
    setCardStatus(status, String(err), true);
    body.appendChild(status);
    openCard({ kind: "permit", title: "permit", body, actions: [] });
    return;
  }

  const body = document.createElement("div");
  body.className = "card-form";
  const account = document.createElement("p");
  account.className = "card-lede";
  account.textContent = `${acl.name} · id ${acl.id}${acl.root ? " · root" : ""}`;
  const note = document.createElement("p");
  note.className = "card-note";
  note.textContent =
    "The exec arm runs under this acl: every write / remove / undo / exec is judged by this table.";
  const accounts = document.createElement("p");
  accounts.className = "card-note";
  accounts.textContent = `accounts in chain: ${acl.accounts
    .map((row) => `${row.name}#${row.id}${row.root ? " root" : ""}`)
    .join(" · ")}`;
  const fieldset = document.createElement("fieldset");
  fieldset.className = "card-rights";
  const legend = document.createElement("legend");
  legend.textContent = "rights";
  fieldset.appendChild(legend);
  const boxes = new Map<string, HTMLInputElement>();
  for (const action of ["write", "remove", "undo", "exec"]) {
    const label = document.createElement("label");
    const box = document.createElement("input");
    box.type = "checkbox";
    box.dataset.action = action;
    box.checked = acl.rights.includes(action);
    boxes.set(action, box);
    const text = document.createElement("span");
    text.textContent = action;
    label.append(box, text);
    fieldset.appendChild(label);
  }
  const status = cardStatusLine();
  status.textContent = `rights now: ${acl.rights.join(", ") || "(none)"}`;
  body.append(account, note, accounts, fieldset, status);

  openCard({
    kind: "permit",
    title: `permit · ${acl.name}`,
    body,
    actions: [
      {
        label: "Save rights",
        primary: true,
        run: async () => {
          const wanted = [...boxes.entries()]
            .filter(([, box]) => box.checked)
            .map(([action]) => action);
          try {
            setCardStatus(status, "saving…");
            const saved = await invoke<string[]>("set_rights", {
              root: requireRoot(),
              userId: userId(),
              targetId: acl.id,
              actions: wanted,
            });
            for (const [action, box] of boxes) {
              box.checked = saved.includes(action);
            }
            setCardStatus(status, `saved · rights: ${saved.join(", ") || "(none)"}`);
            await afterCardAction(`acl ${acl.id} saved`);
          } catch (err) {
            setCardStatus(status, String(err), true);
          }
        },
      },
      { label: "Inspect", run: () => openInspectCard(blockage) },
    ],
  });
}

/// run template: preset_run passes the landing gate, then executes, then verifies; the card only shows positions on the chain.
/// The script is a view input and never writes the chain; the last text is kept for the session and survives card changes.
let lastScript = "";

function openRunCard(blockage?: Blockage) {
  const body = document.createElement("div");
  body.className = "card-form";
  const lede = document.createElement("p");
  lede.className = "card-lede";
  lede.textContent =
    "Run one preset: landing gate → exec arm → clean verify. When a gate is red the script runs no line at all and the chain length is unchanged.";
  const label = document.createElement("label");
  label.textContent = "Script";
  const script = document.createElement("textarea");
  script.id = "card-script";
  script.spellcheck = false;
  script.placeholder = "echo hello > note.txt";
  script.value = lastScript;
  const status = cardStatusLine();
  body.append(lede, label, script, status);

  openCard({
    kind: "run",
    title: "run · advance / retry",
    body,
    actions: [
      {
        label: "Run",
        primary: true,
        run: async () => {
          try {
            setCardStatus(status, "running…");
            lastScript = script.value;
            const report = await invoke<PresetReport>("preset_run", {
              root: requireRoot(),
              userId: userId(),
              script: script.value,
            });
            const lines = report.verified
              ? ["verified true"]
              : ["verified false", "failures:", ...report.failures.map((item) => `  ${item}`)];
            lines.push(`exec seq ${report.exec_seq}`, `verify seq ${report.verify_seq}`);
            setCardStatus(status, lines.join("\n"), !report.verified);
            await afterCardAction(
              `preset ${report.verified ? "verified" : "failed"} · verify seq ${report.verify_seq}`,
            );
          } catch (err) {
            setCardStatus(status, String(err), true);
            await refreshBrief();
            setStatus(briefStatus, String(err));
          }
        },
      },
      ...(blockage ? [{ label: "Inspect", run: () => openInspectCard(blockage) }] : []),
    ],
  });
  script.focus();
}

/// inspect template: read-only — node payload and ports, same source as the right rail's former <pre>.
function openInspectCard(blockage: Blockage) {
  const body = document.createElement("div");
  body.className = "card-form";
  const pre = document.createElement("pre");
  pre.className = "card-pre";
  const item = briefItems.find((entry) => entry.id === blockage.id);
  if (!item) {
    pre.textContent = JSON.stringify(blockage, null, 2);
  } else {
    const lines = [item.payload];
    if (briefSource === "port_graph") {
      lines.push("", "ports");
      lines.push(`in   ${item.id}/trigger:in`);
      for (const edge of briefEdges.filter((edge) => edge.from_node === item.id)) {
        lines.push(`out  ${edge.from}`);
      }
    } else {
      lines.push("", "ports — none (canvas comes from a chain-record fold, not a PortGraph)");
    }
    pre.textContent = lines.join("\n");
  }
  body.appendChild(pre);
  openCard({ kind: "inspect", title: `inspect · ${blockage.id}`, body, actions: [] });
}

newRequirementBtn.addEventListener("click", () => openNewRequirementCard());

async function refreshBrief(): Promise<number | null> {
  try {
    const root = requireRoot();
    const [snap, fold] = await Promise.all([
      invoke<{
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
      }>("brief_snapshot", { root, userId: userId(), script: null }),
      invoke<{ blockages: Blockage[] }>("brief_blockages", { root, userId: userId() }),
    ]);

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
    blockages = fold.blockages ?? [];
    renderBlockageList();
    renderBriefCanvas();
    briefStatus.textContent = snap.note;
    return snap.tip.seq;
  } catch (err) {
    briefStatus.textContent = String(err);
    return null;
  }
}

$("#btn-brief-refresh").addEventListener("click", () => {
  void refreshBrief();
});
briefFilter.addEventListener("input", () => renderBriefCanvas());
briefLayout.addEventListener("change", () => renderBriefCanvas());

// ------------------------------------------------------------------- shell: menus, palette, keys

type PaletteItem = { label: string; hint?: string; run: () => void | Promise<void> };
let paletteMode: "commands" | "files" = "commands";
let paletteItems: PaletteItem[] = [];
let paletteIndex = 0;

function shellCommands(): PaletteItem[] {
  return [
    { label: "Open Folder…", hint: "Ctrl K Ctrl O", run: () => $("#btn-open").click() },
    { label: "New Workspace…", run: () => $("#btn-init").click() },
    { label: "New File…", run: () => $("#btn-new").click() },
    { label: "Save", hint: "Ctrl S", run: () => saveActive() },
    { label: "Close Tab", hint: "Ctrl W", run: () => closeTab(state.path) },
    { label: "Refresh Workspace", run: () => $("#btn-refresh").click() },
    { label: "Undo Tip", run: () => $("#btn-undo").click() },
    { label: "Delete File…", run: () => $("#btn-delete").click() },
    { label: "Go to Edit", run: () => setView("edit") },
    { label: "Go to Assay", run: () => setView("assay") },
    { label: "Go to Brief", run: () => setView("brief") },
    {
      label: "Toggle Sidebar",
      hint: "Ctrl B",
      run: () => {
        sidebarEl.hidden = !sidebarEl.hidden;
      },
    },
  ];
}

function openPalette(mode: "commands" | "files") {
  paletteMode = mode;
  paletteInput.value = "";
  paletteInput.placeholder =
    mode === "files" ? "Go to file by name" : "Type a command";
  paletteItems = mode === "files" ? filePaletteItems() : shellCommands();
  paletteEl.hidden = false;
  paletteIndex = 0;
  renderPalette();
  paletteInput.focus();
}

function filePaletteItems(): PaletteItem[] {
  return allPaths.map((path) => ({
    label: path,
    run: () => openPath(path),
  }));
}

function closePalette() {
  paletteEl.hidden = true;
  paletteItems = [];
}

function renderPalette() {
  const needle = paletteInput.value.trim().toLowerCase();
  const matching = paletteItems.filter((item) => item.label.toLowerCase().includes(needle));
  paletteIndex = Math.min(paletteIndex, Math.max(matching.length - 1, 0));
  paletteList.innerHTML = "";
  matching.slice(0, 60).forEach((item, index) => {
    const li = document.createElement("li");
    li.setAttribute("role", "option");
    li.setAttribute("aria-selected", String(index === paletteIndex));
    li.innerHTML = `<span>${escapeHtml(item.label)}</span>${item.hint ? `<kbd>${escapeHtml(item.hint)}</kbd>` : ""}`;
    li.addEventListener("click", () => {
      closePalette();
      void item.run();
    });
    paletteList.appendChild(li);
  });
  if (matching.length === 0) {
    paletteList.innerHTML = `<li class="palette-empty">${
      paletteMode === "files" ? "no matching file" : "no matching command"
    }</li>`;
  }
  paletteList.dataset.count = String(matching.length);
}

function paletteMove(delta: number) {
  const count = Number(paletteList.dataset.count ?? "0");
  if (count === 0) return;
  paletteIndex = (paletteIndex + delta + count) % count;
  renderPalette();
  paletteList.children[paletteIndex]?.scrollIntoView({ block: "nearest" });
}

function paletteAccept() {
  const needle = paletteInput.value.trim().toLowerCase();
  const matching = paletteItems.filter((item) => item.label.toLowerCase().includes(needle));
  const item = matching[paletteIndex];
  if (!item) return;
  closePalette();
  void item.run();
}

paletteInput.addEventListener("input", () => {
  paletteIndex = 0;
  renderPalette();
});
paletteInput.addEventListener("keydown", (event) => {
  if (event.key === "ArrowDown") {
    event.preventDefault();
    paletteMove(1);
  } else if (event.key === "ArrowUp") {
    event.preventDefault();
    paletteMove(-1);
  } else if (event.key === "Enter") {
    event.preventDefault();
    paletteAccept();
  }
});

$("#btn-quickopen").addEventListener("click", () => openPalette("files"));

for (const btn of document.querySelectorAll<HTMLButtonElement>("[data-menu]")) {
  btn.addEventListener("click", (event) => {
    event.stopPropagation();
    const name = btn.dataset.menu;
    const pop = menusEl.querySelector<HTMLElement>(`.menu-pop[data-menu="${name}"]`);
    if (!pop) return;
    const openAlready = !pop.hidden;
    menusEl.querySelectorAll<HTMLElement>(".menu-pop").forEach((node) => {
      node.hidden = true;
    });
    menusEl.hidden = openAlready;
    pop.hidden = openAlready;
    const box = btn.getBoundingClientRect();
    pop.style.left = `${box.left}px`;
    pop.style.top = `${box.bottom}px`;
  });
}

menusEl.addEventListener("click", (event) => {
  const target = event.target as HTMLElement;
  if (target.closest(".menu-pop")) {
    menusEl.hidden = true;
    menusEl.querySelectorAll<HTMLElement>(".menu-pop").forEach((node) => {
      node.hidden = true;
    });
  }
});

document.addEventListener("click", (event) => {
  if (!menusEl.hidden && !(event.target as HTMLElement).closest(".menubar, .menu-pop")) {
    menusEl.hidden = true;
  }
});

for (const btn of document.querySelectorAll<HTMLButtonElement>("[data-command]")) {
  btn.addEventListener("click", () => {
    const command = btn.dataset.command;
    if (command === "toggle-sidebar") {
      sidebarEl.hidden = !sidebarEl.hidden;
    } else if (command === "palette") {
      openPalette("commands");
    } else if (command === "quickopen") {
      openPalette("files");
    } else if (command === "view-edit") {
      setView("edit");
    } else if (command === "view-assay") {
      setView("assay");
    } else if (command === "view-brief") {
      setView("brief");
    }
  });
}

for (const btn of document.querySelectorAll<HTMLButtonElement>("[data-activity]")) {
  btn.addEventListener("click", () => {
    const view = btn.dataset.activity;
    if (view === "edit" || view === "assay" || view === "brief") {
      setView(view);
    }
  });
}

for (const btn of document.querySelectorAll<HTMLButtonElement>("[data-section]")) {
  btn.addEventListener("click", () => {
    const section = btn.parentElement;
    if (!section) return;
    const expanded = btn.getAttribute("aria-expanded") === "true";
    btn.setAttribute("aria-expanded", String(!expanded));
    section.classList.toggle("collapsed", expanded);
  });
}

$("#btn-welcome-open").addEventListener("click", () => $("#btn-open").click());
$("#btn-welcome-init").addEventListener("click", () => $("#btn-init").click());
$("#btn-tree-new").addEventListener("click", () => $("#btn-new").click());
$("#btn-tree-collapse").addEventListener("click", () => {
  expandedFolders.clear();
  renderTree();
});

treeFilter.addEventListener("input", () => {
  if (!state.root) return;
  const needle = treeFilter.value.trim().toLowerCase();
  const shown = needle ? allPaths.filter((path) => path.toLowerCase().includes(needle)) : allPaths;
  treeRoot = buildTree(shown);
  if (state.path) {
    expandAncestors(state.path);
  }
  renderTree();
});

document.addEventListener("keydown", (event) => {
  const mod = event.ctrlKey || event.metaKey;
  if (mod && event.key.toLowerCase() === "s") {
    event.preventDefault();
    void saveActive();
    return;
  }
  if (mod && event.shiftKey && event.key.toLowerCase() === "p") {
    event.preventDefault();
    openPalette("commands");
    return;
  }
  if (mod && !event.shiftKey && event.key.toLowerCase() === "p") {
    event.preventDefault();
    openPalette("files");
    return;
  }
  if (mod && event.key.toLowerCase() === "b") {
    event.preventDefault();
    sidebarEl.hidden = !sidebarEl.hidden;
    return;
  }
  if (mod && event.key.toLowerCase() === "w") {
    event.preventDefault();
    void closeTab(state.path);
    return;
  }
  if (event.key === "Escape") {
    if (!paletteEl.hidden) {
      event.preventDefault();
      closePalette();
    }
    menusEl.hidden = true;
  }
});

/// Boot hints are just one line from the environment, not a new truth: if they fail, fall back to the empty state.
async function bootstrap() {
  try {
    const hints = await invoke<BootHints>("boot_hints");
    if (hints.root) {
      const info = await invoke<WorkspaceInfo>("workspace_open", {
        root: hints.root,
        userId: userId(),
      });
      setRoot(info.root);
      state.path = "";
      currentPath.textContent = "select a path";
      editor.value = "";
      await refreshWorkspace();
      pushEvidence("boot", `opened ${info.root}`, "ok");
    }
    if (hints.view === "dialogue") {
      // The chat is part of Brief's right rail; the hint only brings Brief up with the log loaded.
      setView("brief");
      if (state.root) {
        await refreshBrief();
        await loadDialogue();
      }
    } else if (hints.view === "edit" || hints.view === "assay" || hints.view === "brief") {
      const view: ViewId = hints.view;
      setView(view);
      if (view === "brief" && state.root) {
        await refreshBrief();
        await loadDialogue();
      }
    }
    if (hints.path) {
      setView("edit");
      await openPath(hints.path);
    }
  } catch (err) {
    pushEvidence("boot", String(err), "bad");
  }
}

setView("edit");
setRoot("");
void bootstrap();


// --------------------------------------------------------------------- dialogue (Brief · chat view)

const dialogueLog = $("#dialogue-log");
const dialogueName = $("#dialogue-name") as HTMLSelectElement;
const dialogueInput = $("#dialogue-input") as HTMLTextAreaElement;
const dialogueStatus = $("#dialogue-status");

let dialogues: string[] = [];
let currentDialogue = "main";

async function loadDialogue() {
  if (!state.root) {
    dialogueLog.innerHTML = `<p class="dialogue-empty">Open a workspace first: the dialogue lives in its chain.</p>`;
    return;
  }
  const names = await invoke<string[]>("dialogue_names", { root: state.root, userId: userId() });
  dialogues = names;
  if (!dialogues.includes(currentDialogue)) {
    currentDialogue = dialogues[0] ?? "main";
  }
  dialogueName.innerHTML = "";
  const shown = dialogues.length > 0 ? dialogues : [currentDialogue];
  for (const name of shown) {
    const option = document.createElement("option");
    option.value = name;
    option.textContent = name;
    dialogueName.appendChild(option);
  }
  dialogueName.value = currentDialogue;
  await renderDialogue();
}

type DialogueBlock = { seq: number; role: string; body: string };

async function renderDialogue() {
  if (!state.root) return;
  const blocks = await invoke<DialogueBlock[]>("dialogue_blocks", {
    root: state.root,
    userId: userId(),
    dialogue: currentDialogue,
  });
  dialogueLog.innerHTML = "";
  if (blocks.length === 0) {
    dialogueLog.innerHTML = `<p class="dialogue-empty">No blocks yet. The first message starts the dialogue.</p>`;
    return;
  }
  for (const block of blocks) {
    dialogueLog.appendChild(dialogueBlock(block));
  }
  dialogueLog.scrollTop = dialogueLog.scrollHeight;
}

/// Thinking and tool output are collapsed by default; the visible line is the one that carries
/// meaning (who spoke, how many commands). Opening a block is a view action, never a chain write.
function dialogueBlock(block: DialogueBlock): HTMLElement {
  const article = document.createElement("article");
  article.className = `msg ${block.role}`;
  const head = document.createElement("header");
  head.textContent = `${block.role} · ${block.seq}`;
  article.appendChild(head);

  if (block.role === "assistant") {
    const { text, commands } = splitAssistant(block.body);
    if (text.trim().length > 0) {
      const para = document.createElement("p");
      para.className = "msg-text";
      para.textContent = text.trim();
      article.appendChild(para);
    }
    if (commands.length > 0) {
      article.appendChild(collapsed(`commands · ${commands.length}`, commands.join("\n")));
    }
    return article;
  }

  if (block.role === "tool") {
    const lines = block.body.split("\n").filter((line) => line.trim().length > 0);
    article.appendChild(collapsed(`tool output · ${lines.length}`, block.body));
    return article;
  }

  const para = document.createElement("p");
  para.className = "msg-text";
  para.textContent = block.body;
  article.appendChild(para);
  return article;
}

function collapsed(summary: string, body: string): HTMLElement {
  const details = document.createElement("details");
  details.className = "collapsed";
  const head = document.createElement("summary");
  head.textContent = summary;
  const pre = document.createElement("pre");
  pre.textContent = body;
  details.append(head, pre);
  return details;
}

/// Commands are the lines the kernel would compile; everything else is prose.
function splitAssistant(body: string): { text: string; commands: string[] } {
  const commands: string[] = [];
  const text: string[] = [];
  for (const line of body.split("\n")) {
    const trimmed = line.trim();
    if (trimmed.length === 0) continue;
    const verb = trimmed.split(/\s+/)[0] ?? "";
    const looksLikeCommand =
      /^(echo|write|read|sed|cat|ls|mkdir|cp|mv|rm|grep|find|git|cargo|go|node|npm|python|java|curl|start|todo:)$/.test(
        verb,
      ) || trimmed.includes(" > ") || trimmed.includes(" >> ");
    if (looksLikeCommand) {
      commands.push(trimmed);
    } else {
      text.push(line);
    }
  }
  return { text: text.join("\n"), commands };
}

async function sendDialogue() {
  const text = dialogueInput.value.trim();
  if (!text) return;
  if (!state.root) {
    setStatus(dialogueStatus, "open a workspace first");
    return;
  }
  try {
    const seq = await invoke<number>("dialogue_send", {
      root: state.root,
      userId: userId(),
      dialogue: currentDialogue,
      text,
    });
    dialogueInput.value = "";
    setStatus(dialogueStatus, `appended seq=${seq}`);
    await loadDialogue();
  } catch (err) {
    setStatus(dialogueStatus, String(err));
  }
}

$("#btn-dialogue-send").addEventListener("click", () => void sendDialogue());
dialogueInput.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && !event.shiftKey) {
    event.preventDefault();
    void sendDialogue();
  }
});
dialogueName.addEventListener("change", () => {
  currentDialogue = dialogueName.value;
  void renderDialogue();
});
$("#btn-dialogue-new").addEventListener("click", () => {
  const name = window.prompt("Dialogue name");
  if (!name) return;
  currentDialogue = name.trim();
  void renderDialogue();
});
$("#btn-dialogue-fork").addEventListener("click", async () => {
  if (!state.root) return;
  const to = window.prompt(`Fork ${currentDialogue} into`, `${currentDialogue}_2`);
  if (!to) return;
  try {
    const copied = await invoke<number>("dialogue_fork", {
      root: state.root,
      userId: userId(),
      from: currentDialogue,
      to: to.trim(),
    });
    currentDialogue = to.trim();
    setStatus(dialogueStatus, `forked ${copied} blocks`);
    await loadDialogue();
  } catch (err) {
    setStatus(dialogueStatus, String(err));
  }
});