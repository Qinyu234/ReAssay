# `src/reassay/kernel/` — kernel v1

**输入 → 授权 → 受控读写 → 记录 → 独立核验。** 默认只操作内存；落盘、PostgreSQL、git 都是显式接入。

**2026-10-30：这是唯一的实现。** 上一版原型（`metronome` / `record` / `io_gate` / `types` /
`runners` / `sandbox` / `judgment`）与四个零调用方模块（`policy` / `replay` / `contracts` /
`query`）都已删，理由见 [05 §4.12–4.13](../../../docs/05-module-map.md)。

## 模块分组

| 组 | 文件 | 负责 |
|---|---|---|
| L6 / 前端 | `interface.py`、`rows.py`、`api.py`、`server.py`、`serve.py`、`tui.py`、`render.py` | `Gateway` 装配；行的形状与 `to_json`；路由；传输壳；命令行入口；最小 TUI |
| 指令与心跳 | `command.py`、`tick.py` | 指令文本（解析 / 写回，纯函数）；两次一组的心跳 |
| 状态与落盘 | `state.py`、`persist.py`、`objects.py`、`timeline.py`、`tasks.py` | 快照、CAS、WAL、事实/动作、任务/执行索引 |
| 授权与预算 | `grants.py`、`budget.py`、`actions.py` | 显式 grant（**唯一一套判定**）、报价/预留、动作三态 |
| 事实与证据 | `facts.py`、`evidence.py`、`attestation.py`、`bundle.py` | 哈希链事实、结构核验（`EvidenceRuleMissing`）、DSSE/SLSA |
| 存史与对账 | `ledger_pg.py`、`git_history.py`、`time_travel.py`、`refs.py` | PG 三本台账、commit/fork/undo、ReFS 原语 |
| 边界 | `appcontainer.py`、`monitor.py` | OS 沙箱门、RDCW/USN 被动监控 |
| CLI | `cli.py` | 只读检查 |

`__init__.py` 是公开导出面；具体语义与留白见 [docs/03-kernel.md](../../../docs/03-kernel.md)。
L6 那七个文件的分工由 `tests/test_module_boundaries.py` 钉住（`api` 不许碰 socket、
`server` 不许有 `main`、`rows` 不许认识 `Gateway`）。

## 不是

- 不是完整框架，也不是 provider 接入层；不调用模型、不启动外部进程；
- 不定义授权策略内容（谁在什么条件下发 grant 仍未定）；
- 不实现语义核验（目标是否达成）。

## 测试

`tests/test_kernel_*.py`，341 个（含 `test_module_boundaries.py` 的边界约束）；运行方式见 [tests/README.md](../../../tests/README.md)。

入口：[`src/reassay/`](../README.md) · [仓库 README](../../../README.md) · [03 kernel](../../../docs/03-kernel.md)。
