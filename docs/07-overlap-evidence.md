# 重复造轮子审计：一手证据

更新 2026-11-11。配套 [`06-overlap-audit.md`](06-overlap-audit.md)。二手单列。

## 拉取清单

langgraph `e5e37b5`、stateweave `15cbad3`、smithers `08a9ec94`、deepseek-harness `fcc0ad46`、temporal-docs `71c7599`、dsh-checkpoint-rewind `c8b5725`、dsh-turn-rewind `fa4fde6`、dsh-replay `4726896`、dsh-trajectory `98ead25`、traceview `2d1d07d`、agentfs（本地既有）。

## Temporal

`docs/encyclopedia/event-history/event-history.mdx`：**Command** ＝ Worker 发给 Service 的请求动作（调度 Activity / timer），映射为 **Event** 持久化；崩溃后用 Event History **重放 workflow 代码**重建状态、从断点续跑。定位＝恢复；副作用靠 Activity 与幂等 / exactly-once。

## LangGraph

- `libs/checkpoint/langgraph/checkpoint/base/__init__.py`：`BaseCheckpointSaver` 面 `get / get_tuple / list / put / put_writes / delete_thread / copy_thread / get_delta_channel_history`。
- `libs/checkpoint-conformance/README.md`：base 必测 `put / put_writes / get_tuple / list / delete_thread`；extended 可选 `delete_for_runs / copy_thread / prune / delta_channel_history`，未覆写即跳过。
- `tests/test_large_cases.py::test_fork_always_re_runs_nodes`：fork 必重跑节点——外部副作用会重复的直接证据。

## DSH 官方

- `.agents/notes/archived/architecture/2026-07-19-zstandard-jsonl-session-logs.md`：append-only `SessionEvent` JSONL；`.jsonl.zstd` 每 append 一帧＋checksum；fsync 提交边界、撕裂尾帧修复、metadata-only listing；replay composition 用 raw JSONL fixtures。
- `2026-08-11-trajectory-conversation-context-assembly.md`：Trajectory 是同一 Event 窗口的 **View Builder**，不设第二份历史源；Chat 与 Trajectory 共享 Assembler、各自维护 State 与 Node。
- 官网：resume / fork / search / replay 共享同一事件流。

## DSH 插件

- `c8b5725` checkpoint-rewind：三态检查点（workspace git tree SHA / session cursor `seq`+turn boundary / config）；`/rewind workspace|session|config|all`；固定顺序 guard → workspace → config → session；恢复需批准且 fail-closed；session 回滚经 `SessionStore.fork` 生成子会话，原历史不丢。
- `fa4fde6` turn-rewind：**Change Ledger** 为恢复引擎；path 级 drift 预览、选择性恢复、rescue point → restore → verify；不 commit / stash / reset / 改 Git index。
- `4726896` dsh-replay：read-only，never re-sends to model / never writes log / never spends tokens；只解析 append-only session log 渲染。官方 Trajectory 上线后定位为归档查看器。

## StateWeave

`stateweave/core/timetravel.py`：content-addressable checkpoint ＋ delta compression；`CheckpointMetadata(version, hash, agent_id, framework, parent_hash, branch, label)`。对象为 Universal Schema v1 的 `conversation_history / working_memory / goal_tree / audit_trail` 等，**不是文件字节**。

## smithers

`.git` 内 README：Flows 定义工作流；changeset 名含 `run-journal`、`replay-from-one-read`、`checkpoint-carries-commits`。工作树未完整 checkout，仅取 README 与文件名。

## AgentFS（本地既有）

`SPEC.md` v0.4：`tool_calls` 为 **insert-only 审计表**（name / parameters / result / error），无逆元无授权；`fs_whiteout` 阻断 base 穿透；overlay ＝ delta ＋ read-only base；「Version history」「File ACLs」列在 Extension Points（MAY，未实现）；快照＝`cp agent.db snapshot.db`，世界是 SQLite 虚拟 FS。

## 二手（源码不可匿名 clone）

- `BOWLUNA/dsh-zcode-rewind`：per-tool-call 检查点；指纹 diff（path → size + mtime）捕获 bash/write/edit/MCP 副作用；SHA-256 blob 去重；append-only ledger；`rewind_restore revert|asof` / `rewind_undo`；存 `$DSH_HOME/workspace-rewind/`。README 称 `tools/compare-capture.mjs` 可复核，本次无法 clone，不升一手。
- `sirilee/dsh-rewind-plugin`：同样 `Repository not found`，仅索引页可见。
