# `tests/` — 测试

**759 个测试：748 passed、11 skipped**（2026-10-30；11 个 skipped = 10 个 PG 测试没有 DSN + 1 个 ReFS 正向测试）。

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

| 范围 | 说明 |
|---|---|
| `test_kernel_*.py` | kernel v1：指令文本、心跳、契约、授权、快照、台账、git/time travel、HTTP、任务、沙箱（341 个） |
| 其余原型测试 | `src/reassay/` 的节拍器 / I/O / 记录 / 冲突裁决 |
| `test_fuzz_properties.py` | hypothesis 属性测试，必跑 |
| `test_no_disk_in_core.py`、`test_no_discrimination.py`、`test_module_boundaries.py` | 结构约束：AST 检查，不是行为测试。最后一条钉住 2026-10-30 拆出来的边界（`api` 不碰 socket、`server` 没有 `main`、`rows` 不认识 `Gateway`、`panel.ts` 不 import `api.ts`） |
| `test_mutation_killers.py`、`test_coverage_gaps.py`、mutation | 测“测试够不够”，见 [docs/testing](../docs/testing/README.md) |

`conftest.py` 放共享夹具（工作区、假 I/O、时钟）；测试构造器不隐藏判定，断言直接写。

入口：[仓库 README](../README.md) · [kernel](../src/reassay/kernel/README.md) · [测试方法](../docs/testing/README.md)。
