"""`write <path> "<content>"`：整份写入一个文件。**逆元是把旧正文写回去。**

正文有两个来源（06 §4）：

```text
write p "正文"                      ← 正文在指令文本里
write p @from1=a.md @from2=b.md     ← 正文由段拼成
```

两条规矩：

1. **二选一**：`write p "正文" @from1=…` 是 `conflicting_content`。同时给两个正文
   来源，悄悄挑一个就会有一个被无声丢掉；
2. **`@fromN` 是写指令的一部分，不是留痕元数据**：它改变世界的内容。所以它在
   `arguments()` 里被**翻译进参数**（`("from1", "a.md")` …），与 `@base` /
   `@expected` 那种"只进审计"的元数据走两条路。

`write p`（连正文都没有、也没有 `@from`）是请求不合法，不是"写个空文件"——
清空文件要写 `write p ""`，指令里看得见。

## 逆元

`write` 的逆元就是**反向的一次 `write`**：内容自己带着，不需要行号算术，
所以它天然逐字节精确——包括末尾那个换行。

唯一的例外是**这个路径原本不存在**：那时写回空正文会留下一个空文件，
而改之前那里什么都没有。`existed` 就是为了把这两种情况分开——
`before == ""` 本身分不出"空文件"与"没有文件"。
"""

from __future__ import annotations

from typing import Mapping

from ..base import (
    Arguments,
    FROM_NAME,
    MAX_FROM,
    Mutation,
    Permission,
    Tool,
    ordinal,
    content_restore,
)


class Write(Tool):
    prefix = "write"
    tool = "Write"
    permission = Permission.WRITE
    capability = "write"
    mutates = True
    wants_meta = True
    summary = (
        "整份写入一个文件；正文在指令文本里（引号串），"
        "或由 @from1=… @from2=… 多段拼成"
    )
    content_meta = frozenset(f"from{i}" for i in range(1, MAX_FROM + 1))

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if not args:
            raise ValueError(
                '用法：write <path> "<content>" 或 write <path> @from1=<ref> …'
            )
        if len(args) > 2:
            raise ValueError('用法：write <path> "<content>"')
        target, rest = args[0], args[1:]
        pieces = tuple(
            sorted(
                (
                    (name, value)
                    for name, value in meta.items()
                    if FROM_NAME.fullmatch(name)
                ),
                key=lambda pair: ordinal(pair[0]),
            )
        )
        if pieces:
            if rest:
                raise ValueError(
                    "conflicting_content: 正文与 `@from` 只能二选一"
                    f"（同时给了 {rest[0]!r} 与 {pieces[0][0]}）。"
                )
            return target, pieces
        if not rest:
            raise ValueError('write 必须有正文：write <path> "<content>"，清空写 ""。')
        return target, (("data", rest[0]),)

    def inverse(self, mutation: Mutation) -> str | None:
        if not mutation.existed:
            # 改之前那里没有文件：把名字去掉才是原状。
            # **这一条先判**：`write p ""` 在空路径上确实改变了世界（创建了一个
            # 空文件），但 `before == after == ""`——拿正文相等当"没改"会漏掉它。
            return f"delete_path {mutation.path}"
        if mutation.before == mutation.after:
            return None
        return content_restore(mutation)


TOOL = Write()
