# ADR-0011 注册指令集采纳 Python tools/fixed + tools/append

状态：accepted

## 背景

ADR-0010 第 5 点把「是否为注册功能专门注册指令」列为未决，要求待用户裁定后另开 ADR。用户裁定＝注册，并明确采用此前从 bash 中选出来、写好的指令集；其中 py 版本（git 历史 `src/reassay/kernel/tools/fixed/` + `tools/append/`）最完整，作为权威来源。

上一代 Go 主干的 `exec` / `process` 允许自由 shell（ADR-0010），MCP filesystem server 的 `idempotentHint` 不保证可逆或入史（ADR-0008）；本框架以指令化替代自由执行。

## 决定

1. 专门注册指令＝是。本框架的**权威指令文法**＝把 Python `tools/fixed` + `tools/append` 移植为注册表，不另起一套。
2. 注册的指令集（固定顺序，构成可见表）：`read` `write` `edit` `insert` `append` `delete_path` `restore_path` `copy_path` `move_path` `list_dir` `stat_path` `stat_blob`。前九类为写（mutates），后三类为只读观测。
3. 保留 Python 实现的硬不变量：(a) 注册表随代码版本走、不可变、无 register()/unregister()；(b) 重名 prefix 即错误、不静默替换；(c) capability 必等于 prefix 或小写 tool 名；(d) 改世界的工具必须自带 inverse，且 inverse 是**同文法的一条命令**（可被读、重放、再授权），不是私有记录格式；(e) 逆元输入是「这次改动实际做了什么」（Mutation），不是指令声明的参数；(f) 注册 ≠ 授权，默认拒绝；(g) `@fromN` 多段正文是 write 指令的一部分（06 §4），不是审计元数据；MAX_FROM=10。
4. 注册即落地：全部 12 条指令已在 Rust 引擎实现并验证（`src/instruction.rs` 等），含 tombstone 对象库、逆元与 append-only 重放；另附 5 种同契约参考端口（py3/go/ts/java/c）。`read` 录为观测事件。
5. `delete_path` 在权威设计＝墓碑（不可见＋锁住、字节留对象库）；Rust 引擎已实现该语义，与权威一致。

## 后果

- 好处：指令集有单一权威来源与固定顺序；不变量在注册表构造期即校验（重名 / capability 关系），漏写即失败；逆元可被重放与再授权，回放零外发。
- 代价：`delete_path` 墓碑语义已对齐；其余未决项（真实进程 S1、A/B backtest ADR-0005、提取口径另两种可能）不属本决定范围，按 gate 推进。
- 约束：新增指令＝新增一个 `Registration` 常量，不改注册表其他处；任何「事后对两份内容做 diff 求逆元」或「把 exec 当作可逆指令」的改动视为绕过本决定。方案与验收见 [`../05-feature-extraction.md`](../05-feature-extraction.md)。
