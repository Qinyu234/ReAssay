# ReAssay

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** —— 仅锁定 8 份核心设计文档。除 `[OPEN-01]`（权限绑定机制）待调研反馈外，未经用户指令不得篡改。

ReAssay 寄宿于操作系统（Host OS）之上，分为**内核态（Kernel Space）**与**用户态（User Space）**。六个核心对象配对为**三组“内核端 $\leftrightarrow$ 用户端”对偶**，对应**三个全屏页面**：

| 页面 | 内核端（Kernel End） | 用户端（User End） | 页面设计主导（Dominant Centerpiece & Reference） |
|---|---|---|---|
| **1. `Edit`** | **`File(system)`**（原子能力 + 语法注册 $\cong$ 受控脚本） | **`Workspace`**（内置 `File(system)` 底座 + 受控应用环境） | **HTML 渲染阅读器（三列布局）**：左列文件夹 + **硬关联文件**；中列 **HTML 渲染主画布** + 单文件回溯尺；右列 **Comment 批注 + 传统编译器函数静态分析与符号引用**。 |
| **2. `Brief`** | **`Tape`**（单条线性只追加因果磁带，固定 `BoundarySeq`） | **`Project`**（组织 `Session` 与 `0..N` 个可迁移 Workspace） | **以 `Session` 为主体（直接抄 Claude Code 对话框为主）**：单流沉浸式 Agent 对话框（内联折叠工具条、内联 Diff、`/compact`、`/rewind` 分离回退对话与代码、底部极简状态栏），保持对话无需频繁切换，`Session` 谱系 100% 由前端管理。 |
| **3. `Assay`** | **`Configuration`**（0 阶参数 $\rightarrow$ 1 阶投影 $\rightarrow$ `async/await` 协程） | **`Experiment`**（多臂对照评测与反事实逆序 `Undo` 回退） | **以 `Workflow` 为主导（抄经典展示方案）**：围绕 Workflow 的 **观察（Observe）**、**操作（Operate）**、**评估（Evaluate）**、**替换（Replace）** 闭环。 |

## 核心英文文档索引（1:1 对应代码模块）

- **总纲与验收**：[`docs/README.md`](docs/README.md)（架构公理与 `[OPEN-01]`） | [`ROADMAP.md`](ROADMAP.md)（模块验收与行为测试 `[B-01]`..`[B-21]`） | [`docs/FROZEN.lock`](docs/FROZEN.lock)
- **内核态模块**：[`01_kernel_base.md`](docs/modules/01_kernel_base.md) (`journal`, `access`, `secret`) | [`02_kernel_filesystem.md`](docs/modules/02_kernel_filesystem.md) (`filesystem`) | [`03_kernel_tape_config.md`](docs/modules/03_kernel_tape_config.md) (`tape`, `configuration`, `provider`)
- **用户态模块**：[`04_user_workspace_project_experiment.md`](docs/modules/04_user_workspace_project_experiment.md) (`workspace`, `project`, `experiment`) | [`05_user_web_desktop_cli.md`](docs/modules/05_user_web_desktop_cli.md) (`web`, `api`, `telemetry`, `cmd/reassay`)
