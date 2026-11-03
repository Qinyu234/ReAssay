"""`delete_path <path>`：删一个**文件**——看不见 + 锁住，不是真删（06 §3.6.7）。

用户 2026-11-02：「让 rm 语义变更，只是看不到并且锁住，而不是真正删除」。
所以删除留下的是**墓碑**：名字继续占着，字节还在对象库里。

- 路径必须给：**"删掉省略的那个目标"是绝不该有的默认值**；
- 目录删不了（目录是投影出来的前缀，没有自己的字节可锁）。

## 逆元

墓碑里还带着内容，所以逆元不是"把字节再写一遍"，而是**揭掉墓碑**：
`restore_path <path>`。写回去也能得到同样的内容，但会留下墓碑记录，
而"改之前"那里没有墓碑。
"""

from __future__ import annotations

from typing import Mapping

from ..base import Arguments, Mutation, Permission, Tool


class DeletePath(Tool):
    prefix = "delete_path"
    tool = "DeletePath"
    permission = Permission.WRITE
    capability = "delete_path"
    mutates = True
    summary = (
        "删一个**文件**：看不见 + 锁住，不是真删（06 §3.6.7）。"
        "靠 restore_path 或快照恢复。"
    )

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if len(args) != 1:
            raise ValueError("用法：delete_path <path>")
        return args[0], ()

    def inverse(self, mutation: Mutation) -> str | None:
        if mutation.before == mutation.after:
            return None
        return f"restore_path {mutation.path}"


TOOL = DeletePath()
