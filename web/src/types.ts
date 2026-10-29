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

export interface ViewState {
  current: string;
  paths: string[];
  snapshots: SnapshotRow[];
  pending: PendingRow[];
  facts: FactRow[];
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

export interface InstructionResult {
  status: "ok" | "denied" | "failed";
  snapshot: string;
  action_id: string;
  grant_id: string | null;
  detail: string;
  refusal: string;
  feedback: Feedback | null;
  artifact: string | null;
  trace: { trace_id: string; span_id: string };
}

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
}
