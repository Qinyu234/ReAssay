"""`experiment.py`：拟合数据 → 模式事件流。

## 这一层测什么

它**不碰内核、不碰盘**，所以每一个断言都能直接指向一条判据：

- 间隔是不是"时间 diff"（相对上一条），而不是平均分摊；
- 时间倒流被拒，而不是被静默取绝对值；
- tick 默认开启（"不写 tick 的并发逻辑很麻烦"）；
- benchmark 的字段别名认得出来，但**不猜语义**（不拿 expected/answer 当判据）。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.emitter import Axis, EventKind
from reassay.kernel.experiment import (
    FitError,
    from_benchmark,
    from_rows,
    from_script,
    load,
)


def _kinds(emitter) -> list[str]:
    return [event.kind.value for event in emitter.events]


def _deltas(emitter) -> list[int]:
    return [event.delta_ns for event in emitter.events if event.kind is EventKind.ACT]


# ------------------------------------------------------------------ 间隔


def test_first_delta_is_zero_and_gaps_are_from_at() -> None:
    """**时间 diff**：相邻两条的差，不是平均分摊。"""
    emitter = from_rows(
        [
            {"command": "a", "at": 100.0},
            {"command": "b", "at": 103.0},
            {"command": "c", "at": 104.5},
        ]
    )

    assert _deltas(emitter) == [0, 3_000_000_000, 1_500_000_000]


def test_explicit_delta_ms_wins_over_at() -> None:
    emitter = from_rows(
        [
            {"command": "a", "at": 100.0},
            {"command": "b", "at": 200.0, "delta_ms": 5},
        ]
    )

    assert _deltas(emitter) == [0, 5_000_000]


def test_missing_timing_gives_zero_not_a_guess() -> None:
    """没有间隔信息时记 0。**抹平间隔是一个决定，不该由这里替调用方做。**"""
    emitter = from_rows([{"command": "a"}, {"command": "b"}])

    assert _deltas(emitter) == [0, 0]


def test_backwards_time_is_refused_not_absolutised() -> None:
    """时间倒流说明这份数据不是一条时间线；取绝对值会把它伪装成合法的。"""
    with pytest.raises(FitError, match="更早"):
        from_rows([{"command": "a", "at": 100.0}, {"command": "b", "at": 99.0}])


def test_absurdly_large_gap_is_still_linear_time() -> None:
    emitter = from_rows([{"command": "a", "at": 0.0}, {"command": "b", "at": 1e9}])

    assert _deltas(emitter)[1] == 10**18


# ------------------------------------------------------------------ 合法性


def test_empty_dataset_is_refused() -> None:
    with pytest.raises(FitError, match="空的"):
        from_rows([])


@pytest.mark.parametrize("bad", ["", "   ", None, 42])
def test_missing_or_blank_command_is_refused(bad) -> None:
    with pytest.raises(FitError, match="command"):
        from_rows([{"command": bad}])


def test_non_numeric_timing_is_refused() -> None:
    with pytest.raises(FitError, match="必须是数字"):
        from_rows([{"command": "a", "at": "soon"}])


def test_negative_delta_ms_is_refused() -> None:
    with pytest.raises(FitError, match="不能是负的"):
        from_rows([{"command": "a"}, {"command": "b", "delta_ms": -1}])


def test_non_integer_tick_is_refused() -> None:
    with pytest.raises(FitError, match="tick"):
        from_rows([{"command": "a", "tick": "3"}])


def test_non_string_subject_is_refused() -> None:
    with pytest.raises(FitError, match="subject"):
        from_rows([{"command": "a", "subject": 7}])


def test_non_string_reason_is_refused() -> None:
    with pytest.raises(FitError, match="reason"):
        from_rows([{"command": "a", "reason": 7}])


def test_error_names_the_offending_index() -> None:
    """报错要指出**第几条**，否则一份长数据里根本找不出来。"""
    with pytest.raises(FitError, match="第 2 条"):
        from_rows([{"command": "a"}, {"command": ""}])


# ------------------------------------------------------------------ tick


def test_tick_is_on_by_default() -> None:
    """人类 2026-11-05：**"tick 是默认开启，因为不写 tick 的并发逻辑很麻烦。"**"""
    emitter = from_script(["write a.md hi"])

    assert _kinds(emitter) == ["raise", "act", "settle"]
    assert emitter.axis is Axis.TICK


def test_tick_can_be_explicitly_off() -> None:
    """拍不是核心概念；作者明确不要拍时要能关掉。"""
    emitter = from_script(["write a.md hi"], ticks=None)

    assert _kinds(emitter) == ["act"]


@pytest.mark.parametrize("zero", [None, 0])
def test_falsy_ticks_means_no_beats(zero) -> None:
    assert _kinds(from_script(["a"], ticks=zero)) == ["act"]


def test_repeated_ticks_repeat_the_whole_dataset() -> None:
    emitter = from_script(["a", "b"], ticks=2)

    assert _kinds(emitter) == [
        "raise", "act", "settle",
        "raise", "act", "settle",
        "raise", "act", "settle",
        "raise", "act", "settle",
    ]
    # seq 必须重排：`Emitter` 会检查它从 0 连续。
    assert [event.seq for event in emitter.events] == list(range(12))


def test_one_action_per_beat() -> None:
    """**一拍只能写一次。** 多条动作塞进一拍会让第二条起全是 `stale_snapshot`。"""
    emitter = from_script(["a", "b", "c"])

    assert _kinds(emitter) == [
        "raise", "act", "settle",
        "raise", "act", "settle",
        "raise", "act", "settle",
    ]


def test_negative_ticks_is_refused() -> None:
    with pytest.raises(FitError, match="正整数"):
        from_script(["a"], ticks=-1)


def test_refused_step_stays_a_refusal() -> None:
    """**被拒也是模式**：换成 ACT 会让"父线在这里被拒过"从场景里消失。"""
    emitter = from_rows(
        [{"command": "a", "refused": True, "reason": "not_causal"}]
    )

    act = [event for event in emitter.events if event.kind is EventKind.REFUSE]

    assert len(act) == 1
    assert act[0].reason == "not_causal"


def test_subject_is_carried_through() -> None:
    emitter = from_rows([{"command": "a", "subject": "model:x"}])

    assert [e.subject for e in emitter.events if e.kind is EventKind.ACT] == ["model:x"]


# ------------------------------------------------------------------ benchmark


def test_benchmark_accepts_a_bare_array() -> None:
    emitter = from_benchmark([{"command": "a"}])

    assert _deltas(emitter) == [0]


@pytest.mark.parametrize("key", ["cases", "tasks", "rows", "items"])
def test_benchmark_accepts_wrapped_arrays(key: str) -> None:
    emitter = from_benchmark({key: [{"command": "a"}]})

    assert _deltas(emitter) == [0]


@pytest.mark.parametrize("field", ["command", "prompt", "input", "question", "text"])
def test_benchmark_recognises_field_aliases(field: str) -> None:
    """爬来的 benchmark 字段名不会等你，要求先改名等于每次都要写适配脚本。"""
    emitter = from_benchmark([{field: "write a.md hi"}])

    act = [e for e in emitter.events if e.kind is EventKind.ACT]

    assert [e.command for e in act] == ["write a.md hi"]


def test_benchmark_does_not_treat_expected_as_the_command() -> None:
    """**不猜语义**：`expected` 是判分口径，不是要执行的动作。"""
    emitter = from_benchmark([{"command": "read a.md", "expected": "content"}])

    act = [e for e in emitter.events if e.kind is EventKind.ACT]

    assert [e.command for e in act] == ["read a.md"]


def test_benchmark_case_without_text_is_refused() -> None:
    with pytest.raises(FitError, match="第 1 个用例"):
        from_benchmark([{"expected": "x"}])


def test_benchmark_with_no_array_is_refused() -> None:
    with pytest.raises(FitError, match="找不到用例数组"):
        from_benchmark({"nope": []})


def test_benchmark_of_wrong_type_is_refused() -> None:
    with pytest.raises(FitError, match="必须是数组或对象"):
        from_benchmark("a string")


def test_benchmark_non_object_case_is_refused() -> None:
    with pytest.raises(FitError, match="不是对象"):
        from_benchmark(["just a string"])


def test_benchmark_keeps_timing_fields_when_present() -> None:
    emitter = from_benchmark(
        [{"command": "a", "delta_ms": 10}, {"command": "b", "delta_ms": 20}]
    )

    assert _deltas(emitter) == [0, 20_000_000]


# ------------------------------------------------------------------ load


def test_load_reads_json_document(tmp_path: Path) -> None:
    path = tmp_path / "x.json"
    path.write_text(json.dumps({"cases": [{"command": "a"}]}), encoding="utf-8")

    assert load(path) == {"cases": [{"command": "a"}]}


def test_load_reads_jsonl_even_with_json_extension(tmp_path: Path) -> None:
    """**按内容判，不看扩展名**：这两种后缀经常被用反。"""
    path = tmp_path / "x.json"
    path.write_text('{"command": "a"}\n{"command": "b"}\n', encoding="utf-8")

    assert load(path) == [{"command": "a"}, {"command": "b"}]


def test_load_skips_blank_lines_in_jsonl(tmp_path: Path) -> None:
    path = tmp_path / "x.jsonl"
    path.write_text('{"command": "a"}\n\n\n{"command": "b"}\n', encoding="utf-8")

    assert len(load(path)) == 2


def test_load_refuses_empty_file(tmp_path: Path) -> None:
    path = tmp_path / "x.json"
    path.write_text("", encoding="utf-8")

    with pytest.raises(FitError, match="空"):
        load(path)


def test_load_reports_the_line_number_on_bad_jsonl(tmp_path: Path) -> None:
    path = tmp_path / "x.jsonl"
    path.write_text('{"command": "a"}\nnot json\n', encoding="utf-8")

    with pytest.raises(FitError, match="第 2 行"):
        load(path)
