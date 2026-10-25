"""不可变的值类型。

这里的每一个类型都是 **frozen dataclass**：一旦构造就不能改。
理由不是"函数式风格更好看"，是判据：

- **#14 条目不可变** —— 改了就是新条目，旧条目留在库里
- **#7 全量寻址，无增量链** —— ``Ref`` 自带全部定位信息，不靠父节点
- **#5 任何操作必须指认快照** —— 快照本身是不可变数据
- **#1 Proposal is not fact** —— ``Proposal`` 与 ``Entry`` 是两个类型，不能互相冒充
- **#3 Action is not evidence of success** —— ``Evidence`` 是独立类型，
  **结果**（``Result``）与**证据**（``Evidence``）不是一回事
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass, field, replace
from enum import Enum
from typing import Any, Mapping, Sequence

__all__ = [
    "Kind",
    "Mode",
    "RequestStatus",
    "Status",
    "Ref",
    "Snapshot",
    "Entry",
    "Provenance",
    "Proposal",
    "Evidence",
    "Request",
    "Result",
    "Tick",
    "MetronomeState",
    "digest",
]


# --------------------------------------------------------------------------
# 枚举
# --------------------------------------------------------------------------


class Kind(str, Enum):
    """I/O 通道的种类。对应 ``module-interfaces.md`` §3.2 的 ``kind``。"""

    MODEL = "model"
    ENVIRONMENT = "environment"
    USER = "user"


class Mode(str, Enum):
    """锁的类别。判据 #10：读锁是"工具绑定在版本管理下的实践"。

    本版**只定义**，不加锁——见 ``concurrency.py``（尚未实现）。
    """

    READ = "read"
    WRITE = "write"


class Status(str, Enum):
    """条目状态。``SUPERSEDED`` 不删除，只换状态（判据 #9）。"""

    DRAFT = "draft"
    """提案已被记录，但还没有证据。**不能当事实用。**"""

    VERIFIED = "verified"
    """有可指认的证据（``Entry.verified_by`` 指向它）。"""

    SUPERSEDED = "superseded"
    """被后来的条目取代。**留在库里**，可重试、可回看。"""


class RequestStatus(str, Enum):
    """一条请求在节拍器里的生命周期。"""

    QUEUED = "queued"
    """已声明，还没发出。"""

    IN_FLIGHT = "in_flight"
    """``io-gate`` 已收到。**节拍器不知道外部世界在做什么，只知道发过了。**"""

    DELIVERED = "delivered"
    """结果已 ``deliver`` 回来。"""

    FAILED = "failed"
    """``deliver`` 时带了 ``error``。**失败也是一种结果，不是沉默。**"""


# --------------------------------------------------------------------------
# 寻址
# --------------------------------------------------------------------------


def digest(payload: Any) -> str:
    """稳定指纹。

    判据 #6：**指纹是数据**，不是逻辑。判据 #8：**指纹只在本机有效**——
    所以这里只保证同一台机器、同一个 payload 得到同一个值，
    **不做跨机身份承诺**，也不承诺跨 Python 版本稳定。
    """
    blob = json.dumps(payload, sort_keys=True, ensure_ascii=False, default=str)
    return hashlib.sha256(blob.encode("utf-8")).hexdigest()[:32]


@dataclass(frozen=True, slots=True)
class Ref:
    """**全量寻址**的引用（判据 #7）。

    ``Ref`` 自带条目内容，``record.get(ref)`` 不需要沿父链回溯。
    但这并不意味着"Ref 是内容哈希"——同一个内容可能被追加两次，
    两次是不同的记录。所以 ``ref`` 字段指的是内容，``seq`` 才区分记录。

    ``seq`` 为 ``None`` 时表示"我还不知道它是第几条"，
    只用于尚未落库的引用（例如快照里对"上一条"的指认）。
    """

    ref: str
    seq: int | None = None

    def __str__(self) -> str:
        return self.ref if self.seq is None else f"{self.ref}:{self.seq}"


@dataclass(frozen=True, slots=True)
class Snapshot:
    """**同一时刻**的信息（判据 #5）。

    - 时钟来自快照，**不引入独立定时器**（``module-interfaces.md`` §2.3）
    - 外部世界的信息与本地快照**属同一时刻**
    - 可序列化、可重放、幂等

    ``version`` 是版本管理的指认；``now`` 是快照时钟（不是系统时钟）。
    """

    version: str
    """这个快照对应的版本。空串表示"还没有版本"。"""

    tick: int
    """产生这个快照的第几拍。"""

    now: float
    """快照时钟读数。**由 ``tick(now)`` 传入，不由节拍器自己取。**"""

    head: Ref | None
    """记录面当时的 head。``None`` 表示记录还是空的。"""

    seals: tuple[tuple[str, str], ...] = ()
    """外部世界的只读封印（``(名字, 指纹)``），供重放校验。

    **这是外部信息进入节拍器的唯一形态**：一个指纹，不是内容本身。
    """

    def __post_init__(self) -> None:
        object.__setattr__(self, "seals", tuple(sorted(self.seals)))

    @property
    def identity(self) -> str:
        """快照指纹。**任何操作引用的是这个值。**"""
        return digest(
            {
                "version": self.version,
                "tick": self.tick,
                "now": self.now,
                "head": None if self.head is None else str(self.head),
                "seals": list(self.seals),
            }
        )

    def to_json(self) -> dict[str, Any]:
        return {
            "version": self.version,
            "tick": self.tick,
            "now": self.now,
            "head": None if self.head is None else str(self.head),
            "seals": [list(s) for s in self.seals],
        }

    @classmethod
    def from_json(cls, data: Mapping[str, Any]) -> Snapshot:
        head = data.get("head")
        return cls(
            version=str(data["version"]),
            tick=int(data["tick"]),
            now=float(data["now"]),
            head=None if head is None else _parse_ref(str(head)),
            seals=tuple((str(a), str(b)) for a, b in data.get("seals", ())),
        )


def _parse_ref(text: str) -> Ref:
    ref, _, seq = text.partition(":")
    return Ref(ref=ref, seq=int(seq) if seq else None)


# --------------------------------------------------------------------------
# 记录面的单元
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Provenance:
    """谁、何时、因何（``module-interfaces.md`` §4.2 ``blame``）。

    ``actor`` 是**人类 / 模型 / 工具**之一，三者**无歧视**——
    这个字段不是权限判断，只是出处。
    """

    actor: str
    """``human`` | ``model`` | ``tool`` | 其他明确标识。"""

    snapshot: str
    """写入时引用的快照指纹（判据 #5）。"""

    why: str = ""
    """因何写入。**空串表示"没写理由"，不是"理由为空"。**"""


@dataclass(frozen=True, slots=True)
class Evidence:
    """**可指认的证据**。

    单独成类型，是为了让判据 #3 在**类型层面**成立：
    操作的结果（``Result``）不能直接被当成证据。
    ``kind`` + ``payload`` 说明这是哪一类证据；``snapshot`` 是它成立时所处的时刻。
    """

    kind: str
    """证据的种类，例如 ``"command-exit"``、``"human-approval"``、``"link-check"``。"""

    payload: str
    """证据本体。**必须是可复现的**：别人拿着它应当能自己核对。"""

    snapshot: str
    """证据产生时引用的快照指纹。"""


@dataclass(frozen=True, slots=True)
class Entry:
    """**不可变**条目（判据 #14）。

    改条目的唯一方式是 ``record.edit()``：它产生**新条目**，旧条目不变。
    """

    ref: Ref
    seq: int
    status: Status
    payload: str
    """条目本体。**必填**——不允许只有标题没有内容。"""

    provenance: Provenance
    supersedes: Ref | None = None
    """这一条取代了哪一条。被取代的那条状态转 ``SUPERSEDED``，**但不删除**（#9）。"""

    verified_by: Ref | None = None
    """被哪条证据验证过。``None`` 表示还没有（#1：提案不是事实）。"""


# --------------------------------------------------------------------------
# 事件面
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Proposal:
    """模型的产出。**按定义它不是事实**（判据 #1）。

    它与 ``Entry`` 是**两个类型**，不能隐式互转——
    要变成条目，必须经 ``record.append``；要变成"已验证"，必须经 ``record.verify``。
    """

    context: tuple[str, ...]
    """产生这个提案的上下文标识。集合要视作无顺序语义（判据 #11）。"""

    body: str
    model: str = ""


@dataclass(frozen=True, slots=True)
class Request:
    """节拍器对外宣告的"这一拍需要某类信息"（``module-interfaces.md`` §2.2）。

    **节拍器只产生 ``Request``，不执行 I/O。**
    """

    id: str
    kind: Kind
    snapshot: str
    """发请求时引用的快照指纹。结果回来时必须对得上（判据 #5）。"""

    spec: Mapping[str, Any] = field(default_factory=dict)

    def __hash__(self) -> int:  # spec 是 dict，不能直接 hash
        return hash((self.id, self.kind.value, self.snapshot))


@dataclass(frozen=True, slots=True)
class Result:
    """I/O 结果。**不是证据**（判据 #3）。

    ``error`` 非空表示这一拍**失败了**——失败要显式交回，不能沉默。
    """

    request_id: str
    body: str = ""
    error: str | None = None

    @property
    def ok(self) -> bool:
        return self.error is None


@dataclass(frozen=True, slots=True)
class Tick:
    """一拍的结果。纯数据，可序列化。"""

    index: int
    now: float
    snapshot: Snapshot
    pending: tuple[Request, ...]
    """这一拍**待处理**的请求。可能为空。"""


@dataclass(frozen=True, slots=True)
class MetronomeState:
    """节拍器的全部状态。**可序列化、可重放**（``module-interfaces.md`` §2.2）。"""

    index: int
    now: float
    snapshot: Snapshot
    requests: tuple[tuple[str, RequestStatus, Kind, str], ...]
    """``(id, status, kind, snapshot)``——**不含 body**，body 不进节拍器。"""

    delivered: int
    """已回来的结果数。**不等于成功数**——成功与否属于记录面。"""

    def to_json(self) -> dict[str, Any]:
        return {
            "index": self.index,
            "now": self.now,
            "snapshot": self.snapshot.to_json(),
            "requests": [
                {"id": r[0], "status": r[1].value, "kind": r[2].value, "snapshot": r[3]}
                for r in self.requests
            ],
            "delivered": self.delivered,
        }
