import type {
  ChatMessage,
  FileNode,
  Project,
  Session,
  Task,
} from "./types.js";

export interface Seed {
  projects: Project[];
  sessions: Session[];
  messages: ChatMessage[];
  tasks: Task[];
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
    title: "任务页与执行审计",
    preview: "把 task 的全部 execution 展开，点开能看完整 instruction。",
    time: "10:42",
    day: "today",
  },
  {
    id: "s_fork",
    projectId: "p_reassay",
    title: "快照 fork 的入口",
    preview: "Fork 按钮放在快照头，默认落到 state/forks。",
    time: "09:18",
    day: "today",
  },
  {
    id: "s_docs",
    projectId: "p_reassay",
    title: "整理 CLI 文档",
    preview: "把 03-kernel 的 §7 命令和新的 HTTP 路由对齐。",
    time: "昨天",
    day: "yesterday",
  },
  {
    id: "s_onboarding",
    projectId: "p_northstar",
    title: "Onboarding 文案",
    preview: "第一屏只保留一个动作：创建工作区。",
    time: "昨天",
    day: "yesterday",
  },
  {
    id: "s_bench",
    projectId: "p_reassay",
    title: "评测口径对照",
    preview: "把 bootstrap 配置和固定评测分开记录。",
    time: "周一",
    day: "earlier",
  },
];

const MESSAGES: ChatMessage[] = [
  {
    id: "m1",
    sessionId: "s_audit",
    role: "user",
    content:
      "把任务页做出来。左侧选任务，中间看消息，右侧能打开文件。先把审批链跑通。",
    at: "10:31",
  },
  {
    id: "m2",
    sessionId: "s_audit",
    role: "assistant",
    content:
      "我先按现有 task/execution 记录做索引，不新增授权语义。任务页只读，执行详情走一条单独的审计接口。",
    at: "10:32",
    thinking:
      "任务状态由 execution 派生，不能把 task 当授权对象；执行内容含 arguments，按需单独取，避免每帧 view 都变重。",
    tool: {
      name: "read",
      target: "src/reassay/kernel/interface.py",
      status: "ok",
      detail: "查看 TaskRow / ExecutionRow 与 Gateway.submit 的记录顺序。",
    },
  },
  {
    id: "m3",
    sessionId: "s_audit",
    role: "user",
    content: "执行记录要能点开看完整 instruction，denied 也要能看到原因。",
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
      "已经接上 `GET /v1/executions/{id}`。右侧「任务」里每条执行都可展开，denied 会显示 refusal 和完整参数；任务本身不存状态。",
    at: "10:41",
    taskId: "t_inbox",
  },
  {
    id: "m5",
    sessionId: "s_audit",
    role: "system",
    content: "任务已发布：补任务收件箱的空态",
    at: "10:42",
  },
  {
    id: "m6",
    sessionId: "s_fork",
    role: "user",
    content: "从历史快照开一个独立工作区，但不要复制对象库。",
    at: "09:12",
  },
  {
    id: "m7",
    sessionId: "s_fork",
    role: "assistant",
    content:
      "走 `git worktree add --detach`，目标锁在 `state/forks/`。默认名带随机后缀，重复 fork 不撞已有目录。",
    at: "09:18",
    tool: {
      name: "write",
      target: "state/forks/fork-686d49bb-ca8240",
      status: "ok",
      detail: "worktree 已创建；原快照和对象库都没有被复制。",
    },
  },
  {
    id: "m8",
    sessionId: "s_docs",
    role: "user",
    content: "把新增的三条 HTTP 路由补进 03 文档。",
    at: "昨天",
  },
  {
    id: "m9",
    sessionId: "s_docs",
    role: "assistant",
    content:
      "已经补上 `/v1/tasks/{id}`、`/v1/executions/{id}` 和 `/v1/snapshots/{id}/forks`，并同步了测试数。",
    at: "昨天",
  },
  {
    id: "m10",
    sessionId: "s_onboarding",
    role: "user",
    content: "新用户进来不要先看到设置，先让他创建一个工作区。",
    at: "昨天",
  },
  {
    id: "m11",
    sessionId: "s_onboarding",
    role: "assistant",
    content:
      "第一屏改成一个输入框 + 一个主按钮；provider 和模型收进默认配置，创建后再展开。",
    at: "昨天",
  },
  {
    id: "m12",
    sessionId: "s_bench",
    role: "user",
    content: "评测口径要固定，别让 agent 自己改 Eval。",
    at: "周一",
  },
  {
    id: "m13",
    sessionId: "s_bench",
    role: "assistant",
    content:
      "Goal / Eval / Policy 分开记；同一轮优化里 Eval 只能读，不能写。",
    at: "周一",
  },
];

const TASKS: Task[] = [
  {
    id: "t_inbox",
    projectId: "p_reassay",
    sessionId: "s_audit",
    title: "补任务收件箱的空态",
    description:
      "任务页在没有任何 execution 时给出明确空态，并保留「发布任务」入口。",
    status: "running",
    priority: "high",
    executor: "deepseek-v4",
    progress: 62,
    updatedAt: "2 分钟前",
  },
  {
    id: "t_fork",
    projectId: "p_reassay",
    sessionId: "s_fork",
    title: "把 fork 结果展示在右栏",
    description: "fork 成功后展示目标路径、commit 和文件数，不做成 toast 孤岛。",
    status: "waiting",
    priority: "normal",
    executor: "claude-sonnet-4.5",
    progress: 30,
    updatedAt: "12 分钟前",
  },
  {
    id: "t_docs",
    projectId: "p_reassay",
    sessionId: "s_docs",
    title: "整理 CLI 文档",
    description: "§7 的命令与 HTTP 路由互相对照，补一条最小启动示例。",
    status: "queued",
    priority: "low",
    executor: "未分配",
    progress: 0,
    updatedAt: "1 小时前",
  },
  {
    id: "t_verify",
    projectId: "p_reassay",
    sessionId: "s_audit",
    title: "验证会话切换",
    description: "切换 session 后执行列表、草稿和右栏状态都要跟着变。",
    status: "done",
    priority: "normal",
    executor: "deepseek-v4",
    progress: 100,
    updatedAt: "昨天",
  },
];

const INTERFACE_PY = `"""L6 接入契约：一条 instruction 进，一条记录出。"""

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

const TASKS_PY = `"""task 只是人类可读的索引，不是授权。"""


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

const KERNEL_DOC = `## 任务与执行记录

task 是索引，不是授权。一条 instruction 对应一条 execution；
execution_id 在授权之前生成，所以 denied 也有 id。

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

export function createSeed(): Seed {
  return {
    projects: PROJECTS,
    sessions: SESSIONS,
    messages: MESSAGES,
    tasks: TASKS,
    files: FILES,
    openFile: "src/kernel/interface.py",
  };
}
