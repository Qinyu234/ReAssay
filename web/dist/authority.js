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

// src/authority/main.ts
var api = new Api();
var root = document.querySelector("#root");
if (root === null) throw new Error("root missing");
var me = null;
var grants = [];
var tokens = [];
var tools = [];
var approvals = [];
var tasks = [];
var status = "Connecting\u2026";
var busy = false;
var lastSecret = null;
var lastSecretFor = null;
var inboxOpen = false;
function setStatus(text) {
  status = text;
  paint();
}
function describe(error) {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}
function when(seconds) {
  const date = new Date(seconds * 1e3);
  return date.toISOString().replace("T", " ").slice(0, 16);
}
function shortId(value) {
  return value.length > 14 ? `${value.slice(0, 14)}\u2026` : value;
}
function grantRow(row) {
  const state = row.revoked_at !== null ? `<span class="bad off">revoked</span>` : row.active ? `<span class="bad on">active</span>` : `<span class="bad off">expired</span>`;
  const action = row.active && me?.administrator ? `<button data-action="revoke-grant" data-id="${esc(row.grant_id)}">Revoke</button>` : "";
  return `<tr>
    <td><code>${esc(shortId(row.grant_id))}</code></td>
    <td><code>${esc(row.subject)}</code></td>
    <td><code>${esc(row.capability)}</code></td>
    <td>${row.paths.map((p) => `<code>${esc(p)}</code>`).join(" ")}</td>
    <td>${when(row.expires_at)}</td>
    <td>${state}</td>
    <td>${action}</td>
  </tr>`;
}
function tokenRow(row) {
  const state = row.revoked_at !== null ? `<span class="bad off">revoked</span>` : `<span class="bad on">live</span>`;
  const action = row.revoked_at === null && me?.administrator ? `<button data-action="revoke-token" data-id="${esc(row.token_id)}">Revoke</button>` : "";
  return `<tr>
    <td><code>${esc(row.name)}</code></td>
    <td><code>${esc(row.subject)}</code></td>
    <td>${when(row.expires_at)}</td>
    <td>${state}</td>
    <td>${action}</td>
  </tr>`;
}
function approvalRow(row) {
  const state = `<span class="bad ${row.state === "approved" ? "on" : row.state === "pending" ? "wait" : "off"}">${esc(row.state)}</span>`;
  const actions = [];
  if (me?.administrator && row.state === "pending") {
    actions.push(
      `<button data-action="decide-approval" data-id="${esc(row.approval_id)}" data-decision="approved">Approve</button>`
    );
    actions.push(
      `<button data-action="decide-approval" data-id="${esc(row.approval_id)}" data-decision="denied">Deny</button>`
    );
  }
  if (row.state === "approved" && me?.administrator) {
    actions.push(
      `<button class="primary" data-action="resume-approval" data-id="${esc(row.approval_id)}">Run once</button>`
    );
  }
  return `<tr>
    <td><code>${esc(row.subject)}</code></td>
    <td><code class="cmd">${esc(row.command)}</code></td>
    <td>${when(row.expires_at)}</td>
    <td>${state}</td>
    <td>${actions.join(" ")}</td>
  </tr>`;
}
function forms() {
  if (me === null) return "";
  if (!me.administrator) {
    return `<div class="note">
      <strong>Read-only.</strong> This token is <code>${esc(me.subject)}</code>,
      which is not a <code>human:</code> subject. Issuing and revoking needs a human
      token \u2014 a model cannot widen its own authority.
    </div>`;
  }
  const writable = tools.filter((tool) => tool.mutates);
  const options = writable.map(
    (tool) => `<option value="${esc(tool.capability)}">${esc(tool.capability)} \u2014 ${esc(tool.summary)}</option>`
  ).join("");
  return `
  <section class="panel">
    <h2>Issue a grant</h2>
    <p class="hint">A grant is data. It names a subject, one capability, and the
    paths it covers. It is appended to <code>grants.jsonl</code>; revoking appends
    to <code>revocations.jsonl</code> and never rewrites the grant.</p>
    <div class="form">
      <label>Subject<input id="grant-subject" placeholder="model:planner" spellcheck="false"></label>
      <label>Capability<select id="grant-capability">${options}</select></label>
      <label>Paths<input id="grant-paths" placeholder="docs/, web/src/" spellcheck="false"></label>
      <label>Hours<input id="grant-hours" type="number" min="1" value="24"></label>
      <button class="primary" data-action="issue-grant">Issue grant</button>
    </div>
  </section>
  <section class="panel">
    <h2>Mint a token</h2>
    <p class="hint">The secret is shown <strong>once</strong>. Only its SHA-256
    digest is stored \u2014 if you lose it, mint another and revoke the old one.</p>
    <div class="form">
      <label>Name<input id="token-name" placeholder="planner" spellcheck="false"></label>
      <label>Subject<input id="token-subject" placeholder="model:planner" spellcheck="false"></label>
      <label>Hours<input id="token-hours" type="number" min="1" value="2160"></label>
      <button class="primary" data-action="issue-token">Mint token</button>
    </div>
    ${lastSecret === null ? "" : `<div class="secret">
      <div class="secret-head">Secret for <code>${esc(lastSecretFor ?? "")}</code> \u2014 copy it now, it will not be shown again.</div>
      <pre id="secret">${esc(lastSecret)}</pre>
      <button data-action="dismiss-secret">I copied it</button>
    </div>`}
  </section>`;
}
function paint() {
  const admin = me?.administrator === true;
  root.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    ${faceNav("authority")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status" id="status">${esc(status)}</div>
  </header>
  <main class="page">
    <div class="who">
      <div>
        <div class="label">acting as</div>
        <div class="subject"><code>${esc(me?.subject ?? "\u2026")}</code></div>
      </div>
      <div class="badge ${admin ? "on" : "off"}">${admin ? "administrator" : "read-only"}</div>
    </div>
    <section class="panel">
      <h2>Approvals <span class="count">${approvals.length}</span></h2>
      <p class="hint">A denied instruction can wait here instead of dying. Approving
      allows <strong>exactly that command</strong>, once; the digest is checked before
      running, so "approve A, run B" does not work.</p>
      <table>
        <thead><tr><th>subject</th><th>command</th><th>expires</th><th>state</th><th></th></tr></thead>
        <tbody>${approvals.length === 0 ? `<tr><td colspan="5" class="empty">Nothing waiting.</td></tr>` : approvals.map(approvalRow).join("")}</tbody>
      </table>
    </section>
    <section class="panel">
      <h2>Grants <span class="count">${grants.length}</span></h2>
      <p class="hint">What a subject may do, on which paths, until when. Default is
      deny: an instruction with no covering grant is refused and recorded.</p>
      <table>
        <thead><tr><th>id</th><th>subject</th><th>capability</th><th>paths</th><th>expires</th><th>state</th><th></th></tr></thead>
        <tbody>${grants.length === 0 ? `<tr><td colspan="7" class="empty">No grants. Everything is denied.</td></tr>` : grants.map(grantRow).join("")}</tbody>
      </table>
    </section>
    <section class="panel">
      <h2>Tokens <span class="count">${tokens.length}</span></h2>
      <p class="hint">Which secret maps to which subject. This is the only place
      the subject of a request comes from.</p>
      <table>
        <thead><tr><th>name</th><th>subject</th><th>expires</th><th>state</th><th></th></tr></thead>
        <tbody>${tokens.length === 0 ? `<tr><td colspan="5" class="empty">No tokens.</td></tr>` : tokens.map(tokenRow).join("")}</tbody>
      </table>
    </section>
    ${forms()}
  </main>`;
}
function input(id) {
  const element = document.querySelector(`#${id}`);
  return element?.value.trim() ?? "";
}
async function refresh() {
  const [view, meResult, grantList, toolList, approvalList] = await Promise.all([
    api.view(10),
    api.me(),
    api.grants(),
    api.tools(),
    api.approvals("open")
  ]);
  me = meResult;
  grants = grantList.grants;
  tools = toolList.tools;
  approvals = approvalList.approvals;
  tasks = view.tasks;
  if (meResult.administrator) {
    tokens = (await api.tokens()).tokens;
  } else {
    tokens = [];
  }
}
async function load() {
  if (busy) return;
  busy = true;
  try {
    await refresh();
    setStatus("Ready");
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}
async function issueGrant() {
  const paths = input("grant-paths").split(",").map((part) => part.trim()).filter((part) => part !== "");
  const hours = Number(input("grant-hours"));
  if (input("grant-subject") === "" || paths.length === 0) {
    setStatus("Subject and at least one path are required.");
    return;
  }
  busy = true;
  try {
    const row = await api.issueGrant({
      subject: input("grant-subject"),
      capability: input("grant-capability"),
      paths,
      hours: Number.isFinite(hours) && hours > 0 ? hours : 24
    });
    await refresh();
    setStatus(`Granted ${row.capability} to ${row.subject}.`);
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}
async function issueToken() {
  const hours = Number(input("token-hours"));
  if (input("token-name") === "" || input("token-subject") === "") {
    setStatus("Name and subject are required.");
    return;
  }
  busy = true;
  try {
    const issued = await api.issueToken({
      name: input("token-name"),
      subject: input("token-subject"),
      hours: Number.isFinite(hours) && hours > 0 ? hours : 2160
    });
    lastSecret = issued.secret;
    lastSecretFor = issued.token.subject;
    await refresh();
    setStatus(`Minted token for ${issued.token.subject}. Copy the secret now.`);
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}
async function decideApproval(id, decision) {
  busy = true;
  try {
    await api.decideApproval(id, decision);
    await refresh();
    setStatus(decision === "approved" ? "Approved \u2014 Run once to execute." : "Denied.");
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}
async function resumeApproval(id) {
  busy = true;
  try {
    const result = await api.resumeApproval(id);
    await refresh();
    setStatus(`Ran once: ${result.status}.`);
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}
async function revokeGrant(id) {
  if (!window.confirm("Revoke this grant? The row stays; the revocation is appended.")) return;
  busy = true;
  try {
    await api.revokeGrant(id);
    await refresh();
    setStatus("Grant revoked.");
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}
async function revokeToken(id) {
  if (!window.confirm("Revoke this token? Anything using it stops working.")) return;
  busy = true;
  try {
    await api.revokeToken(id);
    await refresh();
    setStatus("Token revoked.");
  } catch (error) {
    setStatus(describe(error));
  } finally {
    busy = false;
  }
}
root.addEventListener("click", (event) => {
  const target = event.target;
  const action = target.closest("[data-action]")?.dataset.action;
  if (action === void 0) return;
  const id = target.closest("[data-action]")?.dataset.id ?? "";
  const decision = target.closest("[data-action]")?.dataset.decision;
  if (action === "decide-approval") {
    void decideApproval(id, decision === "denied" ? "denied" : "approved");
  } else if (action === "resume-approval") void resumeApproval(id);
  else if (action === "issue-grant") void issueGrant();
  else if (action === "issue-token") void issueToken();
  else if (action === "revoke-grant") void revokeGrant(id);
  else if (action === "revoke-token") void revokeToken(id);
  else if (action === "dismiss-secret") {
    lastSecret = null;
    lastSecretFor = null;
    paint();
  }
});
paint();
void load();
//# sourceMappingURL=authority.js.map
