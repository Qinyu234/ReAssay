# Time travel 最小原语集 × 成熟机制实证（脊柱）

**版本：** 0.1
**日期：** 2026-10-28
**状态：** 证据核对，**不是设计**；"内核必须/配件"是本调研的归类建议
**对应判据：** [01-requirements.md](../01-requirements.md) §8.9（查看历史/继续/重建/重算的拆分）、§6.2、X-11；[02-architecture.md](../02-architecture.md) §8 L5 行
**原语集决策**：保留 7 个原语不增删——一一对应 01 §8.9 的四分支 + §6.2 单条撤销 + L4 逆元 + X-11 读版本；删任何一个都会把两类语义混回一起。

---

## 0. 总表（原语 × 机制 × Windows）

| 原语 | 成熟机制 | Windows | 内核/配件 |
|---|---|---|---|
| 1 指认 | git object model（dulwich 1.2.20 实证）；Nix store（只借思想）；jj op-log（语义参考） | ✓ | 语义内核；存储配件 |
| 2 分叉/回滚 | git worktrees；jj colocated；ReFS block cloning（唯一非管理员物化，需 ReFS 卷）；VHD/VSS（需管理员） | ✓ | 语义内核；机制配件 |
| 3 重放（不重算） | 记录原始 wire JSON + vcrpy 式替换；DFAH 三粒度报告 | ✓（纯应用层） | 记录内核（X-10）；引擎配件 |
| 4 重跑（重算） | rr（Linux-only）；TTD（用户态、只读回放、10-20x 录制开销）；batch-invariance（仅自托管模型可控） | 部分 | 配件；"是否允许重算"是快照显式属性 |
| 5 补偿 | saga 三纪律 + Planarian 补偿日志语义；逆元已在 L4 Registry | ✓（语义） | 逆元声明内核；执行配件 |
| 6 差分缓存 | LangGraph DeltaChannel（41x，reducer 契约）；difference cache（只做确定性部分） | ✓（应用层） | 配件 |
| 7 冲突 | Windows share modes（强制拒绝）；If-Match/412 CAS；Temporal signal（暂停）；saga"补偿先注册"（审计材料）；CRDT 是反例 | ✓ | 暂停+审计语义内核；仲裁配件 |

## 1. 重放（不重算）——与推理确定性无关，Windows 短板不阻碍优化循环

- **工程需要（推导+参照）**：①存**原始 wire JSON**（解析前字节，tool_call 格式随 API 版本漂移）；②键 = 可哈希规范化请求 + 尝试序号（Pollard step_id 的 attempt 维）；③绑定该次调用的输入快照 pin（X-5/X-11）；④在 provider driver 处替换调用并比对（H3 核验点）。
- **成熟参照**：vcrpy（MIT，HTTP 录制重放）；DFAH（arXiv 2601.15322，带复现包）——**最终决策重复率 84% 与有序工具序列重复率 26% 并存**，"重放成功"须按三粒度报告。
- **关键推论**：R1/R2 重放与推理确定性完全无关——**Windows 无进程级确定性不阻碍重放**；可先把记录-重放做满，无限期推迟重算。

## 2. 重算（重跑）——三条路各有硬边界

- **rr**（Mozilla）：LICENSE 主体 MIT（third-party/gdb 分区 GPL）；**Linux-only**。
- **TTD**（微软）：仅用户态、回放只读（"can't change history"）、录制 10-20x 开销、trace 几分钟即数 GB、需管理员、有 CLI——只适合事后取证复现，不适合"每次写入都录"（与 §6.2 高频写冲突）。专有免费。
- **batch-invariance**：Thinking Machines 实测 temp0 千次得 80 种结果、batch-invariant kernels 后 1000/1000 一致（开源代码 thinking-machines-lab/batch_invariant_ops）；**仅自托管模型侧可控**；REFERENCE 引的"26s→42s"数字出处未核对。

## 3. 补偿——saga 是 40 年前的语义且仍是唯一共识

- **Temporal saga 官方三纪律**：补偿先注册、失败逆序执行、补偿幂等——照抄进 L4 Registry。
- **Planarian statepoints**（arXiv 2609.35366，2026-09，论文一手；代码未见公开）：snapshot = 本地增量 checkpoint + 透明记录远程补偿动作；rollback = 回本地 + 重放远程补偿。
- **真正自研的点**：**补偿动作本身也要授权**——Temporal 不管这条，Reassay 的 H2 要求它。

## 4. 差分缓存 / 时间重建

- **LangGraph DeltaChannel**：200 轮 5.3GB→129MB（41x）；`snapshot_frequency` 可配置；**reducer 契约 = batching-invariance，违反即静默分叉——这条应写进实现，不是写进文档**。langgraph MIT。
- **DeltaBox**（arXiv 2605.22781）：checkpoint 14ms/rollback 5ms，关键手法"从冻结模板进程 fork"——**Windows 无 fork，结构性不可复制**。
- **difference cache 出处已定位**（arXiv 2608.01042，2026-08）：确定性+LLM 混合重建过去状态、预计算进 difference cache、评估路径无模型——**先只做确定性部分**，无实现发布。

## 5. 冲突——语义必须自研，零件全成熟

- 成熟机制只有三档：强制拒绝（Windows share modes → ERROR_SHARING_VIOLATION；HTTP If-Match/412 = 03 的 `expected_blob` CAS 语义）、自动合并（CRDT——**Reassay 的反例参照**，永不暂停）、后写覆盖。
- **"暂停 + 双方审计"无整体照搬物**；最接近的零件组合 = Temporal signal（暂停执行者）+ Windows 强制共享模式（后来者必须停）+ saga"补偿先注册"（审计材料先行）。恰合 01 §6.7：机制抄成熟实现、编排语义由我们定。
- etcd（MVCC 全局 revision + CAS，冲突方原子失败，无暂停语义）Linux-first，官方文档未核对。

## 6. 最意外的 3 条

1. **Windows 是 time travel 的"半个专家"**：进程级 C/R（CRIU/Planarian/DeltaBox/rr）全 Linux-only；Windows 独有第一方 TTD，但它是重放工具不是快照底座。本机现实形态 = git 对象库（指认+回滚）+ 记录-重放（模型确定性）+ 共享模式/CAS（冲突）；进程级只作语义参考。这改写 02 §8 L5 行的选型优先级。
2. **"重放 vs 重算"拆分有实测根因**：不确定性的根因不是温度也不是并发+浮点，是 batch-invariance；而 LangGraph DeltaChannel 的 reducer 契约用同一个词命名同一个性质。"是否允许重算"应写成**快照的显式属性**而非全局开关。
3. **"冲突=暂停+双方审计"无成熟整体照搬物**——每个零件都有 40 年/OS 级成熟实现，但编排语义必须自研。

## 7. 主要未核对项（诚实清单，均附一手 URL 路径可低成本补核）

libgit2 COPYING **已补核**（2026-10-28，GitHub API 原文）：GPL-2.0-only + LINKING EXCEPTION（"unlimited permission to link the compiled version... without any restriction"）——链接使用无传染限制；捆绑组件 SHA1 检测（MIT）/wildmatch（public domain）/OpenSSL 头（Apache-2.0）/llhttp（MIT）等。对照之下 **dulwich（Apache-2.0 OR GPL-2.0-or-later）仍是更省事的首选**。VHD 差分、VSS、etcd/RFC 9110 正文、saga 1987 原论文、btrfs/overlayfs 手册、Temporal 服务器许可证、Seata LICENSE、Narayana 许可证、Planarian/DeltaBox 代码公开性、REFERENCE"1.6 倍"数字出处、NovaFabric（闭源）。

**已补核（2026-10-28）**：jj operation-log 官方页逐句核对——每操作含 view 快照与父指针；`jj undo`/`jj op revert`/`jj op restore` 三档撤销；锁自由并发 + divergent ops 显式报告；`--at-op` 加载历史操作点后可继续发**写**命令（原文："equivalent to having started jj describe back when..."），工作区自动快照在 `--at-op` 下被跳过。来源：https://www.jj-vcs.dev/latest/operation-log/ 。
