"""判据：**快筛只是快筛，放行与否不能靠它决定。**

> 用户 2026-10-25：**"先判断明显不会有交集，再使用副本进行对比。"**

## 为什么这个函数值得单独测

``_may_intersect`` 是冲突判定的第一段——它说 ``False`` 时，那一对指令
**根本不进副本试跑**，于是永远不会被判成冲突。所以它的每一个"保守"
（返回 ``True``）都承担一条语义：

| 输入 | 必须返回 | 为什么 |
|---|---|---|
| 两边都是规范不了的空路径 | ``True`` | 判定不出来 ≠ 一定无交集 |
| 只有一边规范不了 | ``True`` | 同上，而且放行必须是单边的 |
| 同路径 / 一方包含另一方 | ``True`` | 可能相交 |
| 前缀相同但**不是同一棵子树** | ``False`` | `a` 与 `ab`：`"a".startswith("ab/")` 不成立 |
| 互不包含 | ``False`` | 明显不相交 |

mutation 显示：把上面任何一条改成它的反面，测试都不红——因为当时
**没有任何测试直接调用这个函数**，唯一经过它的是 ``test_stale_scan``
里那条空路径用例，而那条只覆盖了"两边都空"。
"""

from __future__ import annotations

import pytest

from reassay.metronome import _may_intersect


@pytest.mark.parametrize(
    ("a", "b"),
    [
        ("docs/a.md", "docs/a.md"),
        ("docs/a.md", "docs"),
        ("docs", "docs/a.md"),
        ("docs/a.md", "docs"),
        ("docs/", "docs"),
        ("docs", "docs/"),
        ("docs/a/b/c.md", "docs/a"),
        ("docs/a", "docs/a/b/c.md"),
    ],
)
def test_overlapping_paths_may_intersect(a: str, b: str) -> None:
    assert _may_intersect(a, b) is True
    assert _may_intersect(b, a) is True, "对称：两个方向必须一致"


@pytest.mark.parametrize(
    ("a", "b"),
    [
        ("docs/a.md", "docs/b.md"),
        ("docs/a", "docs/b/c.md"),
        ("src/x.py", "docs/y.md"),
        ("a", "b"),
    ],
)
def test_disjoint_paths_do_not_intersect(a: str, b: str) -> None:
    assert _may_intersect(a, b) is False
    assert _may_intersect(b, a) is False


@pytest.mark.parametrize(
    ("a", "b"),
    [
        ("a", "ab"),
        ("ab", "a"),
        ("docs/a", "docs/ab"),
        ("docs/ab", "docs/a"),
    ],
)
def test_prefix_but_not_subtree_does_not_intersect(a: str, b: str) -> None:
    """``a`` 与 ``ab``：字符串前缀相同，但**不是同一棵子树**。

    ``"a".startswith("ab" + "/")`` 是 ``False``——分隔符挡住了误配。
    把 ``+ "/"`` 改成别的、或者把 ``or`` 改成 ``and``，这一组就会红。

    ``and`` 那个变体特别值得说明：它几乎总是返回 ``False``，
    等于把快筛退化成"永不相交"——**所有冲突都不会被发现**。
    除非有专门的"前缀但不同树"用例，否则测不出来。
    """
    assert _may_intersect(a, b) is False
    assert _may_intersect(b, a) is False


@pytest.mark.parametrize(
    ("a", "b"),
    [
        ("", ""),
        ("", "docs/a.md"),
        ("docs/a.md", ""),
        ("", "docs"),
        ("docs", ""),
    ],
)
def test_unresolvable_paths_are_treated_as_possibly_intersecting(
    a: str, b: str
) -> None:
    """**判定不出来 ≠ 一定无交集。**

    空路径规范化后是 ``None``，这时一律返回 ``True``（保守：当可能相交），
    让这一对进副本试跑、由结果说话。

    ## 为什么要覆盖"只有一边空"

    ``if na is None or nb is None`` 里的 ``or`` 被改成 ``and`` 之后，
    **只有一边为空**的情形会掉进后面的比较逻辑，返回 ``False``——
    也就是"放行、不试跑"。这不是保守，这是猜。
    只测"两边都空"的用例杀不掉这个变体。
    """
    assert _may_intersect(a, b) is True
    assert _may_intersect(b, a) is True


def test_none_side_is_conservative_on_its_own() -> None:
    """单独把两个方向各钉一次——上面那条用了对称断言，
    这里明确写出"哪一边为空"不影响结论。"""
    assert _may_intersect("", "docs/a.md") is True
    assert _may_intersect("docs/a.md", "") is True
