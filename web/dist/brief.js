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
  /** **选仓库**：列出全部状态目录 + 哪一个当前选中。 */
  repos() {
    return request("/v1/repos");
  }
  /** **切仓库**。切换失败时后端不改指针，所以调用方拿到的还是原仓库。 */
  selectRepo(name) {
    return request("/v1/repos/select", {
      method: "POST",
      body: JSON.stringify({ name })
    });
  }
  /** 登记一个仓库（只登记，不切换）。 */
  addRepo(name, path, paths = []) {
    return request("/v1/repos", {
      method: "POST",
      body: JSON.stringify({ name, path, paths })
    });
  }
  /** **选时间段**：时间窗里有哪些快照（两端含）。 */
  moments(since, until) {
    const params = new URLSearchParams();
    if (since !== void 0) params.set("since", String(since));
    if (until !== void 0) params.set("until", String(until));
    const query = params.toString();
    return request(
      `/v1/snapshots${query ? `?${query}` : ""}`
    );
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
  fork(snapshotId, name) {
    return request(
      `/v1/snapshots/${encodeURIComponent(snapshotId)}/forks`,
      {
        method: "POST",
        body: JSON.stringify(name === void 0 ? {} : { name })
      }
    );
  }
  /**
   * **回滚 = 从这一拍 fork 一条新线**（父线不动）。
   *
   * 请求体只有一个名字：这条路由**不收指令、不收内容**，所以它不可能
   * 变成第二个写入入口。名字为空 = 让服务端起一个带随机后缀的。
   *
   * 非 2xx 一律抛 `ApiError`（`invalid_fork_name` / `not_found` /
   * `fork_open_failed`）——调用方必须把它显示出来，**不能用空结果冒充成功**。
   */
  forkFrom(snapshotId, name) {
    return request(
      `/v1/snapshots/${encodeURIComponent(snapshotId)}/forks`,
      {
        method: "POST",
        body: JSON.stringify({ name: name.trim() })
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
  /**
   * **只问一条**：它现在是不是还在等你决定。
   *
   * 收件箱要回答"我点了之后它怎么样了"，而列表接口只能按状态筛。
   * 这里拉 `state=all` 再按 id 找：单机的队列很短，为了一条详情加一条
   * 后端路由，不值得（能不改就不改）。找不到就是 `null`——**没取到 ≠ 不存在**，
   * 调用方要自己决定怎么说。
   */
  async approval(approvalId) {
    const listed = await this.approvals("all");
    return listed.approvals.find((row) => row.approval_id === approvalId) ?? null;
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
  /**
   * **一键跑一场实验**：起点 × 数据集 × 变量。
   *
   * `dataset.kind=history` 省略 `dataset` 就行——父线重放是最常见的用法。
   * `fit` 要给 `rows`（每行一条动作）或 `benchmark`（爬来的题目集）。
   *
   * `variables` 里给的是**变体名**，不是代码。表外的名字后端会 400
   * （`unknown_variant`），因为"任意实现"等于远程代码执行。
   */
  experiment(order) {
    return request("/v1/experiments", {
      method: "POST",
      body: JSON.stringify(order)
    });
  }
  /** **能换什么**：一张写死的变体表，外加每个变体证明什么。 */
  variants() {
    return request("/v1/experiments/variants");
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
    ${item("assay", "/assay", "Assay", "Surveillance-style replay: scrub a run, see what changed")}
    ${item("edit", "/edit", "Edit")}
    ${item("brief", "/brief", "Brief")}
    ${item("search", "/search", "Search", "Every content that ever existed, with its tick")}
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

// src/brief/main.ts
var USER_ID = "human:web";
var api = new Api();
var root = document.querySelector("#root");
if (root === null) throw new Error("root missing");
var metaToken = document.querySelector('meta[name="reassay-token"]')?.content ?? "";
var tasks = [];
var executions = [];
var workspacePaths = [];
var snapshotFiles = [];
var currentSnapshot = "";
var selectedTaskId = null;
var details = /* @__PURE__ */ new Map();
var detailsRequested = /* @__PURE__ */ new Set();
var detailBatch = 0;
var sentRows = [];
var draft = "";
var busy = false;
var inboxOpen = false;
var modelOpen = false;
var connected = false;
var statusText = "Connecting\u2026";
var statusTitle = "Checking the kernel connection.";
var readerPath = null;
var readerSnapshot = null;
var readerState = { kind: "none", text: "" };
var readerSeq = 0;
var paintScheduled = false;
function describe(error) {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}
function shortId(value) {
  return value.length > 13 ? `${value.slice(0, 13)}\u2026` : value;
}
function when(seconds) {
  const date = new Date(seconds * 1e3);
  const pad = (value) => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}
function fullTime(seconds) {
  return new Date(seconds * 1e3).toISOString();
}
function setStatus(text, title) {
  statusText = text;
  statusTitle = title ?? text;
}
function schedulePaint() {
  if (paintScheduled) return;
  paintScheduled = true;
  window.setTimeout(() => {
    paintScheduled = false;
    paint();
  }, 0);
}
function selectedTask() {
  if (selectedTaskId === null) return null;
  return tasks.find((task) => task.task_id === selectedTaskId) ?? null;
}
function executionsFor(taskId) {
  return executions.filter((row) => row.task_id === taskId);
}
function submittedFor(taskId) {
  return sentRows.filter((row) => row.taskId === taskId);
}
function messageItems(taskId) {
  const local = submittedFor(taskId);
  const byExecution = /* @__PURE__ */ new Map();
  for (const row of local) {
    if (row.executionId !== null) byExecution.set(row.executionId, row);
  }
  const used = /* @__PURE__ */ new Set();
  const items = [];
  for (const execution of executionsFor(taskId)) {
    const localRow = byExecution.get(execution.execution_id);
    if (localRow !== void 0) {
      used.add(localRow);
      items.push({
        at: execution.at,
        key: `e:${execution.execution_id}`,
        html: sentMarkup(localRow)
      });
    } else {
      items.push({
        at: execution.at,
        key: `e:${execution.execution_id}`,
        html: executionMarkup(execution)
      });
    }
  }
  const rest = local.filter((row) => !used.has(row)).sort((a, b) => a.at - b.at);
  for (const row of rest) {
    items.push({
      at: row.at,
      key: `s:${row.executionId ?? row.command}:${String(row.at)}`,
      html: sentMarkup(row)
    });
  }
  return items;
}
function subjectOf(raw) {
  if (raw === void 0 || raw === "") {
    return {
      label: "\u2014",
      cls: "unknown",
      title: "Subject not loaded from the execution record yet."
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
function statusLabel(status) {
  if (status === "succeeded") return "ok";
  return status;
}
function statusClass(status) {
  if (status === "succeeded") return "ok";
  if (status === "denied") return "denied";
  return "failed";
}
function taskClass(status) {
  if (status === "succeeded") return "ok";
  if (status === "open") return "wait";
  return "failed";
}
function refusedText(refusal, detail) {
  const code = refusal === "none" ? "" : refusal;
  if (code !== "" && detail !== "") return `${code} \u2014 ${detail}`;
  return code !== "" ? code : detail;
}
function executionMarkup(execution) {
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
    ${command !== null && command !== "" ? `<div class="cmd">${esc(command)}</div>` : `<div class="cmd fallback" title="The execution record does not carry the original command text.">${esc(execution.capability)}${execution.target === "" ? "" : ` <span class="target">${esc(execution.target)}</span>`}</div>`}
    ${failed && refusal !== "" ? `<div class="refusal">${esc(refusal)}</div>` : ""}
    <footer class="msg-meta">
      <span>${esc(execution.capability)}</span>
      ${execution.target === "" ? "" : `<span>${esc(execution.target)}</span>`}
      <span title="execution id">${esc(shortId(execution.execution_id))}</span>
    </footer>
  </article>`;
}
function sentMarkup(row) {
  const label = row.status === "ok" ? "sent \xB7 ok" : row.status === "denied" ? "denied" : row.status === "error" ? "send failed" : "failed";
  const cls = row.status === "ok" ? "ok" : row.status === "denied" ? "denied" : "failed";
  const notes = [];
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
    ${notes.length === 0 ? "" : `<div class="refusal">${notes.map((note) => esc(note)).join("<br>")}</div>`}
    ${row.approvalId === null ? "" : `<div class="refusal approval">Held for approval <code>${esc(
    shortId(row.approvalId)
  )}</code> \xB7 <a href="/authority">Review in Access</a></div>`}
    <footer class="msg-meta">
      <span>submitted by ${esc(USER_ID)}</span>
      ${row.executionId === null ? "" : `<span title="execution id">${esc(shortId(row.executionId))}</span>`}
    </footer>
  </article>`;
}
function workspacePrefixes() {
  const names = /* @__PURE__ */ new Set();
  for (const path of workspacePaths) {
    const head = path.split("/")[0] ?? "";
    if (head !== "") names.add(head);
  }
  return [...names].map((name) => ({
    name,
    files: snapshotFiles.filter(
      (path) => path === name || path.startsWith(`${name}/`)
    ).length
  })).sort((a, b) => a.name.localeCompare(b.name));
}
function workspaceMarkup() {
  const prefixes = workspacePrefixes();
  return `<section class="workspace">
    <h2 title="Top-level prefixes of view.paths">Workspace</h2>
    ${prefixes.length === 0 ? `<p class="empty">No workspace paths.</p>` : prefixes.map(
    (entry) => `<div class="prefix" title="${esc(
      `${String(entry.files)} file${entry.files === 1 ? "" : "s"} in the current snapshot under this top-level prefix`
    )}">
                  <span class="prefix-name">${esc(entry.name)}</span>
                  <span class="prefix-count">${entry.files}</span>
                </div>`
  ).join("")}
  </section>`;
}
function sessionsMarkup() {
  const ordered = tasks.slice().sort(
    (a, b) => b.created_at - a.created_at || a.task_id.localeCompare(b.task_id)
  );
  return `<section class="sessions">
    <h2>Sessions <span class="count">${tasks.length}</span>
      <button type="button" class="ghost" data-action="new-session"
        title="Create a session \u2014 a task on the shared fabric">+ New</button>
    </h2>
    ${ordered.length === 0 ? `<p class="empty">No sessions yet.</p>` : `<div class="session-list">${ordered.map(
    (task) => `<button type="button" class="session${task.task_id === selectedTaskId ? " on" : ""}" data-action="select-session" data-id="${esc(task.task_id)}"
                aria-current="${task.task_id === selectedTaskId ? "true" : "false"}"
                title="${esc(
      `${task.task_id}
status: ${task.status}
${String(task.executions)} execution(s)`
    )}">
                <span class="session-name">${esc(task.name)}</span>
                <span class="session-meta">
                  <code>${esc(shortId(task.task_id))}</code>
                  <span>${task.executions} exec</span>
                  <span class="badge ${taskClass(task.status)}">${esc(task.status)}</span>
                </span>
              </button>`
  ).join("")}</div>`}
  </section>`;
}
function threadMarkup(task) {
  const rows = executionsFor(task.task_id);
  const items = messageItems(task.task_id);
  const truncated = task.executions > rows.length;
  return `<section class="thread">
    <header class="thread-head">
      <div class="thread-title">
        <div class="thread-name">${esc(task.name)}</div>
        <div class="thread-meta">
          <code>${esc(shortId(task.task_id))}</code>
          <span aria-hidden="true">\xB7</span>
          <span>${task.executions} ${task.executions === 1 ? "execution" : "executions"}</span>
          <span aria-hidden="true">\xB7</span>
          <span>created ${esc(when(task.created_at))}</span>
        </div>
      </div>
      <span class="badge ${taskClass(task.status)}">${esc(task.status)}</span>
    </header>
    <div class="stream" id="stream" aria-label="Execution messages">
      ${truncated ? `<p class="stream-note">This session has ${task.executions} executions;
            the view window shows the most recent ${rows.length}.</p>` : ""}
      ${items.length === 0 ? `<p class="stream-empty">No executions yet. Send an instruction below to start the record.</p>` : items.map((item) => item.html).join("")}
    </div>
    <form class="composer" id="composer">
      <label class="composer-label" for="composer-input">Instruction</label>
      <textarea id="composer-input" name="command" rows="3" spellcheck="false"
        placeholder="Delegate one instruction \u2014 e.g. write docs/note.md &quot;\u2026&quot;">${esc(
    draft
  )}</textarea>
      <div class="composer-row">
        <span class="composer-hint">Enter sends \xB7 Shift+Enter for a newline. Submitted as <code>${esc(
    USER_ID
  )}</code>.</span>
        <button type="submit" class="primary" id="send" ${busy || draft.trim() === "" ? "disabled" : ""}>${busy ? "Sending\u2026" : "Send"}</button>
      </div>
    </form>
  </section>`;
}
function emptyCenterMarkup() {
  return `<section class="thread empty-thread">
    <div class="center-empty">
      <div class="kicker">Brief</div>
      <h1>Select a session, or create one</h1>
      <p>A session is a task on the shared fabric. Brief is a delegate station:
      send one instruction, and the stream shows the real execution record \u2014 not a
      model conversation.</p>
      <button type="button" class="primary" data-action="new-session">New session</button>
      ${tasks.length === 0 ? `<p class="muted">No sessions yet.</p>` : `<p class="muted">${tasks.length} session${tasks.length === 1 ? "" : "s"} available in the left rail.</p>`}
    </div>
  </section>`;
}
function readerText() {
  switch (readerState.kind) {
    case "none":
      return "Select a file to read.";
    case "loading":
      return `Loading ${readerPath ?? ""}\u2026`;
    case "text":
      return readerState.text === "" ? "(empty file)" : readerState.text;
    case "error":
      return readerState.text;
  }
}
function readerClass() {
  if (readerState.kind === "text") {
    return readerState.text === "" ? "empty" : "text";
  }
  return readerState.kind;
}
function browserMarkup() {
  return `<aside class="right">
    <section class="model">
      <div class="panel-label">Model</div>
      <button type="button" class="model-picker" data-action="toggle-model"
        aria-expanded="${modelOpen ? "true" : "false"}"
        title="No model backend is wired in this build. Brief submits commands as human:web and shows the execution record; it never fabricates model output.">
        <span class="model-name"><span class="model-dot" aria-hidden="true"></span>Human (this build)</span>
        <span class="caret" aria-hidden="true">\u25BE</span>
      </button>
      ${modelOpen ? `<p class="model-note">No model provider, model, or thinking/effort setting is
            wired in this build. There is no model output to show \u2014 the messages are
            execution records. Connecting a model backend is future work.</p>` : ""}
    </section>
    <section class="browser">
      <h2>Browser <span class="count">${snapshotFiles.length}</span></h2>
      ${snapshotFiles.length === 0 ? `<p class="empty">No files in the current snapshot.</p>` : `<div class="file-list">${snapshotFiles.map(
    (path) => `<button type="button" class="file${path === readerPath ? " on" : ""}" data-action="open-file" data-path="${esc(path)}"
                  title="${esc(path)}">${esc(path)}</button>`
  ).join("")}</div>`}
    </section>
    <section class="reader">
      <h2>Reader
        <span class="reader-path" title="${esc(readerPath ?? "No file open")}">${esc(
    readerPath ?? "No file open"
  )}</span>
        ${readerSnapshot === null ? "" : `<span class="reader-snap" title="Snapshot this text was read from">${esc(
    shortId(readerSnapshot)
  )}</span>`}
      </h2>
      <pre class="reader-body ${readerClass()}">${esc(readerText())}</pre>
    </section>
  </aside>`;
}
function paint(scroll = "keep") {
  const streamEl = document.querySelector("#stream");
  const previousTop = streamEl?.scrollTop ?? 0;
  const wasAtBottom = streamEl === null || streamEl.scrollHeight - streamEl.scrollTop - streamEl.clientHeight < 24;
  const box = document.querySelector("#composer-input");
  const hadFocus = box !== null && document.activeElement === box;
  const caret = box?.selectionStart ?? draft.length;
  const task = selectedTask();
  root.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    ${faceNav("brief")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status" id="status" title="${esc(statusTitle)}">
      <span class="conn ${connected ? "on" : "off"}" aria-hidden="true"></span><span class="status-text">${esc(
    statusText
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
  const nextBox = document.querySelector("#composer-input");
  if (nextBox !== null) {
    nextBox.value = draft;
    if (hadFocus) {
      nextBox.focus();
      const position = Math.min(caret, draft.length);
      nextBox.setSelectionRange(position, position);
    }
  }
  if (task !== null) requestDetails(executionsFor(task.task_id));
  const nextStream = document.querySelector("#stream");
  if (nextStream !== null) {
    nextStream.scrollTop = scroll === "bottom" || wasAtBottom ? nextStream.scrollHeight : previousTop;
  }
}
function requestDetails(rows) {
  const wanted = rows.filter(
    (row) => !details.has(row.execution_id) && !detailsRequested.has(row.execution_id)
  );
  if (wanted.length === 0) return;
  detailBatch += wanted.length;
  for (const row of wanted) {
    detailsRequested.add(row.execution_id);
    void api.execution(row.execution_id).then((detail) => {
      details.set(row.execution_id, {
        subject: detail.instruction.subject,
        command: detail.instruction.command ?? null
      });
    }).catch(() => {
    }).finally(() => {
      detailBatch -= 1;
      if (detailBatch === 0) schedulePaint();
    });
  }
}
function applyView(view) {
  tasks = view.tasks;
  executions = view.executions;
  workspacePaths = view.paths.slice().sort((a, b) => a.localeCompare(b));
  const current = view.snapshots.find(
    (snapshot) => snapshot.snapshot_id === view.current
  );
  snapshotFiles = (current?.versions.map((version) => version.path) ?? current?.paths ?? view.paths).slice().sort((a, b) => a.localeCompare(b));
  currentSnapshot = view.current;
  if (selectedTaskId !== null && !tasks.some((task) => task.task_id === selectedTaskId)) {
    selectedTaskId = null;
  }
}
async function refresh() {
  const view = await api.view(50);
  applyView(view);
  connected = true;
  if (readerPath !== null && readerSnapshot !== currentSnapshot) {
    await openFile(readerPath);
  }
}
async function checkHealth() {
  try {
    const response = await fetch("/v1/health", {
      headers: { Authorization: `Bearer ${metaToken}` }
    });
    return response.ok;
  } catch {
    return false;
  }
}
function selectSession(taskId) {
  const task = tasks.find((row) => row.task_id === taskId);
  if (task === void 0) return;
  selectedTaskId = taskId;
  setStatus(`Session ${shortId(taskId)} \xB7 ${task.status}`, taskId);
  paint("bottom");
}
async function createSession() {
  if (busy) return;
  const answer = window.prompt("Name this session", "Brief session");
  if (answer === null) return;
  const name = answer.trim() === "" ? "Brief session" : answer.trim();
  busy = true;
  setStatus("Creating session\u2026");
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
function fileErrorText(error, path) {
  if (error instanceof ApiError) {
    if (error.status === 404) {
      return `Not in this snapshot: ${path}

404 \xB7 ${error.code}
The path is in the workspace list, but this snapshot stores no file there.`;
    }
    return `${String(error.status)} \xB7 ${error.code}
${error.message}`;
  }
  return `Could not read ${path}: ${describe(error)}`;
}
async function openFile(path) {
  if (path === "") return;
  readerPath = path;
  if (currentSnapshot === "") {
    readerSnapshot = null;
    readerState = {
      kind: "error",
      text: "No snapshot is available. The kernel did not return a current snapshot."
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
async function send() {
  const task = selectedTask();
  const command = draft.trim();
  if (busy || task === null || command === "") return;
  busy = true;
  setStatus("Submitting\u2026");
  paint();
  let result;
  try {
    result = await api.submit({
      user_id: USER_ID,
      command,
      task_id: task.task_id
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
        at: Date.now() / 1e3
      }
    ];
    setStatus(message, message);
    paint("bottom");
    return;
  }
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
      at: Date.now() / 1e3
    }
  ];
  const summary = result.status === "ok" ? `Sent \xB7 ${shortId(result.execution_id)}` : result.status === "denied" ? `Denied \xB7 ${result.refusal !== "" ? result.refusal : "refused"}${approvalId === null ? "" : " \u2014 awaiting approval"}` : `Failed \xB7 ${result.reason ?? result.refusal}`;
  setStatus(summary, describeResult(result));
  try {
    await refresh();
    setStatus(summary, describeResult(result));
  } catch (error) {
    if (!(error instanceof ApiError)) connected = false;
    setStatus(`${summary} \xB7 view refresh failed: ${describe(error)}`);
  }
  busy = false;
  paint("bottom");
}
function describeResult(result) {
  const parts = [result.status];
  if (result.refusal !== "" && result.refusal !== "none") {
    parts.push(result.refusal);
  }
  if (result.reason !== null && result.reason !== "") parts.push(result.reason);
  if (result.detail !== "") parts.push(result.detail);
  return parts.join(" \xB7 ");
}
root.addEventListener("click", (event) => {
  const target = event.target;
  if (target.closest("#inbox") !== null) {
    inboxOpen = !inboxOpen;
    paint();
    return;
  }
  const trigger = target.closest("[data-action]");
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
  const sendButton = document.querySelector("#send");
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
async function boot() {
  paint();
  connected = await checkHealth();
  try {
    await refresh();
    connected = true;
    setStatus(
      `Ready \xB7 ${tasks.length} session${tasks.length === 1 ? "" : "s"}`,
      "Connected to the kernel."
    );
  } catch (error) {
    connected = false;
    setStatus(`offline \u2014 ${describe(error)}`, describe(error));
  }
  paint();
}
paint();
void boot();
//# sourceMappingURL=brief.js.map
