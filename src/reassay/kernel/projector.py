"""**mock projector：回测时往 call 里喂信息的那一层。**

人类 2026-11-05 定的第三块注册面：

> **mock projector**：回测时发射信息。三种来源——**回测信息**、**自定义**、
> **解析模式后的生成**。

## 为什么它必须和 task 分开注册

人类原话：

> **mock projector 是 task 执行时喂信息的机制，它不决定 task 是什么，但决定
> task 在回测时看到什么。两者分开注册、在 task 启动时绑定。**

这句话解决的是**复用**问题：同一批 task 要用不同的喂数方式跑一遍（"如果当时
模型看到的是这一份信息会怎样"），把 projector 焊进 task 定义里，就必须复制
task。分开之后，`task × projector` 是一张积木表，而不是一堆重复定义。

## 三种来源，以及它们**为什么必须被区分**

这是整个模块的核心。同一句"喂进去的信息"，可能来自三个地方：

| mode | 来自哪 | 回测时它是什么 |
|---|---|---|
| `REPLAY` | 父线当时**真的看到**的那一份 | **历史事实**，逐字节冻结 |
| `CUSTOM` | 人事先写好的一张表 | **作者的假设**，不是历史 |
| `PARSED` | 现算出来的（**可能调模型**） | **回测过程中新产生的**，带非确定性 |

三者混在一起，"这条结论基于什么"就答不了：**历史事实**可以被当作证据，
**作者的假设**必须标注，而**现生成的内容**根本不属于那条历史。

所以每个投影都带 `projector_mode`，并且有一个布尔 `projector_generated`：

- `REPLAY` ⇒ **永远** `generated=False`（它就是历史）；
- `CUSTOM` ⇒ `generated=False`（它是事先写好的数据，跑之前就存在）；
- `PARSED` ⇒ **永远** `generated=True`（它是这次跑的时候才算出来的）。

**`PARSED` 那一条不是谨慎，是事实**：人类原话——"projector 本身可能调用
model，这会引入非确定性"。把它标成"历史信息"等于伪造证据；不标它，
回测时分不清哪一句是"当时真的发生过"、哪一句是"我刚刚编的"。

## 为什么"缺了"必须报错，而不是生成一个差不多的

`REPLAY` 找不到父线那一份时，**不许**退回 `CUSTOM`、不许编一个空值。
那会让一次"喂数失败"看起来像"父线当时什么都没看到"——这正是本项目
最反对的那种假结果（[00-product](../../../docs/00-product.md) §4 第 2 条）。
"""

from __future__ import annotations

import json
from collections.abc import Callable, Iterable, Mapping
from dataclasses import dataclass, field
from enum import Enum
from typing import Any

__all__ = [
    "CustomProjector",
    "HistoricalProjector",
    "ParsedProjector",
    "Projection",
    "ProjectionLog",
    "Projector",
    "ProjectorError",
    "ProjectorMode",
    "MissingProjection",
    "projector_mode",
]

#: `PARSED` 的生成函数签名：给 `(call_id, target)`，返回喂进去的内容。
#: **它可以调模型**——所以它的产物一律 `projector_generated=True`。
Generator = Callable[[str, str], Any]


class ProjectorError(ValueError):
    """projector 用错了，或者注册的配置不合法。"""


class MissingProjection(ProjectorError):
    """`REPLAY` 在父线里找不到这个 call 的那一份信息。**不许编。**"""


class ProjectorMode(str, Enum):
    """**三种来源，不多不少。** 与人类划的三类一一对应。"""

    REPLAY = "replay"
    """回测信息：父线**当时**发布/看到的那一份。"""

    CUSTOM = "custom"
    """自定义：人事先写好的一张表。"""

    PARSED = "parsed"
    """解析模式后的生成：现算，**可能调模型**，因此非确定。"""

    @property
    def is_generated(self) -> bool:
        """这种来源的产物是不是"这次跑的时候新算出来的"。

        **只有 `PARSED` 是。** 这决定了它能不能被当成历史证据：
        `REPLAY` 是当时的事实，`CUSTOM` 是事先的假设，两者都不"新算"。
        """
        return self is ProjectorMode.PARSED

    @property
    def is_historical(self) -> bool:
        """这种来源的产物能不能当**历史事实**用。

        只有 `REPLAY`。`CUSTOM` 虽是事先写好的，但它是**作者的假设**，
        不是那条历史里发生过的事——把它当事实，等于把自己的假设说成证据。
        """
        return self is ProjectorMode.REPLAY


def projector_mode(value: ProjectorMode | str) -> ProjectorMode:
    """把注册表里的字符串（或枚举）转成 `ProjectorMode`。**未知值拒。**"""
    if isinstance(value, ProjectorMode):
        return value
    if not isinstance(value, str):
        raise ProjectorError(
            f"projector_mode 必须是字符串，收到 {type(value).__name__}。"
        )
    try:
        return ProjectorMode(value)
    except ValueError as exc:
        raise ProjectorError(
            f"projector_mode 只能是 {[m.value for m in ProjectorMode]} 之一，"
            f"收到 {value!r}。"
        ) from exc


@dataclass(frozen=True, slots=True)
class Projection:
    """**一条投影：这一次，这个 call 看到了什么。**

    这是回测里"喂信息"的最小单位，也是事后回答"这条结论基于什么"的唯一凭据。
    """

    call_id: str
    mode: ProjectorMode
    content: Any
    """喂进去的东西。**原样保留**，不在这里解释成某种语义。"""
    provenance: str = ""
    """它具体从哪来（父线哪条事实、表里哪一行、哪个生成器）。**给人看。**"""

    def __post_init__(self) -> None:
        if not self.call_id.strip():
            raise ProjectorError("投影必须指明是给哪个 call 的。")
        if not isinstance(self.mode, ProjectorMode):
            raise ProjectorError(f"mode 必须是 ProjectorMode，收到 {self.mode!r}。")

    @property
    def projector_generated(self) -> bool:
        """**这条内容是不是回测过程中现生成的。**

        直接从 mode 派生，而不是另存一个可能与之矛盾的字段——那种"两个地方
        记同一件事"的设计，迟早会有人只改一个。
        """
        return self.mode.is_generated

    @property
    def is_historical(self) -> bool:
        """能不能被当成"当时真的发生过"。见 `ProjectorMode.is_historical`。"""
        return self.mode.is_historical

    def to_json(self) -> dict[str, Any]:
        return {
            "call_id": self.call_id,
            "projector_mode": self.mode.value,
            "projector_generated": self.projector_generated,
            "is_historical": self.is_historical,
            "provenance": self.provenance,
            "content": self.content,
        }


class Projector:
    """**喂信息的东西。** 三个实现对应三种来源，没有第四种。

    ## 为什么是一个基类而不是三个鸭子类型

    因为 `mode` 是**契约的一部分**，不是实现的细节。调用方要能在不知道
    具体实现的情况下问"你这次给的东西算不算历史事实"，所以它必须挂在
    接口上（`Projector.mode` 是抽象属性）。
    """

    mode: ProjectorMode

    def project(self, call_id: str, *, target: str = "") -> Projection:
        raise NotImplementedError

    def __repr__(self) -> str:
        return f"<{type(self).__name__} mode={self.mode.value}>"


@dataclass(frozen=True, slots=True)
class HistoricalProjector(Projector):
    """**回测信息**：父线当时那一条，逐字节取回。

    `entries` 是 `{call_id: 内容}` 或 `{(call_id, target): 内容}`——两种键都收，
    因为父线记录的粒度取决于当时的记录方式，这一层不去纠正它。

    **找不到就抛 `MissingProjection`。** 不编、不退回别的来源。
    """

    entries: Mapping[Any, Any]
    mode: ProjectorMode = field(default=ProjectorMode.REPLAY, init=False)

    def project(self, call_id: str, *, target: str = "") -> Projection:
        for key in ((call_id, target), call_id):
            if key in self.entries:
                return Projection(
                    call_id=call_id,
                    mode=self.mode,
                    content=self.entries[key],
                    provenance=(
                        f"父线事实链里的那一份（键 {key!r}）"
                        if isinstance(key, tuple)
                        else f"父线事实链里的那一份（call_id={key!r}）"
                    ),
                )
        raise MissingProjection(
            f"父线里没有 call {call_id!r}（target={target!r}）的那一份信息。"
            "**不编造**：一次喂数失败看起来像「当时什么都没看到」，"
            "而那是两件不同的事。"
        )


@dataclass(frozen=True, slots=True)
class CustomProjector(Projector):
    """**自定义**：人写好的表。`entries` 的形状同 `HistoricalProjector`。

    `generated=False`（跑之前就存在），但 `is_historical=False`：
    它是**作者的假设**，不是那条历史里发生过的事。
    """

    entries: Mapping[Any, Any]
    mode: ProjectorMode = field(default=ProjectorMode.CUSTOM, init=False)

    def project(self, call_id: str, *, target: str = "") -> Projection:
        for key in ((call_id, target), call_id):
            if key in self.entries:
                return Projection(
                    call_id=call_id,
                    mode=self.mode,
                    content=self.entries[key],
                    provenance=f"自定义表里的一行（键 {key!r}）",
                )
        raise MissingProjection(
            f"自定义表里没有 call {call_id!r} 的条目。"
            "自定义来源不兜底——缺了就是缺了，猜一个等于伪造输入。"
        )


@dataclass(frozen=True, slots=True)
class ParsedProjector(Projector):
    """**解析模式后的生成**：现算一份出来。

    `generate(call_id, target)` **可以调模型**。所以：

    - 它的产物 `projector_generated=True`，`is_historical=False`；
    - 它必须被 `ProjectionLog` 记下来（`record()`），否则"这次跑的时候
      现生成过什么"在事后无从查证；
    - 它**不许**被当成父线的观察——那会把"我刚刚编的"说成"当时发生的"。

    ## 为什么不在这里加缓存

    缓存会让"同一个 call 两次投影得到不同内容"变成偶发问题，而这个问题
    **恰恰是要被看见的**（同一份非确定性来源跑两遍结果不同，是 CIEL 里
    reliability weight 要打折的情形）。缓存把它藏起来。
    """

    generate: Generator
    mode: ProjectorMode = field(default=ProjectorMode.PARSED, init=False)

    def project(self, call_id: str, *, target: str = "") -> Projection:
        content = self.generate(call_id, target)
        return Projection(
            call_id=call_id,
            mode=self.mode,
            content=content,
            provenance="解析模式现生成（可能调用过 model；非确定性来源）",
        )


class ProjectionLog:
    """**投影事件流。** 每一条都记下 `projector_mode` 与 `projector_generated`。

    ## 为什么必须事件化（人类原话的落点）

    > "必须事件化并标 `projector_generated`，否则回测时分不清「这是历史信息」
    > 还是「这是 projector 现生成的」。"

    事后翻账时，只有这份日志能回答："这条结论依赖的那些输入里，有几条是
    当时真的发生的？"如果全是一句话"用了 projector"，这个问题就答不了。

    ## 只追加，不改

    与 `facts.jsonl` 同一纪律：改一条历史投影，下游所有归因都失去依据。
    """

    def __init__(self) -> None:
        self._items: list[Projection] = []

    def record(self, projection: Projection) -> Projection:
        self._items.append(projection)
        return projection

    def project(self, projector: Projector, call_id: str, *, target: str = "") -> Any:
        """投影一次并**顺手记账**。**推荐用这个，而不是直接调 `projector.project`。**
        """
        return self.record(projector.project(call_id, target=target)).content

    def entries(self) -> tuple[Projection, ...]:
        return tuple(self._items)

    def generated(self) -> tuple[Projection, ...]:
        """**回测过程中现生成的那些。** 归因时要单独读这一栏。"""
        return tuple(item for item in self._items if item.projector_generated)

    def historical(self) -> tuple[Projection, ...]:
        """能当历史事实用的那些（只有 `REPLAY`）。"""
        return tuple(item for item in self._items if item.is_historical)

    def summary(self) -> dict[str, Any]:
        """**一眼看清这份回测的输入有多少是"当时真的发生的"。**"""
        counts = {mode.value: 0 for mode in ProjectorMode}
        for item in self._items:
            counts[item.mode.value] += 1
        return {
            "total": len(self._items),
            "by_mode": counts,
            "generated": len(self.generated()),
            "historical": len(self.historical()),
            "modes": [mode.value for mode in ProjectorMode],
        }

    def to_json(self) -> dict[str, Any]:
        return {
            "summary": self.summary(),
            "projections": [item.to_json() for item in self._items],
        }

    def dumps(self) -> str:
        """确定性 JSON（键排序、无多余空白）——可以直接进对象库。"""
        return json.dumps(
            self.to_json(), sort_keys=True, ensure_ascii=False, separators=(",", ":")
        )


def build(
    mode: ProjectorMode | str, *, entries: Iterable[Any] | None = None,
    generator: Generator | None = None,
) -> Projector:
    """按 `mode` 造一个 projector。**缺参数就拒，不给默认值兜底。**

    `CUSTOM` / `REPLAY` 要 `entries`；`PARSED` 要 `generator`。给了多余的那个也拒
    ——"两种都给了，用哪个"是一处迟早会读错的歧义。
    """
    resolved = projector_mode(mode)
    if resolved is ProjectorMode.PARSED:
        if generator is None:
            raise ProjectorError("PARSED 模式必须给 generator：它要现算一份出来。")
        if entries is not None:
            raise ProjectorError(
                "PARSED 模式不收 entries：现算的东西不该同时有一张事先写好的表。"
            )
        return ParsedProjector(generate=generator)
    table = _as_table(entries)
    if table is None:
        raise ProjectorError(f"{resolved.value} 模式必须给 entries。")
    if generator is not None:
        raise ProjectorError(
            f"{resolved.value} 模式不收 generator：它不现算，只查表。"
        )
    if resolved is ProjectorMode.REPLAY:
        return HistoricalProjector(entries=table)
    return CustomProjector(entries=table)


def _as_table(entries: Iterable[Any] | None) -> Mapping[Any, Any] | None:
    if entries is None:
        return None
    if isinstance(entries, Mapping):
        return entries
    # 允许给可迭代的 `(key, value)` 对。
    return dict(entries)
