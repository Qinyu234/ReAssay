"""**MVP 闭环**：快照 → fork → 换工具 → 重跑 → diff → 归因。

[00-product](../../docs/00-product.md) §6 说这是唯一硬指标，所以这里的用例
不是在测零件，是在测**闭环能不能闭合**：每一步都必须真实发生，
而最后一步必须产出一条 `attribution` 结论。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.backtest import (
    Backtest,
    SwapPlan,
    fork_grants,
    open_fork,
    read_forks,
)
from reassay.kernel.emitter import Axis, Emitter, EventKind, PatternEvent
from reassay.kernel.fork import Claim, Conclusion, ForkError, read_manifest
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.session import (
    HandlerResult,
    Kernel,
    Source,
    _handle_read,
    _handle_write,
)
from reassay.kernel.timeline import StatePaths

OBJECTIVE = "model:backtest"
NOW = 1_000_000.0


def _gateway(tmp_path: Path) -> Gateway:
    return Gateway.open(
        state_dir=tmp_path / "state",
        paths=("docs",),
        clock=lambda: NOW,
    )


def _write(gateway: Gateway, text: str = "a\nb\n", path: str = "docs/a.md") -> str:
    result = gateway.accept(
        f'write {path} "{text}"', user_id="human:test", source=Source.HUMAN
    )
    assert result.status.value == "ok", result.detail
    return result.snapshot


def _grant(gateway: Gateway, *, subject: str = "human:test") -> None:
    """给 `subject` 一条覆盖 `docs` 的写授权。**授权按主体精确匹配。**

    `issued_at` 必须**早于**它要解释的那些快照（时间因果图，见
    `test_grant_is_not_causal_for_a_snapshot_it_predates`），所以这里写 0——
    后面所有写都发生在 `NOW`，因果上是"先批后做"。
    """
    gateway.kernel.issue_grant(
        Grant(
            grant_id="g-" + subject.replace(":", "_"),
            subject=subject,
            capability="write",
            version=1,
            paths=("docs",),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=10_000_000_000.0,
            # 不指认快照：这条授权对所有快照有效。
        )
    )


def _ghost(context):
    """一个**换过的**写实现：照常写，但报告里留痕。"""
    original = _handle_write(context)
    return HandlerResult(
        detail=original.detail + " [ghost]",
        data=original.data,
        artifact=original.artifact,
        mutation=original.mutation,
        replay=original.replay,
    )


def _emitter(*commands: str) -> Emitter:
    """一拍：raise → act* → settle。"""
    events = [PatternEvent(0, EventKind.RAISE, 0)]
    for command in commands:
        events.append(
            PatternEvent(
                len(events), EventKind.ACT, 0, command=command, subject=OBJECTIVE
            )
        )
    events.append(PatternEvent(len(events), EventKind.SETTLE, 0))
    return Emitter(events=tuple(events))


def _fork(parent: Gateway, snapshot_id: str, name: str):
    grants = fork_grants(
        subject=OBJECTIVE, paths=("docs",), capabilities=("write",), now=NOW
    )
    return open_fork(
        parent=parent,
        snapshot_id=snapshot_id,
        name=name,
        clock=lambda: NOW,
        grants=grants,
    )


# ---------------------------------------------------------------- 闭环


def test_full_loop_snapshot_fork_swap_rerun_diff_attribute(tmp_path: Path) -> None:
    """**一个场景、一个工具，闭环必须闭合。**"""
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "alpha\n")
    base = parent.kernel.snapshot.snapshot_id
    _write(parent, "alpha\nbeta\n")  # 父线继续往前走

    forked = _fork(parent, base, "f1")
    assert forked.tree.manifest.base_snapshot == base
    assert forked.tree.manifest.base_ordinal == 1

    backtest = Backtest(parent=parent, forked=forked, restate_subject=OBJECTIVE)
    version = backtest.swap_tool(
        SwapPlan(capability="write", handler=_ghost, description="ghost"),
        issued_by="human:test",
    )
    assert version == 2
    outcome = backtest.run(
        _emitter('write docs/b.md "from-fork"'), subject=OBJECTIVE
    )

    # **重跑真的落进了 fork**：换了实现，写入成功。
    assert len(outcome.results) == 1
    assert outcome.results[0].status.value == "ok", outcome.results[0].detail
    assert "[ghost]" in outcome.results[0].detail

    # **diff**：只有 fork 新写的那一条。
    assert outcome.changed is True, outcome.to_json()
    assert outcome.diff is not None
    assert [change.path for change in outcome.diff.changes] == ["docs/b.md"]
    assert outcome.result_snapshot != base

    # **归因**：绑定到换掉的那个工具，且只能声称 attribution。
    assert outcome.conclusion is not None
    assert outcome.conclusion.claim == Claim.ATTRIBUTION
    assert outcome.conclusion.subject == "write"
    assert outcome.conclusion.paths == ("docs/b.md",)
    assert outcome.conclusion.snapshot == outcome.result_snapshot


def test_swapped_tool_gets_a_new_capability_version(tmp_path: Path) -> None:
    """**换工具 = 新版本**：旧版本的记录仍指它当时的实现。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "v\n")
    forked = _fork(parent, base, "f-ver")
    backtest = Backtest(parent=parent, forked=forked)
    backtest.swap_tool(
        SwapPlan(capability="write", handler=_ghost), issued_by="human:test"
    )
    registry = forked.gateway.kernel.registry
    assert registry.get("write", 1).version == 1
    assert registry.get("write").version == 2


def test_rewrite_swaps_the_prefix_when_asked(tmp_path: Path) -> None:
    """旧指令写 `cat`、新工具叫 `read` 时，重跑真的会改写首词。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "r\n")
    forked = _fork(parent, base, "f-rw")
    backtest = Backtest(parent=parent, forked=forked)
    backtest.swap_tool(
        SwapPlan(capability="read", handler=lambda ctx: _handle_read(ctx), replaces=("cat",)),
        issued_by="human:test",
    )
    assert backtest.rewrite("cat docs/a.md") == "read docs/a.md"
    assert backtest.rewrite("write docs/a.md \"x\"") == "write docs/a.md \"x\""


# ---------------------------------------------------------------- 隔离


def test_fork_does_not_copy_parent_chain(tmp_path: Path) -> None:
    """**manifest 引用，不复制父线全量。**"""
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "one\n")
    base = parent.kernel.snapshot.snapshot_id
    _write(parent, "one\ntwo\n")
    parent_snapshots = len(parent.kernel.workspace.history())
    assert parent_snapshots == 3

    forked = _fork(parent, base, "f2")
    layout = StatePaths(forked.state_dir)
    own = layout.snapshots.read_text(encoding="utf-8").strip().splitlines()
    # **只有分叉点那一条**，不是父线的全部。
    assert len(own) == 1
    assert len(own) < parent_snapshots
    manifest = json.loads(forked.tree.manifest_path.read_text(encoding="utf-8"))
    assert manifest["parent_state"] == str(Path(parent.state_dir).resolve())
    assert manifest["base_snapshot"] == base
    # **不共享可写目录**：fork 有自己的 objects / forward / ticks。
    parent_layout = StatePaths(parent.state_dir)
    assert layout.objects != parent_layout.objects
    assert layout.forward != parent_layout.forward
    assert layout.ticks != parent_layout.ticks


def test_fork_reads_parent_objects_but_writes_only_its_own(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "parent-content\n")
    parent_objects = StatePaths(parent.state_dir).objects
    before = (
        {path.name for path in parent_objects.iterdir()}
        if parent_objects.exists()
        else set()
    )

    forked = _fork(parent, base, "f3")
    # **读得到**父线的对象：链校验与读取都走叠加对象库。
    read = forked.gateway.accept(
        "read docs/a.md", user_id="human:test", source=Source.HUMAN
    )
    assert read.status.value == "ok"
    assert read.data == b"parent-content\n"
    # **写不进父线**：父线对象库一个文件都没多。
    after = (
        {path.name for path in parent_objects.iterdir()}
        if parent_objects.exists()
        else set()
    )
    assert after == before


def test_parent_is_untouched_by_the_backtest(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "x\n")
    parent_head = parent.kernel.snapshot.snapshot_id
    parent_forward = StatePaths(parent.state_dir).forward
    before = parent_forward.read_text(encoding="utf-8") if parent_forward.exists() else ""

    forked = _fork(parent, base, "f4")
    Backtest(parent=parent, forked=forked).run(
        _emitter('write docs/b.md "fork-only"'), subject=OBJECTIVE
    )

    assert parent.kernel.snapshot.snapshot_id == parent_head
    after = parent_forward.read_text(encoding="utf-8") if parent_forward.exists() else ""
    assert after == before


def test_rerun_writes_into_fork_forward(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "seed\n")
    forked = _fork(parent, base, "f5")
    outcome = Backtest(parent=parent, forked=forked).run(
        _emitter('write docs/n.md "new"'), subject=OBJECTIVE
    )
    rows = [
        json.loads(line)
        for line in StatePaths(forked.state_dir)
        .forward.read_text(encoding="utf-8")
        .splitlines()
        if line.strip()
    ]
    assert [row["target"] for row in rows] == ["docs/n.md"]
    assert outcome.children == 1


def test_fork_ticks_are_its_own_sequence(tmp_path: Path) -> None:
    """**fork 的拍号是它自己的**：新文件、重新从 1 数，与父线拍号不相减。

    （`TickLog` 的序是"这个文件里的第几拍"，父线走到第 4 拍时 fork 仍是第 1 拍。）
    """
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "t\n")
    for _ in range(3):
        parent.liftoff(trigger="parent")
        parent.land()
    parent_indexes = {tick.index for tick in parent.ticks()}
    assert parent_indexes == {1, 2, 3}

    forked = _fork(parent, base, "f-ticks")
    Backtest(parent=parent, forked=forked).run(
        _emitter('write docs/z.md "z"'), subject=OBJECTIVE
    )
    ticks = [
        json.loads(line)
        for line in forked.ticks_path.read_text(encoding="utf-8").splitlines()
        if line.strip()
    ]
    fork_indexes = sorted({int(row["tick"]) for row in ticks})
    assert fork_indexes == [1], fork_indexes
    # 父线没有为 fork 多记一拍。
    assert {tick.index for tick in parent.ticks()} == parent_indexes


# ---------------------------------------------------------------- 归因不是选择


def test_conclusion_rejects_selection() -> None:
    with pytest.raises(ForkError, match="不能下选择结论"):
        Conclusion(
            claim=Claim.SELECTION,
            subject="write",
            paths=("docs/a.md",),
            snapshot="abc",
        )


def test_conclusion_requires_known_claim() -> None:
    with pytest.raises(ForkError, match="claim"):
        Conclusion(claim="guess", subject="x", paths=(), snapshot="abc")


def test_zero_change_has_no_conclusion(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "same\n")
    forked = _fork(parent, base, "f6")
    outcome = Backtest(parent=parent, forked=forked).run(
        Emitter(
            events=(
                PatternEvent(0, EventKind.RAISE, 0),
                PatternEvent(1, EventKind.SETTLE, 0),
            )
        ),
        subject=OBJECTIVE,
    )
    assert outcome.changed is False
    assert outcome.conclusion is None


def test_refused_step_leaves_no_diff(tmp_path: Path) -> None:
    """被拒的一步**不产生快照**，所以也不产生归因——拒绝不是结论。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "r\n")
    forked = _fork(parent, base, "f-refused")
    # 换一个别的写主体：没有授权，必须被拒。
    outcome = Backtest(parent=parent, forked=forked).run(
        _emitter('write docs/b.md "nope"'), subject="model:stranger"
    )
    assert outcome.results[0].status.value == "denied"
    assert outcome.changed is False
    assert outcome.conclusion is None


# ---------------------------------------------------------------- manifest


def test_manifest_roundtrips_and_lists_forks(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "m\n")
    a = _fork(parent, base, "alpha")
    b = _fork(parent, base, "beta")
    manifest = read_manifest(a.state_dir)
    assert manifest.fork_id == "alpha"
    assert manifest.base_snapshot == base
    forks = read_forks(parent.state_dir)
    assert {tree.manifest.fork_id for tree in forks} == {"alpha", "beta"}
    assert b.tree.manifest.base_snapshot == base


def test_fork_name_cannot_escape(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "e\n")
    with pytest.raises(ForkError):
        _fork(parent, base, "../escape")


def test_fork_of_unknown_snapshot_is_refused(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "x\n")
    with pytest.raises(Exception):  # noqa: BLE001 — UnknownPath
        _fork(parent, "0" * 32, "nope")


def test_fork_grants_cover_the_rerun() -> None:
    grants = fork_grants(subject=OBJECTIVE, paths=("docs",), capabilities=("write",))
    assert len(grants) == 1
    assert grants[0].subject == OBJECTIVE
    assert grants[0].capability == "write"
    # **默认从当前时刻起算**：`now=0` 会让授权在真实时钟下立刻过期。
    assert grants[0].issued_at > 1_000_000_000


# ---------------------------------------------------------------- 授权：版本与因果


def test_grant_for_v1_does_not_cover_v2(tmp_path: Path) -> None:
    """**授权匹配版本**：`write@1` 的授权不覆盖 `write@2`。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "g\n")
    forked = _fork(parent, base, "f-gv")
    backtest = Backtest(parent=parent, forked=forked, restate_subject=OBJECTIVE)
    backtest.swap_tool(
        SwapPlan(capability="write", handler=_ghost), issued_by="human:test"
    )
    # 换完之后把**新版本**的授权撤掉，重跑必须被拒。
    kernel = forked.gateway.kernel
    for grant in kernel.grant_rows(now=NOW):
        if grant.version == 2:
            kernel.revoke_grant(grant.grant_id, at=0.0)
    outcome = backtest.run(_emitter('write docs/b.md "nope"'), subject=OBJECTIVE)
    assert outcome.results[0].status.value == "denied"
    assert "revoked" in outcome.results[0].detail


def test_swap_tool_requires_an_approver(tmp_path: Path) -> None:
    """没有批准人的新实现，不该被登记进回测。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "a\n")
    forked = _fork(parent, base, "f-noapprover")
    backtest = Backtest(parent=parent, forked=forked)
    with pytest.raises(ForkError, match="批准人"):
        backtest.swap_tool(SwapPlan(capability="write", handler=_ghost))


def test_grant_before_its_issue_time_is_not_yet(tmp_path: Path) -> None:
    """**时间段的两端都判**：`issued_at` 之前的动作不能用这条授权解释。"""
    from reassay.kernel.grants import Denial, GrantLedger

    parent = _gateway(tmp_path)
    capability = parent.kernel.registry.get("write")
    ledger = GrantLedger()
    ledger.issue(
        Grant(
            grant_id="g-later",
            subject="human:test",
            capability="write",
            version=capability.version,
            paths=("docs",),
            issued_by="human:admin",
            issued_at=5_000.0,
            expires_at=9_000.0,
        )
    )
    with pytest.raises(Exception) as caught:  # noqa: BLE001 — Denied
        ledger.authorize(
            subject="human:test",
            capability=capability,
            path="docs/a.md",
            cost=0,
            now=1_000.0,
            snapshot=None,
        )
    assert "not_yet" in str(caught.value)
    assert Denial.NOT_YET.value == "not_yet"


def test_grant_is_not_causal_for_a_snapshot_it_predates(tmp_path: Path) -> None:
    """**时间因果图**：授权签发时还不存在的状态，它解释不了。

    授权签发于 5000、而动作依据的快照产生于 4000——**先做后批**。
    判 `NOT_CAUSAL`，而不是"有授权就行"。
    """
    from reassay.kernel.grants import GrantLedger

    parent = _gateway(tmp_path)
    capability = parent.kernel.registry.get("write")
    ledger = GrantLedger()
    ledger.issue(
        Grant(
            grant_id="g-late",
            subject="human:test",
            capability="write",
            version=capability.version,
            paths=("docs",),
            issued_by="human:admin",
            issued_at=5_000.0,
            expires_at=9_000.0,
        )
    )
    with pytest.raises(Exception) as caught:  # noqa: BLE001 — Denied
        ledger.authorize(
            subject="human:test",
            capability=capability,
            path="docs/a.md",
            cost=0,
            now=6_000.0,
            snapshot="snap",
            snapshot_at=4_000.0,
        )
    assert "not_causal" in str(caught.value)


def test_grant_is_causal_when_it_predates_the_snapshot(tmp_path: Path) -> None:
    """反过来：授权先于那个状态（先批后做）→ 正常放行。"""
    from reassay.kernel.grants import GrantLedger

    parent = _gateway(tmp_path)
    capability = parent.kernel.registry.get("write")
    ledger = GrantLedger()
    ledger.issue(
        Grant(
            grant_id="g-early",
            subject="human:test",
            capability="write",
            version=capability.version,
            paths=("docs",),
            issued_by="human:admin",
            issued_at=5_000.0,
            expires_at=9_000.0,
        )
    )
    grant = ledger.authorize(
        subject="human:test",
        capability=capability,
        path="docs/a.md",
        cost=0,
        now=6_000.0,
        snapshot="snap",
        snapshot_at=7_000.0,
    )
    assert grant.grant_id == "g-early"


# ---------------------------------------------------------------- 调度


def test_emitter_counts_and_span() -> None:
    emitter = _emitter('write docs/a.md "x"', 'write docs/b.md "y"')
    assert emitter.counts()["act"] == 2
    assert emitter.counts()["raise"] == 1
    assert emitter.counts()["settle"] == 1
    assert emitter.emissions()[0].at_ns == 0


def test_axis_is_a_driver_not_a_semantics() -> None:
    """**时间与拍只是驱动轴**：同一串事件，三根轴给出同一段模式。"""
    events = _emitter('write docs/a.md "x"').events
    shapes = {
        tuple((item.kind.value, item.command) for item in Emitter(events=events, axis=axis).events)
        for axis in (Axis.TICK, Axis.TIME, Axis.SIGNAL)
    }
    assert len(shapes) == 1
