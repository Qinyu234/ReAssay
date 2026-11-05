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
from enum import Enum
from pathlib import Path
from typing import Callable, Mapping, Sequence

from .command import CommandError, parse_command
from .commands import CommandLog, JSONLCommandLog
from .emitter import Axis, Emitter, ScheduleDelta, compare_schedules
from .fork import (
    Claim,
    Conclusion,
    ForkError,
    ForkTree,
    StackedObjectStore,
    check_fork_name,
    fork_name,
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
from .session import Handler, HandlerContext, HandlerResult, Kernel, Result, Source
from .state import SnapshotDiff
from .tasks import TaskLog
from .tick import TickLog
from .timeline import StatePaths

__all__ = [
    "Backtest",
    "BacktestResult",
    "Forked",
    "Mode",
    "NotReproducible",
    "SwapPlan",
    "fork_grants",
    "open_fork",
    "read_forks",
]


class Mode(str, Enum):
    """**replay 与 explore**：两种重跑，同一次 fork，一条判据。

    定义见 [00-product](../../docs/00-product.md) §7.1。一句话：

    | | replay | explore |
    |---|---|---|
    | 回答 | "当时到底发生了什么" | "换掉这个会怎样" |
    | 只读工具的输出 | **沿用父线记录的那一份** | **重新取一次** |
    | 允许换工具 | **不许** | 允许 |
    | 有差异时 | `ReplayDivergence`（告警） | 差异就是证据，去归因 |
    """

    REPLAY = "replay"
    EXPLORE = "explore"


class NotReproducible(Exception):
    """**复现失败**：`replay` 模式下重跑与父线不一致。

    这不是"结论"，是**告警**：说明这条历史不能被重新问一遍，所以任何基于它的
    归因都不可信。人类 2026-11-04 的价值排序第 2 项：
    **宁可说"复现不了"，不要给一个看起来干净的假结果。**

    **不叫 `ReplayDivergence`**：`session.ReplayDivergence` 已经是"重建 forward 表
    时状态目录坏了"。那个是存储层的事，这个是回测层的事，同名会让人以为是同一个。
    """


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
    not_before: float | None = None,
) -> tuple[Grant, ...]:
    """重跑者要的那几条授权。**回测不跳过授权**——它只是把授权发得明确。

    **`version` 是授权的一部分**（人类 2026-11-04："授权是匹配版本"）。
    给 `1` 授权的是原始实现；换过工具之后要给**新版本**再发一次
    （`version=2`）——旧授权不会自动覆盖新实现，这是审计要的。

    ## 时刻必须与世界用同一个钟

    `now` 省略时取**真实当前时刻**。但这只在仓库时钟也是真实时钟时才对得上：

    授权还要过**时间因果图**（`grant.issued_at` 不得晚于它所解释的快照时刻）。
    若仓库是用固定时钟造的（测试与回放都是），真实时刻会**晚于**那个世界——
    于是授权被判 `not_causal`，回测全被拒，看起来像"换的工具不行"。

    所以调用方知道世界的时间时，应当传 `now=<仓库时钟>`，或者传 `not_before`
    （"这条授权必须早于这个时刻生效"）让这里退到它之前。
    """
    base = time.time() if now is None else now
    # **`>=` 不是 `>`**：`now` 恰好等于分叉点时这条授权仍然"晚于"它要解释的那份
    # 世界（同一时刻签的授权不能解释同一时刻的快照，因果图判的是严格先后），
    # 用 `>` 会漏掉这个边界，然后整轮回测全被 `not_causal` 拒掉——而报错看起来
    # 像"换的工具不行"。2026-11-05 的变异测试把它活了下来，这条边界才被补上。
    if not_before is not None and base >= not_before:
        # **退到世界之前**：授权要能解释那个快照，就必须签在它之前。
        base = not_before - 1.0
    at = base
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
    # **名字先校验、再建树**：`open_fork_tree` 会自己再校验一次（单一落点），
    # 这里提前一步是为了让"名字不合法"在动磁盘之前就失败。
    clean = check_fork_name(name) if name is not None else fork_name(snapshot_id)
    tree = open_fork_tree(
        parent_state=parent_dir,
        base_snapshot=base,
        paths=parent.kernel.workspace.paths,
        created_at=now,
        name=clean,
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
    mode: Mode = Mode.EXPLORE
    """这次是复现还是探索。**结论能不能算证据，先看这一栏**（00-product §7.1）。"""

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
    """**闭环驱动**。一次回测 = 一棵 fork + 一次重跑 +（可选）换工具 + 一次归因。"""

    parent: Gateway
    forked: Forked
    axis: Axis = Axis.TICK
    swaps: tuple[SwapPlan, ...] = ()
    results: tuple[Result, ...] = ()
    restate_subject: str = "model:backtest"
    """重跑时以谁的身份提交。**它也必须是授权的 subject**（授权按主体精确匹配）。"""
    mode: Mode = Mode.EXPLORE
    """**replay 还是 explore**（[00-product](../../docs/00-product.md) §7.1）。

    默认 `EXPLORE`：会换工具的才是回测的常态。`REPLAY` 是"先证明这条历史
    可复现"的那一步，**换工具在它里面被拒**（那是两件不同的事，
    混在一起会让"复现不了"和"换了工具所以不同"分不开）。"""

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
        if self.mode is Mode.REPLAY:
            # **replay 不许换工具**：它问的是"当时发生了什么"，换掉实现就答不了
            # 那个问题了。要换就去 `Mode.EXPLORE`——两者混在一起，
            # "复现不了"和"换了工具所以不同"就分不开了（00-product §7.1）。
            raise ForkError(
                "replay 模式不允许换工具；换工具属于 explore（见 00-product §7.1）。"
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
        """按模式事件把整段重跑一遍。**每一条 act 都走 `Gateway.accept`。**

        `replay` 与 `explore` 的差别只有一处、且**在提交之前**：只读观察的输出
        从哪儿来。见 `_pin_observations`。
        """
        gateway = self.forked.gateway
        if self.mode is Mode.REPLAY:
            self._pin_observations()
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

    def _pin_observations(self) -> None:
        """**replay：把只读工具钉回父线记录的那一份输出。**

        ## 为什么不能只是"再跑一遍"

        只读工具的输出就是**外部输入的样本**（[00-product](../../docs/00-product.md) §7.1）。
        `read` 今天读到的字节明天可能不同——文件被改过、上游换过版本、
        甚至只是**换了个工具实现**。若 replay 时重新取，跑出来的"复现"
        其实是一次新的探索，而它会被贴上"可复现"的标签。

        所以 replay 换掉每个只读能力的处理器：**不读工作区，直接按父线那次
        记录的 `artifact`（blob id）从对象库取回内容**。对象库只增不改，
        所以同一 artifact 永远同一份字节——这就是"沿用"的物理保证。

        ## 为什么走新版本而不是覆盖

        与 `swap_tool` 同一个理由：注册表不让同一 `(名字, 版本)` 登记两次。
        被钉住的是 `read@2`，`read@1` 仍然指"真的去读"——**父线的语义不被改写**。

        ## 找不到父线记录时

        `NotReproducible`：这条历史里没有那次观察的落点。**不猜、不退回重新读**。
        """
        store = self.forked.gateway.kernel.workspace.store
        kernel = self.forked.gateway.kernel
        upto = self.forked.tree.manifest.base_ordinal
        ordinals = {
            snapshot.snapshot_id: snapshot.ordinal
            for snapshot in self.parent.kernel.workspace.history()
            if snapshot.ordinal <= upto
        }
        for capability, artifact in _observation_artifacts(
            Path(self.parent.state_dir) / "facts.jsonl",
            snapshot_ordinals=ordinals,
        ).items():
            try:
                registered = kernel.registry.get(capability)
            except Exception:  # noqa: BLE001 — 父线有此能力、本线没有：不强行钉
                continue
            if registered.mutates:
                continue

            def _pinned(
                context: HandlerContext,
                *,
                blob: str = artifact,
            ) -> HandlerResult:
                try:
                    data = store.get(blob).data
                except Exception as exc:  # noqa: BLE001 — 父线的对象不在库里
                    raise NotReproducible(
                        f"父线记录的内容 {blob} 在对象库里取不到（{exc}）；"
                        "这条历史没法按原样复现。"
                    ) from exc
                return HandlerResult(
                    detail=f"replayed {context.capability.name} {context.request.target}",
                    data=data,
                    artifact=blob,
                )

            pinned = replace(registered, version=registered.version + 1)
            kernel.register(pinned, _pinned)

    def check_reproducible(self, outcome: BacktestResult) -> None:
        """**replay 的判据**：有任何差异就不是可复现，抛 `NotReproducible`。

        "差异"包括两种，**都算**：

        - **内容**：`diff` 非空（世界变了，或本来该变的没变）；
        - **调度**：`schedule.content_equal` 为假（有对方没有的事件）。

        只有增量不同（`timing`）**不算**不可复现：机器快慢不是历史问题。
        但也**不会**被悄悄吞掉——`schedule.timing` 照样出现在结果里。

        **没有调度可比时也不算通过**：`schedule is None` 意味着父线没记过拍、
        或 fork 没记过拍。那时"可复现"这句话**没有被验证过**，
        所以 replay 必须把它当失败——宁可说"证明不了"，不要默认通过。
        """
        if self.mode is not Mode.REPLAY:
            raise ForkError("check_reproducible 只对 replay 模式有意义。")
        if outcome.diff is not None and outcome.diff.changes:
            raise NotReproducible(
                f"replay 产生了 {len(outcome.diff.changes)} 处差异"
                f"（{', '.join(change.path for change in outcome.diff.changes)}）；"
                "这条历史不可复现，不能据此归因。"
            )
        if outcome.schedule is None:
            raise NotReproducible(
                "父线或本线没有记录拍，调度层无从比较；"
                "这条历史未被证明可复现（不能默认通过）。"
            )
        if not outcome.schedule.content_equal:
            raise NotReproducible(
                "replay 的事件流与父线不同"
                f"（父线多 {len(outcome.schedule.only_in_parent)} 条，"
                f"本线多 {len(outcome.schedule.only_in_fork)} 条）；"
                "这条历史不可复现，不能据此归因。"
            )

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
        """**唯一被认作闭环的入口。** 重跑 + diff + 归因，一次性交齐。

        `replay` 模式下**多一道闸**：结果必须可复现，否则抛 `NotReproducible`——
        复现失败的运行**不出结论**（[00-product](../../docs/00-product.md) §7.1：
        宁可说"复现不了"，不要给一个看起来干净的假结果）。
        """
        self.rerun(emitter, subject=subject)
        outcome = self.finish(detail=detail)
        parent_emitter = self.parent_emitter()
        fork_emitter = self.fork_emitter()
        schedule = (
            None
            if parent_emitter is None or fork_emitter is None
            else compare_schedules(parent_emitter, fork_emitter)
        )
        result = BacktestResult(
            fork=outcome.fork,
            base_snapshot=outcome.base_snapshot,
            result_snapshot=outcome.result_snapshot,
            children=outcome.children,
            diff=outcome.diff,
            schedule=schedule,
            conclusion=outcome.conclusion,
            results=outcome.results,
            mode=self.mode,
        )
        if self.mode is Mode.REPLAY:
            self.check_reproducible(result)
        return result

    # ------------------------------------------------------------- 事件源

    def parent_emitter(self) -> Emitter | None:
        """父线在**分叉点这一拍、且快照不早于分叉点**的模式事件。没有就 `None`。

        ## 对齐口径

        比较的对象是**从分叉点开始的那一步**。所以父线的参照是：

        - 落在分叉点所在拍（`_base_tick`）里的；
        - 且**快照序号不低于分叉点**的动作——分叉点之前的写不重跑，
          它们只是 fork 的起点状态。

        只按拍取会多算：一拍里可能先写过（进 forward），分叉点却在写之前。
        那样父线会多出一条 `write`，而它与复现无关。

        ## 观察不受快照序号约束

        只读观察不改快照，所以"快照序号"对它们没有意义。它们在**这一拍里、
        时刻不早于分叉点**就是可重跑的——分叉点之前那些早期的读不属于这一步。
        """
        workspace = self.parent.kernel.workspace
        upto = self.forked.tree.manifest.base_ordinal
        base_tick = self._base_tick()
        if base_tick is None:
            return None
        base_at = self._base_moment()
        rows = [
            row
            for row in _read_jsonl(Path(self.parent.state_dir) / "forward.jsonl")
            if _as_int(row.get("tick")) == base_tick
            and _ordinal_of(workspace, row.get("snapshot_after")) >= upto
        ]
        ordinals = {
            snapshot.snapshot_id: snapshot.ordinal
            for snapshot in workspace.history()
            if snapshot.ordinal <= upto
        }
        observations = [
            row
            for row in _observations(Path(self.parent.state_dir) / "facts.jsonl")
            if ordinals.get(str(row.get("snapshot"))) is not None
            and (base_at is None or float(str(row.get("at", 0.0))) >= base_at)
        ]
        ticks = tuple(
            row
            for row in _read_jsonl(StatePaths(self.parent.state_dir).ticks)
            if _as_int(row.get("tick")) == base_tick
        )
        if not ticks:
            return None
        return Emitter.from_ticks(
            ticks=ticks,
            forwards=tuple(rows),
            observations=tuple(observations),
            axis=self.axis,
        )

    def _base_moment(self) -> float | None:
        """分叉点那一刻。取不到就 `None`（老快照没有 `at`）。"""
        try:
            return self.forked.tree.base.at
        except Exception:  # noqa: BLE001 — 快照 shape 不对时按"不知道"处理
            return None

    def _base_tick(self) -> int | None:
        """分叉点快照落在父线第几拍。

        父线一拍起跳时记下 `snapshot`；分叉点若是某拍的起跳快照，那一拍就是它。
        **找不到就 `None`**（分叉点不在任何拍上：例如父线只写过、没起过拍）。
        """
        for tick in self.parent.ticks():
            if tick.snapshot == self.forked.tree.manifest.base_snapshot:
                return tick.index
        return None

    def fork_emitter(self) -> Emitter | None:
        rows = _read_jsonl(self.forked.state_dir / "forward.jsonl")
        observations = _observations(
            Path(self.forked.state_dir) / "facts.jsonl"
        )
        # **整张表都给它**：`_tick_spans` 要靠 liftoff + landed 两行才算出一拍区间。
        ticks = tuple(_read_jsonl(self.forked.ticks_path))
        if not ticks:
            return None
        return Emitter.from_ticks(
            ticks=ticks,
            forwards=tuple(rows),
            observations=tuple(observations),
            axis=self.axis,
        )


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


def _observations(facts_path: Path) -> list[dict[str, object]]:
    """事实链里的 `OBSERVATION` 行，**整理成模式事件源要的形状**。

    `Observations` 不进 forward 表，所以调度比较必须从事实链里取它们。
    这里只做形状搬运，不改语义：

    ```text
    事实行 {kind, snapshot, payload:{capability,target}, at}
      → 事件源行 {command: "<capability> <target>", subject, at, tick: None}
    ```

    `tick` 给 `None`：事实链不记拍号，而这个函数也不猜——把观察挂到哪一拍
    由 `Emitter.from_ticks` 按 `at` 的顺序决定（它本来就把同一拍里的动作
    按 `at` 排序）。
    """
    if not facts_path.exists():
        return []
    out: list[dict[str, object]] = []
    for lineno, raw in enumerate(
        facts_path.read_text(encoding="utf-8").splitlines(), start=1
    ):
        if not raw.strip():
            continue
        try:
            row = json.loads(raw)
        except json.JSONDecodeError as exc:
            raise ValueError(f"{facts_path}:{lineno} 不是合法 JSON：{exc}") from exc
        if not isinstance(row, dict) or str(row.get("kind")) != "observation":
            continue
        # **`payload` 是 JSON 文本，不是对象**：`_payload()` 把它序列化成一串
        # 写进事实链（事实链只存字符串）。不先解它，这里会静默地什么都取不到。
        payload = row.get("payload")
        if isinstance(payload, str):
            try:
                payload = json.loads(payload)
            except json.JSONDecodeError:
                continue
        if not isinstance(payload, dict):
            continue
        capability = payload.get("capability")
        target = payload.get("target")
        if not isinstance(capability, str) or not isinstance(target, str):
            continue
        out.append(
            {
                "command": f"{capability} {target}".strip(),
                "subject": row.get("subject"),
                "at": row.get("at"),
                "tick": None,
                "snapshot": row.get("snapshot"),
            }
        )
    return out


def _observation_artifacts(
    facts_path: Path, *, snapshot_ordinals: Mapping[str, int]
) -> dict[str, str]:
    """父线上**分叉点之前**每个只读能力最后一次观察的 artifact（blob id）。

    ## 为什么从事实链里取，而不是从 forward 表

    forward 表只记**改了世界**的动作（`commands.py` 头注释：`no_change` 不进两张表）。
    只读观察不改世界，所以它只在**事实链**里有一行 `OBSERVATION` 事实，
    带着 `artifact`——而 `read` 的 artifact 正好是它读到的那个 blob。

    ## 为什么只取"最后一次"

    同一条路径被读多次、内容没变，artifact 相同；内容变了说明中间有写，
    而写会进 forward 表、由重跑本身复现。取最后一条即可，不必按时间重放
    每一次观察——**replay 复现的是世界，不是"重读了几遍"这件事**。

    ## 为什么要有 `snapshot_ordinals`

    fork 只继承**分叉点之前**的历史。分叉点之后父线读到的内容不属于这条线，
    拿它去钉等于让 fork 读到了未来。`snapshot_ordinals` 是"快照 id → 序号"，
    由调用方从父线工作区给；序号 > 分叉点的观察**一律不要**。
    """
    if not facts_path.exists():
        return {}
    out: dict[str, str] = {}
    for raw in facts_path.read_text(encoding="utf-8").splitlines():
        if not raw.strip():
            continue
        try:
            row = json.loads(raw)
        except json.JSONDecodeError:
            continue
        if not isinstance(row, dict):
            continue
        if str(row.get("kind")) != "observation":
            continue
        # **只认分叉点及之前的观察**：之后的属于父线的未来。
        if snapshot_ordinals.get(str(row.get("snapshot"))) is None:
            continue
        payload = row.get("payload")
        # 同一个坑：事实链里的 `payload` 是 JSON 文本。
        if isinstance(payload, str):
            try:
                payload = json.loads(payload)
            except json.JSONDecodeError:
                continue
        if not isinstance(payload, dict):
            continue
        blob = payload.get("artifact")
        capability = payload.get("capability")
        if not isinstance(blob, str) or not isinstance(capability, str):
            continue
        out[capability] = blob
    return out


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
