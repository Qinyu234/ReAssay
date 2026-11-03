"""`restore_path <path>`：把 `delete_path` 留下的墓碑揭掉。

内容与删之前一模一样——墓碑一直带着字节，所以这里不需要读任何正文。

## 逆元

`delete_path <path>`：再盖回去。两条指令互为逆元，不需要快照参与。
"""

from __future__ import annotations

from typing import Mapping

from ..base import Arguments, Mutation, Permission, Tool


class RestorePath(Tool):
    prefix = "restore_path"
    tool = "RestorePath"
    permission = Permission.WRITE
    capability = "restore_path"
    mutates = True
    summary = "把 delete_path 留下的墓碑揭掉：内容与删之前一模一样。"

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if len(args) != 1:
            raise ValueError("用法：restore_path <path>")
        return args[0], ()

    def inverse(self, mutation: Mutation) -> str | None:
        if mutation.before == mutation.after:
            return None
        return f"delete_path {mutation.path}"


TOOL = RestorePath()
