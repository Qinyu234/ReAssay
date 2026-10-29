# `tests/` — 测试

**698 个测试：696 passed、2 skipped**（2026-10-29，带 PostgreSQL 真库）。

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

- `2 skipped` 是本机条件：ReFS 正向测试（没有 ReFS 卷）、AppContainer 拒绝路径（在可用机器上显式 skip）。

## 分层

| 范围 | 说明 |
|---|---|
| `test_kernel_*.py` | kernel v1：契约、授权、快照、台账、git/time travel、HTTP、任务、沙箱（287 个） |
| 其余原型测试 | `src/reassay/` 的节拍器 / I/O / 记录 / 冲突裁决（411 个） |
| `test_fuzz_properties.py` | hypothesis 属性测试，必跑 |
| `test_no_disk_in_core.py`、`test_no_discrimination.py` | 结构约束：AST 检查，不是行为测试 |
| `test_mutation_killers.py`、`test_coverage_gaps.py`、mutation | 测“测试够不够”，见 [docs/testing](../docs/testing/README.md) |

`conftest.py` 放共享夹具（工作区、假 I/O、时钟）；测试构造器不隐藏判定，断言直接写。

入口：[仓库 README](../README.md) · [kernel](../src/reassay/kernel/README.md) · [测试方法](../docs/testing/README.md)。
