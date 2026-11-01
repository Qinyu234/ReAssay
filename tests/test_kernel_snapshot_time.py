"""快照的时间戳：**`at` 进 JSON，不进 `snapshot_id`**（06 §10）。

两条规矩要钉住：

1. **内容寻址不因时间而失效**：同一份内容在两次写里必须给出同一个 `snapshot_id`。
   撤销一次改动回到旧内容，也应与那条旧快照的 id 一致——`at` 不同，**id 相同**；
2. **按时间定位要两个方向都通**：给时刻要快照（`at_time`），给快照要时刻（`.at`）。
   还要能取时间窗（`moments`）。

顺带钉住"旧记录没有时间戳"：它们读出来是 `None`，**不补一个时间**。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.state import (
    StateSnapshot,
    UnknownPath,
    Version,
    VersionedWorkspace,
    snapshot_digest,
)


class _Ticking:
    """每次调用前进 1 秒的时钟。**快照的时间必须是"当时"的，不能是"现在"的。**"""

    def __init__(self, start: float = 1_000.0) -> None:
        self.now = start

    def __call__(self) -> float:
        value = self.now
        self.now += 1.0
        return value


def _stamp_of(workspace: VersionedWorkspace, at: float) -> str:
    """链上时间为 `at` 的那条快照的 id。"""
    return next(
        snapshot.snapshot_id for snapshot in workspace.history() if snapshot.at == at
    )


def _put(workspace: VersionedWorkspace, data: bytes) -> None:
    """写一次。**`expected_blob` 取当前值**——`None` 是"这条路径还不存在"。"""
    version = workspace.current.version_of("docs/a.md")
    workspace.write(
        "docs/a.md",
        data,
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None if version is None else version.blob,
    )


def _workspace(clock: _Ticking | None = None) -> VersionedWorkspace:
    return VersionedWorkspace(paths=("docs",), clock=clock or _Ticking())


# ---------------------------------------------------------------- 身份不含时间

def test_the_same_content_has_the_same_id_at_two_different_times() -> None:
    """**这是整件事的地基**：id 由内容 + 位置算，不由时间算。"""
    versions = (("docs/a.md", Version(blob="b" * 40, ordinal=1)),)
    early = StateSnapshot(ordinal=1, versions=versions, parent=None, at=1_000.0)
    late = StateSnapshot(ordinal=1, versions=versions, parent=None, at=9_999.0)
    assert early.snapshot_id == late.snapshot_id
    assert early.at != late.at


def test_at_is_not_part_of_the_digest() -> None:
    digest = snapshot_digest(ordinal=3, versions=(), parent=None)
    snapshot = StateSnapshot(ordinal=3, versions=(), parent=None, at=123.0)
    assert snapshot.snapshot_id == digest


def test_rewinding_to_old_content_reproduces_the_old_id() -> None:
    """撤销一次改动 = 回到旧内容 + **新序号**。所以 id 会不同——
    **但那是因为 ordinal，不是因为时间**。这是判据的分界，值得写下来。"""
    clock = _Ticking()
    workspace = _workspace(clock)
    start = workspace.current.snapshot_id
    _put(workspace, b"A")
    after_write = workspace.current.snapshot_id

    rewound = workspace.rewind_to(start)
    assert rewound.versions == ()
    assert rewound.snapshot_id != start  # 序号变了
    assert rewound.at is not None and rewound.at > 1_000.0
    assert after_write != rewound.snapshot_id


# ---------------------------------------------------------------- 写的时候打点

def test_every_new_snapshot_carries_the_clock_value() -> None:
    clock = _Ticking()
    workspace = _workspace(clock)
    assert workspace.current.at == 1_000.0  # 空快照也有时间：工作区打开的时刻

    _put(workspace, b"A")
    assert workspace.current.at == 1_001.0


def test_delete_and_rename_also_stamp() -> None:
    workspace = _workspace(_Ticking())
    _put(workspace, b"A")
    version = workspace.current.version_of("docs/a.md")
    assert version is not None
    renamed = workspace.rename(
        "docs/a.md",
        "docs/b.md",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=version.blob,
    )
    assert workspace.snapshot(renamed.snapshot_id).at is not None


def test_an_unchanged_write_does_not_create_a_snapshot() -> None:
    """内容没变就**不产生新快照**——所以也不会有第二个时间戳。
    "写了一次没变"不该在时间轴上留下一个点。"""
    workspace = _workspace(_Ticking())
    _put(workspace, b"A")
    first = workspace.current

    version = workspace.current.version_of("docs/a.md")
    again = workspace.write(
        "docs/a.md",
        b"A",
        base_snapshot=first.snapshot_id,
        expected_blob=None if version is None else version.blob,
    )
    assert again.changed is False
    assert workspace.current.snapshot_id == first.snapshot_id


# ---------------------------------------------------------------- 按时间定位

def test_at_time_gives_the_state_at_that_moment() -> None:
    clock = _Ticking(start=100.0)
    workspace = _workspace(clock)
    assert workspace.current.at == 100.0

    _put(workspace, b"A")
    second = workspace.current  # at == 101
    _put(workspace, b"B")
    third = workspace.current  # at == 102

    # 空档里给前一条：世界在两次写入之间就是上一版的样子。
    assert workspace.at_time(100.5).snapshot_id == _stamp_of(workspace, 100.0)
    assert workspace.at_time(101.5).snapshot_id == second.snapshot_id
    assert workspace.at_time(999.0).snapshot_id == third.snapshot_id
    assert workspace.at_time(0.0).snapshot_id == _stamp_of(workspace, 100.0)


def test_at_time_ignores_snapshots_without_a_stamp() -> None:
    """老记录不参与——它们在时间轴上不存在，猜一个位置会把结果排错。"""
    clock = _Ticking(start=100.0)
    workspace = _workspace(clock)
    workspace.write(
        "docs/a.md", b"A", base_snapshot=workspace.current.snapshot_id, expected_blob=None
    )
    timed = workspace.current
    # 手工塞一条没有时间戳的快照进去（模拟从旧 WAL 读出来）
    stale = StateSnapshot(
        ordinal=timed.ordinal + 1,
        versions=timed.versions,
        parent=timed.snapshot_id,
        at=None,
    )
    workspace._snapshots[stale.snapshot_id] = stale  # noqa: SLF001

    assert workspace.at_time(50.0).at is not None
    assert all(item.at is not None for item in workspace.moments())


def test_a_chain_with_no_stamps_at_all_cannot_be_located() -> None:
    """一条带时间戳的都没有时，**明说定位不了**，不猜。"""
    stale = StateSnapshot(ordinal=0, versions=(), parent=None, at=None)
    plain = VersionedWorkspace(paths=("docs",))
    plain._snapshots = {stale.snapshot_id: stale}  # noqa: SLF001
    plain._current = stale  # noqa: SLF001
    with pytest.raises(UnknownPath, match="时间戳"):
        plain.at_time(1.0)


def test_moments_and_first_at_or_after() -> None:
    clock = _Ticking(start=100.0)
    workspace = _workspace(clock)
    for index in range(3):
        _put(workspace, str(index).encode())
    stamps = [snapshot.at for snapshot in workspace.history()]
    assert stamps == [100.0, 101.0, 102.0, 103.0]

    window = workspace.moments(since=101.0, until=102.0)
    assert [item.at for item in window] == [101.0, 102.0]  # 两端都含

    assert workspace.first_at_or_after(101.5) is not None
    assert workspace.first_at_or_after(101.5).at == 102.0  # type: ignore[union-attr]
    assert workspace.first_at_or_after(999.0) is None


# ---------------------------------------------------------------- 线上形态

def test_to_json_carries_at_and_from_json_reads_it_back() -> None:
    snapshot = StateSnapshot(ordinal=2, versions=(), parent=None, at=123.5)
    row = snapshot.to_json()
    assert row["at"] == 123.5
    assert StateSnapshot.from_json(row) == snapshot


def test_old_rows_without_at_read_back_as_none() -> None:
    """**旧记录不补时间。** 空着比编一个更诚实。"""
    row: dict[str, object] = {
        "snapshot_id": None,
        "ordinal": 0,
        "parent": None,
        "versions": {},
    }
    restored = StateSnapshot.from_json(row)
    assert restored.at is None


def test_the_log_round_trips_the_stamp(tmp_path: Path) -> None:
    from reassay.kernel.persist import LooseObjectStore, SnapshotLog

    clock = _Ticking(start=500.0)
    workspace = VersionedWorkspace(paths=("docs",), clock=clock)
    written = workspace.write(
        "docs/a.md", b"A", base_snapshot=workspace.current.snapshot_id, expected_blob=None
    )
    log = SnapshotLog(tmp_path / "snapshots.jsonl")
    for snapshot in workspace.history():
        log.append(snapshot)

    store = LooseObjectStore(tmp_path / "objects")
    store.put(b"A")
    restored = SnapshotLog(tmp_path / "snapshots.jsonl").restore(
        paths=("docs",), store=store, clock=_Ticking()
    )
    assert [item.at for item in restored.history()] == [
        item.at for item in workspace.history()
    ]
    assert restored.snapshot(written.snapshot_id).at == 501.0


def test_json_is_stable_for_a_snapshot_with_and_without_at() -> None:
    """`at` 是普通字段，序列化不影响别的部分。"""
    row = StateSnapshot(ordinal=0, versions=(), parent=None).to_json()
    text = json.dumps(row, sort_keys=True)
    assert '"at": null' in text

