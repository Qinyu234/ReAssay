# `tests/` — 测试

**317 个测试：306 passed、11 skipped**（2026-10-30；11 个 skipped = 10 个 PG 测试没有 DSN + 1 个 ReFS 正向测试）。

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
| `test_module_boundaries.py` | **结构约束**：AST 检查 2026-10-30 拆出来的边界（`api` 不碰 socket、`server` 没有 `main`、`rows` 不认识 `Gateway`、`command` 只依赖标准库、`panel.ts` 不 import `api.ts`） |

`conftest.py` 只放两个共享夹具（`state_dir` / `clock`）；测试构造器不隐藏判定，断言直接写。

**删掉的测试去哪了**：原型的约 4,164 行测试（`test_clock` / `test_drive_by_io` / `test_preprocess` /
`test_stale_order` / … 24 个文件）与 `test_kernel_policy` / `test_kernel_replay` /
`test_kernel_contracts` / `test_kernel_query` 一起删了——被测对象不在了。这不是"覆盖率降低"，
是**以前一半的测试行数在守一个不被复用的原型**（墓碑见 [05 §4.12–4.13](../docs/05-module-map.md)）。

入口：[仓库 README](../README.md) · [kernel](../src/reassay/kernel/README.md) · [测试方法](../docs/testing/README.md)。
