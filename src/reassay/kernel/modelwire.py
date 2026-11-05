"""模型后端的 **wire 记录 / 回放 seam**：把模型当时说的话存下来，重跑时原样交回去。

## 为什么需要它（[04-design](../../docs/04-design.md) §4 七件事的 ④，§9 路线图第 3 项）

实验机的第 ④ 件事是**重放**：

> 把模型当时的原始回复存下来，重跑时直接回放，**不再花推理费**，与推理确定性无关。

它与 ⑤ 重算（真的用新策略重新推理）是两条分支：重算要 provider、要密钥、要花钱，
而重放**只需要"当时那一份"**。所以这一步先做重放：不接任何 provider，只把
"模型调用"变成一条**可存档、可寻址、可回放、对不上就喊**的记录。

## 为什么是"记录"而不是"请求函数"

vcrpy 的手法是把 HTTP 交互录下来，之后按**规范化后的请求**回放。这里抄它的两条
纪律，不抄它的 HTTP：[research/time-travel-primitives](../../docs/research/time-travel-primitives.md) §1

1. **存原始字节，不存解析后的对象。** `raw` 是 response 的原始 wire JSON，
   `text` 只是从里面解析出来的那一段。tool_call 的格式会随 API 版本漂移，
   解析器可以换，**原件不能换**。
2. **键 = 可哈希的规范化请求。** 同一组消息、同一个模型，无论 `parameters` 的
   键是怎么排的，指纹必须相同；反过来，消息或模型换了，指纹必须不同。

## 先谈记账语义，再谈存储

`ModelCall` 回答"这一次调用是什么"，`ModelExchange` 回答"这一次调用**换了什么回来**"，
`RecordReplayClient` 把"谁在调用"变成一条"请求指纹 → 记录"的路径。三者的关系：

```text
messages + model + parameters ──fingerprint──▶ ModelExchange（存档的那一次）
                                                     │  命中
                                                     ▼
CallingClient.ask ──send──▶ RecordReplayClient ──▶ ModelReply（没有任何网络）
                                                     │ 没命中 / 对不上
                                                     ▼
                                               ReplayMismatch（显式告警）
```

## 与 `Mode.REPLAY` 的同一条纪律

`backtest._pin_observations` 的做法是：**按父线事实里那次 `OBSERVATION` 的 `artifact`，
从对象库取回那份字节，不读工作区**。这里一模一样：

| 那边（`backtest._pin_observations`） | 这边（`modelwire`） |
|---|---|
| `read` 的输出 = 外部输入 | 模型的回复 = 外部输入 |
| 事实 `OBSERVATION.artifact`（blob id） | 事实 `MODEL_CALL.wire`（记录 blob id） |
| replay 换掉处理器，按 blob 取回 | replay 换掉 client，按 blob 取回 |
| 取不到 → `NotReproducible` | 取不到 → `ReplayMismatch("no_record")` |
| 对不上 → `ReplayDivergence` | 对不上 → `ReplayMismatch("request_mismatch")` |

**replay 模式下不许重新取。** 一个回放 client 拿到的请求若对不上任何记录，
它**不会**调下游、**不会**换一条"差不多的"顶上——它抛错（见 `RecordReplayClient.send`）。
宁可说"对不上"，不要给一个看起来干净的假结果
（[00-product](../../docs/00-product.md) §4 价值第 2 项）。

## 它为什么正好是 CIEL 配对记录的一半

人类 2026-11-05 把架构钉在 **CIEL 的 checkpointed paired intervention**
（[00-product](../../docs/00-product.md) §0）。CIEL 的 Assumption A.2 有两条：

1. **state-sufficient**：配对的两条臂必须从**同一个恢复的上下文**出发。
   所以回放键里带 `checkpoint`（内容寻址的 `snapshot_id`，即 χ_t）——
   同一个问题在两条不同历史上是**两个不同的键**，不会撞在一起。
2. **工作流指派与 checkpoint 之后的随机性独立**：回放**不发请求、不重新采样**，
   交回的就是父线那一份字节。这正是 replay 比 explore "干净"的地方：
   explore 再问一次模型，答案里就掺进了 checkpoint 之后的新随机性，
   两个臂的差就不再只是"工作流"的差。

`Pairing` / `pairings()` / `export_pairings()` 把四个字段
（`checkpoint` / `factual` / `intervention` / 同源判据）显式留出来，
接 `Γ̃^pair` 时不用再改格式。

## 这里**没有**做的

- **没有 provider**。这个模块不 import `urllib` / `socket` / `requests` / 任何 SDK，
  也不知道 base URL、密钥、重试长什么样。真实调用是 `RecordReplayClient.downstream`
  的事，而那一个由**人类**选（04 §9 预检 Q4）。
- **没有重算**。这里每一次 `send` 要么交给注入的 `downstream`（录制），
  要么从对象库取回字节（回放）；不存在"让模型重新想一遍"的路径。
- **没有效应估计**。`Pairing` 只给原料与判据，不给"哪条更好"——
  那是 CIEL 里**学**出来的那一步，不在这里。
- **没有"尽力匹配"**。没有模糊匹配、没有截断消息、没有温度容忍。
  `ReplayMismatch` 报的是**哪个字段**对不上，以及为什么。
"""

from __future__ import annotations

import hashlib
import json
from collections.abc import Mapping, Sequence
from dataclasses import dataclass, field
from pathlib import Path
from typing import Protocol, runtime_checkable

from .facts import FactKind, FactLog
from .objects import Blob, ObjectStore, UnknownObject, git_blob_id
from .session import Source, _payload

__all__ = [
    "CONTRACT",
    "CallingClient",
    "Message",
    "ModelCall",
    "ModelClient",
    "ModelExchange",
    "ModelReply",
    "Pairing",
    "RecordReplayClient",
    "ReplayMismatch",
    "Transcript",
    "call_key",
    "default_transcript",
    "export_pairings",
    "fact_payload",
    "find_for_call",
    "pairings",
    "parameters_of",
    "read_model_calls",
    "replay_live",
    "replay_recorded",
    "request_fingerprint",
]

#: 记录线上形态的契约版本。**加字段要升它**——旧记录照样能读，`from_json` 宽容；
#: 但"一个版本里字段什么意思"不能变。
#:
#: **v2（2026-11-05）**：`snapshot` 改名为 `checkpoint`，并**进入回放键**
#: （CIEL 的 state-sufficient，见 `ModelCall`）；顶层多了 `request_fingerprint`。
#: v1 的记录仍能被 `from_json` 读，按 `snapshot` 回填 checkpoint。
CONTRACT = 2


class ReplayMismatch(Exception):
    """**回放对不上**：请求与它命中的记录不是同一件事。

    这不是"记录过期了"或"再试一次就好"——它说的是三件具体的事之一：

    - **没有记录**（`no_record`）：回放库里根本没有回答这个请求的那一份
      （没录过，或记录库被裁了）。**不许调下游补一条**。
    - **同一个请求、另一个 checkpoint**（`checkpoint_mismatch`）：这个问题在别的
      历史上答过，但这条历史没有。CIEL 的配对要求**两条臂从同一个 checkpoint
      出发**（state-sufficient，[00-product](../../docs/00-product.md) §0）；
      沿用另一条历史上的回答，配对的独立性就没了。它与 `no_record` 分开报，
      因为"这个请求从没出现过"和"出现过、但不是在这个世界上"是两件不同的事。
    - **请求变了**（`request_mismatch`）：消息、模型或参数与记录不同。
      这种差异在 replay 里**不被允许**：它意味着这次重跑问的不是同一个问题，
      而任何基于它的"复现"都不可信。
    - **记录不听回放**（`mode_mismatch`）：回放一个当初就是在回放里录出来的
      record。那不是一次真实调用，回放它只是在**复述祖先**——环在这里必须断掉。

    与 `backtest.NotReproducible` 同一精神，与 `session.ReplayDivergence` 同一
    手法：**停下来，说清楚，不要给一个看起来干净的假结果。** 消息里带
    `reason`（机器可读）与 `detail`（人可读），日志与前端直接显示 `detail`。
    """

    def __init__(self, reason: str, detail: str) -> None:
        super().__init__(f"{reason}: {detail}")
        self.reason = reason
        self.detail = detail


# ------------------------------------------------------------------ 请求


@dataclass(frozen=True, slots=True)
class Message:
    """一条**原始**消息。`role` + `content` 都按原样存，不做任何规范化。"""

    role: str
    content: str

    def to_json(self) -> dict[str, str]:
        return {"role": self.role, "content": self.content}

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> Message:
        return cls(role=str(row["role"]), content=str(row["content"]))


def _canonical(value: object) -> str:
    """指纹用的一份**唯一**序列化：键排序、无空白、不转义中文。

    指纹必须对所有"同一个请求"给出同一个值，所以只能有一份写法。
    参数值只允许 JSON 标量——嵌套对象会让"两个参数是不是同一个"取决于
    键序细节，而这里不想承担那个风险。
    """
    return json.dumps(
        value, sort_keys=True, ensure_ascii=False, separators=(",", ":")
    )


def request_fingerprint(
    *,
    messages: Sequence[Message],
    model: str,
    parameters: Mapping[str, object],
) -> str:
    """**规范化请求的指纹**（64 位小写十六进制 sha256）。

    ## 哪些东西进指纹

    | 进 | 为什么 |
    |---|---|
    | 每条消息的 `role` / `content`（按顺序） | 问的问题变了，答的就不是同一个 |
    | `model` | 同一个问题问另一个模型，答案不可能是"当时那一份" |
    | `parameters`（键排序） | 温度、max_tokens 也改变答案 |

    ## 哪些东西**不进**

    - `snapshot` / `trace_id`：它们是**这条调用发生在哪个世界**的元数据，
      不是请求内容。把快照放进指纹会让"同一份历史在两个 fork 里"得到两个
      不同的键，回放就永远命不中——而回放要的恰恰是"同一份输入，答同一份"。
    - 调用时刻、重试序号：重试要另立一个键，不能靠时间区分（那不可复现）。

    ## 为什么重复的消息要保留

    两条一模一样的消息仍是两条消息。**去重会改变请求**，而指纹的职责是
    让"同一个请求"有同一个键，不是让"看起来差不多的请求"合并。
    """
    body = {
        "model": model,
        "messages": [
            {"role": message.role, "content": message.content} for message in messages
        ],
        "parameters": dict(parameters),
    }
    return hashlib.sha256(_canonical(body).encode("utf-8")).hexdigest()


@dataclass(frozen=True, slots=True)
class ModelCall:
    """**一次模型调用是什么**：哪个 checkpoint 上、问谁、问了什么、参数多少。

    它不含"答了什么"——那是 `ModelReply`。分开是因为请求是**调用方**写下的，
    回复是**对方**给的；回放要比对的是前者，要交回的是后者。

    ## `checkpoint` 是键的一部分（CIEL 的 Assumption A.2 第一条）

    人类 2026-11-05 把架构钉在 CIEL 的 checkpointed paired intervention 上
    （[00-product](../../docs/00-product.md) §0）。它要求两条臂**从同一个恢复的
    上下文出发**（state-sufficient）。所以一条调用的身份不能只是
    "模型名 + 消息"——那样两条不同历史上的同名调用会撞在一起，配对就不再是
    配对了。`checkpoint`（= 内容寻址的 `snapshot_id`，CIEL 的 χ_t）因此
    **进指纹**：同一个问题、不同的世界，是两个不同的键。
    """

    model: str
    messages: tuple[Message, ...]
    parameters: tuple[tuple[str, object], ...] = ()
    """按名字排好的参数（温度、max_tokens …）。用元组而不是 dict，
    这样它可哈希，也能原样进 `to_json`。"""
    checkpoint: str | None = None
    """**这次调用从哪个 checkpoint 出发**（快照 id，CIEL 的 χ_t）。

    进指纹：它属于"这次调用是什么"，不属于"什么时候调的"。
    `None` 只表示"调用方没钉"——那时它对不上任何一条钉过的记录，
    这是有意的：**没钉上下文的调用不允许回放**，否则它可能在两条历史之间乱串。"""

    def __post_init__(self) -> None:
        if not self.model.strip():
            raise ValueError("模型调用必须有模型名；空名字的调用无法回放。")
        keys = [key for key, _ in self.parameters]
        if len(keys) != len(set(keys)):
            raise ValueError("模型调用参数不能有重复键。")
        if not self._is_canonical_parameters():
            raise ValueError(
                "模型调用参数必须按名字排好序（用 parameters_of 构造）；"
                "否则同一组参数会因为构造顺序不同而得到两个指纹。"
            )

    def _is_canonical_parameters(self) -> bool:
        return [key for key, _ in self.parameters] == sorted(
            key for key, _ in self.parameters
        )

    @property
    def request_fingerprint(self) -> str:
        """**请求内容**的指纹：模型 + 消息 + 参数。**不含 checkpoint。**"""
        return request_fingerprint(
            messages=self.messages,
            model=self.model,
            parameters=dict(self.parameters),
        )

    @property
    def fingerprint(self) -> str:
        """**回放键**：请求内容的指纹 + checkpoint。同一请求在同一历史上永远同一键。"""
        return call_key(self.request_fingerprint, checkpoint=self.checkpoint)

    def to_json(self) -> dict[str, object]:
        return {
            "model": self.model,
            "messages": [message.to_json() for message in self.messages],
            "parameters": {key: value for key, value in self.parameters},
            "checkpoint": self.checkpoint,
        }

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> ModelCall:
        raw_messages = row.get("messages") or []
        if not isinstance(raw_messages, list):
            raise ValueError("模型调用的 messages 必须是数组。")
        raw_parameters = row.get("parameters") or {}
        if not isinstance(raw_parameters, Mapping):
            raise ValueError("模型调用的 parameters 必须是对象。")
        # **兼容旧记录**：v1 的记录把这一项叫 `snapshot`。它当时的语义就是
        # "这次调用发生在哪个快照"，也就是现在的 checkpoint——读旧记录时按它填，
        # 而不是当成没写（当成没写会让旧记录永远对不上，那是静默的假"没录过"）。
        checkpoint = row.get("checkpoint", row.get("snapshot"))
        return cls(
            model=str(row["model"]),
            messages=tuple(
                Message.from_json(item)
                for item in raw_messages
                if isinstance(item, Mapping)
            ),
            parameters=tuple(
                (str(key), value) for key, value in sorted(raw_parameters.items())
            ),
            checkpoint=None if checkpoint is None else str(checkpoint),
        )


def call_key(content_fingerprint: str, *, checkpoint: str | None) -> str:
    """**回放键** = `sha256(checkpoint + 请求内容指纹)`。

    ## 为什么要分层，不直接把 checkpoint 塞进请求指纹

    两个问题要分两件事回答：

    | 问题 | 用哪个 |
    |---|---|
    | "这条记录答的是不是**同一个问题**" | `request_fingerprint` |
    | "它是不是在**同一个世界**里答的" | 加上 `checkpoint` |

    告警要能说"模型不同"而不是"整个键不同"，所以比对时先比内容指纹，
    再比 checkpoint（见 `RecordReplayClient._play_back`）。

    ## 没有 checkpoint 时

    键只由内容指纹决定——那**不是**"允许跨历史串"，因为两条钉过 checkpoint
    的记录用的是别的键；没钉的那条只可能和另一条同样没钉的相撞，
    而那种情况下调用方本来就没有声明世界。
    """
    if checkpoint is None:
        return content_fingerprint
    return hashlib.sha256(
        _canonical({"checkpoint": checkpoint, "request": content_fingerprint}).encode(
            "utf-8"
        )
    ).hexdigest()


def parameters_of(parameters: Mapping[str, object] | None = None) -> tuple[tuple[str, object], ...]:
    """把 `{温度: 0.2, …}` 变成 `ModelCall` 要的那种**排好序**的元组。

    只允许 JSON 标量。理由同 `_canonical`：一个参数如果是嵌套结构，
    "它是不是同一个"就开始取决于键序与浮点写法，而指纹不该靠这些。
    """
    out: list[tuple[str, object]] = []
    for key, value in sorted((parameters or {}).items()):
        if not isinstance(value, (str, int, float, bool)) and value is not None:
            raise ValueError(
                f"模型调用参数 {key!r} 必须是字符串/数字/布尔/None，"
                f"收到 {type(value).__name__}。"
            )
        out.append((key, value))
    return tuple(out)


# ------------------------------------------------------------------ 回复


@dataclass(frozen=True, slots=True)
class ModelReply:
    """**一次模型调用换了什么回来**。`raw` 是原始 wire JSON，`text` 是解析出来的那段。

    ## 为什么两个都留

    回放要交回的是**调用方当时拿到的那个值**，也就是 `text`；而 `raw` 是
    "为什么是这个值"的原始凭据。API 版本漂移时，`raw` 仍能重解析，`text` 仍能比对。
    只有 `raw` 的话，回放要经过一个可能已经变了的解析器；只有 `text` 的话，
    一旦有人问"当时 wire 上真长这样吗"就无从回答。
    """

    text: str
    raw: str = ""
    """原始 wire JSON（response 的整段字节，按 UTF-8 文本存）。"""
    tokens_in: int | None = None
    tokens_out: int | None = None
    model: str = ""
    """**对方自称的模型名**（response 里的 `model` 字段）。与请求的 `ModelCall.model`
    分开：它们可以不同（服务端别名、路由），而回放比对的是**请求**那一侧。"""
    finish_reason: str = ""

    def __post_init__(self) -> None:
        for name, value in (
            ("tokens_in", self.tokens_in),
            ("tokens_out", self.tokens_out),
        ):
            if value is not None and value < 0:
                raise ValueError(f"{name} 不能是负数，收到 {value}。")

    def to_json(self) -> dict[str, object]:
        return {
            "text": self.text,
            "raw": self.raw,
            "tokens_in": self.tokens_in,
            "tokens_out": self.tokens_out,
            "model": self.model,
            "finish_reason": self.finish_reason,
        }

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> ModelReply:
        return cls(
            text=str(row["text"]),
            raw=str(row.get("raw") or ""),
            tokens_in=_opt_int(row.get("tokens_in")),
            tokens_out=_opt_int(row.get("tokens_out")),
            model=str(row.get("model") or ""),
            finish_reason=str(row.get("finish_reason") or ""),
        )


def _opt_int(value: object) -> int | None:
    return None if value is None else int(str(value))


# ------------------------------------------------------------------ 记录


@dataclass(frozen=True, slots=True)
class ModelExchange:
    """**一条记录**：请求 + 回复 + 它是从哪来的。**可序列化、可按内容寻址。**

    ## 线上形态（`to_json`）

    ```json
    {
      "contract": 2,
      "fingerprint": "…64 位十六进制…（内容 + checkpoint 的回放键）",
      "request_fingerprint": "…64 位十六进制…（只含内容）",
      "checkpoint": "…快照 id…",
      "request": {
        "model": "fake-1",
        "messages": [{"role": "user", "content": "…"}],
        "parameters": {"temperature": 0.2},
        "checkpoint": "…快照 id…"
      },
      "reply": {
        "text": "…", "raw": "…", "tokens_in": 12, "tokens_out": 3,
        "model": "fake-1", "finish_reason": "stop"
      },
      "replayed": false,
      "at": 1000.5
    }
    ```

    **两个指纹都在文件里，且都是冗余的**（可以从 `request` 重算）。留着是因为
    记录一旦离开进程，读它的人要能**一眼**看出"这条记录回答哪个问题、在哪个
    checkpoint 上"，而不必先跑一遍指纹算法。读的时候会重算并核对（见 `from_json`）。

    **`checkpoint` 提到顶层**：它是 CIEL 配对记录的一等字段
    （[00-product](../../docs/00-product.md) §0 的 χ_t）。埋在 `request` 里会让
    "把记录编成配对"多走一层，而那一层除了多一个出错的地方没有任何好处。
    """

    request: ModelCall
    reply: ModelReply
    replayed: bool = False
    """这条记录是不是**在回放里**录出来的。回放一个 `replayed=True` 的 record
    就是复述祖先——`RecordReplayClient` 在回放时拒绝它（`mode_mismatch`）。"""
    at: float = 0.0
    """记下来的时刻。**只留痕，不参与判定**。"""
    fact_subject: str = ""
    """是谁问的（事实的 `subject`）。**只留痕**，回放不按它判——X-7：
    来源只记录、不分叉。配对记录要它，因为"同一个问题上换个人问"是另一种干预。"""

    @property
    def checkpoint(self) -> str | None:
        """CIEL 的 χ_t：这次调用从哪个快照出发。"""
        return self.request.checkpoint

    @property
    def fingerprint(self) -> str:
        """**回放键**：内容指纹 + checkpoint。命中的就是它。"""
        return self.request.fingerprint

    @property
    def request_fingerprint(self) -> str:
        """**内容指纹**：不含 checkpoint。告警用它说"同一个问题、不同的世界"。"""
        return self.request.request_fingerprint

    def to_json(self) -> dict[str, object]:
        return {
            "contract": CONTRACT,
            "fingerprint": self.fingerprint,
            "request_fingerprint": self.request_fingerprint,
            "checkpoint": self.checkpoint,
            "request": self.request.to_json(),
            "reply": self.reply.to_json(),
            "replayed": self.replayed,
            "at": self.at,
        }

    def to_bytes(self) -> bytes:
        """落到对象库里的**那些字节**。

        **确定性**：同一份记录两次 `to_bytes` 必须逐字节相同——否则同一条记录
        会得到两个 blob id，"内容寻址"就退化成"每次都是新地址"。
        所以这里固定 `sort_keys` 与紧凑分隔符，而且 `fact_subject` **不进字节**
        （它是留痕，两条内容完全相同的记录不该因为问的人不同而有两个地址）。
        """
        return _canonical(self.to_json()).encode("utf-8")

    @classmethod
    def from_bytes(cls, data: bytes) -> ModelExchange:
        try:
            row = json.loads(data.decode("utf-8"))
        except (UnicodeDecodeError, json.JSONDecodeError) as exc:
            raise ValueError(f"这不是一条合法的模型调用记录：{exc}") from exc
        if not isinstance(row, Mapping):
            raise ValueError("模型调用记录必须是一个 JSON 对象。")
        return cls.from_json(row)

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> ModelExchange:
        """读一条记录，并**核对文件里的两个指纹**。

        它们冗余存着，但读的时候**不当真**：从 `request` 重算一遍，对不上就说明
        这份记录被改过（或被拼错了），直接拒绝。这与对象库"读取时重新算 id，
        对不上就是库坏了"是同一条纪律。
        """
        request = ModelCall.from_json(_mapping(row.get("request"), "request"))
        reply = ModelReply.from_json(_mapping(row.get("reply"), "reply"))
        exchange = cls(
            request=request,
            reply=reply,
            replayed=bool(row.get("replayed", False)),
            at=float(str(row.get("at") or 0.0)),
        )
        for name, expected in (
            ("fingerprint", exchange.fingerprint),
            ("request_fingerprint", exchange.request_fingerprint),
            # v1 记录只有 `snapshot`，那时它就是 checkpoint；读的时候同样核对。
            ("checkpoint", exchange.checkpoint),
        ):
            stored = row.get(name, row.get("snapshot") if name == "checkpoint" else None)
            if stored is None:
                continue
            if str(stored) != str(expected):
                raise ValueError(
                    f"记录的 {name} 对不上：文件里写 {stored}，"
                    f"按 request 重算得到 {expected}。"
                    "这条记录不可信，不要拿它回放。"
                )
        return exchange


def _mapping(value: object, what: str) -> Mapping[str, object]:
    if not isinstance(value, Mapping):
        raise ValueError(f"模型调用记录的 {what} 必须是对象。")
    return value


# ------------------------------------------------------------------ 存档


class Transcript:
    """**一份可按内容寻址的调用记录**。只增不改，带落盘目录。

    ## 为什么它自己带对象库

    `read` 的 artifact 存在**工作区**的对象库里，因为读取的世界就是那个工作区。
    模型的调用记录不属于任何一条 fork 链——父线录的，fork 要回放；再 fork 一次
    还要回放同一份。所以记录有**自己的**对象库。

    `default_transcript(gateway)` 把它放在父线的状态目录下（`state/model_calls/`），
    于是"这条历史的模型对话在哪"只有一个答案：**跟着历史走**。

    ## 为什么没有 `delete`

    "当时模型说了什么"是一条历史事实。删掉它，回放就只能报"取不到"——
    而取不到与"当时没说过"看起来一样。要作废一条记录，给它录一条新的，
    不要改旧的。
    """

    def __init__(self, store: ObjectStore, *, directory: Path | None = None) -> None:
        self._store = store
        self._directory = directory

    @classmethod
    def open(cls, directory: str | Path) -> Transcript:
        """开（或新建）一个记录目录。**落盘用的是 loose object 那一套。**"""
        from .persist import LooseObjectStore  # noqa: PLC0415 — 只在落盘时用

        return cls(LooseObjectStore(Path(directory)), directory=Path(directory))

    @property
    def store(self) -> ObjectStore:
        """记录的对象库。**它只增不改，所以同一 blob id 永远同一份字节。**"""
        return self._store

    @property
    def directory(self) -> Path | None:
        return self._directory

    def record(self, exchange: ModelExchange) -> str:
        """存一条记录，返回它的内容地址（blob id）。**同一份记录永远同一地址。**"""
        return self._store.put(exchange.to_bytes()).blob_id

    def load(self, blob: str) -> ModelExchange:
        """按地址取回记录。**取不到就抛**——不猜、不构造一条空的。"""
        return ModelExchange.from_bytes(self._store.get(blob).data)


def default_transcript(gateway: object) -> Transcript:
    """父线状态目录下的记录库：`<state>/model_calls/`。

    记录**跟着历史走**：换一台机器、换一条 fork，只要状态目录还在，
    回放就能取回同一份。
    """
    state_dir = getattr(gateway, "state_dir", None)
    if state_dir is None:
        raise ValueError("这个 gateway 没有 state_dir，给不出默认的记录库。")
    return Transcript.open(Path(str(state_dir)) / "model_calls")


def fact_payload(
    *,
    fingerprint: str,
    wire: str,
    model: str,
    tokens_in: int | None,
    tokens_out: int | None,
    replayed: bool,
    checkpoint: str | None = None,
) -> str:
    """一条 `MODEL_CALL` **事实**的 `payload`。

    ## 为什么事实里只记 `wire`（blob id），不记整条记录

    与 `_observations` 同一个手法：事实链只存字符串，而记录可能有几十 KB。
    事实里记的是**落点**（`wire` = 记录对象在记录库里的地址），记录库只增不改——
    所以 `wire` 就能把"当时那一份"固定下来。

    ## 为什么指纹也记一份

    `wire` 回答"记录在哪"，`fingerprint` 回答"它是**在哪个 checkpoint 上**
    回答哪个问题的"。两个都在事实里时，一条 `MODEL_CALL` 事实**自己就够回放**。
    这也正是 `find_for_call` 的输入。

    ## `checkpoint` 与事实自己的 `snapshot` 字段

    它们是同一个东西（X-5：调用绑定到它依据的世界）。这里之所以在 payload 里
    再写一遍，是因为**读 payload 的人不该被迫先理解事实的信封**：CIEL 的配对记录
    需要 `checkpoint` 作为一等字段（见 `Pairing`），而事实的 `snapshot` 是给
    事实链自己用的。重复一次字符串的代价，远小于"两份记录各自解释一遍它"的代价。
    """
    return _payload(
        fingerprint=fingerprint,
        wire=wire,
        model=model,
        tokens_in=tokens_in,
        tokens_out=tokens_out,
        replayed=replayed,
        checkpoint=checkpoint,
    )


def find_for_call(
    facts: Sequence[object], *, fingerprint: str
) -> tuple[FactKind, str] | None:
    """在事实链里找"回答这个问题"的那条 `MODEL_CALL` 事实的 `(kind, wire)`。

    ## 为什么从事实链找，而不是扫一遍记录库

    记录库里可能有两条**同指纹**、不同回复的记录（同一个问题问了两次，
    模型答了两次）。这时"该回放哪一条"不能由"最后写入的"决定——那是拿
    存储顺序冒充因果。事实链是**有序**的，所以取**最后一条**同指纹的
    `MODEL_CALL`，等价于"这条历史上最近一次回答这个问题的那一次"。

    ## 参数是 `Sequence[object]`

    事实在内存里是 `facts.Fact`，落盘后是 `persist` 读回来的行；两者都有
    `kind` / `payload`，但类型不同。这里只认这两个形状，**不做类型导入**，
    免得"读事实"这件事和"记录事实"绑在一起。
    """
    found: tuple[FactKind, str] | None = None
    for fact in facts:
        payload = _payload_of(fact)
        if payload is None:
            continue
        if str(payload.get("fingerprint")) != fingerprint:
            continue
        wire = _wire_of(fact)
        if wire is not None:
            found = (FactKind.MODEL_CALL, wire)
    return found


# ------------------------------------------------------------------ 客户端


@runtime_checkable
class ModelClient(Protocol):
    """调用模型的那一个方法。**整个接缝只有这一个形状。**"""

    def send(self, call: ModelCall) -> ModelReply: ...


@dataclass(frozen=True, slots=True)
class CallingClient:
    """**谁在调用**。回放要变得出来，就不能只看"请求"，还得看"发起者"。

    人类 2026-11-04 的 X-7：来源**只记录、不分叉**。所以这里不给 `Source` 加
    一个 `MODEL` 之外的种类，也不让回放对 `HUMAN` 另眼相看；它只是说清楚
    "这一次是谁问的"，好让 `record()` 把它写进事实的 `subject`。
    """

    subject: str
    source: Source = Source.MODEL

    def __post_init__(self) -> None:
        if not self.subject.strip():
            raise ValueError("模型调用必须有主体；空主体的事实链会拒。")

    def call(
        self,
        messages: Sequence[Message],
        *,
        model: str,
        parameters: Mapping[str, object] | None = None,
        checkpoint: str | None = None,
    ) -> ModelCall:
        """组一个 `ModelCall`。**参数在这里就排好序**，指纹因此与写法无关。"""
        return ModelCall(
            model=model,
            messages=tuple(messages),
            parameters=parameters_of(parameters),
            checkpoint=checkpoint,
        )

    def ask(
        self,
        client: RecordReplayClient,
        call: ModelCall,
        *,
        facts: FactLog,
    ) -> ModelReply:
        """**问一次模型，并把这一次问过留成一条事实。**

        ## 为什么记录要写进事实链，而不是只写进记录库

        记录库只说"有这份记录"，不说"**谁在什么时候回答了这个请求**"。
        事实链是有序、带主体、带快照的（X-3：每条记录自带完整来源），
        所以回放时能说清"用的是哪一次"。`RecordReplayClient` 的索引只活在进程里，
        而事实是落在盘上的——**回放（`replay_live`）读的就是事实**。

        ## 为什么 replay 也要记一条

        回放产生的是"这次重跑又用了一次那份记录"，那是**这一次**发生的事，
        对重跑的审计有意义。它的 `replayed=True`，所以**不会被当成可回放的原件**
        （`RecordReplayClient._play_back` 会拒 `replayed=True` 的记录），链不成环。

        ## 快照从哪来

        `call.checkpoint` —— 调用方在组请求时钉下的那个世界（X-5/X-11）。
        没有时事实链给一个占位：事实必须指认快照，而这里**不编一个**。
        """
        reply = client.send(call)
        exchange = ModelExchange(
            request=call,
            reply=reply,
            replayed=client.replay,
            at=client.at,
        )
        blob = client.remember(exchange)
        snapshot = call.checkpoint or _NO_SNAPSHOT
        facts.append(
            kind=FactKind.MODEL_CALL,
            subject=self.subject,
            snapshot=snapshot,
            trace_id=f"model:{call.fingerprint}",
            payload=fact_payload(
                fingerprint=call.fingerprint,
                wire=blob,
                model=call.model,
                tokens_in=reply.tokens_in,
                tokens_out=reply.tokens_out,
                replayed=exchange.replayed,
                checkpoint=call.checkpoint,
            ),
            at=client.at,
        )
        return reply


#: 没有钉快照时事实里的占位。**它不是一条快照 id，也不该被当成一条**：
#: 用 `-` 让任何"在历史里找它"的调用方都找不到，而不是碰巧对上某个 id。
_NO_SNAPSHOT = "-"


@dataclass
class RecordReplayClient:
    """**录制 / 回放下游的模型客户端**。两种模式，一条纪律。

    ## 两种模式

    | 模式 | 怎么做 | 观察得到什么 |
    |---|---|---|
    | `replay=False`（录制） | `downstream` 必须给；交给它，把回复存进 `transcript` | 一次真实调用（或注入的假调用） |
    | `replay=True`（回放） | `downstream` 可以是 `None`；按指纹从 `transcript` 取回 | **零次下游调用** |

    回放里也可以给 `downstream`——但那是一道**从来不会被走到的门**：
    `_play_back` 里没有任何一条路径碰它。测试让它的假下游自己记账，
    用"它一次都没被叫"来证明这件事，而不是靠读注释。

    ## 回放的三条判据（对不上就抛，不猜）

    1. **没有记录** → `ReplayMismatch("no_record", …)`。**绝不调下游补一条**：
       那样跑出来的东西看起来干净，却不是"当时那一份"。
    2. **请求与记录不同** → `ReplayMismatch("request_mismatch", …)`，
       消息里指出**哪个字段**不同（模型 / 消息条数 / 第几条消息 / 参数），
       别让人去逐字段目测。
    3. **记录本身是在回放里录的** → `ReplayMismatch("mode_mismatch", …)`。
       回放复述祖先，历史链就成了一条环。

    ## 为什么命中靠指纹，而不是"队列顺序"

    `_pin_observations` 靠的是"父线事实里记了哪个 artifact"。这里靠的是
    "**回放键**（请求内容 + checkpoint）"——**同一个请求、同一个 checkpoint，
    无论重跑多少次、在哪个 fork 里，都命中同一条记录**；而消息、模型或起点
    一换，键就换，于是必然带 `no_record` / `checkpoint_mismatch` /
    `request_mismatch` 出来。顺序队列做不到这一点：它会让第 2 次调用
    悄悄用上第 1 次的答案，而"悄悄"正是本模块要消灭的东西。

    ## 命中了多条记录时

    取**最后一条**。理由见 `find_for_call`：记录的先后来自调用顺序，而调用
    顺序由事实链固定——同一条历史重跑，取到的永远是同一条。

    ## 这条路径**不许**出现在文件里

    它不 import 任何 HTTP 库，也不知道鉴权头长什么样。真实调用是 `downstream`
    的事，而那一个由**人类**选（04 §9 预检 Q4）。
    """

    transcript: Transcript
    replay: bool = False
    downstream: ModelClient | None = None
    at: float = 0.0
    """记下来的时刻，只留痕。**不给就记 0**——不偷偷读真实时钟，
    否则同一份输入在两次运行里会得到两条不同的记录（内容地址也就不一样了）。"""
    _index: dict[str, list[ModelExchange]] = field(
        default_factory=dict, init=False, repr=False
    )
    """"回放键（内容 + checkpoint）→ 记录"。**命中的唯一入口。**"""
    _by_content: dict[str, list[ModelExchange]] = field(
        default_factory=dict, init=False, repr=False
    )
    """"请求内容指纹 → 记录"，**不分 checkpoint**。

    它不参与命中，只用来在没命中时回答"是不是同一个问题、另一个 checkpoint"
    ——那句告警比"没记录"有用得多，而"有用得多"正是它存在的唯一理由。
    """
    sent: int = field(default=0, init=False)
    """**真的交给了下游几次**。回放模式下它必须一直是 0——测试直接用这一栏
    证明"没有网络请求"，而不是去信一个注释。"""
    replayed: int = field(default=0, init=False)
    """**从记录里交付了几次**。与 `sent` 分开数：两者同时增长就说明有东西
    在"既查了记录又问了模型"，而那正是回放不该有的样子。"""

    def __post_init__(self) -> None:
        if not self.replay and self.downstream is None:
            raise ValueError(
                "录制模式必须给 downstream：没有下游就没有东西可录。"
                "回放模式可以不给——它本来就不该碰任何下游。"
            )

    # ------------------------------------------------------------- 存

    def remember(self, exchange: ModelExchange) -> str:
        """把一条已有记录纳入回放索引，并返回它的内容地址。

        父线录的那一批可以先 `record()` 进库，再由 fork 侧 `remember()` 起来——
        两边用的是**同一份**字节，所以地址也相同。
        """
        blob = self.transcript.record(exchange)
        self._index.setdefault(exchange.fingerprint, []).append(exchange)
        self._by_content.setdefault(exchange.request.request_fingerprint, []).append(
            exchange
        )
        return blob

    def load(self, blob: str) -> ModelExchange:
        """按内容地址取回一条记录（事实里 `wire` 给出的那个落点）。"""
        return self.transcript.load(blob)

    # ------------------------------------------------------------- 调

    def send(self, call: ModelCall) -> ModelReply:
        """**唯一入口**。录制就交下游，回放就取记录。"""
        if self.replay:
            return self._play_back(call)
        return self._record(call)

    def _record(self, call: ModelCall) -> ModelReply:
        assert self.downstream is not None  # __post_init__ 已保证
        self.sent += 1
        reply = self.downstream.send(call)
        exchange = ModelExchange(
            request=call, reply=reply, replayed=False, at=self.at
        )
        self.remember(exchange)
        return reply

    def _play_back(self, call: ModelCall) -> ModelReply:
        fingerprint = call.fingerprint
        candidates = self._index.get(fingerprint)
        if not candidates:
            # **同一个问题、另一个 checkpoint** 与 **根本没录过** 必须分开说：
            # 前者是"这条历史没有这个调用"，后者才是"这个请求从没出现过"。
            elsewhere = [
                exchange
                for exchange in self._by_content.get(call.request_fingerprint, [])
            ]
            if elsewhere:
                checkpoints = sorted(
                    {
                        str(exchange.request.checkpoint)
                        for exchange in elsewhere
                    }
                )
                raise ReplayMismatch(
                    "checkpoint_mismatch",
                    f"同一个请求在 {checkpoints} 上录过，但这次从 "
                    f"{call.checkpoint!r} 出发。"
                    "配对必须从同一个 checkpoint 出发（CIEL 的 state-sufficient），"
                    "不许沿用另一条历史上的回答。",
                )
            raise ReplayMismatch(
                "no_record",
                f"回放库里没有回答 {call.model!r} 这段对话的记录"
                f"（键 {fingerprint[:12]}…）。"
                "回放不允许重新取：先有录制才有回放。",
            )
        exchange = candidates[-1]
        if exchange.replayed:
            raise ReplayMismatch(
                "mode_mismatch",
                f"命中的记录 {fingerprint[:12]}… 本身就是在回放里录出来的；"
                "回放它等于复述祖先，历史链会成环。",
            )
        difference = _difference(call, exchange.request)
        if difference is not None:
            raise ReplayMismatch(
                "request_mismatch",
                f"请求与记录对不上：{difference}。"
                "对不上时不许拿另一份记录顶上。",
            )
        self.replayed += 1
        return exchange.reply


def _difference(call: ModelCall, recorded: ModelCall) -> str | None:
    """两条请求差在哪。**相同返回 `None`**，不同返回一句人能直接读的话。

    ## 为什么不用 `ModelCall` 的相等

    请求相等是最强的那种"对不上"；但回放要回答的是"**为什么**对不上"。
    "你改了一个字"和"你换了整个模型"在回放里是同一件事（都是不许），
    在**告警**里却应该说得不一样——前者是手误，后者是有意的探索。所以逐字段比，
    并且**字段名的顺序固定**：第一个不同的字段就是报出来的那一个，
    同一条不一致在两次运行里报同一句话。

    ## 为什么第一个比 checkpoint

    CIEL 的配对先是"同一个 checkpoint"的问题，然后才是"同一个请求"的问题。
    先报内容差异会把"你换了起点"说成"你改了消息"——那是两条完全不同的结论。
    """
    if call.checkpoint != recorded.checkpoint:
        return (
            f"checkpoint 不同：请求从 {call.checkpoint!r} 出发，"
            f"记录是 {recorded.checkpoint!r}"
        )
    if call.model != recorded.model:
        return f"模型不同：请求 {call.model!r}，记录 {recorded.model!r}"
    if len(call.messages) != len(recorded.messages):
        return f"消息条数不同：请求 {len(call.messages)} 条，记录 {len(recorded.messages)} 条"
    for index, (got, want) in enumerate(zip(call.messages, recorded.messages)):
        if got.role != want.role:
            return f"第 {index} 条消息的 role 不同：请求 {got.role!r}，记录 {want.role!r}"
        if got.content != want.content:
            return f"第 {index} 条消息的 content 不同"
    got_parameters = dict(call.parameters)
    want_parameters = dict(recorded.parameters)
    if set(got_parameters) != set(want_parameters):
        missing = sorted(set(want_parameters) - set(got_parameters))
        extra = sorted(set(got_parameters) - set(want_parameters))
        return f"参数集合不同：记录有请求没有 {missing}，请求有记录没有 {extra}"
    for key in sorted(got_parameters):
        if got_parameters[key] != want_parameters[key]:
            return (
                f"参数 {key!r} 不同：请求 {got_parameters[key]!r}，"
                f"记录 {want_parameters[key]!r}"
            )
    return None


# ------------------------------------------------------------------ 两种回放


def replay_recorded(
    exchanges: Sequence[ModelExchange], *, at: float = 0.0
) -> RecordReplayClient:
    """**只按给定记录回放**的客户端。不给下游——多一条退路就多一种假通过。"""
    client = RecordReplayClient(
        transcript=Transcript(_MemoryStore()), replay=True, at=at
    )
    for exchange in exchanges:
        client.remember(exchange)
    return client


def replay_live(
    transcript: Transcript,
    facts: Sequence[object],
    *,
    at: float = 0.0,
) -> RecordReplayClient:
    """**按事实链回放**：`wire` 指向的记录从 `transcript` 取回，再按指纹索引。

    这就是 `_pin_observations` 那条路：replay 不看"现在模型会说什么"，
    只看"这条历史里记下的那个落点"。取不到（记录被裁了、库坏了）就是
    `ReplayMismatch("no_record", …)`——与"对不上"同一档，都是不许继续。
    """
    client = RecordReplayClient(transcript=transcript, replay=True, at=at)
    for fact in facts:
        wire = _wire_of(fact)
        if wire is None:
            continue
        try:
            client.remember(transcript.load(wire))
        except Exception as exc:  # noqa: BLE001 — 库坏了/被裁了
            raise ReplayMismatch(
                "no_record",
                f"事实里的记录 {wire} 在记录库里取不到（{exc}）；"
                "这条历史没法按原样回放。",
            ) from exc
    return client


class _FactRow:
    """一条**读回来的**事实行。只带 `find_for_call` / `replay_live` 认的两个字段。

    内存里的 `facts.Fact` 与落盘后的 dict 形状不同；这里给它们一个共同的、
    极小的形状，好让"从事实回放"不必知道事实是内存的还是从盘上读的。
    """

    __slots__ = ("kind", "payload")

    def __init__(self, *, kind: object, payload: object) -> None:
        self.kind = kind
        self.payload = payload


def read_model_calls(facts_path: str | Path) -> tuple[_FactRow, ...]:
    """读一份事实文件（JSONL），只捡出 `MODEL_CALL` 行。

    坏行**跳过而不是抛**：一条写了一半的行不该让整条历史读不出来——
    真要回放时它会表现为"没有这条记录"，而那已经是一个显式的错误。
    """
    path = Path(facts_path)
    if not path.exists():
        return ()
    out: list[_FactRow] = []
    for raw in path.read_text(encoding="utf-8").splitlines():
        if not raw.strip():
            continue
        try:
            row = json.loads(raw)
        except json.JSONDecodeError:
            continue
        if not isinstance(row, Mapping):
            continue
        if str(row.get("kind")) != FactKind.MODEL_CALL.value:
            continue
        out.append(_FactRow(kind=row.get("kind"), payload=row.get("payload")))
    return tuple(out)


def _wire_of(fact: object) -> str | None:
    """一条事实的 `wire`（记录落点）。**不是 `MODEL_CALL` 就是 `None`。**"""
    if not _is_model_call(fact):
        return None
    payload = _payload_of(fact)
    if payload is None:
        return None
    wire = payload.get("wire")
    return wire if isinstance(wire, str) and wire else None


def _is_model_call(fact: object) -> bool:
    kind = getattr(fact, "kind", None)
    return str(getattr(kind, "value", kind)) == FactKind.MODEL_CALL.value


def _payload_of(fact: object) -> Mapping[str, object] | None:
    """一条事实解开的 `payload`。**解不开就是 `None`**（坏行、不是对象）。"""
    raw = getattr(fact, "payload", None)
    if not isinstance(raw, str):
        return None
    try:
        payload = json.loads(raw)
    except json.JSONDecodeError:
        return None
    return payload if isinstance(payload, Mapping) else None


class _MemoryStore:
    """只有 `replay_recorded` 用的极小对象库：**不给它文件系统**。

    那一条路径的输入就是内存里的几份记录，落盘只会制造"记录从哪来"的第二答案。
    """

    def __init__(self) -> None:
        self._objects: dict[str, bytes] = {}

    def put(self, data: bytes) -> Blob:
        blob_id = git_blob_id(bytes(data))
        self._objects[blob_id] = bytes(data)
        return Blob(blob_id=blob_id, data=bytes(data))

    def get(self, blob_id: str) -> Blob:
        data = self._objects.get(blob_id)
        if data is None:
            raise UnknownObject(f"没有地址为 {blob_id} 的记录。")
        return Blob(blob_id=blob_id, data=data)

    def has(self, blob_id: str) -> bool:
        return blob_id in self._objects


# 两种库交给调用方的都是 `objects.Blob`（`.blob_id` / `.data`），所以"记录在
# 内存里还是盘上"对上游不可见——回放不关心它从哪来，只关心取回的是不是那一份。


# ------------------------------------------------------------------ CIEL 配对


@dataclass(frozen=True, slots=True)
class Pairing:
    """**一条配对记录**：CIEL 的 checkpointed paired intervention 在模型这一侧的样子。

    ## 为什么要有它（[00-product](../../docs/00-product.md) §0）

    人类 2026-11-05：**「我的架构准确来说就是 CIEL 的 Checkpointed Paired
    Intervention。」** CIEL 要的每条配对记录至少含四样东西，这里逐个对号：

    | CIEL | 字段 | 它回答的问题 |
    |---|---|---|
    | checkpoint（χ_t） | `checkpoint` | 两条臂是不是从**同一个**上下文出发 |
    | factual（ω⁰） | `factual` | 父线**实际**那次调用与结果 |
    | intervention（ω） | `intervention` | 回放交回的**同一份** |
    | 同源判据 | `same_checkpoint` / `same_request` / `replay_reused` | 这两条是不是真的成对 |

    ## 为什么导出的是"记录 + 判据"而不是"效应"

    `Γ̃^pair`（效果大小）是**学习**出来的估计器
    （`Γ̂_φ`）。本运行时只产出**配对的原料**，
    §0 的第三条不肯让步的事就是这么落地的：越过这条线，就等于把"证据"换成"偏好"。

    ## `replay_reused` 才是这个模块存在的理由

    它说的是"**干预臂没有再次采样**"——回放交回的是 `factual` 那一份字节，
    而不是模型在同一个 checkpoint 上重新说了一遍。CIEL 的 Assumption A.2 要的
    "工作流指派与 checkpoint 之后的随机性独立"，在模型这一侧就是这个字段为真。
    **它不靠调用方自称**：`from_records` 逐字节比 `text` 与 `raw` 才把它置真。
    """

    checkpoint: str | None
    factual: ModelExchange
    intervention: ModelExchange
    same_checkpoint: bool
    same_request: bool
    replay_reused: bool

    @property
    def valid(self) -> bool:
        """**这一对能不能当配对用**。三项全真才算：同起点、同问题、没重新采样。"""
        return self.same_checkpoint and self.same_request and self.replay_reused

    @property
    def content_changed(self) -> bool:
        """两次交回的**正文**是不是不同。配对有效时它必须为假。"""
        return self.factual.reply.text != self.intervention.reply.text

    def to_json(self) -> dict[str, object]:
        return {
            "checkpoint": self.checkpoint,
            "factual": self.factual.to_json(),
            "intervention": self.intervention.to_json(),
            "same_checkpoint": self.same_checkpoint,
            "same_request": self.same_request,
            "replay_reused": self.replay_reused,
            "valid": self.valid,
        }

    def to_bytes(self) -> bytes:
        return _canonical(self.to_json()).encode("utf-8")

    @classmethod
    def from_records(
        cls, factual: ModelExchange, intervention: ModelExchange
    ) -> Pairing:
        """把**父线那次**与**回放那次**编成一条配对记录。

        ## 同源怎么判（三条，都写死在代码里）

        1. `same_checkpoint`：两个 `request.checkpoint` **完全相等**，且都不是
           `None`。`None == None` 在这里**不算**同源——那是"两边都没声明世界"，
           而不是"两边都声明了同一个世界"。把没声明当成声明过，配对就成了空话。
        2. `same_request`：两个 `request_fingerprint` 相等（模型 + 消息 + 参数）。
        3. `replay_reused`：干预臂是回放出来的（`replayed=True`），并且它交回的
           `text` 与 `raw` **逐字节**等于 factual 的。

        三条有任何一条不成立，`valid` 就是假——**导出照样导出**，因为
        "这一次配对不成"本身就是一条该被记下来的事实（§0：不可复现要让
        $w$ 掉下去，而不是悄悄仍按 1 算）。
        """
        checkpoint = factual.request.checkpoint
        intercept_point = intervention.request.checkpoint
        return cls(
            checkpoint=checkpoint,
            factual=factual,
            intervention=intervention,
            same_checkpoint=checkpoint is not None and checkpoint == intercept_point,
            same_request=factual.request_fingerprint
            == intervention.request_fingerprint,
            replay_reused=intervention.replayed
            and intervention.reply.text == factual.reply.text
            and intervention.reply.raw == factual.reply.raw,
        )


def pairings(
    factual: Sequence[ModelExchange],
    intervention: Sequence[ModelExchange],
) -> tuple[Pairing, ...]:
    """**按回放键把两条臂配起来**：父线那次 → 回放那次，一一对号。

    - 只在一侧出现的调用**不配**：配对着"同一个问题"，孤儿说明这条历史里
      有一侧根本没有问过它（通常是回放的 `no_record` 还没发生就被别的分支截住了）。
    - 一侧有多条时取**最后一条**（与 `find_for_call` 同一个口径：有序历史里
      的"最近一次"）。

    返回顺序按 `factual` 的输入顺序——**这是唯一的顺序来源**，
    所以同一份输入导出的配对记录逐字节可复现。
    """
    latest: dict[str, ModelExchange] = {}
    for exchange in intervention:
        latest[exchange.fingerprint] = exchange
    out: list[Pairing] = []
    for exchange in factual:
        played = latest.get(exchange.fingerprint)
        if played is None:
            continue
        out.append(Pairing.from_records(exchange, played))
    return tuple(out)


def export_pairings(items: Sequence[Pairing]) -> bytes:
    """**配对记录的导出格式**：一份 JSON 数组（UTF-8，紧凑、键排序）。

    选 JSON 数组而不是 JSONL，是因为它**整个文件就是一条事实**：
    截断的文件一眼能看出来，而不是"少了几行看起来一样合法"。
    """
    return _canonical([pairing.to_json() for pairing in items]).encode("utf-8")
