# 现行内核契约

更新 2026-11-17。**生效机制的唯一入口**。ADR 只记决定（[`adr/README.md`](adr/README.md)）；机制在此与 `detail/` 三册。不是决定、不排期。未决见 [`open-questions.md`](detail/open-questions.md)，设计见 [`views.md`](views.md)，术语见 [`reference-es.md`](detail/reference-es.md) §0。

**分册**（机制真相按职责拆分，各 ≤4KB，一处真相）：

| 分册 | 覆盖 |
|---|---|
| [`detail/contract-replay.md`](detail/contract-replay.md) | 回测单位、记录形状、塌缩原子化 |
| [`detail/contract-grammar.md`](detail/contract-grammar.md) | 端口、语法/准入/事后、组件边界 |
| [`detail/contract-protection.md`](detail/contract-protection.md) | FS/SQL 保护、git 连携、C++ 禁止 |

## 1. 三层抽象（Event store → Projection → Command path）

来源：[`0045 §1`](adr/0045-projection-first.md)（结构权威）；用词对齐 `reference-es.md`。

| 层（标准名） | 定义 | 性质 |
|---|---|---|
| **Event store** | append-only 链（stored event / observation / `denial`） | 唯一真相；不可变不可丢 |
| **Projection** | `V = fold(store)`，从链复原 | 纯函数、可丢、可重算 |
| **Command path** | 唯一写入受保护 FS+SQL 的意图路径 | **权限不是组件静态属性**（目标态 `can(op,V)`，见 [`detail/can-op-v.md`](detail/can-op-v.md)） |

推论：`V` 纯 ⇒ `can(op,V)` 纯 ⇒ **权限可重放/可 diff/可 A/B**。ADR-0044 的 `Role/Rights` 退化为**入口身份检查**，不再是权限来源。三禁只在 [`0017`](adr/0017-ab-target.md) 靶心层。即 **Event Sourcing + CQRS**：写侧 event store＝write model＋唯一真相，读侧 projection，唯一自造＝`denial`+`can(op,V)`。

**Revision**（代码仍叫 `tip`）＝末条 `seq`+`hash`（≈ ZedToken）。起点 seal 是 revision，**非**内容快照哈希——两条链可派生同一 `(path,bytes)` 快照。

**权限随用户不随视图**：上面第三行是 contract 的裁决；任何把操作绑成视图静态属性（如「Assay 只读」）的表述都与之冲突，见 [`research/ui-feature-audit.md`](research/ui-feature-audit.md) §0。

## 2. 三条底层事实

1. **受保护内容只有 `(相对路径, 字节)`（及 SQL 子集）。** 即 gitignore 形保护面 + 随可 A/B 注册脚本扩充的 FS+SQL 混合结构；**不起 `world` 一等名**。没有 mode/owner/链接语义、没有 cwd、没有点开头路径作为一等状态。
2. **真相只有 event store。** 一条 append-only 流：stored event / observation / `denial`（`read` 是 observation 的一种，见 [`0047`](adr/0047-equivalence-and-observation.md)）。
3. **其余都是 projection。** 时间旅行＝按链重建受保护内容快照；验证＝重建快照 == 盘上受保护树。

**快照可丢；真相仍 append-only log。** 读也入链（observation）：只记摘要与长度，不存字节，受保护内容不变。

## 10. 边界

A/B 策略性冻结；`0017` 三禁（禁评分 / 胜负 / 自动选优）只在 A/B 靶心层；`0038` STOP 与 `0029` 流水线三 compiler 冻结均未解除；`0045` 投影冷启动续跑验收仍是解封前置。功能排序只在 [`02-priority.md`](02-priority.md)，本文不排期、不改代码。

**业务语言 / 规约 / 策略工件不进机制层**：任何 CNL 声明、形式规约或策略集都**不得成为链外第二真相**——只能是派生 / 投影 / 编译中间物，判定仍须回到 `can(op,V)` 与链，版本与编译结果须可绑链。CNL 化、feature 判据 CNL 化、「CNL 率」健康度审查、spec 链 / SBVR 类型 CNL 均为**方向、未排期**，不进机制层、不设门槛、不算连续分；feature 是开发 / 验证 / 测试的**共同索引不是进度表**，ADR 仍是**事后决定记录**：见 [`research/cnl-and-formal-methods.md`](research/cnl-and-formal-methods.md) 与 `open-questions.md` I 组；本轮不新增决定 / feature、不引依赖，[`features.md`](detail/features.md) §1 判据不变。
