# Reassay 文档

更新 2026-11-05。**判据只写一处**：00 是定位唯一权威，01 是判据层，09 是统计口径唯一权威；其余引用，不复制规则。

## 主干

只读根级 11 份（00–09 + 本文件）。每份统一三层：**主干**（不可再减的判据）→ **实现**（代码落点与真值）→ **分支细节**（只在必要时给指针）。新增细节先写进分支文件，主干不再增长。

| 文件 | 主干 |
|---|---|
| 00-product | 定位、用户、MVP 硬指标、六阶段路线 |
| 01-requirements | H1–H7 / X-1…X-14 / R-* |
| 02-architecture | L0–L6 分层 |
| 03-kernel | 内核实现与留白（现状真值） |
| 04-design | 装配决策 |
| 05-module-map | 模块与依赖边界 |
| 06-interface | 两个接口 |
| 07-design-map | 设计意图 |
| 08-experience | U-1…U-6 体验判据 |
| 09-eval-contract | 配对统计口径与未落地项 |
| testing/README | 怎么测 |

读序：00 → 01 → 02 → 04 → 03。

## 实现

2026-11-05：闭环（`fork` / `emitter` / `backtest`）已 shipped，`POST /v1/backtests` 可用；界面收敛为 **Assay / Edit / Brief 三个**，顺序与判据见 [ROADMAP.md](../ROADMAP.md)。**统计/实验层整条已剪除**，架构只提供基础 AB 测试（09 记处置）。测试收敛到 138 个契约测试 / 24s。H5/H6 与读取鉴权为**留空 stub**（已裁决）；X-14 现状相反。Python 实现、前端与测试冻结保留，不删除。

分发面：wheel 不含 `web/dist`、无 `console_scripts`、无 CI；`LICENSE` 为 MIT 2026 Qinyu234（README / pyproject 仍写「未定」，待统一）。

单 exe 验证：`go/` 是纯标准库骨架（闭环 smoke + `go:embed` UI），`bash go/build.sh` 构建；工具链在 `.tools/`（不入库）。

## 分支细节

`archive/` `research/` `specs/` `design/` `testing/mutation-survivors.md` 是历史与过程产物，**不是判据来源、不维护、不必读**；需要时按文件名查 git 历史。根 `README.md` 是仓库入口，不是判据。
