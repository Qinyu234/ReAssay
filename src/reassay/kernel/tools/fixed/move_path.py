"""`move_path <path> <to>`：改名 / 移动一个文件。

一次写入产出新快照，源与目标同时生效。**默认不覆盖**：目标已存在就是拒绝，
所以移动成功意味着源名字在改完之后是空的、目标名字在改之前也是空的。

## 逆元

**把两个名字换回来**：`move_path <to> <path>`。因为默认不覆盖，反向移动同样
不会撞上已有文件——逆元成立靠的是正指令的那条约束，不是运气。

注意目标地址在表里是**参数**（`("to", …)`），不是判定输入（H2：授权输入里只有
一条路径）。这里也不假装它被授权过。
"""

from __future__ import annotations

from typing import Mapping

from ..base import Arguments, Mutation, Permission, Tool


class MovePath(Tool):
    prefix = "move_path"
    tool = "MovePath"
    permission = Permission.WRITE
    capability = "move_path"
    mutates = True
    summary = "改名 / 移动一个文件：一次写入产出新快照，源与目标同时生效。"

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if len(args) != 2:
            raise ValueError("用法：move_path <path> <to>")
        return args[0], (("to", args[1]),)

    def inverse(self, mutation: Mutation) -> str | None:
        destination = mutation.argument("to")
        if destination is None:
            return None
        return f"move_path {destination} {mutation.path}"


TOOL = MovePath()
