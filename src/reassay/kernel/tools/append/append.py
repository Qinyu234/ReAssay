"""`append <path> "<text>"`：把正文**接到文件末尾**。

不插额外换行——要不要换行由调用方写进正文里。空文件 / 路径不存在等价于 `write`。

名字里没有 `exec` 是有意的（用户 2026-11-03：「exec 不是指令，不需要在意」）：
这只是一条**写指令**，走与 `write` 同一套 CAS 与逆元，不是执行类。

## 逆元：把追加的那一段切掉

追加不会重写前文，所以逆元就是"回到旧的结尾"。分两种情形：

- **追加的是整行**（正文以换行开头）：删掉改之后末尾多出来的那几行；
- **追加续在最后一行后面**：把最后一行换回它原来的样子。

两个退路都**逐字节精确**，只是不如一段 `edit` 好看：

- 旧内容以换行结尾时，"最后一行"是一个空行，而 `edit p k k ""` 的 `""` 表示
  **删掉**这一行，不是"换成一个空行"；
- 路径原本不存在时，把正文写回去只会留下一个空文件，原状是**没有这个文件**。

追加形态的效果由 heartbeat **统一**监听（见 `tools/append/__init__.py`），
不为这一个工具单写一套 watcher。
"""

from __future__ import annotations

from typing import Mapping

from ..base import (
    Arguments,
    Mutation,
    Permission,
    Tool,
    lines_of,
    quote_argument,
    span_command,
)


class Append(Tool):
    prefix = "append"
    tool = "Append"
    permission = Permission.WRITE
    capability = "append"
    mutates = True
    summary = (
        "把正文追加到文件末尾（不插额外换行）；效果由 heartbeat 统一监听落账。"
    )

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if len(args) != 2:
            raise ValueError('用法：append <path> "<text>"')
        return args[0], (("data", args[1]),)

    def inverse(self, mutation: Mutation) -> str | None:
        if mutation.before == mutation.after:
            return None
        if not mutation.existed:
            return f"delete_path {mutation.path}"
        if not mutation.after.startswith(mutation.before):
            # 防御：追加不该改写前文。真出现就整份写回，仍然精确。
            return self._whole_file(mutation)
        tail = mutation.after[len(mutation.before) :]
        before_lines = lines_of(mutation.before)
        after_lines = lines_of(mutation.after)
        old_last_line = len(before_lines)
        if tail.startswith("\n") and old_last_line + 1 <= len(after_lines):
            # 整行追加：删掉改之后多出来的那些行。
            return span_command(
                mutation.path, old_last_line + 1, len(after_lines), ""
            )
        if old_last_line < 1:
            return self._whole_file(mutation)
        last = before_lines[-1]
        if last == "":
            # 旧内容以换行结尾（"最后一行"是空行）；`edit` 写不出"换成一个空行"。
            return self._whole_file(mutation)
        return span_command(mutation.path, old_last_line, len(after_lines), last)

    def _whole_file(self, mutation: Mutation) -> str:
        return f"write {mutation.path} {quote_argument(mutation.before)}"


TOOL = Append()
