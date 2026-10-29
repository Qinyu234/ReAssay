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
    taskTitle: "补任务收件箱的空态",
    intent: "task-inbox",
    kind: "write",
    title: "任务页补空态与发布入口",
    summary: "没有任何 execution 时不再显示空白；发布入口保持在右栏。",
    files: [f("web/src/preview/render.ts", 42, 6), f("web/src/preview/style.css", 28, 0)],
    instructions: 3,
  },
  {
    minutes: 8,
    taskId: "t_inbox",
    taskTitle: "补任务收件箱的空态",
    intent: "task-inbox",
    kind: "read",
    title: "读取 task / execution 的记录结构",
    summary: "确认 TaskRow 与 ExecutionRow 哪些字段能直接给任务页用。",
    reads: [
      r("src/reassay/kernel/interface.py", "TaskRow / ExecutionRow 与 submit 记录顺序", 18240),
      r("src/reassay/kernel/tasks.py", "task 状态派生规则", 9216),
    ],
    instructions: 2,
  },
  {
    minutes: 15,
    taskId: "t_inbox",
    taskTitle: "补任务收件箱的空态",
    intent: "task-inbox",
    kind: "write",
    title: "任务页接入右栏 tab",
    summary: "把任务列表、执行详情和发布入口拆成三个右栏视图。",
    files: [f("web/src/preview/render.ts", 63, 12), f("web/src/preview/main.ts", 18, 4)],
    instructions: 4,
  },
  {
    minutes: 24,
    taskId: "t_fork",
    taskTitle: "把 fork 结果展示在右栏",
    intent: "fork-result-panel",
    kind: "read",
    title: "读取 fork 的返回值",
    summary: "确认 Gateway.fork 返回 name / path / commit / snapshot_id。",
    reads: [
      r("src/reassay/kernel/interface.py", "ForkRow 与 _fork_name 的安全约束", 16400),
    ],
    instructions: 1,
  },
  {
    minutes: 37,
    taskId: "t_fork",
    taskTitle: "把 fork 结果展示在右栏",
    intent: "fork-result-panel",
    kind: "write",
    title: "fork 结果落到右栏",
    summary: "不再只弹 toast；右栏增加路径、commit 和文件清单。",
    files: [f("web/src/preview/render.ts", 21, 3), f("web/src/preview/style.css", 34, 2)],
    instructions: 2,
  },
  {
    minutes: 52,
    taskId: "t_docs",
    taskTitle: "整理 CLI 文档",
    intent: "docs-cli-sync",
    kind: "read",
    title: "读取 03 文档的 §7",
    summary: "核对启动命令和新增 HTTP 路由的写法。",
    reads: [r("docs/03-kernel.md", "§7.1–§7.3 的启动与桌面壳段落", 24800)],
    instructions: 1,
  },
  {
    minutes: 68,
    taskId: "t_verify",
    taskTitle: "验证会话切换",
    intent: "session-switch",
    kind: "write",
    title: "验证会话切换的落点",
    summary: "切换 session 后刷新任务详情，避免显示上一个会话的数据。",
    files: [f("web/src/preview/main.ts", 9, 5)],
    instructions: 2,
  },
  {
    minutes: 86,
    taskId: "t_inbox",
    taskTitle: "补任务收件箱的空态",
    intent: "task-inbox",
    kind: "read",
    title: "读取右栏面板结构",
    summary: "确认浏览器 / 任务 / 发布三个 tab 的切换方式。",
    reads: [r("web/src/preview/render.ts", "rightPanel 与三个 tab 的渲染分支", 12800)],
    instructions: 1,
  },
  {
    minutes: 110,
    taskId: "t_docs",
    taskTitle: "整理 CLI 文档",
    intent: "docs-cli-sync",
    kind: "write",
    title: "补 /preview 的执行说明",
    summary: "写清纯前端骨架的边界：不调用后端 API。",
    files: [f("docs/03-kernel.md", 12, 1), f("README.md", 4, 2)],
    instructions: 2,
  },
  {
    minutes: 140,
    taskId: "t_fork",
    taskTitle: "把 fork 结果展示在右栏",
    intent: "fork-result-panel",
    kind: "read",
    title: "读取 worktree 失败分类",
    summary: "区分没有 commit、目标已存在和 git 不在 PATH。",
    reads: [
      r("src/reassay/kernel/git_history.py", "fork 的 GitError 分支", 7600),
      r("src/reassay/kernel/server.py", "409 fork_failed 的映射", 5430),
    ],
    instructions: 2,
  },
  {
    minutes: 175,
    taskId: "t_inbox",
    taskTitle: "补任务收件箱的空态",
    intent: "task-inbox",
    kind: "write",
    title: "任务页加空态",
    summary: "无任务、无执行、无匹配搜索各有一条明确文案。",
    files: [f("web/src/preview/render.ts", 17, 0)],
    instructions: 1,
  },
  {
    minutes: 215,
    taskId: "t_verify",
    taskTitle: "验证会话切换",
    intent: "session-switch",
    kind: "write",
    title: "新会话标题跟随首条消息",
    summary: "标题不再永远叫新会话；只取首条用户消息。",
    files: [f("web/src/preview/store.ts", 8, 1)],
    instructions: 1,
  },
  {
    minutes: 260,
    taskId: "t_docs",
    taskTitle: "整理 CLI 文档",
    intent: "docs-cli-sync",
    kind: "read",
    title: "读取任务索引的测试",
    summary: "确认任务 / 执行记录在重启后仍能恢复。",
    reads: [r("tests/test_kernel_tasks.py", "重开状态目录后的断言", 6800)],
    instructions: 1,
  },
  {
    minutes: 320,
    taskId: "t_inbox",
    taskTitle: "补任务收件箱的空态",
    intent: "task-inbox",
    kind: "write",
    title: "右栏任务详情可展开",
    summary: "点任务卡展开状态、执行器、进度和关联会话。",
    files: [f("web/src/preview/render.ts", 31, 2), f("web/src/preview/style.css", 44, 0)],
    instructions: 3,
  },
  {
    minutes: 1500,
    taskId: "t_verify",
    taskTitle: "验证会话切换",
    intent: "session-switch",
    kind: "read",
    title: "读取会话与项目的绑定",
    summary: "确认切换 project 时如何选择第一条 session。",
    reads: [r("web/src/preview/store.ts", "project / session 的状态迁移", 4200)],
    instructions: 1,
  },
  {
    minutes: 1620,
    taskId: "t_docs",
    taskTitle: "整理 CLI 文档",
    intent: "docs-cli-sync",
    kind: "write",
    title: "补 /preview 截图",
    summary: "把对话与 IDE 两张图放进 03 文档。",
    files: [f("docs/03-kernel.md", 4, 0), f("docs/assets/preview.png", 1, 0, "added")],
    instructions: 1,
  },
  {
    minutes: 1740,
    taskId: "t_fork",
    taskTitle: "把 fork 结果展示在右栏",
    intent: "fork-result-panel",
    kind: "write",
    title: "fork 默认名加随机后缀",
    summary: "同一快照重复 fork 不再撞已有 worktree。",
    files: [f("src/reassay/kernel/interface.py", 6, 2), f("tests/test_kernel_server.py", 9, 0)],
    instructions: 2,
  },
  {
    minutes: 1860,
    taskId: "t_inbox",
    taskTitle: "补任务收件箱的空态",
    intent: "task-inbox",
    kind: "read",
    title: "读取 /preview 的 mock 结构",
    summary: "确认 fixtures 与 store 的稳定边界。",
    reads: [r("web/src/preview/types.ts", "PreviewState / PreviewAction / PreviewStore", 3900)],
    instructions: 1,
  },
  {
    minutes: 1980,
    taskId: "t_verify",
    taskTitle: "验证会话切换",
    intent: "session-switch",
    kind: "write",
    title: "搜索无结果空态",
    summary: "左侧搜索没有匹配时显示明确文案。",
    files: [f("web/src/preview/render.ts", 3, 1)],
    instructions: 1,
    outcome: "partial",
  },
  {
    minutes: 2100,
    taskId: "t_docs",
    taskTitle: "整理 CLI 文档",
    intent: "docs-cli-sync",
    kind: "read",
    title: "读取 README 的目录树",
    summary: "确认 preview 源码在目录树里的位置。",
    reads: [r("README.md", "目录与测试数量段落", 5400)],
    instructions: 1,
  },
  {
    minutes: 3000,
    taskId: "t_fork",
    taskTitle: "把 fork 结果展示在右栏",
    intent: "fork-result-panel",
    kind: "read",
    title: "读取快照 commit 索引",
    summary: "确认 fork 前必须先 checkpoint。",
    reads: [r("src/reassay/kernel/git_history.py", "commit_for / snapshot_from_commit", 15200)],
    instructions: 1,
  },
  {
    minutes: 4320,
    taskId: "t_inbox",
    taskTitle: "补任务收件箱的空态",
    intent: "task-inbox",
    kind: "write",
    title: "任务页初版",
    summary: "先把任务列表和右栏详情画出来。",
    files: [f("web/src/preview/render.ts", 72, 0), f("web/src/preview/style.css", 58, 0)],
    instructions: 4,
    outcome: "partial",
  },
  {
    minutes: 5760,
    taskId: "t_verify",
    taskTitle: "验证会话切换",
    intent: "session-switch",
    kind: "read",
    title: "读取默认会话选择",
    summary: "确认刷新后选中最近一个会话。",
    reads: [r("web/src/preview/store.ts", "state.sessionId 的初始化", 3100)],
    instructions: 1,
  },
  {
    minutes: 7200,
    taskId: "t_docs",
    taskTitle: "整理 CLI 文档",
    intent: "docs-cli-sync",
    kind: "write",
    title: "文档里记录稳定边界",
    summary: "说明 PreviewStore 是接后端前的替换点。",
    files: [f("web/src/preview/README.md", 12, 0, "added")],
    instructions: 1,
  },
  // 另一个项目的几条，切换 project 后时间线不应为空。
  {
    projectId: "p_northstar",
    minutes: 6,
    taskId: "t_onboarding",
    taskTitle: "Onboarding 文案",
    intent: "onboarding-copy",
    kind: "write",
    title: "第一屏只留创建动作",
    summary: "provider 和模型收进默认配置，创建后再展开。",
    files: [f("web/src/preview/fixtures.ts", 14, 3)],
    instructions: 2,
  },
  {
    projectId: "p_northstar",
    minutes: 33,
    taskId: "t_onboarding",
    taskTitle: "Onboarding 文案",
    intent: "onboarding-copy",
    kind: "read",
    title: "读取现有 onboarding 流程",
    summary: "确认哪些步骤可以后置到设置页。",
    reads: [r("docs/03-kernel.md", "启动与工作区段落", 7200)],
    instructions: 1,
  },
  {
    projectId: "p_northstar",
    minutes: 1500,
    taskId: "t_onboarding",
    taskTitle: "Onboarding 文案",
    intent: "onboarding-copy",
    kind: "write",
    title: "文案去掉设置引导",
    summary: "首屏不出现 provider/model 选择。",
    files: [f("web/src/preview/render.ts", 9, 6)],
    instructions: 1,
  },
  {
    projectId: "p_northstar",
    minutes: 3000,
    taskId: "t_onboarding",
    taskTitle: "Onboarding 文案",
    intent: "onboarding-copy",
    kind: "verify",
    title: "核对首屏只有一个主按钮",
    summary: "空态和创建后的状态都只有一个主动作。",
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
