"""`insert <path> <line> "<text>"`：新行成为第 `line` 行（1-based，`line=1` 是文件头）。

`line` 不是"插在哪一行之后"，而是**插入后这段话的第一行**；合法范围
`1..len+1`，`len+1` 就是追加到末尾。

## 逆元

`insert` 只加一行，所以逆元就是**把那一行删掉**：`edit <path> <line> <line> ""`。
`edit` 的空 `body` 表示"删掉这一段"，在这里刚好是想要的语义。
"""

from __future__ import annotations

from typing import Mapping

from ..base import (
    Arguments,
    Mutation,
    Permission,
    Tool,
    is_line,
    line_number,
    span_command,
)


class Insert(Tool):
    prefix = "insert"
    tool = "Insert"
    permission = Permission.WRITE
    capability = "insert"
    mutates = True
    summary = (
        'insert <path> <line> "<text>"：新行成为第 line 行'
        "（1-based，line=1 是文件头）。"
    )

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if len(args) != 3:
            raise ValueError('用法：insert <path> <line> "<text>"')
        target, line, body = args
        if not is_line(line):
            raise ValueError(f"insert 的 line 必须是非负整数，收到 {line!r}。")
        return target, (("line", line), ("data", body))

    def inverse(self, mutation: Mutation) -> str | None:
        if mutation.before == mutation.after:
            return None
        start = line_number(mutation.argument("line"), "insert 的 line")
        return span_command(mutation.path, start, start, "")


TOOL = Insert()
