"""回测：**闭环的唯一实现处**。快照 → fork → 换工具 → 重跑 → diff → 归因。

## 这个模块存在的理由

[00-product](../docs/00-product.md) §6：

> **跑通一次完整闭环：快照 → fork → 换工具 → 重跑 → diff → 归因。
>   哪怕只有一个只读工具、一个场景。闭环不通，不加任何新功能。**

所以这里不提供"半个闭环"的 API。每一步都能单独调用（调试用），但
`Backtest.run()` 是**唯一被认作闭环**的入口：它在返回前必须交出 diff，
差异非空时还必须交出**一条**归因结论。

## 三步的边界

| 步 | 做什么 | 不做什么 |
|---|---|---|
| `open_fork` | 从父线分叉点开一棵新工作区 | 不复制父线快照链（manifest 引用） |
| `swap_tool` | 换掉某个能力的处理器 | 不授权、不写盘（授权照旧走 grant） |
| `run` | 按模式事件重跑，然后 diff 与归因 | 不下"该选哪个"的结论（`Conclusion` 会拒） |

## 换工具：为什么是换处理器

一个能力在注册表里是 `(名字, 版本)` → 处理器。**换工具 = 换那个处理器**；
指令前缀保持不变，`SwapPlan.replaces` 只改**指令文本里怎么指它**。
所以"换工具"在下游看起来永远只是"同一批指令，不同实现"——这是能比的前提。

替换**不绕过任何判定**：范围、授权、CAS、逆元、两张表全部照旧。它是
`Kernel.register` 的合法用法（重登记同一能力即换处理器）。

## 拍从哪来

人类 2026-11-04：**"按照现有的 ticks 记录"**。所以 `rerun` 的拍边界来自
`Emitter`（它由父线的 ticks 拼出来），不是 fork 自己另发明一套节律。
fork 的 `ticks.jsonl` 序号**从 0 起**——它是这棵树自己的拍号，与父线拍号不相减。
"""

from __future__ import annotations

import json
import time
from dataclasses import dataclass, field, replace
from pathlib import Path
from typing import Callable, Sequence

from .command import CommandError, parse_command
from .commands import CommandLog, JSONLCommandLog
from .emitter import Axis, Emitter, ScheduleDelta, compare_schedules
from .fork import (
    Claim,
    Conclusion,
    ForkError,
    ForkTree,
    StackedObjectStore,
    open_fork_tree,
    read_manifest,
    restore_fork_workspace,
)
from .grants import Grant
from .interface import Gateway
from .persist import (
    LooseObjectStore,
    PersistentActionJournal,
    PersistentFactLog,
    SnapshotLog,
)
from .session import Handler, Kernel, Result, Source
from .state import SnapshotDiff
from .tasks import TaskLog
from .tick import TickLog
from .timeline import StatePaths

__all__ = [
    "Backtest",
    "BacktestResult",
    "Forked",
    "SwapPlan",
    "fork_grants",
    "open_fork",
    "read_forks",
]


# ------------------------------------------------------------------ 换工具


@dataclass(frozen=True, slots=True)
class SwapPlan:
    """**换掉一个能力的实现。**"""

    capability: str
    handler: Handler
    replaces: tuple[str, ...] = ()
    """要把首词改写成 `capability` 的旧前缀（例如换掉 `read` 的实现但保留
    `read` 这个前缀时给空；旧指令写的是 `cat` 而新工具叫 `read` 时给 `("cat",)`）。"""
    description: str = ""

    def rewrite(self, text: str) -> str:
        """把一条旧指令改写成"换成新工具之后"的指令。**只改首词。**"""
        if not self.replaces:
            return text
        try:
            command = parse_command(text)
        except CommandError:
            return text
        if command.name not in self.replaces:
            return text
        rest = text.strip()[len(command.name) :].lstrip()
        return f"{self.capability} {rest}" if rest else self.capability


@dataclass(frozen=True, slots=True)
class Forked:
    """一棵已打开的可写 fork。**持有自己的内核、自己的拍、自己的两张表。**"""

    tree: ForkTree
    gateway: Gateway
    state_dir: Path

    @property
    def snapshot(self) -> str:
        return self.gateway.kernel.snapshot.snapshot_id

    @property
    def ticks_path(self) -> Path:
        """**fork 自己的拍号**：序号从 0 起，与父线拍号不相减。"""
        return StatePaths(self.state_dir).ticks


def fork_grants(
    *,
    subject: str,
    paths: Sequence[str],
    capabilities: Sequence[str],
    version: int = 1,
    issued_by: str = "human:backtest",
    now: float | None = None,
    ttl: float = 3600.0,
) -> tuple[Grant, ...]:
    """重跑者要的那几条授权。**回测不跳过授权**——它只是把授权发得明确。

    **`version` 是授权的一部分**（人类 2026-11-04："授权是匹配版本"）。
    给 `1` 授权的是原始实现；换过工具之后要给**新版本**再发一次
    （`version=2`）——旧授权不会自动覆盖新实现，这是审计要的。

    `now` 省略时取**当前时刻**，不是 0：`issued_at=0` 配上 `ttl` 秒会让授权
    在真实时钟下立刻过期，而那是一次很难看出来的失败（回测报"被拒"，
    看上去像"换的工具不行"）。
    """
    at = time.time() if now is None else now
    return tuple(
        Grant(
            grant_id="g-" + f"{capability}".replace(".", "_") + "-" + _rand(),
            subject=subject,
            capability=capability,
            version=version,
            paths=tuple(paths),
            issued_by=issued_by,
            issued_at=at,
            expires_at=at + ttl,
        )
        for capability in capabilities
    )


def open_fork(
    *,
    parent: Gateway,
    snapshot_id: str,
    name: str | None = None,
    clock: Callable[[], float] | None = None,
    grants: Sequence[Grant] = (),
) -> Forked:
    """**从父线的某个历史快照开一棵新工作区。**

    分叉点之后的一切都是新的：新的 `forward.jsonl`、新的 `ticks.jsonl`
    （序号从 0 起）、新的拒绝记录（父线的拒绝不进 fork）。**父线一个字节都不改。**
    """
    parent_dir = Path(parent.state_dir).resolve()
    base = parent.kernel.workspace.snapshot(snapshot_id)
    now = (clock or time.time)()
    tree = open_fork_tree(
        parent_state=parent_dir,
        base_snapshot=base,
        paths=parent.kernel.workspace.paths,
        created_at=now,
        name=name,
    )
    layout = StatePaths(tree.root)
    store = StackedObjectStore(
        own=LooseObjectStore(layout.objects),
        parent=LooseObjectStore(StatePaths(parent_dir).objects),
    )
    workspace, chain = restore_fork_workspace(
        tree=tree, store=store, clock=clock
    )
    layout.root.mkdir(parents=True, exist_ok=True)
    # **分叉点先写进自己的链**：fork 目录因此自解释——只看这一份也知道从哪来。
    # 它走 `anchor`，不走 `append`：fork 链的头不是 ordinal 0（那一段由 manifest 引用）。
    log = SnapshotLog(layout.snapshots)
    log.anchor(chain[0])
    commands: CommandLog = JSONLCommandLog(layout.forward, layout.reverse)
    kernel = Kernel(
        workspace,
        clock=clock,
        facts=PersistentFactLog(layout.facts),
        journal=PersistentActionJournal(layout.actions),
        commands=commands,
        # **逐写落快照**：fork 链很短，重开时要能停在任意中间态做对照。
        persist_snapshot=log.append,
    )
    for grant in grants:
        kernel.issue_grant(grant)
    gateway = Gateway(
        kernel,
        state_dir=layout.root,
        clock=clock if clock is not None else time.time,
        tasks=TaskLog(layout.tasks),
        ticks=TickLog(layout.ticks),
        index=None,
    )
    gateway._snapshot_log = log  # noqa: SLF001 — 与 `Gateway.open` 同一手法
    return Forked(tree=tree, gateway=gateway, state_dir=layout.root)


def read_forks(parent_state: str | Path) -> tuple[ForkTree, ...]:
    """列出父线上所有 fork。**按创建时间，不按名字。**"""
    root = Path(parent_state).resolve() / "forks"
    if not root.is_dir():
        return ()
    found: list[ForkTree] = []
    for child in root.iterdir():
        if not child.is_dir() or not (child / "manifest.json").exists():
            continue
        manifest = read_manifest(child)
        found.append(
            ForkTree(
                manifest=manifest,
                root=child,
                manifest_path=child / "manifest.json",
            )
        )
    return tuple(sorted(found, key=lambda item: item.manifest.created_at))


# ------------------------------------------------------------------ 结果


@dataclass(frozen=True, slots=True)
class BacktestResult:
    """一次回测的全部产出。**每条字段都能单独审。**"""

    fork: ForkTree
    base_snapshot: str
    result_snapshot: str
    children: int
    """fork 链比分叉点长了几条：这一次重跑真正产生了几个快照。"""
    diff: SnapshotDiff | None
    """`base → result` 的差异。`None` = 一个字节都没变。"""
    schedule: ScheduleDelta | None
    """**调度差异**（与内容差异分开报）。"""
    conclusion: Conclusion | None
    """**归因结论**。`None` 只出现在零差异时——那时没有可归因的东西。"""
    results: tuple[Result, ...] = ()

    @property
    def changed(self) -> bool:
        return self.diff is not None and bool(self.diff.changes)

    def to_json(self) -> dict[str, object]:
        return {
            "fork": self.fork.manifest.fork_id,
            "base_snapshot": self.base_snapshot,
            "result_snapshot": self.result_snapshot,
            "children": self.children,
            "changed": self.changed,
            "changes": (
                []
                if self.diff is None
                else [
                    {"path": change.path, "kind": change.kind.value}
                    for change in self.diff.changes
                ]
            ),
            "schedule": None if self.schedule is None else self.schedule.to_json(),
            "conclusion": None if self.conclusion is None else self.conclusion.to_json(),
            "results": [
                {
                    "status": item.status.value,
                    "refusal": item.refusal.value,
                    "detail": item.detail,
                    "snapshot": item.snapshot,
                }
                for item in self.results
            ],
        }


# ------------------------------------------------------------------ 闭环


@dataclass
class Backtest:
    """**闭环驱动**。一次回测 = 一棵 fork + 一次换工具 + 一次重跑 + 一次归因。"""

    parent: Gateway
    forked: Forked
    axis: Axis = Axis.TICK
    swaps: tuple[SwapPlan, ...] = ()
    results: tuple[Result, ...] = ()
    restate_subject: str = "model:backtest"
    """重跑时以谁的身份提交。**它也必须是授权的 subject**（授权按主体精确匹配）。"""

    # ------------------------------------------------------------- 换工具

    def swap_tool(
        self,
        plan: SwapPlan,
        *,
        issued_by: str | None = None,
        ttl: float = 3600.0,
    ) -> int:
        """把某个能力的处理器换成 `plan.handler`，并**为这个新版本发一条授权**。

        返回新登记的版本号。

        ## 为什么是新版本，不是覆盖

        `CapabilityRegistry` 不让同一 `(名字, 版本)` 登记两次——那是**故意的**：
        能力名字一旦发布，同一版本号指向两种行为，授权、forward 表、事实链里
        写的 `write@1` 就会指两件事。

        所以"换工具"= **登记一个新版本**（`write@2`），并把内核的处理器表指向它。
        旧版本不动：父线的 `write@1` 记录仍然指它当时那个实现——这正是
        可回测性要求的历史不变量。

        ## 为什么换工具要一起授权

        人类 2026-11-04：**"授权是匹配版本，准确来说是匹配授权的时间段和时间因果图。"**

        `write@1` 的授权**不覆盖** `write@2`。这是有意的：换了实现就是换了要
        批准的东西。所以 `swap_tool` 必须同时给出"谁批准了这个新实现"——
        `issued_by` 缺省时**拒绝**：一个没有批准人的新实现不应该被登记进回测。
        """
        if not issued_by:
            raise ForkError(
                "换工具要一起给出批准人（issued_by）："
                "授权按版本匹配，write@1 的授权不覆盖 write@2。"
            )
        kernel = self.forked.gateway.kernel
        current = kernel.registry.get(plan.capability)
        version = current.version + 1
        swapped = replace(current, version=version)
        kernel.register(swapped, plan.handler)
        if swapped.mutates:
            kernel.issue_grant(
                Grant(
                    grant_id="g-" + plan.capability.replace(".", "_") + "-" + _rand(),
                    subject=self.restate_subject,
                    capability=plan.capability,
                    version=version,
                    paths=tuple(self.forked.gateway.kernel.workspace.paths),
                    issued_by=issued_by,
                    issued_at=self._now(),
                    expires_at=self._now() + ttl,
                )
            )
        self.swaps = (
            *(item for item in self.swaps if item.capability != plan.capability),
            plan,
        )
        return version

    def _now(self) -> float:
        """fork 用的时钟。**授权的时间段与它同一个时钟**，不混两个来源。"""
        return float(self.forked.gateway._clock())  # noqa: SLF001

    def rewrite(self, text: str) -> str:
        """按已换的工具改写一条指令文本。**没换的照原样。**"""
        out = text
        for plan in self.swaps:
            out = plan.rewrite(out)
        return out

    # ------------------------------------------------------------- 重跑

    def rerun(
        self, emitter: Emitter, *, subject: str | None = None
    ) -> tuple[Result, ...]:
        """按模式事件把整段重跑一遍。**每一条 act 都走 `Gateway.accept`。**"""
        gateway = self.forked.gateway
        out: list[Result] = []
        open_tick = False
        for item in emitter.emissions():
            event = item.event
            if event.kind.value == "raise":
                gateway.liftoff(trigger=f"backtest:{self.forked.tree.manifest.fork_id}")
                open_tick = True
                continue
            if event.kind.value == "settle":
                if open_tick:
                    gateway.land()
                    open_tick = False
                continue
            if event.kind.value != "act" or event.command is None:
                # **拒绝不重放成动作**：拒绝是父线的结果，不是要重做的事。
                continue
            # **重跑主体默认是注册时那个**：授权的 subject 必须和它对上，
            # 否则每一步都会被 `subject_mismatch` 拒掉（那不是"工具不行"）。
            who = subject or event.subject or self.restate_subject
            result = gateway.accept(
                self.rewrite(event.command),
                user_id=who,
                source=Source.MODEL if who.startswith("model:") else Source.HUMAN,
            )
            out.append(result)
        if open_tick:
            gateway.land()
        self.results = (*self.results, *out)
        return tuple(out)

    # ------------------------------------------------------------- 归因

    def diff(self) -> SnapshotDiff | None:
        base = self.forked.tree.base_snapshot
        current = self.forked.snapshot
        if base == current:
            return None
        return self.forked.gateway.kernel.workspace.diff(base, current)

    def attribute(
        self, *, diff: SnapshotDiff | None, subject: str, detail: str = ""
    ) -> Conclusion | None:
        """从 diff 得出**一条**归因结论。零差异时没有可归因的东西，返回 `None`。

        `claim` 固定为 `attribution`：fork 不能下选择结论（`Conclusion` 会拒）。
        """
        if diff is None or not diff.changes:
            return None
        return Conclusion(
            claim=Claim.ATTRIBUTION,
            subject=subject,
            paths=tuple(change.path for change in diff.changes),
            snapshot=diff.after,
            detail=detail,
        )

    def subject(self) -> str:
        return ",".join(plan.capability for plan in self.swaps) or "backtest"

    def finish(self, *, detail: str = "") -> BacktestResult:
        """**收口**：diff + 归因，交给调用方。"""
        diff = self.diff()
        return BacktestResult(
            fork=self.forked.tree,
            base_snapshot=self.forked.tree.base_snapshot,
            result_snapshot=self.forked.snapshot,
            children=max(
                0,
                self.forked.gateway.kernel.workspace.current.ordinal
                - self.forked.tree.manifest.base_ordinal,
            ),
            diff=diff,
            schedule=None,
            conclusion=self.attribute(
                diff=diff, subject=self.subject(), detail=detail
            ),
            results=self.results,
        )

    def run(
        self, emitter: Emitter, *, subject: str | None = None, detail: str = ""
    ) -> BacktestResult:
        """**唯一被认作闭环的入口。** 重跑 + diff + 归因，一次性交齐。"""
        self.rerun(emitter, subject=subject)
        outcome = self.finish(detail=detail)
        parent_emitter = self.parent_emitter()
        fork_emitter = self.fork_emitter()
        schedule = (
            None
            if parent_emitter is None or fork_emitter is None
            else compare_schedules(parent_emitter, fork_emitter)
        )
        return BacktestResult(
            fork=outcome.fork,
            base_snapshot=outcome.base_snapshot,
            result_snapshot=outcome.result_snapshot,
            children=outcome.children,
            diff=outcome.diff,
            schedule=schedule,
            conclusion=outcome.conclusion,
            results=outcome.results,
        )

    # ------------------------------------------------------------- 事件源

    def parent_emitter(self) -> Emitter | None:
        """父线在**分叉点及之前**的那段模式事件。没有就 `None`（空父线）。"""
        workspace = self.parent.kernel.workspace
        upto = self.forked.tree.manifest.base_ordinal
        rows = [
            row
            for row in _read_jsonl(Path(self.parent.state_dir) / "forward.jsonl")
            if _ordinal_of(workspace, row.get("snapshot_after")) in range(0, upto + 1)
        ]
        ticks = tuple(
            row
            for row in _read_jsonl(StatePaths(self.parent.state_dir).ticks)
            if _at_most(row.get("tick"), upto)
        )
        if not ticks:
            # **父线没记过拍**：没有调度可比。`None` 比"编一个空 emitter"诚实。
            return None
        return Emitter.from_ticks(ticks=ticks, forwards=tuple(rows), axis=self.axis)

    def fork_emitter(self) -> Emitter | None:
        rows = _read_jsonl(self.forked.state_dir / "forward.jsonl")
        # `ticks.jsonl` 每次心跳一行：**落地的那一行**才算这一拍结束。
        ticks = tuple(
            row
            for row in _read_jsonl(self.forked.ticks_path)
            if str(row.get("phase", "")) == "landed"
        )
        if not ticks:
            return None
        return Emitter.from_ticks(ticks=ticks, forwards=tuple(rows), axis=self.axis)


# ------------------------------------------------------------------ 内部


def _rand() -> str:
    import secrets  # noqa: PLC0415 — 只在发 grant 时用

    return secrets.token_hex(6)


def _read_jsonl(path: Path) -> list[dict[str, object]]:
    if not path.exists():
        return []
    out: list[dict[str, object]] = []
    for lineno, raw in enumerate(
        path.read_text(encoding="utf-8").splitlines(), start=1
    ):
        if not raw.strip():
            continue
        try:
            row = json.loads(raw)
        except json.JSONDecodeError as exc:
            raise ValueError(f"{path}:{lineno} 不是合法 JSON：{exc}") from exc
        if isinstance(row, dict):
            out.append(row)
    return out


def _as_int(value: object) -> int | None:
    return None if value is None else int(str(value))


def _at_most(value: object, limit: int) -> bool:
    index = _as_int(value)
    return index is not None and index <= limit


def _ordinal_of(workspace: object, snapshot_id: object) -> int:
    """父线快照的序号。**取不到就是 -1**（不在那条链上）。"""
    if snapshot_id is None:
        return -1
    try:
        snap = workspace.snapshot(str(snapshot_id))  # type: ignore[attr-defined]
    except Exception:  # noqa: BLE001 — 不在链上/已被裁掉
        return -1
    return int(snap.ordinal)
