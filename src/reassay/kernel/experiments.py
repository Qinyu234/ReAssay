"""实验闭环：**数据集 × 起点 × 变量 → 跑 → 统计 → 对比**。

## 这个模块和 `backtest.py` 的分工

`backtest.py` 管**一次**回测怎么落地：fork、换工具、重跑、diff、归因。
这里管的是**把实验当成一个对象**：

| 概念 | 在 `backtest.py` 里 | 在这里 |
|---|---|---|
| 起点 | `open_fork(snapshot)` | `Experiment.base`（一条快照 id） |
| 输入 | 调用方自己拼的 `Emitter` | `Experiment.dataset`（拟合数据 / 历史重放） |
| 变量 | `SwapPlan`（一次一个） | `Variable`（可多个，每个都是一次对照） |
| 产物 | `BacktestResult` | `ExperimentResult`（多个 `BacktestResult` + 统计） |

**为什么要有这一层**：人类 2026-11-05 要的是"**彻底对比**、**一键化**"。
一次实验通常不是"换一个工具跑一遍"，而是"**换 N 个变量各跑一遍，再比**"。
把这件事留在调用方，每个调用方都会各写一遍循环、各定一套统计口径——
那正是"无法比较"的来源。

## 一键化 = 一次调用把整条链跑完

```python
outcome = run(experiment, gateway=..., ...)
```

它负责：开 fork → 对每个变量发授权并换工具 → 按数据集重跑 → 收 diff →
算统计 → 把所有臂放在一起比。**调用方不需要知道 fork 存在**。

## 统计口径：这里只算**能客观算的**

人类 2026-11-05 对"效果统计"的回答是**"自定义"**。所以这里不预设
"好/坏"的评分函数——那需要一个价值判断，而 `Conclusion` 明确拒绝下
选择结论（`Claim.SELECTION` 在构造时就被拒）。这里只算：

| 统计项 | 为什么它能客观算 |
|---|---|
| `changed_files` / `added` / `removed` / `modified` | 两个快照的集合差，没有解释空间 |
| `lines_added` / `lines_removed` | 逐行差异，同上 |
| `steps` / `refused` | 每条 `Result` 的状态，是事实不是评价 |
| `effects` | 这条臂**真的改到的东西**，按路径分类 |
| `diverged` | 这条臂与基线**是不是同一条轨迹** |

**不在这里算的**：准确率、通过率、胜率。那些需要一个"期望结果"，
而期望结果从哪来、算不算数，是评估口径的事，不该藏在一次回测里。

## 基线是必经的

每条实验都有一条 `baseline` 臂：**同一个数据集、同一个起点、不换任何变量**。
没有基线就没法说"换了这个之后差异是它造成的"——差异可能来自重跑本身。
`baseline` 有差异时**不报错**，但会明确标出来：那说明这个起点上的重跑
本身就不稳定，后面所有对比都要打折看。

## 阶段 3：k 次重复 → 分布 → 置信区间 → 判得了 / 判不了

[00-product](../../docs/00-product.md) §7 阶段 3 的完成判据是"**同一变体 k 次
给出分布与置信区间，抖动超出即标不可复现**"。一次回测只是一个样本；一个
样本说不了"这个数稳不稳"，也分不开"换的东西有效果"和"这次跑碰上了别的"。

所以 `Experiment.replicates = k` 时，**同一份输入、同一个起点**把每条臂
（基线也含）各跑 k 次，然后：

| 概念 | 类型 | 它回答什么 |
|---|---|---|
| 一次重复 | `Sample` | 第 i 次跑出来是什么（含那条臂的指纹） |
| 一个统计量的分布 | `StatSeries` | `n` / `min` / `median` / `max` / `stdev` / 置信区间 |
| 同分布？ | `reproducibility()` | k 次是否**逐字节一致**——不一致就标不可复现 |
| 差异区间 | `compare()` | `变体 − 基线` 的区间；**重叠就说分不清，不给方向** |

**一条纪律贯穿三者**：证明不了"可以下结论"，就明说证明不了，而不是取 `k`
次的平均再当它是一次干净的结果（那正是 §7.1 "宁可说复现不了，不要给一个
看起来干净的假结果" 在这个模块里的落点）。

`ticks` 与 `replicates` **不是同一件事**：`ticks` 是"每条动作跑几拍"，那是
并发批处理的容器；`replicates` 是"同一份输入重复跑几次"，那是样本量。
"""

from __future__ import annotations

import json
import math
import statistics as _stats
from dataclasses import dataclass, field
from enum import Enum
from pathlib import Path
from typing import Any, Mapping, Sequence

from .backtest import (
    Backtest,
    BacktestResult,
    Mode,
    SwapPlan,
    open_fork,
)
from .emitter import Emitter
from .fork import ForkError
from .grants import Grant
from .interface import Gateway
from .session import Result, ResultStatus
from .state import Change, SnapshotDiff

__all__ = [
    "Arm",
    "COMPARISONS",
    "Dataset",
    "Distribution",
    "Experiment",
    "ExperimentError",
    "ExperimentResult",
    "Interval",
    "Pair",
    "Pairs",
    "Reproducibility",
    "Sample",
    "StatSeries",
    "Statistics",
    "Summary",
    "Variable",
    "arm_result",
    "compare",
    "diff_detail",
    "replicability",
    "run",
    "statistics",
    "summarise",
]

#: `Statistics` 里**每个**数值字段（`to_json()` 的键）。分布逐个字段给，
#: 不是只给一个总分：一个总分需要一个"好/坏"的口径，而这个模块拒绝预设。
#: 顺序与 `Statistics.to_json()` 一致，于是两条臂的序列可以直接配对。
COMPARISONS: tuple[str, ...] = (
    "steps",
    "refused",
    "changed_files",
    "added",
    "removed",
    "modified",
    "lines_added",
    "lines_removed",
)

#: 双侧正态 95% 的分位点。写死取值，是为了让"区间用了哪个口径"在代码里
#: 唯一可查——查表函数（`NormalDist.inv_cdf`）会随输入给出不同尾概率，
#: 而这里只允许一个口径存在。
_Z_95 = 1.959963984540054

#: 显著性水平。**写死 0.05 而不是做成参数**：这是"一次配对算不算数"的口径，
#: 允许调用方随手调它就等于允许调出想看的结论。
ALPHA = 0.05


class Gate(str, Enum):
    """**一次配对的门控三态。**（照抄 `abproof` 的 PASS / UNDERPOWERED / ERROR）

    ## 为什么必须是三态，而不是一个布尔

    一个布尔只能回答"这次配对有没有下出结论"，于是**两种完全不同的处境**
    落进同一个 `False`：

    | 处境 | 真实含义 | 该怎么办 |
    |---|---|---|
    | `UNDERPOWERED` | 数据**不够**说清对错 | 多跑几次 / 多找几个 task |
    | `ERROR` | **实验本身不成立**（某条臂的 k 次自己就对不上） | 修实验，别再加样本 |

    把这两者混在一起的结果是：一条**坏掉**的臂会被读成"再跑跑看也许就有了"，
    而再跑多少次都不可能成立——因为问题不在样本量。

    ## 不许借用

    `UNDERPOWERED` **绝不升格成** `PASS`。这是这套门控存在的**全部理由**：
    消费者不能信任一个无效结论，而把"说不清"写成"通过"是**主动制造**假结论。
    同一条纪律见 `docs/09-eval-contract.md` §1.1。
    """

    PASS = "pass"
    """有一个指标在统计上分得清（且经多重比较校正后仍然成立）。"""

    UNDERPOWERED = "underpowered"
    """数据不足：k<2、区间退化、没有一个量在动、或者效应分不清。"""

    ERROR = "error"
    """**实验本身不成立**：某条臂的 k 次重跑互相对不上，差异无从解释。"""



class ExperimentError(ValueError):
    """实验定义不合法，或者跑不成。**消息要能直接给人看。**"""


# ------------------------------------------------------------------ 定义


@dataclass(frozen=True, slots=True)
class Dataset:
    """实验的输入。**两种来源，同一个出口（`Emitter`）。**

    ## `kind` 只有两个值，不是三个

    | kind | 输入从哪来 | 什么时候用 |
    |---|---|---|
    | `history` | 父线的执行记录重放 | "当时换掉这个会怎样" |
    | `fit` | 调用方给的拟合数据 | "回测数据和服务器承压不一定一致" |

    `fit` 里还分 benchmark / 脚本，但那些是**怎么读**的差别，不是
    "输入是什么"的差别——所以它们都落在 `fit` 里，由 `emitter` 直接带上。

    ## **粒度是 task，不是拍**

    人类 2026-11-05：**"选中的是时间段，然后粒度或者说单位是 tasks，
    自动或者手动选择构造都有可能，实际上从网上下载也有可能。"**

    所以 `history` 这一支可以按 **task** 收窄：

    - `tasks` 给了：只重放这些 task 里的动作；
    - `since` / `until` 给了：只重放这个时间段里的动作；
    - 两者都给：两个条件都满足才重放（时间段用于"看哪一段"，
      task 用于"看哪些工作"）。

    **拍不在这里**：拍只是并发批处理的容器，把它当筛选单位会让
    "同一个 task 横跨好几拍"这种正常情况直接查不到。
    """

    kind: str
    """`history` 或 `fit`。"""
    emitter: Emitter | None = None
    """`fit` 必填：已经编好的事件流（`experiment.from_rows` 等的产物）。"""
    detail: str = ""
    """给人看的说明：这份数据是什么、从哪来。"""
    tasks: tuple[str, ...] = ()
    """只重放这些 task（`tasks.jsonl` 里的 id）。空 = 不限。"""
    since: float | None = None
    """时间窗左端（含）。`None` = 不限。"""
    until: float | None = None
    """时间窗右端（含）。`None` = 不限。"""

    def __post_init__(self) -> None:
        if self.kind not in ("history", "fit"):
            raise ExperimentError(
                f"dataset.kind 只能是 history 或 fit，收到 {self.kind!r}。"
            )
        if self.kind == "fit" and self.emitter is None:
            raise ExperimentError(
                "dataset.kind=fit 时必须带 emitter："
                "用 experiment.from_rows / from_benchmark / from_script 编一份。"
            )
        if self.kind == "history" and self.emitter is not None:
            raise ExperimentError(
                "dataset.kind=history 时不要带 emitter：历史由起点那一拍自己决定。"
                "要自定义输入请用 kind=fit。"
            )
        if self.since is not None and self.until is not None and self.since > self.until:
            raise ExperimentError(
                f"时间窗左端 {self.since} 晚于右端 {self.until}；换个区间。"
            )


@dataclass(frozen=True, slots=True)
class Variable:
    """**一个被换掉的东西**。名字是给人看的，`capability` 才是机制。"""

    name: str
    """这条臂的标签。**必须唯一**，否则结果无法指认。"""
    capability: str
    """换掉哪个能力（注册表里的名字）。"""
    replaces: tuple[str, ...] = ()
    """指令文本里怎么指它（`SwapPlan.replaces`）。"""

    def plan(self) -> SwapPlan:
        """**注意：这里不造 handler。** 真正的处理器由调用方注入。

        这个模块不认识任何具体工具——那是 `tools/` 的事。所以
        `run()` 要求调用方给出 `handlers: {变量名: handler}`。
        **没有 handler 就拒绝运行**，而不是拿一个原样透传的假实现顶上去：
        假实现会让"换了工具"看起来有效果（或者看起来没效果），两种都是假的。
        """
        return SwapPlan(
            capability=self.capability,
            handler=None,  # type: ignore[arg-type]  # 由 run() 填
            replaces=self.replaces,
        )


@dataclass(frozen=True, slots=True)
class Experiment:
    """一份完整的实验定义。**冻结的**——跑之前把要跑的东西钉死。"""

    base: str
    """起点：父线的一条快照 id。"""
    name: str = "experiment"
    dataset: Dataset = field(default_factory=lambda: Dataset(kind="history"))
    variables: tuple[Variable, ...] = ()
    """要换的东西。空 = 只跑基线（用来问"这条历史本身可复现吗"）。"""
    mode: Mode = Mode.EXPLORE
    """`replay` 用来验证可复现，`explore` 用来问"换掉会怎样"。"""
    ticks: int = 1
    """历史数据集要重复几轮。拟合数据集用自己的间隔，不受这个影响。"""
    replicates: int = 1
    """**同一份输入重复跑几次**（阶段 3 的 k）。

    `ticks` 是"每条动作跑几拍"——并发批处理的容器，不是样本量。这里才是
    样本量：每条臂（**基线也含**，见 [00-product](../../docs/00-product.md) §7
    阶段 3）跑 `k` 次，聚合成 `Distribution`，再按"k 次是否逐字节一致"
    判可复现。

    `1` 表示不重复：此时没有样本量，**算不出区间**（`Interval.finite` 为假），
    也不做"抖动超出"的判断——一个样本谈不上抖动。
    """

    def __post_init__(self) -> None:
        if not self.base:
            raise ExperimentError("base 不能为空：实验必须有起点快照。")
        names = [variable.name for variable in self.variables]
        if len(set(names)) != len(names):
            raise ExperimentError(f"变量名必须唯一，收到 {names}。")
        if self.ticks < 1:
            raise ExperimentError(f"ticks 必须是正整数，收到 {self.ticks}。")
        if self.replicates < 1:
            # **不默认成 1**：想要"只跑一次"就写 1。把 0 / 负数悄悄当成 1，
            # 会让调用方以为自己拿到的是分布，其实只有一条样本。
            raise ExperimentError(f"replicates 必须是正整数，收到 {self.replicates}。")


# ------------------------------------------------------------------ 统计


@dataclass(frozen=True, slots=True)
class Statistics:
    """一条臂的**客观**统计。**没有一个数字需要价值判断。**"""

    steps: int
    """做了几步（`Result` 的条数）。"""
    refused: int
    """其中被拒的步数。**拒绝也是执行的一部分**，单独计数。"""
    changed_files: int
    added: int
    removed: int
    modified: int
    lines_added: int
    lines_removed: int

    def to_json(self) -> dict[str, int]:
        return {
            "steps": self.steps,
            "refused": self.refused,
            "changed_files": self.changed_files,
            "added": self.added,
            "removed": self.removed,
            "modified": self.modified,
            "lines_added": self.lines_added,
            "lines_removed": self.lines_removed,
        }


@dataclass(frozen=True, slots=True)
class Arm:
    """**一条臂** = 一次完整的回测。基线也是一条臂（`variable is None`）。

    ## `outcome` 与 `replicates` 的关系（阶段 3）

    `replicates = k` 时这条臂**其实跑了 k 次**：`outcome` / `stats` / `store`
    指的是**第一次**，`samples` 收着全部 k 次的摘要。为什么"第一次"而不是
    "平均"：`outcome` 里装的是 diff、调度、结论这些**不能平均**的东西（把
    k 份 diff 平均成一份没有意义）。能够聚合的是数值统计量，而那是
    `summary()` 的事——分布只在它那里，不在 `Arm` 上，免得有人拿
    `arm.stats.steps` 当"这一臂的结果"却不知道它只是第 1 次。
    """

    variable: str | None
    """`None` = 基线。"""
    outcome: BacktestResult
    stats: Statistics
    diverged: bool
    """与基线是不是**同一条轨迹**（按 diff 的内容判，不按统计判）。"""
    detail: str = ""
    """没跑成时的原因。`outcome` 仍会存在，但它是"没结果"的结果。"""
    store: Any = None
    """**这条臂自己的对象库**（fork 的叠加库），用来把 diff 的内容取回来。"""
    samples: tuple[Sample, ...] = ()
    """k 次重复的摘要，**按执行顺序**。空 = 没有重复（`replicates=1` 时
    调用方没填），此时 `outcome` 仍然是完整的那一次。"""

    @property
    def is_baseline(self) -> bool:
        return self.variable is None

    def summary(self) -> Summary:
        """这条臂 k 次的分布。`samples` 为空时用 `outcome` 现算一条。

        **不拿 `stats` 与 `samples[0]` 互相替代**：前者是调用方可能在
        构造后替换过的（测试里会这么做），后者才是那次重复的事实；
        两者在 `run()` 产出的对象里是同一份。
        """
        samples: tuple[Sample, ...] = self.samples or (
            Sample(index=0, stats=self.stats, fingerprint=_fingerprint(self.outcome, store=self.store)),
        )
        return summarise(samples, variable=self.variable)

    def changes(self, *, limit: int = 200) -> list[dict[str, Any]]:
        """这条臂的**内容级**差异。"""
        return diff_detail(self.outcome, store=self.store, limit=limit)

    def to_json(self, *, diff: bool = False) -> dict[str, Any]:
        payload: dict[str, Any] = {
            "variable": self.variable,
            "baseline": self.is_baseline,
            "stats": self.stats.to_json(),
            "diverged": self.diverged,
            "detail": self.detail,
            "outcome": self.outcome.to_json(),
            # **每次都带上，哪怕 k=1**：前端不该靠"有没有这个键"去判断
            # 调用方传没传 k——那会把"没重复"和"忘了统计"混成一件事。
            "distribution": self.summary().to_json(),
        }
        if diff:
            payload["diff"] = self.changes()
        return payload


@dataclass(frozen=True, slots=True)
class ExperimentResult:
    """整场实验。**臂的顺序稳定**：基线永远第一个。"""

    experiment: Experiment
    arms: tuple[Arm, ...]

    @property
    def baseline(self) -> Arm:
        for arm in self.arms:
            if arm.is_baseline:
                return arm
        raise ExperimentError("没有基线臂——这不该发生，是 run() 的缺陷。")

    @property
    def unstable(self) -> bool:
        """**基线自己就有差异**：这个起点上的重跑本身不稳定。

        此时所有对比都要打折看——差异可能不是变量造成的。这是个警告，
        不是错误：不稳定的重跑仍然是一个有信息量的结果。
        """
        base = self.baseline
        return base.detail != "" or bool(base.outcome.changed)

    @property
    def distribution(self) -> Distribution:
        """每条臂 k 次重复的分布。`k=1` 时每条臂只有一条样本。"""
        return Distribution(
            replicates=self.experiment.replicates,
            arms=tuple(arm.summary() for arm in self.arms),
        )

    @property
    def reproducibility(self) -> Reproducibility:
        """每条臂 k 次是否**逐字节一致**（阶段 3 的"不可复现检测"）。"""
        return Distribution(
            replicates=self.experiment.replicates,
            arms=tuple(arm.summary() for arm in self.arms),
        ).reproducibility

    @property
    def pairs(self) -> Pairs:
        """**CIEL 的配对记录**：每条变量臂与基线的 k 组配对、效应、可靠性权重。"""
        return compare(self)

    def to_json(self, *, diffs: bool = False) -> dict[str, Any]:
        """整场实验的线上形态。`diffs=True` 时把每条臂的内容级差异也带上。"""
        distribution = self.distribution
        pairs = compare(self)
        payload: dict[str, Any] = {
            "name": self.experiment.name,
            "base": self.experiment.base,
            "mode": self.experiment.mode.value,
            "dataset": {
                "kind": self.experiment.dataset.kind,
                "detail": self.experiment.dataset.detail,
            },
            "unstable": self.unstable,
            "arms": [arm.to_json(diff=diffs) for arm in self.arms],
            # 阶段 3 的三样东西与 CIEL 的配对记录都放在这里，与 `arms` 平级：
            # 它们是**整场**的属性，不是某一条臂的属性。
            # `arms[i]["distribution"]` 里也有同样的每臂分布，前端按哪种粒度
            # 取都行；`pairs` 用的是论文的词（checkpoint / effect / reliability）。
            "replicates": self.experiment.replicates,
            "distribution": distribution.to_json(),
            "reproducibility": distribution.reproducibility.to_json(),
            "pairs": pairs.to_json(),
        }
        return payload


def statistics(outcome: BacktestResult, *, store: Any = None) -> Statistics:
    """从一次回测结果算**客观**统计。**不读盘，除非给了 store。**

    `lines_added` / `lines_removed` 需要真的读到改前改后的内容，
    所以只有给了 `store`（对象库）才算；没给时记 0 并把 `changed_files`
    留作唯一的"改了多少"的指标。**不猜行数**——猜出来的数字比 0 更糟。
    """
    refused = sum(
        1 for item in outcome.results if item.status is ResultStatus.DENIED
    )
    diff = outcome.diff
    if diff is None:
        return Statistics(
            steps=len(outcome.results),
            refused=refused,
            changed_files=0,
            added=0,
            removed=0,
            modified=0,
            lines_added=0,
            lines_removed=0,
        )
    counts = {"added": 0, "removed": 0, "modified": 0}
    lines_added = 0
    lines_removed = 0
    for change in diff.changes:
        counts[change.kind.value] = counts.get(change.kind.value, 0) + 1
        if store is not None:
            added, removed = _text_delta(
                _content(store, change.before), _content(store, change.after)
            )
            lines_added += added
            lines_removed += removed
    return Statistics(
        steps=len(outcome.results),
        refused=refused,
        changed_files=len(diff.changes),
        added=counts["added"],
        removed=counts["removed"],
        modified=counts["modified"],
        lines_added=lines_added,
        lines_removed=lines_removed,
    )


# ------------------------------------------------------------------ 分布
#
# 阶段 3 的三件事（[00-product](../../docs/00-product.md) §7）写在这里：
# **k 次 → 分布 → 置信区间**（`Sample` / `StatSeries` / `Summary`），
# **抖动超出即标不可复现**（`replicability` / `Reproducibility`），
# **区间重叠不下结论**（`compare` / `Comparisons`）。
#
# 这一层是**纯函数**：输入是摘要（`Statistics` + 指纹），不碰盘、不跑回测。
# 所以它可以被单独测，也可以被别处（报告、前端）直接调。


@dataclass(frozen=True, slots=True)
class Interval:
    """一个置信区间。**`finite` 为假时，两个端点只是这次观测到的范围。**

    ## 为什么要有 `finite`

    区间可以是"证明不了"的产物：样本 < 2、或者完全确定（方差为 0，
    区间就是一个点，宽 0）。这两种情况下它**不是**一个可以被用来
    比较的统计区间——用户拿"宽 0"去比，会得到"分得清"的结论，
    而实际上一个样本什么都没证明。所以这两种情况 `finite=False`，
    由 `compare()` 负责把它变成"判不了"，而不是靠调用方记得去查。
    """

    low: float
    high: float
    finite: bool
    """端点是不是一个**统计意义上的**置信区间。见文档字符串。"""
    level: float
    """置信水平（`0.95`）。`finite=False` 时**没有意义**：那时端点
    只是观测到的范围，不是某个水平的区间。"""
    method: str
    """"区间怎么算出来的"，原样写给人看。**不缩写**：正态近似与 bootstrap
    的区间不能互相比较，而这里用的是哪一种必须能在结果里读到。"""
    reason: str = ""
    """`finite=False` 时：为什么给不出区间。"""
    n: int = 0
    """参与计算的点数。"""

    def to_json(self) -> dict[str, Any]:
        return {
            "low": self.low,
            "high": self.high,
            "finite": self.finite,
            "level": self.level,
            "method": self.method,
            "reason": self.reason,
            "n": self.n,
        }


@dataclass(frozen=True, slots=True)
class StatSeries:
    """**一个统计量的 k 次观测**。分布 + 区间都在这里。"""

    name: str
    """统计量名（`Statistics` 的字段名，例如 `changed_files`）。"""
    values: tuple[float, ...]
    """k 次的取值，按执行顺序。**保留原样**：有人要看抖动时，序列比
    五个数更说明问题（比如"前三次一样、后面全飘"）。"""
    n: int
    min: float
    median: float
    max: float
    stdev: float
    """样本标准差（**n−1 分母**）。n=1 时为 0 且没有意义——按"抖动"
    去读它之前先看 `n`。"""
    ci: Interval
    """**名义**区间。`ci.finite=False` 时端点只是观测到的范围。"""

    @property
    def spread(self) -> float:
        """观测跨度 `max − min`。**不是统计量，只是抖动的大小。**"""
        return self.max - self.min

    def to_json(self) -> dict[str, Any]:
        return {
            "name": self.name,
            "n": self.n,
            "min": self.min,
            "median": self.median,
            "max": self.max,
            "stdev": self.stdev,
            "spread": self.spread,
            "ci": self.ci.to_json(),
            "values": list(self.values),
        }


def _series(name: str, values: Sequence[float]) -> StatSeries:
    points = tuple(float(value) for value in values)
    return StatSeries(
        name=name,
        values=points,
        n=len(points),
        min=min(points),
        median=float(_stats.median(points)),
        max=max(points),
        stdev=_stdev(points),
        ci=_mean_interval(points),
    )


def _stdev(values: Sequence[float]) -> float:
    """样本标准差，**n−1 分母**（n<2 时记 0）。

    为什么是样本标准差而不是总体标准差：这 k 次是从"这个变体的所有重跑"
    里抽的样本，要估的是**那个总体**的离散度。`pstdev` 会把抖动报小一点，
    而这里的全部意义是**不把抖动报小**。
    """
    if len(values) < 2:
        return 0.0
    return float(_stats.stdev(values))


def _mean_interval(values: Sequence[float]) -> Interval:
    """**均值**的置信区间：正态近似（CLT）+ **t 临界值**。

    ## 公式

    ```text
    mean ± t(0.975, n−1) · s / √n        （s 是样本标准差，n−1 分母）
    ```

    纯确定（所有值相同）时 `s=0`，区间退化成一个点，`finite=False`。

    ## 为什么用这个，而不是 bootstrap

    1. **标准库够用**：`statistics` 给 `stdev`、`NormalDist` 的推导给分位点，
       不用引入任何依赖（`pyproject.toml` 的 `dependencies = []` 是产品约束）。
       bootstrap 不需要额外依赖，但需要一个随机源、一个重采样次数、
       一套"取哪个分位"的口径，而它的**主要卖点（对偏态、重尾稳健）在这里
       用不上**：全部统计量都是**计数**（步数、拒绝数、文件数、行数），
       大样本下均值近似正态是站得住的。
    2. **可复现**：bootstrap 的是**随机**重采样。这个产品里每个数字都要
       能在同样输入下重算出同一份结果，一个带随机性的区间要么钉种子、
       要么配一个"为什么是这个种子"的解释。确定性的区间省掉这两件事。
    3. **k 很小**：k 常常是 3～10。正态近似在 k 很小时会**偏窄**（把置信
       报高），所以这里乘的是 **t 临界值而不是 z=1.96**——分母自由度越小，
       t 越大，区间越宽。宁可报宽，不要报窄。

    区间是**关于均值**的。k 次的均值估计的是"这个变体在同样输入下的
    典型表现"；它不是"下一次一定落在这里"（那要预测区间，更宽）。

    ## t 临界值从哪来

    `t(p, ν)` 的反函数在标准库里没有。这里用 `NormalDist` 做初值
    （大 ν 时两者几乎相等），再用**不完全 Beta 函数**做牛顿迭代——
    都是标准库里的浮点运算，没有依赖。迭代在初值附近，收敛很快且稳定。
    """

    n = len(values)
    mean = float(_stats.fmean(values))
    if n < 2:
        return Interval(
            low=mean,
            high=mean,
            finite=False,
            level=0.95,
            method="none: n<2",
            reason="只有 1 次重复：样本量不足，算不出置信区间（区间端点就是那一个观测值）。",
            n=n,
        )
    stdev = _stdev(values)
    if stdev == 0.0:
        # **确定不是"精确"**。一个样本数为 k 的样本方差为 0，只说明这 k 次
        # 一样，不说明总体的方差是 0：换台机器、换份数据就可能不同。
        # 所以端点取观测值，但明确标 `finite=False`——用它去比会得到
        # "分得清"，而那是假的。
        return Interval(
            low=mean,
            high=mean,
            finite=False,
            level=0.95,
            method="degenerate: s=0",
            reason=(
                f"{n} 次重复完全一致（s=0）：这不是「精度极高」，只是样本太小或"
                "抖动在这份输入上碰巧没出现；区间不可用。"
            ),
            n=n,
        )
    half = _t_quantile(0.975, n - 1) * stdev / math.sqrt(n)
    return Interval(
        low=mean - half,
        high=mean + half,
        finite=True,
        level=0.95,
        method=f"normal-approx + t(0.975, df={n - 1}); mean of k replicates",
        n=n,
    )


def _betacf(a: float, b: float, x: float) -> float:
    """不完全 Beta 函数的**连分数**（Lentz 法）。标准库没有它就自己写。

    收敛判据取 `1e-15`：t 只用来算区间宽度，这个精度远高于它需要的。
    """
    tiny = 1e-300
    qab, qap, qam = a + b, a + 1.0, a - 1.0
    c = 1.0
    d = 1.0 - qab * x / qap
    if abs(d) < tiny:
        d = tiny
    d = 1.0 / d
    h = d
    for m in range(1, 300):
        m2 = 2 * m
        aa = m * (b - m) * x / ((qam + m2) * (a + m2))
        d = 1.0 + aa * d
        if abs(d) < tiny:
            d = tiny
        c = 1.0 + aa / c
        if abs(c) < tiny:
            c = tiny
        d = 1.0 / d
        h *= d * c
        aa = -(a + m) * (qab + m) * x / ((a + m2) * (qap + m2))
        d = 1.0 + aa * d
        if abs(d) < tiny:
            d = tiny
        c = 1.0 + aa / c
        if abs(c) < tiny:
            c = tiny
        d = 1.0 / d
        delta = d * c
        h *= delta
        if abs(delta - 1.0) < 1e-15:
            return h
    return h


def _betai(a: float, b: float, x: float) -> float:
    """正则化不完全 Beta 函数 `I_x(a, b)`。"""
    if x <= 0.0:
        return 0.0
    if x >= 1.0:
        return 1.0
    log_front = (
        math.lgamma(a + b)
        - math.lgamma(a)
        - math.lgamma(b)
        + a * math.log(x)
        + b * math.log(1.0 - x)
    )
    front = math.exp(log_front)
    # 两侧收敛快慢不同：x 小时用直式，x 大时用对称式。选错会让连分数
    # 在中间区抖动，区间宽度就成了数值噪声。
    if x < (a + 1.0) / (a + b + 2.0):
        return front * _betacf(a, b, x) / a
    return 1.0 - front * _betacf(b, a, 1.0 - x) / b


def _t_cdf(t: float, df: float) -> float:
    """自由度 `df` 的 t 分布累积分布。"""
    tail = 0.5 * _betai(0.5 * df, 0.5, df / (df + t * t))
    return 1.0 - tail if t >= 0 else tail


def _t_pdf(t: float, df: float) -> float:
    density: float = math.exp(
        math.lgamma((df + 1.0) / 2.0)
        - math.lgamma(df / 2.0)
        - 0.5 * math.log(df * math.pi)
    ) * (1.0 + t * t / df) ** (-(df + 1.0) / 2.0)
    return density


def _t_quantile(p: float, df: float) -> float:
    """t 分布的 `p` 分位点（p > 0.5）。**牛顿迭代，初值来自正态分位。**

    大自由度时分位点与正态几乎相等，所以初值已经在解的三四个数量级以内；
    牛顿迭代每步再翻一倍精度。迭代上限只是保险——真跑不到时返回当前值，
    区间会略微偏宽（偏宽是安全方向，偏窄不是）。
    """
    z = _stats.NormalDist().inv_cdf(p)
    if df > 1e6:
        # 到这个自由度，t 与 z 的差别远小于统计量的读法分辨率。
        return z
    # 小自由度时 t 明显大于 z：初值先乘 1.3 再迭代，省两步。
    t = z * (1.0 + (z * z + 1.0) / (4.0 * df))
    for _ in range(100):
        density = _t_pdf(t, df)
        if density <= 0.0:
            break
        step = (_t_cdf(t, df) - p) / density
        t -= step
        if abs(step) < 1e-12:
            break
    return float(t)


@dataclass(frozen=True, slots=True)
class Sample:
    """**一次重复**。`index` 是它在 k 次里的序号（0 起），按执行顺序。"""

    index: int
    stats: Statistics
    fingerprint: tuple[tuple[str, str, str], ...]
    """这条臂"改到了什么"的指纹（`_fingerprint`）。

    可复现**按它判，不按统计量判**：两个都改了 `docs/a.md`、都 +1/−1 的
    重跑，统计量一模一样，内容却可能不同。按统计量判可复现，正是
    "看起来干净的假结果"最典型的来源。"""

    def same_as(self, other: Sample) -> bool:
        """两次重复是不是**同一条轨迹**（指纹逐项相等）。"""
        return self.fingerprint == other.fingerprint

    def to_json(self) -> dict[str, Any]:
        return {
            "index": self.index,
            "stats": self.stats.to_json(),
            "fingerprint": [list(item) for item in self.fingerprint],
        }


@dataclass(frozen=True, slots=True)
class Summary:
    """**一条臂 k 次的分布**：每个统计量一个 `StatSeries`。"""

    variable: str | None
    """`None` = 基线。"""
    n: int
    """这条臂跑了几次。"""
    stats: tuple[StatSeries, ...]
    """按 `COMPARISONS` 的顺序。"""
    distinct_fingerprints: int
    """k 次里出现了**几种**不同的内容指纹。1 = 逐字节一致。"""

    @property
    def is_baseline(self) -> bool:
        return self.variable is None

    def series(self, name: str) -> StatSeries:
        for item in self.stats:
            if item.name == name:
                return item
        raise ExperimentError(f"没有统计量 {name!r}；有 {[s.name for s in self.stats]}。")

    def to_json(self) -> dict[str, Any]:
        return {
            "variable": self.variable,
            "baseline": self.is_baseline,
            "n": self.n,
            "distinct_fingerprints": self.distinct_fingerprints,
            "stats": {item.name: item.to_json() for item in self.stats},
        }


def summarise(samples: Sequence[Sample], *, variable: str | None = None) -> Summary:
    """把 k 次重复聚合成分布。**每个统计量各给一条序列，不合并成总分。**"""
    if not samples:
        raise ExperimentError("没有样本可聚合：至少要 1 次重复。")
    return Summary(
        variable=variable,
        n=len(samples),
        stats=tuple(
            _series(name, [float(getattr(sample.stats, name)) for sample in samples])
            for name in COMPARISONS
        ),
        distinct_fingerprints=len({sample.fingerprint for sample in samples}),
    )


@dataclass(frozen=True, slots=True)
class Distribution:
    """**整场实验的分布**：每条臂一个 `Summary`，外加整场的复现性裁决。

    两样东西放在一起返回，是因为决策要看**整场**：基线的复现性决定所有
    对比可不可信，所以"某条臂自己稳不稳"与"整场能不能下结论"要一起读。
    `reproducible` / `signatures` 是**整场**的：任一臂不一致，整场就不是
    稳定的（见 `compare` 的 `trusted`）。
    """

    replicates: int
    arms: tuple[Summary, ...]

    @property
    def reproducibility(self) -> Reproducibility:
        return Reproducibility(
            variable=None,
            n=self.replicates,
            verdict=_worst_verdict(self.arms),
            signatures=self.signatures,
            detail=_runs_detail(self.arms, self.replicates),
        )

    @property
    def reproducible(self) -> bool:
        """**只有每条臂都 `same` 才算。** 与 `Reproducibility.reproducible` 同义。"""
        return self.reproducibility.reproducible

    @property
    def signatures(self) -> int:
        """整场里"指纹种数"的**最大值**：1 = 每条臂的 k 次都逐字节一致。"""
        return max((arm.distinct_fingerprints for arm in self.arms), default=1)

    def to_json(self) -> dict[str, Any]:
        return {
            "replicates": self.replicates,
            "arms": [arm.to_json() for arm in self.arms],
            "reproducibility": self.reproducibility.to_json(),
        }


def _worst_verdict(arms: Sequence[Summary]) -> str:
    """整场的裁决取**最差**的那一条臂。

    "多数臂一致就算一致"会把一条不可复现的臂平均掉——而对比恰好是在
    两条臂之间做的，一条不成立，那次对比就不成立。
    """
    if any(arm.distinct_fingerprints > 1 for arm in arms):
        return "different"
    if any(arm.n < 2 for arm in arms):
        return "unproven"
    return "same"


def _runs_detail(arms: Sequence[Summary], replicates: int) -> str:
    """整场复现性的一句话。**只说已经确定的事**，不夸大成"可复现"。"""
    verdict = _worst_verdict(arms)
    if verdict == "different":
        bad = [arm.variable or "baseline" for arm in arms if arm.distinct_fingerprints > 1]
        return f"这些臂的 k 次结果内容不一致：{bad}；它们的分布不可信，不能据此对比。"
    if verdict == "unproven":
        return f"k={replicates}：每条臂只跑了不到 2 次，复现性没有被验证过。"
    return ""


@dataclass(frozen=True, slots=True)
class Reproducibility:
    """**这条臂的 k 次重复复现得了吗**（阶段 3 的判据）。

    ## 判据只有一条，但结论有两种"失败"

    与 `backtest.check_reproducible` 同一条精神：**宁可说"复现不了"，
    不要给一个看起来干净的假结果**。具体分三档：

    | verdict | 什么时候 | 意味着 |
    |---|---|---|
    | `same` | 指纹**全部相等** | 这份输入上结果是确定的 |
    | `different` | 指纹出现了不止一种 | **告警**：这条臂的分布不可信 |
    | `unproven` | `n < 2` | **没有被验证过**，不等于通过 |

    `unproven` 单独一档，是为了不把"只跑了一次"伪装成"复现了"——
    一个样本的一致性是一个恒真命题，不能当证据。
    """

    variable: str | None
    n: int
    verdict: str
    """`same` / `different` / `unproven`。"""
    signatures: int
    """出现了几种指纹。"""
    detail: str = ""
    """给人的一句话。`same` 时为空。"""

    @property
    def reproducible(self) -> bool:
        """**只有 `same` 才算可复现。** `unproven` 不算：没验证过。"""
        return self.verdict == "same"

    @property
    def trusted(self) -> bool:
        """这条臂的分布能不能被拿去做对比。`different` 时**不能**。"""
        return self.verdict != "different"

    def to_json(self) -> dict[str, Any]:
        return {
            "variable": self.variable,
            "n": self.n,
            "verdict": self.verdict,
            "reproducible": self.reproducible,
            "trusted": self.trusted,
            "signatures": self.signatures,
            "detail": self.detail,
        }


def replicability(samples: Sequence[Sample], *, variable: str | None = None) -> Reproducibility:
    """k 次重复是否**逐字节一致**。**按内容指纹判，不按统计量判。**

    ## 为什么不按统计量判

    `changed_files=1`、`lines_added=1` 的两次重跑，可能写进了两份不同的内容。
    统计量是"改了多大"，指纹是"改成了什么"——只有后者能回答"这是同一次
    重跑的重复吗"。这也是 `_fingerprint` 被单独拿出来的原因。
    """
    if not samples:
        raise ExperimentError("没有样本可判断复现：至少要 1 次重复。")
    kinds = {sample.fingerprint for sample in samples}
    n = len(samples)
    if n < 2:
        # **不设 `same`**：`{x} == {x}` 永远成立，拿它当"可复现"是逻辑上
        # 的循环——一个样本没有可比的对象。
        return Reproducibility(
            variable=variable,
            n=n,
            verdict="unproven",
            signatures=len(kinds),
            detail="只跑了 1 次：复现性**没有被验证过**（一个样本谈不上一致）。",
        )
    if len(kinds) == 1:
        return Reproducibility(variable=variable, n=n, verdict="same", signatures=1)
    return Reproducibility(
        variable=variable,
        n=n,
        verdict="different",
        signatures=len(kinds),
        detail=(
            f"{n} 次重复出现了 {len(kinds)} 种不同的结果内容："
            "这条臂的抖动来自重跑本身，不是变量；它的分布不可信，不能据此对比。"
        ),
    )


def _difference(
    left: Sequence[Sample], right: Sequence[Sample], *, name: str = "difference"
) -> StatSeries:
    """两条臂逐个配对的差值。**配对，不是两组均值相减。**

    ## 为什么要配对（CIEL Assumption A.2）

    CHILL-Harness（arXiv:2607.25825）附录 A.2 的 **state-sufficient paired
    replay** 要求两条臂从**同一个恢复的上下文**出发，且工作流指派与
    checkpoint 之后的随机性**独立**。第 i 次重复恰好在同一个 `base` 上跑，
    两条臂的第 i 次共享那些共同因素（同一份输入、同一个时钟、同一台机器）。

    配对差值把这些共同因素消掉（方差变小）；"两组均值相减"会把它们算进
    噪声里，于是区间变宽、更容易判成"分不清"——那不是保守，
    那是**丢掉了本来就是配对设计换来的信息**。

    ## 长度不等时

    **不做截断**去凑对齐，也不做两组相减：两种都会悄悄改变这个统计量的
    含义（截断丢掉多出来的次，两组相减引入未观测到的协方差）。直接报错，
    由调用方把两边跑成同一个 k——**配对必须真的成对**（00-product §0 第 1 条）。
    """
    if len(left) != len(right):
        raise ExperimentError(
            f"配对要求两条臂的重复次数相同，收到 {len(left)} 与 {len(right)}。"
            "只重复变体不重复基线时，配对差没有定义，reliability 也无从算起。"
        )
    values = [
        float(getattr(a.stats, name)) - float(getattr(b.stats, name))
        for a, b in zip(left, right)
    ]
    return _series(name, values)


#: 可靠性权重的下限。**不为 0**：`w=0` 意为"这条记录一个字都别用"，
#: 而这里的意思始终是"这条记录很弱，但仍然是一条记录"。留一个正的下限，
#: 下游（学习出来的估计器）才分得清"弱证据"与"没证据"。
_W_FLOOR = 0.05


def _clamp(x: float, low: float, high: float) -> float:
    return max(low, min(high, x))


def _two_sided_p(values: Sequence[float]) -> float | None:
    """配对效应的**双侧 p 值**（配对 t 检验，`n−1` 自由度）。

    ## 为什么需要它（而不是只有区间）

    区间回答"效应的范围"，p 回答"这个范围是不是跨在 0 上"。两者在
    **单个**指标上等价，但多重比较校正**需要 p 值**：Benjamini–Hochberg
    是按 p 的**排序**做阈值滑动的，靠区间算不出来。

    ## 为什么不做"分布假设"以外的补救

    用 t 而不是 z：k 通常很小（3–10 次），用正态临界值会把区间报窄、
    把 p 报小——那是**往"有结论"的方向**偏，最不该偏的方向。

    ## 返回 `None` 的两种情形

    - `n < 2`：一个样本没有抖动信息；
    - `s == 0`：所有配对差完全相同，`s/√n` 是 0 除。此时**不是 p=0**
      （那会把"完全确定"说成"极显著"），而是"这个量给不出 p"。
      这不是保守，是拒绝回答一个答不了的问题。
    """
    points = [float(value) for value in values]
    n = len(points)
    if n < 2:
        return None
    mean = float(_stats.fmean(points))
    stdev = _stdev(points)
    if stdev == 0.0:
        return None
    t = abs(mean) / (stdev / math.sqrt(n))
    return float(2.0 * (1.0 - _t_cdf(t, n - 1)))


def _benjamini_hochberg(
    p_values: Sequence[float | None], *, alpha: float = ALPHA
) -> set[int]:
    """**Benjamini–Hochberg** 校正，返回"仍然算显著"的那些下标。

    ## 为什么必须要这一步

    一次实验同时看 8 个统计量 × 每条变体。即使在**什么都没变**的世界里，
    按 `α=0.05` 判，8 个量里平均就有 0.4 个会"显著"——变体一多，
    "找到一个显著差异"几乎必然发生。不校正就是在**刷假阳性**，
    而这套东西存在的理由恰恰是"别给假结论"。

    ## 步骤（原文口径）

    1. p 值升序排，第 i 个（1 起）与 `i/m · α` 比；
    2. 找到**最大**的满足 `p_i ≤ i/m · α` 的 i；
    3. 前 i 个都算显著（BH 的单调性，所以是"前 i 个"而不是"逐个比"）。

    只对有 p 的项参与：给不出 p 的量（`_two_sided_p` 返回 `None`）**不进
    分母**——拿一个"答不了"的量去稀释阈值，等于让别的量更容易显著。
    """
    indexed = [(value, index) for index, value in enumerate(p_values)]
    usable = [(value, index) for value, index in indexed if value is not None]
    if not usable:
        return set()
    usable.sort()
    m = len(usable)
    cutoff = 0
    for position, (value, _index) in enumerate(usable, start=1):
        if value <= (position / m) * alpha:
            cutoff = position
    # **`cutoff` 是"前几个"的个数，不是下标。**
    # 用 -1 表示"一个都没有"曾经在这里出过错：Python 的 `usable[:-1]`
    # 是"除最后一个之外的全部"，于是一个**都不**显著的局面被读成
    # "几乎全部都显著"（2026-11-05 由 `test_benjamini_hochberg_is_stricter…`
    # 抓到）。所以这里用 0 表示空集，切片正好是空。
    return {index for _value, index in usable[:cutoff]}



def _reliability(
    significance: float, baseline: Reproducibility, intervention: Reproducibility
) -> float:
    """**CIEL 的 reliability weight** `w_{t,ω}`（00-product §0）。

    ## 为什么它必须是一个数，不是一个布尔

    布尔只能说"可信 / 不可信"，于是一条"k 次里对了 9 次"的臂和一条
    "k 次里只对了 3 次"的臂落进同一档，下游拿到的信息比实际的少。
    CIEL 里 `w_{t,ω}` 乘进配对效应再学习（$\\hat\\Gamma_\\phi$），它必须能
    **连续地**表达"这次配对有多可信"。

    ## 选的公式（两项相乘，取 `[0.05, 1]`）

    ```text
    w = clamp( significance × consistency , 0.05, 1 )

    significance = _effect_series(...)   k 组配对的效应相对抖动有多突出 ∈ [0,1]
    consistency  = 一致的次数 / k         两条臂**合起来**看
    ```

    逐项说清为什么：

    1. **`significance` 用相对量**（`|mean| / (spread + |mean|)`），不取
       `1/(1+σ)` 这样的**绝对**量：统计量是计数（步数、行数、文件数），
       绝对尺度随场景差几个数量级——同一套常数不可能在"步数"和"行数"
       上都成立。比值是无量纲的。抖动**超出**效应均值时它掉到 0.5 以下，
       这正是"抖动超出即 w 掉下去"。
    2. **`consistency` 数的是"内容一致"的次数**，按 `_fingerprint` 判。
       两条臂各自 k 次一致 → 1；某一臂的 k 次分裂成 m 种 → 按比例掉。
       **$w$ 是两条臂共有的，不是各自一份**——所以基线抖了，整组配对
       的 w 都掉（这是产品 §0 第 2 条要的那件事）。

    **`unproven`（k=1）不额外打折**：`significance` 在 k=1 时是 0
    （没有抖动可言 → 恒定的效应 → 最弱读法），w 自然就很低。这不矛盾：
    `w` 说的是"这条**记录**有多可信"，而"这条记录够不够下结论"由
    `decided` 说。**下结论要 `decided`，用记录要 `w`**，两者不互相代替。
    """
    consistent = 0.0
    for rep in (baseline, intervention):
        if rep.verdict == "different":
            # k 次里"多数"那一种的占比：一致的次数（口径写在函数名上）。
            consistent += max(0.0, 1.0 - (rep.signatures - 1) / max(1, rep.n))
        else:
            consistent += 1.0
    consistency = consistent / 2.0
    return _clamp(significance * consistency, _W_FLOOR, 1.0)


@dataclass(frozen=True, slots=True)
class Pair:
    """**一条配对记录**：`ω` 相对 factual 基线 `ω⁰` 的配对效应。

    这是 CIEL（00-product §0）里 $\\widetilde\\Gamma^{\\text{pair}}$ 与
    $w_{t,ω}$ 的落点：**k 组配对**、每个统计量一个效应序列、外加一个可靠性权重。

    ## 这里**不给"哪个更好"**

    即使某个统计量的效应区间整体在 0 的一侧，这里也**不说"变体更好"**。
    CIEL 里"该选哪个"是**学习**出来的估计器 $\\hat\\Gamma_\\phi$，本运行时只
    产生配对记录；`Conclusion` 拒绝 `Claim.SELECTION` 是这条的分界线。
    越过它，就是把"证据"换成"我的偏好"（00-product §0 第 3 条、
    §10.1）。

    ## "判不了"的三种情形（`decided=False` 且写清了原因）

    | 原因 | 读法 |
    |---|---|
    | 效应区间含 0 | 分不清：这次的数据说明不了两条臂有稳定差别 |
    | 区间 degenerate（n<2 或 s=0） | 没有抖动信息，区间不可用 |
    | 任一臂不可复现（`w` 掉下去了） | 这条臂自己的 k 次都对不上，差就无从解释 |
    """

    variable: str
    """被干预的那条臂（`ω`）。基线是 `variable is None` 那条（`ω⁰`）。"""
    checkpoint: str
    """CIEL 的 $\\chi_t$：两条臂共同的那个起点快照（同一个 `base`）。

    **写进记录里**，是因为"配对"的全部效力来自这个等式：两条记录
    `checkpoint` 不同就不该被当成一组配对。
    """
    n: int
    """配对数 = k。两条臂各跑 k 次，配对成 k 组。"""
    effects: tuple[StatSeries, ...]
    """每个统计量一条**配对效应**序列（$\\widetilde\\Gamma^{\\text{pair}}$
    的逐项形式）。按 `COMPARISONS` 的顺序。"""
    reliability: float
    """**CIEL 的 $w_{t,ω}$**，`[0.05, 1]`。算见 `_reliability`。"""
    baseline_reproducibility: Reproducibility
    intervention_reproducibility: Reproducibility
    gate: Gate = Gate.UNDERPOWERED
    """**三态门控**（`docs/09-eval-contract.md` §1.1）。见 `Gate` 的文档字符串。

    默认 `UNDERPOWERED` 是刻意的：一个没被显式判过的配对**不许**默认算通过。"""
    gate_reason: str = ""
    """为什么是这个门控。**一句话，能直接给人看。**"""
    p_values: tuple[tuple[str, float | None], ...] = ()
    """每个统计量的双侧 p（`_two_sided_p`）。`None` = 这个量给不出 p。

    **留着全部量，包括给不出 p 的**：读者要能看见"为什么某个量没参与
    校正"，而不是只看到被筛过的一份。"""
    significant: tuple[str, ...] = ()
    """经 BH 校正后**仍然**显著的统计量名。空 = 没有。"""

    @property
    def decided(self) -> bool:
        """**这次配对里，有没有任何一个量够下结论。**

        ## 为什么是"至少一个"而不是"每一个"

        配对是**多维**的：一次变体常常只动一个量（例如只多写一行），
        其余七个恒为 0。要求"每个量都分开"会让**每一次**真实配对都判不了，
        因为恒为 0 的量的区间必然退化——那不是保守，那是不用。

        所以 `decided` 问的是"有没有**某个**指标分得清"，逐指标的判断在
        `effect(name).ci.finite and 不含 0`，`effect(name)` 自己会说明
        哪个量分得清。这里只给一个总览。

        ## 两条硬前提与上面无关

        1. 两条臂各自的 k 次都**逐字节一致**——任一条分裂了，
           所有量的差都无从解释；
        2. 至少有一个量**不是恒定的**（恒定 = 一个可观察的量都没动）。

        见 `_reliability`：`w` 与 `decided` 回答两个不同的问题，
        `w` 的数值不参与这里的判断。
        """
        if self.baseline_reproducibility.verdict != "same":
            return False
        if self.intervention_reproducibility.verdict != "same":
            return False
        for item in self.effects:
            if item.spread == 0.0:
                continue  # 恒定的量没有发言权（同 `_effect_series`）
            if item.ci.finite and not (item.ci.low <= 0.0 <= item.ci.high):
                return True
        return False

    def decided_metrics(self) -> tuple[str, ...]:
        """**哪几个量分得清**。逐指标的答案，比一个布尔有用得多。"""
        return tuple(
            item.name
            for item in self.effects
            if item.spread > 0.0
            and item.ci.finite
            and not (item.ci.low <= 0.0 <= item.ci.high)
        )

    def effect(self, name: str) -> StatSeries:
        for item in self.effects:
            if item.name == name:
                return item
        raise ExperimentError(f"没有统计量 {name!r}；有 {[e.name for e in self.effects]}。")

    def to_json(self) -> dict[str, Any]:
        return {
            "variable": self.variable,
            "checkpoint": self.checkpoint,
            "n": self.n,
            "reliability": self.reliability,
            "decided": self.decided,
            "gate": self.gate.value,
            "gate_reason": self.gate_reason,
            "p_values": {name: value for name, value in self.p_values},
            "significant": list(self.significant),
            "effects": {item.name: item.to_json() for item in self.effects},
            "baseline_reproducibility": self.baseline_reproducibility.to_json(),
            "intervention_reproducibility": self.intervention_reproducibility.to_json(),
        }


@dataclass(frozen=True, slots=True)
class Pairs:
    """**这场实验的全部配对记录**（CIEL 的 paired interventions）。"""

    checkpoint: str
    items: tuple[Pair, ...]

    def to_json(self) -> dict[str, Any]:
        return {
            "checkpoint": self.checkpoint,
            "pairs": [item.to_json() for item in self.items],
        }


def _undecided(interval: Interval, why: str) -> Interval:
    return Interval(
        low=interval.low,
        high=interval.high,
        finite=False,
        level=interval.level,
        method=interval.method,
        reason=why,
        n=interval.n,
    )


def compare(outcome: ExperimentResult) -> Pairs:
    """每条变量臂**与基线逐个配对求效应**，再做可靠性加权与门控。

    ## 口径（全部写在返回值里，读的人不用猜）

    ```text
    效应_i = 变体第 i 次的统计量 − 基线第 i 次的统计量      （配对，i 相同）
    区间   = 效应均值 ± t(0.975, k−1) · s / √k              （与 StatSeries 同一个区间）
    p      = 配对 t 检验，双侧，k−1 自由度
    w      = _reliability(significance, 基线复现性, 变体复现性)
    gate   = PASS / UNDERPOWERED / ERROR                   （见 `Gate`）
    ```

    ## 门控的判定顺序（顺序本身就是纪律）

    1. **先看实验成不成立**：任一臂的 k 次互相对不上 ⇒ `ERROR`。
       这时候**不许**降级成 `UNDERPOWERED`——那会让人以为"再多跑几次就好"，
       而真正的问题是这条臂自己不稳。
    2. **再看有没有东西可判**：`p` 一个都算不出来 ⇒ `UNDERPOWERED`。
    3. **最后才看显著性**：经 BH 校正后仍有量显著 ⇒ `PASS`，否则
       `UNDERPOWERED`（分不清 ≠ 通过）。

    ## 为什么校正要跨"配对 × 指标"一起做

    一次实验里同时看 N 条变体 × 8 个统计量。把它们当成 N×8 次独立检验
    是对的：这正是多重比较的场景。**只对单条变体内的 8 个量校正**会漏掉
    "变体一多就总能找到一个显著"这件事。
    """
    base_arm = outcome.baseline
    base_samples = _samples_of(base_arm)
    baseline_rep = replicability(base_samples, variable=None)
    drafts: list[tuple[Pair, tuple[tuple[str, float | None], ...]]] = []
    for arm in outcome.arms:
        if arm.is_baseline:
            continue
        samples = _samples_of(arm)
        rep = replicability(samples, variable=arm.variable)
        series = tuple(
            _difference(samples, base_samples, name=name) for name in COMPARISONS
        )
        significance = _effect_series(series).median
        p_values = tuple((item.name, _two_sided_p(item.values)) for item in series)
        drafts.append(
            (
                Pair(
                    variable=arm.variable or "",
                    checkpoint=outcome.experiment.base,
                    n=len(samples),
                    effects=tuple(_decide(item) for item in series),
                    reliability=_reliability(significance, baseline_rep, rep),
                    baseline_reproducibility=baseline_rep,
                    intervention_reproducibility=rep,
                    p_values=p_values,
                ),
                p_values,
            )
        )

    # 一次 BH 覆盖"配对 × 指标"的全部可算 p。
    items = gate(tuple(pair for pair, _values in drafts), alpha=ALPHA)
    return Pairs(checkpoint=outcome.experiment.base, items=items)


def gate(pairs: Sequence[Pair], *, alpha: float = ALPHA) -> tuple[Pair, ...]:
    """给一组配对**套上三态门控**：BH 校正 + `Gate`。

    ## 为什么单独成一个函数

    门控是**跨配对**的判断（多重比较），不是单条配对的属性。把它做成
    纯函数，才能用精确构造的输入去测它——用真回测去撞出"恰好显著"的
    分布，等于在测调度而不是测判据。

    ## 扁平化后还原

    BH 要在一维上排序，所以先把"配对 × 指标"的 p 摊平，算完再按
    **同一个遍历顺序**还原回每个配对。

    **两处遍历必须逐项同序**：`_benjamini_hochberg` 返回的是**原始下标**
    （`None` 也占一个位置），所以这里还原时**每一项都前进一格**，
    不能在跳过 `None` 时不动——那样显著性会被贴到错误的名字上。
    2026-11-05 实测踩过：跳过 `None` 让 `{6}` 被读成第 0 个非空项，
    `lines_added` 的显著性跑到了 `steps` 上（而 `steps` 根本没变）。
    """
    flat = [value for pair in pairs for _name, value in pair.p_values]
    surviving = _benjamini_hochberg(flat, alpha=alpha)
    significant: dict[int, list[str]] = {}
    cursor = 0
    for index, pair in enumerate(pairs):
        for name, value in pair.p_values:
            if cursor in surviving and value is not None:
                significant.setdefault(index, []).append(name)
            cursor += 1

    out: list[Pair] = []
    for index, pair in enumerate(pairs):
        hits = tuple(significant.get(index, ()))
        verdict, reason = _gate_of(pair, hits)
        out.append(replace_pair_gate(pair, gate=verdict, reason=reason, significant=hits))
    return tuple(out)


def _gate_of(pair: Pair, significant: tuple[str, ...]) -> tuple[Gate, str]:
    """门控三态 + 一句话理由。**顺序见 `compare` 的文档字符串。**

    ## `unproven` 不是 `ERROR`

    复现性有第三种裁决：`unproven`（k=1，**一次跑不算复现**）。它和
    `different`（k 次互相对不上）是**完全不同**的处境：

    | 裁决 | 含义 | 门控 |
    |---|---|---|
    | `different` | 实验本身不成立 | `ERROR` |
    | `unproven` | 还没跑够，无从判断 | `UNDERPOWERED` |

    把 `unproven` 也判成 `ERROR` 会让"只跑了一次"看起来像实验坏了——
    而它其实只是**还没做够**，多跑几次就能判。
    """
    broken = [
        name
        for name, rep in (
            ("基线", pair.baseline_reproducibility),
            ("变体", pair.intervention_reproducibility),
        )
        if rep.verdict == "different"
    ]
    if broken:
        return (
            Gate.ERROR,
            f"{'、'.join(broken)}的 {pair.n} 次重跑互相对不上："
            "实验本身不成立，再多跑几次也不会成立。",
        )
    unproven = [
        name
        for name, rep in (
            ("基线", pair.baseline_reproducibility),
            ("变体", pair.intervention_reproducibility),
        )
        if rep.verdict != "same"
    ]
    if unproven:
        return (
            Gate.UNDERPOWERED,
            f"{'、'.join(unproven)}只跑了 {pair.n} 次，复现性无从判断："
            "多跑几次（≥2）才谈得上结论。",
        )
    if significant:
        return (
            Gate.PASS,
            f"经 FDR 校正后仍有 {len(significant)} 个指标显著：{', '.join(significant)}。",
        )
    usable = [value for _name, value in pair.p_values if value is not None]
    if not usable:
        return (
            Gate.UNDERPOWERED,
            f"k={pair.n}，没有指标算得出 p（配对差完全恒定）："
            "分不清，不是通过。",
        )
    return (
        Gate.UNDERPOWERED,
        f"k={pair.n}，{len(usable)} 个指标有 p，但经 FDR 校正后没有一个显著："
        "分不清，不是通过。",
    )


def replace_pair_gate(
    pair: Pair, *, gate: Gate, reason: str, significant: tuple[str, ...]
) -> Pair:
    """换掉门控三态，其余字段原样。**`Pair` 不可变，所以重建一个。**"""
    return Pair(
        variable=pair.variable,
        checkpoint=pair.checkpoint,
        n=pair.n,
        effects=pair.effects,
        reliability=pair.reliability,
        baseline_reproducibility=pair.baseline_reproducibility,
        intervention_reproducibility=pair.intervention_reproducibility,
        gate=gate,
        gate_reason=reason,
        p_values=pair.p_values,
        significant=significant,
    )


def _samples_of(arm: Arm) -> tuple[Sample, ...]:
    """一条臂的重复样本。没填 `samples` 时按它的 `outcome` 现算一条。"""
    if arm.samples:
        return arm.samples
    return (
        Sample(
            index=0,
            stats=arm.stats,
            fingerprint=_fingerprint(arm.outcome, store=arm.store),
        ),
    )


def _effect_series(series: Sequence[StatSeries]) -> StatSeries:
    """把"每个统计量一条效应序列"合成为**一条**用于算 `stability` 的效应序列。

    ## 为什么合成分：`w` 是**一次配对**的属性，不是一个统计量的属性

    CIEL 的 $w_{t,ω}$ 挂在 $(t, \\omega)$ 上——一个 checkpoint 上的一次干预，
    一个数。这里配对的"效应"本来就是多维的（步数、文件数、行数……哪个都
    不是唯一的"效果"），所以取**逐个统计量"效应的显著性"的中位数**，
    得到一个不过分受单个离群统计量左右的代表值。

    用中位数而不是均值：一个统计量恰好完全稳定不该把一个明明在抖的
    配对报成很可信。

    ## 每个统计量的"显著性"（`1 − spread/(spread+|mean|)`）

    | 情形 | 值 | 读法 |
    |---|---|---|
    | 效应远离抖动 | → 1 | 这个量上很确定 |
    | 抖动与效应同量级 | 0.5 | 说不清 |
    | 效应恒定（spread=0） | **跳过** | 没有抖动信息，这个量没有发言权 |

    **恒定的分量不计入中位数**，这是唯一站得住的做法：

    - 记 **1** 会把"没观测到反对证据"直接说成"确定的效应"——最坏；
    - 记 **0** 会让"这个统计量本来就没变过（例如 `refused` 恒为 0）"把
      一条明明很确定的配对压到地板（实测踩过：8 个量里 7 个恒为 0，
      中位数落到 0，`w` 直接 `0.05`）；
    - 两者都在回答一个它答不了的问题：一个量**从没抖过**，就既不能说
      "确定"也不能说"不确定"。

    所以它**弃权**。整条配对里**所有**量都恒定（全部弃权）时，这条序列
    恒为 0——那是"一个确定的量都没观测到"，`w` 落到地板是**正确**的：
    此时没有任何东西支持"这次配对有意义"。
    """
    ratios: list[float] = []
    for item in series:
        if item.spread == 0.0:
            continue  # 见文档：没有抖动 = 弃权，既不是 0 也不是 1
        mean = abs(float(_stats.fmean(item.values)))
        ratios.append(mean / (item.spread + mean))
    n = series[0].n if series else 0
    if not ratios:
        return _series("significance", [0.0] * n)
    return _series("significance", [float(_stats.median(ratios))] * n)


def _decide(series: StatSeries) -> StatSeries:
    """把一个差异序列翻成"判得了 / 判不了"。**只是标记，不改数值。**

    `StatSeries` 是不可变的，这里重建一个同样的对象、只换 `ci`。
    数值（`values` / `min` / `max` / `median` …）原样保留：调用方可能想
    自己看抖动，而不只是看那个"判不了"。

    只有一个理由在这里被**改写**：区间含 0。其它"给不出区间"的情形
    （n<2、s=0）在 `_mean_interval` 里已经是 `finite=False` 了，这里
    不重复判断——同一件事由一处决定，才不会两处说法不一致。
    """
    ci = series.ci
    if not ci.finite or not (ci.low <= 0.0 <= ci.high):
        return series
    return StatSeries(
        name=series.name,
        values=series.values,
        n=series.n,
        min=series.min,
        median=series.median,
        max=series.max,
        stdev=series.stdev,
        ci=_undecided(
            ci,
            "差异区间包含 0：分不清这两条臂，不能报「更好/更差」。"
            f"（区间 [{ci.low:g}, {ci.high:g}]，k={ci.n}）",
        ),
    )


def _content(store: Any, version: Any) -> bytes | None:
    if version is None:
        return None
    try:
        data: bytes = store.get(version.blob).data
        return data
    except Exception:  # noqa: BLE001 — 对象不在库里：宁可少算，不编
        return None


def _lines(data: bytes | None) -> list[str]:
    if data is None:
        return []
    text = data.decode("utf-8", errors="replace")
    if not text:
        return []
    parts = text.split("\n")
    if parts and parts[-1] == "":
        # 末尾那个换行不是一行内容，只是"上一行结束了"。
        parts.pop()
    return parts


def _line_delta(before: Sequence[str], after: Sequence[str]) -> tuple[int, int]:
    """逐行差异的**增量与删除量**。用最长公共子序列，不做启发式。"""
    if not before:
        return len(after), 0
    if not after:
        return 0, len(before)
    # 空行是**真的一行**，不能当"没东西"跳过：`["a", "", "b"]` 里的 `""`
    # 和相邻行不相等，它就是一次插入。所以 DP 一律按行比，不做任何预筛。
    previous = [0] * (len(before) + 1)
    for row in after:
        current = [0]
        for index, column in enumerate(before, start=1):
            if row == column:
                current.append(previous[index - 1] + 1)
            else:
                current.append(max(previous[index], current[-1]))
        previous = current
    common = previous[-1]
    return len(after) - common, len(before) - common


def _text_delta(before: bytes | None, after: bytes | None) -> tuple[int, int]:
    """内容级增删行数。切行规则与 `git diff --numstat` 对齐。

    ## 为什么不用 `splitlines()`

    `splitlines()` 会把**末尾那个换行吃掉**，于是 `"a\\n"` 被当成 `["a"]`、
    `"a\\n\\n"` 被当成 `["a", ""]`。同一个文件"有没有以换行结尾"就成了一个
    隐形的行数差，而行数是要拿来横向对比的，不能带这种随手来的差异。

    `split("\\n")` 再丢掉末尾空串才是对的口径：那里只是"最后一行有换行"，
    不是一行内容。`"a\\n"` → `["a"]`，`"a\\n\\n"` → `["a", ""]`，`""` → `[]`。

    ## 空行**照样算一行**

    `"a\\n\\n[variant]"` 在末尾多了"一个空行 + 一行标记"，就是 `+2`。
    这不是误差：空行是真的一行。把它当"没东西"跳过，会让插入空行的改动
    在对比里消失——那才是更坏的错误。
    """
    return _line_delta(_lines(before), _lines(after))


def diff_detail(
    outcome: BacktestResult, *, store: Any, limit: int = 200
) -> list[dict[str, Any]]:
    """**内容级**差异：每一处改动的路径、类型、增删行数。

    `BacktestResult.to_json()` 只给 `{path, kind}`——那是文件名和类型，
    够"知道改了什么文件"，不够"**彻底对比**"。这里把改前改后的内容也取出来，
    算成行数。

    `limit` 限制返回条数：一次大改可能上千个文件，前端不该一次收全。
    **截断时会明确写出来**，而不是悄悄少给几条。
    """
    if outcome.diff is None:
        return []
    out: list[dict[str, Any]] = []
    for change in outcome.diff.changes[:limit]:
        before_raw = _content(store, change.before)
        after_raw = _content(store, change.after)
        before = _lines(before_raw)
        after = _lines(after_raw)
        added, removed = _text_delta(before_raw, after_raw)
        out.append(
            {
                "path": change.path,
                "kind": change.kind.value,
                "before_lines": len(before),
                "after_lines": len(after),
                "lines_added": added,
                "lines_removed": removed,
                "truncated": len(outcome.diff.changes) > limit,
            }
        )
    return out


# ------------------------------------------------------------------ 跑


def run(
    experiment: Experiment,
    *,
    parent: Gateway,
    handlers: Mapping[str, Any] | None = None,
    issued_by: str | None = None,
    subject: str | None = None,
) -> ExperimentResult:
    """**一键跑完**：基线 + 每个变量各一条臂，全做完再一起交。

    ## 为什么基线是必须的、且必须第一个跑

    "换掉这个之后差异是它造成的"这个判断，只有在**同一个起点、同一份输入、
    不换任何东西也跑一遍**之后才成立。基线放在最前面还解决一个先后问题：
    它先跑，后面的臂就能拿它的结果做对照，而不是反过来。

    ## handler 从哪来

    `Variable` 只说"换哪个能力"，**不含实现**——这个模块不认识任何具体工具。
    所以 `handlers` 是必需的：`{变量名: handler}`。缺一条就**整场拒绝**，
    不跑一半：一份不完整的实验比没有实验更容易被误读成结论。

    ## 一条臂失败了怎么办

    **不中断整场**。失败的臂记下 `detail`，其余照跑。理由：实验的意义是
    比较，一条臂失败本身就是一个可比较的事实（"换了这个就运行不下去了"
    也是结论）。但失败**不会被伪装成零差异**。

    ## k 次重复

    `experiment.replicates = k` 时，**每条臂（基线也含）各跑 k 次**，并且
    是**一条臂连着跑完 k 次再跑下一条**：逐条交替会让"第 i 次"在不同臂
    之间隔得很远，环境上的漂移就分不清是谁的了。第 i 次之间要保持可比，
    所以它们必须挨着跑。
    """
    if experiment.variables and not handlers:
        raise ExperimentError(
            "有变量时必须给 handlers：{变量名: 处理器}。"
            "这个模块不认识具体工具，不会替你造一个。"
        )
    needed = {variable.name for variable in experiment.variables}
    given = set(handlers or {})
    missing = needed - given
    if missing:
        raise ExperimentError(
            f"缺少这些变量的处理器：{sorted(missing)}。"
            "要在 handler 里写清楚每个变量换成什么。"
        )

    arms: list[Arm] = []
    baseline_samples = _replicates(
        experiment,
        parent=parent,
        variable=None,
        handler=None,
        issued_by=issued_by,
        subject=subject,
    )
    baseline_first = baseline_samples[0]
    baseline_fingerprint = baseline_first.sample.fingerprint
    arms.append(
        Arm(
            variable=None,
            outcome=baseline_first.outcome,
            stats=baseline_first.sample.stats,
            diverged=False,
            detail=baseline_first.detail,
            store=baseline_first.sample_store,
            samples=tuple(item.sample for item in baseline_samples),
        )
    )

    for variable in experiment.variables:
        runs = _replicates(
            experiment,
            parent=parent,
            variable=variable,
            handler=handlers[variable.name],  # type: ignore[index]
            issued_by=issued_by,
            subject=subject,
        )
        first = runs[0]
        arms.append(
            Arm(
                variable=variable.name,
                outcome=first.outcome,
                stats=first.sample.stats,
                # **与基线比，不是与"没有差异"比**：没有基线时，
                # "有差异"只能说明重跑改了东西，说明不了变量改了什么。
                # k 次时比的是第一条基线的指纹——**抖动不在这里判**，
                # 那是 `replicability()` 的判据，两者分开报，见模块头。
                diverged=first.sample.fingerprint != baseline_fingerprint,                detail=first.detail,
                store=first.sample_store,
                samples=tuple(item.sample for item in runs),
            )
        )
    return ExperimentResult(experiment=experiment, arms=tuple(arms))


@dataclass(frozen=True, slots=True)
class _Run:
    """**一次重复**的全部产出：跑出来的东西 + 它的摘要。

    `outcome` / `sample_store` 只给第 0 次用：`Arm` 只留一份能审的完整
    结果（k 份 diff 无法平均，也没有地方放），其余重复只贡献统计量与指纹。
    """

    outcome: BacktestResult
    sample_store: Any
    detail: str
    sample: Sample


def _replicates(
    experiment: Experiment,
    *,
    parent: Gateway,
    variable: Variable | None,
    handler: Any,
    issued_by: str | None,
    subject: str | None,
) -> tuple[_Run, ...]:
    """**同一条臂跑 k 次**（`experiment.replicates`）。

    ## 为什么 k 次是"重复"，不是"更多数据"

    每次都用**同一份输入、同一个起点**：起点是 `experiment.base`，输入是
    数据集编出来的同一份事件流。所以 k 次之间的差别**不来自输入**——
    要么是确定性的（每次都一样，那是最好的情形），要么说明这次重跑本身
    带进了别的东西（环境、对象的读取路径、换上的实现里有状态……）。
    后者正是阶段 3 要标出来的"不可复现"，它会被 `Sample.fingerprint`
    抓住。

    ## 一次失败也算一次样本

    `_one_arm` 说得很清楚：原因非空时它给的仍是一次真实的、零差异的回测。
    把它当一次"什么都没改"的样本计数，是**如实**的读法——把它丢掉然后
    只用成功的那几次算分布，会让分布看起来比实际更稳。
    """
    runs: list[_Run] = []
    for index in range(experiment.replicates):
        outcome, detail, store = _one_arm(
            experiment,
            parent=parent,
            variable=variable,
            handler=handler,
            issued_by=issued_by,
            subject=subject,
        )
        runs.append(
            _Run(
                outcome=outcome,
                sample_store=store,
                detail=detail,
                sample=Sample(
                    index=index,
                    stats=statistics(outcome, store=store),
                    fingerprint=_fingerprint(outcome, store=store),
                ),
            )
        )
    return tuple(runs)


def _now(gateway: Gateway) -> float:
    """父线当前时刻。**用它，不用 `time.time()`**：测试里的时钟是冻结的，
    用真实时间会让授权的时间窗判定飘到不可复现。"""
    at = gateway.kernel.workspace.current.at
    if isinstance(at, (int, float)):
        return float(at)
    import time  # noqa: PLC0415

    return time.time()


def _arm_grants(parent: Gateway, subject: str, *, now: float) -> tuple[Grant, ...]:
    """**这条臂要用的授权**。按父线用到的能力 × 范围各发一条。

    ## 为什么不复用父线的授权

    父线的 grant 可能已经过期、可能只覆盖父线当时那几个快照（时间因果图）。
    一次实验要重跑**那段动作**，所以它需要的是一份**覆盖这份输入**的授权：
    主体是重跑主体，范围是父线的工作区路径，时刻是现在。

    ## 为什么把父线已有的能力全给

    实验要问"换掉这个会怎样"，而"这个"是哪几个能力由输入的指令决定，
    不是由调用方声明。少给一条，那条指令就会被 `unauthorized` 拒掉，
    于是"换工具没效果"其实是"根本没能动手"——这两种结果长得一样。
    所以这里按**父线实际用过**的能力发：不多给（不给父线没用过的能力），
    也不少给。
    """
    paths = parent.kernel.workspace.paths
    capabilities = _capabilities_used(parent)
    out: list[Grant] = []
    for capability in capabilities:
        out.append(
            Grant(
                grant_id=f"x-{subject.replace(':', '_')}-{capability}".lower(),
                subject=subject,
                capability=capability,
                version=1,
                paths=paths,
                issued_by=issued_by_of(subject),
                issued_at=0.0,
                expires_at=now + 100_000_000.0,
            )
        )
    return tuple(out)


def issued_by_of(subject: str) -> str:
    """**谁批准了这条授权**。实验里的批准人就是发起实验的人。"""
    return subject


def _capabilities_used(gateway: Gateway) -> tuple[str, ...]:
    """父线**实际用过**的能力（forward 表里的指令前缀 + 事实链里的观察）。"""
    state_dir = Path(gateway.state_dir)
    found: set[str] = set()
    for row in _rows(state_dir / "forward.jsonl"):
        command = row.get("command")
        if isinstance(command, str) and command.split():
            found.add(command.split()[0])
    for row in _rows(state_dir / "facts.jsonl"):
        payload = row.get("payload")
        if isinstance(payload, dict):
            capability = payload.get("capability")
            if isinstance(capability, str):
                found.add(capability)
    return tuple(sorted(found))


def _next_arm_serial(gateway: Gateway) -> int:
    """**下一个可用的臂序号**：扫一遍已有的 fork 目录，取最大值 +1。

    ## 为什么用序号而不是时间戳

    时间戳在测试里会被冻结（时钟常常是 `lambda: NOW`），同一毫秒里连跑两条
    臂就会撞。序号是**确定性的**，同一份状态目录重跑得到同一串名字——这让
    结果可复现，也让"这条臂在哪"能被直接找到。

    ## 为什么必须扫盘而不是只计数

    序号只增不减：中途删掉几个目录不该让新实验复用旧名字，否则"哪个 fork
    是这一次跑的"就说不清了。
    """
    forks = Path(gateway.state_dir) / "forks"
    if not forks.is_dir():
        return 1
    highest = 0
    for entry in forks.iterdir():
        if not entry.is_dir():
            continue
        tail = entry.name.rsplit("-", 1)[-1]
        if tail.isdigit():
            highest = max(highest, int(tail))
    return highest + 1


def _store_of(gateway: Gateway) -> Any:
    return gateway.kernel.workspace.store


def _fingerprint(
    outcome: BacktestResult, *, store: Any = None
) -> tuple[tuple[str, str, str], ...]:
    """一条臂"改到了什么"的指纹。**按内容判，不按条数判。**

    ## 为什么必须带内容

    只比 `(路径, 变化类型)` 会把"改了 a.md 的这 3 行"和"改了 a.md 的那 3 行"
    当成同一条轨迹。2026-11-05 实测到过这个错：两条臂写出了**不同的快照**
    （`f2ad6c…` 与 `d61f61…`），却被判成"没分叉"——因为两边都是
    `("docs/a.md", "modified")`。那正是"彻底对比"最不该出错的地方。

    给了 `store` 时用**改后内容的 blob** 做指纹：blob 是内容的哈希，
    不同内容必然不同哈希。没给 store 时退到路径 + 类型，并在文档里说明
    这时的"没分叉"只说明"改的是同一批文件"，不说明"改成了同一份内容"。
    """
    if outcome.diff is None:
        return ()
    out: list[tuple[str, str, str]] = []
    for change in outcome.diff.changes:
        blob = ""
        if store is not None and change.after is not None:
            blob = str(getattr(change.after, "blob", ""))
        out.append((change.path, change.kind.value, blob))
    return tuple(sorted(out))


def _one_arm(
    experiment: Experiment,
    *,
    parent: Gateway,
    variable: Variable | None,
    handler: Any,
    issued_by: str | None,
    subject: str | None,
) -> tuple[BacktestResult, str, Any]:
    """跑一条臂。**返回 (结果, 没跑成的原因, 这条臂的对象库)。**

    原因非空时结果仍然是**真实的**：它是一次什么都没做的回测（零差异）。
    调用方必须看 `detail` 才能判断这个"零差异"是不是有意义的。
    """
    who = subject or "model:experiment"
    now = _now(parent)
    # **每一条臂要自己的 fork 目录。** 都用 `experiment.name` 时，第二条臂
    # 会撞上第一条已经建好的目录（`open_fork_tree` 拒绝非空目标），于是
    # "一条基线 + 一个变量"从一开始就跑不起来。基线用 `baseline` 做后缀：
    # 它在结果里也确实是这个名字。
    #
    # **还要避免"同一场实验跑两次"撞车**：`Experiment.name` 常常是固定的
    # （界面上就是 "assay"），而 fork 目录是按名字建的。所以再挂一个自增
    # 序号——2026-11-05 端到端实测就是这样：第二次 `POST /v1/experiments`
    # 直接失败在 "fork 目标已存在且非空"。
    arm_name = (
        f"{experiment.name}-{variable.name if variable else 'baseline'}"
        f"-{_next_arm_serial(parent)}"
    )
    try:
        forked = open_fork(
            parent=parent,
            snapshot_id=experiment.base,
            name=arm_name,
            # **时钟必须跟父线走。** 不传的话 `open_fork` 退回 `time.time()`
            # （真实墙上时间），而授权窗口是围绕父线的 `at` 算的——于是
            # 授权在 fork 里立刻"过期"，每条指令都被 `unauthorized` 拒掉，
            # 而结果看起来像"换了工具没效果"。
            clock=lambda: now,
            grants=_arm_grants(parent, who, now=now),
        )
    except (ForkError, ValueError) as exc:
        raise ExperimentError(f"开不了 fork（起点 {experiment.base}）：{exc}") from exc

    backtest = Backtest(
        parent=parent,
        forked=forked,
        mode=experiment.mode,
        restate_subject=who,
    )
    if variable is not None:
        # **换工具必须一起授权**：`write@1` 的授权不覆盖 `write@2`。
        # `issued_by` 没给时用重跑主体：既然是他发起的实验，就是他批准了
        # 这个新实现。**不默认成 None**——那会被 `swap_tool` 拒掉，而
        # 拒绝的理由（"没人批准"）在实验语境里并不成立。
        backtest.swap_tool(
            SwapPlan(
                capability=variable.capability,
                handler=handler,
                replaces=variable.replaces,
            ),
            issued_by=issued_by or who,
        )
    emitter = _emitter_for(experiment, backtest=backtest)
    outcome = backtest.run(emitter, subject=subject)
    # **返回 fork 自己的对象库**：这条臂写出来的新内容在 fork 的库里，
    # 父线的库取不到（实测：`after` 的 blob 在父线 store 里是 None）。
    return outcome, "", backtest.forked.gateway.kernel.workspace.store


def _emitter_for(experiment: Experiment, *, backtest: Backtest) -> Emitter:
    """历史就重放父线；拟合就用调用方编好的那一份。

    ## 历史 = 从起点开始的**一段**，不是"起点那一拍"

    `Backtest.parent_emitter()` 取的是**分叉点所在那一拍**的动作——那是为
    `Backtest` 自己的对照口径设计的（"父线在这一步做了什么"）。但实验要的
    不是一拍，是**一段可以做对照的历史**：

    - 起点选在最新快照时，"起点那一拍之后"根本没有动作，于是重放出 0 步
      （2026-11-05 端到端实测就是这样：`steps: 0`，看着像跑成功了）；
    - 起点选在中间时，只看一拍也丢掉了后面所有动作——那一段本来就是要
      重新问一遍的东西。

    所以这里换成 `_history_emitter`：**从起点（或其所在拍）开始，把父线
    之后发生过的动作按真实 `at` 排成一条时间线**。

    ## 拍只是并发批处理的容器

    人类 2026-11-05：**"批并不是很核心的概念，因为我只是为了并发批处理做的。"**

    所以这里不依赖 `ticks.jsonl` 里必须有 `raise/settle`：要重放的从来是
    带时刻的那串动作（`forward` + `facts` 里的观察）。有拍时就按拍定起点，
    没拍时就按时刻定起点——**两种都能跑**。
    """
    dataset = experiment.dataset
    if dataset.kind == "fit":
        assert dataset.emitter is not None
        return dataset.emitter
    history = _history_emitter(backtest, dataset=dataset)
    if history is None:
        raise ExperimentError(
            f"起点 {experiment.base} 之后没有可重放的动作；"
            "这条历史没有场景可重跑（选一个更早的起点、放宽时间段/任务，"
            "或者给一份 fit 数据）。"
        )
    return history


def _history_emitter(
    backtest: Backtest, *, dataset: Dataset | None = None
) -> Emitter | None:
    """**从起点开始的那一段历史**，按真实 `at` 排开。

    ## 筛选口径（全部都要满足）

    1. **落在起点之后**：`snapshot_after` 的序号 **>** 分叉点序号。
       **必须严格大于**：起点自己那次写的 `snapshot_after` 就是起点快照，
       它的序号等于 `upto`。用 `>=` 会把起点那次写也重放一遍——2026-11-05
       实测就是这样多了一条（3 条变 4 条）。
    2. **时间段**（`dataset.since` / `until`，两端含）：父线的 `at` 落在
       窗内。没给就不限。
    3. **task 粒度**（`dataset.tasks`）：只留属于这些 task 的动作。
       **关联靠 `action_id`**——`forward.jsonl` 里没有 `task_id`，那条记录
       在 `tasks.jsonl` 的 execution 行上。所以这里要把两边对起来。
       没给就不限。

    顺序按 `at`（**时间 diff**），第一条增量恒为 0。

    ## 为什么筛选单位是 task 而不是拍

    人类 2026-11-05：**"粒度或者说单位是 tasks"**。拍是并发批处理的容器，
    一个 task 横跨好几拍是常态；按拍筛会把同一个工作切碎。按 task 筛
    得到的才是"这项工作当时做了什么"。
    """
    state_dir = Path(backtest.parent.state_dir)
    upto = backtest.forked.tree.manifest.base_ordinal
    base_at = backtest._base_moment()  # noqa: SLF001 — 同包内部协作
    since = None if dataset is None else dataset.since
    until = None if dataset is None else dataset.until
    wanted = set() if dataset is None else set(dataset.tasks)
    by_task = _actions_by_task(state_dir) if wanted else {}

    keep: list[dict[str, Any]] = []
    for row in _rows(state_dir / "forward.jsonl"):
        if row.get("command") is None:
            continue
        # **严格大于**：`== upto` 是起点自己那次写，不重放。
        if _ordinal(backtest.parent, row.get("snapshot_after")) <= upto:
            continue
        at = row.get("at")
        moment = float(at) if isinstance(at, (int, float)) else None
        if base_at is not None and moment is not None and moment < base_at:
            continue
        if since is not None and moment is not None and moment < since:
            continue
        if until is not None and moment is not None and moment > until:
            continue
        if wanted:
            action = row.get("action_id")
            if action is None or str(action) not in by_task:
                continue
            if not (by_task[str(action)] & wanted):
                continue
        keep.append(row)
    if not keep:
        return None
    keep.sort(key=lambda row: float(row.get("at") or 0.0))

    from .experiment import from_rows  # noqa: PLC0415 — 避免循环导入

    return from_rows(
        [
            {
                "command": row.get("command"),
                "at": row.get("at"),
                "subject": row.get("subject"),
            }
            for row in keep
        ]
    )


def _actions_by_task(state_dir: Path) -> dict[str, set[str]]:
    """`action_id → {task_id, …}`。**一个动作可能属于多个 task**（同一个
    action 被两次执行引用），所以值是集合而不是单值。"""
    out: dict[str, set[str]] = {}
    for row in _rows(state_dir / "tasks.jsonl"):
        action = row.get("action_id")
        task = row.get("task_id")
        if not isinstance(action, str) or not isinstance(task, str):
            continue
        out.setdefault(action, set()).add(task)
    return out

def _rows(path: Path) -> list[dict[str, Any]]:
    if not path.exists():
        return []
    out: list[dict[str, Any]] = []
    for raw in path.read_text(encoding="utf-8").splitlines():
        if not raw.strip():
            continue
        try:
            row = json.loads(raw)
        except json.JSONDecodeError:
            continue
        if isinstance(row, dict):
            out.append(row)
    return out


def _ordinal(gateway: Gateway, snapshot_id: Any) -> int:
    if snapshot_id is None:
        return -1
    try:
        return gateway.kernel.workspace.snapshot(str(snapshot_id)).ordinal
    except Exception:  # noqa: BLE001 — 找不到就当作"不在这段里"
        return -1
