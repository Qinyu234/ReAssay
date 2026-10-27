"""git object 模型的寻址层：**内容即地址**。

git 的 blob id 不是"内容的 sha1"，而是对
`b"blob " + str(len(data)) + b"\\0" + data` 取 sha1。这一层只抄这个公式，
不抄 packfile / tree / commit——那些是 git 的存储与历史机制，
我们只需要"同一内容永远同一地址，改一个字节地址就变"。

> 02 §8：不可变寻址、diff 存史 —— 候选照搬 git object model 的寻址层。

对象库**只增不改**：同一 id 不可能对应两份不同内容（除非哈希碰撞）。
读取时重新算一遍 id；对不上就是库坏了，显式报错。
"""

from __future__ import annotations

import hashlib
from dataclasses import dataclass
from typing import Protocol

__all__ = [
    "Blob",
    "ObjectStore",
    "MemoryObjectStore",
    "ObjectError",
    "UnknownObject",
    "ObjectCorruption",
    "git_blob_id",
]


def git_blob_id(data: bytes) -> str:
    """返回 git 兼容的 blob id（40 位小写十六进制）。

    与 `git hash-object` 对同一字节序列的结果一致。
    """
    header = b"blob " + str(len(data)).encode("ascii") + b"\0"
    return hashlib.sha1(header + data).hexdigest()


@dataclass(frozen=True, slots=True)
class Blob:
    """一份不可变内容。`blob_id` 是它的全量地址。"""

    blob_id: str
    data: bytes


class ObjectError(Exception):
    """对象库错误基类。"""


class UnknownObject(ObjectError):
    """库里没有这个地址。**不等于**"内容是空的"。"""


class ObjectCorruption(ObjectError):
    """地址与内容对不上。**这说明库不可信，必须停。**"""


class ObjectStore(Protocol):
    """对象库契约。**只有 put / get / has，没有 update。**"""

    def put(self, data: bytes) -> Blob: ...

    def get(self, blob_id: str) -> Blob: ...

    def has(self, blob_id: str) -> bool: ...


class MemoryObjectStore:
    """内存对象库。**测试与单进程内核用。**

    不提供 `delete` / `update`：历史地址一旦发布就不能失效。
    """

    def __init__(self) -> None:
        self._objects: dict[str, bytes] = {}

    def put(self, data: bytes) -> Blob:
        blob_id = git_blob_id(data)
        existing = self._objects.get(blob_id)
        if existing is not None and existing != data:
            raise ObjectCorruption(
                f"地址 {blob_id} 已存在且内容不同——对象库被改坏了。"
            )
        self._objects[blob_id] = bytes(data)
        return Blob(blob_id=blob_id, data=data)

    def get(self, blob_id: str) -> Blob:
        data = self._objects.get(blob_id)
        if data is None:
            raise UnknownObject(f"没有地址为 {blob_id} 的对象。")
        actual = git_blob_id(data)
        if actual != blob_id:
            raise ObjectCorruption(
                f"地址 {blob_id} 下的内容实际哈希是 {actual}。"
            )
        return Blob(blob_id=blob_id, data=data)

    def has(self, blob_id: str) -> bool:
        return blob_id in self._objects

    def __len__(self) -> int:
        return len(self._objects)
