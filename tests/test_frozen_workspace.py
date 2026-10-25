"""判据：**工作空间冻结，锁住的改不动。**

> 用户 2026-10-25：**"内部可编辑空间和选择工作空间就冻结。"**
> **"如果检测到被锁的内容被更改，校验后按照内部快照更新"** ——
> 确认后：不自动裁决，置 pending 等人确认。

"冻结"有四个可验的成分：

1. 范围**一次定死**（类型层面不可变）
2. 范围外**不静默忽略**，要报
3. 路径边界**靠规范化判断**，不靠字符串前导
4. 锁比的是**内容**，不是"不许写"
"""

from __future__ import annotations

import dataclasses

import pytest
from conftest import LOCKED_CONTENT, LOCKED_PATH, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import NotFound, VirtualText
from myagi.types import Conflict, Lock, Workspace, _normalize


# ------------------------------------------------ 成分 1：一次定死


def test_workspace_is_immutable(workspace: Workspace) -> None:
    with pytest.raises(dataclasses.FrozenInstanceError):
        workspace.paths = ("other/",)  # type: ignore[misc]


def test_paths_are_stored_sorted(workspace: Workspace) -> None:
    assert workspace.paths == tuple(sorted(workspace.paths))


# ---------------------------------------------- 成分 2：范围外要报


def test_out_of_scope_write_is_reported(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "src/other.py", "x"))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.OUT_OF_SCOPE


def test_out_of_scope_read_raises(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    with pytest.raises(NotFound):
        text.read("src/other.py")


def test_sibling_prefix_does_not_count(workspace: Workspace) -> None:
    """``docswhatever.md`` 不以 ``docs/`` 为**路径段**，不算在内。"""
    assert not workspace.contains("docswhatever.md")


# -------------------------------------- 成分 3：边界靠规范化，不靠前导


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
    """**危险形态**：``docs/../etc/passwd`` 原样以 ``docs/`` 开头，
    不做规范化就会**通过**检查。

    e2e 里 ``../etc/passwd`` 被拒过一次，**那是巧合**——
    它碰巧不以 ``docs/`` 开头。这条测的是不靠巧合的那一半。
    """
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
    """**反斜杠要认。**

    否则同一份指令在 Windows 上写成 ``docs\\a.md`` 被判范围外，
    在 Linux 上通过——判定依赖平台就不叫冻结。
    """
    assert workspace.contains("docs\\a.md")
    assert workspace.contains("docs\\..\\..\\x") is False


def test_empty_path_is_not_inside(workspace: Workspace) -> None:
    assert not workspace.contains("")


def test_root_prefix_does_not_swallow_everything() -> None:
    """``paths=("",)`` 不能退化成"全部路径"。"""
    ws = Workspace(name="w", paths=("",))
    assert not ws.contains("docs/a.md")


# ------------------------------------- 成分 4：锁比内容，不是禁止写


def test_lock_lookup(workspace: Workspace) -> None:
    assert workspace.lock_for(LOCKED_PATH) is not None
    assert workspace.lock_for("docs/./principles.md") is not None
    assert workspace.lock_for("docs/other.md") is None


def test_lock_matches_by_content(workspace: Workspace) -> None:
    lock = workspace.lock_for(LOCKED_PATH)
    assert lock is not None
    assert lock.matches(LOCKED_CONTENT)
    assert not lock.matches("别的内容")


def test_writing_back_identical_content_is_not_a_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**锁保护的是内容，不是"不许写"。**

    上一版 ``Lock.content`` 存原文、``check`` 却拿 ``digest()`` 比，
    永远不等——写回原样也被判冲突。这条测的就是那个 bug。
    """
    io.write(write(1, LOCKED_PATH, LOCKED_CONTENT))
    assert metronome.tick().outcomes[0].conflict is Conflict.NONE


def test_changed_locked_content_is_a_conflict(
    metronome: Metronome, io: FakeIoFile
) -> None:
    io.write(write(1, LOCKED_PATH, "篡改"))
    assert metronome.tick().outcomes[0].conflict is Conflict.LOCKED


def test_locked_content_is_not_overwritten(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """冲突时**不覆盖**。"""
    io.write(write(1, LOCKED_PATH, "篡改"))
    metronome.tick()
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT


def test_unlocked_path_inside_workspace_is_writable(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    io.write(write(1, "docs/free.md", "随便写"))
    metronome.tick()
    assert text.read("docs/free.md") == "随便写"


# ------------------------------------------------- checkpoint / restore


def test_text_remembers_a_checkpoint(workspace: Workspace) -> None:
    """回退要有物质基础——"冲突前的文本"必须真的被存下来。"""
    text = VirtualText(workspace)
    cp = text.checkpoint()
    text.apply("docs/free.md", "改了")
    assert text.read("docs/free.md") == "改了"

    text.restore(cp)
    assert text.read("docs/free.md") == ""


def test_restore_does_not_forget_locks(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    text.restore(0)
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT


def test_unknown_checkpoint_raises(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    with pytest.raises(NotFound):
        text.restore(999)


def test_check_does_not_mutate(workspace: Workspace) -> None:
    text = VirtualText(workspace)
    text.check(LOCKED_PATH, "篡改")
    assert text.read(LOCKED_PATH) == LOCKED_CONTENT
