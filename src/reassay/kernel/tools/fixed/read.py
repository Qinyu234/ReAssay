"""`read <path> [offset] [limit]`：读快照里的一个文件。**只读，没有逆元。**

`offset` / `limit` 是行号（1-based，与整个系统同一套基准）；内核目前仍返回全文，
这两个参数先按文法收下，不假装已经分页。
"""

from __future__ import annotations

from typing import Mapping

from ..base import Arguments, Permission, Tool


class Read(Tool):
    prefix = "read"
    tool = "Read"
    permission = Permission.READ
    capability = "read"
    mutates = False
    observes = True
    summary = (
        "读快照里的一个文件；offset/limit 是行号（1-based），内核目前仍返回全文。"
    )

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if not args:
            raise ValueError("用法：read <path> [offset] [limit]")
        if len(args) > 3:
            raise ValueError("read 最多三个参数：<path> [offset] [limit]")
        pairs: list[tuple[str, str]] = []
        for name, value in (("offset", args[1:2]), ("limit", args[2:3])):
            if value:
                pairs.append((name, value[0]))
        return args[0], tuple(pairs)


TOOL = Read()
