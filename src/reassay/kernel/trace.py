"""W3C Trace Context 的最小实现。

**抄的是格式，不是实现。** 规范（W3C Trace Context Level 1）规定：

```text
traceparent = version "-" trace-id "-" parent-id "-" trace-flags
              2HEXDIG    32HEXDIG     16HEXDIG     2HEXDIG
```

这一版只接受 `version=00`，因为更高版本允许追加字段，而我们没有消费方。
这是实现范围，不是规范结论；将来要接 OTel 时按规范放宽。
"""

from __future__ import annotations

import re
import secrets
from dataclasses import dataclass

__all__ = ["TraceContext", "InvalidTraceContext"]

_TRACE_ID = re.compile(r"^[0-9a-f]{32}$")
_SPAN_ID = re.compile(r"^[0-9a-f]{16}$")
_FLAGS = re.compile(r"^[0-9a-f]{2}$")

_ZERO_TRACE = "0" * 32
_ZERO_SPAN = "0" * 16


class InvalidTraceContext(ValueError):
    """`traceparent` 不合法。**不修正、不猜测、不补零。**"""


@dataclass(frozen=True, slots=True)
class TraceContext:
    """一条因果链上的位置。

    `trace_id` 标识整条链，`span_id` 标识当前这一步。子步骤沿用 `trace_id`，
    换一个新的 `span_id`——这样"谁导致谁"不靠时间戳猜。
    """

    trace_id: str
    span_id: str
    flags: str = "01"
    version: str = "00"

    def __post_init__(self) -> None:
        if self.version != "00":
            raise InvalidTraceContext(f"不支持的 traceparent 版本 {self.version!r}。")
        if _TRACE_ID.fullmatch(self.trace_id) is None:
            raise InvalidTraceContext(
                f"trace_id 必须是 32 位小写十六进制，收到 {self.trace_id!r}。"
            )
        if _SPAN_ID.fullmatch(self.span_id) is None:
            raise InvalidTraceContext(
                f"span_id 必须是 16 位小写十六进制，收到 {self.span_id!r}。"
            )
        if _FLAGS.fullmatch(self.flags) is None:
            raise InvalidTraceContext(
                f"trace-flags 必须是 2 位小写十六进制，收到 {self.flags!r}。"
            )
        if self.trace_id == _ZERO_TRACE:
            raise InvalidTraceContext("trace_id 不能全零。")
        if self.span_id == _ZERO_SPAN:
            raise InvalidTraceContext("span_id 不能全零。")

    @classmethod
    def parse(cls, header: str) -> TraceContext:
        """解析 `traceparent`。**长度或字段不对就拒绝。**"""
        parts = header.split("-")
        if len(parts) != 4:
            raise InvalidTraceContext(
                f"traceparent 应有 4 段，收到 {len(parts)} 段：{header!r}。"
            )
        version, trace_id, span_id, flags = parts
        return cls(trace_id=trace_id, span_id=span_id, flags=flags, version=version)

    def to_header(self) -> str:
        return f"{self.version}-{self.trace_id}-{self.span_id}-{self.flags}"

    def child(self, span_id: str | None = None) -> TraceContext:
        """同一条链上的下一步。**新 span，旧 trace。**"""
        return TraceContext(
            trace_id=self.trace_id,
            span_id=span_id if span_id is not None else _new_span_id(),
            flags=self.flags,
        )

    @classmethod
    def new(
        cls,
        *,
        trace_id: str | None = None,
        span_id: str | None = None,
        flags: str = "01",
    ) -> TraceContext:
        """开一条新链。参数可注入，便于测试与重放。"""
        return cls(
            trace_id=trace_id if trace_id is not None else _new_trace_id(),
            span_id=span_id if span_id is not None else _new_span_id(),
            flags=flags,
        )


def _new_trace_id() -> str:
    value = secrets.token_hex(16)
    # 概率可忽略，但"全零非法"是规范要求，不能靠概率。
    return value if value != _ZERO_TRACE else _new_trace_id()


def _new_span_id() -> str:
    value = secrets.token_hex(8)
    return value if value != _ZERO_SPAN else _new_span_id()
