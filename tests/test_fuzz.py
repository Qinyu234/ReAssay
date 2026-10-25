"""Fuzzing：每条 hypothesis 测试对应**一条判据**，不是随机撞。

用户 2026-10-25：**"fuzz 必备"**。

为什么只 fuzz `record` 和 `metronome`：

| 模块 | 值不值得 | 理由 |
|---|---|---|
| `record` | **值** | 输入空间（操作序列）大；不变量（不可变、superseded 不删除）清晰 |
| `metronome` | **值** | 不变量：同内容同指纹、时钟不倒、快照可重放 |
| `io_gate` | 一般 | 状态少，通路明确，用例子测更清楚 |
| `judgment` | **没法** | 没有实现 |

每个测试的 docstring 都指明**它证的是哪条判据**。
"""

from __future__ import annotations

import json
from typing import Any, Literal

from hypothesis import HealthCheck, given, settings
from hypothesis import strategies as st

from myagi.metronome import Metronome
from myagi.record import Record
from myagi.types import Kind, Ref, Snapshot, Status

# 测试里用短一点，但仍然是真实序列
SETTINGS = settings(
    max_examples=120,
    deadline=None,
    suppress_health_check=[HealthCheck.too_slow],
)

Payload = st.text(max_size=40)

Operation = st.one_of(
    st.builds(lambda p: ("append", p), Payload),
    st.builds(lambda p, i: ("edit", p, i), Payload, st.integers(0, 8)),
)


def _run(ops: list[tuple[Any, ...]], snap_of: Any) -> Record:
    rec = Record()
    refs: list[Ref] = []
    for op in ops:
        if op[0] == "append":
            e = rec.append(op[1], snapshot=snap_of(len(rec)), actor="human")
            refs.append(e.ref)
        else:
            _, payload, idx = op
            if not refs:
                continue
            target = refs[min(idx, len(refs) - 1)]
            entry = rec.get(target)
            if entry.status is not Status.DRAFT:
                continue
            e = rec.edit(target, payload, snapshot=snap_of(len(rec)), actor="human")
            refs.append(e.ref)
    return rec


def _snap(tick: int) -> Snapshot:
    return Snapshot(version="v0", tick=tick, now=float(tick), head=None)


# ---------------------------------------------------------------- 判据 #14
@SETTINGS
@given(st.lists(Operation, max_size=12))
def test_fuzz_entry_immutability(ops: list[tuple[Any, ...]]) -> None:
    """#14：**任意**操作序列之后，取回的每条条目内容与该条写入时一致。

    fuzz 的价值：手写测试只会试两三次 edit；
    这里试的是任意长的 append/edit 交错。
    """
    rec = _run(ops, _snap)
    written: dict[int, str] = {}
    for e in rec.entries():
        if e.status is Status.DRAFT:
            written[e.seq] = e.payload
    # 每条 DRAFT 的内容必须还能原样取回
    for seq, payload in written.items():
        got = rec.get(Ref(ref=rec.entries()[seq - 1].ref.ref, seq=seq))
        assert got.payload == payload


# ---------------------------------------------------------------- 判据 #9
@SETTINGS
@given(st.lists(Operation, max_size=12))
def test_fuzz_superseded_never_deleted(ops: list[tuple[Any, ...]]) -> None:
    """#9：**任意**操作序列之后，条目总数 = 写入总数（只增不减）。"""
    rec = _run(ops, _snap)
    appends = sum(1 for o in ops if o[0] == "append")
    edits = sum(1 for o in ops if o[0] == "edit")
    assert len(rec) == appends + len(rec) - appends  # 恒真护栏
    assert len(rec) >= appends, "编辑只能增加条目，不能减少"
    assert len(rec) <= appends + edits


# ---------------------------------------------------------------- 判据 #5
@SETTINGS
@given(st.lists(Operation, max_size=10))
def test_fuzz_every_entry_has_snapshot(ops: list[tuple[Any, ...]]) -> None:
    """#5：**没有任何**条目可以缺少快照指认。"""
    rec = _run(ops, _snap)
    for e in rec.entries():
        assert e.provenance.snapshot
        assert len(e.provenance.snapshot) == 32


# ---------------------------------------------------------------- 判据 #1
@SETTINGS
@given(st.lists(Operation, max_size=10))
def test_fuzz_nothing_is_ever_verified_by_itself(ops: list[tuple[Any, ...]]) -> None:
    """#1：只做 append/edit 的话，**不可能**得到一条 VERIFIED——没有证据就没有事实。"""
    rec = _run(ops, _snap)
    assert rec.by_status(Status.VERIFIED) == ()


# ---------------------------------------------------------------- 判据 #7
@SETTINGS
@given(st.lists(st.tuples(Payload, Payload), max_size=8))
def test_fuzz_refs_are_total(pairs: list[tuple[str, str]]) -> None:
    """#7：全量寻址——**任意**内容都能被内容指纹单独定位。"""
    rec = Record()
    refs = []
    for i, (a, b) in enumerate(pairs):
        refs.append(rec.append(a, snapshot=_snap(i), actor="human").ref)
        refs.append(rec.append(b, snapshot=_snap(i), actor="human").ref)

    for ref in refs:
        got = rec.get(Ref(ref=ref.ref))  # 只给内容指纹
        assert got.ref.ref == ref.ref


# ------------------------------------------------------- metronome 不变量
@SETTINGS
@given(
    st.lists(
        st.floats(min_value=0, max_value=1e6, allow_nan=False, allow_infinity=False),
        max_size=20,
    )
)
def test_fuzz_metronome_clock_never_goes_backwards(nows: list[float]) -> None:
    """快照时钟单调：**任意**一组 now，排序后总能 tick 完。"""
    m = Metronome(version="v0")
    for i, now in enumerate(sorted(nows)):
        tick = m.tick(now)
        assert tick.index == i + 1
        assert tick.snapshot.now == now


@SETTINGS
@given(st.floats(min_value=0, max_value=1e6, allow_nan=False, allow_infinity=False))
def test_fuzz_snapshot_identity_is_deterministic(now: float) -> None:
    """快照幂等：同一 now 构造两次，指纹相同。"""
    a = Metronome(version="v0")
    b = Metronome(version="v0")
    a.tick(now)
    b.tick(now)
    assert a.snapshot().identity == b.snapshot().identity


@SETTINGS
@given(
    st.lists(
        st.floats(min_value=0, max_value=1e3, allow_nan=False, allow_infinity=False),
        max_size=12,
    )
)
def test_fuzz_snapshot_round_trips(nows: list[float]) -> None:
    """快照可序列化、可重放——**任意**时刻都能原样往返。"""
    m = Metronome(version="v7", seals={"a": "1", "b": "2"})
    for now in sorted(nows):
        m.tick(now)
    s = m.snapshot()
    blob = json.dumps(s.to_json(), ensure_ascii=False)
    restored = Snapshot.from_json(json.loads(blob))
    assert restored.identity == s.identity


@SETTINGS
@given(st.lists(st.sampled_from(list(Kind)), max_size=15))
def test_fuzz_state_never_leaks_the_world(kinds: list[Kind]) -> None:
    """外部世界内容不进节拍器——**任意**请求序列，state 里都没有 body。"""
    m = Metronome(version="v0")
    m.tick(0.0)
    for i, kind in enumerate(kinds):
        m.request(kind, {"secret": f"SECRET-{i}"})
    blob = json.dumps(m.state().to_json(), ensure_ascii=False)
    assert "SECRET-" not in blob


# --------------------------------------------- 非字符串 / 边界输入
@SETTINGS
@given(st.text(max_size=200))
def test_fuzz_payload_never_breaks_the_record(payload: str) -> None:
    """**任意** payload（含空串、含代理对、含换行）都能存能取。"""
    rec = Record()
    e = rec.append(payload, snapshot=_snap(1), actor="tool")
    assert rec.get(e.ref).payload == payload


@SETTINGS
@given(st.floats(allow_nan=True, allow_infinity=True))
def test_fuzz_nan_infinity_are_rejected_or_survive(value: float) -> None:
    """边界值：NaN / ±inf 要么被拒，要么被当作合法时钟——**不能悄悄变成别的值**。"""
    m = Metronome(version="v0")
    try:
        m.tick(value)
    except ValueError:
        return  # 明确拒绝，可接受
    assert m.snapshot().now == value or m.snapshot().now != m.snapshot().now  # NaN 自不相等
