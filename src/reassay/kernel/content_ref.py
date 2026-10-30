"""内容引用：**正文不从指令文本里来的时候，从哪儿取。**

用户 2026-10-30：

> **"from只是我们传递的一种，比如从A抄一段，B抄一段。"**

所以 `@from` 不是"整份从某处拷贝"，而是一种**段**的来源。一条 `write` 的正文
可以由多段拼成，每段来源不同、各自可以带一段行范围。

```text
write docs/m.md @from1=docs/A.md:10-20 @from2=docs/B.md
```

## 这一轮只认工作区路径

用户 2026-10-30：「**@from目前只确定路径文件。**」

所以：

| 写法 | 状态 |
|---|---|
| `@from1=docs/A.md` | **认**：拍初快照里的整份正文 |
| `@from1=docs/A.md:10-20` | **认**：第 10…20 行（1-based，含两端） |
| `@from1=blob:3f2a0c…` | **不认**，`unknown_content` |
| `@from1="字面"` | **不认**：字面本来就是正文，写进正文就行 |

后两种不是"还没想好"，是**这一轮明确不做**。它们将来要进来时，形状已经留好了：
`resolve` 按段取字节，加一种来源 = 加一个分支，不改调用方。

## 段之间怎么拼

**直接粘，不插分隔符。** 这是用户定的。它的实际后果要说清楚：

```text
docs/A.md = "a\n"          （末尾有换行）
docs/B.md = "b\n"
write m @from1=docs/A.md @from2=docs/B.md   → "a\nb\n"
```

而 `@from1=docs/A.md:1-1 @from2=docs/B.md:1-1` 得到的是 `"ab"`——行范围的边界
把换行吃掉了。想要 `"a\nb"`，就写 `@from1=docs/A.md:1-1 @from2="\n"`？不行，
字面段这一轮不认。所以**多段拼接的分隔符由源文件自己的行尾决定**，这一点
在 06 §4 写着。测试把它钉住了。

## 行范围

与 `edit` 的 `line…to` **同一个基准**（06 §3.2）：1-based、含两端，
`A.md:1-1` 是第一行。范围越界是 `line_out_of_range`，不是"取到哪儿算哪儿"。
只给一段时 `A.md` = 全文，等价于 `A.md:1-<总行数>`。

## 排序：序号不是数组下标

`@from1=` / `@from2=` 的**序号决定顺序**，但序号必须从 1 开始、连续、不重。
不这样做的话 `@from1= @from2=` 与 `@from2= @from1=` 会拼出两种结果，而
`@名字=值` 的重复键检查是按名字判的，管不到这件事。

## 失败都是"什么都没发生"

- 语法不对（序号、行号、路径形状）→ `ValueError`：在 **HTTP 层**就是
  `400 invalid_command`，没进内核；
- 路径不在工作区里 → `path_out_of_scope`；
- 快照里没有这个文件 → `path_not_found`；
- 行号越界 → `line_out_of_range`。

后三种是 `paths.PathError`，走内核的"改不动"那条路（`denied / invalid_request`），
与 `edit` 的失败码是同一套。**一个字节都不会被写出去。**
"""

from __future__ import annotations

import re
from dataclasses import dataclass

from . import editing, paths
from .state import OutOfScope, UnknownPath, VersionedWorkspace

__all__ = [
    "ContentRef",
    "Segment",
    "names_of",
    "select",
    "from_names",
    "parse_meta",
    "parse_ref",
    "resolve",
    "is_content_ref",
]

#: 元数据的名字前缀。`@from1=` / `@from2=` ……
NAME = "from"

_ORDINAL = re.compile(r"^from([0-9]+)$")
_DIGITS = re.compile(r"^[0-9]+$")


@dataclass(frozen=True, slots=True)
class ContentRef:
    """一段引用。**`line` / `to` 都是 1-based 且含两端，与 `edit` 同一个基准。**"""

    path: str
    line: int | None = None
    to: int | None = None

    @property
    def whole(self) -> bool:
        return self.line is None

    def describe(self) -> str:
        if self.line is None or self.to is None:
            return self.path
        return f"{self.path}:{self.line}-{self.to}"


@dataclass(frozen=True, slots=True)
class Segment:
    """取出来的那一段。**`at` 是它所在的快照**，审计要能说清"从哪一版抄的"。"""

    ref: ContentRef
    text: str
    blob: str
    snapshot: str


def from_names(meta: "tuple[tuple[str, str], ...] | dict[str, str]") -> tuple[str, ...]:
    """`meta` 里所有 `@fromN` 的名字，**按序号排好**。

    调用方用它判"有多段"——`write` 的解析器要据此把"正文 + `@from`"变成
    "只有 `@from`"，而不用再写一遍这个正则。
    """
    items = meta.items() if isinstance(meta, dict) else meta
    found: list[tuple[int, str]] = []
    for name, _ in items:
        match = _ORDINAL.fullmatch(name)
        if match is not None:
            found.append((int(match.group(1)), name))
    found.sort()
    return tuple(name for _, name in found)


def is_content_ref(meta: "tuple[tuple[str, str], ...] | dict[str, str]") -> bool:
    """这条指令的正文是不是只由 `@from` 构成。"""
    return bool(from_names(meta))


def select(
    meta: "tuple[tuple[str, str], ...] | dict[str, str]", names: frozenset[str]
) -> "tuple[tuple[str, str], ...]":
    """从一条指令里挑出**属于这个能力的**正文引用。

    **形状对但名字不在表上的也要挑出来**——`@from0=` / `@from11=` 得在
    "段数超限 / 序号从 1 开始"里被拒掉，而不是被当成一条普通元数据静默忽略
    （那会让 `write p @from0=a.md` 变成一个空文件）。
    """
    items = meta.items() if isinstance(meta, dict) else meta
    return tuple(
        (name, value) for name, value in items if _ORDINAL.fullmatch(name) is not None
    )


def names_of(prefix: str) -> frozenset[str]:
    """这个前缀**在注册表里声明的**正文引用参数名（`@from1` …）。

    从表里读，不在这里另写一份：内核不该知道"哪个前缀有引用"，
    那是注册表的知识（见 `tools.Tool.content_meta`）。
    """
    from . import tools  # noqa: PLC0415 — content_ref 被 tools 的调用方用，反向导入要晚

    try:
        return tools.DEFAULT.get(prefix).content_meta
    except KeyError:
        return frozenset()


def parse_ref(raw: str) -> ContentRef:
    """把 `docs/A.md` / `docs/A.md:10-20` 解析成一段引用。

    **行号冒号只认最后一段**：`a:b.md:1-2` 的路径是 `a:b.md`。路径里的冒号
    不是新奇事（Windows 盘符、某些文件名），所以从右边找。
    """
    if not raw:
        raise ValueError("`@fromN=` 的值不能为空。")
    head, sep, tail = raw.rpartition(":")
    if sep and head and _range_like(tail):
        line, _, to = tail.partition("-")
        return ContentRef(path=head, line=int(line), to=int(to) if to else int(line))
    return ContentRef(path=raw)


def _range_like(tail: str) -> bool:
    """`10-20` / `7` 这样的尾巴，不是路径的一部分。"""
    line, _, to = tail.partition("-")
    if not _DIGITS.fullmatch(line):
        return False
    if to and not _DIGITS.fullmatch(to):
        return False
    return True


def _segments(
    meta: "tuple[tuple[str, str], ...] | dict[str, str]",
) -> tuple[tuple[int, ContentRef], ...]:
    """把 `@fromN` **连成 1..n**，中途断了就是错误。

    序号决定顺序（不是 dict 的插入顺序）：`@from2=… @from1=…` 与
    `@from1=… @from2=…` 得到同一条指令。
    """
    items = meta.items() if isinstance(meta, dict) else meta
    numbered: dict[int, str] = {}
    for name, value in items:
        match = _ORDINAL.fullmatch(name)
        if match is None:
            continue
        number = int(match.group(1))
        if number == 0:
            raise ValueError("`@from` 的序号从 1 开始。")
        if number in numbered:
            raise ValueError(f"`@from{number}` 出现了两次。")
        numbered[number] = value
    if not numbered:
        raise ValueError("没有 `@fromN=`。")
    missing = [str(i) for i in range(1, len(numbered) + 1) if i not in numbered]
    if missing:
        raise ValueError(
            f"`@from` 的序号必须从 1 开始连续：缺 {', '.join(missing)}"
            f"（现在是 {sorted(numbered)}）。"
        )
    return tuple((number, parse_ref(numbered[number])) for number in sorted(numbered))


def parse_meta(
    meta: "tuple[tuple[str, str], ...] | dict[str, str]",
) -> tuple[ContentRef, ...]:
    """**只查语法**：序号连不连续、值能不能解析成引用。不碰快照。"""
    return tuple(ref for _, ref in _segments(meta))


def resolve(
    workspace: VersionedWorkspace,
    *,
    snapshot: str,
    meta: "tuple[tuple[str, str], ...] | dict[str, str]",
) -> tuple[Segment, ...]:
    """把一条指令里的 `@fromN` **全取出来**，按序号拼好前的每一段。

    `snapshot` 必须是**拍初快照**：引用要跟这条动作的判定用同一版内容，
    否则"抄的时候"和"判的时候"是两个世界（04 §5）。
    """
    out: list[Segment] = []
    for _, ref in _segments(meta):
        out.append(_take(workspace, snapshot=snapshot, ref=ref))
    return tuple(out)


def _take(
    workspace: VersionedWorkspace, *, snapshot: str, ref: ContentRef
) -> Segment:
    try:
        result = workspace.read(ref.path, snapshot_id=snapshot)
    except UnknownPath:
        # 先分一分"不在工作区"与"这一版里没有"：两者都是没取到，但一个该改
        # 路径、一个该换快照/路径，理由要分开说。
        if not workspace.contains(ref.path):
            raise paths.PathError(
                "path_out_of_scope",
                f"{ref.path} 不在工作区范围内，`@from` 不能引用它。",
            ) from None
        raise paths.PathError(
            "path_not_found",
            f"快照 {snapshot[:12]} 里没有 {ref.path}；`@from` 只认这一版里已有的文件。",
        ) from None
    except OutOfScope as exc:
        # `../a.md` 这类路径压根规范化不了——**同一个码**，不同的理由。
        raise paths.PathError(
            "path_out_of_scope", f"{ref.path} 不在工作区范围内：{exc}"
        ) from exc
    # **不是文本就是没取到**，不猜。`errors="replace"` 会把二进制悄悄变成一堆
    # U+FFFD 写进新文件——那是"内容变了但没人知道"，比失败糟。
    try:
        result.data.decode("utf-8")
    except UnicodeDecodeError as exc:
        raise paths.PathError(
            "content_not_text",
            f"{ref.path} 不是 UTF-8 文本，`@from` 这一轮只认文本文件"
            "（二进制先不做）。",
        ) from exc
    text = result.data.decode("utf-8")
    if ref.line is None:
        return Segment(ref=ref, text=text, blob=result.version.blob, snapshot=snapshot)
    lines = editing.split_lines(text)
    assert ref.to is not None  # parse_ref 里 line 与 to 成对出现
    if ref.line < 1:
        raise paths.PathError(
            "line_out_of_range", f"{ref.path}:{ref.line} 行号从 1 开始。"
        )
    if ref.line > ref.to:
        raise paths.PathError(
            "line_reversed",
            f"{ref.describe()}：起始行 {ref.line} 大于结束行 {ref.to}。",
        )
    if ref.to > len(lines):
        hint = (
            "空文件里没有行——用整份引用（不写 `:行号`）。"
            if not lines
            else f"合法范围 1..{len(lines)}。"
        )
        raise paths.PathError(
            "line_out_of_range", f"{ref.describe()} 越界；{hint}"
        )
    picked = "\n".join(lines[ref.line - 1 : ref.to])
    return Segment(ref=ref, text=picked, blob=result.version.blob, snapshot=snapshot)
