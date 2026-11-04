# `scripts/` — 测试工具

**用户 2026-10-25**：**"mutmut，survival agent 裁决，默认是报错。"**

**用户 2026-11-04**：**"测试标准流程要使用 fuzz 和 mut，环复杂度保证所有圈覆盖。
以及最好使用成熟测试工具而不是纯粹自己写案例。"**

"用成熟工具"在这条上是一条**减法**：原来这里有 14 个自制脚本，现在只剩 4 个——
能交给现成工具的一律交出去（`dead_code.py` → **vulture**，`mutation_scope.py` → **radon**，
`survivors.py` 家族 → **`mutmut results --all true`**）。

## 文件

| 脚本 | 做什么 | 为什么还需要自己写 |
|---|---|---|
| [`test.cmd`](test.cmd) | Windows 入口：`pytest` / `dead` / `cc` / `cov` / `mut` | 只是转发；判定全在工具里 |
| [`mutate.sh`](mutate.sh) | 在 WSL 里跑 mutmut（整包） | **必须**：mutmut 拒绝原生 Windows，且要先把项目复制到 WSL 原生盘（否则 uv 会重建 Windows 的 `.venv`） |
| [`mutate_one.sh`](mutate_one.sh) | 同上，但**只变异一个文件** | 同上；整包 16,885 个变异体跑不完，**按文件跑才有结论** |
| [`mutation-summary.sh`](mutation-summary.sh) | 汇总 mutmut 结果 | `mutmut results` **默认不列被杀死项**；不汇总会把"总数变少"误读成"变异体变少" |

## 什么时候用什么工具

| 问题 | 工具 | 命令 |
|---|---|---|
| 测试过不过 | **pytest** | `scripts\test.cmd` |
| 输入空间里有没有崩不变量 | **hypothesis** | 同上（`@given` 就在 pytest 里跑） |
| 有没有死代码 | **vulture** | `scripts\test.cmd dead` |
| 哪些函数分支多 | **radon** | `scripts\test.cmd cc` |
| 哪些行没被执行 | **pytest-cov** | `scripts\test.cmd cov` |
| **测试能不能发现代码被改坏** | **mutmut** | `scripts\test.cmd mut` |

## 判决

> **有存活变体就红，agent 只是解释。**

方法与实测数字见 [docs/testing/README.md](../docs/testing/README.md)。

入口：[仓库 README](../README.md) · [tests/](../tests/README.md)。
