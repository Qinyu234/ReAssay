/**
 * HTML markup for the Edit face regions. Every value that comes from the
 * kernel (paths, snippets, snapshot ids, task names, error text) goes through
 * `esc`; the only trusted strings are the local icon markup and class names.
 *
 * These renderers are pure: state in, HTML string out. `main.ts` owns the
 * events and the mutable state.
 */

import { esc } from "../chrome.js";
import type { SearchHit, SnapshotRow } from "../types.js";
import { icons } from "./icons.js";
import {
  buildFileTree,
  flattenTree,
  type FlatRow,
} from "./tree.js";

export interface TabItem {
  id: string;
  title: string;
  tooltip: string;
  readOnly: boolean;
  dirty: boolean;
  kind: "file" | "snapshot";
}

export interface BannerState {
  tone: "warn" | "error";
  title: string;
  detail: string;
  path: string | null;
  retry: boolean;
  reload: boolean;
}

export interface StatusInput {
  syncLabel: string;
  syncTone: "ok" | "warn" | "busy" | "off";
  readOnlyLabel: string | null;
  line: number | null;
  col: number | null;
  subject: string;
}

export type SearchState = "idle" | "loading" | "done" | "error";

export interface FilesPanelInput {
  files: readonly string[];
  collapsed: ReadonlySet<string>;
  activePath: string | null;
  focusPath: string | null;
  viewError: string | null;
  loaded: boolean;
}

export interface FilesPanel {
  html: string;
  rows: FlatRow[];
}

export function shortId(value: string): string {
  return value.length > 10 ? `${value.slice(0, 10)}…` : value;
}

/** Kernel timestamps are Unix seconds; keep the repo's UTC display style. */
export function when(seconds: number | null): string {
  if (seconds === null) return "—";
  return new Date(seconds * 1000).toISOString().replace("T", " ").slice(0, 16);
}

function emptyState(text: string): string {
  return `<p class="empty-state">${text}</p>`;
}

function errorState(text: string): string {
  return `<div class="empty-state error">
    <p>${text}</p>
    <button type="button" class="small" data-refresh-view>Retry</button>
  </div>`;
}

export function filesPanel(input: FilesPanelInput): FilesPanel {
  if (!input.loaded) {
    return { html: emptyState("Loading snapshot…"), rows: [] };
  }
  if (input.viewError !== null && input.files.length === 0) {
    return {
      html: errorState(`Could not load the snapshot view: ${esc(input.viewError)}`),
      rows: [],
    };
  }
  if (input.files.length === 0) {
    return {
      html: emptyState("No files in this snapshot."),
      rows: [],
    };
  }

  const roots = buildFileTree(input.files);
  const rows = flattenTree(roots, input.collapsed);
  const focusIndex = rows.findIndex((row) => row.node.path === input.focusPath);
  const activeDescendant =
    focusIndex >= 0 ? ` aria-activedescendant="tree-row-${focusIndex}"` : "";

  const html = `<div class="tree" id="file-tree" role="tree"
      aria-label="Files in this snapshot" tabindex="0"${activeDescendant}>
    ${rows
      .map((row, index) => {
        const node = row.node;
        const active = node.path === input.activePath;
        const focused = node.path === input.focusPath;
        const isDir = node.kind === "dir";
        const indent = 8 + row.depth * 12;
        const expanded = isDir ? ` aria-expanded="${row.expanded}"` : "";
        const twistie = isDir ? (row.expanded ? "▾" : "▸") : "";
        const icon = isDir
          ? row.expanded
            ? icons.folderOpen
            : icons.folder
          : icons.file;
        return `<div class="tree-row ${node.kind}${active ? " active" : ""}${
          focused ? " focused" : ""
        }" id="tree-row-${index}" role="treeitem" data-path="${esc(
          node.path,
        )}" data-kind="${node.kind}" aria-level="${row.depth + 1}" aria-selected="${active}"${expanded}
          style="padding-left:${indent}px">
          <span class="twistie" aria-hidden="true">${twistie}</span>
          <span class="tree-icon" aria-hidden="true">${icon}</span>
          <span class="tree-name">${esc(node.name)}</span>
        </div>`;
      })
      .join("")}
  </div>`;

  return { html, rows };
}

export interface SearchPanelInput {
  query: string;
  state: SearchState;
  hits: readonly SearchHit[];
  error: string | null;
}

export function searchPanel(input: SearchPanelInput): string {
  const head = `<form class="search-form" id="search-form" role="search">
      <input id="search-input" name="q" type="search" autocomplete="off" spellcheck="false"
             aria-label="Search stored versions" placeholder="Search every stored version…"
             value="${esc(input.query)}">
      <button type="submit" class="small">Search</button>
    </form>
    <p class="panel-hint">Matches every stored version, not just the open file. A hit opens
    its file read-only at that snapshot.</p>`;

  let body: string;
  if (input.state === "idle") {
    body = emptyState(
      "Type a word and press Enter to search every stored version.",
    );
  } else if (input.state === "loading") {
    body = emptyState("Searching…");
  } else if (input.state === "error") {
    body = emptyState(`Search failed: ${esc(input.error ?? "unknown error")}`);
  } else if (input.hits.length === 0) {
    body = emptyState("No search hits.");
  } else {
    body = `<div class="hit-list">${input.hits
      .map(
        (hit) => `<button type="button" class="hit" data-open-file
          data-snapshot="${esc(hit.snapshot)}" data-path="${esc(hit.path)}"
          title="Open ${esc(hit.path)} at ${esc(shortId(hit.snapshot))} (read-only)">
          <span class="hit-path">${esc(hit.path)}</span>
          <span class="hit-meta">tick ${hit.tick} · ${esc(shortId(hit.snapshot))}</span>
          <span class="hit-snippet">${esc(hit.snippet.slice(0, 180))}</span>
        </button>`,
      )
      .join("")}</div>`;
  }
  return head + body;
}

export interface HistoryPanelInput {
  snapshots: readonly SnapshotRow[];
  current: string | null;
  loaded: boolean;
  error: string | null;
}

export function historyPanel(input: HistoryPanelInput): string {
  if (!input.loaded) {
    if (input.error !== null) {
      return errorState(`Could not load history: ${esc(input.error)}`);
    }
    return emptyState("Loading history…");
  }
  if (input.snapshots.length === 0) {
    return emptyState("No history yet. Snapshots appear here after the first write.");
  }
  const ordered = [...input.snapshots].sort((a, b) => b.ordinal - a.ordinal);
  return `<div class="hist-list">${ordered
    .map((snapshot) => {
      const isCurrent = snapshot.snapshot_id === input.current;
      const files = snapshot.paths.length;
      const changes = snapshot.changes.length;
      return `<div class="hist-row${isCurrent ? " current" : ""}">
        <div class="hist-main">
          <div class="hist-line">
            <span class="hist-ord">#${snapshot.ordinal}</span>
            <code class="hist-id">${esc(shortId(snapshot.snapshot_id))}</code>
            ${isCurrent ? `<span class="badge-current">current</span>` : ""}
          </div>
          <div class="hist-meta">${when(snapshot.at)} · ${files} file${
            files === 1 ? "" : "s"
          } · ${changes} change${changes === 1 ? "" : "s"}</div>
        </div>
        <button type="button" class="small" data-snapshot-open="${esc(
          snapshot.snapshot_id,
        )}">Open snapshot</button>
      </div>`;
    })
    .join("")}</div>`;
}

export interface TabStripInput {
  tabs: readonly TabItem[];
  activeId: string | null;
  canUndo: boolean;
  canRedo: boolean;
  pending: number;
  syncing: boolean;
}

export function tabsMarkup(input: TabStripInput): string {
  const tabs = input.tabs
    .map((tab) => {
      const active = tab.id === input.activeId;
      const icon = tab.kind === "snapshot" ? icons.history : icons.file;
      const dirty = tab.dirty
        ? `<span class="tab-dirty" aria-label="Unsaved changes" title="Unsaved changes">●</span>`
        : "";
      const readOnly = tab.readOnly
        ? `<span class="tab-ro" title="Read-only">RO</span>`
        : "";
      return `<div class="tab${active ? " active" : ""}" role="tab"
        aria-selected="${active}" tabindex="${active ? "0" : "-1"}"
        data-tab-id="${esc(tab.id)}" title="${esc(tab.tooltip)}">
        <span class="tab-icon" aria-hidden="true">${icon}</span>
        <span class="tab-name">${esc(tab.title)}</span>
        ${readOnly}${dirty}
        <button type="button" class="tab-close" data-close-tab="${esc(
          tab.id,
        )}" aria-label="Close ${esc(tab.title)}" title="Close">×</button>
      </div>`;
    })
    .join("");

  return `<div class="tab-strip" role="tablist" aria-label="Open editors">
      ${input.tabs.length === 0 ? `<span class="tab-placeholder">No open editors</span>` : tabs}
    </div>
    <div class="editor-actions">
      <button type="button" data-action="undo" title="Undo (Ctrl+Z)"
        ${input.canUndo && !input.syncing ? "" : "disabled"}>Undo</button>
      <button type="button" data-action="redo" title="Redo (Ctrl+Shift+Z)"
        ${input.canRedo && !input.syncing ? "" : "disabled"}>Redo</button>
      <button type="button" class="primary" data-action="sync"
        title="Sync pending edits (Ctrl+S)"
        ${input.pending > 0 && !input.syncing ? "" : "disabled"}>Sync (${input.pending})</button>
    </div>`;
}

export function bannerMarkup(banner: BannerState): string {
  const actions = [
    banner.retry
      ? `<button type="button" class="primary" data-banner="retry">Retry</button>`
      : "",
    banner.reload
      ? `<button type="button" data-banner="reload">Reload file</button>`
      : "",
    `<button type="button" data-banner="dismiss">Dismiss</button>`,
  ]
    .filter((item) => item !== "")
    .join("");
  return `<div class="banner-text">
      <strong>${esc(banner.title)}</strong>
      <span>${esc(banner.detail)}</span>
    </div>
    <div class="banner-actions">${actions}</div>`;
}

export function snapshotReaderMarkup(
  snapshot: SnapshotRow | null,
  snapshotId: string,
): string {
  if (snapshot === null) {
    return `<div class="reader">
      <h2>Snapshot <code>${esc(shortId(snapshotId))}</code></h2>
      <p class="empty-state">This snapshot is not in the current view. Refresh the view and try again.</p>
    </div>`;
  }

  const changes =
    snapshot.changes.length === 0
      ? emptyState("No changes in this snapshot.")
      : `<div class="change-list">${snapshot.changes
          .map((change) => {
            const kind = `<span class="change-kind ${change.kind}">${change.kind}</span>`;
            if (change.kind === "removed") {
              return `<div class="change-row removed" title="Removed in this snapshot">
                ${kind}<span class="change-path">${esc(change.path)}</span>
              </div>`;
            }
            return `<button type="button" class="change-row as-button" data-open-file
              data-snapshot="${esc(snapshot.snapshot_id)}" data-path="${esc(change.path)}"
              title="Open ${esc(change.path)} at this snapshot (read-only)">
              ${kind}<span class="change-path">${esc(change.path)}</span>
            </button>`;
          })
          .join("")}</div>`;

  const files =
    snapshot.paths.length === 0
      ? emptyState("No files at this snapshot.")
      : `<div class="snap-files">${snapshot.paths
          .map(
            (path) => `<button type="button" class="snap-file" data-open-file
              data-snapshot="${esc(snapshot.snapshot_id)}" data-path="${esc(path)}"
              title="Open ${esc(path)} at this snapshot (read-only)">
              <span class="tree-icon" aria-hidden="true">${icons.file}</span>
              <span class="tree-name">${esc(path)}</span>
            </button>`,
          )
          .join("")}</div>`;

  return `<div class="reader">
    <header class="reader-head">
      <h2>Snapshot <code>${esc(shortId(snapshot.snapshot_id))}</code></h2>
      <div class="reader-meta">
        <span>ordinal ${snapshot.ordinal}</span>
        <span>${when(snapshot.at)}</span>
        <span>parent <code>${snapshot.parent === null ? "—" : esc(shortId(snapshot.parent))}</code></span>
        <span class="reader-ro">read-only</span>
      </div>
      <p class="reader-note">History is read-only. Open a file to see it as it was at this
      snapshot; editing happens on the current snapshot.</p>
    </header>
    <div class="reader-panels">
      <section class="reader-panel">
        <h3>Changed in this snapshot <span class="count">${snapshot.changes.length}</span></h3>
        ${changes}
      </section>
      <section class="reader-panel">
        <h3>Files at this snapshot <span class="count">${snapshot.paths.length}</span></h3>
        ${files}
      </section>
    </div>
  </div>`;
}

export function editorEmptyMarkup(hasFiles: boolean, viewError: string | null): string {
  if (viewError !== null && !hasFiles) {
    return `<h2>Snapshot unavailable</h2>
      <p>The kernel view could not be loaded. Use Retry in the Files panel.</p>`;
  }
  if (!hasFiles) {
    return `<h2>No file open</h2>
      <p>This snapshot has no files to edit.</p>`;
  }
  return `<h2>No file open</h2>
    <p>Choose a file from <strong>Files</strong>, or open a hit from <strong>Search</strong>.</p>`;
}

export function statusMarkup(input: StatusInput): string {
  const cursor =
    input.line === null || input.col === null
      ? "Ln —, Col —"
      : `Ln ${input.line}, Col ${input.col}`;
  const readOnly =
    input.readOnlyLabel === null
      ? ""
      : `<span class="sb-item sb-ro">${esc(input.readOnlyLabel)}</span>`;
  return `<div class="sb-left">
      <span class="sb-item sb-sync ${input.syncTone}"><span class="sb-dot"></span>${esc(
        input.syncLabel,
      )}</span>
      ${readOnly}
    </div>
    <div class="sb-right">
      <span class="sb-item" id="sb-cursor">${cursor}</span>
      <span class="sb-item">UTF-8</span>
      <span class="sb-item subject" title="Requests are submitted as this token subject">${esc(
        input.subject,
      )}</span>
    </div>`;
}
