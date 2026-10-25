"""节拍器（metronome）—— **纯时序决策器，内部零 I/O**。

对应 ``module-interfaces.md`` §2。这是用户点名的第一件事：

> **"Scion 很有可能是最需要先执行的，因为这个是全局的抽象。"**

## 本模块的纪律

**这个文件里不允许出现 ``open`` / ``socket`` / ``subprocess`` / ``pathlib`` / ``httpx``。**
不是靠自觉——``tests/test_metronome.py`` 会静态检查这个文件的 import。
理由：只要有一条 I/O 漏进来，"节拍器可脱离真实 I/O 测试"就不再成立，
而那是用户 OS 类比的全部意义。

## 它怎么和外面的世界打交道

```text
        request(kind, spec)                 ← 节拍器宣告"我这一拍需要什么"
              │  （只记下来，不执行）
              ▼
        pending ──── 调用方取走 ────→  io_gate.send(...)   ← I/O 在这里发生
              ▲
              │  （结果回来）
        deliver(Request, Result)            ← 唯一的回流口
```

节拍器**不知道** I/O 怎么做的、做了多久、有没有超时。
它只知道：这一拍有哪些请求没回来。
"""

from __future__ import annotations

import uuid
from dataclasses import dataclass
from typing import Any, Iterable, Mapping

from .types import (
    Kind,
    MetronomeState,
    Request,
    RequestStatus,
    Result,
    Snapshot,
    Tick,
)

__all__ = ["Metronome", "StaleResult", "UnknownRequest"]


class UnknownRequest(Exception):
    """``deliver`` 的请求 id 不认识。"""


class StaleResult(Exception):
    """结果走错了通道。

    判据 #5 落地在别处：**快照指认不进请求不出的判断**。
    这里只挡一件事——请求还没 ``mark_sent`` 就被 ``deliver``，
    说明它要么从未出去、要么已经回来过一次。
    """


@dataclass(slots=True)
class _Pending:
    request: Request
    status: RequestStatus


class Metronome:
    """纯时序决策器。

    **它持有什么**：拍号、快照时钟、待处理请求的登记。
    **它不持有**：任何 I/O 句柄、任何外部世界的内容、任何权限判断。

    **它不知道"成功"是什么意思**——``deliver`` 只记录"结果回来了"，
    结果好不好由记录面判定（判据 #3：行动不是成功的证据）。
    """

    def __init__(self, *, version: str = "", seals: Mapping[str, str] | None = None):
        self._index = 0
        self._now = 0.0
        self._version = version
        self._seals = tuple(sorted((seals or {}).items()))
        self._pending: dict[str, _Pending] = {}
        self._delivered = 0
        self._head: Any = None
        self._ticked = False

    # ------------------------------------------------------------------ 拍

    def tick(self, now: float, *, head: Any = None) -> Tick:
        """推进一拍。

        ``now`` 是**快照时钟**，不是系统时钟——由调用方给，节拍器不取时间。
        这正是"零 I/O"的直接后果：它连时钟都不自己读。

        ``head`` 由调用方从记录面取来，节拍器不自己去读记录面（那也是一次接触）。
        """
        if now < self._now:
            raise ValueError(
                f"快照时钟不能倒退：上一拍 now={self._now}，这一拍 now={now}。"
                "时钟倒退意味着快照不可重放。"
            )
        self._index += 1
        self._now = now
        self._ticked = True
        if head is not None:
            self._head = head

        snapshot = Snapshot(
            version=self._version,
            tick=self._index,
            now=now,
            head=self._head,
            seals=self._seals,
        )
        return Tick(
            index=self._index,
            now=now,
            snapshot=snapshot,
            pending=tuple(p.request for p in self._pending.values()
                          if p.status is RequestStatus.QUEUED),
        )

    def snapshot(self) -> Snapshot:
        """当前快照的指认。**任何操作必须引用它**（判据 #5）。"""
        return Snapshot(
            version=self._version,
            tick=self._index,
            now=self._now,
            head=self._head,
            seals=self._seals,
        )

    # --------------------------------------------------------------- 请求

    def request(self, kind: Kind, spec: Mapping[str, Any] | None = None) -> Request:
        """声明"这一拍需要某类信息"。**不执行 I/O，只登记。**"""
        snapshot = self.snapshot()
        req = Request(
            id=uuid.uuid4().hex[:12],
            kind=kind,
            snapshot=snapshot.identity,
            spec=dict(spec or {}),
        )
        self._pending[req.id] = _Pending(request=req, status=RequestStatus.QUEUED)
        return req

    def mark_sent(self, requests: Iterable[Request]) -> None:
        """标记这些请求已交给 ``io-gate``。

        **节拍器不需要 gate**——它只是被告知"发出去了"。
        这使得节拍器与 gate 之间**只有数据依赖，没有引用依赖**。
        """
        for req in requests:
            p = self._pending.get(req.id)
            if p is not None and p.status is RequestStatus.QUEUED:
                p.status = RequestStatus.IN_FLIGHT

    def deliver(self, request: Request, result: Result) -> Tick:
        """把 I/O 结果送回。**这是 I/O 回到节拍器的唯一入口。**"""
        if result.request_id != request.id:
            raise UnknownRequest(
                f"结果指向 {result.request_id}，但请求是 {request.id}——不许张冠李戴。"
            )
        p = self._pending.get(request.id)
        if p is None:
            raise UnknownRequest(f"没有登记过的请求 {request.id}。")
        if p.status is not RequestStatus.IN_FLIGHT:
            raise ValueError(
                f"请求 {request.id} 还没被 mark_sent 就 deliver 了。"
                "节拍器需要先知道它发出去了，否则无法判断它是回来还是从未出去。"
            )

        p.status = (
            RequestStatus.DELIVERED if result.ok else RequestStatus.FAILED
        )
        self._delivered += 1
        return Tick(
            index=self._index,
            now=self._now,
            snapshot=self.snapshot(),
            pending=self.pending(),
        )

    def pending(self) -> tuple[Request, ...]:
        """还没回来的请求。"""
        return tuple(
            p.request
            for p in self._pending.values()
            if p.status in (RequestStatus.QUEUED, RequestStatus.IN_FLIGHT)
        )

    # --------------------------------------------------------------- 状态

    def state(self) -> MetronomeState:
        """可序列化，可重放（``module-interfaces.md`` §2.2）。

        **不含 body**：外部世界的返回内容不进节拍器。
        """
        return MetronomeState(
            index=self._index,
            now=self._now,
            snapshot=self.snapshot(),
            requests=tuple(
                (p.request.id, p.status, p.request.kind, p.request.snapshot)
                for p in self._pending.values()
            ),
            delivered=self._delivered,
        )

    @property
    def index(self) -> int:
        return self._index

    def __repr__(self) -> str:
        return (
            f"Metronome(index={self._index}, now={self._now}, "
            f"pending={len(self.pending())}, delivered={self._delivered})"
        )
