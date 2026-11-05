# Kernel v1：一条可运行的纵向切片

更新 2026-11-05。**这份是现状真值**，不是设计意图。

> **2026-11-05 晚起：Python 实现冻结为语义参考，`go/` 是唯一活跃主干。**
> 下面的模块表描述的是已冻结的 Python 版；Go 侧当前能力见 [ROADMAP](../ROADMAP.md)。

## 主干

`输入 → 授权 → 受控读写 → 记录 → 独立核验`。默认只操作内存；落盘与 git 是显式接入。**没有设计的地方留白，不补默认值**。

内核接缝只有两个：指令文本进，执行记录出。界面把手势编译进这条缝，不发明第二套方言。

## 实现

| 组 | 文件 | 负责 |
|---|---|---|
| L6 | `interface` `rows` `api` `server` `serve` `cli` | Gateway 装配、行的形状、路由、传输壳、只读 CLI |
| 指令/心跳 | `command` `tick` `pulse` `engine` `changes` | 指令解析（纯函数）、HLC+UUIDv7 全局拍、常驻 engine |
| 工具 | `tools/` `editing` `paths` `replay` | 13 个前缀、三种改法、目录投影、最小重放指令 |
| 权限 | `permissions` `secrets` `access` `grants` | 三类策略、机密带、令牌→subject、grant 发/撤 |
| 状态 | `state` `persist` `objects` `timeline` `tasks` | 快照、CAS、WAL、事实/动作、任务索引 |
| 闭环 | `fork` `emitter` `backtest` | 快照 fork、事件发射、换工具重跑、diff、归因 |
| 证据 | `facts` `evidence` | 哈希链、结构核验 |

2026-11-05 晚：统计/实验层与 `calls.py` 已剪除；按零调用方判据，内核已剪到头。

撤销：`commands.py` 写 forward/reverse 两张只增表，逆元在**执行时**由写工具构造；`rollback.py` 逆序重放，授权照判、被拒即停。快照不每步必存，`Gateway.open` 靠重放 forward 表回到当前。

十三个前缀：`read` / `list_dir` / `stat_path` / `stat_blob` + `write` / `edit` / `insert` / `delete_path` / `restore_path` / `move_path` / `copy_path` / `append` / `write_blob`。**执行类一个都没有**（`run_exec` 未落地）。行号统一 1-based。

## 分支细节：明确未实现（真值）

| 留白 | 现状 |
|---|---|
| H5 机密不可读 | seam 在（`secrets` + `api` 读路径 + `ReadPolicy`），默认 `SecretScope.empty()` 不命中、无配置入口；工具返回值入记录前无判定 |
| H6 内核不可改 | 五项语义各自成立，**没有一条测试**验「不存在绕过路径」，目前是纪律 |
| X-14 裁决给人 | 现状相反：冲突反馈直接回发起方，无「报错给人」通道 |
| 执行 / `edit` / `read` 分段 | 注册表只有 read/write；无 argv 执行路径；`read` 只返回全文 |
| CAS 指纹二选一 | 契约写 `expected_sha256`，内核用 `expected_blob`，语义不同源 |
| Goal / Eval / Policy 本体 | 连数据结构都没有 |
| 重算（重新推理）本体 | 只有记录-重放，不假装已实现 |
| 冻结窗 / 并发仲裁 / checkpoint 调度 / 被动监控 | 数据已在，判定与接线未做 |
| 签名与时间戳验证 / Parquet 冷归档 | 未接 |

其它留白（两层批、超时、语义冲突仲裁、OS 正向强制、pending 跨进程收敛）见历史版本。已落地的历史留白（tick 粒度索引、补偿执行）不再列为缺口。

怎么跑：`uv run python -m pytest -q`；`uv run python -m mypy`；服务 `uv run python -m reassay.kernel --state .reassay --paths docs --bootstrap-grants --open`。
