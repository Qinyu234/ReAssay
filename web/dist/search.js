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
    const query2 = params.toString();
    return request(
      `/v1/snapshots${query2 ? `?${query2}` : ""}`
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
  search(query2, limit = 20) {
    return request(
      `/v1/search?q=${encodeURIComponent(query2)}&limit=${limit}`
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

// src/search/main.ts
var api = new Api();
var root = document.querySelector("#root");
if (root === null) throw new Error("root missing");
var query = "";
var hits = [];
var tasks = [];
var status = "Type a word and press Enter.";
var busy = false;
var opened = null;
var inboxOpen = false;
function describe(error) {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}
function paint() {
  root.innerHTML = `
  <header class="top">
    <div class="brand">reassay</div>
    ${faceNav("search")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="status" id="status">${esc(status)}</div>
  </header>
  <main class="page">
    <form class="box" id="search-form">
      <input id="q" name="q" placeholder="find a word in everything that ever existed\u2026"
             spellcheck="false" autocomplete="off" value="${esc(query)}">
      <button class="primary" type="submit">Search</button>
    </form>
    <p class="hint">Matches are against <strong>every stored version</strong>, not the
    file you have open. Each hit says which tick and which path it was seen at \u2014
    deleted content is still findable, because deletion is a tombstone.</p>
    <section class="panel">
      <h2>Hits <span class="count">${hits.length}</span></h2>
      <table>
        <thead><tr><th>path</th><th>tick</th><th>snippet</th><th></th></tr></thead>
        <tbody>${hits.length === 0 ? `<tr><td colspan="4" class="empty">${query === "" ? "Nothing searched yet." : "No hits."}</td></tr>` : hits.map(hitRow).join("")}</tbody>
      </table>
    </section>
    ${opened === null ? "" : `<section class="panel">
      <h2>${esc(opened.title)}</h2>
      <pre class="doc">${esc(opened.text)}</pre>
    </section>`}
  </main>`;
}
function hitRow(hit) {
  return `<tr>
    <td><code>${esc(hit.path)}</code></td>
    <td><code>${hit.tick}</code></td>
    <td class="snip">${esc(hit.snippet.slice(0, 220))}</td>
    <td><button data-action="open" data-id="${esc(hit.snapshot)}" data-path="${esc(hit.path)}">Open</button></td>
  </tr>`;
}
async function run(text) {
  query = text.trim();
  if (query === "") {
    hits = [];
    status = "Type a word first.";
    paint();
    return;
  }
  busy = true;
  try {
    const found = await api.search(query, 30);
    hits = found.hits;
    status = `${found.count} hit(s) for \u201C${query}\u201D.`;
  } catch (error) {
    hits = [];
    status = describe(error);
  } finally {
    busy = false;
    paint();
  }
}
async function openHit(snapshot, path) {
  try {
    const text = await api.file(snapshot, path);
    opened = { title: `${path} @ ${snapshot.slice(0, 10)}`, text };
  } catch (error) {
    opened = { title: path, text: describe(error) };
  }
  paint();
}
root.addEventListener("submit", (event) => {
  event.preventDefault();
  const input = document.querySelector("#q");
  void run(input?.value ?? "");
});
root.addEventListener("click", (event) => {
  const button = event.target.closest("[data-action]");
  if (button?.dataset.action !== "open") return;
  const id = button.dataset.id ?? "";
  const path = button.dataset.path ?? "";
  void openHit(id, path);
});
async function boot() {
  try {
    const view = await api.view(1);
    tasks = view.tasks;
  } catch {
  }
  paint();
}
paint();
void boot();
//# sourceMappingURL=search.js.map
