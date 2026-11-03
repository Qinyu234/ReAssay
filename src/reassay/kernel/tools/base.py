"""工具的**形状**：一个工具一个文件，一类工具一条记录。

`tools/fixed/` 与 `tools/append/` 下每个模块放一个 `Tool` 子类加一个模块级
`TOOL` 实例；这里定义它们共同的东西：权限枚举、参数形状、逆元的入参形状、
以及所有工具都会用到的那几个小函数。

## 两条硬规矩

1. **改世界的工具必须自带 `inverse`。** 不是文档里写"以后补"，是**注册时校验**：
   `type(tool).inverse is Tool.inverse`（没有覆写）就是建表失败。用户 2026-11-03：
   「append 必须有逆元存在，并且 inverse 正确性必须存在。」
2. **逆元是一条命令文本。** `inverse()` 的返回值和正指令走**同一个文法**，所以
   它能被读、被重放、被再次授权——它不是一种私有记录格式。

## 为什么逆元收一个 `Mutation` 而不是四个位置参数

逆元的输入是"这次改动**实际**做了什么"，不是"这条指令说了什么"。同一个
`write p "x"`，在空文件上和在旧内容上，逆元不一样；`copy_path a b` 的逆元取决于
`b` 之前**有没有内容**。把这些事实塞进四个位置参数会让每加一种上下文就改一次
签名——所以收一个记录，工具自己取它需要的字段。
"""

from __future__ import annotations

import re
from dataclasses import dataclass
from enum import Enum
from typing import Mapping

from .. import permissions
from ..editing import split_lines


__all__ = [
    "Arguments",
    "InverseError",
    "Mutation",
    "Permission",
    "Tool",
    "FROM_NAME",
    "MAX_FROM",
    "ordinal",
    "flag",
    "is_line",
    "line_number",
    "lines_of",
    "quote_argument",
    "span_command",
]


class Permission(str, Enum):
    """**只有三类**（用户 2026-10-30：权限只有读 / 写 / 执行）。

    三类各有一个**占位模块**（`permissions.py`）。这个枚举是那张表的形状——
    **一份权威，两处引用**，不各写一份字符串。
    """

    READ = permissions.PermissionClass.READ.value
    WRITE = permissions.PermissionClass.WRITE.value
    EXECUTE = permissions.PermissionClass.EXECUTE.value


Arguments = tuple[str, tuple[tuple[str, str], ...]]
"""`(target, arguments)`：一条指令文本翻译成内核请求的两个位置参数。"""


class InverseError(ValueError):
    """这条改动的逆元**无法写成一条命令**。

    只在一种情况下抛：正指令能写出来的正文，逆指令写不出来。当前唯一的情形是
    正文里同时有 `"` 与 `'`——两种引号都被占满，文法就没有容器了。这时**不猜、
    不降级成"差不多的内容"**，直接报错（与 `EditError` 同一类：请求不合法，
    什么都没发生）。
    """


@dataclass(frozen=True, slots=True)
class Mutation:
    """一次改动**实际**留下的全部事实，逆元据此构造。

    | 字段 | 是什么 |
    |---|---|
    | `path` | 指令的目标（`arguments_for` 的那个 target） |
    | `arguments` | 正指令翻译出来的 `(名字, 值)` |
    | `before` / `after` | 目标路径**改之前 / 改之后**的正文 |
    | `existed` | 目标路径改之前存不存在——`before == ""` 分不出"空文件"与"没有文件" |
    | `destination_before` | 第二个路径（`move` / `copy` 的目标）改之前的正文；`None` = 不存在 |
    """

    path: str
    arguments: tuple[tuple[str, str], ...]
    before: str
    after: str
    existed: bool = True
    destination_before: str | None = None
    before_blob: str | None = None
    """目标路径**改之前**那个 blob 的内容地址（`None` = 原本没有这个文件）。

    逆元在正文无法被文法携带时需要它：内容地址是十六进制，永远写得进一条命令。"""
    after_blob: str | None = None
    destination_before_blob: str | None = None
    """第二路径（`copy_path` 的目标）改之前的 blob。"""

    def argument(self, name: str) -> str | None:
        for key, value in self.arguments:
            if key == name:
                return value
        return None


class Tool:
    """注册表里的一条。**不可变**：类属性就是记录，实例只是把它交出去。

    加一个工具 = 加一个文件（子类 + `TOOL`），不改这里。要读某个工具的记录，
    直接读类属性；没有 setter，也没有 `register()`。
    """

    prefix: str = ""
    """指令文本的第一个词。"""

    tool: str = ""
    """给模型看的工具名（`Read` / `Write` / …），与 `prefix` 不必相同。"""

    permission: Permission = Permission.READ
    capability: str = ""
    """内核里的能力名（授权按它判）。"""

    mutates: bool = False
    observes: bool = False
    wants_meta: bool = False
    """这行的解析器收不收 `@名字=值`。**由工具自己声明**，不靠捕 `TypeError` 去猜。"""

    summary: str = ""
    content_meta: frozenset[str] = frozenset()
    """哪些**参数名**是内容引用（`@from1` …，06 §4）。这是表里的知识，
    不是 `session.py` 里的一份硬编码名单。"""

    # ------------------------------------------------------------- 读参数

    def translate(
        self, args: tuple[str, ...], meta: Mapping[str, str] | None = None
    ) -> Arguments:
        """把指令的位置参数翻译成 `(target, arguments)`。

        参数个数不对是 `ValueError`——那是**请求不合法**，不是拒绝（什么都没发生）。
        `meta` 只交给**声明了要元数据**的工具；其余工具不接收它。
        """
        if self.wants_meta:
            return self.arguments(args, meta or {})
        return self.arguments(args, {})

    def arguments(self, args: tuple[str, ...], meta: Mapping[str, str]) -> Arguments:
        raise NotImplementedError

    # ------------------------------------------------------------- 造逆元

    def inverse(self, mutation: Mutation) -> str | None:
        """从**这次改动本身**构造逆指令的文本；`None` = 没有要撤的东西。

        返回 `None` 只有一种含义：正指令**没有改变世界**（比如写入的就是原文）。
        改不动、写不出来是 `InverseError`，不是 `None`。

        基类这一份是**故意的**：它抛 `NotImplementedError`，注册表据此判定
        "这个工具没写逆元"，把漏写变成**建表失败**而不是运行到一半才发现。
        """
        raise NotImplementedError(
            f"{self.prefix}: mutating tool without an inverse"
        )


# ---------------------------------------------------------------- 参数小工具

_LINE = re.compile(r"^[0-9]+$")
FROM_NAME = re.compile(r"^from([0-9]+)$")
_ORDINAL = re.compile(r"from([0-9]+)")

MAX_FROM = 10
"""`@fromN` 的序号上限。**不是拍的数**：`@名字=值` 的重复键检查是按名字判的，
名字必须有界，内核才能从表里知道"哪些参数是引用"。"""

_TRUE = frozenset({"true", "1", "yes"})
_FALSE = frozenset({"false", "0", "no"})


def flag(meta: Mapping[str, str], name: str, *, default: bool = False) -> bool:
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


def is_line(value: str) -> bool:
    """第二个位置参数是不是纯数字（`edit` 用它区分两种形态）。"""
    return _LINE.fullmatch(value) is not None


def ordinal(name: str) -> tuple[int, str]:
    """`from2` 排在 `from10` 前面。**不按字符串排**，那会得到 from1、from10、from2。"""
    match = _ORDINAL.match(name)
    return (int(match.group(1)) if match is not None else 0, name)


# ---------------------------------------------------------------- 逆元小工具


def quote_argument(value: str) -> str:
    """把一个值写成命令文法的**一个**参数（单引号串或双引号串）。

    与 `command.format_command` 同一套转义：`\\\\`、`\\n`、`\\t` 三个。
    两种引号按需选：值里有 `"` 就用 `'`。两种都有就是文法没有容器——
    抛 `InverseError`，**由调用方换一个容器**（`content_restore` 会换成
    `write_blob <path> <blob>`，内容地址永远装得下）。
    """
    escaped = (
        value.replace("\\", "\\\\")
        .replace("\n", "\\n")
        .replace("\t", "\\t")
    )
    if '"' not in escaped:
        return f'"{escaped}"'
    if "'" not in escaped:
        return f"'{escaped}'"
    raise InverseError(
        "正文里同时有单引号与双引号，引号串装不下它；"
        "请改用内容地址容器 write_blob <path> <blob>。"
    )


def lines_of(text: str) -> list[str]:
    """按 `split_lines` 的规矩切行（末尾换行留一个空行）。

    行号算术必须与 `editing` **同一个口径**，否则逆元会差一行：`"a\\n"` 是
    两行（`["a", ""]`），不是一行。
    """
    return split_lines(text)


def span_command(path: str, line: int, to: int, body: str) -> str:
    """一条把第 `line`…`to` 行（含两端，1-based）换成 `body` 的 `edit`。

    `body == ""` 在 `edit` 里表示**删掉这一段**，不是"换成一个空行"——
    所以需要"换成一个空行"的地方不能用这个函数（见 `tools/fixed/edit.py`）。
    """
    return f"edit {path} {line} {to} {quote_argument(body)}"


def line_number(value: str | None, what: str) -> int:
    """把一个参数读成正整数；读不出来就是请求不合法。"""
    if value is None or _LINE.fullmatch(value) is None:
        raise ValueError(f"{what} 必须是行号（1-based），收到 {value!r}。")
    return int(value)


def content_restore(
    mutation: Mutation,
    *,
    path: str | None = None,
    blob: str | None = None,
) -> str:
    """把一份旧正文恢复回去的**一条**命令。**永远有解。**

    两种写法，按文法能不能携带这段正文来选：

    - 能携带 → `write <path> "<old>"`（可读、可审）；
    - 不能携带（正文里同时有 `"` 与 `'`）→ `write_blob <path> <blob>`：
      **内容地址容器**。blob id 是十六进制，这个容器永远装得下。

    用户 2026-11-03：「多指令选择一个容器包起来……inverse 的任何缺失都是错误而非特性。」
    所以这里没有"造不出来"的出口：选一个容器把它包起来，而不是记一条理由说撤不了。

    `path` / `blob` 用来指定**第二个路径**（`copy_path` 的目标）：给 `path` 就恢复
    目标那份旧正文，而不是 `mutation.path` 的。
    """
    target = mutation.path if path is None else path
    payload = mutation.before if path is None else (mutation.destination_before or "")
    try:
        return f"write {target} {quote_argument(payload)}"
    except InverseError:
        if blob is not None:
            return f"write_blob {target} {blob}"
        address = (
            mutation.before_blob
            if path is None
            else mutation.destination_before_blob
        )
        if address is None:
            raise InverseError(
                f"{target}: 正文无法被文法携带，而且没有内容地址可以包它。"
            ) from None
        return f"write_blob {target} {address}"
