"""`stat_blob <ref>`：**按内容地址查**对象库。**只读，没有逆元。**

正文可能从来没有被写成文件（`@from` 取的就是这种），所以它不是 `stat_path`——
虽然也是只读，但它的"路径"是一个内容地址。对象库只增，所以在就是不可变的。
"""

from __future__ import annotations

from typing import Mapping

from ..base import Arguments, Permission, Tool


class StatBlob(Tool):
    prefix = "stat_blob"
    tool = "StatBlob"
    permission = Permission.READ
    capability = "stat_blob"
    mutates = False
    observes = True
    summary = "按内容地址查对象库：在不在、多大。对象库只增，所以在就是不可变的。"

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if len(args) != 1:
            raise ValueError("用法：stat_blob <blob>")
        return args[0], ()


TOOL = StatBlob()
