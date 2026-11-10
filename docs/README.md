# Reassay 文档

更新 2026-11-09。**判据只写一处**：00 是定位唯一权威，01 是判据层，09 是统计口径唯一权威；其余引用，不复制规则。

## 主干

只读根级 11 份（00–09 + 本文件）。每份统一三层：**主干**（不可再减的判据）→ **实现**（代码落点与真值）→ **分支细节**（只在必要时给指针）。新增细节先写进分支文件，主干不再增长。

| 文件 | 主干 |
|---|---|
| 00-product | 可优化性定位、Registration 边界、三原则、MVP 硬指标 |
| 01-requirements | H1–H7 / X-1…X-14 / R-* |
| 02-architecture | L0–L6 分层 |
| 03-kernel | 执行核心实现与留白（旧名 kernel；现状真值，Go 侧） |
| 04-design | 装配决策 |
| 05-module-map | 模块与依赖边界 |
| 06-interface | 两个接口 |
| 07-design-map | 设计意图 |
| 08-experience | U-1…U-6 体验判据 |
| 09-eval-contract | 配对统计口径与未落地项 |
| testing/README | 怎么测 |

读序：00 → 01 → 02 → 04 → 03。

## 实现

**边界（2026-11-08）**：agent 与模型调用在外部；内核 = AB / 回测 / 历史回放 / snapshot，不代发外部请求。

2026-11-08：闭环可跑通一次——`POST /v1/replay` 做临时反事实重放（从检查点重放、最多换一句、跑完即弃、不写历史），`POST /v1/backtests` 做配对对照。**没有持久分叉树**：`fork` 指的是能重跑，不是一条可以继续写下去的分支。界面收敛为 **Assay / Edit / Brief 三个**。**统计/实验层整条已剪除**，架构只提供基础 AB 测试（09 记处置）。H5/H6 与读取鉴权是**留空 stub**（已裁决），X-14 现状相反。

| 项 | 真值 |
|---|---|
| 主干 | `go/`：26 个生产文件 10,081 行，纯标准库，`go:embed` UI，`bash go/build.sh` → 单 exe |
| 存储 | `format.json` v3 + `journal.jsonl`（`seq` + `prev` 哈希链）+ `objects/<sha256>`；diff-first，只有 seed 与 checkpoint 存全量 |
| 能力 | 20 个 manifest / 16 个可跑 impl / 9 个会改世界的原子；逆元在注册时强制声明，并以指令文本记录；`Grant.Paths` 参与判定 |
| 测试 | 41 个测试文件 11,476 行、345 个测试函数、9 个 fuzz、2 个 bench、27 个变异体；语句覆盖 90.5%，全量入口 `bash go/quality.sh` |
| 分发面 | 许可 MIT（`LICENSE`）；CI 跑 ubuntu + windows 五段；`-version` 报 HLC 链接时间与自身 sha256；无鉴权，只能绑 `127.0.0.1` |

## 分支细节

`archive/`（含 `docs/archive/`）`research/` `specs/constraint-first-agent.md` `design/` `testing/mutation-survivors.md` 是历史与过程产物，**不是判据来源、不维护、不必读**；需要时按文件名查 git 历史。根 `README.md` 是仓库入口，不是判据。

`specs/registry-capability-design.md` 是 registry 语义的**唯一权威**。  
`specs/spaces-v1.md` 是可逆空间第二批裁决的权威（PG-only DB、Network=event、Local=UI、Model=Network）。其余 specs 仍是历史候选。

`refactor/` 是**实施依据**（不是判据来源）：[`refactor/2026-11-07-agent-runtime-v1.md`](refactor/2026-11-07-agent-runtime-v1.md) 是 v0.7 的原始实施依据（2026-11-08 已把 agent runtime 收窄为外部）；数据模型 v3 与 registry 工具化仍有效，文首状态表逐条标注已落地 / 未落地。
