"""删除的语义：**看不见 + 锁住，不是真删**（用户 2026-11-01）。

> **"让 rm 语义变更，只是看不到并且锁住，而不是真正删除。"**

三条要钉住，缺一条这个设计就没意义：

1. **看不见**：`read` / `list_dir` / `stat_path` 都当它不存在；
2. **锁住**：`write` / `rename` 碰到它报 `path_locked`——否则一条 `rm` 会被一次
   写悄悄覆盖，"删过"这件事就没人记得；
3. **可逆**：`restore_path` 把标记去掉，内容与删之前一模一样。

第四条是"删过的东西还在表里"的直接后果：**它占着名字**。这条列在下面第三个
小节，它是这个设计真正的代价。
"""

from __future__ import annotations

import pytest

from reassay.kernel.state import (
    NotDeleted,
    PathLocked,
    StateSnapshot,
    UnknownPath,
    Version,
    VersionedWorkspace,
)

BLOB = "a" * 40


def _workspace() -> VersionedWorkspace:
    return VersionedWorkspace(paths=("docs",), clock=lambda: 100.0)


def _put(workspace: VersionedWorkspace, path: str, data: bytes) -> None:
    version = workspace.current.visible_of(path)
    workspace.write(
        path,
        data,
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None if version is None else version.blob,
    )


def _delete(workspace: VersionedWorkspace, path: str) -> None:
    version = workspace.current.visible_of(path)
    assert version is not None
    workspace.delete(
        path,
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=version.blob,
    )


# ---------------------------------------------------------------- 看不见

def test_a_deleted_path_is_invisible() -> None:
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")

    with pytest.raises(UnknownPath):
        workspace.read("docs/a.md")
    assert workspace.version_of("docs/a.md") is None
    assert "docs/a.md" not in workspace.current.paths


def test_the_tombstone_keeps_the_content_address() -> None:
    """**内容没被删**，只是这一版看不见了——这是"可逆"的地基。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    before = workspace.current.visible_of("docs/a.md")
    assert before is not None
    _delete(workspace, "docs/a.md")

    tombstone = workspace.current.version_of("docs/a.md")
    assert tombstone is not None
    assert tombstone.deleted is True
    assert tombstone.blob == before.blob  # 同一个地址


def test_the_path_still_takes_part_in_the_snapshot_id() -> None:
    """墓碑**进摘要**。否则"锁着"和"没这条路径"会是同一个快照，
    就没人知道那个路径被占着了。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")
    with_tombstone = workspace.current.snapshot_id

    other = _workspace()
    other.write(
        "docs/b.md",
        b"A",
        base_snapshot=other.current.snapshot_id,
        expected_blob=None,
    )
    assert other.current.snapshot_id != with_tombstone


# ---------------------------------------------------------------- 锁住

def test_writing_over_a_tombstone_is_refused() -> None:
    """**这条是整个设计的关键**：看不见 ≠ 可以覆盖。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")
    snapshot = workspace.current.snapshot_id

    with pytest.raises(PathLocked, match="墓碑"):
        workspace.write("docs/a.md", b"B", base_snapshot=snapshot, expected_blob=None)
    assert workspace.current.snapshot_id == snapshot  # 什么都没发生


def test_moving_onto_a_tombstone_is_refused() -> None:
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _put(workspace, "docs/b.md", b"B")
    _delete(workspace, "docs/b.md")
    version = workspace.current.visible_of("docs/a.md")
    assert version is not None

    with pytest.raises(PathLocked):
        workspace.rename(
            "docs/a.md",
            "docs/b.md",
            base_snapshot=workspace.current.snapshot_id,
            expected_blob=version.blob,
        )


def test_moving_a_tombstone_is_unknown_path() -> None:
    """源看不见就搬不了——但报的是"没有它"，不是"锁住"：调用方看不见它。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")

    with pytest.raises(UnknownPath):
        workspace.rename(
            "docs/a.md",
            "docs/b.md",
            base_snapshot=workspace.current.snapshot_id,
            expected_blob=BLOB,
        )


def test_moving_frees_the_source_and_keeps_it() -> None:
    """`mv a b` **也留墓碑**：否则改名等于把 `a` 悄悄解放了。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    version = workspace.current.visible_of("docs/a.md")
    assert version is not None
    workspace.rename(
        "docs/a.md",
        "docs/b.md",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=version.blob,
    )

    assert workspace.read("docs/b.md").data == b"A"
    assert workspace.holds("docs/a.md") is True
    assert workspace.version_of("docs/a.md") is None


def test_the_name_is_held_until_restored() -> None:
    """**这个设计的代价**：删掉的路径还占着名字，新建同名文件必须报错。

    不是 bug，是"锁住"的定义。出路是 `restore_path` 或换个名字。
    """
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")

    with pytest.raises(PathLocked):
        _put(workspace, "docs/a.md", b"new")


# ---------------------------------------------------------------- 可逆

def test_restore_brings_the_same_content_back() -> None:
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")
    result = workspace.restore_path(
        "docs/a.md", base_snapshot=workspace.current.snapshot_id
    )

    assert result.blob is not None
    assert workspace.read("docs/a.md").data == b"A"
    assert workspace.holds("docs/a.md") is False


def test_restore_ignores_changes_made_meanwhile() -> None:
    """**只回滚删除本身**：中间写过别的文件，也不影响它恢复成删之前的样子。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")
    _put(workspace, "docs/other.md", b"X")

    workspace.restore_path("docs/a.md", base_snapshot=workspace.current.snapshot_id)
    assert workspace.read("docs/a.md").data == b"A"
    assert workspace.read("docs/other.md").data == b"X"


def test_restore_needs_a_baseline() -> None:
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")
    with pytest.raises(Exception):  # StaleSnapshot
        workspace.restore_path("docs/a.md", base_snapshot="nope")


def test_restoring_a_live_path_is_refused() -> None:
    """悄悄成功比报错糟：那会让"恢复"看起来对任何路径都成立。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    with pytest.raises(NotDeleted):
        workspace.restore_path("docs/a.md", base_snapshot=workspace.current.snapshot_id)


def test_deleting_twice_is_unknown_path() -> None:
    """看不见的东西删不掉——与"它不该存在"是同一个回答。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")
    with pytest.raises(UnknownPath):
        workflow_delete_again(workspace)


def workflow_delete_again(workspace: VersionedWorkspace) -> None:
    workspace.delete(
        "docs/a.md",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )


# ---------------------------------------------------------------- diff 与线上形态

def test_diff_sees_a_delete_as_removed() -> None:
    """人期望的是"它没了"——diff 里就该是 `removed`，不是"改了一版"。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    before = workspace.current.snapshot_id
    _delete(workspace, "docs/a.md")
    changes = workspace.diff(before, workspace.current.snapshot_id).changes
    assert len(changes) == 1
    assert changes[0].kind.value == "removed"
    assert changes[0].path == "docs/a.md"


def test_json_marks_only_tombstones() -> None:
    """正常行**不写** `deleted`——老记录的读法就还成立。"""
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _put(workspace, "docs/b.md", b"B")
    _delete(workspace, "docs/a.md")
    row = workspace.current.to_json()
    versions = row["versions"]
    assert isinstance(versions, dict)
    assert versions["docs/a.md"]["deleted"] is True
    assert "deleted" not in versions["docs/b.md"]


def test_json_round_trips_the_tombstone() -> None:
    workspace = _workspace()
    _put(workspace, "docs/a.md", b"A")
    _delete(workspace, "docs/a.md")
    restored = StateSnapshot.from_json(workspace.current.to_json())
    assert restored.holds("docs/a.md") is True
    assert restored.visible_versions() == ()


def test_old_rows_have_no_deleted_field() -> None:
    """老记录里没有 `deleted`，读出来是空——**看得见**。"""
    row = {
        "ordinal": 1,
        "parent": None,
        "versions": {"docs/a.md": {"blob": BLOB, "ordinal": 1}},
    }
    snapshot = StateSnapshot.from_json(row)
    version = snapshot.version_of("docs/a.md")
    assert version is not None
    assert version.deleted is False
    assert snapshot.visible_versions() == snapshot.versions


def test_version_defaults_to_visible() -> None:
    assert Version(blob=BLOB, ordinal=1).visible is True
    assert Version(blob=BLOB, ordinal=1, deleted=True).visible is False


# ---------------------------------------------------------------- 经内核

def _gateway(tmp_path):
    from reassay.kernel.grants import Grant
    from reassay.kernel.interface import Gateway

    gateway = Gateway.open(
        state_dir=tmp_path / "state", paths=("docs",), clock=lambda: 1_000.0
    )
    for capability in ("write", "delete_path", "restore_path", "move_path"):
        gateway.kernel.issue_grant(
            Grant(
                grant_id=f"g-{capability}",
                subject="alice",
                capability=capability,
                version=1,
                paths=("docs",),
                issued_by="t",
                issued_at=1_000.0,
                expires_at=9_999_999.0,
            )
        )
    return gateway


def test_a_deleted_file_disappears_from_the_world(tmp_path) -> None:
    import json

    from reassay.kernel.session import ResultStatus

    gateway = _gateway(tmp_path)
    gateway.accept('write docs/a.md "A"', user_id="alice")
    deleted = gateway.accept("delete_path docs/a.md", user_id="alice")
    assert deleted.status is ResultStatus.OK, deleted.detail

    read = gateway.accept("read docs/a.md", user_id="alice")
    assert read.status is not ResultStatus.OK

    listing = gateway.accept("list_dir .", user_id="alice")
    assert listing.status is ResultStatus.OK, listing.detail
    assert listing.data is not None
    assert json.loads(listing.data)["entries"] == []


def test_the_name_is_locked_for_writes(tmp_path) -> None:
    """**这条是整个设计的关键**：删掉的路径不能被一次写悄悄覆盖。"""
    from reassay.kernel.session import ResultStatus

    gateway = _gateway(tmp_path)
    gateway.accept('write docs/a.md "A"', user_id="alice")
    gateway.accept("delete_path docs/a.md", user_id="alice")

    result = gateway.accept('write docs/a.md "B"', user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_locked"
    assert gateway.accept("read docs/a.md", user_id="alice").status is not ResultStatus.OK


def test_restore_path_brings_it_back(tmp_path) -> None:
    from reassay.kernel.session import ResultStatus

    gateway = _gateway(tmp_path)
    gateway.accept('write docs/a.md "A"', user_id="alice")
    gateway.accept("delete_path docs/a.md", user_id="alice")
    restored = gateway.accept("restore_path docs/a.md", user_id="alice")
    assert restored.status is ResultStatus.OK, restored.detail
    assert gateway.accept("read docs/a.md", user_id="alice").data == b"A"


def test_restoring_a_live_path_is_a_coded_failure(tmp_path) -> None:
    from reassay.kernel.session import ResultStatus

    gateway = _gateway(tmp_path)
    gateway.accept('write docs/a.md "A"', user_id="alice")
    result = gateway.accept("restore_path docs/a.md", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "not_deleted"


def test_restoring_something_that_never_existed_is_path_not_found(tmp_path) -> None:
    from reassay.kernel.session import ResultStatus

    gateway = _gateway(tmp_path)
    result = gateway.accept("restore_path docs/nope.md", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_not_found"

