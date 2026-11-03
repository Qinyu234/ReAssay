"""`list_dir [path]`：列一层的**直接孩子**。**只读，没有逆元。**

目录是**投影出来的**，不是条目：一个前缀之所以存在，是因为有文件在那个前缀下。
根不是一条路径，所以省略参数时 target 写作 `.`——比"空字符串"少一个需要解释的形状。
"""

from __future__ import annotations

from typing import Mapping

from ..base import Arguments, Permission, Tool


class ListDir(Tool):
    prefix = "list_dir"
    tool = "ListDir"
    permission = Permission.READ
    capability = "list_dir"
    mutates = False
    observes = True
    summary = "列一层的**直接孩子**（目录是投影出来的，不是条目）；根写作 ."

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if not args:
            return ".", ()
        if len(args) != 1:
            raise ValueError("用法：list_dir [path]")
        return args[0], ()


TOOL = ListDir()
