"""记录-重放：原始 wire 字节、attempt 键、三粒度报告。"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.replay import (
    ReplayConflict,
    ReplayMiss,
    ReplayStore,
    canonical_json,
    compare_wire,
    default_decision,
    default_tools,
    record_call,
    replay_call,
    replay_key,
)


def _request() -> bytes:
    return canonical_json({"model": "test", "messages": [{"role": "user", "content": "hi"}]})


def test_record_then_replay_returns_exact_bytes(tmp_path: Path) -> None:
    store = ReplayStore(tmp_path / "wire.jsonl")
    request = _request()
    response = b'{"choices":[{"finish_reason":"stop"}]}'
    recorded = record_call(
        store,
        request,
        lambda wire: response,
        snapshot="s1",
        provider="test",
        now=1.0,
    )
    assert recorded == response
    assert replay_call(store, request) == response


def test_attempt_is_part_of_the_key(tmp_path: Path) -> None:
    store = ReplayStore(tmp_path / "wire.jsonl")
    request = _request()
    record_call(store, request, lambda wire: b"first", snapshot="s1")
    record_call(store, request, lambda wire: b"second", snapshot="s1", attempt=2)
    assert replay_call(store, request) == b"first"
    assert replay_call(store, request, attempt=2) == b"second"
    assert replay_key(request, attempt=1) != replay_key(request, attempt=2)


def test_missing_record_is_explicit(tmp_path: Path) -> None:
    store = ReplayStore(tmp_path / "wire.jsonl")
    with pytest.raises(ReplayMiss):
        replay_call(store, _request())


def test_same_key_different_response_is_a_conflict(tmp_path: Path) -> None:
    store = ReplayStore(tmp_path / "wire.jsonl")
    request = _request()
    record_call(store, request, lambda wire: b"one", snapshot="s1")
    with pytest.raises(ReplayConflict):
        record_call(store, request, lambda wire: b"two", snapshot="s1")


def test_reloaded_store_keeps_bytes(tmp_path: Path) -> None:
    path = tmp_path / "wire.jsonl"
    store = ReplayStore(path)
    request = _request()
    payload = b"\x00\xffbinary"
    record_call(store, request, lambda wire: payload, snapshot="s1")
    reopened = ReplayStore(path)
    assert replay_call(reopened, request) == payload


def test_compare_wire_reports_three_levels() -> None:
    recorded = json.dumps(
        {
            "choices": [
                {
                    "finish_reason": "tool_calls",
                    "message": {
                        "tool_calls": [
                            {"function": {"name": "read"}},
                            {"function": {"name": "write"}},
                        ]
                    },
                }
            ]
        }
    ).encode()
    fresh_same_decision = json.dumps(
        {
            "choices": [
                {
                    "finish_reason": "tool_calls",
                    "message": {
                        "tool_calls": [
                            {"function": {"name": "read"}},
                            {"function": {"name": "write"}},
                        ]
                    },
                }
            ],
            "n": 2,
        }
    ).encode()
    report = compare_wire(
        recorded, fresh_same_decision, decision=default_decision, tools=default_tools
    )
    assert not report.exact
    assert report.final_decision
    assert report.tool_sequence

    fresh_other = json.dumps(
        {
            "choices": [
                {
                    "finish_reason": "stop",
                    "message": {
                        "tool_calls": [{"function": {"name": "read"}}]
                    },
                }
            ]
        }
    ).encode()
    other = compare_wire(
        recorded, fresh_other, decision=default_decision, tools=default_tools
    )
    assert not other.exact
    assert not other.final_decision
    assert not other.tool_sequence
