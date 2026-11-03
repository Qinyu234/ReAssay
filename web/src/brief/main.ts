/**
 * Brief face — the thin delegate station (spec §3).
 *
 * Brief is **not** a second IDE. It answers three questions with real data:
 *
 *   what exists  → `GET /v1/view`  (`paths` → Workspace, `tasks` → Sessions)
 *   what happened → `view.executions` joined to the execution detail
 *                   (`GET /v1/executions/{id}` for the real `instruction`
 *                   subject + command text)
 *   what can I read → `GET /v1/snapshots/{current}/files/{path}` read-only
 *
 * The only write is the shared one: `POST /v1/commands` with
 * `{ user_id: "human:web", command, task_id }`. The new execution then shows up
 * in the session's stream like every other row — there is no local transcript
 * pretending to be kernel state.
 *
 * No model backend is wired in this build; the model picker is an explicit
 * placeholder standing in front of that missing capability, and no assistant
 * output is invented anywhere in this file.
 */

import { Api, ApiError } from "../api.js";
import { esc, faceNav, inboxMarkup } from "../chrome.js";
import type {
  ExecutionDetail,
  ExecutionRow,
  InstructionResult,
  TaskRow,
  ViewState,
} from "../types.js";

const USER_ID = "human:web";
const api = new Api();
const root = document.querySelector<HTMLElement>("#root");
if (root === null) throw new Error("root missing");

const metaToken =
  document.querySelector<HTMLMetaElement>('meta[name="reassay-token"]')
    ?.content ?? "";

/**
 * `POST /v1/commands` also returns `approval_id` (rows.py `result_to_json`),
 * but the shared type predates the approval queue. Extend locally instead of
 * editing `types.ts` — Brief owns only its own directory.
 */
interface SubmitResult extends InstructionResult {
  approval_id?: string | null;
}

interface DetailBits {
  subject: string;
  command: string | null;
}

interface SentRow {
  taskId: string;
  executionId: string | null;
  command: string;
  status: "ok" | "denied" | "failed" | "error";
  detail: string;
  refusal: string;
  reason: string | null;
  approvalId: string | null;
  at: number;
}

interface ReaderState {
  kind: "none" | "loading" | "text" | "error";
  text: string;
}

interface MessageItem {
  at: number;
  key: string;
  html: string;
}

let tasks: TaskRow[] = [];
let executions: ExecutionRow[] = [];
/** `view.paths` is the workspace scope (roots) in this kernel — right for Workspace. */
let workspacePaths: string[] = [];
/** The readable list: files that actually exist in the current snapshot. */
let snapshotFiles: string[] = [];
let currentSnapshot = "";
let selectedTaskId: string | null = null;

/** Real instruction fields, fetched per execution (view rows carry neither). */
const details = new Map<string, DetailBits>();
const detailsRequested = new Set<string>();
let detailBatch = 0;

/** Results of sends made in this page session; richer than an ExecutionRow. */
let sentRows: SentRow[] = [];

let draft = "";
let busy = false;
let inboxOpen = false;
let modelOpen = false;
let connected = false;
let statusText = "Connecting…";
let statusTitle = "Checking the kernel connection.";

let readerPath: string | null = null;
let readerSnapshot: string | null = null;
let readerState: ReaderState = { kind: "none", text: "" };
let readerSeq = 0;
let paintScheduled = false;

// ------------------------------------------------------------------- utils

function describe(error: unknown): string {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}

function shortId(value: string): string {
  return value.length > 13 ? `${value.slice(0, 13)}…` : value;
}

function when(seconds: number): string {
  const date = new Date(seconds * 1000);
  const pad = (value: number) => String(value).padStart(2, "0");
  return (
    `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}` +
    ` ${pad(date.getHours())}:${pad(date.getMinutes())}`
  );
}

function fullTime(seconds: number): string {
  return new Date(seconds * 1000).toISOString();
}

function setStatus(text: string, title?: string): void {
  statusText = text;
  statusTitle = title ?? text;
}

function schedulePaint(): void {
  if (paintScheduled) return;
  paintScheduled = true;
  window.setTimeout(() => {
    paintScheduled = false;
    paint();
  }, 0);
}

// ---------------------------------------------------------------- derived

function selectedTask(): TaskRow | null {
  if (selectedTaskId === null) return null;
  return tasks.find((task) => task.task_id === selectedTaskId) ?? null;
}

/** Executions for one session, in kernel order (the view is append order). */
function executionsFor(taskId: string): ExecutionRow[] {
  return executions.filter((row) => row.task_id === taskId);
}

function submittedFor(taskId: string): SentRow[] {
  return sentRows.filter((row) => row.taskId === taskId);
}

/**
 * Merge the kernel's execution rows with the richer results of sends made in
 * this page. A send result replaces the derived row for the same execution, so
 * a denial keeps its refusal/approval detail instead of being duplicated.
 * Kernel order is preserved; submission results with no execution row (send
 * errors, or an execution outside the view window) go after it.
 */
function messageItems(taskId: string): MessageItem[] {
  const local = submittedFor(taskId);
  const byExecution = new Map<string, SentRow>();
  for (const row of local) {
    if (row.executionId !== null) byExecution.set(row.executionId, row);
  }
  const used = new Set<SentRow>();
  const items: MessageItem[] = [];
  for (const execution of executionsFor(taskId)) {
    const localRow = byExecution.get(execution.execution_id);
    if (localRow !== undefined) {
      used.add(localRow);
      items.push({
        at: execution.at,
        key: `e:${execution.execution_id}`,
        html: sentMarkup(localRow),
      });
    } else {
      items.push({
        at: execution.at,
        key: `e:${execution.execution_id}`,
        html: executionMarkup(execution),
      });
    }
  }
  const rest = local
    .filter((row) => !used.has(row))
    .sort((a, b) => a.at - b.at);
  for (const row of rest) {
    items.push({
      at: row.at,
      key: `s:${row.executionId ?? row.command}:${String(row.at)}`,
      html: sentMarkup(row),
    });
  }
  return items;
}

// ------------------------------------------------------------ message rows

function subjectOf(raw: string | undefined): {
  label: string;
  cls: string;
  title: string;
} {
  if (raw === undefined || raw === "") {
    return {
      label: "—",
      cls: "unknown",
      title: "Subject not loaded from the execution record yet.",
    };
  }
  if (raw.startsWith("human:")) return { label: "You", cls: "human", title: raw };
  if (raw.startsWith("model:")) return { label: "Model", cls: "model", title: raw };
  if (raw.startsWith("tool:")) return { label: "Tool", cls: "tool", title: raw };
  if (raw.startsWith("environment:")) {
    return { label: "Environment", cls: "other", title: raw };
  }
  return { label: raw, cls: "other", title: raw };
}

function statusLabel(status: string): string {
  if (status === "succeeded") return "ok";
  return status;
}

function statusClass(status: string): string {
  if (status === "succeeded") return "ok";
  if (status === "denied") return "denied";
  return "failed";
}

function taskClass(status: TaskRow["status"]): string {
  if (status === "succeeded") return "ok";
  if (status === "open") return "wait";
  return "failed";
}

function refusedText(refusal: string, detail: string): string {
  // The kernel uses `"none"` as the "no refusal" sentinel, not a reason.
  const code = refusal === "none" ? "" : refusal;
  if (code !== "" && detail !== "") return `${code} — ${detail}`;
  return code !== "" ? code : detail;
}

function executionMarkup(execution: ExecutionRow): string {
  const detail = details.get(execution.execution_id);
  const who = subjectOf(detail?.subject);
  const command = detail?.command ?? null;
  const failed = execution.status !== "succeeded";
  const refusal = refusedText(execution.refusal, execution.detail);
  return `<article class="msg ${esc(execution.status)}">
    <header class="msg-head">
      <span class="who ${who.cls}" title="${esc(who.title)}">${esc(who.label)}</span>
      <span class="badge ${statusClass(execution.status)}">${esc(statusLabel(execution.status))}</span>
      <span class="time" title="${esc(fullTime(execution.at))}">${esc(when(execution.at))}</span>
    </header>
    ${
      command !== null && command !== ""
        ? `<div class="cmd">${esc(command)}</div>`
        : `<div class="cmd fallback" title="The execution record does not carry the original command text.">${esc(execution.capability)}${
            execution.target === ""
              ? ""
              : ` <span class="target">${esc(execution.target)}</span>`
          }</div>`
    }
    ${failed && refusal !== "" ? `<div class="refusal">${esc(refusal)}</div>` : ""}
    <footer class="msg-meta">
      <span>${esc(execution.capability)}</span>
      ${execution.target === "" ? "" : `<span>${esc(execution.target)}</span>`}
      <span title="execution id">${esc(shortId(execution.execution_id))}</span>
    </footer>
  </article>`;
}

function sentMarkup(row: SentRow): string {
  const label =
    row.status === "ok"
      ? "sent · ok"
      : row.status === "denied"
        ? "denied"
        : row.status === "error"
          ? "send failed"
          : "failed";
  const cls = row.status === "ok" ? "ok" : row.status === "denied" ? "denied" : "failed";
  const notes: string[] = [];
  // `refusal` is the literal "none" for a successful command — never an error.
  if (row.status !== "ok") {
    const refused = refusedText(row.refusal, row.detail);
    if (refused !== "") notes.push(refused);
    if (row.reason !== null && row.reason !== "") {
      notes.push(`reason: ${row.reason}`);
    }
  }
  return `<article class="msg sent ${cls}">
    <header class="msg-head">
      <span class="who human" title="${esc(USER_ID)}">You</span>
      <span class="badge ${cls}">${esc(label)}</span>
      <span class="time" title="${esc(fullTime(row.at))}">${esc(when(row.at))}</span>
    </header>
    <div class="cmd">${esc(row.command)}</div>
    ${
      notes.length === 0
        ? ""
        : `<div class="refusal">${notes.map((note) => esc(note)).join("<br>")}</div>`
    }
    ${
      row.approvalId === null
        ? ""
        : `<div class="refusal approval">Held for approval <code>${esc(
            shortId(row.approvalId),
          )}</code> · <a href="/authority">Review in Access</a></div>`
    }
    <footer class="msg-meta">
      <span>submitted by ${esc(USER_ID)}</span>
      ${
        row.executionId === null
          ? ""
          : `<span title="execution id">${esc(shortId(row.executionId))}</span>`
      }
    </footer>
  </article>`;
}

// ---------------------------------------------------------------- sections

function workspacePrefixes(): { name: string; files: number }[] {
  const names = new Set<string>();
  for (const path of workspacePaths) {
    const head = path.split("/")[0] ?? "";
    if (head !== "") names.add(head);
  }
  return [...names]
    .map((name) => ({
      name,
      files: snapshotFiles.filter(
        (path) => path === name || path.startsWith(`${name}/`),
      ).length,
    }))
    .sort((a, b) => a.name.localeCompare(b.name));
}

function workspaceMarkup(): string {
  const prefixes = workspacePrefixes();
  return `<section class="workspace">
    <h2 title="Top-level prefixes of view.paths">Workspace</h2>
    ${
      prefixes.length === 0
        ? `<p class="empty">No workspace paths.</p>`
        : prefixes
            .map(
              (entry) =>
                `<div class="prefix" title="${esc(
                  `${String(entry.files)} file${
                    entry.files === 1 ? "" : "s"
                  } in the current snapshot under this top-level prefix`,
                )}">
                  <span class="prefix-name">${esc(entry.name)}</span>
                  <span class="prefix-count">${entry.files}</span>
                </div>`,
            )
            .join("")
    }
  </section>`;
}

function sessionsMarkup(): string {
  const ordered = tasks
    .slice()
    .sort(
      (a, b) =>
        b.created_at - a.created_at || a.task_id.localeCompare(b.task_id),
    );
  return `<section class="sessions">
    <h2>Sessions <span class="count">${tasks.length}</span>
      <button type="button" class="ghost" data-action="new-session"
        title="Create a session — a task on the shared fabric">+ New</button>
    </h2>
    ${
      ordered.length === 0
        ? `<p class="empty">No sessions yet.</p>`
        : `<div class="session-list">${ordered
            .map(
              (task) => `<button type="button" class="session${
                task.task_id === selectedTaskId ? " on" : ""
              }" data-action="select-session" data-id="${esc(task.task_id)}"
                aria-current="${task.task_id === selectedTaskId ? "true" : "false"}"
                title="${esc(
                  `${task.task_id}\nstatus: ${task.status}\n${String(task.executions)} execution(s)`,
                )}">
                <span class="session-name">${esc(task.name)}</span>
                <span class="session-meta">
                  <code>${esc(shortId(task.task_id))}</code>
                  <span>${task.executions} exec</span>
                  <span class="badge ${taskClass(task.status)}">${esc(task.status)}</span>
                </span>
              </button>`,
            )
            .join("")}</div>`
    }
  </section>`;
}

function threadMarkup(task: TaskRow): string {
  const rows = executionsFor(task.task_id);
  const items = messageItems(task.task_id);
  const truncated = task.executions > rows.length;
  return `<section class="thread">
    <header class="thread-head">
      <div class="thread-title">
        <div class="thread-name">${esc(task.name)}</div>
        <div class="thread-meta">
          <code>${esc(shortId(task.task_id))}</code>
          <span aria-hidden="true">·</span>
          <span>${task.executions} ${task.executions === 1 ? "execution" : "executions"}</span>
          <span aria-hidden="true">·</span>
          <span>created ${esc(when(task.created_at))}</span>
        </div>
      </div>
      <span class="badge ${taskClass(task.status)}">${esc(task.status)}</span>
    </header>
    <div class="stream" id="stream" aria-label="Execution messages">
      ${
        truncated
          ? `<p class="stream-note">This session has ${task.executions} executions;
            the view window shows the most recent ${rows.length}.</p>`
          : ""
      }
      ${
        items.length === 0
          ? `<p class="stream-empty">No executions yet. Send an instruction below to start the record.</p>`
          : items.map((item) => item.html).join("")
      }
    </div>
    <form class="composer" id="composer">
      <label class="composer-label" for="composer-input">Instruction</label>
      <textarea id="composer-input" name="command" rows="3" spellcheck="false"
        placeholder="Delegate one instruction — e.g. write docs/note.md &quot;…&quot;">${esc(
          draft,
        )}</textarea>
      <div class="composer-row">
        <span class="composer-hint">Enter sends · Shift+Enter for a newline. Submitted as <code>${esc(
          USER_ID,
        )}</code>.</span>
        <button type="submit" class="primary" id="send" ${
          busy || draft.trim() === "" ? "disabled" : ""
        }>${busy ? "Sending…" : "Send"}</button>
      </div>
    </form>
  </section>`;
}

function emptyCenterMarkup(): string {
  return `<section class="thread empty-thread">
    <div class="center-empty">
      <div class="kicker">Brief</div>
      <h1>Select a session, or create one</h1>
      <p>A session is a task on the shared fabric. Brief is a delegate station:
      send one instruction, and the stream shows the real execution record — not a
      model conversation.</p>
      <button type="button" class="primary" data-action="new-session">New session</button>
      ${
        tasks.length === 0
          ? `<p class="muted">No sessions yet.</p>`
          : `<p class="muted">${tasks.length} session${
              tasks.length === 1 ? "" : "s"
            } available in the left rail.</p>`
      }
    </div>
  </section>`;
}

function readerText(): string {
  switch (readerState.kind) {
    case "none":
      return "Select a file to read.";
    case "loading":
      return `Loading ${readerPath ?? ""}…`;
    case "text":
      return readerState.text === "" ? "(empty file)" : readerState.text;
    case "error":
      return readerState.text;
  }
}

function readerClass(): string {
  if (readerState.kind === "text") {
    return readerState.text === "" ? "empty" : "text";
  }
  return readerState.kind;
}

function browserMarkup(): string {
  return `<aside class="right">
    <section class="model">
      <div class="panel-label">Model</div>
      <button type="button" class="model-picker" data-action="toggle-model"
        aria-expanded="${modelOpen ? "true" : "false"}"
        title="No model backend is wired in this build. Brief submits commands as human:web and shows the execution record; it never fabricates model output.">
        <span class="model-name"><span class="model-dot" aria-hidden="true"></span>Human (this build)</span>
        <span class="caret" aria-hidden="true">▾</span>
      </button>
      ${
        modelOpen
          ? `<p class="model-note">No model provider, model, or thinking/effort setting is
            wired in this build. There is no model output to show — the messages are
            execution records. Connecting a model backend is future work.</p>`
          : ""
      }
    </section>
    <section class="browser">
      <h2>Browser <span class="count">${snapshotFiles.length}</span></h2>
      ${
        snapshotFiles.length === 0
          ? `<p class="empty">No files in the current snapshot.</p>`
          : `<div class="file-list">${snapshotFiles
              .map(
                (path) => `<button type="button" class="file${
                  path === readerPath ? " on" : ""
                }" data-action="open-file" data-path="${esc(path)}"
                  title="${esc(path)}">${esc(path)}</button>`,
              )
              .join("")}</div>`
      }
    </section>
    <section class="reader">
      <h2>Reader
        <span class="reader-path" title="${esc(readerPath ?? "No file open")}">${esc(
          readerPath ?? "No file open",
        )}</span>
        ${
          readerSnapshot === null
            ? ""
            : `<span class="reader-snap" title="Snapshot this text was read from">${esc(
                shortId(readerSnapshot),
              )}</span>`
        }
      </h2>
      <pre class="reader-body ${readerClass()}">${esc(readerText())}</pre>
    </section>
  </aside>`;
}

// ------------------------------------------------------------------- paint

function paint(scroll: "keep" | "bottom" = "keep"): void {
  const streamEl = document.querySelector<HTMLElement>("#stream");
  const previousTop = streamEl?.scrollTop ?? 0;
  const wasAtBottom =
    streamEl === null ||
    streamEl.scrollHeight - streamEl.scrollTop - streamEl.clientHeight < 24;
  const box = document.querySelector<HTMLTextAreaElement>("#composer-input");
  const hadFocus = box !== null && document.activeElement === box;
  const caret = box?.selectionStart ?? draft.length;

  const task = selectedTask();
  root!.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    ${faceNav("brief")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status" id="status" title="${esc(statusTitle)}">
      <span class="conn ${connected ? "on" : "off"}" aria-hidden="true"></span><span class="status-text">${esc(
        statusText,
      )}</span>
    </div>
  </header>
  <div class="shell">
    <aside class="rail">
      ${workspaceMarkup()}
      ${sessionsMarkup()}
    </aside>
    ${task === null ? emptyCenterMarkup() : threadMarkup(task)}
    ${browserMarkup()}
  </div>`;

  const nextBox = document.querySelector<HTMLTextAreaElement>("#composer-input");
  if (nextBox !== null) {
    nextBox.value = draft;
    if (hadFocus) {
      nextBox.focus();
      const position = Math.min(caret, draft.length);
      nextBox.setSelectionRange(position, position);
    }
  }

  if (task !== null) requestDetails(executionsFor(task.task_id));

  const nextStream = document.querySelector<HTMLElement>("#stream");
  if (nextStream !== null) {
    nextStream.scrollTop =
      scroll === "bottom" || wasAtBottom ? nextStream.scrollHeight : previousTop;
  }
}

// ------------------------------------------------------- execution details

/**
 * `view.executions` rows are intentionally thin (no subject/command). The
 * detail endpoint is the only honest source for those two fields, so fetch
 * each selected-session execution once and repaint when the batch settles.
 */
function requestDetails(rows: ExecutionRow[]): void {
  const wanted = rows.filter(
    (row) =>
      !details.has(row.execution_id) && !detailsRequested.has(row.execution_id),
  );
  if (wanted.length === 0) return;
  detailBatch += wanted.length;
  for (const row of wanted) {
    detailsRequested.add(row.execution_id);
    void api
      .execution(row.execution_id)
      .then((detail: ExecutionDetail) => {
        details.set(row.execution_id, {
          subject: detail.instruction.subject,
          command: detail.instruction.command ?? null,
        });
      })
      .catch(() => {
        // Keep the row: capability/target are still real. No retry storm.
      })
      .finally(() => {
        detailBatch -= 1;
        if (detailBatch === 0) schedulePaint();
      });
  }
}

// -------------------------------------------------------------------- data

function applyView(view: ViewState): void {
  tasks = view.tasks;
  executions = view.executions;
  workspacePaths = view.paths.slice().sort((a, b) => a.localeCompare(b));
  const current = view.snapshots.find(
    (snapshot) => snapshot.snapshot_id === view.current,
  );
  snapshotFiles = (
    current?.versions.map((version) => version.path) ??
    current?.paths ??
    view.paths
  )
    .slice()
    .sort((a, b) => a.localeCompare(b));
  currentSnapshot = view.current;
  if (
    selectedTaskId !== null &&
    !tasks.some((task) => task.task_id === selectedTaskId)
  ) {
    selectedTaskId = null;
  }
}

async function refresh(): Promise<void> {
  const view = await api.view(50);
  applyView(view);
  connected = true;
  if (readerPath !== null && readerSnapshot !== currentSnapshot) {
    await openFile(readerPath);
  }
}

async function checkHealth(): Promise<boolean> {
  try {
    const response = await fetch("/v1/health", {
      headers: { Authorization: `Bearer ${metaToken}` },
    });
    return response.ok;
  } catch {
    return false;
  }
}

// ---------------------------------------------------------------- actions

function selectSession(taskId: string): void {
  const task = tasks.find((row) => row.task_id === taskId);
  if (task === undefined) return;
  selectedTaskId = taskId;
  setStatus(`Session ${shortId(taskId)} · ${task.status}`, taskId);
  paint("bottom");
}

async function createSession(): Promise<void> {
  if (busy) return;
  const answer = window.prompt("Name this session", "Brief session");
  if (answer === null) return;
  const name = answer.trim() === "" ? "Brief session" : answer.trim();
  busy = true;
  setStatus("Creating session…");
  paint();
  try {
    const task = await api.createTask(name);
    tasks = [...tasks.filter((row) => row.task_id !== task.task_id), task];
    selectedTaskId = task.task_id;
    await refresh();
    setStatus(`Session ${shortId(task.task_id)} created.`, task.task_id);
  } catch (error) {
    if (!(error instanceof ApiError)) connected = false;
    setStatus(describe(error));
  } finally {
    busy = false;
  }
  paint("bottom");
}

function fileErrorText(error: unknown, path: string): string {
  if (error instanceof ApiError) {
    if (error.status === 404) {
      return (
        `Not in this snapshot: ${path}\n\n` +
        `404 · ${error.code}\n` +
        "The path is in the workspace list, but this snapshot stores no file there."
      );
    }
    return `${String(error.status)} · ${error.code}\n${error.message}`;
  }
  return `Could not read ${path}: ${describe(error)}`;
}

async function openFile(path: string): Promise<void> {
  if (path === "") return;
  readerPath = path;
  if (currentSnapshot === "") {
    readerSnapshot = null;
    readerState = {
      kind: "error",
      text: "No snapshot is available. The kernel did not return a current snapshot.",
    };
    paint();
    return;
  }
  const snapshot = currentSnapshot;
  readerSnapshot = snapshot;
  readerState = { kind: "loading", text: "" };
  const seq = ++readerSeq;
  paint();
  try {
    const text = await api.file(snapshot, path);
    if (seq !== readerSeq) return;
    readerState = { kind: "text", text };
    connected = true;
  } catch (error) {
    if (seq !== readerSeq) return;
    readerState = { kind: "error", text: fileErrorText(error, path) };
    if (!(error instanceof ApiError)) connected = false;
  }
  paint();
}

async function send(): Promise<void> {
  const task = selectedTask();
  const command = draft.trim();
  if (busy || task === null || command === "") return;
  busy = true;
  setStatus("Submitting…");
  paint();

  let result: SubmitResult;
  try {
    result = await api.submit({
      user_id: USER_ID,
      command,
      task_id: task.task_id,
    });
  } catch (error) {
    busy = false;
    const message = describe(error);
    if (!(error instanceof ApiError)) connected = false;
    sentRows = [
      ...sentRows,
      {
        taskId: task.task_id,
        executionId: null,
        command,
        status: "error",
        detail: message,
        refusal: "",
        reason: null,
        approvalId: null,
        at: Date.now() / 1000,
      },
    ];
    setStatus(message, message);
    paint("bottom");
    return;
  }

  // Clear only what was actually submitted; text typed while waiting survives.
  if (draft.trim() === command) draft = "";
  const approvalId = result.approval_id ?? null;
  sentRows = [
    ...sentRows,
    {
      taskId: task.task_id,
      executionId: result.execution_id === "" ? null : result.execution_id,
      command,
      status: result.status,
      detail: result.detail,
      refusal: result.refusal,
      reason: result.reason,
      approvalId,
      at: Date.now() / 1000,
    },
  ];

  const summary =
    result.status === "ok"
      ? `Sent · ${shortId(result.execution_id)}`
      : result.status === "denied"
        ? `Denied · ${result.refusal !== "" ? result.refusal : "refused"}${
            approvalId === null ? "" : " — awaiting approval"
          }`
        : `Failed · ${result.reason ?? result.refusal}`;
  setStatus(summary, describeResult(result));

  try {
    await refresh();
    setStatus(summary, describeResult(result));
  } catch (error) {
    if (!(error instanceof ApiError)) connected = false;
    setStatus(`${summary} · view refresh failed: ${describe(error)}`);
  }
  busy = false;
  paint("bottom");
}

function describeResult(result: SubmitResult): string {
  const parts: string[] = [result.status];
  if (result.refusal !== "" && result.refusal !== "none") {
    parts.push(result.refusal);
  }
  if (result.reason !== null && result.reason !== "") parts.push(result.reason);
  if (result.detail !== "") parts.push(result.detail);
  return parts.join(" · ");
}

// ------------------------------------------------------------------ events

root.addEventListener("click", (event) => {
  const target = event.target as HTMLElement;
  if (target.closest("#inbox") !== null) {
    inboxOpen = !inboxOpen;
    paint();
    return;
  }
  const trigger = target.closest<HTMLElement>("[data-action]");
  if (trigger === null) return;
  switch (trigger.dataset.action) {
    case "toggle-model":
      modelOpen = !modelOpen;
      paint();
      break;
    case "new-session":
      void createSession();
      break;
    case "select-session":
      selectSession(trigger.dataset.id ?? "");
      break;
    case "open-file":
      void openFile(trigger.dataset.path ?? "");
      break;
    default:
      break;
  }
});

root.addEventListener("submit", (event) => {
  const form = event.target;
  if (!(form instanceof HTMLFormElement) || form.id !== "composer") return;
  event.preventDefault();
  void send();
});

root.addEventListener("input", (event) => {
  const box = event.target;
  if (!(box instanceof HTMLTextAreaElement) || box.id !== "composer-input") {
    return;
  }
  draft = box.value;
  const sendButton = document.querySelector<HTMLButtonElement>("#send");
  if (sendButton !== null) {
    sendButton.disabled = busy || draft.trim() === "";
  }
});

root.addEventListener("keydown", (event) => {
  const box = event.target;
  if (!(box instanceof HTMLTextAreaElement) || box.id !== "composer-input") {
    return;
  }
  if (event.key !== "Enter" || event.shiftKey || event.isComposing) return;
  event.preventDefault();
  void send();
});

// -------------------------------------------------------------------- boot

async function boot(): Promise<void> {
  paint();
  connected = await checkHealth();
  try {
    await refresh();
    connected = true;
    setStatus(
      `Ready · ${tasks.length} session${tasks.length === 1 ? "" : "s"}`,
      "Connected to the kernel.",
    );
  } catch (error) {
    connected = false;
    setStatus(`offline — ${describe(error)}`, describe(error));
  }
  paint();
}

paint();
void boot();
