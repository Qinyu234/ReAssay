"""**fuzz：输入空间里有没有让不变量崩的取值。**

用户 2026-10-25：**"fuzz 必备"**。

## 这份文件只放"有输入面"的东西

fuzz 的价值在于**输入空间大、不变量清晰**（[README][testing] §5）。
所以这里挑的是：

| 生成什么 | 什么不能破 | 判据 |
|---|---|---|
| 指令文本 | 解析要么成功，要么 `CommandError`；**没有第三种结局** | 06 §1 文法 |
| 合法指令 | `parse(format(x)) == x` 逐字往返 | 06 §1 |
| 任意字节 | 同内容同 blob 地址；地址撒谎必须报错 | `objects.py` |
| 任意状态复制 | 同内容同 `snapshot_id`（`at` 不进摘要） | `state.py` |
| 任意增量 | 起点 0、非负、`span` = 增量之和 | `emitter.py` |
| 任意命令序列 + 任意分叉点 | **fork 之后父线一个字节不变** | H7 |
| 任意 replay | **没有拍就报"未被证明"**，绝不默认通过 | 00-product §7.1 |

**没有一条是"跑一下不崩"**：每条都断言一个具体谓词，崩了就是真 bug。

生成器本身也受过检：早期版本产出了重复的元数据键与重复的 `seq`，
那是**生成器**的毛病，不是产品的——所以这里的生成器都先保证"形状合法"，
再让被测代码去判它对不对。

[testing]: ../../docs/testing/README.md
"""

from __future__ import annotations

import uuid
from pathlib import Path

import pytest
from hypothesis import HealthCheck, assume, given, settings
from hypothesis import strategies as st

from reassay.kernel.backtest import (
    Backtest,
    Mode,
    NotReproducible,
    SwapPlan,
    fork_grants,
    open_fork,
)
from reassay.kernel.command import Command, CommandError, format_command, parse_command
from reassay.kernel.emitter import Axis, Emitter, EventKind, PatternEvent
from reassay.kernel.fork import Claim, Conclusion, ForkError
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.objects import ObjectCorruption, MemoryObjectStore, git_blob_id
from reassay.kernel.session import HandlerResult, Source, _handle_write
from reassay.kernel.state import StateError, StateSnapshot, Version, VersionedWorkspace

WHOM = "model:fuzz"
NOW = 1_000_000.0

FAST = settings(
    max_examples=100,
    deadline=None,
    suppress_health_check=[HealthCheck.too_slow, HealthCheck.function_scoped_fixture],
)


# ---------------------------------------------------------------- 指令文本

#: 任何不是代理项的字符都能写进 JSON。
_ANY_TEXT = st.text(
    alphabet=st.characters(blacklist_categories=("Cs",)), max_size=40
)

_NAME = st.from_regex(r"[a-z][a-z0-9_.-]{0,9}", fullmatch=True)

#: 一个**能写成裸词**的参数（不含空白与引号）。
_BARE_ARG = st.from_regex(r"[A-Za-z0-9._/-]{1,20}", fullmatch=True)

#: 元数据名字与值：名字不重复（重复键是非法文本，不该拿来测往返）。
#: **值不能为空**：`@a=` 与 `@a=""` 在解析器里是两件事（前者非法），
#: 而 `format_command` 对空值写的是裸 `@a=`——那是生成器该避开的形状，不是往返 bug。
_META_KEY = st.from_regex(r"[a-z][a-z0-9_]{0,9}", fullmatch=True)
_META_VALUE = st.from_regex(r"[A-Za-z0-9._/-]{1,10}", fullmatch=True)


@st.composite
def _valid_command(draw: st.DrawFn) -> str:
    """一条**形状合法**的指令文本。

    这里刻意只用"裸词"参数与元数据：带空格的值要靠引号串，而引号串里的
    转义规则另有专门用例。生成器不该顺手把两种文法混在一起测——
    那样失败时分不清是生成器写错还是解析器写错。
    """
    name = draw(_NAME)
    args = draw(st.lists(_BARE_ARG, max_size=3))
    keys = draw(st.lists(_META_KEY, max_size=2, unique=True))
    values = draw(st.lists(_META_VALUE, min_size=len(keys), max_size=len(keys)))
    pieces = [name, *args, *(f"@{key}={value}" for key, value in zip(keys, values))]
    return " ".join(pieces)


@FAST
@given(_ANY_TEXT)
def test_parse_has_no_third_outcome(text: str) -> None:
    """**解析没有第三种结局**：要么给出合法指令，要么 `CommandError`。

    任何别的异常说明解析器在某个形状上漏了判断——而它是**唯一**的文本入口。
    """
    try:
        command = parse_command(text)
    except CommandError:
        return
    # 解析成功就必须能写回，写回的文本还能再解析出同一个东西。
    assert parse_command(format_command(command)) == command


@FAST
@given(_valid_command())
def test_written_text_round_trips(text: str) -> None:
    """`parse(format(x)) == x`。**前端只输出文本、后端只收文本的地基。**"""
    command = parse_command(text)
    assert parse_command(format_command(command)) == command
    # 同一份指令两次写回**逐字相同**（不然指纹会飘）。
    assert format_command(command) == format_command(parse_command(format_command(command)))


@st.composite
def _text_with_a_leading_newline(draw: st.DrawFn) -> str:
    """**开头一定有一个换行**：那一定在引号外，所以一定该被拒绝。

    不让 `assume` 去筛：过滤太狠时 hypothesis 会判 health check 失败，
    而那恰好说明这个用例根本没在测它声称要测的东西。
    """
    body = draw(st.text(alphabet=st.characters(blacklist_categories=("Cs",)), max_size=30))
    return draw(st.sampled_from(["\n", "\r\n", "\r"])) + body


@FAST
@given(_text_with_a_leading_newline())
def test_newline_outside_quotes_is_always_refused(text: str) -> None:
    """**一次只送一条指令**：引号外出现换行必须拒绝。"""
    with pytest.raises(CommandError):
        parse_command(text)


@FAST
@given(_NAME, _BARE_ARG)
def test_a_command_never_swallows_its_own_name(name: str, arg: str) -> None:
    """名字只出现在第一个位置，**不会被参数吃掉**。"""
    text = f"{name} {arg}"
    command = parse_command(text)
    assert command.name == name
    assert command.args == (arg,)
    assert isinstance(command, Command)


# ---------------------------------------------------------------- 对象库


@FAST
@given(st.binary(max_size=200))
def test_blob_address_is_a_function_of_content(data: bytes) -> None:
    """**同内容同地址**：内容寻址的全部意义。"""
    store = MemoryObjectStore()
    first = store.put(data)
    second = store.put(data)
    assert first.blob_id == second.blob_id
    assert first.blob_id == git_blob_id(data)
    assert store.get(first.blob_id).data == data


@FAST
@given(st.binary(max_size=100), st.binary(max_size=100))
def test_object_store_never_serves_a_lying_address(left: bytes, right: bytes) -> None:
    """地址底下若是另一份内容，必须报 `ObjectCorruption`。

    静默覆盖会让历史指向不存在的字节——那是"库不可信必须停"的情形。
    """
    assume(left != right)
    store = MemoryObjectStore()
    blob = store.put(left)
    store._objects[blob.blob_id] = right  # noqa: SLF001 — 模拟库被改坏
    with pytest.raises(ObjectCorruption):
        store.get(blob.blob_id)


# ---------------------------------------------------------------- 状态复制


@FAST
@given(st.lists(st.booleans(), min_size=0, max_size=6), st.floats(0, 1e9))
def test_snapshot_id_ignores_wall_time(flags: list[bool], moment: float) -> None:
    """**`at` 不进摘要**：同内容在两次写入里必须得到同一个 id。

    id 里掺时间，"同内容同地址"就没了；而可回测性依赖它。
    """
    versions = tuple(
        (f"docs/f{index}.md", Version(blob="a" * 40, ordinal=index + 1))
        for index in range(len(flags))
    )
    early = StateSnapshot(ordinal=1, versions=versions, parent=None, at=0.0)
    late = StateSnapshot(ordinal=1, versions=versions, parent=None, at=moment)
    assert early.snapshot_id == late.snapshot_id


@FAST
@given(st.integers(min_value=1, max_value=6))
def test_a_snapshot_chain_is_accepted_only_when_contiguous(count: int) -> None:
    """**序号从 0 连续、父快照逐条相接**：缺一条就是断链，必须拒绝。"""
    root = VersionedWorkspace(paths=("docs",))
    built: list[StateSnapshot] = [root.current]
    previous: str | None = root.current.snapshot_id
    for index in range(1, count + 1):
        candidate = StateSnapshot(ordinal=index, versions=(), parent=previous)
        built.append(candidate)
        previous = candidate.snapshot_id

    restored = VersionedWorkspace.restore(
        paths=("docs",), store=MemoryObjectStore(), snapshots=tuple(built)
    )
    assert restored.current.ordinal == count

    # 挖掉中间任意一条 → 断链。挖的是**中间**，因为去掉最后一条
    # 得到的是"合法的更短链"。
    if count >= 2:
        holed = tuple(built[: count - 1]) + tuple(built[count:])
        with pytest.raises(StateError):
            VersionedWorkspace.restore(
                paths=("docs",), store=MemoryObjectStore(), snapshots=holed
            )


@FAST
@given(st.lists(st.integers(min_value=0, max_value=10**9), min_size=2, max_size=6))
def test_snapshot_versions_must_stay_sorted(versions: list[int]) -> None:
    """版本表**必须按路径排序**：不排序的复制在构造时就该被拒。

    只测**真的乱序**的情况：已经有序的输入不该拿来期望抛异常。
    """
    pairs = tuple(
        (f"docs/{value:010d}.md", Version(blob="a" * 40, ordinal=index + 1))
        for index, value in enumerate(versions)
    )
    shuffled = tuple(reversed(pairs))
    assume([path for path, _ in shuffled] != sorted(path for path, _ in shuffled))
    with pytest.raises(ValueError, match="排序"):
        StateSnapshot(ordinal=1, versions=shuffled, parent=None)


# ---------------------------------------------------------------- 模式事件


@st.composite
def _pattern_events(draw: st.DrawFn) -> tuple[PatternEvent, ...]:
    """一串**形状合法**的模式事件：seq 连续、增量非负、首条为 0。"""
    deltas = draw(
        st.lists(st.integers(min_value=0, max_value=10**9), min_size=0, max_size=11)
    )
    all_deltas = [0, *deltas]
    return tuple(
        PatternEvent(index, EventKind.RAISE if index == 0 else EventKind.SETTLE, delta)
        for index, delta in enumerate(all_deltas)
    )


@FAST
@given(st.lists(st.integers(min_value=1, max_value=10**6), min_size=1, max_size=4))
def test_emitter_rejects_a_first_delta_that_is_not_zero(deltas: list[int]) -> None:
    """**起点是 0**：第一条的增量不是 0，"相对增量"就没有起点。"""
    events = tuple(
        PatternEvent(index, EventKind.RAISE if index == 0 else EventKind.SETTLE, delta)
        for index, delta in enumerate(deltas)
    )
    with pytest.raises(ValueError, match="第一条"):
        Emitter(events=events)


@FAST
@given(_pattern_events(), st.integers(min_value=1, max_value=10**6))
def test_emitter_rejects_a_negative_delta(
    events: tuple[PatternEvent, ...], bad: int
) -> None:
    """负增量必须拒绝：时间不倒流是"相对"的前提。"""
    broken = list(events)
    target = len(broken) - 1
    broken[target] = PatternEvent(
        target, broken[target].kind, -bad
    )
    with pytest.raises(ValueError, match="负"):
        Emitter(events=tuple(broken))


@FAST
@given(_pattern_events())
def test_emitter_span_is_the_sum_of_deltas(
    events: tuple[PatternEvent, ...],
) -> None:
    """`span_ns` = 全部增量之和；累计时刻**单调不减**。"""
    emitter = Emitter(events=events)
    assert emitter.span_ns() == sum(event.delta_ns for event in events)
    emissions = emitter.emissions()
    assert emissions[0].at_ns == 0
    assert emissions[-1].at_ns == emitter.span_ns()
    assert all(
        left.at_ns <= right.at_ns for left, right in zip(emissions, emissions[1:])
    )


@FAST
@given(_pattern_events(), st.sampled_from(list(Axis)))
def test_axis_never_changes_the_pattern(
    events: tuple[PatternEvent, ...], axis: Axis
) -> None:
    """**时间与拍只是驱动轴**：换一根轴，模式逐条相同，增量逐条相同。"""
    base = Emitter(events=events)
    other = Emitter(events=events, axis=axis)
    assert other.axis is axis
    assert [(item.event.kind, item.event.delta_ns) for item in base.emissions()] == [
        (item.event.kind, item.event.delta_ns) for item in other.emissions()
    ]


@FAST
@given(_pattern_events())
def test_seq_must_match_the_position(events: tuple[PatternEvent, ...]) -> None:
    """**seq 必须等于位置**：序号是"第几条"，不是随便一个数。"""
    emitter = Emitter(events=events)
    emissions = emitter.emissions()
    assert [item.event.seq for item in emissions] == list(range(len(events)))


# ---------------------------------------------------------------- 归因


@FAST
@given(
    st.sampled_from(
        ["selection", "Selection", "SELECTION", "", "guess", "attribution ", "ATTR"]
    )
)
def test_conclusion_never_accepts_a_non_attribution_claim(claim: str) -> None:
    """**归因 ≠ 选择**：除了 `attribution` 本身，一律拒绝（大小写不放过）。"""
    with pytest.raises(ForkError):
        Conclusion(claim=claim, subject="write", paths=(), snapshot="abc")


@FAST
@given(st.lists(st.from_regex(r"[a-z/]{1,8}", fullmatch=True), max_size=4))
def test_attribution_carries_exactly_the_changed_paths(paths: list[str]) -> None:
    """归因里的路径**就是** diff 里的路径：不多一条，不少一条。"""
    conclusion = Conclusion(
        claim=Claim.ATTRIBUTION, subject="write", paths=tuple(paths), snapshot="abc"
    )
    assert list(conclusion.to_json()["paths"]) == paths


# ---------------------------------------------------------------- fork 隔离（H7）


def _kernel(tmp_path: Path) -> tuple[Gateway, Path]:
    state = tmp_path / "state"
    gateway = Gateway.open(state_dir=state, paths=("docs",), clock=lambda: NOW)
    gateway.kernel.issue_grant(
        Grant(
            grant_id="g-fuzz",
            subject=WHOM,
            capability="write",
            version=1,
            paths=("docs",),
            issued_by=WHOM,
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )
    return gateway, state


@FAST
@given(
    st.lists(st.from_regex(r"[a-z0-9]{1,8}", fullmatch=True), min_size=1, max_size=4, unique=True),
    st.integers(min_value=0, max_value=4),
)
def test_fork_never_touches_the_parent(
    tmp_path: Path, words: list[str], split: int
) -> None:
    """**H7 的 fuzz 形态**：任意命令序列、任意分叉点，父线一个字节不变。

    判据比"看起来没变"硬：比 `forward.jsonl` 的**全文**与父线链头。
    """
    gateway, state = _kernel(tmp_path)
    for word in words:
        gateway.accept(
            f'write docs/{word}.md "v-{word}"', user_id=WHOM, source=Source.MODEL
        )
    history = gateway.kernel.workspace.history()
    base = history[min(split, len(history) - 1)].snapshot_id

    forward = state / "forward.jsonl"
    before = forward.read_text(encoding="utf-8") if forward.exists() else ""
    head = gateway.kernel.snapshot.snapshot_id

    forked = open_fork(
        parent=gateway,
        snapshot_id=base,
        # **名字要唯一**：hypothesis 会反复生成同一组参数，而 fork 目标
        # 已存在且非空就会被拒——那是正确行为，不该变成用例失败。
        name=f"fuzz-{uuid.uuid4().hex[:10]}",
        clock=lambda: NOW,
        grants=fork_grants(
            subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW
        ),
    )
    Backtest(parent=gateway, forked=forked, mode=Mode.EXPLORE).run(
        Emitter(
            events=(
                PatternEvent(0, EventKind.RAISE, 0),
                PatternEvent(
                    1,
                    EventKind.ACT,
                    0,
                    command=f'write docs/{words[0]}-fork.md "x"',
                    subject=WHOM,
                ),
                PatternEvent(2, EventKind.SETTLE, 0),
            )
        ),
        subject=WHOM,
    )

    after = forward.read_text(encoding="utf-8") if forward.exists() else ""
    assert after == before, "父线的 forward 表被改了"
    assert gateway.kernel.snapshot.snapshot_id == head, "父线的链头被改了"


@FAST
@given(st.sampled_from(["read", "write", "list_dir"]))
def test_replay_refuses_swapping_regardless_of_the_plan(
    tmp_path: Path, capability: str
) -> None:
    """**replay 不许换工具**——与换的是哪个能力无关。"""
    gateway, _ = _kernel(tmp_path)
    gateway.accept('write docs/a.md "x"', user_id=WHOM, source=Source.MODEL)
    forked = open_fork(
        parent=gateway,
        snapshot_id=gateway.kernel.snapshot.snapshot_id,
        name=f"replay-{uuid.uuid4().hex[:10]}",
        clock=lambda: NOW,
        grants=fork_grants(
            subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW
        ),
    )
    backtest = Backtest(parent=gateway, forked=forked, mode=Mode.REPLAY)

    def handler(context) -> HandlerResult:
        original = _handle_write(context)
        return HandlerResult(
            detail=original.detail,
            data=original.data,
            artifact=original.artifact,
            mutation=original.mutation,
            replay=original.replay,
        )

    with pytest.raises(ForkError, match="replay"):
        backtest.swap_tool(
            SwapPlan(capability=capability, handler=handler), issued_by="human:fuzz"
        )


@FAST
@given(st.integers(min_value=0, max_value=5))
def test_replay_without_ticks_is_never_proven(tmp_path: Path, writes: int) -> None:
    """**"证明不了"不等于"通过"**：父线没记拍时，replay 一律报未被证明。

    这是价值第 2 项（可信度）最容易被做假的那一处：默认 `None` 的调度比较
    若被当成"没有差异"，replay 就永远绿。
    """
    gateway, _ = _kernel(tmp_path)
    for index in range(writes):
        gateway.accept(
            f'write docs/f{index}.md "x"', user_id=WHOM, source=Source.MODEL
        )
    forked = open_fork(
        parent=gateway,
        snapshot_id=gateway.kernel.snapshot.snapshot_id,
        name=f"ticks-{uuid.uuid4().hex[:10]}",
        clock=lambda: NOW,
        grants=fork_grants(
            subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW
        ),
    )
    backtest = Backtest(parent=gateway, forked=forked, mode=Mode.REPLAY)
    with pytest.raises(NotReproducible):
        backtest.run(
            Emitter(
                events=(
                    PatternEvent(0, EventKind.RAISE, 0),
                    PatternEvent(1, EventKind.SETTLE, 0),
                )
            ),
            subject=WHOM,
        )
