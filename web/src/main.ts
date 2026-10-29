import { Api, ApiError } from "./api.js";
import { lineDiff } from "./diff.js";
import {
  esc,
  renderContent,
  renderContext,
  renderFeedback,
  renderSnapshots,
  renderTasksTab,
  short,
  type Tab,
} from "./render.js";
import type {
  Instruction,
  InstructionResult,
  TaskDetail,
  ViewState,
} from "./types.js";

const api = new Api();

const el = {
  list: document.getElementById("snapshot-list") as HTMLElement,
  count: document.getElementById("snapshot-count") as HTMLElement,
  title: document.getElementById("snapshot-title") as HTMLElement,
  chips: document.getElementById("snapshot-chips") as HTMLElement,
  kicker: document.getElementById("head-kicker") as HTMLElement,
  content: document.getElementById("content") as HTMLElement,
  feedback: document.getElementById("feedback") as HTMLElement,
  status: document.getElementById("status") as HTMLElement,
  target: document.getElementById("target") as HTMLInputElement,
  payload: document.getElementById("payload") as HTMLTextAreaElement,
  write: document.getElementById("write") as HTMLButtonElement,
  checkpoint: document.getElementById("checkpoint") as HTMLButtonElement,
  fork: document.getElementById("fork") as HTMLButtonElement,
  refresh: document.getElementById("refresh") as HTMLButtonElement,
  connection: document.getElementById("connection") as HTMLElement,
  paths: document.getElementById("paths") as HTMLElement,
  pendingList: document.getElementById("pending-list") as HTMLElement,
  factList: document.getElementById("fact-list") as HTMLElement,
  pendingBadge: document.getElementById("pending-badge") as HTMLElement,
  pendingCount: document.getElementById("pending-count") as HTMLElement,
  currentShort: document.getElementById("current-short") as HTMLElement,
  currentId: document.getElementById("current-id") as HTMLElement,
  currentOrdinal: document.getElementById("current-ordinal") as HTMLElement,
  currentParent: document.getElementById("current-parent") as HTMLElement,
  currentFiles: document.getElementById("current-files") as HTMLElement,
  workspace: document.getElementById("workspace-paths") as HTMLElement,
  toast: document.getElementById("toast") as HTMLElement,
  taskSelect: document.getElementById("task-select") as HTMLSelectElement,
  taskNew: document.getElementById("task-new") as HTMLButtonElement,
  taskName: document.getElementById("task-name") as HTMLInputElement,
  execList: document.getElementById("execution-list") as HTMLElement,
  execCount: document.getElementById("exec-count") as HTMLElement,
  reader: document.getElementById("reader") as HTMLElement,
  readerPath: document.getElementById("reader-path") as HTMLElement,
  readerBody: document.getElementById("reader-body") as HTMLElement,
  readerEdit: document.getElementById("reader-edit") as HTMLButtonElement,
  readerClose: document.getElementById("reader-close") as HTMLButtonElement,
};

let view: ViewState | null = null;
let selected: string | null = null;
let taskId: string | null = null;
let taskDetail: TaskDetail | null = null;
let taskDetailFor: string | null = null;
let readerFile: { snapshot: string; path: string; text: string } | null = null;
let tab: Tab = "overview";
let lastInstruction: Instruction | null = null;
let busy = false;

function selectedSnapshot() {
  if (view === null) return null;
  return (
    view.snapshots.find((item) => item.snapshot_id === selected) ?? null
  );
}

function toast(message: string): void {
  el.toast.textContent = message;
  el.toast.classList.add("show");
  window.setTimeout(() => el.toast.classList.remove("show"), 2600);
}

function setConnection(ok: boolean): void {
  el.connection.textContent = ok ? "本地 HTTP 已连接" : "连接断开";
  el.connection.style.color = ok ? "#659447" : "#b94040";
}

async function openFile(path: string): Promise<void> {
  if (view === null) return;
  const snapshot = selectedSnapshot();
  const snapshotId = snapshot?.snapshot_id ?? view.current;
  el.readerPath.textContent = `${path} · ${short(snapshotId, 10)}`;
  el.readerBody.textContent = "读取中…";
  el.readerEdit.hidden = true;
  readerFile = null;
  el.reader.hidden = false;
  try {
    const text = await api.file(snapshotId, path);
    el.readerBody.textContent = text;
    if (snapshotId === view.current && !text.includes("\u0000")) {
      readerFile = { snapshot: snapshotId, path, text };
      el.readerEdit.hidden = false;
    }
  } catch (error) {
    el.readerBody.textContent =
      error instanceof ApiError
        ? `${error.status} ${error.code}\n${error.message}`
        : "读取失败：服务不可达";
  }
}

async function readOrEmpty(
  snapshot: string | null,
  path: string,
): Promise<string | null> {
  if (snapshot === null) return null;
  try {
    return await api.file(snapshot, path);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return null;
    throw error;
  }
}

async function openDiff(path: string, kind: string | undefined): Promise<void> {
  const snapshot = selectedSnapshot();
  if (snapshot === null) return;
  const beforeSnapshot = kind === "added" ? null : snapshot.parent;
  const afterSnapshot = kind === "removed" ? null : snapshot.snapshot_id;
  el.readerPath.textContent = `${path} · 差异`;
  el.readerBody.textContent = "读取中…";
  el.readerEdit.hidden = true;
  readerFile = null;
  el.reader.hidden = false;
  try {
    const [before, after] = await Promise.all([
      readOrEmpty(beforeSnapshot, path),
      readOrEmpty(afterSnapshot, path),
    ]);
    if (before === null && after === null) {
      el.readerBody.textContent = "两个快照里都没有这个文件。";
      return;
    }
    const lines = lineDiff(before ?? "", after ?? "");
    el.readerBody.innerHTML = lines
      .map((line) => {
        const sign = line.kind === "add" ? "+" : line.kind === "del" ? "-" : " ";
        return `<div class="diff-line ${line.kind}"><span class="diff-sign">${sign}</span><span class="diff-text">${esc(line.text) || " "}</span></div>`;
      })
      .join("");
  } catch (error) {
    el.readerBody.textContent =
      error instanceof ApiError
        ? `${error.status} ${error.code}\n${error.message}`
        : "读取失败：服务不可达";
  }
}

function closeReader(): void {
  el.reader.hidden = true;
  el.readerBody.textContent = "";
  el.readerEdit.hidden = true;
  readerFile = null;
}

async function openExecution(executionId: string): Promise<void> {
  el.readerPath.textContent = `execution · ${executionId}`;
  el.readerBody.textContent = "读取中…";
  el.readerEdit.hidden = true;
  readerFile = null;
  el.reader.hidden = false;
  try {
    const execution = await api.execution(executionId);
    el.readerBody.textContent = JSON.stringify(execution, null, 2);
  } catch (error) {
    el.readerBody.textContent =
      error instanceof ApiError
        ? `${error.status} ${error.code}\n${error.message}`
        : "读取失败：服务不可达";
  }
}

function renderTasks(): void {
  if (view === null) return;
  const tasks = view.tasks;
  if (!tasks.some((item) => item.task_id === taskId)) {
    taskId = tasks.length > 0 ? tasks[tasks.length - 1].task_id : null;
  }
  el.taskSelect.innerHTML =
    tasks.length === 0
      ? '<option value="">无任务</option>'
      : tasks
          .map((task) => {
            const mark =
              task.status === "failed"
                ? "✗"
                : task.status === "hangup"
                  ? "⏸"
                  : task.status === "succeeded"
                    ? "✓"
                    : "○";
            return `<option value="${esc(task.task_id)}">${mark} ${esc(short(task.name, 22))}</option>`;
          })
          .join("");
  el.taskSelect.value = taskId ?? "";
}

function renderExecutions(): void {
  if (view === null) return;
  const rows = view.executions
    .filter((item) => item.task_id === taskId)
    .slice(-6)
    .reverse();
  el.execCount.textContent = String(rows.length);
  el.execList.innerHTML =
    rows.length === 0
      ? '<div class="mini"><span>还没有执行</span></div>'
      : rows
          .map(
            (item) =>
              `<div class="mini exec ${esc(item.status)}"><b>${esc(item.capability)} ${esc(item.target)}</b><span>${esc(item.status)} · ${esc(item.refusal === "none" ? item.detail : item.refusal)}</span></div>`,
          )
          .join("");
}

async function loadTaskDetail(): Promise<void> {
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
      toast(`读取任务失败：${error.code}`);
    }
  }
  if (tab === "tasks") renderAll();
}

async function createTask(name: string): Promise<void> {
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
    toast(`任务：${task.name}`);
  } catch (error) {
    toast(
      error instanceof ApiError
        ? `建任务失败：${error.code}`
        : "建任务失败：服务不可达",
    );
  }
}

function renderAll(): void {
  if (view === null) return;
  const snapshot = selectedSnapshot();
  el.list.innerHTML = renderSnapshots(view, selected);
  el.count.textContent = String(view.snapshots.length);
  el.pendingBadge.textContent = String(view.pending.length);
  el.pendingCount.textContent = `${view.pending.length} 个待办`;
  el.workspace.textContent = view.paths.join(", ") || "工作区";
  renderTasks();
  renderExecutions();

  if (tab === "tasks") {
    const open = view.tasks.filter((item) => item.status === "open").length;
    const failed = view.tasks.filter((item) => item.status === "failed").length;
    const hangup = view.tasks.filter((item) => item.status === "hangup").length;
    el.title.textContent = "任务";
    el.kicker.textContent = "TASK INDEX";
    el.chips.innerHTML = [
      `<span class="chip">全部 <b>${view.tasks.length}</b></span>`,
      `<span class="chip">进行中 <b>${open}</b></span>`,
      `<span class="chip">失败 <b>${failed}</b></span>`,
      `<span class="chip">挂起 <b>${hangup}</b></span>`,
    ].join("");
    el.content.innerHTML = renderTasksTab(
      view,
      taskId,
      taskDetailFor === taskId ? taskDetail : null,
    );
  } else if (snapshot !== null) {
    el.title.textContent = `#${snapshot.ordinal} · ${short(snapshot.snapshot_id, 12)}`;
    el.kicker.textContent =
      snapshot.snapshot_id === view.current
        ? "CURRENT SNAPSHOT"
        : "HISTORICAL SNAPSHOT";
    el.chips.innerHTML = [
      snapshot.snapshot_id === view.current
        ? '<span class="chip"><b>当前</b></span>'
        : "",
      `<span class="chip">父 <b>${esc(short(snapshot.parent ?? "—", 10))}</b></span>`,
      `<span class="chip">文件 <b>${snapshot.paths.length}</b></span>`,
      `<span class="chip">变化 <b>${snapshot.changes.length}</b></span>`,
    ]
      .filter(Boolean)
      .join("");
    el.content.innerHTML = renderContent(view, snapshot, tab);
  } else {
    el.title.textContent = "没有快照";
    el.chips.innerHTML = "";
    el.content.innerHTML = '<div class="empty">还没有状态。</div>';
  }

  const current =
    view.snapshots.find((item) => item.snapshot_id === view?.current) ?? null;
  el.currentShort.textContent = current ? short(current.snapshot_id, 10) : "—";
  el.currentId.textContent = view.current;
  el.currentOrdinal.textContent = current ? String(current.ordinal) : "—";
  el.currentParent.textContent = current?.parent
    ? short(current.parent, 10)
    : "—";
  el.currentFiles.textContent = current ? String(current.paths.length) : "—";

  const context = renderContext(view, snapshot);
  el.paths.innerHTML = context.paths;
  el.pendingList.innerHTML = context.pending;
  el.factList.innerHTML = context.facts;

  document.querySelectorAll<HTMLButtonElement>(".tab").forEach((button) => {
    button.classList.toggle("active", button.dataset.tab === tab);
  });
}

async function load(): Promise<void> {
  try {
    view = await api.view(80);
    if (
      selected === null ||
      !view.snapshots.some((item) => item.snapshot_id === selected)
    ) {
      selected = view.current;
    }
    setConnection(true);
    renderAll();
  } catch (error) {
    setConnection(false);
    if (error instanceof ApiError) {
      toast(`读取失败：${error.code}`);
    }
  }
}

function expectedBlob(path: string): string | null {
  if (view === null) return null;
  const current = view.snapshots.find(
    (item) => item.snapshot_id === view?.current,
  );
  return current?.versions.find((item) => item.path === path)?.blob ?? null;
}

function buildInstruction(target: string, data: string): Instruction | null {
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
    task_id: taskId,
  };
}

function showFeedback(result: InstructionResult): void {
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

async function send(instruction: Instruction): Promise<void> {
  if (busy) return;
  busy = true;
  el.write.disabled = true;
  el.status.textContent = "提交中…";
  try {
    const result = await api.submit(instruction);
    lastInstruction = instruction;
    el.status.textContent =
      result.status === "ok"
        ? `ok · ${short(result.snapshot, 8)}`
        : `${result.status} · ${result.refusal}`;
    if (result.status === "ok") {
      toast(`写入成功 · ${short(result.snapshot, 10)}`);
      el.feedback.hidden = true;
      el.payload.value = "";
      selected = result.snapshot;
      await load();
    } else {
      showFeedback(result);
      await load();
    }
    if (tab === "tasks") void loadTaskDetail();
  } catch (error) {
    if (error instanceof ApiError) {
      toast(`${error.status} ${error.code}: ${error.message}`);
      el.status.textContent = `${error.status} ${error.code}`;
    } else {
      toast("提交失败：服务不可达");
    }
  } finally {
    busy = false;
    el.write.disabled = false;
  }
}

async function retrySubmit(): Promise<void> {
  if (lastInstruction === null || view === null) return;
  const base = lastInstruction;
  const retry: Instruction = {
    ...base,
    snapshot: view.current,
    expected_blob: expectedBlob(base.target),
    idempotency_key: null,
  };
  await send(retry);
}

async function checkpoint(): Promise<void> {
  el.checkpoint.disabled = true;
  try {
    const result = await api.checkpoint("web");
    toast(
      result.commit
        ? `checkpoint ${short(result.commit, 10)}`
        : "没有新快照可提交",
    );
  } catch (error) {
    if (error instanceof ApiError) {
      toast(`checkpoint 失败：${error.code}`);
    }
  } finally {
    el.checkpoint.disabled = false;
  }
}

async function forkSnapshot(): Promise<void> {
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    toast("先选一个快照");
    return;
  }
  el.fork.disabled = true;
  try {
    const result = await api.fork(snapshot.snapshot_id);
    toast(`fork → forks/${result.name}`);
  } catch (error) {
    toast(
      error instanceof ApiError
        ? `fork 失败：${error.code}`
        : "fork 失败：服务不可达",
    );
  } finally {
    el.fork.disabled = false;
  }
}

el.list.addEventListener("click", (event) => {
  const button = (event.target as HTMLElement).closest<HTMLButtonElement>(
    "[data-snapshot]",
  );
  if (button === null) return;
  selected = button.dataset.snapshot ?? null;
  renderAll();
});

document.querySelectorAll<HTMLButtonElement>(".tab").forEach((button) => {
  button.addEventListener("click", () => {
    tab = (button.dataset.tab as Tab) ?? "overview";
    renderAll();
    if (tab === "tasks") void loadTaskDetail();
  });
});

el.write.addEventListener("click", () => {
  if (taskId === null) {
    toast("先新建任务");
    el.taskName.hidden = false;
    el.taskName.focus();
    return;
  }
  const target = el.target.value.trim();
  if (target === "") {
    toast("先填路径");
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
  const task = (event.target as HTMLElement).closest<HTMLButtonElement>(
    "[data-task]",
  );
  if (task !== null) {
    taskId = task.dataset.task ?? null;
    el.taskSelect.value = taskId ?? "";
    renderAll();
    void loadTaskDetail();
    return;
  }
  const execution = (event.target as HTMLElement).closest<HTMLButtonElement>(
    "[data-exec]",
  );
  if (execution !== null) {
    const id = execution.dataset.exec;
    if (id) void openExecution(id);
    return;
  }
  const diff = (event.target as HTMLElement).closest<HTMLButtonElement>(
    "[data-diff]",
  );
  if (diff !== null) {
    const path = diff.dataset.diff;
    if (path) void openDiff(path, diff.dataset.kind);
    return;
  }
  const button = (event.target as HTMLElement).closest<HTMLButtonElement>(
    "[data-file]",
  );
  if (button === null) return;
  const path = button.dataset.file;
  if (path) void openFile(path);
});

el.readerClose.addEventListener("click", closeReader);
el.readerEdit.addEventListener("click", () => {
  if (readerFile === null || view === null) return;
  if (readerFile.snapshot !== view.current) {
    toast("只能编辑当前快照里的文件");
    return;
  }
  el.target.value = readerFile.path;
  el.payload.value = readerFile.text;
  const path = readerFile.path;
  closeReader();
  el.payload.focus();
  toast(`已载入编辑器：${path}`);
});
el.reader.addEventListener("click", (event) => {
  if (event.target === el.reader) closeReader();
});
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !el.reader.hidden) closeReader();
});

el.taskSelect.addEventListener("change", () => {
  taskId = el.taskSelect.value || null;
  renderExecutions();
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
}, 2000);

void load();
