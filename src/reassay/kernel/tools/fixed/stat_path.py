"""`stat_path [path]`：一条路径的元数据。**只读，没有逆元。**

文件给 blob / 字节数，目录给前缀；**不存在即理由**——不抛通用错误，也不返回空壳。
与 `list_dir` 一样允许省略路径（`stat_path` = 看根）。
"""

from __future__ import annotations

from typing import Mapping

from ..base import Arguments, Permission, Tool


class StatPath(Tool):
    prefix = "stat_path"
    tool = "StatPath"
    permission = Permission.READ
    capability = "stat_path"
    mutates = False
    observes = True
    summary = "一条路径的元数据：文件给 blob / 字节数，目录给前缀；不存在即理由。"

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if not args:
            return ".", ()
        if len(args) != 1:
            raise ValueError("用法：stat_path [path]")
        return args[0], ()


TOOL = StatPath()
