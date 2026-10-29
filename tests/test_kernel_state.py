"""版本化工作区：读钉快照，写指基线，冲突不静默覆盖。"""

from __future__ import annotations

import pytest

from reassay.kernel.objects import MemoryObjectStore, git_blob_id
from reassay.kernel.state import (
    OutOfScope,
    StaleSnapshot,
    Superseded,
    UnknownPath,
    Version,
    VersionedWorkspace,
)


def _workspace() -> VersionedWorkspace:
    return VersionedWorkspace(paths=("docs/", "notes"))


def test_initial_snapshot_is_empty_and_has_identity() -> None:
    ws = _workspace()
    assert ws.current.paths == ()
    assert ws.current.ordinal == 0
    assert len(ws.current.snapshot_id) == 32


def test_write_creates_new_snapshot_and_pins_content() -> None:
    ws = _workspace()
    base = ws.current.snapshot_id
    result = ws.write(
        "docs/a.md", b"one", base_snapshot=base, expected_blob=None
    )
    assert result.changed is True
    assert result.previous is None
    assert result.snapshot_id != base
    assert ws.current.snapshot_id == result.snapshot_id
    assert ws.read("docs/a.md").data == b"one"
    assert ws.read("docs/a.md").version.blob == git_blob_id(b"one")


def test_read_returns_the_snapshot_it_used() -> None:
    ws = _workspace()
    ws.write(
        "docs/a.md", b"one", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    read = ws.read("docs/a.md")
    assert read.snapshot_id == ws.current.snapshot_id
    assert read.version.ordinal >= 1


def test_same_content_does_not_create_a_snapshot() -> None:
    ws = _workspace()
    first = ws.write(
        "docs/a.md", b"one", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    second = ws.write(
        "docs/a.md",
        b"one",
        base_snapshot=ws.current.snapshot_id,
        expected_blob=first.blob,
    )
    assert second.changed is False
    assert second.snapshot_id == first.snapshot_id
    assert ws.current.snapshot_id == first.snapshot_id


def test_stale_base_is_refused_before_writing() -> None:
    ws = _workspace()
    base = ws.current.snapshot_id
    ws.write("docs/a.md", b"one", base_snapshot=base, expected_blob=None)
    with pytest.raises(StaleSnapshot):
        ws.write("docs/a.md", b"two", base_snapshot=base, expected_blob=None)
    assert ws.read("docs/a.md").data == b"one"


def test_expected_blob_mismatch_is_superseded() -> None:
    ws = _workspace()
    ws.write(
        "docs/a.md", b"one", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    with pytest.raises(Superseded):
        ws.write(
            "docs/a.md",
            b"two",
            base_snapshot=ws.current.snapshot_id,
            expected_blob="0" * 40,
        )
    assert ws.read("docs/a.md").data == b"one"


def test_creating_over_existing_file_is_superseded() -> None:
    ws = _workspace()
    ws.write(
        "docs/a.md", b"one", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    with pytest.raises(Superseded):
        ws.write(
            "docs/a.md",
            b"two",
            base_snapshot=ws.current.snapshot_id,
            expected_blob=None,
        )


def test_historical_read_still_sees_the_old_version() -> None:
    ws = _workspace()
    first = ws.write(
        "docs/a.md", b"one", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    second = ws.write(
        "docs/a.md",
        b"two",
        base_snapshot=ws.current.snapshot_id,
        expected_blob=first.blob,
    )
    old = ws.read("docs/a.md", snapshot_id=first.snapshot_id)
    new = ws.read("docs/a.md")
    assert old.data == b"one"
    assert new.data == b"two"
    assert new.snapshot_id == second.snapshot_id


def test_path_absent_in_historical_snapshot() -> None:
    ws = _workspace()
    first = ws.write(
        "docs/a.md", b"one", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    ws.write(
        "docs/b.md", b"two", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    with pytest.raises(UnknownPath):
        ws.read("docs/b.md", snapshot_id=first.snapshot_id)


def test_scope_is_frozen_and_normalized() -> None:
    ws = _workspace()
    with pytest.raises(OutOfScope):
        ws.read("other/a.md")
    with pytest.raises(OutOfScope):
        ws.read("docs/../other/a.md")
    with pytest.raises(OutOfScope):
        ws.read("../outside.md")


def test_existing_store_is_shared() -> None:
    store = MemoryObjectStore()
    ws = VersionedWorkspace(paths=("docs/",), store=store)
    ws.write(
        "docs/a.md", b"one", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    ws.write(
        "docs/b.md", b"two", base_snapshot=ws.current.snapshot_id, expected_blob=None
    )
    assert len(store) == 2


def test_snapshot_rejects_unsorted_or_duplicate_versions() -> None:
    from reassay.kernel.state import StateSnapshot

    with pytest.raises(ValueError):
        StateSnapshot(
            ordinal=1,
            versions=(("b", Version("x", 1)), ("a", Version("y", 2))),
            parent=None,
        )
    with pytest.raises(ValueError):
        StateSnapshot(
            ordinal=1,
            versions=(("a", Version("x", 1)), ("a", Version("y", 2))),
            parent=None,
        )


def test_history_keeps_every_snapshot() -> None:
    ws = _workspace()
    for index, data in enumerate((b"a", b"b", b"c")):
        ws.write(
            f"docs/{index}.md",
            data,
            base_snapshot=ws.current.snapshot_id,
            expected_blob=None,
        )
    assert len(ws.history()) == 4
    assert [snap.ordinal for snap in ws.history()] == [0, 1, 2, 3]


def test_diff_reports_added_and_modified() -> None:
    ws = _workspace()
    initial = ws.current.snapshot_id
    first = ws.write(
        "docs/a.md", b"one", base_snapshot=initial, expected_blob=None
    )
    second = ws.write(
        "docs/b.md", b"two", base_snapshot=first.snapshot_id, expected_blob=None
    )
    added = ws.diff(initial, second.snapshot_id)
    assert added.paths == ("docs/a.md", "docs/b.md")
    assert {change.kind.value for change in added.changes} == {"added"}

    third = ws.write(
        "docs/a.md",
        b"changed",
        base_snapshot=second.snapshot_id,
        expected_blob=first.blob,
    )
    modified = ws.diff(second.snapshot_id, third.snapshot_id)
    assert modified.paths == ("docs/a.md",)
    assert modified.changes[0].kind.value == "modified"
    assert modified.changes[0].before is not None
    assert modified.changes[0].after is not None


def test_diff_of_same_snapshot_is_empty() -> None:
    ws = _workspace()
    write = ws.write(
        "docs/a.md",
        b"one",
        base_snapshot=ws.current.snapshot_id,
        expected_blob=None,
    )
    diff = ws.diff(write.snapshot_id, write.snapshot_id)
    assert diff.empty
    assert diff.paths == ()


def test_diff_unknown_snapshot_is_explicit() -> None:
    ws = _workspace()
    with pytest.raises(UnknownPath):
        ws.diff("no-such-snapshot", ws.current.snapshot_id)
