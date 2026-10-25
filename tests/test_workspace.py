"""工作空间与锁：冻结的语义。"""

from __future__ import annotations

import pytest
from conftest import write

from myagi.metronome import VirtualText
from myagi.types import Conflict, digest, Lock, Workspace


def test_workspace_contains_prefix() -> None:
    ws = Workspace(name="w", paths=("docs/",))
    assert ws.contains("docs/a.md")
    assert ws.contains("docs/sub/b.md")
    assert not ws.contains("src/a.py")
    # 前缀必须按路径段匹配，不能光比字符串
    assert not ws.contains("docswhatever.md")


def test_workspace_paths_are_frozen() -> None:
    """**工作空间一次定死。**"""
    ws = Workspace(name="w", paths=("docs/", "src/"))
    assert ws.paths == ("docs/", "src/")  # 排序后仍可读
    with pytest.raises(Exception):
        ws.paths = ("other/",)  # type: ignore[misc]


def test_lock_matches_by_content_fingerprint() -> None:
    """锁比对的是**内容指纹**，不是 mtime——文件被 touch 不算改动。"""
    lock = Lock(path="docs/p.md", content="原始")
    assert lock.matches("原始")
    assert not lock.matches("别的")


def test_text_starts_from_locked_content(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    assert text.read("docs/principles.md") == "原始内容"


def test_check_out_of_scope(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    assert text.check("src/a.py", "x") is Conflict.OUT_OF_SCOPE


def test_check_unlocked_path_is_fine(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    assert text.check("docs/other.md", "任意内容") is Conflict.NONE


def test_check_locked_path_same_content_is_fine(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    assert text.check("docs/principles.md", "原始内容") is Conflict.NONE


def test_check_locked_path_different_content_is_locked(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    assert text.check("docs/principles.md", "篡改") is Conflict.LOCKED


def test_check_does_not_apply(workspace: Workspace) -> None:
    """``check`` **只判断不改**。"""
    text = VirtualText(workspace)
    text.check("docs/principles.md", "篡改")
    assert text.read("docs/principles.md") == "原始内容"


def test_apply_changes_content(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    text.apply("docs/a.md", "新")
    assert text.read("docs/a.md") == "新"


def test_read_out_of_scope_raises(workspace: Workspace) -> None:
    from myagi.metronome import NotFound

    text = VirtualText(workspace)
    with pytest.raises(NotFound):
        text.read("src/a.py")
