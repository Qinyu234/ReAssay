# 0042 并发排序模块的复用判定

[`0041`](0041-atomic-call-time-and-commutativity.md)/[`0041a`](0041a-grammar-vs-atoms.md) 定了 τ、可交换性与不可逆。按 [`0015`](0015-build-or-reuse.md) 先判 REUSE/BUILD/STOP，判定如下。

## 结论

**BUILD**：约 350 行实现 + 200 行测试；运行时依赖仍为 0；新增一个 dev-dependency `proptest`。

## 分部件

| 部件 | 判定 | 依据 |
|---|---|---|
| 逆元回滚 | **REUSE** | 本仓 `Command::inverse`、`encode_pair`、`kernel/reverse.rs` 的复验已够；`inverse=None` 即 `Unverifiable`，鉴权仍在 [`0034`](0034-dangerous-operation-auth.md) 五步门内 |
| 可交换表 | **BUILD** | 检索无「文件系统操作可交换矩阵」的发布物或数据集；CRDT/OT 文献只给证明条件、不给表 |
| swap 测试 | **BUILD** | 快照 → fwd(a)、fwd(b)、inv(a)、inv(b) → 哈希比前像；任何 apply 错误即「不可交换」 |
| 测试期验证 | **REUSE proptest（仅 dev）** | 见下方拒绝清单 |
| 排序 | **BUILD**（约 40 行 Kahn + 堆） | `petgraph`/`daggy` 只为 toposort 引运行期依赖，与空 `[dependencies]` 冲突 |

## 硬约束

- 静态表**只能是** swap 测试结果的记忆（memo），**不得手写**。
- 行级逆元（`sed -i` 的 `Nd`/`Nc` 类）在同路径上会让 swap 测试**假失败**：一律判「不可交换」，保守即正确（同 [`0041a`](0041a-grammar-vs-atoms.md)）。
- `AtomCall.inverse` 必须在 plan 时对着 swap 测试所用的**同一前像**物化——`inverse` 依赖前像，不能延迟到执行。
- `order()` 无法证明即退回串行：串行按 τ 执行永远正确，模块是优化，唯一失败模式是静默重排。

## 测试期候选的拒绝理由

`loom`/`shuttle` 调度真实原子与线程，`order()` 是纯函数；`stateright` 需手写世界状态机（循环论证）；`kani` 需有界 harness，而世界是无界字节映射；`porcupine`/`knossos`/`elle`/`jepsen` 吃 invoke/response 历史，且是 Go/Clojure，违反 [`0015`](0015-build-or-reuse.md) 无双运行时；`porcupine-rs` 无仓库字段，未验证。`quickcheck` 与 proptest 重复。

## 只借名、不借码

OCC 提交时验证（10.1145/319566.319567）；ARIES 逆元链 undo（10.1145/128765.128770）；Herlihy–Wing 线性化点，在此即 τ（10.1145/78969.78972）；Lipton reduction 调度（10.1145/361227.361234）；CRDT 可交换性条件（inria.hal.science/inria-00555588v1）；OT（10.1145/66926.66963）。
