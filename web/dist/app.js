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
  submit(instruction) {
    return request("/v1/instructions", {
      method: "POST",
      body: JSON.stringify(instruction)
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
  async file(snapshot, path) {
    const response = await fetch(
      `/v1/snapshots/${encodeURIComponent(snapshot)}/files/${encodePath(path)}`,
      { headers: { Authorization: `Bearer ${token}` } }
    );
    if (!response.ok) throw await errorOf(response);
    return await response.text();
  }
};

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
function changeRow(change) {
  const before = change.before_blob ? short(change.before_blob, 8) : "\u2014";
  const after = change.after_blob ? short(change.after_blob, 8) : "\u2014";
  return `<button class="row change" data-diff="${esc(change.path)}" data-kind="${esc(change.kind)}">
    <span class="kind ${esc(change.kind)}">${esc(change.kind)}</span>
    <span class="path">${esc(change.path)}</span>
    <span class="blob">${esc(before)} \u2192 ${esc(after)} \xB7 \u5BF9\u6BD4</span>
  </button>`;
}
function empty(text) {
  return `<div class="empty">${esc(text)}</div>`;
}
function renderSnapshots(view2, selected2) {
  return view2.snapshots.slice().reverse().map((snapshot) => {
    const current = snapshot.snapshot_id === view2.current ? '<span class="tag current">\u5F53\u524D</span>' : "";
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
          <span>${snapshot.changes.length} \u5904\u53D8\u5316</span>
          <span>${snapshot.paths.length} \u4E2A\u6587\u4EF6</span>
        </div>
      </button>`;
  }).join("");
}
function renderContent(view2, snapshot, tab2) {
  if (snapshot === null) return empty("\u8FD8\u6CA1\u6709\u5FEB\u7167\u3002");
  if (tab2 === "diff") {
    if (snapshot.changes.length === 0) return empty("\u8FD9\u4E2A\u5FEB\u7167\u6CA1\u6709\u53D8\u5316\u3002");
    return `<div class="section-title">\u4E0E\u7236\u5FEB\u7167\u6BD4\u8F83</div><div class="rows">${snapshot.changes.map(changeRow).join("")}</div>`;
  }
  if (tab2 === "facts") {
    if (view2.facts.length === 0) return empty("\u8FD8\u6CA1\u6709\u4E8B\u5B9E\u3002");
    return `<div class="section-title">\u6700\u8FD1\u4E8B\u5B9E \xB7 \u8FFD\u52A0\u5F0F</div><div class="rows">${view2.facts.slice().reverse().map(
      (fact) => `<div class="row">
          <span class="kind">${esc(fact.kind)}</span>
          <span class="path">${esc(factText(fact.payload))}</span>
          <span class="blob">${esc(fact.subject)} \xB7 #${fact.seq}</span>
        </div>`
    ).join("")}</div>`;
  }
  if (tab2 === "pending") {
    if (view2.pending.length === 0) return empty("\u6CA1\u6709\u7B49\u5F85\u6536\u655B\u7684\u52A8\u4F5C\u3002");
    return `<div class="section-title">\u672A\u6536\u655B\u52A8\u4F5C</div><div class="rows">${view2.pending.map(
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
        <span class="blob">\u67E5\u770B</span>
      </button>`
  ).join("");
  const changes = snapshot.changes.length === 0 ? empty("\u8FD9\u4E2A\u5FEB\u7167\u6CA1\u6709\u53D8\u5316\u3002") : `<div class="rows">${snapshot.changes.map(changeRow).join("")}</div>`;
  return `<div class="section-title">\u6587\u4EF6\uFF08${snapshot.paths.length}\uFF09</div>${files ? `<div class="rows">${files}</div>` : empty("\u7A7A\u5FEB\u7167")}<div class="section-title" style="margin-top:18px">\u672C\u5FEB\u7167\u53D8\u5316</div>${changes}`;
}
function renderContext(view2, snapshot) {
  const paths = view2.paths.length ? view2.paths.map((path) => `<div>${esc(path)}</div>`).join("") : "<div>\u2014</div>";
  const pending = view2.pending.length ? view2.pending.slice(0, 4).map(
    (action) => `<div class="mini"><b>${esc(action.capability)} ${esc(action.target)}</b><span>${esc(action.action_id)}</span></div>`
  ).join("") : '<div class="mini"><span>\u6CA1\u6709\u5F85\u529E</span></div>';
  const facts = view2.facts.length ? view2.facts.slice(-4).reverse().map(
    (fact) => `<div class="mini"><b>${esc(fact.kind)}</b><span>${esc(factText(fact.payload))}</span></div>`
  ).join("") : '<div class="mini"><span>\u8FD8\u6CA1\u6709\u4E8B\u5B9E</span></div>';
  return { paths, pending, facts };
}
function renderFeedback(result) {
  const feedback = result.feedback;
  if (result.status === "ok") return "";
  const detail = esc(result.detail);
  if (feedback === null) {
    return `<b>${esc(result.status)} \xB7 ${esc(result.refusal)}</b><div>${detail}</div>`;
  }
  const base = esc(short(feedback.base_snapshot));
  const current = esc(short(feedback.current_snapshot));
  const actual = feedback.actual_blob ? esc(short(feedback.actual_blob, 10)) : "\u2014";
  const actions = feedback.retryable ? '<div class="actions"><button id="retry">\u57FA\u4E8E\u5F53\u524D\u5FEB\u7167\u91CD\u8BD5</button><button id="dismiss">\u77E5\u9053\u4E86</button></div>' : "";
  return `<b>${esc(feedback.kind)} \xB7 ${detail}</b>
    <div>\u57FA\u7EBF ${base} \u2192 \u5F53\u524D ${current}\uFF1B\u5F53\u524D\u5185\u5BB9 ${actual}</div>
    ${actions}`;
}

// src/main.ts
var api = new Api();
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
  readerClose: document.getElementById("reader-close")
};
var view = null;
var selected = null;
var taskId = null;
var tab = "overview";
var lastInstruction = null;
var busy = false;
function selectedSnapshot() {
  if (view === null) return null;
  return view.snapshots.find((item) => item.snapshot_id === selected) ?? null;
}
function toast(message) {
  el.toast.textContent = message;
  el.toast.classList.add("show");
  window.setTimeout(() => el.toast.classList.remove("show"), 2600);
}
function setConnection(ok) {
  el.connection.textContent = ok ? "\u672C\u5730 HTTP \u5DF2\u8FDE\u63A5" : "\u8FDE\u63A5\u65AD\u5F00";
  el.connection.style.color = ok ? "#659447" : "#b94040";
}
async function openFile(path) {
  if (view === null) return;
  const snapshot = selectedSnapshot();
  const snapshotId = snapshot?.snapshot_id ?? view.current;
  el.readerPath.textContent = `${path} \xB7 ${short(snapshotId, 10)}`;
  el.readerBody.textContent = "\u8BFB\u53D6\u4E2D\u2026";
  el.reader.hidden = false;
  try {
    el.readerBody.textContent = await api.file(snapshotId, path);
  } catch (error) {
    el.readerBody.textContent = error instanceof ApiError ? `${error.status} ${error.code}
${error.message}` : "\u8BFB\u53D6\u5931\u8D25\uFF1A\u670D\u52A1\u4E0D\u53EF\u8FBE";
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
  el.readerPath.textContent = `${path} \xB7 \u5DEE\u5F02`;
  el.readerBody.textContent = "\u8BFB\u53D6\u4E2D\u2026";
  el.reader.hidden = false;
  try {
    const [before, after] = await Promise.all([
      readOrEmpty(beforeSnapshot, path),
      readOrEmpty(afterSnapshot, path)
    ]);
    if (before === null && after === null) {
      el.readerBody.textContent = "\u4E24\u4E2A\u5FEB\u7167\u91CC\u90FD\u6CA1\u6709\u8FD9\u4E2A\u6587\u4EF6\u3002";
      return;
    }
    const lines = lineDiff(before ?? "", after ?? "");
    el.readerBody.innerHTML = lines.map((line) => {
      const sign = line.kind === "add" ? "+" : line.kind === "del" ? "-" : " ";
      return `<div class="diff-line ${line.kind}"><span class="diff-sign">${sign}</span><span class="diff-text">${esc(line.text) || " "}</span></div>`;
    }).join("");
  } catch (error) {
    el.readerBody.textContent = error instanceof ApiError ? `${error.status} ${error.code}
${error.message}` : "\u8BFB\u53D6\u5931\u8D25\uFF1A\u670D\u52A1\u4E0D\u53EF\u8FBE";
  }
}
function closeReader() {
  el.reader.hidden = true;
  el.readerBody.textContent = "";
}
function renderTasks() {
  if (view === null) return;
  const tasks = view.tasks;
  if (!tasks.some((item) => item.task_id === taskId)) {
    taskId = tasks.length > 0 ? tasks[tasks.length - 1].task_id : null;
  }
  el.taskSelect.innerHTML = tasks.length === 0 ? '<option value="">\u65E0\u4EFB\u52A1</option>' : tasks.map((task) => {
    const mark = task.status === "failed" ? "\u2717" : task.status === "hangup" ? "\u23F8" : task.status === "succeeded" ? "\u2713" : "\u25CB";
    return `<option value="${esc(task.task_id)}">${mark} ${esc(short(task.name, 22))}</option>`;
  }).join("");
  el.taskSelect.value = taskId ?? "";
}
function renderExecutions() {
  if (view === null) return;
  const rows = view.executions.filter((item) => item.task_id === taskId).slice(-6).reverse();
  el.execCount.textContent = String(rows.length);
  el.execList.innerHTML = rows.length === 0 ? '<div class="mini"><span>\u8FD8\u6CA1\u6709\u6267\u884C</span></div>' : rows.map(
    (item) => `<div class="mini exec ${esc(item.status)}"><b>${esc(item.capability)} ${esc(item.target)}</b><span>${esc(item.status)} \xB7 ${esc(item.refusal === "none" ? item.detail : item.refusal)}</span></div>`
  ).join("");
}
async function createTask(name) {
  const cleaned = name.trim();
  if (cleaned === "") return;
  try {
    const task = await api.createTask(cleaned);
    taskId = task.task_id;
    el.taskName.hidden = true;
    el.taskName.value = "";
    await load();
    toast(`\u4EFB\u52A1\uFF1A${task.name}`);
  } catch (error) {
    toast(
      error instanceof ApiError ? `\u5EFA\u4EFB\u52A1\u5931\u8D25\uFF1A${error.code}` : "\u5EFA\u4EFB\u52A1\u5931\u8D25\uFF1A\u670D\u52A1\u4E0D\u53EF\u8FBE"
    );
  }
}
function renderAll() {
  if (view === null) return;
  const snapshot = selectedSnapshot();
  el.list.innerHTML = renderSnapshots(view, selected);
  el.count.textContent = String(view.snapshots.length);
  el.pendingBadge.textContent = String(view.pending.length);
  el.pendingCount.textContent = `${view.pending.length} \u4E2A\u5F85\u529E`;
  el.workspace.textContent = view.paths.join(", ") || "\u5DE5\u4F5C\u533A";
  renderTasks();
  renderExecutions();
  if (snapshot !== null) {
    el.title.textContent = `#${snapshot.ordinal} \xB7 ${short(snapshot.snapshot_id, 12)}`;
    el.kicker.textContent = snapshot.snapshot_id === view.current ? "CURRENT SNAPSHOT" : "HISTORICAL SNAPSHOT";
    el.chips.innerHTML = [
      snapshot.snapshot_id === view.current ? '<span class="chip"><b>\u5F53\u524D</b></span>' : "",
      `<span class="chip">\u7236 <b>${esc(short(snapshot.parent ?? "\u2014", 10))}</b></span>`,
      `<span class="chip">\u6587\u4EF6 <b>${snapshot.paths.length}</b></span>`,
      `<span class="chip">\u53D8\u5316 <b>${snapshot.changes.length}</b></span>`
    ].filter(Boolean).join("");
    el.content.innerHTML = renderContent(view, snapshot, tab);
  } else {
    el.title.textContent = "\u6CA1\u6709\u5FEB\u7167";
    el.chips.innerHTML = "";
    el.content.innerHTML = '<div class="empty">\u8FD8\u6CA1\u6709\u72B6\u6001\u3002</div>';
  }
  const current = view.snapshots.find((item) => item.snapshot_id === view?.current) ?? null;
  el.currentShort.textContent = current ? short(current.snapshot_id, 10) : "\u2014";
  el.currentId.textContent = view.current;
  el.currentOrdinal.textContent = current ? String(current.ordinal) : "\u2014";
  el.currentParent.textContent = current?.parent ? short(current.parent, 10) : "\u2014";
  el.currentFiles.textContent = current ? String(current.paths.length) : "\u2014";
  const context = renderContext(view, snapshot);
  el.paths.innerHTML = context.paths;
  el.pendingList.innerHTML = context.pending;
  el.factList.innerHTML = context.facts;
  document.querySelectorAll(".tab").forEach((button) => {
    button.classList.toggle("active", button.dataset.tab === tab);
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
      toast(`\u8BFB\u53D6\u5931\u8D25\uFF1A${error.code}`);
    }
  }
}
function expectedBlob(path) {
  if (view === null) return null;
  const current = view.snapshots.find(
    (item) => item.snapshot_id === view?.current
  );
  return current?.versions.find((item) => item.path === path)?.blob ?? null;
}
function buildInstruction(target, data) {
  if (view === null) return null;
  return {
    contract: 1,
    source: "human",
    subject: "human:web",
    capability: "write",
    target,
    arguments: { data },
    snapshot: view.current,
    expected_blob: expectedBlob(target),
    task_id: taskId
  };
}
function showFeedback(result) {
  const html = renderFeedback(result);
  if (!html) {
    el.feedback.hidden = true;
    return;
  }
  el.feedback.innerHTML = html;
  el.feedback.hidden = false;
  const retry = document.getElementById("retry");
  if (retry !== null) {
    retry.addEventListener("click", () => {
      void retrySubmit();
    });
  }
  const dismiss = document.getElementById("dismiss");
  if (dismiss !== null) {
    dismiss.addEventListener("click", () => {
      el.feedback.hidden = true;
    });
  }
}
async function send(instruction) {
  if (busy) return;
  busy = true;
  el.write.disabled = true;
  el.status.textContent = "\u63D0\u4EA4\u4E2D\u2026";
  try {
    const result = await api.submit(instruction);
    lastInstruction = instruction;
    el.status.textContent = result.status === "ok" ? `ok \xB7 ${short(result.snapshot, 8)}` : `${result.status} \xB7 ${result.refusal}`;
    if (result.status === "ok") {
      toast(`\u5199\u5165\u6210\u529F \xB7 ${short(result.snapshot, 10)}`);
      el.feedback.hidden = true;
      el.payload.value = "";
      selected = result.snapshot;
      await load();
    } else {
      showFeedback(result);
      await load();
    }
  } catch (error) {
    if (error instanceof ApiError) {
      toast(`${error.status} ${error.code}: ${error.message}`);
      el.status.textContent = `${error.status} ${error.code}`;
    } else {
      toast("\u63D0\u4EA4\u5931\u8D25\uFF1A\u670D\u52A1\u4E0D\u53EF\u8FBE");
    }
  } finally {
    busy = false;
    el.write.disabled = false;
  }
}
async function retrySubmit() {
  if (lastInstruction === null || view === null) return;
  const base = lastInstruction;
  const retry = {
    ...base,
    snapshot: view.current,
    expected_blob: expectedBlob(base.target),
    idempotency_key: null
  };
  await send(retry);
}
async function checkpoint() {
  el.checkpoint.disabled = true;
  try {
    const result = await api.checkpoint("web");
    toast(
      result.commit ? `checkpoint ${short(result.commit, 10)}` : "\u6CA1\u6709\u65B0\u5FEB\u7167\u53EF\u63D0\u4EA4"
    );
  } catch (error) {
    if (error instanceof ApiError) {
      toast(`checkpoint \u5931\u8D25\uFF1A${error.code}`);
    }
  } finally {
    el.checkpoint.disabled = false;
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
  });
});
el.write.addEventListener("click", () => {
  if (taskId === null) {
    toast("\u5148\u65B0\u5EFA\u4EFB\u52A1");
    el.taskName.hidden = false;
    el.taskName.focus();
    return;
  }
  const target = el.target.value.trim();
  if (target === "") {
    toast("\u5148\u586B\u8DEF\u5F84");
    return;
  }
  const instruction = buildInstruction(target, el.payload.value);
  if (instruction !== null) void send(instruction);
});
el.payload.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
    event.preventDefault();
    el.write.click();
  }
});
el.content.addEventListener("click", (event) => {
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
el.readerClose.addEventListener("click", closeReader);
el.reader.addEventListener("click", (event) => {
  if (event.target === el.reader) closeReader();
});
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !el.reader.hidden) closeReader();
});
el.taskSelect.addEventListener("change", () => {
  taskId = el.taskSelect.value || null;
  renderExecutions();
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
window.setInterval(() => {
  if (!document.hidden && !busy) void load();
}, 2e3);
void load();
//# sourceMappingURL=app.js.map
