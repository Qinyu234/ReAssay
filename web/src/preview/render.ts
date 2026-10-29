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
    <div class="pv-mode-switch" role="tablist" aria-label="工作模式">
      <button class="pv-mode ${state.mode === "chat" ? "active" : ""}"
        data-mode="chat" role="tab" aria-selected="${state.mode === "chat"}">对话</button>
      <button class="pv-mode ${state.mode === "ide" ? "active" : ""}"
        data-mode="ide" role="tab" aria-selected="${state.mode === "ide"}">IDE</button>
    </div>
    <div class="pv-top-right">
      <a class="pv-back" href="/">返回工作台</a>
      <span class="pv-local"><i></i>本地骨架</span>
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
        <b>${esc(project?.name ?? "未选择项目")}</b>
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
      { key: "today", label: "今天" },
      { key: "yesterday", label: "昨天" },
      { key: "earlier", label: "更早" },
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
    ? `<div class="pv-empty small">没有匹配的会话。</div>`
    : body;
}

function sidebar(state: PreviewState): string {
  const body =
    state.sidebarView === "timeline"
      ? timelineSidebar(state)
      : `<button class="pv-new-session" data-new-session="true">
          <span>＋</span> 新建会话
        </button>
        <label class="pv-search">
          <span>⌕</span>
          <input id="session-search" placeholder="搜索会话" spellcheck="false"
            value="${esc(state.sessionQuery)}">
        </label>
        <div class="pv-session-list" id="session-list">${sessionList(state)}</div>`;
  return `<aside class="pv-sidebar">
    ${projectPicker(state)}
    ${viewSwitch(state)}
    ${body}
    <div class="pv-sidebar-foot">
      <span class="pv-avatar tiny">Q</span>
      <span><b>本地预览</b><small>mock 数据 · 不调用 API</small></span>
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
        <div class="pv-msg-meta">你 · ${esc(message.at)}</div>
      </div>
      <span class="pv-avatar human">你</span>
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
          <span><b>${esc(task.title)}</b><small>任务 · ${TASK_STATUS_LABEL[task.status]}</small></span>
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
          <span class="pv-tool-state ${message.tool.status}">${message.tool.status === "ok" ? "完成" : message.tool.status === "running" ? "运行中" : "拒绝"}</span>
        </div>`;
  const thinking =
    message.thinking === undefined
      ? ""
      : `<details class="pv-thinking">
          <summary>思考了 12 秒 · 强度${effortLabel(state.settings.effort)}</summary>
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
        <button type="button" data-detach="${esc(file.id)}" aria-label="移除附件">×</button>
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
        placeholder="给 Reassay 发消息…（Enter 发送，Shift+Enter 换行）">${esc(state.draft)}</textarea>
      <div class="pv-composer-bar">
        <div class="pv-composer-tools">
          <button type="button" class="pv-chip-btn" id="attach">＋ 附件</button>
          <input type="file" id="file-input" multiple hidden>
          <label class="pv-select"><span>provider</span>
            <select id="provider">
              ${PROVIDERS.map(
                (item) =>
                  `<option value="${item.id}" ${item.id === state.settings.provider ? "selected" : ""}>${item.label}</option>`,
              ).join("")}
            </select>
          </label>
          <label class="pv-select"><span>模型</span>
            <select id="model">${models}</select>
          </label>
          <label class="pv-select"><span>思考</span>
            <select id="effort">
              ${EFFORTS.map(
                (item) =>
                  `<option value="${item.id}" ${item.id === state.settings.effort ? "selected" : ""}>${item.label}</option>`,
              ).join("")}
            </select>
          </label>
        </div>
        <button type="button" class="pv-send" id="send">发送 <span>↵</span></button>
      </div>
      <div class="pv-composer-hint">骨架预览：消息只存在当前页面，不会调用模型。</div>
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
          <h2>从一个问题开始</h2>
          <p>这是纯前端骨架。选一个方向，或者直接在下面输入。</p>
          <div class="pv-prompts">
            <button data-prompt="检查任务页的空态">检查任务页的空态</button>
            <button data-prompt="把 fork 结果展示在右栏">把 fork 结果展示在右栏</button>
            <button data-prompt="整理这轮的接口变更">整理这轮的接口变更</button>
          </div>
        </div>`
      : `<div class="pv-day">今天</div>${messages
          .map((message) => messageHTML(state, message))
          .join("")}`;
  return `<main class="pv-chat">
    <header class="pv-chat-head">
      <div>
        <div class="pv-kicker">${esc(project?.name ?? "")} / SESSION</div>
        <h1>${esc(session?.title ?? "新会话")}</h1>
      </div>
      <div class="pv-chat-meta">
        <span class="pv-chip">${esc(providerLabel(state.settings.provider))}</span>
        <span class="pv-chip">${esc(state.settings.model)}</span>
        <span class="pv-chip">思考 ${effortLabel(state.settings.effort)}</span>
        <button class="pv-icon-btn" title="更多">⋯</button>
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
      ? "完成"
      : tick.outcome === "denied"
        ? "被拒绝"
        : "部分完成";
  const files =
    tick.files.length === 0
      ? `<div class="pv-empty small">这一拍没有改动文件。</div>`
      : tick.files
          .map(
            (file) => `<div class="pv-file-row">
              <span class="pv-file-kind ${file.kind}">${file.kind === "added" ? "新增" : file.kind === "removed" ? "删除" : "修改"}</span>
              <code>${esc(file.path)}</code>
              <span class="pv-diffstat">${file.insertions ? `+${file.insertions}` : ""} ${file.deletions ? `−${file.deletions}` : ""}</span>
            </div>`,
          )
          .join("");
  const reads =
    tick.reads.length === 0
      ? `<div class="pv-empty small">这一拍没有读取记录。</div>`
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
      <button class="pv-back-chip" data-tick-back="true">← 回到对话</button>
      <div class="pv-kicker">TICK #${tick.index} · ${dayLabel(tick.at)} ${timeText(tick.at)} · <code>${esc(tick.snapshot)}</code></div>
      <h1>${esc(tick.title)}</h1>
      <p class="pv-tick-sub">${esc(tick.summary)}</p>
      <div class="pv-tick-chips">
        <span class="pv-chip">任务 · ${esc(tick.taskTitle)}</span>
        <span class="pv-chip">intent · ${esc(tick.intent)}</span>
        <span class="pv-chip">${TICK_KIND_LABEL[tick.kind]}</span>
        <span class="pv-chip ${tick.outcome === "ok" ? "ok" : "warn"}">${outcome}</span>
      </div>
    </header>
    <div class="pv-tick-scroll">
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>改动文件</h3><span>${tick.files.length}</span></div>
        <div class="pv-rows">${files}</div>
      </div>
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>读取</h3><span>${tick.reads.length}</span></div>
        <div class="pv-rows">${reads}</div>
      </div>
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>这一拍的记录</h3><span>tick #${tick.index}</span></div>
        <div class="pv-kv"><span>指令</span><b>${tick.instructionCount} 条</b></div>
        <div class="pv-kv"><span>结果</span><b>${outcome}</b></div>
        <div class="pv-kv"><span>快照</span><code>${esc(tick.snapshot)}</code></div>
        <div class="pv-kv"><span>task / intent</span><code>${esc(tick.taskId)} · ${esc(tick.intent)}</code></div>
      </div>
    </div>
  </main>`;
}

function browser(state: PreviewState): string {
  return `<div class="pv-browser">
    <form class="pv-browser-bar" id="browser-form">
      <button type="button" class="pv-icon-btn" title="后退">←</button>
      <button type="button" class="pv-icon-btn" title="前进">→</button>
      <button type="submit" class="pv-icon-btn" title="打开">↻</button>
      <input id="browser-url" value="${esc(state.browserUrl)}" spellcheck="false"
        aria-label="地址">
      <button type="submit" class="pv-go">打开</button>
    </form>
    <div class="pv-browser-stage">
      <div class="pv-web-page">
        <div class="pv-web-top"><span>PREVIEW PAGE</span><span>不发请求</span></div>
        <div class="pv-web-kicker">REASSAY / LOCAL</div>
        <h2>先把界面跑起来，<br>再谈流程。</h2>
        <p>这是 <code>${esc(state.browserUrl)}</code> 的本地占位页。真正的浏览器和文件预览会走右侧这块面板。</p>
        <div class="pv-web-grid">
          <div><b>任务追踪</b><span>运行中、等待、完成的任务都看得到。</span></div>
          <div><b>任务发布</b><span>填标题和说明，发布后进入任务列表。</span></div>
          <div><b>IDE</b><span>顶部切换后是文件树 + 编辑器 + 终端。</span></div>
        </div>
        <div class="pv-web-foot">骨架占位 · 真实页面接入时替换这一层</div>
      </div>
    </div>
  </div>`;
}

function taskCard(task: Task): string {
  const priority = { low: "低", normal: "中", high: "高" }[task.priority];
  return `<div class="pv-task ${task.status}" data-task-id="${esc(task.id)}" role="button" tabindex="0">
    <div class="pv-task-top">
      ${statusDot(task.status)}
      <b>${esc(task.title)}</b>
      <span class="pv-task-status ${statusClass(task.status)}">${TASK_STATUS_LABEL[task.status]}</span>
    </div>
    <p>${esc(task.description)}</p>
    <div class="pv-task-meta">${esc(task.executor)} · 优先级 ${priority} · ${esc(task.updatedAt)}</div>
    <div class="pv-progress"><i style="width:${task.progress}%"></i></div>
  </div>`;
}

function taskDetail(state: PreviewState): string {
  const task = state.tasks.find((item) => item.id === state.taskDetailId);
  if (task === undefined) return "";
  const session = state.sessions.find((item) => item.id === task.sessionId);
  return `<div class="pv-task-detail">
    <div class="pv-detail-head"><span>任务详情</span>
      <button class="pv-icon-btn" data-task-close="true" aria-label="关闭">×</button>
    </div>
    <h3>${esc(task.title)}</h3>
    <p>${esc(task.description)}</p>
    <div class="pv-kv"><span>状态</span><b>${TASK_STATUS_LABEL[task.status]}</b></div>
    <div class="pv-kv"><span>执行器</span><b>${esc(task.executor)}</b></div>
    <div class="pv-kv"><span>进度</span><b>${task.progress}%</b></div>
    <div class="pv-kv"><span>ID</span><code>${esc(task.id)}</code></div>
    ${session ? `<button class="pv-ghost wide" data-session-id="${esc(session.id)}">打开关联会话</button>` : ""}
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
      <div><div class="pv-kicker">TASK TRACKING</div><h2>任务追踪</h2></div>
      <button class="pv-ghost" data-goto-publish="true">＋ 发布</button>
    </div>
    <div class="pv-task-summary">
      <span><b>${counts.running}</b> 运行中</span>
      <span><b>${counts.waiting}</b> 等待</span>
      <span><b>${counts.queued}</b> 排队</span>
    </div>
    <div class="pv-task-list">
      ${rows.length === 0 ? `<div class="pv-empty small">这个项目还没有任务。</div>` : rows.map(taskCard).join("")}
    </div>
    ${taskDetail(state)}
  </div>`;
}

function publish(state: PreviewState): string {
  return `<div class="pv-publish">
    <div class="pv-panel-head">
      <div><div class="pv-kicker">TASK PUBLISH</div><h2>发布任务</h2></div>
      <span class="pv-chip">骨架</span>
    </div>
    <p class="pv-panel-sub">发布后进入本项目的任务追踪，并在当前会话里留一条系统消息。</p>
    <form id="publish-form">
      <label class="pv-field"><span>标题</span>
        <input id="publish-title" placeholder="例如：补任务收件箱的空态" autocomplete="off">
      </label>
      <label class="pv-field"><span>说明</span>
        <textarea id="publish-desc" rows="4" placeholder="要做什么、验收是什么"></textarea>
      </label>
      <div class="pv-field-row">
        <label class="pv-field"><span>执行器</span>
          <select id="publish-executor">
            <option>deepseek-v4</option>
            <option>claude-sonnet-4.5</option>
            <option>gpt-5.2</option>
            <option>未分配</option>
          </select>
        </label>
        <label class="pv-field"><span>优先级</span>
          <select id="publish-priority">
            <option value="normal" selected>中</option>
            <option value="high">高</option>
            <option value="low">低</option>
          </select>
        </label>
      </div>
      <div class="pv-form-error" id="publish-error" hidden>标题和说明都要填。</div>
      <button type="submit" class="pv-primary wide">发布任务</button>
    </form>
    <div class="pv-publish-note">骨架只把任务插进右侧列表，不启动执行器、不写后端。</div>
  </div>`;
}

function rightPanel(state: PreviewState): string {
  const tabs: Array<{ id: PreviewState["rightTab"]; label: string }> = [
    { id: "browser", label: "浏览器" },
    { id: "tasks", label: "任务" },
    { id: "publish", label: "发布" },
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
      <div class="pv-editor-tab active"><span>${file?.name.endsWith(".py") ? "Py" : "Md"}</span>${esc(file?.name ?? "未打开文件")}<span>×</span></div>
      <div class="pv-editor-spacer"></div>
      <span class="pv-editor-path">${esc(file?.path ?? "")}</span>
    </div>
    <div class="pv-editor-body">
      <div class="pv-gutter">${lines.map((_, index) => `<span>${index + 1}</span>`).join("")}</div>
      <pre class="pv-code">${lines.map((line) => `<span class="pv-code-line">${highlight(line) || " "}</span>`).join("")}</pre>
    </div>
    <div class="pv-statusbar">
      <span>Python</span><span>UTF-8</span><span>Ln 1, Col 1</span>
      <span class="pv-statusbar-spacer"></span><span>骨架 · 只读</span>
    </div>
    <div class="pv-terminal">
      <div class="pv-terminal-head"><span>终端</span><span>⌄</span></div>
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
      <span><b>只读骨架</b><small>没有真实文件系统</small></span>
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
  read: "读取",
  write: "写入",
  task: "任务",
  verify: "核验",
  system: "系统",
};

const TICK_RANGE_LABEL: Record<TickRange, string> = {
  today: "今天",
  "7d": "7 天",
  all: "全部",
};

function timeText(at: number): string {
  return new Date(at * 1000).toLocaleTimeString("zh-CN", {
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
  if (diff === 0) return "今天";
  if (diff === 1) return "昨天";
  return `${date.getMonth() + 1} 月 ${date.getDate()} 日`;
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
    return `<div class="pv-empty small">没有匹配的步骤。试试清空搜索或放宽时间。</div>`;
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
          ${tick.outcome === "ok" ? "" : `<span class="pv-tick-outcome ${tick.outcome}">${tick.outcome === "denied" ? "拒绝" : "部分"}</span>`}
          <span class="pv-tick-no">#${tick.index}</span>
        </span>
        <span class="pv-tick-title">${esc(tick.title)}</span>
        <span class="pv-tick-meta">${esc(tick.taskTitle)} · ${changed} 文件 · ${reads} 读取</span>
      </button>`;
    })
    .join("");
  const more =
    all.length > state.tickLimit
      ? `<button class="pv-load-more" data-tick-more="true">加载更多（${all.length - state.tickLimit}）</button>`
      : "";
  return `${rows}${more}`;
}

function viewSwitch(state: PreviewState): string {
  return `<div class="pv-view-switch" role="tablist" aria-label="左栏视图">
    <button class="${state.sidebarView === "sessions" ? "active" : ""}" data-sidebar-view="sessions">会话</button>
    <button class="${state.sidebarView === "timeline" ? "active" : ""}" data-sidebar-view="timeline">时间线</button>
  </div>`;
}

function timelineSidebar(state: PreviewState): string {
  const all = filteredTicks(state);
  const shown = Math.min(all.length, state.tickLimit);
  const ranges: TickRange[] = ["today", "7d", "all"];
  return `<label class="pv-search">
      <span>⌕</span>
      <input id="tick-search" placeholder="搜索 task / intent / 标题" spellcheck="false"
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
      <select id="tick-kind" class="pv-kind-select" aria-label="步骤类型">
        <option value="all" ${state.tickKind === "all" ? "selected" : ""}>全部类型</option>
        <option value="write" ${state.tickKind === "write" ? "selected" : ""}>写入</option>
        <option value="read" ${state.tickKind === "read" ? "selected" : ""}>读取</option>
        <option value="task" ${state.tickKind === "task" ? "selected" : ""}>任务</option>
        <option value="verify" ${state.tickKind === "verify" ? "selected" : ""}>核验</option>
      </select>
    </div>
    <label class="pv-date">
      <span>日期</span>
      <input type="date" id="tick-date" value="${esc(state.tickDate)}">
    </label>
    <div class="pv-tick-count">最近 ${shown} / ${all.length} 拍</div>
    <div class="pv-tick-list" id="tick-list">${renderTickList(state)}</div>`;
}
