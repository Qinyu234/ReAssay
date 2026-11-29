import type { ApiError } from "./api.js";

export type JsonPrimitive = string | number | boolean | null;
export type JsonValue = JsonPrimitive | JsonValue[] | { [key: string]: JsonValue };
export type PageName = "workspace" | "brief" | "config";
export type BriefView = "dialogue" | "tape" | "lineage";
export type LoadStatus = "idle" | "loading" | "loaded" | "stale" | "failed";
export type MutationPhase = "pending" | "succeeded" | "failed" | "unknown";
export type RetryPolicy = "none" | "precondition" | "idempotency";
export type MutationKind = "create-workspace" | "execute" | "undo" | "create-session" | "append" | "send" | "archive" | "create-configuration" | "add-revision";

export interface Timestamp {
  wall_ms: number;
  counter: number;
  node: string;
}

export interface ApiRequestOptions {
  method?: "GET" | "POST";
  body?: unknown;
}

export interface Workspace {
  id: string;
  name: string;
  root: string;
  registered_at: Timestamp;
}

export interface Project {
  id: string;
  name: string;
  description: string;
  workspace_ids: string[];
  created_at: Timestamp;
  updated_at: Timestamp;
}

export interface ProviderSettings {
  provider: string;
  base_url: string;
  model: string;
  api_key_env: string;
  temperature: number | null;
  max_tokens: number | null;
}

export interface ToolPolicy {
  allow_workspace_tools: boolean;
  max_tool_rounds: number;
}

export interface Revision {
  number: number;
  system_prompt: string;
  provider: ProviderSettings;
  tools: ToolPolicy;
  extensions: { [key: string]: string };
  created_at: Timestamp;
}

export interface Configuration {
  id: string;
  name: string;
  created_at: Timestamp;
  revisions: Revision[];
}

export interface PathState {
  exists: boolean;
  kind: string;
  size: number;
  mode: number;
  sha256: string;
}

export interface Inverse {
  kind: string;
  backup: string;
  before: PathState;
  after: PathState;
  source_path: string;
  target_path: string;
  previous_len: number;
}

export interface Failure {
  code: string;
  message: string;
}

export interface Atom {
  id: string;
  kind: string;
  stage_index: number;
  paths: string[];
  status: string;
  started_at: Timestamp | null;
  prepared_at: Timestamp | null;
  finished_at: Timestamp | null;
  inverse: Inverse | null;
  result: JsonValue | null;
  failure: Failure | null;
}

export interface Stage {
  index: number;
  raw: string;
  command: string;
  status: string;
  atoms: Atom[];
  failure: Failure | null;
}

export interface Operation {
  id: string;
  workspace_id: string;
  source: string;
  sequence: number;
  status: string;
  started_at: Timestamp;
  finished_at: Timestamp | null;
  stages: Stage[];
  undone_by: string;
  undo_of: string;
}

export interface Session {
  id: string;
  title: string;
  project_id: string;
  workspace_id: string;
  state: string;
  next_seq: number;
  created_at: Timestamp;
  archived_at: Timestamp | null;
}

export interface EventPayload {
  raw: JsonValue;
  valid: boolean;
  id: string;
  seq: number;
  title: string;
  project_id: string;
  workspace_id: string;
  content: string;
  turn_id: string;
  key_hash: string;
  request_hash: string;
  boundary_seq: number;
  configuration_id: string;
  configuration_revision: number;
  outcome: string;
  stage: string;
  code: string;
  message: string;
  tool_call_id: string;
  name: string;
  arguments: string;
  operation_id: string;
}

export interface SessionEvent {
  id: string;
  session_id: string;
  seq: number;
  turn_id: string;
  kind: string;
  timestamp: Timestamp;
  payload: JsonValue;
}

export interface Match {
  event: SessionEvent;
  excerpt: string;
}

export interface SessionView {
  session: Session;
  events: SessionEvent[];
}

export interface TurnFailure {
  stage: string;
  outcome: string;
  code: string;
  message: string;
}

export interface Turn {
  id: string;
  session_id: string;
  idempotency_key_hash: string;
  request_hash: string;
  boundary_seq: number;
  configuration_id: string;
  configuration_revision: number;
  workspace_id: string;
  status: string;
  started_at: Timestamp;
  finished_at: Timestamp | null;
  failure: TurnFailure | null;
}

export interface LoadResult<T> {
  status: LoadStatus;
  value: T;
  error?: ApiError;
}

export interface Selection<T> {
  requestedID: string | null;
  generation: number;
  result: LoadResult<T | null>;
}

export interface EventWindow {
  firstSeq: number;
  lastSeq: number;
  nextSeq: number;
  highWaterSeq: number;
  limit: number;
  hasOlder: boolean;
  hasNewer: boolean;
  loadingOlder: boolean;
}

export interface Draft {
  sessionID: string;
  content: string;
  key: string;
  token: string;
}

export interface MutationRequestSnapshot {
  kind: MutationKind;
  path: string;
  body: unknown;
  targetID: string;
  draftToken: string | null;
  retryPolicy: RetryPolicy;
}

export interface MutationLifecycle {
  id: number;
  kind: MutationKind;
  targetID: string;
  phase: MutationPhase;
  request: MutationRequestSnapshot;
  error?: ApiError;
  reconciled: boolean;
}
export interface RouteState {
  section: PageName;
  id: string;
}

export interface AppState {
  section: PageName;
  view: BriefView; initialized: boolean;
  cursor: number;
  projectID: string | null; route: RouteState;
  workspaces: LoadResult<Workspace[]>;
  projects: LoadResult<Project[]>;
  configurations: LoadResult<Configuration[]>;
  sessions: LoadResult<Session[]>;
  workspaceSelection: Selection<Workspace>;
  sessionSelection: Selection<Session>;
  configurationSelection: Selection<Configuration>;
  operationID: string | null;
  editPath: string | null;
  operationReturnedCount: number;
  operationHistoryCapped: boolean;
  operations: LoadResult<Operation[]>;
  events: LoadResult<SessionEvent[]>;
  eventWindow: EventWindow;
  grep: LoadResult<Match[]>;
  grepQuery: string;
  draft: Draft | null;
  busy: MutationLifecycle | null;
  lastMutation: MutationLifecycle | null;
  error: ApiError | null;
  reloadGeneration: number;
  mutationGeneration: number;
  operationRequestGeneration: number;
  eventRequestGeneration: number;
  grepRequestGeneration: number;
}

export interface DialogField {
  name: string;
  label: string;
  type: "text" | "number" | "textarea" | "select";
  required?: boolean;
  value?: string;
  placeholder?: string;
  options?: Array<string | { value: string; label: string }>;
}
