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

// src/brief/main.ts
var api = new Api();
var root = document.querySelector("#root");
if (root === null) throw new Error("root missing");
var PROJECT = { id: "workspace", name: "Workspace", path: "." };
var sessions = [
  { id: "s1", title: "Default session" }
];
var sessionId = "s1";
var messages = [
  {
    role: "system",
    text: "Brief spike: composer creates a published task; agent loop not wired yet."
  }
];
var tasks = [];
var viewFiles = [];
var snapshotId = null;
var filePath = null;
var fileText = "";
var inboxOpen = false;
var busy = false;
var statusText = "Connecting\u2026";
var provider = "local";
var model = "default";
var effort = "medium";
var browserUrl = "";
function paint() {
  const session = sessions.find((s) => s.id === sessionId) ?? sessions[0];
  root.innerHTML = `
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
      ${sessions.map(
    (s) => `<button type="button" class="item${s.id === session.id ? " on" : ""}" data-session="${esc(s.id)}">${esc(s.title)}</button>`
  ).join("")}
      <button type="button" class="item" id="new-session">+ New session</button>
    </aside>
    <section class="center">
      <div class="stream">
        ${messages.map(
    (m) => `<div class="bubble ${esc(m.role)}">${esc(m.text)}</div>`
  ).join("")}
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
        <textarea id="prompt" placeholder="Short brief for the agent\u2026" ${busy ? "disabled" : ""}></textarea>
        <div class="row">
          <button type="button" class="primary" id="send" ${busy ? "disabled" : ""}>Send</button>
        </div>
      </div>
    </section>
    <aside class="right">
      <h2>Browser</h2>
      <div class="browser">
        <input type="url" id="url" placeholder="https://\u2026" value="${esc(browserUrl)}">
        <div class="frame">${browserUrl ? esc(browserUrl) : "URL preview stub \u2014 no embedded webview in this spike."}</div>
      </div>
      <h2>Readable files</h2>
      <div class="files">
        ${viewFiles.length === 0 ? `<div class="meta" style="padding:8px 12px">No files in snapshot.</div>` : viewFiles.map(
    (p) => `<button type="button" class="file${p === filePath ? " on" : ""}" data-path="${esc(p)}">${esc(p)}</button>`
  ).join("")}
      </div>
      <div class="file-view">${esc(fileText || (filePath ? "(empty)" : "Select a file."))}</div>
    </aside>
  </div>`;
  bind();
}
function bind() {
  document.querySelector("#inbox")?.addEventListener("click", () => {
    inboxOpen = !inboxOpen;
    paint();
  });
  document.querySelector("#new-session")?.addEventListener("click", () => {
    const id = `s${sessions.length + 1}`;
    sessions = [...sessions, { id, title: `Session ${sessions.length + 1}` }];
    sessionId = id;
    messages = [
      { role: "system", text: `Started ${id}. Composer still publishes a task only.` }
    ];
    paint();
  });
  for (const btn of document.querySelectorAll("[data-session]")) {
    btn.addEventListener("click", () => {
      sessionId = btn.dataset.session;
      paint();
    });
  }
  for (const btn of document.querySelectorAll(".file[data-path]")) {
    btn.addEventListener("click", () => void openFile(btn.dataset.path));
  }
  document.querySelector("#provider")?.addEventListener("change", (e) => {
    provider = e.target.value;
  });
  document.querySelector("#model")?.addEventListener("change", (e) => {
    model = e.target.value;
  });
  document.querySelector("#effort")?.addEventListener("change", (e) => {
    effort = e.target.value;
  });
  document.querySelector("#url")?.addEventListener("change", (e) => {
    browserUrl = e.target.value.trim();
    paint();
  });
  document.querySelector("#send")?.addEventListener("click", () => void sendBrief());
}
async function refresh() {
  const view = await api.view(20);
  snapshotId = view.current;
  tasks = view.tasks;
  const snap = view.snapshots.find((s) => s.snapshot_id === view.current);
  viewFiles = (snap?.versions.map((v) => v.path) ?? snap?.paths ?? []).slice().sort();
  statusText = `Snapshot ${view.current.slice(0, 10)}\u2026 \xB7 ${tasks.length} tasks`;
}
async function openFile(path) {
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
async function sendBrief() {
  const box = document.querySelector("#prompt");
  const text = box?.value.trim() ?? "";
  if (!text || busy) return;
  busy = true;
  paint();
  messages = [...messages, { role: "user", text }];
  if (box) box.value = "";
  try {
    const name = text.length > 48 ? `${text.slice(0, 45)}\u2026` : text;
    const task = await api.createTask(
      `[brief:${provider}/${model}/${effort}] ${name}`
    );
    await refresh();
    messages = [
      ...messages,
      {
        role: "assistant",
        text: `Published task ${task.task_id} (${task.status}). Agent execution not wired in this spike.`
      }
    ];
    statusText = `Task ${task.task_id.slice(0, 8)}\u2026`;
  } catch (error) {
    messages = [
      ...messages,
      {
        role: "system",
        text: error instanceof ApiError ? `${error.code}: ${error.message}` : String(error)
      }
    ];
    statusText = "Send failed";
  } finally {
    busy = false;
    paint();
  }
}
async function boot() {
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
        text: error instanceof ApiError ? error.message : String(error)
      }
    ];
    paint();
  }
}
void boot();
//# sourceMappingURL=brief.js.map
