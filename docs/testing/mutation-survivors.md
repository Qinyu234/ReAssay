# Mutation 报告

**日期：** 2026-11-04
**状态：** **红**（流程如此：有存活变体就是红）

> 用户判据：**"只要有存活变体就红，agent 只是解释。"**

---

## 一、本轮跑的是什么

用户 2026-11-04：

> **"测试标准流程要使用 fuzz 和 mut，环复杂度保证所有圈覆盖。以及最好使用现代测试工具
> 而不是纯粹自己写案例。"**

2026-10-25 定了流程，但**一直没在本轮代码上真正跑起来**：

| 环节 | 之前 | 现在 |
|---|---|---|
| fuzz | 依赖装了、`test_fuzz_properties.py` **根本不存在** | 19 条属性测试 |
| 环复杂度 | 有脚本，排名里的函数全是**已删原型** | 对 `kernel/` 实测，C 级函数逐分支补用例 |
| mutation | 脚本指向 WSL，但从没跑过 | `scripts/mutate.sh` / `mutate_one.sh`，**有真实数字** |

---

## 二、实测数字（`kernel/emitter.py`）

| 轮次 | 测试文件 | 总变异体 | 杀死 | 存活 | 无测试 | 杀死率 |
|---|---|---|---|---|---|---|
| ① 原始 | `test_kernel_emitter.py` | 136 | 0 | **122** | 14 | 0% |
| ② +映射 | `+ test_kernel_emitter_mapping.py` | 346 | 270 | **62** | 14 | 78.0% |
| ③ +线格式 | `+ test_kernel_emitter_wire.py` | 346 | **296** | **50** | 0 | **85.5%** |

> ① 的总数 136 与 ②③ 的 346 不同，是因为第一次只跑了一个测试文件，
> mutmut 只生成"至少被某个测试走到"的变异体（`--no-…` 的淘汰策略）。
> ②③ 用同一组文件，数字可比。

**当前：346 变体 / 296 杀死 / 50 存活 / 0 无测试 → 红。**

存活集中在：

| 函数 | 存活 | 是什么 |
|---|---|---|
| `Emitter.from_ticks` | 37 | 把 ticks 折叠成模式事件的映射 |
| `Emitter.__post_init__` | 4 | 三条校验（序号、负增量、首条为 0） |
| `_tick_spans` | 4 | 一次心跳一行 → 一拍一个区间 |
| `_mk` | 2 | 增量换算 |
| `counts` / `compare_schedules` / `_opt_float` | 各 1 | 边缘分支 |

---

## 三、这一轮**修掉的三个真 bug**（都不是测试问题）

### 3.1 `TokenIntegrityLevel` 写成 18：**崩掉整个测试进程**

`kernel/appcontainer.py` 的 `_integrity_rid` 把信息类写成 **18**（`TokenSessionId`），
应为 **25**（`TokenIntegrityLevel`）。后果是 `Windows fatal exception: access violation`：

```text
GetTokenInformation(token, 18, …)   → 返回 4 字节的会话 id
ctypes.cast(buffer, POINTER(_TOKEN_MANDATORY_LABEL)).contents
                                    → Label.Sid 是垃圾指针
GetSidSubAuthorityCount(garbage)    → 访问违例，Python 层接不住
```

`test_kernel_appcontainer.py` 在**模块级**调 `probe()`，所以 pytest 在
**收集阶段**整个进程就死了——这台机器上 `pytest` 的每一次运行都崩。

修复：常量 25；加两道守卫（SID 判空、子权限数 ≤ 0 不减一）。
回归：`tests/test_kernel_appcontainer_regression.py`（6 条）。

### 3.2 uv 在挂载盘上**重建了 Windows 的 `.venv`**

在 `/mnt/c/...` 跑 `uv run --project .`，uv 把 Windows 的 `.venv` 删掉建成 Linux 版，
本机测试环境整个失效。修复：变异测试一律在 `~/mut-run`（WSL 原生盘）的副本里跑。

### 3.3 中断一次留下 0 字节源文件

`mutmut` 被杀时 `mutants/` 里会留下 0 字节的 `session.py`，下一轮全部 `ImportError`。
修复：脚本每次 `rm -rf mutants .mutmut-cache`。

---

## 四、fuzz 先抓到的是**我自己的生成器**

19 条属性测试第一次跑，8 条红，逐条查下来**没有一条是产品 bug**：

| 现象 | 责任 |
|---|---|
| `@a=` 空元数据值解析失败 | **生成器**（`format_command` 对空值写裸 `@a=`，那是非法文本） |
| 重复元数据键 | **生成器** |
| `seq` 不连续 / 负增量 | **生成器** |
| fork 目录名撞车 | **用例**（hypothesis 反复用同一组参数） |
| 快照链"正常路径"被拒 | **用例**（我构造的链自己就断了） |

**这不是白跑**：fuzz 的第一课是"生成器也要被审计"。

---

## 五、环复杂度：C 级函数逐分支补用例

`radon cc` 在新模块点出六个 C 级函数，最重的三个：

| 函数 | 复杂度 |
|---|---|
| `fork.restore_fork_workspace` | **14** |
| `backtest.Backtest.parent_emitter` | **14** |
| `backtest._observation_artifacts` | **13** |

补法是**一条分支一个用例**：

- `tests/test_kernel_fork_branches.py`（12 条）：空行、坏 JSON、非对象、序号跳号、
  父快照不接、对象缺失、manifest 版本/路径/base 畸形、manifest 缺失、往返。
- `tests/test_kernel_backtest_branches.py`（16 条）：`_read_jsonl`、`_observations`、
  `_observation_artifacts` 的每一类畸形输入。

**结果**：新增模块覆盖率 **86% → 90%**。

---

## 六、死掉的变异体长什么样（举例）

第一个存活变体：

```diff
-        tick = _opt_int(row.get("tick"))
+        tick = None
```

测试仍然全绿——因为**没有任何用例断言"某条动作落在了第 k 拍"**，
只数了事件类型的顺序。这正是 [README](README.md) §7.1 说的"只测流程、不测身份字段"。
`test_kernel_emitter_mapping.py` 就是为它写的。

第二个（`ScheduleDelta.to_json`，10 个存活）：

```diff
-        "parent_events": self.parent_events,
+        "XXparent_eventsXX": self.parent_events,
```

键名改了没人发现——§7.2 的 round-trip 免疫。`test_kernel_emitter_wire.py` 手写字典对键。

---

## 七、怎么继续

1. `TARGETS` 收窄到单个文件跑下一轮（`backtest.py` 是下一个目标）；
2. 每个存活变体按 [README](README.md) §4.1 写**反例搜索过程**——不判"不重要"、不改判决；
3. **判决保持红**，直到存活为 0。

---

## 八、规模事实（免得下次白跑）

整个 `kernel/` 包 **16,885 个变异体**；实测 10 分钟连一轮都跑不完，
一个文件（`emitter.py`，150 行）约 1 分钟。所以：

> **变异测试必须按文件跑，范围写进命令**（`scripts/mutate_one.sh`），
> 而且**未跑完的轮次不构成任何判决**——宁可报红并写清范围，不给假绿。

---

## 九、历史（2026-10-26，数字只留这一处）

| 原有内容 | 现在在哪 |
|---|---|
| 七轮数字 | [../archive/2026-10-26-requirements-reset/03-plan.md](../archive/2026-10-26-requirements-reset/03-plan.md) §5.1 |
| 剩下的 129 个 | 同上 §5.2 |
| 判决规则 | 同上 §1.1、[README.md](README.md) §四 |
| 四类系统性漏测 | [README.md](README.md) §七 |

```text
2026-10-26 19:50   红
  存活 129 / 1320 变体，score 90.2%，测试 457 passed
  （那是已删除的原型；本轮的实测见 §二）
```
