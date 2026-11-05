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

// src/edit/command.ts
function quoteArg(value) {
  let out = '"';
  for (const ch of value) {
    if (ch === "\\") out += "\\\\";
    else if (ch === '"') out += '\\"';
    else if (ch === "\n") out += "\\n";
    else if (ch === "	") out += "\\t";
    else out += ch;
  }
  return out + '"';
}
function buildReplaceLines(path, fromLine, toLine, text) {
  return `edit ${path} ${fromLine} ${toLine} ${quoteArg(text)}`;
}
function buildDeleteLines(path, fromLine, toLine) {
  return buildReplaceLines(path, fromLine, toLine, "");
}
function buildInsertLine(path, line, text) {
  if (text.includes("\n")) {
    throw new Error("insert allows a single line only; use replace-lines for multi-line.");
  }
  return `insert ${path} ${line} ${quoteArg(text)}`;
}
function buildWrite(path, data) {
  return `write ${path} ${quoteArg(data)}`;
}

// src/edit/humanEdit.ts
function splitLines(doc) {
  if (doc === "") return [];
  return doc.split("\n");
}
function joinLines(lines) {
  return lines.join("\n");
}
function applyReplace(doc, fromLine, toLine, newText) {
  const lines = splitLines(doc);
  return joinLines([
    ...lines.slice(0, fromLine - 1),
    ...newText === "" ? [] : splitLines(newText),
    ...lines.slice(toLine)
  ]);
}
function applyInsert(doc, line, text) {
  const lines = splitLines(doc);
  return joinLines([
    ...lines.slice(0, line - 1),
    text,
    ...lines.slice(line - 1)
  ]);
}
function replaceLinesOp(path, fromLine, toLine, newText, oldText, fullDocBefore) {
  const newCount = newText === "" ? 0 : splitLines(newText).length;
  const command = newText === "" ? buildDeleteLines(path, fromLine, toLine) : buildReplaceLines(path, fromLine, toLine, newText);
  let inverse;
  if (newCount === 0) {
    if (oldText === "") {
      inverse = buildInsertLine(path, fromLine, "");
    } else if (!oldText.includes("\n")) {
      inverse = buildInsertLine(path, fromLine, oldText);
    } else if (fullDocBefore !== void 0) {
      inverse = buildWrite(path, fullDocBefore);
    } else {
      inverse = buildInsertLine(path, fromLine, splitLines(oldText)[0]);
    }
  } else {
    const end = fromLine + newCount - 1;
    inverse = buildReplaceLines(path, fromLine, end, oldText);
  }
  return {
    kind: newText === "" ? "delete_lines" : "replace_lines",
    path,
    command,
    inverse,
    apply: (doc) => applyReplace(doc, fromLine, toLine, newText),
    revert: (doc) => {
      if (newCount === 0) {
        const lines = splitLines(doc);
        const restore = oldText === "" ? [""] : splitLines(oldText);
        return joinLines([
          ...lines.slice(0, fromLine - 1),
          ...restore,
          ...lines.slice(fromLine - 1)
        ]);
      }
      return applyReplace(doc, fromLine, fromLine + newCount - 1, oldText);
    }
  };
}
function insertLineOp(path, line, text) {
  if (text.includes("\n")) {
    throw new Error("insertLineOp requires a single line");
  }
  return {
    kind: "insert_line",
    path,
    command: buildInsertLine(path, line, text),
    inverse: buildDeleteLines(path, line, line),
    apply: (doc) => applyInsert(doc, line, text),
    revert: (doc) => applyReplace(doc, line, line, "")
  };
}
function opFromDocs(path, before, after) {
  if (before === after) return null;
  const a = splitLines(before);
  const b = splitLines(after);
  let start = 0;
  while (start < a.length && start < b.length && a[start] === b[start]) {
    start += 1;
  }
  let endA = a.length - 1;
  let endB = b.length - 1;
  while (endA >= start && endB >= start && a[endA] === b[endB]) {
    endA -= 1;
    endB -= 1;
  }
  const fromLine = start + 1;
  const oldCount = endA >= start ? endA - start + 1 : 0;
  const newCount = endB >= start ? endB - start + 1 : 0;
  const oldText = endA >= start ? joinLines(a.slice(start, endA + 1)) : "";
  const newText = endB >= start ? joinLines(b.slice(start, endB + 1)) : "";
  if (oldCount === 0 && newCount === 1 && oldText === "" && newText === "") {
    return insertLineOp(path, fromLine, "");
  }
  if (oldText === "" && newText !== "" && !newText.includes("\n")) {
    return insertLineOp(path, fromLine, newText);
  }
  if (oldText === "" && newText !== "") {
    if (a.length === 0) {
      return {
        kind: "write",
        path,
        command: buildWrite(path, after),
        inverse: buildWrite(path, before),
        apply: () => after,
        revert: () => before
      };
    }
    if (fromLine > a.length) {
      const last = a.length;
      const merged = `${a[last - 1]}
${newText}`;
      return replaceLinesOp(path, last, last, merged, a[last - 1]);
    }
    const shifted = `${newText}
${a[fromLine - 1]}`;
    return replaceLinesOp(path, fromLine, fromLine, shifted, a[fromLine - 1]);
  }
  if (oldText !== "") {
    const toLine = endA + 1;
    return replaceLinesOp(path, fromLine, toLine, newText, oldText, before);
  }
  return null;
}
var EditSession = class {
  path;
  baseline;
  doc;
  pending = [];
  undoStack = [];
  redoStack = [];
  constructor(path, content) {
    this.path = path;
    this.baseline = content;
    this.doc = content;
  }
  noteChange(next) {
    const before = this.doc;
    let op = opFromDocs(this.path, before, next);
    if (op === null && before !== next) {
      op = {
        kind: "write",
        path: this.path,
        command: buildWrite(this.path, next),
        inverse: buildWrite(this.path, before),
        apply: () => next,
        revert: () => before
      };
    }
    this.doc = next;
    if (op === null) return null;
    this.undoStack.push(op);
    this.redoStack = [];
    this.pending.push(op);
    return op;
  }
  undo() {
    const op = this.undoStack.pop();
    if (op === void 0) return null;
    this.doc = op.revert(this.doc);
    this.redoStack.push(op);
    this.pending.push({
      kind: op.kind,
      path: op.path,
      command: op.inverse,
      inverse: op.command,
      apply: op.revert,
      revert: op.apply
    });
    return op;
  }
  redo() {
    const op = this.redoStack.pop();
    if (op === void 0) return null;
    this.doc = op.apply(this.doc);
    this.undoStack.push(op);
    this.pending.push(op);
    return op;
  }
  takePending() {
    const batch = this.pending.slice();
    this.pending = [];
    return batch;
  }
  /**
   * Move the "synced" point. `doc` is the document the just-submitted batch
   * produced; passing it keeps edits typed while a sync was in flight marked
   * dirty instead of silently accepting them as synced.
   */
  markSynced(doc = this.doc) {
    this.baseline = doc;
  }
};

// src/edit/icons.ts
var svg = (body) => `<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">${body}</svg>`;
var icons = {
  /** Two stacked sheets — "Files". */
  files: svg(
    `<path d="M9.5 1.5H5a1 1 0 0 0-1 1v10a1 1 0 0 0 1 1h7a1 1 0 0 0 1-1V5z"/><path d="M9.5 1.5V5H13"/><path d="M3 4.5v9a1 1 0 0 0 1 1h6"/>`
  ),
  /** Magnifier — "Search". */
  search: svg(
    `<circle cx="6.8" cy="6.8" r="4.3"/><path d="m10.1 10.1 3.4 3.4"/>`
  ),
  /** Clock with a counter-clockwise arrow — "History". */
  history: svg(
    `<path d="M2.5 8a5.5 5.5 0 1 0 1.6-3.9"/><path d="M2.5 2.6v2.9h2.9"/><path d="M8 5.2V8l2 1.3"/>`
  ),
  folder: svg(
    `<path d="M1.8 4.2a1 1 0 0 1 1-1h3l1.1 1.3h5.3a1 1 0 0 1 1 1v6.3a1 1 0 0 1-1 1H2.8a1 1 0 0 1-1-1z"/>`
  ),
  folderOpen: svg(
    `<path d="M1.8 4.2a1 1 0 0 1 1-1h3l1.1 1.3h5.3a1 1 0 0 1 1 1v1.1"/><path d="M2.4 12.8h9.9a1 1 0 0 0 1-.8l1-3.9a.6.6 0 0 0-.6-.8H4a1 1 0 0 0-1 .8l-1 3.9a.6.6 0 0 0 .4.8z"/>`
  ),
  file: svg(
    `<path d="M9.2 1.8H4.3a1 1 0 0 0-1 1v10.4a1 1 0 0 0 1 1h7.4a1 1 0 0 0 1-1V5.3z"/><path d="M9.2 1.8v3.5h3.5"/>`
  ),
  /** Chevron used by the sidebar collapse control. */
  chevronLeft: svg(`<path d="m9.8 3.5-4.5 4.5 4.5 4.5"/>`)
};

// src/edit/tree.ts
function compare(a, b) {
  if (a.kind !== b.kind) return a.kind === "dir" ? -1 : 1;
  return a.name.localeCompare(b.name);
}
function sortTree(nodes) {
  nodes.sort(compare);
  for (const node of nodes) {
    if (node.children.length > 0) sortTree(node.children);
  }
}
function buildFileTree(paths) {
  const roots = [];
  const dirs = /* @__PURE__ */ new Map();
  for (const full of paths) {
    const segments = full.split("/").filter((segment) => segment !== "");
    if (segments.length === 0) continue;
    let siblings = roots;
    let prefix = "";
    for (let index = 0; index < segments.length; index += 1) {
      const name = segments[index];
      const path = prefix === "" ? name : `${prefix}/${name}`;
      const isFile = index === segments.length - 1;
      if (isFile) {
        if (dirs.has(path)) continue;
        if (siblings.some((item) => item.name === name)) continue;
        siblings.push({ name, path, kind: "file", children: [] });
      } else {
        let node = dirs.get(path);
        if (node === void 0) {
          const clash = siblings.find((item) => item.name === name);
          if (clash !== void 0 && clash.kind === "file") {
            clash.kind = "dir";
            node = clash;
          } else {
            node = { name, path, kind: "dir", children: [] };
            siblings.push(node);
          }
          dirs.set(path, node);
        }
        siblings = node.children;
      }
      prefix = path;
    }
  }
  sortTree(roots);
  return roots;
}
function flattenTree(roots, collapsed) {
  const rows = [];
  const walk = (nodes, depth) => {
    for (const node of nodes) {
      const isOpen = node.kind === "dir" && !collapsed.has(node.path);
      rows.push({ node, depth, expanded: isOpen });
      if (isOpen) walk(node.children, depth + 1);
    }
  };
  walk(roots, 0);
  return rows;
}
function parentPath(path) {
  const cut = path.lastIndexOf("/");
  return cut <= 0 ? null : path.slice(0, cut);
}

// src/edit/markup.ts
function shortId(value) {
  return value.length > 10 ? `${value.slice(0, 10)}\u2026` : value;
}
function when(seconds) {
  if (seconds === null) return "\u2014";
  return new Date(seconds * 1e3).toISOString().replace("T", " ").slice(0, 16);
}
function emptyState(text) {
  return `<p class="empty-state">${text}</p>`;
}
function errorState(text) {
  return `<div class="empty-state error">
    <p>${text}</p>
    <button type="button" class="small" data-refresh-view>Retry</button>
  </div>`;
}
function filesPanel(input) {
  if (!input.loaded) {
    return { html: emptyState("Loading snapshot\u2026"), rows: [] };
  }
  if (input.viewError !== null && input.files.length === 0) {
    return {
      html: errorState(`Could not load the snapshot view: ${esc(input.viewError)}`),
      rows: []
    };
  }
  if (input.files.length === 0) {
    return {
      html: emptyState("No files in this snapshot."),
      rows: []
    };
  }
  const roots = buildFileTree(input.files);
  const rows = flattenTree(roots, input.collapsed);
  const focusIndex = rows.findIndex((row) => row.node.path === input.focusPath);
  const activeDescendant = focusIndex >= 0 ? ` aria-activedescendant="tree-row-${focusIndex}"` : "";
  const html = `<div class="tree" id="file-tree" role="tree"
      aria-label="Files in this snapshot" tabindex="0"${activeDescendant}>
    ${rows.map((row, index) => {
    const node = row.node;
    const active = node.path === input.activePath;
    const focused = node.path === input.focusPath;
    const isDir = node.kind === "dir";
    const indent = 8 + row.depth * 12;
    const expanded = isDir ? ` aria-expanded="${row.expanded}"` : "";
    const twistie = isDir ? row.expanded ? "\u25BE" : "\u25B8" : "";
    const icon = isDir ? row.expanded ? icons.folderOpen : icons.folder : icons.file;
    return `<div class="tree-row ${node.kind}${active ? " active" : ""}${focused ? " focused" : ""}" id="tree-row-${index}" role="treeitem" data-path="${esc(
      node.path
    )}" data-kind="${node.kind}" aria-level="${row.depth + 1}" aria-selected="${active}"${expanded}
          style="padding-left:${indent}px">
          <span class="twistie" aria-hidden="true">${twistie}</span>
          <span class="tree-icon" aria-hidden="true">${icon}</span>
          <span class="tree-name">${esc(node.name)}</span>
        </div>`;
  }).join("")}
  </div>`;
  return { html, rows };
}
function searchPanel(input) {
  const head = `<form class="search-form" id="search-form" role="search">
      <input id="search-input" name="q" type="search" autocomplete="off" spellcheck="false"
             aria-label="Search stored versions" placeholder="Search every stored version\u2026"
             value="${esc(input.query)}">
      <button type="submit" class="small">Search</button>
    </form>
    <p class="panel-hint">Matches every stored version, not just the open file. A hit opens
    its file read-only at that snapshot.</p>`;
  let body;
  if (input.state === "idle") {
    body = emptyState(
      "Type a word and press Enter to search every stored version."
    );
  } else if (input.state === "loading") {
    body = emptyState("Searching\u2026");
  } else if (input.state === "error") {
    body = emptyState(`Search failed: ${esc(input.error ?? "unknown error")}`);
  } else if (input.hits.length === 0) {
    body = emptyState("No search hits.");
  } else {
    body = `<div class="hit-list">${input.hits.map(
      (hit) => `<button type="button" class="hit" data-open-file
          data-snapshot="${esc(hit.snapshot)}" data-path="${esc(hit.path)}"
          title="Open ${esc(hit.path)} at ${esc(shortId(hit.snapshot))} (read-only)">
          <span class="hit-path">${esc(hit.path)}</span>
          <span class="hit-meta">tick ${hit.tick} \xB7 ${esc(shortId(hit.snapshot))}</span>
          <span class="hit-snippet">${esc(hit.snippet.slice(0, 180))}</span>
        </button>`
    ).join("")}</div>`;
  }
  return head + body;
}
function historyPanel(input) {
  if (!input.loaded) {
    if (input.error !== null) {
      return errorState(`Could not load history: ${esc(input.error)}`);
    }
    return emptyState("Loading history\u2026");
  }
  if (input.snapshots.length === 0) {
    return emptyState("No history yet. Snapshots appear here after the first write.");
  }
  const ordered = [...input.snapshots].sort((a, b) => b.ordinal - a.ordinal);
  return `<div class="hist-list">${ordered.map((snapshot) => {
    const isCurrent = snapshot.snapshot_id === input.current;
    const files2 = snapshot.paths.length;
    const changes = snapshot.changes.length;
    return `<div class="hist-row${isCurrent ? " current" : ""}">
        <div class="hist-main">
          <div class="hist-line">
            <span class="hist-ord">#${snapshot.ordinal}</span>
            <code class="hist-id">${esc(shortId(snapshot.snapshot_id))}</code>
            ${isCurrent ? `<span class="badge-current">current</span>` : ""}
          </div>
          <div class="hist-meta">${when(snapshot.at)} \xB7 ${files2} file${files2 === 1 ? "" : "s"} \xB7 ${changes} change${changes === 1 ? "" : "s"}</div>
        </div>
        <button type="button" class="small" data-snapshot-open="${esc(
      snapshot.snapshot_id
    )}">Open snapshot</button>
      </div>`;
  }).join("")}</div>`;
}
function tabsMarkup(input) {
  const tabs2 = input.tabs.map((tab) => {
    const active = tab.id === input.activeId;
    const icon = tab.kind === "snapshot" ? icons.history : icons.file;
    const dirty = tab.dirty ? `<span class="tab-dirty" aria-label="Unsaved changes" title="Unsaved changes">\u25CF</span>` : "";
    const readOnly = tab.readOnly ? `<span class="tab-ro" title="Read-only">RO</span>` : "";
    return `<div class="tab${active ? " active" : ""}" role="tab"
        aria-selected="${active}" tabindex="${active ? "0" : "-1"}"
        data-tab-id="${esc(tab.id)}" title="${esc(tab.tooltip)}">
        <span class="tab-icon" aria-hidden="true">${icon}</span>
        <span class="tab-name">${esc(tab.title)}</span>
        ${readOnly}${dirty}
        <button type="button" class="tab-close" data-close-tab="${esc(
      tab.id
    )}" aria-label="Close ${esc(tab.title)}" title="Close">\xD7</button>
      </div>`;
  }).join("");
  return `<div class="tab-strip" role="tablist" aria-label="Open editors">
      ${input.tabs.length === 0 ? `<span class="tab-placeholder">No open editors</span>` : tabs2}
    </div>
    <div class="editor-actions">
      <button type="button" data-action="undo" title="Undo (Ctrl+Z)"
        ${input.canUndo && !input.syncing ? "" : "disabled"}>Undo</button>
      <button type="button" data-action="redo" title="Redo (Ctrl+Shift+Z)"
        ${input.canRedo && !input.syncing ? "" : "disabled"}>Redo</button>
      <button type="button" class="primary" data-action="sync"
        title="Sync pending edits (Ctrl+S)"
        ${input.pending > 0 && !input.syncing ? "" : "disabled"}>Sync (${input.pending})</button>
    </div>`;
}
function bannerMarkup(banner2) {
  const actions = [
    banner2.retry ? `<button type="button" class="primary" data-banner="retry">Retry</button>` : "",
    banner2.reload ? `<button type="button" data-banner="reload">Reload file</button>` : "",
    `<button type="button" data-banner="dismiss">Dismiss</button>`
  ].filter((item) => item !== "").join("");
  return `<div class="banner-text">
      <strong>${esc(banner2.title)}</strong>
      <span>${esc(banner2.detail)}</span>
    </div>
    <div class="banner-actions">${actions}</div>`;
}
function snapshotReaderMarkup(snapshot, snapshotId) {
  if (snapshot === null) {
    return `<div class="reader">
      <h2>Snapshot <code>${esc(shortId(snapshotId))}</code></h2>
      <p class="empty-state">This snapshot is not in the current view. Refresh the view and try again.</p>
    </div>`;
  }
  const changes = snapshot.changes.length === 0 ? emptyState("No changes in this snapshot.") : `<div class="change-list">${snapshot.changes.map((change) => {
    const kind = `<span class="change-kind ${change.kind}">${change.kind}</span>`;
    if (change.kind === "removed") {
      return `<div class="change-row removed" title="Removed in this snapshot">
                ${kind}<span class="change-path">${esc(change.path)}</span>
              </div>`;
    }
    return `<button type="button" class="change-row as-button" data-open-file
              data-snapshot="${esc(snapshot.snapshot_id)}" data-path="${esc(change.path)}"
              title="Open ${esc(change.path)} at this snapshot (read-only)">
              ${kind}<span class="change-path">${esc(change.path)}</span>
            </button>`;
  }).join("")}</div>`;
  const files2 = snapshot.paths.length === 0 ? emptyState("No files at this snapshot.") : `<div class="snap-files">${snapshot.paths.map(
    (path) => `<button type="button" class="snap-file" data-open-file
              data-snapshot="${esc(snapshot.snapshot_id)}" data-path="${esc(path)}"
              title="Open ${esc(path)} at this snapshot (read-only)">
              <span class="tree-icon" aria-hidden="true">${icons.file}</span>
              <span class="tree-name">${esc(path)}</span>
            </button>`
  ).join("")}</div>`;
  return `<div class="reader">
    <header class="reader-head">
      <h2>Snapshot <code>${esc(shortId(snapshot.snapshot_id))}</code></h2>
      <div class="reader-meta">
        <span>ordinal ${snapshot.ordinal}</span>
        <span>${when(snapshot.at)}</span>
        <span>parent <code>${snapshot.parent === null ? "\u2014" : esc(shortId(snapshot.parent))}</code></span>
        <span class="reader-ro">read-only</span>
      </div>
      <p class="reader-note">History is read-only. Open a file to see it as it was at this
      snapshot; editing happens on the current snapshot.</p>
    </header>
    <div class="reader-panels">
      <section class="reader-panel">
        <h3>Changed in this snapshot <span class="count">${snapshot.changes.length}</span></h3>
        ${changes}
      </section>
      <section class="reader-panel">
        <h3>Files at this snapshot <span class="count">${snapshot.paths.length}</span></h3>
        ${files2}
      </section>
    </div>
  </div>`;
}
function editorEmptyMarkup(hasFiles, viewError2) {
  if (viewError2 !== null && !hasFiles) {
    return `<h2>Snapshot unavailable</h2>
      <p>The kernel view could not be loaded. Use Retry in the Files panel.</p>`;
  }
  if (!hasFiles) {
    return `<h2>No file open</h2>
      <p>This snapshot has no files to edit.</p>`;
  }
  return `<h2>No file open</h2>
    <p>Choose a file from <strong>Files</strong>, or open a hit from <strong>Search</strong>.</p>`;
}
function statusMarkup(input) {
  const cursor = input.line === null || input.col === null ? "Ln \u2014, Col \u2014" : `Ln ${input.line}, Col ${input.col}`;
  const readOnly = input.readOnlyLabel === null ? "" : `<span class="sb-item sb-ro">${esc(input.readOnlyLabel)}</span>`;
  return `<div class="sb-left">
      <span class="sb-item sb-sync ${input.syncTone}"><span class="sb-dot"></span>${esc(
    input.syncLabel
  )}</span>
      ${readOnly}
    </div>
    <div class="sb-right">
      <span class="sb-item" id="sb-cursor">${cursor}</span>
      <span class="sb-item">UTF-8</span>
      <span class="sb-item subject" title="Requests are submitted as this token subject">${esc(
    input.subject
  )}</span>
    </div>`;
}

// src/edit/main.ts
var api = new Api();
var root = document.querySelector("#root");
if (root === null) throw new Error("root missing");
var WEB_TOKEN = document.querySelector('meta[name="reassay-token"]')?.content ?? "";
var FALLBACK_SUBJECT = "human:web";
var SEARCH_LIMIT = 25;
var HEALTH_POLL_MS = 3e4;
var viewState = null;
var viewError = null;
var files = [];
var tasks = [];
var subject = FALLBACK_SUBJECT;
var healthChecked = false;
var online = false;
var healthBusy = false;
var tabs = [];
var activeTabId = null;
var renderedTabId = null;
var selectionQuote = "";
var activePanel = "files";
var sidebarOpen = true;
var inboxOpen = false;
var treeFocusPath = null;
var treeRows = [];
var collapsedDirs = /* @__PURE__ */ new Set();
var searchQuery = "";
var searchState = "idle";
var searchHits = [];
var searchError = null;
var searchRequest = 0;
var syncing = false;
var banner = null;
function mountShell() {
  root.innerHTML = `
  <header class="top" id="topbar"></header>
  <div class="shell" id="shell">
    <nav class="activity" id="activity" aria-label="Edit panels"></nav>
    <aside class="sidebar" id="sidebar" aria-label="Sidebar">
      <div class="side-head">
        <span class="side-title" id="side-title">Files</span>
        <span class="side-meta" id="side-meta"></span>
        <button type="button" class="icon-btn" id="side-collapse"
          title="Hide sidebar (Ctrl+B)" aria-label="Hide sidebar">${icons.chevronLeft}</button>
      </div>
      <div class="side-body" id="side-body"></div>
    </aside>
    <section class="editor-col" aria-label="Editor">
      <div class="tabs" id="tabs"></div>
      <div class="banner" id="banner" role="alert" hidden></div>
      <div class="editor-area" id="editor-area">
        <div class="editor-wrap" id="editor-wrap" hidden>
          <div class="gutter" aria-hidden="true"><div class="gutter-inner" id="gutter"></div></div>
          <textarea id="editor" spellcheck="false" wrap="off" autocomplete="off"
            autocapitalize="off" aria-label="Editor"></textarea>
        </div>
        <div class="snapshot-reader" id="snapshot-reader" hidden></div>
        <div class="editor-empty" id="editor-empty"></div>
      </div>
      <div class="selchat" id="selchat" hidden>
        <div class="quote" id="sel-quote"></div>
        <textarea id="sel-prompt" spellcheck="false"
          placeholder="Ask about this selection\u2026 (local stub)"></textarea>
        <div class="sel-actions">
          <span class="sel-hint">Selection chat \xB7 local stub</span>
          <button type="button" id="sel-send">Send</button>
        </div>
      </div>
    </section>
    <aside class="dialog" aria-label="Dialog">
      <div class="dialog-head">Dialog
        <span class="local-tag" title="No model backend in this build">local</span>
      </div>
      <div class="dialog-log" id="dialog-log"></div>
      <div class="dialog-compose">
        <textarea id="dialog-input" spellcheck="false"
          placeholder="Note (local only \u2014 no model backend yet)\u2026"></textarea>
        <button type="button" id="dialog-send">Send</button>
      </div>
    </aside>
  </div>
  <footer class="statusbar" id="statusbar"></footer>`;
}
mountShell();
var topEl = need("#topbar");
var shellEl = need("#shell");
var activityEl = need("#activity");
var sideTitleEl = need("#side-title");
var sideMetaEl = need("#side-meta");
var sideBodyEl = need("#side-body");
var tabsEl = need("#tabs");
var bannerEl = need("#banner");
var wrapEl = need("#editor-wrap");
var editorEl = need("#editor");
var gutterEl = need("#gutter");
var readerEl = need("#snapshot-reader");
var emptyEl = need("#editor-empty");
var selchatEl = need("#selchat");
var selQuoteEl = need("#sel-quote");
var selPromptEl = need("#sel-prompt");
var statusEl = need("#statusbar");
var logEl = need("#dialog-log");
var dialogInputEl = need("#dialog-input");
function need(selector) {
  const node = document.querySelector(selector);
  if (node === null) throw new Error(`missing ${selector}`);
  return node;
}
function describe(error) {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}
function basename(path) {
  const cut = path.lastIndexOf("/");
  return cut < 0 ? path : path.slice(cut + 1);
}
function isEditable(tab) {
  return tab !== null && tab.kind === "file" && !tab.readOnly;
}
function activeTab() {
  if (activeTabId === null) return null;
  return tabs.find((tab) => tab.id === activeTabId) ?? null;
}
function activeEditable() {
  const tab = activeTab();
  return isEditable(tab) ? tab : null;
}
function activePath() {
  const tab = activeTab();
  return tab !== null && tab.kind === "file" && !tab.readOnly ? tab.path : null;
}
function totalPending() {
  let total = 0;
  for (const tab of tabs) {
    if (isEditable(tab)) total += tab.session.pending.length;
  }
  return total;
}
function snapshotById(snapshotId) {
  return viewState?.snapshots.find((row) => row.snapshot_id === snapshotId) ?? null;
}
function syncInfo() {
  if (syncing) return { label: "syncing\u2026", tone: "busy" };
  if (!healthChecked) return { label: "connecting\u2026", tone: "off" };
  if (!online) return { label: "offline", tone: "off" };
  const pending = totalPending();
  if (pending > 0) return { label: `${pending} pending`, tone: "warn" };
  return { label: "synced", tone: "ok" };
}
function renderTop() {
  const hadFocus = document.activeElement?.id === "inbox";
  const health = !healthChecked ? "connecting\u2026" : online ? "online" : "offline";
  topEl.innerHTML = `
    <div class="brand">reassay</div>
    ${faceNav("edit")}
    ${inboxMarkup(inboxOpen, tasks)}
    <div class="spacer"></div>
    <div class="conn${online ? " on" : " off"}" title="Kernel health (GET /v1/health)">
      <span class="dot" aria-hidden="true"></span>
      <span>${esc(health)}</span>
    </div>`;
  if (hadFocus) {
    document.querySelector("#inbox")?.focus();
  }
}
function renderShell() {
  shellEl.classList.toggle("side-collapsed", !sidebarOpen);
  for (const button of activityEl.querySelectorAll(
    "[data-panel]"
  )) {
    const on = button.dataset.panel === activePanel && sidebarOpen;
    button.setAttribute("aria-pressed", on ? "true" : "false");
  }
}
function panelMeta() {
  if (activePanel === "files") {
    return viewState === null ? "" : `${files.length} file${files.length === 1 ? "" : "s"}`;
  }
  if (activePanel === "search") {
    return searchState === "done" ? `${searchHits.length} hit${searchHits.length === 1 ? "" : "s"}` : "";
  }
  return viewState === null ? "" : `${viewState.snapshots.length} snapshot${viewState.snapshots.length === 1 ? "" : "s"}`;
}
function renderSidebar() {
  sideTitleEl.textContent = activePanel.toUpperCase();
  sideMetaEl.textContent = panelMeta();
  if (!sidebarOpen) return;
  const hadTreeFocus = document.activeElement?.id === "file-tree";
  const hadSearchFocus = document.activeElement?.id === "search-input";
  if (activePanel === "files") {
    const panel = filesPanel({
      files,
      collapsed: collapsedDirs,
      activePath: activePath(),
      focusPath: treeFocusPath,
      viewError,
      loaded: viewState !== null
    });
    treeRows = panel.rows;
    sideBodyEl.innerHTML = panel.html;
    if (treeFocusPath !== null && !treeRows.some((row) => row.node.path === treeFocusPath)) {
      treeFocusPath = null;
    }
    if (hadTreeFocus) {
      document.querySelector("#file-tree")?.focus();
    }
  } else if (activePanel === "search") {
    sideBodyEl.innerHTML = searchPanel({
      query: searchQuery,
      state: searchState,
      hits: searchHits,
      error: searchError
    });
    if (hadSearchFocus) focusSearchInput();
  } else {
    sideBodyEl.innerHTML = historyPanel({
      snapshots: viewState?.snapshots ?? [],
      current: viewState?.current ?? null,
      loaded: viewState !== null,
      error: viewError
    });
  }
}
function focusSearchInput(select = false) {
  const input = document.querySelector("#search-input");
  if (input === null) return;
  input.focus();
  if (select) input.select();
}
function renderActivity() {
  activityEl.innerHTML = `
    <button type="button" class="act" data-panel="files" title="Files (Ctrl+B toggles the sidebar)"
      aria-label="Files" aria-pressed="false">${icons.files}<span class="act-label">Files</span></button>
    <button type="button" class="act" data-panel="search" title="Search every stored version"
      aria-label="Search" aria-pressed="false">${icons.search}<span class="act-label">Search</span></button>
    <button type="button" class="act" data-panel="history" title="Snapshot history"
      aria-label="History" aria-pressed="false">${icons.history}<span class="act-label">History</span></button>`;
}
function tabIsDirty(tab) {
  return tab.session.doc !== tab.session.baseline;
}
function renderTabs() {
  const items = tabs.map((tab) => {
    if (tab.kind === "snapshot") {
      return {
        id: tab.id,
        title: `snapshot ${shortId(tab.snapshotId)}`,
        tooltip: `Snapshot ${tab.snapshotId} (read-only)`,
        readOnly: true,
        dirty: false,
        kind: "snapshot"
      };
    }
    const editable2 = tab.readOnly ? null : tab;
    const dirty = editable2 !== null ? tabIsDirty(editable2) : false;
    if (editable2 !== null) editable2.dirtyUi = dirty;
    return {
      id: tab.id,
      title: basename(tab.path),
      tooltip: tab.readOnly ? `${tab.path} \xB7 snapshot ${shortId(tab.snapshot)} (read-only)` : tab.path,
      readOnly: tab.readOnly,
      dirty,
      kind: "file"
    };
  });
  const editable = activeEditable();
  tabsEl.innerHTML = tabsMarkup({
    tabs: items,
    activeId: activeTabId,
    canUndo: editable !== null && editable.session.undoStack.length > 0,
    canRedo: editable !== null && editable.session.redoStack.length > 0,
    pending: totalPending(),
    syncing
  });
  tabsEl.querySelector(".tab.active")?.scrollIntoView({ block: "nearest", inline: "nearest" });
}
function currentCursor() {
  const position = editorEl.selectionEnd;
  const before = editorEl.value.slice(0, position);
  const line = before.split("\n").length;
  const col = position - before.lastIndexOf("\n");
  return { line, col };
}
function syncGutter() {
  gutterEl.style.transform = `translateY(${-editorEl.scrollTop}px)`;
}
function updateLineNumbers() {
  const count = editorEl.value.split("\n").length;
  let html = "";
  for (let index = 1; index <= count; index += 1) {
    html += `<div>${index}</div>`;
  }
  gutterEl.innerHTML = html;
  syncGutter();
}
function paintCursorStatus() {
  const node = document.querySelector("#sb-cursor");
  if (node === null) {
    renderStatus();
    return;
  }
  const tab = activeTab();
  node.textContent = tab !== null && tab.kind === "file" ? (() => {
    const cursor = currentCursor();
    return `Ln ${cursor.line}, Col ${cursor.col}`;
  })() : "Ln \u2014, Col \u2014";
}
function renderEditor(force = false, preserveSelection = false) {
  const tab = activeTab();
  if (tab === null) {
    wrapEl.hidden = true;
    readerEl.hidden = true;
    emptyEl.hidden = false;
    emptyEl.innerHTML = viewState === null && viewError === null ? `<h2>Loading snapshot</h2><p>Reading the current view from the kernel\u2026</p>` : editorEmptyMarkup(files.length > 0, viewError);
    renderedTabId = null;
    hideSelection();
    return;
  }
  if (tab.kind === "snapshot") {
    wrapEl.hidden = true;
    emptyEl.hidden = true;
    readerEl.hidden = false;
    readerEl.innerHTML = snapshotReaderMarkup(
      snapshotById(tab.snapshotId),
      tab.snapshotId
    );
    renderedTabId = tab.id;
    hideSelection();
    return;
  }
  readerEl.hidden = true;
  emptyEl.hidden = true;
  wrapEl.hidden = false;
  wrapEl.classList.toggle("readonly", tab.readOnly);
  editorEl.readOnly = tab.readOnly;
  const same = renderedTabId === tab.id;
  if (!same || force) {
    const previousStart = preserveSelection && same ? editorEl.selectionStart : 0;
    const previousEnd = preserveSelection && same ? editorEl.selectionEnd : 0;
    const previousScroll = same ? editorEl.scrollTop : tab.scrollTop;
    editorEl.value = tab.readOnly ? tab.text : tab.session.doc;
    const max = editorEl.value.length;
    editorEl.setSelectionRange(
      Math.min(previousStart, max),
      Math.min(previousEnd, max)
    );
    editorEl.scrollTop = previousScroll;
    renderedTabId = tab.id;
    updateLineNumbers();
  }
  syncGutter();
  paintCursorStatus();
  if (!same || force) syncSelectionChat();
}
function saveActiveScroll() {
  const tab = activeTab();
  if (tab !== null && tab.kind === "file" && !wrapEl.hidden && renderedTabId === tab.id) {
    tab.scrollTop = editorEl.scrollTop;
  }
}
function hideSelection() {
  selectionQuote = "";
  selQuoteEl.textContent = "";
  selchatEl.hidden = true;
}
function syncSelectionChat() {
  const tab = activeTab();
  if (tab === null || tab.kind !== "file") {
    hideSelection();
    return;
  }
  const start = editorEl.selectionStart;
  const end = editorEl.selectionEnd;
  if (start === end) {
    hideSelection();
    return;
  }
  selectionQuote = editorEl.value.slice(start, end);
  selQuoteEl.textContent = selectionQuote;
  selchatEl.hidden = selectionQuote.length === 0;
}
function renderStatus() {
  const info = syncInfo();
  const tab = activeTab();
  let readOnlyLabel = null;
  if (tab !== null && tab.kind === "snapshot") {
    readOnlyLabel = `read-only \xB7 ${shortId(tab.snapshotId)}`;
  } else if (tab !== null && tab.kind === "file" && tab.readOnly) {
    readOnlyLabel = `read-only \xB7 ${shortId(tab.snapshot)}`;
  }
  const cursor = tab !== null && tab.kind === "file" ? currentCursor() : null;
  statusEl.innerHTML = statusMarkup({
    syncLabel: info.label,
    syncTone: info.tone,
    readOnlyLabel,
    line: cursor?.line ?? null,
    col: cursor?.col ?? null,
    subject
  });
}
function paintSyncStatus() {
  const node = document.querySelector(".sb-sync");
  if (node === null) {
    renderStatus();
    return;
  }
  const info = syncInfo();
  node.className = `sb-item sb-sync ${info.tone}`;
  node.innerHTML = `<span class="sb-dot"></span>${esc(info.label)}`;
}
function renderBanner() {
  bannerEl.hidden = banner === null;
  bannerEl.classList.toggle("warn", banner?.tone === "warn");
  bannerEl.classList.toggle("error", banner?.tone === "error");
  bannerEl.innerHTML = banner === null ? "" : bannerMarkup(banner);
}
function showBanner(next) {
  banner = next;
  renderBanner();
}
function paintTreeState() {
  const tree = document.querySelector("#file-tree");
  if (tree === null) return;
  const rows = tree.querySelectorAll(".tree-row");
  let activeDescendant = "";
  rows.forEach((element, index) => {
    const row = treeRows[index];
    const focused = row !== void 0 && row.node.path === treeFocusPath;
    element.classList.toggle("focused", focused);
    if (focused) activeDescendant = element.id;
  });
  if (activeDescendant === "") {
    tree.removeAttribute("aria-activedescendant");
  } else {
    tree.setAttribute("aria-activedescendant", activeDescendant);
  }
}
function paintTreeActive() {
  const tree = document.querySelector("#file-tree");
  if (tree === null) return;
  const active = activePath();
  tree.querySelectorAll(".tree-row").forEach((element) => {
    const isActive = element.dataset.path === active;
    element.classList.toggle("active", isActive);
    element.setAttribute("aria-selected", isActive ? "true" : "false");
  });
}
function setTreeFocus(path) {
  treeFocusPath = path;
  paintTreeState();
  const index = treeRows.findIndex((row) => row.node.path === path);
  if (index >= 0) {
    document.querySelector(`#tree-row-${index}`)?.scrollIntoView({ block: "nearest" });
  }
}
function toggleDir(path) {
  if (collapsedDirs.has(path)) collapsedDirs.delete(path);
  else collapsedDirs.add(path);
  renderSidebar();
}
function moveTreeFocus(delta) {
  if (treeRows.length === 0) return;
  const current = treeFocusPath === null ? -1 : treeRows.findIndex((row) => row.node.path === treeFocusPath);
  let next = current < 0 ? 0 : current + delta;
  next = Math.max(0, Math.min(treeRows.length - 1, next));
  setTreeFocus(treeRows[next].node.path);
}
function onTreeKeydown(event) {
  if (activePanel !== "files" || treeRows.length === 0) return;
  const target = event.target;
  if (target?.id !== "file-tree") return;
  const current = treeFocusPath === null ? -1 : treeRows.findIndex((row2) => row2.node.path === treeFocusPath);
  const row = current >= 0 ? treeRows[current] : null;
  switch (event.key) {
    case "ArrowDown":
      event.preventDefault();
      moveTreeFocus(1);
      break;
    case "ArrowUp":
      event.preventDefault();
      moveTreeFocus(-1);
      break;
    case "Home":
      event.preventDefault();
      setTreeFocus(treeRows[0].node.path);
      break;
    case "End":
      event.preventDefault();
      setTreeFocus(treeRows[treeRows.length - 1].node.path);
      break;
    case "ArrowRight":
      event.preventDefault();
      if (row === null) {
        setTreeFocus(treeRows[0].node.path);
      } else if (row.node.kind === "dir") {
        if (!row.expanded) {
          collapsedDirs.delete(row.node.path);
          renderSidebar();
        } else if (row.node.children.length > 0) {
          setTreeFocus(row.node.children[0].path);
        }
      }
      break;
    case "ArrowLeft":
      event.preventDefault();
      if (row === null) {
        setTreeFocus(treeRows[0].node.path);
      } else if (row.node.kind === "dir" && row.expanded) {
        collapsedDirs.add(row.node.path);
        renderSidebar();
      } else {
        const parent = parentPath(row.node.path);
        if (parent !== null && treeRows.some((item) => item.node.path === parent)) {
          setTreeFocus(parent);
        }
      }
      break;
    case "Enter":
      event.preventDefault();
      if (row === null) {
        setTreeFocus(treeRows[0].node.path);
      } else if (row.node.kind === "dir") {
        toggleDir(row.node.path);
      } else {
        void openFileFromFiles(row.node.path);
      }
      break;
    default:
      break;
  }
}
async function openFileFromFiles(path) {
  const existing = tabs.find(
    (tab) => tab.kind === "file" && !tab.readOnly && tab.path === path
  );
  if (existing !== void 0) {
    activateTab(existing.id, false);
    treeFocusPath = path;
    paintTreeState();
    return;
  }
  if (viewState === null) {
    showBanner({
      tone: "error",
      title: "No snapshot loaded",
      detail: "The current snapshot could not be read; retry the view from Files.",
      path,
      retry: false,
      reload: false
    });
    return;
  }
  const snapshot = viewState.current;
  try {
    const text = await api.file(snapshot, path);
    const tab = {
      kind: "file",
      id: `edit:${path}`,
      path,
      snapshot,
      readOnly: false,
      session: new EditSession(path, text),
      scrollTop: 0,
      dirtyUi: false
    };
    tabs.push(tab);
    treeFocusPath = path;
    activateTab(tab.id, false);
    paintTreeActive();
    paintTreeState();
    pushLog("sys", `opened ${path} \xB7 snapshot ${shortId(tab.snapshot)}`);
  } catch (error) {
    showBanner({
      tone: "error",
      title: `Could not open ${path}`,
      detail: describe(error),
      path,
      retry: false,
      reload: false
    });
    pushLog("err", `open ${path}: ${describe(error)}`);
  }
}
async function openReadOnly(snapshot, path) {
  if (snapshot === "" || path === "") return;
  const id = `ro:${snapshot}:${path}`;
  const existing = tabs.find((tab) => tab.id === id);
  if (existing !== void 0) {
    activateTab(existing.id, true);
    return;
  }
  try {
    const text = await api.file(snapshot, path);
    const tab = {
      kind: "file",
      id,
      path,
      snapshot,
      readOnly: true,
      text,
      scrollTop: 0
    };
    tabs.push(tab);
    activateTab(tab.id, true);
    pushLog("sys", `opened ${path} \xB7 snapshot ${shortId(snapshot)} (read-only)`);
  } catch (error) {
    showBanner({
      tone: "error",
      title: `Could not open ${path}`,
      detail: `${describe(error)} \xB7 snapshot ${shortId(snapshot)}`,
      path,
      retry: false,
      reload: false
    });
    pushLog("err", `open ${path} @ ${shortId(snapshot)}: ${describe(error)}`);
  }
}
function openSnapshotTab(snapshotId) {
  if (snapshotId === "") return;
  const id = `snap:${snapshotId}`;
  const existing = tabs.find((tab2) => tab2.id === id);
  if (existing !== void 0) {
    activateTab(existing.id, false);
    return;
  }
  const tab = { kind: "snapshot", id, snapshotId };
  tabs.push(tab);
  activateTab(id, false);
  pushLog("sys", `opened snapshot ${shortId(snapshotId)} (read-only)`);
}
function activateTab(id, focusEditor) {
  const tab = tabs.find((item) => item.id === id);
  if (tab === void 0) return;
  if (activeTabId === id) {
    if (focusEditor && tab.kind === "file") editorEl.focus();
    return;
  }
  saveActiveScroll();
  activeTabId = id;
  hideSelection();
  renderTabs();
  renderEditor();
  renderStatus();
  paintTreeActive();
  if (focusEditor && tab.kind === "file") editorEl.focus();
}
function closeTab(id) {
  if (syncing) {
    pushLog("sys", "sync in progress \u2014 wait before closing a tab");
    return;
  }
  const index = tabs.findIndex((tab2) => tab2.id === id);
  if (index < 0) return;
  const tab = tabs[index];
  if (isEditable(tab)) {
    const pending = tab.session.pending.length;
    if (pending > 0 && !window.confirm(
      `Discard ${pending} pending edit${pending === 1 ? "" : "s"} in ${tab.path}? They have not been sent.`
    )) {
      return;
    }
  }
  const wasActive = activeTabId === id;
  if (wasActive) saveActiveScroll();
  tabs.splice(index, 1);
  if (wasActive) {
    const next = tabs[index] ?? tabs[index - 1] ?? null;
    activeTabId = next?.id ?? null;
    renderedTabId = null;
    hideSelection();
  }
  if (tabs.length === 0) activeTabId = null;
  renderTabs();
  if (wasActive) renderEditor(true);
  renderStatus();
  paintTreeActive();
}
function undoActive() {
  if (syncing) {
    pushLog("sys", "sync in progress \u2014 undo after it finishes");
    return;
  }
  const tab = activeEditable();
  if (tab === null) return;
  const op = tab.session.undo();
  if (op === null) {
    pushLog("sys", "nothing to undo");
    return;
  }
  afterLocalHistory(tab, `undo queued as inverse instruction \xB7 ${op.inverse}`);
}
function redoActive() {
  if (syncing) {
    pushLog("sys", "sync in progress \u2014 redo after it finishes");
    return;
  }
  const tab = activeEditable();
  if (tab === null) return;
  const op = tab.session.redo();
  if (op === null) {
    pushLog("sys", "nothing to redo");
    return;
  }
  afterLocalHistory(tab, `redo queued \xB7 ${op.command}`);
}
function afterLocalHistory(tab, message) {
  if (activeTabId === tab.id) renderEditor(true, true);
  renderTabs();
  paintSyncStatus();
  paintCursorStatus();
  pushLog("sys", message);
}
function takeSyncBatches() {
  const batches = [];
  for (const tab of tabs) {
    if (!isEditable(tab) || tab.session.pending.length === 0) continue;
    const startBaseline = tab.session.baseline;
    const targetDoc = tab.session.doc;
    batches.push({
      tab,
      ops: tab.session.takePending(),
      startBaseline,
      targetDoc
    });
  }
  return batches;
}
function restoreSyncBatches(batches, failedBatch, failedOp) {
  for (let index = failedBatch; index < batches.length; index += 1) {
    const batch = batches[index];
    const start = index === failedBatch ? failedOp : 0;
    const rest = batch.ops.slice(start);
    if (rest.length > 0) batch.tab.session.pending.unshift(...rest);
  }
}
function driftBanner(tab) {
  return {
    tone: "warn",
    title: `stale_snapshot \xB7 ${tab.path}`,
    detail: "The file changed in the kernel after this tab was opened, so pending edits were not sent. Reload the file, or retry if it changed back.",
    path: tab.path,
    retry: true,
    reload: true
  };
}
function conflictBanner(tab, error) {
  if (error instanceof ApiError && error.status === 404) {
    return {
      tone: "warn",
      title: `superseded \xB7 ${tab.path}`,
      detail: "This path is no longer present in the current snapshot. Pending edits were not sent; reload to see the current state.",
      path: tab.path,
      retry: true,
      reload: true
    };
  }
  return {
    tone: "error",
    title: `Sync failed \xB7 ${tab.path}`,
    detail: describe(error),
    path: tab.path,
    retry: true,
    reload: true
  };
}
function resultBanner(op, result) {
  const feedback = result.feedback;
  if (feedback !== null) {
    return {
      tone: "warn",
      title: `${feedback.kind} \xB7 ${feedback.path}`,
      detail: `${feedback.detail} base ${shortId(feedback.base_snapshot)} \u2192 current ${shortId(
        feedback.current_snapshot
      )}`,
      path: feedback.path,
      retry: feedback.retryable,
      reload: true
    };
  }
  const parts = [result.refusal, result.detail, result.reason ?? ""].filter((part) => part !== "").join(" \xB7 ");
  return {
    tone: "error",
    title: `${result.status === "denied" ? "Denied" : "Failed"} \xB7 ${op.path}`,
    detail: parts === "" ? result.status : parts,
    path: op.path,
    retry: true,
    reload: false
  };
}
async function liveCurrentSnapshot() {
  try {
    const response = await fetch("/v1/health", {
      headers: WEB_TOKEN === "" ? {} : { Authorization: `Bearer ${WEB_TOKEN}` }
    });
    if (!response.ok) return null;
    const payload = await response.json();
    return typeof payload.current === "string" ? payload.current : null;
  } catch {
    return null;
  }
}
async function syncPending() {
  if (syncing) return;
  const batches = takeSyncBatches();
  if (batches.length === 0) {
    pushLog("sys", "no pending edits to sync");
    renderTabs();
    paintSyncStatus();
    return;
  }
  if (viewState === null) {
    restoreSyncBatches(batches, 0, 0);
    showBanner({
      tone: "error",
      title: "Cannot sync",
      detail: "The current snapshot is not loaded. Retry the view from Files.",
      path: null,
      retry: false,
      reload: false
    });
    renderTabs();
    return;
  }
  const currentView = viewState;
  syncing = true;
  banner = null;
  renderBanner();
  renderTabs();
  paintSyncStatus();
  const liveSnapshot = await liveCurrentSnapshot();
  if (liveSnapshot !== null) {
    currentView.current = liveSnapshot;
  }
  let applied = 0;
  let failure = null;
  for (let batchIndex = 0; batchIndex < batches.length; batchIndex += 1) {
    const batch = batches[batchIndex];
    let current;
    try {
      current = await api.file(currentView.current, batch.tab.path);
    } catch (error) {
      failure = {
        batch: batchIndex,
        op: 0,
        banner: conflictBanner(batch.tab, error)
      };
      break;
    }
    if (current !== batch.startBaseline) {
      failure = { batch: batchIndex, op: 0, banner: driftBanner(batch.tab) };
      break;
    }
    for (let opIndex = 0; opIndex < batch.ops.length; opIndex += 1) {
      const op = batch.ops[opIndex];
      let result;
      try {
        result = await api.submit({ user_id: subject, command: op.command });
      } catch (error) {
        failure = {
          batch: batchIndex,
          op: opIndex,
          banner: {
            tone: "error",
            title: `Sync failed \xB7 ${op.path}`,
            detail: describe(error),
            path: op.path,
            retry: true,
            reload: false
          }
        };
        break;
      }
      if (result.status !== "ok") {
        if (result.snapshot !== "") currentView.current = result.snapshot;
        failure = {
          batch: batchIndex,
          op: opIndex,
          banner: resultBanner(op, result)
        };
        break;
      }
      applied += 1;
      currentView.current = result.snapshot;
      batch.tab.snapshot = result.snapshot;
      pushLog("sys", `ok \xB7 ${op.command}`);
    }
    if (failure !== null) break;
    batch.tab.session.markSynced(batch.targetDoc);
  }
  if (failure !== null) {
    const batch = batches[failure.batch];
    const baseline = batch.ops.slice(0, failure.op).reduce((doc, op) => op.apply(doc), batch.startBaseline);
    batch.tab.session.markSynced(baseline);
    restoreSyncBatches(batches, failure.batch, failure.op);
    syncing = false;
    showBanner(failure.banner);
    pushLog("err", `${failure.banner.title} \u2014 ${failure.banner.detail}`);
    await reloadView();
    renderTabs();
    renderStatus();
    return;
  }
  syncing = false;
  banner = null;
  await reloadView();
  renderBanner();
  renderTabs();
  renderStatus();
  if (applied > 0) {
    pushLog(
      "sys",
      `synced ${applied} instruction${applied === 1 ? "" : "s"} \xB7 snapshot ${shortId(
        currentView.current
      )}`
    );
  }
}
async function reloadPath(path) {
  const tab = tabs.find(
    (item) => item.kind === "file" && !item.readOnly && item.path === path
  );
  if (tab === void 0 || viewState === null) return;
  const snapshot = viewState.current;
  const pending = tab.session.pending.length;
  if (pending > 0 && !window.confirm(
    `Discard ${pending} pending edit${pending === 1 ? "" : "s"} in ${path} and reload from the current snapshot?`
  )) {
    return;
  }
  try {
    const text = await api.file(snapshot, path);
    tab.session = new EditSession(path, text);
    tab.snapshot = snapshot;
    tab.scrollTop = 0;
    tab.dirtyUi = false;
    banner = null;
    if (activeTabId === tab.id) {
      renderedTabId = null;
      renderEditor(true);
    }
    renderBanner();
    renderTabs();
    renderStatus();
    pushLog("sys", `reloaded ${path} \xB7 snapshot ${shortId(snapshot)}`);
  } catch (error) {
    showBanner({
      tone: "error",
      title: `Reload failed \xB7 ${path}`,
      detail: describe(error),
      path,
      retry: false,
      reload: false
    });
    pushLog("err", `reload ${path}: ${describe(error)}`);
  }
}
async function reloadView() {
  try {
    const state = await api.view(20);
    viewState = state;
    viewError = null;
    const currentSnapshot = state.snapshots.find(
      (snapshot) => snapshot.snapshot_id === state.current
    );
    files = (currentSnapshot?.paths ?? []).slice().sort((a, b) => a.localeCompare(b));
    tasks = state.tasks;
    if (treeFocusPath !== null && !files.includes(treeFocusPath)) {
      treeFocusPath = null;
    }
    renderTop();
    renderSidebar();
    renderTabs();
    renderStatus();
    if (activeTab()?.kind === "snapshot") renderEditor(true);
    if (tabs.length === 0) renderEditor();
    paintTreeActive();
  } catch (error) {
    viewError = describe(error);
    if (!(error instanceof ApiError)) {
      online = false;
      healthChecked = true;
    }
    renderTop();
    renderSidebar();
    renderStatus();
    pushLog("err", `view: ${viewError}`);
  }
}
async function loadMe() {
  try {
    const me = await api.me();
    subject = me.subject;
    renderStatus();
  } catch {
  }
}
async function checkHealth() {
  if (healthBusy) return;
  healthBusy = true;
  const wasChecked = healthChecked;
  const wasOnline = online;
  try {
    const response = await fetch("/v1/health", {
      headers: WEB_TOKEN === "" ? {} : { Authorization: `Bearer ${WEB_TOKEN}` }
    });
    online = response.ok;
  } catch {
    online = false;
  } finally {
    healthBusy = false;
    healthChecked = true;
    if (!wasChecked || wasOnline !== online) renderTop();
    paintSyncStatus();
  }
}
function activatePanel(panel) {
  const same = activePanel === panel && sidebarOpen;
  if (same) {
    sidebarOpen = false;
    renderShell();
    return;
  }
  activePanel = panel;
  sidebarOpen = true;
  renderShell();
  renderSidebar();
  if (panel === "search") focusSearchInput();
}
function toggleSidebar() {
  sidebarOpen = !sidebarOpen;
  renderShell();
  if (sidebarOpen) renderSidebar();
}
async function runSearch() {
  const input = document.querySelector("#search-input");
  const query = (input?.value ?? searchQuery).trim();
  searchQuery = query;
  searchRequest += 1;
  const request2 = searchRequest;
  if (query === "") {
    searchState = "idle";
    searchHits = [];
    searchError = null;
    renderSidebar();
    focusSearchInput();
    return;
  }
  searchState = "loading";
  searchError = null;
  renderSidebar();
  try {
    const result = await api.search(query, SEARCH_LIMIT);
    if (request2 !== searchRequest) return;
    searchHits = result.hits;
    searchState = "done";
  } catch (error) {
    if (request2 !== searchRequest) return;
    searchHits = [];
    searchError = describe(error);
    searchState = "error";
  }
  renderSidebar();
}
function pushLog(kind, text) {
  const row = document.createElement("div");
  row.className = `msg ${kind}`;
  const label = document.createElement("span");
  label.className = "msg-kind";
  label.textContent = kind === "sys" ? "log" : kind === "you" ? "you" : kind === "sel" ? "selection" : "error";
  const body = document.createElement("span");
  body.className = "msg-text";
  body.textContent = text;
  row.append(label, body);
  logEl.append(row);
  while (logEl.children.length > 200) {
    logEl.firstElementChild?.remove();
  }
  logEl.scrollTop = logEl.scrollHeight;
}
function sendDialog() {
  const text = dialogInputEl.value.trim();
  if (text === "") return;
  pushLog("you", text);
  dialogInputEl.value = "";
  dialogInputEl.focus();
}
function sendSelectionChat() {
  const prompt = selPromptEl.value.trim();
  if (prompt === "" || selectionQuote === "") return;
  pushLog("sel", `${prompt}
> ${selectionQuote.slice(0, 400)}`);
  selPromptEl.value = "";
}
function bindEvents() {
  root.addEventListener("click", (event) => {
    const target = event.target;
    if (target !== null && target.closest("#inbox") !== null) {
      inboxOpen = !inboxOpen;
      renderTop();
    }
  });
  activityEl.addEventListener("click", (event) => {
    const target = event.target;
    const panel = target?.closest("[data-panel]")?.dataset.panel;
    if (panel === "files" || panel === "search" || panel === "history") {
      activatePanel(panel);
    }
  });
  need("#side-collapse").addEventListener("click", () => toggleSidebar());
  tabsEl.addEventListener("click", (event) => {
    const target = event.target;
    if (target === null) return;
    const close = target.closest("[data-close-tab]");
    if (close !== null) {
      event.stopPropagation();
      closeTab(close.dataset.closeTab ?? "");
      return;
    }
    const action = target.closest("[data-action]")?.dataset.action;
    if (action === "undo") {
      undoActive();
      return;
    }
    if (action === "redo") {
      redoActive();
      return;
    }
    if (action === "sync") {
      void syncPending();
      return;
    }
    const tab = target.closest("[data-tab-id]");
    if (tab !== null) activateTab(tab.dataset.tabId ?? "", true);
  });
  tabsEl.addEventListener("wheel", (event) => {
    const strip = tabsEl.querySelector(".tab-strip");
    if (strip === null || event.deltaY === 0 || strip.scrollWidth <= strip.clientWidth) {
      return;
    }
    event.preventDefault();
    strip.scrollLeft += event.deltaY;
  }, { passive: false });
  tabsEl.addEventListener("keydown", (event) => {
    const target = event.target;
    const tabEl = target?.closest(".tab");
    if (tabEl === null || tabEl === void 0) return;
    const index = tabs.findIndex((tab2) => tab2.id === tabEl.dataset.tabId);
    if (index < 0) return;
    let next = -1;
    if (event.key === "ArrowRight") next = Math.min(tabs.length - 1, index + 1);
    else if (event.key === "ArrowLeft") next = Math.max(0, index - 1);
    else if (event.key === "Home") next = 0;
    else if (event.key === "End") next = tabs.length - 1;
    if (next < 0 || next === index) return;
    event.preventDefault();
    const tab = tabs[next];
    activateTab(tab.id, false);
    for (const node of tabsEl.querySelectorAll(".tab")) {
      if (node.dataset.tabId === tab.id) node.focus();
    }
  });
  bannerEl.addEventListener("click", (event) => {
    const action = event.target?.closest(
      "[data-banner]"
    )?.dataset.banner;
    if (action === "dismiss") {
      banner = null;
      renderBanner();
    } else if (action === "retry") {
      void syncPending();
    } else if (action === "reload" && banner?.path) {
      void reloadPath(banner.path);
    }
  });
  editorEl.addEventListener("input", () => {
    const tab = activeEditable();
    if (tab === null) return;
    tab.session.noteChange(editorEl.value);
    updateLineNumbers();
    const dirty = tabIsDirty(tab);
    if (dirty !== tab.dirtyUi) {
      tab.dirtyUi = dirty;
      renderTabs();
    }
    paintSyncStatus();
    paintCursorStatus();
    syncSelectionChat();
  });
  editorEl.addEventListener("scroll", () => {
    syncGutter();
    saveActiveScroll();
  });
  for (const type of ["keyup", "mouseup", "click", "select"]) {
    editorEl.addEventListener(type, () => {
      paintCursorStatus();
      syncSelectionChat();
    });
  }
  editorEl.addEventListener("focus", () => syncSelectionChat());
  sideBodyEl.addEventListener("click", (event) => {
    const target = event.target;
    if (target === null) return;
    const row = target.closest(".tree-row");
    if (row !== null) {
      const path = row.dataset.path ?? "";
      const kind = row.dataset.kind;
      treeFocusPath = path;
      document.querySelector("#file-tree")?.focus();
      paintTreeState();
      if (kind === "dir") toggleDir(path);
      else void openFileFromFiles(path);
      return;
    }
    const openFile = target.closest("[data-open-file]");
    if (openFile !== null) {
      void openReadOnly(
        openFile.dataset.snapshot ?? "",
        openFile.dataset.path ?? ""
      );
      return;
    }
    const snapshotOpen = target.closest("[data-snapshot-open]");
    if (snapshotOpen !== null) {
      openSnapshotTab(snapshotOpen.dataset.snapshotOpen ?? "");
      return;
    }
    if (target.closest("[data-refresh-view]") !== null) {
      void reloadView();
    }
  });
  sideBodyEl.addEventListener("submit", (event) => {
    const target = event.target;
    if (target !== null && target.closest("#search-form") !== null) {
      event.preventDefault();
      void runSearch();
    }
  });
  sideBodyEl.addEventListener("keydown", (event) => {
    if (event.target instanceof HTMLElement && event.target.id === "file-tree") {
      onTreeKeydown(event);
    }
  });
  sideBodyEl.addEventListener("focusin", (event) => {
    if (activePanel === "files" && event.target?.id === "file-tree" && treeFocusPath === null && treeRows.length > 0) {
      setTreeFocus(treeRows[0].node.path);
    }
  });
  readerEl.addEventListener("click", (event) => {
    const target = event.target;
    const openFile = target?.closest("[data-open-file]");
    if (openFile !== null && openFile !== void 0) {
      void openReadOnly(
        openFile.dataset.snapshot ?? "",
        openFile.dataset.path ?? ""
      );
    }
  });
  need("#dialog-send").addEventListener("click", sendDialog);
  dialogInputEl.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
      event.preventDefault();
      sendDialog();
    }
  });
  need("#sel-send").addEventListener("click", sendSelectionChat);
  selPromptEl.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
      event.preventDefault();
      sendSelectionChat();
    }
  });
  topEl.addEventListener("keydown", (event) => {
    const target = event.target;
    if ((event.key === "Enter" || event.key === " ") && target !== null && target.closest("#inbox") !== null) {
      event.preventDefault();
      inboxOpen = !inboxOpen;
      renderTop();
    }
  });
  window.addEventListener("keydown", (event) => {
    const mod = event.ctrlKey || event.metaKey;
    if (!mod) return;
    const key = event.key.toLowerCase();
    if (key === "s") {
      event.preventDefault();
      void syncPending();
      return;
    }
    if (key === "b") {
      event.preventDefault();
      toggleSidebar();
      return;
    }
    if (key === "z") {
      const target = event.target;
      const otherField = target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement && target.id !== "editor";
      if (otherField) return;
      event.preventDefault();
      if (event.shiftKey) redoActive();
      else undoActive();
    }
  });
  const narrow = window.matchMedia("(max-width: 900px)");
  if (narrow.matches) sidebarOpen = false;
  narrow.addEventListener("change", (event) => {
    if (event.matches) {
      sidebarOpen = false;
      renderShell();
    }
  });
  window.setInterval(() => void checkHealth(), HEALTH_POLL_MS);
}
async function boot() {
  renderTop();
  renderSidebar();
  renderTabs();
  renderEditor();
  renderStatus();
  await Promise.allSettled([reloadView(), loadMe(), checkHealth()]);
  renderTop();
  renderSidebar();
  renderTabs();
  renderEditor();
  renderStatus();
  if (viewState !== null && tabs.length === 0 && files.length > 0) {
    await openFileFromFiles(files[0]);
  }
  if (viewState !== null) {
    pushLog(
      "sys",
      `snapshot ${shortId(viewState.current)} \xB7 ${files.length} file${files.length === 1 ? "" : "s"} \xB7 ${viewState.snapshots.length} snapshot${viewState.snapshots.length === 1 ? "" : "s"}`
    );
  }
  pushLog("sys", "Local dialog only \u2014 this build has no model backend.");
}
renderActivity();
bindEvents();
renderShell();
void boot();
//# sourceMappingURL=edit.js.map
