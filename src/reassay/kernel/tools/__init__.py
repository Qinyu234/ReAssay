"""工具注册表：**有哪些工具、每个前缀怎么读、要什么权限——只有这一张表。**

2026-10-30 之前这三件事散在三处：`Kernel.__init__` 硬编码登记 `read` / `write`、
`session._ARGUMENTS` 管参数、`Kernel._handlers` 再登记一次处理器。加一个前缀要改
三处，而且三处可以不一致（05 §5.7 记的就是这个）。现在合成**一个目录**。

## 目录即注册表

```text
tools/
  base.py        形状：Tool / Mutation / Permission / 引号与行号小工具
  __init__.py    发现 + 校验（本文件）
  fixed/         由一条指令直接驱动的工具，一个文件一个
    read.py  write.py  edit.py  insert.py  delete_path.py  restore_path.py …
  append/        追加形态：效果由 heartbeat 统一监听、统一落账
    append.py
```

**加一个工具 = 加一个文件**：子类化 `Tool`，写上 `prefix` / `permission` /
`arguments()` / ——改世界的还要写 `inverse()`——再放一个模块级 `TOOL` 实例。
`__init__.py` 用 `pkgutil` 扫目录，**不需要在第二处登记**。

## 这不是动态注册表

用户对可以运行时随意增删的注册表有明确反感（01 §6.3；
[tool-registry](../../../docs/research/tool-registry-reference.md)）。所以这里：

- **表跟着代码版本走**；没有 `register()` / `unregister()`；
- **重名即错误**（`ToolRegistryError`），不静默替换；
- **按拍解析**：每次 `accept()` 从当前表里取，不缓存——换表要发新版本。

## 三件建表时就钉死的事

1. **重名**：两个文件写同一个 `prefix` 是错误，不是后者覆盖前者。
2. **能力名必须与工具有关**：`capability` 要么等于 `prefix`，要么等于工具名的小写。
   一个叫 `write` 的前缀挂 `net_admin` 能力，读的人无从判断它到底改什么。
3. **改世界的必须有逆元**（用户 2026-11-03：「append 必须有逆元存在，并且
   inverse 正确性必须存在」）：`mutates=True` 的类必须覆写 `inverse()`；
   只读的**不许**有逆元。漏写 = 建表失败，不是运行到回滚时才发现的洞。

## 表里有什么不等于能跑

**注册 ≠ 授权**（H2）。表里出现只是说"这个写法认识、参数解得开"；能不能动世界仍由
`GrantLedger.authorize` 另判，默认拒绝。

## 已实现 vs 设计稿

`06-interface.md` §1 里标"设计稿"的前缀**不在这张表里**——表只收录真的跑得起来的。

## 目标地址只进参数，不进判定

`move_path` / `copy_path` 有**两个**路径，但表里的 `target` 只有一个（源）。
内核的静态范围检查与授权的输入都是**一条**路径（H2：授权输入里不含目标文本），
所以目标地址在这里是**参数**（`("to", <path>)`），不是判定输入。两处都判要改
内核的请求信封，那是另一轮的事——现在**不假装它已经被判过**。
"""

from __future__ import annotations

import importlib
import pkgutil
from typing import Sequence

from .base import (
    Arguments,
    InverseError,
    Mutation,
    Permission,
    Tool,
)


__all__ = [
    "Arguments",
    "CONTRACT",
    "DEFAULT",
    "IMPLEMENTED",
    "InverseError",
    "Mutation",
    "Permission",
    "Tool",
    "ToolRegistry",
    "ToolRegistryError",
    "arguments_for",
    "tool_for",
]

#: 注册表线上形态的契约版本。**加字段要升它**；只是加一个工具文件不用。
CONTRACT = 1


class ToolRegistryError(ValueError):
    """表本身不合法。**在导入时就抛，不留到调用时。**"""


def _discover(package_name: str) -> tuple[Tool, ...]:
    """扫一个目录，把每个模块的 `TOOL` 收进来。**顺序按模块名**，稳定可复现。

    模块名就是工具名（`write.py` → `write`），所以目录列表本身就是一张可读的表；
    顺序按字母排而不是按文件系统返回的顺序，是为了让 `GET /v1/tools` 的输出
    在每台机器上都一样。
    """
    package = importlib.import_module(package_name)
    path = getattr(package, "__path__", None)
    if path is None:
        raise ToolRegistryError(f"{package_name} 不是一个包，收不到工具。")
    found: list[Tool] = []
    for info in sorted(pkgutil.iter_modules(path), key=lambda item: item.name):
        if info.name.startswith("_"):
            continue
        module = importlib.import_module(f"{package_name}.{info.name}")
        tool = getattr(module, "TOOL", None)
        if not isinstance(tool, Tool):
            raise ToolRegistryError(
                f"{package_name}.{info.name} 里没有模块级 `TOOL` 实例；"
                "工具文件必须导出一个 `TOOL`。"
            )
        found.append(tool)
    return tuple(found)


#: **唯一的表。** 顺序 = `fixed/` 按文件名，再 `append/` 按文件名。
IMPLEMENTED: tuple[Tool, ...] = (
    _discover(f"{__name__}.fixed") + _discover(f"{__name__}.append")
)


class ToolRegistry:
    """一张**不可变**的表。构造时校验，之后只读。

    没有 `register()`：表跟着代码版本走。要加工具，就加一个文件——
    `test_kernel_tools.py` 会提醒你同步"线上认几条"。
    """

    def __init__(self, tools: Sequence[Tool] = IMPLEMENTED) -> None:
        seen: dict[str, Tool] = {}
        for entry in tools:
            if entry.prefix in seen:
                raise ToolRegistryError(
                    f"Prefix {entry.prefix!r} appears twice; duplicate prefixes "
                    "are an error, never a silent replacement."
                )
            if entry.capability not in {entry.prefix, entry.tool.lower()}:
                raise ToolRegistryError(
                    f"Capability {entry.capability!r} of prefix {entry.prefix!r} "
                    "is unrelated; it must equal the prefix or the lowercased tool name."
                )
            implementation = type(entry)
            if entry.mutates:
                # 2026-11-03: a mutating tool must carry its own inverse. Checking
                # the *class* (not a name) makes a missing inverse a build error
                # instead of a gap discovered when someone tries to roll back.
                if implementation.inverse is Tool.inverse:
                    raise ToolRegistryError(
                        f"Mutating tool {entry.prefix!r} defines no inverse. "
                        "Every mutation must be undoable; there is no such thing "
                        "as an irreversible operation, only an undefined inverse."
                    )
            elif implementation.inverse is not Tool.inverse:
                raise ToolRegistryError(
                    f"Read-only tool {entry.prefix!r} declares an inverse; "
                    "only mutations have inverses."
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
        """给 `GET /v1/tools` 用的线上形态。**不含解析器，也不含逆元**。"""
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
