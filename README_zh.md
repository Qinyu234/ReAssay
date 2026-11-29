# ReAssay

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** —— 核心架构与模块基线已冻结，由 `go run ./test/lint` 实施防篡改保护。

---

## 1. 项目介绍（What is ReAssay）

**ReAssay** 是寄宿于原生操作系统（Host OS）之上、位于 Agent 编排层（Coding Harness）底层的**可逆与可评测工程底座（Reversible & Assayable Agent Engineering Substrate）**。

系统严格划分为**内核态（Kernel Space）**与**用户态（User Space）**。六个核心对象两两配对为**三组“内核端 $\leftrightarrow$ 用户端”对偶**，并映射为前端的**三个全屏页面**：

| 页面 | 内核端（Kernel Space） | 用户端（User Space） | 页面核心交互范式（Dominant Centerpiece） |
|---|---|---|---|
| **1. `Edit`** | **`File(system)`**（原子能力 + 语法注册 $\cong$ 受控脚本 $\rightarrow$ 4 个可逆算子） | **`Workspace`**（内置 `File(system)` 底座 + 受控应用环境适配器） | **三列 HTML 渲染阅读器**：左列文件夹树 + **硬关联文件**；中列 **安全 DOM 构建的 HTML 阅读器** + 单文件回溯尺；右列 **行级批注 + 传统编译器函数静态分析与符号引用**。 |
| **2. `Brief`** | **`Tape`**（模型请求 API `Message` 与模型请求的线性只追加磁带，具备固定 `BoundarySeq`） | **`Project`**（Vibe 时代容器，组织用户 `Session` 与 `0..N` 个可动态迁移的 Workspace） | **以 `Session` 为主体（复刻 Claude Code 对话框）**：单流沉浸式 Agent 对话（内联折叠工具条、内联 Diff、`/compact` 压缩继承、`/rewind` 分离回退对话与撤销代码、底部极简状态栏），`Session` 谱系 100% 由前端管理。 |
| **3. `Assay`** | **`Configuration`**（0 阶标量参数 $\rightarrow$ 1 阶上下文投影 $\rightarrow$ 高阶 `async/await` 协程） | **`Experiment`**（多臂对照评测器，支持跨臂反事实逆序 `Undo` 回滚与一键晋升） | **以 `Workflow` 为主导（复刻经典工作流工作台）**：融合 n8n/GitHub Actions 阶段 DAG、Temporal/LangSmith 追踪瀑布与 Langfuse 多臂对比矩阵，完成 Workflow 的 **观察（Observe）、操作（Operate）、评估（Evaluate）、替换（Replace）** 闭环。 |

---

## 2. 项目初始化意图（Why ReAssay / Initial Intent）

在 Vibe Coding 与自主 Agent 时代，现有的开发工具普遍缺乏**操作可逆性**、**因果确定性**与**配置可评测性**。ReAssay 从第一性原理出发，立项旨在解决以下四个根本问题：

1. **用“受控可逆计算”取代“不可控的黑盒破坏”**：
   - 事先剥离宿主提权通道（禁止任意外部 Shell、符号链接逃逸），让模型在已注册的原子能力与组合语法（与受控 Python/TypeScript 脚本同构）中自由组合；所有文件写操作自动编译为携带前置逆元见证（`InverseWitness`）的 4 个可逆算子，日常删除进入 **墓碑逃逸窗**（`64` ticks / `24h`），确保任意试错 `100%` 可一键 `Undo`。
2. **用“只追加 `Message` 物理磁带 + 前端用户谱系”最大化 Prefix Cache 命中并解耦连续对话体验**：
   - 模型请求 API 的 `Message` 序列与模型请求本身天然以只追加（Append-Only）最划算（100% 保持 KV Prefix Cache 连续且因果不可篡改）；内核只维护严格线性的只追加 `Message` 磁带（`Tape`）与快照读集，前端将多条 `Tape` 编织为用户态 `Session` 树，并在 `Brief` 页直接沿用 Claude Code 的单流对话范式，让用户无需在多个页面或模式间频繁切换。
3. **让 Agent 的配置与工作流成为可科学“化验（Assay）”的一等公民**：
   - 将零散的模型参数、System Prompt、技能集与多步 `async/await` 工作流协程统一收敛为不可变的 `Configuration` 版本序列；通过 `Experiment` 在完全一致的初始状态（自动逆序回退上一臂的文件变更）下做多臂对照评测，并将胜出的 Workflow 一键晋升替换（`Replace`）回 `Project`。
4. **保持极简、线性复杂度（`O(N)`）与低资源占用（`< 1 GB`）**：
   - 全局正则与 Glob 强制采用线性时间算法（RE2 Thompson NFA 与双指针分段匹配），彻底封死指数级回溯（ReDoS）；桌面端采用单 Go 二进制 + OS 原生浏览器 `--app` 模式（或轻量系统 WebView），常规内存占用 `< 400 MiB`，并为未来内核热路径使用 **Rust** 加速预留纯值 DTO 边界。

---

## 3. 项目状态（Current Project Status）

- **当前阶段**：**核心架构与模块契约已冻结（Phase 1: Core Architecture Frozen）** $\rightarrow$ **准备进入面向实现的详细规范阶段（Phase 2: Implementation Specs）**。
- **静态门禁与防篡改状态**：
  - 全部 8 份核心设计文档已由 [`docs/FROZEN.lock`](docs/FROZEN.lock) 锁定精确行数与基线标记；任何未经授权的修改均会被 `go run ./test/lint` 拦截（`frozen_doc_tampered`）。
  - 全局强制执行“零代码注释”、“仅 `README_zh.md` 允许出现中文”、“内核态零用户态依赖”及前端 DOM 安全检查。
- **当前挂起与待评审项（Hold On）**：
  - **`[OPEN-01]`（权限绑定机制）**：如何在不把权限结构作为 API 参数跨层传递的前提下，优雅地界定与绑定 `Read`、`Write`、`History & Kernel Guard`、`Compile & Exec` 权限。目前保持最小直通留白，等待外部高智商模型评审会诊后再做收口。

---

## 4. 文件导航（Repository & Documentation Navigation）

### 4.1 冻结核心设计文档（Frozen Core Design Baseline）
- **架构总纲与门禁清单**：
  - [`docs/README.md`](docs/README.md) —— 第一性原理架构总纲：三组对偶定义、五条全局不变量与 `[OPEN-01]` 边界。
  - [`ROADMAP.md`](ROADMAP.md) —— 五大模块划分（`M1`..`M5`）、六道验收门禁与 `[B-01]`..`[B-21]` 行为测试矩阵。
  - [`docs/FROZEN.lock`](docs/FROZEN.lock) —— 核心文档防篡改清单与解冻规程。
- **内核态模块契约（Kernel Space Specifications）**：
  - [`docs/modules/01_kernel_base.md`](docs/modules/01_kernel_base.md) —— `journal`（HLC 时钟与只追加账本）、`access`（四态返回契约、手打承诺书破窗、`[OPEN-01]`）、`secret`（K8s/n8n 风格只写密钥库）。
  - [`docs/modules/02_kernel_filesystem.md`](docs/modules/02_kernel_filesystem.md) —— 内核对象 1 `File(system)`：受控语法、4 个可逆算子、墓碑逃逸窗，以及支撑 `Edit` 三列阅读器的 `AnalyzeFile`（硬关联文件与编译器函数符号静态分析）。
  - [`docs/modules/03_kernel_tape_config.md`](docs/modules/03_kernel_tape_config.md) —— 内核对象 2 `Tape`（模型 API `Message` 与模型请求的线性只追加磁带）与内核对象 3 `Configuration`（0 阶参数到 `async/await` 协程连续统及 `WorkflowSpec.Nodes` 经典阶段 DAG）。
- **用户态模块契约（User Space Specifications）**：
  - [`docs/modules/04_user_workspace_project_experiment.md`](docs/modules/04_user_workspace_project_experiment.md) —— 用户对象 4 `Workspace`（`InspectReader` 与行级批注）、用户对象 5 `Project`（`Session` 组织、Workspace 动态迁移、`ReplaceWorkflow`）、用户对象 6 `Experiment`（多臂评测、逆序 `Undo` 与 `PromoteArm`）。
  - [`docs/modules/05_user_web_desktop_cli.md`](docs/modules/05_user_web_desktop_cli.md) —— 三页全屏前端（`Edit` / `Brief` / `Assay`）、本地回环 HTTP API、OpenTelemetry/Langfuse 遥测与轻量桌面外壳。

### 4.2 代码目录结构（Codebase Layout — 1:1 映射模块文档）
```text
ReAssay/
├── README_zh.md                                     # 项目总览、初始化意图、项目状态与文件导航（唯一允许中文的文件）
├── ROADMAP.md                                       # 模块划分、验收标准与 [B-01]..[B-21] 行为测试矩阵
├── docs/
│   ├── README.md                                    # 核心英文架构总纲
│   ├── FROZEN.lock                                  # 核心文档防篡改行数锁
│   └── modules/                                     # M1..M5 五份核心模块接口契约（01..05）
├── internal/
│   ├── kernel/                                      # 内核态（严禁引用 internal/user、web 或 cmd）
│   │   ├── journal/                                 # HLC 混合逻辑时钟与 .reassay/events.jsonl 账本
│   │   ├── access/                                  # 四态裁决、手打承诺书破窗、线性 Glob 与 [OPEN-01]
│   │   ├── secret/                                  # AES-256-GCM + OS Keyring 只写密钥金库与出站 JIT 解析
│   │   ├── filesystem/                              # Object 1: File(system) 四可逆算子、墓碑隔离与编译器静态分析
│   │   ├── tape/                                    # Object 2: Tape 模型 API Message 与请求的只追加磁带（固定 BoundarySeq）
│   │   ├── configuration/                           # Object 3: Configuration 不可变版本与 async/await Workflow DAG
│   │   └── provider/                                # 模型供应商出站网关（Mock / OpenAI / Anthropic）
│   └── user/                                        # 用户态（通过受控内核接口组织工程工作流）
│       ├── workspace/                               # Object 4: Workspace（Edit 用户端，SSI 读集校验与阅读器聚合）
│       ├── project/                                 # Object 5: Project（Brief 用户端，Session 容器与 Workspace 迁移）
│       ├── experiment/                              # Object 6: Experiment（Assay 用户端，多臂对照与逆序 Undo）
│       ├── api/                                     # Loopback HTTP API 服务与鉴权中间件
│       └── telemetry/                               # W3C Trace 追踪与 .reassay/traces.jsonl / Langfuse 导出
├── web/                                             # 三页全屏前端客户端（Edit 阅读器 / Brief 对话框 / Assay 工作流台）
├── cmd/reassay/                                     # CLI 与轻量桌面端入口（serve / desktop / verify）
└── test/lint/                                       # 架构边界、零注释、语言规范与 FROZEN.lock 防篡改静态检查器
```
