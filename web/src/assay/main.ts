/**
 * Assay — surveillance-style replay over the kernel's real snapshot chain.
 *
 * The axis is the **snapshot sequence**, not an execution log (§1.3): a refused
 * instruction leaves a fact and an execution, but usually no snapshot, so
 * executions are evidence pinned to a step and never the timeline itself.
 *
 * Three columns, every one of them reading a real endpoint:
 *
 *   left    task set      /v1/view.tasks          (search + pick a task)
 *           dimensions    /v1/tools, /v1/view, /v1/grants  (read-only highlights)
 *           policy        /v1/grants               (read-only; edit in /authority)
 *   center  step header   selected snapshot: ordinal, at, snapshot id, parent
 *           changed paths selected snapshot.changes; click one to read the real
 *                         before/after text from /v1/snapshots/{id}/files/{path}
 *                         and render a line diff with ../diff.ts
 *           scrubber      /v1/view.snapshots; ◀ ▶ ⏯, range, step strip
 *   right   evidence      view.facts (at ≤ step, last 8) + view.executions at step
 *           approvals     /v1/approvals?state=pending — **待我决定**: approve / deny
 *                         with a comment right here; /authority stays the full face
 *           eval          derived execution counts only; no eval runs exist
 *
 * The one thing on this page that writes is the approvals inbox, and it writes
 * through the same `POST /v1/approvals/<id>/decide` the Access face uses. The
 * kernel still refuses a decision from a non-`human:` subject and still refuses
 * self-review; the panel only hides the buttons it knows would be refused.
 */

import { Api, ApiError } from "../api.js";
import { esc, faceNav, inboxMarkup, isDestructive, remaining } from "../chrome.js";
import { ALL_TIME, mountPicker, type PickerHandle, type TimeRange } from "../picker.js";
import { lineDiff } from "../diff.js";
import type { DiffLine } from "../diff.js";
import type {
  ApprovalRow,
  ChangeRow,
  ExecutionRow,
  ExperimentRequest,
  ExperimentResult,
  FactRow,
  GrantRow,
  Me,
  RepoEntry,
  RepoSelectResult,
  RollbackForkResult,
  SnapshotRow,  TaskRow,
  ToolRow,
  VariantRow,
  ViewState,
} from "../types.js";

/** `GET /v1/view` also carries the kernel's tick pointer (`rows.py`). */
interface TickRow {
  tick: number;
  phase: string;
  beat: number;
  snapshot: string;
  started_at: number;
  landed_at: number | null;
  trigger: string | null;
  wall_ms: number | null;
  logical: number | null;
  tick_id: string | null;
  instructions: string[];
}

type ViewWithTick = ViewState & { tick: TickRow | null };

type RowKind = "same" | "add" | "del" | "gap";

interface DiffRow {
  kind: RowKind;
  text: string;
  oldNo: number | null;
  newNo: number | null;
}

interface DiffReady {
  state: "ready";
  rows: DiffRow[];
  adds: number;
  dels: number;
  hidden: number;
  beforeMissing: boolean;
  afterMissing: boolean;
}

interface DiffLoading {
  state: "loading";
}

interface DiffFailed {
  state: "error";
  message: string;
}

type DiffState = DiffReady | DiffLoading | DiffFailed;

const api = new Api();
const root = document.querySelector<HTMLElement>("#root");
if (root === null) throw new Error("root missing");

/** Same token the shared `Api` reads; only needed for the `/v1/health` probe. */
const token =
  document.querySelector<HTMLMetaElement>('meta[name="reassay-token"]')
    ?.content ?? "";

const PLAY_MS = 600;
/** An execution whose snapshot is not on the timeline is shown near this step. */
const NEAR_SECONDS = 60;
const MAX_FACTS = 8;
const DIFF_CONTEXT = 3;
const MAX_DIFF_ROWS = 500;
const FACT_KINDS = new Set([
  "observation",
  "execution",
  "failure",
  "authorization",
  "denial",
  "verification",
]);

let snapshots: SnapshotRow[] = [];
let facts: FactRow[] = [];
let executions: ExecutionRow[] = [];
let tasks: TaskRow[] = [];
let paths: string[] = [];
let tools: ToolRow[] = [];
let grants: GrantRow[] = [];
let approvals: ApprovalRow[] = [];
/** `null` while loading, then true/false — panels must not claim "none exist"
 *  just because a request failed. */
let toolsLoaded: boolean | null = null;
let grantsLoaded: boolean | null = null;
let approvalsLoaded: boolean | null = null;
let current = "";
let tick: TickRow | null = null;

// ------------------------------------------------------------ 待我决定
//
// **审批入口的第二个位置**（第一个仍是 `/authority`，那边一行没动）。
// 产品定位里"待我决定"是过渡期优先的工作模式：edit / brief / assay 是一等
// 操作，人在这里看着回放，被卡住的那条指令就该在这里能批掉，而不是换个页面。

/** 我是谁——服务端按令牌回答。`null` = 还没问到。 */
let me: Me | null = null;
/** 我自己的身份没取到（与"不是管理员"不同：那时不能说"你没权限"）。 */
let meFailed = false;
/** 每张单的备注草稿。**重画不能吞掉人正在打的字**（面板每次重画都会重建 DOM）。 */
const approvalDrafts = new Map<string, string>();
/** 正在提交的那张单（按钮转圈，防连点）。 */
let decidingId: string | null = null;
/** 上一次决定的回音——`approval_id` 留着，方便在列表里认出来。 */
let decisionNote = "";
/** 列表的"现在"。倒计时用它算；每次刷新取一次，不在每秒重算。 */
let approvalsAt = Date.now() / 1000;

/**
 * **实验面板的状态**。`null` = 还没跑过。
 *
 * 这是 `/assay` 右栏 "Eval" 从占位变成真东西的地方：它不再只是在数
 * execution，而是真的在选中的那一拍上跑一场实验，然后交回每条臂的**客观**
 * 统计与内容级差异。
 */
let experiment: ExperimentResult | null = null;
let experimentError = "";
let experimentBusy = false;
/** 用户选的基线条数（重复跑同一份输入，看它稳不稳）。 */
let experimentRuns = 1;
/** 用户自己写的一串指令（`fit` 数据集）。空 = 重放父线。 */
let experimentScript = "";
/** 选中的 task（粒度是 task，不是拍）。空集 = 不限。 */
const experimentTasks = new Set<string>();
/**
 * **能换什么**（`GET /v1/experiments/variants`）。
 *
 * 变体是一张写死的表，不是任意代码——HTTP 只收名字。面板把它列出来，
 * 顺带显示每个变体"换上之后什么会变"，而不是甩一串看不懂的名字给用户。
 * 空表 + `variantsLoaded === false` 表示"没问到"，不能当成"没有变体"。
 */
let variants: VariantRow[] = [];
let variantsLoaded: boolean | null = null;
/** 用户勾选的变体名。每条变体是**一条臂**，基线永远也会跑。 */
const experimentVariants = new Set<string>();

/** **选择带的状态**：选了哪个仓库、哪一段时间。它只影响取数，不改历史。 */
let picker: PickerHandle | null = null;
let currentRange: TimeRange = ALL_TIME;

/**
 * **回滚面板的状态**（三态：idle / running / done / failed）。
 *
 * 回滚在这个产品里**不是**把链改回旧内容——那是原地改写历史，违反 append-only
 * （`docs/00-product.md` §4 第 3 条）。它的意思是**从选中的那一拍 fork 一条新线**，
 * 旧历史一个字节不动。所以这个面板产出的是一份坐标（名字 + 路径 + 链头），
 * 不是"历史被改回去了"。
 *
 * `rollbackError` 非空 = 上一次请求**失败**，必须说出来；绝不能把失败画成
 * "还没有 fork"——那会用"空"冒充成功。
 */
let rollbackName = "";
let rollbackBusy = false;
let rollbackResult: RollbackForkResult | null = null;
let rollbackError = "";

/**
 * **实验起点**（CIEL 的 checkpoint，记作 χ_t）。
 *
 * 人类 2026-11-05："我的架构准确来说就是 CIEL 的 Checkpointed Paired
 * Intervention"——所以"回滚"不是孤立功能，它是**配对实验的第一步：选 checkpoint**。
 *
 * 默认跟着 `selectedSnapshot()` 走（点一拍 = 从这一拍开始），但 fork 出来的
 * 那条线可以**被实验面板接手**：点一下"use this fork as the experiment base"，
 * 起点就钉在 fork 的链头上。`null` = 跟着选中拍走。
 *
 * 只有 `snapshot_id` 会被交给 `/v1/experiments`：配对实验的两条臂本来就都
 * 从**同一个 checkpoint** 重新 fork（`experiments.run` 内部再做 `open_fork`），
 * 所以这里交接的是"起点"本身，不是那棵已经建好的树。
 */
let experimentBase: { snapshot_id: string; label: string } | null = null;

/**
 * 按时间段筛快照。**两端都含**（与 `moments()` 同一口径）。
 *
 * 没有 `at` 的老快照不参与筛选：它们在时间轴上不存在，猜一个位置会把
 * 区间选错。全时段（两端都 `null`）时原样返回——那时不该丢任何一条。
 */
function snapshotsInRange(rows: SnapshotRow[], range: TimeRange): SnapshotRow[] {
  if (range.since === null && range.until === null) return rows;
  const kept = rows.filter((row) => {
    if (row.at === null) return false;
    if (range.since !== null && row.at < range.since) return false;
    if (range.until !== null && row.at > range.until) return false;
    return true;
  });
  // **窗口为空就报出来**，但不把页面清空：空表比"看起来像仓库坏了"好懂。
  if (kept.length === 0) {
    setStatus(`no snapshots in ${range.label} — showing all time`);
    return rows;
  }
  return kept;
}

let selected = -1;
let playing = false;
let playTimer: number | null = null;
let connected = false;
/** True when `/v1/view` failed — a green dot would contradict the empty stage. */
let readFailed = false;
let status = "Connecting…";
let inboxOpen = false;

let taskQuery = "";
let selectedTask: string | null = null;
const dimCaps = new Set<string>();
const dimPaths = new Set<string>();

let openPath: string | null = null;
let openDiff: DiffState | null = null;
const diffCache = new Map<string, DiffState>();
let diffSeq = 0;

// ---------------------------------------------------------------- helpers

function describe(error: unknown): string {
  if (error instanceof ApiError) return `${error.code}: ${error.message}`;
  return error instanceof Error ? error.message : String(error);
}

function pad(value: number): string {
  return value < 10 ? `0${value}` : String(value);
}

/** Local wall clock: a replay reads like the clock on the wall, not UTC. */
function clockOf(seconds: number | null): string {
  if (seconds === null) return "—";
  const date = new Date(seconds * 1000);
  return `${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}

function fullTime(seconds: number): string {
  const date = new Date(seconds * 1000);
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${clockOf(seconds)}`;
}

function dayOf(seconds: number): string {
  const date = new Date(seconds * 1000);
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

function shortId(value: string | null): string {
  if (value === null) return "—";
  return value.length > 8 ? `${value.slice(0, 8)}…` : value;
}

function plural(count: number, word: string): string {
  return `${count} ${word}${count === 1 ? "" : "s"}`;
}

function truncate(text: string, max: number): string {
  return text.length > max ? `${text.slice(0, max)}…` : text;
}

function byId<T extends HTMLElement>(id: string): T | null {
  return document.querySelector<T>(`#${id}`);
}

function factKindClass(kind: string): string {
  return FACT_KINDS.has(kind) ? kind : "observation";
}

// ---------------------------------------------------------------- timeline

function snapshotI(index: number): SnapshotRow | null {
  return index >= 0 && index < snapshots.length ? snapshots[index] : null;
}

function selectedSnapshot(): SnapshotRow | null {
  return snapshotI(selected);
}

function latestIndex(): number {
  const index = snapshots.findIndex((row) => row.snapshot_id === current);
  return index >= 0 ? index : snapshots.length - 1;
}

function isLatest(): boolean {
  return snapshots.length > 0 && selected === latestIndex();
}

function indexOfSnapshot(snapshotId: string): number {
  return snapshots.findIndex((row) => row.snapshot_id === snapshotId);
}

function knownSnapshots(): Set<string> {
  return new Set(snapshots.map((row) => row.snapshot_id));
}

/**
 * Executions aligned to a step. An execution whose `snapshot` is this step was
 * made by this step; one whose snapshot is off the timeline (a refused call, a
 * preserved old snapshot) is shown when its timestamp lands within
 * ±NEAR_SECONDS, so denials still appear where they happened.
 */
function executionsAt(snapshot: SnapshotRow, known: Set<string>): ExecutionRow[] {
  const at = snapshot.at;
  return executions
    .filter((row) => {
      if (row.snapshot === snapshot.snapshot_id) return true;
      if (known.has(row.snapshot)) return false;
      return at !== null && Math.abs(row.at - at) <= NEAR_SECONDS;
    })
    .sort((a, b) => a.at - b.at);
}

function scopedExecutions(list: ExecutionRow[]): ExecutionRow[] {
  if (selectedTask === null) return list;
  return list.filter((row) => row.task_id === selectedTask);
}

function factsAt(snapshot: SnapshotRow): FactRow[] {
  const at = snapshot.at;
  if (at === null) return [];
  return facts
    .filter((fact) => fact.at <= at)
    .slice(-MAX_FACTS)
    .reverse();
}

function taskLabel(taskId: string | null): string {
  if (taskId === null) return "All tasks";
  const task = tasks.find((row) => row.task_id === taskId);
  return task?.name ?? shortId(taskId);
}

// ------------------------------------------------------------- dimensions

function dimensionsActive(): boolean {
  return dimCaps.size > 0 || dimPaths.size > 0;
}

function underPrefix(path: string, prefix: string): boolean {
  if (path === prefix) return true;
  return path.startsWith(prefix.endsWith("/") ? prefix : `${prefix}/`);
}

function capabilitiesTouching(snapshotId: string): Set<string> {
  const found = new Set<string>();
  for (const row of executions) {
    if (row.snapshot === snapshotId) found.add(row.capability);
  }
  return found;
}

function snapshotMatchesDimensions(snapshot: SnapshotRow): boolean {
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

function changeMatchesDimensions(change: ChangeRow, snapshot: SnapshotRow): boolean {
  if (!dimensionsActive()) return true;
  if (dimPaths.size > 0) {
    for (const prefix of dimPaths) {
      if (underPrefix(change.path, prefix)) return true;
    }
  }
  // A capability cannot be attributed to one changed line reliably (move/copy
  // touch two paths), so the whole step it landed on is the highlighted unit.
  if (dimCaps.size > 0) {
    const caps = capabilitiesTouching(snapshot.snapshot_id);
    for (const cap of dimCaps) {
      if (caps.has(cap)) return true;
    }
  }
  return false;
}

function attribution(snapshot: SnapshotRow, path: string): string {
  const names = new Set<string>();
  for (const row of executions) {
    if (row.snapshot !== snapshot.snapshot_id) continue;
    if (row.status !== "succeeded") continue;
    if (row.target === path) names.add(row.capability);
  }
  return [...names].sort().join(" + ");
}

// --------------------------------------------------------------- painting

function paintShell(): void {
  root!.innerHTML = `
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
        <input class="filter" id="task-filter" type="search" placeholder="Filter tasks…"
               autocomplete="off" spellcheck="false" aria-label="Filter tasks"
               value="${esc(taskQuery)}">
        <div id="task-list"></div>
      </section>
      <section class="rail-block">
        <h2>Dimensions</h2>
        <p class="rail-note">Read-only — highlights only, nothing is written.</p>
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
          <button class="ctrl" type="button" data-act="prev" title="Previous step (←)" aria-label="Previous step">◀</button>
          <button class="ctrl" type="button" data-act="next" title="Next step (→)" aria-label="Next step">▶</button>
          <button class="ctrl play" type="button" data-act="play" id="play" title="Play (space)" aria-label="Play">⏯</button>
          <input class="range" id="range" type="range" min="0" max="0" value="0" step="1"
                 aria-label="Snapshot timeline">
          <span class="pos" id="pos">—</span>
          <button class="ctrl" type="button" data-act="end" title="Jump to latest (End)" aria-label="Jump to latest">⤓</button>
        </div>
        <div class="strip-wrap">
          <div class="strip" id="strip" aria-label="Steps of the snapshot chain" role="group"></div>
          <div class="strip-legend">
            <span>Each cell is one step; a dot marks executions.</span>
            <span><kbd>←</kbd><kbd>→</kbd> step · <kbd>space</kbd> play · <kbd>End</kbd> latest</span>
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

/**
 * **选择带只装一次**（人类 2026-11-04："选择时间段，和仓库……我 fork 回测的会有点多"）。
 *
 * `paintShell` 会重画整页，所以这里要判断"是不是已经装过"——否则每次
 * `paintShell` 都会把选择器重挂一遍，而重挂会丢掉用户正在编辑的时间框。
 */
let pickerMounted = false;

function ensurePicker(): void {
  if (pickerMounted) return;
  const host = byId<HTMLElement>("picker-host");
  if (host === null) return;
  picker = mountPicker(host, api, currentRange);
  picker.onChange((range) => {
    currentRange = range;
    // **换时间段**：只需重取一次视图然后重画（窗口是本地过滤）。
    void load().then(() => {
      paintAll();
    });
  });
  // **换仓库**：整条快照链都变了，必须全量重取。
  picker.onRepoSwitched(() => {
    void load().then(() => {
      paintAll();
    });
  });
  pickerMounted = true;
  void picker.refresh();
}

function paintStatus(): void {
  const host = byId<HTMLElement>("status");
  if (host === null) return;
  host.innerHTML = `<span class="dot${connected ? " on" : ""}" aria-hidden="true"></span><span id="status-text" title="${esc(status)}">${esc(status)}</span>`;
}

function setStatus(text: string): void {
  status = text;
  paintStatus();
}

function paintTasks(): void {
  const host = byId<HTMLElement>("task-list");
  if (host === null) return;
  if (tasks.length === 0) {
    host.innerHTML = `<p class="empty">No tasks yet.</p>`;
    return;
  }
  const query = taskQuery.trim().toLowerCase();
  const ordered = [...tasks].sort((a, b) => b.created_at - a.created_at);
  const filtered = query === ""
    ? ordered
    : ordered.filter((task) =>
        `${task.name} ${task.task_id} ${task.status}`.toLowerCase().includes(query),
      );
  const allRow = `<button class="task all${selectedTask === null ? " on" : ""}" type="button"
      data-task="" aria-current="${selectedTask === null ? "true" : "false"}">
      <span class="task-name">All tasks</span>
      <span class="task-meta">${esc(plural(tasks.length, "task"))} in this view</span>
    </button>`;
  const rows = filtered.length === 0
    ? `<p class="empty">No tasks match this filter.</p>`
    : filtered.map(taskMarkup).join("");
  host.innerHTML = allRow + rows;
}

function taskMarkup(task: TaskRow): string {
  const on = task.task_id === selectedTask;
  return `<button class="task${on ? " on" : ""}" type="button"
    data-task="${esc(task.task_id)}" aria-current="${on ? "true" : "false"}"
    title="${esc(task.name)}">
    <span class="task-name">${esc(task.name)}</span>
    <span class="task-meta">
      <span class="chip status-${esc(task.status)}">${esc(task.status)}</span>
      <code>${esc(shortId(task.task_id))}</code>
      <span class="dim-sep">·</span>${task.executions} exec
    </span>
  </button>`;
}

function paintDims(): void {
  const host = byId<HTMLElement>("dims");
  if (host === null) return;
  if (toolsLoaded === null) {
    host.innerHTML = `<p class="empty">Loading capabilities…</p>`;
    return;
  }
  if (!toolsLoaded) {
    host.innerHTML = `<p class="empty">Capabilities unavailable.</p>`;
    return;
  }
  const writable = tools.filter((tool) => tool.mutates);
  const capRows = writable.length === 0
    ? `<p class="empty">No mutating capabilities are registered.</p>`
    : writable
        .map(
          (tool) => `<label class="dim-row" title="${esc(tool.summary)}">
            <input type="checkbox" data-dim="cap" data-value="${esc(tool.capability)}"${dimCaps.has(tool.capability) ? " checked" : ""}>
            <span class="dim-name">${esc(tool.capability)}</span>
            <span class="dim-meta">${esc(tool.permission)}</span>
          </label>`,
        )
        .join("");
  const latest = snapshotI(latestIndex());
  const pathRows = paths.length === 0
    ? `<p class="empty">No path prefixes are configured.</p>`
    : paths
        .map((prefix) => {
          const count = latest === null
            ? 0
            : latest.paths.filter((path) => underPrefix(path, prefix)).length;
          return `<label class="dim-row" title="${esc(prefix)}">
            <input type="checkbox" data-dim="path" data-value="${esc(prefix)}"${dimPaths.has(prefix) ? " checked" : ""}>
            <span class="dim-name">${esc(prefix)}</span>
            <span class="dim-meta">${count} files</span>
          </label>`;
        })
        .join("");
  host.innerHTML = `
    <div class="dim-group"><h3>Capabilities</h3>${capRows}</div>
    <div class="dim-group"><h3>Path prefixes</h3>${pathRows}</div>`;
}

function paintPolicy(): void {
  const host = byId<HTMLElement>("policy");
  if (host === null) return;
  const active = grants.filter((grant) => grant.active);
  const shown = active.slice(0, 3);
  const grantBlock = grantsLoaded === null
    ? `<p class="empty">Loading policy…</p>`
    : !grantsLoaded
      ? `<p class="empty">Grants unavailable.</p>`
      : grants.length === 0
      ? `<p class="empty">No grants — every capability is denied.</p>`
      : `<div class="policy-line"><span>Active grants</span><b>${active.length} / ${grants.length}</b></div>
       ${active.length === 0
         ? `<p class="empty">No active grants — every capability is denied.</p>`
         : `<ul class="policy-list">${shown
             .map(
               (grant) => `<li title="expires ${esc(fullTime(grant.expires_at))}">
                 <code>${esc(grant.subject)}</code>
                 <span class="arrow">→</span>
                 <code>${esc(grant.capability)}</code>
                 <span class="policy-day">${esc(dayOf(grant.expires_at))}</span>
               </li>`,
             )
             .join("")}</ul>`}
       ${active.length > shown.length ? `<p class="tiny">+ ${active.length - shown.length} more in Access</p>` : ""}`;
  // **审批不在这一块了**：待决定的单子在右栏的 "Pending approvals" 里，
  // 那里能直接批/拒。这里只留一个跳转，避免同一份数字画两遍、还不一致。
  host.innerHTML = `
    ${grantBlock}
    <a class="link" href="/authority" title="Grants, approvals and tokens live in the Access face">Open Access ↗</a>`;
}

function paintStep(): void {
  const host = byId<HTMLElement>("step");
  if (host === null) return;
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    host.innerHTML = `<div class="stage-empty"><p class="empty">No snapshots yet.</p></div>`;
    return;
  }
  const last = snapshotI(snapshots.length - 1);
  const lastOrdinal = last?.ordinal ?? snapshot.ordinal;
  const tickLabel = tick !== null && tick.snapshot === snapshot.snapshot_id
    ? String(tick.tick)
    : "—";
  const tickTitle = tickLabel === "—"
    ? "No tick recorded for this step in the current view."
    : "Kernel tick that points at this snapshot.";
  host.innerHTML = `
    <div class="step-kicker">
      <span>Step <b>${snapshot.ordinal}</b> <span class="sep">/</span> ${lastOrdinal}</span>
      ${isLatest() ? `<span class="flag">latest</span>` : ""}
      ${snapshot.parent === null ? `<span class="flag quiet">root</span>` : ""}
    </div>
    <h1 class="step-title">
      <span title="${esc(tickTitle)}">tick ${esc(tickLabel)}</span>
      <span class="sep">·</span>
      <span ${snapshot.at === null ? `title="Old snapshots carry no timestamp."` : `title="${esc(fullTime(snapshot.at))}"`}>${snapshot.at === null ? "—" : clockOf(snapshot.at)}</span>
      <span class="sep">·</span>
      <code title="${esc(snapshot.snapshot_id)}">${esc(shortId(snapshot.snapshot_id))}</code>
    </h1>
    <div class="step-meta">
      <span>${plural(snapshot.changes.length, "changed path")}</span>
      <span class="sep">·</span>
      <span>${plural(snapshot.paths.length, "tracked path")}</span>
      ${snapshot.parent === null
        ? ""
        : `<span class="sep">·</span><span>parent <code title="${esc(snapshot.parent)}">${esc(shortId(snapshot.parent))}</code></span>`}
      ${selectedTask === null
        ? ""
        : `<span class="sep">·</span><span>task set <strong>${esc(taskLabel(selectedTask))}</strong></span>`}
    </div>`;
}

// ---------------------------------------------------------------- rollback

/**
 * **"回滚"在这个产品里是什么**：*从选中的那一拍 fork 一条新线，旧历史一个字节不动。*
 *
 * 所以这个面板**不**写历史、**不**调 `/v1/rollback`（那条会把逆指令重新提交到
 * 当前线上——那是改动世界，不是 time travel），也**不**平移到旧快照。
 * 它只做一件事：`POST /v1/snapshots/{id}/forks`，然后交回那份坐标。
 *
 * 面板要回答三个问题，一个都不能省：
 *
 * 1. **回到哪一拍**——选中的那一拍，以及它与链尾之间改了什么；
 * 2. **这个动作到底做什么**——fork 出一条新线，不是改写历史；
 * 3. **成了没有**——成功给路径与链头，失败给 `code: message`。
 *    "已经在这里了"是第四种状态：按钮禁用，并且说明为什么。
 */
function rollbackTarget(): SnapshotRow | null {
  return selectedSnapshot();
}

/** 链尾（父线现在的最后一拍）。`selected` 之外唯一需要的那条。 */
function headSnapshot(): SnapshotRow | null {
  return snapshotI(latestIndex());
}

/** 站不站在链尾：**"已经在这里了"与链尾是同一个判据**，只写一处。 */
function isAtHead(): boolean {
  return snapshots.length > 0 && selected === latestIndex();
}

/**
 * **从链尾到选中拍之间改了什么**。`null` = 不用算（就站在链尾，或那一拍是根）。
 *
 * ## 为什么走"每一拍自己的 `changes`"，而不是再取一次两快照的 diff
 *
 * `/v1/view` 里的 `changes` 就是"这一拍相对父快照改了什么"，已经在手上；
 * 把它们按时间顺序叠起来，就得到 `head → 选中拍` 的路径范围，**不新算一套**。
 * 两端之间返回的路径是最初被碰过的那些——比只有一个数字更能回答
 * "回滚会把这几个文件退回去"。
 */
function rollbackUndoList(target: SnapshotRow): ChangeRow[] | null {
  if (isAtHead() || target.parent === null) return null;
  const headIndex = latestIndex();
  const targetIndex = selected;
  if (headIndex <= targetIndex) return null;
  const seen = new Map<string, ChangeRow>();
  // 从选中拍的下一拍开始，往后走到链尾：凡是**之后又改过**的路径都是要退回去的。
  for (let index = targetIndex + 1; index <= headIndex; index += 1) {
    const row = snapshotI(index);
    if (row === null) continue;
    for (const change of row.changes) {
      if (!seen.has(change.path)) seen.set(change.path, change);
    }
  }
  return [...seen.values()];
}

function rollbackHeader(target: SnapshotRow, ahead: number): string {  return `<header class="rb-head">
      <h2>Rollback <span class="flag quiet">fork · not rewrite</span></h2>
      <span class="hint">旧历史不动：从 step ${target.ordinal} 长一条新线</span>
    </header>`;
}

function rollbackExplain(target: SnapshotRow, ahead: number): string {
  const where = isAtHead()
    ? "你正站在链尾（step " + target.ordinal + "）。"
    : `你选的是 step ${target.ordinal}，链尾在 step ${hi(snapshots[latestIndex()])}——中间有 ${plural(ahead, "step")}。`;
  return `<div class="rb-what">
      <p class="rb-line"><b>这不是撤销，是选一个 checkpoint。</b>
        在 CIEL（checkpointed paired intervention）里，这一步就是选定 checkpoint；
        一个可指认的执行上下文，让<b>另一条实现</b>从<b>同一个起点</b>出发。
        所以这里做的是<b>从这一拍 fork 一条新线</b>，新线放在
        <code>forks/&lt;name&gt;/</code>，有自己的快照链与拍号（从 0 起）；
        <b>父线的每一拍、每一张表都不变</b>。历史只增不改（00-product §4 第 3 条），
        干预发生在编排层，不在记录里。</p>
      <p class="rb-fine">${esc(where)} 有一件事要说清：心里想的"撤销"与这里做的
        "再开一条线"不是一回事——它只多一条线，不会让旧的线消失，也不会让任何一拍
        "看起来没发生过"。</p>
    </div>`;
}

/** 目标拍与链尾之间改了什么。**用的是已有数据**，不再请求。 */
function rollbackDiffBlock(target: SnapshotRow): string {
  if (isAtHead()) {
    return `<div class="rb-diff">
      <p class="rb-fine">就站在链尾：没有"之后的改动"可退。</p>
    </div>`;
  }
  const paths = rollbackUndoList(target);
  const targetPaths = target.paths;
  const body =
    paths === null
      ? `<p class="rb-fine">${target.parent === null
        ? "这一拍是根快照：没有任何改动可退。"
        : "取不到这一段改动。"}</p>`
      : paths.length === 0
        ? `<p class="rb-fine">链尾这一侧没有记录到路径改动（可能是同一内容的新快照）。</p>`
        : `<ul class="rb-undo">${paths
            .map(
              (change) => `<li>
                <span class="chip kind-${esc(change.kind)}">${esc(change.kind)}</span>
                <code>${esc(change.path)}</code>
                ${targetPaths.includes(change.path)
                  ? `<span class="rb-back">→ 回到 step ${target.ordinal} 的那一版</span>`
                  : `<span class="rb-back gone">→ 新线里没有它</span>`}
              </li>`,
            )
            .join("")}</ul>`;
  return `<div class="rb-diff">
    <div class="rb-sub">Changed since this step <span class="count">${
      paths === null ? "—" : paths.length
    }</span></div>
    ${body}
    <p class="rb-fine">相对链尾的改动：新线的世界就是这一拍的样子。
      配对实验会从这里再开两条臂，所以这段改动是两条臂**共同**的起点。</p>
  </div>`;
}

function hi(row: SnapshotRow | null): string {
  return row === null ? "—" : String(row.ordinal);
}

/** 三态：running（请求在路上）/ done（有坐标）/ failed（有理由）/ idle。 */
function rollbackStateBlock(target: SnapshotRow): string {
  if (rollbackBusy) {
    return `<div class="rb-state rb-running" role="status">
      <span class="rb-dot" aria-hidden="true"></span>正在建新线…（请求已经发出，还没有回执）
    </div>`;
  }
  if (rollbackError !== "") {
    return `<div class="rb-state rb-failed" role="alert">
      <b>没能建出新线</b>
      <code class="rb-error">${esc(rollbackError)}</code>
      <span class="rb-fine">父线没有被改动；再试一次或换个名字（同名不会覆盖，只会被拒绝）。</span>
    </div>`;
  }
  if (rollbackResult !== null) {
    const result = rollbackResult;
    const isBase =
      experimentBase !== null && experimentBase.snapshot_id === result.snapshot;
    return `<div class="rb-state rb-done" role="status">
      <b>新线已建好</b>
      <dl class="rb-fields">
        <dt>fork</dt><dd><code title="${esc(result.fork)}">${esc(result.fork)}</code></dd>
        <dt>路径</dt><dd><code class="rb-path">${esc(result.path)}</code></dd>
        <dt>manifest</dt><dd><code class="rb-path">${esc(result.manifest)}</code></dd>
        <dt>checkpoint</dt><dd>step ${result.base_ordinal} · <code title="${esc(result.base_snapshot)}">${esc(shortId(result.base_snapshot))}</code></dd>
        <dt>新线链头</dt><dd>step ${result.ordinal} · <code title="${esc(result.snapshot)}">${esc(shortId(result.snapshot))}</code></dd>
      </dl>
      <span class="rb-fine">父线仍然是它原来的样子；配对实验的两条臂都要从同一个
        checkpoint 出发，所以建议在这里把它交给 Eval。</span>
      <div class="rb-handoff">
        <button class="btn small" type="button" id="rb-use-base"
          ${isBase ? "disabled" : ""}>
          ${isBase ? "✓ 已是实验起点" : "Use this fork as the experiment base"}
        </button>
        <span class="rb-fine">起点 = 链头 <code>${esc(shortId(result.snapshot))}</code>
          （CIEL 的 checkpoint χ_t；回去改它就等于换了一个起点）。</span>
      </div>
    </div>`;
  }
  return `<div class="rb-state rb-idle">
    <span class="rb-fine">还没有建过新线。</span>
  </div>`;
}

function paintRollback(): void {
  const host = byId<HTMLElement>("rollback");
  if (host === null) return;
  const target = rollbackTarget();
  if (target === null) {
    host.innerHTML = `<header class="rb-head"><h2>Rollback</h2></header>
      <p class="rb-fine">选一拍，才能从这里 fork。</p>`;
    return;
  }
  const ahead = snapshots.length - 1 - selected;
  const atHead = isAtHead();
  // **"已经在这里了"**：按钮禁用，并且说明为什么——不是悄悄失效。
  const disabled = atHead || rollbackBusy;
  const reason = atHead
    ? `已经在这里了：选中的就是链尾 step ${target.ordinal}。回滚的意思是"离开这里、去更早的一拍"，站在链尾没有可离开的地方。`
    : rollbackBusy
      ? "上一个请求还没回来。"
      : "";
  const title =
    reason === ""
      ? `从 step ${target.ordinal} fork 一条新线（父线不动）`
      : reason;
  host.innerHTML = `
    <div class="rb-body">
      ${rollbackHeader(target, ahead)}
      ${rollbackExplain(target, ahead)}
      ${rollbackDiffBlock(target)}
      <div class="rb-form">
        <label class="rb-field">
          <span>名字（<code>forks/&lt;name&gt;/</code>；留空 = 自动带随机后缀）</span>
          <input id="rb-name" type="text" spellcheck="false" autocomplete="off"
                 value="${esc(rollbackName)}" placeholder="rollback-to-${target.ordinal}"
                 ${rollbackBusy ? "disabled" : ""}>
        </label>
        <button class="btn rb-go" type="button" id="rb-go"
          title="${esc(title)}" ${disabled ? "disabled" : ""}>
          ${rollbackBusy ? "Forking…" : `Fork from step ${target.ordinal}`}
        </button>
      </div>
      ${reason === "" ? "" : `<p class="rb-why">${esc(reason)}</p>`}
      ${rollbackStateBlock(target)}
    </div>`;
}

/**
 * **把 fork 的链头交给实验面板当起点**（CIEL 的 checkpoint 交接）。
 *
 * 交接的是一份**坐标**（`snapshot_id`），不是那棵树的句柄：`/v1/experiments`
 * 会拿它当 `base`，在**同一个 checkpoint 上**分别长出一条基线臂与每条变体臂——
 * 配对实验的前提就是"同一个起点"，所以这里不能交一个"已经跑过的结果"。
 */
function useForkAsExperimentBase(): void {
  if (rollbackResult === null) return;
  experimentBase = {
    snapshot_id: rollbackResult.snapshot,
    label: rollbackResult.fork,
  };
  // **只重画受影响的两块**：回滚面板上的按钮要变成"已是起点"，
  // Eval 的起点说明要跟着改。不动整页，避免把刚看到的证据收起来。
  paintRollback();
  paintEval();
  setStatus(`experiment base ← ${rollbackResult.fork} (${shortId(rollbackResult.snapshot)})`);
}

/** 当前实验起点：手交的 fork 优先，否则跟着选中拍走。 */
function experimentCheckpoint(): { snapshot_id: string; label: string; ordinal: number | null } | null {
  if (experimentBase !== null) {
    return {
      snapshot_id: experimentBase.snapshot_id,
      label: `fork ${experimentBase.label}`,
      ordinal: null,
    };
  }
  const here = selectedSnapshot();
  if (here === null) return null;
  return { snapshot_id: here.snapshot_id, label: "选中拍", ordinal: here.ordinal };
}

/** 发请求。**失败与成功是两条不同的分支**，失败永远带着理由显示。 */async function runRollback(snapshotId: string): Promise<void> {
  if (rollbackBusy) return;
  rollbackBusy = true;
  rollbackError = "";
  rollbackResult = null;
  paintRollback();
  try {
    const result = await api.forkFrom(snapshotId, rollbackName);
    rollbackResult = result;
    // **建好了之后名字留空**：同一个名字再建一次会被拒（同名不覆盖），
    // 把上一次的名字留在框里等于给用户埋一个 400。
    rollbackName = "";
    // **不要重取 view**：新线是树里的另一棵，不在当前仓库的链上。
    // 重取只会让"刚刚发生了什么"看起来翻转。
    setStatus(`forked ${result.fork} from step ${result.base_ordinal} → ${result.path}`);
  } catch (error) {
    rollbackResult = null;
    rollbackError = describe(error);
    setStatus(`rollback failed — ${rollbackError}`);
  } finally {
    rollbackBusy = false;
    paintRollback();
  }
}

function paintChanges(): void {  const host = byId<HTMLElement>("changes");
  if (host === null) return;
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    // The step header already owns the "No snapshots yet." empty state.
    host.innerHTML = "";
    return;
  }
  const dims = dimensionsActive();
  const head = `<div class="changes-head">
      <h2>Changed paths <span class="count">${snapshot.changes.length}</span></h2>
      <span class="hint">${dims ? "Highlighting selected dimensions" : "Click a path to compare parent → this step"}</span>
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

function changeMarkup(change: ChangeRow): string {
  const snapshot = selectedSnapshot();
  if (snapshot === null) return "";
  const dims = dimensionsActive();
  const matches = changeMatchesDimensions(change, snapshot);
  const isOpen = openPath === change.path;
  const writer = attribution(snapshot, change.path);
  const before = change.before_blob ?? "none";
  const after = change.after_blob ?? "none";
  const title = `${change.path} · before blob ${before} · after blob ${after}`;
  const classes = [
    "change",
    dims ? (matches ? "hit" : "dim") : "",
    isOpen ? "open" : "",
  ]
    .filter((part) => part !== "")
    .join(" ");
  return `<div class="change-item">
    <button class="${classes}" type="button" data-path="${esc(change.path)}"
            aria-expanded="${isOpen ? "true" : "false"}" title="${esc(title)}">
      <span class="chip kind-${esc(change.kind)}">${esc(change.kind)}</span>
      <code class="path">${esc(change.path)}</code>
      ${writer === "" ? "" : `<span class="by" title="Capability recorded at this step for this path">${esc(writer)}</span>`}
      <span class="disclose" aria-hidden="true">${isOpen ? "▾" : "▸"}</span>
    </button>
    ${isOpen ? diffMarkup(change) : ""}
  </div>`;
}

function diffMarkup(change: ChangeRow): string {
  const state = openDiff;
  const badge = `<span class="chip kind-${esc(change.kind)}">${esc(change.kind)}</span><code>${esc(change.path)}</code>`;
  if (state === null) {
    return `<div class="diff"><div class="diff-head">${badge}</div></div>`;
  }
  if (state.state === "loading") {
    return `<div class="diff"><div class="diff-head">${badge}</div><div class="diff-loading">Reading the parent and step text from the kernel…</div></div>`;
  }
  if (state.state === "error") {
    return `<div class="diff"><div class="diff-head">${badge}</div>
      <div class="diff-error">${esc(state.message)}
        <button class="btn small" type="button" data-act="retry-diff">Retry</button>
      </div></div>`;
  }
  const notes: string[] = [];
  if (state.beforeMissing) notes.push("The path did not exist in the parent step.");
  if (state.afterMissing) notes.push("The path has no readable content in this step.");
  const body = state.rows.length === 0
    ? `<div class="diff-empty">No lines on either side of this step.</div>`
    : state.rows.map(diffRowMarkup).join("");
  return `<div class="diff">
    <div class="diff-head">${badge}
      <span class="diff-stat"><b class="adds">+${state.adds}</b><b class="dels">−${state.dels}</b></span>
    </div>
    ${notes.length === 0 ? "" : `<div class="diff-note">${esc(notes.join(" "))}</div>`}
    <div class="diff-body">${body}</div>
    ${state.hidden > 0 ? `<div class="diff-more">… ${state.hidden} more lines not shown.</div>` : ""}
  </div>`;
}

function diffRowMarkup(row: DiffRow): string {
  if (row.kind === "gap") {
    return `<div class="line gap">${esc(row.text)}</div>`;
  }
  const sign = row.kind === "add" ? "+" : row.kind === "del" ? "−" : " ";
  return `<div class="line ${row.kind}"><span class="ln">${row.oldNo ?? ""}</span><span class="ln">${row.newNo ?? ""}</span><span class="sign">${sign}</span><span class="text">${esc(row.text)}</span></div>`;
}

function paintScrub(): void {
  const snapshot = selectedSnapshot();
  const range = byId<HTMLInputElement>("range");
  const pos = byId<HTMLElement>("pos");
  const prev = document.querySelector<HTMLButtonElement>('[data-act="prev"]');
  const next = document.querySelector<HTMLButtonElement>('[data-act="next"]');
  const play = byId<HTMLButtonElement>("play");
  if (pos !== null) {
    pos.textContent = snapshot === null
      ? "—"
      : `${snapshot.ordinal} / ${snapshots[snapshots.length - 1]?.ordinal ?? snapshot.ordinal}`;
  }
  if (range !== null) {
    range.max = String(Math.max(snapshots.length - 1, 0));
    range.value = String(selected < 0 ? 0 : selected);
    range.disabled = snapshots.length < 2;
    const span = Math.max(snapshots.length - 1, 1);
    const fraction = selected < 0 ? 0 : Math.round((selected / span) * 100);
    range.style.setProperty("--fill", `${fraction}%`);
    range.setAttribute(
      "aria-valuetext",
      snapshot === null
        ? "No snapshots"
        : `Step ${snapshot.ordinal}${snapshot.at === null ? "" : `, ${clockOf(snapshot.at)}`}`,
    );
  }
  if (prev !== null) prev.disabled = selected <= 0;
  if (next !== null) next.disabled = snapshots.length === 0 || selected >= snapshots.length - 1;
  if (play !== null) {
    play.disabled = snapshots.length < 2;
    play.classList.toggle("playing", playing);
    play.setAttribute("aria-pressed", playing ? "true" : "false");
    const label = playing
      ? "Pause"
      : isLatest()
        ? "Replay from the first step"
        : "Play";
    play.setAttribute("aria-label", label);
    play.title = playing
      ? "Pause (space)"
      : isLatest()
        ? "Replay from the first step (space)"
        : "Play (space)";
  }
}

function paintStrip(): void {
  const host = byId<HTMLElement>("strip");
  if (host === null) return;
  if (snapshots.length === 0) {
    host.innerHTML = "";
    return;
  }
  const execSnaps = new Set(executions.map((row) => row.snapshot));
  const taskSnaps = selectedTask === null
    ? null
    : new Set(
        executions
          .filter((row) => row.task_id === selectedTask)
          .map((row) => row.snapshot),
      );
  const dims = dimensionsActive();
  const cells = snapshots
    .map((snapshot, index) => {
      const marked = taskSnaps === null
        ? execSnaps.has(snapshot.snapshot_id)
        : taskSnaps.has(snapshot.snapshot_id);
      const dim = dims && !snapshotMatchesDimensions(snapshot);
      const classes = ["cell", dim ? "dim" : "", marked ? "has-exec" : ""]
        .filter((part) => part !== "")
        .join(" ");
      const title = [
        `step ${snapshot.ordinal}`,
        clockOf(snapshot.at),
        plural(snapshot.changes.length, "change"),
        shortId(snapshot.snapshot_id),
      ].join(" · ");
      return `<button class="${classes}" type="button" data-step="${index}"
        title="${esc(title)}" aria-label="Step ${snapshot.ordinal}"></button>`;
    })
    .join("");
  host.innerHTML = `<div class="strip-track" id="strip-track">${cells}<span class="strip-playhead" id="strip-playhead" aria-hidden="true"></span></div>`;
  paintStripSelection();
}

function paintStripSelection(): void {
  const track = byId<HTMLElement>("strip-track");
  if (track === null) return;
  const cells = track.querySelectorAll<HTMLElement>(".cell");
  cells.forEach((cell, index) => {
    cell.classList.toggle("on", index === selected);
    cell.setAttribute("aria-current", index === selected ? "step" : "false");
  });
  const head = byId<HTMLElement>("strip-playhead");
  if (head !== null) {
    const fraction = ((selected + 0.5) / Math.max(snapshots.length, 1)) * 100;
    head.style.left = `${fraction}%`;
  }
  const on = track.querySelector<HTMLElement>(".cell.on");
  if (on !== null) on.scrollIntoView({ block: "nearest", inline: "nearest" });
}

function paintEvidence(): void {
  const host = byId<HTMLElement>("evidence");
  if (host === null) return;
  const snapshot = selectedSnapshot();
  if (snapshot === null) {
    host.innerHTML = `<p class="empty">No snapshots yet.</p>`;
    return;
  }
  const factList = factsAt(snapshot);
  const execList = scopedExecutions(executionsAt(snapshot, knownSnapshots())).sort(
    (a, b) => b.at - a.at,
  );
  const factsBlock = factList.length === 0
    ? `<p class="empty">No facts at this step.</p>`
    : `<ul class="ev-list">${factList.map(factMarkup).join("")}</ul>`;
  const execsBlock = execList.length === 0
    ? `<p class="empty">No executions at this step.</p>`
    : `<ul class="ev-list">${execList.map(execMarkup).join("")}</ul>`;
  host.innerHTML = `
    <div class="ev-sub">
      <span>Facts <span class="count">${factList.length}</span></span>
      <span class="hint" title="view.facts with at ≤ this step's timestamp, last 8">≤ step · last 8</span>
    </div>
    ${factsBlock}
    <div class="ev-sub">
      <span>Executions <span class="count">${execList.length}</span></span>
      <span class="hint" title="Snapshot match, or timestamp within 60 s when the execution's snapshot is off this timeline">same step · ±60 s</span>
    </div>
    ${execsBlock}`;
}

function factMarkup(fact: FactRow): string {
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

function factDetail(fact: FactRow): string {
  let parsed: unknown;
  try {
    parsed = JSON.parse(fact.payload);
  } catch {
    return truncate(fact.payload, 90);
  }
  if (typeof parsed !== "object" || parsed === null) {
    return truncate(fact.payload, 90);
  }
  const payload = parsed as Record<string, unknown>;
  const parts: string[] = [];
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
  return truncate(parts.join(" · "), 120);
}

function text(value: unknown): string | null {
  return typeof value === "string" && value !== "" ? value : null;
}

function execMarkup(row: ExecutionRow): string {
  const refused = row.refusal !== "" && row.refusal !== "none"
    ? `<span class="refusal">${esc(row.refusal)}</span>`
    : "";
  const task = row.task_id === null
    ? ""
    : `<span class="task-tag" title="Task ${esc(row.task_id)}">${esc(shortId(row.task_id))}</span>`;
  return `<li class="exec">
    <div class="exec-line">
      <span class="chip status-${esc(row.status)}">${esc(row.status)}</span>
      <code class="cap">${esc(row.capability)}</code>
      <span class="time" title="${esc(fullTime(row.at))}">${clockOf(row.at)}</span>
    </div>
    <div class="exec-sub"><code>${esc(row.target)}</code> ${refused} ${task}</div>
  </li>`;
}

/**
 * **能换什么**：一张写死的变体表。
 *
 * 三件事都要说：名字（请求里发的就是它）、换掉哪个能力、**换上之后什么会变**。
 * 只有名字的话，用户只能靠猜——而这个面板的全部价值在于"差异能解释"。
 */
function variantBlock(): string {
  if (variantsLoaded === null) {
    return `<p class="eval-fine">正在问服务端能换什么…</p>`;
  }
  if (variantsLoaded === false) {
    // **没问到 ≠ 没有**：报错比"空的"诚实，否则用户会以为没有可选变体。
    return `<p class="eval-note err">变体表没取到，这次只能跑基线。</p>`;
  }
  if (variants.length === 0) {
    return `<p class="eval-fine">这个构建没有登记任何变体。</p>`;
  }
  const rows = variants
    .map(
      (variant) => `<label class="exp-variant">
        <input type="checkbox" class="exp-variant-box" value="${esc(variant.name)}"
          ${experimentVariants.has(variant.name) ? "checked" : ""} />
        <span class="exp-variant-body">
          <b>${esc(variant.name)}</b>
          <code class="exp-variant-cap">${esc(variant.capability)}</code>
          <span class="exp-variant-note">${esc(variant.documented)}</span>
        </span>
      </label>`,
    )
    .join("");
  const captioned =
    experimentVariants.size === 0
      ? `没选变体：只跑基线。`
      : `基线 + ${plural(experimentVariants.size, "条变体臂")}；每条臂是同一个起点、同一份输入。`;
  return `<div class="exp-variants">${rows}</div>
    <p class="eval-fine">${captioned}</p>`;
}

function paintEval(): void {
  const host = byId<HTMLElement>("eval");
  if (host === null) return;

  // 选中了哪一拍 = 实验的起点。没有起点就没有实验可言。
  // **回滚面板交过来的 fork 优先**（CIEL：配对实验的起点是可以被"选"的）。
  const checkpoint = experimentCheckpoint();
  const base = checkpoint?.snapshot_id ?? "";
  const here = selectedSnapshot();
  const basePinned = experimentBase !== null;

  const selectedNote = base === ""
    ? `<p class="empty">选一拍作为起点，才能跑实验。</p>`
    : `<p class="eval-fine">起点 <code title="${esc(base)}">${esc(base.slice(0, 12))}</code>${
        basePinned
          ? ` · 来自 fork <b>${esc(checkpoint?.label.replace(/^fork /, "") ?? "")}</b>
             <button class="btn small" type="button" id="exp-drop-base"
               title="起点改回当前选中的那一拍">改用选中拍</button>`
          : ` · step ${checkpoint?.ordinal ?? "—"}（跟着选择带走）`
      }</p>`;

  const scriptLines = experimentScript
    .split("\n")
    .map((line) => line.trim())
    .filter((line) => line !== "");
  const isFit = scriptLines.length > 0;

  const datasetNote = isFit
    ? `<span class="eval-fine">自定义指令（fit，${scriptLines.length} 条）</span>`
    : `<span class="eval-fine">重放父线（history）</span>`;

  // **时间段**来自常驻的选择带。它是"看哪一段"，与起点不同：
  // 起点决定从哪开始，时间段决定在父线里筛哪些动作。
  const windowNote =
    currentRange.since === null && currentRange.until === null
      ? `<span class="eval-fine">不限时间（选择带里可以选一段）</span>`
      : `<span class="eval-fine">时间段：${esc(currentRange.label)}</span>`;

  // **粒度是 task**：从父线已有的 task 里挑，挑空 = 不限。
  const taskRows = tasks
    .map(
      (task) => `<label class="exp-task">
        <input type="checkbox" class="exp-task-box" value="${esc(task.task_id)}"
          ${experimentTasks.has(task.task_id) ? "checked" : ""} />
        <span>${esc(task.name)}</span>
      </label>`,
    )
    .join("");
  const taskBlock = isFit
    ? `<p class="eval-fine">自定义指令不看 task（fit 数据自带输入）。</p>`
    : tasks.length === 0
      ? `<p class="empty">还没有 task。粒度是 task：先在 Brief 里建一个，或者留空 = 全部。</p>`
      : `<div class="exp-tasks">${taskRows}</div>
         <p class="eval-fine">${
           experimentTasks.size === 0
             ? "不限 task：重放时间段里的全部动作"
             : `只重放 ${experimentTasks.size} 个 task`
         }</p>`;

  const button = experimentBusy
    ? `<button class="btn" type="button" disabled>Running…</button>`
    : base === ""
      ? `<button class="btn" type="button" disabled title="先选一拍作为起点">Run experiment</button>`
      : `<button class="btn" type="button" id="run-experiment">Run experiment</button>`;

  host.innerHTML = `
    ${selectedNote}
    <div class="eval-sub">Dataset</div>
    <div class="exp-controls">
      <label class="exp-field">
        <span>每份输入跑几次</span>
        <input id="exp-runs" type="number" min="1" max="20" value="${experimentRuns}" />
      </label>
      <div>${datasetNote} · ${windowNote}</div>
      <label class="exp-field wide">
        <span>自定义指令（每行一条；留空 = 重放父线）</span>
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

  for (const box of host.querySelectorAll<HTMLInputElement>(".exp-task-box")) {
    box.addEventListener("change", () => {
      if (box.checked) experimentTasks.add(box.value);
      else experimentTasks.delete(box.value);
      paintEval();
    });
  }

  for (const box of host.querySelectorAll<HTMLInputElement>(".exp-variant-box")) {
    box.addEventListener("change", () => {
      if (box.checked) experimentVariants.add(box.value);
      else experimentVariants.delete(box.value);
      paintEval();
    });
  }

  const script = byId<HTMLTextAreaElement>("exp-script");
  if (script !== null) {
    script.value = experimentScript;
    script.addEventListener("input", () => {
      experimentScript = script.value;
    });
  }
  const runs = byId<HTMLInputElement>("exp-runs");
  if (runs !== null) {
    runs.addEventListener("change", () => {
      const parsed = Number.parseInt(runs.value, 10);
      experimentRuns = Number.isFinite(parsed) && parsed >= 1 ? Math.min(parsed, 20) : 1;
    });
  }
  byId<HTMLButtonElement>("run-experiment")?.addEventListener("click", () => {
    void runExperiment(base);
  });
  byId<HTMLButtonElement>("exp-drop-base")?.addEventListener("click", () => {
    experimentBase = null;
    paintRollback();
    paintEval();
  });
}

/** 跑一场实验。**所有数字都来自 `/v1/experiments` 的返回**，不在这里算。 */
async function runExperiment(base: string): Promise<void> {
  if (base === "" || experimentBusy) return;
  experimentBusy = true;
  experimentError = "";
  paintEval();
  try {
    const lines = experimentScript
      .split("\n")
      .map((line) => line.trim())
      .filter((line) => line !== "");
    const order: ExperimentRequest = { base, name: "assay", ticks: experimentRuns };
    if (lines.length > 0) {
      order.dataset = {
        kind: "fit",
        rows: lines.map((command) => ({ command })),
      };
    } else {
      // **粒度是 task，窗口来自选择带。** 两者都只对 history 有意义。
      order.dataset = {
        kind: "history",
        tasks: [...experimentTasks],
        since: currentRange.since ?? undefined,
        until: currentRange.until ?? undefined,
        detail: currentRange.label,
      };
    }
    // **变量 = 变体名**。空集表示只跑基线；给了就把每条变体都当一条臂。
    // 只发名字：面板不认识实现，也不该认识。
    if (experimentVariants.size > 0) {
      order.variables = [...experimentVariants].map((variant) => ({ variant }));
    }
    experiment = await api.experiment(order);
  } catch (error) {
    experiment = null;
    experimentError =
      error instanceof ApiError ? `${error.code}: ${error.message}` : String(error);
  } finally {
    experimentBusy = false;
    paintEval();
  }
}

function experimentMarkup(result: ExperimentResult): string {
  const arms = result.arms
    .map((arm) => {
      const label = arm.baseline ? "baseline" : (arm.variable ?? "?");
      const diverged = arm.baseline
        ? ""
        : arm.diverged
          ? `<span class="badge diverged">diverged</span>`
          : `<span class="badge same">same</span>`;
      const stats = arm.stats;
      const changes =
        arm.diff === undefined || arm.diff.length === 0
          ? `<p class="empty">No file changes.</p>`
          : `<ul class="exp-changes">${arm.diff
              .map(
                (row) =>
                  `<li><code>${esc(row.path)}</code>
                   <span>${esc(row.kind)}</span>
                   <b class="add">+${row.lines_added}</b>
                   <b class="del">−${row.lines_removed}</b></li>`,
              )
              .join("")}</ul>`;
      return `<div class="exp-arm">
        <div class="exp-arm-head"><b>${esc(label)}</b>${diverged}</div>
        <div class="eval-grid">
          <div class="stat"><b>${stats.steps}</b><span>steps</span></div>
          <div class="stat"><b>${stats.refused}</b><span>refused</span></div>
          <div class="stat"><b>${stats.changed_files}</b><span>files</span></div>
          <div class="stat"><b>${stats.lines_added}</b><span>lines +</span></div>
          <div class="stat"><b>${stats.lines_removed}</b><span>lines −</span></div>
        </div>
        ${arm.detail === "" ? "" : `<p class="eval-note err">${esc(arm.detail)}</p>`}
        ${changes}
      </div>`;
    })
    .join("");

  // **基线不稳定一定要说出来**：那时"差异是变量造成的"就不成立了，
  // 后面所有对比都要打折看。
  const warning = result.unstable
    ? `<p class="eval-note warn">基线自己就改了东西 —— 这个起点上的重跑不稳定，
       下面的对比只能当作参考。</p>`
    : "";

  return `<div class="exp-result">
    ${warning}
    <p class="eval-fine">${result.dataset.kind} · ${result.mode} ·
      ${plural(result.arms.length, "arm")}</p>
    ${arms}
    <p class="eval-fine">These are counts, not scores: this build records how much
      changed, not whether it was better.</p>
  </div>`;
}

function paintSelection(): void {
  paintStep();
  paintRollback();
  paintChanges();
  paintScrub();
  paintStripSelection();
  paintEvidence();
}

function paintAll(): void {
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

// ------------------------------------------------------------- diff loading

function buildDiffRows(lines: DiffLine[]): {
  rows: DiffRow[];
  adds: number;
  dels: number;
  hidden: number;
} {
  const full: DiffRow[] = [];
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
  // Keep changed lines plus a little context; elide long unchanged runs.
  const keep = new Set<number>();
  full.forEach((row, index) => {
    if (row.kind === "same") return;
    const from = Math.max(0, index - DIFF_CONTEXT);
    const to = Math.min(full.length - 1, index + DIFF_CONTEXT);
    for (let around = from; around <= to; around += 1) keep.add(around);
  });
  const rows: DiffRow[] = [];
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
      text: `… ${skipped} unchanged ${skipped === 1 ? "line" : "lines"}`,
      oldNo: null,
      newNo: null,
    });
  }
  if (rows.length > MAX_DIFF_ROWS) {
    return {
      rows: rows.slice(0, MAX_DIFF_ROWS),
      adds,
      dels,
      hidden: rows.length - MAX_DIFF_ROWS,
    };
  }
  return { rows, adds, dels, hidden: 0 };
}

async function openChange(change: ChangeRow, force = false): Promise<void> {
  const snapshot = selectedSnapshot();
  if (snapshot === null) return;
  const key = `${snapshot.snapshot_id}|${change.path}`;
  const cached = diffCache.get(key);
  if (cached !== undefined && !force) {
    openPath = change.path;
    openDiff = cached;
    paintChanges();
    return;
  }
  const seq = (diffSeq += 1);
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
  const ready: DiffState = {
    state: "ready",
    rows: built.rows,
    adds: built.adds,
    dels: built.dels,
    hidden: built.hidden,
    beforeMissing,
    afterMissing,
  };
  diffCache.set(key, ready);
  openDiff = ready;
  paintChanges();
}

function toggleChange(path: string): void {
  if (openPath === path) {
    openPath = null;
    openDiff = null;
    diffSeq += 1;
    paintChanges();
    return;
  }
  const change = selectedSnapshot()?.changes.find((row) => row.path === path);
  if (change === undefined) return;
  void openChange(change);
}

function retryDiff(): void {
  const snapshot = selectedSnapshot();
  if (snapshot === null || openPath === null) return;
  const change = snapshot.changes.find((row) => row.path === openPath);
  if (change !== undefined) void openChange(change, true);
}

// ---------------------------------------------------------------- playback

function stopPlayback(): void {
  if (playTimer !== null) {
    window.clearInterval(playTimer);
    playTimer = null;
  }
  playing = false;
}

function selectStep(index: number, options: { keepPlaying?: boolean } = {}): void {
  if (snapshots.length === 0) return;
  const bounded = Math.min(Math.max(index, 0), snapshots.length - 1);
  if (options.keepPlaying !== true) stopPlayback();
  if (bounded !== selected) {
    selected = bounded;
    // A diff belongs to one step; scrubbing never waits on the network (§1.3).
    openPath = null;
    openDiff = null;
    diffSeq += 1;
  }
  paintSelection();
}

function stepBy(delta: number): void {
  if (snapshots.length === 0) return;
  selectStep(selected + delta);
}

function advance(): void {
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

function togglePlay(): void {
  if (playing) {
    stopPlayback();
    paintSelection();
    return;
  }
  if (snapshots.length < 2) return;
  if (isLatest()) {
    // Replaying from the end restarts explicitly at the first step; playback
    // itself still stops at the latest step and never loops.
    selectStep(0, { keepPlaying: true });
  }
  playing = true;
  playTimer = window.setInterval(advance, PLAY_MS);
  paintSelection();
}

function goLatest(): void {
  if (snapshots.length === 0) return;
  selectStep(latestIndex());
}

// ------------------------------------------------------------------- tasks

function selectTask(taskId: string | null): void {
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
  const steps = mine
    .map((row) => indexOfSnapshot(row.snapshot))
    .filter((index) => index >= 0);
  if (steps.length === 0) {
    setStatus(`${taskLabel(taskId)} has no step on this timeline.`);
    return;
  }
  selectStep(Math.max(...steps));
}

// ------------------------------------------------------------ 待我决定
//
// ## 这是 ARCO 的 authorization constraint，判定者是人（2026-11-05 人类）
//
// "我的架构准确来说就是 CIEL 的 Checkpointed Paired Intervention"——那么这张
// 卡片就不是"一个待办"，而是一条**需要带证据的判断**：这个人批准的那条指令，
// 之后会成为"这个干预值不值得"的样本。所以卡片要给的顺序是：
//
//   1. **这是什么**（capability + 危险程度）；2. **原文**（批的就是这条）；3. **上下文**
//   （哪个 checkpoint 上、谁要的、改哪条路径、什么时候会过期）；4. **为什么来问**
//   （`reason`：哪条判据挡下的）；5. **判定与理由**（comment 会落盘）。
//
// **没有上下文的审批等于点橡皮图章**——所以能拿到的证据全列出来，拿不到的
// 就写明"拿不到"，不装作有。
//
// ## 保守方向（CIEL 的 conservative tie-breaking）
//
// 拿不准时偏向**不批**：危险操作要额外确认，comment 写明了再按；按钮缺失就说
// 清为什么没有，而不是给一个按了会 4xx 的按钮。

function pendingApprovals(): ApprovalRow[] {
  return approvals.filter((row) => row.state === "pending");
}

/**
 * 一条审批单：**能批就批，不能批要说清为什么**。
 *
 * `origin` 是这张单被开出来那一步的快照（`snapshot_id` + 序号），由调用方从
 * 视图里查——`Approval` 自己不带这个字段，所以它按 `submitted_at` 对时间找最近
 * 的一拍。**找不到就写"不知道"**：猜一个 checkpoint 比没有更坏。
 */
function approvalCard(row: ApprovalRow): string {
  const danger = isDestructive(row.capability, row.command);
  const mine = me !== null && row.subject === me.subject;
  const canDecide = me?.administrator === true && !mine;
  const draft = approvalDrafts.get(row.approval_id) ?? "";
  const busy = decidingId === row.approval_id;
  const disabled = busy || decidingId !== null;
  const verb = danger ? "Delete" : "Change";
  const origin = checkpointAt(row.requested_at);

  const gate = canDecide
    ? ""
    : mine
      ? `<p class="ap-gate">你自己的请求——批准要另一个人来（self-review 被内核拒绝）。</p>`
      : `<p class="ap-gate">只有 <code>human:</code> 令牌能批。这个身份批不了，单子还在这里。</p>`;

  // **拒绝在保守方向上还要一步确认**：删除类的单子，理由空着先拒一次是允许的，
  // 但按"批准"必须先写下理由——一次删除的批准，事后要能回答"当时凭什么"
  // （CIEL 的 conservative tie-breaking：没有正证据就 Keep，不该悄悄放行）。
  const needsReason = danger && draft.trim() === "";
  const approveTitle = needsReason
    ? "删除类操作：先在 Comment 里写下凭什么批准它"
    : canDecide ? "" : "这个身份批不了";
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
      <dd>${origin === null
        ? `<span class="ap-unknown">这一步的快照不在当前视图里（不知道它跑在哪条历史上）</span>`
        : `<code title="${esc(origin.snapshot_id)}">${esc(shortId(origin.snapshot_id))}</code>
           <span class="ap-unknown">step ${origin.ordinal}</span>`}</dd>
      <dt>subject</dt>
      <dd><code>${esc(row.subject)}</code>${
        row.subject.startsWith("model:") ? ` <span class="ap-unknown">模型请求</span>` : ""
      }${mine ? ` <span class="ap-unknown">就是你</span>` : ""}</dd>
      <dt>capability</dt>
      <dd><code>${esc(row.capability)}</code>${
        danger ? ` <span class="ap-unknown">删除类 · 只能靠回滚拿回来</span>` : ` <span class="ap-unknown">改内容 · 可回滚</span>`
      }</dd>
      <dt>target</dt>
      <dd><code>${esc(row.target)}</code></dd>
      <dt>asked</dt>
      <dd>${esc(fullTime(row.requested_at))}</dd>
    </dl>
    ${row.reason === "" ? "" : `<p class="ap-reason">为什么来问：${esc(truncate(row.reason, 140))}</p>`}
    ${gate}
    <label class="ap-comment">
      <span>Comment <span class="ap-required">${needsReason ? "删除类必须写理由才能批准" : "落盘，成为以后判断干预值不值得的证据"}</span></span>
      <input type="text" class="ap-comment-input" data-comment="${esc(row.approval_id)}"
             placeholder="为什么批 / 为什么不批" spellcheck="false"
             value="${esc(draft)}"${canDecide ? "" : " disabled"}>
    </label>
    <div class="ap-actions">
      <button class="btn small ap-approve" type="button"
              data-approve="${esc(row.approval_id)}"${approveDisabled ? " disabled" : ""}
              title="${esc(approveTitle)}">
        ${busy ? "Approving…" : `Approve ${verb.toLowerCase()}`}
      </button>
      <button class="btn small ap-deny" type="button"
              data-deny="${esc(row.approval_id)}"${canDecide && !disabled ? "" : " disabled"}
              title="${esc(canDecide ? "拒绝它；理由会落盘" : "这个身份批不了")}">
        Deny
      </button>
      <a class="ap-link" href="/authority" title="Full approval history in the Access face">Access ↗</a>
    </div>
    <p class="ap-cite">digest ${esc(row.command_digest.slice(0, 16))} · ${esc(row.approval_id)}</p>
  </li>`;
}

/** 那一时刻最近的一拍（`at ≤ asked` 里最晚的一条）。**找不到就 `null`。** */
function checkpointAt(asked: number): SnapshotRow | null {
  let best: SnapshotRow | null = null;
  for (const row of snapshots) {
    if (row.at === null || row.at > asked) continue;
    if (best === null || (best.at ?? 0) < row.at) best = row;
  }
  return best;
}

/**
 * **三态**：加载中 / 没取到 / 取到了。
 *
 * `approvalsLoaded === false` 时**绝不说"没有待批"**——那是在替一个失败的
 * 请求下结论。空列表才说"没有待批"，而且说的是"这一刻"（过期是读时算的）。
 */
function paintApprovals(): void {
  const host = byId<HTMLElement>("approvals");
  const count = byId<HTMLElement>("approvals-count");
  if (host === null) return;
  const waiting = pendingApprovals();
  if (count !== null) {
    count.textContent = approvalsLoaded === true && waiting.length > 0
      ? String(waiting.length)
      : "";
  }
  if (approvalsLoaded === null) {
    host.innerHTML = `<p class="empty">Loading approvals…</p>`;
    return;
  }
  if (!approvalsLoaded) {
    host.innerHTML = `<p class="approval-missing">没取到审批列表 — 这里什么都不显示，
      不代表没有待批的请求。内核可能没接审批队列，或者令牌看不了。
      <a class="link" href="/authority">在 Access 里看</a></p>`;
    return;
  }
  const note = decisionNote === "" ? "" : `<p class="ap-note">${esc(decisionNote)}</p>`;
  // **空列表也得看清是谁在看**：没有待批，和"你没权限所以看不到"是两件事。
  const meNote = meFailed
    ? `<p class="ap-gate">你的身份没取到，所以不知道该不该给你按钮——单子照列。</p>`
    : me !== null && !me.administrator
      ? `<p class="ap-gate">这个令牌是 <code>${esc(me.subject)}</code>，不是 <code>human:</code>：看得见，批不了。</p>`
      : "";
  if (waiting.length === 0) {
    host.innerHTML = `<p class="empty">没有待批 — 这一刻没有人在等决定。</p>${note}${meNote}`;
    return;
  }
  const dangerous = waiting.filter((row) => isDestructive(row.capability, row.command)).length;
  const legend = dangerous === 0
    ? `<p class="ap-legend">这批都是改内容的（<code>write</code> / <code>edit</code> / …），撤销靠回滚。</p>`
    : `<p class="ap-legend"><span class="chip ap-kind danger">delete</span> 的红边单子是<b>删除类</b>：
       内容会从这一步之后消失，只能靠回滚快照拿回来。一共 ${dangerous} 张——
       它们必须写上理由才能批准。</p>`;
  host.innerHTML = `
    <p class="ap-legend">批准只对<b>那一条指令</b>有效一次（摘要会在执行前再比一遍）。
      这是一次**人类判定**：理由会落盘，成为"这个干预值不值得"的证据。</p>
    ${legend}
    ${note}
    ${meNote}
    <ul class="ap-list">${waiting.map(approvalCard).join("")}</ul>`;
}

/**
 * 批 / 拒一张单。**先落盘，再重取**——不在这里改内存里的状态，
 * 免得前端显示的状态和 `approvals.jsonl` 投影出来的不一致。
 */
async function decideApproval(
  approvalId: string,
  decision: "approved" | "denied",
): Promise<void> {
  if (decidingId !== null) return;
  decidingId = approvalId;
  decisionNote = "";
  paintApprovals();
  try {
    const comment = approvalDrafts.get(approvalId) ?? "";
    const row = await api.decideApproval(approvalId, decision, comment);
    approvalDrafts.delete(approvalId);
    // **批准 ≠ 执行**：批准只是允许那一条跑一次。跑不跑是人再按一下的事，
    // 所以这里把这句话说出来，而不是顺手 resume（那是替人做决定）。
    decisionNote = decision === "approved"
      ? `批准了 ${row.capability} on ${row.target} —— 只对那条指令有效一次；要真的跑，去 Access 按 Run once。`
      : `拒绝了 ${row.capability} on ${row.target}${comment === "" ? "" : `（${comment}）`}。`;
  } catch (error) {
    decisionNote = `没成功：${describe(error)}`;
    // 失败最常见的原因是"它已经不 pending 了"（别人批过 / 过期了）。
    // 重取一次让列表说真话；这里不猜状态，也不把那一行悄悄划掉。
    await refreshApprovals();
  } finally {
    decidingId = null;
    paintApprovals();
  }
}

/** 只重取待批列表（决定之后、或者别人动过之后）。 */
async function refreshApprovals(): Promise<void> {
  try {
    const listed = await api.approvals("pending");
    approvals = listed.approvals;
    approvalsAt = Date.now() / 1000;
    approvalsLoaded = true;
  } catch {
    approvalsLoaded = false;
  }
}

function toggleInbox(): void {
  inboxOpen = !inboxOpen;
  const old = document.getElementById("inbox");
  if (old !== null) old.outerHTML = inboxMarkup(inboxOpen, tasks);
}

// ------------------------------------------------------------------ events

root.addEventListener("click", (event) => {
  const target = event.target;
  if (!(target instanceof Element)) return;
  if (target.closest("#inbox") !== null) {
    toggleInbox();
    return;
  }
  const action = target.closest<HTMLElement>("[data-act]")?.dataset.act;
  if (action !== undefined) {
    if (action === "prev") stepBy(-1);
    else if (action === "next") stepBy(1);
    else if (action === "play") togglePlay();
    else if (action === "end") goLatest();
    else if (action === "retry-diff") retryDiff();
    return;
  }
  // **回滚按钮**：禁用的时候浏览器根本不会派发点击，所以这里再看一眼
  // "是不是已经站在链尾"——那是"禁用 + 说明"的同一条判据，不能有两套。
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
  const pathButton = target.closest<HTMLElement>("[data-path]");
  if (pathButton !== null) {
    toggleChange(pathButton.dataset.path ?? "");
    return;
  }
  const stepButton = target.closest<HTMLElement>("[data-step]");
  if (stepButton !== null) {
    const index = Number(stepButton.dataset.step);
    if (Number.isFinite(index)) selectStep(index);
    return;
  }
  const taskButton = target.closest<HTMLElement>("[data-task]");
  if (taskButton !== null) {
    const id = taskButton.dataset.task ?? "";
    selectTask(id === "" ? null : id);
    return;
  }
  const approveButton = target.closest<HTMLButtonElement>("[data-approve]");
  if (approveButton !== null) {
    void decideApproval(approveButton.dataset.approve ?? "", "approved");
    return;
  }
  const denyButton = target.closest<HTMLButtonElement>("[data-deny]");
  if (denyButton !== null) {
    void decideApproval(denyButton.dataset.deny ?? "", "denied");
  }
});

/**
 * 备注输入。**只记草稿，不重画**——重画会把 input 重建，光标和正在打的字都没了。
 * 所以输备注这一支不调 `paintApprovals()`，只在提交决定时读草稿。
 */
root.addEventListener("input", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLInputElement)) return;
  if (target.id === "rb-name") {
    // **只记值，不重画**：重画会把光标踢出输入框。
    rollbackName = target.value;
    return;
  }
  if (target.id === "task-filter") {
    taskQuery = target.value;
    paintTasks();
    return;
  }
  if (target.dataset.comment !== undefined) {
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
  if (dim === undefined) return;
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

function isTypingTarget(target: EventTarget | null): boolean {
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

// -------------------------------------------------------------------- data

function applyView(view: ViewWithTick): void {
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

async function load(): Promise<void> {
  try {
    const view = (await api.view(200)) as ViewWithTick;
    applyView(view);
    readFailed = false;
    connected = true;
    status = `${plural(snapshots.length, "snapshot")} · ${plural(executions.length, "execution")} · ${plural(facts.length, "fact")}`;
    // **时间窗是本地过滤**：`/v1/view` 已经是全量快照链，选择一段只是
    // 少看几条——不额外请求、不动历史。窗口为空时退回全时段（否则整页空白，
    // 看起来像"仓库坏了"）。
    snapshots = snapshotsInRange(snapshots, currentRange);
  } catch (error) {
    readFailed = true;
    connected = false;
    status = `offline — ${describe(error)}`;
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
  // **`state=pending`**：收件箱只回答"有没有人在等我"。已批未跑的单子
  // （`approved`）还活在队列里，但它不在"待我决定"这个问题的答案里。
  const [toolResult, grantResult, approvalResult, variantResult, meResult] =
    await Promise.allSettled([
      api.tools(),
      api.grants(),
      api.approvals("pending"),
      api.variants(),
      api.me(),
    ]);
  const failures: string[] = [];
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
    approvalsAt = Date.now() / 1000;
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
  if (failures.length > 0) status = `${status} · ${failures.join(" · ")}`;
  paintShell();
  paintAll();
}

async function probeHealth(): Promise<void> {
  try {
    const response = await fetch("/v1/health", {
      headers: { Authorization: `Bearer ${token}` },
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

async function boot(): Promise<void> {
  await load();
  // **选择带在这里装**：必须在 `paintShell()` 之后——它要挂到页面里那个
  // `#picker-host` 上，而 `paintShell()` 会重写 `#root`。
  ensurePicker();
  await probeHealth();
}

paintShell();
paintAll();
void boot();
