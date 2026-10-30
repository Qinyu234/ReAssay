"""编辑：**三种改法，全是纯函数。**

对应 [06 §3](../../docs/06-interface.md)。这里**不读盘、不写盘、不判定权限**——
输入是"读到的那段文本"，输出是"改完的整份文本"，或者一个 `EditError`。
写回由调用方走与 `write` **同一个** CAS，所以不会有"写了一半"的文件。

## 三种形态

| 形态 | 函数 | 语法 | 语义 |
|---|---|---|---|
| 1 string replace | `replace_text` | `edit <path> "<old>" "<new>"` | Claude Code `Edit` 的取名：`old_string` 必须唯一 |
| 2 insert line | `insert_line` | `insert <path> <line> "<text>"` | 新行成为第 `line` 行；`line=1` 是文件头 |
| 3 line offset | `replace_lines` | `edit <path> <line> <to> "<text>"` | 第 `line`…`to` 行（**含两端**）换成 `text` |

## 三条共同的规矩

1. **行从 1 开始数。** 用户 2026-10-30：「统一为 1base」；`insert p 1` 是"插入后
   从第一行开始"。这与 `read` 的 `offset` 是同一个基准——**整个系统只有一套行号**。
2. **行尾统一 LF。** 用户："统一使用 linux 格式储存"。所有入口先 `normalize_newlines`，
   所以同一份内容不会因为 CRLF 变成第二个 blob。
3. **改不动就报错，不猜。** 找不到、不唯一、越界、顺序反了——每一种都有专用错误码
   （`EditError.code`），**一个都不会被解释成"差不多就是这样"**。
"""

from __future__ import annotations

import re
from dataclasses import dataclass

__all__ = [
    "EditError",
    "EditResult",
    "normalize_newlines",
    "split_lines",
    "replace_text",
    "insert_line",
    "replace_lines",
]


class EditError(ValueError):
    """改不动。**`code` 是给线上与审计看的机器可读原因。**

    它是 `ValueError` 的子类，与"参数个数不对"是同一类东西：**什么都没发生**，
    不是授权拒绝（不产生 `DENIED` 动作，也不写失败事实）。
    """

    def __init__(self, code: str, message: str) -> None:
        super().__init__(message)
        self.code = code


@dataclass(frozen=True, slots=True)
class EditResult:
    """改完的结果。**`data` 是整份新内容**，调用方拿它去走 CAS。"""

    data: bytes
    changed: bool
    detail: str
    matched_fuzzily: bool = False
    """我们不做模糊匹配，这个字段恒为 `False`——留着是为了线上形状不随实现变。"""


# ---------------------------------------------------------------- 行尾

_CRLF = re.compile(rb"\r\n")
_CR = re.compile(rb"\r")


def normalize_newlines(data: bytes) -> bytes:
    """把 CRLF 与裸 CR 归一成 LF。**非 UTF-8 字节原样保留。**

    这是"统一按 Linux 格式存储"的落点（06 §3.5）：写进对象库之前先过这里，
    同一份内容就只有一个 blob。二进制也过一遍——归一是幂等的，对二进制
    至多是把成对的 CRLF 收成一个 LF，不会改动别的字节。

    **顺序是判据**：先把 CRLF 收成一个 LF，再收裸 CR。反过来会把 `\\r\\n`
    变成两个 `\\n`（先吃 `\\r` 留 `\\n`，再吃一次的 `\\n` 是原样保留的那个）。
    """
    return _CR.sub(b"\n", _CRLF.sub(b"\n", data))


def split_lines(text: str) -> list[str]:
    """按 LF 切行，**保留行内容本身**。

    `"a\\nb\\n"` → `["a", "b", ""]`：末尾还有一个空行（第 3 行是空的），
    与编辑器里看到的行号一致。**空文本 → `[]`**：空文件没有行，
    所以 `edit` 的任何行号都越界，只有 `insert 1` 能往里写。

    **返回的列表下标是 0-based**（Python 就是这样），但**对外的一切行号都是
    1-based**：`lines[line - 1]` 才是"第 `line` 行"。转换只在这一层做，
    指令、失败码、重放指令里都只出现 1-based 的数字。
    """
    if text == "":
        return []
    return text.split("\n")


def _join(lines: list[str]) -> str:
    return "\n".join(lines)


def line_count(text: str) -> int:
    """文件有多少行。**与 `len(split_lines(...))` 同一个数**，只是读着更清楚。"""
    return len(split_lines(text))


# ---------------------------------------------------------------- 形态 1

def replace_text(
    text: str,
    old_string: str,
    new_string: str,
    *,
    replace_all: bool = False,
) -> EditResult:
    """形态 1：string replace（Claude Code `Edit` 的语义）。

    - `old_string` 为空 → `edit_empty_old_string`（空串能匹配任何位置，没有意义）；
    - 0 次 → `edit_no_match`；
    - 多次且没有 `replace_all` → `edit_not_unique`，错误里带次数与前几处位置；
    - 多次且 `replace_all=True` → 全换。

    **不做模糊匹配**：Claude Code 会做弯引号/行尾空白的归一，我们不抄——
    那会把一个精确匹配问题变成两个部分匹配问题（06 §3.1）。
    """
    if old_string == "":
        raise EditError("edit_empty_old_string", "old_string 不能为空。")
    count = text.count(old_string)
    if count == 0:
        raise EditError(
            "edit_no_match",
            f"文件里没有 {_clip(old_string)!r}。先 read 出来再改，"
            "或者检查行内空白是否与原文一致。",
        )
    if count > 1 and not replace_all:
        raise EditError(
            "edit_not_unique",
            f"{_clip(old_string)!r} 出现了 {count} 次"
            f"（{_positions(text, old_string)}）。把上下文加长到唯一，"
            "或者加 @replace_all=true 全换。",
        )
    if text.count(new_string) == count and new_string in text and old_string == new_string:
        return EditResult(
            data=text.encode("utf-8"),
            changed=False,
            detail="内容本来就是目标值，未产生新快照。",
        )
    updated = (
        text.replace(old_string, new_string)
        if replace_all
        else text.replace(old_string, new_string, 1)
    )
    return EditResult(
        data=updated.encode("utf-8"),
        changed=updated != text,
        detail=(
            f"替换 {count} 处"
            if replace_all
            else "替换 1 处"
        ),
    )


# ---------------------------------------------------------------- 形态 2

def insert_line(text: str, line: int, body: str) -> EditResult:
    """形态 2：插入一行，**让它成为第 `line` 行**。`line=1` = 文件头。

    用户 2026-10-30：「`insert p 1` 是代表插入后会从第一行开始」。所以 `line`
    不是"插在哪一行之后"，而是**插入后这段话的第一行**——原来的第 `line` 行
    及其后的行全部往后挪。

    合法范围 **`1..len+1`**（`len+1` = 追加到末尾）。

    `body` 必须是一行（`insert_needs_single_line`）；多行请用形态 3 或连发多条。
    """
    if "\n" in body or "\r" in body:
        raise EditError(
            "insert_needs_single_line",
            "insert 只插一行；要插多行请用 edit <path> <line> <to> \"<text>\"。",
        )
    lines = split_lines(text)
    if line < 1 or line > len(lines) + 1:
        raise EditError(
            "line_out_of_range",
            f"insert 的 line={line} 越界；合法范围 1..{len(lines) + 1}"
            "（行从 1 开始，line=1 是文件头）。",
        )
    updated = lines[: line - 1] + [body] + lines[line - 1 :]
    return EditResult(
        data=_join(updated).encode("utf-8"),
        changed=True,
        detail=f"新行成为第 {line} 行",
    )


# ---------------------------------------------------------------- 形态 3

def replace_lines(text: str, line: int, to: int, body: str) -> EditResult:
    """形态 3：第 `line`…`to` 行（**含两端，1-based**）整体换成 `body`。

    用户 2026-10-30："两个 line，然后检查循序，中间的是被替换的行"。
    行号统一 1-based（与 `read` 的 `offset`、`insert` 的 `line` 同一个基准）：
    `edit p 10 16 "x"` 换掉第 10 到第 16 行，共 7 行。

    `body` 可以跨行；替换后的行数可变，**行号是替换前的**。
    **`line == to` 就是换一行**——那是这个形态的特例，不是它的定义。

    **空 `body` 表示删掉这一段**（用户 2026-10-30 的重放要求逼出来的）：
    `edit p 2 2 ""` 是把第 2 行**去掉**，不是把它换成一个空行。否则"删一行"
    就没有写法了——那样重放指令会比原动作改得更多（多出一个空行），
    而"重放"必须产出**同一份内容**。
    """
    lines = split_lines(text)
    if line > to:
        raise EditError(
            "line_reversed",
            f"line={line} 大于 to={to}；不猜你想改哪一段，按次序写。",
        )
    if line < 1 or to < 1:
        raise EditError(
            "line_out_of_range",
            f"行号从 1 开始（line={line}，to={to}）。",
        )
    if to > len(lines):
        hint = (
            "空文件里没有行可换——用 insert <path> 1 \"...\" 写第一行。"
            if not lines
            else f"合法范围 1..{len(lines)}。"
        )
        raise EditError("line_out_of_range", f"to={to} 越界；{hint}")
    # **空 body = 删掉这一段。** 否则 `""` 会变成一个空行，重放就变了内容。
    replacement = [] if body == "" else body.split("\n")
    updated = lines[: line - 1] + replacement + lines[to:]
    result = _join(updated)
    return EditResult(
        data=result.encode("utf-8"),
        changed=result != text,
        detail=(
            f"第 {line}…{to} 行换成 {len(replacement)} 行"
            if replacement
            else f"删掉第 {line}…{to} 行"
        ),
    )


# ---------------------------------------------------------------- 内部

def _clip(value: str, limit: int = 40) -> str:
    flat = value.replace("\n", "\\n")
    return flat if len(flat) <= limit else flat[: limit - 1] + "…"


def _positions(text: str, needle: str, limit: int = 3) -> str:
    """前几处匹配的行号（1-based，给人看的）。**对外一律 1-based。**"""
    line = 1
    index = 0
    found: list[str] = []
    while len(found) < limit:
        hit = text.find(needle, index)
        if hit < 0:
            break
        found.append(f"第 {text.count(chr(10), 0, hit) + 1} 行")
        index = hit + 1
    return "、".join(found)
