import { Api, ApiError } from "../api.js";
import { EditSession } from "./humanEdit.js";

const USER_ID = "human:web";
const api = new Api();
const root = document.querySelector("#root");
if (root === null) throw new Error("root missing");

let viewFiles: string[] = [];
let currentPath: string | null = null;
let session: EditSession | null = null;
let snapshotId: string | null = null;
let busy = false;
let inboxOpen = false;
let statusText = "Connecting…";
let logLines: string[] = [];
let selectionQuote = "";

function esc(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function log(msg: string, err = false): void {
  logLines = [`${err ? "!" : "·"} ${msg}`, ...logLines].slice(0, 80);
  paint();
}

function paint(): void {
  const pending = session?.pending.length ?? 0;
  const canUndo = (session?.undoStack.length ?? 0) > 0;
  const canRedo = (session?.redoStack.length ?? 0) > 0;
  root!.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    <nav class="faces">
      <a class="on" href="/edit">Edit</a>
      <a href="/preview">Brief</a>
      <a href="/" title="Ops workbench">Assay</a>
    </nav>
    <div class="inbox" id="inbox">${inboxOpen ? "Human tasks ▾" : "Human tasks ▸"}
      ${inboxOpen ? `<ul><li>No assigned human tasks yet.</li></ul>` : ""}
    </div>
    <div class="spacer"></div>
    <div class="status" id="status">${esc(statusText)}${pending ? ` · ${pending} pending` : ""}</div>
  </header>
  <div class="shell">
    <aside class="files">
      <h2>Files</h2>
      <div class="file-list">
        ${viewFiles.map((p) => `<button class="file${p === currentPath ? " on" : ""}" data-path="${esc(p)}">${esc(p)}</button>`).join("") || `<div style="padding:8px;color:#6a756e">No files in current snapshot.</div>`}
      </div>
    </aside>
    <section class="editor-col">
      <div class="editor-bar">
        <span class="path">${esc(currentPath ?? "(no file)")}</span>
        <div class="actions">
          <button type="button" id="undo" ${canUndo && !busy ? "" : "disabled"}>Undo</button>
          <button type="button" id="redo" ${canRedo && !busy ? "" : "disabled"}>Redo</button>
          <button type="button" class="primary" id="sync" ${session && pending && !busy ? "" : "disabled"}>Sync (${pending})</button>
        </div>
      </div>
      <textarea id="editor" spellcheck="false" ${currentPath ? "" : "disabled"}>${esc(session?.doc ?? "")}</textarea>
      <div class="selchat${selectionQuote ? " show" : ""}" id="selchat">
        <div class="quote">${esc(selectionQuote)}</div>
        <textarea id="sel-prompt" placeholder="Ask about this selection…"></textarea>
        <button type="button" id="sel-send">Send</button>
      </div>
    </section>
    <aside class="dialog">
      <h2>Dialog</h2>
      <div class="log" id="log">${logLines.map((l) => `<div class="${l.startsWith("!") ? "err" : ""}">${esc(l)}</div>`).join("")}</div>
      <div class="compose">
        <textarea id="dialog-input" placeholder="Brief note / ask (local stub)…"></textarea>
        <button type="button" id="dialog-send">Send</button>
      </div>
    </aside>
  </div>`;
  bind();
}

function bind(): void {
  document.querySelector("#inbox")?.addEventListener("click", () => {
    inboxOpen = !inboxOpen;
    paint();
  });
  for (const btn of document.querySelectorAll<HTMLButtonElement>(".file[data-path]")) {
    btn.addEventListener("click", () => void openFile(btn.dataset.path!));
  }
  const editor = document.querySelector<HTMLTextAreaElement>("#editor");
  if (editor !== null && session !== null) {
    editor.addEventListener("input", () => {
      if (session === null || busy) return;
      const op = session.noteChange(editor.value);
      if (op !== null) {
        statusText = `Local ${op.kind}`;
        paintKeepCaret(editor);
      }
    });
    editor.addEventListener("mouseup", () => updateSelection(editor));
    editor.addEventListener("keyup", () => updateSelection(editor));
  }
  document.querySelector("#undo")?.addEventListener("click", () => {
    if (!session) return;
    session.undo();
    statusText = "Undo (inverse queued)";
    paint();
  });
  document.querySelector("#redo")?.addEventListener("click", () => {
    if (!session) return;
    session.redo();
    statusText = "Redo queued";
    paint();
  });
  document.querySelector("#sync")?.addEventListener("click", () => void syncPending());
  document.querySelector("#dialog-send")?.addEventListener("click", () => {
    const box = document.querySelector<HTMLTextAreaElement>("#dialog-input");
    const text = box?.value.trim() ?? "";
    if (!text) return;
    log(`you: ${text}`);
    if (box) box.value = "";
  });
  document.querySelector("#sel-send")?.addEventListener("click", () => {
    const box = document.querySelector<HTMLTextAreaElement>("#sel-prompt");
    const text = box?.value.trim() ?? "";
    if (!text || !selectionQuote) return;
    log(`sel: ${text}\n> ${selectionQuote.slice(0, 120)}`);
    if (box) box.value = "";
  });
}

function paintKeepCaret(editor: HTMLTextAreaElement): void {
  const start = editor.selectionStart;
  const end = editor.selectionEnd;
  paint();
  const next = document.querySelector<HTMLTextAreaElement>("#editor");
  if (next) {
    next.focus();
    next.setSelectionRange(start, end);
  }
}

function updateSelection(editor: HTMLTextAreaElement): void {
  const start = editor.selectionStart;
  const end = editor.selectionEnd;
  selectionQuote = start === end ? "" : editor.value.slice(start, end);
  const chat = document.querySelector("#selchat");
  const quote = document.querySelector(".selchat .quote");
  if (chat && quote) {
    chat.classList.toggle("show", selectionQuote.length > 0);
    quote.textContent = selectionQuote;
  }
}

async function refreshView(): Promise<void> {
  const view = await api.view(20);
  snapshotId = view.current;
  const snap = view.snapshots.find((s) => s.snapshot_id === view.current);
  viewFiles = (snap?.versions.map((v) => v.path) ?? snap?.paths ?? [])
    .slice()
    .sort();
  statusText = `Snapshot ${view.current.slice(0, 10)}…`;
}

async function openFile(path: string): Promise<void> {
  if (session && session.pending.length > 0) {
    const ok = window.confirm("Pending edits are not synced. Discard local pending and open?");
    if (!ok) return;
  }
  if (snapshotId === null) await refreshView();
  if (snapshotId === null) {
    log("No current snapshot", true);
    return;
  }
  try {
    const text = await api.file(snapshotId, path);
    currentPath = path;
    session = new EditSession(path, text);
    selectionQuote = "";
    log(`opened ${path}`);
    paint();
  } catch (error) {
    log(error instanceof ApiError ? error.message : String(error), true);
    paint();
  }
}

async function syncPending(): Promise<void> {
  if (!session || busy) return;
  const batch = session.takePending();
  if (batch.length === 0) return;
  busy = true;
  statusText = `Syncing ${batch.length}…`;
  paint();
  try {
    for (const op of batch) {
      const result = await api.submit({ user_id: USER_ID, command: op.command });
      if (result.status === "ok") {
        log(`ok: ${op.command}`);
      } else {
        log(`${result.status}: ${op.command}\n${result.reason ?? result.detail}`, true);
        throw new Error(`sync stopped at ${result.status}`);
      }
    }
    session.markSynced();
    await refreshView();
    statusText = "Synced";
  } catch (error) {
    log(error instanceof ApiError ? `${error.code}: ${error.message}` : String(error), true);
    // put back pending so user can retry
    session.pending.unshift(...batch);
    statusText = "Sync failed";
  } finally {
    busy = false;
    paint();
  }
}

async function boot(): Promise<void> {
  paint();
  try {
    await refreshView();
    paint();
    if (viewFiles[0]) await openFile(viewFiles[0]);
  } catch (error) {
    statusText = "Offline";
    log(error instanceof ApiError ? error.message : String(error), true);
    paint();
  }
}

void boot();
