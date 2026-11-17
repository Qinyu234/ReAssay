# ReAssay

工作系统实验环境（G1–G4）。**真相＝append-only 链；视图＝纯派生投影；权限判定见 [`docs/detail/can-op-v.md`](docs/detail/can-op-v.md)。**

## 唯一的尺子

**可逆性优先；在这个前提下，bash 能力尽量还原。** 任一操作答不出正逆配对就拒在入口，不为"像 bash"让步。可逆性的定义只有一句：**日志等价保留了全部信息，FS 实体只是它的 cache**。所以「不可逆」只有三种：日志丢了（`vacuum`）、效应在受保护内容之外（出站、界面）、内容本就不进链（缓存与派生物）。

## 三层与三处指令

Event store（append-only 链）→ Projection（`V = fold(store)`）→ Command path（唯一写入口）。机制真相见 [`docs/contract.md`](docs/contract.md)。

| 面 | 归谁 |
|---|---|
| **FS** | 内核原语，受保护；内容＝`(path, bytes)`，只有 fs 相关的词 |
| **SQL** | 内核原语，受保护；`sql` 子语法 |
| **可注册指令集** | `ServiceTable` 里的适配器（语言工具链、包管理、`curl`、`start`），第一轮预先构建；能产指令、不写受保护内容 |

## 当前主线（已落地）

桌面 Edit / Assay / Brief（Brief＝构建／运行双态）· F06 投影 · F07 比较 · CAS `objects/` + `objects-grep` · `tool_map` · 影子增量 · F08 `admit_compiled`（不可表达＝编译失败、不写 denial）· F09 `acl`（path×操作，`root`＝全权；磁盘信任 OS，不做一致断言）· **5×2 单语言**最小工作情景 · 密文过渡 `Confidential`＋过程替换。

**A/B 仍冻结；model streaming 延后。**

## 导航（wiki index）

| 想知道 | 去哪 |
|---|---|
| 为什么做 / 目标边界 | [`docs/00-goal.md`](docs/00-goal.md) |
| 做什么、按什么顺序 | [`docs/02-priority.md`](docs/02-priority.md) · [`ROADMAP.md`](ROADMAP.md)（进度） |
| 机制真相 | [`docs/contract.md`](docs/contract.md)（索引）→ `docs/detail/` 三册 |
| 具体设计（三视图） | [`docs/views.md`](docs/views.md) |
| 文档职责分工 | [`docs/README.md`](docs/README.md) |
| 决定记录（事后） | [`docs/adr/README.md`](docs/adr/README.md) |
| 现在能跑什么 / 布局 / 开发 | [`docs/detail/project-guide.md`](docs/detail/project-guide.md) |
| 桌面 GUI | [`desktop/README.md`](desktop/README.md) |
| 功能基线 / 测试索引 | [`docs/detail/features.md`](docs/detail/features.md) |
| 未决与缺口 | [`docs/detail/open-questions.md`](docs/detail/open-questions.md) |

## 质量门

`pwsh -File ./scripts/check.ps1`（fmt → build → 默认门，约 15 秒）；`-Slow` / `-Full` / `-Mutants` 逐级加。CI 同一尺子，只用可复现项。详见 [`docs/detail/project-guide.md`](docs/detail/project-guide.md)。

MIT。
