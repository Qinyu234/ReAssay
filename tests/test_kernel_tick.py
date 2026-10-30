"""心跳：**两次一组，每次看起跳**（01 §6.1，用户 2026-10-30）。

验收标准只有三条：

1. **起跳定基线**：拍内第一次写产生的快照，不会变成同一拍里第二次写的基线；
2. **落地才推读点**：`read_seq` 只在落地时前进，起跳继承上一跳落地后的读点；
3. **崩溃如实重建**：只写了 `liftoff` 就崩掉，重开后那半拍仍然"未落地"。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel import (
    Gateway,
    NoOpenTick,
    Phase,
    TickLog,
    ViewState,
)
from reassay.kernel.tick import TickError


def _grant_file(root: Path) -> None:
    (root / "grants.jsonl").write_text(
        json.dumps(
            {
                "grant_id": "g1",
                "subject": "human:web",
                "capability": "write",
                "version": 1,
                "paths": ["docs/"],
                "issued_by": "human:alice",
                "issued_at": 0.0,
                "expires_at": 9999999999.0,
                "max_cost": 0,
                "snapshot": None,
            }
        )
        + "\n",
        encoding="utf-8",
    )


def _gateway(root: Path) -> Gateway:
    _grant_file(root)
    return Gateway.open(state_dir=root, paths=("docs/",), clock=lambda: 100.0)


# ---------------------------------------------------------------- TickLog


def _log(tmp_path: Path) -> TickLog:
    return TickLog(tmp_path / "ticks.jsonl")


def test_liftoff_then_land_pushes_read_point(tmp_path: Path) -> None:
    log = _log(tmp_path)
    assert log.current() is None

    first = log.liftoff(snapshot="s1", now=1.0)
    assert (first.index, first.phase, first.read_seq) == (1, Phase.LIFTOFF, 0)
    log.note("exec_a", status="succeeded", refusal="none", now=1.5)
    landed = log.land(read_seq=None, now=2.0)

    assert landed.phase is Phase.LANDED
    assert [row.execution_id for row in landed.instructions] == ["exec_a"]
    second = log.liftoff(snapshot="s2", now=3.0)
    assert second.read_seq == landed.read_seq


def test_two_cannot_liftoff_without_landing(tmp_path: Path) -> None:
    log = _log(tmp_path)
    log.liftoff(snapshot="s1", now=1.0)

    with pytest.raises(TickError, match="还没落地"):
        log.liftoff(snapshot="s2", now=2.0)


def test_cannot_land_without_liftoff(tmp_path: Path) -> None:
    with pytest.raises(NoOpenTick):
        _log(tmp_path).land(read_seq=None, now=1.0)


def test_note_without_an_open_tick_is_ignored(tmp_path: Path) -> None:
    log = _log(tmp_path)
    log.note("exec_orphan", status="succeeded", refusal="none", now=1.0)

    assert log.ticks() == ()


def test_liftoff_requires_a_snapshot(tmp_path: Path) -> None:
    with pytest.raises(TickError):
        _log(tmp_path).liftoff(snapshot="", now=1.0)


def test_reload_keeps_an_unlanded_half_tick(tmp_path: Path) -> None:
    path = tmp_path / "ticks.jsonl"
    log = TickLog(path)
    log.liftoff(snapshot="s1", now=1.0)
    log.note("exec_a", status="ok", refusal="none", now=1.1)
    log.land(read_seq=None, now=2.0)
    log.liftoff(snapshot="s2", now=3.0)

    reopened = TickLog(path)

    assert [tick.index for tick in reopened.ticks()] == [1, 2]
    open_tick = reopened.open_tick()
    assert open_tick is not None
    assert (open_tick.index, open_tick.snapshot) == (2, "s2")
    with pytest.raises(TickError, match="还没落地"):
        reopened.liftoff(snapshot="s3", now=4.0)


def test_landing_after_the_snapshot_moved_is_rejected(tmp_path: Path) -> None:
    path = tmp_path / "ticks.jsonl"
    path.write_text(
        '{"kind":"beat","tick":1,"phase":"liftoff","snapshot":"s1",'
        '"read_seq":0,"at":1.0}\n'
        '{"kind":"beat","tick":1,"phase":"landed","snapshot":"s2",'
        '"read_seq":1,"at":2.0}\n',
        encoding="utf-8",
    )

    with pytest.raises(TickError, match="换了快照"):
        TickLog(path)


def test_unknown_record_kind_is_rejected(tmp_path: Path) -> None:
    path = tmp_path / "ticks.jsonl"
    path.write_text('{"kind":"nonsense"}\n', encoding="utf-8")

    with pytest.raises(TickError, match="未知记录类型"):
        TickLog(path)


# ---------------------------------------------------------------- Gateway


def test_each_accept_looks_at_liftoff(tmp_path: Path) -> None:
    """**"每次都看起跳"**：拍内第一次写前进工作区，第二次写拿到的是拍初基线。"""
    gateway = _gateway(tmp_path)
    tick = gateway.liftoff()

    first = gateway.accept('write docs/a.md "one"', user_id="human:web")
    second = gateway.accept('write docs/a.md "two"', user_id="human:web")

    assert first.status.value == "ok"
    assert gateway.kernel.snapshot.snapshot_id != tick.snapshot
    assert second.status.value == "denied"
    assert second.refusal.value == "stale_snapshot"


def test_new_tick_after_landing_writes_again(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    gateway.liftoff()
    gateway.accept('write docs/a.md "one"', user_id="human:web")
    gateway.land()

    gateway.liftoff()
    second = gateway.accept('write docs/a.md "two"', user_id="human:web")

    assert second.status.value == "ok"
    assert gateway.read_text(second.snapshot, "docs/a.md") == "two"


def test_tick_is_recorded_on_the_execution(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    tick = gateway.liftoff()

    result = gateway.accept('write docs/a.md "one"', user_id="human:web")
    landed = gateway.land()

    execution = gateway.execution(result.execution_id)
    assert execution.instruction["tick"] == tick.index
    assert execution.instruction["snapshot"] == tick.snapshot
    assert [row.execution_id for row in landed.instructions] == [
        result.execution_id
    ]


def test_accept_without_a_tick_still_works(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)

    result = gateway.accept('write docs/a.md "one"', user_id="human:web")

    assert result.status.value == "ok"
    assert gateway.current_tick() is None


def test_view_exposes_the_current_tick(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    tick = gateway.liftoff()

    view = gateway.view()

    assert isinstance(view, ViewState)
    assert view.tick is not None
    assert view.tick.to_json()["tick"] == tick.index
    assert view.tick.to_json()["phase"] == "liftoff"


def test_denied_instruction_is_still_noted_in_the_tick(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",), clock=lambda: 1.0)
    gateway.liftoff()

    result = gateway.accept('write docs/a.md "x"', user_id="human:web")
    landed = gateway.land()

    assert result.refusal.value == "unauthorized"
    assert [row.refusal for row in landed.instructions] == ["unauthorized"]
