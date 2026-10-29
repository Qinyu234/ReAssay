"""判据：**前置逻辑——截取、切分、截断。**

> 用户 2026-10-25：**"注意的是指令的数量每个文件可能不是一致的，
> 因为现代文件系统的完整性，所以前置逻辑，特别是模型返回内容如何截取"**
> 确认：**定位 + 切分 + 截断，三件事都要。**

这三件事都发生在**指令进入系统之前**。
进去之后就是"指令"，不该再回头关心它原来长什么样。
"""

from __future__ import annotations

import json

import pytest

from reassay.io_gate import (
    PreprocessError,
    default_registry,
    parse_instructions,
    slice_text,
)
from reassay.types import Kind, Slicing


# ------------------------------------------------------------ 定位


def test_locate_takes_only_the_region() -> None:
    """**返回里前面有解释性文字**，只取标记之间。"""
    raw = "我先想了想，然后给出方案：\n```\n指令\n```\n以上就是方案。"
    assert slice_text(raw, Slicing(locate="```", split="")) == ["指令"]


def test_locate_without_marker_takes_whole_text() -> None:
    """``locate=""`` → 整段都是指令。"""
    assert slice_text("一整段", Slicing(locate="", split="")) == ["一整段"]


def test_missing_marker_is_an_error_not_empty() -> None:
    """**"找不到指令区域"不等于"没有指令"。**

    混在一起的话，模型返回格式错乱会被当成"这轮没有指令"——
    静默吞掉。
    """
    with pytest.raises(PreprocessError, match="找不到成对的标记"):
        slice_text("没有标记的一段文字", Slicing(locate="```", split=""))


def test_unpaired_marker_is_an_error() -> None:
    with pytest.raises(PreprocessError, match="成对"):
        slice_text("```\n只开不合", Slicing(locate="```", split=""))


# ------------------------------------------------------------ 切分


def test_split_produces_multiple_chunks() -> None:
    raw = "```\n一\n二\n三\n```"
    assert slice_text(raw, Slicing(locate="```", split="\n")) == ["一", "二", "三"]


def test_blank_chunks_are_dropped() -> None:
    raw = "```\n一\n\n\n二\n```"
    assert slice_text(raw, Slicing(locate="```", split="\n")) == ["一", "二"]


def test_empty_split_means_one_chunk() -> None:
    raw = "```\n一整条\n```"
    assert slice_text(raw, Slicing(locate="```", split="")) == ["一整条"]


def test_custom_separator() -> None:
    raw = "<!-- -->\nA\n---\nB\n<!-- -->"
    chunks = slice_text(raw, Slicing(locate="<!-- -->", split="\n---\n"))
    assert chunks == ["A", "B"]


# ------------------------------------------------------------ 截断


def test_oversized_chunk_is_rejected() -> None:
    """**超限就拒绝，不静默截断。**

    静默截断会让"说了一半的指令"被当成完整指令执行——
    那比报错危险得多。
    """
    big = "x" * 100
    with pytest.raises(PreprocessError, match="超过上限"):
        slice_text(big, Slicing(locate="", split="", max_bytes=50))


def test_just_under_limit_passes() -> None:
    s = "x" * 50
    assert slice_text(s, Slicing(locate="", split="", max_bytes=50)) == [s]


def test_limit_counts_bytes_not_characters() -> None:
    """中文一个字符 3 字节——**上限按字节算**。"""
    chinese = "中" * 10          # 30 字节
    with pytest.raises(PreprocessError):
        slice_text(chinese, Slicing(locate="", split="", max_bytes=20))
    assert slice_text(chinese, Slicing(locate="", split="", max_bytes=30))


# ------------------------------------------------------------ 解析


def _chunks(*rows: dict) -> list[str]:
    return [json.dumps(r, ensure_ascii=False) for r in rows]


def test_parse_makes_instructions() -> None:
    chunks = _chunks(
        {"verb": "read", "target": "docs/a.md"},
        {"verb": "write", "target": "docs/b.md", "arg": {"content": "x"}},
    )
    got = parse_instructions(
        chunks,
        start_seq=0,
        registry=default_registry(),
        origin=Kind.MODEL,
        seen_at=1.0,
        user_id="developer",
    )
    assert [i.seq for i in got] == [1, 2]
    assert got[0].verb.value == "read"
    assert got[1].arg["content"] == "x"


def test_parse_rejects_unregistered_verb() -> None:
    """**未知动词在执行前就拒绝**——等执行时才发现，记录已经脏了。"""
    chunks = _chunks({"verb": "teleport", "target": "docs/a.md"})
    with pytest.raises(PreprocessError, match="未注册的指令"):
        parse_instructions(
            chunks,
            start_seq=0,
            registry=default_registry(),
            origin=Kind.MODEL,
            seen_at=1.0,
            user_id="developer",
        )


def test_parse_rejects_bad_json() -> None:
    with pytest.raises(PreprocessError, match="不是合法 JSON"):
        parse_instructions(
            ["不是 json"],
            start_seq=0,
            registry=default_registry(),
            origin=Kind.MODEL,
            seen_at=1.0,
            user_id="developer",
        )


def test_parse_carries_seen_at_from_each_row() -> None:
    """每行可以带自己的 ``seen_at``——**上游看到它的时刻**。"""
    chunks = _chunks(
        {"verb": "read", "target": "a", "seen_at": 10.0},
        {"verb": "read", "target": "b", "seen_at": 20.0},
    )
    got = parse_instructions(
        chunks,
        start_seq=0,
        registry=default_registry(),
        origin=Kind.MODEL,
        seen_at=0.0,
        user_id="developer",
    )
    assert [i.seen_at for i in got] == [10.0, 20.0]


def test_parse_falls_back_to_the_batch_seen_at() -> None:
    chunks = _chunks({"verb": "read", "target": "a"})
    got = parse_instructions(
        chunks,
        start_seq=0,
        registry=default_registry(),
        origin=Kind.MODEL,
        seen_at=77.0,
        user_id="developer",
    )
    assert got[0].seen_at == 77.0


def test_parse_defaults_user_id_to_developer() -> None:
    """用户 2026-10-25：**"user_id 先保留 developer"**。"""
    chunks = _chunks({"verb": "read", "target": "a"})
    got = parse_instructions(
        chunks,
        start_seq=0,
        registry=default_registry(),
        origin=Kind.MODEL,
        seen_at=0.0,
        user_id="developer",
    )
    assert got[0].user_id == "developer"


def test_parse_respects_row_user_id() -> None:
    chunks = _chunks({"verb": "read", "target": "a", "user_id": "alice"})
    got = parse_instructions(
        chunks,
        start_seq=0,
        registry=default_registry(),
        origin=Kind.MODEL,
        seen_at=0.0,
        user_id="developer",
    )
    assert got[0].user_id == "alice"
