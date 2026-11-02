import type {
  ChatMessage,
  FileNode,
  PreviewState,
  Task,
  TaskStatus,
  Tick,
  TickKind,
  TickRange,
} from "./types.js";
import {
  EFFORTS,
  MODELS,
  PROVIDERS,
  TASK_STATUS_LABEL,
} from "./types.js";

export function esc(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function inline(text: string): string {
  const escaped = esc(text);
  return escaped.replace(/`([^`]+)`/g, "<code>$1</code>");
}

function rich(text: string): string {
  return text
    .split(/\n{2,}/)
    .map((part) => `<p>${inline(part).replaceAll("\n", "<br>")}</p>`)
    .join("");
}

function sizeText(size: number): string {
  if (size < 1024) return `${size} B`;
  return `${(size / 1024).toFixed(1)} KB`;
}

function providerLabel(id: string): string {
  return PROVIDERS.find((item) => item.id === id)?.label ?? id;
}

function effortLabel(id: string): string {
  return EFFORTS.find((item) => item.id === id)?.label ?? id;
}

function projectOf(state: PreviewState) {
  return (
    state.projects.find((item) => item.id === state.projectId) ??
    state.projects[0]
  );
}

function sessionOf(state: PreviewState) {
  return (
    state.sessions.find((item) => item.id === state.sessionId) ??
    state.sessions[0]
  );
}

function statusClass(status: TaskStatus): string {
  return `pv-status-${status}`;
}

function statusDot(status: TaskStatus): string {
  return `<span class="pv-dot ${statusClass(status)}"></span>`;
}

function topbar(state: PreviewState): string {
  return `<header class="pv-top">
    <div class="pv-brand">
      <span class="pv-logo">m.</span>
      <span class="pv-name">reassay</span>
      <span class="pv-preview">PREVIEW</span>
    </div>
    <div class="pv-mode-switch" role="tablist" aria-label="Work mode">
      <button class="pv-mode ${state.mode === "chat" ? "active" : ""}"
        data-mode="chat" role="tab" aria-selected="${state.mode === "chat"}">Chat</button>
      <button class="pv-mode ${state.mode === "ide" ? "active" : ""}"
        data-mode="ide" role="tab" aria-selected="${state.mode === "ide"}">IDE</button>
    </div>
    <div class="pv-top-right">
      <a class="pv-back" href="/">Back to workbench</a>
      <span class="pv-local"><i></i>Local shell</span>
      <span class="pv-avatar small">Q</span>
    </div>
  </header>`;
}

function projectPicker(state: PreviewState): string {
  const project = projectOf(state);
  const options = state.projects
    .map(
      (item) => `<button class="pv-project-option ${item.id === project?.id ? "active" : ""}"
        data-project-id="${esc(item.id)}">
        <span>${esc(item.name)}</span>
        <small>${esc(item.path)}</small>
      </button>`,
    )
    .join("");
  return `<div class="pv-project-wrap">
    <button class="pv-project-btn" data-project-toggle="true">
      <span class="pv-project-mark">${esc((project?.name ?? "P").slice(0, 1))}</span>
      <span class="pv-project-copy">
        <b>${esc(project?.name ?? "No project")}</b>
        <small>${esc(project?.path ?? "")}</small>
      </span>
      <span class="pv-chevron">⌄</span>
    </button>
    ${
      state.projectMenuOpen
        ? `<div class="pv-project-menu">${options}</div>`
        : ""
    }
  </div>`;
}

function sessionList(state: PreviewState): string {
  const query = state.sessionQuery.trim().toLowerCase();
  const sessions = state.sessions.filter(
    (item) =>
      item.projectId === state.projectId &&
      (query === "" ||
        item.title.toLowerCase().includes(query) ||
        item.preview.toLowerCase().includes(query)),
  );
  const groups: Array<{ key: "today" | "yesterday" | "earlier"; label: string }> =
    [
      { key: "today", label: "Today" },
      { key: "yesterday", label: "Yesterday" },
      { key: "earlier", label: "Earlier" },
    ];
  const body = groups
    .map((group) => {
      const rows = sessions
        .filter((item) => item.day === group.key)
        .map(
          (item) => `<button class="pv-session ${item.id === state.sessionId ? "active" : ""}"
            data-session-id="${esc(item.id)}">
            <span class="pv-session-title">${esc(item.title)}</span>
            <span class="pv-session-preview">${esc(item.preview)}</span>
            <span class="pv-session-time">${esc(item.time)}</span>
          </button>`,
        )
        .join("");
      if (rows === "") return "";
      return `<div class="pv-session-group"><div class="pv-group-label">${group.label}</div>${rows}</div>`;
    })
    .join("");
  return body === ""
    ? `<div class="pv-empty small">No matching sessions.</div>`
    : body;
}

function sidebar(state: PreviewState): string {
  const body =
    state.sidebarView === "timeline"
      ? timelineSidebar(state)
      : `<button class="pv-new-session" data-new-session="true">
          <span>＋</span> New session
        </button>
        <label class="pv-search">
          <span>⌕</span>
          <input id="session-search" placeholder="Search sessions" spellcheck="false"
            value="${esc(state.sessionQuery)}">
        </label>
        <div class="pv-session-list" id="session-list">${sessionList(state)}</div>`;
  return `<aside class="pv-sidebar">
    ${projectPicker(state)}
    ${viewSwitch(state)}
    ${body}
    <div class="pv-sidebar-foot">
      <span class="pv-avatar tiny">Q</span>
      <span><b>Local preview</b><small>mock data · no API calls</small></span>
      <span class="pv-foot-dot"></span>
    </div>
  </aside>`;
}

function messageHTML(state: PreviewState, message: ChatMessage): string {
  if (message.role === "system") {
    return `<div class="pv-system">${esc(message.content)}</div>`;
  }
  if (message.role === "user") {
    const attachments = (message.attachments ?? [])
      .map(
        (file) =>
          `<span class="pv-attachment">▤ ${esc(file.name)} <small>${sizeText(file.size)}</small></span>`,
      )
      .join("");
    return `<div class="pv-msg user">
      <div class="pv-msg-body">
        <div class="pv-bubble">${rich(message.content)}</div>
        ${attachments ? `<div class="pv-msg-files">${attachments}</div>` : ""}
        <div class="pv-msg-meta">You · ${esc(message.at)}</div>
      </div>
      <span class="pv-avatar human">You</span>
    </div>`;
  }
  const task = message.taskId
    ? state.tasks.find((item) => item.id === message.taskId)
    : undefined;
  const taskCard =
    task === undefined
      ? ""
      : `<button class="pv-task-link" data-task-link="${esc(task.id)}">
          <span class="pv-dot ${statusClass(task.status)}"></span>
          <span><b>${esc(task.title)}</b><small>Task · ${TASK_STATUS_LABEL[task.status]}</small></span>
          <span class="pv-link-arrow">→</span>
        </button>`;
  const tool =
    message.tool === undefined
      ? ""
      : `<div class="pv-tool">
          <span class="pv-tool-icon">⌘</span>
          <span class="pv-tool-copy">
            <span><b>${esc(message.tool.name)}</b> <code>${esc(message.tool.target)}</code></span>
            <small>${esc(message.tool.detail)}</small>
          </span>
          <span class="pv-tool-state ${message.tool.status}">${message.tool.status === "ok" ? "Done" : message.tool.status === "running" ? "Running" : "Denied"}</span>
        </div>`;
  const thinking =
    message.thinking === undefined
      ? ""
      : `<details class="pv-thinking">
          <summary>Thought for 12s · effort ${effortLabel(state.settings.effort)}</summary>
          <p>${esc(message.thinking)}</p>
        </details>`;
  return `<div class="pv-msg assistant">
    <span class="pv-avatar agent">m.</span>
    <div class="pv-msg-body">
      <div class="pv-msg-head"><b>Reassay</b><span>${esc(message.at)}</span></div>
      ${thinking}
      <div class="pv-msg-text">${rich(message.content)}</div>
      ${tool}
      ${taskCard}
    </div>
  </div>`;
}

function composer(state: PreviewState): string {
  const attachments = state.attachments
    .map(
      (file) => `<span class="pv-attachment">▤ ${esc(file.name)}
        <small>${sizeText(file.size)}</small>
        <button type="button" data-detach="${esc(file.id)}" aria-label="Remove attachment">×</button>
      </span>`,
    )
    .join("");
  const models = MODELS[state.settings.provider]
    .map(
      (model) =>
        `<option value="${esc(model)}" ${model === state.settings.model ? "selected" : ""}>${esc(model)}</option>`,
    )
    .join("");
  return `<div class="pv-composer-wrap">
    <div class="pv-composer">
      ${attachments ? `<div class="pv-composer-files">${attachments}</div>` : ""}
      <textarea id="composer-input" rows="3" spellcheck="false"
        placeholder="Message Reassay… (Enter to send, Shift+Enter for newline)">${esc(state.draft)}</textarea>
      <div class="pv-composer-bar">
        <div class="pv-composer-tools">
          <button type="button" class="pv-chip-btn" id="attach">+ Attach</button>
          <input type="file" id="file-input" multiple hidden>
          <label class="pv-select"><span>provider</span>
            <select id="provider">
              ${PROVIDERS.map(
                (item) =>
                  `<option value="${item.id}" ${item.id === state.settings.provider ? "selected" : ""}>${item.label}</option>`,
              ).join("")}
            </select>
          </label>
          <label class="pv-select"><span>Model</span>
            <select id="model">${models}</select>
          </label>
          <label class="pv-select"><span>Effort</span>
            <select id="effort">
              ${EFFORTS.map(
                (item) =>
                  `<option value="${item.id}" ${item.id === state.settings.effort ? "selected" : ""}>${item.label}</option>`,
              ).join("")}
            </select>
          </label>
        </div>
        <button type="button" class="pv-send" id="send">Send <span>↵</span></button>
      </div>
      <div class="pv-composer-hint">Shell preview: messages stay on this page; no model calls.</div>
    </div>
  </div>`;
}

function chat(state: PreviewState): string {
  const session = sessionOf(state);
  const project = projectOf(state);
  const messages = state.messages.filter(
    (item) => item.sessionId === session?.id,
  );
  const body =
    messages.length === 0
      ? `<div class="pv-empty-chat">
          <div class="pv-empty-mark">m.</div>
          <h2>Start with a question</h2>
          <p>Pure frontend shell. Pick a direction, or type below.</p>
          <div class="pv-prompts">
            <button data-prompt="Check the task page empty state">Check the task page empty state</button>
            <button data-prompt="Show fork results in the right panel">Show fork results in the right panel</button>
            <button data-prompt="Summarize this round of API changes">Summarize this round of API changes</button>
          </div>
        </div>`
      : `<div class="pv-day">Today</div>${messages
          .map((message) => messageHTML(state, message))
          .join("")}`;
  return `<main class="pv-chat">
    <header class="pv-chat-head">
      <div>
        <div class="pv-kicker">${esc(project?.name ?? "")} / SESSION</div>
        <h1>${esc(session?.title ?? "New session")}</h1>
      </div>
      <div class="pv-chat-meta">
        <span class="pv-chip">${esc(providerLabel(state.settings.provider))}</span>
        <span class="pv-chip">${esc(state.settings.model)}</span>
        <span class="pv-chip">Effort ${effortLabel(state.settings.effort)}</span>
        <button class="pv-icon-btn" title="More">⋯</button>
      </div>
    </header>
    <div class="pv-chat-scroll" id="chat-scroll">
      <div class="pv-chat-inner">${body}</div>
    </div>
    ${composer(state)}
  </main>`;
}

function tickDetail(state: PreviewState, tick: Tick): string {
  const outcome =
    tick.outcome === "ok"
      ? "Done"
      : tick.outcome === "denied"
        ? "Denied"
        : "Partial";
  const files =
    tick.files.length === 0
      ? `<div class="pv-empty small">No file changes in this tick.</div>`
      : tick.files
          .map(
            (file) => `<div class="pv-file-row">
              <span class="pv-file-kind ${file.kind}">${file.kind === "added" ? "Added" : file.kind === "removed" ? "Removed" : "Modified"}</span>
              <code>${esc(file.path)}</code>
              <span class="pv-diffstat">${file.insertions ? `+${file.insertions}` : ""} ${file.deletions ? `−${file.deletions}` : ""}</span>
            </div>`,
          )
          .join("");
  const reads =
    tick.reads.length === 0
      ? `<div class="pv-empty small">No reads in this tick.</div>`
      : tick.reads
          .map(
            (read) => `<div class="pv-read-row">
              <code>${esc(read.path)}</code>
              <span>${esc(read.detail)}</span>
              <small>${(read.bytes / 1024).toFixed(1)} KB</small>
            </div>`,
          )
          .join("");
  return `<main class="pv-tick-detail">
    <header class="pv-tick-head">
      <button class="pv-back-chip" data-tick-back="true">← Back to chat</button>
      <div class="pv-kicker">TICK #${tick.index} · ${dayLabel(tick.at)} ${timeText(tick.at)} · <code>${esc(tick.snapshot)}</code></div>
      <h1>${esc(tick.title)}</h1>
      <p class="pv-tick-sub">${esc(tick.summary)}</p>
      <div class="pv-tick-chips">
        <span class="pv-chip">Task · ${esc(tick.taskTitle)}</span>
        <span class="pv-chip">intent · ${esc(tick.intent)}</span>
        <span class="pv-chip">${TICK_KIND_LABEL[tick.kind]}</span>
        <span class="pv-chip ${tick.outcome === "ok" ? "ok" : "warn"}">${outcome}</span>
      </div>
    </header>
    <div class="pv-tick-scroll">
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>Changed files</h3><span>${tick.files.length}</span></div>
        <div class="pv-rows">${files}</div>
      </div>
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>Reads</h3><span>${tick.reads.length}</span></div>
        <div class="pv-rows">${reads}</div>
      </div>
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>Tick record</h3><span>tick #${tick.index}</span></div>
        <div class="pv-kv"><span>Instructions</span><b>${tick.instructionCount}</b></div>
        <div class="pv-kv"><span>Outcome</span><b>${outcome}</b></div>
        <div class="pv-kv"><span>Snapshot</span><code>${esc(tick.snapshot)}</code></div>
        <div class="pv-kv"><span>task / intent</span><code>${esc(tick.taskId)} · ${esc(tick.intent)}</code></div>
      </div>
    </div>
  </main>`;
}

function browser(state: PreviewState): string {
  return `<div class="pv-browser">
    <form class="pv-browser-bar" id="browser-form">
      <button type="button" class="pv-icon-btn" title="Back">←</button>
      <button type="button" class="pv-icon-btn" title="Forward">→</button>
      <button type="submit" class="pv-icon-btn" title="Open">↻</button>
      <input id="browser-url" value="${esc(state.browserUrl)}" spellcheck="false"
        aria-label="Address">
      <button type="submit" class="pv-go">Open</button>
    </form>
    <div class="pv-browser-stage">
      <div class="pv-web-page">
        <div class="pv-web-top"><span>PREVIEW PAGE</span><span>No network</span></div>
        <div class="pv-web-kicker">REASSAY / LOCAL</div>
        <h2>Ship the UI first,<br>then the workflow.</h2>
        <p>This is a <code>${esc(state.browserUrl)}</code> local placeholder. Real browser and file preview will use this right panel.</p>
        <div class="pv-web-grid">
          <div><b>Task tracking</b><span>See running, waiting, and done tasks.</span></div>
          <div><b>Publish task</b><span>Fill title and notes; it lands in the task list.</span></div>
          <div><b>IDE</b><span>Top switch opens file tree + editor + terminal.</span></div>
        </div>
        <div class="pv-web-foot">Shell placeholder · replace when real pages land</div>
      </div>
    </div>
  </div>`;
}

function taskCard(task: Task): string {
  const priority = { low: "Low", normal: "Medium", high: "High" }[task.priority];
  return `<div class="pv-task ${task.status}" data-task-id="${esc(task.id)}" role="button" tabindex="0">
    <div class="pv-task-top">
      ${statusDot(task.status)}
      <b>${esc(task.title)}</b>
      <span class="pv-task-status ${statusClass(task.status)}">${TASK_STATUS_LABEL[task.status]}</span>
    </div>
    <p>${esc(task.description)}</p>
    <div class="pv-task-meta">${esc(task.executor)} · priority ${priority} · ${esc(task.updatedAt)}</div>
    <div class="pv-progress"><i style="width:${task.progress}%"></i></div>
  </div>`;
}

function taskDetail(state: PreviewState): string {
  const task = state.tasks.find((item) => item.id === state.taskDetailId);
  if (task === undefined) return "";
  const session = state.sessions.find((item) => item.id === task.sessionId);
  return `<div class="pv-task-detail">
    <div class="pv-detail-head"><span>Task detail</span>
      <button class="pv-icon-btn" data-task-close="true" aria-label="Close">×</button>
    </div>
    <h3>${esc(task.title)}</h3>
    <p>${esc(task.description)}</p>
    <div class="pv-kv"><span>Status</span><b>${TASK_STATUS_LABEL[task.status]}</b></div>
    <div class="pv-kv"><span>Executor</span><b>${esc(task.executor)}</b></div>
    <div class="pv-kv"><span>Progress</span><b>${task.progress}%</b></div>
    <div class="pv-kv"><span>ID</span><code>${esc(task.id)}</code></div>
    ${session ? `<button class="pv-ghost wide" data-session-id="${esc(session.id)}">Open linked session</button>` : ""}
  </div>`;
}

function tasks(state: PreviewState): string {
  const rows = state.tasks.filter(
    (item) => item.projectId === state.projectId,
  );
  const counts = {
    running: rows.filter((item) => item.status === "running").length,
    waiting: rows.filter((item) => item.status === "waiting").length,
    queued: rows.filter((item) => item.status === "queued").length,
  };
  return `<div class="pv-tasks">
    <div class="pv-panel-head">
      <div><div class="pv-kicker">TASK TRACKING</div><h2>Task tracking</h2></div>
      <button class="pv-ghost" data-goto-publish="true">+ Publish</button>
    </div>
    <div class="pv-task-summary">
      <span><b>${counts.running}</b> running</span>
      <span><b>${counts.waiting}</b> waiting</span>
      <span><b>${counts.queued}</b> queued</span>
    </div>
    <div class="pv-task-list">
      ${rows.length === 0 ? `<div class="pv-empty small">No tasks in this project yet.</div>` : rows.map(taskCard).join("")}
    </div>
    ${taskDetail(state)}
  </div>`;
}

function publish(state: PreviewState): string {
  return `<div class="pv-publish">
    <div class="pv-panel-head">
      <div><div class="pv-kicker">TASK PUBLISH</div><h2>Publish task</h2></div>
      <span class="pv-chip">Shell</span>
    </div>
    <p class="pv-panel-sub">Publishing adds it to this project’s task list and leaves a system message in the session.</p>
    <form id="publish-form">
      <label class="pv-field"><span>Title</span>
        <input id="publish-title" placeholder="e.g. Add empty state for the task inbox" autocomplete="off">
      </label>
      <label class="pv-field"><span>Description</span>
        <textarea id="publish-desc" rows="4" placeholder="What to do and how to accept it"></textarea>
      </label>
      <div class="pv-field-row">
        <label class="pv-field"><span>Executor</span>
          <select id="publish-executor">
            <option>deepseek-v4</option>
            <option>claude-sonnet-4.5</option>
            <option>gpt-5.2</option>
            <option>Unassigned</option>
          </select>
        </label>
        <label class="pv-field"><span>Priority</span>
          <select id="publish-priority">
            <option value="normal" selected>Medium</option>
            <option value="high">High</option>
            <option value="low">Low</option>
          </select>
        </label>
      </div>
      <div class="pv-form-error" id="publish-error" hidden>Title and description are required.</div>
      <button type="submit" class="pv-primary wide">Publish task</button>
    </form>
    <div class="pv-publish-note">Shell only inserts the task into the right list — no executor, no backend write.</div>
  </div>`;
}

function rightPanel(state: PreviewState): string {
  const tabs: Array<{ id: PreviewState["rightTab"]; label: string }> = [
    { id: "browser", label: "Browser" },
    { id: "tasks", label: "Tasks" },
    { id: "publish", label: "Publish" },
  ];
  const body =
    state.rightTab === "browser"
      ? browser(state)
      : state.rightTab === "tasks"
        ? tasks(state)
        : publish(state);
  return `<aside class="pv-right">
    <div class="pv-right-tabs" role="tablist">
      ${tabs
        .map(
          (tab) => `<button class="pv-right-tab ${state.rightTab === tab.id ? "active" : ""}"
            data-rtab="${tab.id}" role="tab" aria-selected="${state.rightTab === tab.id}">${tab.label}</button>`,
        )
        .join("")}
    </div>
    <div class="pv-right-body">${body}</div>
  </aside>`;
}

function tree(nodes: FileNode[], openFile: string, depth = 0): string {
  return nodes
    .map((node) => {
      if (node.kind === "dir") {
        return `<div class="pv-tree-dir" style="padding-left:${depth * 14}px">
          <span class="pv-tree-caret">⌄</span><span>${esc(node.name)}</span>
        </div>${tree(node.children ?? [], openFile, depth + 1)}`;
      }
      return `<button class="pv-tree-file ${node.path === openFile ? "active" : ""}"
        data-file-path="${esc(node.path)}" style="padding-left:${depth * 14 + 16}px">
        <span>${node.name.endsWith(".py") ? "Py" : node.name.endsWith(".md") ? "Md" : "Ts"}</span>
        ${esc(node.name)}
      </button>`;
    })
    .join("");
}

function findFile(nodes: FileNode[], path: string): FileNode | undefined {
  for (const node of nodes) {
    if (node.path === path) return node;
    const nested = findFile(node.children ?? [], path);
    if (nested !== undefined) return nested;
  }
  return undefined;
}

function highlight(line: string): string {
  const escaped = esc(line);
  const trimmed = line.trimStart();
  if (trimmed.startsWith("#") || trimmed.startsWith("//")) {
    return `<span class="pv-code-comment">${escaped}</span>`;
  }
  return escaped;
}

function editor(state: PreviewState): string {
  const file = findFile(state.files, state.openFile);
  const lines = (file?.content ?? "").split("\n");
  return `<main class="pv-ide-main">
    <div class="pv-editor-tabs">
      <div class="pv-editor-tab active"><span>${file?.name.endsWith(".py") ? "Py" : "Md"}</span>${esc(file?.name ?? "No file open")}<span>×</span></div>
      <div class="pv-editor-spacer"></div>
      <span class="pv-editor-path">${esc(file?.path ?? "")}</span>
    </div>
    <div class="pv-editor-body">
      <div class="pv-gutter">${lines.map((_, index) => `<span>${index + 1}</span>`).join("")}</div>
      <pre class="pv-code">${lines.map((line) => `<span class="pv-code-line">${highlight(line) || " "}</span>`).join("")}</pre>
    </div>
    <div class="pv-statusbar">
      <span>Python</span><span>UTF-8</span><span>Ln 1, Col 1</span>
      <span class="pv-statusbar-spacer"></span><span>Shell · read-only</span>
    </div>
    <div class="pv-terminal">
      <div class="pv-terminal-head"><span>Terminal</span><span>⌄</span></div>
      <pre><span class="pv-term-prompt">reassay@preview</span> <span class="pv-term-path">~/MyAgi</span>
$ uv run python -m reassay.kernel.server --state .state --paths docs --open
Reassay  http://127.0.0.1:60368
token    v4PK••••
state    C:\\Users\\Public\\WorkPlace\\MyAgi\\.state
<b>E2E OK</b> · 697 tests: 695 passed, 2 skipped</pre>
    </div>
  </main>`;
}

function ideExplorer(state: PreviewState): string {
  const project = projectOf(state);
  return `<aside class="pv-explorer">
    ${projectPicker(state)}
    <div class="pv-explorer-head"><span class="pv-kicker">EXPLORER</span><span>${esc(project?.name ?? "")}</span></div>
    <div class="pv-tree">${tree(state.files, state.openFile)}</div>
    <div class="pv-sidebar-foot">
      <span class="pv-avatar tiny">Q</span>
      <span><b>Read-only shell</b><small>No real filesystem</small></span>
      <span class="pv-foot-dot"></span>
    </div>
  </aside>`;
}

function ide(state: PreviewState): string {
  return `${ideExplorer(state)}${editor(state)}`;
}

export function renderPreview(state: PreviewState): string {
  const tick = state.ticks.find(
    (item) => item.id === state.selectedTickId && item.projectId === state.projectId,
  );
  const center =
    state.mode === "chat"
      ? tick === undefined
        ? chat(state)
        : tickDetail(state, tick)
      : "";
  return `<div class="pv-app" data-mode="${state.mode}">
    ${topbar(state)}
    <div class="pv-shell">
      ${state.mode === "chat" ? sidebar(state) : ide(state)}
      ${center}
      ${rightPanel(state)}
    </div>
  </div>`;
}

export function renderSessionList(state: PreviewState): string {
  return sessionList(state);
}

const TICK_KIND_LABEL: Record<TickKind, string> = {
  read: "Read",
  write: "Write",
  task: "Task",
  verify: "Verify",
  system: "System",
};

const TICK_RANGE_LABEL: Record<TickRange, string> = {
  today: "Today",
  "7d": "7 days",
  all: "All",
};

function timeText(at: number): string {
  return new Date(at * 1000).toLocaleTimeString("en-US", {
    hour: "2-digit",
    minute: "2-digit",
  });
}

function dayLabel(at: number): string {
  const date = new Date(at * 1000);
  const now = new Date();
  const start = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const startOfDay = new Date(
    date.getFullYear(),
    date.getMonth(),
    date.getDate(),
  );
  const diff = Math.round((start.getTime() - startOfDay.getTime()) / 86400000);
  if (diff === 0) return "Today";
  if (diff === 1) return "Yesterday";
  return `${date.toLocaleString('en-US', { month: 'short' })} ${date.getDate()}`;
}

function localDate(at: number): string {
  const date = new Date(at * 1000);
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

export function filteredTicks(state: PreviewState): Tick[] {
  const query = state.tickQuery.trim().toLowerCase();
  const now = Date.now();
  const startOfToday = new Date();
  startOfToday.setHours(0, 0, 0, 0);
  const start =
    state.tickRange === "today"
      ? startOfToday.getTime()
      : state.tickRange === "7d"
        ? now - 7 * 86400000
        : Number.NEGATIVE_INFINITY;
  return state.ticks
    .filter((tick) => tick.projectId === state.projectId)
    .filter((tick) =>
      state.tickDate === ""
        ? tick.at * 1000 >= start
        : localDate(tick.at) === state.tickDate,
    )
    .filter(
      (tick) => state.tickKind === "all" || tick.kind === state.tickKind,
    )
    .filter(
      (tick) =>
        query === "" ||
        [
          tick.taskTitle,
          tick.taskId,
          tick.intent,
          tick.title,
          tick.summary,
        ]
          .join(" ")
          .toLowerCase()
          .includes(query),
    )
    .sort((a, b) => b.at - a.at);
}

export function renderTickList(state: PreviewState): string {
  const all = filteredTicks(state);
  const visible = all.slice(0, state.tickLimit);
  if (visible.length === 0) {
    return `<div class="pv-empty small">No matching steps. Clear search or widen the time range.</div>`;
  }
  let previousDay = "";
  const rows = visible
    .map((tick) => {
      const day = dayLabel(tick.at);
      const divider =
        day === previousDay
          ? ""
          : `<div class="pv-group-label">${day}</div>`;
      previousDay = day;
      const changed = tick.files.length;
      const reads = tick.reads.length;
      return `${divider}<button class="pv-tick ${tick.id === state.selectedTickId ? "active" : ""}"
        data-tick-id="${esc(tick.id)}">
        <span class="pv-tick-top">
          <span class="pv-tick-time">${timeText(tick.at)}</span>
          <span class="pv-tick-kind ${tick.kind}">${TICK_KIND_LABEL[tick.kind]}</span>
          ${tick.outcome === "ok" ? "" : `<span class="pv-tick-outcome ${tick.outcome}">${tick.outcome === "denied" ? "Denied" : "Partial"}</span>`}
          <span class="pv-tick-no">#${tick.index}</span>
        </span>
        <span class="pv-tick-title">${esc(tick.title)}</span>
        <span class="pv-tick-meta">${esc(tick.taskTitle)} · ${changed} files · ${reads} reads</span>
      </button>`;
    })
    .join("");
  const more =
    all.length > state.tickLimit
      ? `<button class="pv-load-more" data-tick-more="true">Load more (${all.length - state.tickLimit})</button>`
      : "";
  return `${rows}${more}`;
}

function viewSwitch(state: PreviewState): string {
  return `<div class="pv-view-switch" role="tablist" aria-label="Sidebar view">
    <button class="${state.sidebarView === "sessions" ? "active" : ""}" data-sidebar-view="sessions">Sessions</button>
    <button class="${state.sidebarView === "timeline" ? "active" : ""}" data-sidebar-view="timeline">Timeline</button>
  </div>`;
}

function timelineSidebar(state: PreviewState): string {
  const all = filteredTicks(state);
  const shown = Math.min(all.length, state.tickLimit);
  const ranges: TickRange[] = ["today", "7d", "all"];
  return `<label class="pv-search">
      <span>⌕</span>
      <input id="tick-search" placeholder="Search task / intent / title" spellcheck="false"
        value="${esc(state.tickQuery)}">
    </label>
    <div class="pv-tick-filters">
      <div class="pv-range">
        ${ranges
          .map(
            (range) =>
              `<button class="${state.tickRange === range ? "active" : ""}" data-tick-range="${range}">${TICK_RANGE_LABEL[range]}</button>`,
          )
          .join("")}
      </div>
      <select id="tick-kind" class="pv-kind-select" aria-label="Step kind">
        <option value="all" ${state.tickKind === "all" ? "selected" : ""}>All kinds</option>
        <option value="write" ${state.tickKind === "write" ? "selected" : ""}>Write</option>
        <option value="read" ${state.tickKind === "read" ? "selected" : ""}>Read</option>
        <option value="task" ${state.tickKind === "task" ? "selected" : ""}>Task</option>
        <option value="verify" ${state.tickKind === "verify" ? "selected" : ""}>Verify</option>
      </select>
    </div>
    <label class="pv-date">
      <span>Date</span>
      <input type="date" id="tick-date" value="${esc(state.tickDate)}">
    </label>
    <div class="pv-tick-count">Latest ${shown} / ${all.length} ticks</div>
    <div class="pv-tick-list" id="tick-list">${renderTickList(state)}</div>`;
}
