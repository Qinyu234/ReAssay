import { Api, ApiError } from "./api.js";
import { buildCommand } from "./command.js";
import { lineDiff } from "./diff.js";
import {
  allowEditInReader,
  closeReader,
  el,
  fillReader,
  renderExecutions,
  renderPanel,
  renderTasks,
  setConnection,
  showFeedback,
  showReader,
  toast,
} from "./panel.js";
import { esc, renderFeedback, short, type Tab } from "./render.js";
import type { CommandRequest, ViewState } from "./types.js";

const api = new Api();

/**
 * 指令的主体。**本轮是内部简化**：没有登录，前端只声明"我是谁"；
 * 鉴权与授权是另一套机制（实时矩阵），不在这个字段里做。
 */
const USER_ID = "human:web";

let view: ViewState | null = null;
let selected: string | null = null;
let taskId: string | null = null;
let taskDetail: import("./types.js").TaskDetail | null = null;
let taskDetailFor: string | null = null;
let readerFile: { snapshot: string; path: string; text: string } | null = null;
let tab: Tab = "overview";
/** 最近一次提交的**指令文本**：重试就是把同一段文本再送一次。 */
let lastCommand: string | null = null;
let busy = false;

function selectedSnapshot() {
  if (view === null) return null;
  return (
    view.snapshots.find((item) => item.snapshot_id === selected) ?? null
  );
}

function readerError(error: unknown, fallback: string): string {
  return error instanceof ApiError
    ? `${error.status} ${error.code}\n${error.message}`
    : fallback;
}

async function openFile(path: string): Promise<void> {
  if (view === null) return;
  const snapshot = selectedSnapshot();
  const snapshotId = snapshot?.snapshot_id ?? view.current;
  showReader(`${path} · ${short(snapshotId, 10)}`);
  readerFile = null;
  try {
    const text = await api.file(snapshotId, path);
    fillReader(text);
    if (snapshotId === view.current && !text.includes("\u0000")) {
      readerFile = { snapshot: snapshotId, path, text };
      allowEditInReader(true);
    }
  } catch (error) {
    fillReader(readerError(error, "Read failed: service unreachable"));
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
  showReader(`${path} · diff`);
  readerFile = null;
  try {
    const [before, after] = await Promise.all([
      readOrEmpty(beforeSnapshot, path),
      readOrEmpty(afterSnapshot, path),
    ]);
    if (before === null && after === null) {
      fillReader("File not present in either snapshot.");
      return;
    }
    const lines = lineDiff(before ?? "", after ?? "");
    fillReader(
      lines
        .map((line) => {
          const sign =
            line.kind === "add" ? "+" : line.kind === "del" ? "-" : " ";
          return `<div class="diff-line ${line.kind}"><span class="diff-sign">${sign}</span><span class="diff-text">${esc(line.text) || " "}</span></div>`;
        })
        .join(""),
      true,
    );
  } catch (error) {
    fillReader(readerError(error, "Read failed: service unreachable"));
  }
}

function closeReaderView(): void {
  closeReader();
  readerFile = null;
}

async function openExecution(executionId: string): Promise<void> {
  showReader(`execution · ${executionId}`);
  readerFile = null;
  try {
    fillReader(JSON.stringify(await api.execution(executionId), null, 2));
  } catch (error) {
    fillReader(readerError(error, "Read failed: service unreachable"));
  }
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
      toast(`Failed to load task: ${error.code}`);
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
    toast(`Task: ${task.name}`);
  } catch (error) {
    toast(
      error instanceof ApiError
        ? `Failed to create task: ${error.code}`
        : "Failed to create task: service unreachable",
    );
  }
}

function renderAll(): void {
  if (view === null) return;
  taskId = renderTasks(view, taskId);
  renderExecutions(view, taskId);
  renderPanel({
    view,
    selected,
    taskId,
    tab,
    detail: taskDetailFor === taskId ? taskDetail : null,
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
      toast(`Read failed: ${error.code}`);
    }
  }
}

function commandRequest(command: string): CommandRequest {
  const order: CommandRequest = { user_id: USER_ID, command };
  if (taskId !== null) order.task_id = taskId;
  return order;
}

function showResultFeedback(html: string): void {
  if (!showFeedback(html)) return;
  document.getElementById("retry")?.addEventListener("click", () => {
    void retrySubmit();
  });
  document.getElementById("dismiss")?.addEventListener("click", () => {
    el.feedback.hidden = true;
  });
}

async function send(command: string): Promise<void> {
  if (busy) return;
  busy = true;
  el.write.disabled = true;
  el.status.textContent = "Submitting…";
  try {
    const result = await api.submit(commandRequest(command));
    lastCommand = command;
    el.status.textContent =
      result.status === "ok"
        ? `ok · ${short(result.snapshot, 8)}`
        : `${result.status} · ${result.refusal}`;
    if (result.status === "ok") {
      toast(`Write ok · ${short(result.snapshot, 10)}`);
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

/** 重试 = **把同一段指令文本再送一次**；基线由后端重新取。 */
async function retrySubmit(): Promise<void> {
  if (lastCommand === null) return;
  await send(lastCommand);
}

async function checkpoint(): Promise<void> {
  el.checkpoint.disabled = true;
  try {
    const result = await api.checkpoint("web");
    toast(
      result.commit
        ? `checkpoint ${short(result.commit, 10)}`
        : "No new snapshot to commit",
    );
  } catch (error) {
    if (error instanceof ApiError) {
      toast(`checkpoint failed: ${error.code}`);
    }
  } finally {
    el.checkpoint.disabled = false;
  }
}

async function forkSnapshot(): Promise<void> {
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    toast("Select a snapshot first");
    return;
  }
  el.fork.disabled = true;
  try {
    const result = await api.fork(snapshot.snapshot_id);
    toast(`fork → forks/${result.name}`);
  } catch (error) {
    toast(
      error instanceof ApiError
        ? `fork failed: ${error.code}`
        : "fork failed: service unreachable",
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
  let command: string;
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
  renderExecutions(view!, taskId);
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
