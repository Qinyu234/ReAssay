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
  task(taskId2) {
    return request(`/v1/tasks/${encodeURIComponent(taskId2)}`);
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

// src/command.ts
function buildCommand(target, data) {
  if (data.includes('"')) {
    throw new Error("Content contains double quotes \u2014 replace them before writing.");
  }
  return `write ${target} "${data}"`;
}

// src/diff.ts
var DIFF_LIMIT = 600;
function split(text) {
  if (text === "") return [];
  const lines = text.split("\n");
  if (lines.length > 0 && lines[lines.length - 1] === "") lines.pop();
  return lines;
}
function lcs(a, b) {
  let start = 0;
  while (start < a.length && start < b.length && a[start] === b[start]) {
    start += 1;
  }
  let endA = a.length;
  let endB = b.length;
  while (endA > start && endB > start && a[endA - 1] === b[endB - 1]) {
    endA -= 1;
    endB -= 1;
  }
  const out = a.slice(0, start).map((text) => ({ kind: "same", text }));
  const midA = a.slice(start, endA);
  const midB = b.slice(start, endB);
  const n = midA.length;
  const m = midB.length;
  if (n * m > DIFF_LIMIT * DIFF_LIMIT) {
    for (const text of midA) out.push({ kind: "del", text });
    for (const text of midB) out.push({ kind: "add", text });
  } else {
    const table = Array.from(
      { length: n + 1 },
      () => new Array(m + 1).fill(0)
    );
    for (let i2 = n - 1; i2 >= 0; i2 -= 1) {
      for (let j2 = m - 1; j2 >= 0; j2 -= 1) {
        table[i2][j2] = midA[i2] === midB[j2] ? table[i2 + 1][j2 + 1] + 1 : Math.max(table[i2 + 1][j2], table[i2][j2 + 1]);
      }
    }
    let i = 0;
    let j = 0;
    while (i < n && j < m) {
      if (midA[i] === midB[j]) {
        out.push({ kind: "same", text: midA[i] });
        i += 1;
        j += 1;
      } else if (table[i + 1][j] >= table[i][j + 1]) {
        out.push({ kind: "del", text: midA[i] });
        i += 1;
      } else {
        out.push({ kind: "add", text: midB[j] });
        j += 1;
      }
    }
    while (i < n) out.push({ kind: "del", text: midA[i++] });
    while (j < m) out.push({ kind: "add", text: midB[j++] });
  }
  for (const text of a.slice(endA)) out.push({ kind: "same", text });
  return out;
}
function lineDiff(before, after) {
  return lcs(split(before), split(after));
}

// src/render.ts
function esc(value) {
  return value.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");
}
function short(value, length = 10) {
  return value.slice(0, length);
}
function factText(payload) {
  try {
    const parsed = JSON.parse(payload);
    for (const key of ["reported", "detail", "error", "target", "note"]) {
      const value = parsed[key];
      if (typeof value === "string" && value.trim() !== "") return value;
    }
    return payload;
  } catch {
    return payload;
  }
}
var MARKS = {
  open: "\u25CB",
  succeeded: "\u2713",
  failed: "\u2717",
  hangup: "\u23F8"
};
function statusMark(status) {
  return MARKS[status] ?? "\u25CB";
}
function timeText(at) {
  const date = new Date(at * 1e3);
  if (Number.isNaN(date.getTime())) return "\u2014";
  return date.toLocaleString("en-US", { hour12: false });
}
function taskRow(task, active) {
  const selected2 = task.task_id === active ? " selected" : "";
  return `<button class="row task${selected2}" data-task="${esc(task.task_id)}">
    <span class="kind ${esc(task.status)}">${statusMark(task.status)}</span>
    <span class="path">${esc(task.name)}</span>
    <span class="blob">${task.executions} exec \xB7 ${esc(task.status)} \xB7 ${esc(timeText(task.created_at))}</span>
  </button>`;
}
function executionRow(row) {
  const extra = row.refusal !== "none" && row.refusal !== "" ? `${row.status} \xB7 ${row.refusal}` : row.status;
  return `<button class="row exec" data-exec="${esc(row.execution_id)}" title="${esc(row.detail)}">
    <span class="kind ${esc(row.status)}">${statusMark(row.status)}</span>
    <span class="path">${esc(row.capability)} ${esc(row.target)}</span>
    <span class="blob">${esc(extra)} \xB7 ${esc(timeText(row.at))} \xB7 details</span>
  </button>`;
}
function renderTasksTab(view2, active, detail) {
  if (view2.tasks.length === 0) {
    return empty("No tasks yet. Create one with \uFF0B in the header; writes attach to it.");
  }
  const list = view2.tasks.map((task) => taskRow(task, active)).join("");
  const current = detail !== null && detail.task.task_id === active ? detail : null;
  const executions = current === null ? active === null ? empty("Select a task to view executions.") : '<div class="empty">Loading executions\u2026</div>' : current.executions.length === 0 ? empty("This task has no executions yet.") : `<div class="rows">${current.executions.slice().reverse().map(executionRow).join("")}</div>`;
  const heading = current === null ? "Executions" : `Executions \xB7 <span class="task-title">${esc(current.task.name)}</span> (${current.task.executions})`;
  return `<div class="section-title">Tasks (${view2.tasks.length})</div>
    <div class="rows">${list}</div>
    <div class="section-title" style="margin-top:18px">${heading}</div>${executions}`;
}
function changeRow(change) {
  const before = change.before_blob ? short(change.before_blob, 8) : "\u2014";
  const after = change.after_blob ? short(change.after_blob, 8) : "\u2014";
  return `<button class="row change" data-diff="${esc(change.path)}" data-kind="${esc(change.kind)}">
    <span class="kind ${esc(change.kind)}">${esc(change.kind)}</span>
    <span class="path">${esc(change.path)}</span>
    <span class="blob">${esc(before)} \u2192 ${esc(after)} \xB7 compare</span>
  </button>`;
}
function empty(text) {
  return `<div class="empty">${esc(text)}</div>`;
}
function renderSnapshots(view2, selected2) {
  return view2.snapshots.slice().reverse().map((snapshot) => {
    const current = snapshot.snapshot_id === view2.current ? '<span class="tag current">Current</span>' : "";
    const classes = [
      "snapshot",
      snapshot.snapshot_id === selected2 ? "selected" : ""
    ].filter(Boolean).join(" ");
    return `<button class="${classes}" data-snapshot="${esc(snapshot.snapshot_id)}">
        <div class="snapshot-top">
          <span class="snapshot-ord">${snapshot.ordinal}</span>
          <span class="snapshot-id">${esc(short(snapshot.snapshot_id, 12))}</span>
          ${current}
        </div>
        <div class="snapshot-meta">
          <span>${snapshot.changes.length} changes</span>
          <span>${snapshot.paths.length} files</span>
        </div>
      </button>`;
  }).join("");
}
function renderContent(view2, snapshot, tab2) {
  if (snapshot === null) return empty("No snapshots yet.");
  if (tab2 === "diff") {
    if (snapshot.changes.length === 0) return empty("This snapshot has no changes.");
    return `<div class="section-title">Compared to parent</div><div class="rows">${snapshot.changes.map(changeRow).join("")}</div>`;
  }
  if (tab2 === "facts") {
    if (view2.facts.length === 0) return empty("No facts yet.");
    return `<div class="section-title">Recent facts \xB7 append-only</div><div class="rows">${view2.facts.slice().reverse().map(
      (fact) => `<div class="row">
          <span class="kind">${esc(fact.kind)}</span>
          <span class="path">${esc(factText(fact.payload))}</span>
          <span class="blob">${esc(fact.subject)} \xB7 #${fact.seq}</span>
        </div>`
    ).join("")}</div>`;
  }
  if (tab2 === "pending") {
    if (view2.pending.length === 0) return empty("No actions waiting to converge.");
    return `<div class="section-title">Pending actions</div><div class="rows">${view2.pending.map(
      (action) => `<div class="row">
          <span class="kind">${esc(action.state)}</span>
          <span class="path">${esc(action.capability)} ${esc(action.target)}</span>
          <span class="blob">${esc(short(action.action_id, 12))}</span>
        </div>`
    ).join("")}</div>`;
  }
  const files = snapshot.versions.map(
    (version) => `<button class="row file" data-file="${esc(version.path)}">
        <span class="kind">${esc(short(version.blob, 8))}</span>
        <span class="path">${esc(version.path)}</span>
        <span class="blob">View</span>
      </button>`
  ).join("");
  const changes = snapshot.changes.length === 0 ? empty("This snapshot has no changes.") : `<div class="rows">${snapshot.changes.map(changeRow).join("")}</div>`;
  return `<div class="section-title">Files (${snapshot.paths.length})</div>${files ? `<div class="rows">${files}</div>` : empty("Empty snapshot")}<div class="section-title" style="margin-top:18px">Changes in this snapshot</div>${changes}`;
}
function renderContext(view2, snapshot) {
  const paths = view2.paths.length ? view2.paths.map((path) => `<div>${esc(path)}</div>`).join("") : "<div>\u2014</div>";
  const pending = view2.pending.length ? view2.pending.slice(0, 4).map(
    (action) => `<div class="mini"><b>${esc(action.capability)} ${esc(action.target)}</b><span>${esc(action.action_id)}</span></div>`
  ).join("") : '<div class="mini"><span>Nothing pending</span></div>';
  const facts = view2.facts.length ? view2.facts.slice(-4).reverse().map(
    (fact) => `<div class="mini"><b>${esc(fact.kind)}</b><span>${esc(factText(fact.payload))}</span></div>`
  ).join("") : '<div class="mini"><span>No facts yet</span></div>';
  return { paths, pending, facts };
}
function renderFeedback(result) {
  const feedback = result.feedback;
  if (result.status === "ok") return "";
  const detail = esc(result.detail);
  const why = result.reason === null || result.reason === "" ? esc(result.refusal) : `${esc(result.refusal)} \xB7 ${esc(result.reason)}`;
  if (feedback === null) {
    return `<b>${esc(result.status)} \xB7 ${why}</b><div>${detail}</div>`;
  }
  const base = esc(short(feedback.base_snapshot));
  const current = esc(short(feedback.current_snapshot));
  const actual = feedback.actual_blob ? esc(short(feedback.actual_blob, 10)) : "\u2014";
  const actions = feedback.retryable ? '<div class="actions"><button id="retry">Retry on current snapshot</button><button id="dismiss">Dismiss</button></div>' : "";
  return `<b>${esc(feedback.kind)} \xB7 ${detail}</b>
    <div>Base ${base} \u2192 current ${current}; content ${actual}</div>
    ${actions}`;
}

// src/panel.ts
var el = {
  list: document.getElementById("snapshot-list"),
  count: document.getElementById("snapshot-count"),
  title: document.getElementById("snapshot-title"),
  chips: document.getElementById("snapshot-chips"),
  kicker: document.getElementById("head-kicker"),
  content: document.getElementById("content"),
  feedback: document.getElementById("feedback"),
  status: document.getElementById("status"),
  target: document.getElementById("target"),
  payload: document.getElementById("payload"),
  write: document.getElementById("write"),
  checkpoint: document.getElementById("checkpoint"),
  fork: document.getElementById("fork"),
  refresh: document.getElementById("refresh"),
  connection: document.getElementById("connection"),
  paths: document.getElementById("paths"),
  pendingList: document.getElementById("pending-list"),
  factList: document.getElementById("fact-list"),
  pendingBadge: document.getElementById("pending-badge"),
  pendingCount: document.getElementById("pending-count"),
  currentShort: document.getElementById("current-short"),
  currentId: document.getElementById("current-id"),
  currentOrdinal: document.getElementById("current-ordinal"),
  currentParent: document.getElementById("current-parent"),
  currentFiles: document.getElementById("current-files"),
  workspace: document.getElementById("workspace-paths"),
  toast: document.getElementById("toast"),
  taskSelect: document.getElementById("task-select"),
  taskNew: document.getElementById("task-new"),
  taskName: document.getElementById("task-name"),
  execList: document.getElementById("execution-list"),
  execCount: document.getElementById("exec-count"),
  reader: document.getElementById("reader"),
  readerPath: document.getElementById("reader-path"),
  readerBody: document.getElementById("reader-body"),
  readerEdit: document.getElementById("reader-edit"),
  readerClose: document.getElementById("reader-close")
};
function toast(message) {
  el.toast.textContent = message;
  el.toast.classList.add("show");
  window.setTimeout(() => el.toast.classList.remove("show"), 2600);
}
function setConnection(ok) {
  el.connection.textContent = ok ? "Local HTTP connected" : "Disconnected";
  el.connection.style.color = ok ? "#659447" : "#b94040";
}
function showReader(title) {
  el.readerPath.textContent = title;
  el.readerBody.textContent = "Reading\u2026";
  el.readerEdit.hidden = true;
  el.reader.hidden = false;
}
function fillReader(body, html = false) {
  if (html) el.readerBody.innerHTML = body;
  else el.readerBody.textContent = body;
}
function allowEditInReader(allow) {
  el.readerEdit.hidden = !allow;
}
function closeReader() {
  el.reader.hidden = true;
  el.readerBody.textContent = "";
  el.readerEdit.hidden = true;
}
function renderTasks(view2, taskId2) {
  const tasks = view2.tasks;
  const kept = tasks.some((item) => item.task_id === taskId2) ? taskId2 : tasks.length > 0 ? tasks[tasks.length - 1].task_id : null;
  el.taskSelect.innerHTML = tasks.length === 0 ? '<option value="">No tasks</option>' : tasks.map((task) => {
    const mark = task.status === "failed" ? "\u2717" : task.status === "hangup" ? "\u23F8" : task.status === "succeeded" ? "\u2713" : "\u25CB";
    return `<option value="${esc(task.task_id)}">${mark} ${esc(short(task.name, 22))}</option>`;
  }).join("");
  el.taskSelect.value = kept ?? "";
  return kept;
}
function renderExecutions(view2, taskId2) {
  const rows = view2.executions.filter((item) => item.task_id === taskId2).slice(-6).reverse();
  el.execCount.textContent = String(rows.length);
  el.execList.innerHTML = rows.length === 0 ? '<div class="mini"><span>No executions yet</span></div>' : rows.map(
    (item) => `<div class="mini exec ${esc(item.status)}"><b>${esc(item.capability)} ${esc(item.target)}</b><span>${esc(item.status)} \xB7 ${esc(item.refusal === "none" ? item.detail : item.refusal)}</span></div>`
  ).join("");
}
function renderPanel(state) {
  const { view: view2, tab: tab2 } = state;
  const snapshot = view2.snapshots.find((item) => item.snapshot_id === state.selected) ?? null;
  el.list.innerHTML = renderSnapshots(view2, state.selected);
  el.count.textContent = String(view2.snapshots.length);
  el.pendingBadge.textContent = String(view2.pending.length);
  el.pendingCount.textContent = `${view2.pending.length} pending`;
  el.workspace.textContent = view2.paths.join(", ") || "Workspace";
  if (tab2 === "tasks") {
    const open = view2.tasks.filter((item) => item.status === "open").length;
    const failed = view2.tasks.filter((item) => item.status === "failed").length;
    const hangup = view2.tasks.filter((item) => item.status === "hangup").length;
    el.title.textContent = "Tasks";
    el.kicker.textContent = "TASK INDEX";
    el.chips.innerHTML = [
      `<span class="chip">All <b>${view2.tasks.length}</b></span>`,
      `<span class="chip">Open <b>${open}</b></span>`,
      `<span class="chip">Failed <b>${failed}</b></span>`,
      `<span class="chip">Hangup <b>${hangup}</b></span>`
    ].join("");
    el.content.innerHTML = renderTasksTab(view2, state.taskId, state.detail ?? null);
  } else if (snapshot !== null) {
    el.title.textContent = `#${snapshot.ordinal} \xB7 ${short(snapshot.snapshot_id, 12)}`;
    el.kicker.textContent = snapshot.snapshot_id === view2.current ? "CURRENT SNAPSHOT" : "HISTORICAL SNAPSHOT";
    el.chips.innerHTML = [
      snapshot.snapshot_id === view2.current ? '<span class="chip"><b>Current</b></span>' : "",
      `<span class="chip">Parent <b>${esc(short(snapshot.parent ?? "\u2014", 10))}</b></span>`,
      `<span class="chip">Files <b>${snapshot.paths.length}</b></span>`,
      `<span class="chip">Changes <b>${snapshot.changes.length}</b></span>`
    ].filter(Boolean).join("");
    el.content.innerHTML = renderContent(view2, snapshot, tab2);
  } else {
    el.title.textContent = "No snapshots";
    el.chips.innerHTML = "";
    el.content.innerHTML = '<div class="empty">No state yet.</div>';
  }
  const current = view2.snapshots.find((item) => item.snapshot_id === view2.current) ?? null;
  el.currentShort.textContent = current ? short(current.snapshot_id, 10) : "\u2014";
  el.currentId.textContent = view2.current;
  el.currentOrdinal.textContent = current ? String(current.ordinal) : "\u2014";
  el.currentParent.textContent = current?.parent ? short(current.parent, 10) : "\u2014";
  el.currentFiles.textContent = current ? String(current.paths.length) : "\u2014";
  const context = renderContext(view2, snapshot);
  el.paths.innerHTML = context.paths;
  el.pendingList.innerHTML = context.pending;
  el.factList.innerHTML = context.facts;
  document.querySelectorAll(".tab").forEach((button) => {
    button.classList.toggle("active", button.dataset.tab === tab2);
  });
}
function showFeedback(html) {
  if (!html) {
    el.feedback.hidden = true;
    return false;
  }
  el.feedback.innerHTML = html;
  el.feedback.hidden = false;
  return true;
}

// src/main.ts
var api = new Api();
var USER_ID = "human:web";
var view = null;
var selected = null;
var taskId = null;
var taskDetail = null;
var taskDetailFor = null;
var readerFile = null;
var tab = "overview";
var lastCommand = null;
var busy = false;
function selectedSnapshot() {
  if (view === null) return null;
  return view.snapshots.find((item) => item.snapshot_id === selected) ?? null;
}
function readerError(error, fallback) {
  return error instanceof ApiError ? `${error.status} ${error.code}
${error.message}` : fallback;
}
async function openFile(path) {
  if (view === null) return;
  const snapshot = selectedSnapshot();
  const snapshotId = snapshot?.snapshot_id ?? view.current;
  showReader(`${path} \xB7 ${short(snapshotId, 10)}`);
  readerFile = null;
  try {
    const text = await api.file(snapshotId, path);
    fillReader(text);
    if (snapshotId === view.current && !text.includes("\0")) {
      readerFile = { snapshot: snapshotId, path, text };
      allowEditInReader(true);
    }
  } catch (error) {
    fillReader(readerError(error, "Read failed: service unreachable"));
  }
}
async function readOrEmpty(snapshot, path) {
  if (snapshot === null) return null;
  try {
    return await api.file(snapshot, path);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return null;
    throw error;
  }
}
async function openDiff(path, kind) {
  const snapshot = selectedSnapshot();
  if (snapshot === null) return;
  const beforeSnapshot = kind === "added" ? null : snapshot.parent;
  const afterSnapshot = kind === "removed" ? null : snapshot.snapshot_id;
  showReader(`${path} \xB7 diff`);
  readerFile = null;
  try {
    const [before, after] = await Promise.all([
      readOrEmpty(beforeSnapshot, path),
      readOrEmpty(afterSnapshot, path)
    ]);
    if (before === null && after === null) {
      fillReader("File not present in either snapshot.");
      return;
    }
    const lines = lineDiff(before ?? "", after ?? "");
    fillReader(
      lines.map((line) => {
        const sign = line.kind === "add" ? "+" : line.kind === "del" ? "-" : " ";
        return `<div class="diff-line ${line.kind}"><span class="diff-sign">${sign}</span><span class="diff-text">${esc(line.text) || " "}</span></div>`;
      }).join(""),
      true
    );
  } catch (error) {
    fillReader(readerError(error, "Read failed: service unreachable"));
  }
}
function closeReaderView() {
  closeReader();
  readerFile = null;
}
async function openExecution(executionId) {
  showReader(`execution \xB7 ${executionId}`);
  readerFile = null;
  try {
    fillReader(JSON.stringify(await api.execution(executionId), null, 2));
  } catch (error) {
    fillReader(readerError(error, "Read failed: service unreachable"));
  }
}
async function loadTaskDetail() {
  const target = taskId;
  if (target === null) {
    taskDetail = null;
    taskDetailFor = null;
    if (tab === "tasks") renderAll();
    return;
  }
  try {
    const detail = await api.task(target);
    if (taskId !== target) return;
    taskDetail = detail;
    taskDetailFor = target;
  } catch (error) {
    if (taskId !== target) return;
    taskDetail = null;
    taskDetailFor = null;
    if (error instanceof ApiError) {
      toast(`Failed to load task: ${error.code}`);
    }
  }
  if (tab === "tasks") renderAll();
}
async function createTask(name) {
  const cleaned = name.trim();
  if (cleaned === "") return;
  try {
    const task = await api.createTask(cleaned);
    taskId = task.task_id;
    taskDetail = null;
    taskDetailFor = null;
    el.taskName.hidden = true;
    el.taskName.value = "";
    await load();
    if (tab === "tasks") void loadTaskDetail();
    toast(`Task: ${task.name}`);
  } catch (error) {
    toast(
      error instanceof ApiError ? `Failed to create task: ${error.code}` : "Failed to create task: service unreachable"
    );
  }
}
function renderAll() {
  if (view === null) return;
  taskId = renderTasks(view, taskId);
  renderExecutions(view, taskId);
  renderPanel({
    view,
    selected,
    taskId,
    tab,
    detail: taskDetailFor === taskId ? taskDetail : null
  });
}
async function load() {
  try {
    view = await api.view(80);
    if (selected === null || !view.snapshots.some((item) => item.snapshot_id === selected)) {
      selected = view.current;
    }
    setConnection(true);
    renderAll();
  } catch (error) {
    setConnection(false);
    if (error instanceof ApiError) {
      toast(`Read failed: ${error.code}`);
    }
  }
}
function commandRequest(command) {
  const order = { user_id: USER_ID, command };
  if (taskId !== null) order.task_id = taskId;
  return order;
}
function showResultFeedback(html) {
  if (!showFeedback(html)) return;
  document.getElementById("retry")?.addEventListener("click", () => {
    void retrySubmit();
  });
  document.getElementById("dismiss")?.addEventListener("click", () => {
    el.feedback.hidden = true;
  });
}
async function send(command) {
  if (busy) return;
  busy = true;
  el.write.disabled = true;
  el.status.textContent = "Submitting\u2026";
  try {
    const result = await api.submit(commandRequest(command));
    lastCommand = command;
    el.status.textContent = result.status === "ok" ? `ok \xB7 ${short(result.snapshot, 8)}` : `${result.status} \xB7 ${result.refusal}`;
    if (result.status === "ok") {
      toast(`Write ok \xB7 ${short(result.snapshot, 10)}`);
      el.feedback.hidden = true;
      el.payload.value = "";
      selected = result.snapshot;
      await load();
    } else {
      showResultFeedback(renderFeedback(result));
      await load();
    }
    if (tab === "tasks") void loadTaskDetail();
  } catch (error) {
    if (error instanceof ApiError) {
      toast(`${error.status} ${error.code}: ${error.message}`);
      el.status.textContent = `${error.status} ${error.code}`;
    } else {
      toast("Submit failed: service unreachable");
    }
  } finally {
    busy = false;
    el.write.disabled = false;
  }
}
async function retrySubmit() {
  if (lastCommand === null) return;
  await send(lastCommand);
}
async function checkpoint() {
  el.checkpoint.disabled = true;
  try {
    const result = await api.checkpoint("web");
    toast(
      result.commit ? `checkpoint ${short(result.commit, 10)}` : "No new snapshot to commit"
    );
  } catch (error) {
    if (error instanceof ApiError) {
      toast(`checkpoint failed: ${error.code}`);
    }
  } finally {
    el.checkpoint.disabled = false;
  }
}
async function forkSnapshot() {
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    toast("Select a snapshot first");
    return;
  }
  el.fork.disabled = true;
  try {
    const result = await api.fork(snapshot.snapshot_id);
    toast(`fork \u2192 forks/${result.name}`);
  } catch (error) {
    toast(
      error instanceof ApiError ? `fork failed: ${error.code}` : "fork failed: service unreachable"
    );
  } finally {
    el.fork.disabled = false;
  }
}
el.list.addEventListener("click", (event) => {
  const button = event.target.closest(
    "[data-snapshot]"
  );
  if (button === null) return;
  selected = button.dataset.snapshot ?? null;
  renderAll();
});
document.querySelectorAll(".tab").forEach((button) => {
  button.addEventListener("click", () => {
    tab = button.dataset.tab ?? "overview";
    renderAll();
    if (tab === "tasks") void loadTaskDetail();
  });
});
el.write.addEventListener("click", () => {
  if (taskId === null) {
    toast("Create a task first");
    el.taskName.hidden = false;
    el.taskName.focus();
    return;
  }
  const target = el.target.value.trim();
  if (target === "") {
    toast("Enter a path first");
    return;
  }
  let command;
  try {
    command = buildCommand(target, el.payload.value);
  } catch (error) {
    toast(error instanceof Error ? error.message : "Invalid command");
    return;
  }
  void send(command);
});
el.payload.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
    event.preventDefault();
    el.write.click();
  }
});
el.content.addEventListener("click", (event) => {
  const task = event.target.closest(
    "[data-task]"
  );
  if (task !== null) {
    taskId = task.dataset.task ?? null;
    el.taskSelect.value = taskId ?? "";
    renderAll();
    void loadTaskDetail();
    return;
  }
  const execution = event.target.closest(
    "[data-exec]"
  );
  if (execution !== null) {
    const id = execution.dataset.exec;
    if (id) void openExecution(id);
    return;
  }
  const diff = event.target.closest(
    "[data-diff]"
  );
  if (diff !== null) {
    const path2 = diff.dataset.diff;
    if (path2) void openDiff(path2, diff.dataset.kind);
    return;
  }
  const button = event.target.closest(
    "[data-file]"
  );
  if (button === null) return;
  const path = button.dataset.file;
  if (path) void openFile(path);
});
el.readerClose.addEventListener("click", closeReaderView);
el.readerEdit.addEventListener("click", () => {
  if (readerFile === null || view === null) return;
  if (readerFile.snapshot !== view.current) {
    toast("Only files in the current snapshot can be edited");
    return;
  }
  el.target.value = readerFile.path;
  el.payload.value = readerFile.text;
  const path = readerFile.path;
  closeReaderView();
  el.payload.focus();
  toast(`Loaded into editor: ${path}`);
});
el.reader.addEventListener("click", (event) => {
  if (event.target === el.reader) closeReaderView();
});
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !el.reader.hidden) closeReaderView();
});
el.taskSelect.addEventListener("change", () => {
  taskId = el.taskSelect.value || null;
  renderExecutions(view, taskId);
  if (tab === "tasks") {
    renderAll();
    void loadTaskDetail();
  }
});
el.taskNew.addEventListener("click", () => {
  el.taskName.hidden = false;
  el.taskName.focus();
});
el.taskName.addEventListener("keydown", (event) => {
  if (event.key === "Enter") {
    event.preventDefault();
    void createTask(el.taskName.value);
  }
  if (event.key === "Escape") {
    el.taskName.hidden = true;
    el.taskName.value = "";
  }
});
el.taskName.addEventListener("blur", () => {
  if (el.taskName.value.trim() === "") el.taskName.hidden = true;
});
el.refresh.addEventListener("click", () => {
  void load();
});
el.checkpoint.addEventListener("click", () => {
  void checkpoint();
});
el.fork.addEventListener("click", () => {
  void forkSnapshot();
});
window.setInterval(() => {
  if (!document.hidden && !busy) void load();
}, 2e3);
void load();
//# sourceMappingURL=app.js.map
