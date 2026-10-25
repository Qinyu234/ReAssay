"""路径规范化：工作空间的边界必须是**跨平台一致**的。

## 为什么单独测这个

e2e 跑的时候 ``../etc/passwd`` 恰好被拒——**那是巧合**，
因为它不以 ``docs/`` 开头。真正危险的是 ``docs/../etc/passwd``：
原样比前缀会**通过**检查，而它指向工作空间外。

用户 2026-10-25：**"选择工作空间就冻结"**。
冻结要成立，边界判定就不能靠巧合。
"""

from __future__ import annotations

import pytest

from myagi.types import Workspace, _normalize


WORKSPACE = Workspace(name="w", paths=("docs/", "src/myagi/"))


def test_plain_paths_are_inside() -> None:
    assert WORKSPACE.contains("docs/a.md")
    assert WORKSPACE.contains("docs/sub/b.md")
    assert WORKSPACE.contains("src/myagi/core.py")


def test_outside_paths_are_rejected() -> None:
    assert not WORKSPACE.contains("other/a.md")
    assert not WORKSPACE.contains("docswhatever.md")


def test_dot_segments_are_collapsed() -> None:
    assert _normalize("docs/./a.md") == "docs/a.md"
    assert _normalize("docs//a.md") == "docs/a.md"


def test_escaping_with_dotdot_is_rejected() -> None:
    """**核心用例。** ``docs/../etc/passwd`` 原样以 ``docs/`` 开头，但指向外面。"""
    assert _normalize("docs/../etc/passwd") == "etc/passwd"
    assert not WORKSPACE.contains("docs/../etc/passwd")


def test_leading_dotdot_is_rejected() -> None:
    assert _normalize("../etc/passwd") is None
    assert not WORKSPACE.contains("../etc/passwd")


def test_deep_escape_is_rejected() -> None:
    assert _normalize("../../x") is None
    assert not WORKSPACE.contains("src/../../x")


def test_absolute_paths_are_rejected() -> None:
    """工作空间是相对的；绝对路径一律不在内。"""
    assert _normalize("/etc/passwd") is None
    assert not WORKSPACE.contains("/etc/passwd")
    assert not WORKSPACE.contains("C:/Windows/system32")


def test_windows_separators_are_normalised() -> None:
    """**反斜杠统一成斜杠。**

    不这样做，同一份指令在 Windows 上写成 ``docs\\a.md``
    就会被判成范围外，而 Linux 上是通过的——判定结果依赖平台，那就不叫冻结。
    """
    assert _normalize("docs\\a.md") == "docs/a.md"
    assert WORKSPACE.contains("docs\\a.md")


def test_dotdot_after_backslash_is_also_rejected() -> None:
    assert _normalize("docs\\..\\etc\\passwd") == "etc/passwd"
    assert not WORKSPACE.contains("docs\\..\\etc\\passwd")


def test_lock_lookup_uses_normalised_path() -> None:
    from myagi.types import Lock

    ws = Workspace(name="w", paths=("docs/",), locks=(Lock("docs/p.md", "原文"),))
    assert ws.lock_for("docs/./p.md") is not None


def test_empty_paths_are_rejected() -> None:
    assert _normalize("") is None
    assert not WORKSPACE.contains("")


def test_workspace_with_root_prefix() -> None:
    """``paths=("",)`` 会退化成"全部路径"——这里确认它不会悄悄成立。"""
    ws = Workspace(name="w", paths=("",))
    # _normalize("") 为 None；空前缀 ``.rstrip('/') + '/'`` 是 "/"，
    # 与任何规范路径（都不以 / 开头）都不匹配
    assert not ws.contains("docs/a.md")
