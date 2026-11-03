# `tests/` — 测试

**771 passed、11 skipped**（2026-11-03；11 个 skipped = 10 个 PG 测试没有 DSN + 1 个 ReFS 正向测试）。

## 怎么跑

```powershell
uv run python -m pytest
```

- 默认不访问网络，只写 pytest 临时目录；
- PostgreSQL 台账测试需要显式 DSN，否则跳过：

```powershell
$env:REASSAY_TEST_PG_DSN = "postgresql://user:pass@127.0.0.1:5432/postgres?connect_timeout=5"
uv run python -m pytest tests/test_kernel_pg.py
```

- 11 个 skipped 是条件性跳过：10 个 PG 测试（没设 `REASSAY_TEST_PG_DSN`）、1 个 ReFS 正向测试（本机没有 ReFS 卷）。AppContainer 的正向用例在本机真实运行。

## 分层

**2026-10-30 之前有 60 个测试文件；删掉原型与四个零调用方模块后只剩 30 个 `test_*.py`，
每一个都对着在跑的代码。**

| 范围 | 说明 |
|---|---|
| `test_kernel_*.py` | 唯一的实现：指令文本、心跳、契约、授权、快照、台账、git/time travel、HTTP、任务、沙箱、OS 门 |
| `test_kernel_tools.py` | **注册表目录**：十三个前缀、参数怎么读、三类权限、不是动态表、目录扫描即登记 |
| `test_kernel_inverse.py` | **逆元**：每个写工具从 `Mutation` 构造逆指令，逆指令**重新过文法**再执行，还原字节必须与原字节完全相等；改世界没写逆元 = 建表失败 |
| `test_kernel_rollback.py` | **回滚引擎 + API**：计划逆序且只读、`up_to` 撤到某条为止、`dry_run` 不动世界、被拒就停并标 `skipped`、撤回撤销 = 再回滚一次 |
| `test_kernel_commands.py` | **forward / reverse 两张表**：每次写各记一行、同 `action_id`、能落盘重开；逆指令**真的再提交一次**把世界改回去；没改世界的指令**不进表**；装不进引号串的正文改用 `write_blob` 容器 |
| `test_kernel_editing.py` | `edit` / `insert` 三种形态（纯函数）+ 经内核走授权与同拍基线 |
| `test_kernel_paths.py` | **目录投影**（纯函数）：直接孩子、根、撞车不猜、不跑出去 |
| `test_kernel_paths_tools.py` | 六个新前缀经内核：范围、授权、失败码、一次写入 |
| `test_kernel_replay.py` | **重放指令**：最小形状（纯函数）+ **真的重放一遍**（同一基线上跑 `replay.commands`，比内容） |
| `test_kernel_permissions.py` | 三类权限：读侧机密带、写/执行各有判据、不替代 grant |
| `test_kernel_access.py` | **身份**：明文只出现一次、库里只有 sha256、可重载、过期/撤销都不认、撤销是追加事件、只有 `human:` 能管；**授权文件**：发/撤都追加、重启后还在、发/撤各留一条 `AUTHORIZATION` 事实 |
| `test_kernel_approvals.py` | **待批准队列**：三个事件投影状态、过期读时算、批准/拒绝互斥且不可改判、不能自批、不能重复开单；未授权开单并回 `approval_id`、`resume` 原样执行一次、批了 A 不能跑 B、成功才消费 |
| `test_kernel_tick_clock.py` | **拍号全局（P0-4）**：同毫秒递增 `logical`、新毫秒归零、时钟回退不倒退、严重回退主动失败、重启恢复高水位、UUIDv7 词典序即时间序；老记录没有新字段仍可读 |
| `test_kernel_rebuild.py` | **重建（P0-3）**：写只进 forward、`snapshots.jsonl` 只有链头；重开即重放到当前、两张表不被改写（加载不是记录）；checkpoint 之后的写只重放尾段；改过的 forward 行 → `ReplayDivergence`；重放不问授权 |
| `test_kernel_search.py` | **检索（U-3）**：同一内容只索引一次、坐标每拍一条、重开库还在；中英文子串都命中；短查询走 `LIKE`；写成功即可搜到、**墓碑内容仍可搜**；`GET /v1/search` 的形状与参数校验 |
| `test_kernel_authority_api.py` | **授权管理 API**：`/v1/me`、模型发/撤/列令牌一律 403、发完 grant 模型真的能写、未知能力 404、空 paths 400、令牌 secret 只回一次、撤销后失效、无台账 503、冒充 subject 403 |
| `test_module_boundaries.py` | **结构约束**：AST 检查 2026-10-30 拆出来的边界（`api` 不碰 socket、`server` 没有 `main`、`rows` 不认识 `Gateway`、`command` 只依赖标准库、`panel.ts` 不 import `api.ts`） |

`conftest.py` 只放两个共享夹具（`state_dir` / `clock`）；测试构造器不隐藏判定，断言直接写。

**删掉的测试去哪了**：原型的约 4,164 行测试（`test_clock` / `test_drive_by_io` / `test_preprocess` /
`test_stale_order` / … 24 个文件）与 `test_kernel_policy` / `test_kernel_replay` /
`test_kernel_contracts` / `test_kernel_query` 一起删了——被测对象不在了。这不是"覆盖率降低"，
是**以前一半的测试行数在守一个不被复用的原型**（墓碑见 [05 §4.12–4.13](../docs/05-module-map.md)）。

入口：[仓库 README](../README.md) · [kernel](../src/reassay/kernel/README.md) · [测试方法](../docs/testing/README.md)。
