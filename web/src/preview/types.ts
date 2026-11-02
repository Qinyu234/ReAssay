/** `/preview` 的稳定边界：**组件只读 PreviewState，只发 PreviewAction。**
 *
 * 这是纯前端骨架，没有任何 fetch。以后接后端时，替换
 * `createPreviewStore()` 的内部实现即可，渲染层不需要改。
 */

export type Mode = "chat" | "ide";
export type RightTab = "browser" | "tasks" | "publish";
export type Provider = "openai" | "anthropic" | "deepseek" | "local";
export type Effort = "low" | "medium" | "high";
export type TaskStatus = "queued" | "running" | "waiting" | "done";
export type Priority = "low" | "normal" | "high";
export type MessageRole = "user" | "assistant" | "system";
export type DayGroup = "today" | "yesterday" | "earlier";
export type SidebarView = "sessions" | "timeline";
export type TickKind = "read" | "write" | "task" | "verify" | "system";
export type TickRange = "today" | "7d" | "all";
export type TickOutcome = "ok" | "denied" | "partial";

export interface Project {
  id: string;
  name: string;
  path: string;
}

export interface Session {
  id: string;
  projectId: string;
  title: string;
  preview: string;
  time: string;
  day: DayGroup;
}

export interface Attachment {
  id: string;
  name: string;
  size: number;
}

export interface ToolCall {
  name: string;
  target: string;
  status: "ok" | "running" | "denied";
  detail: string;
}

export interface ChatMessage {
  id: string;
  sessionId: string;
  role: MessageRole;
  content: string;
  at: string;
  attachments?: Attachment[];
  tool?: ToolCall;
  taskId?: string;
  thinking?: string;
}

export interface Task {
  id: string;
  projectId: string;
  sessionId: string | null;
  title: string;
  description: string;
  status: TaskStatus;
  priority: Priority;
  executor: string;
  progress: number;
  updatedAt: string;
}

export interface FileNode {
  path: string;
  name: string;
  kind: "file" | "dir";
  children?: FileNode[];
  content?: string;
}

export interface TickFile {
  path: string;
  kind: "added" | "modified" | "removed";
  insertions: number;
  deletions: number;
}

export interface TickRead {
  path: string;
  detail: string;
  bytes: number;
}

/** 一拍 metronome tick：**不是快照列表，是工作区时间线的一个步骤。** */
export interface Tick {
  id: string;
  index: number;
  projectId: string;
  at: number;
  taskId: string;
  taskTitle: string;
  intent: string;
  kind: TickKind;
  title: string;
  summary: string;
  snapshot: string;
  files: TickFile[];
  reads: TickRead[];
  instructionCount: number;
  outcome: TickOutcome;
}

export interface Settings {
  provider: Provider;
  model: string;
  effort: Effort;
}

export interface PreviewState {
  mode: Mode;
  rightTab: RightTab;
  sidebarView: SidebarView;
  projectId: string;
  sessionId: string;
  sessionQuery: string;
  tickQuery: string;
  tickRange: TickRange;
  tickKind: "all" | TickKind;
  tickDate: string;
  tickLimit: number;
  selectedTickId: string | null;
  draft: string;
  attachments: Attachment[];
  settings: Settings;
  projects: Project[];
  sessions: Session[];
  messages: ChatMessage[];
  tasks: Task[];
  ticks: Tick[];
  files: FileNode[];
  openFile: string;
  browserUrl: string;
  taskDetailId: string | null;
  projectMenuOpen: boolean;
}

export type PreviewAction =
  | { type: "mode"; mode: Mode }
  | { type: "right-tab"; tab: RightTab }
  | { type: "sidebar-view"; view: SidebarView }
  | { type: "project"; projectId: string }
  | { type: "project-menu"; open: boolean }
  | { type: "session"; sessionId: string }
  | { type: "new-session" }
  | { type: "search"; query: string }
  | { type: "tick"; tickId: string | null }
  | { type: "tick-range"; range: TickRange }
  | { type: "tick-kind"; kind: "all" | TickKind }
  | { type: "tick-date"; date: string }
  | { type: "tick-more" }
  | { type: "draft"; value: string }
  | { type: "attach"; files: Attachment[] }
  | { type: "detach"; id: string }
  | { type: "send" }
  | { type: "assistant-reply"; sessionId: string; text: string }
  | { type: "settings"; settings: Partial<Settings> }
  | { type: "browser-url"; url: string }
  | {
      type: "publish-task";
      title: string;
      description: string;
      executor: string;
      priority: Priority;
    }
  | { type: "task-detail"; taskId: string | null }
  | { type: "open-file"; path: string };

/** 稳定接口：以后可以用 API 实现同一组方法。 */
export interface PreviewStore {
  getState(): Readonly<PreviewState>;
  dispatch(action: PreviewAction): void;
  /** 输入框这类高频 UI 状态：更新但不触发整体重绘。 */
  setDraft(value: string): void;
  setQuery(value: string): void;
  setTickQuery(value: string): void;
  subscribe(listener: () => void): () => void;
}

export const PROVIDERS: ReadonlyArray<{ id: Provider; label: string }> = [
  { id: "deepseek", label: "DeepSeek" },
  { id: "anthropic", label: "Anthropic" },
  { id: "openai", label: "OpenAI" },
  { id: "local", label: "Local" },
];

export const MODELS: Readonly<Record<Provider, readonly string[]>> = {
  deepseek: ["deepseek-v4", "deepseek-v4-flash"],
  anthropic: ["claude-sonnet-4.5", "claude-haiku-4.5"],
  openai: ["gpt-5.2", "gpt-5.2-mini"],
  local: ["qwen3-coder", "llama-4-scout"],
};

export const EFFORTS: ReadonlyArray<{ id: Effort; label: string }> = [
  { id: "low", label: "Low" },
  { id: "medium", label: "Medium" },
  { id: "high", label: "High" },
];

export const TASK_STATUS_LABEL: Readonly<Record<TaskStatus, string>> = {
  queued: "Queued",
  running: "Running",
  waiting: "Waiting",
  done: "Done",
};
