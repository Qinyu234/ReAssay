# `src/reassay/kernel/` — kernel v1

**输入 → 授权 → 受控读写 → 记录 → 独立核验。** 默认只操作内存；落盘、PostgreSQL、git 都是显式接入。

**2026-10-30：这是唯一的实现。** 上一版原型（`metronome` / `record` / `io_gate` / `types` /
`runners` / `sandbox` / `judgment`）与四个零调用方模块（`policy` / `replay` / `contracts` /
`query`）都已删，理由见 [05 §4.12–4.13](../../../docs/05-module-map.md)。

> **注意同名**：删掉的 `replay.py` 是**记录-重放原型**（存 wire JSON + vcrpy 式打桩）；
> 现在的 `replay.py` 是**重放指令**（把一次改变压成最小指令）。同名，不同东西。

## 模块分组

| 组 | 文件 | 负责 |
|---|---|---|
| L6 / 前端 | `interface.py`、`rows.py`、`api.py`、`server.py`、`serve.py`、`cli.py` | `Gateway` 装配；行的形状与 `to_json`；路由；传输壳；服务入口；只读 CLI。**产品面只有网页**（`web/`） |
| 指令与心跳 | `command.py`、`tick.py`、`pulse.py`、`engine.py`、`changes.py` | 指令文本（解析 / 写回，纯函数）；两次一组的心跳；常驻 engine（谁起跳/落地）；外部变化的中央监听 |
| 工具与编辑 | `tools/`、`editing.py`、`paths.py`、`replay.py` | **注册表目录**（`fixed/` + `append/`，一个前缀一个文件，写工具自带 `inverse()`）；三种改法 + LF 归一；**目录投影**；**最小重放指令** |
| 权限 | `permissions.py`、`secrets.py`、`access.py`、`grants.py` | 读 / 写 / 执行三类各一个策略类（判据已接进 `submit`）；机密带（H5 读入口拒绝）；**令牌 → subject**；授权的发/撤/列（`GrantLog`，两个只追加文件） |
| 状态与落盘 | `state.py`、`persist.py`、`objects.py`、`timeline.py`、`tasks.py` | 快照、CAS、WAL、事实/动作、任务/执行索引 |
| 授权与预算 | `grants.py`、`budget.py`、`actions.py` | 显式 grant（**唯一一套判定**）、报价/预留、动作三态 |
| 事实与证据 | `facts.py`、`evidence.py`、`attestation.py`、`bundle.py` | 哈希链事实、结构核验（`EvidenceRuleMissing`）、DSSE/SLSA |
| 存史与对账 | `ledger_pg.py`、`git_history.py`、`time_travel.py`、`refs.py` | PG 三本台账、commit/fork/undo、ReFS 原语 |
| 边界 | `appcontainer.py`、`monitor.py` | OS 沙箱门、RDCW/USN 被动监控 |

## 十三个前缀

`tools/` **目录就是唯一的表**——加一个工具 = 加一个文件（`fixed/` 或 `append/`，
模块名即 `prefix`，导出模块级 `TOOL`）。现在十三个，都能跑：

| 读 | 写 |
|---|---|
| `read` · `list_dir` · `stat_path` · `stat_blob` | `write` · `edit` · `insert` · `delete_path` · `restore_path` · `move_path` · `copy_path` · `append` · `write_blob` |

**执行类一个都没有**（`run_exec` 连注册表都没有）。`append` 放在 `append/` 里是因为
它是**追加形态**（效果由 heartbeat 统一监听），不是因为它属于执行类——它就是写指令。
契约见 [06](../../../docs/06-interface.md) §1 的表与 §3.6 的目录语义。

**每个写工具自带 `inverse()`**：逆元在**执行时**由工具自己构造，返回一条命令文本；
注册期强制"改世界必须有逆元"，往返测试（`tests/test_kernel_inverse.py`）钉住逐字节
还原。规则见 06 §1「逆元」小节。

## 撤销：forward 与 reverse 两张表

`Kernel.submit` 成功后立刻构造逆指令，写**两张只增的表**（`commands.py`）：

| 表 | 落盘 | 一行是什么 |
|---|---|---|
| forward | `forward.jsonl` | 指令**原文** + 能力 + 目标 + 变更前后快照 |
| reverse | `reverse.jsonl` | 执行时构造的**逆指令文本**（**必有**：装不进引号串就换成 `write_blob` 容器） |

回滚 = 把 reverse 表**按写反过来的顺序**读一遍、逐条再走 `accept()`——所以逆指令
同样过范围、权限与授权。`rollback.py` 就是这件事的引擎：`GET /v1/rollback/plan`
只读地看计划，`POST /v1/rollback` 执行（`up_to` 撤到某条为止、`dry_run` 预演）；
被拒绝就停在那一步，剩下的标 `skipped`。回滚自己也是动作，所以"撤回撤销"天然可用。**快照保留但不每步必存**：`snapshot_every_write` 默认关，
`Gateway.checkpoint` 照旧可用（在没有重放重建引擎之前，`Gateway.open` 显式开了它）。

**目录不是条目**：快照里只有"路径 → blob"，`docs` 的存在是因为 `docs/a.md` 存在。
代价写在 06 §3.6.1（建不了空目录、删不掉目录、不能递归复制）。

## 行号与重放

**行号统一 1-based**：`edit p 10 12 "x"` 换第 10–12 行；`insert p 1 "x"` 让新行**成为**
第 1 行（`0` 是越界值）。这与 `read` 的 `offset` 是同一个基准——系统里只有一套行号。

**每条改世界的成功动作都带 `replay`**（06 §9）：把这次改变压成**最小指令**的一组，
加它依据的基线。四条本来就最小的（`insert` / `delete_path` / `move_path` / `copy_path`）
重放就是自己；`write` 与形态 1 的 `edit` 要走一次行级比较。
**不连续的多处改动给多条指令**，行号按执行到那一步时的内容算。

`__init__.py` 是公开导出面；具体语义与留白见 [docs/03-kernel.md](../../../docs/03-kernel.md)。
L6 那七个文件的分工由 `tests/test_module_boundaries.py` 钉住（`api` 不许碰 socket、
`server` 不许有 `main`、`rows` 不许认识 `Gateway`）。

## 不是

- 不是完整框架，也不是 provider 接入层；不调用模型、不启动外部进程；
- 不定义授权策略内容（谁在什么条件下发 grant 仍未定）；
- 不实现语义核验（目标是否达成）；
- **不实现三类权限的判据**：`permissions.py` 是占位，恒放行。默认拒绝仍在 `grants.py`。

## 测试

`tests/test_kernel_*.py`，484 个（含 `test_module_boundaries.py` 的边界约束）；运行方式见
[tests/README.md](../../../tests/README.md)。

入口：[`src/reassay/`](../README.md) · [仓库 README](../../../README.md) · [03 kernel](../../../docs/03-kernel.md)。
