export interface ChangeRow {
  kind: "added" | "modified" | "removed";
  path: string;
  before_blob: string | null;
  after_blob: string | null;
}

export interface VersionRow {
  path: string;
  blob: string;
}

export interface SnapshotRow {
  ordinal: number;
  snapshot_id: string;
  parent: string | null;
  /** 这个快照被写出来的时刻（Unix 秒）。**旧快照没有，是 `null`**。 */
  at: number | null;
  paths: string[];
  versions: VersionRow[];
  changes: ChangeRow[];
}

export interface PendingRow {
  action_id: string;
  capability: string;
  target: string;
  actor: string;
  state: string;
  updated_at: number;
  note: string | null;
}

export interface FactRow {
  seq: number;
  kind: string;
  subject: string;
  snapshot: string;
  at: number;
  payload: string;
}

export interface TaskRow {
  task_id: string;
  name: string;
  created_at: number;
  status: "open" | "succeeded" | "failed" | "hangup";
  executions: number;
}

export interface ExecutionRow {
  execution_id: string;
  task_id: string | null;
  capability: string;
  target: string;
  status: "succeeded" | "failed" | "denied" | "hangup";
  refusal: string;
  detail: string;
  action_id: string;
  snapshot: string;
  at: number;
}

export interface ViewState {
  current: string;
  paths: string[];
  snapshots: SnapshotRow[];
  pending: PendingRow[];
  facts: FactRow[];
  tasks: TaskRow[];
  executions: ExecutionRow[];
}

export interface TaskDetail {
  task: TaskRow;
  executions: ExecutionRow[];
}

export interface ExecutionDetail extends ExecutionRow {
  instruction: Instruction;
}

export interface ForkResult {
  name: string;
  snapshot_id: string;
  commit: string;
  path: string;
}

/**
 * **从这一拍 fork 一条新线**（`POST /v1/snapshots/{id}/forks`）。
 *
 * 这是"回滚"在这个产品里的唯一形态：父线一个字节不动，新线是 `forks/<name>/`
 * 里的一棵**能继续执行**的树（manifest + 自己的链 + 自己的拍）。
 * 与 `export` 不同——那个只是把文件铺出来，不能继续跑。
 */
export interface RollbackForkResult {
  /** 新线的名字（= `forks/` 下的目录名）。 */
  fork: string;
  /** 绝对路径：`<state>/forks/<fork>`。 */
  path: string;
  /** manifest 的路径。**没有它，这棵树自解释不了。** */
  manifest: string;
  /** 分叉点：从哪一拍长出来的。 */
  base_snapshot: string;
  base_ordinal: number;
  created_at: number;
  paths: string[];
  /** 新线**现在的链头**。还没写过东西时就是分叉点本身。 */
  snapshot: string;
  ordinal: number;
}

export interface Feedback {
  kind: string;
  path: string;
  base_snapshot: string;
  current_snapshot: string;
  expected_blob: string | null;
  actual_blob: string | null;
  retryable: boolean;
  detail: string;
}

/** **最小重放指令**（06 §9）：把这次改变重做一遍，加它依据的基线快照。 */
export interface Replay {
  base: string;
  final: string;
  /** 最短指令文本（可能多条）。 */
  commands: string[];
  steps: { command: string; summary: string }[];
}

export interface InstructionResult {
  status: "ok" | "denied" | "failed";
  snapshot: string;
  action_id: string;
  execution_id: string;
  grant_id: string | null;
  detail: string;
  refusal: string;
  /** 机器可读的失败原因（`path_not_found` / `line_out_of_range` …）。 */
  reason: string | null;
  feedback: Feedback | null;
  artifact: string | null;
  /** `read` 的文本结果；二进制或非读动作为 `null`。 */
  data: string | null;
  /** 只对改世界的成功动作有值；其余为 `null`。 */
  replay: Replay | null;
  trace: { trace_id: string; span_id: string };
}

/** **前端唯一的输出**：一个 user_id + 一段指令文本。 */
export interface CommandRequest {
  user_id: string;
  command: string;
  task_id?: string | null;
}

/** 审计记录里的一条执行。前端**只读**，从不构造它。 */
export interface Instruction {
  contract?: number;
  source: "human" | "model" | "tool" | "environment";
  subject: string;
  capability: string;
  target: string;
  arguments: Record<string, string>;
  version?: number | null;
  snapshot: string | null;
  expected_blob: string | null;
  idempotency_key?: string | null;
  trace?: string | null;
  task_id?: string | null;
  /** 原始指令文本：**每一步都靠它复原**。 */
  command?: string | null;
}

/** `GET /v1/me`：**身份是服务端从令牌查出来的**，前端的自称不算数。 */
export interface Me {
  subject: string;
  administrator: boolean;
}

/** 一行授权（`GET /v1/grants`）。`active` 是"这一刻还算不算数"。 */
export interface GrantRow {
  grant_id: string;
  subject: string;
  capability: string;
  version: number;
  paths: string[];
  issued_by: string;
  issued_at: number;
  expires_at: number;
  max_cost: number;
  snapshot: string | null;
  revoked_at: number | null;
  active: boolean;
}

export interface GrantList {
  count: number;
  grants: GrantRow[];
}

export interface IssueGrantRequest {
  subject: string;
  capability: string;
  paths: string[];
  hours: number;
  max_cost?: number;
}

/** 一行令牌。**没有明文，也没有摘要**——明文只在创建时出现一次。 */
export interface TokenRow {
  token_id: string;
  name: string;
  subject: string;
  issued_by: string;
  issued_at: number;
  expires_at: number;
  revoked_at: number | null;
}

export interface TokenList {
  count: number;
  tokens: TokenRow[];
}

export interface IssuedToken {
  token: TokenRow;
  secret: string;
}

export interface ToolRow {
  prefix: string;
  capability: string;
  permission: string;
  mutates: boolean;
  observes: boolean;
  summary: string;
}

export interface ToolList {
  count: number;
  tools: ToolRow[];
}

/** 一张待批准请求（事件投影出来的状态，**不是字段**）。 */
export interface ApprovalRow {
  approval_id: string;
  action_id: string;
  command: string;
  command_digest: string;
  capability: string;
  target: string;
  subject: string;
  requested_at: number;
  expires_at: number;
  reason: string;
  state:
    | "pending"
    | "approved"
    | "consumed"
    | "denied"
    | "revoked"
    | "cancelled"
    | "expired";
  decision: string | null;
  decided_by: string | null;
  decided_at: number | null;
  comment: string;
  consumed_at: number | null;
  consume_result: string | null;
}

export interface ApprovalList {
  count: number;
  state: string;
  approvals: ApprovalRow[];
}

/** 一条检索命中：**内容在哪一拍、哪个路径**（U-3 的坐标）。 */
export interface SearchHit {
  digest: string;
  path: string;
  tick: number;
  snapshot: string;
  snippet: string;
}

export interface SearchList {
  query: string;
  count: number;
  hits: SearchHit[];
}

/** 一条仓库（一个状态目录）。**"这次跑在哪条历史上"由它回答。** */
export interface RepoEntry {
  name: string;
  path: string;
  paths: string[];
  current: boolean;
  exists: boolean;
}

export interface RepoList {
  current: string;
  repos: RepoEntry[];
}

export interface RepoSelectResult {
  current: string;
  changed: boolean;
  repo?: RepoEntry;
}

/** 时间窗里的快照（`GET /v1/snapshots?since=&until=`）。 */
export interface SnapshotMoment {
  ordinal: number;
  snapshot_id: string;
  at: number | null;
}

export interface SnapshotMomentList {
  since: number | null;
  until: number | null;
  count: number;
  snapshots: SnapshotMoment[];
}

// ---------------------------------------------------------------- experiments

/** 拟合数据里的一行（`kernel/experiment.py` 的 `from_rows`）。 */
export interface FitRow {
  command: string;
  /** 绝对时刻（秒）。与 `delta_ms` 二选一。 */
  at?: number;
  /** 相对上一条的间隔（毫秒）。给了就以它为准。 */
  delta_ms?: number;
  subject?: string;
  /** `true` 排出 `REFUSE` 而不是 `ACT`——被拒也是模式的一部分。 */
  refused?: boolean;
  reason?: string;
}

export interface ExperimentRequest {
  base: string;
  name?: string;
  dataset?: {
    kind: "history" | "fit";
    /** `kind=fit` 时二选一。 */
    rows?: FitRow[];
    benchmark?: unknown;
    detail?: string;
    /** `kind=history`：只重放这些 task（`tasks.jsonl` 的 id）。 */
    tasks?: string[];
    /** `kind=history`：时间窗（Unix 秒或 ISO，两端含）。 */
    since?: number | string;
    until?: number | string;
  };
  /** **变量 = 变体名**。HTTP 只收名字：表外的名字一律拒，不收代码。 */
  variables?: { variant: string; name?: string; replaces?: string[] }[];
  ticks?: number;
}

/**
 * 一个可选变体（`GET /v1/experiments/variants`）。
 *
 * `documented` 是这个变体**存在的理由**：换上它之后，什么可观察地为真。
 * 面板要把它显示出来，否则用户只能看到一串不认识的名字。
 */
export interface VariantRow {
  name: string;
  capability: string;
  documented: string;
}

export interface VariantList {
  count: number;
  variants: VariantRow[];
}

/**
 * 一条臂的**客观**统计。
 *
 * 没有一个数字需要价值判断：改了哪些文件、增删几行、几步、几次被拒。
 * 准确率 / 胜率**不在这里**——那需要一个"期望结果"，是另一件事。
 */
export interface ArmStats {
  steps: number;
  refused: number;
  changed_files: number;
  added: number;
  removed: number;
  modified: number;
  lines_added: number;
  lines_removed: number;
}

/** 内容级差异的一行（`experiments.diff_detail`）。 */
export interface DiffDetailRow {
  path: string;
  kind: "added" | "removed" | "modified";
  before_lines: number;
  after_lines: number;
  lines_added: number;
  lines_removed: number;
  truncated: boolean;
}

export interface ArmRow {
  variable: string | null;
  baseline: boolean;
  stats: ArmStats;
  /** 与基线是不是**同一条轨迹**（按内容判，不按改了哪个文件判）。 */
  diverged: boolean;
  detail: string;
  outcome: {
    fork: string;
    base_snapshot: string;
    result_snapshot: string;
    children: number;
    changed: boolean;
    changes: { path: string; kind: string }[];
    schedule: unknown;
    conclusion: unknown;
    results: { status: string; refusal: string; detail: string; snapshot: string }[];
  };
  diff?: DiffDetailRow[];
}

export interface ExperimentResult {
  name: string;
  base: string;
  mode: string;
  dataset: { kind: string; detail: string };
  /** 基线自己就有差异 ⇒ 这个起点上的重跑本身不稳定，对比要打折看。 */
  unstable: boolean;
  arms: ArmRow[];
}
