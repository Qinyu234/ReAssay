"""拍号全局化（P0-4）：**`(wall_ms, logical)` 才是拍的身份，`index` 只是本目录的序号。**

人类 2026-11-03 批准（"P0-4我赞同"），依据
`docs/research/evidence/p0-4-tick-globalization.md`：

- 时钟回退是规范预期内的事（RFC 9562 §6.1、NTP 的 step threshold），所以 `logical`
  不是可选项；
- HLC 的规则就是十行：物理钟前进 → `(now, 0)`，没前进 → `(last.wall, last.logical+1)`
  （CockroachDB `NowAsClockTimestamp`）；
- 单机写者串行，读-比-写在同一把锁里就是全序。

验五件：

1. 同一毫秒内连续起跳，`logical` 递增、`wall` 不动；
2. 物理钟前进，`logical` 归零；
3. 时钟回退不产生倒退的拍号（容忍范围内继续用高水位）；
4. 严重回退**主动失败**，不把未来钉在错的高水位上；
5. 重启后高水位从 `clock.json` 与历史 `ticks.jsonl` 一起恢复；UUIDv7 的词典序即时间序。
"""

from __future__ import annotations

import json
import uuid
from pathlib import Path

import pytest

from reassay.kernel.tick import TickClock, TickError, TickLog, uuid7


def test_same_millisecond_increments_the_logical_counter(
    tmp_path: Path,
) -> None:
    clock = TickClock(tmp_path / "clock.json")

    first = clock.next(1_000_000)
    second = clock.next(1_000_000)
    third = clock.next(1_000_000)

    assert first == (1_000_000, 0)
    assert second == (1_000_000, 1)
    assert third == (1_000_000, 2)


def test_a_later_millisecond_resets_the_counter(tmp_path: Path) -> None:
    clock = TickClock(tmp_path / "clock.json")

    clock.next(1_000_000)
    clock.next(1_000_000)
    later = clock.next(1_000_005)

    assert later == (1_000_005, 0)


def test_a_small_clock_regression_keeps_the_high_water_mark(
    tmp_path: Path,
) -> None:
    clock = TickClock(tmp_path / "clock.json", tolerance_ms=2_000)
    clock.next(1_000_000)

    regressed = clock.next(999_997)  # 倒退 3 ms，仍在容忍内

    assert regressed == (1_000_000, 1)


def test_a_severe_regression_stops_instead_of_writing(
    tmp_path: Path,
) -> None:
    clock = TickClock(tmp_path / "clock.json", tolerance_ms=2_000)
    clock.next(1_000_000_000)

    with pytest.raises(TickError):
        clock.next(1_000_000_000 - 10 * 60 * 1000)


def test_the_clock_survives_a_restart(tmp_path: Path) -> None:
    path = tmp_path / "clock.json"
    first = TickClock(path)
    first.next(1_000_000)
    first.next(1_000_000)

    again = TickClock(path)

    assert again.next(1_000_000) == (1_000_000, 2)


def test_uuid7_orders_like_time_and_is_a_real_uuid(tmp_path: Path) -> None:
    clock = TickClock(tmp_path / "clock.json")
    ids = [uuid7(*clock.next(1_000_000)) for _ in range(5)]

    assert all(uuid.UUID(value).version == 7 for value in ids)
    assert ids == sorted(ids)  # 词典序 == 时间序
    later = uuid7(1_000_001, 0)
    assert later > ids[-1]


def test_a_tick_carries_the_pair_and_an_id(tmp_path: Path) -> None:
    log = TickLog(tmp_path / "ticks.jsonl")

    tick = log.liftoff(snapshot="s" * 8, now=1000.0, trigger="test")

    assert tick.wall_ms == 1_000_000
    assert tick.logical == 0
    assert tick.tick_id is not None
    assert uuid.UUID(tick.tick_id).version == 7
    row = json.loads(
        (tmp_path / "ticks.jsonl").read_text(encoding="utf-8").splitlines()[0]
    )
    assert row["wall_ms"] == 1_000_000
    assert row["tick_id"] == tick.tick_id


def test_the_next_tick_after_a_restart_is_larger(tmp_path: Path) -> None:
    path = tmp_path / "ticks.jsonl"
    first = TickLog(path)
    first.liftoff(snapshot="s" * 8, now=1000.0)
    first.land(read_seq=None, now=1000.5)

    again = TickLog(path)
    second = again.liftoff(snapshot="s" * 8, now=1000.0)  # 同一毫秒、同一时刻

    assert (second.wall_ms, second.logical) > (first.latest().wall_ms, first.latest().logical)


def test_old_records_without_the_pair_stay_readable(tmp_path: Path) -> None:
    path = tmp_path / "ticks.jsonl"
    path.write_text(
        json.dumps(
            {
                "kind": "beat",
                "tick": 1,
                "phase": "liftoff",
                "beat": 1,
                "snapshot": "s" * 8,
                "read_seq": 0,
                "at": 100.0,
                "trigger": None,
                "instructions": [],
            }
        )
        + "\n",
        encoding="utf-8",
    )

    log = TickLog(path)
    tick = log.latest()

    assert tick is not None
    assert tick.wall_ms is None
    assert tick.tick_id is None
