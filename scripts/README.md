# `scripts/` — 测试工具

**不是产品代码。** 这里是半自动测试流程的脚本：fuzz → 环复杂度 → mutation。

## 文件

| 文件 | 作用 |
|---|---|
| `test.cmd` | Windows 入口：不带参数跑 pytest + fuzz；`test.cmd mut` 转发到 WSL 跑全流程 |
| `run_mutation.sh` | 三步流程本体：fuzz / radon / mutmut；**必须 WSL/Linux**（mutmut 3.x 不支持原生 Windows） |
| `mutation_scope.py` | 按环复杂度列出优先看的函数 |
| `mutation_report.py` | 汇总 mutmut 结果 |
| `survivors.py` / `dump_survivors.py` | 导出/查看存活变体 |
| `show_survivors.sh` / `show_all_survivors.sh` / `show_mutant.sh` | 查看具体存活变体的辅助命令 |

## 怎么跑

```powershell
scripts\test.cmd          # pytest + fuzz
scripts\test.cmd mut      # 全流程（WSL）
```

```bash
# WSL / Linux
bash scripts/run_mutation.sh
```

判定仍是：**存活变体 = 0，否则红**。方法和阈值见 [docs/testing/README.md](../docs/testing/README.md)。

入口：[仓库 README](../README.md) · [tests/](../tests/README.md)。
