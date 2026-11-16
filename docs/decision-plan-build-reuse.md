# 决策计划：BUILD / REUSE（已裁 + 白话）

更新 2026-11-16。用户拍板后**写入本文**；未裁项才继续停工。权威交叉：[`features.md`](features.md)、[`views.md`](views.md)、[`open-questions.md`](open-questions.md)。

## 0. 你刚拍下的结论（对照原 1–8）

| # | 你的话（压缩） | 落点 |
|---|---|---|
| 1 | Brief：**运行时**看阻塞；**构建时**像瓶装／模块／架构／硬件设计；参照 **n8n 点状网格画布** | [`views.md`](views.md)；桌面 Brief 双态；feature **F18** |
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
| plan 端口图内核 | **BUILD（类型已交付）** | [`PortGraph`](../src/plan.rs)；线性 plan 仍过渡；执行层／D1 未开 |

---

## 纪律恢复（强制）

自本段起：**无判决表不得写实现**。每刀开工前必须有一行：

| 项 | BUILD / REUSE / STOP | 现成守不住什么（或借到哪） | 明确不借／不做 |

违反＝停工。A1（[`12-evaluation-criteria.md`](12-evaluation-criteria.md)）＝默认不建。

---

## 最小工作情景（2026-11-16 用户口径）＋严肃判决

**情景**：基础多语言小项目——**写 → 编译／跑 →（可选）超薄 C ABI 协作**。语言角色：

| 语言 | 用途 | 仓内现状 |
|---|---|---|
| Python | ML | T0b `python`／`uv` 已有 |
| Go | web control／敏捷 | T0b `go` 已有 |
| TypeScript | modern UI | T0b `node`（含 `.ts`）已有 |
| Rust | 性能（次要） | T0b `cargo`／`rustc` 已有 |
| Java | GC／OOP／旧系统 | T0b `java`／`javac`／`jar` 已有 |
| 超薄 C ABI | 多语言协作边界 | **禁 .c/.cpp 入库**（H 组／contract）；见下 |

**Agent 基础架构**（用户）：claude-like memory；**context + model + command** 三块（可紧耦合）；model 按需 prefix maxing／batch／streaming；command：stream 截断、工具指令解析重试、解析后路由。

### 判决表（本情景）

| 项 | 判定 | 现成守不住什么／借到哪 | 不借／不做 |
|---|---|---|---|
| 多语言写／编译／跑 | **REUSE** | T0b 八门已覆盖 py／go／node／rust／java；守「影子→差分→fs.*」 | 不另起第二工具运行时；不引 cmake／clang 树 |
| 最小夹具＋验收测 | **BUILD** | 无「五语同屏最小情景」可证伪用例 | 不假装 CI 必装全工具链——缺工具＝跳过跑、不跳过准入 |
| 超薄 C ABI | **BUILD（Rust `extern "C"`）** | 禁 cpp 仍要协作边界 → **`src/abi.rs` 已落地**（version／fnv／ping） | **不入库 `.c`／`.cpp`／cmake**；不预留 C++ 工具链；不改 `(path,bytes)` |
| Claude-like memory | **BUILD（按 0040）** | 0040 已裁「记忆＝L0 文件≤4KB＋source_seq」→ **`src/memory.rs` 已落地**；独立 memory API 已被否决 | 不建向量库；不造第二可逆世界 |
| Context 块 | **REUSE** | `context`／`message`／`complete::compile_dialogue` | 不另起 conversation store |
| Model：prefix／batch／stream | **分判** | prefix／batch **计价与前缀估计**已在 `reassay-model`（REUSE）；**真 streaming 入站／截断协作**＝**BUILD（延后本刀）**——边车曾冻结，本情景先定形不拆满 | 不把 HTTP 边车当链真相；不解冻评分 |
| Command：截断／解析重试／路由 | **BUILD（薄）** | → **`src/command_route.rs` 已落地**（围栏剥离重试一次）；stream 截断仍延后 | 不引入第二 MCP 运行时；不解 F15 wire |
| 三块紧耦合 | **允许、不升格框架** | 接缝表已允许；Non-goal 5 禁抽象先行 | 不借 PI／Cordis 包层次 |

### 本刀交付边界（可证伪）

1. 判决表入库（本段）。  
2. 多语言最小夹具：受保护内容内五语源文件经脚本写入；各工具 **classify 准入**可测；有工具则跑一步 smoke（无则跳过执行、不算红）。  
3. `extern "C"` ABI 符号面（Rust）＋无 `.cpp` 门禁仍绿。  
4. `memory/` 笔记写入（≤4KB、要 `source_seq`）经 `StoredEvent`。  
5. Command：**解析失败→清理围栏／重试一次→再 `run_planned`** 的薄路由。  
**不做**：D1、F15 wire、A/B、真 HTTP streaming 产品化、C 源码。

场景说明见 [`min-work-scenario.md`](min-work-scenario.md)。

---

## 仍未替你编的（只有形状，不是「你没表态」）

这些**你已定原则**，但**具体字段／文件格式**还没写死——写死前仍不偷造 wire：

- F15 检查点声明长什么样（G1–G5）
- 监测点在链上的精确记录形状（服务新 F11／A/B）
- Brief「推进」写不写受保护内容（D1）——构建态画图 vs 运行态看阻塞已定；推进写盘与否另裁
- Model **真 streaming** 与 command stream 截断的 wire（本情景只定「要做／延后」，不编协议）

---

## 历史验收面（§1 仍绿）

F01–F03、F05–F07、F10、F13、T0/T0b 等既有测试证据不变；见 git 历史与 `cargo test` 门。
