"""路径投影：**目录是投影出来的，不是快照里的条目。**

`paths.py` 是纯函数——输入是快照的版本表，输出是"这一层有什么"。
所以这里的用例**一行都不碰工作区**：它们钉的是投影的规矩（直接孩子、
根永远存在、冲突不猜、不跑出去），不是内核行为。进内核的用例在
`test_kernel_paths_tools.py`。
"""

from __future__ import annotations

import pytest

from reassay.kernel import paths
from reassay.kernel.state import Version


def _table(*spec: tuple[str, str]) -> tuple[tuple[str, Version], ...]:
    return tuple(
        (path, Version(blob=blob, ordinal=index))
        for index, (path, blob) in enumerate(spec, start=1)
    )


# ---------------------------------------------------------------- 根

def test_root_is_the_dot_not_an_empty_string() -> None:
    """根不是一条路径，它是整张版本表。`""`、`.`、`./` 都指向它。"""
    for raw in ("", ".", "./"):
        assert paths.node_path(raw) == "."


def test_empty_workspace_still_lists_its_root() -> None:
    """**根永远存在**——哪怕是空工作区。否则 `list_dir` 在空仓里就不可用。"""
    listing = paths.list_dir((), ".")
    assert listing.entries == ()
    assert listing.total == 0


def test_root_is_a_dir() -> None:
    assert paths.is_dir((), ".") is True
    assert paths.is_file(".") is False


# ---------------------------------------------------------------- 直接孩子

def test_children_are_direct_only() -> None:
    """**只列直接孩子**：`docs/sub/deep/c.md` 不会出现在 `docs` 这一层。"""
    table = _table(
        ("docs/a.md", "a"),
        ("docs/sub/b.md", "b"),
        ("docs/sub/deep/c.md", "c"),
    )
    listing = paths.list_dir(table, "docs")
    assert [(entry.name, entry.kind) for entry in listing.entries] == [
        ("a.md", "file"),
        ("sub", "dir"),
    ]


def test_directories_are_projected_from_prefixes() -> None:
    """目录没有自己的条目——它只是"有一堆路径以它开头"。"""
    table = _table(("docs/sub/b.md", "b"))
    entry = paths.stat_path(table, "docs/sub")
    assert entry.kind == "dir"
    assert entry.blob is None
    assert entry.ordinal is None


def test_files_come_before_directories_and_each_is_sorted() -> None:
    table = _table(
        ("d/z.md", "z"),
        ("d/a.md", "a"),
        ("d/zz/x", "x"),
        ("d/aa/y", "y"),
    )
    listing = paths.list_dir(table, "d")
    assert [entry.name for entry in listing.files] == ["a.md", "z.md"]
    assert [entry.name for entry in listing.dirs] == ["aa", "zz"]
    assert [entry.name for entry in listing.entries] == ["a.md", "z.md", "aa", "zz"]


def test_total_counts_every_path_not_just_this_level() -> None:
    table = _table(("d/a.md", "a"), ("d/sub/b.md", "b"), ("e/c.md", "c"))
    assert paths.list_dir(table, "d").total == 3


def test_file_entries_carry_blob_and_ordinal() -> None:
    table = _table(("docs/a.md", "blob-a"))
    (entry,) = paths.list_dir(table, "docs").files
    assert entry.blob == "blob-a"
    assert entry.ordinal == 1
    assert entry.path == "docs/a.md"


def test_missing_directory_is_path_not_found() -> None:
    with pytest.raises(paths.PathError) as caught:
        paths.list_dir(_table(("docs/a.md", "a")), "src")
    assert caught.value.code == "path_not_found"


def test_listing_a_file_path_is_path_not_found() -> None:
    """按路径列"文件里的东西"没有意义——它不是目录，也没有孩子。"""
    with pytest.raises(paths.PathError) as caught:
        paths.list_dir(_table(("docs/a.md", "a")), "docs/a.md")
    assert caught.value.code == "path_not_found"


# ---------------------------------------------------------------- 冲突

def test_name_that_is_both_file_and_prefix_is_refused() -> None:
    """`docs` 与 `docs/a.md` 可以同时存在（两条独立路径），投影到树上就矛盾。

    **不猜哪个优先**：静默择一会让 `list_dir` 的结果说不清是从哪条路径来的。
    """
    table = _table(("docs", "a"), ("docs/x.md", "b"))
    with pytest.raises(paths.PathError) as caught:
        paths.children_of(table, ".")
    assert caught.value.code == "path_ambiguous"


# ---------------------------------------------------------------- 边界

@pytest.mark.parametrize("raw", ["/abs/path", "../up", "a/../../b"])
def test_escaping_the_root_is_out_of_scope(raw: str) -> None:
    with pytest.raises(paths.PathError) as caught:
        paths.node_path(raw)
    assert caught.value.code == "path_out_of_scope"


def test_backslashes_normalize_like_slashes() -> None:
    """路径规范化与 `state.normalize_path` 是同一套，不是第二套。"""
    assert paths.node_path("docs\\sub\\a.md") == "docs/sub/a.md"


def test_trailing_slash_does_not_create_a_second_name() -> None:
    table = _table(("docs/a.md", "a"))
    assert paths.node_path("docs/") == "docs"
    assert paths.is_dir(table, "docs/") is True


def test_stat_missing_is_path_not_found() -> None:
    with pytest.raises(paths.PathError) as caught:
        paths.stat_path(_table(("docs/a.md", "a")), "docs/zzz")
    assert caught.value.code == "path_not_found"


def test_entry_with_size_keeps_everything_else() -> None:
    """`Entry` 不可变：补大小返回新的一条，原记录不动。"""
    table = _table(("docs/a.md", "a"))
    original = paths.stat_path(table, "docs/a.md")
    bigger = original.with_size(11)
    assert original.size is None
    assert bigger.size == 11
    assert (bigger.path, bigger.blob, bigger.ordinal) == (
        original.path,
        original.blob,
        original.ordinal,
    )
