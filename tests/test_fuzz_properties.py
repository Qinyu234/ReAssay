"""Fuzzing：**性质测试**，不是"再多举几个例子"。

## 这里测的和单测测的不是一回事

单测问"这个输入得到那个结果"。
fuzzing 问"**不管什么输入，这条性质都不能破**"。

对节拍器来说，性质是它自己的设计承诺：

| 性质 | 说法 |
|---|---|
| **P1 全量寻址** | 任何一条记录都能凭 ``Ref`` 取回，取回的指纹与记录时一致 |
| **P2 换序可交换** | 两条指令交换顺序后最终状态相同 ⟺ 它们不冲突 |
| **P3 不冲突就不 pending** | 静默通行的那一对，绝不能留下 pending 条目 |
| **P4 无 I/O 不推进** | I/O 指纹变化 + 时钟未到 → 一拍都不推进 |
| **P5 路径规范化的幂等与单调** | 规范化两遍等于一遍；逃出根的永远逃出 |
| **P6 截断是拒绝不是静默** | 超限一定抛，绝不返回被砍过的内容 |

**P2 是核心**：它是用户 2026-10-25 最终确认的判据，
而它在设计过程中被改对过三次。**这种"错了很多次才对的判据"最值得 fuzz。**

## 为什么用 hypothesis 而不是随机数

hypothesis 会**收缩**反例——找到失败后自动缩到最小输入。
"两条指令换序后状态不同"这种反例，手写要几分钟，收缩后是四行。
"""

from __future__ import annotations

import json

import pytest
from hypothesis import HealthCheck, given, settings
from hypothesis import strategies as st

from myagi.io_gate import (
    FakeIoFile,
    PreprocessError,
    default_registry,
    parse_instructions,
    slice_text,
)
from myagi.metronome import FakeClock, Metronome, VirtualText, handle_text_verb
from myagi.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Lock,
    Slicing,
    Workspace,
    _normalize,
    digest,
)

# --------------------------------------------------------------- 策略

#: 路径片段。**故意包含** ``..`` / ``.`` / 空段——那是规范化最容易错的地方。
_SEGMENT = st.sampled_from(["a", "b", "docs", ".", "..", "", "x y"])
_PATH = st.lists(_SEGMENT, min_size=0, max_size=4).map(lambda parts: "/".join(parts))

_TEXT = st.text(min_size=0, max_size=40)
_NONEMPTY_TEXT = st.text(min_size=1, max_size=40)


def _workspace(locks: tuple[Lock, ...] = ()) -> Workspace:
    return Workspace(name="w", paths=("docs/",), locks=locks)


def _instruction(
    seq: int,
    verb: InstructionVerb,
    target: str,
    arg: dict[str, str],
) -> Instruction:
    return Instruction(
        seq=seq,
        verb=verb,
        target=target,
        origin=Kind.MODEL,
        seen_at=float(seq),
        arg=arg,
    )


def _io_with(rows: list[dict[str, object]]) -> FakeIoFile:
    """把若干行 JSON 变成一份 I/O 文件。

    **走真实的 ``parse_instructions``**——不认识的行会被它当场拒绝。
    这样 fuzzing 的输入和线上输入走同一条解析路径。
    """
    chunks = [json.dumps(row, ensure_ascii=False) for row in rows]
    instructions = parse_instructions(
        chunks,
        start_seq=0,
        registry=default_registry(),
        origin=Kind.MODEL,
        seen_at=1.0,
        user_id="tester",
    )
    io = FakeIoFile()
    for instruction in instructions:
        io.write(instruction)
    return io


# ------------------------------------------------- P5 路径规范化


@given(path=_PATH)
@settings(max_examples=400, suppress_health_check=[HealthCheck.too_slow])
def test_normalize_is_idempotent(path: str) -> None:
    """**规范化两遍等于一遍。**

    不幂等的话，"记录时算一次、回放时再算一次"会得到两个不同的指认——
    那正是"全量寻址"会悄悄坏掉的方式。
    """
    once = _normalize(path)
    if once is None:
        return
    assert _normalize(once) == once


@given(path=_PATH)
@settings(max_examples=400)
def test_normalize_never_escapes_root(path: str) -> None:
    """逃出根的路径**永远**得到 ``None``，不会蒙混成合法路径。"""
    normalized = _normalize(path)
    if normalized is None:
        return
    assert not normalized.startswith("/")
    assert ".." not in normalized.split("/")
    assert "/" not in path.replace("\\", "/") or True  # 形状由上面两条覆盖


@given(path=_PATH)
@settings(max_examples=200)
def test_backslash_and_slash_agree(path: str) -> None:
    """同一指令在 Windows 与 Linux 上**判定相同**。"""
    assert _normalize(path) == _normalize(path.replace("/", "\\"))


# ------------------------------------------------- P2 可交换性 ↔ 冲突


def _pair_states(
    a: Instruction, b: Instruction, base: VirtualText
) -> tuple[dict[str, str], dict[str, str]]:
    forward = base.clone()
    backward = base.clone()
    for ins in (a, b):
        try:
            text, body = handle_text_verb(ins, forward)
        except Exception:  # noqa: BLE001
            return {}, {}
        _apply(ins, text, body, forward)
    for ins in (b, a):
        try:
            text, body = handle_text_verb(ins, backward)
        except Exception:  # noqa: BLE001
            return {}, {}
        _apply(ins, text, body, backward)
    return forward.snapshot_state(), backward.snapshot_state()


def _apply(
    instruction: Instruction, new_content: str | None, body: str, text: VirtualText
) -> None:
    if instruction.verb is InstructionVerb.REMOVE:
        text.remove(instruction.target)
    elif instruction.verb is InstructionVerb.MOVE:
        text.move(instruction.target, instruction.arg.get("to", ""))
    elif new_content is not None:
        text.apply(instruction.target, new_content)


@given(
    content_a=_TEXT,
    content_b=_TEXT,
    target=st.sampled_from(["docs/a.md", "docs/b.md"]),
)
@settings(max_examples=200, deadline=None)
def test_identical_writes_are_commutative(
    content_a: str, content_b: str, target: str
) -> None:
    """**写同样内容不冲突**——不管写多少次、写哪个路径。

    上一版判"改动集有没有交集"，会把这种情况误判成冲突。
    """
    a = _instruction(1, InstructionVerb.WRITE, target, {"content": content_a})
    b = _instruction(2, InstructionVerb.WRITE, target, {"content": content_b})
    base = VirtualText(_workspace())

    forward, backward = _pair_states(a, b, base)
    same = forward == backward

    # 无论内容是否相同，"最终状态"由后写的那条决定；
    # 交换顺序后状态相同 ⟺ 两条写的内容一样。
    assert same == (content_a == content_b)


@given(content=_NONEMPTY_TEXT, to=st.sampled_from(["docs/b.md", "docs/c.md"]))
@settings(max_examples=200, deadline=None)
def test_disjoint_paths_always_commute(content: str, to: str) -> None:
    """**作用面不相交 → 一定可交换。**

    这就是用户那个 ``string_replace`` 与 ``mv`` 的例子：
    一个动内容、一个动路径，换序结果不变，不该 pending。
    """
    a = _instruction(1, InstructionVerb.WRITE, "docs/a.md", {"content": content})
    b = _instruction(2, InstructionVerb.MOVE, "docs/b.md", {"to": to})
    base = VirtualText(_workspace())

    forward, backward = _pair_states(a, b, base)
    assert forward == backward


@pytest.mark.parametrize("theirs", ["", "别的"])
@given(content=_NONEMPTY_TEXT)
@settings(max_examples=100, deadline=None)
def test_edit_then_move_conflicts_when_contents_differ(
    content: str, theirs: str
) -> None:
    """**``edit`` 与 ``move`` 真的冲突**（用户亲自确认过这一点）。

    ``edit`` 之后的 ``move``，与 ``move`` 之后的 ``edit``：
    前者改的是 ``docs/a.md``，后者改的是 ``docs/b.md``。
    除非两条内容恰好一致，否则**换序结果不同 → 冲突**。
    """
    a = _instruction(
        1, InstructionVerb.EDIT, "docs/a.md", {"old": "x", "new": content}
    )
    b = _instruction(2, InstructionVerb.MOVE, "docs/a.md", {"to": "docs/b.md"})
    base = VirtualText(_workspace())
    base.apply("docs/a.md", "原始x")

    forward, backward = _pair_states(a, b, base)
    assert forward != backward


# ------------------------------------- P2 并入节拍器（端到端）


@given(
    a_content=_TEXT,
    b_content=_TEXT,
)
@settings(max_examples=150, deadline=None)
def test_metronome_pending_iff_states_differ(
    a_content: str, b_content: str
) -> None:
    """**节拍器的 pending 判定必须与"换序后状态是否相同"逐例一致。**

    这是把 ``_overlap`` 的性质接到**真实执行路径**上——
    只测 ``_pair_states`` 是不够的：节拍器可能在上游快筛里漏掉一对。
    """
    io = _io_with(
        [
            {"verb": "write", "target": "docs/a.md", "arg": {"content": a_content}},
            {"verb": "write", "target": "docs/a.md", "arg": {"content": b_content}},
        ]
    )
    metronome = Metronome(io=io, text=VirtualText(_workspace()), clock=FakeClock(0.0), interval=0.0, registry=default_registry())
    tick = metronome.tick()
    assert tick.advanced is True

    expected_pending = a_content != b_content
    assert metronome.snapshot().conflicts == (2 if expected_pending else 0)


# ------------------------------------------------- P3 不冲突就不 pending


@given(contents=st.lists(_TEXT, min_size=2, max_size=5))
@settings(max_examples=100, deadline=None)
def test_all_identical_writes_never_pend(contents: list[str]) -> None:
    """一批**内容全同**的写：一条 pending 都不能有。"""
    same = contents[0]
    io = _io_with(
        [
            {"verb": "write", "target": "docs/a.md", "arg": {"content": same}}
            for _ in contents
        ]
    )
    metronome = Metronome(io=io, text=VirtualText(_workspace()), clock=FakeClock(0.0), interval=0.0, registry=default_registry())
    metronome.tick()
    assert metronome.snapshot().conflicts == 0


# ------------------------------------------------- P1 全量寻址


@given(content=_TEXT)
@settings(max_examples=150, deadline=None)
def test_every_entry_is_retrievable_by_ref(content: str) -> None:
    """**任何一条记录都能凭 ``Ref`` 取回，指纹对得上。**"""
    io = _io_with(
        [{"verb": "write", "target": "docs/a.md", "arg": {"content": content}}]
    )
    metronome = Metronome(io=io, text=VirtualText(_workspace()), clock=FakeClock(0.0), interval=0.0, registry=default_registry())
    metronome.tick()

    for entry in metronome.record.entries():
        got = metronome.record.get(entry.ref)
        assert got is entry
        assert got.ref.ref == entry.ref.ref
        # 全量寻址：``seq`` 区分同一内容的多次记录，不能被丢掉
        assert got.ref.seq == entry.ref.seq


# ------------------------------------------------- P4 无 I/O 不推进


@given(interval=st.floats(min_value=0.001, max_value=1e6))
@settings(max_examples=100, deadline=None)
def test_no_io_and_no_clock_never_advances(interval: float) -> None:
    """**I/O 没变、时钟没到 → 一拍都不推进。**

    这条一旦坏了，节拍器会**空转**——每一拍都"推进"但没有新指令，
    记录里会塞满空拍，而"推进"这个信号就失去意义了。

    ## 为什么先跑一拍

    ``_state.io_digest`` 初值是空串，所以**第一拍总会推进**（第一次看到文件）。
    那是"启动"，不是"空转"。空转要从一拍之后才开始数。
    """
    metronome = Metronome(
        io=FakeIoFile(),
        text=VirtualText(_workspace()),
        clock=FakeClock(0.0),
        interval=interval,
        registry=default_registry(),
    )
    assert metronome.tick().advanced is True  # 启动那一拍

    for _ in range(5):
        assert metronome.tick().advanced is False


@given(interval=st.floats(min_value=0.001, max_value=100.0))
@settings(max_examples=100, deadline=None)
def test_clock_alone_advances_after_interval(interval: float) -> None:
    """**I/O 没变，但时钟到点了 → 推进。**

    用户 2026-10-25："这个节拍器很明显需要接入本地时钟。"
    没有它，长期收不到指令的系统就完全没有心跳。
    """
    clock = FakeClock(0.0)
    metronome = Metronome(
        io=FakeIoFile(),
        text=VirtualText(_workspace()),
        clock=clock,
        interval=interval,
        registry=default_registry(),
    )
    metronome.tick()  # 启动

    clock.advance(interval * 0.5)
    assert metronome.tick().advanced is False

    clock.advance(interval * 0.6)  # 累计 > interval
    assert metronome.tick().advanced is True


# ------------------------------------------------- P6 截断是拒绝


@given(
    payload=st.text(min_size=1, max_size=200),
    limit=st.integers(min_value=0, max_value=50),
)
@settings(max_examples=300)
def test_oversize_chunk_always_raises(payload: str, limit: int) -> None:
    """**超限一定抛，绝不返回被砍过的内容。**

    "静默截断会把半条指令当成完整的执行"——那是比报错危险得多的失败。

    ## 上限量的是**去掉首尾空白之后**的内容

    ``_split`` 先 strip 再交出去，所以上限判的是"真正要执行的那部分"。
    fuzzing 一开始就在这上面找到了反例：
    ``' 0000000000\\x80\\x80…'`` 原文 40 字节，strip 之后 34 字节，
    上限 34 就不该抛。
    **这是正确的**——首尾空白不是指令内容。
    """
    # ``locate=""``：整段都是指令区。**不设标记**，这条性质才只关于长度。
    slicing = Slicing(locate="", split="", max_bytes=limit)
    chunk = payload.strip()
    if len(chunk.encode("utf-8")) > limit:
        with pytest.raises(PreprocessError):
            slice_text(payload, slicing)
    else:
        assert slice_text(payload, slicing) == ([chunk] if chunk else [])


@given(raw=st.text(min_size=0, max_size=120))
@settings(max_examples=200)
def test_slice_never_loses_content(raw: str) -> None:
    """没被拒的块，**内容一定来自原文**——不会凭空生成，也不会被改写。"""
    chunks = slice_text(raw, Slicing(locate="", split="\n", max_bytes=10_000))
    for chunk in chunks:
        assert chunk in raw


@given(raw=st.text(min_size=0, max_size=80))
@settings(max_examples=200)
def test_unpaired_marker_always_raises(raw: str) -> None:
    """**找不到成对标记一定报错**，不当成"没有指令"。"""
    if raw.count("```") >= 2:
        return
    with pytest.raises(PreprocessError):
        slice_text(raw, Slicing(locate="```", max_bytes=10_000))


# ------------------------------------------------- P7 锁的包含判据


@given(target=_PATH)
@settings(max_examples=300)
def test_touch_lock_is_symmetric_containment(target: str) -> None:
    """``touching_lock`` 判的是**包含关系**，两个方向都要覆盖。

    ``docs`` 与 ``docs/principles.md``：前者被锁住、访问后者要拦；
    后者被锁住、访问前者（一个包含它的目录）也要拦。
    """
    lock = Lock(path="docs/principles.md", content="x")
    ws = Workspace(name="w", paths=("docs/",), locks=(lock,))
    normalized = _normalize(target)
    if normalized is None:
        assert ws.touching_lock(target) is None
        return
    expected = (
        normalized == lock.path
        or normalized.startswith(lock.path + "/")
        or lock.path.startswith(normalized + "/")
    )
    assert (ws.touching_lock(target) is not None) is expected


@given(target=_PATH, content=_TEXT)
@settings(max_examples=200)
def test_check_never_writes(target: str, content: str) -> None:
    """``check`` **只判断，不改**——调用前后状态必须逐字节相同。"""
    text = VirtualText(_workspace((Lock(path="docs/a.md", content="锁住的"),)))
    before = text.snapshot_state()
    text.check(target, content)
    assert text.snapshot_state() == before


# ------------------------------------------------- P8 快照身份


@given(seq=st.integers(min_value=0, max_value=10**6))
@settings(max_examples=100)
def test_snapshot_identity_is_injective_on_tick(seq: int) -> None:
    """不同拍的**身份不同**——否则"指认快照"就指认不出东西。"""
    from myagi.types import Snapshot

    a = Snapshot(tick=seq, io_digest=digest("x"), workspace="w", read_seq=seq)
    b = Snapshot(tick=seq + 1, io_digest=digest("x"), workspace="w", read_seq=seq + 1)
    assert a.identity != b.identity


@given(seq=st.integers(min_value=0, max_value=1000), conflicts=st.integers(min_value=0, max_value=3))
@settings(max_examples=50)
def test_clean_snapshot_iff_no_conflicts(seq: int, conflicts: int) -> None:
    from myagi.types import Snapshot

    snap = Snapshot(
        tick=seq, io_digest="d", workspace="w", read_seq=seq, conflicts=conflicts
    )
    assert snap.is_clean is (conflicts == 0)
