import type {
  ChangeRow,
  ExecutionRow,
  FactRow,
  InstructionResult,
  PendingRow,
  SnapshotRow,
  TaskDetail,
  TaskRow,
  ViewState,
} from "./types.js";

export type Tab = "overview" | "diff" | "facts" | "pending" | "tasks";

export function esc(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

export function short(value: string, length = 10): string {
  return value.slice(0, length);
}

export function factText(payload: string): string {
  try {
    const parsed = JSON.parse(payload) as Record<string, unknown>;
    for (const key of ["reported", "detail", "error", "target", "note"]) {
      const value = parsed[key];
      if (typeof value === "string" && value.trim() !== "") return value;
    }
    return payload;
  } catch {
    return payload;
  }
}

const MARKS: Record<string, string> = {
  open: "○",
  succeeded: "✓",
  failed: "✗",
  hangup: "⏸",
};

export function statusMark(status: string): string {
  return MARKS[status] ?? "○";
}

export function timeText(at: number): string {
  const date = new Date(at * 1000);
  if (Number.isNaN(date.getTime())) return "—";
  return date.toLocaleString("zh-CN", { hour12: false });
}

function taskRow(task: TaskRow, active: string | null): string {
  const selected = task.task_id === active ? " selected" : "";
  return `<button class="row task${selected}" data-task="${esc(task.task_id)}">
    <span class="kind ${esc(task.status)}">${statusMark(task.status)}</span>
    <span class="path">${esc(task.name)}</span>
    <span class="blob">${task.executions} 执行 · ${esc(task.status)} · ${esc(timeText(task.created_at))}</span>
  </button>`;
}

function executionRow(row: ExecutionRow): string {
  const extra =
    row.refusal !== "none" && row.refusal !== ""
      ? `${row.status} · ${row.refusal}`
      : row.status;
  return `<button class="row exec" data-exec="${esc(row.execution_id)}" title="${esc(row.detail)}">
    <span class="kind ${esc(row.status)}">${statusMark(row.status)}</span>
    <span class="path">${esc(row.capability)} ${esc(row.target)}</span>
    <span class="blob">${esc(extra)} · ${esc(timeText(row.at))} · 详情</span>
  </button>`;
}

export function renderTasksTab(
  view: ViewState,
  active: string | null,
  detail: TaskDetail | null,
): string {
  if (view.tasks.length === 0) {
    return empty("还没有任务。在顶部 ＋ 新建一个，写入会自动挂到它下面。");
  }
  const list = view.tasks.map((task) => taskRow(task, active)).join("");
  const current =
    detail !== null && detail.task.task_id === active ? detail : null;
  const executions =
    current === null
      ? active === null
        ? empty("选一个任务查看执行。")
        : '<div class="empty">读取执行记录…</div>'
      : current.executions.length === 0
        ? empty("这个任务还没有执行。")
        : `<div class="rows">${current.executions
            .slice()
            .reverse()
            .map(executionRow)
            .join("")}</div>`;
  const heading =
    current === null
      ? "执行"
      : `执行 · <span class="task-title">${esc(current.task.name)}</span>（${current.task.executions}）`;
  return `<div class="section-title">任务（${view.tasks.length}）</div>
    <div class="rows">${list}</div>
    <div class="section-title" style="margin-top:18px">${heading}</div>${executions}`;
}

function changeRow(change: ChangeRow): string {
  const before = change.before_blob ? short(change.before_blob, 8) : "—";
  const after = change.after_blob ? short(change.after_blob, 8) : "—";
  return `<button class="row change" data-diff="${esc(change.path)}" data-kind="${esc(change.kind)}">
    <span class="kind ${esc(change.kind)}">${esc(change.kind)}</span>
    <span class="path">${esc(change.path)}</span>
    <span class="blob">${esc(before)} → ${esc(after)} · 对比</span>
  </button>`;
}

function empty(text: string): string {
  return `<div class="empty">${esc(text)}</div>`;
}

export function renderSnapshots(view: ViewState, selected: string | null): string {
  return view.snapshots
    .slice()
    .reverse()
    .map((snapshot) => {
      const current =
        snapshot.snapshot_id === view.current
          ? '<span class="tag current">当前</span>'
          : "";
      const classes = [
        "snapshot",
        snapshot.snapshot_id === selected ? "selected" : "",
      ]
        .filter(Boolean)
        .join(" ");
      return `<button class="${classes}" data-snapshot="${esc(snapshot.snapshot_id)}">
        <div class="snapshot-top">
          <span class="snapshot-ord">${snapshot.ordinal}</span>
          <span class="snapshot-id">${esc(short(snapshot.snapshot_id, 12))}</span>
          ${current}
        </div>
        <div class="snapshot-meta">
          <span>${snapshot.changes.length} 处变化</span>
          <span>${snapshot.paths.length} 个文件</span>
        </div>
      </button>`;
    })
    .join("");
}

export function renderContent(
  view: ViewState,
  snapshot: SnapshotRow | null,
  tab: Tab,
): string {
  if (snapshot === null) return empty("还没有快照。");
  if (tab === "diff") {
    if (snapshot.changes.length === 0) return empty("这个快照没有变化。");
    return `<div class="section-title">与父快照比较</div><div class="rows">${snapshot.changes
      .map(changeRow)
      .join("")}</div>`;
  }
  if (tab === "facts") {
    if (view.facts.length === 0) return empty("还没有事实。");
    return `<div class="section-title">最近事实 · 追加式</div><div class="rows">${view.facts
      .slice()
      .reverse()
      .map(
        (fact: FactRow) => `<div class="row">
          <span class="kind">${esc(fact.kind)}</span>
          <span class="path">${esc(factText(fact.payload))}</span>
          <span class="blob">${esc(fact.subject)} · #${fact.seq}</span>
        </div>`,
      )
      .join("")}</div>`;
  }
  if (tab === "pending") {
    if (view.pending.length === 0) return empty("没有等待收敛的动作。");
    return `<div class="section-title">未收敛动作</div><div class="rows">${view.pending
      .map(
        (action: PendingRow) => `<div class="row">
          <span class="kind">${esc(action.state)}</span>
          <span class="path">${esc(action.capability)} ${esc(action.target)}</span>
          <span class="blob">${esc(short(action.action_id, 12))}</span>
        </div>`,
      )
      .join("")}</div>`;
  }
  const files = snapshot.versions
    .map(
      (version) => `<button class="row file" data-file="${esc(version.path)}">
        <span class="kind">${esc(short(version.blob, 8))}</span>
        <span class="path">${esc(version.path)}</span>
        <span class="blob">查看</span>
      </button>`,
    )
    .join("");
  const changes =
    snapshot.changes.length === 0
      ? empty("这个快照没有变化。")
      : `<div class="rows">${snapshot.changes.map(changeRow).join("")}</div>`;
  return `<div class="section-title">文件（${snapshot.paths.length}）</div>${
    files ? `<div class="rows">${files}</div>` : empty("空快照")
  }<div class="section-title" style="margin-top:18px">本快照变化</div>${changes}`;
}

export function renderContext(view: ViewState, snapshot: SnapshotRow | null): {
  paths: string;
  pending: string;
  facts: string;
} {
  const paths = view.paths.length
    ? view.paths.map((path) => `<div>${esc(path)}</div>`).join("")
    : "<div>—</div>";
  const pending = view.pending.length
    ? view.pending
        .slice(0, 4)
        .map(
          (action) =>
            `<div class="mini"><b>${esc(action.capability)} ${esc(action.target)}</b><span>${esc(action.action_id)}</span></div>`,
        )
        .join("")
    : '<div class="mini"><span>没有待办</span></div>';
  const facts = view.facts.length
    ? view.facts
        .slice(-4)
        .reverse()
        .map(
          (fact) =>
            `<div class="mini"><b>${esc(fact.kind)}</b><span>${esc(factText(fact.payload))}</span></div>`,
        )
        .join("")
    : '<div class="mini"><span>还没有事实</span></div>';
  return { paths, pending, facts };
}

export function renderFeedback(result: InstructionResult): string {
  const feedback = result.feedback;
  if (result.status === "ok") return "";
  const detail = esc(result.detail);
  // **`reason` 比 `refusal` 具体**：`refusal` 说"没被允许"（unauthorized /
  // invalid_request），`reason` 说"是哪一条规矩挡下的"（path_not_found …）。
  // 两个都显示，人才分得清"该去要授权"还是"该改指令"（06 §1）。
  const why =
    result.reason === null || result.reason === ""
      ? esc(result.refusal)
      : `${esc(result.refusal)} · ${esc(result.reason)}`;
  if (feedback === null) {
    return `<b>${esc(result.status)} · ${why}</b><div>${detail}</div>`;
  }
  const base = esc(short(feedback.base_snapshot));
  const current = esc(short(feedback.current_snapshot));
  const actual = feedback.actual_blob
    ? esc(short(feedback.actual_blob, 10))
    : "—";
  const actions = feedback.retryable
    ? '<div class="actions"><button id="retry">基于当前快照重试</button><button id="dismiss">知道了</button></div>'
    : "";
  return `<b>${esc(feedback.kind)} · ${detail}</b>
    <div>基线 ${base} → 当前 ${current}；当前内容 ${actual}</div>
    ${actions}`;
}
