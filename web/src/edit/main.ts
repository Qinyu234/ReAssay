/**
 * Edit face — a minimal VS Code-shaped editor shell over the Reassay kernel.
 *
 * Layout (spec 2.2): activity bar 48 · sidebar 300 (collapsible) · tab strip 35
 * + editor · dialog 320 · status bar 22. The structure (activity rail, tree
 * rows, tabs, status sections) follows the VS Code sources archived under
 * research/vscode/; the visual language stays Reassay's.
 *
 * The editor is a real textarea over the current snapshot. Human changes are
 * compiled by EditSession into `edit` / `insert` / `write` instructions, undo
 * is the inverse instruction (never a private buffer), and nothing is sent
 * until Sync. Search hits and History open read-only readers.
 */

import { Api, ApiError } from "../api.js";
import { esc, faceNav, inboxMarkup } from "../chrome.js";
import type {
  InstructionResult,
  Me,
  SearchHit,
  TaskRow,
  ViewState,
} from "../types.js";
import { EditSession, type HumanOp } from "./humanEdit.js";
import { icons } from "./icons.js";
import {
  bannerMarkup,
  editorEmptyMarkup,
  filesPanel,
  historyPanel,
  searchPanel,
  shortId,
  snapshotReaderMarkup,
  statusMarkup,
  tabsMarkup,
  type BannerState,
  type SearchState,
  type TabItem,
} from "./markup.js";
import { parentPath, type FlatRow } from "./tree.js";

const api = new Api();
const root = document.querySelector<HTMLElement>("#root");
if (root === null) throw new Error("root missing");

const WEB_TOKEN =
  document.querySelector<HTMLMetaElement>('meta[name="reassay-token"]')
    ?.content ?? "";
const FALLBACK_SUBJECT = "human:web";
const SEARCH_LIMIT = 25;
const HEALTH_POLL_MS = 30_000;

type Panel = "files" | "search" | "history";
type HealthTone = "ok" | "warn" | "busy" | "off";

interface EditableTab {
  kind: "file";
  id: string;
  path: string;
  snapshot: string;
  readOnly: false;
  session: EditSession;
  scrollTop: number;
  dirtyUi: boolean;
}

interface ReadOnlyTab {
  kind: "file";
  id: string;
  path: string;
  snapshot: string;
  readOnly: true;
  text: string;
  scrollTop: number;
}

type FileTab = EditableTab | ReadOnlyTab;

interface SnapshotTab {
  kind: "snapshot";
  id: string;
  snapshotId: string;
}

type Tab = FileTab | SnapshotTab;

interface SyncBatch {
  tab: EditableTab;
  ops: HumanOp[];
  startBaseline: string;
  targetDoc: string;
}

/* ------------------------------------------------------------------ state */

let viewState: ViewState | null = null;
let viewError: string | null = null;
let files: string[] = [];
let tasks: TaskRow[] = [];
let subject = FALLBACK_SUBJECT;
let healthChecked = false;
let online = false;
let healthBusy = false;

let tabs: Tab[] = [];
let activeTabId: string | null = null;
let renderedTabId: string | null = null;
let selectionQuote = "";

let activePanel: Panel = "files";
let sidebarOpen = true;
let inboxOpen = false;
let treeFocusPath: string | null = null;
let treeRows: FlatRow[] = [];
const collapsedDirs = new Set<string>();

let searchQuery = "";
let searchState: SearchState = "idle";
let searchHits: SearchHit[] = [];
let searchError: string | null = null;
let searchRequest = 0;

let syncing = false;
let banner: BannerState | null = null;

/* ------------------------------------------------------------------ mount */

function mountShell(): void {
  root!.innerHTML = `
  <header class="top" id="topbar"></header>
  <div class="shell" id="shell">
    <nav class="activity" id="activity" aria-label="Edit panels"></nav>
    <aside class="sidebar" id="sidebar" aria-label="Sidebar">
      <div class="side-head">
        <span class="side-title" id="side-title">Files</span>
        <span class="side-meta" id="side-meta"></span>
        <button type="button" class="icon-btn" id="side-collapse"
          title="Hide sidebar (Ctrl+B)" aria-label="Hide sidebar">${icons.chevronLeft}</button>
      </div>
      <div class="side-body" id="side-body"></div>
    </aside>
    <section class="editor-col" aria-label="Editor">
      <div class="tabs" id="tabs"></div>
      <div class="banner" id="banner" role="alert" hidden></div>
      <div class="editor-area" id="editor-area">
        <div class="editor-wrap" id="editor-wrap" hidden>
          <div class="gutter" aria-hidden="true"><div class="gutter-inner" id="gutter"></div></div>
          <textarea id="editor" spellcheck="false" wrap="off" autocomplete="off"
            autocapitalize="off" aria-label="Editor"></textarea>
        </div>
        <div class="snapshot-reader" id="snapshot-reader" hidden></div>
        <div class="editor-empty" id="editor-empty"></div>
      </div>
      <div class="selchat" id="selchat" hidden>
        <div class="quote" id="sel-quote"></div>
        <textarea id="sel-prompt" spellcheck="false"
          placeholder="Ask about this selection… (local stub)"></textarea>
        <div class="sel-actions">
          <span class="sel-hint">Selection chat · local stub</span>
          <button type="button" id="sel-send">Send</button>
        </div>
      </div>
    </section>
    <aside class="dialog" aria-label="Dialog">
      <div class="dialog-head">Dialog
        <span class="local-tag" title="No model backend in this build">local</span>
      </div>
      <div class="dialog-log" id="dialog-log"></div>
      <div class="dialog-compose">
        <textarea id="dialog-input" spellcheck="false"
          placeholder="Note (local only — no model backend yet)…"></textarea>
        <button type="button" id="dialog-send">Send</button>
      </div>
    </aside>
  </div>
  <footer class="statusbar" id="statusbar"></footer>`;
}

mountShell();

/* --------------------------------------------------------------- elements */

const topEl = need<HTMLElement>("#topbar");
const shellEl = need<HTMLElement>("#shell");
const activityEl = need<HTMLElement>("#activity");
const sideTitleEl = need<HTMLElement>("#side-title");
const sideMetaEl = need<HTMLElement>("#side-meta");
const sideBodyEl = need<HTMLElement>("#side-body");
const tabsEl = need<HTMLElement>("#tabs");
const bannerEl = need<HTMLElement>("#banner");
const wrapEl = need<HTMLElement>("#editor-wrap");
const editorEl = need<HTMLTextAreaElement>("#editor");
const gutterEl = need<HTMLElement>("#gutter");
const readerEl = need<HTMLElement>("#snapshot-reader");
const emptyEl = need<HTMLElement>("#editor-empty");
const selchatEl = need<HTMLElement>("#selchat");
const selQuoteEl = need<HTMLElement>("#sel-quote");
const selPromptEl = need<HTMLTextAreaElement>("#sel-prompt");
const statusEl = need<HTMLElement>("#statusbar");
const logEl = need<HTMLElement>("#dialog-log");
const dialogInputEl = need<HTMLTextAreaElement>("#dialog-input");

function need<T extends HTMLElement>(selector: string): T {
  const node = document.querySelector<T>(selector);
  if (node === null) throw new Error(`missing ${selector}`);
  return node;
}

function describe(error: unknown): string {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}

function basename(path: string): string {
  const cut = path.lastIndexOf("/");
  return cut < 0 ? path : path.slice(cut + 1);
}

function isEditable(tab: Tab | null): tab is EditableTab {
  return tab !== null && tab.kind === "file" && !tab.readOnly;
}

function activeTab(): Tab | null {
  if (activeTabId === null) return null;
  return tabs.find((tab) => tab.id === activeTabId) ?? null;
}

function activeEditable(): EditableTab | null {
  const tab = activeTab();
  return isEditable(tab) ? tab : null;
}

function activePath(): string | null {
  const tab = activeTab();
  return tab !== null && tab.kind === "file" && !tab.readOnly ? tab.path : null;
}

function totalPending(): number {
  let total = 0;
  for (const tab of tabs) {
    if (isEditable(tab)) total += tab.session.pending.length;
  }
  return total;
}

function snapshotById(snapshotId: string) {
  return viewState?.snapshots.find((row) => row.snapshot_id === snapshotId) ?? null;
}

function syncInfo(): { label: string; tone: HealthTone } {
  if (syncing) return { label: "syncing…", tone: "busy" };
  if (!healthChecked) return { label: "connecting…", tone: "off" };
  if (!online) return { label: "offline", tone: "off" };
  const pending = totalPending();
  if (pending > 0) return { label: `${pending} pending`, tone: "warn" };
  return { label: "synced", tone: "ok" };
}

/* ------------------------------------------------------------------- chrome */

function renderTop(): void {
  const hadFocus = document.activeElement?.id === "inbox";
  const health = !healthChecked ? "connecting…" : online ? "online" : "offline";
  topEl.innerHTML = `
    <div class="brand">reassay</div>
    ${faceNav("edit")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="conn${online ? " on" : " off"}" title="Kernel health (GET /v1/health)">
      <span class="dot" aria-hidden="true"></span>
      <span>${esc(health)}</span>
    </div>`;
  if (hadFocus) {
    document.querySelector<HTMLElement>("#inbox")?.focus();
  }
}

function renderShell(): void {
  shellEl.classList.toggle("side-collapsed", !sidebarOpen);
  for (const button of activityEl.querySelectorAll<HTMLButtonElement>(
    "[data-panel]",
  )) {
    const on = button.dataset.panel === activePanel && sidebarOpen;
    button.setAttribute("aria-pressed", on ? "true" : "false");
  }
}

function panelMeta(): string {
  if (activePanel === "files") {
    return viewState === null ? "" : `${files.length} file${files.length === 1 ? "" : "s"}`;
  }
  if (activePanel === "search") {
    return searchState === "done"
      ? `${searchHits.length} hit${searchHits.length === 1 ? "" : "s"}`
      : "";
  }
  return viewState === null
    ? ""
    : `${viewState.snapshots.length} snapshot${
        viewState.snapshots.length === 1 ? "" : "s"
      }`;
}

function renderSidebar(): void {
  sideTitleEl.textContent = activePanel.toUpperCase();
  sideMetaEl.textContent = panelMeta();
  if (!sidebarOpen) return;

  const hadTreeFocus = document.activeElement?.id === "file-tree";
  const hadSearchFocus = document.activeElement?.id === "search-input";

  if (activePanel === "files") {
    const panel = filesPanel({
      files,
      collapsed: collapsedDirs,
      activePath: activePath(),
      focusPath: treeFocusPath,
      viewError,
      loaded: viewState !== null,
    });
    treeRows = panel.rows;
    sideBodyEl.innerHTML = panel.html;
    if (
      treeFocusPath !== null &&
      !treeRows.some((row) => row.node.path === treeFocusPath)
    ) {
      treeFocusPath = null;
    }
    if (hadTreeFocus) {
      document.querySelector<HTMLElement>("#file-tree")?.focus();
    }
  } else if (activePanel === "search") {
    sideBodyEl.innerHTML = searchPanel({
      query: searchQuery,
      state: searchState,
      hits: searchHits,
      error: searchError,
    });
    if (hadSearchFocus) focusSearchInput();
  } else {
    sideBodyEl.innerHTML = historyPanel({
      snapshots: viewState?.snapshots ?? [],
      current: viewState?.current ?? null,
      loaded: viewState !== null,
      error: viewError,
    });
  }
}

function focusSearchInput(select = false): void {
  const input = document.querySelector<HTMLInputElement>("#search-input");
  if (input === null) return;
  input.focus();
  if (select) input.select();
}

function renderActivity(): void {
  activityEl.innerHTML = `
    <button type="button" class="act" data-panel="files" title="Files (Ctrl+B toggles the sidebar)"
      aria-label="Files" aria-pressed="false">${icons.files}<span class="act-label">Files</span></button>
    <button type="button" class="act" data-panel="search" title="Search every stored version"
      aria-label="Search" aria-pressed="false">${icons.search}<span class="act-label">Search</span></button>
    <button type="button" class="act" data-panel="history" title="Snapshot history"
      aria-label="History" aria-pressed="false">${icons.history}<span class="act-label">History</span></button>`;
}

/* -------------------------------------------------------------------- tabs */

function tabIsDirty(tab: EditableTab): boolean {
  return tab.session.doc !== tab.session.baseline;
}

function renderTabs(): void {
  const items: TabItem[] = tabs.map((tab) => {
    if (tab.kind === "snapshot") {
      return {
        id: tab.id,
        title: `snapshot ${shortId(tab.snapshotId)}`,
        tooltip: `Snapshot ${tab.snapshotId} (read-only)`,
        readOnly: true,
        dirty: false,
        kind: "snapshot",
      };
    }
    const editable = tab.readOnly ? null : tab;
    const dirty = editable !== null ? tabIsDirty(editable) : false;
    if (editable !== null) editable.dirtyUi = dirty;
    return {
      id: tab.id,
      title: basename(tab.path),
      tooltip: tab.readOnly
        ? `${tab.path} · snapshot ${shortId(tab.snapshot)} (read-only)`
        : tab.path,
      readOnly: tab.readOnly,
      dirty,
      kind: "file",
    };
  });

  const editable = activeEditable();
  tabsEl.innerHTML = tabsMarkup({
    tabs: items,
    activeId: activeTabId,
    canUndo: editable !== null && editable.session.undoStack.length > 0,
    canRedo: editable !== null && editable.session.redoStack.length > 0,
    pending: totalPending(),
    syncing,
  });
  // Keep the active tab reachable when the strip scrolls (VS Code does the
  // same); block:nearest avoids scrolling the page itself.
  tabsEl
    .querySelector<HTMLElement>(".tab.active")
    ?.scrollIntoView({ block: "nearest", inline: "nearest" });
}

/* ------------------------------------------------------------------ editor */

function currentCursor(): { line: number; col: number } {
  const position = editorEl.selectionEnd;
  const before = editorEl.value.slice(0, position);
  const line = before.split("\n").length;
  const col = position - before.lastIndexOf("\n");
  return { line, col };
}

function syncGutter(): void {
  gutterEl.style.transform = `translateY(${-editorEl.scrollTop}px)`;
}

function updateLineNumbers(): void {
  const count = editorEl.value.split("\n").length;
  let html = "";
  for (let index = 1; index <= count; index += 1) {
    html += `<div>${index}</div>`;
  }
  gutterEl.innerHTML = html;
  syncGutter();
}

function paintCursorStatus(): void {
  const node = document.querySelector<HTMLElement>("#sb-cursor");
  if (node === null) {
    renderStatus();
    return;
  }
  const tab = activeTab();
  node.textContent =
    tab !== null && tab.kind === "file"
      ? (() => {
          const cursor = currentCursor();
          return `Ln ${cursor.line}, Col ${cursor.col}`;
        })()
      : "Ln —, Col —";
}

function renderEditor(force = false, preserveSelection = false): void {
  const tab = activeTab();
  if (tab === null) {
    wrapEl.hidden = true;
    readerEl.hidden = true;
    emptyEl.hidden = false;
    emptyEl.innerHTML =
      viewState === null && viewError === null
        ? `<h2>Loading snapshot</h2><p>Reading the current view from the kernel…</p>`
        : editorEmptyMarkup(files.length > 0, viewError);
    renderedTabId = null;
    hideSelection();
    return;
  }

  if (tab.kind === "snapshot") {
    wrapEl.hidden = true;
    emptyEl.hidden = true;
    readerEl.hidden = false;
    readerEl.innerHTML = snapshotReaderMarkup(
      snapshotById(tab.snapshotId),
      tab.snapshotId,
    );
    renderedTabId = tab.id;
    hideSelection();
    return;
  }

  readerEl.hidden = true;
  emptyEl.hidden = true;
  wrapEl.hidden = false;
  wrapEl.classList.toggle("readonly", tab.readOnly);
  editorEl.readOnly = tab.readOnly;

  const same = renderedTabId === tab.id;
  if (!same || force) {
    const previousStart = preserveSelection && same ? editorEl.selectionStart : 0;
    const previousEnd = preserveSelection && same ? editorEl.selectionEnd : 0;
    const previousScroll = same ? editorEl.scrollTop : tab.scrollTop;
    editorEl.value = tab.readOnly ? tab.text : tab.session.doc;
    const max = editorEl.value.length;
    editorEl.setSelectionRange(
      Math.min(previousStart, max),
      Math.min(previousEnd, max),
    );
    editorEl.scrollTop = previousScroll;
    renderedTabId = tab.id;
    updateLineNumbers();
  }
  syncGutter();
  paintCursorStatus();
  if (!same || force) syncSelectionChat();
}

function saveActiveScroll(): void {
  const tab = activeTab();
  if (tab !== null && tab.kind === "file" && !wrapEl.hidden && renderedTabId === tab.id) {
    tab.scrollTop = editorEl.scrollTop;
  }
}

function hideSelection(): void {
  selectionQuote = "";
  selQuoteEl.textContent = "";
  selchatEl.hidden = true;
}

function syncSelectionChat(): void {
  const tab = activeTab();
  if (tab === null || tab.kind !== "file") {
    hideSelection();
    return;
  }
  const start = editorEl.selectionStart;
  const end = editorEl.selectionEnd;
  if (start === end) {
    hideSelection();
    return;
  }
  selectionQuote = editorEl.value.slice(start, end);
  selQuoteEl.textContent = selectionQuote;
  selchatEl.hidden = selectionQuote.length === 0;
}

/* --------------------------------------------------------------- statusbar */

function renderStatus(): void {
  const info = syncInfo();
  const tab = activeTab();
  let readOnlyLabel: string | null = null;
  if (tab !== null && tab.kind === "snapshot") {
    readOnlyLabel = `read-only · ${shortId(tab.snapshotId)}`;
  } else if (tab !== null && tab.kind === "file" && tab.readOnly) {
    readOnlyLabel = `read-only · ${shortId(tab.snapshot)}`;
  }
  const cursor = tab !== null && tab.kind === "file" ? currentCursor() : null;
  statusEl.innerHTML = statusMarkup({
    syncLabel: info.label,
    syncTone: info.tone,
    readOnlyLabel,
    line: cursor?.line ?? null,
    col: cursor?.col ?? null,
    subject,
  });
}

function paintSyncStatus(): void {
  const node = document.querySelector<HTMLElement>(".sb-sync");
  if (node === null) {
    renderStatus();
    return;
  }
  const info = syncInfo();
  node.className = `sb-item sb-sync ${info.tone}`;
  node.innerHTML = `<span class="sb-dot"></span>${esc(info.label)}`;
}

/* ------------------------------------------------------------------ banner */

function renderBanner(): void {
  bannerEl.hidden = banner === null;
  bannerEl.classList.toggle("warn", banner?.tone === "warn");
  bannerEl.classList.toggle("error", banner?.tone === "error");
  bannerEl.innerHTML = banner === null ? "" : bannerMarkup(banner);
}

function showBanner(next: BannerState): void {
  banner = next;
  renderBanner();
}

/* -------------------------------------------------------------------- tree */

function paintTreeState(): void {
  const tree = document.querySelector<HTMLElement>("#file-tree");
  if (tree === null) return;
  const rows = tree.querySelectorAll<HTMLElement>(".tree-row");
  let activeDescendant = "";
  rows.forEach((element, index) => {
    const row = treeRows[index];
    const focused = row !== undefined && row.node.path === treeFocusPath;
    element.classList.toggle("focused", focused);
    if (focused) activeDescendant = element.id;
  });
  if (activeDescendant === "") {
    tree.removeAttribute("aria-activedescendant");
  } else {
    tree.setAttribute("aria-activedescendant", activeDescendant);
  }
}

function paintTreeActive(): void {
  const tree = document.querySelector<HTMLElement>("#file-tree");
  if (tree === null) return;
  const active = activePath();
  tree.querySelectorAll<HTMLElement>(".tree-row").forEach((element) => {
    const isActive = element.dataset.path === active;
    element.classList.toggle("active", isActive);
    element.setAttribute("aria-selected", isActive ? "true" : "false");
  });
}

function setTreeFocus(path: string): void {
  treeFocusPath = path;
  paintTreeState();
  const index = treeRows.findIndex((row) => row.node.path === path);
  if (index >= 0) {
    document
      .querySelector<HTMLElement>(`#tree-row-${index}`)
      ?.scrollIntoView({ block: "nearest" });
  }
}

function toggleDir(path: string): void {
  if (collapsedDirs.has(path)) collapsedDirs.delete(path);
  else collapsedDirs.add(path);
  renderSidebar();
}

function moveTreeFocus(delta: number): void {
  if (treeRows.length === 0) return;
  const current =
    treeFocusPath === null
      ? -1
      : treeRows.findIndex((row) => row.node.path === treeFocusPath);
  let next = current < 0 ? 0 : current + delta;
  next = Math.max(0, Math.min(treeRows.length - 1, next));
  setTreeFocus(treeRows[next]!.node.path);
}

function onTreeKeydown(event: KeyboardEvent): void {
  if (activePanel !== "files" || treeRows.length === 0) return;
  const target = event.target as HTMLElement | null;
  if (target?.id !== "file-tree") return;

  const current =
    treeFocusPath === null
      ? -1
      : treeRows.findIndex((row) => row.node.path === treeFocusPath);
  const row = current >= 0 ? treeRows[current]! : null;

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
      setTreeFocus(treeRows[0]!.node.path);
      break;
    case "End":
      event.preventDefault();
      setTreeFocus(treeRows[treeRows.length - 1]!.node.path);
      break;
    case "ArrowRight":
      event.preventDefault();
      if (row === null) {
        setTreeFocus(treeRows[0]!.node.path);
      } else if (row.node.kind === "dir") {
        if (!row.expanded) {
          collapsedDirs.delete(row.node.path);
          renderSidebar();
        } else if (row.node.children.length > 0) {
          setTreeFocus(row.node.children[0]!.path);
        }
      }
      break;
    case "ArrowLeft":
      event.preventDefault();
      if (row === null) {
        setTreeFocus(treeRows[0]!.node.path);
      } else if (row.node.kind === "dir" && row.expanded) {
        collapsedDirs.add(row.node.path);
        renderSidebar();
      } else {
        const parent = parentPath(row.node.path);
        if (parent !== null && treeRows.some((item) => item.node.path === parent)) {
          setTreeFocus(parent);
        }
      }
      break;
    case "Enter":
      event.preventDefault();
      if (row === null) {
        setTreeFocus(treeRows[0]!.node.path);
      } else if (row.node.kind === "dir") {
        toggleDir(row.node.path);
      } else {
        void openFileFromFiles(row.node.path);
      }
      break;
    default:
      break;
  }
}

/* -------------------------------------------------------------------- open */

async function openFileFromFiles(path: string): Promise<void> {
  const existing = tabs.find(
    (tab): tab is EditableTab =>
      tab.kind === "file" && !tab.readOnly && tab.path === path,
  );
  if (existing !== undefined) {
    activateTab(existing.id, false);
    treeFocusPath = path;
    paintTreeState();
    return;
  }
  if (viewState === null) {
    showBanner({
      tone: "error",
      title: "No snapshot loaded",
      detail: "The current snapshot could not be read; retry the view from Files.",
      path,
      retry: false,
      reload: false,
    });
    return;
  }
  const snapshot = viewState.current;
  try {
    const text = await api.file(snapshot, path);
    const tab: EditableTab = {
      kind: "file",
      id: `edit:${path}`,
      path,
      snapshot,
      readOnly: false,
      session: new EditSession(path, text),
      scrollTop: 0,
      dirtyUi: false,
    };
    tabs.push(tab);
    treeFocusPath = path;
    activateTab(tab.id, false);
    paintTreeActive();
    paintTreeState();
    pushLog("sys", `opened ${path} · snapshot ${shortId(tab.snapshot)}`);
  } catch (error) {
    showBanner({
      tone: "error",
      title: `Could not open ${path}`,
      detail: describe(error),
      path,
      retry: false,
      reload: false,
    });
    pushLog("err", `open ${path}: ${describe(error)}`);
  }
}

async function openReadOnly(snapshot: string, path: string): Promise<void> {
  if (snapshot === "" || path === "") return;
  const id = `ro:${snapshot}:${path}`;
  const existing = tabs.find((tab) => tab.id === id);
  if (existing !== undefined) {
    activateTab(existing.id, true);
    return;
  }
  try {
    const text = await api.file(snapshot, path);
    const tab: ReadOnlyTab = {
      kind: "file",
      id,
      path,
      snapshot,
      readOnly: true,
      text,
      scrollTop: 0,
    };
    tabs.push(tab);
    activateTab(tab.id, true);
    pushLog("sys", `opened ${path} · snapshot ${shortId(snapshot)} (read-only)`);
  } catch (error) {
    showBanner({
      tone: "error",
      title: `Could not open ${path}`,
      detail: `${describe(error)} · snapshot ${shortId(snapshot)}`,
      path,
      retry: false,
      reload: false,
    });
    pushLog("err", `open ${path} @ ${shortId(snapshot)}: ${describe(error)}`);
  }
}

function openSnapshotTab(snapshotId: string): void {
  if (snapshotId === "") return;
  const id = `snap:${snapshotId}`;
  const existing = tabs.find((tab) => tab.id === id);
  if (existing !== undefined) {
    activateTab(existing.id, false);
    return;
  }
  const tab: SnapshotTab = { kind: "snapshot", id, snapshotId };
  tabs.push(tab);
  activateTab(id, false);
  pushLog("sys", `opened snapshot ${shortId(snapshotId)} (read-only)`);
}

function activateTab(id: string, focusEditor: boolean): void {
  const tab = tabs.find((item) => item.id === id);
  if (tab === undefined) return;
  if (activeTabId === id) {
    if (focusEditor && tab.kind === "file") editorEl.focus();
    return;
  }
  saveActiveScroll();
  activeTabId = id;
  hideSelection();
  renderTabs();
  renderEditor();
  renderStatus();
  paintTreeActive();
  if (focusEditor && tab.kind === "file") editorEl.focus();
}

function closeTab(id: string): void {
  if (syncing) {
    pushLog("sys", "sync in progress — wait before closing a tab");
    return;
  }
  const index = tabs.findIndex((tab) => tab.id === id);
  if (index < 0) return;
  const tab = tabs[index]!;
  if (isEditable(tab)) {
    const pending = tab.session.pending.length;
    if (
      pending > 0 &&
      !window.confirm(
        `Discard ${pending} pending edit${pending === 1 ? "" : "s"} in ${tab.path}? They have not been sent.`,
      )
    ) {
      return;
    }
  }
  const wasActive = activeTabId === id;
  if (wasActive) saveActiveScroll();
  tabs.splice(index, 1);
  if (wasActive) {
    const next = tabs[index] ?? tabs[index - 1] ?? null;
    activeTabId = next?.id ?? null;
    renderedTabId = null;
    hideSelection();
  }
  if (tabs.length === 0) activeTabId = null;
  renderTabs();
  if (wasActive) renderEditor(true);
  renderStatus();
  paintTreeActive();
}

/* ---------------------------------------------------------------- history */

function undoActive(): void {
  if (syncing) {
    pushLog("sys", "sync in progress — undo after it finishes");
    return;
  }
  const tab = activeEditable();
  if (tab === null) return;
  const op = tab.session.undo();
  if (op === null) {
    pushLog("sys", "nothing to undo");
    return;
  }
  afterLocalHistory(tab, `undo queued as inverse instruction · ${op.inverse}`);
}

function redoActive(): void {
  if (syncing) {
    pushLog("sys", "sync in progress — redo after it finishes");
    return;
  }
  const tab = activeEditable();
  if (tab === null) return;
  const op = tab.session.redo();
  if (op === null) {
    pushLog("sys", "nothing to redo");
    return;
  }
  afterLocalHistory(tab, `redo queued · ${op.command}`);
}

function afterLocalHistory(tab: EditableTab, message: string): void {
  if (activeTabId === tab.id) renderEditor(true, true);
  renderTabs();
  paintSyncStatus();
  paintCursorStatus();
  pushLog("sys", message);
}

/* ------------------------------------------------------------------- sync */

function takeSyncBatches(): SyncBatch[] {
  const batches: SyncBatch[] = [];
  for (const tab of tabs) {
    if (!isEditable(tab) || tab.session.pending.length === 0) continue;
    const startBaseline = tab.session.baseline;
    const targetDoc = tab.session.doc;
    batches.push({
      tab,
      ops: tab.session.takePending(),
      startBaseline,
      targetDoc,
    });
  }
  return batches;
}

function restoreSyncBatches(
  batches: readonly SyncBatch[],
  failedBatch: number,
  failedOp: number,
): void {
  for (let index = failedBatch; index < batches.length; index += 1) {
    const batch = batches[index]!;
    const start = index === failedBatch ? failedOp : 0;
    const rest = batch.ops.slice(start);
    if (rest.length > 0) batch.tab.session.pending.unshift(...rest);
  }
}

function driftBanner(tab: EditableTab): BannerState {
  return {
    tone: "warn",
    title: `stale_snapshot · ${tab.path}`,
    detail:
      "The file changed in the kernel after this tab was opened, so pending edits were not sent. Reload the file, or retry if it changed back.",
    path: tab.path,
    retry: true,
    reload: true,
  };
}

function conflictBanner(tab: EditableTab, error: unknown): BannerState {
  if (error instanceof ApiError && error.status === 404) {
    return {
      tone: "warn",
      title: `superseded · ${tab.path}`,
      detail:
        "This path is no longer present in the current snapshot. Pending edits were not sent; reload to see the current state.",
      path: tab.path,
      retry: true,
      reload: true,
    };
  }
  return {
    tone: "error",
    title: `Sync failed · ${tab.path}`,
    detail: describe(error),
    path: tab.path,
    retry: true,
    reload: true,
  };
}

function resultBanner(op: HumanOp, result: InstructionResult): BannerState {
  const feedback = result.feedback;
  if (feedback !== null) {
    return {
      tone: "warn",
      title: `${feedback.kind} · ${feedback.path}`,
      detail: `${feedback.detail} base ${shortId(feedback.base_snapshot)} → current ${shortId(
        feedback.current_snapshot,
      )}`,
      path: feedback.path,
      retry: feedback.retryable,
      reload: true,
    };
  }
  const parts = [result.refusal, result.detail, result.reason ?? ""]
    .filter((part) => part !== "")
    .join(" · ");
  return {
    tone: "error",
    title: `${result.status === "denied" ? "Denied" : "Failed"} · ${op.path}`,
    detail: parts === "" ? result.status : parts,
    path: op.path,
    retry: true,
    reload: false,
  };
}

/** Live snapshot id from `GET /v1/health`; null when the kernel is unreachable. */
async function liveCurrentSnapshot(): Promise<string | null> {
  try {
    const response = await fetch("/v1/health", {
      headers: WEB_TOKEN === "" ? {} : { Authorization: `Bearer ${WEB_TOKEN}` },
    });
    if (!response.ok) return null;
    const payload = (await response.json()) as { current?: unknown };
    return typeof payload.current === "string" ? payload.current : null;
  } catch {
    return null;
  }
}

async function syncPending(): Promise<void> {
  if (syncing) return;
  const batches = takeSyncBatches();
  if (batches.length === 0) {
    pushLog("sys", "no pending edits to sync");
    renderTabs();
    paintSyncStatus();
    return;
  }
  if (viewState === null) {
    restoreSyncBatches(batches, 0, 0);
    showBanner({
      tone: "error",
      title: "Cannot sync",
      detail: "The current snapshot is not loaded. Retry the view from Files.",
      path: null,
      retry: false,
      reload: false,
    });
    renderTabs();
    return;
  }

  const currentView = viewState;

  syncing = true;
  banner = null;
  renderBanner();
  renderTabs();
  paintSyncStatus();

  // The cached view can be older than the kernel (another writer, another
  // tab). Ask /v1/health for the live snapshot id before using it as the
  // staleness baseline for pending edits.
  const liveSnapshot = await liveCurrentSnapshot();
  if (liveSnapshot !== null) {
    currentView.current = liveSnapshot;
  }

  let applied = 0;
  let failure: { batch: number; op: number; banner: BannerState } | null = null;

  for (let batchIndex = 0; batchIndex < batches.length; batchIndex += 1) {
    const batch = batches[batchIndex]!;

    // The kernel applies line instructions to its current text. If that text
    // no longer matches the baseline this tab was built from, the local line
    // numbers may be wrong — refuse to send and show the conflict instead.
    let current: string;
    try {
      current = await api.file(currentView.current, batch.tab.path);
    } catch (error) {
      failure = {
        batch: batchIndex,
        op: 0,
        banner: conflictBanner(batch.tab, error),
      };
      break;
    }
    if (current !== batch.startBaseline) {
      failure = { batch: batchIndex, op: 0, banner: driftBanner(batch.tab) };
      break;
    }

    for (let opIndex = 0; opIndex < batch.ops.length; opIndex += 1) {
      const op = batch.ops[opIndex]!;
      let result: InstructionResult;
      try {
        result = await api.submit({ user_id: subject, command: op.command });
      } catch (error) {
        failure = {
          batch: batchIndex,
          op: opIndex,
          banner: {
            tone: "error",
            title: `Sync failed · ${op.path}`,
            detail: describe(error),
            path: op.path,
            retry: true,
            reload: false,
          },
        };
        break;
      }
      if (result.status !== "ok") {
        if (result.snapshot !== "") currentView.current = result.snapshot;
        failure = {
          batch: batchIndex,
          op: opIndex,
          banner: resultBanner(op, result),
        };
        break;
      }
      applied += 1;
      currentView.current = result.snapshot;
      batch.tab.snapshot = result.snapshot;
      pushLog("sys", `ok · ${op.command}`);
    }
    if (failure !== null) break;
    batch.tab.session.markSynced(batch.targetDoc);
  }

  if (failure !== null) {
    const batch = batches[failure.batch]!;
    // Ops before the failure did land; move the synced point to exactly that
    // prefix so the retry does not try to re-apply them.
    const baseline = batch.ops
      .slice(0, failure.op)
      .reduce((doc, op) => op.apply(doc), batch.startBaseline);
    batch.tab.session.markSynced(baseline);
    restoreSyncBatches(batches, failure.batch, failure.op);
    syncing = false;
    showBanner(failure.banner);
    pushLog("err", `${failure.banner.title} — ${failure.banner.detail}`);
    await reloadView();
    renderTabs();
    renderStatus();
    return;
  }

  syncing = false;
  banner = null;
  await reloadView();
  renderBanner();
  renderTabs();
  renderStatus();
  if (applied > 0) {
    pushLog(
      "sys",
      `synced ${applied} instruction${applied === 1 ? "" : "s"} · snapshot ${shortId(
        currentView.current,
      )}`,
    );
  }
}

async function reloadPath(path: string): Promise<void> {
  const tab = tabs.find(
    (item): item is EditableTab =>
      item.kind === "file" && !item.readOnly && item.path === path,
  );
  if (tab === undefined || viewState === null) return;
  const snapshot = viewState.current;
  const pending = tab.session.pending.length;
  if (
    pending > 0 &&
    !window.confirm(
      `Discard ${pending} pending edit${pending === 1 ? "" : "s"} in ${path} and reload from the current snapshot?`,
    )
  ) {
    return;
  }
  try {
    const text = await api.file(snapshot, path);
    tab.session = new EditSession(path, text);
    tab.snapshot = snapshot;
    tab.scrollTop = 0;
    tab.dirtyUi = false;
    banner = null;
    if (activeTabId === tab.id) {
      renderedTabId = null;
      renderEditor(true);
    }
    renderBanner();
    renderTabs();
    renderStatus();
    pushLog("sys", `reloaded ${path} · snapshot ${shortId(snapshot)}`);
  } catch (error) {
    showBanner({
      tone: "error",
      title: `Reload failed · ${path}`,
      detail: describe(error),
      path,
      retry: false,
      reload: false,
    });
    pushLog("err", `reload ${path}: ${describe(error)}`);
  }
}

/* -------------------------------------------------------------- view / load */

async function reloadView(): Promise<void> {
  try {
    const state = await api.view(20);
    viewState = state;
    viewError = null;
    // `view.paths` is the frozen scope (path prefixes). The file list for the
    // Files panel is the current snapshot's visible paths; that is what a
    // reader/editor can open.
    const currentSnapshot = state.snapshots.find(
      (snapshot) => snapshot.snapshot_id === state.current,
    );
    files = (currentSnapshot?.paths ?? []).slice().sort((a, b) => a.localeCompare(b));
    tasks = state.tasks;
    if (
      treeFocusPath !== null &&
      !files.includes(treeFocusPath)
    ) {
      treeFocusPath = null;
    }
    renderTop();
    renderSidebar();
    renderTabs();
    renderStatus();
    if (activeTab()?.kind === "snapshot") renderEditor(true);
    if (tabs.length === 0) renderEditor();
    paintTreeActive();
  } catch (error) {
    viewError = describe(error);
    if (!(error instanceof ApiError)) {
      online = false;
      healthChecked = true;
    }
    renderTop();
    renderSidebar();
    renderStatus();
    pushLog("err", `view: ${viewError}`);
  }
}

async function loadMe(): Promise<void> {
  try {
    const me: Me = await api.me();
    subject = me.subject;
    renderStatus();
  } catch {
    /* The header fallback stays human:web; the server still decides the subject. */
  }
}

async function checkHealth(): Promise<void> {
  if (healthBusy) return;
  healthBusy = true;
  const wasChecked = healthChecked;
  const wasOnline = online;
  try {
    const response = await fetch("/v1/health", {
      headers: WEB_TOKEN === "" ? {} : { Authorization: `Bearer ${WEB_TOKEN}` },
    });
    online = response.ok;
  } catch {
    online = false;
  } finally {
    healthBusy = false;
    healthChecked = true;
    if (!wasChecked || wasOnline !== online) renderTop();
    paintSyncStatus();
  }
}

/* ---------------------------------------------------------------- sidebar */

function activatePanel(panel: Panel): void {
  const same = activePanel === panel && sidebarOpen;
  if (same) {
    sidebarOpen = false;
    renderShell();
    return;
  }
  activePanel = panel;
  sidebarOpen = true;
  renderShell();
  renderSidebar();
  if (panel === "search") focusSearchInput();
}

function toggleSidebar(): void {
  sidebarOpen = !sidebarOpen;
  renderShell();
  if (sidebarOpen) renderSidebar();
}

async function runSearch(): Promise<void> {
  const input = document.querySelector<HTMLInputElement>("#search-input");
  const query = (input?.value ?? searchQuery).trim();
  searchQuery = query;
  searchRequest += 1;
  const request = searchRequest;
  if (query === "") {
    searchState = "idle";
    searchHits = [];
    searchError = null;
    renderSidebar();
    focusSearchInput();
    return;
  }
  searchState = "loading";
  searchError = null;
  renderSidebar();
  try {
    const result = await api.search(query, SEARCH_LIMIT);
    if (request !== searchRequest) return;
    searchHits = result.hits;
    searchState = "done";
  } catch (error) {
    if (request !== searchRequest) return;
    searchHits = [];
    searchError = describe(error);
    searchState = "error";
  }
  renderSidebar();
}

/* ------------------------------------------------------------------ dialog */

function pushLog(kind: "sys" | "you" | "sel" | "err", text: string): void {
  const row = document.createElement("div");
  row.className = `msg ${kind}`;
  const label = document.createElement("span");
  label.className = "msg-kind";
  label.textContent =
    kind === "sys" ? "log" : kind === "you" ? "you" : kind === "sel" ? "selection" : "error";
  const body = document.createElement("span");
  body.className = "msg-text";
  body.textContent = text;
  row.append(label, body);
  logEl.append(row);
  while (logEl.children.length > 200) {
    logEl.firstElementChild?.remove();
  }
  logEl.scrollTop = logEl.scrollHeight;
}

function sendDialog(): void {
  const text = dialogInputEl.value.trim();
  if (text === "") return;
  pushLog("you", text);
  dialogInputEl.value = "";
  dialogInputEl.focus();
}

function sendSelectionChat(): void {
  const prompt = selPromptEl.value.trim();
  if (prompt === "" || selectionQuote === "") return;
  pushLog("sel", `${prompt}\n> ${selectionQuote.slice(0, 400)}`);
  selPromptEl.value = "";
}

/* ------------------------------------------------------------------ events */

function bindEvents(): void {
  root!.addEventListener("click", (event) => {
    const target = event.target as HTMLElement | null;
    if (target !== null && target.closest("#inbox") !== null) {
      inboxOpen = !inboxOpen;
      renderTop();
    }
  });

  activityEl.addEventListener("click", (event) => {
    const target = event.target as HTMLElement | null;
    const panel = target?.closest<HTMLElement>("[data-panel]")?.dataset.panel;
    if (panel === "files" || panel === "search" || panel === "history") {
      activatePanel(panel);
    }
  });

  need("#side-collapse").addEventListener("click", () => toggleSidebar());

  tabsEl.addEventListener("click", (event) => {
    const target = event.target as HTMLElement | null;
    if (target === null) return;
    const close = target.closest<HTMLElement>("[data-close-tab]");
    if (close !== null) {
      event.stopPropagation();
      closeTab(close.dataset.closeTab ?? "");
      return;
    }
    const action = target.closest<HTMLElement>("[data-action]")?.dataset.action;
    if (action === "undo") {
      undoActive();
      return;
    }
    if (action === "redo") {
      redoActive();
      return;
    }
    if (action === "sync") {
      void syncPending();
      return;
    }
    const tab = target.closest<HTMLElement>("[data-tab-id]");
    if (tab !== null) activateTab(tab.dataset.tabId ?? "", true);
  });

  tabsEl.addEventListener("wheel", (event) => {
    const strip = tabsEl.querySelector<HTMLElement>(".tab-strip");
    if (strip === null || event.deltaY === 0 || strip.scrollWidth <= strip.clientWidth) {
      return;
    }
    event.preventDefault();
    strip.scrollLeft += event.deltaY;
  }, { passive: false });

  tabsEl.addEventListener("keydown", (event) => {
    const target = event.target as HTMLElement | null;
    const tabEl = target?.closest<HTMLElement>(".tab");
    if (tabEl === null || tabEl === undefined) return;
    const index = tabs.findIndex((tab) => tab.id === tabEl.dataset.tabId);
    if (index < 0) return;
    let next = -1;
    if (event.key === "ArrowRight") next = Math.min(tabs.length - 1, index + 1);
    else if (event.key === "ArrowLeft") next = Math.max(0, index - 1);
    else if (event.key === "Home") next = 0;
    else if (event.key === "End") next = tabs.length - 1;
    if (next < 0 || next === index) return;
    event.preventDefault();
    const tab = tabs[next]!;
    activateTab(tab.id, false);
    for (const node of tabsEl.querySelectorAll<HTMLElement>(".tab")) {
      if (node.dataset.tabId === tab.id) node.focus();
    }
  });

  bannerEl.addEventListener("click", (event) => {
    const action = (event.target as HTMLElement | null)?.closest<HTMLElement>(
      "[data-banner]",
    )?.dataset.banner;
    if (action === "dismiss") {
      banner = null;
      renderBanner();
    } else if (action === "retry") {
      void syncPending();
    } else if (action === "reload" && banner?.path) {
      void reloadPath(banner.path);
    }
  });

  editorEl.addEventListener("input", () => {
    const tab = activeEditable();
    if (tab === null) return;
    tab.session.noteChange(editorEl.value);
    updateLineNumbers();
    const dirty = tabIsDirty(tab);
    if (dirty !== tab.dirtyUi) {
      tab.dirtyUi = dirty;
      renderTabs();
    }
    paintSyncStatus();
    paintCursorStatus();
    syncSelectionChat();
  });
  editorEl.addEventListener("scroll", () => {
    syncGutter();
    saveActiveScroll();
  });
  for (const type of ["keyup", "mouseup", "click", "select"] as const) {
    editorEl.addEventListener(type, () => {
      paintCursorStatus();
      syncSelectionChat();
    });
  }
  editorEl.addEventListener("focus", () => syncSelectionChat());

  sideBodyEl.addEventListener("click", (event) => {
    const target = event.target as HTMLElement | null;
    if (target === null) return;
    const row = target.closest<HTMLElement>(".tree-row");
    if (row !== null) {
      const path = row.dataset.path ?? "";
      const kind = row.dataset.kind;
      treeFocusPath = path;
      document.querySelector<HTMLElement>("#file-tree")?.focus();
      paintTreeState();
      if (kind === "dir") toggleDir(path);
      else void openFileFromFiles(path);
      return;
    }
    const openFile = target.closest<HTMLElement>("[data-open-file]");
    if (openFile !== null) {
      void openReadOnly(
        openFile.dataset.snapshot ?? "",
        openFile.dataset.path ?? "",
      );
      return;
    }
    const snapshotOpen = target.closest<HTMLElement>("[data-snapshot-open]");
    if (snapshotOpen !== null) {
      openSnapshotTab(snapshotOpen.dataset.snapshotOpen ?? "");
      return;
    }
    if (target.closest("[data-refresh-view]") !== null) {
      void reloadView();
    }
  });

  sideBodyEl.addEventListener("submit", (event) => {
    const target = event.target as HTMLElement | null;
    if (target !== null && target.closest("#search-form") !== null) {
      event.preventDefault();
      void runSearch();
    }
  });

  sideBodyEl.addEventListener("keydown", (event) => {
    if (event.target instanceof HTMLElement && event.target.id === "file-tree") {
      onTreeKeydown(event);
    }
  });

  sideBodyEl.addEventListener("focusin", (event) => {
    if (
      activePanel === "files" &&
      (event.target as HTMLElement | null)?.id === "file-tree" &&
      treeFocusPath === null &&
      treeRows.length > 0
    ) {
      setTreeFocus(treeRows[0]!.node.path);
    }
  });

  readerEl.addEventListener("click", (event) => {
    const target = event.target as HTMLElement | null;
    const openFile = target?.closest<HTMLElement>("[data-open-file]");
    if (openFile !== null && openFile !== undefined) {
      void openReadOnly(
        openFile.dataset.snapshot ?? "",
        openFile.dataset.path ?? "",
      );
    }
  });

  need("#dialog-send").addEventListener("click", sendDialog);
  dialogInputEl.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
      event.preventDefault();
      sendDialog();
    }
  });
  need("#sel-send").addEventListener("click", sendSelectionChat);
  selPromptEl.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
      event.preventDefault();
      sendSelectionChat();
    }
  });

  topEl.addEventListener("keydown", (event) => {
    const target = event.target as HTMLElement | null;
    if (
      (event.key === "Enter" || event.key === " ") &&
      target !== null &&
      target.closest("#inbox") !== null
    ) {
      event.preventDefault();
      inboxOpen = !inboxOpen;
      renderTop();
    }
  });

  window.addEventListener("keydown", (event) => {
    const mod = event.ctrlKey || event.metaKey;
    if (!mod) return;
    const key = event.key.toLowerCase();
    if (key === "s") {
      event.preventDefault();
      void syncPending();
      return;
    }
    if (key === "b") {
      event.preventDefault();
      toggleSidebar();
      return;
    }
    if (key === "z") {
      const target = event.target as HTMLElement | null;
      const otherField =
        target instanceof HTMLInputElement ||
        (target instanceof HTMLTextAreaElement && target.id !== "editor");
      if (otherField) return;
      event.preventDefault();
      if (event.shiftKey) redoActive();
      else undoActive();
    }
  });

  const narrow = window.matchMedia("(max-width: 900px)");
  if (narrow.matches) sidebarOpen = false;
  narrow.addEventListener("change", (event) => {
    if (event.matches) {
      sidebarOpen = false;
      renderShell();
    }
  });

  window.setInterval(() => void checkHealth(), HEALTH_POLL_MS);
}

/* -------------------------------------------------------------------- boot */

async function boot(): Promise<void> {
  renderTop();
  renderSidebar();
  renderTabs();
  renderEditor();
  renderStatus();

  await Promise.allSettled([reloadView(), loadMe(), checkHealth()]);
  renderTop();
  renderSidebar();
  renderTabs();
  renderEditor();
  renderStatus();

  if (viewState !== null && tabs.length === 0 && files.length > 0) {
    await openFileFromFiles(files[0]!);
  }
  if (viewState !== null) {
    pushLog(
      "sys",
      `snapshot ${shortId(viewState.current)} · ${files.length} file${
        files.length === 1 ? "" : "s"
      } · ${viewState.snapshots.length} snapshot${
        viewState.snapshots.length === 1 ? "" : "s"
      }`,
    );
  }
  pushLog("sys", "Local dialog only — this build has no model backend.");
}

renderActivity();
bindEvents();
renderShell();
void boot();
