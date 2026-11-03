"""`edit <path> …`：**两种形态，按第二个参数是不是纯数字区分**（06 §3.2）。

- `edit <path> "<old>" "<new>"`：string replace（Claude Code `Edit` 的取名）；
- `edit <path> <line> <to> "<text>"`：第 `line`…`to` 行（含两端，1-based）替换。

`@mode=text` 强制按前一种解释，用来给"要改的是一串数字"逃生。
`@replace_all=true` 只属于 string replace。

## 逆元：行号要按**改之后**的样子算

正指令的行号是**改之前**的。改完之后那一段被换成了 `produced` 行，所以逆指令要
换的是**改之后**的第 `line`…`line + produced - 1` 行——同一个 `line`，不同的长度。
只有知道自己干了什么的工具算得出这个跨度，这正是"逆元由工具自己构造"而不是
"事后对两份内容做 diff"的理由。

三种情形退回**整份写回**（仍然逐字节精确，只是不如一段 `edit` 好看）：

1. **纯删除**（`data == ""`）：`edit` 没有"插入若干行"的写法（`insert` 只插一行），
   而删除到文件末尾时连"替换前一行"都够不着；
2. **要还原的那一段是空行**：`edit p 2 2 ""` 的 `""` 表示**删掉**这一段，
   不是"换成一个空行"——写成它反而会多删一行；
3. **string replace**：`old` / `new` 在改之后的正文里可能不唯一，行号跨度
   同样不可靠。
"""

from __future__ import annotations

from typing import Mapping

from ..base import (
    Arguments,
    Mutation,
    Permission,
    Tool,
    flag,
    is_line,
    line_number,
    lines_of,
    quote_argument,
    span_command,
)


class Edit(Tool):
    prefix = "edit"
    tool = "Edit"
    permission = Permission.WRITE
    capability = "edit"
    mutates = True
    wants_meta = True
    summary = (
        'string replace（old_string 唯一，@replace_all 全换）'
        ' 或 line offset（edit <path> <line> <to> "<text>"，1-based，含两端）'
    )

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if not args:
            raise ValueError(
                '用法：edit <path> "<old>" "<new>" 或 edit <path> <line> <to> "<text>"'
            )
        target, rest = args[0], args[1:]
        mode = meta.get("mode")
        if mode is not None and mode != "text":
            raise ValueError(f"@mode 只支持 text，收到 {mode!r}。")
        numeric = len(rest) >= 2 and is_line(rest[1])
        if numeric and mode != "text":
            if len(rest) != 3:
                raise ValueError(
                    '用法：edit <path> <line> <to> "<text>"'
                    f"（收到 {len(rest) + 1} 个参数）"
                )
            line, to, body = rest
            return target, (("line", line), ("to", to), ("data", body))
        if len(rest) != 2:
            raise ValueError('用法：edit <path> "<old>" "<new>"')
        old, new = rest
        pairs: list[tuple[str, str]] = [
            ("old_string", old),
            ("new_string", new),
        ]
        if "replace_all" in meta:
            pairs.append(
                ("replace_all", "true" if flag(meta, "replace_all") else "false")
            )
        if mode == "text":
            pairs.append(("mode", mode))
        return target, tuple(pairs)

    def inverse(self, mutation: Mutation) -> str | None:
        if mutation.before == mutation.after:
            return None
        line = mutation.argument("line")
        to = mutation.argument("to")
        data = mutation.argument("data")
        if line is None or to is None or data is None:
            return self._whole_file(mutation)
        start = line_number(line, "edit 的 line")
        produced = 0 if data == "" else len(data.split("\n"))
        if produced == 0:
            return self._whole_file(mutation)
        old = "\n".join(lines_of(mutation.before)[start - 1 : line_number(to, "to")])
        if old == "":
            return self._whole_file(mutation)
        return span_command(mutation.path, start, start + produced - 1, old)

    def _whole_file(self, mutation: Mutation) -> str:
        return f"write {mutation.path} {quote_argument(mutation.before)}"


TOOL = Edit()
