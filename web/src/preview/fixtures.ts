import type {
  ChatMessage,
  FileNode,
  Project,
  Session,
  Task,
  Tick,
  TickFile,
  TickKind,
  TickOutcome,
  TickRead,
} from "./types.js";

export interface Seed {
  projects: Project[];
  sessions: Session[];
  messages: ChatMessage[];
  tasks: Task[];
  ticks: Tick[];
  files: FileNode[];
  openFile: string;
}

const PROJECTS: Project[] = [
  {
    id: "p_reassay",
    name: "Reassay",
    path: "C:\\Users\\Public\\WorkPlace\\MyAgi",
  },
  {
    id: "p_northstar",
    name: "Northstar Studio",
    path: "C:\\Work\\northstar",
  },
];

const SESSIONS: Session[] = [
  {
    id: "s_audit",
    projectId: "p_reassay",
    title: "Task page & execution audit",
    preview: "Expand every task execution; open one to see the full instruction.",
    time: "10:42",
    day: "today",
  },
  {
    id: "s_fork",
    projectId: "p_reassay",
    title: "Snapshot fork entry point",
    preview: "Fork button sits on the snapshot header; default target is state/forks.",
    time: "09:18",
    day: "today",
  },
  {
    id: "s_docs",
    projectId: "p_reassay",
    title: "Tighten CLI docs",
    preview: "Align 03-kernel §7 commands with the new HTTP routes.",
    time: "Yesterday",
    day: "yesterday",
  },
  {
    id: "s_onboarding",
    projectId: "p_northstar",
    title: "Onboarding copy",
    preview: "First screen keeps one action: create a workspace.",
    time: "Yesterday",
    day: "yesterday",
  },
  {
    id: "s_bench",
    projectId: "p_reassay",
    title: "Eval criteria alignment",
    preview: "Keep bootstrap config and fixed evals recorded separately.",
    time: "Monday",
    day: "earlier",
  },
];

const MESSAGES: ChatMessage[] = [
  {
    id: "m1",
    sessionId: "s_audit",
    role: "user",
    content:
      "Build the task page. Pick a task on the left, read messages in the middle, open files on the right. Get the approval chain working first.",
    at: "10:31",
  },
  {
    id: "m2",
    sessionId: "s_audit",
    role: "assistant",
    content:
      "I'll index existing task/execution records without new auth semantics. Task page stays read-only; execution detail uses a separate audit endpoint.",
    at: "10:32",
    thinking:
      "Task status derives from executions — don't treat task as an auth object. Execution payloads include arguments; fetch on demand so every view frame stays light.",
    tool: {
      name: "read",
      target: "src/reassay/kernel/interface.py",
      status: "ok",
      detail: "Inspect TaskRow / ExecutionRow ordering vs Gateway.submit records.",
    },
  },
  {
    id: "m3",
    sessionId: "s_audit",
    role: "user",
    content: "Executions must open to the full instruction; denied ones must show the reason.",
    at: "10:39",
    attachments: [
      { id: "a1", name: "execution-sample.json", size: 4821 },
    ],
  },
  {
    id: "m4",
    sessionId: "s_audit",
    role: "assistant",
    content:
      "Wired `GET /v1/executions/{id}`. In Tasks on the right each execution expands; denied shows refusal and full args. Tasks themselves hold no status.",
    at: "10:41",
    taskId: "t_inbox",
  },
  {
    id: "m5",
    sessionId: "s_audit",
    role: "system",
    content: "Task published: Add empty state for the task inbox",
    at: "10:42",
  },
  {
    id: "m6",
    sessionId: "s_fork",
    role: "user",
    content: "Open an independent workspace from a historical snapshot without copying the object store.",
    at: "09:12",
  },
  {
    id: "m7",
    sessionId: "s_fork",
    role: "assistant",
    content:
      "Use `git worktree add --detach`, locked under `state/forks/`. Default names get a random suffix so repeat forks don't collide.",
    at: "09:18",
    tool: {
      name: "write",
      target: "state/forks/fork-686d49bb-ca8240",
      status: "ok",
      detail: "Worktree created; original snapshot and object store were not copied.",
    },
  },
  {
    id: "m8",
    sessionId: "s_docs",
    role: "user",
    content: "Add the three new HTTP routes into the 03 docs.",
    at: "Yesterday",
  },
  {
    id: "m9",
    sessionId: "s_docs",
    role: "assistant",
    content:
      "Added `/v1/tasks/{id}`, `/v1/executions/{id}`, and `/v1/snapshots/{id}/forks`, and synced the test count.",
    at: "Yesterday",
  },
  {
    id: "m10",
    sessionId: "s_onboarding",
    role: "user",
    content: "New users should create a workspace first — don't lead with settings.",
    at: "Yesterday",
  },
  {
    id: "m11",
    sessionId: "s_onboarding",
    role: "assistant",
    content:
      "First screen becomes one input + one primary button; provider and model stay in defaults until after create.",
    at: "Yesterday",
  },
  {
    id: "m12",
    sessionId: "s_bench",
    role: "user",
    content: "Keep eval criteria fixed — agents must not rewrite Eval.",
    at: "Monday",
  },
  {
    id: "m13",
    sessionId: "s_bench",
    role: "assistant",
    content:
      "Record Goal / Eval / Policy separately; within one optimize round, Eval is read-only.",
    at: "Monday",
  },
];

const TASKS: Task[] = [
  {
    id: "t_inbox",
    projectId: "p_reassay",
    sessionId: "s_audit",
    title: "Add empty state for the task inbox",
    description:
      "When the task page has no executions, show a clear empty state and keep the Publish task entry.",
    status: "running",
    priority: "high",
    executor: "deepseek-v4",
    progress: 62,
    updatedAt: "2 minutes ago",
  },
  {
    id: "t_fork",
    projectId: "p_reassay",
    sessionId: "s_fork",
    title: "Show fork results in the right panel",
    description: "After a successful fork, show target path, commit, and file count — not a toast island.",
    status: "waiting",
    priority: "normal",
    executor: "claude-sonnet-4.5",
    progress: 30,
    updatedAt: "12 minutes ago",
  },
  {
    id: "t_docs",
    projectId: "p_reassay",
    sessionId: "s_docs",
    title: "Tighten CLI docs",
    description: "Cross-check §7 commands with HTTP routes; add one minimal startup example.",
    status: "queued",
    priority: "low",
    executor: "Unassigned",
    progress: 0,
    updatedAt: "1 hour ago",
  },
  {
    id: "t_verify",
    projectId: "p_reassay",
    sessionId: "s_audit",
    title: "Verify session switching",
    description: "After switching sessions, execution list, draft, and right panel must all update.",
    status: "done",
    priority: "normal",
    executor: "deepseek-v4",
    progress: 100,
    updatedAt: "Yesterday",
  },
];

const INTERFACE_PY = `"""L6 ingress contract: one instruction in, one record out."""

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class ExecutionRow:
    execution_id: str
    task_id: str | None
    capability: str
    target: str
    status: str
    refusal: str
    detail: str
    action_id: str
    snapshot: str
    at: float


class Gateway:
    def submit(self, instruction: Instruction) -> Result:
        execution_id = f"exec_{secrets.token_hex(8)}"
        result = self._kernel.submit(instruction.to_request())
        self._tasks.record(execution_id=execution_id, task_id=instruction.task_id)
        return replace(result, execution_id=execution_id)
`;

const TASKS_PY = `"""task is a human-readable index, not authorization."""


def task_status(statuses: tuple[ExecutionStatus, ...]) -> str:
    if not statuses:
        return "open"
    if ExecutionStatus.HANGUP in statuses:
        return "hangup"
    if ExecutionStatus.DENIED in statuses or ExecutionStatus.FAILED in statuses:
        return "failed"
    return "succeeded"
`;

const MAIN_TS = `import { createPreviewStore } from "./store.js";
import { render } from "./render.js";

const store = createPreviewStore();
const root = document.querySelector("#preview");

function paint(): void {
  root.innerHTML = render(store.getState());
}

store.subscribe(paint);
paint();
`;

const KERNEL_DOC = `## Tasks and execution records

task is an index, not authorization. One instruction maps to one execution;
execution_id is minted before auth, so denied still has an id.

- POST /v1/tasks
- GET  /v1/tasks/{id}
- GET  /v1/executions/{id}
- POST /v1/snapshots/{id}/forks
`;

const FILES: FileNode[] = [
  {
    path: "src",
    name: "src",
    kind: "dir",
    children: [
      {
        path: "src/kernel",
        name: "kernel",
        kind: "dir",
        children: [
          {
            path: "src/kernel/interface.py",
            name: "interface.py",
            kind: "file",
            content: INTERFACE_PY,
          },
          {
            path: "src/kernel/tasks.py",
            name: "tasks.py",
            kind: "file",
            content: TASKS_PY,
          },
        ],
      },
      {
        path: "src/web",
        name: "web",
        kind: "dir",
        children: [
          {
            path: "src/web/main.ts",
            name: "main.ts",
            kind: "file",
            content: MAIN_TS,
          },
        ],
      },
    ],
  },
  {
    path: "docs",
    name: "docs",
    kind: "dir",
    children: [
      {
        path: "docs/03-kernel.md",
        name: "03-kernel.md",
        kind: "file",
        content: KERNEL_DOC,
      },
    ],
  },
];

function f(
  path: string,
  insertions: number,
  deletions: number,
  kind: TickFile["kind"] = "modified",
): TickFile {
  return { path, kind, insertions, deletions };
}

function r(path: string, detail: string, bytes: number): TickRead {
  return { path, detail, bytes };
}

interface TickSpec {
  projectId?: string;
  minutes: number;
  taskId: string;
  taskTitle: string;
  intent: string;
  kind: TickKind;
  title: string;
  summary: string;
  files?: TickFile[];
  reads?: TickRead[];
  instructions?: number;
  outcome?: TickOutcome;
}

const TICK_SPECS: TickSpec[] = [
  {
    minutes: 2,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "write",
    title: "Task page empty state and publish entry",
    summary: "With no executions, stop showing a blank pane; keep publish entry in the right panel.",
    files: [f("web/src/preview/render.ts", 42, 6), f("web/src/preview/style.css", 28, 0)],
    instructions: 3,
  },
  {
    minutes: 8,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "read",
    title: "Read task / execution record shape",
    summary: "Confirm which TaskRow and ExecutionRow fields the task page can use directly.",
    reads: [
      r("src/reassay/kernel/interface.py", "TaskRow / ExecutionRow vs submit record order", 18240),
      r("src/reassay/kernel/tasks.py", "task status derivation rules", 9216),
    ],
    instructions: 2,
  },
  {
    minutes: 15,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "write",
    title: "Wire task page into right-panel tabs",
    summary: "Split task list, execution detail, and publish into three right-panel views.",
    files: [f("web/src/preview/render.ts", 63, 12), f("web/src/preview/main.ts", 18, 4)],
    instructions: 4,
  },
  {
    minutes: 24,
    taskId: "t_fork",
    taskTitle: "Show fork results in the right panel",
    intent: "fork-result-panel",
    kind: "read",
    title: "Read fork return values",
    summary: "Confirm Gateway.fork returns name / path / commit / snapshot_id.",
    reads: [
      r("src/reassay/kernel/interface.py", "ForkRow and _fork_name safety constraints", 16400),
    ],
    instructions: 1,
  },
  {
    minutes: 37,
    taskId: "t_fork",
    taskTitle: "Show fork results in the right panel",
    intent: "fork-result-panel",
    kind: "write",
    title: "Land fork results in the right panel",
    summary: "Stop toast-only feedback; right panel shows path, commit, and file list.",
    files: [f("web/src/preview/render.ts", 21, 3), f("web/src/preview/style.css", 34, 2)],
    instructions: 2,
  },
  {
    minutes: 52,
    taskId: "t_docs",
    taskTitle: "Tighten CLI docs",
    intent: "docs-cli-sync",
    kind: "read",
    title: "Read §7 of the 03 docs",
    summary: "Check startup commands and the new HTTP route wording.",
    reads: [r("docs/03-kernel.md", "§7.1–§7.3 startup and desktop shell sections", 24800)],
    instructions: 1,
  },
  {
    minutes: 68,
    taskId: "t_verify",
    taskTitle: "Verify session switching",
    intent: "session-switch",
    kind: "write",
    title: "Verify session-switch landing",
    summary: "Refresh task detail after session switch so the previous session does not linger.",
    files: [f("web/src/preview/main.ts", 9, 5)],
    instructions: 2,
  },
  {
    minutes: 86,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "read",
    title: "Read right-panel structure",
    summary: "Confirm how Browser / Tasks / Publish tabs switch.",
    reads: [r("web/src/preview/render.ts", "rightPanel and three-tab render branches", 12800)],
    instructions: 1,
  },
  {
    minutes: 110,
    taskId: "t_docs",
    taskTitle: "Tighten CLI docs",
    intent: "docs-cli-sync",
    kind: "write",
    title: "Document /preview run notes",
    summary: "Spell out the pure-frontend shell boundary: no backend API calls.",
    files: [f("docs/03-kernel.md", 12, 1), f("README.md", 4, 2)],
    instructions: 2,
  },
  {
    minutes: 140,
    taskId: "t_fork",
    taskTitle: "Show fork results in the right panel",
    intent: "fork-result-panel",
    kind: "read",
    title: "Read worktree failure classes",
    summary: "Separate no-commit, target-exists, and git-not-on-PATH cases.",
    reads: [
      r("src/reassay/kernel/git_history.py", "fork GitError branches", 7600),
      r("src/reassay/kernel/server.py", "409 fork_failed mapping", 5430),
    ],
    instructions: 2,
  },
  {
    minutes: 175,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "write",
    title: "Add empty states to the task page",
    summary: "No-task, no-execution, and no-search-match each get clear copy.",
    files: [f("web/src/preview/render.ts", 17, 0)],
    instructions: 1,
  },
  {
    minutes: 215,
    taskId: "t_verify",
    taskTitle: "Verify session switching",
    intent: "session-switch",
    kind: "write",
    title: "New session title follows first message",
    summary: "Title is no longer always New session; take the first user message only.",
    files: [f("web/src/preview/store.ts", 8, 1)],
    instructions: 1,
  },
  {
    minutes: 260,
    taskId: "t_docs",
    taskTitle: "Tighten CLI docs",
    intent: "docs-cli-sync",
    kind: "read",
    title: "Read task-index tests",
    summary: "Confirm tasks / executions survive a state-dir reopen.",
    reads: [r("tests/test_kernel_tasks.py", "assertions after reopening the state dir", 6800)],
    instructions: 1,
  },
  {
    minutes: 320,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "write",
    title: "Expandable right-panel task detail",
    summary: "Click a task card to expand status, executor, progress, and linked session.",
    files: [f("web/src/preview/render.ts", 31, 2), f("web/src/preview/style.css", 44, 0)],
    instructions: 3,
  },
  {
    minutes: 1500,
    taskId: "t_verify",
    taskTitle: "Verify session switching",
    intent: "session-switch",
    kind: "read",
    title: "Read session–project binding",
    summary: "Confirm how the first session is chosen when switching projects.",
    reads: [r("web/src/preview/store.ts", "project / session state transitions", 4200)],
    instructions: 1,
  },
  {
    minutes: 1620,
    taskId: "t_docs",
    taskTitle: "Tighten CLI docs",
    intent: "docs-cli-sync",
    kind: "write",
    title: "Add /preview screenshots",
    summary: "Put chat and IDE screenshots into the 03 docs.",
    files: [f("docs/03-kernel.md", 4, 0), f("docs/assets/preview.png", 1, 0, "added")],
    instructions: 1,
  },
  {
    minutes: 1740,
    taskId: "t_fork",
    taskTitle: "Show fork results in the right panel",
    intent: "fork-result-panel",
    kind: "write",
    title: "Random suffix on default fork names",
    summary: "Repeat forks of the same snapshot no longer collide with existing worktrees.",
    files: [f("src/reassay/kernel/interface.py", 6, 2), f("tests/test_kernel_server.py", 9, 0)],
    instructions: 2,
  },
  {
    minutes: 1860,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "read",
    title: "Read /preview mock shape",
    summary: "Confirm the stable boundary between fixtures and store.",
    reads: [r("web/src/preview/types.ts", "PreviewState / PreviewAction / PreviewStore", 3900)],
    instructions: 1,
  },
  {
    minutes: 1980,
    taskId: "t_verify",
    taskTitle: "Verify session switching",
    intent: "session-switch",
    kind: "write",
    title: "Empty state when search has no hits",
    summary: "Show clear copy when the left search has no matches.",
    files: [f("web/src/preview/render.ts", 3, 1)],
    instructions: 1,
    outcome: "partial",
  },
  {
    minutes: 2100,
    taskId: "t_docs",
    taskTitle: "Tighten CLI docs",
    intent: "docs-cli-sync",
    kind: "read",
    title: "Read README directory tree",
    summary: "Confirm where preview sources sit in the directory tree.",
    reads: [r("README.md", "directory tree and test-count section", 5400)],
    instructions: 1,
  },
  {
    minutes: 3000,
    taskId: "t_fork",
    taskTitle: "Show fork results in the right panel",
    intent: "fork-result-panel",
    kind: "read",
    title: "Read snapshot commit index",
    summary: "Confirm checkpoint is required before fork.",
    reads: [r("src/reassay/kernel/git_history.py", "commit_for / snapshot_from_commit", 15200)],
    instructions: 1,
  },
  {
    minutes: 4320,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "write",
    title: "Task page first cut",
    summary: "Draw the task list and right-panel detail first.",
    files: [f("web/src/preview/render.ts", 72, 0), f("web/src/preview/style.css", 58, 0)],
    instructions: 4,
    outcome: "partial",
  },
  {
    minutes: 5760,
    taskId: "t_verify",
    taskTitle: "Verify session switching",
    intent: "session-switch",
    kind: "read",
    title: "Read default session selection",
    summary: "Confirm refresh selects the most recent session.",
    reads: [r("web/src/preview/store.ts", "state.sessionId initialization", 3100)],
    instructions: 1,
  },
  {
    minutes: 7200,
    taskId: "t_docs",
    taskTitle: "Tighten CLI docs",
    intent: "docs-cli-sync",
    kind: "write",
    title: "Document the stable boundary",
    summary: "Note that PreviewStore is the swap point before a backend lands.",
    files: [f("web/src/preview/README.md", 12, 0, "added")],
    instructions: 1,
  },
  // A few ticks for the other project so the timeline is not empty after project switch.
  {
    projectId: "p_northstar",
    minutes: 6,
    taskId: "t_onboarding",
    taskTitle: "Onboarding copy",
    intent: "onboarding-copy",
    kind: "write",
    title: "First screen keeps one action",
    summary: "Provider and model stay in defaults until after create.",
    files: [f("web/src/preview/fixtures.ts", 14, 3)],
    instructions: 2,
  },
  {
    projectId: "p_northstar",
    minutes: 33,
    taskId: "t_onboarding",
    taskTitle: "Onboarding copy",
    intent: "onboarding-copy",
    kind: "read",
    title: "Read existing onboarding flow",
    summary: "Confirm which steps can move later into settings.",
    reads: [r("docs/03-kernel.md", "startup and workspace sections", 7200)],
    instructions: 1,
  },
  {
    projectId: "p_northstar",
    minutes: 1500,
    taskId: "t_onboarding",
    taskTitle: "Onboarding copy",
    intent: "onboarding-copy",
    kind: "write",
    title: "Drop settings guidance from copy",
    summary: "First screen shows no provider/model picker.",
    files: [f("web/src/preview/render.ts", 9, 6)],
    instructions: 1,
  },
  {
    projectId: "p_northstar",
    minutes: 3000,
    taskId: "t_onboarding",
    taskTitle: "Onboarding copy",
    intent: "onboarding-copy",
    kind: "verify",
    title: "Confirm first screen has one primary button",
    summary: "Empty and post-create states each have only one primary action.",
    files: [f("web/src/preview/main.ts", 4, 0)],
    instructions: 1,
  },
];

const TICKS: Tick[] = (() => {
  const now = Math.floor(Date.now() / 1000);
  const sorted = [...TICK_SPECS].sort((a, b) => a.minutes - b.minutes);
  let reassayIndex = 486;
  let northstarIndex = 128;
  return sorted.map((spec, position) => {
    const projectId = spec.projectId ?? "p_reassay";
    const index = projectId === "p_reassay" ? --reassayIndex : --northstarIndex;
    return {
      id: `tick_${index}`,
      index,
      projectId,
      at: now - spec.minutes * 60,
      taskId: spec.taskId,
      taskTitle: spec.taskTitle,
      intent: spec.intent,
      kind: spec.kind,
      title: spec.title,
      summary: spec.summary,
      snapshot: `snap_${(0x4a1f00 + position * 91).toString(16)}`,
      files: spec.files ?? [],
      reads: spec.reads ?? [],
      instructionCount: spec.instructions ?? 1,
      outcome: spec.outcome ?? "ok",
    };
  });
})();

export function createSeed(): Seed {
  return {
    projects: PROJECTS,
    sessions: SESSIONS,
    messages: MESSAGES,
    tasks: TASKS,
    ticks: TICKS,
    files: FILES,
    openFile: "src/kernel/interface.py",
  };
}
