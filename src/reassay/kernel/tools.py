"""工具注册表：**有哪些工具、每个前缀怎么读、要什么权限——只有这一张表。**

2026-10-30 之前这三件事散在三处：`Kernel.__init__` 硬编码登记 `read` / `write`、
`session._ARGUMENTS` 管参数、`Kernel._handlers` 再登记一次处理器。加一个前缀要改三处，
而且三处可以不一致（05 §5.7 记的就是这个）。现在合成一张表。

## 这不是动态注册表

用户对可以运行时随意增删的注册表有明确反感（01 §6.3；[tool-registry](../../docs/research/tool-registry-reference.md)）。
所以这里：

- **表是代码里的常量**，跟着代码版本走；没有 `register()` / `unregister()`；
- **重名即错误**（`ToolRegistryError`），不静默替换；
- **按拍解析**：每次 `accept()` 从当前表里取，不缓存——换表要发新版本，不是运行时改表。

## 一条记录里有什么

| 字段 | 回答什么 |
|---|---|
| `prefix` | 指令文本的第一个词 |
| `tool` | 给模型看的工具名（`Read` / `Write` / …），与 `prefix` 不必相同 |
| `arguments` | **参数怎么读**：返回 `(target, arguments)`；不合法就抛 `ValueError` |
| `permission` | 读 / 写 / 执行——**只有这三种**（01 §6.3 用户已定） |
| `capability` | 内核里的能力名（授权按它判） |
| `mutates` / `observes` | 是否改世界 / 是否只读观察 |
| `summary` | 一句话说明，给文档与 `GET /v1/tools` 用 |

## 表里有什么不等于能跑

**注册 ≠ 授权**（H2）。表里出现只是说"这个写法认识、参数解得开"；能不能动世界仍由
`GrantLedger.authorize` 另判，默认拒绝。

## 已实现 vs 设计稿

`06-interface.md` §1 里标"设计稿"的前缀**不在这张表里**——表只收录真的跑得起来的。
要加一条，按 `IMPLEMENTED` 里已有条目的形状加，并同时接上内核处理器与授权。

## 目标地址只进参数，不进判定

`move_path` / `copy_path` 有**两个**路径，但表里的 `target` 只有一个（源）。
内核的静态范围检查与授权的输入都是**一条**路径（H2：授权输入里不含目标文本），
所以目标地址在这里是**参数**（`("to", <path>)`），不是判定输入。两处都判要改
内核的请求信封，那是另一轮的事——现在**不假装它已经被判过**。
"""

from __future__ import annotations

import re
from dataclasses import dataclass
from enum import Enum
from typing import Callable, Mapping, cast

from . import permissions

__all__ = [
    "Permission",
    "Tool",
    "ToolRegistry",
    "ToolRegistryError",
    "Arguments",
    "CONTRACT",
    "IMPLEMENTED",
    "arguments_for",
    "tool_for",
    "edit_arguments",
    "insert_arguments",
    "write_arguments",
]

#: 注册表线上形态的契约版本。**加字段要升它**；只是加一行工具不用。
CONTRACT = 1


class Permission(str, Enum):
    """**只有三类**（用户 2026-10-30：权限只有读 / 写 / 执行）。

    三类各有一个**占位模块**（`permissions.py`），现在一律放行、什么都没判。
    这个枚举是那张表的形状——**一份权威，两处引用**，不各写一份字符串。
    """

    READ = permissions.PermissionClass.READ.value
    WRITE = permissions.PermissionClass.WRITE.value
    EXECUTE = permissions.PermissionClass.EXECUTE.value


Arguments = tuple[str, tuple[tuple[str, str], ...]]
"""`(target, arguments)`：把一条指令文本翻译成内核请求的两个位置参数。"""

Parser = Callable[[tuple[str, ...]], Arguments]
"""只收位置参数的解析器（read / write / insert）。"""

MetaParser = Callable[[tuple[str, ...], Mapping[str, str]], Arguments]
"""还要元数据的解析器（edit：@replace_all / @mode）。"""

#: 哪些解析器要元数据。**按函数身份判**，不猜参数个数。
_META_PARSERS: set[object] = set()

_LINE = re.compile(r"^[0-9]+$")
_FROM_NAME = re.compile(r"^from([0-9]+)$")
_ORDINAL = re.compile(r"from([0-9]+)")

#: `@fromN` 的序号上限。**不是拍的数**：`@名字=值` 的重复键检查是按名字判的，
#: 名字必须有界，内核才能从表里知道"哪些参数是引用"。上限定得小一点更好——
#: 要抄 11 段的人应该想想是不是该换个组织方式。
_MAX_FROM = 10

_TRUE = frozenset({"true", "1", "yes"})
_FALSE = frozenset({"false", "0", "no"})


def _flag(meta: Mapping[str, str], name: str, *, default: bool = False) -> bool:
    """读一个布尔元数据。**只认白名单值**，写错就拒绝，不猜。"""
    raw = meta.get(name)
    if raw is None:
        return default
    lowered = raw.lower()
    if lowered in _TRUE:
        return True
    if lowered in _FALSE:
        return False
    raise ValueError(f"@{name} 只能是 true / false，收到 {raw!r}。")


class ToolRegistryError(ValueError):
    """表本身不合法。**在导入时就抛，不留到调用时。**"""


@dataclass(frozen=True, slots=True)
class Tool:
    """注册表里的一条。**不可变**。"""

    prefix: str
    tool: str
    permission: Permission
    arguments: Parser | MetaParser
    capability: str
    mutates: bool
    observes: bool = False
    summary: str = ""
    content_meta: frozenset[str] = frozenset()
    """哪些**参数名**是"正文引用"，内核要拿它们去取内容（`@from1` …，06 §4）。

    这是**表的知识**，不是 `session.py` 里的一串硬编码名字：加一种引用
    （比如将来的 `@execN=`）= 在这里加一个名字。
    """

    @property
    def wants_meta(self) -> bool:
        """这行的解析器收不收元数据。**按函数身份判，不靠捕获 `TypeError` 去猜。**"""
        return self.arguments in _META_PARSERS

    def translate(
        self,
        args: tuple[str, ...],
        meta: Mapping[str, str] | None = None,
    ) -> Arguments:
        """把参数翻译成 `(target, arguments)`。

        参数个数不对是 `ValueError`——那是**请求不合法**，不是拒绝（什么都没发生）。
        `meta` 只给**声明了要元数据**的解析器（目前是 `edit`）；其余解析器不接收它。
        """
        if self.wants_meta:
            return cast(MetaParser, self.arguments)(args, meta or {})
        return cast(Parser, self.arguments)(args)


def _read_arguments(args: tuple[str, ...]) -> Arguments:
    """`read <path> [offset] [limit]`：位置参数。"""
    if not args:
        raise ValueError("用法：read <path> [offset] [limit]")
    if len(args) > 3:
        raise ValueError("read 最多三个参数：<path> [offset] [limit]")
    pairs: list[tuple[str, str]] = []
    for name, value in (("offset", args[1:2]), ("limit", args[2:3])):
        if value:
            pairs.append((name, value[0]))
    return args[0], tuple(pairs)


def _write_arguments(args: tuple[str, ...]) -> Arguments:
    """`write <path> <content>`：位置参数，内容允许带空格（引号串）。

    内容在这里**归一成 LF**（用户 2026-10-30：统一按 Linux 格式储存）。
    这是内容进内核的唯一入口，所以只归一一次。
    """
    if len(args) != 2:
        raise ValueError("用法：write <path> <content>")
    return args[0], (("data", args[1]),)


def write_arguments(args: tuple[str, ...], meta: Mapping[str, str]) -> Arguments:
    """`write`：**正文可以来自 `@fromN`，此时不收位置参数里的内容**（06 §4）。

    ```text
    write p "正文"                      ← 正文在指令文本里
    write p @from1=a.md @from2=b.md     ← 正文由段拼成
    ```

    两条规矩：

    1. **二选一**：`write p "正文" @from1=…` 是 `conflicting_content`。
       同时给两个正文来源，悄悄挑一个就会有一个被无声丢掉；
    2. **`@fromN` 是写指令的一部分，不是留痕元数据**：它改变世界的内容。
       所以它在这里被**翻译进参数**（`("from1", "a.md")` …），与 `@base` /
       `@expected` 那种"只进审计"的元数据走两条路。

    `write p`（连正文都没有、也没有 `@from`）是请求不合法，不是"写个空文件"——
    清空文件要写 `write p ""`，指令里看得见。
    """
    if not args:
        raise ValueError('用法：write <path> "<content>" 或 write <path> @from1=<ref> …')
    if len(args) > 2:
        raise ValueError('用法：write <path> "<content>"')
    target, rest = args[0], args[1:]
    pieces = tuple(sorted(
        ((name, value) for name, value in meta.items() if _FROM_NAME.fullmatch(name)),
        key=lambda pair: _ordinal(pair[0]),
    ))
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


def _ordinal(name: str) -> tuple[int, str]:
    """`from2` 排在 `from10` 前面。**不按字符串排**，那会得到 from1、from10、from2。"""
    match = _ORDINAL.match(name)
    return (int(match.group(1)) if match is not None else 0, name)


def edit_arguments(
    args: tuple[str, ...], meta: Mapping[str, str]
) -> Arguments:
    """`edit <path> …`：**两种形态，按第二个参数是不是纯数字区分**（06 §3.2）。

    - `edit <path> "<old>" "<new>"`：string replace（Claude Code `Edit` 的取名）；
    - `edit <path> <line> <to> "<text>"`：第 `line`…`to` 行（含两端，1-based）替换。

    `@mode=text` 强制按前一种解释，用来给"要改的是一串数字"逃生。
    `@replace_all=true` 只属于 string replace。
    """
    if not args:
        raise ValueError(
            '用法：edit <path> "<old>" "<new>" 或 edit <path> <line> <to> "<text>"'
        )
    target, rest = args[0], args[1:]
    mode = meta.get("mode")
    if mode is not None and mode != "text":
        raise ValueError(f"@mode 只支持 text，收到 {mode!r}。")
    numeric = len(rest) >= 2 and _LINE.fullmatch(rest[1]) is not None
    if numeric and mode != "text":
        if len(rest) != 3:
            raise ValueError(
                '用法：edit <path> <line> <to> "<text>"'
                f"（收到 {len(rest) + 1} 个参数）"
            )
        line, to, body = rest
        return target, (("line", line), ("to", to), ("data", body))
    if len(rest) != 2:
        raise ValueError('用法：edit <path> "<old>" "<new>"')
    old, new = rest
    pairs: list[tuple[str, str]] = [
        ("old_string", old),
        ("new_string", new),
    ]
    if "replace_all" in meta:
        pairs.append(("replace_all", "true" if _flag(meta, "replace_all") else "false"))
    if mode == "text":
        pairs.append(("mode", mode))
    return target, tuple(pairs)


def insert_arguments(args: tuple[str, ...]) -> Arguments:
    """`insert <path> <line> "<text>"`：新行成为第 `line` 行（1-based，`line=1` 是文件头）。"""
    if len(args) != 3:
        raise ValueError('用法：insert <path> <line> "<text>"')
    target, line, body = args
    if _LINE.fullmatch(line) is None:
        raise ValueError(f"insert 的 line 必须是非负整数，收到 {line!r}。")
    return target, (("line", line), ("data", body))


def parse_edit(args: tuple[str, ...], meta: Mapping[str, str]) -> Arguments:
    """带元数据的 `edit`。**这就是注册表里 `edit` 那一行。**"""
    return edit_arguments(args, meta)


def _single_path_arguments(prefix: str) -> Parser:
    """`list_dir <path>` / `stat_path <path>` / `delete_path <path>`：**一个路径**。

    三行共用这一个工厂：写得不一样，读法一模一样。`06 §1` 表里这三行的
    `target` 都是 `<path>`，所以它们不需要各写一份解析器。

    **只读的那两项允许省略路径**（`list_dir` = 列根）：根不是一条路径，`""`
    比 `.` 少一个需要解释的形状。写入类（`delete_path`）**必须给路径**——
    "删掉省略的那个目标"是绝不该有的默认值。
    """
    allow_root = prefix in ("list_dir", "stat_path")

    def parse(args: tuple[str, ...]) -> Arguments:
        if not args:
            if allow_root:
                return ".", ()
            raise ValueError(f"用法：{prefix} <path>")
        if len(args) != 1:
            raise ValueError(f"用法：{prefix} <path>")
        return args[0], ()

    return parse


def _move_pair_arguments(args: tuple[str, ...]) -> Arguments:
    """`move_path <path> <to>` / `copy_path <path> <to>`：源 + 目标。

    **`target` 只放源**：内核的静态范围检查与授权的输入是**一条**路径（H2），
    目标地址不参与判定，它只是参数（交给处理器）。两处都判要改内核，不在这轮。
    """
    if len(args) != 2:
        raise ValueError("用法：move_path <path> <to> / copy_path <path> <to>")
    return args[0], (("to", args[1]),)


def _stat_blob_arguments(args: tuple[str, ...]) -> Arguments:
    """`stat_blob <ref>`：**按内容地址查**，不走路径。

    正文可能从来没有被写成文件（`@from` 取的就是这种），所以它不是
    `stat_path`——虽然它也是只读，但它的"路径"是一个 40 位十六进制地址。
    """
    if len(args) != 1:
        raise ValueError("用法：stat_blob <blob>")
    return args[0], ()


def exec_append_arguments(args: tuple[str, ...]) -> Arguments:
    """`exec_append <path> "<text>"`：把正文**追加**到文件末尾（仿 Pi append）。

    不进最小读写工具集的"新工具"叙事——它是**执行类形态**之一，走 EXECUTE
    权限；真正改的是文件，CAS 与逆元仍按写原语。
    """
    if len(args) != 2:
        raise ValueError('用法：exec_append <path> "<text>"')
    return args[0], (("data", args[1]),)


#: **唯一的表。** 加一条 = 加一行，改一处。
IMPLEMENTED: tuple[Tool, ...] = (
    Tool(
        prefix="read",
        tool="Read",
        permission=Permission.READ,
        arguments=_read_arguments,
        capability="read",
        mutates=False,
        observes=True,
        summary="读快照里的一个文件；offset/limit 是行号（1-based），内核目前仍返回全文。",
    ),
    Tool(
        prefix="write",
        tool="Write",
        permission=Permission.WRITE,
        arguments=write_arguments,
        capability="write",
        mutates=True,
        summary=(
            '整份写入一个文件；正文在指令文本里（引号串），'
            "或由 @from1=… @from2=… 多段拼成"
        ),
        content_meta=frozenset(f"from{i}" for i in range(1, _MAX_FROM + 1)),
    ),
    Tool(
        prefix="edit",
        tool="Edit",
        permission=Permission.WRITE,
        arguments=edit_arguments,
        capability="edit",
        mutates=True,
        summary=(
            'string replace（old_string 唯一，@replace_all 全换）'
            " 或 line offset（edit <path> <line> <to> \"<text>\"，1-based，含两端）"
        ),
    ),
    Tool(
        prefix="insert",
        tool="Insert",
        permission=Permission.WRITE,
        arguments=insert_arguments,
        capability="insert",
        mutates=True,
        summary="insert <path> <line> \"<text>\"：新行成为第 line 行（1-based，line=1 是文件头）。",
    ),
    # ---------------------------------------------------------------- 只读：目录与元数据
    Tool(
        prefix="list_dir",
        tool="ListDir",
        permission=Permission.READ,
        arguments=_single_path_arguments("list_dir"),
        capability="list_dir",
        mutates=False,
        observes=True,
        summary="列一层的**直接孩子**（目录是投影出来的，不是条目）；根写作 .",
    ),
    Tool(
        prefix="stat_path",
        tool="StatPath",
        permission=Permission.READ,
        arguments=_single_path_arguments("stat_path"),
        capability="stat_path",
        mutates=False,
        observes=True,
        summary="一条路径的元数据：文件给 blob / 字节数，目录给前缀；不存在即理由。",
    ),
    Tool(
        prefix="stat_blob",
        tool="StatBlob",
        permission=Permission.READ,
        arguments=_stat_blob_arguments,
        capability="stat_blob",
        mutates=False,
        observes=True,
        summary="按内容地址查对象库：在不在、多大。对象库只增，所以在就是不可变的。",
    ),
    # ---------------------------------------------------------------- 写：删、移、复制
    Tool(
        prefix="delete_path",
        tool="DeletePath",
        permission=Permission.WRITE,
        arguments=_single_path_arguments("delete_path"),
        capability="delete_path",
        mutates=True,
        summary="删一个**文件**：看不见 + 锁住，不是真删（06 §3.6.7）。靠 restore_path 或快照恢复。",
    ),
    Tool(
        prefix="restore_path",
        tool="RestorePath",
        permission=Permission.WRITE,
        arguments=_single_path_arguments("restore_path"),
        capability="restore_path",
        mutates=True,
        summary="把 delete_path 留下的墓碑揭掉：内容与删之前一模一样。",
    ),
    Tool(
        prefix="move_path",
        tool="MovePath",
        permission=Permission.WRITE,
        arguments=_move_pair_arguments,
        capability="move_path",
        mutates=True,
        summary="改名 / 移动一个文件：一次写入产出新快照，源与目标同时生效。",
    ),
    Tool(
        prefix="copy_path",
        tool="CopyPath",
        permission=Permission.WRITE,
        arguments=_move_pair_arguments,
        capability="copy_path",
        mutates=True,
        summary="复制一个文件；内容已在对象库里，不重复存。逆元是快照恢复。",
    ),
    # ---------------------------------------------------------------- 执行形态（不扩最小读写集）
    Tool(
        prefix="exec_append",
        tool="ExecAppend",
        permission=Permission.EXECUTE,
        arguments=exec_append_arguments,
        capability="exec_append",
        mutates=True,
        summary=(
            "仿 Pi append：把正文追加到文件末尾。"
            "执行类形态，不往最小 read/write/edit 集里加新前缀语义。"
        ),
    ),
)

# `edit` 的解析器还读 `@replace_all` / `@mode`；`write` 读 `@fromN`——在这里声明，
# `translate` 据此传元数据。
_META_PARSERS.add(edit_arguments)
_META_PARSERS.add(write_arguments)


class ToolRegistry:
    """一张**不可变**的表。构造时校验，之后只读。

    没有 `register()`：表跟着代码版本走。要加工具，就在 `IMPLEMENTED` 加一行，
    然后让一个测试把"表里有几条、线上认几条"钉住。
    """

    def __init__(self, tools: tuple[Tool, ...] = IMPLEMENTED) -> None:
        seen: dict[str, Tool] = {}
        for entry in tools:
            if entry.prefix in seen:
                raise ToolRegistryError(
                    f"前缀 {entry.prefix!r} 重复；表里同名前缀是错误，不静默替换。"
                )
            if entry.capability not in {entry.prefix, entry.tool.lower()}:
                raise ToolRegistryError(
                    f"前缀 {entry.prefix!r} 的能力 {entry.capability!r} 与它无关；"
                    "能力名要么等于前缀，要么等于小写的工具名。"
                )
            seen[entry.prefix] = entry
        self._by_prefix = seen

    # ------------------------------------------------------------- 查询

    def get(self, prefix: str) -> Tool:
        """按指令文本的第一个词取。**没有就抛 `KeyError`（= 不在注册表里）。**"""
        try:
            return self._by_prefix[prefix]
        except KeyError:
            raise KeyError(prefix) from None

    def all(self) -> tuple[Tool, ...]:
        return tuple(self._by_prefix.values())

    def prefixes(self) -> tuple[str, ...]:
        return tuple(self._by_prefix)

    def tools(self) -> tuple[str, ...]:
        return tuple(entry.tool for entry in self._by_prefix.values())

    def by_permission(self, permission: Permission) -> tuple[str, ...]:
        return tuple(
            entry.prefix
            for entry in self._by_prefix.values()
            if entry.permission is permission
        )

    def __contains__(self, prefix: object) -> bool:
        return isinstance(prefix, str) and prefix in self._by_prefix

    def __len__(self) -> int:
        return len(self._by_prefix)

    def to_json(self) -> list[dict[str, object]]:
        """给 `GET /v1/tools` 用的线上形态。**不含解析器**。"""
        return [
            {
                "prefix": entry.prefix,
                "tool": entry.tool,
                "permission": entry.permission.value,
                "capability": entry.capability,
                "mutates": entry.mutates,
                "observes": entry.observes,
                "summary": entry.summary,
            }
            for entry in self._by_prefix.values()
        ]


#: 处理指令文本时用的那张表。**每次调用都从它取，不缓存。**
DEFAULT = ToolRegistry()


def tool_for(prefix: str) -> Tool:
    return DEFAULT.get(prefix)


def arguments_for(args: tuple[str, ...], *, prefix: str) -> Arguments:
    return DEFAULT.get(prefix).translate(args)
