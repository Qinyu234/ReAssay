# 决策计划：BUILD / REUSE 不确定项（跳过实现）

更新 2026-11-16。配合 goal「只交付文档中**已确定** BUILD/REUSE；不确定 / 歧义 / 冲突只列决策、不实现」。

权威：[`features.md`](features.md) §2–§5、[`02-priority.md`](02-priority.md)、[`open-questions.md`](open-questions.md)、相关 ADR。本文**不排期、不偷决机制**。

## 1. 已裁定且应交付（本 goal 验收面）

| ID | 判定 | 本 goal 动作 |
|---|---|---|
| F01–F03、F05 | 已实现 | 跑既有测试验收 |
| F06 / B4 | BUILD 已交付 | `projection_cold_start` |
| F07 / B10 | BUILD 已交付 | `projection_compare` |
| F10 | 已实现 | 既有影子/派生面测试 |
| F13 / B5 | BUILD 已实现 | `trial` 性质测试 |
| T0 / T0b 面 | 已达成 | workflows / hostile / 工具路径 |
| §2.2 REUSE 边界 | 借结构不引第二运行时 | 不新拉依赖；对照 `0015`/`0032` |

## 2. 跳过：冲突

| 项 | 冲突双方 | 为何不实现 |
|---|---|---|
| **F08 / B8**「非法形状不可表达且**不**产 denial」 | vs [`0016`](adr/0016-minimal-agent-rewind.md) 逐行：坏行停、前缀入链、**写 denial**（`Step::Unsupported` → `record_denial`） | 改 parse 硬失败会破 0016 前缀语义；只去掉 denial 又不满足「入口不可表达」。**须先裁哪条权威** |
| **三视图当 feature** | [`features.md`](features.md)「0038 STOP 解除前不登记」vs 2026-11-16 desktop goal 已解封壳 | 壳已交付；**是否升格为 feature ID / S 子任务**未裁 → 不在本 goal 补运行时能力 |
| **F11 验收「两臂共享 fact」** | B9 写 BUILD；F12–F14 / A/B **冻结**；验收话术绑两臂 | 单独实现塌缩无完整黑盒验收，或偷解冻 A/B → 跳过 |

## 3. 跳过：机制未决 / 开放问题

| 项 | 出处 | 缺什么 |
|---|---|---|
| F15 / S12 task 注册 | open-questions **G** | wire / 检查点载体 / 粒度 |
| B1 前像绑 `fold(tip)` | open-questions **B2** | 已登记「实质前置」但**未排期** |
| B2 跨 FS/SQL 统一协议 | features §5.2；0032 | SQL 仍独立路径；协议形状未闭合 |
| F09 / B3 `can(op,V)` 接入口 | features §2.5 **延后** | 0045：本轮投影不接运行时权限门 |
| 语法 × 形式化证明 | open-questions **A** | 「机制没有写好」 |
| Brief 推进是否写内容 | open-questions **D1** | 与三视图相关 |
| 臂序列链上引用 | open-questions **B1** | A/B 前置 |

## 4. 跳过：冻结 / STOP（非缺口）

| 项 | 权威 |
|---|---|
| F12–F14 / B6 余下 / B7（分叉、A/A、两臂） | `S5→S10`；§2.5 冻结；T1 策略冻结 |
| vacuum / 多设备 / C++ / Warp 分数面 / 第二运行时 / 评分选优 | ROADMAP + features §2.4 |
| model 边车当 F06「model」 | §2.5 明确勿混淆 |
| 记忆系统展开 | 0040 只设计 |

## 5. 跳过：部分完成但缺可证伪闭合（当作歧义）

| 项 | 现状 | 为何算歧义 |
|---|---|---|
| **F04** | 读入链已有；「外部观察只记摘要且重放不重跑副作用」缺专用验收 | 摘要字段形状、哪些 external 算观察、与影子合并边界未单独立项 → 先补验收规格再 BUILD |

## 6. 待决策清单（给人裁，不实现）

1. **F08 vs 0016**：入口硬失败（无 denial、无前缀）还是保留逐行 denial？
2. **F04**：外部观察的 wire 与重放契约写成可证伪验收行后再排期。
3. **B1 / B2**：接缝**设计表**已有（[`seam-three-blocks.md`](seam-three-blocks.md)）；是否仍在**实现级**接缝验收前排期「append 时 tip 断言」与「SQL 入主链协议」。
4. **F09**：延后到何时（接缝实现验收 / Engine 门 / 投影字段齐全之后）？
5. **F11**：是否允许无两臂的单链塌缩先行，还是必须等 A/B 解封？
6. **Desktop / 三视图**：是否登记 feature ID；Brief 端口图 vs 线性 `plan` 冲突谁让步？
7. **F15**：G 组五问闭合前不得开工。

## 7. 本 goal 完成定义

- §1 各项有测试绿证据；
- §2–§6 仅文档决策计划、无偷实现；
- ROADMAP 一句指向本文。

## 8. 验收证据（2026-11-16）

| 面 | 命令 / 套件 | 结果 |
|---|---|---|
| F06 | `cargo test --test projection_cold_start` | 2 ok |
| F07 | `cargo test --test projection_compare` | 2 ok |
| F01/F02 等 | `cargo test --test replay_undo_equiv` | 3 ok |
| T0 工作流 | `cargo test --test workflows` | 5 ok |
| 对抗 / 拒入 | `cargo test --test hostile` | 8 ok |
| 性质 / 首差夹具 | `cargo test --test property` | 15 ok |
| 文档链 | `cargo test --test doc_code docs_links_resolve -- --exact` | ok |

**实现结论（2026-11-16 续）**：§1 仍绿；ROADMAP「排期中」三项（CAS/objects-grep、tool_map、影子增量）已交付。无「已裁定且无冲突」的剩余 BUILD 缺口；F08 等一律停在 §2–§6 待裁。
