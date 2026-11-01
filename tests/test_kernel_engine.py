"""常驻循环：**应用一起来就转，直到被杀掉**（用户 2026-11-01）。

> **"在这个程序，或者说这个应用启动时，engine 会进行启动和不断的 loop，
> 直到这个被杀掉。"**

四条：

1. **空转不写日志**——一个空闲应用转一晚上不该写出百万行"没事"；
2. **有变化才跳一拍**（起跳 + 干活 + 落地）；
3. **干活抛了也要落地**——半拍留在那里会让下一次 `raise_` 撞上 `PulseBusy`，
   一拍失败卡死整个循环；
4. **`stop()` 之后退出**，`run()` 返回统计。
"""

from __future__ import annotations

import threading
from pathlib import Path

import pytest

from reassay.kernel.engine import Engine
from reassay.kernel.pulse import Observation, Signal
from reassay.kernel.tick import TickLog


def _signal(tmp_path: Path) -> Signal:
    clock = {"now": 100.0}

    def tick() -> float:
        clock["now"] += 1.0
        return clock["now"]

    return Signal(
        ticks=TickLog(tmp_path / "ticks.jsonl"),
        snapshot=lambda: "snap",
        clock=tick,
    )


def _rows(tmp_path: Path) -> int:
    log = tmp_path / "ticks.jsonl"
    if not log.exists():
        return 0
    return len(log.read_text(encoding="utf-8").strip().splitlines())


class _Watches:
    """按脚本回答 `watch()`：`True` = 有变化。用完之后一直说"没有"。"""

    def __init__(self, *answers: bool) -> None:
        self._answers = list(answers)

    def __call__(self) -> bool:
        return self._answers.pop(0) if self._answers else False


# ---------------------------------------------------------------- 空转不写

def test_an_idle_engine_writes_nothing(tmp_path: Path) -> None:
    """**空转不是事实。** 这是"极端堆积"那条的落点。"""
    engine = Engine(signal=_signal(tmp_path), watch=lambda: False, work=lambda: None)
    stats = engine.run(max_loops=1000)
    assert stats.loops == 1000
    assert stats.idle == 1000
    assert stats.raised == 0
    assert _rows(tmp_path) == 0


def test_idle_is_counted_but_not_logged(tmp_path: Path) -> None:
    """空转计入统计（给运维看），但不进 `ticks.jsonl`（那是事实，不是运行状况）。"""
    engine = Engine(signal=_signal(tmp_path), watch=lambda: False, work=lambda: None)
    stats = engine.run(max_loops=50)
    assert stats.to_json()["idle"] == 50
    assert _rows(tmp_path) == 0


# ---------------------------------------------------------------- 有变化才跳

def test_one_change_is_one_tick_with_two_beats(tmp_path: Path) -> None:
    engine = Engine(
        signal=_signal(tmp_path),
        watch=_Watches(True),
        work=lambda: None,
    )
    stats = engine.run(max_loops=1)
    assert stats.raised == 1
    assert _rows(tmp_path) == 2  # 起跳 + 落地


def test_the_work_runs_between_the_two_beats(tmp_path: Path) -> None:
    seen: list[int] = []
    signal = _signal(tmp_path)

    def work() -> None:
        open_tick = signal.ticks.open_tick()
        assert open_tick is not None
        seen.append(open_tick.beat)

    Engine(signal=signal, watch=_Watches(True), work=work).run(max_loops=1)
    assert seen == [1]  # 干活时已经在第一拍里，还没落地


def test_three_changes_are_three_ticks(tmp_path: Path) -> None:
    engine = Engine(
        signal=_signal(tmp_path),
        watch=_Watches(True, True, True),
        work=lambda: None,
    )
    stats = engine.run(max_loops=3)
    assert stats.raised == 3
    assert _rows(tmp_path) == 6


def test_a_repeated_change_is_not_a_tick(tmp_path: Path) -> None:
    """`watch()` 说有变化、但观察证明没变 → `REPEATED`，不写。"""
    world = Observation(digest="same")
    engine = Engine(
        signal=_signal(tmp_path),
        watch=_Watches(True, True),
        work=lambda: None,
        observe=lambda: world,
    )
    stats = engine.run(max_loops=2)
    assert stats.raised == 1
    assert stats.repeated == 1
    assert _rows(tmp_path) == 2


def test_an_empty_change_is_not_a_tick(tmp_path: Path) -> None:
    engine = Engine(
        signal=_signal(tmp_path),
        watch=_Watches(True),
        work=lambda: None,
        observe=lambda: Observation(work=False),
    )
    stats = engine.run(max_loops=1)
    assert stats.skipped == 1
    assert _rows(tmp_path) == 0


# ---------------------------------------------------------------- 抛了也要落地

def test_a_failing_work_still_settles_the_tick(tmp_path: Path) -> None:
    """**半拍留在那里，下一次 `raise_` 就是 `PulseBusy`——一拍失败卡死整个循环。**"""
    signal = _signal(tmp_path)

    def boom() -> None:
        raise RuntimeError("干活炸了")

    engine = Engine(signal=signal, watch=_Watches(True), work=boom)
    with pytest.raises(RuntimeError):
        engine.run(max_loops=1)

    assert signal.busy is False  # 已经落地
    assert _rows(tmp_path) == 2  # 起跳 + 落地，两个 +1 都在


def test_the_engine_keeps_running_after_a_failure(tmp_path: Path) -> None:
    """失败**如实抛出**（不吞），但循环本身没被卡住。"""
    signal = _signal(tmp_path)
    calls = {"n": 0}

    def work() -> None:
        calls["n"] += 1
        if calls["n"] == 1:
            raise RuntimeError("第一次炸")

    engine = Engine(signal=signal, watch=_Watches(True, True), work=work)
    with pytest.raises(RuntimeError):
        engine.run(max_loops=2)
    assert signal.busy is False


# ---------------------------------------------------------------- 停下

def test_stop_ends_the_loop(tmp_path: Path) -> None:
    engine = Engine(signal=_signal(tmp_path), watch=lambda: False, work=lambda: None)
    counter = {"n": 0}

    def watch() -> bool:
        counter["n"] += 1
        if counter["n"] >= 5:
            engine.stop()
        return False

    engine.watch = watch
    stats = engine.run()
    assert stats.loops == 5


def test_a_stopped_engine_runs_zero_loops(tmp_path: Path) -> None:
    engine = Engine(signal=_signal(tmp_path), watch=lambda: False, work=lambda: None)
    engine.stop()
    assert engine.run().loops == 0


def test_a_blocking_watch_is_used_as_is(tmp_path: Path) -> None:
    """**不忙等**：`watch()` 自己阻塞，engine 只是等它返回。"""
    changed = threading.Event()
    signal = _signal(tmp_path)

    def watch() -> bool:
        return changed.wait(timeout=2.0)

    engine = Engine(signal=signal, watch=watch, work=lambda: None)
    thread = threading.Thread(target=engine.run, args=(), kwargs={"max_loops": 1})
    thread.start()
    changed.set()
    thread.join(timeout=5)
    assert not thread.is_alive()
    assert engine.stats.raised == 1


# ---------------------------------------------------------------- 接进应用

def test_the_engine_is_started_with_the_application(tmp_path: Path) -> None:
    """**应用一起来它就在转**——这是 `KernelServer.start(serve=...)` 的意思。"""
    from reassay.kernel.server import KernelServer

    (tmp_path / "grants.jsonl").write_text("", encoding="utf-8")
    seen: list[str] = []

    def serve(root: Path, gateway) -> Signal:
        seen.append("served")
        return gateway.pulse()

    running = KernelServer.start(
        state_dir=tmp_path,
        paths=("docs/",),
        clock=lambda: 100.0,
        serve=serve,
        watch=lambda: False,
    )
    try:
        assert running.engine is not None
        assert seen == ["served"]
    finally:
        running.shutdown()


def test_only_one_of_serve_or_watch_means_no_engine(tmp_path: Path) -> None:
    """**只给一个就不转**：说明调用方没说清"谁推拍"。

    这一轮之前，**两个都不给也是不转**；现在两个都不给会起默认变化源
    （`changes.ChangeSource`：一次成功提交 = 一次到达）。所以"不转"只剩这一种情形：
    调用方给了一半——那说明它在自己接管推拍，但没接管完。
    """
    from reassay.kernel.server import KernelServer

    (tmp_path / "grants.jsonl").write_text("", encoding="utf-8")
    running = KernelServer.start(
        state_dir=tmp_path,
        paths=("docs/",),
        clock=lambda: 100.0,
        watch=lambda: False,
    )
    try:
        assert running.engine is None
        assert running.source is None
    finally:
        running.shutdown()

# ---------------------------------------------------------------- watch 必须"取一个"

def test_a_non_consuming_watch_floods_the_log(tmp_path: Path) -> None:
    """**反例，钉住契约。** `watch()` 返回 `True` 却不消费，等于每圈都有变化。

    这不是 bug——engine 看不见调用方的同步原语，替它 `clear()` 等于猜。
    所以契约是"取一个"，这条用例说明写错会怎样：日志被滋满。
    """
    flag = {"set": True}  # 永远亮着的"有变化"
    engine = Engine(
        signal=_signal(tmp_path), watch=lambda: flag["set"], work=lambda: None
    )
    engine.run(max_loops=5)
    # 五圈五拍——**每圈都写了**，这正是要避免的形状
    assert engine.stats.raised == 5
    assert _rows(tmp_path) == 10


def test_a_consuming_watch_writes_once(tmp_path: Path) -> None:
    """写对了：`watch()` 取走那次变化，之后说"没有"，日志只多一拍。"""
    changed = threading.Event()
    changed.set()

    def watch() -> bool:
        if not changed.is_set():
            return False
        changed.clear()  # **取走**
        return True

    engine = Engine(signal=_signal(tmp_path), watch=watch, work=lambda: None)
    engine.run(max_loops=10)
    assert engine.stats.raised == 1
    assert _rows(tmp_path) == 2
