/**
 * Brief face engineering spike — minimal project/session + bottom composer
 * + model picker + browser + readable files. Not visual final.
 */
import { Api, ApiError } from "../api.js";
import { esc, faceNav, inboxMarkup } from "../chrome.js";
import type { TaskRow } from "../types.js";

const api = new Api();
const root = document.querySelector("#root");
if (root === null) throw new Error("root missing");

type Role = "user" | "assistant" | "system";

interface LocalMessage {
  role: Role;
  text: string;
}

interface LocalSession {
  id: string;
  title: string;
}

const PROJECT = { id: "workspace", name: "Workspace", path: "." };

let sessions: LocalSession[] = [
  { id: "s1", title: "Default session" },
];
let sessionId = "s1";
let messages: LocalMessage[] = [
  {
    role: "system",
    text: "Brief spike: composer creates a published task; agent loop not wired yet.",
  },
];
let tasks: TaskRow[] = [];
let viewFiles: string[] = [];
let snapshotId: string | null = null;
let filePath: string | null = null;
let fileText = "";
let inboxOpen = false;
let busy = false;
let statusText = "Connecting…";
let provider = "local";
let model = "default";
let effort = "medium";
let browserUrl = "";

function paint(): void {
  const session = sessions.find((s) => s.id === sessionId) ?? sessions[0];
  root!.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    ${faceNav("brief")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status">${esc(statusText)}</div>
  </header>
  <div class="shell">
    <aside class="nav">
      <h2>Project</h2>
      <button type="button" class="item on" data-project="${esc(PROJECT.id)}">${esc(PROJECT.name)}</button>
      <div class="meta">${esc(PROJECT.path)}</div>
      <h2>Session</h2>
      ${sessions
        .map(
          (s) =>
            `<button type="button" class="item${s.id === session.id ? " on" : ""}" data-session="${esc(s.id)}">${esc(s.title)}</button>`,
        )
        .join("")}
      <button type="button" class="item" id="new-session">+ New session</button>
    </aside>
    <section class="center">
      <div class="stream">
        ${messages
          .map(
            (m) =>
              `<div class="bubble ${esc(m.role)}">${esc(m.text)}</div>`,
          )
          .join("")}
      </div>
      <div class="composer">
        <div class="row">
          <label>Provider
            <select id="provider">
              <option value="local"${provider === "local" ? " selected" : ""}>local</option>
              <option value="openai"${provider === "openai" ? " selected" : ""}>openai</option>
              <option value="anthropic"${provider === "anthropic" ? " selected" : ""}>anthropic</option>
            </select>
          </label>
          <label>Model
            <select id="model">
              <option value="default"${model === "default" ? " selected" : ""}>default</option>
              <option value="fast"${model === "fast" ? " selected" : ""}>fast</option>
              <option value="thinking"${model === "thinking" ? " selected" : ""}>thinking</option>
            </select>
          </label>
          <label>Effort
            <select id="effort">
              <option value="low"${effort === "low" ? " selected" : ""}>low</option>
              <option value="medium"${effort === "medium" ? " selected" : ""}>medium</option>
              <option value="high"${effort === "high" ? " selected" : ""}>high</option>
            </select>
          </label>
        </div>
        <textarea id="prompt" placeholder="Short brief for the agent…" ${busy ? "disabled" : ""}></textarea>
        <div class="row">
          <button type="button" class="primary" id="send" ${busy ? "disabled" : ""}>Send</button>
        </div>
      </div>
    </section>
    <aside class="right">
      <h2>Browser</h2>
      <div class="browser">
        <input type="url" id="url" placeholder="https://…" value="${esc(browserUrl)}">
        <div class="frame">${browserUrl ? esc(browserUrl) : "URL preview stub — no embedded webview in this spike."}</div>
      </div>
      <h2>Readable files</h2>
      <div class="files">
        ${
          viewFiles.length === 0
            ? `<div class="meta" style="padding:8px 12px">No files in snapshot.</div>`
            : viewFiles
                .map(
                  (p) =>
                    `<button type="button" class="file${p === filePath ? " on" : ""}" data-path="${esc(p)}">${esc(p)}</button>`,
                )
                .join("")
        }
      </div>
      <div class="file-view">${esc(fileText || (filePath ? "(empty)" : "Select a file."))}</div>
    </aside>
  </div>`;
  bind();
}

function bind(): void {
  document.querySelector("#inbox")?.addEventListener("click", () => {
    inboxOpen = !inboxOpen;
    paint();
  });
  document.querySelector("#new-session")?.addEventListener("click", () => {
    const id = `s${sessions.length + 1}`;
    sessions = [...sessions, { id, title: `Session ${sessions.length + 1}` }];
    sessionId = id;
    messages = [
      { role: "system", text: `Started ${id}. Composer still publishes a task only.` },
    ];
    paint();
  });
  for (const btn of document.querySelectorAll<HTMLButtonElement>("[data-session]")) {
    btn.addEventListener("click", () => {
      sessionId = btn.dataset.session!;
      paint();
    });
  }
  for (const btn of document.querySelectorAll<HTMLButtonElement>(".file[data-path]")) {
    btn.addEventListener("click", () => void openFile(btn.dataset.path!));
  }
  document.querySelector("#provider")?.addEventListener("change", (e) => {
    provider = (e.target as HTMLSelectElement).value;
  });
  document.querySelector("#model")?.addEventListener("change", (e) => {
    model = (e.target as HTMLSelectElement).value;
  });
  document.querySelector("#effort")?.addEventListener("change", (e) => {
    effort = (e.target as HTMLSelectElement).value;
  });
  document.querySelector("#url")?.addEventListener("change", (e) => {
    browserUrl = (e.target as HTMLInputElement).value.trim();
    paint();
  });
  document.querySelector("#send")?.addEventListener("click", () => void sendBrief());
}

async function refresh(): Promise<void> {
  const view = await api.view(20);
  snapshotId = view.current;
  tasks = view.tasks;
  const snap = view.snapshots.find((s) => s.snapshot_id === view.current);
  viewFiles = (snap?.versions.map((v) => v.path) ?? snap?.paths ?? [])
    .slice()
    .sort();
  statusText = `Snapshot ${view.current.slice(0, 10)}… · ${tasks.length} tasks`;
}

async function openFile(path: string): Promise<void> {
  if (snapshotId === null) await refresh();
  if (snapshotId === null) return;
  try {
    fileText = await api.file(snapshotId, path);
    filePath = path;
    paint();
  } catch (error) {
    statusText = error instanceof ApiError ? error.message : String(error);
    paint();
  }
}

async function sendBrief(): Promise<void> {
  const box = document.querySelector<HTMLTextAreaElement>("#prompt");
  const text = box?.value.trim() ?? "";
  if (!text || busy) return;
  busy = true;
  paint();
  messages = [...messages, { role: "user", text }];
  if (box) box.value = "";
  try {
    const name = text.length > 48 ? `${text.slice(0, 45)}…` : text;
    const task = await api.createTask(
      `[brief:${provider}/${model}/${effort}] ${name}`,
    );
    await refresh();
    messages = [
      ...messages,
      {
        role: "assistant",
        text: `Published task ${task.task_id} (${task.status}). Agent execution not wired in this spike.`,
      },
    ];
    statusText = `Task ${task.task_id.slice(0, 8)}…`;
  } catch (error) {
    messages = [
      ...messages,
      {
        role: "system",
        text: error instanceof ApiError ? `${error.code}: ${error.message}` : String(error),
      },
    ];
    statusText = "Send failed";
  } finally {
    busy = false;
    paint();
  }
}

async function boot(): Promise<void> {
  paint();
  try {
    await refresh();
    paint();
  } catch (error) {
    statusText = "Offline";
    messages = [
      ...messages,
      {
        role: "system",
        text: error instanceof ApiError ? error.message : String(error),
      },
    ];
    paint();
  }
}

void boot();
