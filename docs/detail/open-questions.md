# 未决与缺口登记

更新 2026-11-16。**只登记，不排期、不解决、不预设方案。** 从 [`0046`](../adr/0046-three-views.md)／[`0047`](../adr/0047-equivalence-and-observation.md)／[`0048`](../adr/0048-command-level-replay.md)／[`0049`](../adr/0049-grammar-and-proof.md) 的「未决」「缺口」「候选需求」段落分化合并而来；重复项（前像绑 tip、臂序列引用）已合并为一条。现行机制见 [`contract.md`](../contract.md)，功能排序只在 [`02-priority.md`](../02-priority.md)。术语禁词见 [`reference-es.md`](reference-es.md) §0。

**语义对齐（2026-11-16 波次 2 已落代码）**：`trial::PathBytes`、投影字段/`--json` 键 `contents`、落盘类型 `StoredEvent`（≠ 标准 Command，≠ `std::process::Command`）。

## A. 语法 × 形式化证明的互补机制

用户 2026-11-15 21:11 明确「具体机制没有写好」，以下不替他编造机制；不排期、**不建 `specs/`**。

| # | 未决 | 来源 |
|---|---|---|
| A1 | 语法层如何产出可证命题、证明对象如何绑 schema 版本 | [`0049 §4`](../adr/0049-grammar-and-proof.md) |
| A2 | 证明产物是链外编译期物还是链内 fact（若进准入且留在链外则破 P0） | 同上 |
| A3 | 语法变更后旧证明失效如何处理 | 同上 |
| A4 | 失败时是拒 append 并记 `denial`，还是编译期失败 | 同上 |
| A5 | TLA+ / Lean 的引入顺序与最小切口 | 同上 |
| A6 | **形式化「正确性证明」本身**（对核 `schema + append + fold` 的性质证明） | 用户 2026-11-15：「未来考虑形式化的正确性证明，这个复杂度有点高待会考虑」 |

A5 此前只记为观点，不是方案：`specs/append.tla`，`chain/tip/pending` 三变量、`Append/Reject/Fork` 三动作、`NoFork` + `DenialReplayable` 两 invariant。Lean 的前置＝前像绑 tip（见 B2），否则第一个产出是暴露这个洞而不是定理；`tests/replay_undo_equiv.rs` 是逆元律的可执行版本，是把测试升格为定理而非新造。

**A6 与 A1–A5 不是同一件事**：A1–A5 问「语法与证明如何互补、机制是什么」；A6 问「是否对核本身给出形式化正确性证明」。A5 的最小切口可作为 A6 的前置，但用户明确 A6 **复杂度高、待会考虑** ⇒ 不排期、不选工具、不建 `specs/`，也不把 A5 的观点升格为已定方案。

## B. 重放 / A/B 相关

| # | 未决或前置 | 来源 |
|---|---|---|
| B1 | **另一条臂的 stored-event 序列如何被引用为链上对象**（换配置＝换 stored-event 序列本身，分叉起点须可复现）。比较对象仍是 (path, bytes) 字节首差，不扩到「定义图＋执行记录＋受保护内容」三层 | [`0046 未决②`](../adr/0046-three-views.md)、[`0047 未决④`](../adr/0047-equivalence-and-observation.md)、[`0048 §1`](../adr/0048-command-level-replay.md) |
| B2 | tip／盘一致断言：**STOP**——用户裁「磁盘修改信任 OS 内核拦截」，本仓不做断言 | [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md) |
| B3 | `trial::first_difference` 二值与 `incomparable` 的缺口 | [`0047 §8`](../adr/0047-equivalence-and-observation.md) |

已退出本仓范围、不再作为未决：「可记录读接口形状」「外部返回值绑定粒度」随程序级回测退出；[`0047`](../adr/0047-equivalence-and-observation.md) §2–§6 保留为程序级回测分析。

## C. 事件与观察

| # | 未决 | 来源 |
|---|---|---|
| C1 | observation 是 payload 字段还是独立 kind | [`0047 未决①`](../adr/0047-equivalence-and-observation.md) |
| C2 | `EventKind` 四类如何拆分／废弃 | [`0047 未决②`](../adr/0047-equivalence-and-observation.md) |

## D. 视图

| # | 未决 | 来源 |
|---|---|---|
| D1 | Brief「推进」是否写受保护内容、逆元是什么（构建／运行双态与端口图画布**已裁**；推进写盘仍待裁） | [`0046 未决①`](../adr/0046-three-views.md)；[`decision-plan-build-reuse.md`](decision-plan-build-reuse.md) |
| D2 | 行级指令 `Edit` 与视图 `Edit` 同名消歧（`04-implementation-notes.md:27`） | [`0046 未决③`](../adr/0046-three-views.md) |
| D3 | `Incomparable(Missing[])` 与 `reassay model` 四字段投影的合并方式 | [`0046 未决④`](../adr/0046-three-views.md) |

## E. 已知缺口登记（仅登记，不排期）

来源：[`0049 §6`](../adr/0049-grammar-and-proof.md)。

| 缺口 | 实证 |
|---|---|
| 语法只封动词、不封参数 | `src/machine.rs:240 argv: Vec<String>` 自由字符串；`mcp_tools.rs:23 bash_template: Option<String>` 可从 JSON 加载 ⇒ agent「借过」的会是不透明单步本身；要真封须 argv 有类型、无自由模板。**这是严格注册目前唯一未落实处** |
| 上下文非绝对控制 | `client.rs:93-96` 硬编码 system message（不在受保护内容、不可 F/B、不可删）；`src/context.rs:152-161` `greedy_choice` 自动定 Reuse/Fresh、`drop_most_expensive_exchangeable` 按预算自动丢 block；`:97-103` / `:141-166` / `:109` 按 endpoint 改写 messages（Anthropic 把 Tool 改写成 `[tool]` user 消息、硬编码 `max_tokens:2048`；DeepSeek 注入 `thinking:disabled`） |
| 本地推理只能伪装 | `pricing/endpoint.rs:53-76` `Endpoint` 23 项封闭枚举、无 `Local`/`Custom`；`client.rs:248-270` 仅 DeepSeek／DashScope 有 `*_BASE_URL` override；`:223-245` `resolve_api_key` 要求非空 key ⇒ 只能伪装成 DeepSeek，塌缩 fact 的 backend/model/template/tokenizer 绑定全错 ⇒ `incomparable`。真正要兼容的不是 URL，是把这些维度绑成 chain 内 fact |
| 放宽的方向 | 语法限制「能做什么」，不限制「必须绑成 fact 的事实维度」；否则逼出伪装 |

**候选动作（未排期）**：`crates/reassay-model/src/client.rs:93-96` 硬编码 system message（"No pipes, no &&/||, no cargo/curl/python"）是自然语言禁令、靠模型服从、每请求重复注入，属事后层最坏形态（不是检查得晚，是根本没检查、只请求对方别做）。按语法层原则应**真删**而非改写或加强；拦截语法本身已是唯一可表达形状。见 [`0049 §3`](../adr/0049-grammar-and-proof.md)。

## F. 候选真实需求：真删一条 message（未排期、未确认）

来源：[`0048 §5`](../adr/0048-command-level-replay.md)。

痛点：错误假设污染后续轮次，靠反复「不要做」纠偏，context 预算被噪声吃掉。要求直接修改或删除某条 assistant message 并从该点重跑，而不是追加禁令。

仓内 80% 已有：`src/message.rs:64-65` 每条 message 是独立文件 `{CTX_ROOT}/{dialogue}/{seq:06}.{role}`；`:143 delete_block` = `Command::rm`；`:139 append_block` = `Command::redirect`；`SedSubst/SedInsert/SedDelete` 行级编辑，全部带逆元。缺的是**编排**：按 `dialogue+seq` 定位手术、把 seq≥k 的指令批量 `undo` 回退到重跑起点、术后自动重跑与比较。

两处硬约束：`:120 next_seq = max+1` ⇒ 删中间一条后直接 append 会排到末尾，**只删一条不成立**，必须连后续 block 一起删；`complete.rs:133` 先执行脚本、`:135-137` 才落对话 ⇒ 手术必须含 instruction 侧 F/B 回退。

**「真删」的准确含义**：受保护内容里是真删（模型再也读不到），链里不是（append-only，删除本身是带逆元的 `rm` 追加）。控制力与可审计同时成立。

**可证伪验收（六步）**：① 定位 `dialogue+seq` 读回 body → ② 对 seq≥k 的 instruction 逐个 `undo`，`workspace.snapshot()` 回到第 k 轮之前 → ③ `SedSubst` 改或 `delete_block` 真删，纠偏/道歉 block 全删 → ④ 从该点 forward 重跑，最终受保护内容 与「一开始就给对信息、一次跑完」逐字节相同（`first_difference == None`）→ ⑤ 对照组继续追加「不要做」仍回潮 → ⑥ `verify_chain` 通过，旧错误轨迹在链上仍可查。

四条边界：术后不得重抽（否则新塌缩可能再犯）；错误源头若在上游 context，换 assistant message 只是换一次塌缩结果；「不要做」里混着错误事实（可删）与真约束（不可删、该进 schema/准入），手术前须分诊；从 k 全砍会误伤与错误无关的正确改动，回退范围须由依赖决定。

**「流程可优化」的精确含义**：优化对象从 prompt 话术变成「历史轨迹上的手术点 + 手术方式」，删第 k 轮 / 改第 k 轮 / 删到第 m 轮各是一个可跑实验，度量＝最终受保护内容 首差、步数、context 字节、账单与时间，比较＝两臂首差。

## G. task 注册的机制未决（要开发，但形状未给）

用户 2026-11-15 给出 **task 注册（可 A/B，要开发）** 与三条检查要求：① 全链路检查点是否**如同声明一般存在**；② appendonly 保护；③ **全脚本**是否纳入 FS/SQL 保护。但**未给检查点的声明形状**。可观测行为与三条可证伪判据已登记为 [`features.md`](features.md) F15 / B11 / S12；以下机制**不替他编造**，F15 不固定 wire 形状。

| # | 未决 | 来源 |
|---|---|---|
| G1 | 检查点**声明的载体与格式**：是链上对象、task 定义的字段、还是独立记录 kind | 用户 2026-11-15 口径；[`features.md`](features.md) F15 |
| G2 | 检查点的**粒度**：每条指令 / 每段 pipeline / 每个**监测点** / 每个端口条件（不作「fact 崩塌」口径）。用户 2026-11-16：**最基础检查点≈性能测试**（与机制同形）——是否作为**默认种类**仍属本条，不偷决 | 同上；与 [`contract.md`](../contract.md) §5–§6 相邻；F11；[`lang-verify-toolkit.md`](lang-verify-toolkit.md) |
| G3 | 「**全脚本**」的枚举口径：路径集合如何界定；编译产物、外部工具脚本算不算（与 H 组交界） | 同上 |
| G4 | task 作为链上对象与**上文 B1**「另一条臂的 stored-event 序列如何引用为链上对象」的最终关系。**本条不消解 B1**：F15 提供的是注册与校验，不是臂序列形状的判决 | 本文 B1、[`0046 未决②`](../adr/0046-three-views.md) |
| G5 | 注册失败时是拒 append 并记 `denial`，还是编译期 / 入口期失败 | 与 A4 同形，但作用域是 task 注册；[`contract.md`](../contract.md) §7 |

**边界**：F15 的「可 A/B」只指比较单元形状，**不解封** `02-priority.md` 的策略性冻结；`S5 → S10` 闸门不变。

## H. 编译型 / 性能代码产物的可复原性（未来，不排期）

用户 2026-11-15：「C++ 等编译器语言，性能代码我建议是要明确考虑，**不然明确保留 IR 和二进制而不只是 cmake 版本和参数**，当然我现在不考虑这个复杂度」。用户 2026-11-16 追加：**代码库不允许存在 cpp** → H 组升格为**禁止纳入**（不排期、不预留接口、不接工具链、不改变 `(path, bytes)` 模型）。

| # | 登记 | 说明 |
|---|---|---|
| H1 | 只记录构建参数不足以复原 | 编译器版本 / flags / 环境差异会让同一份源码产出不同字节；记 `cmake` 版本与参数 ≠ 记 (path, bytes) 字节。若受保护内容由指令级正逆重放，产物字节必须自足 |
| H2 | 两条可选边界（**未选**） | ① 把编译产物纳入 `(path, bytes)` 世界 / 统一记录协议；② 不纳入，则把 **IR 与二进制**作为显式 fact 保留。二者均不排期 |
| H3 | 与 F15 的关系 | F15 ③「全脚本在保护域内」只覆盖脚本；编译产物是否算「脚本」未定，属 G3 与 H 的交界 |

H 组与 [`features.md`](features.md) §2.4 STOP「程序级回测」不冲突：这里说的是**产物的可复原性**，不是重新执行程序或判程序等价性（[`0047`](../adr/0047-equivalence-and-observation.md) 已判后者不可判定）。

## I. 形式化工具链与 agent 输出 CNL 化（方向，未排期）

用户 2026-11-15 22:52 给出四层映射（TLA+／Kani·Verus／Cedar·Lean／LLM 辅助 + 人类审计）并提出「对我们的操作而言需要更明确的业务语言，CNL 的发展不容小觑，工程实践上开始思考 agent 输出的 CNL 化」。**外部核实与对位归档**见 [`research/cnl-and-formal-methods.md`](../research/cnl-and-formal-methods.md)（2026-11-16 补 §3.1 对象范围收口建议：取声明性输出，不取全部输出；补 §3.2 feature 工件落点与「CNL 率」形态修正建议；补 §3.3 spec 链中枢与 SBVR 表达/验证张力）；本组**只登记未决**：不排期、不选工具、不建 `specs/`、不新增 feature、不引入依赖、不改代码。

| # | 未决 | 来源 / 交界 |
|---|---|---|
| I1 | **CNL 是否作为 G1「检查点声明载体与格式」的候选**；对象范围（全部输出 / 声明性输出 / 工具调用结构化）已由归档 §3.1 收口为**建议取「声明性输出＝task 检查点声明 + A/B 准入规则」**，① 全部输出无一手支撑且与 intelligence 不歧视、F08 语法层冲突，③ 归语法层不归 CNL。2026-11-16 新增**最上游落点＝feature 设计工件本身**（I8）。**该收口是建议、待用户确认，不消解 G1**，F15 的 wire 形状不因此改变 | 用户口径；本文 G1 / I8；[`features.md`](features.md) F15；[`research/cnl-and-formal-methods.md`](../research/cnl-and-formal-methods.md) §3.1 / §3.2 |
| I2 | CNL 的**文法与解析器**由谁定、是否自有：SBVR 只给业务词汇与规则语义，明确把语言分析排除在范围外；ACE／FRETISH 各有文法但都不是可直接采用的通用标准 | 归档 §2；[`contract.md`](../contract.md) §7 语法层 |
| I3 | CNL 的**编译目标与绑定**：→ 检查点属性 / TLA+ 规约 / Cedar 策略 / Lean 模型，编译结果是链外编译期物还是链内 fact、绑什么版本 | 与 **A2**「证明产物链内外归属」、A3「语法变更后旧证明失效」同形 |
| I4 | **「运行时守护」的口径未决**：TLA+ 主流是设计期规约 + TLC；trace checking 属插桩后的旁路 / 事后，与 §7「不得做成事后门禁」冲突。本仓 chain 已是完整 trace，不需插桩。设计期 / append 前准入期 / 旁路三者如何分工未定 | 归档 §1、§4；[`contract.md`](../contract.md) §7；A1 / A5 |
| I5 | **业务语言不得成为链外第二真相**：SBVR 自述业务语言独立于信息系统设计，Cedar 把策略放静态策略集；照搬会破坏 `can(op,V)` 判定的可重放性。CNL 声明作为派生 / 编译中间物，其版本与编译结果如何绑链未定 | 归档 §4；**A2**、**B1**、[`0038`](../adr/0038-delete-render-layer.md)、[`0044`](../adr/0044-registration-is-a-role.md) |
| I6 | **维护成本归属**：CNL 降低每条声明的审计成本，但新增文法 / 词典 / 检查工具的持续维护成本；APOLLO 式修复覆盖的是证明生成的采样成本，不覆盖规约与文法维护。谁维护词典与文法、agent 生成证明的人类审计清单（`assume` / `admit` / `external_body` / `axioms` / 被改过的 spec）如何落地，均未定 | 归档 §1、§3 |
| I7 | **同名消歧**：Cedar Analysis 的 `Incomparable`（两策略集各允许一些对方不允许的请求）与本仓 `Incomparable(Missing[])`（缺失字段致不可比）**同名不同物**；只登记，不改本仓语义 | 归档 §1；本文 B3、[`0047`](../adr/0047-equivalence-and-observation.md) §8 |
| I8 | **feature 设计工件用 CNL 写**（用户 2026-11-16 建议：方便测试 / 记录 / 长期维护，前提是「不是 fastfood / slop project」）。对位 §3.1 ② 的最上游落点、[`features.md`](features.md) §0 第 3 / 5 条。**grammar 未定**：Gherkin/BDD（二手）只给 Given/When/Then 形状、语义靠 step definitions 胶水，解析器与文法不自足；是否采用某种受控形状、是否生成可执行测试，均未定、**不消解 I2 / I3** | 归档 §3.2；本文 I1 / I2 / I3；[`features.md`](features.md) §0 |
| I9 | **「CNL 率」作为健康度审查的形态**（用户同条）。归档 §3.2 收口建议＝保留健康度意图，取**二值判定 + 缺失清单**（哪些 feature 的验收判据尚非受控声明、逐条列缺口），**不计算连续率、不设阈值、不作准入门槛、不排名**：① Goodhart（measure 变 target 即失效，二手转述），② 与 F07 `Incomparable(Missing[])` 列缺失不打分 / F13 零分数同形。**该收口是建议、待用户确认**；不改 §1 任何判据、不新增 feature、不排期、不选工具 | 归档 §3.2；[`features.md`](features.md) F07 / F13；[`0017`](../adr/0017-ab-target.md)（三禁只在 A/B 靶心层，本处不直接违反） |

| I10 | **spec 链边界**（用户 2026-11-16：feature 承载 PRD 提案 / ADR 设计，是开发验证测试的共同 roadmap 索引）。feature 作**中枢索引**成立，但两处不越：① **ADR 不前置**——SDD 把 design decision 放进前置 spec，本仓 [`adr/README.md`](../README.md) 明定 ADR 是**事后决定记录**、「ADR 不是唯一真相」；② 「roadmap」不是进度——[`features.md`](features.md) §0 第 6 条明定进度只在 `ROADMAP.md`。PRD / feature / 测试三者如何绑定（ID 互引 / 单一源）未定 | 归档 §3.3；[`features.md`](features.md) §0；[`adr/README.md`](../README.md) |
| I11 | **SBVR 类型 CNL 的借用边界与可判定性**：机制真实（事实类型＝名词概念+动词概念；结构规则＝真势 `necessary/possible`、操作规则＝道义 `obligatory/permitted`；声明式 + semantic formulations → 逻辑形式），但 SBVR 自称 *greatest expressivity of any OMG modeling language* 与本仓 [`contract.md`](../contract.md) §7「故意限制表达力换可判定性」**方向相反**。只借语义骨架，**不借最大表达力**；借哪些模态子集、如何保可判定性、解析器归属（与 I2 交界）未定。**不消解 I2 / I3 / I5**，不改 §1 判据、不建 `specs/` | 归档 §3.3、§2；本文 I2 / I3 / I5；[`contract.md`](../contract.md) §7 |

**边界**：I 组是方向登记，不是方案。A/B 策略性冻结、`0017` 三禁、`0038` STOP 未解除；**A6**（形式化正确性证明）仍不排期，**A5** 的 TLA+/Lean 最小切口仍是观点、不升格为方案；[`features.md`](features.md) §1 的 15 项 feature、§2.3 的 B1–B11、§4 的 S1–S12 与 §5 盘点快照的计数与结论均不因本组改动。

## V. 分语验证工具（设计已裁手段，执行器未裁）

用户 2026-11-16：验证工具＝分语开发重心；mut＋fuzz＋CRAP、形式化、bit、staging、lint、注册预编译、检查点≈性能。判决见 [`lang-verify-toolkit.md`](lang-verify-toolkit.md)／decision-plan。下列**不替裁**：

| # | 未决 |
|---|---|
| V1 | Lint 是否进 CI；分语解析器选型；与 I 组 CNL 是否合流 |
| V2 | 五语 compiler 预替换适配器相对现行 T0b 的完整边界（0033 vs 影子合并） |
| V3 | 分语 mut／fuzz 是否做、做到哪一语先 |

**边界**：主机 `mutate`／`crap`／仓内 fuzz **继续 REUSE**；本组不开工执行器。

## S. 密文／机密（原则已裁，wire 未给）

用户 2026-11-16：密文关键＝**kernel 管理**；project **机密权限类型**（建议参考 NT）；过程中 kernel **替换**；明文仅**末端接收者**（不能直通则由其发送）或**有权使用者**。原则与过渡门见 [`secrets-kernel.md`](secrets-kernel.md)。**不替编**：

| # | 未决 |
|---|---|
| S1 | 「机密」权限类型的**载体**：project 设置字段 vs `permission_id` 扩展 vs 独立 ACE 表；与 F09 path×op 如何合一 |
| S2 | **替换物**形状：占位符字符串／不透明句柄／内容 hash；落链是 fact 还是仅运行期 |
| S3 | **不能直通**的判据：何种边（模型／外部工具／跨机）禁止携带明文 |
| S4 | **有权使用者**枚举与授予／吊销；是否可重放进 `can(op,V)` |
| S5 | 现行 root／`is_secret_path` 粗门是否在目标形态下**削弱或取消逃生** |

**边界**：不实现替换引擎；不把 NT SID／SDDL 搬进仓；不抬 `0044` Rights 为权限源。

## 边界

不排期、不改代码。A/B 策略性冻结、[`0017`](../adr/0017-ab-target.md) 三禁、[`0038`](../adr/0038-delete-render-layer.md) STOP 均未解除；[`0045`](../adr/0045-projection-first.md) 投影冷启动续跑验收仍是解封前置。
