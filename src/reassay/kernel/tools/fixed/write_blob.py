"""`write_blob <path> <blob>`：把**对象库里已有的一份内容**写到某个路径。

这是逆元用的**容器**。用户 2026-11-03：

> 「多指令选择一个容器包起来……inverse 的任何缺失都是错误而非特性。」

一段正文如果同时含 `"` 与 `'`，引号串就装不下它——这时逆元不能"写不出来"，
而要**换一个容器**：内容已经被对象库按内容地址存着，blob id 是十六进制，
永远写得进一条命令。所以 `write_blob` 是"恢复这些字节"的通用包装。

它**不是**读入口：不回传任何正文，只是把已存在的 blob 落到一个路径上（与
`copy_path` 同一类形状——复制也不回传字节）。授权仍按**目标路径**判，走写权限。

## 逆元

与 `write` 同形：原本有内容就写回旧内容（能引号就引号、不能就再走一次
`write_blob`），原本没有这个文件就是 `delete_path`。
"""

from __future__ import annotations

from typing import Mapping

from ..base import (
    Arguments,
    Mutation,
    Permission,
    Tool,
    content_restore,
)


class WriteBlob(Tool):
    prefix = "write_blob"
    tool = "WriteBlob"
    permission = Permission.WRITE
    capability = "write_blob"
    mutates = True
    summary = (
        "把对象库里已有的一份内容写到路径（逆元用的内容地址容器；不回传正文）。"
    )

    def arguments(
        self, args: tuple[str, ...], meta: Mapping[str, str]
    ) -> Arguments:
        if len(args) != 2:
            raise ValueError("用法：write_blob <path> <blob>")
        return args[0], (("blob", args[1]),)

    def inverse(self, mutation: Mutation) -> str | None:
        if not mutation.existed:
            return f"delete_path {mutation.path}"
        if mutation.before == mutation.after:
            return None
        return content_restore(mutation)


TOOL = WriteBlob()
