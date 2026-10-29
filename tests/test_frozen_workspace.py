"""判据：**工作空间冻结、锁、路径边界。**

> 用户 2026-10-25：**"内部可编辑空间和选择工作空间就冻结。"**
"""

from __future__ import annotations

import dataclasses

import pytest
from conftest import LOCKED_CONTENT, LOCKED_PATH, write

from reassay.io_gate import FakeIoFile
from reassay.metronome import Metronome, NotFound, VirtualText
from reassay.types import Conflict, Workspace, _normalize


def test_workspace_is_immutable(workspace: Workspace) -> None:
    with pytest.raises(dataclasses.FrozenInstanceError):
        workspace.paths = ("other/",)  # type: ignore[misc]


def test_out_of_scope_write_is_reported(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "src/other.py", "x"))
    assert metronome.tick().outcomes[0].conflict is Conflict.OUT_OF_SCOPE


def test_out_of_scope_read_raises(workspace: Workspace) -> None:
    with pytest.raises(NotFound):
        VirtualText(workspace).read("src/other.py")


def test_sibling_prefix_does_not_count(workspace: Workspace) -> None:
    assert not workspace.contains("docswhatever.md")


@pytest.mark.parametrize(
    "target",
    [
        "docs/../etc/passwd",
        "docs/../../x",
        "../etc/passwd",
        "/etc/passwd",
        "C:/Windows/system32",
        "",
    ],
)
def test_escaping_paths_are_rejected(workspace: Workspace, target: str) -> None:
    """**危险形态**：``docs/../etc/passwd`` 原样以 ``docs/`` 开头。"""
    assert not workspace.contains(target)


@pytest.mark.parametrize(
    ("raw", "expected"),
    [
        ("docs/a.md", "docs/a.md"),
        ("docs/./a.md", "docs/a.md"),
        ("docs//a.md", "docs/a.md"),
        ("docs\\a.md", "docs/a.md"),
        ("docs/../etc/passwd", "etc/passwd"),
    ],
)
def test_normalisation(raw: str, expected: str) -> None:
    assert _normalize(raw) == expected


def test_windows_separator_is_accepted(workspace: Workspace) -> None:
    assert workspace.contains("docs\\a.md")
    assert not workspace.contains("docs\\..\\..\\x")


def test_root_prefix_does_not_swallow_everything() -> None:
    assert not Workspace(name="w", paths=("",)).contains("docs/a.md")


def test_lock_matches_by_content(workspace: Workspace) -> None:
    lock = workspace.lock_for(LOCKED_PATH)
    assert lock is not None
    assert lock.matches(LOCKED_CONTENT)
    assert not lock.matches("别的内容")


def test_writing_back_identical_content_is_not_a_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**锁保护的是内容，不是"不许写"。**"""
    io.write(write(1, LOCKED_PATH, LOCKED_CONTENT))
    assert metronome.tick().outcomes[0].conflict is Conflict.NONE


def test_locked_content_is_not_overwritten(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    io.write(write(1, LOCKED_PATH, "篡改"))
    metronome.tick()
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT


def test_checkpoint_and_restore(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    cp = text.checkpoint()
    text.apply("docs/free.md", "改了")
    text.restore(cp)
    assert text.read("docs/free.md") == ""
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT


def test_unknown_checkpoint_raises(workspace: Workspace) -> None:
    with pytest.raises(NotFound):
        VirtualText(workspace).restore(999)


def test_check_does_not_mutate(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    text.check(LOCKED_PATH, "篡改")
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT


def test_touching_lock_covers_all_three_shapes(workspace: Workspace) -> None:
    """**三种情形都算碰到锁。**

    | target | 锁 | 结论 |
    |---|---|---|
    | 等于锁路径 | 就是它 | 碰到 |
    | 在锁路径下面 | — | 碰到 |
    | 锁在其下面 | — | 碰到 |
    """
    assert workspace.touching_lock("docs/principles.md") is not None
    assert workspace.touching_lock("docs/free.md") is None
    assert workspace.touching_lock("docs") is not None          # 它下面有锁
    assert workspace.touching_lock("out") is None
