# ROADMAP

更新 2026-11-11。执行顺序与 gate 状态唯一入口。目标见 [`docs/00-goal.md`](docs/00-goal.md)，术语与 gate 见 [`docs/01-prd.md`](docs/01-prd.md)，决定见 [`docs/adr/0015-build-or-reuse.md`](docs/adr/0015-build-or-reuse.md)。

## 当前目标

工作系统实验环境：A/B 优先、够用可逆、最小核心、受控复用（G1–G4）。唯一口径见 [`docs/00-goal.md`](docs/00-goal.md)；评价标准见 [`docs/12-evaluation-criteria.md`](docs/12-evaluation-criteria.md)。

## 三个 gate（硬门槛）

| gate | 输出物 |
|---|---|
| 需求评审 | 验收标准、优先级、排期结论 |
| 设计评审 | 方案、风险、ADR |
| 交付评审 | 测试结论、Bug 清单、回滚方案 |

未通过不得进入下一阶段；设计评审无 ADR 视为方案未记录。排期只写顺序与依赖，不写估时。

## 执行顺序

1. 需求评审：目标、First Principles 与评价标准已确立（00 / 01 / 12）。
2. 设计评审：ADR-0015 定 build / reuse；ADR-0014 为两臂比较切片。
3. 实现：只在两臂比较线上继续；现有 12 指令引擎停止演进。
4. 交付评审：验收结论、Bug 清单与回滚方案写回本文。

## 边界

不新建归档；旧内容只从 git 历史查。保持 `Cargo.toml` 零依赖。**删除优先**：不论代码还是文件，处理时默认删除而非保留或改造；删除前先有可恢复快照（当前 `270c9df`）。没实现的东西不写成已完成。
