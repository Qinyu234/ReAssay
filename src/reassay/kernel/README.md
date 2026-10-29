# `src/reassay/kernel/` — kernel v1

**输入 → 授权 → 受控读写 → 记录 → 独立核验。** 默认只操作内存；落盘、PostgreSQL、git 都是显式接入。

## 模块分组

| 组 | 文件 | 负责 |
|---|---|---|
| L6 / 前端 | `interface.py`、`server.py`、`tui.py`、`render.py` | `Instruction` / `ViewState` / `Gateway`；本地 HTTP；最小 TUI |
| 状态与落盘 | `state.py`、`persist.py`、`objects.py`、`timeline.py`、`tasks.py` | 快照、CAS、WAL、事实/动作、任务/执行索引 |
| 授权与预算 | `grants.py`、`policy.py`、`budget.py`、`actions.py` | 显式 grant、默认拒绝、naive 判定、报价/预留、动作三态 |
| 事实与证据 | `facts.py`、`evidence.py`、`attestation.py`、`bundle.py`、`replay.py`、`contracts.py` | 哈希链事实、结构核验、DSSE/SLSA、记录-重放、Goal/Eval/Policy |
| 存史与对账 | `ledger_pg.py`、`git_history.py`、`time_travel.py`、`query.py`、`refs.py` | PG 三本台账、commit/fork/undo、DuckDB 只读、ReFS 原语 |
| 边界 | `appcontainer.py`、`monitor.py` | OS 沙箱门、RDCW/USN 被动监控 |
| CLI | `cli.py` | 只读检查 |

`__init__.py` 是公开导出面；具体语义与留白见 [docs/03-kernel.md](../../../docs/03-kernel.md)。

## 不是

- 不是完整框架，也不是 provider 接入层；不调用模型、不启动外部进程；
- 不定义授权策略内容（谁在什么条件下发 grant 仍未定）；
- 不实现语义核验（目标是否达成）。

## 测试

`tests/test_kernel_*.py`，287 个；运行方式见 [tests/README.md](../../../tests/README.md)。

入口：[`src/reassay/`](../README.md) · [仓库 README](../../../README.md) · [03 kernel](../../../docs/03-kernel.md)。
