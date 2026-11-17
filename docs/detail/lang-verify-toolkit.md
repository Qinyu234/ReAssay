# 分语验证工具箱（设计判决）

更新 2026-11-16。权威交叉：[`decision-plan-build-reuse.md`](decision-plan-build-reuse.md)、[`04b-evidence-and-gates.md`](04b-evidence-and-gates.md)、[`adr/0033-kernel-zones-registry.md`](../adr/0033-kernel-zones-registry.md)、[`features.md`](features.md) F08／F15、[`open-questions.md`](open-questions.md) G／I 组。

## 一句话

五语开发里**最重要的是验证工具的构建**：有**共性手段**，也必须**分语个性化适配**。夹具见 [`../../fixtures/lang-tasks/`](../../fixtures/lang-tasks/)（5×2）；本文件定验证层，**不**偷实现 F15 wire，**不**做混合 C ABI。

## 两层

| 层 | 是什么 | 不是什么 |
|---|---|---|
| **共性** | mut＋fuzz＋CRAP／覆盖排序；形式化方向；bit-level；staging 情景化；lint 纪律；注册脚本预编译把影响收进 FS／SQL；**最基础检查点＝性能**（与链／投影机制同形） | 第二测试运行时；统一跨语 SDK |
| **分语适配** | 每语自己的 runner／断言壳／禁令表（Py／Go／TS／Rust／Java 各一份） | 把 Java 甜点 OOP 示范强行改成「禁继承」样板 |

**张力（已写明）**：Java **甜点**＝OOP／旧系层次（允许示范继承）；**验证／注册脚本／agent 工具**侧可另套更严 lint（含禁继承）。两套对象，不混罚。

## 共性手段 → BUILD／REUSE

| 手段 | 判定 | 仓内落点／借什么 | 不做 |
|---|---|---|---|
| **Mutation** | **REUSE（主机）**；分语 **BUILD 适配（延后）** | `scripts/mutate.ps1`、`scripts/mutants.ps1`（cargo-mutants）；[`04b`](04b-evidence-and-gates.md) §22 | 不另引跨语变异框架当真相 |
| **Fuzz** | **REUSE（主机）**；分语 **延后** | 仓内 LCG／`fuzz_*`（[`0042`](../adr/0042-ordering-module-reuse.md) 拒 proptest）；`tests/property.rs` | 不引入无界外部 fuzzer 产品 |
| **Coverage／CRAP** | **REUSE（主机排序门）** | `scripts/crap.ps1`＋`cargo llvm-cov`；行阈／CRAP 失败条件见 04b | CI 不因「低覆盖有意拒支」误杀；不把覆盖当分语进度表 |
| **形式化** | **方向／未排期** | [`research/cnl-and-formal-methods.md`](../research/cnl-and-formal-methods.md)；open-questions **I／A／G** | 不进机制层第二真相；不偷消解 G1 |
| **Bit-level** | **REUSE 比较域** | `(path, bytes)` 逐字节；`trial`／`verify`／投影 `contents` | 不另造「近似相等」 |
| **Staging 情景化** | **REUSE 概念**；实现已有影子 | YoloFS **叙事**（[`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md)）；T0b 影子→差分→`fs.*` | 不引 YoloFS 内核；staging≠第二世界 |
| **Lint 纪律** | **BUILD 规则表（设计）**；执行器 **分语适配延后** | 见下节；先约束**注册脚本／agent／验证夹具** | 不在未裁前对甜点 OOP 示范一律禁继承 |
| **注册脚本预编译** | **REUSE 方向 + 补齐 STOP／部分** | [`0033`](../adr/0033-kernel-zones-registry.md) compiler 预替换；F08 `admit_compiled`；T0b 影响重表达进保护 | 任意 shell；保护外副作用当成功；**不假装**预替换已覆盖全部登记脚本 |
| **检查点（最基础＝性能）** | **REUSE 机制同形**；F15 **wire STOP** | 性能／可复现负载 ↔ `verify`／指令级重放／理想 τ（04b §23）；检查点**存在性**仍 F15，G 组未闭合不开工 | 不偷编 G1–G5；不用墙钟当分叉真相 |

## Lint 通用规则（设计，注册／验证／agent 侧）

实用优先；**先当纪律，后当自动门**（门未裁前只文档＋夹具自觉）。

| 规则 | 意图 |
|---|---|
| 注释可删尽 | 行为以代码与链为准；注释不作契约 |
| 一文件一 feature（可更严到一函数一责） | 对齐 feature 索引粒度；降低 CRAP |
| 禁深层次／继承（验证脚本侧） | 降耦合、利变异与形式化；**不**覆盖 Java sweet 示范 |
| （候选，未裁）禁隐式全局、禁裸 `eval` | 与 F08「影响须可写成已注册原语」同向 |

未裁项（不实现、不罚）：规则是否进 CI、分语解析器选型、与 I 组 CNL 是否合流。

## 注册脚本：预编译与保护域

必须盯住：

1. **预编译／预替换**：把语言侧「像 FS／SQL 的操作」收成受保护原语（或显式 External 事件）；影响范围**全部**进 `(path,bytes)`／SQL 子集或 denial／observation——与 F08／T0b 同判据。  
2. **登记表外的能力**：入口拒（编译失败或能力门），不静默。  
3. **全脚本在保护域**：与 F15 第三条同形；**git ignore 规则 ≠ F15 注册门**（[`contract.md`](../contract.md)）。  
4. **现状**：主机 Rust 面＋T0b 影子合并已部分兑现；**五语各自「源→预替换」完整 compiler 适配器**仍按 0033 叙事，**本刀不扩实现**。

## 检查点与性能

用户口径：**最基础的检查点其实是性能测试，且与本仓机制几乎一致。**

读法：

- 比较／重放／投影已经是「同一输入 → 同一受保护内容／同一 verify」——性能负载是其上的**时间与资源观察**，观察入链须有界（F04），**不得**用墙钟制造第二真相。  
- 「检查点集合是否如同声明一般存在」仍是 **F15**；性能可否作为**默认检查点种类**＝**开放**（靠近 G2 粒度），**不**在 G 组闭合前开工。

## 与 5×2 的关系

| 任务 | 验证工具箱角色 |
|---|---|
| sweet | 甜点可跑即可；验证手段可选挂载 |
| agent | **必须**能被共性手段盯（至少：密文拒、影响进保护、可重放） |
| 混合／C ABI | **延后** |

## 本轮交付／停工

**交付**：本文 + decision-plan 判决表行；主机 mut／fuzz／CRAP **继续 REUSE**；acl 密文名已有。  
**停工**：分语 lint 执行器、分语 mut／fuzz 产品化、预编译五语补全、F15／性能检查点 wire、形式化工具链选型。
