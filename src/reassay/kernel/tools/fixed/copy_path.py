"""`copy_path <path> <to>`：复制一个文件。

与 `move` 的差别只有一条：源留在原处。内容已在对象库里，不重复存。

## 逆元：看目标之前有没有内容

这是七类写指令里唯一需要**第二个路径的旧状态**才能算逆元的：

- 目标原本**不存在** → 逆元是 `delete_path <to>`（不是"再复制回去"，
  那样目标还在，不是原状）；
- 目标原本**有内容**（被覆盖了）→ 逆元是 `write <to> "<旧正文>"`。

所以 `Mutation` 带着 `destination_before`（`None` = 原本没有这个文件）。
只拿到源的正文字节是算不出这两者的区别的。
"""

from __future__ import annotations

from typing import Mapping

from ..base import Arguments, Mutation, Permission, Tool, quote_argument


class CopyPath(Tool):
    prefix = "copy_path"
    tool = "CopyPath"
    permission = Permission.WRITE
    capability = "copy_path"
    mutates = True
    summary = "复制一个文件；内容已在对象库里，不重复存。"

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if len(args) != 2:
            raise ValueError("用法：copy_path <path> <to>")
        return args[0], (("to", args[1]),)

    def inverse(self, mutation: Mutation) -> str | None:
        destination = mutation.argument("to")
        if destination is None:
            return None
        if mutation.destination_before is None:
            return f"delete_path {destination}"
        return f"write {destination} {quote_argument(mutation.destination_before)}"


TOOL = CopyPath()
