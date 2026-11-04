"""**replay 与 explore**：两种重跑，一条判据（[00-product](../../docs/00-product.md) §7.1）。

判据一句话：**`replay` 必须复现；复现不了就报 `NotReproducible`，不出结论。**

这里的用例都在回答同一件事：这两者的差别是不是真的只有"只读工具的输出从哪来"。
"""

from __future__ import annotations

from pathlib import Path

import pytest

from reassay.kernel.backtest import (
    Backtest,
    Mode,
    NotReproducible,
    SwapPlan,
    fork_grants,
    open_fork,
)
from reassay.kernel.emitter import Emitter, EventKind, PatternEvent
from reassay.kernel.fork import ForkError
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.session import HandlerResult, Source, _handle_read, _handle_write

WHOM = "model:backtest"
NOW = 1_000_000.0


def _gateway(tmp_path: Path) -> Gateway:
    gateway = Gateway.open(
        state_dir=tmp_path / "state", paths=("docs",), clock=lambda: NOW
    )
    # 父线自己也要能写：`_write` 以 `human:test` 提交。
    _grant(gateway, subject="human:test")
    return gateway


def _grant(gateway: Gateway, *, subject: str = WHOM, capability: str = "write") -> None:
    gateway.kernel.issue_grant(
        Grant(
            grant_id=f"g-{subject.replace(':', '_')}-{capability}",
            subject=subject,
            capability=capability,
            version=1,
            paths=("docs",),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )


def _write(gateway: Gateway, text: str, path: str = "docs/a.md") -> str:
    result = gateway.accept(
        f'write {path} "{text}"', user_id="human:test", source=Source.HUMAN
    )
    assert result.status.value == "ok", result.detail
    return result.snapshot


def _read(gateway: Gateway, path: str = "docs/a.md") -> bytes | None:
    result = gateway.accept(f"read {path}", user_id="human:test", source=Source.HUMAN)
    assert result.status.value == "ok", result.detail
    return result.data


def _emitter(*commands: str) -> Emitter:
    events = [PatternEvent(0, EventKind.RAISE, 0)]
    for command in commands:
        events.append(
            PatternEvent(len(events), EventKind.ACT, 0, command=command, subject=WHOM)
        )
    events.append(PatternEvent(len(events), EventKind.SETTLE, 0))
    return Emitter(events=tuple(events))


def _fork(parent: Gateway, name: str, *, snapshot: str | None = None):
    base = snapshot or parent.kernel.snapshot.snapshot_id
    grants = fork_grants(subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW)
    return open_fork(
        parent=parent,
        snapshot_id=base,
        name=name,
        clock=lambda: NOW,
        grants=grants,
    )


# ---------------------------------------------------------------- 换工具：只读


def test_explore_can_swap_a_read_only_tool(tmp_path: Path) -> None:
    """**只读工具替换**：换一个 `read` 实现，输出变了，场景跟着变。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "alpha\n")

    forked = _fork(parent, "explore-read")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)

    def uppercase(context):
        original = _handle_read(context)
        return HandlerResult(
            detail=original.detail + " [upper]",
            data=(original.data or b"").upper(),
            artifact=original.artifact,
        )

    backtest.swap_tool(
        SwapPlan(capability="read", handler=uppercase), issued_by="human:test"
    )
    outcome = backtest.run(_emitter("read docs/a.md"), subject=WHOM)

    assert outcome.mode is Mode.EXPLORE
    assert outcome.results[0].status.value == "ok"
    assert outcome.results[0].data == b"ALPHA\n"
    # **读不改世界**，所以探索也只读也不产生 diff。
    assert outcome.changed is False
    # 但工具确实换了（新版本登记了）。
    assert forked.gateway.kernel.registry.get("read").version == 2
    assert base


def test_read_only_swap_does_not_need_a_grant(tmp_path: Path) -> None:
    """只读能力不需要授权，换它也不该要一条 grant。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "x\n")
    forked = _fork(parent, "explore-read-nogrant")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)
    before = len(forked.gateway.kernel.grant_rows(now=NOW))
    backtest.swap_tool(
        SwapPlan(capability="read", handler=_handle_read), issued_by="human:test"
    )
    after = len(forked.gateway.kernel.grant_rows(now=NOW))
    assert after == before


# ---------------------------------------------------------------- replay 的判据


def test_replay_refuses_to_swap_tools(tmp_path: Path) -> None:
    """**replay 不许换工具**：它问的是"当时发生了什么"，换掉实现就答不了。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "r\n")
    forked = _fork(parent, "replay-noswap")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)
    with pytest.raises(ForkError, match="replay 模式不允许换工具"):
        backtest.swap_tool(
            SwapPlan(capability="read", handler=_handle_read), issued_by="human:test"
        )


def test_replay_reproduces_a_read_only_run(tmp_path: Path) -> None:
    """**可复现**：父线读到的那份，replay 再读一次必须是同一份。

    父线要**记过拍**，否则"可复现"这句话没有被验证过（见
    `test_replay_without_ticks_is_not_proven`）。
    """
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "seed\n")
    # 父线真的走一拍：起跳 → 读 → 落地。分叉点取在**这一拍之后**。
    parent.liftoff(trigger="parent")
    parent.accept("read docs/a.md", user_id="human:test", source=Source.HUMAN)
    parent.land()
    base = parent.kernel.snapshot.snapshot_id

    forked = _fork(parent, "replay-ok", snapshot=base)
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)
    outcome = backtest.run(_emitter("read docs/a.md"), subject=WHOM)

    assert outcome.mode is Mode.REPLAY
    assert outcome.results[0].status.value == "ok"
    assert outcome.results[0].data == b"seed\n"
    assert outcome.changed is False
    # **结论为空**：复现不该产生归因。
    assert outcome.conclusion is None


def test_replay_without_ticks_is_not_proven(tmp_path: Path) -> None:
    """**没有调度可比 ≠ 复现成功**：父线没记拍时 replay 必须报"未被证明"。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "no ticks\n")
    parent.accept("read docs/a.md", user_id="human:test", source=Source.HUMAN)

    forked = _fork(parent, "replay-no-ticks")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)
    with pytest.raises(NotReproducible, match="未被证明"):
        backtest.run(_emitter("read docs/a.md"), subject=WHOM)


def test_replay_pins_the_recorded_observation(tmp_path: Path) -> None:
    """**沿用父线记录的那一份**：即使工作区后来变了，replay 也读回当时那份。

    这是 replay 与 explore 唯一实质差别所在——不钉的话，"复现"其实是
    一次新的探索，却带着"可复现"的标签。
    """
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "v1\n")
    # 父线走一拍：起跳 → 读 → 落地。分叉点取**起跳快照**（这一拍的基线）。
    parent.liftoff(trigger="parent")
    base = parent.current_tick().snapshot
    parent.accept("read docs/a.md", user_id="human:test", source=Source.HUMAN)
    parent.land()

    forked = _fork(parent, "replay-pinned", snapshot=base)
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)
    outcome = backtest.run(_emitter("read docs/a.md"), subject=WHOM)

    assert outcome.results[0].data == b"v1\n"


def test_explore_reads_the_world_not_the_record(tmp_path: Path) -> None:
    """对照：**explore 重新取一次**——同一个场景，读的是现在的世界。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "v1\n")
    parent.accept("read docs/a.md", user_id="human:test", source=Source.HUMAN)

    forked = _fork(parent, "explore-live", snapshot=base)
    # 在 fork 里把内容换掉（fork 自己的链，不动父线）。
    _grant(forked.gateway)
    forked.gateway.accept(
        'write docs/a.md "v2"', user_id=WHOM, source=Source.MODEL
    )
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)
    outcome = backtest.run(_emitter("read docs/a.md"), subject=WHOM)

    assert outcome.results[0].data == b"v2"


def test_replay_flags_divergence_instead_of_concluding(tmp_path: Path) -> None:
    """**复现失败 → 告警，不出结论。**

    直接测判据本身：`check_reproducible` 在"有内容差异"和"事件流不同"两种情况下
    都必须抛，且**不能被 configuration 绕过**（它只对 replay 有意义）。
    """
    from dataclasses import replace as dc_replace

    from reassay.kernel.backtest import BacktestResult
    from reassay.kernel.emitter import ScheduleDelta
    from reassay.kernel.state import Change, ChangeKind, SnapshotDiff, Version

    parent = _gateway(tmp_path)
    _grant(parent)
    base = _write(parent, "d\n")
    forked = _fork(parent, "replay-check")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)

    clean = BacktestResult(
        fork=forked.tree,
        base_snapshot=base,
        result_snapshot=base,
        children=0,
        diff=None,
        schedule=ScheduleDelta(
            parent_events=1, fork_events=1, only_in_parent=(), only_in_fork=(), timing=()
        ),
        conclusion=None,
        mode=Mode.REPLAY,
    )
    # 干净的结果不抛：没有差异就是复现成功。
    backtest.check_reproducible(clean)

    # **内容差异** → 抛。
    added = SnapshotDiff(
        before=base,
        after=base,
        changes=(Change(path="docs/x.md", kind=ChangeKind.ADDED, before=None, after=Version(blob="a" * 40, ordinal=1)),),
    )
    with pytest.raises(NotReproducible, match="处差异"):
        backtest.check_reproducible(dc_replace(clean, diff=added))
    # changes 为空 = 没有内容差异，不算复现失败。
    backtest.check_reproducible(
        dc_replace(clean, diff=SnapshotDiff(before=base, after=base, changes=()))
    )

    # **事件流不同** → 抛。
    diverged = dc_replace(
        clean,
        schedule=ScheduleDelta(
            parent_events=3,
            fork_events=2,
            only_in_parent=("act:read docs/a.md",),
            only_in_fork=(),
            timing=(),
        ),
    )
    with pytest.raises(NotReproducible, match="事件流"):
        backtest.check_reproducible(diverged)

    # **只有增量不同**不算不可复现：机器快慢不是历史问题。
    timed = dc_replace(
        clean,
        schedule=ScheduleDelta(
            parent_events=3, fork_events=3, only_in_parent=(), only_in_fork=(), timing=((1, 10, 99),)
        ),
    )
    backtest.check_reproducible(timed)


def test_check_reproducible_only_applies_to_replay(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "c\n")
    forked = _fork(parent, "explore-check")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)
    outcome = backtest.run(_emitter("read docs/a.md"), subject=WHOM)
    with pytest.raises(ForkError, match="只对 replay"):
        backtest.check_reproducible(outcome)


# ---------------------------------------------------------------- 两种模式共有的


def test_both_modes_keep_the_fork_isolated(tmp_path: Path) -> None:
    """**两种模式都不碰父线**：这是 H7 的判据，与模式无关。"""
    parent = _gateway(tmp_path)
    _grant(parent)
    _write(parent, "iso\n")
    head = parent.kernel.snapshot.snapshot_id
    parent_forward = (Path(parent.state_dir) / "forward.jsonl").read_text(encoding="utf-8")

    for mode, name in ((Mode.REPLAY, "replay-iso"), (Mode.EXPLORE, "explore-iso")):
        forked = _fork(parent, name)
        backtest = Backtest(parent=parent, forked=forked, mode=mode)
        try:
            backtest.run(_emitter("read docs/a.md"), subject=WHOM)
        except NotReproducible:
            pass

    assert parent.kernel.snapshot.snapshot_id == head
    assert (
        Path(parent.state_dir) / "forward.jsonl"
    ).read_text(encoding="utf-8") == parent_forward


def test_default_mode_is_explore(tmp_path: Path) -> None:
    """默认是 explore：会换工具的才是回测的常态。"""
    parent = _gateway(tmp_path)
    _write(parent, "d\n")
    forked = _fork(parent, "default-mode")
    assert Backtest(parent=parent, forked=forked).mode is Mode.EXPLORE
