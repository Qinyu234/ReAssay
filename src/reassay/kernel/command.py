"""指令文本：**前端唯一的输出，后端唯一的输入。**

## 用户 2026-10-30 定的接口只有两个

> **"1，前端，将限定操作解析为指令文本。2，后端接入指令文本执行，储存，保证每一步能够复原。"**

所以这里只有一件事：**把一段文本变成指令，或者把指令变回文本**。它不碰盘、不授权、不执行。

## 一条指令文本长什么样

```text
write docs/a.md "正文" @base=sha256:… @expected=sha256:… @task=…
```

- **第一段是命令**，其余按前缀文法分词（与 `bash` 同一套：位置参数 + 引号串）；
- `@名字=值` 是**元数据**，从末尾剥出来，不参与命令的含义；中间夹了 `@` 即拒绝；
- 值里不能有空格、引号、控制字符；需要空格时用引号串包起来（剥掉引号后再校验名字）。

## 文法（与 research/compiler-layer §2.1 同一份）

```text
text    := command
command := word ( ws arg )* ( ws meta )*
arg     := word | "double quoted" | 'single quoted'
meta    := @name=value
word    := 非空白、非引号、非 shell 元字符
```

拒绝：竖线 `|`、与号 `&`、分号 `;`、尖括号 `<` `>`、美元符 `$`、反引号、圆括号、星号 `*`、
问号 `?`、波浪号 `~`、井号 `#`、未闭合引号、空命令、换行（换行请写进引号串）。
**没有 shell**：管道、重定向、命令替换在这里没有意义。

## 与旧接口的关系

旧接口是 `Instruction`（12 个字段的 JSON）。它没有被删，但**只有编解码在用**：
`Instruction` 仍然进 `tasks.jsonl` 的审计记录。前端不再需要构造它，
也不必知道 `snapshot` 是什么——那是后端按自己的心跳步装配的。
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field
from typing import TYPE_CHECKING, Callable

from .session import Source

if TYPE_CHECKING:
    from .interface import Instruction

__all__ = [
    "COMMAND_CONTRACT",
    "AuditMeta",
    "Command",
    "CommandError",
    "audit_meta",
    "format_command",
    "parse_command",
    "to_instruction",
]

COMMAND_CONTRACT = 1

# 只留痕、不参与判定的元数据。
_AUDIT_KEYS = frozenset({"base", "expected"})


class AuditMeta(dict[str, str]):
    """留痕元数据。**它不是 dict**，免得误用成判定输入。"""

_PREFIX = re.compile(r"[A-Za-z0-9._-]+")
_WORD = re.compile(r"[^\s'\"|&;<>()$`*?~#]+")
_META_NAME = re.compile(r"[a-z][a-z0-9_]*")
# 元数据值直接进 JSON 记录与状态目录，**不允许控制字符与引号**。
_META_VALUE = re.compile(r"[^\x00-\x1f\x7f\"']+")
_WS = " \t"

_SEPARATORS = "\n"
_FORBIDDEN = "|&;<>$`()*?~#"


class CommandError(ValueError):
    """文本不是一条合法指令。**整条拒绝，不做部分解释。**"""


@dataclass(frozen=True, slots=True)
class Command:
    """一条已分词、**尚未授权、尚未执行**的指令。"""

    name: str
    args: tuple[str, ...] = ()
    meta: tuple[tuple[str, str], ...] = field(default=())

    def value(self, key: str, default: str | None = None) -> str | None:
        for name, raw in self.meta:
            if name == key:
                return raw
        return default

    def render(self) -> str:
        return format_command(self)


def _scan(text: str, start: int) -> tuple[list[str], int]:
    """从 start 扫到换行为止，返回这一段的分词结果与结束位置。"""
    parts: list[str] = []
    index = start
    length = len(text)
    while index < length:
        char = text[index]
        if char in _SEPARATORS:
            break
        if char in _WS:
            index += 1
            continue
        if char in _FORBIDDEN:
            raise CommandError(f"指令文本不允许 {char!r}（这里没有 shell）。")
        if char in ("'", '"'):
            end = text.find(char, index + 1)
            if end < 0:
                raise CommandError("引号没有闭合。")
            parts.append(text[index + 1 : end])
            index = end + 1
            continue
        match = _WORD.match(text, index)
        if match is None:
            raise CommandError(f"无法分词：{text[index]!r}。")
        parts.append(match.group())
        index = match.end()
    return parts, index


def _split_meta(
    command: str, parts: list[str]
) -> tuple[list[str], list[tuple[str, str]]]:
    """剥出**连续写在末尾**的 `@名字=值`。中间夹了 @ 即拒绝。"""
    cut = len(parts)
    while cut > 0 and parts[cut - 1].startswith("@"):
        cut -= 1
    tail = parts[cut:]
    args = parts[:cut]
    stray = next((item for item in args if item.startswith("@")), None)
    if stray is not None:
        raise CommandError(
            f"{command}: 元数据必须连续写在指令末尾，这里的 {stray!r} 不在末尾。"
        )
    meta: list[tuple[str, str]] = []
    seen: set[str] = set()
    for part in tail:
        name, sep, value = part[1:].partition("=")
        if not sep or _META_NAME.fullmatch(name) is None:
            raise CommandError(
                f"{command}: 元数据 {part!r} 必须写成 @名字=值。"
            )
        if name in seen:
            raise CommandError(f"{command}: 元数据 {name!r} 重复。")
        seen.add(name)
        meta.append((name, value))
    return args, meta


def parse_command(text: str) -> Command:
    """把一段文本解析成一条指令。**纯函数**：不读盘、不查注册表、不授权。"""
    if "\n" in text or "\r" in text:
        raise CommandError("一次只送一条指令（换行请写进引号串）。")
    parts, _ = _scan(text, 0)
    if not parts:
        raise CommandError("指令文本不能为空。")
    name = parts[0]
    if _PREFIX.fullmatch(name) is None:
        raise CommandError(f"命令名 {name!r} 不合法：只允许字母、数字与 . _ -。")
    args, meta = _split_meta(name, parts[1:])
    for key, value in meta:
        if _META_VALUE.fullmatch(value) is None:
            raise CommandError(f"元数据 {key!r} 的值含非法字符。")
    return Command(name=name, args=tuple(args), meta=tuple(meta))


def format_command(command: Command) -> str:
    """把一条指令写回文本。**parse(format(x)) == x**。"""
    pieces = [command.name]
    pieces.extend(_quote(arg) for arg in command.args)
    pieces.extend(f"@{key}={_quote(value)}" for key, value in command.meta)
    return " ".join(pieces)


def _quote(value: str) -> str:
    if value == "" or any(char in _WS for char in value):
        if '"' in value:
            raise CommandError("参数里不能同时出现空格与双引号。")
        return f'"{value}"'
    return value


def to_instruction(
    command: Command,
    *,
    source: Source,
    user_id: str,
    snapshot: str | None,
    expected_blob: str | None,
    task_id: str | None,
    adapter: Callable[[Command], tuple[str, tuple[tuple[str, str], ...]]],
) -> "Instruction":
    """把指令文本装配成旧接口的 `Instruction`。

    **`snapshot` / `expected_blob` 由后端决定**：前端只给 `user_id` 与文本；
    这两样是判定的输入，不是前端的输入。`@base` / `@expected` 只作审计留痕。
    `adapter` 是**唯一一处知道每个前缀参数怎么读**的地方（位置参数 / 标志 / 子命令）。
    """
    from .interface import Instruction  # noqa: PLC0415 - 避免与 interface 循环导入

    target, arguments = adapter(command)
    return Instruction(
        source=source,
        subject=user_id,
        capability=command.name,
        target=target,
        arguments=arguments,
        snapshot=snapshot,
        expected_blob=expected_blob,
        idempotency_key=_marker(command, "idem"),
        trace=_marker(command, "trace"),
        task_id=task_id,
    )


def audit_meta(command: Command) -> AuditMeta:
    """指令文本里**只作留痕、不参与判定**的元数据。"""
    return AuditMeta(
        {key: value for key, value in command.meta if key in _AUDIT_KEYS}
    )


def _marker(command: Command, key: str) -> str | None:
    value = command.value(key)
    if value is None:
        return None
    if value == "":
        raise CommandError(f"元数据 {key!r} 不能为空。")
    return value
