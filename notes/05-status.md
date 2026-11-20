# 这些事到底做过没有

2026-11-20。查了一遍：业界有什么现成的，v1 自己做到哪。结论先说：**机制层几乎全都有，缺的是「结账」——把机制钉在记录上，并且能证明。**

## 一表看完

| 域 | 业界成熟件 | v1 做到哪 | 剩下的缝 |
|---|---|---|---|
| 隔离 | MXC（微软，2026-06 开源，MIT，10 个后端）、Codex CLI 的 Seatbelt / Landlock+seccomp、Cowork 的本地 VM | **没有 OS 隔离**，只有影子目录 `run_in_shadow` | 隔离只保证「跑不出去」，不保证「撤得回、说得清」 |
| 并发 | HLC 有现成 crate（`uhlc-rs`、`krabka-hlc`）；因果序、可交换性都是成熟理论 | HLC 中央钟 216 行，戳进 engine/instruction/event；另有 `order.rs` 595 行做「可交换性 swap 测试 + 同一瞬间冲突拒绝」 | 排序权威是调用方**声明的 τ**，不是记录；HLC 只是戳，不裁决 |
| 权限 | Cedar（CNCF，自带 Lean 模型与证明）、OPA | `acl::path_op_allowed` + `Caps` + `secret`，三条互不相连；`can(op,V)` 不存在 | 策略是静态配置，不是链上数据；历史判定不可复现 |
| 分析 | OTel / LangSmith / Braintrust 的「输出评分」很成熟 | `projection::compare` + `Incomparable(缺什么)` 已有形状 | 路径比较无标准；判据没有版本 |
| 语义 | 结构化输出 / 语法约束解码成熟；FRETish→LTL 成熟但窄 | 四字段 + 编译期拒绝 | 需求句 ↔ 链上记录的**对齐**没人做 |

## 隔离：对，成熟了，但只 matured 了一半

微软 2026-06 把 [MXC](https://github.com/microsoft/mxc) 开源了（MIT）：一个 `wxc-exec.exe` + 一份 JSON 策略 + 十个后端，Windows 上是 AppContainer/LPAC + Job Object + 防火墙规则 + WSL microVM，Linux 上 bubblewrap/lxc，macOS 上 Seatbelt。各家 agent 也早就各自有方案：[Codex CLI](https://github.com/openai/codex) 用 Seatbelt、Landlock+seccomp，Cowork 直接把 agent 关进本地 Linux VM 再叠 seccomp 和网络白名单。

但有两条必须记住：

1. **MXC 自己的 README 写着「no MXC profiles should be treated as security boundaries currently」**，多数后端还是 `--experimental`。所以在 Windows 上「隔离」今天只能算**尽力**档，不能进保证档。
2. **MXC 是执行层，仅此而已**：拉镜像、起 VM、传 stdout/stderr、退出码。它不撤销、不归因、不解释。

结论：**我们不写 sandbox。** 调它，或者调 OS 原语；把「隔离」标成尽力档，权限承诺只覆盖我们自己的入口，不承诺「子进程逃逸不可能」。

## 并发：v1 其实做了不少，但接错了

`src/kernel/hlc.rs` 216 行，`HlcStamp{physical_ms, logical, node}`，`tick/receive` 齐全，戳进了 `engine/instruction/bus/event/monitor`。另外还有 `src/order.rs` 595 行：把原子调用按 τ 分层，目标路径不相交即按构造可交换，相交就跑 swap 测试；同一瞬间不可交换 → `OrderError::Conflict`，没有正确线性化点，直接拒。

也就是说：**可交换性测试和冲突拒绝这两件事 v1 做过**。缺的是两处接线——排序权威是调用方手填的 `τ`（不是记录自带的因果），以及 HLC 只是个戳、不参与裁决。修这两处是接线，不是研究。

## 权限：引擎成熟，接线没人做

Cedar 已经是 CNCF 项目，语言规范带可执行的 Lean 模型和性质证明，Rust 实现跑差分测试，策略集之间能做 Symbolic 比较。OPA 更不用说。

但两者的策略都是**静态配置**，在链外——这正是 v1 早就识别过的坑（静态策略 = 第二份真相）。缺的不是策略语言，是「策略版本进链、判定是纯函数、历史绑定当时的版本」。这是接线。

## 语义：解析成熟，对齐没人做

语法约束解码到 2026 年还在发论文（EMNLP 2026 还有 [Distance-Guided Decoding](https://aclanthology.org/2026.findings-emnlp.1752/) 在追「保证 CFG 合规」），说明它没完全解决，但工程上够用。FRETish 那套 `WHEN … SHALL …` 也是熟的。

真正没人做的是**对齐**：需求句 ↔ 链上记录。这个不要现成件。

## 结论：单点都在被侵蚀，所以我们不建单点

- MXC 在侵蚀 sandbox
- Cedar 在侵蚀 policy engine
- HLC crate 在侵蚀 clock
- 语法约束解码在侵蚀 parser

如果护城河是任何一个单点，它都会被平台吃掉。所以能站住的只有**合取**：唯一的写入口 + 记录自带因果 + 内容锚逆元 + 撤销断言 + 归因 + 降档记录。这六件没有一件是新的，但**没有一件单独值钱，合起来才有「我说它可撤，它就真的可撤」**。

## 工作量重估（只做接线与结账）

1. 写入口：一个函数，收「正向 + 逆向 + 撤销后断言」，其余写路径不存在。
2. 记录：HLC + 因果父 + actor；HLC 从链尾恢复。
3. 冲突：同锚合并，否则拒绝入链。
4. 策略：一条记录，`can(op,V)` 读它；无策略全拒。
5. 撤销：跑声明的断言，而不是回读自己写的代码。
6. 归因：scrub 扫世界，对比 fold，报出链外改动。
7. 降档：一条 `degradation` 记录。

七件事，没有一件需要发明算法。**如果要我估第一版的形状，这就是全部核心**——其余（UI、分析、语义对齐）都可以后挂。

## 现在必须定的一件事

**Windows 上的权限承诺要降档。** 隔离在 Windows 上不到安全边界（MXC 自己说的），所以承诺只能写「越权不执行（在我们自己的入口内）」，不能写「它逃不出去」。这条不降，第六条承诺就是假的。
