"""**组合层：call 怎么衔接 call。** 这是一门很小的形式语言，不是语法糖。

人类 2026-11-05 的判断：

> **"组合复杂度是真正的核心问题。"** …… 你需要的是**组合层的形式语言**。

## 为什么要单独立一门语言，而不是"用 Python 写流程"

因为**注册的东西必须能被审计、被版本化、被回测时原样重放**。
一段任意 Python 代码做不到这三件事：它不能被内容寻址成一份稳定脚本，
也不能保证"这次跑的和上次跑的是同一个流程"。

所以这里的脚本是**数据**，不是代码。请求里能出现的是**名字**，不是函数
——与 `variants.py` 同一条纪律：HTTP 入口收代码就是远程代码执行。

## 第一阶段的最小语义集（人类明确划定）

```text
顺序   ✓  steps 按数组顺序
条件   ✓  guard：上一步的结果决定这一步跑不跑
单层嵌套 ✓  一个组合里可以再放一层组合，但那一层里不能再放
循环   ✗  第二阶段
并行   ✗  第二阶段
```

**为什么先砍掉循环和并行**：它们是"组合爆炸"的两个引擎（人类原话：
"如果组合语法不限制嵌套深度和终止条件，注册出来的就是任意图，回测时因果
追踪会失控"）。顺序 + 条件 + 单层嵌套已经足够表达 MVP 里的真实工作，
而它们**没有**失控风险：树的形状由脚本唯一决定。

**被砍掉的东西要明着拒。** 所以 `loop` / `parallel` 不是"悄悄不支持"，
而是解析时给一条指名道姓的错（见 `_phase_two`）：静默忽略会让一份"看起来
注册成功了"的脚本在回测时表现成另一件事。

## 条件为什么是**数据**，而且**不下沉到树结构里**

两个都要紧：

1. **条件是一张写死的表**（`Guard`），不是一个 lambda。理由同上：脚本要能
   被内容寻址、被另一个进程解析。
2. **条件不改变树的形状**。展开时**所有** step 都进树，`guard` 作为 call 的
   字段留着；跑不跑是**执行结果**，不是"这个节点不存在"。

第 2 条是这一层最容易被做错的地方，值得说清：如果条件为假就不建节点，
那么"条件没成立"和"流程里本来没这一步"会得到**同一个树**，于是回测对比时
分不清是**条件判错了**还是**流程改了**——而这恰恰是归因要回答的两个不同问题。
所以树是**计划**，不是结果。
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass, field
from enum import Enum
from typing import Any, Mapping

from .calls import Call, CallError, CallKind, CallTree

__all__ = [
    "Composition",
    "CompositionError",
    "Guard",
    "MAX_NESTING",
    "Outcome",
    "Step",
    "expand",
    "parse",
    "script_id",
]

#: **最大嵌套层数。** 顶层算第 0 层，所以 1 = "允许再套一层"。
#: 这不是随手定的数：它正是人类划的"单层嵌套"。
MAX_NESTING = 1

#: 第二阶段的两种衔接类型。**它们不是"还没实现"，是"现在注册不了"**——
#: 写进这里是为了让错误消息能指认它们，而不是让它们悄悄通过。
_DEFERRED = ("loop", "parallel")


class CompositionError(ValueError):
    """脚本不合法。**消息要能直接给人看，并说清是哪一条规则。**"""


class Guard(str, Enum):
    """**这一步在什么情况下跑。** 只有这几个值，没有一个能执行任意代码。

    ## 为什么是"相对于上一步"，而不是任意表达式

    任意表达式需要一个求值器，而求值器一旦存在，"脚本 = 数据"就不成立了。
    这里的问题都很小："上一步成功了才继续"、"上一步改了东西才验证"。
    把能问的问题限制在这几个上，脚本就永远是数据。
    """

    ALWAYS = "always"
    """无条件跑。省略 guard 时就是这个。"""

    ON_SUCCESS = "on_success"
    """上一步成功才跑。"""

    ON_REFUSAL = "on_refusal"
    """上一步**被拒**才跑。补偿/告警分支用它。"""

    ON_CHANGE = "on_change"
    """上一步**改了世界**才跑。验证步骤用它——没改就没什么可验的。"""

    ON_NO_CHANGE = "on_no_change"
    """上一步**没改世界**才跑。用来抓"干了半天什么都没发生"。"""


class Outcome(str, Enum):
    """一步跑完之后，**可观察**的四种结果。`Guard` 就对着它判。"""

    SUCCEEDED = "succeeded"
    REFUSED = "refused"
    CHANGED = "changed"
    """成功**且**改了世界。"""
    UNCHANGED = "unchanged"
    """成功**但**没改世界（只读，或写入内容与原来相同）。"""

    def matches(self, guard: Guard) -> bool:
        """`guard` 在**这一步**之后还成不成立。

        注意语义：`ON_SUCCESS` 同时接受 `CHANGED` 与 `UNCHANGED`——两者都是
        成功。写成"只认 SUCCEEDED"会让"成功的只读步骤之后接验证"永远不跑，
        而那种写法在真实工作里很常见。
        """
        if guard is Guard.ALWAYS:
            return True
        if guard is Guard.ON_SUCCESS:
            return self in (Outcome.SUCCEEDED, Outcome.CHANGED, Outcome.UNCHANGED)
        if guard is Guard.ON_REFUSAL:
            return self is Outcome.REFUSED
        if guard is Guard.ON_CHANGE:
            return self is Outcome.CHANGED
        return self is Outcome.UNCHANGED


@dataclass(frozen=True, slots=True)
class Step:
    """**一个原子 call 的声明。** 展开成一个 `calls.Call`。"""

    call: CallKind
    target: str = ""
    arguments: Mapping[str, Any] = field(default_factory=dict)
    guard: Guard = Guard.ALWAYS

    def __post_init__(self) -> None:
        if not isinstance(self.call, CallKind):
            raise CompositionError(
                f"step.call 必须是 {[k.value for k in CallKind]} 之一，"
                f"收到 {self.call!r}。"
            )
        if not isinstance(self.guard, Guard):
            raise CompositionError(f"guard 必须是 Guard 之一，收到 {self.guard!r}。")

    def to_json(self) -> dict[str, Any]:
        return {
            "call": self.call.value,
            "target": self.target,
            "arguments": dict(self.arguments),
            "guard": self.guard.value,
        }


@dataclass(frozen=True, slots=True)
class Composition:
    """**一份可注册、可版本化、可复用的组合脚本。**

    `script_id` 是**内容**的摘要，不是名字的摘要：改一个字符就是另一份脚本。
    这是"注册粒度"那个问题的答案——注册的是**脚本**，不是每次 task 内联展开
    的一段流程。内联展开的好处是灵活，坏处是**没法审计**："这次跑的到底是
    哪个流程"只能靠人回忆。内容寻址把这个问题变成一次哈希比较。

    `steps` 里的元素只能是 `Step`，**不能**是 `Composition`。要嵌套就显式用
    `Nested`——这样"这里嵌了一层"在读脚本时是显式的，不需要数类名。
    """

    name: str
    steps: tuple[Step | Nested, ...]

    def __post_init__(self) -> None:
        if not self.name.strip():
            raise CompositionError("组合脚本必须有名字。")
        if not self.steps:
            raise CompositionError(
                f"组合 {self.name!r} 没有任何 step。空脚本会被展开成 0 个 call，"
                "然后看起来像「什么都没发生」——不如直接拒。"
            )
        if len(self.name) > 120:
            raise CompositionError("组合脚本名不能超过 120 个字符。")

    @property
    def script_id(self) -> str:
        return script_id(self)

    def calls(self) -> tuple[CallKind, ...]:
        """这份脚本会用到哪几类原子 call。**注册面自检用。**"""
        seen: list[CallKind] = []
        for item in self.steps:
            found = (
                (item.call,) if isinstance(item, Step) else item.composition.calls()
            )
            for kind in found:
                if kind not in seen:
                    seen.append(kind)
        return tuple(seen)

    def to_json(self) -> dict[str, Any]:
        return {
            "name": self.name,
            "steps": [item.to_json() for item in self.steps],
        }


@dataclass(frozen=True, slots=True)
class Nested:
    """**一层嵌套。** 里面那份组合不能再含 `Nested`（`MAX_NESTING = 1`）。

    为什么用一层而不是任意深：人类原话——"嵌套可以多层……如果组合语法不
    限制嵌套深度和终止条件，注册出来的就是任意图，回测时因果追踪会失控"。
    一层足够表达"一个子流程"，而且树的形状仍然能被一眼看懂。
    """

    composition: Composition
    guard: Guard = Guard.ALWAYS

    def __post_init__(self) -> None:
        if not isinstance(self.composition, Composition):
            raise CompositionError("Nested.composition 必须是 Composition。")
        deep = [item for item in self.composition.steps if isinstance(item, Nested)]
        if deep:
            raise CompositionError(
                f"组合 {self.composition.name!r} 里还有嵌套：只允许一层"
                f"（MAX_NESTING={MAX_NESTING}）。任意深嵌套会让因果图失控——"
                "要更深请先改产品定义。"
            )

    def calls(self) -> tuple[CallKind, ...]:
        return self.composition.calls()

    def to_json(self) -> dict[str, Any]:
        return {
            "compose": self.composition.to_json(),
            "guard": self.guard.value,
        }


def _canonical(composition: Composition) -> str:
    return json.dumps(
        composition.to_json(), sort_keys=True, ensure_ascii=False, separators=(",", ":")
    )


def script_id(composition: Composition) -> str:
    """**内容寻址**：同一份脚本永远得到同一个 id；改一个字符就换 id。"""
    return hashlib.sha256(_canonical(composition).encode("utf-8")).hexdigest()[:16]


def _phase_two(kind: str, where: str) -> CompositionError:
    return CompositionError(
        f"{where} 用了 {kind!r}：它属于第二阶段，现在**注册不了**。"
        "第一阶段只支持 顺序 + 条件 + 单层嵌套。"
        "（不是悄悄忽略——一份看起来注册成功的脚本在回测时表现成另一件事，"
        "比直接报错坏得多。）"
    )


def parse(raw: Mapping[str, Any], *, where: str = "script") -> Composition:
    """把一份 JSON 脚本解析成 `Composition`。**这是注册面的入口。**

    ## 为什么先 `json.loads` 再校验，而不是直接收 Python 对象

    因为这个入口的两端在**不同进程**：面板/CLI 写 JSON，内核读 JSON。
    中间经过磁盘，Python 对象活不过去。收 JSON 也让"脚本是数据"这件事
    在类型上成立。

    ## 未知字段怎么办

    **拒**。多一个没被理解的字段被悄悄丢掉，等于让调用方以为它生效了。
    """
    if not isinstance(raw, Mapping):
        raise CompositionError(f"{where} 必须是对象，收到 {type(raw).__name__}。")
    allowed = {"name", "steps"}
    extra = set(raw) - allowed
    if extra:
        raise CompositionError(
            f"{where} 有未知字段 {sorted(extra)}；只认 {sorted(allowed)}。"
            "未知字段被悄悄忽略，会让人以为它生效了。"
        )
    name = raw.get("name")
    if not isinstance(name, str) or not name.strip():
        raise CompositionError(f"{where}.name 必须是非空字符串。")
    raw_steps = raw.get("steps")
    if not isinstance(raw_steps, list):
        raise CompositionError(f"{where}.steps 必须是数组。")
    if not raw_steps:
        raise CompositionError(f"{where}.steps 不能为空。")
    return Composition(
        name=name,
        steps=tuple(
            _parse_step(item, where=f"{where}.steps[{index}]")
            for index, item in enumerate(raw_steps)
        ),
    )


def _parse_step(raw: Any, *, where: str) -> Step | Nested:
    if not isinstance(raw, Mapping):
        raise CompositionError(f"{where} 必须是对象。")

    # 第二阶段的衔接类型：**指名道姓地拒**，不是"读不懂"。
    for deferred in _DEFERRED:
        if deferred in raw:
            raise _phase_two(deferred, where)

    if "compose" in raw:
        allowed = {"compose", "guard"}
        extra = set(raw) - allowed
        if extra:
            raise CompositionError(f"{where} 有未知字段 {sorted(extra)}。")
        return Nested(
            composition=parse(raw["compose"], where=f"{where}.compose"),
            guard=_guard(raw.get("guard"), where=f"{where}.guard"),
        )

    if "call" not in raw:
        raise CompositionError(
            f"{where} 既没有 'call' 也没有 'compose'：每一步必须是原子 call "
            "或者一份嵌套组合。"
        )
    allowed = {"call", "target", "arguments", "guard"}
    extra = set(raw) - allowed
    if extra:
        raise CompositionError(f"{where} 有未知字段 {sorted(extra)}。")
    kind = raw["call"]
    if not isinstance(kind, str):
        raise CompositionError(f"{where}.call 必须是字符串（call 的 kind 名）。")
    if kind in _DEFERRED:
        raise _phase_two(kind, where)
    try:
        call = CallKind(kind)
    except ValueError as exc:
        raise CompositionError(
            f"{where}.call 只能是 {[k.value for k in CallKind]} 之一，收到 {kind!r}。"
            "**原子 call 只有三类，不多不少。**"
        ) from exc
    target = raw.get("target", "")
    if not isinstance(target, str):
        raise CompositionError(f"{where}.target 必须是字符串。")
    arguments = raw.get("arguments") or {}
    if not isinstance(arguments, Mapping):
        raise CompositionError(f"{where}.arguments 必须是对象。")
    return Step(
        call=call,
        target=target,
        arguments={str(k): v for k, v in arguments.items()},
        guard=_guard(raw.get("guard"), where=f"{where}.guard"),
    )


def _guard(value: Any, *, where: str) -> Guard:
    if value is None:
        return Guard.ALWAYS
    if isinstance(value, Guard):
        return value
    if not isinstance(value, str):
        raise CompositionError(f"{where} 必须是字符串。")
    try:
        return Guard(value)
    except ValueError as exc:
        raise CompositionError(
            f"{where} 只能是 {[g.value for g in Guard]} 之一，收到 {value!r}。"
        ) from exc


def expand(composition: Composition) -> CallTree:
    """把脚本展开成**一棵 call 树**。纯函数，不执行任何东西。

    ## 路径怎么分配

    顶层第 i 步 → `path = str(i)`；嵌套里的第 j 步 → `str(i) + "." + str(j)`。
    于是 path 既**定序**（字典序 = 深度优先顺序）又**表层级**。

    ## 嵌套的父节点是谁——这是组合语法里唯一必须自己定义的语义

    人类 2026-11-05 原话：

    > **"`model_call` 内部如果触发 `tool_call`，那个 tool call 是子节点还是
    > 兄弟节点？取决于组合语法怎么定义衔接。"**

    这里定的规则只有一条，而且它就是"衔接"这个词的字面意思：

    ```text
    一份嵌套组合，由**它前面最近的那个原子 call** 触发。
    那一层里的每个 call 都是那个触发者的子节点。
    ```

    于是 `model_call` 后面跟一份含两个 `tool_call` 的子组合，展开成
    "两个 tool 都是那个 model 的子节点"——正是"模型触发了这两步"。

    **为什么不是"嵌套里的 call 自成一个根"**：那样父指针是空的，因果链
    在最需要它的地方（组合边界）断掉，`assay` 的归因就穿不过去。这正是
    人类要求 `parent_call_id` 契约的理由。

    **为什么第一步不能嵌套**：没有"前面最近的 call"，也就没有触发者。
    这时硬造一个容器节点等于偷偷引入第四种 call（人类明说只有三类），
    所以**直接拒**，让作者把这一步展开成平铺的 call——那是一句诚实的
    改写，而不是让语义含糊。
    """
    tree = CallTree(composition_script_id=composition.script_id)
    previous: Call | None = None
    for index, item in enumerate(composition.steps):
        path = str(index)
        if isinstance(item, Step):
            previous = tree.add(
                _call(item, path=path, parent=None, script=composition.script_id)
            )
            continue
        if previous is None:
            raise CompositionError(
                f"组合 {composition.name!r} 的第 {index} 步是嵌套，但它前面"
                "没有任何原子 call，于是没有触发者。嵌套表达的是「谁触发了谁」，"
                "第一步就嵌套等于把一张子图挂空。请把这一层展开成平铺的 call。"
            )
        _expand_into(
            tree,
            item.composition,
            prefix=path,
            parent=previous.call_id,
            script=composition.script_id,
        )
    return tree


def _expand_into(
    tree: CallTree, composition: Composition, *, prefix: str, parent: str, script: str
) -> None:
    """把嵌套的那一份组合平铺进**父脚本的树**里。

    **子 call 的 `composition_script_id` 是父脚本的 id，不是子脚本的。**
    这一点故意的：`call_id` 必须在**整棵树**里唯一，而同一份子脚本可以被
    同一个父脚本在两个位置引用，那时用子脚本 id 会让两处的 `call_id` 撞车。
    子脚本的身份不丢——父 call 的路径 + 子脚本自己的 `script_id` 都在，
    `Nested.composition.script_id` 随时可以取回来。
    """
    for index, item in enumerate(composition.steps):
        path = f"{prefix}.{index}"
        if not isinstance(item, Step):  # pragma: no cover — `Nested` 已在校验里拒掉
            raise CompositionError(
                f"嵌套里不能再嵌套（path={path}）。MAX_NESTING={MAX_NESTING}。"
            )
        tree.add(_call(item, path=path, parent=parent, script=script))


def _call(step: Step, *, path: str, parent: str | None, script: str) -> Call:
    return Call(
        kind=step.call,
        path=path,
        composition_script_id=script,
        parent_call_id=parent,
        target=step.target,
        arguments=dict(step.arguments),
    )
