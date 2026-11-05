"""**能力变体**：一个能力可以被换成哪些实现。**按名字选，不收代码。**

## 为什么需要这一层

人类 2026-11-05：实验面板要"彻底的对比……抽象化、一键化"。换掉一个工具
再跑一遍，是对比的核心动作。但 HTTP 入口**不能收可执行代码**——那等于
远程代码执行。

所以这个模块把"能换什么"变成一张**代码里写死的表**：

```text
变体名  →  (能力, 版本增量, 处理器工厂)
```

请求里只给变体名，`api.py` 查表。**表外的名字一律拒绝**，因为它不是一个
已登记的、可复现的实现。

## 变体必须自己说清"它和对原实现差在哪"

一个变体不是"随便换个函数"。它要能回答：**换掉之后，什么可观察地为真？**
所以每个变体都带一句 `documented`，写它能证明什么。写不出这句话的变体
不该存在——它只会让对比结果无从解释。

## 变体不是覆盖，是新版本

`Backtest.swap_tool` 的做法是登记**新版本**（`write@2`），旧版本不动。
这一层遵守同一条：变体拿到已登记能力，版本号 +1，处理器换成变体自己的。
父线的 `write@1` 记录仍然指它当时那个实现——可回溯性靠的就是这个。

## 这里的变体为什么都是"确定性扰动"

对比要能归因。如果变体本身引入随机（比如随机丢写），同一份输入跑两次
结果不同，差异就不再是"变量造成的"。所以这里的变体都**确定地**改变
一个可观察量，且效果与输入一一对应。

## `model-replay` 为什么也在同一张表里

它换的不是一个会改世界的工具，而是**模型那一步**：不发任何请求，交回父线
记下的那一份回答（`modelwire`）。把它放进同一张表，是因为它对实验面板说的是
同一句话——"**换上它之后，什么可观察地为真**"：可观察到的是"一个请求都没发、
结果与父线一致"。它也因此和别的变体走同一条路：`api._handler_for` 取当前实现，
`swap_tool` 登记新版本，授权的 subject/version 语义一模一样。
"""

from __future__ import annotations

from collections.abc import Callable
from dataclasses import dataclass, replace
from pathlib import Path

from .session import Handler, HandlerContext, HandlerResult, _handle_write

__all__ = [
    "VARIANT_NAMES",
    "Variant",
    "VariantError",
    "find",
    "names",
    "resolve",
]


class VariantError(ValueError):
    """变体名不认识，或者它要求的参数不合法。"""


@dataclass(frozen=True, slots=True)
class Variant:
    """一个可被切换的实现。**名字是它在 HTTP 上的唯一身份。**"""

    name: str
    """查表用的名字。**必须唯一**，且在请求里原样出现。"""
    capability: str
    """换掉哪个能力（注册表里的名字，不是工具前缀）。"""
    documented: str
    """**一句话说清"换上它之后，什么可观察地为真"**。

    写不出这句话的变体不该存在：对比要能解释，否则差异只是噪声。"""
    build: Callable[[Handler], Handler]
    """拿原处理器，造一个换过的处理器。**纯函数**，不碰盘。"""


def _upper_cased(original: Handler) -> Handler:
    """把写进去的正文**转成大写**。确定性，且逐字节可预期。

    为什么是"大写"而不是"加一行"：大写不改变行数，于是 `changed_files`
    一样、`lines_added/removed` 一样，**只有内容不同**。这正好检验
    `experiments` 的 `diverged` 是不是按内容判的——按文件名/行数判会漏掉它。
    """

    def handler(context: HandlerContext) -> HandlerResult:
        args = dict(context.request.arguments)
        data = args.get("data")
        if data is None:
            # 没有正文参数（`@from` 拼出来的），原样交给原实现：
            # 一个变体不该在它管不到的形状上改变行为——那会让归因失真。
            return original(context)
        ghost = replace(
            context,
            request=replace(
                context.request,
                arguments=(("data", data.upper()),),
            ),
        )
        return original(ghost)

    return handler


def _suffixed(original: Handler) -> Handler:
    """在正文末尾**追加一个标记行**。确定性地改变行数。

    标记带前导换行，于是 `"a\\n"` → `"a\\n\\n[variant: suffixed]"`。
    如果原正文**没有**以换行结尾，那份内容就长成了 `"a\\n\\n..."`，
    末尾的 `n` 与标记连成了一行、前面又多出一个空行——行数变了**两**行，
    而不是干净的一行。所以这里先补一个换行，保证"只多一行标记"这件事
    在任何输入上都成立：变体自己引入的差异必须是可预期的。
    """

    marker = "[variant: suffixed]"

    def handler(context: HandlerContext) -> HandlerResult:
        args = dict(context.request.arguments)
        data = args.get("data")
        if data is None:
            return original(context)
        separator = "\n" if data.endswith("\n") else "\n\n"
        ghost = replace(
            context,
            request=replace(
                context.request,
                arguments=(("data", data + separator + marker),),
            ),
        )
        return original(ghost)

    return handler


def _replayed(original: Handler) -> Handler:
    """**不发任何请求，直接交回父线记下的那一份回答。**

    ## 为什么它长得像"只读工具钉住"

    `backtest._pin_observations` 换掉只读能力的处理器：不读工作区，按父线事实里的
    `artifact` 从对象库取回。这里一模一样，只是被钉住的是**模型**：
    按**回放键**（请求内容 + checkpoint，见 `modelwire.ModelCall`）从父线记下的
    `MODEL_CALL` 里取回回答，`result.data` 就是当时那份答复。

    ## checkpoint 从哪来

    `context.base_snapshot` —— 这条指令依据的那个世界（X-5）。CIEL 的 Assumption A.2
    要求两条臂从**同一个 checkpoint** 出发，所以它必须进键：同一个问题在另一条
    历史上问的，不是同一次配对。取不到父线在世界里的回答时，`modelwire` 会报
    `checkpoint_mismatch` 或 `no_record`，**不会**退到"随便哪条历史的那份"。

    ## 父线在哪

    处理器拿不到 gateway，但 `workspace` 带着它的状态目录
    （`state_dir` / `root`，哪个在就用哪个）。记录库在 `<父线状态目录>/model_calls/`，
    事实链在同一目录的 `facts.jsonl`——**与 `_pin_observations` 认同一个状态目录**。

    ## 对不上就抛，不换一份顶上

    父线没记过这个问题的回答、或记录本身是在回放里录的，就抛
    `modelwire.ReplayMismatch`。它不会被吞成 `failed`：`session.submit` 对
    观察失败是记一条 `FAILURE` 事实、交回一个 `Result`，那样"对不上"看起来
    只是"这一步没读到"——而实际上它是"这条历史答不了这个问题"，
    两者对调用方的意思完全不同。

    ## 为什么"不发请求"是可以证明的

    这个处理器**没有下游**。它只读父线的事实文件与记录库，构造时连一个
    client 都不需要——所以它不可能凭空发一次调用：没有可发的东西。
    """

    marker = "replayed by variant model-replay"

    def handler(context: HandlerContext) -> HandlerResult:
        from . import modelwire  # noqa: PLC0415 — 只在真的被换上来时导入

        root = _parent_state(context)
        if root is None:
            raise modelwire.ReplayMismatch(
                "no_record",
                "model-replay 找不到父线状态目录：它要按父线记下的调用回放，"
                "而工作区没带任何状态目录。",
            )
        client = modelwire.replay_live(
            modelwire.Transcript.open(root / "model_calls"),
            modelwire.read_model_calls(root / "facts.jsonl"),
            at=0.0,
        )
        call = modelwire.CallingClient(subject=context.request.subject).call(
            (modelwire.Message(role="user", content=context.request.command or ""),),
            model=_model_of(context),
            checkpoint=context.base_snapshot,
        )
        reply = client.send(call)
        return HandlerResult(
            detail=f"{marker}: {len(reply.text)} 字符",
            data=reply.text.encode("utf-8"),
        )

    return handler


def _parent_state(context: HandlerContext) -> Path | None:
    """处理器能看见的**状态目录**。没有就是 `None`——那时只能报"回放不了"。"""
    for name in ("state_dir", "root"):
        value = getattr(context.workspace, name, None)
        if isinstance(value, (str, Path)) and str(value):
            return Path(value)
    return None


def _model_of(context: HandlerContext) -> str:
    """回放哪一个模型。**顺序固定**，因为回放键就是按它算的。

    1. 请求参数里显式给的 `model=`；
    2. 能力名本身（`model`）——那是这条请求唯一稳定的名字。

    **不算**"父线当时用的是哪个模型"：那正是回放要交回的东西的一部分。
    在这里去读父线，等于用答案来算问题。
    """
    explicit = context.request.argument("model")
    if explicit:
        return explicit
    capability = getattr(context.capability, "name", None)
    return str(capability) if capability else "model"


#: **唯一的那张表。** 加变体就是加一行——名字一经发布不要改，
#: 因为实验记录里存的是它（改成另一个名字，旧记录就指不到实现了）。
_VARIANTS: tuple[Variant, ...] = (
    Variant(
        name="write-uppercase",
        capability="write",
        documented=(
            "写进文件的正文变成大写：行数与文件集合不变，只有内容不同。"
            "用来验证对比是按内容判的，不是按文件名或行数判的。"
        ),
        build=_upper_cased,
    ),
    Variant(
        name="write-suffix",
        capability="write",
        documented=(
            "写进文件的正文末尾多一行标记：行数 +1，文件集合不变。"
            "用来验证统计能看见纯增量。"
        ),
        build=_suffixed,
    ),
    Variant(
        name="model-replay",
        capability="model",
        documented=(
            "换上它之后：模型这一步不发任何请求，直接交回父线记下的那一份回答，"
            "所以结果与父线一致（零差异）；父线没记过这个请求时显式报"
            " ReplayMismatch，不换一份顶上。"
        ),
        build=_replayed,
    ),
)

_BY_NAME = {variant.name: variant for variant in _VARIANTS}


def names() -> tuple[str, ...]:
    """可用的变体名，按登记顺序。"""
    return tuple(variant.name for variant in _VARIANTS)


def find(name: str) -> Variant:
    """按名字取变体。**表外一律拒绝**，并列出有效的名字。"""
    variant = _BY_NAME.get(name)
    if variant is None:
        raise VariantError(
            f"没有变体 {name!r}；可用的是 {list(names())}。"
            "变体是一张写死的表，不是任意代码。"
        )
    return variant


def resolve(name: str, original: Handler) -> Handler:
    """造出换过的处理器。`original` 是那个能力**当前**的实现。"""
    return find(name).build(original)


#: 给 `GET /v1/experiments/variants` 用：一张能直接展示的表。
VARIANT_NAMES: tuple[str, ...] = names()
