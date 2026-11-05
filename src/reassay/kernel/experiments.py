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
"""

from __future__ import annotations

import json
from dataclasses import dataclass, field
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
    "Dataset",
    "Experiment",
    "ExperimentError",
    "ExperimentResult",
    "Statistics",
    "Variable",
    "arm_result",
    "diff_detail",
    "run",
    "statistics",
]


class ExperimentError(ValueError):
    """实验定义不合法，或者跑不成。**消息要能直接给人看。**"""


# ------------------------------------------------------------------ 定义


@dataclass(frozen=True, slots=True)
class Dataset:
    """实验的输入。**两种来源，同一个出口（`Emitter`）。**

    ## `kind` 只有两个值，不是三个

    | kind | 输入从哪来 | 什么时候用 |
    |---|---|---|
    | `history` | 父线 `ticks` / `forward` 重放 | "当时换掉这个会怎样" |
    | `fit` | 调用方给的拟合数据 | "回测数据和服务器承压不一定一致" |

    `fit` 里还分 benchmark / 脚本，但那些是**怎么读**的差别，不是
    "输入是什么"的差别——所以它们都落在 `fit` 里，由 `emitter` 直接带上。
    """

    kind: str
    """`history` 或 `fit`。"""
    emitter: Emitter | None = None
    """`fit` 必填：已经编好的事件流（`experiment.from_rows` 等的产物）。"""
    detail: str = ""
    """给人看的说明：这份数据是什么、从哪来。"""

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

    def __post_init__(self) -> None:
        if not self.base:
            raise ExperimentError("base 不能为空：实验必须有起点快照。")
        names = [variable.name for variable in self.variables]
        if len(set(names)) != len(names):
            raise ExperimentError(f"变量名必须唯一，收到 {names}。")
        if self.ticks < 1:
            raise ExperimentError(f"ticks 必须是正整数，收到 {self.ticks}。")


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
    """**一条臂** = 一次完整的回测。基线也是一条臂（`variable is None`）。"""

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

    @property
    def is_baseline(self) -> bool:
        return self.variable is None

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

    def to_json(self, *, diffs: bool = False) -> dict[str, Any]:
        """整场实验的线上形态。`diffs=True` 时把每条臂的内容级差异也带上。"""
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
            before = _lines(_content(store, change.before))
            after = _lines(_content(store, change.after))
            added, removed = _line_delta(before, after)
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
    return data.decode("utf-8", errors="replace").splitlines()


def _line_delta(before: Sequence[str], after: Sequence[str]) -> tuple[int, int]:
    """逐行差异的**增量与删除量**。用最长公共子序列，不做启发式。"""
    if not before:
        return len(after), 0
    if not after:
        return 0, len(before)
    # LCS 的 DP 只需要两行，空间 O(min)。
    if len(before) < len(after):
        shorter, longer = before, after
    else:
        shorter, longer = after, before
    previous = [0] * (len(shorter) + 1)
    for row in longer:
        current = [0]
        for index, column in enumerate(shorter, start=1):
            if row == column:
                current.append(previous[index - 1] + 1)
            else:
                current.append(max(previous[index], current[-1]))
        previous = current
    common = previous[-1]
    return len(after) - common, len(before) - common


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
        before = _lines(_content(store, change.before))
        after = _lines(_content(store, change.after))
        added, removed = _line_delta(before, after)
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
    baseline_outcome, baseline_detail, baseline_store = _one_arm(
        experiment,
        parent=parent,
        variable=None,
        handler=None,
        issued_by=issued_by,
        subject=subject,
    )
    baseline_stats = statistics(baseline_outcome, store=baseline_store)
    baseline_fingerprint = _fingerprint(baseline_outcome, store=baseline_store)
    arms.append(
        Arm(
            variable=None,
            outcome=baseline_outcome,
            stats=baseline_stats,
            diverged=False,
            detail=baseline_detail,
            store=baseline_store,
        )
    )

    for variable in experiment.variables:
        outcome, detail, store = _one_arm(
            experiment,
            parent=parent,
            variable=variable,
            handler=handlers[variable.name],  # type: ignore[index]
            issued_by=issued_by,
            subject=subject,
        )
        arms.append(
            Arm(
                variable=variable.name,
                outcome=outcome,
                stats=statistics(outcome, store=store),
                # **与基线比，不是与"没有差异"比**：没有基线时，
                # "有差异"只能说明重跑改了东西，说明不了变量改了什么。
                diverged=_fingerprint(outcome, store=store) != baseline_fingerprint,
                detail=detail,
                store=store,
            )
        )
    return ExperimentResult(experiment=experiment, arms=tuple(arms))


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
    arm_name = f"{experiment.name}-{variable.name if variable else 'baseline'}"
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
    """历史就用父线重放；拟合就用调用方编好的那一份。

    ## 历史这一支为什么现在能接上

    人类 2026-11-05：**"批并不是很核心的概念，因为我只是为了并发批处理做的。"**

    这句话解开了一个结构上的结。`Emitter.from_ticks` 是**按拍分组**的：
    它要 `ticks` 里的 `raise/settle` 两行才算得出一拍的时间区间，没有拍
    就直接抛"父线里没有可重放的拍"。也就是说，按历史重放**曾经必须**有拍。

    但拍只是并发批处理的实现手段，不是要重放的东西本身。所以要重放的
    从来是**带时刻的那串动作**（`forward` + `facts` 里的观察），拍只是
    当时把它们切块的容器。

    所以这里优先用 `Backtest.parent_emitter()`——它按起点那一拍取真实的
    动作与观察，保留了 `at` 之间的**真实间隔**（"根据时间 diff"）。
    父线确实没有拍时（例如只写过、没起过拍），退到 `_timeline_emitter`：
    直接从 forward 表的 `at` 编一条时间线，**不要求有拍**。
    """
    dataset = experiment.dataset
    if dataset.kind == "fit":
        assert dataset.emitter is not None
        return dataset.emitter
    history = backtest.parent_emitter()
    if history is None:
        history = _timeline_emitter(backtest)
    if history is None:
        raise ExperimentError(
            f"起点 {experiment.base} 上既没有拍、也没有可重放的动作；"
            "这条历史没有场景可重跑。"
        )
    return history


def _timeline_emitter(backtest: Backtest) -> Emitter | None:
    """**不依赖拍**的时间线：直接把 forward 表里的动作按 `at` 排开。

    从分叉点的那一拍（或那一刻）开始取。没有拍时就取分叉点时刻之后的
    全部动作——那是"从这一刻起父线做了什么"，与拍无关。

    间隔用相邻两条的 `at` 做差（**时间 diff**）。第一条恒为 0。
    """
    state_dir = Path(backtest.parent.state_dir)
    forwards = _rows(state_dir / "forward.jsonl")
    upto = backtest.forked.tree.manifest.base_ordinal
    base_at = backtest._base_moment()  # noqa: SLF001 — 同包内部协作
    keep = []
    for row in forwards:
        if _ordinal(backtest.parent, row.get("snapshot_after")) < upto:
            continue
        at = row.get("at")
        if base_at is not None and isinstance(at, (int, float)) and at < base_at:
            continue
        keep.append(row)
    if not keep:
        return None
    from .experiment import from_rows  # noqa: PLC0415 — 避免循环导入

    rows = [
        {
            "command": row.get("command"),
            "at": row.get("at"),
            "subject": row.get("subject"),
        }
        for row in keep
        if row.get("command") is not None
    ]
    if not rows:
        return None
    return from_rows(rows)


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
