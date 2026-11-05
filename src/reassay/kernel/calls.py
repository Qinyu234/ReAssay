"""**注册面的原子层：只有三类 call，不多不少。**

人类 2026-11-05 定的注册面：

> **原子 call**：`tool_call`、`model_call`、`human_call(UI)`。三类，不多不少。

## 为什么恰好是三类

不是"暂时只有三类"，而是**这个运行时的世界只由三种东西推动**：

| kind | 谁在推动 | 不回答 |
|---|---|---|
| `TOOL` | 代码/命令，改世界或读世界 | 该不该做 |
| `MODEL` | 推理，产生意图 | 意图对不对 |
| `HUMAN` | 人，在 UI 上做判断 | 判断好不好 |

这三类对应 [00-product](../../../docs/00-product.md) §5 的那句"优化单位是
**executor/worker + 四种 call**（tool / model / human / composition）"——
**composition 不是第四种 call，它是前三者的衔接**（见 `composition.py`）。
把 composition 也做成一种 call，会让"call 里套 call"变成同一种东西的两层
含义，因果图立刻说不清谁是谁的父节点。

## 为什么 `call_id` **必须确定性**

这是整个模块最要紧的一条。

一次回测要能和父线**逐条比**。如果 `call_id` 是随机 id（`secrets.token_hex`），
同一条历史跑两次得到的 id 就不同，于是：

- 归因时对不上"父线第 3 个 call"和"重跑第 3 个 call"；
- `parent_call_id` 也跟着变，整棵树的形状无法比较；
- 差异里会混进"id 不同"这种纯噪声。

所以 `call_id` 由**位置**决定，不由时钟/随机数决定：

```text
call_id = <composition_script_id>#<path>          path 形如 "0"、"0.1"、"0.1.0"
```

同一个脚本、同一个执行顺序 ⇒ 同一个 id。可复现是这个产品的底线
（[00-product](../../../docs/00-product.md) §4 第 2 条），不能从 id 这一层就破掉。

## `composition_script_id` 为什么进每一条 call

它回答"这个 call 是哪份脚本里的"。没有它，一个 call 只能靠 id 前缀去猜
出处；而**脚本被改名或换版本之后，前缀就不再可靠**。写进字段是唯一稳的做法。
"""

from __future__ import annotations

import hashlib
import json
import re
from dataclasses import dataclass, field
from enum import Enum
from typing import Any, Mapping

__all__ = [
    "CALL_KINDS",
    "Call",
    "CallError",
    "CallKind",
    "CallTree",
    "UnknownCall",
]


class CallError(ValueError):
    """call 不合法，或者树的结构不成立。**消息要能直接给人看。**"""


class UnknownCall(CallError):
    """`call_id` / `parent_call_id` 指向一个不存在的 call。"""


class CallKind(str, Enum):
    """**唯一的三类原子 call。** 加第四类要改的是产品定义，不是这个枚举。"""

    TOOL = "tool_call"
    MODEL = "model_call"
    HUMAN = "human_call"

    @property
    def is_mutating(self) -> bool:
        """**只有 tool 可能改世界。**

        model 产出的只是意图，human 产出的只是判断——两者都不直接落地。
        "改世界必须经 tool"这条，是 `session.py` 里单点写入口的前提，
        在这里提前用类型说清，免得有人顺手让 model 直接写。
        """
        return self is CallKind.TOOL


#: 三类，不多不少。**顺序固定**，因为它进指纹。
CALL_KINDS: tuple[CallKind, ...] = (CallKind.TOOL, CallKind.MODEL, CallKind.HUMAN)

_PATH = re.compile(r"^[0-9]+(\.[0-9]+)*$")


def _canonical(value: Mapping[str, Any]) -> str:
    """参数的规范形式。**排序 + 紧凑分隔符**，于是同一份参数只有一个写法。"""
    return json.dumps(value, sort_keys=True, ensure_ascii=False, separators=(",", ":"))


def _digest(value: Mapping[str, Any]) -> str:
    return hashlib.sha256(_canonical(value).encode("utf-8")).hexdigest()[:32]


@dataclass(frozen=True, slots=True)
class Call:
    """**一个执行节点。** 原子、带父指针、带脚本出处。

    ## `parent_call_id` 是因果图的边

    没有它，嵌套的 call 只是一堆平铺的记录，"这个 tool 是被那个 model 触发
    的"就无从表达，`assay` 的归因在组合边界上直接断掉。所以它**不是可选
    装饰**：根节点的 `parent_call_id` 是 `None`，其余必须有。

    ## `path` 与 `call_id` 的关系

    `path` 是人在看的位置（`"0.1"` = 第一步里的第二步）；
    `call_id` 是它的全局身份（脚本 id + path）。两个都留着：只留 `call_id`
    的话，排序和展示都得反解析字符串。
    """

    kind: CallKind
    path: str
    """在脚本里的位置，`"0"`、`"0.1"`、`"0.1.2"`。**不含脚本 id。**"""
    composition_script_id: str
    """这个 call 属于哪份脚本（内容寻址，见 `composition.script_id`）。"""
    parent_call_id: str | None
    """父 call 的 `call_id`；根节点是 `None`。"""
    target: str = ""
    """对 tool 是路径/命令目标；对 model 是模型名；对 human 是 UI 动作名。"""
    arguments: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        if not self.composition_script_id.strip():
            raise CallError("call 必须属于某份 composition 脚本。")
        if _PATH.fullmatch(self.path) is None:
            raise CallError(f"path 必须是点分数字，收到 {self.path!r}。")
        if self.path and "." not in self.path and self.parent_call_id is not None:
            # 单段 path 表示脚本的顶层；它不该有父节点。
            raise CallError(
                f"顶层 call（path={self.path!r}）不该有 parent_call_id；"
                f"收到 {self.parent_call_id!r}。"
            )
        if "." in self.path and self.parent_call_id is None:
            raise CallError(
                f"嵌套 call（path={self.path!r}）必须带 parent_call_id——"
                "否则因果图在组合边界上断裂。"
            )

    @property
    def call_id(self) -> str:
        """**确定性身份**：脚本 id + 位置。同脚本同顺序 ⇒ 同 id。"""
        return f"{self.composition_script_id}#{self.path}"

    @property
    def depth(self) -> int:
        """嵌套层数。顶层是 0。"""
        return self.path.count(".")

    @property
    def fingerprint(self) -> str:
        """这个 call 的**内容**指纹。不比 `call_id`，比它。"""
        return _digest(
            {
                "kind": self.kind.value,
                "path": self.path,
                "script": self.composition_script_id,
                "parent": self.parent_call_id,
                "target": self.target,
                "arguments": dict(self.arguments),
            }
        )

    def to_json(self) -> dict[str, Any]:
        return {
            "call_id": self.call_id,
            "kind": self.kind.value,
            "path": self.path,
            "composition_script_id": self.composition_script_id,
            "parent_call_id": self.parent_call_id,
            "depth": self.depth,
            "target": self.target,
            "arguments": dict(self.arguments),
            "fingerprint": self.fingerprint,
        }


class CallTree:
    """**按注册顺序收 call，并校验父子关系。**

    ## 为什么要一棵树，而不是一个 list

    因为要回答的问题都是**关系**问题："这个 tool 是谁触发的"、"这条历史里
    模型一共做了几次判断"、"这一支下面有几个子 call"。平铺的 list 要回答这些，
    每次都得扫一遍并重建父子关系——而重建出来的关系**没法校验**（错了也看不出）。

    这里在**加入时**就校验：父必须已经存在。于是"孤儿 call"不可能被收进来，
    因果图的完整性是构造出来的，不是事后检查的。

    ## 这棵树不执行任何东西

    它只记账。真的去调工具、问模型、等人类，是 `session` / `interface` 的事
    ——这一层如果开始执行，就变成了第二个写入入口。
    """

    def __init__(self, *, composition_script_id: str) -> None:
        if not composition_script_id.strip():
            raise CallError("CallTree 必须属于某份脚本。")
        self._script = composition_script_id
        self._calls: dict[str, Call] = {}
        self._order: list[str] = []
        self._children: dict[str, list[str]] = {}

    @property
    def composition_script_id(self) -> str:
        return self._script

    def add(self, call: Call) -> Call:
        """收一个 call。**父不存在就拒，重复 id 也拒。**"""
        if call.composition_script_id != self._script:
            raise CallError(
                f"这个 call 属于脚本 {call.composition_script_id!r}，"
                f"而树是 {self._script!r} 的。"
            )
        if call.call_id in self._calls:
            raise CallError(
                f"call_id 重复：{call.call_id!r}。同一份脚本里位置必须唯一。"
            )
        if call.parent_call_id is not None and call.parent_call_id not in self._calls:
            raise UnknownCall(
                f"{call.call_id!r} 的父 {call.parent_call_id!r} 还没注册；"
                "先收父再收子，否则父指针指向空气。"
            )
        self._calls[call.call_id] = call
        self._order.append(call.call_id)
        if call.parent_call_id is not None:
            self._children.setdefault(call.parent_call_id, []).append(call.call_id)
        return call

    def get(self, call_id: str) -> Call:
        found = self._calls.get(call_id)
        if found is None:
            raise UnknownCall(f"没有 call {call_id!r}。")
        return found

    def calls(self) -> tuple[Call, ...]:
        """按**注册顺序**。这就是执行顺序，不另存一份。"""
        return tuple(self._calls[call_id] for call_id in self._order)

    def roots(self) -> tuple[Call, ...]:
        return tuple(call for call in self.calls() if call.parent_call_id is None)

    def children(self, call_id: str) -> tuple[Call, ...]:
        return tuple(self._calls[item] for item in self._children.get(call_id, ()))

    def descendants(self, call_id: str) -> tuple[Call, ...]:
        """这个 call 下面**所有**后代，深度优先。归因要在这里面找。"""
        out: list[Call] = []
        stack = list(reversed(self._children.get(call_id, ())))
        while stack:
            current = stack.pop()
            out.append(self._calls[current])
            stack.extend(reversed(self._children.get(current, ())))
        return tuple(out)

    def of_kind(self, kind: CallKind) -> tuple[Call, ...]:
        return tuple(call for call in self.calls() if call.kind is kind)

    def to_json(self) -> dict[str, Any]:
        return {
            "composition_script_id": self._script,
            "count": len(self._order),
            "calls": [call.to_json() for call in self.calls()],
        }
