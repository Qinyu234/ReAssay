"""节拍器：把"内部零 I/O"这条约束变成能跑的断言。"""

from __future__ import annotations

import ast
import pathlib

import pytest

from myagi.io_gate import FakeGate
from myagi.metronome import Metronome, StaleResult, UnknownRequest
from myagi.types import Kind, RequestStatus

# 这一组 import 只要出现在 metronome.py 里，"零 I/O"就破了
FORBIDDEN_IMPORTS = {
    "socket",
    "subprocess",
    "pathlib",
    "os",
    "io",
    "http",
    "urllib",
    "requests",
    "httpx",
    "openai",
    "anthropic",
    "asyncio",
    "threading",
    "time",
}


def _metronome_source() -> pathlib.Path:
    here = pathlib.Path(__file__).resolve().parent.parent
    return here / "src" / "myagi" / "metronome.py"


def test_metronome_imports_nothing_that_touches_the_world() -> None:
    """**静态检查**：节拍器的 import 里不许有 I/O、不许有时钟。

    这条测试是用户 OS 类比的直接落地：

    > "对于节拍器需要运行时时序，我建议参考 OS，让 I/O 在特定文件中发生。"

    内核不直接做 I/O；节拍器也不。连 ``time`` 都不许有——
    **时间由调用方通过 ``tick(now)`` 给出，节拍器不自己读时钟。**
    """
    tree = ast.parse(_metronome_source().read_text(encoding="utf-8"))
    imported: set[str] = set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            imported.update(a.name.split(".")[0] for a in node.names)
        elif isinstance(node, ast.ImportFrom) and node.module:
            imported.add(node.module.split(".")[0])

    offenders = imported & FORBIDDEN_IMPORTS
    assert not offenders, (
        f"metronome.py 引入了禁止的模块 {sorted(offenders)}——"
        "节拍器必须保持内部零 I/O、零时钟。"
    )


def test_tick_does_not_read_a_clock(metronome: Metronome) -> None:
    """``now`` 由调用方给。同一时刻 tick 两次，快照时钟不自己走。"""
    metronome.tick(100.0)
    assert metronome.snapshot().now == 100.0
    metronome.tick(100.0)
    assert metronome.snapshot().now == 100.0


def test_clock_cannot_go_backwards(metronome: Metronome) -> None:
    """时钟倒退 = 快照不可重放，必须拒绝。"""
    metronome.tick(10.0)
    with pytest.raises(ValueError, match="倒退"):
        metronome.tick(9.0)


def test_snapshot_identity_is_stable_and_changes_with_tick(
    metronome: Metronome,
) -> None:
    """#5：快照可指认；同一内容同一指纹，内容一变指纹就变。"""
    metronome.tick(1.0)
    a = metronome.snapshot()
    b = metronome.snapshot()
    assert a.identity == b.identity

    metronome.tick(2.0)
    assert metronome.snapshot().identity != a.identity


def test_seals_participate_in_snapshot_identity() -> None:
    """**封印必须进指纹**——它是外部世界进入快照的唯一形态。

    mutation 报告 D-2：杀掉"seals 没进 identity"的变异体。
    反例搜索：构造两个只有 seals 不同的 Metronome，在**同一 now、同一 tick** 下
    比较指纹。若相等，说明 seals 没参与指认——那"外部世界与本地快照属同一时刻"
    这条判据就落空了。
    """
    bare = Metronome(version="v0")
    sealed = Metronome(version="v0", seals={"docs/spec.md": "abc"})

    bare.tick(1.0)
    sealed.tick(1.0)

    assert bare.snapshot().identity != sealed.snapshot().identity
    assert sealed.snapshot().seals == (("docs/spec.md", "abc"),)


def test_seals_order_does_not_matter() -> None:
    """封印是**集合**（判据 #11 的同一条精神），顺序不该影响指纹。"""
    a = Metronome(version="v0", seals={"b": "2", "a": "1"})
    b = Metronome(version="v0", seals={"a": "1", "b": "2"})
    a.tick(1.0)
    b.tick(1.0)
    assert a.snapshot().identity == b.snapshot().identity


def test_seals_round_trip_field_by_field() -> None:
    """每一道封印都要原样回来。

    mutation 报告 B 类唯一有真实风险的一处：往返测试里
    "to_json 少写、from_json 少读"两边同时错，往返仍相等。
    """
    from myagi.types import Snapshot

    m = Metronome(version="v3", seals={"x.py": "111", "y.md": "222"})
    m.tick(4.0)
    s = m.snapshot()
    r = Snapshot.from_json(s.to_json())

    assert r.seals == (("x.py", "111"), ("y.md", "222"))
    assert r.version == "v3"
    assert r.tick == 1        # 这是第一次 tick
    assert r.now == 4.0
    assert r.identity == s.identity


def test_mark_sent_sets_in_flight_state(metronome: Metronome) -> None:
    """**标记发出**必须真的把状态改成 ``IN_FLIGHT``。

    mutation 报告 D-1：杀掉"mark_sent 没改状态"的变异体。
    反例搜索：若 mark_sent 是空操作，``state()`` 里该请求仍是 ``QUEUED``。
    """
    metronome.tick(1.0)
    req = metronome.request(Kind.MODEL)
    before = dict((r[0], r[1]) for r in metronome.state().requests)
    assert before[req.id] is RequestStatus.QUEUED

    metronome.mark_sent([req])

    after = dict((r[0], r[1]) for r in metronome.state().requests)
    assert after[req.id] is RequestStatus.IN_FLIGHT
    assert req in metronome.pending()          # 没回来
    assert req not in metronome.tick(2.0).pending  # 不在"待处理"


def test_snapshot_round_trips_through_json(metronome: Metronome) -> None:
    """快照可序列化、可重放。"""
    from myagi.types import Snapshot

    metronome.tick(5.0)
    s = metronome.snapshot()
    restored = Snapshot.from_json(s.to_json())
    assert restored.identity == s.identity


def test_request_is_only_declared_not_executed(metronome: Metronome) -> None:
    """**节拍器产生 Request，不执行 I/O。**

    ``request()`` 之后 gate 里什么都没发生——因为节拍器**手里没有 gate**。
    """
    metronome.tick(1.0)
    gate = FakeGate()
    req = metronome.request(Kind.MODEL, {"prompt": "hi"})

    assert req.kind is Kind.MODEL
    assert gate.sent(Kind.MODEL) == []  # 外面世界毫无动静
    assert metronome.pending() == (req,)


def test_pending_appears_in_next_tick(metronome: Metronome) -> None:
    metronome.tick(1.0)
    req = metronome.request(Kind.USER)
    tick = metronome.tick(2.0)
    assert req in tick.pending


def test_mark_sent_removes_from_next_tick_pending(metronome: Metronome) -> None:
    """发出的请求不再出现在"待处理"里，但仍在"没回来"里。"""
    metronome.tick(1.0)
    req = metronome.request(Kind.ENVIRONMENT)
    metronome.mark_sent([req])

    tick = metronome.tick(2.0)
    assert req not in tick.pending
    assert req in metronome.pending()  # 还没回来


def test_gate_drives_the_metronome(metronome: Metronome, gate: FakeGate) -> None:
    """**假 gate 跑通整拍**——节拍器完全不接触真实世界。"""
    metronome.tick(1.0)
    req = metronome.request(Kind.MODEL, {"prompt": "hi"})

    channel = gate.open(Kind.MODEL)
    channel.send(req)
    metronome.mark_sent([req])

    channel.reply(req, body="结果")
    results = channel.poll()
    assert len(results) == 1

    metronome.tick(2.0)
    tick = metronome.deliver(req, results[0])
    assert tick.index == 2
    assert req not in metronome.pending()
    assert metronome.state().delivered == 1


def test_failure_is_a_result_not_silence(metronome: Metronome, gate: FakeGate) -> None:
    """失败要显式回来（判据 #3 的下游要求）。"""
    metronome.tick(1.0)
    req = metronome.request(Kind.MODEL)
    channel = gate.open(Kind.MODEL)
    channel.send(req)
    metronome.mark_sent([req])
    channel.reply(req, error="超时")
    result = channel.poll()[0]

    assert not result.ok
    metronome.deliver(req, result)
    status = dict((r[0], r[1]) for r in metronome.state().requests)[req.id]
    assert status is RequestStatus.FAILED


def test_metronome_does_not_judge_success(
    metronome: Metronome, gate: FakeGate
) -> None:
    """判据 #3：节拍器只说"回来了"，不说"成功了"。"""
    metronome.tick(1.0)
    req = metronome.request(Kind.MODEL)
    state = metronome.state()
    # 状态里只有生命周期，没有任何 "ok" / "success" 字段
    assert not any("ok" in str(r) or "success" in str(r) for r in state.requests)


def test_mismatched_result_is_rejected(metronome: Metronome) -> None:
    """不许张冠李戴。"""
    from myagi.types import Result

    metronome.tick(1.0)
    req = metronome.request(Kind.MODEL)
    with pytest.raises(UnknownRequest):
        metronome.deliver(req, Result(request_id="someone-else"))


def test_undelivered_request_is_rejected(metronome: Metronome) -> None:
    """没 ``mark_sent`` 就 ``deliver`` → 拒绝。

    快照对不上不算错（请求产生于拍 N，结果回来于拍 N+1 是常态）；
    **但"没发出去就回来了"是错的**——那说明结果走错了通道。
    """
    from myagi.types import Result

    metronome.tick(1.0)
    req = metronome.request(Kind.MODEL)
    metronome.tick(2.0)  # 快照变了，但这是正常的

    with pytest.raises(ValueError, match="mark_sent"):
        metronome.deliver(req, Result(request_id=req.id))


def test_result_survives_a_tick_boundary(metronome: Metronome) -> None:
    """请求在拍 1 发出，回结果时已经是拍 3 —— 这只该被接受，不该被当成"过期"。"""
    from myagi.types import Result

    metronome.tick(1.0)
    req = metronome.request(Kind.MODEL)
    metronome.mark_sent([req])
    metronome.tick(2.0)
    metronome.tick(3.0)
    metronome.deliver(req, Result(request_id=req.id, body="ok"))
    assert req not in metronome.pending()


def test_state_is_serialisable_and_has_no_body(metronome: Metronome) -> None:
    """可重放；且外部世界的内容不进节拍器。"""
    import json

    metronome.tick(1.0)
    metronome.request(Kind.MODEL, {"prompt": "这段话很长很长"})
    blob = json.dumps(metronome.state().to_json(), ensure_ascii=False)
    assert "这段话很长很长" not in blob
    assert json.loads(blob)["index"] == 1


def test_metronome_does_not_judge_success(metronome: Metronome) -> None:
    """判据 #3：节拍器只说"回来了"，不说"成功了"。"""
    metronome.tick(1.0)
    metronome.request(Kind.MODEL)
    state = metronome.state()
    assert not any(
        "ok" in str(r) or "success" in str(r) for r in state.requests
    )


def test_open_channel_is_bound_to_its_kind(gate: FakeGate) -> None:
    """通道拒绝别的种类的请求——避免"模型通道收到环境请求"这种串线。"""
    metronome = Metronome()
    metronome.tick(1.0)
    req = metronome.request(Kind.ENVIRONMENT)
    channel = gate.open(Kind.MODEL)
    with pytest.raises(ValueError, match="不符"):
        channel.send(req)
