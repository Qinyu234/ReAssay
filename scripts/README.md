# `scripts/` — 测试工具

**用户 2026-10-25**：**"mutmut，survival agent 裁决，默认是报错。"**

**用户 2026-11-04**：**"测试标准流程要使用 fuzz 和 mut，环复杂度保证所有圈覆盖。
以及最好使用成熟测试工具而不是纯粹自己写案例。"**

"用成熟工具"在这条上是一条**减法**：原来这里有 14 个自制脚本，现在只剩 4 个——
能交给现成工具的一律交出去（`dead_code.py` → **vulture**，`mutation_scope.py` → **radon**，
`survivors.py` 家族 → **`mutmut results --all true`**）。

2026-11-05 又加了两个，它们**不是**上面那些的替代品，而是补 mutmut 缺的两步
（理由写在各自文件头，这里只列）：

| 脚本 | 补的是哪一步 |
|---|---|
| [`mutant-diff.py`](mutant-diff.py) | `mutmut show` 一次只给一个变异体，152 条看下来人眼会瞎，也看不出"同一个缺陷被反复生成"。按**改了什么**归组之后，真实问题通常只有十来个 |
| [`kill-check.py`](kill-check.py) | 补完测试直接重跑一轮要十几分钟，而且分不清"这条用例没用"和"那类变异体等价"。它把存活变异体逐个重新打到源码上、跑指定用例、看是否变红 |

## 文件

| 脚本 | 做什么 | 为什么还需要自己写 |
|---|---|---|
| [`test.cmd`](test.cmd) | Windows 入口：`pytest` / `dead` / `cc` / `cov` / `mut` | 只是转发；判定全在工具里 |
| [`mutate.sh`](mutate.sh) | 在 WSL 里跑 mutmut（整包） | **必须**：mutmut 拒绝原生 Windows，且要先把项目复制到 WSL 原生盘（否则 uv 会重建 Windows 的 `.venv`） |
| [`mutate_one.sh`](mutate_one.sh) | 同上，但**只变异一个文件** | 同上；整包 16,885 个变异体跑不完，**按文件跑才有结论** |
| [`mutate_all.sh`](mutate_all.sh) | **整包**变异（每个文件都变异） | 回答"整体还有多少存货"。不带 `only_mutate`；分量大，跑不完**不算结论** |
| [`mutation-summary.sh`](mutation-summary.sh) | 汇总 mutmut 结果 | `mutmut results` **默认不列被杀死项**；不汇总会把"总数变少"误读成"变异体变少" |
| [`mutant-diff.py`](mutant-diff.py) | 存活清单**按 diff 归组** | 归组要读 `mutants/` 里每个变异体的 diff，`mutmut` 没有这个视图 |
| [`kill-check.py`](kill-check.py) | 存活变异体**逐个重放**，看新用例是否变红 | mutmut 只给"这一轮的全量结果"，给不了"这几条用例杀不杀得死这几个" |

### 这两个脚本都是被真实的坑逼出来的

`mutate_one.sh` 曾经把 `source_paths` 写成单个文件，于是 `mutants/` 里没有兄弟模块，
**724 个变异体全部在收集阶段导入失败**，汇总打出"killed 0 / survived 0 / total 724"——
一个自相矛盾的数字被当成结论。现在脚本有两道闸：工作目录不像目录就拒跑；
总数非零而状态全零就 `exit 3` 报"没跑成"，不输出百分比。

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
