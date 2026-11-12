# ADR-0016 最小 agent 与够用回溯

状态：accepted

## 背景

依据：G1（A/B First）、G2（Sufficient Reversibility）、G3、Non-goal 1 / 4 / 5 / 6；[`../12-evaluation-criteria.md`](../12-evaluation-criteria.md)；[`0015-build-or-reuse.md`](0015-build-or-reuse.md)。用户要求落地「最小 agent + 可回溯」。本切片**不新增指令种类**，只在既有指令面上挂薄环。本文件范围不做 model 环、不引入第二运行时；**不做本夹具自带 GUI**（产品 session UI / Tauri 选型见 0018 面与 [`0035`](0035-desktop-shell.md)，不属本切片复活 diff 仪表盘）。

举证：无 scripted 执行环则无法在子树上试错；无 checkpoint/restore 则 G2「恢复到适当历史再开实验」不可判定；二者都是限制入口，不是功能堆砌。

## 决定

1. **Scripted 夹具**＝`src/agent.rs`：读脚本、逐行执行既有 `Command`（`write` / `delete`）与只读 `read`；非法行与执行失败 **fail-closed 停在该步**；已成功步留在 monitor；不调用模型。产品 agent 三块见 [`0018-agent-three-blocks.md`](0018-agent-three-blocks.md)，不以本文件为产品口径。
2. **够用回溯**＝`src/checkpoint.rs`：`save` 把当前世界快照写入 `{root}.reassay/checkpoints/<name>/`；`restore` 经 `Engine::execute` 用 `write`/`delete` 把世界对齐到快照（差异入链）；对齐后可用 `trial::first_difference` 校验。不截断 jsonl、不自建第二对象库。
3. CLI：`agent <root> <script>`、`checkpoint <root> <name>`、`restore <root> <name>`。与 `trial` 组合：两臂各跑 agent → `trial` 比世界。
4. 冻结引擎（instruction/monitor/record 语义）不改；仅允许为调用面增加必要的只读访问器。

## 后果

- 好处：G1/G2 有可跑闭环；agent 可撤（删模块与 CLI 分支）；依赖面仍为零。
- 代价：无自动规划；restore 以新指令补偿而非时间旅行删史；大世界快照占盘。
- 覆盖：扩展 0015 执行线至「夹具试错 + 回溯 + trial」；不复活 STOP（diff 仪表盘 / Wails / Electron / 多语言端口）。
