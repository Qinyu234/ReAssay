"""W3C traceparent：格式按规范，非法值不修正。"""

from __future__ import annotations

import pytest

from reassay.kernel.trace import InvalidTraceContext, TraceContext

TRACE = "4bf92f3577b34da6a3ce929d0e0e4736"
SPAN = "00f067aa0ba902b7"


def test_round_trip() -> None:
    header = f"00-{TRACE}-{SPAN}-01"
    ctx = TraceContext.parse(header)
    assert ctx.trace_id == TRACE
    assert ctx.span_id == SPAN
    assert ctx.flags == "01"
    assert ctx.to_header() == header


def test_child_keeps_trace_and_changes_span() -> None:
    parent = TraceContext(trace_id=TRACE, span_id=SPAN)
    child = parent.child("b7ad6b7169203331")
    assert child.trace_id == parent.trace_id
    assert child.span_id == "b7ad6b7169203331"
    assert child.to_header() != parent.to_header()


def test_child_can_generate_span() -> None:
    parent = TraceContext(trace_id=TRACE, span_id=SPAN)
    child = parent.child()
    assert child.trace_id == TRACE
    assert child.span_id != SPAN


def test_new_is_valid() -> None:
    ctx = TraceContext.new()
    assert TraceContext.parse(ctx.to_header()) == ctx


def test_new_accepts_injected_ids() -> None:
    ctx = TraceContext.new(trace_id=TRACE, span_id=SPAN, flags="00")
    assert ctx.to_header() == f"00-{TRACE}-{SPAN}-00"


@pytest.mark.parametrize(
    "header",
    [
        f"01-{TRACE}-{SPAN}-01",  # 版本不支持
        f"00-{TRACE}-{SPAN}",  # 段数不够
        f"00-{TRACE}-{SPAN}-01-extra",
        f"00-{TRACE.upper()}-{SPAN}-01",  # 大写
        f"00-{'0' * 32}-{SPAN}-01",  # trace 全零
        f"00-{TRACE}-{'0' * 16}-01",  # span 全零
        f"00-{TRACE}-{SPAN}-1",  # flags 长度
        f"00-{TRACE}-{SPAN}-zz",
    ],
)
def test_invalid_headers_are_rejected(header: str) -> None:
    with pytest.raises(InvalidTraceContext):
        TraceContext.parse(header)


def test_no_zero_padding_or_repair() -> None:
    with pytest.raises(InvalidTraceContext):
        TraceContext(trace_id="abc", span_id=SPAN)
