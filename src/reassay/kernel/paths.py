"""路径投影：**把线性的版本表按 `/` 拼成一棵目录树。**

快照里只有一张 `路径 → (blob, ordinal)` 的表，**没有目录**——目录是投影出来的：
`docs/a.md` 存在，`docs` 就在。所以 `list_dir` / `stat_path` 不查磁盘、也不查
任何索引，它们是这张表上的两个纯函数。

## 为什么目录是隐式的（而不是快照里的另一种条目）

1. **写死了就会有幽灵目录**：`docs/` 只剩一个条目时它还算不算存在？删掉最后
   一个文件要不要连带删目录？这些都得有规则，而用户还没定。
2. **CAS 的形状不该分叉**：`VersionedWorkspace` 只做"一条路径一份字节"的
   compare-and-swap。加一种"目录条目"就要给它加第二种写原语。
3. **空目录表达不了**：`mkdir d` 在原子操作目录里写作 `write_file(d/, 占位)`
   （[compiler-layer](../docs/research/compiler-layer.md) §3.3）——**连设计稿都
   用"占位文件"来表达空目录**，说明它本来就不是一等条目。

代价是显式的：**建不了空目录，也删不掉目录**。`delete_path <dir>` 会被拒绝，
提示逐条删文件（`list_dir` 能列出要删哪些）。

## 这一层不碰授权

函数只回答"这个快照里有什么"，**不判**能不能看。机密判定（H5）与授权都在
调用方（[06 §4](../../docs/06-interface.md)）。这里唯一的规矩是**不跑出工作区**：
`normalize_path` 挡 `..`，投影只在给定的快照表上做。
"""

from __future__ import annotations

from dataclasses import dataclass

from .state import Version, normalize_path

__all__ = [
    "ROOT",
    "Entry",
    "Listing",
    "PathError",
    "node_path",
    "children_of",
    "list_dir",
    "stat_path",
    "is_file",
    "is_dir",
]

#: 工作区根。`list_dir ""` 等价于 `list_dir .` = 根；**根不是一条路径，
#: 它只是整张版本表**，所以它永远存在（哪怕是空工作区）。
ROOT = "."


class PathError(ValueError):
    """路径投影的失败。**`code` 是给线上与审计看的机器可读原因。**

    与 `editing.EditError` 同一形状与同一含义：**什么都没发生**，不是授权拒绝。
    """

    def __init__(self, code: str, message: str) -> None:
        super().__init__(message)
        self.code = code


@dataclass(frozen=True, slots=True)
class Entry:
    """目录列表里的一行。**目录没有 blob、没有大小**——它只是前缀。"""

    path: str
    """相对工作区根的完整路径，例如 `docs/a.md`。"""
    name: str
    """这一段的最后一段，例如 `a.md`。"""
    kind: str
    """`file` 或 `dir`。**只有这两种**（没有符号链接、没有设备）。"""
    blob: str | None = None
    size: int | None = None
    ordinal: int | None = None

    def with_size(self, size: int | None) -> Entry:
        """补上真实字节数。**`Entry` 不可变，所以返回新的一条。**"""
        return Entry(
            path=self.path,
            name=self.name,
            kind=self.kind,
            blob=self.blob,
            size=size,
            ordinal=self.ordinal,
        )

    def to_json(self) -> dict[str, object]:
        return {
            "path": self.path,
            "name": self.name,
            "kind": self.kind,
            "blob": self.blob,
            "size": self.size,
            "ordinal": self.ordinal,
        }


@dataclass(frozen=True, slots=True)
class Listing:
    """`list_dir` 的结果：**直接孩子**，文件在前、目录在后，各自按名字排。"""

    path: str
    """被列的那一层（根是 `.`）。"""
    entries: tuple[Entry, ...]
    total: int
    """工作区里一共有多少条路径——**不在这张列表里的也包括在内**。"""

    @property
    def files(self) -> tuple[Entry, ...]:
        return tuple(entry for entry in self.entries if entry.kind == "file")

    @property
    def dirs(self) -> tuple[Entry, ...]:
        return tuple(entry for entry in self.entries if entry.kind == "dir")


def node_path(path: str) -> str:
    """规范化成投影用的节点路径。**根是 `"."`**，其余是 `a/b` 这种相对路径。

    空串、`.`、`./` 都是根；`..` 逃出根、以 `/` 开头都拒绝（`path_out_of_scope`）。
    """
    if path.strip() in ("", ".", "./"):
        return ROOT
    normalized = normalize_path(path)
    if normalized is None:
        raise PathError("path_out_of_scope", f"{path!r} 不在工作区内。")
    return normalized


def _prefix(directory: str) -> str:
    return "" if directory == ROOT else directory + "/"


def children_of(
    versions: tuple[tuple[str, Version], ...], directory: str
) -> tuple[Entry, ...]:
    """**直接孩子**。同一个名字既是文件又是前缀时，报 `path_ambiguous`。

    在"目录是隐式的"这套表示下，`docs` 与 `docs/a` 可以同时存在——它们是两条
    互不相干的路径。投影到一棵树上就成了矛盾，这里**不猜**哪个优先。
    """
    base = node_path(directory)
    prefix = _prefix(base)
    files: dict[str, Entry] = {}
    dirs: set[str] = set()
    for path, version in versions:
        if not path.startswith(prefix):
            continue
        rest = path[len(prefix) :]
        if not rest:
            continue
        head, _, tail = rest.partition("/")
        if tail:
            dirs.add(head)
        elif head not in files:
            # **`size` 留空**：真实字节数要打开对象库，而这一层只拿到版本表。
            # 与其给一个"元数据"（地址长度）冒充大小，不如不给——`stat_blob`
            # 由处理器补，见 `session._handle_stat`。
            files[head] = Entry(
                path=path,
                name=head,
                kind="file",
                blob=version.blob,
                ordinal=version.ordinal,
            )
    clash = sorted(set(files) & dirs)
    if clash:
        raise PathError(
            "path_ambiguous",
            f"{base} 下的 {clash[0]!r} 既是文件又是目录前缀；"
            "工作区表示不区分这两种，投影无法裁决。",
        )
    # **文件也必须排序**：版本表按完整路径有序，但"同名文件在前缀之后"这件事
    # 不会自动成立（`d/a.md` 排在 `d/zz/x` 之后再取 head 就是 `zz`）。
    # 拿版本表的顺序当结果顺序，等于让列表顺序取决于插入历史。
    entries = [files[name] for name in sorted(files)]
    entries.extend(
        Entry(path=prefix + name, name=name, kind="dir") for name in sorted(dirs)
    )
    return tuple(entries)


def list_dir(
    versions: tuple[tuple[str, Version], ...], directory: str
) -> Listing:
    """列一层的**直接孩子**。根永远列得出来，哪怕工作区是空的。

    - 目录不存在（没有任何路径以它开头）→ `path_not_found`；
    - **它是一条文件的路径** → 也是 `path_not_found`：文件没有孩子。
      （在"目录是投影出来的"这套表示里，文件路径同样"以它开头"，
      所以这一条必须显式判，否则列一个文件会得到一个空列表——那看起来像
      "目录存在但是空的"。）
    """
    base = node_path(directory)
    if base != ROOT and not _exists(versions, base):
        raise PathError("path_not_found", f"工作区里没有 {base}。")
    if base != ROOT and any(path == base for path, _ in versions):
        raise PathError(
            "path_not_found",
            f"{base} 是一个文件，不是目录；文件没有孩子。",
        )
    return Listing(
        path=base,
        entries=children_of(versions, base),
        total=len(versions),
    )


def stat_path(
    versions: tuple[tuple[str, Version], ...], path: str
) -> Entry:
    """一条路径的元数据。**文件看 blob，目录看前缀。**

    根（`.`）也算存在，`kind=dir`、`path="."`。
    """
    base = node_path(path)
    if base == ROOT:
        return Entry(path=ROOT, name=ROOT, kind="dir")
    for candidate, version in versions:
        if candidate == base:
            return Entry(
                path=base,
                name=base.rsplit("/", 1)[-1],
                kind="file",
                blob=version.blob,
                ordinal=version.ordinal,
            )
    if _exists(versions, base):
        return Entry(path=base, name=base.rsplit("/", 1)[-1], kind="dir")
    raise PathError("path_not_found", f"工作区里没有 {base}。")


def is_file(path: str) -> bool:
    """这条路径**能不能是一个文件节点**——只做形状判断，不查快照。

    根不能是文件；空串、`.`、`..` 逃逸都不能。
    """
    try:
        return node_path(path) != ROOT
    except PathError:
        return False


def is_dir(versions: tuple[tuple[str, Version], ...], path: str) -> bool:
    """这个快照里它是不是一个目录（有一堆路径以它开头）。"""
    base = node_path(path)
    if base == ROOT:
        return True
    return _exists(versions, base)


def _exists(versions: tuple[tuple[str, Version], ...], base: str) -> bool:
    """**文件或目录前缀都算存在**——投影里没有第三种东西。"""
    prefix = base + "/"
    return any(path == base or path.startswith(prefix) for path, _ in versions)
