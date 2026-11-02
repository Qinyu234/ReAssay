// src/preview/fixtures.ts
var PROJECTS = [
  {
    id: "p_reassay",
    name: "Reassay",
    path: "C:\\Users\\Public\\WorkPlace\\MyAgi"
  },
  {
    id: "p_northstar",
    name: "Northstar Studio",
    path: "C:\\Work\\northstar"
  }
];
var SESSIONS = [
  {
    id: "s_audit",
    projectId: "p_reassay",
    title: "Task page & execution audit",
    preview: "Expand every task execution; open one to see the full instruction.",
    time: "10:42",
    day: "today"
  },
  {
    id: "s_fork",
    projectId: "p_reassay",
    title: "Snapshot fork entry point",
    preview: "Fork button sits on the snapshot header; default target is state/forks.",
    time: "09:18",
    day: "today"
  },
  {
    id: "s_docs",
    projectId: "p_reassay",
    title: "Tighten CLI docs",
    preview: "Align 03-kernel \xA77 commands with the new HTTP routes.",
    time: "Yesterday",
    day: "yesterday"
  },
  {
    id: "s_onboarding",
    projectId: "p_northstar",
    title: "Onboarding copy",
    preview: "First screen keeps one action: create a workspace.",
    time: "Yesterday",
    day: "yesterday"
  },
  {
    id: "s_bench",
    projectId: "p_reassay",
    title: "Eval criteria alignment",
    preview: "Keep bootstrap config and fixed evals recorded separately.",
    time: "Monday",
    day: "earlier"
  }
];
var MESSAGES = [
  {
    id: "m1",
    sessionId: "s_audit",
    role: "user",
    content: "Build the task page. Pick a task on the left, read messages in the middle, open files on the right. Get the approval chain working first.",
    at: "10:31"
  },
  {
    id: "m2",
    sessionId: "s_audit",
    role: "assistant",
    content: "I'll index existing task/execution records without new auth semantics. Task page stays read-only; execution detail uses a separate audit endpoint.",
    at: "10:32",
    thinking: "Task status derives from executions \u2014 don't treat task as an auth object. Execution payloads include arguments; fetch on demand so every view frame stays light.",
    tool: {
      name: "read",
      target: "src/reassay/kernel/interface.py",
      status: "ok",
      detail: "Inspect TaskRow / ExecutionRow ordering vs Gateway.submit records."
    }
  },
  {
    id: "m3",
    sessionId: "s_audit",
    role: "user",
    content: "Executions must open to the full instruction; denied ones must show the reason.",
    at: "10:39",
    attachments: [
      { id: "a1", name: "execution-sample.json", size: 4821 }
    ]
  },
  {
    id: "m4",
    sessionId: "s_audit",
    role: "assistant",
    content: "Wired `GET /v1/executions/{id}`. In Tasks on the right each execution expands; denied shows refusal and full args. Tasks themselves hold no status.",
    at: "10:41",
    taskId: "t_inbox"
  },
  {
    id: "m5",
    sessionId: "s_audit",
    role: "system",
    content: "Task published: Add empty state for the task inbox",
    at: "10:42"
  },
  {
    id: "m6",
    sessionId: "s_fork",
    role: "user",
    content: "Open an independent workspace from a historical snapshot without copying the object store.",
    at: "09:12"
  },
  {
    id: "m7",
    sessionId: "s_fork",
    role: "assistant",
    content: "Use `git worktree add --detach`, locked under `state/forks/`. Default names get a random suffix so repeat forks don't collide.",
    at: "09:18",
    tool: {
      name: "write",
      target: "state/forks/fork-686d49bb-ca8240",
      status: "ok",
      detail: "Worktree created; original snapshot and object store were not copied."
    }
  },
  {
    id: "m8",
    sessionId: "s_docs",
    role: "user",
    content: "Add the three new HTTP routes into the 03 docs.",
    at: "Yesterday"
  },
  {
    id: "m9",
    sessionId: "s_docs",
    role: "assistant",
    content: "Added `/v1/tasks/{id}`, `/v1/executions/{id}`, and `/v1/snapshots/{id}/forks`, and synced the test count.",
    at: "Yesterday"
  },
  {
    id: "m10",
    sessionId: "s_onboarding",
    role: "user",
    content: "New users should create a workspace first \u2014 don't lead with settings.",
    at: "Yesterday"
  },
  {
    id: "m11",
    sessionId: "s_onboarding",
    role: "assistant",
    content: "First screen becomes one input + one primary button; provider and model stay in defaults until after create.",
    at: "Yesterday"
  },
  {
    id: "m12",
    sessionId: "s_bench",
    role: "user",
    content: "Keep eval criteria fixed \u2014 agents must not rewrite Eval.",
    at: "Monday"
  },
  {
    id: "m13",
    sessionId: "s_bench",
    role: "assistant",
    content: "Record Goal / Eval / Policy separately; within one optimize round, Eval is read-only.",
    at: "Monday"
  }
];
var TASKS = [
  {
    id: "t_inbox",
    projectId: "p_reassay",
    sessionId: "s_audit",
    title: "Add empty state for the task inbox",
    description: "When the task page has no executions, show a clear empty state and keep the Publish task entry.",
    status: "running",
    priority: "high",
    executor: "deepseek-v4",
    progress: 62,
    updatedAt: "2 minutes ago"
  },
  {
    id: "t_fork",
    projectId: "p_reassay",
    sessionId: "s_fork",
    title: "Show fork results in the right panel",
    description: "After a successful fork, show target path, commit, and file count \u2014 not a toast island.",
    status: "waiting",
    priority: "normal",
    executor: "claude-sonnet-4.5",
    progress: 30,
    updatedAt: "12 minutes ago"
  },
  {
    id: "t_docs",
    projectId: "p_reassay",
    sessionId: "s_docs",
    title: "Tighten CLI docs",
    description: "Cross-check \xA77 commands with HTTP routes; add one minimal startup example.",
    status: "queued",
    priority: "low",
    executor: "Unassigned",
    progress: 0,
    updatedAt: "1 hour ago"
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
    updatedAt: "Yesterday"
  }
];
var INTERFACE_PY = `"""L6 ingress contract: one instruction in, one record out."""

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
var TASKS_PY = `"""task is a human-readable index, not authorization."""


def task_status(statuses: tuple[ExecutionStatus, ...]) -> str:
    if not statuses:
        return "open"
    if ExecutionStatus.HANGUP in statuses:
        return "hangup"
    if ExecutionStatus.DENIED in statuses or ExecutionStatus.FAILED in statuses:
        return "failed"
    return "succeeded"
`;
var MAIN_TS = `import { createPreviewStore } from "./store.js";
import { render } from "./render.js";

const store = createPreviewStore();
const root = document.querySelector("#preview");

function paint(): void {
  root.innerHTML = render(store.getState());
}

store.subscribe(paint);
paint();
`;
var KERNEL_DOC = `## Tasks and execution records

task is an index, not authorization. One instruction maps to one execution;
execution_id is minted before auth, so denied still has an id.

- POST /v1/tasks
- GET  /v1/tasks/{id}
- GET  /v1/executions/{id}
- POST /v1/snapshots/{id}/forks
`;
var FILES = [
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
            content: INTERFACE_PY
          },
          {
            path: "src/kernel/tasks.py",
            name: "tasks.py",
            kind: "file",
            content: TASKS_PY
          }
        ]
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
            content: MAIN_TS
          }
        ]
      }
    ]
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
        content: KERNEL_DOC
      }
    ]
  }
];
function f(path, insertions, deletions, kind = "modified") {
  return { path, kind, insertions, deletions };
}
function r(path, detail, bytes) {
  return { path, detail, bytes };
}
var TICK_SPECS = [
  {
    minutes: 2,
    taskId: "t_inbox",
    taskTitle: "Add empty state for the task inbox",
    intent: "task-inbox",
    kind: "write",
    title: "Task page empty state and publish entry",
    summary: "With no executions, stop showing a blank pane; keep publish entry in the right panel.",
    files: [f("web/src/preview/render.ts", 42, 6), f("web/src/preview/style.css", 28, 0)],
    instructions: 3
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
      r("src/reassay/kernel/tasks.py", "task status derivation rules", 9216)
    ],
    instructions: 2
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
    instructions: 4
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
      r("src/reassay/kernel/interface.py", "ForkRow and _fork_name safety constraints", 16400)
    ],
    instructions: 1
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
    instructions: 2
  },
  {
    minutes: 52,
    taskId: "t_docs",
    taskTitle: "Tighten CLI docs",
    intent: "docs-cli-sync",
    kind: "read",
    title: "Read \xA77 of the 03 docs",
    summary: "Check startup commands and the new HTTP route wording.",
    reads: [r("docs/03-kernel.md", "\xA77.1\u2013\xA77.3 startup and desktop shell sections", 24800)],
    instructions: 1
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
    instructions: 2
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
    instructions: 1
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
    instructions: 2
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
      r("src/reassay/kernel/server.py", "409 fork_failed mapping", 5430)
    ],
    instructions: 2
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
    instructions: 1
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
    instructions: 1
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
    instructions: 1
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
    instructions: 3
  },
  {
    minutes: 1500,
    taskId: "t_verify",
    taskTitle: "Verify session switching",
    intent: "session-switch",
    kind: "read",
    title: "Read session\u2013project binding",
    summary: "Confirm how the first session is chosen when switching projects.",
    reads: [r("web/src/preview/store.ts", "project / session state transitions", 4200)],
    instructions: 1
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
    instructions: 1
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
    instructions: 2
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
    instructions: 1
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
    outcome: "partial"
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
    instructions: 1
  },
  {
    minutes: 3e3,
    taskId: "t_fork",
    taskTitle: "Show fork results in the right panel",
    intent: "fork-result-panel",
    kind: "read",
    title: "Read snapshot commit index",
    summary: "Confirm checkpoint is required before fork.",
    reads: [r("src/reassay/kernel/git_history.py", "commit_for / snapshot_from_commit", 15200)],
    instructions: 1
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
    outcome: "partial"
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
    instructions: 1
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
    instructions: 1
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
    instructions: 2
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
    instructions: 1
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
    instructions: 1
  },
  {
    projectId: "p_northstar",
    minutes: 3e3,
    taskId: "t_onboarding",
    taskTitle: "Onboarding copy",
    intent: "onboarding-copy",
    kind: "verify",
    title: "Confirm first screen has one primary button",
    summary: "Empty and post-create states each have only one primary action.",
    files: [f("web/src/preview/main.ts", 4, 0)],
    instructions: 1
  }
];
var TICKS = (() => {
  const now2 = Math.floor(Date.now() / 1e3);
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
      at: now2 - spec.minutes * 60,
      taskId: spec.taskId,
      taskTitle: spec.taskTitle,
      intent: spec.intent,
      kind: spec.kind,
      title: spec.title,
      summary: spec.summary,
      snapshot: `snap_${(4857600 + position * 91).toString(16)}`,
      files: spec.files ?? [],
      reads: spec.reads ?? [],
      instructionCount: spec.instructions ?? 1,
      outcome: spec.outcome ?? "ok"
    };
  });
})();
function createSeed() {
  return {
    projects: PROJECTS,
    sessions: SESSIONS,
    messages: MESSAGES,
    tasks: TASKS,
    ticks: TICKS,
    files: FILES,
    openFile: "src/kernel/interface.py"
  };
}

// src/preview/types.ts
var PROVIDERS = [
  { id: "deepseek", label: "DeepSeek" },
  { id: "anthropic", label: "Anthropic" },
  { id: "openai", label: "OpenAI" },
  { id: "local", label: "Local" }
];
var MODELS = {
  deepseek: ["deepseek-v4", "deepseek-v4-flash"],
  anthropic: ["claude-sonnet-4.5", "claude-haiku-4.5"],
  openai: ["gpt-5.2", "gpt-5.2-mini"],
  local: ["qwen3-coder", "llama-4-scout"]
};
var EFFORTS = [
  { id: "low", label: "Low" },
  { id: "medium", label: "Medium" },
  { id: "high", label: "High" }
];
var TASK_STATUS_LABEL = {
  queued: "Queued",
  running: "Running",
  waiting: "Waiting",
  done: "Done"
};

// src/preview/render.ts
function esc(value) {
  return value.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");
}
function inline(text) {
  const escaped = esc(text);
  return escaped.replace(/`([^`]+)`/g, "<code>$1</code>");
}
function rich(text) {
  return text.split(/\n{2,}/).map((part) => `<p>${inline(part).replaceAll("\n", "<br>")}</p>`).join("");
}
function sizeText(size) {
  if (size < 1024) return `${size} B`;
  return `${(size / 1024).toFixed(1)} KB`;
}
function providerLabel(id) {
  return PROVIDERS.find((item) => item.id === id)?.label ?? id;
}
function effortLabel(id) {
  return EFFORTS.find((item) => item.id === id)?.label ?? id;
}
function projectOf(state) {
  return state.projects.find((item) => item.id === state.projectId) ?? state.projects[0];
}
function sessionOf(state) {
  return state.sessions.find((item) => item.id === state.sessionId) ?? state.sessions[0];
}
function statusClass(status) {
  return `pv-status-${status}`;
}
function statusDot(status) {
  return `<span class="pv-dot ${statusClass(status)}"></span>`;
}
function topbar(state) {
  return `<header class="pv-top">
    <div class="pv-brand">
      <span class="pv-logo">m.</span>
      <span class="pv-name">reassay</span>
      <span class="pv-preview">PREVIEW</span>
    </div>
    <div class="pv-mode-switch" role="tablist" aria-label="Work mode">
      <button class="pv-mode ${state.mode === "chat" ? "active" : ""}"
        data-mode="chat" role="tab" aria-selected="${state.mode === "chat"}">Chat</button>
      <button class="pv-mode ${state.mode === "ide" ? "active" : ""}"
        data-mode="ide" role="tab" aria-selected="${state.mode === "ide"}">IDE</button>
    </div>
    <div class="pv-top-right">
      <a class="pv-back" href="/">Back to workbench</a>
      <span class="pv-local"><i></i>Local shell</span>
      <span class="pv-avatar small">Q</span>
    </div>
  </header>`;
}
function projectPicker(state) {
  const project = projectOf(state);
  const options = state.projects.map(
    (item) => `<button class="pv-project-option ${item.id === project?.id ? "active" : ""}"
        data-project-id="${esc(item.id)}">
        <span>${esc(item.name)}</span>
        <small>${esc(item.path)}</small>
      </button>`
  ).join("");
  return `<div class="pv-project-wrap">
    <button class="pv-project-btn" data-project-toggle="true">
      <span class="pv-project-mark">${esc((project?.name ?? "P").slice(0, 1))}</span>
      <span class="pv-project-copy">
        <b>${esc(project?.name ?? "No project")}</b>
        <small>${esc(project?.path ?? "")}</small>
      </span>
      <span class="pv-chevron">\u2304</span>
    </button>
    ${state.projectMenuOpen ? `<div class="pv-project-menu">${options}</div>` : ""}
  </div>`;
}
function sessionList(state) {
  const query = state.sessionQuery.trim().toLowerCase();
  const sessions = state.sessions.filter(
    (item) => item.projectId === state.projectId && (query === "" || item.title.toLowerCase().includes(query) || item.preview.toLowerCase().includes(query))
  );
  const groups = [
    { key: "today", label: "Today" },
    { key: "yesterday", label: "Yesterday" },
    { key: "earlier", label: "Earlier" }
  ];
  const body = groups.map((group) => {
    const rows = sessions.filter((item) => item.day === group.key).map(
      (item) => `<button class="pv-session ${item.id === state.sessionId ? "active" : ""}"
            data-session-id="${esc(item.id)}">
            <span class="pv-session-title">${esc(item.title)}</span>
            <span class="pv-session-preview">${esc(item.preview)}</span>
            <span class="pv-session-time">${esc(item.time)}</span>
          </button>`
    ).join("");
    if (rows === "") return "";
    return `<div class="pv-session-group"><div class="pv-group-label">${group.label}</div>${rows}</div>`;
  }).join("");
  return body === "" ? `<div class="pv-empty small">No matching sessions.</div>` : body;
}
function sidebar(state) {
  const body = state.sidebarView === "timeline" ? timelineSidebar(state) : `<button class="pv-new-session" data-new-session="true">
          <span>\uFF0B</span> New session
        </button>
        <label class="pv-search">
          <span>\u2315</span>
          <input id="session-search" placeholder="Search sessions" spellcheck="false"
            value="${esc(state.sessionQuery)}">
        </label>
        <div class="pv-session-list" id="session-list">${sessionList(state)}</div>`;
  return `<aside class="pv-sidebar">
    ${projectPicker(state)}
    ${viewSwitch(state)}
    ${body}
    <div class="pv-sidebar-foot">
      <span class="pv-avatar tiny">Q</span>
      <span><b>Local preview</b><small>mock data \xB7 no API calls</small></span>
      <span class="pv-foot-dot"></span>
    </div>
  </aside>`;
}
function messageHTML(state, message) {
  if (message.role === "system") {
    return `<div class="pv-system">${esc(message.content)}</div>`;
  }
  if (message.role === "user") {
    const attachments = (message.attachments ?? []).map(
      (file) => `<span class="pv-attachment">\u25A4 ${esc(file.name)} <small>${sizeText(file.size)}</small></span>`
    ).join("");
    return `<div class="pv-msg user">
      <div class="pv-msg-body">
        <div class="pv-bubble">${rich(message.content)}</div>
        ${attachments ? `<div class="pv-msg-files">${attachments}</div>` : ""}
        <div class="pv-msg-meta">You \xB7 ${esc(message.at)}</div>
      </div>
      <span class="pv-avatar human">You</span>
    </div>`;
  }
  const task = message.taskId ? state.tasks.find((item) => item.id === message.taskId) : void 0;
  const taskCard2 = task === void 0 ? "" : `<button class="pv-task-link" data-task-link="${esc(task.id)}">
          <span class="pv-dot ${statusClass(task.status)}"></span>
          <span><b>${esc(task.title)}</b><small>Task \xB7 ${TASK_STATUS_LABEL[task.status]}</small></span>
          <span class="pv-link-arrow">\u2192</span>
        </button>`;
  const tool = message.tool === void 0 ? "" : `<div class="pv-tool">
          <span class="pv-tool-icon">\u2318</span>
          <span class="pv-tool-copy">
            <span><b>${esc(message.tool.name)}</b> <code>${esc(message.tool.target)}</code></span>
            <small>${esc(message.tool.detail)}</small>
          </span>
          <span class="pv-tool-state ${message.tool.status}">${message.tool.status === "ok" ? "Done" : message.tool.status === "running" ? "Running" : "Denied"}</span>
        </div>`;
  const thinking = message.thinking === void 0 ? "" : `<details class="pv-thinking">
          <summary>Thought for 12s \xB7 effort ${effortLabel(state.settings.effort)}</summary>
          <p>${esc(message.thinking)}</p>
        </details>`;
  return `<div class="pv-msg assistant">
    <span class="pv-avatar agent">m.</span>
    <div class="pv-msg-body">
      <div class="pv-msg-head"><b>Reassay</b><span>${esc(message.at)}</span></div>
      ${thinking}
      <div class="pv-msg-text">${rich(message.content)}</div>
      ${tool}
      ${taskCard2}
    </div>
  </div>`;
}
function composer(state) {
  const attachments = state.attachments.map(
    (file) => `<span class="pv-attachment">\u25A4 ${esc(file.name)}
        <small>${sizeText(file.size)}</small>
        <button type="button" data-detach="${esc(file.id)}" aria-label="Remove attachment">\xD7</button>
      </span>`
  ).join("");
  const models = MODELS[state.settings.provider].map(
    (model) => `<option value="${esc(model)}" ${model === state.settings.model ? "selected" : ""}>${esc(model)}</option>`
  ).join("");
  return `<div class="pv-composer-wrap">
    <div class="pv-composer">
      ${attachments ? `<div class="pv-composer-files">${attachments}</div>` : ""}
      <textarea id="composer-input" rows="3" spellcheck="false"
        placeholder="Message Reassay\u2026 (Enter to send, Shift+Enter for newline)">${esc(state.draft)}</textarea>
      <div class="pv-composer-bar">
        <div class="pv-composer-tools">
          <button type="button" class="pv-chip-btn" id="attach">+ Attach</button>
          <input type="file" id="file-input" multiple hidden>
          <label class="pv-select"><span>provider</span>
            <select id="provider">
              ${PROVIDERS.map(
    (item) => `<option value="${item.id}" ${item.id === state.settings.provider ? "selected" : ""}>${item.label}</option>`
  ).join("")}
            </select>
          </label>
          <label class="pv-select"><span>Model</span>
            <select id="model">${models}</select>
          </label>
          <label class="pv-select"><span>Effort</span>
            <select id="effort">
              ${EFFORTS.map(
    (item) => `<option value="${item.id}" ${item.id === state.settings.effort ? "selected" : ""}>${item.label}</option>`
  ).join("")}
            </select>
          </label>
        </div>
        <button type="button" class="pv-send" id="send">Send <span>\u21B5</span></button>
      </div>
      <div class="pv-composer-hint">Shell preview: messages stay on this page; no model calls.</div>
    </div>
  </div>`;
}
function chat(state) {
  const session = sessionOf(state);
  const project = projectOf(state);
  const messages = state.messages.filter(
    (item) => item.sessionId === session?.id
  );
  const body = messages.length === 0 ? `<div class="pv-empty-chat">
          <div class="pv-empty-mark">m.</div>
          <h2>Start with a question</h2>
          <p>Pure frontend shell. Pick a direction, or type below.</p>
          <div class="pv-prompts">
            <button data-prompt="Check the task page empty state">Check the task page empty state</button>
            <button data-prompt="Show fork results in the right panel">Show fork results in the right panel</button>
            <button data-prompt="Summarize this round of API changes">Summarize this round of API changes</button>
          </div>
        </div>` : `<div class="pv-day">Today</div>${messages.map((message) => messageHTML(state, message)).join("")}`;
  return `<main class="pv-chat">
    <header class="pv-chat-head">
      <div>
        <div class="pv-kicker">${esc(project?.name ?? "")} / SESSION</div>
        <h1>${esc(session?.title ?? "New session")}</h1>
      </div>
      <div class="pv-chat-meta">
        <span class="pv-chip">${esc(providerLabel(state.settings.provider))}</span>
        <span class="pv-chip">${esc(state.settings.model)}</span>
        <span class="pv-chip">Effort ${effortLabel(state.settings.effort)}</span>
        <button class="pv-icon-btn" title="More">\u22EF</button>
      </div>
    </header>
    <div class="pv-chat-scroll" id="chat-scroll">
      <div class="pv-chat-inner">${body}</div>
    </div>
    ${composer(state)}
  </main>`;
}
function tickDetail(state, tick) {
  const outcome = tick.outcome === "ok" ? "Done" : tick.outcome === "denied" ? "Denied" : "Partial";
  const files = tick.files.length === 0 ? `<div class="pv-empty small">No file changes in this tick.</div>` : tick.files.map(
    (file) => `<div class="pv-file-row">
              <span class="pv-file-kind ${file.kind}">${file.kind === "added" ? "Added" : file.kind === "removed" ? "Removed" : "Modified"}</span>
              <code>${esc(file.path)}</code>
              <span class="pv-diffstat">${file.insertions ? `+${file.insertions}` : ""} ${file.deletions ? `\u2212${file.deletions}` : ""}</span>
            </div>`
  ).join("");
  const reads = tick.reads.length === 0 ? `<div class="pv-empty small">No reads in this tick.</div>` : tick.reads.map(
    (read) => `<div class="pv-read-row">
              <code>${esc(read.path)}</code>
              <span>${esc(read.detail)}</span>
              <small>${(read.bytes / 1024).toFixed(1)} KB</small>
            </div>`
  ).join("");
  return `<main class="pv-tick-detail">
    <header class="pv-tick-head">
      <button class="pv-back-chip" data-tick-back="true">\u2190 Back to chat</button>
      <div class="pv-kicker">TICK #${tick.index} \xB7 ${dayLabel(tick.at)} ${timeText(tick.at)} \xB7 <code>${esc(tick.snapshot)}</code></div>
      <h1>${esc(tick.title)}</h1>
      <p class="pv-tick-sub">${esc(tick.summary)}</p>
      <div class="pv-tick-chips">
        <span class="pv-chip">Task \xB7 ${esc(tick.taskTitle)}</span>
        <span class="pv-chip">intent \xB7 ${esc(tick.intent)}</span>
        <span class="pv-chip">${TICK_KIND_LABEL[tick.kind]}</span>
        <span class="pv-chip ${tick.outcome === "ok" ? "ok" : "warn"}">${outcome}</span>
      </div>
    </header>
    <div class="pv-tick-scroll">
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>Changed files</h3><span>${tick.files.length}</span></div>
        <div class="pv-rows">${files}</div>
      </div>
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>Reads</h3><span>${tick.reads.length}</span></div>
        <div class="pv-rows">${reads}</div>
      </div>
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>Tick record</h3><span>tick #${tick.index}</span></div>
        <div class="pv-kv"><span>Instructions</span><b>${tick.instructionCount}</b></div>
        <div class="pv-kv"><span>Outcome</span><b>${outcome}</b></div>
        <div class="pv-kv"><span>Snapshot</span><code>${esc(tick.snapshot)}</code></div>
        <div class="pv-kv"><span>task / intent</span><code>${esc(tick.taskId)} \xB7 ${esc(tick.intent)}</code></div>
      </div>
    </div>
  </main>`;
}
function browser(state) {
  return `<div class="pv-browser">
    <form class="pv-browser-bar" id="browser-form">
      <button type="button" class="pv-icon-btn" title="Back">\u2190</button>
      <button type="button" class="pv-icon-btn" title="Forward">\u2192</button>
      <button type="submit" class="pv-icon-btn" title="Open">\u21BB</button>
      <input id="browser-url" value="${esc(state.browserUrl)}" spellcheck="false"
        aria-label="Address">
      <button type="submit" class="pv-go">Open</button>
    </form>
    <div class="pv-browser-stage">
      <div class="pv-web-page">
        <div class="pv-web-top"><span>PREVIEW PAGE</span><span>No network</span></div>
        <div class="pv-web-kicker">REASSAY / LOCAL</div>
        <h2>Ship the UI first,<br>then the workflow.</h2>
        <p>This is a <code>${esc(state.browserUrl)}</code> local placeholder. Real browser and file preview will use this right panel.</p>
        <div class="pv-web-grid">
          <div><b>Task tracking</b><span>See running, waiting, and done tasks.</span></div>
          <div><b>Publish task</b><span>Fill title and notes; it lands in the task list.</span></div>
          <div><b>IDE</b><span>Top switch opens file tree + editor + terminal.</span></div>
        </div>
        <div class="pv-web-foot">Shell placeholder \xB7 replace when real pages land</div>
      </div>
    </div>
  </div>`;
}
function taskCard(task) {
  const priority = { low: "Low", normal: "Medium", high: "High" }[task.priority];
  return `<div class="pv-task ${task.status}" data-task-id="${esc(task.id)}" role="button" tabindex="0">
    <div class="pv-task-top">
      ${statusDot(task.status)}
      <b>${esc(task.title)}</b>
      <span class="pv-task-status ${statusClass(task.status)}">${TASK_STATUS_LABEL[task.status]}</span>
    </div>
    <p>${esc(task.description)}</p>
    <div class="pv-task-meta">${esc(task.executor)} \xB7 priority ${priority} \xB7 ${esc(task.updatedAt)}</div>
    <div class="pv-progress"><i style="width:${task.progress}%"></i></div>
  </div>`;
}
function taskDetail(state) {
  const task = state.tasks.find((item) => item.id === state.taskDetailId);
  if (task === void 0) return "";
  const session = state.sessions.find((item) => item.id === task.sessionId);
  return `<div class="pv-task-detail">
    <div class="pv-detail-head"><span>Task detail</span>
      <button class="pv-icon-btn" data-task-close="true" aria-label="Close">\xD7</button>
    </div>
    <h3>${esc(task.title)}</h3>
    <p>${esc(task.description)}</p>
    <div class="pv-kv"><span>Status</span><b>${TASK_STATUS_LABEL[task.status]}</b></div>
    <div class="pv-kv"><span>Executor</span><b>${esc(task.executor)}</b></div>
    <div class="pv-kv"><span>Progress</span><b>${task.progress}%</b></div>
    <div class="pv-kv"><span>ID</span><code>${esc(task.id)}</code></div>
    ${session ? `<button class="pv-ghost wide" data-session-id="${esc(session.id)}">Open linked session</button>` : ""}
  </div>`;
}
function tasks(state) {
  const rows = state.tasks.filter(
    (item) => item.projectId === state.projectId
  );
  const counts = {
    running: rows.filter((item) => item.status === "running").length,
    waiting: rows.filter((item) => item.status === "waiting").length,
    queued: rows.filter((item) => item.status === "queued").length
  };
  return `<div class="pv-tasks">
    <div class="pv-panel-head">
      <div><div class="pv-kicker">TASK TRACKING</div><h2>Task tracking</h2></div>
      <button class="pv-ghost" data-goto-publish="true">+ Publish</button>
    </div>
    <div class="pv-task-summary">
      <span><b>${counts.running}</b> running</span>
      <span><b>${counts.waiting}</b> waiting</span>
      <span><b>${counts.queued}</b> queued</span>
    </div>
    <div class="pv-task-list">
      ${rows.length === 0 ? `<div class="pv-empty small">No tasks in this project yet.</div>` : rows.map(taskCard).join("")}
    </div>
    ${taskDetail(state)}
  </div>`;
}
function publish(state) {
  return `<div class="pv-publish">
    <div class="pv-panel-head">
      <div><div class="pv-kicker">TASK PUBLISH</div><h2>Publish task</h2></div>
      <span class="pv-chip">Shell</span>
    </div>
    <p class="pv-panel-sub">Publishing adds it to this project\u2019s task list and leaves a system message in the session.</p>
    <form id="publish-form">
      <label class="pv-field"><span>Title</span>
        <input id="publish-title" placeholder="e.g. Add empty state for the task inbox" autocomplete="off">
      </label>
      <label class="pv-field"><span>Description</span>
        <textarea id="publish-desc" rows="4" placeholder="What to do and how to accept it"></textarea>
      </label>
      <div class="pv-field-row">
        <label class="pv-field"><span>Executor</span>
          <select id="publish-executor">
            <option>deepseek-v4</option>
            <option>claude-sonnet-4.5</option>
            <option>gpt-5.2</option>
            <option>Unassigned</option>
          </select>
        </label>
        <label class="pv-field"><span>Priority</span>
          <select id="publish-priority">
            <option value="normal" selected>Medium</option>
            <option value="high">High</option>
            <option value="low">Low</option>
          </select>
        </label>
      </div>
      <div class="pv-form-error" id="publish-error" hidden>Title and description are required.</div>
      <button type="submit" class="pv-primary wide">Publish task</button>
    </form>
    <div class="pv-publish-note">Shell only inserts the task into the right list \u2014 no executor, no backend write.</div>
  </div>`;
}
function rightPanel(state) {
  const tabs = [
    { id: "browser", label: "Browser" },
    { id: "tasks", label: "Tasks" },
    { id: "publish", label: "Publish" }
  ];
  const body = state.rightTab === "browser" ? browser(state) : state.rightTab === "tasks" ? tasks(state) : publish(state);
  return `<aside class="pv-right">
    <div class="pv-right-tabs" role="tablist">
      ${tabs.map(
    (tab) => `<button class="pv-right-tab ${state.rightTab === tab.id ? "active" : ""}"
            data-rtab="${tab.id}" role="tab" aria-selected="${state.rightTab === tab.id}">${tab.label}</button>`
  ).join("")}
    </div>
    <div class="pv-right-body">${body}</div>
  </aside>`;
}
function tree(nodes, openFile, depth = 0) {
  return nodes.map((node) => {
    if (node.kind === "dir") {
      return `<div class="pv-tree-dir" style="padding-left:${depth * 14}px">
          <span class="pv-tree-caret">\u2304</span><span>${esc(node.name)}</span>
        </div>${tree(node.children ?? [], openFile, depth + 1)}`;
    }
    return `<button class="pv-tree-file ${node.path === openFile ? "active" : ""}"
        data-file-path="${esc(node.path)}" style="padding-left:${depth * 14 + 16}px">
        <span>${node.name.endsWith(".py") ? "Py" : node.name.endsWith(".md") ? "Md" : "Ts"}</span>
        ${esc(node.name)}
      </button>`;
  }).join("");
}
function findFile(nodes, path) {
  for (const node of nodes) {
    if (node.path === path) return node;
    const nested = findFile(node.children ?? [], path);
    if (nested !== void 0) return nested;
  }
  return void 0;
}
function highlight(line) {
  const escaped = esc(line);
  const trimmed = line.trimStart();
  if (trimmed.startsWith("#") || trimmed.startsWith("//")) {
    return `<span class="pv-code-comment">${escaped}</span>`;
  }
  return escaped;
}
function editor(state) {
  const file = findFile(state.files, state.openFile);
  const lines = (file?.content ?? "").split("\n");
  return `<main class="pv-ide-main">
    <div class="pv-editor-tabs">
      <div class="pv-editor-tab active"><span>${file?.name.endsWith(".py") ? "Py" : "Md"}</span>${esc(file?.name ?? "No file open")}<span>\xD7</span></div>
      <div class="pv-editor-spacer"></div>
      <span class="pv-editor-path">${esc(file?.path ?? "")}</span>
    </div>
    <div class="pv-editor-body">
      <div class="pv-gutter">${lines.map((_, index) => `<span>${index + 1}</span>`).join("")}</div>
      <pre class="pv-code">${lines.map((line) => `<span class="pv-code-line">${highlight(line) || " "}</span>`).join("")}</pre>
    </div>
    <div class="pv-statusbar">
      <span>Python</span><span>UTF-8</span><span>Ln 1, Col 1</span>
      <span class="pv-statusbar-spacer"></span><span>Shell \xB7 read-only</span>
    </div>
    <div class="pv-terminal">
      <div class="pv-terminal-head"><span>Terminal</span><span>\u2304</span></div>
      <pre><span class="pv-term-prompt">reassay@preview</span> <span class="pv-term-path">~/MyAgi</span>
$ uv run python -m reassay.kernel.server --state .state --paths docs --open
Reassay  http://127.0.0.1:60368
token    v4PK\u2022\u2022\u2022\u2022
state    C:\\Users\\Public\\WorkPlace\\MyAgi\\.state
<b>E2E OK</b> \xB7 697 tests: 695 passed, 2 skipped</pre>
    </div>
  </main>`;
}
function ideExplorer(state) {
  const project = projectOf(state);
  return `<aside class="pv-explorer">
    ${projectPicker(state)}
    <div class="pv-explorer-head"><span class="pv-kicker">EXPLORER</span><span>${esc(project?.name ?? "")}</span></div>
    <div class="pv-tree">${tree(state.files, state.openFile)}</div>
    <div class="pv-sidebar-foot">
      <span class="pv-avatar tiny">Q</span>
      <span><b>Read-only shell</b><small>No real filesystem</small></span>
      <span class="pv-foot-dot"></span>
    </div>
  </aside>`;
}
function ide(state) {
  return `${ideExplorer(state)}${editor(state)}`;
}
function renderPreview(state) {
  const tick = state.ticks.find(
    (item) => item.id === state.selectedTickId && item.projectId === state.projectId
  );
  const center = state.mode === "chat" ? tick === void 0 ? chat(state) : tickDetail(state, tick) : "";
  return `<div class="pv-app" data-mode="${state.mode}">
    ${topbar(state)}
    <div class="pv-shell">
      ${state.mode === "chat" ? sidebar(state) : ide(state)}
      ${center}
      ${rightPanel(state)}
    </div>
  </div>`;
}
function renderSessionList(state) {
  return sessionList(state);
}
var TICK_KIND_LABEL = {
  read: "Read",
  write: "Write",
  task: "Task",
  verify: "Verify",
  system: "System"
};
var TICK_RANGE_LABEL = {
  today: "Today",
  "7d": "7 days",
  all: "All"
};
function timeText(at) {
  return new Date(at * 1e3).toLocaleTimeString("en-US", {
    hour: "2-digit",
    minute: "2-digit"
  });
}
function dayLabel(at) {
  const date = new Date(at * 1e3);
  const now2 = /* @__PURE__ */ new Date();
  const start = new Date(now2.getFullYear(), now2.getMonth(), now2.getDate());
  const startOfDay = new Date(
    date.getFullYear(),
    date.getMonth(),
    date.getDate()
  );
  const diff = Math.round((start.getTime() - startOfDay.getTime()) / 864e5);
  if (diff === 0) return "Today";
  if (diff === 1) return "Yesterday";
  return `${date.toLocaleString("en-US", { month: "short" })} ${date.getDate()}`;
}
function localDate(at) {
  const date = new Date(at * 1e3);
  const pad = (value) => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}
function filteredTicks(state) {
  const query = state.tickQuery.trim().toLowerCase();
  const now2 = Date.now();
  const startOfToday = /* @__PURE__ */ new Date();
  startOfToday.setHours(0, 0, 0, 0);
  const start = state.tickRange === "today" ? startOfToday.getTime() : state.tickRange === "7d" ? now2 - 7 * 864e5 : Number.NEGATIVE_INFINITY;
  return state.ticks.filter((tick) => tick.projectId === state.projectId).filter(
    (tick) => state.tickDate === "" ? tick.at * 1e3 >= start : localDate(tick.at) === state.tickDate
  ).filter(
    (tick) => state.tickKind === "all" || tick.kind === state.tickKind
  ).filter(
    (tick) => query === "" || [
      tick.taskTitle,
      tick.taskId,
      tick.intent,
      tick.title,
      tick.summary
    ].join(" ").toLowerCase().includes(query)
  ).sort((a, b) => b.at - a.at);
}
function renderTickList(state) {
  const all = filteredTicks(state);
  const visible = all.slice(0, state.tickLimit);
  if (visible.length === 0) {
    return `<div class="pv-empty small">No matching steps. Clear search or widen the time range.</div>`;
  }
  let previousDay = "";
  const rows = visible.map((tick) => {
    const day = dayLabel(tick.at);
    const divider = day === previousDay ? "" : `<div class="pv-group-label">${day}</div>`;
    previousDay = day;
    const changed = tick.files.length;
    const reads = tick.reads.length;
    return `${divider}<button class="pv-tick ${tick.id === state.selectedTickId ? "active" : ""}"
        data-tick-id="${esc(tick.id)}">
        <span class="pv-tick-top">
          <span class="pv-tick-time">${timeText(tick.at)}</span>
          <span class="pv-tick-kind ${tick.kind}">${TICK_KIND_LABEL[tick.kind]}</span>
          ${tick.outcome === "ok" ? "" : `<span class="pv-tick-outcome ${tick.outcome}">${tick.outcome === "denied" ? "Denied" : "Partial"}</span>`}
          <span class="pv-tick-no">#${tick.index}</span>
        </span>
        <span class="pv-tick-title">${esc(tick.title)}</span>
        <span class="pv-tick-meta">${esc(tick.taskTitle)} \xB7 ${changed} files \xB7 ${reads} reads</span>
      </button>`;
  }).join("");
  const more = all.length > state.tickLimit ? `<button class="pv-load-more" data-tick-more="true">Load more (${all.length - state.tickLimit})</button>` : "";
  return `${rows}${more}`;
}
function viewSwitch(state) {
  return `<div class="pv-view-switch" role="tablist" aria-label="Sidebar view">
    <button class="${state.sidebarView === "sessions" ? "active" : ""}" data-sidebar-view="sessions">Sessions</button>
    <button class="${state.sidebarView === "timeline" ? "active" : ""}" data-sidebar-view="timeline">Timeline</button>
  </div>`;
}
function timelineSidebar(state) {
  const all = filteredTicks(state);
  const shown = Math.min(all.length, state.tickLimit);
  const ranges = ["today", "7d", "all"];
  return `<label class="pv-search">
      <span>\u2315</span>
      <input id="tick-search" placeholder="Search task / intent / title" spellcheck="false"
        value="${esc(state.tickQuery)}">
    </label>
    <div class="pv-tick-filters">
      <div class="pv-range">
        ${ranges.map(
    (range) => `<button class="${state.tickRange === range ? "active" : ""}" data-tick-range="${range}">${TICK_RANGE_LABEL[range]}</button>`
  ).join("")}
      </div>
      <select id="tick-kind" class="pv-kind-select" aria-label="Step kind">
        <option value="all" ${state.tickKind === "all" ? "selected" : ""}>All kinds</option>
        <option value="write" ${state.tickKind === "write" ? "selected" : ""}>Write</option>
        <option value="read" ${state.tickKind === "read" ? "selected" : ""}>Read</option>
        <option value="task" ${state.tickKind === "task" ? "selected" : ""}>Task</option>
        <option value="verify" ${state.tickKind === "verify" ? "selected" : ""}>Verify</option>
      </select>
    </div>
    <label class="pv-date">
      <span>Date</span>
      <input type="date" id="tick-date" value="${esc(state.tickDate)}">
    </label>
    <div class="pv-tick-count">Latest ${shown} / ${all.length} ticks</div>
    <div class="pv-tick-list" id="tick-list">${renderTickList(state)}</div>`;
}

// src/preview/store.ts
var sequence = 0;
function nextId(prefix) {
  sequence += 1;
  return `${prefix}_${Date.now().toString(36)}_${sequence}`;
}
function now() {
  return (/* @__PURE__ */ new Date()).toLocaleTimeString("en-US", {
    hour: "2-digit",
    minute: "2-digit"
  });
}
function createPreviewStore(seed) {
  const state = {
    mode: "chat",
    rightTab: "browser",
    sidebarView: "sessions",
    projectId: seed.projects[0]?.id ?? "",
    sessionId: seed.sessions[0]?.id ?? "",
    sessionQuery: "",
    tickQuery: "",
    tickRange: "all",
    tickKind: "all",
    tickDate: "",
    tickLimit: 20,
    selectedTickId: null,
    draft: "",
    attachments: [],
    settings: { provider: "deepseek", model: "deepseek-v4", effort: "high" },
    projects: seed.projects,
    sessions: seed.sessions.map((item) => ({ ...item })),
    messages: [...seed.messages],
    tasks: seed.tasks.map((item) => ({ ...item })),
    ticks: seed.ticks.map((item) => ({
      ...item,
      files: [...item.files],
      reads: [...item.reads]
    })),
    files: seed.files,
    openFile: seed.openFile,
    browserUrl: "https://example.com/reassay",
    taskDetailId: null,
    projectMenuOpen: false
  };
  const listeners = /* @__PURE__ */ new Set();
  function notify() {
    for (const listener of listeners) listener();
  }
  function session(sessionId) {
    return state.sessions.find((item) => item.id === sessionId);
  }
  function touch(sessionId, text) {
    const item = session(sessionId);
    if (item === void 0) return;
    item.preview = text.replace(/\s+/g, " ").trim().slice(0, 80);
    item.time = now();
    item.day = "today";
    const index = state.sessions.indexOf(item);
    if (index > 0) {
      state.sessions.splice(index, 1);
      state.sessions.unshift(item);
    }
  }
  function addSession(projectId) {
    const item = {
      id: nextId("s"),
      projectId,
      title: "New session",
      preview: "No messages yet",
      time: now(),
      day: "today"
    };
    state.sessions.unshift(item);
    return item;
  }
  function selectSession(sessionId) {
    const item = session(sessionId);
    if (item === void 0) return;
    state.sessionId = item.id;
    state.projectId = item.projectId;
    state.sidebarView = "sessions";
    state.selectedTickId = null;
    state.draft = "";
    state.attachments = [];
    state.taskDetailId = null;
  }
  function dispatch(action) {
    switch (action.type) {
      case "mode":
        state.mode = action.mode;
        state.projectMenuOpen = false;
        break;
      case "right-tab":
        state.rightTab = action.tab;
        if (action.tab !== "tasks") state.taskDetailId = null;
        break;
      case "sidebar-view":
        state.sidebarView = action.view;
        if (action.view === "sessions") state.selectedTickId = null;
        break;
      case "project": {
        state.projectId = action.projectId;
        state.projectMenuOpen = false;
        state.selectedTickId = null;
        state.tickLimit = 20;
        const first = state.sessions.find(
          (item) => item.projectId === action.projectId
        );
        const target = first ?? addSession(action.projectId);
        state.sessionId = target.id;
        state.draft = "";
        state.attachments = [];
        break;
      }
      case "project-menu":
        state.projectMenuOpen = action.open;
        break;
      case "session":
        selectSession(action.sessionId);
        break;
      case "new-session": {
        const item = addSession(state.projectId);
        selectSession(item.id);
        break;
      }
      case "search":
        state.sessionQuery = action.query;
        break;
      case "tick":
        state.sidebarView = "timeline";
        state.selectedTickId = action.tickId;
        break;
      case "tick-range":
        state.tickRange = action.range;
        state.tickDate = "";
        state.tickLimit = 20;
        state.selectedTickId = null;
        break;
      case "tick-kind":
        state.tickKind = action.kind;
        state.tickLimit = 20;
        state.selectedTickId = null;
        break;
      case "tick-date":
        state.tickDate = action.date;
        state.tickRange = "all";
        state.tickLimit = 20;
        state.selectedTickId = null;
        break;
      case "tick-more":
        state.tickLimit += 20;
        break;
      case "draft":
        state.draft = action.value;
        break;
      case "attach":
        state.attachments = [...state.attachments, ...action.files];
        break;
      case "detach":
        state.attachments = state.attachments.filter(
          (item) => item.id !== action.id
        );
        break;
      case "send": {
        const text = state.draft.trim();
        if (text === "") return;
        const isFirstUser = !state.messages.some(
          (message) => message.sessionId === state.sessionId && message.role === "user"
        );
        const current = session(state.sessionId);
        if (isFirstUser && current !== void 0) {
          current.title = text.replace(/\s+/g, " ").slice(0, 22);
        }
        const item = {
          id: nextId("m"),
          sessionId: state.sessionId,
          role: "user",
          content: text,
          at: now(),
          attachments: state.attachments.length ? [...state.attachments] : void 0
        };
        state.messages.push(item);
        touch(state.sessionId, text);
        state.draft = "";
        state.attachments = [];
        break;
      }
      case "assistant-reply": {
        const item = {
          id: nextId("m"),
          sessionId: action.sessionId,
          role: "assistant",
          content: action.text,
          at: now()
        };
        state.messages.push(item);
        touch(action.sessionId, action.text);
        break;
      }
      case "settings": {
        const previous = state.settings;
        const merged = { ...previous, ...action.settings };
        if (action.settings.provider !== void 0 && !MODELS[merged.provider].includes(merged.model)) {
          merged.model = MODELS[merged.provider][0];
        }
        state.settings = merged;
        break;
      }
      case "browser-url":
        state.browserUrl = action.url;
        break;
      case "publish-task": {
        const title = action.title.trim();
        const description = action.description.trim();
        if (title === "" || description === "") return;
        const task = {
          id: nextId("t"),
          projectId: state.projectId,
          sessionId: state.sessionId,
          title,
          description,
          status: "queued",
          priority: action.priority,
          executor: action.executor,
          progress: 0,
          updatedAt: "Just now"
        };
        state.tasks.unshift(task);
        state.messages.push({
          id: nextId("m"),
          sessionId: state.sessionId,
          role: "system",
          content: `Task published: ${title}`,
          at: now(),
          taskId: task.id
        });
        touch(state.sessionId, `Task published: ${title}`);
        state.rightTab = "tasks";
        state.taskDetailId = task.id;
        break;
      }
      case "task-detail":
        state.taskDetailId = action.taskId;
        break;
      case "open-file":
        state.openFile = action.path;
        break;
    }
    notify();
  }
  return {
    getState: () => state,
    dispatch,
    setDraft: (value) => {
      state.draft = value;
    },
    setQuery: (value) => {
      state.sessionQuery = value;
    },
    setTickQuery: (value) => {
      state.tickQuery = value;
    },
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    }
  };
}
function fileAttachments(files) {
  return files.map((file) => ({
    id: nextId("a"),
    name: file.name,
    size: file.size
  }));
}

// src/preview/main.ts
var rootElement = document.querySelector("#preview");
if (rootElement === null) throw new Error("preview root missing");
var root = rootElement;
var store = createPreviewStore(createSeed());
function paint() {
  root.innerHTML = renderPreview(store.getState());
  const scroll = document.querySelector("#chat-scroll");
  if (scroll !== null) {
    scroll.scrollTop = scroll.scrollHeight;
  }
}
function focusComposer() {
  window.setTimeout(() => {
    document.querySelector("#composer-input")?.focus();
  }, 0);
}
function sendMessage() {
  const state = store.getState();
  const text = state.draft.trim();
  if (text === "") {
    document.querySelector("#composer-input")?.focus();
    return;
  }
  const sessionId = state.sessionId;
  store.dispatch({ type: "send" });
  paint();
  focusComposer();
  window.setTimeout(() => {
    store.dispatch({
      type: "assistant-reply",
      sessionId,
      text: "Got it. This is a placeholder reply in the shell \u2014 once a model is wired in, answers stream here. Open Tasks on the right to see publish results, or switch to IDE mode for layout."
    });
    paint();
    focusComposer();
  }, 650);
}
function sessionListOnly() {
  const list = document.querySelector("#session-list");
  if (list !== null) list.innerHTML = renderSessionList(store.getState());
}
function tickListOnly() {
  const state = store.getState();
  const list = document.querySelector("#tick-list");
  if (list !== null) list.innerHTML = renderTickList(state);
  const count = document.querySelector(".pv-tick-count");
  if (count !== null) {
    const all = filteredTicks(state);
    count.textContent = `Latest ${Math.min(all.length, state.tickLimit)} / ${all.length} ticks`;
  }
}
root.addEventListener("click", (event) => {
  const target = event.target;
  const mode = target.closest(".pv-mode[data-mode]");
  if (mode !== null) {
    store.dispatch({
      type: "mode",
      mode: mode.dataset.mode === "ide" ? "ide" : "chat"
    });
    paint();
    return;
  }
  const tab = target.closest("[data-rtab]");
  if (tab !== null) {
    const value = tab.dataset.rtab;
    if (value === "browser" || value === "tasks" || value === "publish") {
      store.dispatch({ type: "right-tab", tab: value });
      paint();
    }
    return;
  }
  const sidebarView = target.closest("[data-sidebar-view]");
  if (sidebarView !== null) {
    store.dispatch({
      type: "sidebar-view",
      view: sidebarView.dataset.sidebarView === "timeline" ? "timeline" : "sessions"
    });
    paint();
    return;
  }
  const tick = target.closest("[data-tick-id]");
  if (tick !== null) {
    store.dispatch({ type: "tick", tickId: tick.dataset.tickId ?? null });
    paint();
    return;
  }
  if (target.closest("[data-tick-back]") !== null) {
    store.dispatch({ type: "tick", tickId: null });
    paint();
    return;
  }
  const range = target.closest("[data-tick-range]");
  if (range !== null) {
    const value = range.dataset.tickRange;
    if (value === "today" || value === "7d" || value === "all") {
      store.dispatch({ type: "tick-range", range: value });
      paint();
    }
    return;
  }
  if (target.closest("[data-tick-more]") !== null) {
    store.dispatch({ type: "tick-more" });
    paint();
    return;
  }
  if (target.closest("[data-project-toggle]") !== null) {
    store.dispatch({
      type: "project-menu",
      open: !store.getState().projectMenuOpen
    });
    paint();
    return;
  }
  const project = target.closest("[data-project-id]");
  if (project !== null) {
    const projectId = project.dataset.projectId;
    if (projectId !== void 0) {
      store.dispatch({ type: "project", projectId });
      paint();
      focusComposer();
    }
    return;
  }
  if (target.closest("[data-new-session]") !== null) {
    store.dispatch({ type: "new-session" });
    paint();
    focusComposer();
    return;
  }
  const session = target.closest("[data-session-id]");
  if (session !== null) {
    const sessionId = session.dataset.sessionId;
    if (sessionId !== void 0) {
      store.dispatch({ type: "session", sessionId });
      paint();
      focusComposer();
    }
    return;
  }
  const task = target.closest("[data-task-id]");
  if (task !== null) {
    const taskId = task.dataset.taskId ?? null;
    const current = store.getState().taskDetailId;
    store.dispatch({
      type: "task-detail",
      taskId: current === taskId ? null : taskId
    });
    paint();
    return;
  }
  const taskLink = target.closest("[data-task-link]");
  if (taskLink !== null) {
    const taskId = taskLink.dataset.taskLink ?? null;
    store.dispatch({ type: "right-tab", tab: "tasks" });
    store.dispatch({ type: "task-detail", taskId });
    paint();
    return;
  }
  if (target.closest("[data-task-close]") !== null) {
    store.dispatch({ type: "task-detail", taskId: null });
    paint();
    return;
  }
  if (target.closest("[data-goto-publish]") !== null) {
    store.dispatch({ type: "right-tab", tab: "publish" });
    paint();
    return;
  }
  const file = target.closest("[data-file-path]");
  if (file !== null) {
    const path = file.dataset.filePath;
    if (path !== void 0) {
      store.dispatch({ type: "open-file", path });
      paint();
    }
    return;
  }
  const detach = target.closest("[data-detach]");
  if (detach !== null) {
    const id = detach.dataset.detach;
    if (id !== void 0) {
      store.dispatch({ type: "detach", id });
      paint();
      focusComposer();
    }
    return;
  }
  const prompt = target.closest("[data-prompt]");
  if (prompt !== null) {
    const value = prompt.dataset.prompt ?? "";
    store.setDraft(value);
    const input = document.querySelector("#composer-input");
    if (input !== null) {
      input.value = value;
      input.focus();
      input.setSelectionRange(value.length, value.length);
    }
    return;
  }
  if (target.closest("#attach") !== null) {
    document.querySelector("#file-input")?.click();
    return;
  }
  if (target.closest("#send") !== null) {
    sendMessage();
  }
});
root.addEventListener("input", (event) => {
  const target = event.target;
  if (target.id === "composer-input") {
    store.setDraft(target.value);
    return;
  }
  if (target.id === "session-search") {
    store.setQuery(target.value);
    sessionListOnly();
    return;
  }
  if (target.id === "tick-search") {
    store.setTickQuery(target.value);
    tickListOnly();
  }
});
root.addEventListener("change", (event) => {
  const target = event.target;
  if (target.id === "file-input") {
    const input = target;
    const files = Array.from(input.files ?? []).map((file) => ({
      name: file.name,
      size: file.size
    }));
    if (files.length > 0) {
      store.dispatch({ type: "attach", files: fileAttachments(files) });
      paint();
      focusComposer();
    }
    input.value = "";
    return;
  }
  if (target.id === "provider") {
    store.dispatch({
      type: "settings",
      settings: { provider: target.value }
    });
    paint();
    return;
  }
  if (target.id === "model") {
    store.dispatch({
      type: "settings",
      settings: { model: target.value }
    });
    paint();
    return;
  }
  if (target.id === "effort") {
    store.dispatch({
      type: "settings",
      settings: { effort: target.value }
    });
    paint();
    return;
  }
  if (target.id === "tick-kind") {
    const value = target.value;
    if (value === "all" || value === "read" || value === "write" || value === "task" || value === "verify") {
      store.dispatch({ type: "tick-kind", kind: value });
      paint();
    }
    return;
  }
  if (target.id === "tick-date") {
    store.dispatch({ type: "tick-date", date: target.value });
    paint();
  }
});
root.addEventListener("keydown", (event) => {
  const target = event.target;
  if (target.id === "composer-input") {
    if (event.isComposing) return;
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      sendMessage();
    }
    return;
  }
  if (event.key === "Enter" && target.matches("[data-task-id]")) {
    target.click();
  }
});
root.addEventListener("submit", (event) => {
  event.preventDefault();
  const form = event.target;
  if (form.id === "browser-form") {
    const input = document.querySelector("#browser-url");
    if (input !== null) {
      store.dispatch({ type: "browser-url", url: input.value.trim() });
      paint();
    }
    return;
  }
  if (form.id === "publish-form") {
    const title = document.querySelector("#publish-title");
    const description = document.querySelector("#publish-desc");
    const executor = document.querySelector("#publish-executor");
    const priority = document.querySelector("#publish-priority");
    const error = document.querySelector("#publish-error");
    const titleValue = title?.value.trim() ?? "";
    const descValue = description?.value.trim() ?? "";
    if (titleValue === "" || descValue === "") {
      if (error !== null) error.hidden = false;
      return;
    }
    if (error !== null) error.hidden = true;
    store.dispatch({
      type: "publish-task",
      title: titleValue,
      description: descValue,
      executor: executor?.value ?? "Unassigned",
      priority: priority?.value ?? "normal"
    });
    paint();
  }
});
document.addEventListener("click", (event) => {
  if (!store.getState().projectMenuOpen) return;
  const target = event.target;
  if (target.closest("[data-project-toggle]") !== null) return;
  if (target.closest(".pv-project-wrap") === null) {
    store.dispatch({ type: "project-menu", open: false });
    paint();
  }
});
paint();
//# sourceMappingURL=preview.js.map
