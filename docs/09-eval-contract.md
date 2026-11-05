# 评估与统计契约（抄谁的、抄什么）

**更新：** 2026-11-05

> **这份文件是"评估口径"的唯一权威。** 它与 [00-product.md](00-product.md) §0 配套：
> §0 说**我们的架构是 CIEL 的 checkpointed paired intervention**；这份说
> **那条配对之后，数字该怎么算、什么时候不许算**。
>
> 人类 2026-11-05：「**这种微服务架构，或者说什么，基本都是有人做过的，所以抄代码
> 然后按照我的思路改就好了。**」所以下面每一条都写明**出处**与**照抄什么**。
> 自造统计口径是禁止的——统计是那种"看起来对但满盘皆错"的东西。

---

## 0. 一条判据，四条纪律

CIEL 里的核心量是配对效应 $\widetilde\Gamma^{\text{pair}}$ 与它的可靠性权重
$w_{t,\omega}$。**下面的引用实现都在解同一个问题**：两条臂的差异什么时候算数。

四条纪律，任何一条不满足就**不许报 PASS**：

| # | 纪律 | 违反时的表现 |
|---|---|---|
| 1 | **配对真的成对**（同 checkpoint、同任务） | 差异里混进了别的东西 |
| 2 | **世界逐字节冻结**才能声称因果读数 | 只能说"描述性对比" |
| 3 | **功效不足就说功效不足** | 拿噪声当结论 |
| 4 | **不显著的差异不许当结论** | 看到想看的就宣布赢 |

---

## 1. `abproof`：三态门控 + seed-blocked pairing + executor 即实验臂

**出处**：offline A/B change-validation harness。

### 1.1 三态门控（**最重要，直接抄**）

```text
PASS          —— 对得起这个结论
UNDERPOWERED  —— 样本不够，说不清对错
ERROR         —— 实验本身坏了（中止、异常）
```

**不许借用**：功效不足时**不能**返回 PASS；被中止的实验必须以 `error` 暴露，
而不是安静地落进"没问题"。理由是人类原话那一层意思：**消费者不能信任一个
无效结论**——把 `UNDERPOWERED` 写成 `PASS` 是**主动制造**假结论。

> 这条与 [00-product.md](00-product.md) §4 第 2 条（可信度）是同一件事：
> **宁可说"复现不了"，不要给一个看起来干净的假结果。**

落到本仓库：`experiments` 的每条配对要给一个 `Gate` 三态，而不是一句
`diverged: true/false`。

### 1.2 seed-blocked pairing（配对键设计）

配对**按 seed 阻断**：同一个 task 下的两次运行必须可比。对应 CIEL 的
**Assumption A.2（state-sufficient paired replay）**。

落到本仓库：配对键 = `(checkpoint, task_id, seed)`。
**seed 不同的两条运行不是一对**——它们可以比分布，但不能做配对差。

### 1.3 executor 即实验臂

同**一个** executor 跑两次：baseline 与 treatment。**不是两个 executor**。

> 这是一句很硬的约束：如果基线走一套代码、变体走另一套，差异就不再是
> "换了一个实现"，而是"换了一套系统"。本仓库的 `variants` 正是这个形状——
> 拿该能力**当前**的实现，只叠一处改动。

### 1.4 功效来自更大的 battery，不是单节点重复

**node（= 本仓库的 task）是重复单位**；功效靠扩大 task 数量，不靠在单个
task 上重复跑很多次。单 task 重复只能估**该 task 内**的抖动（那是 $w$ 的
一部分），不能替代样本量。

---

## 2. `agentic-trader`：paired bootstrap + cluster bootstrap + FDR

**出处**：该仓库的统计层。**API 签名照抄**，因为签名本身就编码了正确的口径。

### 2.1 `paired(baseline, metric, cluster=True)`

- 按**配对**保留 task；
- **重复运行先取均值再进入配对**（同一 task 内多次 run 不能当成多个独立样本）；
- `cluster=True` 时按簇（本仓库：`task`）做**两阶段 cluster bootstrap**；
- **组数不足 5 时自动降级为普通 bootstrap，并声明 `scheme`**。

> 「声明 `scheme`」这一条值得单独记住：降级是允许的，**悄悄降级不允许**。
> 读结果的人必须知道这个区间是按哪种重采样算出来的。

### 2.2 `paired_table`

对每个 period 和 baseline 输出：

| 列 | 含义 |
|---|---|
| `n` | 配对数 |
| `mean_difference` | 配对差的均值 |
| `interval` | 95% 区间 |
| `p` | 双侧 p |
| `wins` | 变体赢了几次 |
| `scheme` | 用的是哪一种重采样 |

外加 **Benjamini–Hochberg FDR 校正**——同时看多个指标/多个变体时，
不做多重比较校正就是在刷假阳性。

### 2.3 `TRIALS` 注册表

记录每个 trial 的 `overrides` 与它的记录值；`reproducible_trials()` 只返回
**当前配置下可复跑**的那些。

落到本仓库：这正是"实验注册表"该有的形状——**配置变了，旧 trial 就不该
被当成同一条证据**。

---

## 3. `calor` 的 `m5-analyze`：任务即簇的措辞

**出处**：`m5-analyze` 明确写 **cluster bootstrap over pairs, runs nested
within pairs**。

> 这句就是"**task 是簇，同 task 内多个 run 相关**"的精确表述，直接作为
> 本仓库统计契约的措辞引用，不再自己发明说法。

---

## 4. `vincio` 的 `SwapGate`：只换一个变量 + 行为 diff + 最差 slice + flake 隔离

**出处**：model/tool swap 回归门。

它做的事：replay golden traces → 跑 eval + cost + latency + **带统计显著性的
行为 diff** → 输出 PASS/FAIL → 按 per-metric 报**最差退化 slice** → 带
**flake quarantine**。

**它的 model-swap regression 只换 model，其他全部冻结。**

| SwapGate 的词 | 本仓库的落点 |
|---|---|
| golden trace | 父线 `forward.jsonl` / 事实链 |
| swap 对象 | `variants` 的变体（`treatment_binding`） |
| 行为 diff | `diverged` + `diff_detail` |
| 最差 regressed slice | 按 task / 路径聚合的最差退化 |
| flake quarantine | **不可复现检测**：抖动超标的配对要被打上"隔离"标记，不参与结论 |

**"只换一个变量"是这套东西成立的前提**，不是风格偏好。

---

## 5. `flux` 的 D-176：world-pinned 与 `do(·)`

**出处**：D-176 写得很干净——

> re-run a recorded session under **exactly one changed variable**
> (model / prompt / substituted tool output)，其余 world **byte-frozen**，
> 结果 `run_diff` 是 **pure causal readout**。

**这条是本仓库 `scenario_completeness` 的定义依据**：

```text
world byte-frozen  ⇒  scenario_completeness = full   ⇒ 允许声称"因果读数"
否则               ⇒ 降级为"描述性对比（descriptive）"
```

**只在 world 逐字节冻结时才允许说"这是因果读数"。** 否则那句结论就是吹的。

### 5.1 与 `Causal Agent Replay` 的分工

它用 **`do(·)` 干预单步、下游重新决策**，不是静态回放打分。

> 这正好对上本仓库的 **replay / fork-explore 分离**：
> **replay 只播报**（不许改、不许重取），**fork-explore 才是 `do(·)`**。
> 两者混用会让"我当时到底做了什么"和"换个做法会怎样"这两个问题都答错。

---

## 6. Backfill：没有现成的，自己实现但要借两个想法

**现状**：没有找到与本项目"缺哪次跑哪次"完全对应的 agent 实验 backfill 框架。
最接近的是 **Polyaxon 的 date-range matrix for missed periods**，以及一般性的
"backfill missed days"调度模式。

**所以这块自己实现，但组合两个已有的想法**：

1. **CIEL 的"预先固定纳入标准"**：补齐清单**先生成、先锁定**，再开始跑。
   跑完再改清单，等于挑数据。
2. **`abproof` 的 `UNDERPOWERED`**：补齐之后如果配对样本量仍然不够，
   报 `UNDERPOWERED`，**不给 PASS**。

---

## 7. 这些纪律在代码里的形状

```text
配对键           (checkpoint, task_id, seed)          —— abproof 的 seed-blocked
一条配对         factual + intervention + w            —— CIEL §0
重采样           paired(cluster=True) + scheme 声明    —— agentic-trader
多重比较         Benjamini–Hochberg                    —— agentic-trader
可复跑判定       scenario_completeness = full/desc     —— flux D-176
抖动             flake quarantine                      —— vincio SwapGate
门控              PASS / UNDERPOWERED / ERROR          —— abproof
```

### 7.1 哪些已经落地（2026-11-05）

| 纪律 | 状态 | 代码 |
|---|---|---|
| 三态门控 `PASS`/`UNDERPOWERED`/`ERROR` | **已落地** | `experiments.Gate` / `_gate_of` / `gate()` |
| FDR 校正 | **已落地**（BH，跨配对 × 指标） | `experiments._benjamini_hochberg` |
| 双侧 p（配对 t） | **已落地** | `experiments._two_sided_p` |
| 配对真的成对 | **已落地** | `Pair.checkpoint` 写进记录；`k` 不等直接报错 |
| 抖动 → $w$ 掉下去 | **已落地** | `_reliability` |
| 只换一个变量 | **已落地** | `variants`：拿当前实现叠一处改动 |
| replay 与 `do(·)` 分离 | **已落地** | `backtest.Mode.REPLAY/EXPLORE` |
| **seed-blocked 配对键** | **未落地** | 现在按 `index` 配对；`seed` 还没有进模型 |
| **cluster bootstrap + scheme 降级** | **未落地** | 现在用解析式 t 区间（`_mean_interval`），没有重采样 |
| **`scenario_completeness` 声明** | **未落地** | 没有"world 是否逐字节冻结"这个显式字段 |
| **flake quarantine** | **部分** | `Reproducibility` 判同异，但没有"隔离这条配对、不许进结论"的独立状态 |
| **backfill 清单锁定** | **未落地** | — |

> **这份表要跟代码一起改。** 把"目标"写成"已落地"是这份文件最该避免的
> 错误——上面每一行"未落地"都是真的没写。
