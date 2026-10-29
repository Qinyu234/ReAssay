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
    title: "\u4EFB\u52A1\u9875\u4E0E\u6267\u884C\u5BA1\u8BA1",
    preview: "\u628A task \u7684\u5168\u90E8 execution \u5C55\u5F00\uFF0C\u70B9\u5F00\u80FD\u770B\u5B8C\u6574 instruction\u3002",
    time: "10:42",
    day: "today"
  },
  {
    id: "s_fork",
    projectId: "p_reassay",
    title: "\u5FEB\u7167 fork \u7684\u5165\u53E3",
    preview: "Fork \u6309\u94AE\u653E\u5728\u5FEB\u7167\u5934\uFF0C\u9ED8\u8BA4\u843D\u5230 state/forks\u3002",
    time: "09:18",
    day: "today"
  },
  {
    id: "s_docs",
    projectId: "p_reassay",
    title: "\u6574\u7406 CLI \u6587\u6863",
    preview: "\u628A 03-kernel \u7684 \xA77 \u547D\u4EE4\u548C\u65B0\u7684 HTTP \u8DEF\u7531\u5BF9\u9F50\u3002",
    time: "\u6628\u5929",
    day: "yesterday"
  },
  {
    id: "s_onboarding",
    projectId: "p_northstar",
    title: "Onboarding \u6587\u6848",
    preview: "\u7B2C\u4E00\u5C4F\u53EA\u4FDD\u7559\u4E00\u4E2A\u52A8\u4F5C\uFF1A\u521B\u5EFA\u5DE5\u4F5C\u533A\u3002",
    time: "\u6628\u5929",
    day: "yesterday"
  },
  {
    id: "s_bench",
    projectId: "p_reassay",
    title: "\u8BC4\u6D4B\u53E3\u5F84\u5BF9\u7167",
    preview: "\u628A bootstrap \u914D\u7F6E\u548C\u56FA\u5B9A\u8BC4\u6D4B\u5206\u5F00\u8BB0\u5F55\u3002",
    time: "\u5468\u4E00",
    day: "earlier"
  }
];
var MESSAGES = [
  {
    id: "m1",
    sessionId: "s_audit",
    role: "user",
    content: "\u628A\u4EFB\u52A1\u9875\u505A\u51FA\u6765\u3002\u5DE6\u4FA7\u9009\u4EFB\u52A1\uFF0C\u4E2D\u95F4\u770B\u6D88\u606F\uFF0C\u53F3\u4FA7\u80FD\u6253\u5F00\u6587\u4EF6\u3002\u5148\u628A\u5BA1\u6279\u94FE\u8DD1\u901A\u3002",
    at: "10:31"
  },
  {
    id: "m2",
    sessionId: "s_audit",
    role: "assistant",
    content: "\u6211\u5148\u6309\u73B0\u6709 task/execution \u8BB0\u5F55\u505A\u7D22\u5F15\uFF0C\u4E0D\u65B0\u589E\u6388\u6743\u8BED\u4E49\u3002\u4EFB\u52A1\u9875\u53EA\u8BFB\uFF0C\u6267\u884C\u8BE6\u60C5\u8D70\u4E00\u6761\u5355\u72EC\u7684\u5BA1\u8BA1\u63A5\u53E3\u3002",
    at: "10:32",
    thinking: "\u4EFB\u52A1\u72B6\u6001\u7531 execution \u6D3E\u751F\uFF0C\u4E0D\u80FD\u628A task \u5F53\u6388\u6743\u5BF9\u8C61\uFF1B\u6267\u884C\u5185\u5BB9\u542B arguments\uFF0C\u6309\u9700\u5355\u72EC\u53D6\uFF0C\u907F\u514D\u6BCF\u5E27 view \u90FD\u53D8\u91CD\u3002",
    tool: {
      name: "read",
      target: "src/reassay/kernel/interface.py",
      status: "ok",
      detail: "\u67E5\u770B TaskRow / ExecutionRow \u4E0E Gateway.submit \u7684\u8BB0\u5F55\u987A\u5E8F\u3002"
    }
  },
  {
    id: "m3",
    sessionId: "s_audit",
    role: "user",
    content: "\u6267\u884C\u8BB0\u5F55\u8981\u80FD\u70B9\u5F00\u770B\u5B8C\u6574 instruction\uFF0Cdenied \u4E5F\u8981\u80FD\u770B\u5230\u539F\u56E0\u3002",
    at: "10:39",
    attachments: [
      { id: "a1", name: "execution-sample.json", size: 4821 }
    ]
  },
  {
    id: "m4",
    sessionId: "s_audit",
    role: "assistant",
    content: "\u5DF2\u7ECF\u63A5\u4E0A `GET /v1/executions/{id}`\u3002\u53F3\u4FA7\u300C\u4EFB\u52A1\u300D\u91CC\u6BCF\u6761\u6267\u884C\u90FD\u53EF\u5C55\u5F00\uFF0Cdenied \u4F1A\u663E\u793A refusal \u548C\u5B8C\u6574\u53C2\u6570\uFF1B\u4EFB\u52A1\u672C\u8EAB\u4E0D\u5B58\u72B6\u6001\u3002",
    at: "10:41",
    taskId: "t_inbox"
  },
  {
    id: "m5",
    sessionId: "s_audit",
    role: "system",
    content: "\u4EFB\u52A1\u5DF2\u53D1\u5E03\uFF1A\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    at: "10:42"
  },
  {
    id: "m6",
    sessionId: "s_fork",
    role: "user",
    content: "\u4ECE\u5386\u53F2\u5FEB\u7167\u5F00\u4E00\u4E2A\u72EC\u7ACB\u5DE5\u4F5C\u533A\uFF0C\u4F46\u4E0D\u8981\u590D\u5236\u5BF9\u8C61\u5E93\u3002",
    at: "09:12"
  },
  {
    id: "m7",
    sessionId: "s_fork",
    role: "assistant",
    content: "\u8D70 `git worktree add --detach`\uFF0C\u76EE\u6807\u9501\u5728 `state/forks/`\u3002\u9ED8\u8BA4\u540D\u5E26\u968F\u673A\u540E\u7F00\uFF0C\u91CD\u590D fork \u4E0D\u649E\u5DF2\u6709\u76EE\u5F55\u3002",
    at: "09:18",
    tool: {
      name: "write",
      target: "state/forks/fork-686d49bb-ca8240",
      status: "ok",
      detail: "worktree \u5DF2\u521B\u5EFA\uFF1B\u539F\u5FEB\u7167\u548C\u5BF9\u8C61\u5E93\u90FD\u6CA1\u6709\u88AB\u590D\u5236\u3002"
    }
  },
  {
    id: "m8",
    sessionId: "s_docs",
    role: "user",
    content: "\u628A\u65B0\u589E\u7684\u4E09\u6761 HTTP \u8DEF\u7531\u8865\u8FDB 03 \u6587\u6863\u3002",
    at: "\u6628\u5929"
  },
  {
    id: "m9",
    sessionId: "s_docs",
    role: "assistant",
    content: "\u5DF2\u7ECF\u8865\u4E0A `/v1/tasks/{id}`\u3001`/v1/executions/{id}` \u548C `/v1/snapshots/{id}/forks`\uFF0C\u5E76\u540C\u6B65\u4E86\u6D4B\u8BD5\u6570\u3002",
    at: "\u6628\u5929"
  },
  {
    id: "m10",
    sessionId: "s_onboarding",
    role: "user",
    content: "\u65B0\u7528\u6237\u8FDB\u6765\u4E0D\u8981\u5148\u770B\u5230\u8BBE\u7F6E\uFF0C\u5148\u8BA9\u4ED6\u521B\u5EFA\u4E00\u4E2A\u5DE5\u4F5C\u533A\u3002",
    at: "\u6628\u5929"
  },
  {
    id: "m11",
    sessionId: "s_onboarding",
    role: "assistant",
    content: "\u7B2C\u4E00\u5C4F\u6539\u6210\u4E00\u4E2A\u8F93\u5165\u6846 + \u4E00\u4E2A\u4E3B\u6309\u94AE\uFF1Bprovider \u548C\u6A21\u578B\u6536\u8FDB\u9ED8\u8BA4\u914D\u7F6E\uFF0C\u521B\u5EFA\u540E\u518D\u5C55\u5F00\u3002",
    at: "\u6628\u5929"
  },
  {
    id: "m12",
    sessionId: "s_bench",
    role: "user",
    content: "\u8BC4\u6D4B\u53E3\u5F84\u8981\u56FA\u5B9A\uFF0C\u522B\u8BA9 agent \u81EA\u5DF1\u6539 Eval\u3002",
    at: "\u5468\u4E00"
  },
  {
    id: "m13",
    sessionId: "s_bench",
    role: "assistant",
    content: "Goal / Eval / Policy \u5206\u5F00\u8BB0\uFF1B\u540C\u4E00\u8F6E\u4F18\u5316\u91CC Eval \u53EA\u80FD\u8BFB\uFF0C\u4E0D\u80FD\u5199\u3002",
    at: "\u5468\u4E00"
  }
];
var TASKS = [
  {
    id: "t_inbox",
    projectId: "p_reassay",
    sessionId: "s_audit",
    title: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    description: "\u4EFB\u52A1\u9875\u5728\u6CA1\u6709\u4EFB\u4F55 execution \u65F6\u7ED9\u51FA\u660E\u786E\u7A7A\u6001\uFF0C\u5E76\u4FDD\u7559\u300C\u53D1\u5E03\u4EFB\u52A1\u300D\u5165\u53E3\u3002",
    status: "running",
    priority: "high",
    executor: "deepseek-v4",
    progress: 62,
    updatedAt: "2 \u5206\u949F\u524D"
  },
  {
    id: "t_fork",
    projectId: "p_reassay",
    sessionId: "s_fork",
    title: "\u628A fork \u7ED3\u679C\u5C55\u793A\u5728\u53F3\u680F",
    description: "fork \u6210\u529F\u540E\u5C55\u793A\u76EE\u6807\u8DEF\u5F84\u3001commit \u548C\u6587\u4EF6\u6570\uFF0C\u4E0D\u505A\u6210 toast \u5B64\u5C9B\u3002",
    status: "waiting",
    priority: "normal",
    executor: "claude-sonnet-4.5",
    progress: 30,
    updatedAt: "12 \u5206\u949F\u524D"
  },
  {
    id: "t_docs",
    projectId: "p_reassay",
    sessionId: "s_docs",
    title: "\u6574\u7406 CLI \u6587\u6863",
    description: "\xA77 \u7684\u547D\u4EE4\u4E0E HTTP \u8DEF\u7531\u4E92\u76F8\u5BF9\u7167\uFF0C\u8865\u4E00\u6761\u6700\u5C0F\u542F\u52A8\u793A\u4F8B\u3002",
    status: "queued",
    priority: "low",
    executor: "\u672A\u5206\u914D",
    progress: 0,
    updatedAt: "1 \u5C0F\u65F6\u524D"
  },
  {
    id: "t_verify",
    projectId: "p_reassay",
    sessionId: "s_audit",
    title: "\u9A8C\u8BC1\u4F1A\u8BDD\u5207\u6362",
    description: "\u5207\u6362 session \u540E\u6267\u884C\u5217\u8868\u3001\u8349\u7A3F\u548C\u53F3\u680F\u72B6\u6001\u90FD\u8981\u8DDF\u7740\u53D8\u3002",
    status: "done",
    priority: "normal",
    executor: "deepseek-v4",
    progress: 100,
    updatedAt: "\u6628\u5929"
  }
];
var INTERFACE_PY = `"""L6 \u63A5\u5165\u5951\u7EA6\uFF1A\u4E00\u6761 instruction \u8FDB\uFF0C\u4E00\u6761\u8BB0\u5F55\u51FA\u3002"""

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
var TASKS_PY = `"""task \u53EA\u662F\u4EBA\u7C7B\u53EF\u8BFB\u7684\u7D22\u5F15\uFF0C\u4E0D\u662F\u6388\u6743\u3002"""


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
var KERNEL_DOC = `## \u4EFB\u52A1\u4E0E\u6267\u884C\u8BB0\u5F55

task \u662F\u7D22\u5F15\uFF0C\u4E0D\u662F\u6388\u6743\u3002\u4E00\u6761 instruction \u5BF9\u5E94\u4E00\u6761 execution\uFF1B
execution_id \u5728\u6388\u6743\u4E4B\u524D\u751F\u6210\uFF0C\u6240\u4EE5 denied \u4E5F\u6709 id\u3002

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
    taskTitle: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    intent: "task-inbox",
    kind: "write",
    title: "\u4EFB\u52A1\u9875\u8865\u7A7A\u6001\u4E0E\u53D1\u5E03\u5165\u53E3",
    summary: "\u6CA1\u6709\u4EFB\u4F55 execution \u65F6\u4E0D\u518D\u663E\u793A\u7A7A\u767D\uFF1B\u53D1\u5E03\u5165\u53E3\u4FDD\u6301\u5728\u53F3\u680F\u3002",
    files: [f("web/src/preview/render.ts", 42, 6), f("web/src/preview/style.css", 28, 0)],
    instructions: 3
  },
  {
    minutes: 8,
    taskId: "t_inbox",
    taskTitle: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    intent: "task-inbox",
    kind: "read",
    title: "\u8BFB\u53D6 task / execution \u7684\u8BB0\u5F55\u7ED3\u6784",
    summary: "\u786E\u8BA4 TaskRow \u4E0E ExecutionRow \u54EA\u4E9B\u5B57\u6BB5\u80FD\u76F4\u63A5\u7ED9\u4EFB\u52A1\u9875\u7528\u3002",
    reads: [
      r("src/reassay/kernel/interface.py", "TaskRow / ExecutionRow \u4E0E submit \u8BB0\u5F55\u987A\u5E8F", 18240),
      r("src/reassay/kernel/tasks.py", "task \u72B6\u6001\u6D3E\u751F\u89C4\u5219", 9216)
    ],
    instructions: 2
  },
  {
    minutes: 15,
    taskId: "t_inbox",
    taskTitle: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    intent: "task-inbox",
    kind: "write",
    title: "\u4EFB\u52A1\u9875\u63A5\u5165\u53F3\u680F tab",
    summary: "\u628A\u4EFB\u52A1\u5217\u8868\u3001\u6267\u884C\u8BE6\u60C5\u548C\u53D1\u5E03\u5165\u53E3\u62C6\u6210\u4E09\u4E2A\u53F3\u680F\u89C6\u56FE\u3002",
    files: [f("web/src/preview/render.ts", 63, 12), f("web/src/preview/main.ts", 18, 4)],
    instructions: 4
  },
  {
    minutes: 24,
    taskId: "t_fork",
    taskTitle: "\u628A fork \u7ED3\u679C\u5C55\u793A\u5728\u53F3\u680F",
    intent: "fork-result-panel",
    kind: "read",
    title: "\u8BFB\u53D6 fork \u7684\u8FD4\u56DE\u503C",
    summary: "\u786E\u8BA4 Gateway.fork \u8FD4\u56DE name / path / commit / snapshot_id\u3002",
    reads: [
      r("src/reassay/kernel/interface.py", "ForkRow \u4E0E _fork_name \u7684\u5B89\u5168\u7EA6\u675F", 16400)
    ],
    instructions: 1
  },
  {
    minutes: 37,
    taskId: "t_fork",
    taskTitle: "\u628A fork \u7ED3\u679C\u5C55\u793A\u5728\u53F3\u680F",
    intent: "fork-result-panel",
    kind: "write",
    title: "fork \u7ED3\u679C\u843D\u5230\u53F3\u680F",
    summary: "\u4E0D\u518D\u53EA\u5F39 toast\uFF1B\u53F3\u680F\u589E\u52A0\u8DEF\u5F84\u3001commit \u548C\u6587\u4EF6\u6E05\u5355\u3002",
    files: [f("web/src/preview/render.ts", 21, 3), f("web/src/preview/style.css", 34, 2)],
    instructions: 2
  },
  {
    minutes: 52,
    taskId: "t_docs",
    taskTitle: "\u6574\u7406 CLI \u6587\u6863",
    intent: "docs-cli-sync",
    kind: "read",
    title: "\u8BFB\u53D6 03 \u6587\u6863\u7684 \xA77",
    summary: "\u6838\u5BF9\u542F\u52A8\u547D\u4EE4\u548C\u65B0\u589E HTTP \u8DEF\u7531\u7684\u5199\u6CD5\u3002",
    reads: [r("docs/03-kernel.md", "\xA77.1\u2013\xA77.3 \u7684\u542F\u52A8\u4E0E\u684C\u9762\u58F3\u6BB5\u843D", 24800)],
    instructions: 1
  },
  {
    minutes: 68,
    taskId: "t_verify",
    taskTitle: "\u9A8C\u8BC1\u4F1A\u8BDD\u5207\u6362",
    intent: "session-switch",
    kind: "write",
    title: "\u9A8C\u8BC1\u4F1A\u8BDD\u5207\u6362\u7684\u843D\u70B9",
    summary: "\u5207\u6362 session \u540E\u5237\u65B0\u4EFB\u52A1\u8BE6\u60C5\uFF0C\u907F\u514D\u663E\u793A\u4E0A\u4E00\u4E2A\u4F1A\u8BDD\u7684\u6570\u636E\u3002",
    files: [f("web/src/preview/main.ts", 9, 5)],
    instructions: 2
  },
  {
    minutes: 86,
    taskId: "t_inbox",
    taskTitle: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    intent: "task-inbox",
    kind: "read",
    title: "\u8BFB\u53D6\u53F3\u680F\u9762\u677F\u7ED3\u6784",
    summary: "\u786E\u8BA4\u6D4F\u89C8\u5668 / \u4EFB\u52A1 / \u53D1\u5E03\u4E09\u4E2A tab \u7684\u5207\u6362\u65B9\u5F0F\u3002",
    reads: [r("web/src/preview/render.ts", "rightPanel \u4E0E\u4E09\u4E2A tab \u7684\u6E32\u67D3\u5206\u652F", 12800)],
    instructions: 1
  },
  {
    minutes: 110,
    taskId: "t_docs",
    taskTitle: "\u6574\u7406 CLI \u6587\u6863",
    intent: "docs-cli-sync",
    kind: "write",
    title: "\u8865 /preview \u7684\u6267\u884C\u8BF4\u660E",
    summary: "\u5199\u6E05\u7EAF\u524D\u7AEF\u9AA8\u67B6\u7684\u8FB9\u754C\uFF1A\u4E0D\u8C03\u7528\u540E\u7AEF API\u3002",
    files: [f("docs/03-kernel.md", 12, 1), f("README.md", 4, 2)],
    instructions: 2
  },
  {
    minutes: 140,
    taskId: "t_fork",
    taskTitle: "\u628A fork \u7ED3\u679C\u5C55\u793A\u5728\u53F3\u680F",
    intent: "fork-result-panel",
    kind: "read",
    title: "\u8BFB\u53D6 worktree \u5931\u8D25\u5206\u7C7B",
    summary: "\u533A\u5206\u6CA1\u6709 commit\u3001\u76EE\u6807\u5DF2\u5B58\u5728\u548C git \u4E0D\u5728 PATH\u3002",
    reads: [
      r("src/reassay/kernel/git_history.py", "fork \u7684 GitError \u5206\u652F", 7600),
      r("src/reassay/kernel/server.py", "409 fork_failed \u7684\u6620\u5C04", 5430)
    ],
    instructions: 2
  },
  {
    minutes: 175,
    taskId: "t_inbox",
    taskTitle: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    intent: "task-inbox",
    kind: "write",
    title: "\u4EFB\u52A1\u9875\u52A0\u7A7A\u6001",
    summary: "\u65E0\u4EFB\u52A1\u3001\u65E0\u6267\u884C\u3001\u65E0\u5339\u914D\u641C\u7D22\u5404\u6709\u4E00\u6761\u660E\u786E\u6587\u6848\u3002",
    files: [f("web/src/preview/render.ts", 17, 0)],
    instructions: 1
  },
  {
    minutes: 215,
    taskId: "t_verify",
    taskTitle: "\u9A8C\u8BC1\u4F1A\u8BDD\u5207\u6362",
    intent: "session-switch",
    kind: "write",
    title: "\u65B0\u4F1A\u8BDD\u6807\u9898\u8DDF\u968F\u9996\u6761\u6D88\u606F",
    summary: "\u6807\u9898\u4E0D\u518D\u6C38\u8FDC\u53EB\u65B0\u4F1A\u8BDD\uFF1B\u53EA\u53D6\u9996\u6761\u7528\u6237\u6D88\u606F\u3002",
    files: [f("web/src/preview/store.ts", 8, 1)],
    instructions: 1
  },
  {
    minutes: 260,
    taskId: "t_docs",
    taskTitle: "\u6574\u7406 CLI \u6587\u6863",
    intent: "docs-cli-sync",
    kind: "read",
    title: "\u8BFB\u53D6\u4EFB\u52A1\u7D22\u5F15\u7684\u6D4B\u8BD5",
    summary: "\u786E\u8BA4\u4EFB\u52A1 / \u6267\u884C\u8BB0\u5F55\u5728\u91CD\u542F\u540E\u4ECD\u80FD\u6062\u590D\u3002",
    reads: [r("tests/test_kernel_tasks.py", "\u91CD\u5F00\u72B6\u6001\u76EE\u5F55\u540E\u7684\u65AD\u8A00", 6800)],
    instructions: 1
  },
  {
    minutes: 320,
    taskId: "t_inbox",
    taskTitle: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    intent: "task-inbox",
    kind: "write",
    title: "\u53F3\u680F\u4EFB\u52A1\u8BE6\u60C5\u53EF\u5C55\u5F00",
    summary: "\u70B9\u4EFB\u52A1\u5361\u5C55\u5F00\u72B6\u6001\u3001\u6267\u884C\u5668\u3001\u8FDB\u5EA6\u548C\u5173\u8054\u4F1A\u8BDD\u3002",
    files: [f("web/src/preview/render.ts", 31, 2), f("web/src/preview/style.css", 44, 0)],
    instructions: 3
  },
  {
    minutes: 1500,
    taskId: "t_verify",
    taskTitle: "\u9A8C\u8BC1\u4F1A\u8BDD\u5207\u6362",
    intent: "session-switch",
    kind: "read",
    title: "\u8BFB\u53D6\u4F1A\u8BDD\u4E0E\u9879\u76EE\u7684\u7ED1\u5B9A",
    summary: "\u786E\u8BA4\u5207\u6362 project \u65F6\u5982\u4F55\u9009\u62E9\u7B2C\u4E00\u6761 session\u3002",
    reads: [r("web/src/preview/store.ts", "project / session \u7684\u72B6\u6001\u8FC1\u79FB", 4200)],
    instructions: 1
  },
  {
    minutes: 1620,
    taskId: "t_docs",
    taskTitle: "\u6574\u7406 CLI \u6587\u6863",
    intent: "docs-cli-sync",
    kind: "write",
    title: "\u8865 /preview \u622A\u56FE",
    summary: "\u628A\u5BF9\u8BDD\u4E0E IDE \u4E24\u5F20\u56FE\u653E\u8FDB 03 \u6587\u6863\u3002",
    files: [f("docs/03-kernel.md", 4, 0), f("docs/assets/preview.png", 1, 0, "added")],
    instructions: 1
  },
  {
    minutes: 1740,
    taskId: "t_fork",
    taskTitle: "\u628A fork \u7ED3\u679C\u5C55\u793A\u5728\u53F3\u680F",
    intent: "fork-result-panel",
    kind: "write",
    title: "fork \u9ED8\u8BA4\u540D\u52A0\u968F\u673A\u540E\u7F00",
    summary: "\u540C\u4E00\u5FEB\u7167\u91CD\u590D fork \u4E0D\u518D\u649E\u5DF2\u6709 worktree\u3002",
    files: [f("src/reassay/kernel/interface.py", 6, 2), f("tests/test_kernel_server.py", 9, 0)],
    instructions: 2
  },
  {
    minutes: 1860,
    taskId: "t_inbox",
    taskTitle: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    intent: "task-inbox",
    kind: "read",
    title: "\u8BFB\u53D6 /preview \u7684 mock \u7ED3\u6784",
    summary: "\u786E\u8BA4 fixtures \u4E0E store \u7684\u7A33\u5B9A\u8FB9\u754C\u3002",
    reads: [r("web/src/preview/types.ts", "PreviewState / PreviewAction / PreviewStore", 3900)],
    instructions: 1
  },
  {
    minutes: 1980,
    taskId: "t_verify",
    taskTitle: "\u9A8C\u8BC1\u4F1A\u8BDD\u5207\u6362",
    intent: "session-switch",
    kind: "write",
    title: "\u641C\u7D22\u65E0\u7ED3\u679C\u7A7A\u6001",
    summary: "\u5DE6\u4FA7\u641C\u7D22\u6CA1\u6709\u5339\u914D\u65F6\u663E\u793A\u660E\u786E\u6587\u6848\u3002",
    files: [f("web/src/preview/render.ts", 3, 1)],
    instructions: 1,
    outcome: "partial"
  },
  {
    minutes: 2100,
    taskId: "t_docs",
    taskTitle: "\u6574\u7406 CLI \u6587\u6863",
    intent: "docs-cli-sync",
    kind: "read",
    title: "\u8BFB\u53D6 README \u7684\u76EE\u5F55\u6811",
    summary: "\u786E\u8BA4 preview \u6E90\u7801\u5728\u76EE\u5F55\u6811\u91CC\u7684\u4F4D\u7F6E\u3002",
    reads: [r("README.md", "\u76EE\u5F55\u4E0E\u6D4B\u8BD5\u6570\u91CF\u6BB5\u843D", 5400)],
    instructions: 1
  },
  {
    minutes: 3e3,
    taskId: "t_fork",
    taskTitle: "\u628A fork \u7ED3\u679C\u5C55\u793A\u5728\u53F3\u680F",
    intent: "fork-result-panel",
    kind: "read",
    title: "\u8BFB\u53D6\u5FEB\u7167 commit \u7D22\u5F15",
    summary: "\u786E\u8BA4 fork \u524D\u5FC5\u987B\u5148 checkpoint\u3002",
    reads: [r("src/reassay/kernel/git_history.py", "commit_for / snapshot_from_commit", 15200)],
    instructions: 1
  },
  {
    minutes: 4320,
    taskId: "t_inbox",
    taskTitle: "\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001",
    intent: "task-inbox",
    kind: "write",
    title: "\u4EFB\u52A1\u9875\u521D\u7248",
    summary: "\u5148\u628A\u4EFB\u52A1\u5217\u8868\u548C\u53F3\u680F\u8BE6\u60C5\u753B\u51FA\u6765\u3002",
    files: [f("web/src/preview/render.ts", 72, 0), f("web/src/preview/style.css", 58, 0)],
    instructions: 4,
    outcome: "partial"
  },
  {
    minutes: 5760,
    taskId: "t_verify",
    taskTitle: "\u9A8C\u8BC1\u4F1A\u8BDD\u5207\u6362",
    intent: "session-switch",
    kind: "read",
    title: "\u8BFB\u53D6\u9ED8\u8BA4\u4F1A\u8BDD\u9009\u62E9",
    summary: "\u786E\u8BA4\u5237\u65B0\u540E\u9009\u4E2D\u6700\u8FD1\u4E00\u4E2A\u4F1A\u8BDD\u3002",
    reads: [r("web/src/preview/store.ts", "state.sessionId \u7684\u521D\u59CB\u5316", 3100)],
    instructions: 1
  },
  {
    minutes: 7200,
    taskId: "t_docs",
    taskTitle: "\u6574\u7406 CLI \u6587\u6863",
    intent: "docs-cli-sync",
    kind: "write",
    title: "\u6587\u6863\u91CC\u8BB0\u5F55\u7A33\u5B9A\u8FB9\u754C",
    summary: "\u8BF4\u660E PreviewStore \u662F\u63A5\u540E\u7AEF\u524D\u7684\u66FF\u6362\u70B9\u3002",
    files: [f("web/src/preview/README.md", 12, 0, "added")],
    instructions: 1
  },
  // 另一个项目的几条，切换 project 后时间线不应为空。
  {
    projectId: "p_northstar",
    minutes: 6,
    taskId: "t_onboarding",
    taskTitle: "Onboarding \u6587\u6848",
    intent: "onboarding-copy",
    kind: "write",
    title: "\u7B2C\u4E00\u5C4F\u53EA\u7559\u521B\u5EFA\u52A8\u4F5C",
    summary: "provider \u548C\u6A21\u578B\u6536\u8FDB\u9ED8\u8BA4\u914D\u7F6E\uFF0C\u521B\u5EFA\u540E\u518D\u5C55\u5F00\u3002",
    files: [f("web/src/preview/fixtures.ts", 14, 3)],
    instructions: 2
  },
  {
    projectId: "p_northstar",
    minutes: 33,
    taskId: "t_onboarding",
    taskTitle: "Onboarding \u6587\u6848",
    intent: "onboarding-copy",
    kind: "read",
    title: "\u8BFB\u53D6\u73B0\u6709 onboarding \u6D41\u7A0B",
    summary: "\u786E\u8BA4\u54EA\u4E9B\u6B65\u9AA4\u53EF\u4EE5\u540E\u7F6E\u5230\u8BBE\u7F6E\u9875\u3002",
    reads: [r("docs/03-kernel.md", "\u542F\u52A8\u4E0E\u5DE5\u4F5C\u533A\u6BB5\u843D", 7200)],
    instructions: 1
  },
  {
    projectId: "p_northstar",
    minutes: 1500,
    taskId: "t_onboarding",
    taskTitle: "Onboarding \u6587\u6848",
    intent: "onboarding-copy",
    kind: "write",
    title: "\u6587\u6848\u53BB\u6389\u8BBE\u7F6E\u5F15\u5BFC",
    summary: "\u9996\u5C4F\u4E0D\u51FA\u73B0 provider/model \u9009\u62E9\u3002",
    files: [f("web/src/preview/render.ts", 9, 6)],
    instructions: 1
  },
  {
    projectId: "p_northstar",
    minutes: 3e3,
    taskId: "t_onboarding",
    taskTitle: "Onboarding \u6587\u6848",
    intent: "onboarding-copy",
    kind: "verify",
    title: "\u6838\u5BF9\u9996\u5C4F\u53EA\u6709\u4E00\u4E2A\u4E3B\u6309\u94AE",
    summary: "\u7A7A\u6001\u548C\u521B\u5EFA\u540E\u7684\u72B6\u6001\u90FD\u53EA\u6709\u4E00\u4E2A\u4E3B\u52A8\u4F5C\u3002",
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
  { id: "local", label: "\u672C\u5730" }
];
var MODELS = {
  deepseek: ["deepseek-v4", "deepseek-v4-flash"],
  anthropic: ["claude-sonnet-4.5", "claude-haiku-4.5"],
  openai: ["gpt-5.2", "gpt-5.2-mini"],
  local: ["qwen3-coder", "llama-4-scout"]
};
var EFFORTS = [
  { id: "low", label: "\u4F4E" },
  { id: "medium", label: "\u4E2D" },
  { id: "high", label: "\u9AD8" }
];
var TASK_STATUS_LABEL = {
  queued: "\u6392\u961F",
  running: "\u8FD0\u884C\u4E2D",
  waiting: "\u7B49\u5F85",
  done: "\u5B8C\u6210"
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
    <div class="pv-mode-switch" role="tablist" aria-label="\u5DE5\u4F5C\u6A21\u5F0F">
      <button class="pv-mode ${state.mode === "chat" ? "active" : ""}"
        data-mode="chat" role="tab" aria-selected="${state.mode === "chat"}">\u5BF9\u8BDD</button>
      <button class="pv-mode ${state.mode === "ide" ? "active" : ""}"
        data-mode="ide" role="tab" aria-selected="${state.mode === "ide"}">IDE</button>
    </div>
    <div class="pv-top-right">
      <a class="pv-back" href="/">\u8FD4\u56DE\u5DE5\u4F5C\u53F0</a>
      <span class="pv-local"><i></i>\u672C\u5730\u9AA8\u67B6</span>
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
        <b>${esc(project?.name ?? "\u672A\u9009\u62E9\u9879\u76EE")}</b>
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
    { key: "today", label: "\u4ECA\u5929" },
    { key: "yesterday", label: "\u6628\u5929" },
    { key: "earlier", label: "\u66F4\u65E9" }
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
  return body === "" ? `<div class="pv-empty small">\u6CA1\u6709\u5339\u914D\u7684\u4F1A\u8BDD\u3002</div>` : body;
}
function sidebar(state) {
  const body = state.sidebarView === "timeline" ? timelineSidebar(state) : `<button class="pv-new-session" data-new-session="true">
          <span>\uFF0B</span> \u65B0\u5EFA\u4F1A\u8BDD
        </button>
        <label class="pv-search">
          <span>\u2315</span>
          <input id="session-search" placeholder="\u641C\u7D22\u4F1A\u8BDD" spellcheck="false"
            value="${esc(state.sessionQuery)}">
        </label>
        <div class="pv-session-list" id="session-list">${sessionList(state)}</div>`;
  return `<aside class="pv-sidebar">
    ${projectPicker(state)}
    ${viewSwitch(state)}
    ${body}
    <div class="pv-sidebar-foot">
      <span class="pv-avatar tiny">Q</span>
      <span><b>\u672C\u5730\u9884\u89C8</b><small>mock \u6570\u636E \xB7 \u4E0D\u8C03\u7528 API</small></span>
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
        <div class="pv-msg-meta">\u4F60 \xB7 ${esc(message.at)}</div>
      </div>
      <span class="pv-avatar human">\u4F60</span>
    </div>`;
  }
  const task = message.taskId ? state.tasks.find((item) => item.id === message.taskId) : void 0;
  const taskCard2 = task === void 0 ? "" : `<button class="pv-task-link" data-task-link="${esc(task.id)}">
          <span class="pv-dot ${statusClass(task.status)}"></span>
          <span><b>${esc(task.title)}</b><small>\u4EFB\u52A1 \xB7 ${TASK_STATUS_LABEL[task.status]}</small></span>
          <span class="pv-link-arrow">\u2192</span>
        </button>`;
  const tool = message.tool === void 0 ? "" : `<div class="pv-tool">
          <span class="pv-tool-icon">\u2318</span>
          <span class="pv-tool-copy">
            <span><b>${esc(message.tool.name)}</b> <code>${esc(message.tool.target)}</code></span>
            <small>${esc(message.tool.detail)}</small>
          </span>
          <span class="pv-tool-state ${message.tool.status}">${message.tool.status === "ok" ? "\u5B8C\u6210" : message.tool.status === "running" ? "\u8FD0\u884C\u4E2D" : "\u62D2\u7EDD"}</span>
        </div>`;
  const thinking = message.thinking === void 0 ? "" : `<details class="pv-thinking">
          <summary>\u601D\u8003\u4E86 12 \u79D2 \xB7 \u5F3A\u5EA6${effortLabel(state.settings.effort)}</summary>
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
        <button type="button" data-detach="${esc(file.id)}" aria-label="\u79FB\u9664\u9644\u4EF6">\xD7</button>
      </span>`
  ).join("");
  const models = MODELS[state.settings.provider].map(
    (model) => `<option value="${esc(model)}" ${model === state.settings.model ? "selected" : ""}>${esc(model)}</option>`
  ).join("");
  return `<div class="pv-composer-wrap">
    <div class="pv-composer">
      ${attachments ? `<div class="pv-composer-files">${attachments}</div>` : ""}
      <textarea id="composer-input" rows="3" spellcheck="false"
        placeholder="\u7ED9 Reassay \u53D1\u6D88\u606F\u2026\uFF08Enter \u53D1\u9001\uFF0CShift+Enter \u6362\u884C\uFF09">${esc(state.draft)}</textarea>
      <div class="pv-composer-bar">
        <div class="pv-composer-tools">
          <button type="button" class="pv-chip-btn" id="attach">\uFF0B \u9644\u4EF6</button>
          <input type="file" id="file-input" multiple hidden>
          <label class="pv-select"><span>provider</span>
            <select id="provider">
              ${PROVIDERS.map(
    (item) => `<option value="${item.id}" ${item.id === state.settings.provider ? "selected" : ""}>${item.label}</option>`
  ).join("")}
            </select>
          </label>
          <label class="pv-select"><span>\u6A21\u578B</span>
            <select id="model">${models}</select>
          </label>
          <label class="pv-select"><span>\u601D\u8003</span>
            <select id="effort">
              ${EFFORTS.map(
    (item) => `<option value="${item.id}" ${item.id === state.settings.effort ? "selected" : ""}>${item.label}</option>`
  ).join("")}
            </select>
          </label>
        </div>
        <button type="button" class="pv-send" id="send">\u53D1\u9001 <span>\u21B5</span></button>
      </div>
      <div class="pv-composer-hint">\u9AA8\u67B6\u9884\u89C8\uFF1A\u6D88\u606F\u53EA\u5B58\u5728\u5F53\u524D\u9875\u9762\uFF0C\u4E0D\u4F1A\u8C03\u7528\u6A21\u578B\u3002</div>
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
          <h2>\u4ECE\u4E00\u4E2A\u95EE\u9898\u5F00\u59CB</h2>
          <p>\u8FD9\u662F\u7EAF\u524D\u7AEF\u9AA8\u67B6\u3002\u9009\u4E00\u4E2A\u65B9\u5411\uFF0C\u6216\u8005\u76F4\u63A5\u5728\u4E0B\u9762\u8F93\u5165\u3002</p>
          <div class="pv-prompts">
            <button data-prompt="\u68C0\u67E5\u4EFB\u52A1\u9875\u7684\u7A7A\u6001">\u68C0\u67E5\u4EFB\u52A1\u9875\u7684\u7A7A\u6001</button>
            <button data-prompt="\u628A fork \u7ED3\u679C\u5C55\u793A\u5728\u53F3\u680F">\u628A fork \u7ED3\u679C\u5C55\u793A\u5728\u53F3\u680F</button>
            <button data-prompt="\u6574\u7406\u8FD9\u8F6E\u7684\u63A5\u53E3\u53D8\u66F4">\u6574\u7406\u8FD9\u8F6E\u7684\u63A5\u53E3\u53D8\u66F4</button>
          </div>
        </div>` : `<div class="pv-day">\u4ECA\u5929</div>${messages.map((message) => messageHTML(state, message)).join("")}`;
  return `<main class="pv-chat">
    <header class="pv-chat-head">
      <div>
        <div class="pv-kicker">${esc(project?.name ?? "")} / SESSION</div>
        <h1>${esc(session?.title ?? "\u65B0\u4F1A\u8BDD")}</h1>
      </div>
      <div class="pv-chat-meta">
        <span class="pv-chip">${esc(providerLabel(state.settings.provider))}</span>
        <span class="pv-chip">${esc(state.settings.model)}</span>
        <span class="pv-chip">\u601D\u8003 ${effortLabel(state.settings.effort)}</span>
        <button class="pv-icon-btn" title="\u66F4\u591A">\u22EF</button>
      </div>
    </header>
    <div class="pv-chat-scroll" id="chat-scroll">
      <div class="pv-chat-inner">${body}</div>
    </div>
    ${composer(state)}
  </main>`;
}
function tickDetail(state, tick) {
  const outcome = tick.outcome === "ok" ? "\u5B8C\u6210" : tick.outcome === "denied" ? "\u88AB\u62D2\u7EDD" : "\u90E8\u5206\u5B8C\u6210";
  const files = tick.files.length === 0 ? `<div class="pv-empty small">\u8FD9\u4E00\u62CD\u6CA1\u6709\u6539\u52A8\u6587\u4EF6\u3002</div>` : tick.files.map(
    (file) => `<div class="pv-file-row">
              <span class="pv-file-kind ${file.kind}">${file.kind === "added" ? "\u65B0\u589E" : file.kind === "removed" ? "\u5220\u9664" : "\u4FEE\u6539"}</span>
              <code>${esc(file.path)}</code>
              <span class="pv-diffstat">${file.insertions ? `+${file.insertions}` : ""} ${file.deletions ? `\u2212${file.deletions}` : ""}</span>
            </div>`
  ).join("");
  const reads = tick.reads.length === 0 ? `<div class="pv-empty small">\u8FD9\u4E00\u62CD\u6CA1\u6709\u8BFB\u53D6\u8BB0\u5F55\u3002</div>` : tick.reads.map(
    (read) => `<div class="pv-read-row">
              <code>${esc(read.path)}</code>
              <span>${esc(read.detail)}</span>
              <small>${(read.bytes / 1024).toFixed(1)} KB</small>
            </div>`
  ).join("");
  return `<main class="pv-tick-detail">
    <header class="pv-tick-head">
      <button class="pv-back-chip" data-tick-back="true">\u2190 \u56DE\u5230\u5BF9\u8BDD</button>
      <div class="pv-kicker">TICK #${tick.index} \xB7 ${dayLabel(tick.at)} ${timeText(tick.at)} \xB7 <code>${esc(tick.snapshot)}</code></div>
      <h1>${esc(tick.title)}</h1>
      <p class="pv-tick-sub">${esc(tick.summary)}</p>
      <div class="pv-tick-chips">
        <span class="pv-chip">\u4EFB\u52A1 \xB7 ${esc(tick.taskTitle)}</span>
        <span class="pv-chip">intent \xB7 ${esc(tick.intent)}</span>
        <span class="pv-chip">${TICK_KIND_LABEL[tick.kind]}</span>
        <span class="pv-chip ${tick.outcome === "ok" ? "ok" : "warn"}">${outcome}</span>
      </div>
    </header>
    <div class="pv-tick-scroll">
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>\u6539\u52A8\u6587\u4EF6</h3><span>${tick.files.length}</span></div>
        <div class="pv-rows">${files}</div>
      </div>
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>\u8BFB\u53D6</h3><span>${tick.reads.length}</span></div>
        <div class="pv-rows">${reads}</div>
      </div>
      <div class="pv-tick-section">
        <div class="pv-section-head"><h3>\u8FD9\u4E00\u62CD\u7684\u8BB0\u5F55</h3><span>tick #${tick.index}</span></div>
        <div class="pv-kv"><span>\u6307\u4EE4</span><b>${tick.instructionCount} \u6761</b></div>
        <div class="pv-kv"><span>\u7ED3\u679C</span><b>${outcome}</b></div>
        <div class="pv-kv"><span>\u5FEB\u7167</span><code>${esc(tick.snapshot)}</code></div>
        <div class="pv-kv"><span>task / intent</span><code>${esc(tick.taskId)} \xB7 ${esc(tick.intent)}</code></div>
      </div>
    </div>
  </main>`;
}
function browser(state) {
  return `<div class="pv-browser">
    <form class="pv-browser-bar" id="browser-form">
      <button type="button" class="pv-icon-btn" title="\u540E\u9000">\u2190</button>
      <button type="button" class="pv-icon-btn" title="\u524D\u8FDB">\u2192</button>
      <button type="submit" class="pv-icon-btn" title="\u6253\u5F00">\u21BB</button>
      <input id="browser-url" value="${esc(state.browserUrl)}" spellcheck="false"
        aria-label="\u5730\u5740">
      <button type="submit" class="pv-go">\u6253\u5F00</button>
    </form>
    <div class="pv-browser-stage">
      <div class="pv-web-page">
        <div class="pv-web-top"><span>PREVIEW PAGE</span><span>\u4E0D\u53D1\u8BF7\u6C42</span></div>
        <div class="pv-web-kicker">REASSAY / LOCAL</div>
        <h2>\u5148\u628A\u754C\u9762\u8DD1\u8D77\u6765\uFF0C<br>\u518D\u8C08\u6D41\u7A0B\u3002</h2>
        <p>\u8FD9\u662F <code>${esc(state.browserUrl)}</code> \u7684\u672C\u5730\u5360\u4F4D\u9875\u3002\u771F\u6B63\u7684\u6D4F\u89C8\u5668\u548C\u6587\u4EF6\u9884\u89C8\u4F1A\u8D70\u53F3\u4FA7\u8FD9\u5757\u9762\u677F\u3002</p>
        <div class="pv-web-grid">
          <div><b>\u4EFB\u52A1\u8FFD\u8E2A</b><span>\u8FD0\u884C\u4E2D\u3001\u7B49\u5F85\u3001\u5B8C\u6210\u7684\u4EFB\u52A1\u90FD\u770B\u5F97\u5230\u3002</span></div>
          <div><b>\u4EFB\u52A1\u53D1\u5E03</b><span>\u586B\u6807\u9898\u548C\u8BF4\u660E\uFF0C\u53D1\u5E03\u540E\u8FDB\u5165\u4EFB\u52A1\u5217\u8868\u3002</span></div>
          <div><b>IDE</b><span>\u9876\u90E8\u5207\u6362\u540E\u662F\u6587\u4EF6\u6811 + \u7F16\u8F91\u5668 + \u7EC8\u7AEF\u3002</span></div>
        </div>
        <div class="pv-web-foot">\u9AA8\u67B6\u5360\u4F4D \xB7 \u771F\u5B9E\u9875\u9762\u63A5\u5165\u65F6\u66FF\u6362\u8FD9\u4E00\u5C42</div>
      </div>
    </div>
  </div>`;
}
function taskCard(task) {
  const priority = { low: "\u4F4E", normal: "\u4E2D", high: "\u9AD8" }[task.priority];
  return `<div class="pv-task ${task.status}" data-task-id="${esc(task.id)}" role="button" tabindex="0">
    <div class="pv-task-top">
      ${statusDot(task.status)}
      <b>${esc(task.title)}</b>
      <span class="pv-task-status ${statusClass(task.status)}">${TASK_STATUS_LABEL[task.status]}</span>
    </div>
    <p>${esc(task.description)}</p>
    <div class="pv-task-meta">${esc(task.executor)} \xB7 \u4F18\u5148\u7EA7 ${priority} \xB7 ${esc(task.updatedAt)}</div>
    <div class="pv-progress"><i style="width:${task.progress}%"></i></div>
  </div>`;
}
function taskDetail(state) {
  const task = state.tasks.find((item) => item.id === state.taskDetailId);
  if (task === void 0) return "";
  const session = state.sessions.find((item) => item.id === task.sessionId);
  return `<div class="pv-task-detail">
    <div class="pv-detail-head"><span>\u4EFB\u52A1\u8BE6\u60C5</span>
      <button class="pv-icon-btn" data-task-close="true" aria-label="\u5173\u95ED">\xD7</button>
    </div>
    <h3>${esc(task.title)}</h3>
    <p>${esc(task.description)}</p>
    <div class="pv-kv"><span>\u72B6\u6001</span><b>${TASK_STATUS_LABEL[task.status]}</b></div>
    <div class="pv-kv"><span>\u6267\u884C\u5668</span><b>${esc(task.executor)}</b></div>
    <div class="pv-kv"><span>\u8FDB\u5EA6</span><b>${task.progress}%</b></div>
    <div class="pv-kv"><span>ID</span><code>${esc(task.id)}</code></div>
    ${session ? `<button class="pv-ghost wide" data-session-id="${esc(session.id)}">\u6253\u5F00\u5173\u8054\u4F1A\u8BDD</button>` : ""}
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
      <div><div class="pv-kicker">TASK TRACKING</div><h2>\u4EFB\u52A1\u8FFD\u8E2A</h2></div>
      <button class="pv-ghost" data-goto-publish="true">\uFF0B \u53D1\u5E03</button>
    </div>
    <div class="pv-task-summary">
      <span><b>${counts.running}</b> \u8FD0\u884C\u4E2D</span>
      <span><b>${counts.waiting}</b> \u7B49\u5F85</span>
      <span><b>${counts.queued}</b> \u6392\u961F</span>
    </div>
    <div class="pv-task-list">
      ${rows.length === 0 ? `<div class="pv-empty small">\u8FD9\u4E2A\u9879\u76EE\u8FD8\u6CA1\u6709\u4EFB\u52A1\u3002</div>` : rows.map(taskCard).join("")}
    </div>
    ${taskDetail(state)}
  </div>`;
}
function publish(state) {
  return `<div class="pv-publish">
    <div class="pv-panel-head">
      <div><div class="pv-kicker">TASK PUBLISH</div><h2>\u53D1\u5E03\u4EFB\u52A1</h2></div>
      <span class="pv-chip">\u9AA8\u67B6</span>
    </div>
    <p class="pv-panel-sub">\u53D1\u5E03\u540E\u8FDB\u5165\u672C\u9879\u76EE\u7684\u4EFB\u52A1\u8FFD\u8E2A\uFF0C\u5E76\u5728\u5F53\u524D\u4F1A\u8BDD\u91CC\u7559\u4E00\u6761\u7CFB\u7EDF\u6D88\u606F\u3002</p>
    <form id="publish-form">
      <label class="pv-field"><span>\u6807\u9898</span>
        <input id="publish-title" placeholder="\u4F8B\u5982\uFF1A\u8865\u4EFB\u52A1\u6536\u4EF6\u7BB1\u7684\u7A7A\u6001" autocomplete="off">
      </label>
      <label class="pv-field"><span>\u8BF4\u660E</span>
        <textarea id="publish-desc" rows="4" placeholder="\u8981\u505A\u4EC0\u4E48\u3001\u9A8C\u6536\u662F\u4EC0\u4E48"></textarea>
      </label>
      <div class="pv-field-row">
        <label class="pv-field"><span>\u6267\u884C\u5668</span>
          <select id="publish-executor">
            <option>deepseek-v4</option>
            <option>claude-sonnet-4.5</option>
            <option>gpt-5.2</option>
            <option>\u672A\u5206\u914D</option>
          </select>
        </label>
        <label class="pv-field"><span>\u4F18\u5148\u7EA7</span>
          <select id="publish-priority">
            <option value="normal" selected>\u4E2D</option>
            <option value="high">\u9AD8</option>
            <option value="low">\u4F4E</option>
          </select>
        </label>
      </div>
      <div class="pv-form-error" id="publish-error" hidden>\u6807\u9898\u548C\u8BF4\u660E\u90FD\u8981\u586B\u3002</div>
      <button type="submit" class="pv-primary wide">\u53D1\u5E03\u4EFB\u52A1</button>
    </form>
    <div class="pv-publish-note">\u9AA8\u67B6\u53EA\u628A\u4EFB\u52A1\u63D2\u8FDB\u53F3\u4FA7\u5217\u8868\uFF0C\u4E0D\u542F\u52A8\u6267\u884C\u5668\u3001\u4E0D\u5199\u540E\u7AEF\u3002</div>
  </div>`;
}
function rightPanel(state) {
  const tabs = [
    { id: "browser", label: "\u6D4F\u89C8\u5668" },
    { id: "tasks", label: "\u4EFB\u52A1" },
    { id: "publish", label: "\u53D1\u5E03" }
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
      <div class="pv-editor-tab active"><span>${file?.name.endsWith(".py") ? "Py" : "Md"}</span>${esc(file?.name ?? "\u672A\u6253\u5F00\u6587\u4EF6")}<span>\xD7</span></div>
      <div class="pv-editor-spacer"></div>
      <span class="pv-editor-path">${esc(file?.path ?? "")}</span>
    </div>
    <div class="pv-editor-body">
      <div class="pv-gutter">${lines.map((_, index) => `<span>${index + 1}</span>`).join("")}</div>
      <pre class="pv-code">${lines.map((line) => `<span class="pv-code-line">${highlight(line) || " "}</span>`).join("")}</pre>
    </div>
    <div class="pv-statusbar">
      <span>Python</span><span>UTF-8</span><span>Ln 1, Col 1</span>
      <span class="pv-statusbar-spacer"></span><span>\u9AA8\u67B6 \xB7 \u53EA\u8BFB</span>
    </div>
    <div class="pv-terminal">
      <div class="pv-terminal-head"><span>\u7EC8\u7AEF</span><span>\u2304</span></div>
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
      <span><b>\u53EA\u8BFB\u9AA8\u67B6</b><small>\u6CA1\u6709\u771F\u5B9E\u6587\u4EF6\u7CFB\u7EDF</small></span>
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
  read: "\u8BFB\u53D6",
  write: "\u5199\u5165",
  task: "\u4EFB\u52A1",
  verify: "\u6838\u9A8C",
  system: "\u7CFB\u7EDF"
};
var TICK_RANGE_LABEL = {
  today: "\u4ECA\u5929",
  "7d": "7 \u5929",
  all: "\u5168\u90E8"
};
function timeText(at) {
  return new Date(at * 1e3).toLocaleTimeString("zh-CN", {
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
  if (diff === 0) return "\u4ECA\u5929";
  if (diff === 1) return "\u6628\u5929";
  return `${date.getMonth() + 1} \u6708 ${date.getDate()} \u65E5`;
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
    return `<div class="pv-empty small">\u6CA1\u6709\u5339\u914D\u7684\u6B65\u9AA4\u3002\u8BD5\u8BD5\u6E05\u7A7A\u641C\u7D22\u6216\u653E\u5BBD\u65F6\u95F4\u3002</div>`;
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
          ${tick.outcome === "ok" ? "" : `<span class="pv-tick-outcome ${tick.outcome}">${tick.outcome === "denied" ? "\u62D2\u7EDD" : "\u90E8\u5206"}</span>`}
          <span class="pv-tick-no">#${tick.index}</span>
        </span>
        <span class="pv-tick-title">${esc(tick.title)}</span>
        <span class="pv-tick-meta">${esc(tick.taskTitle)} \xB7 ${changed} \u6587\u4EF6 \xB7 ${reads} \u8BFB\u53D6</span>
      </button>`;
  }).join("");
  const more = all.length > state.tickLimit ? `<button class="pv-load-more" data-tick-more="true">\u52A0\u8F7D\u66F4\u591A\uFF08${all.length - state.tickLimit}\uFF09</button>` : "";
  return `${rows}${more}`;
}
function viewSwitch(state) {
  return `<div class="pv-view-switch" role="tablist" aria-label="\u5DE6\u680F\u89C6\u56FE">
    <button class="${state.sidebarView === "sessions" ? "active" : ""}" data-sidebar-view="sessions">\u4F1A\u8BDD</button>
    <button class="${state.sidebarView === "timeline" ? "active" : ""}" data-sidebar-view="timeline">\u65F6\u95F4\u7EBF</button>
  </div>`;
}
function timelineSidebar(state) {
  const all = filteredTicks(state);
  const shown = Math.min(all.length, state.tickLimit);
  const ranges = ["today", "7d", "all"];
  return `<label class="pv-search">
      <span>\u2315</span>
      <input id="tick-search" placeholder="\u641C\u7D22 task / intent / \u6807\u9898" spellcheck="false"
        value="${esc(state.tickQuery)}">
    </label>
    <div class="pv-tick-filters">
      <div class="pv-range">
        ${ranges.map(
    (range) => `<button class="${state.tickRange === range ? "active" : ""}" data-tick-range="${range}">${TICK_RANGE_LABEL[range]}</button>`
  ).join("")}
      </div>
      <select id="tick-kind" class="pv-kind-select" aria-label="\u6B65\u9AA4\u7C7B\u578B">
        <option value="all" ${state.tickKind === "all" ? "selected" : ""}>\u5168\u90E8\u7C7B\u578B</option>
        <option value="write" ${state.tickKind === "write" ? "selected" : ""}>\u5199\u5165</option>
        <option value="read" ${state.tickKind === "read" ? "selected" : ""}>\u8BFB\u53D6</option>
        <option value="task" ${state.tickKind === "task" ? "selected" : ""}>\u4EFB\u52A1</option>
        <option value="verify" ${state.tickKind === "verify" ? "selected" : ""}>\u6838\u9A8C</option>
      </select>
    </div>
    <label class="pv-date">
      <span>\u65E5\u671F</span>
      <input type="date" id="tick-date" value="${esc(state.tickDate)}">
    </label>
    <div class="pv-tick-count">\u6700\u8FD1 ${shown} / ${all.length} \u62CD</div>
    <div class="pv-tick-list" id="tick-list">${renderTickList(state)}</div>`;
}

// src/preview/store.ts
var sequence = 0;
function nextId(prefix) {
  sequence += 1;
  return `${prefix}_${Date.now().toString(36)}_${sequence}`;
}
function now() {
  return (/* @__PURE__ */ new Date()).toLocaleTimeString("zh-CN", {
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
      title: "\u65B0\u4F1A\u8BDD",
      preview: "\u8FD8\u6CA1\u6709\u6D88\u606F",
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
          updatedAt: "\u521A\u521A"
        };
        state.tasks.unshift(task);
        state.messages.push({
          id: nextId("m"),
          sessionId: state.sessionId,
          role: "system",
          content: `\u4EFB\u52A1\u5DF2\u53D1\u5E03\uFF1A${title}`,
          at: now(),
          taskId: task.id
        });
        touch(state.sessionId, `\u4EFB\u52A1\u5DF2\u53D1\u5E03\uFF1A${title}`);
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
      text: "\u6536\u5230\u3002\u8FD9\u662F\u9AA8\u67B6\u91CC\u7684\u5360\u4F4D\u56DE\u590D\u2014\u2014\u771F\u6B63\u63A5\u5165\u6A21\u578B\u540E\uFF0C\u8FD9\u91CC\u4F1A\u6D41\u5F0F\u8FD4\u56DE\u3002\u4F60\u53EF\u4EE5\u5148\u70B9\u53F3\u4FA7\u300C\u4EFB\u52A1\u300D\u770B\u53D1\u5E03\u7ED3\u679C\uFF0C\u6216\u5207\u5230 IDE \u6A21\u5F0F\u770B\u5E03\u5C40\u3002"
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
    count.textContent = `\u6700\u8FD1 ${Math.min(all.length, state.tickLimit)} / ${all.length} \u62CD`;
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
      executor: executor?.value ?? "\u672A\u5206\u914D",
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
