// src/api.ts
var token = document.querySelector('meta[name="reassay-token"]')?.content ?? "";
var ApiError = class extends Error {
  constructor(status, code, message) {
    super(message);
    this.status = status;
    this.code = code;
  }
  status;
  code;
};
async function errorOf(response) {
  let code = "http_error";
  let message = `${response.status} ${response.statusText}`;
  try {
    const payload = await response.json();
    code = payload.error?.code ?? code;
    message = payload.error?.message ?? message;
  } catch {
  }
  return new ApiError(response.status, code, message);
}
async function request(path, init = {}) {
  const headers = new Headers(init.headers);
  headers.set("Authorization", `Bearer ${token}`);
  if (init.body !== void 0) headers.set("Content-Type", "application/json");
  const response = await fetch(path, { ...init, headers });
  if (!response.ok) throw await errorOf(response);
  return await response.json();
}
function encodePath(path) {
  return path.split("/").filter((segment) => segment !== "").map(encodeURIComponent).join("/");
}
var Api = class {
  view(facts = 50) {
    return request(`/v1/view?facts=${facts}`);
  }
  /** **唯一一条写入入口**：`{ user_id, command }` 进，一条结果出。 */
  submit(order) {
    return request("/v1/commands", {
      method: "POST",
      body: JSON.stringify(order)
    });
  }
  checkpoint(message = "web") {
    return request("/v1/checkpoints", {
      method: "POST",
      body: JSON.stringify({ message })
    });
  }
  createTask(name) {
    return request("/v1/tasks", {
      method: "POST",
      body: JSON.stringify({ name })
    });
  }
  task(taskId) {
    return request(`/v1/tasks/${encodeURIComponent(taskId)}`);
  }
  async execution(executionId) {
    const payload = await request(
      `/v1/executions/${encodeURIComponent(executionId)}`
    );
    return payload.execution;
  }
  fork(snapshotId2, name) {
    return request(
      `/v1/snapshots/${encodeURIComponent(snapshotId2)}/forks`,
      {
        method: "POST",
        body: JSON.stringify(name === void 0 ? {} : { name })
      }
    );
  }
  /** **我是谁**：服务端按令牌回答，前端不自称。 */
  me() {
    return request("/v1/me");
  }
  /** 注册表里的能力名（发授权时给下拉框用；只列改世界的）。 */
  tools() {
    return request("/v1/tools");
  }
  grants() {
    return request("/v1/grants");
  }
  issueGrant(order) {
    return request("/v1/grants", {
      method: "POST",
      body: JSON.stringify(order)
    });
  }
  revokeGrant(grantId) {
    return request(
      `/v1/grants/${encodeURIComponent(grantId)}/revoke`,
      { method: "POST", body: "{}" }
    );
  }
  tokens() {
    return request("/v1/tokens");
  }
  issueToken(order) {
    return request("/v1/tokens", {
      method: "POST",
      body: JSON.stringify(order)
    });
  }
  revokeToken(tokenId) {
    return request(
      `/v1/tokens/${encodeURIComponent(tokenId)}/revoke`,
      { method: "POST", body: "{}" }
    );
  }
  /** **全库检索**：所有曾经存在过的内容，按拍升序回坐标。 */
  search(query, limit = 20) {
    return request(
      `/v1/search?q=${encodeURIComponent(query)}&limit=${limit}`
    );
  }
  /** 待批准队列：`state=open` 是 pending + approved。 */
  approvals(state = "open") {
    return request(
      `/v1/approvals?state=${encodeURIComponent(state)}`
    );
  }
  decideApproval(approvalId, decision, comment = "") {
    return request(
      `/v1/approvals/${encodeURIComponent(approvalId)}/decide`,
      { method: "POST", body: JSON.stringify({ decision, comment }) }
    );
  }
  /** 把批准过的那条指令原样再交一次（成功才消费一次批准）。 */
  resumeApproval(approvalId) {
    return request(
      `/v1/approvals/${encodeURIComponent(approvalId)}/resume`,
      { method: "POST", body: "{}" }
    );
  }
  async file(snapshot, path) {
    const response = await fetch(
      `/v1/snapshots/${encodeURIComponent(snapshot)}/files/${encodePath(path)}`,
      { headers: { Authorization: `Bearer ${token}` } }
    );
    if (!response.ok) throw await errorOf(response);
    return await response.text();
  }
};

// src/chrome.ts
function esc(s) {
  return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
}
function faceNav(active) {
  const item = (face, href, label, title) => {
    const cls = face === active ? ' class="on"' : "";
    const t = title ? ` title="${esc(title)}"` : "";
    return `<a${cls} href="${href}"${t}>${label}</a>`;
  };
  return `<nav class="faces" aria-label="Faces">
    ${item("search", "/search", "Search", "Every content that ever existed, with its tick")}
    ${item("edit", "/edit", "Edit")}
    ${item("brief", "/brief", "Brief")}
    ${item("assay", "/assay", "Assay", "Design prototype v0.1 \u2014 not kernel-backed")}
    ${item("authority", "/authority", "Access", "Grants and tokens \u2014 who may do what")}
  </nav>`;
}
function humanInboxTasks(tasks2) {
  return tasks2.filter((t) => t.status === "open" || t.status === "hangup");
}
function inboxMarkup(open, tasks2) {
  const items = humanInboxTasks(tasks2);
  const list = items.length === 0 ? `<li>No open tasks.</li>` : items.map(
    (t) => `<li><code>${esc(t.task_id.slice(0, 8))}</code> ${esc(t.name)} \xB7 ${esc(t.status)}</li>`
  ).join("");
  return `<div class="inbox${open ? " open" : ""}" id="inbox" role="button" tabindex="0" aria-expanded="${open ? "true" : "false"}">
    ${open ? "Human tasks \u25BE" : "Human tasks \u25B8"}
    ${open ? `<ul>${list}</ul>` : ""}
  </div>`;
}

// src/edit/command.ts
function quoteArg(value) {
  let out = '"';
  for (const ch of value) {
    if (ch === "\\") out += "\\\\";
    else if (ch === '"') out += '\\"';
    else if (ch === "\n") out += "\\n";
    else if (ch === "	") out += "\\t";
    else out += ch;
  }
  return out + '"';
}
function buildReplaceLines(path, fromLine, toLine, text) {
  return `edit ${path} ${fromLine} ${toLine} ${quoteArg(text)}`;
}
function buildDeleteLines(path, fromLine, toLine) {
  return buildReplaceLines(path, fromLine, toLine, "");
}
function buildInsertLine(path, line, text) {
  if (text.includes("\n")) {
    throw new Error("insert allows a single line only; use replace-lines for multi-line.");
  }
  return `insert ${path} ${line} ${quoteArg(text)}`;
}
function buildWrite(path, data) {
  return `write ${path} ${quoteArg(data)}`;
}

// src/edit/humanEdit.ts
function splitLines(doc) {
  if (doc === "") return [];
  return doc.split("\n");
}
function joinLines(lines) {
  return lines.join("\n");
}
function applyReplace(doc, fromLine, toLine, newText) {
  const lines = splitLines(doc);
  return joinLines([
    ...lines.slice(0, fromLine - 1),
    ...newText === "" ? [] : splitLines(newText),
    ...lines.slice(toLine)
  ]);
}
function applyInsert(doc, line, text) {
  const lines = splitLines(doc);
  return joinLines([
    ...lines.slice(0, line - 1),
    text,
    ...lines.slice(line - 1)
  ]);
}
function replaceLinesOp(path, fromLine, toLine, newText, oldText) {
  const newCount = newText === "" ? 0 : splitLines(newText).length;
  const command = newText === "" ? buildDeleteLines(path, fromLine, toLine) : buildReplaceLines(path, fromLine, toLine, newText);
  let inverse;
  if (newCount === 0) {
    if (oldText === "") {
      inverse = buildReplaceLines(path, fromLine, fromLine, "");
    } else if (!oldText.includes("\n")) {
      inverse = buildInsertLine(path, fromLine, oldText);
    } else if (fromLine === 1) {
      inverse = buildWrite(path, oldText);
    } else {
      inverse = buildWrite(path, "");
      inverse = buildInsertLine(path, fromLine, splitLines(oldText)[0]);
    }
  } else {
    const end = fromLine + newCount - 1;
    inverse = buildReplaceLines(path, fromLine, end, oldText);
  }
  return {
    kind: newText === "" ? "delete_lines" : "replace_lines",
    path,
    command,
    inverse,
    apply: (doc) => applyReplace(doc, fromLine, toLine, newText),
    revert: (doc) => {
      if (newCount === 0) {
        const lines = splitLines(doc);
        return joinLines([
          ...lines.slice(0, fromLine - 1),
          ...splitLines(oldText),
          ...lines.slice(fromLine - 1)
        ]);
      }
      return applyReplace(doc, fromLine, fromLine + newCount - 1, oldText);
    }
  };
}
function insertLineOp(path, line, text) {
  if (text.includes("\n")) {
    throw new Error("insertLineOp requires a single line");
  }
  return {
    kind: "insert_line",
    path,
    command: buildInsertLine(path, line, text),
    inverse: buildDeleteLines(path, line, line),
    apply: (doc) => applyInsert(doc, line, text),
    revert: (doc) => applyReplace(doc, line, line, "")
  };
}
function opFromDocs(path, before, after) {
  if (before === after) return null;
  const a = splitLines(before);
  const b = splitLines(after);
  let start = 0;
  while (start < a.length && start < b.length && a[start] === b[start]) {
    start += 1;
  }
  let endA = a.length - 1;
  let endB = b.length - 1;
  while (endA >= start && endB >= start && a[endA] === b[endB]) {
    endA -= 1;
    endB -= 1;
  }
  const fromLine = start + 1;
  const oldText = endA >= start ? joinLines(a.slice(start, endA + 1)) : "";
  const newText = endB >= start ? joinLines(b.slice(start, endB + 1)) : "";
  if (oldText === "" && newText !== "" && !newText.includes("\n")) {
    return insertLineOp(path, fromLine, newText);
  }
  if (oldText === "" && newText !== "") {
    if (a.length === 0) {
      return {
        kind: "write",
        path,
        command: buildWrite(path, after),
        inverse: buildWrite(path, before),
        apply: () => after,
        revert: () => before
      };
    }
    if (fromLine > a.length) {
      const last = a.length;
      const merged = `${a[last - 1]}
${newText}`;
      return replaceLinesOp(path, last, last, merged, a[last - 1]);
    }
    const shifted = `${newText}
${a[fromLine - 1]}`;
    return replaceLinesOp(path, fromLine, fromLine, shifted, a[fromLine - 1]);
  }
  if (oldText !== "") {
    const toLine = endA + 1;
    return replaceLinesOp(path, fromLine, toLine, newText, oldText);
  }
  return null;
}
var EditSession = class {
  path;
  baseline;
  doc;
  pending = [];
  undoStack = [];
  redoStack = [];
  constructor(path, content) {
    this.path = path;
    this.baseline = content;
    this.doc = content;
  }
  noteChange(next) {
    const op = opFromDocs(this.path, this.doc, next);
    this.doc = next;
    if (op === null) return null;
    this.undoStack.push(op);
    this.redoStack = [];
    this.pending.push(op);
    return op;
  }
  undo() {
    const op = this.undoStack.pop();
    if (op === void 0) return null;
    this.doc = op.revert(this.doc);
    this.redoStack.push(op);
    this.pending.push({
      kind: op.kind,
      path: op.path,
      command: op.inverse,
      inverse: op.command,
      apply: op.revert,
      revert: op.apply
    });
    return op;
  }
  redo() {
    const op = this.redoStack.pop();
    if (op === void 0) return null;
    this.doc = op.apply(this.doc);
    this.undoStack.push(op);
    this.pending.push(op);
    return op;
  }
  takePending() {
    const batch = this.pending.slice();
    this.pending = [];
    return batch;
  }
  markSynced() {
    this.baseline = this.doc;
  }
};

// src/edit/main.ts
var USER_ID = "human:web";
var api = new Api();
var root = document.querySelector("#root");
if (root === null) throw new Error("root missing");
var viewFiles = [];
var currentPath = null;
var session = null;
var snapshotId = null;
var busy = false;
var inboxOpen = false;
var statusText = "Connecting\u2026";
var logLines = [];
var selectionQuote = "";
var tasks = [];
function log(msg, err = false) {
  logLines = [`${err ? "!" : "\xB7"} ${msg}`, ...logLines].slice(0, 80);
  paint();
}
function paint() {
  const pending = session?.pending.length ?? 0;
  const canUndo = (session?.undoStack.length ?? 0) > 0;
  const canRedo = (session?.redoStack.length ?? 0) > 0;
  root.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    ${faceNav("edit")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status" id="status">${esc(statusText)}${pending ? ` \xB7 ${pending} pending` : ""}</div>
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
        <textarea id="sel-prompt" placeholder="Ask about this selection\u2026"></textarea>
        <button type="button" id="sel-send">Send</button>
      </div>
    </section>
    <aside class="dialog">
      <h2>Dialog</h2>
      <div class="log" id="log">${logLines.map((l) => `<div class="${l.startsWith("!") ? "err" : ""}">${esc(l)}</div>`).join("")}</div>
      <div class="compose">
        <textarea id="dialog-input" placeholder="Brief note / ask (local stub)\u2026"></textarea>
        <button type="button" id="dialog-send">Send</button>
      </div>
    </aside>
  </div>`;
  bind();
}
function bind() {
  document.querySelector("#inbox")?.addEventListener("click", () => {
    inboxOpen = !inboxOpen;
    paint();
  });
  for (const btn of document.querySelectorAll(".file[data-path]")) {
    btn.addEventListener("click", () => void openFile(btn.dataset.path));
  }
  const editor = document.querySelector("#editor");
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
    const box = document.querySelector("#dialog-input");
    const text = box?.value.trim() ?? "";
    if (!text) return;
    log(`you: ${text}`);
    if (box) box.value = "";
  });
  document.querySelector("#sel-send")?.addEventListener("click", () => {
    const box = document.querySelector("#sel-prompt");
    const text = box?.value.trim() ?? "";
    if (!text || !selectionQuote) return;
    log(`sel: ${text}
> ${selectionQuote.slice(0, 120)}`);
    if (box) box.value = "";
  });
}
function paintKeepCaret(editor) {
  const start = editor.selectionStart;
  const end = editor.selectionEnd;
  paint();
  const next = document.querySelector("#editor");
  if (next) {
    next.focus();
    next.setSelectionRange(start, end);
  }
}
function updateSelection(editor) {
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
async function refreshView() {
  const view = await api.view(20);
  snapshotId = view.current;
  tasks = view.tasks;
  const snap = view.snapshots.find((s) => s.snapshot_id === view.current);
  viewFiles = (snap?.versions.map((v) => v.path) ?? snap?.paths ?? []).slice().sort();
  statusText = `Snapshot ${view.current.slice(0, 10)}\u2026 \xB7 ${tasks.length} tasks`;
}
async function openFile(path) {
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
async function syncPending() {
  if (!session || busy) return;
  const batch = session.takePending();
  if (batch.length === 0) return;
  busy = true;
  statusText = `Syncing ${batch.length}\u2026`;
  paint();
  try {
    for (const op of batch) {
      const result = await api.submit({ user_id: USER_ID, command: op.command });
      if (result.status === "ok") {
        log(`ok: ${op.command}`);
      } else {
        log(`${result.status}: ${op.command}
${result.reason ?? result.detail}`, true);
        throw new Error(`sync stopped at ${result.status}`);
      }
    }
    session.markSynced();
    await refreshView();
    statusText = "Synced";
  } catch (error) {
    log(error instanceof ApiError ? `${error.code}: ${error.message}` : String(error), true);
    session.pending.unshift(...batch);
    statusText = "Sync failed";
  } finally {
    busy = false;
    paint();
  }
}
async function boot() {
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
//# sourceMappingURL=edit.js.map
