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

## 引号串里的转义

换行只能写在引号串里，但"写一行多行的新内容"还需要换行本身。所以引号串里认三个转义：

| 写法 | 变成 |
|---|---|
| `\\n` | 换行 |
| `\\t` | 制表符 |
| `\\\\` | 一个反斜杠 |

**只在这三个之外字面保留反斜杠**——所以 `C:\\dir` 要写成 `"C:\\\\dir"`，
而 `edit a.md "a\\nb" "x"` 里的 `a\\nb` 是一条两行的 old_string。
不做这一步，`edit` 的多行替换就只能靠真正的换行，而"一次只送一条指令"又会把它挡掉。
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field

__all__ = [
    "COMMAND_CONTRACT",
    "AuditMeta",
    "Command",
    "CommandError",
    "audit_meta",
    "format_command",
    "parse_command",
]

COMMAND_CONTRACT = 1

# 只留痕、不参与判定的元数据。
_AUDIT_KEYS = frozenset({"base", "expected"})

_PREFIX = re.compile(r"[A-Za-z0-9._-]+")
_WORD = re.compile(r"[^\s'\"|&;<>()$`*?~#]+")
_META_NAME = re.compile(r"[a-z][a-z0-9_]*")
# 元数据值直接进 JSON 记录与状态目录，**不允许控制字符与引号**。
_META_VALUE = re.compile(r"[^\x00-\x1f\x7f\"']+")
_WS = " \t"

_SEPARATORS = "\n"
_FORBIDDEN = "|&;<>$`()*?~#"

# 引号串里的三个转义，见模块文档。
_ESCAPES = {"n": "\n", "t": "\t", "\\": "\\"}


class AuditMeta(dict[str, str]):
    """留痕元数据。**它不是 dict**，免得误用成判定输入。"""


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


def _unquote(chunk: str) -> str:
    """处理引号串里的 `\\n` / `\\t` / `\\\\`；其余反斜杠字面保留。"""
    if "\\" not in chunk:
        return chunk
    out: list[str] = []
    index = 0
    length = len(chunk)
    while index < length:
        char = chunk[index]
        if char == "\\" and index + 1 < length:
            nxt = chunk[index + 1]
            mapped = _ESCAPES.get(nxt)
            if mapped is not None:
                out.append(mapped)
                index += 2
                continue
        out.append(char)
        index += 1
    return "".join(out)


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
            parts.append(_unquote(text[index + 1 : end]))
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
    """把一段文本解析成一条指令。**纯函数**：不读盘、不查注册表、不授权。

    **换行只允许出现在引号串里**（"一次只送一条指令"）。先扫一遍引号状态，
    报价外出现换行就整条拒绝，再去分词——这样 `write a\\nread b` 不会被
    悄悄解释成一条参数里带换行的指令。
    """
    quote: str | None = None
    for char in text:
        if quote is None:
            if char in ("'", '"'):
                quote = char
            elif char in ("\n", "\r"):
                raise CommandError("一次只送一条指令（换行请写进引号串）。")
        elif char == quote:
            quote = None
    if quote is not None:
        raise CommandError("引号没有闭合。")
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


def _escape_for_quote(value: str) -> str:
    return value.replace("\\", "\\\\").replace("\n", "\\n").replace("\t", "\\t")


def _quote(value: str) -> str:
    if value == "" or any(char in _WS for char in value) or "\n" in value or "\t" in value:
        if '"' in value:
            raise CommandError("参数里不能同时出现空格与双引号。")
        return f'"{_escape_for_quote(value)}"'
    return value


def audit_meta(command: Command) -> AuditMeta:
    """指令文本里**只作留痕、不参与判定**的元数据。"""
    return AuditMeta(
        {key: value for key, value in command.meta if key in _AUDIT_KEYS}
    )
