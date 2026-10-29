"""判据：**工作空间的边界与锁的判定，逐条钉住。**

这些函数都不是"调用一次看看"能测住的——它们的每个分支都对应一条语义：

| 函数 | 变体存活意味着 |
|---|---|
| ``contains`` | 工作区边界松了（写到了不该写的路径）或紧了（合法路径被拒） |
| ``touching_lock`` | 锁判定漏了一种"碰到"，等于锁可以被绕过 |
| ``__post_init__`` | 顺序不固定，于是"同样的工作区"指纹不稳定 |
"""

from __future__ import annotations

import pytest

from reassay.types import Lock, Workspace


def _ws(*paths: str, locks: tuple[Lock, ...] = ()) -> Workspace:
    return Workspace(name="w", paths=paths, locks=locks)


# ------------------------------------------------------- contains


@pytest.mark.parametrize(
    "target",
    [
        "docs/a.md",
        "docs/a/b/c.md",
        "docs/./a.md",
        "docs/x/../a.md",
        "docs\\a.md",
    ],
)
def test_contains_accepts_inside_paths(target: str) -> None:
    assert _ws("docs/").contains(target) is True


@pytest.mark.parametrize("target", ["docs", "docs/"])
def test_contains_rejects_the_directory_itself(target: str) -> None:
    """**目录本身不在工作区里**——工作区是它下面的路径集合。

    这不是疏漏，是既有语义（``docs/`` 规范化成 ``docs``，而 ``contains``
    要求 ``== p`` 或 ``startswith(p + "/")``）。把它钉住，免得以后
    "顺手"改成包含自己——那会让写目录变成合法操作。
    """
    assert _ws("docs/").contains(target) is False


@pytest.mark.parametrize(
    "target",
    [
        "src/a.py",
        "docs2/a.md",
        "docsa.md",
        "",
        "/docs/a.md",
        "docs/../etc/passwd",
        "../docs/a.md",
    ],
)
def test_contains_rejects_outside_paths(target: str) -> None:
    """**边界要靠分隔符挡，不能靠字符串前缀。**

    ``docs2/a.md`` 与 ``docsa.md`` 都以 ``docs`` 开头但不是它下面的路径；
    ``docs/../etc/passwd`` 规范化之后逃出了工作区。
    """
    assert _ws("docs/").contains(target) is False


def test_contains_checks_every_declared_path() -> None:
    """声明了多个路径时，**每一个都要被查**——不是只看第一个或最后一个。"""
    ws = _ws("docs/", "src/", "tests/")
    assert ws.contains("docs/a.md") is True
    assert ws.contains("src/a.py") is True
    assert ws.contains("tests/a.py") is True
    assert ws.contains("other/a.py") is False


def test_contains_without_declared_paths_is_false() -> None:
    """一条路径都没声明 → 什么都没有。"""
    assert _ws().contains("docs/a.md") is False


# ------------------------------------------------------- touch / lock


def _locked() -> Workspace:
    return _ws(
        "docs/",
        locks=(
            Lock("docs/principles.md", "原始"),
            Lock("docs/deep/note.md", "原始"),
        ),
    )


@pytest.mark.parametrize(
    "target",
    [
        "docs/principles.md",
        "docs/principles.md/",
        "docs/principles.md/x",
        "docs",
        "docs/",
        "docs/deep",
        "docs/deep/note.md",
    ],
)
def test_touching_lock_finds_containment_either_direction(target: str) -> None:
    """三种情形都算碰到：**等于 / 在下面 / 下面有它**。

    只要去掉其中任一条判断，就有一类"碰到锁却判定为没碰到"——
    那等于锁可以被绕过。
    """
    assert _locked().touching_lock(target) is not None


@pytest.mark.parametrize(
    "target",
    [
        "docs/free.md",
        "docs/deep/free.md",
        "docs/principlez",
        "src",
        "",
        "/docs/principles.md",
        "docs/../docs/principles.md.bak",
    ],
)
def test_touching_lock_rejects_unrelated_paths(target: str) -> None:
    assert _locked().touching_lock(target) is None


def test_lock_for_exact_path_only() -> None:
    ws = _locked()
    assert ws.lock_for("docs/principles.md") is not None
    assert ws.lock_for("docs/principles.md/x") is None, "精确匹配，不是前缀"
    assert ws.lock_for("docs") is None
    assert ws.lock_for("") is None


def test_lock_for_ignores_unresolvable() -> None:
    assert _locked().lock_for("../docs/principles.md") is None


# ------------------------------------------------------- 冻结时排序


def test_paths_are_sorted_at_construction() -> None:
    """声明顺序不同、内容相同的工作空间必须**相等**。

    排序被拿掉之后，``Workspace(paths=("a/", "b/"))`` 与
    ``Workspace(paths=("b/", "a/"))`` 就会不相等，指纹也不一样——
    而"同样的工作区"本应是同一个东西。
    """
    a = _ws("docs/", "src/")
    b = _ws("src/", "docs/")
    assert a.paths == ("docs/", "src/")
    assert a == b
    assert a.paths == b.paths


def test_locks_are_sorted_by_path() -> None:
    a = _ws("docs/", locks=(Lock("docs/b.md", "x"), Lock("docs/a.md", "y")))
    b = _ws("docs/", locks=(Lock("docs/a.md", "y"), Lock("docs/b.md", "x")))
    assert [l.path for l in a.locks] == ["docs/a.md", "docs/b.md"]
    assert a == b


def test_paths_are_frozen() -> None:
    """一次定死——不能在运行中追加。"""
    ws = _ws("docs/")
    with pytest.raises(Exception):
        ws.paths = ("docs/", "src/")  # type: ignore[misc]
