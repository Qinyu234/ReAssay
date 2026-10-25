"""I/O 入口（io_gate）—— **唯一的外部接触点**。

对应 ``module-interfaces.md`` §3。这是用户那条方法论的落点：

> **"对于节拍器需要运行时时序，我建议参考 OS，让 I/O 在特定文件中发生。"**

OS 的做法：内核不直接做 I/O，所有 I/O 收敛到 syscall 门。
这里的对应：**节拍器不直接接触外部世界，所有接触收敛到这个模块。**

本文件里**一个真实的 I/O 都没有**。这是刻意的：
``FakeGate`` 让整个核心可以在完全不接触文件系统 / 网络 / 进程的情况下跑测试。
真实实现（``RealGate``）留给下一步——它需要的每一样东西（HTTP、子进程、git）
都属于"特定环境、特定配置"，不该混进核心。
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Iterable, Protocol, runtime_checkable

from .types import Kind, Request, Result

__all__ = ["Gate", "Channel", "FakeGate", "FakeChannel", "GateClosed"]


class GateClosed(Exception):
    """对已关闭的通道发请求。**断开即停**——不排队、不重连。"""


@runtime_checkable
class Channel(Protocol):
    """一条 I/O 通道。对应 ``module-interfaces.md`` §3.2。

    **通道不持有状态判断**——它只负责"把请求送出去"和"把结果取回来"。
    """

    kind: Kind

    def send(self, request: Request) -> None:
        """发出请求。**同步返回，不代表完成**——完成通过 ``poll`` 取回。"""
        ...

    def poll(self) -> list[Result]:
        """取回已完成的结果。可能为空列表。**空列表 ≠ 失败**。"""
        ...

    def close(self) -> None:
        """断开。断开之后 ``send`` 必须抛 ``GateClosed``。"""
        ...


@runtime_checkable
class Gate(Protocol):
    """入口本身。只负责按类开通道。"""

    def open(self, kind: Kind, config: dict[str, object] | None = None) -> Channel:
        ...

    def close(self, channel: Channel) -> None:
        ...


# --------------------------------------------------------------------------
# 假入口——本版唯一的实现
# --------------------------------------------------------------------------


@dataclass
class FakeChannel:
    """内存通道。**不做任何 I/O**，用于测试节拍器。

    它的价值在于让"节拍器零 I/O"这条约束**可验证**：
    把 ``FakeGate`` 塞给节拍器，节拍器必须照常工作；
    反之如果节拍器里藏了 I/O，测试就会失败或需要真实环境。
    """

    kind: Kind
    sent: list[Request] = field(default_factory=list)
    _inbox: list[Result] = field(default_factory=list)
    closed: bool = False

    def send(self, request: Request) -> None:
        if self.closed:
            raise GateClosed(f"{self.kind.value} 通道已关闭。")
        if request.kind is not self.kind:
            raise ValueError(
                f"请求种类 {request.kind.value} 与通道种类 {self.kind.value} 不符。"
            )
        self.sent.append(request)

    def poll(self) -> list[Result]:
        out, self._inbox[:] = list(self._inbox), []
        return out

    def close(self) -> None:
        self.closed = True
        self._inbox.clear()

    # 测试用的手：模拟"外部世界回来了"
    def reply(self, request: Request, body: str = "", error: str | None = None) -> None:
        """模拟一份结果回来。**这是测试用的手，真实 gate 没有这个。**"""
        self._inbox.append(
            Result(request_id=request.id, body=body, error=error)
        )

    def reply_all(self, bodies: Iterable[str] | None = None) -> None:
        """对已发出的每一条请求回一份空结果。"""
        items = list(bodies) if bodies is not None else [""] * len(self.sent)
        for request, body in zip(self.sent, items, strict=False):
            self.reply(request, body=body)


class FakeGate:
    """内存入口。按 ``Kind`` 自动建通道，通道保持打开。"""

    def __init__(self) -> None:
        self._channels: dict[Kind, FakeChannel] = {}

    def open(self, kind: Kind, config: dict[str, object] | None = None) -> FakeChannel:
        channel = self._channels.get(kind)
        if channel is None or channel.closed:
            channel = FakeChannel(kind=kind)
            self._channels[kind] = channel
        return channel

    def close(self, channel: Channel) -> None:
        channel.close()

    @property
    def channels(self) -> dict[Kind, FakeChannel]:
        return dict(self._channels)

    def sent(self, kind: Kind) -> list[Request]:
        channel = self._channels.get(kind)
        return [] if channel is None else list(channel.sent)
