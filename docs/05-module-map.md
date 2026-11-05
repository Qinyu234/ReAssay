# Reassay 模块地图

更新 2026-11-05。一份仓库、一个内核、一条产品面。

## 主干

模块按 02 的 L0–L6 摆放；**目录即注册表**（`tools/` 一个前缀一个文件）。判据：`interface` 拆 `rows`、`server` 拆 `api`/`serve`，这些边界不是审美——粘回去会让「路由能脱离传输单独测」消失。

## 实现

| 组 | 模块 |
|---|---|
| 入口 | `__main__` `serve` `server` `cli` |
| 路由/装配 | `api` `interface` `rows` |
| 闭环 | `fork` `emitter` `backtest` |
| 状态/存史 | `state` `persist` `objects` `content_ref` `git_history` `timeline` `tasks` `commands` `rollback` `replay` |
| 权限 | `grants` `permissions` `secrets` `access` `approvals` |
| 指令/心跳 | `command` `tick` `pulse` `engine` `changes` |
| 其它 | `facts` `evidence` `search` `repos` `trace` `budget` `actions` `paths` `editing` |

依赖方向（`tests/test_module_boundaries.py` 静态钉住）：`api` 不碰 socket、`server` 无 `main`、`rows` 不认识 `Gateway`、`command` 不认识 `Instruction`。`__init__.py` 只是公开导出面，**不算调用路径**——判定「零产品调用方」时必须排除它。

大文件（2026-11-05 剪枝后）：`session.py` 2296 行、`api.py` 约 1390、`interface.py` 1125、`backtest.py` 926、`state.py` 908。`session.py` 仍是首要瘦身对象。

2026-11-05 已剪：`composition` / `projector` / `appcontainer`（零产品调用路径），随后又剪掉 `calls.py`（唯一残留的孤立模块）。按此判据已无可剪。

## 分支细节

删掉的原型与模块（2026-10-30：`metronome` `record` `io_gate` `runners` `judgment` `policy` `contracts` `query`；2026-11-04：`attestation` `bundle` `ledger_pg` `time_travel` `monitor` `refs`；2026-11-05 两刀：`appcontainer` `composition` `projector` `experiments` `experiment` `variants` `modelwire`）记在 git 历史，不再维护。Mermaid 图与自检方法见历史版本。
