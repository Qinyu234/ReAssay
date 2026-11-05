# 测试方法：fuzz + 环形复杂度 + mutation

更新 2026-11-05。

## 主干

四类工具回答四个不同问题，**不能互相替代**：单测验「这条路径对不对」；fuzz / 属性测试验「不变量在任意输入下还成立吗」；环形复杂度只作排序辅助、不是判决；变异测试验「测试能不能抓到被改坏的代码」。

判决规则：变异存活不等于代码错，但**「失败被读成成功」是硬闸门**——mutmut 收集阶段任何失败都会让整轮作废。

## 实现

```powershell
uv sync
uv run python -m pytest -q
uv run python -m mypy
uv run python -m radon cc src -s -a
wsl -d Ubuntu-24.04 -- bash scripts/mutate.sh   # mutmut 不接受原生 Windows
```

前端：`cd web && npm run typecheck && npm run build`（tsconfig strict）。

现状（2026-11-05 剪枝后）：`tests/` 10 文件 / **138 个契约测试**；`src/reassay/kernel` 约 17.8k 行；mypy strict 无错；前端零测试、无 CI。保留的是逆元往返、模块边界、授权三判据、闭环、属性测试（hypothesis `max_examples=10`）、机密带、内容寻址、双表与回滚。

2026-11-05 本地全量：`1265 passed / 6 failed / 1 skipped / 1 error`（6m08s）。7 个失败全部落在 Python 子进程启动 git 的 `WinError 5`——是会话沙箱限制（bash 里 git 2.55 正常），非代码回归；但测试只查 `shutil.which("git")`、不查能否启动，失败信息会误导，应改成实际启动一次探测。

## 分支细节

四类系统性漏测、fuzz / 复杂度放在哪、证据强度分级、mutmut 沙箱环境陷阱（WSL 下 uv 会重建 Windows `.venv`）见历史版本（git）。脚本：`scripts/mutate_all.sh`、`mutation-summary.sh`、`mutant-diff.py`。
