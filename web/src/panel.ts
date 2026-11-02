/**
 * 只读面板：**把 `ViewState` 的一帧铺到 DOM 上，不发任何请求。**
 *
 * 这里没有 fetch、没有重试、没有状态机；它只回答"这一帧长什么样"。
 * 交互（点快照、提交、读文件）都在 `main.ts` 里，因为那些要改状态。
 */

import {
  esc,
  renderContent,
  renderContext,
  renderSnapshots,
  renderTasksTab,
  short,
  type Tab,
} from "./render.js";
import type { TaskDetail, ViewState } from "./types.js";

/** 这些是 `index.html` 里写死的节点；漏一个就是启动期的 `null`。 */
export const el = {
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

export function toast(message: string): void {
  el.toast.textContent = message;
  el.toast.classList.add("show");
  window.setTimeout(() => el.toast.classList.remove("show"), 2600);
}

export function setConnection(ok: boolean): void {
  el.connection.textContent = ok ? "Local HTTP connected" : "Disconnected";
  el.connection.style.color = ok ? "#659447" : "#b94040";
}

/** 右侧阅读器：**内容由调用方给**，这里只负责开关与摆位。 */
export function showReader(title: string): void {
  el.readerPath.textContent = title;
  el.readerBody.textContent = "Reading…";
  el.readerEdit.hidden = true;
  el.reader.hidden = false;
}

export function fillReader(body: string, html = false): void {
  if (html) el.readerBody.innerHTML = body;
  else el.readerBody.textContent = body;
}

export function allowEditInReader(allow: boolean): void {
  el.readerEdit.hidden = !allow;
}

export function closeReader(): void {
  el.reader.hidden = true;
  el.readerBody.textContent = "";
  el.readerEdit.hidden = true;
}

/** 任务下拉框。**返回修正后的当前任务**（原来的任务没了就落到最后一个）。 */
export function renderTasks(view: ViewState, taskId: string | null): string | null {
  const tasks = view.tasks;
  const kept = tasks.some((item) => item.task_id === taskId)
    ? taskId
    : tasks.length > 0
      ? tasks[tasks.length - 1].task_id
      : null;
  el.taskSelect.innerHTML =
    tasks.length === 0
      ? '<option value="">No tasks</option>'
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
  el.taskSelect.value = kept ?? "";
  return kept;
}

export function renderExecutions(view: ViewState, taskId: string | null): void {
  const rows = view.executions
    .filter((item) => item.task_id === taskId)
    .slice(-6)
    .reverse();
  el.execCount.textContent = String(rows.length);
  el.execList.innerHTML =
    rows.length === 0
      ? '<div class="mini"><span>No executions yet</span></div>'
      : rows
          .map(
            (item) =>
              `<div class="mini exec ${esc(item.status)}"><b>${esc(item.capability)} ${esc(item.target)}</b><span>${esc(item.status)} · ${esc(item.refusal === "none" ? item.detail : item.refusal)}</span></div>`,
          )
          .join("");
}

export interface PanelState {
  view: ViewState;
  selected: string | null;
  taskId: string | null;
  tab: Tab;
  /** 任务页的明细。**只在这一页被读**，别的时候是 `null`。 */
  detail?: TaskDetail | null;
}

/** 把一帧铺满整页。**纯 DOM 写入**，不读网络、不改任何状态。 */
export function renderPanel(state: PanelState): void {
  const { view, tab } = state;
  const snapshot =
    view.snapshots.find((item) => item.snapshot_id === state.selected) ?? null;
  el.list.innerHTML = renderSnapshots(view, state.selected);
  el.count.textContent = String(view.snapshots.length);
  el.pendingBadge.textContent = String(view.pending.length);
  el.pendingCount.textContent = `${view.pending.length} pending`;
  el.workspace.textContent = view.paths.join(", ") || "Workspace";

  if (tab === "tasks") {
    const open = view.tasks.filter((item) => item.status === "open").length;
    const failed = view.tasks.filter((item) => item.status === "failed").length;
    const hangup = view.tasks.filter((item) => item.status === "hangup").length;
    el.title.textContent = "Tasks";
    el.kicker.textContent = "TASK INDEX";
    el.chips.innerHTML = [
      `<span class="chip">All <b>${view.tasks.length}</b></span>`,
      `<span class="chip">Open <b>${open}</b></span>`,
      `<span class="chip">Failed <b>${failed}</b></span>`,
      `<span class="chip">Hangup <b>${hangup}</b></span>`,
    ].join("");
    el.content.innerHTML = renderTasksTab(view, state.taskId, state.detail ?? null);
  } else if (snapshot !== null) {
    el.title.textContent = `#${snapshot.ordinal} · ${short(snapshot.snapshot_id, 12)}`;
    el.kicker.textContent =
      snapshot.snapshot_id === view.current
        ? "CURRENT SNAPSHOT"
        : "HISTORICAL SNAPSHOT";
    el.chips.innerHTML = [
      snapshot.snapshot_id === view.current
        ? '<span class="chip"><b>Current</b></span>'
        : "",
      `<span class="chip">Parent <b>${esc(short(snapshot.parent ?? "—", 10))}</b></span>`,
      `<span class="chip">Files <b>${snapshot.paths.length}</b></span>`,
      `<span class="chip">Changes <b>${snapshot.changes.length}</b></span>`,
    ]
      .filter(Boolean)
      .join("");
    el.content.innerHTML = renderContent(view, snapshot, tab);
  } else {
    el.title.textContent = "No snapshots";
    el.chips.innerHTML = "";
    el.content.innerHTML = '<div class="empty">No state yet.</div>';
  }

  const current =
    view.snapshots.find((item) => item.snapshot_id === view.current) ?? null;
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

/** 反馈条。**返回它有没有被显示**，调用方据此决定要不要挂重试按钮。 */
export function showFeedback(html: string): boolean {
  if (!html) {
    el.feedback.hidden = true;
    return false;
  }
  el.feedback.innerHTML = html;
  el.feedback.hidden = false;
  return true;
}
