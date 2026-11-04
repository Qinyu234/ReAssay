"""**backtest 的拒错分支**：事实链读坏了要报，不许当成"没有观察"。

## 为什么单列一份

`_observations` / `_observation_artifacts` 的复杂度是 C(12)/C(13)，而它们
处理的是一份**可能被手改、被截断、被别的进程写了一半**的文件。
每个 `continue` 都是一个"这里读不懂，跳过"的决定——决定错了就会静默地
少钉一条观察，而 replay 看起来仍然"复现成功"。

用户 2026-10-25：**"mut 保证环都测试到。"**

两条纪律：

1. **读不懂的行跳过**（那是容错，不是错误）——但**要有用例证明它确实跳过**，
   而不是"恰好没跑到"。
2. **JSON 坏掉要抛**：整行不是 JSON 说明文件坏了，不是"这一行没用"。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.backtest import (
    _observation_artifacts,
    _observations,
    _read_jsonl,
)

WHOM = "model:branches"
SNAP = "a" * 32


def _write(path: Path, rows: list[str]) -> Path:
    path.write_text("\n".join(rows) + "\n", encoding="utf-8")
    return path


def _fact(**fields: object) -> str:
    """一条看起来像事实链记录的行。**payload 是 JSON 文本**（真实形状）。"""
    row = {
        "seq": 1,
        "kind": "observation",
        "subject": WHOM,
        "snapshot": SNAP,
        "trace_id": "t",
        "payload": json.dumps(
            {"capability": "read", "target": "docs/a.md", "artifact": "b" * 40}
        ),
        "at": 1.0,
        "previous": None,
        "digest": "d",
    }
    row.update(fields)
    return json.dumps(row, ensure_ascii=False)


# ---------------------------------------------------------------- _read_jsonl


def test_read_jsonl_skips_blank_lines(tmp_path: Path) -> None:
    path = _write(tmp_path / "a.jsonl", ["", '{"a":1}', "", '{"b":2}', ""])
    assert _read_jsonl(path) == [{"a": 1}, {"b": 2}]


def test_read_jsonl_of_a_missing_file_is_empty(tmp_path: Path) -> None:
    assert _read_jsonl(tmp_path / "nope.jsonl") == []


def test_read_jsonl_names_the_broken_line(tmp_path: Path) -> None:
    """**坏 JSON 要报出第几行**：不然一份几万行的表没法修。"""
    path = _write(tmp_path / "a.jsonl", ['{"a":1}', "{oops"])
    with pytest.raises(ValueError, match=":2"):
        _read_jsonl(path)


def test_read_jsonl_skips_non_object_rows(tmp_path: Path) -> None:
    """顶层是数组/数字的行不是记录，跳过。"""
    path = _write(tmp_path / "a.jsonl", ["[1,2]", "5", '"text"', '{"a":1}'])
    assert _read_jsonl(path) == [{"a": 1}]


# ---------------------------------------------------------------- _observations


def test_observations_turn_a_fact_into_an_event_row(tmp_path: Path) -> None:
    """**形状搬运**：事实行 → 事件源行，命令是 `能力 目标`。"""
    path = _write(tmp_path / "facts.jsonl", [_fact()])
    rows = _observations(path)
    assert len(rows) == 1
    assert rows[0]["command"] == "read docs/a.md"
    assert rows[0]["subject"] == WHOM
    assert rows[0]["at"] == 1.0
    # 事实链不记拍号，所以这里明确是 None，等 Emitter 按时刻归拍。
    assert rows[0]["tick"] is None


def test_observations_ignores_other_fact_kinds(tmp_path: Path) -> None:
    """**只认观察**：写与拒绝不该被当成事件源里的 act。"""
    path = _write(
        tmp_path / "facts.jsonl",
        [
            _fact(kind="execution"),
            _fact(kind="denial"),
            _fact(kind="verification"),
            _fact(),
        ],
    )
    assert len(_observations(path)) == 1


def test_observations_skips_a_payload_that_is_not_json(tmp_path: Path) -> None:
    """坏 `payload` **跳过这一行**，不影响整张表——一条坏记录不该让回测失败。"""
    path = _write(
        tmp_path / "facts.jsonl",
        [_fact(payload="{not json"), _fact()],
    )
    assert len(_observations(path)) == 1


def test_observations_skips_a_payload_that_is_not_an_object(tmp_path: Path) -> None:
    path = _write(tmp_path / "facts.jsonl", [_fact(payload="[1,2]"), _fact()])
    assert len(_observations(path)) == 1


def test_observations_skips_rows_without_capability_or_target(tmp_path: Path) -> None:
    """**缺字段就跳过**：上游会漏字段（[testing] §7.4），编一个默认值更坏。"""
    path = _write(
        tmp_path / "facts.jsonl",
        [
            _fact(payload=json.dumps({"target": "docs/a.md"})),
            _fact(payload=json.dumps({"capability": "read"})),
            _fact(payload=json.dumps({"capability": 5, "target": 6})),
            _fact(),
        ],
    )
    assert len(_observations(path)) == 1


def test_observations_of_a_missing_file_is_empty(tmp_path: Path) -> None:
    assert _observations(tmp_path / "nope.jsonl") == []


def test_observations_propagates_a_broken_line(tmp_path: Path) -> None:
    """整行不是 JSON **是错误**（文件坏了），与"某一行读不懂"不同。"""
    path = _write(tmp_path / "facts.jsonl", ["{oops"])
    with pytest.raises(ValueError, match="不是合法 JSON"):
        _observations(path)


# ---------------------------------------------------------------- artifacts


def test_artifacts_take_the_last_observation_per_capability(
    tmp_path: Path,
) -> None:
    """**同一能力只留最后一次**：内容变了说明中间有写，而写由重跑本身复现。"""
    first = json.loads(_fact())
    first["payload"] = json.dumps(
        {"capability": "read", "target": "docs/a.md", "artifact": "1" * 40}
    )
    second = json.loads(_fact())
    second["payload"] = json.dumps(
        {"capability": "read", "target": "docs/a.md", "artifact": "2" * 40}
    )
    path = _write(
        tmp_path / "facts.jsonl",
        [json.dumps(first), json.dumps(second)],
    )
    found = _observation_artifacts(path, snapshot_ordinals={SNAP: 1})
    assert found == {"read": "2" * 40}


def test_artifacts_ignore_observations_past_the_fork_point(tmp_path: Path) -> None:
    """**分叉点之后的观察不属于这条线**：拿它去钉等于让 fork 读到了未来。"""
    path = _write(tmp_path / "facts.jsonl", [_fact()])
    assert _observation_artifacts(path, snapshot_ordinals={}) == {}
    assert _observation_artifacts(path, snapshot_ordinals={SNAP: 1}) == {
        "read": "b" * 40
    }


def test_artifacts_skip_a_row_without_an_artifact(tmp_path: Path) -> None:
    path = _write(
        tmp_path / "facts.jsonl",
        [_fact(payload=json.dumps({"capability": "list_dir", "target": "docs"}))],
    )
    assert _observation_artifacts(path, snapshot_ordinals={SNAP: 1}) == {}


def test_artifacts_skip_non_string_fields(tmp_path: Path) -> None:
    path = _write(
        tmp_path / "facts.jsonl",
        [_fact(payload=json.dumps({"capability": 1, "target": "x", "artifact": 2}))],
    )
    assert _observation_artifacts(path, snapshot_ordinals={SNAP: 1}) == {}


def test_artifacts_of_a_missing_file_is_empty(tmp_path: Path) -> None:
    assert _observation_artifacts(tmp_path / "nope.jsonl", snapshot_ordinals={}) == {}
