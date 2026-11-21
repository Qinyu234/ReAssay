# 子代理考察（D3）

> 这是**考察**，不是设计。三份原始笔记照抄在同一个目录里，这一页只写
> 「多处独立收敛的结论」和「对我们意味着什么」。方案等 D7 裁决。

## 三份笔记

| 文件 | 覆盖 | 来源数 |
|---|---|---:|
| [`agent-products.md`](agent-products.md) | Claude Code / Codex / Devin / OpenHands / AutoGen / CrewAI / LangGraph / Agents SDK / Windsurf：subagent 与 session 怎么分 | 43 |
| [`os-precedents.md`](os-precedents.md) | Erlang 监督树、Unix 进程组、K8s Job/所有权、systemd、cgroups/namespace、WASI、gVisor、Firecracker | 39 |
| [`authority.md`](authority.md) | 权限衰减在哪里执行、什么能绕过、Cursor/Replit 事故、Windows 上最便宜的强制手段 | 40 |

三份都标了未核实项。`GAPS.md` 里"子代理"是空的那一栏，现在有材料了。

## 五条收敛的结论

这五条不是某一家的说法，是在三个不相干的领域（产品、OS、权限）里各自出现过的：

1. **分三层，不是两层。** 定义（prompt/tools/model）／**拥有文件的执行环境**（自己的生命周期
   状态机、自己的文件所有权）／**外层审批权**（只向下委托）。`subagent` 是同一个信任域里的
   廉价子执行；`session` 是有自己权限域、自己文件所有权、明确终止态的东西。
   OpenHands 把反例写在文档里：*"a separate conversation is not a security boundary when
   it shares a sandbox"*。
2. **所有权在 spawn 时由父记录**，不靠事后推断：Erlang 的 link、K8s `ownerReference` 的
   name+UID、cgroup 成员。名字、路径、工作目录都不算所有权。
3. **终止是两阶段的、树状的、有预算的**：K8s 30s 宽限（preStop 另加 2s）、Erlang 5000ms、
   systemd `TimeoutStopSec`。只有 SIGKILL / `TerminateJobObject` 是保证，优雅退出是另一个阶段。
4. **重启是父的决定**，有类型（`permanent`/`transient`/`temporary` ≡ `Always`/`OnFailure`/
   `Never`），有速率上限（Erlang 5 秒 1 次、systemd `StartLimitBurst`、Job `backoffLimit`），
   超限就升级成"死"。墙钟上限（`activeDeadlineSeconds`）独立于重试次数。
5. **权限是传进去的句柄，不是调用者的身份。** 衰减只在接口封闭时成立；一个 Go 库关不掉
   ambient authority（进程身份、cwd、打开的文件描述符）。

## 一条对我们最不客气的结论

我们现在的做法，正是研究里判定为**劝告**的那种：在工具调用的参数上做检查（`auth` 的
A1–A6 至今没有调用点），而模型可以调 `gofmt`、`go test`、`git`、`npm` 这些外部程序，
它们用**环境权限**写文件。我们用补账（`MergeExternal`）事后记账。

记账是诚实的，但它不是执行边界。`authority.md` §7 的原话：in-process 检查拦不住
「子进程去做这件事」——`cmd /c rd /s /q`、`bash -lc`、`npm`/`git` 钩子、解释器、包装器，
都在检查之外执行，而 grant 看起来仍然满足。

这不是说补账错了。是说：**能阻止的是 OS，能证明的是链。** 两件事都要，别互相冒充。

## Windows 的现实（这台机器）

- Landlock 是 Linux ≥5.13 的东西，这里没有。
- Job Object 给 kill-on-close 和资源上限，**不给文件权限**。
- 最便宜的强制路径：`CreateRestrictedToken`（restricting SID）+ 目标目录 ACL +
  `CreateProcessAsUser`（限制调用者自己的 token 不需要管理员）+ job object 兜底。
  估计 1–2 周；AppContainer 更强，但要做打包工作。
- 于是这台机器上有一个硬矛盾：**"便宜的子代理"和"能写文件的子代理"不能同时成立**，
  除非给它一个单独的工作树。

## 剩下三个可选形状（D7，未定）

| | 形状 | 代价 | 能说什么 |
|---|---|---|---|
| A | 子代理只读，写请求回到父 | 最小 | "它改不了" —— 因为根本不给 |
| B | 子代理写独立 worktree，合并是显式动作 | 中 | "它只改了自己那棵树" —— 隔离靠独立根，不靠权限 |
| C | 子代理跑在 OS 沙箱（token+ACL / Landlock） | 1–2 周 | "它不能" —— 唯一真正强制的说法 |

三者不对立，可以分阶段：先 A，再 B，C 视需要。**但 C 是唯一能让 A1–A6 从
"单元测试里成立"变成"系统里成立"的东西。**

## 我们已经有的、能复用的

- 链已经能记"谁改了什么"（`Record` 有 `call`/`group`；缺 `actor`/`owner`）。这正好是
  "文件改动归因于子、引用归父"需要的东西——Anthropic 推荐的做法（子写产物、父拿引用）
  我们已经有一半。
- 补账已经是"外部程序写完之后会计账"的机制：不阻止，但留证据。
- `auth` 的 A1–A6 是决策层，缺的是执行层（`Spawn(ctx, grant, argv)` 处的 OS 边界）。

## 没核实的

- Claude Code 子代理的工具集是否与父取交集（`code.claude.com` 在本机解析不了）。
- Cursor 的并发与工作树行为（`cursor.com` 被挡）；只有论坛里 Cursor 员工关于
  "Windows 上终端命令不在沙箱里跑"的陈述，加一条事故记录。
- SWE-agent 的会话/任务模型（文档没取到）。
- Codex `sandbox_mode` 的完整枚举与默认网络策略（`developers.openai.com` 返回 403）。
- gVisor 的 ~20MB 是**空容器整体开销**，不是"多一个子代理的边际成本"。
- "let it crash" 不是 OTP 文档里的术语，源头说法未核实。

## 这份考察没做的事

没写 schema、没选型、没改一行代码。三份笔记里带 URL 的是来源；所有"对我们的意义"
是我写的推论，不是来源说的。
