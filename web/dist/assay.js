// src/api.ts
var token = document.querySelector('meta[name="reassay-token"]')?.content ?? "";
var ApiError = class extends Error {
  constructor(status2, code, message) {
    super(message);
    this.status = status2;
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
  view(facts2 = 50) {
    return request(`/v1/view?facts=${facts2}`);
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
  addRepo(name, path, paths2 = []) {
    return request("/v1/repos", {
      method: "POST",
      body: JSON.stringify({ name, path, paths: paths2 })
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
var DESTRUCTIVE_CAPABILITIES = /* @__PURE__ */ new Set([
  "delete_path",
  "move_path",
  "restore_path"
]);
function isDestructive(capability, command = "") {
  if (DESTRUCTIVE_CAPABILITIES.has(capability)) return true;
  const verb = command.trim().split(/\s+/, 1)[0] ?? "";
  return DESTRUCTIVE_CAPABILITIES.has(verb);
}
function remaining(expiresAt, nowSeconds) {
  const left = Math.floor(expiresAt - nowSeconds);
  if (left <= 0) return "expired";
  if (left < 60) return `${left}s`;
  if (left < 3600) return `${Math.floor(left / 60)}m`;
  return `${Math.floor(left / 3600)}h ${Math.floor(left % 3600 / 60)}m`;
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

// src/picker.ts
var ALL_TIME = { since: null, until: null, label: "All time" };
function stamp(at) {
  if (at === null) return "\u2014";
  const d = new Date(at * 1e3);
  const pad2 = (n) => String(n).padStart(2, "0");
  return `${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}
function parseEdge(raw) {
  const text2 = raw.trim();
  if (text2 === "") return null;
  const value = new Date(text2).getTime();
  return Number.isNaN(value) ? null : Math.floor(value / 1e3);
}
function toLocalInput(seconds) {
  if (seconds === null) return "";
  const d = new Date(seconds * 1e3);
  const pad2 = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}T${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}
function pickerMarkup(repos, range, moments) {
  const options = repos.map(
    (repo) => `<option value="${esc(repo.name)}"${repo.current ? " selected" : ""}${repo.exists ? "" : " disabled"}>${esc(repo.name)}${repo.exists ? "" : " (missing)"}</option>`
  ).join("");
  const count = moments.length === 0 ? "no snapshots in range" : `${moments.length} snapshot${moments.length === 1 ? "" : "s"}`;
  const first = moments[0];
  const last = moments[moments.length - 1];
  const span = first && last ? `${stamp(first.at)} \u2192 ${stamp(last.at)}` : "\u2014";
  return `<div class="picker" id="picker">
    <label class="pick">
      <span>Repo</span>
      <select id="picker-repo" aria-label="Repository">${options}</select>
    </label>
    <label class="pick">
      <span>From</span>
      <input id="picker-since" type="datetime-local" value="${toLocalInput(range.since)}" aria-label="From">
    </label>
    <label class="pick">
      <span>To</span>
      <input id="picker-until" type="datetime-local" value="${toLocalInput(range.until)}" aria-label="To">
    </label>
    <button id="picker-apply" type="button">Apply</button>
    <button id="picker-all" type="button">All time</button>
    <span class="pick-meta" id="picker-meta">${esc(range.label)} \xB7 ${esc(count)} \xB7 ${esc(span)}</span>
    <span class="pick-status" id="picker-status" role="status"></span>
  </div>`;
}
function mountPicker(host, api2, initial = ALL_TIME) {
  let repos = [];
  let range = initial;
  let moments = [];
  const listeners = [];
  const repoListeners = [];
  const status2 = (text2) => {
    const node = host.querySelector("#picker-status");
    if (node) node.textContent = text2;
  };
  const paint = () => {
    host.innerHTML = pickerMarkup(repos, range, moments);
    wire();
  };
  const wire = () => {
    host.querySelector("#picker-repo")?.addEventListener(
      "change",
      async (event) => {
        const name = event.target.value;
        status2(`switching to ${name}\u2026`);
        try {
          const result = await api2.selectRepo(name);
          status2(result.changed ? `now in ${name}` : "already here");
          await load2();
          if (result.changed) {
            for (const listener of repoListeners) listener();
          }
        } catch (error) {
          status2(`switch failed: ${String(error)}`);
          await load2();
        }
      }
    );
    host.querySelector("#picker-apply")?.addEventListener(
      "click",
      () => {
        const since = parseEdge(
          host.querySelector("#picker-since")?.value ?? ""
        );
        const until = parseEdge(
          host.querySelector("#picker-until")?.value ?? ""
        );
        range = {
          since,
          until,
          label: since === null && until === null ? "All time" : `${since === null ? "\u2026" : stamp(since)} \u2192 ${until === null ? "\u2026" : stamp(until)}`
        };
        for (const listener of listeners) listener(range);
        void load2();
      }
    );
    host.querySelector("#picker-all")?.addEventListener(
      "click",
      () => {
        range = ALL_TIME;
        for (const listener of listeners) listener(range);
        void load2();
      }
    );
  };
  const load2 = async () => {
    try {
      const [list, window2] = await Promise.all([
        api2.repos(),
        api2.moments(range.since ?? void 0, range.until ?? void 0)
      ]);
      repos = list.repos;
      moments = window2.snapshots;
      status2("");
    } catch (error) {
      repos = [];
      moments = [];
      status2(`cannot list repos: ${String(error)}`);
    }
    paint();
  };
  return {
    range: () => range,
    refresh: load2,
    onChange(listener) {
      listeners.push(listener);
    },
    onRepoSwitched(listener) {
      repoListeners.push(listener);
    }
  };
}

// src/diff.ts
var DIFF_LIMIT = 600;
function split(text2) {
  if (text2 === "") return [];
  const lines = text2.split("\n");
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
  const out = a.slice(0, start).map((text2) => ({ kind: "same", text: text2 }));
  const midA = a.slice(start, endA);
  const midB = b.slice(start, endB);
  const n = midA.length;
  const m = midB.length;
  if (n * m > DIFF_LIMIT * DIFF_LIMIT) {
    for (const text2 of midA) out.push({ kind: "del", text: text2 });
    for (const text2 of midB) out.push({ kind: "add", text: text2 });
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
  for (const text2 of a.slice(endA)) out.push({ kind: "same", text: text2 });
  return out;
}
function lineDiff(before, after) {
  return lcs(split(before), split(after));
}

// src/assay/main.ts
var api = new Api();
var root = document.querySelector("#root");
if (root === null) throw new Error("root missing");
var token2 = document.querySelector('meta[name="reassay-token"]')?.content ?? "";
var PLAY_MS = 600;
var NEAR_SECONDS = 60;
var MAX_FACTS = 8;
var DIFF_CONTEXT = 3;
var MAX_DIFF_ROWS = 500;
var FACT_KINDS = /* @__PURE__ */ new Set([
  "observation",
  "execution",
  "failure",
  "authorization",
  "denial",
  "verification"
]);
var snapshots = [];
var facts = [];
var executions = [];
var tasks = [];
var paths = [];
var tools = [];
var grants = [];
var approvals = [];
var toolsLoaded = null;
var grantsLoaded = null;
var approvalsLoaded = null;
var current = "";
var tick = null;
var me = null;
var meFailed = false;
var approvalDrafts = /* @__PURE__ */ new Map();
var decidingId = null;
var decisionNote = "";
var approvalsAt = Date.now() / 1e3;
var experiment = null;
var experimentError = "";
var experimentBusy = false;
var experimentRuns = 1;
var experimentScript = "";
var experimentTasks = /* @__PURE__ */ new Set();
var variants = [];
var variantsLoaded = null;
var experimentVariants = /* @__PURE__ */ new Set();
var picker = null;
var currentRange = ALL_TIME;
var rollbackName = "";
var rollbackBusy = false;
var rollbackResult = null;
var rollbackError = "";
var experimentBase = null;
function snapshotsInRange(rows, range) {
  if (range.since === null && range.until === null) return rows;
  const kept = rows.filter((row) => {
    if (row.at === null) return false;
    if (range.since !== null && row.at < range.since) return false;
    if (range.until !== null && row.at > range.until) return false;
    return true;
  });
  if (kept.length === 0) {
    setStatus(`no snapshots in ${range.label} \u2014 showing all time`);
    return rows;
  }
  return kept;
}
var selected = -1;
var playing = false;
var playTimer = null;
var connected = false;
var readFailed = false;
var status = "Connecting\u2026";
var inboxOpen = false;
var taskQuery = "";
var selectedTask = null;
var dimCaps = /* @__PURE__ */ new Set();
var dimPaths = /* @__PURE__ */ new Set();
var openPath = null;
var openDiff = null;
var diffCache = /* @__PURE__ */ new Map();
var diffSeq = 0;
function describe(error) {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}
function pad(value) {
  return value < 10 ? `0${value}` : String(value);
}
function clockOf(seconds) {
  if (seconds === null) return "\u2014";
  const date = new Date(seconds * 1e3);
  return `${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}
function fullTime(seconds) {
  const date = new Date(seconds * 1e3);
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${clockOf(seconds)}`;
}
function dayOf(seconds) {
  const date = new Date(seconds * 1e3);
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}
function shortId(value) {
  if (value === null) return "\u2014";
  return value.length > 8 ? `${value.slice(0, 8)}\u2026` : value;
}
function plural(count, word) {
  return `${count} ${word}${count === 1 ? "" : "s"}`;
}
function truncate(text2, max) {
  return text2.length > max ? `${text2.slice(0, max)}\u2026` : text2;
}
function byId(id) {
  return document.querySelector(`#${id}`);
}
function factKindClass(kind) {
  return FACT_KINDS.has(kind) ? kind : "observation";
}
function snapshotI(index) {
  return index >= 0 && index < snapshots.length ? snapshots[index] : null;
}
function selectedSnapshot() {
  return snapshotI(selected);
}
function latestIndex() {
  const index = snapshots.findIndex((row) => row.snapshot_id === current);
  return index >= 0 ? index : snapshots.length - 1;
}
function isLatest() {
  return snapshots.length > 0 && selected === latestIndex();
}
function indexOfSnapshot(snapshotId) {
  return snapshots.findIndex((row) => row.snapshot_id === snapshotId);
}
function knownSnapshots() {
  return new Set(snapshots.map((row) => row.snapshot_id));
}
function executionsAt(snapshot, known) {
  const at = snapshot.at;
  return executions.filter((row) => {
    if (row.snapshot === snapshot.snapshot_id) return true;
    if (known.has(row.snapshot)) return false;
    return at !== null && Math.abs(row.at - at) <= NEAR_SECONDS;
  }).sort((a, b) => a.at - b.at);
}
function scopedExecutions(list) {
  if (selectedTask === null) return list;
  return list.filter((row) => row.task_id === selectedTask);
}
function factsAt(snapshot) {
  const at = snapshot.at;
  if (at === null) return [];
  return facts.filter((fact) => fact.at <= at).slice(-MAX_FACTS).reverse();
}
function taskLabel(taskId) {
  if (taskId === null) return "All tasks";
  const task = tasks.find((row) => row.task_id === taskId);
  return task?.name ?? shortId(taskId);
}
function dimensionsActive() {
  return dimCaps.size > 0 || dimPaths.size > 0;
}
function underPrefix(path, prefix) {
  if (path === prefix) return true;
  return path.startsWith(prefix.endsWith("/") ? prefix : `${prefix}/`);
}
function capabilitiesTouching(snapshotId) {
  const found = /* @__PURE__ */ new Set();
  for (const row of executions) {
    if (row.snapshot === snapshotId) found.add(row.capability);
  }
  return found;
}
function snapshotMatchesDimensions(snapshot) {
  if (!dimensionsActive()) return true;
  if (dimCaps.size > 0) {
    const caps = capabilitiesTouching(snapshot.snapshot_id);
    for (const cap of dimCaps) {
      if (caps.has(cap)) return true;
    }
  }
  if (dimPaths.size > 0) {
    for (const change of snapshot.changes) {
      for (const prefix of dimPaths) {
        if (underPrefix(change.path, prefix)) return true;
      }
    }
  }
  return false;
}
function changeMatchesDimensions(change, snapshot) {
  if (!dimensionsActive()) return true;
  if (dimPaths.size > 0) {
    for (const prefix of dimPaths) {
      if (underPrefix(change.path, prefix)) return true;
    }
  }
  if (dimCaps.size > 0) {
    const caps = capabilitiesTouching(snapshot.snapshot_id);
    for (const cap of dimCaps) {
      if (caps.has(cap)) return true;
    }
  }
  return false;
}
function attribution(snapshot, path) {
  const names = /* @__PURE__ */ new Set();
  for (const row of executions) {
    if (row.snapshot !== snapshot.snapshot_id) continue;
    if (row.status !== "succeeded") continue;
    if (row.target === path) names.add(row.capability);
  }
  return [...names].sort().join(" + ");
}
function paintShell() {
  root.innerHTML = `
  <header class="top">
    <div class="brand"><span class="brand-mark" aria-hidden="true">R</span>reassay</div>
    ${faceNav("assay")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status" id="status"></div>
  </header>
  <div id="picker-host"></div>
  <div class="shell">
    <aside class="rail" aria-label="Task set, dimensions and policy">
      <section class="rail-block">
        <h2>Task set</h2>
        <input class="filter" id="task-filter" type="search" placeholder="Filter tasks\u2026"
               autocomplete="off" spellcheck="false" aria-label="Filter tasks"
               value="${esc(taskQuery)}">
        <div id="task-list"></div>
      </section>
      <section class="rail-block">
        <h2>Dimensions</h2>
        <p class="rail-note">Read-only \u2014 highlights only, nothing is written.</p>
        <div id="dims"></div>
      </section>
      <section class="rail-block">
        <h2>Policy</h2>
        <div id="policy"></div>
      </section>
    </aside>
    <main class="stage" aria-label="Replay stage">
      <section class="step" id="step"></section>
      <section class="rollback" id="rollback" aria-label="Rollback: fork a new line from this step"></section>
      <section class="changes" id="changes"></section>
      <footer class="scrub">
        <div class="controls">
          <button class="ctrl" type="button" data-act="prev" title="Previous step (\u2190)" aria-label="Previous step">\u25C0</button>
          <button class="ctrl" type="button" data-act="next" title="Next step (\u2192)" aria-label="Next step">\u25B6</button>
          <button class="ctrl play" type="button" data-act="play" id="play" title="Play (space)" aria-label="Play">\u23EF</button>
          <input class="range" id="range" type="range" min="0" max="0" value="0" step="1"
                 aria-label="Snapshot timeline">
          <span class="pos" id="pos">\u2014</span>
          <button class="ctrl" type="button" data-act="end" title="Jump to latest (End)" aria-label="Jump to latest">\u2913</button>
        </div>
        <div class="strip-wrap">
          <div class="strip" id="strip" aria-label="Steps of the snapshot chain" role="group"></div>
          <div class="strip-legend">
            <span>Each cell is one step; a dot marks executions.</span>
            <span><kbd>\u2190</kbd><kbd>\u2192</kbd> step \xB7 <kbd>space</kbd> play \xB7 <kbd>End</kbd> latest</span>
          </div>
        </div>
      </footer>
    </main>
    <aside class="right" aria-label="Evidence, approvals and eval">
      <section class="right-block">
        <h2>Evidence</h2>
        <div id="evidence"></div>
      </section>
      <section class="right-block">
        <h2>Pending approvals <span class="count" id="approvals-count"></span></h2>
        <div id="approvals"></div>
      </section>
      <section class="right-block">
        <h2>Eval</h2>
        <div id="eval"></div>
      </section>
    </aside>
  </div>`;
  paintStatus();
}
var pickerMounted = false;
function ensurePicker() {
  if (pickerMounted) return;
  const host = byId("picker-host");
  if (host === null) return;
  picker = mountPicker(host, api, currentRange);
  picker.onChange((range) => {
    currentRange = range;
    void load().then(() => {
      paintAll();
    });
  });
  picker.onRepoSwitched(() => {
    void load().then(() => {
      paintAll();
    });
  });
  pickerMounted = true;
  void picker.refresh();
}
function paintStatus() {
  const host = byId("status");
  if (host === null) return;
  host.innerHTML = `<span class="dot${connected ? " on" : ""}" aria-hidden="true"></span><span id="status-text" title="${esc(status)}">${esc(status)}</span>`;
}
function setStatus(text2) {
  status = text2;
  paintStatus();
}
function paintTasks() {
  const host = byId("task-list");
  if (host === null) return;
  if (tasks.length === 0) {
    host.innerHTML = `<p class="empty">No tasks yet.</p>`;
    return;
  }
  const query = taskQuery.trim().toLowerCase();
  const ordered = [...tasks].sort((a, b) => b.created_at - a.created_at);
  const filtered = query === "" ? ordered : ordered.filter(
    (task) => `${task.name} ${task.task_id} ${task.status}`.toLowerCase().includes(query)
  );
  const allRow = `<button class="task all${selectedTask === null ? " on" : ""}" type="button"
      data-task="" aria-current="${selectedTask === null ? "true" : "false"}">
      <span class="task-name">All tasks</span>
      <span class="task-meta">${esc(plural(tasks.length, "task"))} in this view</span>
    </button>`;
  const rows = filtered.length === 0 ? `<p class="empty">No tasks match this filter.</p>` : filtered.map(taskMarkup).join("");
  host.innerHTML = allRow + rows;
}
function taskMarkup(task) {
  const on = task.task_id === selectedTask;
  return `<button class="task${on ? " on" : ""}" type="button"
    data-task="${esc(task.task_id)}" aria-current="${on ? "true" : "false"}"
    title="${esc(task.name)}">
    <span class="task-name">${esc(task.name)}</span>
    <span class="task-meta">
      <span class="chip status-${esc(task.status)}">${esc(task.status)}</span>
      <code>${esc(shortId(task.task_id))}</code>
      <span class="dim-sep">\xB7</span>${task.executions} exec
    </span>
  </button>`;
}
function paintDims() {
  const host = byId("dims");
  if (host === null) return;
  if (toolsLoaded === null) {
    host.innerHTML = `<p class="empty">Loading capabilities\u2026</p>`;
    return;
  }
  if (!toolsLoaded) {
    host.innerHTML = `<p class="empty">Capabilities unavailable.</p>`;
    return;
  }
  const writable = tools.filter((tool) => tool.mutates);
  const capRows = writable.length === 0 ? `<p class="empty">No mutating capabilities are registered.</p>` : writable.map(
    (tool) => `<label class="dim-row" title="${esc(tool.summary)}">
            <input type="checkbox" data-dim="cap" data-value="${esc(tool.capability)}"${dimCaps.has(tool.capability) ? " checked" : ""}>
            <span class="dim-name">${esc(tool.capability)}</span>
            <span class="dim-meta">${esc(tool.permission)}</span>
          </label>`
  ).join("");
  const latest = snapshotI(latestIndex());
  const pathRows = paths.length === 0 ? `<p class="empty">No path prefixes are configured.</p>` : paths.map((prefix) => {
    const count = latest === null ? 0 : latest.paths.filter((path) => underPrefix(path, prefix)).length;
    return `<label class="dim-row" title="${esc(prefix)}">
            <input type="checkbox" data-dim="path" data-value="${esc(prefix)}"${dimPaths.has(prefix) ? " checked" : ""}>
            <span class="dim-name">${esc(prefix)}</span>
            <span class="dim-meta">${count} files</span>
          </label>`;
  }).join("");
  host.innerHTML = `
    <div class="dim-group"><h3>Capabilities</h3>${capRows}</div>
    <div class="dim-group"><h3>Path prefixes</h3>${pathRows}</div>`;
}
function paintPolicy() {
  const host = byId("policy");
  if (host === null) return;
  const active = grants.filter((grant) => grant.active);
  const shown = active.slice(0, 3);
  const grantBlock = grantsLoaded === null ? `<p class="empty">Loading policy\u2026</p>` : !grantsLoaded ? `<p class="empty">Grants unavailable.</p>` : grants.length === 0 ? `<p class="empty">No grants \u2014 every capability is denied.</p>` : `<div class="policy-line"><span>Active grants</span><b>${active.length} / ${grants.length}</b></div>
       ${active.length === 0 ? `<p class="empty">No active grants \u2014 every capability is denied.</p>` : `<ul class="policy-list">${shown.map(
    (grant) => `<li title="expires ${esc(fullTime(grant.expires_at))}">
                 <code>${esc(grant.subject)}</code>
                 <span class="arrow">\u2192</span>
                 <code>${esc(grant.capability)}</code>
                 <span class="policy-day">${esc(dayOf(grant.expires_at))}</span>
               </li>`
  ).join("")}</ul>`}
       ${active.length > shown.length ? `<p class="tiny">+ ${active.length - shown.length} more in Access</p>` : ""}`;
  host.innerHTML = `
    ${grantBlock}
    <a class="link" href="/authority" title="Grants, approvals and tokens live in the Access face">Open Access \u2197</a>`;
}
function paintStep() {
  const host = byId("step");
  if (host === null) return;
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    host.innerHTML = `<div class="stage-empty"><p class="empty">No snapshots yet.</p></div>`;
    return;
  }
  const last = snapshotI(snapshots.length - 1);
  const lastOrdinal = last?.ordinal ?? snapshot.ordinal;
  const tickLabel = tick !== null && tick.snapshot === snapshot.snapshot_id ? String(tick.tick) : "\u2014";
  const tickTitle = tickLabel === "\u2014" ? "No tick recorded for this step in the current view." : "Kernel tick that points at this snapshot.";
  host.innerHTML = `
    <div class="step-kicker">
      <span>Step <b>${snapshot.ordinal}</b> <span class="sep">/</span> ${lastOrdinal}</span>
      ${isLatest() ? `<span class="flag">latest</span>` : ""}
      ${snapshot.parent === null ? `<span class="flag quiet">root</span>` : ""}
    </div>
    <h1 class="step-title">
      <span title="${esc(tickTitle)}">tick ${esc(tickLabel)}</span>
      <span class="sep">\xB7</span>
      <span ${snapshot.at === null ? `title="Old snapshots carry no timestamp."` : `title="${esc(fullTime(snapshot.at))}"`}>${snapshot.at === null ? "\u2014" : clockOf(snapshot.at)}</span>
      <span class="sep">\xB7</span>
      <code title="${esc(snapshot.snapshot_id)}">${esc(shortId(snapshot.snapshot_id))}</code>
    </h1>
    <div class="step-meta">
      <span>${plural(snapshot.changes.length, "changed path")}</span>
      <span class="sep">\xB7</span>
      <span>${plural(snapshot.paths.length, "tracked path")}</span>
      ${snapshot.parent === null ? "" : `<span class="sep">\xB7</span><span>parent <code title="${esc(snapshot.parent)}">${esc(shortId(snapshot.parent))}</code></span>`}
      ${selectedTask === null ? "" : `<span class="sep">\xB7</span><span>task set <strong>${esc(taskLabel(selectedTask))}</strong></span>`}
    </div>`;
}
function rollbackTarget() {
  return selectedSnapshot();
}
function isAtHead() {
  return snapshots.length > 0 && selected === latestIndex();
}
function rollbackUndoList(target) {
  if (isAtHead() || target.parent === null) return null;
  const headIndex = latestIndex();
  const targetIndex = selected;
  if (headIndex <= targetIndex) return null;
  const seen = /* @__PURE__ */ new Map();
  for (let index = targetIndex + 1; index <= headIndex; index += 1) {
    const row = snapshotI(index);
    if (row === null) continue;
    for (const change of row.changes) {
      if (!seen.has(change.path)) seen.set(change.path, change);
    }
  }
  return [...seen.values()];
}
function rollbackHeader(target, ahead) {
  return `<header class="rb-head">
      <h2>Rollback <span class="flag quiet">fork \xB7 not rewrite</span></h2>
      <span class="hint">\u65E7\u5386\u53F2\u4E0D\u52A8\uFF1A\u4ECE step ${target.ordinal} \u957F\u4E00\u6761\u65B0\u7EBF</span>
    </header>`;
}
function rollbackExplain(target, ahead) {
  const where = isAtHead() ? "\u4F60\u6B63\u7AD9\u5728\u94FE\u5C3E\uFF08step " + target.ordinal + "\uFF09\u3002" : `\u4F60\u9009\u7684\u662F step ${target.ordinal}\uFF0C\u94FE\u5C3E\u5728 step ${hi(snapshots[latestIndex()])}\u2014\u2014\u4E2D\u95F4\u6709 ${plural(ahead, "step")}\u3002`;
  return `<div class="rb-what">
      <p class="rb-line"><b>\u8FD9\u4E0D\u662F\u64A4\u9500\uFF0C\u662F\u9009\u4E00\u4E2A checkpoint\u3002</b>
        \u5728 CIEL\uFF08checkpointed paired intervention\uFF09\u91CC\uFF0C\u8FD9\u4E00\u6B65\u5C31\u662F\u9009\u5B9A checkpoint\uFF1B
        \u4E00\u4E2A\u53EF\u6307\u8BA4\u7684\u6267\u884C\u4E0A\u4E0B\u6587\uFF0C\u8BA9<b>\u53E6\u4E00\u6761\u5B9E\u73B0</b>\u4ECE<b>\u540C\u4E00\u4E2A\u8D77\u70B9</b>\u51FA\u53D1\u3002
        \u6240\u4EE5\u8FD9\u91CC\u505A\u7684\u662F<b>\u4ECE\u8FD9\u4E00\u62CD fork \u4E00\u6761\u65B0\u7EBF</b>\uFF0C\u65B0\u7EBF\u653E\u5728
        <code>forks/&lt;name&gt;/</code>\uFF0C\u6709\u81EA\u5DF1\u7684\u5FEB\u7167\u94FE\u4E0E\u62CD\u53F7\uFF08\u4ECE 0 \u8D77\uFF09\uFF1B
        <b>\u7236\u7EBF\u7684\u6BCF\u4E00\u62CD\u3001\u6BCF\u4E00\u5F20\u8868\u90FD\u4E0D\u53D8</b>\u3002\u5386\u53F2\u53EA\u589E\u4E0D\u6539\uFF0800-product \xA74 \u7B2C 3 \u6761\uFF09\uFF0C
        \u5E72\u9884\u53D1\u751F\u5728\u7F16\u6392\u5C42\uFF0C\u4E0D\u5728\u8BB0\u5F55\u91CC\u3002</p>
      <p class="rb-fine">${esc(where)} \u6709\u4E00\u4EF6\u4E8B\u8981\u8BF4\u6E05\uFF1A\u5FC3\u91CC\u60F3\u7684"\u64A4\u9500"\u4E0E\u8FD9\u91CC\u505A\u7684
        "\u518D\u5F00\u4E00\u6761\u7EBF"\u4E0D\u662F\u4E00\u56DE\u4E8B\u2014\u2014\u5B83\u53EA\u591A\u4E00\u6761\u7EBF\uFF0C\u4E0D\u4F1A\u8BA9\u65E7\u7684\u7EBF\u6D88\u5931\uFF0C\u4E5F\u4E0D\u4F1A\u8BA9\u4EFB\u4F55\u4E00\u62CD
        "\u770B\u8D77\u6765\u6CA1\u53D1\u751F\u8FC7"\u3002</p>
    </div>`;
}
function rollbackDiffBlock(target) {
  if (isAtHead()) {
    return `<div class="rb-diff">
      <p class="rb-fine">\u5C31\u7AD9\u5728\u94FE\u5C3E\uFF1A\u6CA1\u6709"\u4E4B\u540E\u7684\u6539\u52A8"\u53EF\u9000\u3002</p>
    </div>`;
  }
  const paths2 = rollbackUndoList(target);
  const targetPaths = target.paths;
  const body = paths2 === null ? `<p class="rb-fine">${target.parent === null ? "\u8FD9\u4E00\u62CD\u662F\u6839\u5FEB\u7167\uFF1A\u6CA1\u6709\u4EFB\u4F55\u6539\u52A8\u53EF\u9000\u3002" : "\u53D6\u4E0D\u5230\u8FD9\u4E00\u6BB5\u6539\u52A8\u3002"}</p>` : paths2.length === 0 ? `<p class="rb-fine">\u94FE\u5C3E\u8FD9\u4E00\u4FA7\u6CA1\u6709\u8BB0\u5F55\u5230\u8DEF\u5F84\u6539\u52A8\uFF08\u53EF\u80FD\u662F\u540C\u4E00\u5185\u5BB9\u7684\u65B0\u5FEB\u7167\uFF09\u3002</p>` : `<ul class="rb-undo">${paths2.map(
    (change) => `<li>
                <span class="chip kind-${esc(change.kind)}">${esc(change.kind)}</span>
                <code>${esc(change.path)}</code>
                ${targetPaths.includes(change.path) ? `<span class="rb-back">\u2192 \u56DE\u5230 step ${target.ordinal} \u7684\u90A3\u4E00\u7248</span>` : `<span class="rb-back gone">\u2192 \u65B0\u7EBF\u91CC\u6CA1\u6709\u5B83</span>`}
              </li>`
  ).join("")}</ul>`;
  return `<div class="rb-diff">
    <div class="rb-sub">Changed since this step <span class="count">${paths2 === null ? "\u2014" : paths2.length}</span></div>
    ${body}
    <p class="rb-fine">\u76F8\u5BF9\u94FE\u5C3E\u7684\u6539\u52A8\uFF1A\u65B0\u7EBF\u7684\u4E16\u754C\u5C31\u662F\u8FD9\u4E00\u62CD\u7684\u6837\u5B50\u3002
      \u914D\u5BF9\u5B9E\u9A8C\u4F1A\u4ECE\u8FD9\u91CC\u518D\u5F00\u4E24\u6761\u81C2\uFF0C\u6240\u4EE5\u8FD9\u6BB5\u6539\u52A8\u662F\u4E24\u6761\u81C2**\u5171\u540C**\u7684\u8D77\u70B9\u3002</p>
  </div>`;
}
function hi(row) {
  return row === null ? "\u2014" : String(row.ordinal);
}
function rollbackStateBlock(target) {
  if (rollbackBusy) {
    return `<div class="rb-state rb-running" role="status">
      <span class="rb-dot" aria-hidden="true"></span>\u6B63\u5728\u5EFA\u65B0\u7EBF\u2026\uFF08\u8BF7\u6C42\u5DF2\u7ECF\u53D1\u51FA\uFF0C\u8FD8\u6CA1\u6709\u56DE\u6267\uFF09
    </div>`;
  }
  if (rollbackError !== "") {
    return `<div class="rb-state rb-failed" role="alert">
      <b>\u6CA1\u80FD\u5EFA\u51FA\u65B0\u7EBF</b>
      <code class="rb-error">${esc(rollbackError)}</code>
      <span class="rb-fine">\u7236\u7EBF\u6CA1\u6709\u88AB\u6539\u52A8\uFF1B\u518D\u8BD5\u4E00\u6B21\u6216\u6362\u4E2A\u540D\u5B57\uFF08\u540C\u540D\u4E0D\u4F1A\u8986\u76D6\uFF0C\u53EA\u4F1A\u88AB\u62D2\u7EDD\uFF09\u3002</span>
    </div>`;
  }
  if (rollbackResult !== null) {
    const result = rollbackResult;
    const isBase = experimentBase !== null && experimentBase.snapshot_id === result.snapshot;
    return `<div class="rb-state rb-done" role="status">
      <b>\u65B0\u7EBF\u5DF2\u5EFA\u597D</b>
      <dl class="rb-fields">
        <dt>fork</dt><dd><code title="${esc(result.fork)}">${esc(result.fork)}</code></dd>
        <dt>\u8DEF\u5F84</dt><dd><code class="rb-path">${esc(result.path)}</code></dd>
        <dt>manifest</dt><dd><code class="rb-path">${esc(result.manifest)}</code></dd>
        <dt>checkpoint</dt><dd>step ${result.base_ordinal} \xB7 <code title="${esc(result.base_snapshot)}">${esc(shortId(result.base_snapshot))}</code></dd>
        <dt>\u65B0\u7EBF\u94FE\u5934</dt><dd>step ${result.ordinal} \xB7 <code title="${esc(result.snapshot)}">${esc(shortId(result.snapshot))}</code></dd>
      </dl>
      <span class="rb-fine">\u7236\u7EBF\u4ECD\u7136\u662F\u5B83\u539F\u6765\u7684\u6837\u5B50\uFF1B\u914D\u5BF9\u5B9E\u9A8C\u7684\u4E24\u6761\u81C2\u90FD\u8981\u4ECE\u540C\u4E00\u4E2A
        checkpoint \u51FA\u53D1\uFF0C\u6240\u4EE5\u5EFA\u8BAE\u5728\u8FD9\u91CC\u628A\u5B83\u4EA4\u7ED9 Eval\u3002</span>
      <div class="rb-handoff">
        <button class="btn small" type="button" id="rb-use-base"
          ${isBase ? "disabled" : ""}>
          ${isBase ? "\u2713 \u5DF2\u662F\u5B9E\u9A8C\u8D77\u70B9" : "Use this fork as the experiment base"}
        </button>
        <span class="rb-fine">\u8D77\u70B9 = \u94FE\u5934 <code>${esc(shortId(result.snapshot))}</code>
          \uFF08CIEL \u7684 checkpoint \u03C7_t\uFF1B\u56DE\u53BB\u6539\u5B83\u5C31\u7B49\u4E8E\u6362\u4E86\u4E00\u4E2A\u8D77\u70B9\uFF09\u3002</span>
      </div>
    </div>`;
  }
  return `<div class="rb-state rb-idle">
    <span class="rb-fine">\u8FD8\u6CA1\u6709\u5EFA\u8FC7\u65B0\u7EBF\u3002</span>
  </div>`;
}
function paintRollback() {
  const host = byId("rollback");
  if (host === null) return;
  const target = rollbackTarget();
  if (target === null) {
    host.innerHTML = `<header class="rb-head"><h2>Rollback</h2></header>
      <p class="rb-fine">\u9009\u4E00\u62CD\uFF0C\u624D\u80FD\u4ECE\u8FD9\u91CC fork\u3002</p>`;
    return;
  }
  const ahead = snapshots.length - 1 - selected;
  const atHead = isAtHead();
  const disabled = atHead || rollbackBusy;
  const reason = atHead ? `\u5DF2\u7ECF\u5728\u8FD9\u91CC\u4E86\uFF1A\u9009\u4E2D\u7684\u5C31\u662F\u94FE\u5C3E step ${target.ordinal}\u3002\u56DE\u6EDA\u7684\u610F\u601D\u662F"\u79BB\u5F00\u8FD9\u91CC\u3001\u53BB\u66F4\u65E9\u7684\u4E00\u62CD"\uFF0C\u7AD9\u5728\u94FE\u5C3E\u6CA1\u6709\u53EF\u79BB\u5F00\u7684\u5730\u65B9\u3002` : rollbackBusy ? "\u4E0A\u4E00\u4E2A\u8BF7\u6C42\u8FD8\u6CA1\u56DE\u6765\u3002" : "";
  const title = reason === "" ? `\u4ECE step ${target.ordinal} fork \u4E00\u6761\u65B0\u7EBF\uFF08\u7236\u7EBF\u4E0D\u52A8\uFF09` : reason;
  host.innerHTML = `
    <div class="rb-body">
      ${rollbackHeader(target, ahead)}
      ${rollbackExplain(target, ahead)}
      ${rollbackDiffBlock(target)}
      <div class="rb-form">
        <label class="rb-field">
          <span>\u540D\u5B57\uFF08<code>forks/&lt;name&gt;/</code>\uFF1B\u7559\u7A7A = \u81EA\u52A8\u5E26\u968F\u673A\u540E\u7F00\uFF09</span>
          <input id="rb-name" type="text" spellcheck="false" autocomplete="off"
                 value="${esc(rollbackName)}" placeholder="rollback-to-${target.ordinal}"
                 ${rollbackBusy ? "disabled" : ""}>
        </label>
        <button class="btn rb-go" type="button" id="rb-go"
          title="${esc(title)}" ${disabled ? "disabled" : ""}>
          ${rollbackBusy ? "Forking\u2026" : `Fork from step ${target.ordinal}`}
        </button>
      </div>
      ${reason === "" ? "" : `<p class="rb-why">${esc(reason)}</p>`}
      ${rollbackStateBlock(target)}
    </div>`;
}
function useForkAsExperimentBase() {
  if (rollbackResult === null) return;
  experimentBase = {
    snapshot_id: rollbackResult.snapshot,
    label: rollbackResult.fork
  };
  paintRollback();
  paintEval();
  setStatus(`experiment base \u2190 ${rollbackResult.fork} (${shortId(rollbackResult.snapshot)})`);
}
function experimentCheckpoint() {
  if (experimentBase !== null) {
    return {
      snapshot_id: experimentBase.snapshot_id,
      label: `fork ${experimentBase.label}`,
      ordinal: null
    };
  }
  const here = selectedSnapshot();
  if (here === null) return null;
  return { snapshot_id: here.snapshot_id, label: "\u9009\u4E2D\u62CD", ordinal: here.ordinal };
}
async function runRollback(snapshotId) {
  if (rollbackBusy) return;
  rollbackBusy = true;
  rollbackError = "";
  rollbackResult = null;
  paintRollback();
  try {
    const result = await api.forkFrom(snapshotId, rollbackName);
    rollbackResult = result;
    rollbackName = "";
    setStatus(`forked ${result.fork} from step ${result.base_ordinal} \u2192 ${result.path}`);
  } catch (error) {
    rollbackResult = null;
    rollbackError = describe(error);
    setStatus(`rollback failed \u2014 ${rollbackError}`);
  } finally {
    rollbackBusy = false;
    paintRollback();
  }
}
function paintChanges() {
  const host = byId("changes");
  if (host === null) return;
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    host.innerHTML = "";
    return;
  }
  const dims = dimensionsActive();
  const head = `<div class="changes-head">
      <h2>Changed paths <span class="count">${snapshot.changes.length}</span></h2>
      <span class="hint">${dims ? "Highlighting selected dimensions" : "Click a path to compare parent \u2192 this step"}</span>
    </div>`;
  if (snapshot.parent === null) {
    host.innerHTML = `${head}<div class="change-list"><p class="empty pad">This is the root snapshot, so there is nothing to diff.</p></div>`;
    return;
  }
  if (snapshot.changes.length === 0) {
    host.innerHTML = `${head}<div class="change-list"><p class="empty pad">This step changed no paths.</p></div>`;
    return;
  }
  const rows = snapshot.changes.map(changeMarkup).join("");
  const noMatch = dims && !snapshot.changes.some((change) => changeMatchesDimensions(change, snapshot));
  host.innerHTML = `${head}${noMatch ? `<p class="empty">No changed paths match the selected dimensions.</p>` : ""}<div class="change-list">${rows}</div>`;
}
function changeMarkup(change) {
  const snapshot = selectedSnapshot();
  if (snapshot === null) return "";
  const dims = dimensionsActive();
  const matches = changeMatchesDimensions(change, snapshot);
  const isOpen = openPath === change.path;
  const writer = attribution(snapshot, change.path);
  const before = change.before_blob ?? "none";
  const after = change.after_blob ?? "none";
  const title = `${change.path} \xB7 before blob ${before} \xB7 after blob ${after}`;
  const classes = [
    "change",
    dims ? matches ? "hit" : "dim" : "",
    isOpen ? "open" : ""
  ].filter((part) => part !== "").join(" ");
  return `<div class="change-item">
    <button class="${classes}" type="button" data-path="${esc(change.path)}"
            aria-expanded="${isOpen ? "true" : "false"}" title="${esc(title)}">
      <span class="chip kind-${esc(change.kind)}">${esc(change.kind)}</span>
      <code class="path">${esc(change.path)}</code>
      ${writer === "" ? "" : `<span class="by" title="Capability recorded at this step for this path">${esc(writer)}</span>`}
      <span class="disclose" aria-hidden="true">${isOpen ? "\u25BE" : "\u25B8"}</span>
    </button>
    ${isOpen ? diffMarkup(change) : ""}
  </div>`;
}
function diffMarkup(change) {
  const state = openDiff;
  const badge = `<span class="chip kind-${esc(change.kind)}">${esc(change.kind)}</span><code>${esc(change.path)}</code>`;
  if (state === null) {
    return `<div class="diff"><div class="diff-head">${badge}</div></div>`;
  }
  if (state.state === "loading") {
    return `<div class="diff"><div class="diff-head">${badge}</div><div class="diff-loading">Reading the parent and step text from the kernel\u2026</div></div>`;
  }
  if (state.state === "error") {
    return `<div class="diff"><div class="diff-head">${badge}</div>
      <div class="diff-error">${esc(state.message)}
        <button class="btn small" type="button" data-act="retry-diff">Retry</button>
      </div></div>`;
  }
  const notes = [];
  if (state.beforeMissing) notes.push("The path did not exist in the parent step.");
  if (state.afterMissing) notes.push("The path has no readable content in this step.");
  const body = state.rows.length === 0 ? `<div class="diff-empty">No lines on either side of this step.</div>` : state.rows.map(diffRowMarkup).join("");
  return `<div class="diff">
    <div class="diff-head">${badge}
      <span class="diff-stat"><b class="adds">+${state.adds}</b><b class="dels">\u2212${state.dels}</b></span>
    </div>
    ${notes.length === 0 ? "" : `<div class="diff-note">${esc(notes.join(" "))}</div>`}
    <div class="diff-body">${body}</div>
    ${state.hidden > 0 ? `<div class="diff-more">\u2026 ${state.hidden} more lines not shown.</div>` : ""}
  </div>`;
}
function diffRowMarkup(row) {
  if (row.kind === "gap") {
    return `<div class="line gap">${esc(row.text)}</div>`;
  }
  const sign = row.kind === "add" ? "+" : row.kind === "del" ? "\u2212" : " ";
  return `<div class="line ${row.kind}"><span class="ln">${row.oldNo ?? ""}</span><span class="ln">${row.newNo ?? ""}</span><span class="sign">${sign}</span><span class="text">${esc(row.text)}</span></div>`;
}
function paintScrub() {
  const snapshot = selectedSnapshot();
  const range = byId("range");
  const pos = byId("pos");
  const prev = document.querySelector('[data-act="prev"]');
  const next = document.querySelector('[data-act="next"]');
  const play = byId("play");
  if (pos !== null) {
    pos.textContent = snapshot === null ? "\u2014" : `${snapshot.ordinal} / ${snapshots[snapshots.length - 1]?.ordinal ?? snapshot.ordinal}`;
  }
  if (range !== null) {
    range.max = String(Math.max(snapshots.length - 1, 0));
    range.value = String(selected < 0 ? 0 : selected);
    range.disabled = snapshots.length < 2;
    const span = Math.max(snapshots.length - 1, 1);
    const fraction = selected < 0 ? 0 : Math.round(selected / span * 100);
    range.style.setProperty("--fill", `${fraction}%`);
    range.setAttribute(
      "aria-valuetext",
      snapshot === null ? "No snapshots" : `Step ${snapshot.ordinal}${snapshot.at === null ? "" : `, ${clockOf(snapshot.at)}`}`
    );
  }
  if (prev !== null) prev.disabled = selected <= 0;
  if (next !== null) next.disabled = snapshots.length === 0 || selected >= snapshots.length - 1;
  if (play !== null) {
    play.disabled = snapshots.length < 2;
    play.classList.toggle("playing", playing);
    play.setAttribute("aria-pressed", playing ? "true" : "false");
    const label = playing ? "Pause" : isLatest() ? "Replay from the first step" : "Play";
    play.setAttribute("aria-label", label);
    play.title = playing ? "Pause (space)" : isLatest() ? "Replay from the first step (space)" : "Play (space)";
  }
}
function paintStrip() {
  const host = byId("strip");
  if (host === null) return;
  if (snapshots.length === 0) {
    host.innerHTML = "";
    return;
  }
  const execSnaps = new Set(executions.map((row) => row.snapshot));
  const taskSnaps = selectedTask === null ? null : new Set(
    executions.filter((row) => row.task_id === selectedTask).map((row) => row.snapshot)
  );
  const dims = dimensionsActive();
  const cells = snapshots.map((snapshot, index) => {
    const marked = taskSnaps === null ? execSnaps.has(snapshot.snapshot_id) : taskSnaps.has(snapshot.snapshot_id);
    const dim = dims && !snapshotMatchesDimensions(snapshot);
    const classes = ["cell", dim ? "dim" : "", marked ? "has-exec" : ""].filter((part) => part !== "").join(" ");
    const title = [
      `step ${snapshot.ordinal}`,
      clockOf(snapshot.at),
      plural(snapshot.changes.length, "change"),
      shortId(snapshot.snapshot_id)
    ].join(" \xB7 ");
    return `<button class="${classes}" type="button" data-step="${index}"
        title="${esc(title)}" aria-label="Step ${snapshot.ordinal}"></button>`;
  }).join("");
  host.innerHTML = `<div class="strip-track" id="strip-track">${cells}<span class="strip-playhead" id="strip-playhead" aria-hidden="true"></span></div>`;
  paintStripSelection();
}
function paintStripSelection() {
  const track = byId("strip-track");
  if (track === null) return;
  const cells = track.querySelectorAll(".cell");
  cells.forEach((cell, index) => {
    cell.classList.toggle("on", index === selected);
    cell.setAttribute("aria-current", index === selected ? "step" : "false");
  });
  const head = byId("strip-playhead");
  if (head !== null) {
    const fraction = (selected + 0.5) / Math.max(snapshots.length, 1) * 100;
    head.style.left = `${fraction}%`;
  }
  const on = track.querySelector(".cell.on");
  if (on !== null) on.scrollIntoView({ block: "nearest", inline: "nearest" });
}
function paintEvidence() {
  const host = byId("evidence");
  if (host === null) return;
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    host.innerHTML = `<p class="empty">No snapshots yet.</p>`;
    return;
  }
  const factList = factsAt(snapshot);
  const execList = scopedExecutions(executionsAt(snapshot, knownSnapshots())).sort(
    (a, b) => b.at - a.at
  );
  const factsBlock = factList.length === 0 ? `<p class="empty">No facts at this step.</p>` : `<ul class="ev-list">${factList.map(factMarkup).join("")}</ul>`;
  const execsBlock = execList.length === 0 ? `<p class="empty">No executions at this step.</p>` : `<ul class="ev-list">${execList.map(execMarkup).join("")}</ul>`;
  host.innerHTML = `
    <div class="ev-sub">
      <span>Facts <span class="count">${factList.length}</span></span>
      <span class="hint" title="view.facts with at \u2264 this step's timestamp, last 8">\u2264 step \xB7 last 8</span>
    </div>
    ${factsBlock}
    <div class="ev-sub">
      <span>Executions <span class="count">${execList.length}</span></span>
      <span class="hint" title="Snapshot match, or timestamp within 60 s when the execution's snapshot is off this timeline">same step \xB7 \xB160 s</span>
    </div>
    ${execsBlock}`;
}
function factMarkup(fact) {
  const detail = factDetail(fact);
  return `<li class="fact">
    <div class="fact-line">
      <span class="chip kind-${factKindClass(fact.kind)}">${esc(fact.kind)}</span>
      <code class="seq">#${fact.seq}</code>
      <span class="time" title="${esc(fullTime(fact.at))}">${clockOf(fact.at)}</span>
    </div>
    <div class="fact-sub"><code>${esc(fact.subject)}</code>${detail === "" ? "" : ` <span>${esc(detail)}</span>`}</div>
  </li>`;
}
function factDetail(fact) {
  let parsed;
  try {
    parsed = JSON.parse(fact.payload);
  } catch {
    return truncate(fact.payload, 90);
  }
  if (typeof parsed !== "object" || parsed === null) {
    return truncate(fact.payload, 90);
  }
  const payload = parsed;
  const parts = [];
  const capability = text(payload.capability);
  const target = text(payload.target);
  const grantee = text(payload.grantee);
  const action = text(payload.action);
  const refusal = text(payload.refusal);
  const reason = text(payload.reason);
  const error = text(payload.error);
  if (capability !== null && target !== null) parts.push(`${capability} ${target}`);
  else if (capability !== null) parts.push(capability);
  else if (target !== null) parts.push(target);
  if (action !== null && grantee !== null) parts.push(`${action} ${grantee}`);
  else if (grantee !== null) parts.push(grantee);
  if (refusal !== null && refusal !== "none") parts.push(`refusal: ${refusal}`);
  if (reason !== null) parts.push(reason);
  if (error !== null) parts.push(truncate(error, 70));
  return truncate(parts.join(" \xB7 "), 120);
}
function text(value) {
  return typeof value === "string" && value !== "" ? value : null;
}
function execMarkup(row) {
  const refused = row.refusal !== "" && row.refusal !== "none" ? `<span class="refusal">${esc(row.refusal)}</span>` : "";
  const task = row.task_id === null ? "" : `<span class="task-tag" title="Task ${esc(row.task_id)}">${esc(shortId(row.task_id))}</span>`;
  return `<li class="exec">
    <div class="exec-line">
      <span class="chip status-${esc(row.status)}">${esc(row.status)}</span>
      <code class="cap">${esc(row.capability)}</code>
      <span class="time" title="${esc(fullTime(row.at))}">${clockOf(row.at)}</span>
    </div>
    <div class="exec-sub"><code>${esc(row.target)}</code> ${refused} ${task}</div>
  </li>`;
}
function variantBlock() {
  if (variantsLoaded === null) {
    return `<p class="eval-fine">\u6B63\u5728\u95EE\u670D\u52A1\u7AEF\u80FD\u6362\u4EC0\u4E48\u2026</p>`;
  }
  if (variantsLoaded === false) {
    return `<p class="eval-note err">\u53D8\u4F53\u8868\u6CA1\u53D6\u5230\uFF0C\u8FD9\u6B21\u53EA\u80FD\u8DD1\u57FA\u7EBF\u3002</p>`;
  }
  if (variants.length === 0) {
    return `<p class="eval-fine">\u8FD9\u4E2A\u6784\u5EFA\u6CA1\u6709\u767B\u8BB0\u4EFB\u4F55\u53D8\u4F53\u3002</p>`;
  }
  const rows = variants.map(
    (variant) => `<label class="exp-variant">
        <input type="checkbox" class="exp-variant-box" value="${esc(variant.name)}"
          ${experimentVariants.has(variant.name) ? "checked" : ""} />
        <span class="exp-variant-body">
          <b>${esc(variant.name)}</b>
          <code class="exp-variant-cap">${esc(variant.capability)}</code>
          <span class="exp-variant-note">${esc(variant.documented)}</span>
        </span>
      </label>`
  ).join("");
  const captioned = experimentVariants.size === 0 ? `\u6CA1\u9009\u53D8\u4F53\uFF1A\u53EA\u8DD1\u57FA\u7EBF\u3002` : `\u57FA\u7EBF + ${plural(experimentVariants.size, "\u6761\u53D8\u4F53\u81C2")}\uFF1B\u6BCF\u6761\u81C2\u662F\u540C\u4E00\u4E2A\u8D77\u70B9\u3001\u540C\u4E00\u4EFD\u8F93\u5165\u3002`;
  return `<div class="exp-variants">${rows}</div>
    <p class="eval-fine">${captioned}</p>`;
}
function paintEval() {
  const host = byId("eval");
  if (host === null) return;
  const checkpoint = experimentCheckpoint();
  const base = checkpoint?.snapshot_id ?? "";
  const here = selectedSnapshot();
  const basePinned = experimentBase !== null;
  const selectedNote = base === "" ? `<p class="empty">\u9009\u4E00\u62CD\u4F5C\u4E3A\u8D77\u70B9\uFF0C\u624D\u80FD\u8DD1\u5B9E\u9A8C\u3002</p>` : `<p class="eval-fine">\u8D77\u70B9 <code title="${esc(base)}">${esc(base.slice(0, 12))}</code>${basePinned ? ` \xB7 \u6765\u81EA fork <b>${esc(checkpoint?.label.replace(/^fork /, "") ?? "")}</b>
             <button class="btn small" type="button" id="exp-drop-base"
               title="\u8D77\u70B9\u6539\u56DE\u5F53\u524D\u9009\u4E2D\u7684\u90A3\u4E00\u62CD">\u6539\u7528\u9009\u4E2D\u62CD</button>` : ` \xB7 step ${checkpoint?.ordinal ?? "\u2014"}\uFF08\u8DDF\u7740\u9009\u62E9\u5E26\u8D70\uFF09`}</p>`;
  const scriptLines = experimentScript.split("\n").map((line) => line.trim()).filter((line) => line !== "");
  const isFit = scriptLines.length > 0;
  const datasetNote = isFit ? `<span class="eval-fine">\u81EA\u5B9A\u4E49\u6307\u4EE4\uFF08fit\uFF0C${scriptLines.length} \u6761\uFF09</span>` : `<span class="eval-fine">\u91CD\u653E\u7236\u7EBF\uFF08history\uFF09</span>`;
  const windowNote = currentRange.since === null && currentRange.until === null ? `<span class="eval-fine">\u4E0D\u9650\u65F6\u95F4\uFF08\u9009\u62E9\u5E26\u91CC\u53EF\u4EE5\u9009\u4E00\u6BB5\uFF09</span>` : `<span class="eval-fine">\u65F6\u95F4\u6BB5\uFF1A${esc(currentRange.label)}</span>`;
  const taskRows = tasks.map(
    (task) => `<label class="exp-task">
        <input type="checkbox" class="exp-task-box" value="${esc(task.task_id)}"
          ${experimentTasks.has(task.task_id) ? "checked" : ""} />
        <span>${esc(task.name)}</span>
      </label>`
  ).join("");
  const taskBlock = isFit ? `<p class="eval-fine">\u81EA\u5B9A\u4E49\u6307\u4EE4\u4E0D\u770B task\uFF08fit \u6570\u636E\u81EA\u5E26\u8F93\u5165\uFF09\u3002</p>` : tasks.length === 0 ? `<p class="empty">\u8FD8\u6CA1\u6709 task\u3002\u7C92\u5EA6\u662F task\uFF1A\u5148\u5728 Brief \u91CC\u5EFA\u4E00\u4E2A\uFF0C\u6216\u8005\u7559\u7A7A = \u5168\u90E8\u3002</p>` : `<div class="exp-tasks">${taskRows}</div>
         <p class="eval-fine">${experimentTasks.size === 0 ? "\u4E0D\u9650 task\uFF1A\u91CD\u653E\u65F6\u95F4\u6BB5\u91CC\u7684\u5168\u90E8\u52A8\u4F5C" : `\u53EA\u91CD\u653E ${experimentTasks.size} \u4E2A task`}</p>`;
  const button = experimentBusy ? `<button class="btn" type="button" disabled>Running\u2026</button>` : base === "" ? `<button class="btn" type="button" disabled title="\u5148\u9009\u4E00\u62CD\u4F5C\u4E3A\u8D77\u70B9">Run experiment</button>` : `<button class="btn" type="button" id="run-experiment">Run experiment</button>`;
  host.innerHTML = `
    ${selectedNote}
    <div class="eval-sub">Dataset</div>
    <div class="exp-controls">
      <label class="exp-field">
        <span>\u6BCF\u4EFD\u8F93\u5165\u8DD1\u51E0\u6B21</span>
        <input id="exp-runs" type="number" min="1" max="20" value="${experimentRuns}" />
      </label>
      <div>${datasetNote} \xB7 ${windowNote}</div>
      <label class="exp-field wide">
        <span>\u81EA\u5B9A\u4E49\u6307\u4EE4\uFF08\u6BCF\u884C\u4E00\u6761\uFF1B\u7559\u7A7A = \u91CD\u653E\u7236\u7EBF\uFF09</span>
        <textarea id="exp-script" rows="3" spellcheck="false"
          placeholder='write docs/a.md "hello"'></textarea>
      </label>
    </div>
    <div class="eval-sub">Variants</div>
    ${variantBlock()}
    <div class="eval-sub">Tasks</div>
    ${taskBlock}
    <div class="exp-actions">${button}</div>
    ${experimentError === "" ? "" : `<p class="eval-note err">${esc(experimentError)}</p>`}
    ${experiment === null ? "" : experimentMarkup(experiment)}`;
  for (const box of host.querySelectorAll(".exp-task-box")) {
    box.addEventListener("change", () => {
      if (box.checked) experimentTasks.add(box.value);
      else experimentTasks.delete(box.value);
      paintEval();
    });
  }
  for (const box of host.querySelectorAll(".exp-variant-box")) {
    box.addEventListener("change", () => {
      if (box.checked) experimentVariants.add(box.value);
      else experimentVariants.delete(box.value);
      paintEval();
    });
  }
  const script = byId("exp-script");
  if (script !== null) {
    script.value = experimentScript;
    script.addEventListener("input", () => {
      experimentScript = script.value;
    });
  }
  const runs = byId("exp-runs");
  if (runs !== null) {
    runs.addEventListener("change", () => {
      const parsed = Number.parseInt(runs.value, 10);
      experimentRuns = Number.isFinite(parsed) && parsed >= 1 ? Math.min(parsed, 20) : 1;
    });
  }
  byId("run-experiment")?.addEventListener("click", () => {
    void runExperiment(base);
  });
  byId("exp-drop-base")?.addEventListener("click", () => {
    experimentBase = null;
    paintRollback();
    paintEval();
  });
}
async function runExperiment(base) {
  if (base === "" || experimentBusy) return;
  experimentBusy = true;
  experimentError = "";
  paintEval();
  try {
    const lines = experimentScript.split("\n").map((line) => line.trim()).filter((line) => line !== "");
    const order = { base, name: "assay", ticks: experimentRuns };
    if (lines.length > 0) {
      order.dataset = {
        kind: "fit",
        rows: lines.map((command) => ({ command }))
      };
    } else {
      order.dataset = {
        kind: "history",
        tasks: [...experimentTasks],
        since: currentRange.since ?? void 0,
        until: currentRange.until ?? void 0,
        detail: currentRange.label
      };
    }
    if (experimentVariants.size > 0) {
      order.variables = [...experimentVariants].map((variant) => ({ variant }));
    }
    experiment = await api.experiment(order);
  } catch (error) {
    experiment = null;
    experimentError = error instanceof ApiError ? `${error.code}: ${error.message}` : String(error);
  } finally {
    experimentBusy = false;
    paintEval();
  }
}
function experimentMarkup(result) {
  const arms = result.arms.map((arm) => {
    const label = arm.baseline ? "baseline" : arm.variable ?? "?";
    const diverged = arm.baseline ? "" : arm.diverged ? `<span class="badge diverged">diverged</span>` : `<span class="badge same">same</span>`;
    const stats = arm.stats;
    const changes = arm.diff === void 0 || arm.diff.length === 0 ? `<p class="empty">No file changes.</p>` : `<ul class="exp-changes">${arm.diff.map(
      (row) => `<li><code>${esc(row.path)}</code>
                   <span>${esc(row.kind)}</span>
                   <b class="add">+${row.lines_added}</b>
                   <b class="del">\u2212${row.lines_removed}</b></li>`
    ).join("")}</ul>`;
    return `<div class="exp-arm">
        <div class="exp-arm-head"><b>${esc(label)}</b>${diverged}</div>
        <div class="eval-grid">
          <div class="stat"><b>${stats.steps}</b><span>steps</span></div>
          <div class="stat"><b>${stats.refused}</b><span>refused</span></div>
          <div class="stat"><b>${stats.changed_files}</b><span>files</span></div>
          <div class="stat"><b>${stats.lines_added}</b><span>lines +</span></div>
          <div class="stat"><b>${stats.lines_removed}</b><span>lines \u2212</span></div>
        </div>
        ${arm.detail === "" ? "" : `<p class="eval-note err">${esc(arm.detail)}</p>`}
        ${changes}
      </div>`;
  }).join("");
  const warning = result.unstable ? `<p class="eval-note warn">\u57FA\u7EBF\u81EA\u5DF1\u5C31\u6539\u4E86\u4E1C\u897F \u2014\u2014 \u8FD9\u4E2A\u8D77\u70B9\u4E0A\u7684\u91CD\u8DD1\u4E0D\u7A33\u5B9A\uFF0C
       \u4E0B\u9762\u7684\u5BF9\u6BD4\u53EA\u80FD\u5F53\u4F5C\u53C2\u8003\u3002</p>` : "";
  return `<div class="exp-result">
    ${warning}
    <p class="eval-fine">${result.dataset.kind} \xB7 ${result.mode} \xB7
      ${plural(result.arms.length, "arm")}</p>
    ${arms}
    <p class="eval-fine">These are counts, not scores: this build records how much
      changed, not whether it was better.</p>
  </div>`;
}
function paintSelection() {
  paintStep();
  paintRollback();
  paintChanges();
  paintScrub();
  paintStripSelection();
  paintEvidence();
}
function paintAll() {
  paintTasks();
  paintDims();
  paintPolicy();
  paintStep();
  paintRollback();
  paintChanges();
  paintScrub();
  paintStrip();
  paintEvidence();
  paintApprovals();
  paintEval();
  paintStatus();
}
function buildDiffRows(lines) {
  const full = [];
  let oldNo = 0;
  let newNo = 0;
  let adds = 0;
  let dels = 0;
  for (const line of lines) {
    if (line.kind === "same") {
      oldNo += 1;
      newNo += 1;
      full.push({ kind: "same", text: line.text, oldNo, newNo });
    } else if (line.kind === "del") {
      oldNo += 1;
      dels += 1;
      full.push({ kind: "del", text: line.text, oldNo, newNo: null });
    } else {
      newNo += 1;
      adds += 1;
      full.push({ kind: "add", text: line.text, oldNo: null, newNo });
    }
  }
  const keep = /* @__PURE__ */ new Set();
  full.forEach((row, index2) => {
    if (row.kind === "same") return;
    const from = Math.max(0, index2 - DIFF_CONTEXT);
    const to = Math.min(full.length - 1, index2 + DIFF_CONTEXT);
    for (let around = from; around <= to; around += 1) keep.add(around);
  });
  const rows = [];
  let index = 0;
  while (index < full.length) {
    if (keep.has(index)) {
      rows.push(full[index]);
      index += 1;
      continue;
    }
    const start = index;
    while (index < full.length && !keep.has(index)) index += 1;
    const skipped = index - start;
    rows.push({
      kind: "gap",
      text: `\u2026 ${skipped} unchanged ${skipped === 1 ? "line" : "lines"}`,
      oldNo: null,
      newNo: null
    });
  }
  if (rows.length > MAX_DIFF_ROWS) {
    return {
      rows: rows.slice(0, MAX_DIFF_ROWS),
      adds,
      dels,
      hidden: rows.length - MAX_DIFF_ROWS
    };
  }
  return { rows, adds, dels, hidden: 0 };
}
async function openChange(change, force = false) {
  const snapshot = selectedSnapshot();
  if (snapshot === null) return;
  const key = `${snapshot.snapshot_id}|${change.path}`;
  const cached = diffCache.get(key);
  if (cached !== void 0 && !force) {
    openPath = change.path;
    openDiff = cached;
    paintChanges();
    return;
  }
  const seq = diffSeq += 1;
  openPath = change.path;
  openDiff = { state: "loading" };
  paintChanges();
  const parent = snapshot.parent;
  let before = "";
  let after = "";
  let beforeMissing = false;
  let afterMissing = false;
  try {
    try {
      after = await api.file(snapshot.snapshot_id, change.path);
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) afterMissing = true;
      else throw error;
    }
    if (parent === null) {
      beforeMissing = true;
    } else {
      try {
        before = await api.file(parent, change.path);
      } catch (error) {
        if (error instanceof ApiError && error.status === 404) beforeMissing = true;
        else throw error;
      }
    }
  } catch (error) {
    if (seq !== diffSeq) return;
    openDiff = { state: "error", message: describe(error) };
    paintChanges();
    return;
  }
  if (seq !== diffSeq) return;
  if (openPath !== change.path) return;
  if (selectedSnapshot()?.snapshot_id !== snapshot.snapshot_id) return;
  const built = buildDiffRows(lineDiff(before, after));
  const ready = {
    state: "ready",
    rows: built.rows,
    adds: built.adds,
    dels: built.dels,
    hidden: built.hidden,
    beforeMissing,
    afterMissing
  };
  diffCache.set(key, ready);
  openDiff = ready;
  paintChanges();
}
function toggleChange(path) {
  if (openPath === path) {
    openPath = null;
    openDiff = null;
    diffSeq += 1;
    paintChanges();
    return;
  }
  const change = selectedSnapshot()?.changes.find((row) => row.path === path);
  if (change === void 0) return;
  void openChange(change);
}
function retryDiff() {
  const snapshot = selectedSnapshot();
  if (snapshot === null || openPath === null) return;
  const change = snapshot.changes.find((row) => row.path === openPath);
  if (change !== void 0) void openChange(change, true);
}
function stopPlayback() {
  if (playTimer !== null) {
    window.clearInterval(playTimer);
    playTimer = null;
  }
  playing = false;
}
function selectStep(index, options = {}) {
  if (snapshots.length === 0) return;
  const bounded = Math.min(Math.max(index, 0), snapshots.length - 1);
  if (options.keepPlaying !== true) stopPlayback();
  if (bounded !== selected) {
    selected = bounded;
    openPath = null;
    openDiff = null;
    diffSeq += 1;
  }
  paintSelection();
}
function stepBy(delta) {
  if (snapshots.length === 0) return;
  selectStep(selected + delta);
}
function advance() {
  if (!playing) return;
  if (selected >= snapshots.length - 1) {
    stopPlayback();
    paintSelection();
    return;
  }
  selectStep(selected + 1, { keepPlaying: true });
  if (selected >= snapshots.length - 1) {
    stopPlayback();
    paintSelection();
  }
}
function togglePlay() {
  if (playing) {
    stopPlayback();
    paintSelection();
    return;
  }
  if (snapshots.length < 2) return;
  if (isLatest()) {
    selectStep(0, { keepPlaying: true });
  }
  playing = true;
  playTimer = window.setInterval(advance, PLAY_MS);
  paintSelection();
}
function goLatest() {
  if (snapshots.length === 0) return;
  selectStep(latestIndex());
}
function selectTask(taskId) {
  selectedTask = taskId;
  paintTasks();
  paintStrip();
  paintEvidence();
  paintStep();
  paintChanges();
  if (taskId === null) return;
  const mine = executions.filter((row) => row.task_id === taskId);
  if (mine.length === 0) {
    setStatus(`No executions recorded for ${taskLabel(taskId)} in this view.`);
    return;
  }
  const steps = mine.map((row) => indexOfSnapshot(row.snapshot)).filter((index) => index >= 0);
  if (steps.length === 0) {
    setStatus(`${taskLabel(taskId)} has no step on this timeline.`);
    return;
  }
  selectStep(Math.max(...steps));
}
function pendingApprovals() {
  return approvals.filter((row) => row.state === "pending");
}
function approvalCard(row) {
  const danger = isDestructive(row.capability, row.command);
  const mine = me !== null && row.subject === me.subject;
  const canDecide = me?.administrator === true && !mine;
  const draft = approvalDrafts.get(row.approval_id) ?? "";
  const busy = decidingId === row.approval_id;
  const disabled = busy || decidingId !== null;
  const verb = danger ? "Delete" : "Change";
  const origin = checkpointAt(row.requested_at);
  const gate = canDecide ? "" : mine ? `<p class="ap-gate">\u4F60\u81EA\u5DF1\u7684\u8BF7\u6C42\u2014\u2014\u6279\u51C6\u8981\u53E6\u4E00\u4E2A\u4EBA\u6765\uFF08self-review \u88AB\u5185\u6838\u62D2\u7EDD\uFF09\u3002</p>` : `<p class="ap-gate">\u53EA\u6709 <code>human:</code> \u4EE4\u724C\u80FD\u6279\u3002\u8FD9\u4E2A\u8EAB\u4EFD\u6279\u4E0D\u4E86\uFF0C\u5355\u5B50\u8FD8\u5728\u8FD9\u91CC\u3002</p>`;
  const needsReason = danger && draft.trim() === "";
  const approveTitle = needsReason ? "\u5220\u9664\u7C7B\u64CD\u4F5C\uFF1A\u5148\u5728 Comment \u91CC\u5199\u4E0B\u51ED\u4EC0\u4E48\u6279\u51C6\u5B83" : canDecide ? "" : "\u8FD9\u4E2A\u8EAB\u4EFD\u6279\u4E0D\u4E86";
  const approveDisabled = !canDecide || disabled || needsReason;
  return `<li class="ap-card${danger ? " danger" : ""}" data-approval="${esc(row.approval_id)}">
    <div class="ap-head">
      <span class="chip ap-kind ${danger ? "danger" : "mutate"}">${danger ? "delete" : "change"}</span>
      <code class="ap-cap">${esc(row.capability)}</code>
      <span class="ap-left" title="expires at ${esc(fullTime(row.expires_at))}">${esc(remaining(row.expires_at, approvalsAt))} left</span>
    </div>
    <pre class="ap-cmd"><code>${esc(row.command)}</code></pre>
    <dl class="ap-evidence">
      <dt>checkpoint</dt>
      <dd>${origin === null ? `<span class="ap-unknown">\u8FD9\u4E00\u6B65\u7684\u5FEB\u7167\u4E0D\u5728\u5F53\u524D\u89C6\u56FE\u91CC\uFF08\u4E0D\u77E5\u9053\u5B83\u8DD1\u5728\u54EA\u6761\u5386\u53F2\u4E0A\uFF09</span>` : `<code title="${esc(origin.snapshot_id)}">${esc(shortId(origin.snapshot_id))}</code>
           <span class="ap-unknown">step ${origin.ordinal}</span>`}</dd>
      <dt>subject</dt>
      <dd><code>${esc(row.subject)}</code>${row.subject.startsWith("model:") ? ` <span class="ap-unknown">\u6A21\u578B\u8BF7\u6C42</span>` : ""}${mine ? ` <span class="ap-unknown">\u5C31\u662F\u4F60</span>` : ""}</dd>
      <dt>capability</dt>
      <dd><code>${esc(row.capability)}</code>${danger ? ` <span class="ap-unknown">\u5220\u9664\u7C7B \xB7 \u53EA\u80FD\u9760\u56DE\u6EDA\u62FF\u56DE\u6765</span>` : ` <span class="ap-unknown">\u6539\u5185\u5BB9 \xB7 \u53EF\u56DE\u6EDA</span>`}</dd>
      <dt>target</dt>
      <dd><code>${esc(row.target)}</code></dd>
      <dt>asked</dt>
      <dd>${esc(fullTime(row.requested_at))}</dd>
    </dl>
    ${row.reason === "" ? "" : `<p class="ap-reason">\u4E3A\u4EC0\u4E48\u6765\u95EE\uFF1A${esc(truncate(row.reason, 140))}</p>`}
    ${gate}
    <label class="ap-comment">
      <span>Comment <span class="ap-required">${needsReason ? "\u5220\u9664\u7C7B\u5FC5\u987B\u5199\u7406\u7531\u624D\u80FD\u6279\u51C6" : "\u843D\u76D8\uFF0C\u6210\u4E3A\u4EE5\u540E\u5224\u65AD\u5E72\u9884\u503C\u4E0D\u503C\u5F97\u7684\u8BC1\u636E"}</span></span>
      <input type="text" class="ap-comment-input" data-comment="${esc(row.approval_id)}"
             placeholder="\u4E3A\u4EC0\u4E48\u6279 / \u4E3A\u4EC0\u4E48\u4E0D\u6279" spellcheck="false"
             value="${esc(draft)}"${canDecide ? "" : " disabled"}>
    </label>
    <div class="ap-actions">
      <button class="btn small ap-approve" type="button"
              data-approve="${esc(row.approval_id)}"${approveDisabled ? " disabled" : ""}
              title="${esc(approveTitle)}">
        ${busy ? "Approving\u2026" : `Approve ${verb.toLowerCase()}`}
      </button>
      <button class="btn small ap-deny" type="button"
              data-deny="${esc(row.approval_id)}"${canDecide && !disabled ? "" : " disabled"}
              title="${esc(canDecide ? "\u62D2\u7EDD\u5B83\uFF1B\u7406\u7531\u4F1A\u843D\u76D8" : "\u8FD9\u4E2A\u8EAB\u4EFD\u6279\u4E0D\u4E86")}">
        Deny
      </button>
      <a class="ap-link" href="/authority" title="Full approval history in the Access face">Access \u2197</a>
    </div>
    <p class="ap-cite">digest ${esc(row.command_digest.slice(0, 16))} \xB7 ${esc(row.approval_id)}</p>
  </li>`;
}
function checkpointAt(asked) {
  let best = null;
  for (const row of snapshots) {
    if (row.at === null || row.at > asked) continue;
    if (best === null || (best.at ?? 0) < row.at) best = row;
  }
  return best;
}
function paintApprovals() {
  const host = byId("approvals");
  const count = byId("approvals-count");
  if (host === null) return;
  const waiting = pendingApprovals();
  if (count !== null) {
    count.textContent = approvalsLoaded === true && waiting.length > 0 ? String(waiting.length) : "";
  }
  if (approvalsLoaded === null) {
    host.innerHTML = `<p class="empty">Loading approvals\u2026</p>`;
    return;
  }
  if (!approvalsLoaded) {
    host.innerHTML = `<p class="approval-missing">\u6CA1\u53D6\u5230\u5BA1\u6279\u5217\u8868 \u2014 \u8FD9\u91CC\u4EC0\u4E48\u90FD\u4E0D\u663E\u793A\uFF0C
      \u4E0D\u4EE3\u8868\u6CA1\u6709\u5F85\u6279\u7684\u8BF7\u6C42\u3002\u5185\u6838\u53EF\u80FD\u6CA1\u63A5\u5BA1\u6279\u961F\u5217\uFF0C\u6216\u8005\u4EE4\u724C\u770B\u4E0D\u4E86\u3002
      <a class="link" href="/authority">\u5728 Access \u91CC\u770B</a></p>`;
    return;
  }
  const note = decisionNote === "" ? "" : `<p class="ap-note">${esc(decisionNote)}</p>`;
  const meNote = meFailed ? `<p class="ap-gate">\u4F60\u7684\u8EAB\u4EFD\u6CA1\u53D6\u5230\uFF0C\u6240\u4EE5\u4E0D\u77E5\u9053\u8BE5\u4E0D\u8BE5\u7ED9\u4F60\u6309\u94AE\u2014\u2014\u5355\u5B50\u7167\u5217\u3002</p>` : me !== null && !me.administrator ? `<p class="ap-gate">\u8FD9\u4E2A\u4EE4\u724C\u662F <code>${esc(me.subject)}</code>\uFF0C\u4E0D\u662F <code>human:</code>\uFF1A\u770B\u5F97\u89C1\uFF0C\u6279\u4E0D\u4E86\u3002</p>` : "";
  if (waiting.length === 0) {
    host.innerHTML = `<p class="empty">\u6CA1\u6709\u5F85\u6279 \u2014 \u8FD9\u4E00\u523B\u6CA1\u6709\u4EBA\u5728\u7B49\u51B3\u5B9A\u3002</p>${note}${meNote}`;
    return;
  }
  const dangerous = waiting.filter((row) => isDestructive(row.capability, row.command)).length;
  const legend = dangerous === 0 ? `<p class="ap-legend">\u8FD9\u6279\u90FD\u662F\u6539\u5185\u5BB9\u7684\uFF08<code>write</code> / <code>edit</code> / \u2026\uFF09\uFF0C\u64A4\u9500\u9760\u56DE\u6EDA\u3002</p>` : `<p class="ap-legend"><span class="chip ap-kind danger">delete</span> \u7684\u7EA2\u8FB9\u5355\u5B50\u662F<b>\u5220\u9664\u7C7B</b>\uFF1A
       \u5185\u5BB9\u4F1A\u4ECE\u8FD9\u4E00\u6B65\u4E4B\u540E\u6D88\u5931\uFF0C\u53EA\u80FD\u9760\u56DE\u6EDA\u5FEB\u7167\u62FF\u56DE\u6765\u3002\u4E00\u5171 ${dangerous} \u5F20\u2014\u2014
       \u5B83\u4EEC\u5FC5\u987B\u5199\u4E0A\u7406\u7531\u624D\u80FD\u6279\u51C6\u3002</p>`;
  host.innerHTML = `
    <p class="ap-legend">\u6279\u51C6\u53EA\u5BF9<b>\u90A3\u4E00\u6761\u6307\u4EE4</b>\u6709\u6548\u4E00\u6B21\uFF08\u6458\u8981\u4F1A\u5728\u6267\u884C\u524D\u518D\u6BD4\u4E00\u904D\uFF09\u3002
      \u8FD9\u662F\u4E00\u6B21**\u4EBA\u7C7B\u5224\u5B9A**\uFF1A\u7406\u7531\u4F1A\u843D\u76D8\uFF0C\u6210\u4E3A"\u8FD9\u4E2A\u5E72\u9884\u503C\u4E0D\u503C\u5F97"\u7684\u8BC1\u636E\u3002</p>
    ${legend}
    ${note}
    ${meNote}
    <ul class="ap-list">${waiting.map(approvalCard).join("")}</ul>`;
}
async function decideApproval(approvalId, decision) {
  if (decidingId !== null) return;
  decidingId = approvalId;
  decisionNote = "";
  paintApprovals();
  try {
    const comment = approvalDrafts.get(approvalId) ?? "";
    const row = await api.decideApproval(approvalId, decision, comment);
    approvalDrafts.delete(approvalId);
    decisionNote = decision === "approved" ? `\u6279\u51C6\u4E86 ${row.capability} on ${row.target} \u2014\u2014 \u53EA\u5BF9\u90A3\u6761\u6307\u4EE4\u6709\u6548\u4E00\u6B21\uFF1B\u8981\u771F\u7684\u8DD1\uFF0C\u53BB Access \u6309 Run once\u3002` : `\u62D2\u7EDD\u4E86 ${row.capability} on ${row.target}${comment === "" ? "" : `\uFF08${comment}\uFF09`}\u3002`;
  } catch (error) {
    decisionNote = `\u6CA1\u6210\u529F\uFF1A${describe(error)}`;
    await refreshApprovals();
  } finally {
    decidingId = null;
    paintApprovals();
  }
}
async function refreshApprovals() {
  try {
    const listed = await api.approvals("pending");
    approvals = listed.approvals;
    approvalsAt = Date.now() / 1e3;
    approvalsLoaded = true;
  } catch {
    approvalsLoaded = false;
  }
}
function toggleInbox() {
  inboxOpen = !inboxOpen;
  const old = document.getElementById("inbox");
  if (old !== null) old.outerHTML = inboxMarkup(inboxOpen, tasks);
}
root.addEventListener("click", (event) => {
  const target = event.target;
  if (!(target instanceof Element)) return;
  if (target.closest("#inbox") !== null) {
    toggleInbox();
    return;
  }
  const action = target.closest("[data-act]")?.dataset.act;
  if (action !== void 0) {
    if (action === "prev") stepBy(-1);
    else if (action === "next") stepBy(1);
    else if (action === "play") togglePlay();
    else if (action === "end") goLatest();
    else if (action === "retry-diff") retryDiff();
    return;
  }
  if (target.closest("#rb-go") !== null) {
    const snapshot = rollbackTarget();
    if (snapshot !== null && !isAtHead() && !rollbackBusy) {
      void runRollback(snapshot.snapshot_id);
    }
    return;
  }
  if (target.closest("#rb-use-base") !== null) {
    useForkAsExperimentBase();
    return;
  }
  const pathButton = target.closest("[data-path]");
  if (pathButton !== null) {
    toggleChange(pathButton.dataset.path ?? "");
    return;
  }
  const stepButton = target.closest("[data-step]");
  if (stepButton !== null) {
    const index = Number(stepButton.dataset.step);
    if (Number.isFinite(index)) selectStep(index);
    return;
  }
  const taskButton = target.closest("[data-task]");
  if (taskButton !== null) {
    const id = taskButton.dataset.task ?? "";
    selectTask(id === "" ? null : id);
    return;
  }
  const approveButton = target.closest("[data-approve]");
  if (approveButton !== null) {
    void decideApproval(approveButton.dataset.approve ?? "", "approved");
    return;
  }
  const denyButton = target.closest("[data-deny]");
  if (denyButton !== null) {
    void decideApproval(denyButton.dataset.deny ?? "", "denied");
  }
});
root.addEventListener("input", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLInputElement)) return;
  if (target.id === "rb-name") {
    rollbackName = target.value;
    return;
  }
  if (target.id === "task-filter") {
    taskQuery = target.value;
    paintTasks();
    return;
  }
  if (target.dataset.comment !== void 0) {
    approvalDrafts.set(target.dataset.comment, target.value);
    return;
  }
  if (target.id === "range") {
    const index = Number(target.value);
    if (Number.isFinite(index)) selectStep(index);
  }
});
root.addEventListener("change", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLInputElement)) return;
  const dim = target.dataset.dim;
  if (dim === void 0) return;
  const value = target.dataset.value ?? "";
  if (dim === "cap") {
    if (target.checked) dimCaps.add(value);
    else dimCaps.delete(value);
  } else if (dim === "path") {
    if (target.checked) dimPaths.add(value);
    else dimPaths.delete(value);
  } else {
    return;
  }
  paintStrip();
  paintChanges();
  paintStep();
});
function isTypingTarget(target) {
  if (!(target instanceof HTMLElement)) return false;
  if (target.isContentEditable) return true;
  return target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.tagName === "SELECT";
}
document.addEventListener("keydown", (event) => {
  const target = event.target;
  if (target instanceof Element && target.closest("#inbox") !== null) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      toggleInbox();
    }
    return;
  }
  if (isTypingTarget(target)) return;
  if (event.metaKey || event.ctrlKey || event.altKey) return;
  if (event.key === " ") {
    event.preventDefault();
    togglePlay();
    return;
  }
  if (event.key === "ArrowLeft") {
    event.preventDefault();
    stepBy(-1);
    return;
  }
  if (event.key === "ArrowRight") {
    event.preventDefault();
    stepBy(1);
    return;
  }
  if (event.key === "End") {
    event.preventDefault();
    goLatest();
  }
});
function applyView(view) {
  snapshots = [...view.snapshots].sort((a, b) => a.ordinal - b.ordinal);
  facts = [...view.facts].sort((a, b) => a.seq - b.seq);
  executions = [...view.executions];
  tasks = [...view.tasks];
  paths = [...view.paths];
  current = view.current;
  tick = view.tick ?? null;
  const currentIndex = snapshots.findIndex((row) => row.snapshot_id === current);
  selected = currentIndex >= 0 ? currentIndex : snapshots.length - 1;
  if (selectedTask !== null && !tasks.some((row) => row.task_id === selectedTask)) {
    selectedTask = null;
  }
}
async function load() {
  try {
    const view = await api.view(200);
    applyView(view);
    readFailed = false;
    connected = true;
    status = `${plural(snapshots.length, "snapshot")} \xB7 ${plural(executions.length, "execution")} \xB7 ${plural(facts.length, "fact")}`;
    snapshots = snapshotsInRange(snapshots, currentRange);
  } catch (error) {
    readFailed = true;
    connected = false;
    status = `offline \u2014 ${describe(error)}`;
    toolsLoaded = false;
    grantsLoaded = false;
    approvalsLoaded = false;
    variantsLoaded = false;
    me = null;
    meFailed = true;
    paintShell();
    paintAll();
    return;
  }
  const [toolResult, grantResult, approvalResult, variantResult, meResult] = await Promise.allSettled([
    api.tools(),
    api.grants(),
    api.approvals("pending"),
    api.variants(),
    api.me()
  ]);
  const failures = [];
  toolsLoaded = toolResult.status === "fulfilled";
  grantsLoaded = grantResult.status === "fulfilled";
  approvalsLoaded = approvalResult.status === "fulfilled";
  variantsLoaded = variantResult.status === "fulfilled";
  if (toolResult.status === "fulfilled") tools = toolResult.value.tools;
  else failures.push(`tools: ${describe(toolResult.reason)}`);
  if (grantResult.status === "fulfilled") grants = grantResult.value.grants;
  else failures.push(`grants: ${describe(grantResult.reason)}`);
  if (approvalResult.status === "fulfilled") {
    approvals = approvalResult.value.approvals;
    approvalsAt = Date.now() / 1e3;
  } else failures.push(`approvals: ${describe(approvalResult.reason)}`);
  if (variantResult.status === "fulfilled") variants = variantResult.value.variants;
  else failures.push(`variants: ${describe(variantResult.reason)}`);
  if (meResult.status === "fulfilled") {
    me = meResult.value;
    meFailed = false;
  } else {
    me = null;
    meFailed = true;
    failures.push(`me: ${describe(meResult.reason)}`);
  }
  if (failures.length > 0) status = `${status} \xB7 ${failures.join(" \xB7 ")}`;
  paintShell();
  paintAll();
}
async function probeHealth() {
  try {
    const response = await fetch("/v1/health", {
      headers: { Authorization: `Bearer ${token2}` }
    });
    const reachable = response.ok && !readFailed;
    if (!reachable) {
      connected = false;
      if (!readFailed) status = "offline";
      paintStatus();
      return;
    }
    if (!connected) {
      connected = true;
      paintStatus();
    }
  } catch {
    connected = false;
    if (!readFailed) status = "offline";
    paintStatus();
  }
}
async function boot() {
  await load();
  ensurePicker();
  await probeHealth();
}
paintShell();
paintAll();
void boot();
//# sourceMappingURL=assay.js.map
