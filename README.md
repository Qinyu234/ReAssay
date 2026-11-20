# ReAssay

工作系统实验环境（G1–G4）。**真相＝append-only 链；视图＝纯派生投影**（[R01] [R05]）；权限判定见 [`docs/detail/can-op-v.md`](docs/detail/can-op-v.md)。

**规范句不在这份文档里。** 规则只有两处：[`requirements/project.md`](docs/requirements/project.md)（P 表：产物与流程）与 [`requirements/features.md`](docs/requirements/features.md)（R 表：运行时行为）。本文只描述与指向——这条本身是 [P13]。

## 唯一的尺子

**可逆性优先；在这个前提下，bash 能力还原。** 可逆性的定义只有一句：**日志等价保留了全部信息，FS 实体只是它的 cache**。所以「不可逆」只有三种：日志丢了（`vacuum`）、效应在受保护内容之外（出站、界面）、内容本就不进链（缓存与派生物）。入口的配对检查见 [R08]，逆元入链见 [R02]。

## 三层与三处指令

Event store（append-only 链）→ Projection（`V = fold(store)`）→ Command path（唯一写入口）。机制真相见 [`docs/contract.md`](docs/contract.md)。

| 面 | 归谁 |
|---|---|
| **FS** | 内核原语，受保护；内容＝`(path, bytes)`，只有 fs 相关的词 |
| **SQL** | 内核原语，受保护；`sql` 子语法 |
| **可注册指令集** | `ServiceTable` 里的适配器（语言工具链、包管理、`curl`、`start`），第一轮预先构建；能产指令、不写受保护内容（[R10]） |

## 当前主线（已落地）

桌面 Edit / Assay / Brief（Brief＝构建／运行双态，[R18]）· F06 投影 · F07 比较 · CAS `objects/` + `objects-grep` · `tool_map` · 影子增量 · F08 `admit_compiled`（不可表达＝编译失败、不写 denial）· F09 `acl`（path×操作，`root`＝全权；磁盘信任 OS，不做一致断言）· **5×2 单语言**最小工作情景 · 密文过渡 `Confidential`＋过程替换。

**A/B 仍冻结；model streaming 延后。** 单机与不含 C/C++ 是目标级范围约束（[P14] [P15]）。

## 导航（wiki index）

| 想知道 | 去哪 |
|---|---|
| 为什么做 / 目标边界 | [`docs/00-goal.md`](docs/00-goal.md) |
| 软件该做什么（规范句） | [`docs/requirements/README.md`](docs/requirements/README.md) · [`P 表`](docs/requirements/project.md) · [`R 表`](docs/requirements/features.md) |
| 做什么、按什么顺序 | [`docs/02-priority.md`](docs/02-priority.md) · [`ROADMAP.md`](ROADMAP.md)（进度） |
| 机制真相 | [`docs/contract.md`](docs/contract.md)（索引）→ `docs/detail/` 三册 |
| 具体设计（三视图） | [`docs/views.md`](docs/views.md) |
| 文档职责分工 | [`docs/README.md`](docs/README.md) |
| 决定记录（事后） | [`docs/adr/README.md`](docs/adr/README.md) |
| 现在能跑什么 / 布局 / 开发 | [`docs/detail/project-guide.md`](docs/detail/project-guide.md) |
| 反馈：spec 表单（缺陷 / 决策 / 冻结） | [`docs/detail/feedback-form.md`](docs/detail/feedback-form.md) |
| 桌面 GUI / alpha 启动 | [`desktop/README.md`](desktop/README.md) |
| 功能基线 / 测试索引 | [`docs/detail/features.md`](docs/detail/features.md) |
| 未决与缺口 | [`docs/detail/open-questions.md`](docs/detail/open-questions.md) |

## 质量门

`pwsh -File ./scripts/check.ps1`（fmt → build → 默认门）；`-Slow` / `-Full` / `-Mutants` 逐级加。CI 同一尺子，只用可复现项。门里各步的判据见 [P05] [P07] [P09]。详见 [`docs/detail/project-guide.md`](docs/detail/project-guide.md)。

MIT。
