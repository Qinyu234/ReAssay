# ROADMAP

更新 2026-11-14。**功能排序见 [`docs/02-priority.md`](docs/02-priority.md)**；本文只记进度。

## 当前

**T0 体感对齐**——剩余：非 `echo` 重定向、管道 `\|`、非 `echo` 动词的引号语义（见 02-priority）。

## 已完成（历史）

P1–P10 · Penguin 调研 · D1–D4 桌面与三脸 UI（2026-11-13 整层删除，恢复见 git `40ea10b`）· `src/agent.rs` 三动词夹具（已归并到 `machine`）。

## 冻结

`model` 边车 · `pricing`/`greedy` · SQL 子集 · Euler6/account/session_ops · 渲染层（0038 已删，out of scope）。

## 质量

`powershell -File ./scripts/quality.ps1`（本机 `TEMP` 对子进程不可写：跑测试前把 `TEMP`/`TMP` 指到仓内目录，否则全部伪红）。
