# 别人承诺了什么

2026-11-20。逐条读了 Temporal、DSH、LangGraph、opencode 的文档与源码（opencode 走官网，站点已迁到 V2、sst→anomalyco）。每条承诺都带原文引用，行号或 URL。pi / cordis / agentfs 见 [`01-dissatisfaction.md`](01-dissatisfaction.md)。

## 四条结论

### 一、四家全都在承诺「不丢」，没有一家承诺「退还」

| 框架 | 撤销的实际语义 | 原文 |
|---|---|---|
| Temporal | 前向恢复，不倒带 | "without undoing any previous work"（`application-failures.mdx:27`）；补偿要自写 Saga |
| LangGraph | 从节点开头重跑 | "resumes from the start of the node, **re-executing** all logic"（`types.py:928`） |
| DSH | 没有 | 全树 `rewind` 零命中；用户级 undo 标 deferred；"cancellation, which does not undo completed remote effects"（`ssh.md:127`） |
| opencode | 有 /undo，但自限 | "Snapshots are a convenience, not a transaction or backup"；"Restoring a snapshot does not reverse those effects." |

这比我预期的更干净：**四家、四种实现、同一个缺口。** 不是他们没想到撤销，是撤销在他们的架构里无处安放——一旦副作用出了进程，记录只能重放，不能倒带。

### 二、硬度都集中在记录层

每家最硬的那条承诺，都是关于**记录**的，不是关于**世界**的：

- DSH：已提交的日志代际永不改名、覆盖、删除（`architecture.md:128`）——文件系统级不变量，重写代码也破不了。
- Temporal：已写入 Event History 的事实不可变，崩溃只能重放（`task-queues.mdx:153`）。
- LangGraph：`durability="sync"` 时下一步开始前已落盘（`main.py:3104`，真的同步等 future）。
- opencode：managed policy 的 deny 覆盖 `ask` 与「Allow always」，仓库无法翻转（`policies` 页）。

这条规律值得记住：**平台愿意承诺的只有记录的不变性。** 因为只有它是「结构上做不到」，其余全是「我们尽量」。

### 三、每家的最软承诺都是同一个形状：措辞大于能力

- Temporal：`runs to completion`，但确定性、51200 事件上限、超时任一都能让它停住。
- LangGraph：`exactly where they left off`，但节点级 re-execute，"exactly" 只到 superstep 边界。
- DSH：`model-visible ⟺ logged`，但 append 是 best-effort，`teardown` 会丢 `turn/end`。
- opencode：`/undo` 能撤销文件与对话，但不撤销 shell 副作用，且 "best effort"。

四家的免责都写在文档里，**但不在记录里**——用户在执行的那一刻看不到「这条现在只剩尽力档」。这不是道德问题，是没有地方记。

### 四、所以差异化不是更强的承诺，是更诚实的承诺

我们做不到比 Temporal 更强的持久性，也做不到比 DSH 更强的日志不变量。我们能做的是四家都没做的那件：**把档位和退让写在承诺旁边，并且写进记录。**

这正是 [`04-promise-encapsulation.md`](04-promise-encapsulation.md) 里那条 `degradation` 记录的用处。别人是「承诺永远，做不到时静默」，我们是「承诺有条件，条件破了留一行」。

## 逐家判词

- **Temporal**：最硬——已写入的事实不可变；最软——`runs to completion`。它把「恰好一次」偷换成「观察到恰好一次」，把幂等成本转给 Activity 作者。**它是可靠性的天花板，也是「成本转嫁给用户」（U6）的最好例子。**
- **DSH**：最硬——日志代际不可变；最软——API pre-stable，明写会有破坏性变更。它把承诺给开发者（结构不变量），不给用户（可逆性）。它证明了一件事：**记录层的承诺可以做到 L3**，但只做到记录层。
- **LangGraph**：最硬——`sync` 落盘；最软——`exactly where they left off`。它承诺「流程不丢」，不承诺「世界可退」。它的注释很诚实（`re-executing all logic`），错只在 README 那一句。
- **opencode**：最硬——组织策略不可被仓库翻转（这是**权威**的承诺，不是行为的承诺）；最软——undo 与分享。它离我们最近：有本地快照、有权限网关、有默认拒绝，但**它的撤销是便利功能，不是承诺**。

## 对七条的影响

**被证实的：**

- **唯一入口**：DSH 的 sandbox 不允许静默放行（"Silent unconfined passthrough is never legal"），opencode 的 scanner error 一律不执行。两家都把「拒」放在入口，不是事后。
- **权限可复现**：opencode 的硬 deny 压过人工批准，本质是「策略权威 > 临时决定」。我们要的「策略入链、历史绑版本」是它的可复现版本。
- **归因不完备是通病**：四家都能告诉你「这轮发生了什么」，没有一家能告诉你「这个世界里的这个字节是谁写的」。F 那条没人做。

**要改的：**

- **P1 的措辞要收紧**。「可撤销」这个词 opencode 也在用，但语义是「尽力」。所以我们的承诺句里不能只说「可撤销」，必须说「撤销 = 断言通过，否则拒绝撤销」，并且对外档位标「保证」。差一个词，就掉进他们的坑。

**要加的（这是本轮最重要的发现）：**

- **提交即持久**。DSH 的教训：它承诺日志不可变，但 append 是 best-effort，`teardown` 还会丢事件。**记录层的不变量必须包含「写进去 = 一定在」。** 否则「可撤销」的断言建在空气上：你以为链上有那条逆元，其实没有。
  判据很便宜：写 → `flush` → `kill -9` → 重放，断言仍然成立。

## 附：沙箱不算承诺

Codex CLI 用 Seatbelt 与 Landlock+seccomp，Cowork 把 agent 关进本地 Linux VM 再叠 seccomp 与网络白名单，MXC 自己写着「no MXC profiles should be treated as security boundaries currently」（见 [`05-status.md`](05-status.md)）。

隔离是隔离：它保证「跑不出去」，不保证「撤得回、说得清、谁做的」。所以沙箱只能是权限承诺的**下沿**，不能是承诺本身。
