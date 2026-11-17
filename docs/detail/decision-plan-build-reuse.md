# 决策计划：BUILD / REUSE（已裁 + 白话）

更新 2026-11-16。用户拍板后**写入本文**；未裁项才继续停工。权威交叉：[`features.md`](features.md)、[`views.md`](../views.md)、[`open-questions.md`](open-questions.md)。

## 0. 你刚拍下的结论（对照原 1–8）

| # | 你的话（压缩） | 落点 |
|---|---|---|
| 1 | Brief：**运行时**看阻塞；**构建时**像瓶装／模块／架构／硬件设计；参照 **n8n 点状网格画布** | [`views.md`](../views.md)；桌面 Brief 双态；feature **F18** |
| 2 | 脚本**语法／编译不过**→回去重写；别硬塞进链 | **F08 取「入口硬失败」**；语法错 ≠ 写 denial 混日子 |
| 3 | 观察规格可同步做；**不重要**；工程同步不是架构问题 | F04 不挡主线，规格与补测可并行 |
| 4 | SQL **受限语法**够了；tip 断言不当事；pgsql 下载失败是工具麻烦 | SQL 子集；**磁盘改动信任 OS 内核拦截**（见 §tip） |
| 5 | 权限先按 **path × 操作** 预设：读写执行 + **监测点** + **历史保护**；root＝全部权限 | **F09** → `src/acl.rs` |
| 6 | **没有「fact 崩塌」这说法**；端到端有概率，到时自己选监测点做 backtest／A/B | **废止 F11「塌缩」叙事** |
| 7 | **写入 feature**；**plan 本质＝端口图** | F16–F18；plan＝端口图 |
| 8′ | **task 组装**严格性**不应高**（模型选模块间信息传递）；注册可证伪仍要 | **F15 组装松／注册可验**；G 组未闭合不开工 |

### 续裁（2026-11-16 下午）

| # | 裁决 |
|---|---|
| 磁盘 | **信任 OS 内核拦截**越权写；本仓不做 tip／盘一致断言 |
| 全线对齐 | F08 编译硬失败、F09 acl 预设、文档／Brief／feature 口径一并落地 |
| F15 | **组装**不抬门槛；模型负责模块间信息怎么传 |

---

## tip／盘一致：不做什么

曾设想：追加前核对「盘 == fold(tip)」。

**你的裁决**：磁盘修改交给 **OS 内核拦截**；本仓**不实现** tip 断言，也不当架构缺口。

---

## 已裁明细（实现纪律）

### F08 — 语法／编译失败

- **裁**：过不了语法／编译＝**回去重写**；不要「坏行停、前缀入链、再记一条 denial」当过关。
- **与 0016**：0016 的「逐行 denial」**不再覆盖语法层**；运行期能力拒（如缺 Net）仍可记 denial（F03）。语法层＝编译期，编译不过就不产生「半截合法前缀当成功」。
- **已落地**：`admit_compiled`／`run_planned` 入口硬失败；`Unsupported` **不**写 denial（见 `src/machine.rs`、`tests/hostile.rs`）。

### F04 — 外部观察

- **裁**：可同步补规格与测试；**不升格为架构门**。

### SQL / B2

- **裁**：继续走 **受限 SQL 子集**；不另开「SQL 入主链大协议」刀。pgsql 装不上＝本机／CI 工具问题，不改模型。
- **tip 断言**：**STOP**（信任 OS）。

### F09 — 权限过渡

- **裁**：`path × 操作` 预设；操作＝读／写／执行／监测点／历史保护；`permission_id=root` 全开。
- **BUILD**：`src/acl.rs`（无合适现成 ACL 可 REUSE；不引第二运行时）。

### 原「F11 塌缩」

- **裁**：废弃「fact 崩塌／两臂共享 fact」话术。
- **替换口径**：端到端带概率；比较／回测时**人选定监测点**再 backtest 或 A/B。F11 行重写为监测点选择能力（见 features）；不解冻策略性 A/B 排期。

### 三视图 + plan

- **裁**：登记 **F16 Edit / F17 Assay / F18 Brief**。
- Brief：**构建态**＝画模块／架构（瓶装、硬件感、n8n 点阵网格）；**运行态**＝看阻塞落点。中央画布 + 外围调参／操作不变。
- **plan 本质＝端口图**；现有线性 `Plan{steps: ordinal…}` 是过渡实现，不得反过来说了算。

### F15

- **裁**：**组装松**（模型选模块间传递）；**注册／检查点存在性**仍要可证伪三条。G1–G5 未答完＝不开工、不做临时 wire。

### 本轮 BUILD / REUSE

| 项 | 判定 | 说明 |
|---|---|---|
| F08 `admit_compiled` | **BUILD** | 改入口语义；无现成「编译门」可借 |
| F09 `acl` + 写路径挂载 | **BUILD（已交付）** | path×op 表＋`machine` 门；完整 `can(op,V)` 仍延后 |
| tip 断言 | **STOP** | 信任 OS |
| F15 实现 | **STOP（暂）** | wire 未闭合；组装口径已改松 |
| Brief 双态 UI | **BUILD（壳）** | 已有桌面；形态参照 n8n，不引 n8n 运行时 |
| plan 端口图内核 | **BUILD（类型已交付）** | [`PortGraph`](../../src/plan.rs)；线性 plan 仍过渡；执行层／D1 未开 |

---

## 纪律恢复（强制）

自本段起：**无判决表不得写实现**。每刀开工前必须有一行：

| 项 | BUILD / REUSE / STOP | 现成守不住什么（或借到哪） | 明确不借／不做 |

违反＝停工。A1（[`12-evaluation-criteria.md`](12-evaluation-criteria.md)）＝默认不建。

---

## 最小工作情景（2026-11-16 用户口径）＋严肃判决

**情景（纠偏后）**：**5×2 单语言任务**——五门语言各自完成 ① **甜点区小项目** ② **最小 agent 构建**（`read`／`grep`／`glob`／`write` + 拒 `.env` 等）。**混合跨语任务／经 C ABI 协作＝超纲，本刀不实现**（`src/abi.rs` 薄面可保留，不扩调用链）。

| 语言 | 甜点区 | Agent 构建 | T0b |
|---|---|---|---|
| Python | ML 小步 | 四工具＋密文拒 | `python`／`uv` |
| Go | web／敏捷小服务 | 同上 | `go` |
| TypeScript | 现代界面模型 | 同上 | `node` |
| Rust | 性能向小计算 | 同上 | `cargo`／`rustc` |
| Java | GC／OOP／旧系小层次 | 同上 | `java`／`javac` |

仓内 agent 底盘（memory／context／model／command）另线；**不是**「给现有 Rust agent 加工具」。

### 判决表（本情景）

| 项 | 判定 | 现成守不住什么／借到哪 | 不借／不做 |
|---|---|---|---|
| 5×2 写／编译／跑 | **REUSE T0b** + **BUILD 夹具** | 八门已有；缺每语「甜点＋agent」双样例 | 不另起第二运行时；不引 cmake／clang |
| 同契约 agent 四工具 | **BUILD（各语自实现）** | 无跨语统一样例 | 不经 Rust SDK；不借外部 agent 框架 |
| 主机密文名（过渡） | **BUILD（acl `is_secret_path` + `secret`）** | 粗门：读放行→过程替换；写需 Confidential／root | **目标形态见「密文／kernel」**；S1–S5 仍开 |
| 混合／C ABI 跨语 | **延后** | `abi.rs` 已有薄符号，**不接五语调用** | 不入库 `.c`／`.cpp`；不做混合验收 |
| Memory／Command 薄面 | **已交付** | `memory`／`command_route` | streaming／F15／A/B 仍延后 |

### 本刀交付边界（可证伪）

1. 判决表＋[`min-work-scenario.md`](min-work-scenario.md) 按 5×2 重裁。  
2. [`fixtures/lang-tasks/`](../../fixtures/lang-tasks/)：每语 `sweet/` + `agent/`。  
3. `tests/polyglot_lang_tasks.rs`：写入＋准入；有工具链则跑；agent 拒 `.env`。  
4. acl 密文名回归保留。  
**不做**：混合跨语、C ABI 互调、D1、F15 wire、A/B、streaming 产品化、C 源码。

### 分语验证工具（2026-11-16 用户口径）

**课题**：每语开发最重要的是**验证工具构建**——个性化，但有共性与单独适配价值。

| 项 | 判定 | 摘要 |
|---|---|---|
| mut＋fuzz＋CRAP／覆盖 | **主机 REUSE**；分语适配 **延后 BUILD** | 已有 `scripts/mutate*.ps1`／`crap.ps1`／仓内 fuzz；见 [`04b`](04b-evidence-and-gates.md) |
| 形式化／bit／staging | **形式化未排期**；bit＝`(path,bytes)` **REUSE**；staging＝影子叙事 **REUSE** | 不进第二真相；不引 YoloFS 内核 |
| Lint 纪律 | **设计 BUILD**；执行器 **延后** | 注释可删、一文件一 feature、验证侧可禁继承；**不**误伤 Java sweet OOP |
| 注册脚本预编译（FS／SQL 影响进保护） | **方向 REUSE 0033／F08／T0b**；五语补全 **STOP 本刀** | 影响须可写成已注册原语；保护域外＝失败 |
| 检查点最基础＝性能 | **与机制同形 REUSE**；F15 wire **STOP** | 性能观察≠墙钟真相；G1–G5 未闭合不开工 |

详表与张力说明：[`lang-verify-toolkit.md`](lang-verify-toolkit.md)。

### 密文／机密（2026-11-16 用户口径）

**关键**＝**kernel 管理**，不是「agent 自己拒文件名」了事。

| 项 | 判定 | 摘要 |
|---|---|---|
| 项目设「机密」权限类型（参考 NT 对象 ACL 叙事） | **原则已裁**；wire **STOP** | 不借整棵 Win32 安全描述符；不抬 `0044` Rights 为权限源 |
| 过程中 kernel **直接替换**密文内容 | **原则已裁**；替换物形状 **STOP** | 中间步骤／日志／投影见替换物；明文不进 observation 全文 |
| 披露：末端接收者发送（不能直通）或有权使用者 | **原则已裁**；直通判据 **STOP** | 见 [`secrets-kernel.md`](secrets-kernel.md) |
| 现行 `is_secret_path` | **过渡粗门 REUSE** | 目标＝机密对象 + 替换通道；粗门可并存 |
| 过渡实现 | **BUILD 已落地** | `Capability::Confidential` + `src/secret.rs` 过程替换 `«secret:path»`；工作区允密文路径；S1／S2 最终／S3 仍 STOP |

---

## 仍未替你编的（只有形状，不是「你没表态」）

这些**你已定原则**，但**具体字段／文件格式**还没写死——写死前仍不偷造 wire：

- F15 检查点声明长什么样（G1–G5）；**性能是否为默认检查点种类**（靠 G2）
- **机密权限类型**与 `permission_id`／F09／project 设置如何合一；替换物／句柄 wire；「不能直通」判据；root 逃生是否取消（S 组）
- Lint 是否进 CI、分语解析器、与 CNL／I 组是否合流
- 五语 compiler 预替换适配器的完整形状（0033 叙事 vs 现行 T0b）
- 监测点在链上的精确记录形状（服务新 F11／A/B）
- Brief「推进」写不写受保护内容（D1）——构建态画图 vs 运行态看阻塞已定；推进写盘与否另裁
- Model **真 streaming** 与 command stream 截断的 wire（本情景只定「要做／延后」，不编协议）

---

## 历史验收面（§1 仍绿）

F01–F03、F05–F07、F10、F13、T0/T0b 等既有测试证据不变；见 git 历史与 `cargo test` 门。
