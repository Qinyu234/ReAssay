"""重放指令：**能重做一遍那次改变的最小指令**（06 §9）。

用户 2026-10-30 的要求：

> **"最小信息就是可重放的最小指令 + 所需信息。注意的是重放只考虑 A 操作前后的重放。"**

这里的用例分两类：

1. **纯函数**（`replay`）——钉"最小"与"形状"，不碰快照；
2. **真的重放一遍**——在同一基线上按 `replay.commands()` 逐条执行，
   比对**内容**（不是快照 id：多步重放会让快照链更长，id 里含 ordinal 与 parent）。

第 2 类是这一份的判据：**"能重放"不是靠读代码相信的，是跑出来的。**
"""

from __future__ import annotations

import pytest

from reassay.kernel import replay
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.state import UnknownPath

CAPABILITIES = ("write", "edit", "insert", "delete_path", "move_path", "copy_path")
PATH = "docs/f.md"


# ---------------------------------------------------------------- 纯函数：形状与最小


def _commands(before: str | None, after: str) -> tuple[str, ...]:
    outcome = replay.replay_of_write(
        PATH, before=before, after=after, base="b", final="f"
    )
    return outcome.commands()


def test_creating_a_file_replays_with_write() -> None:
    """从无到有：**`write` 就是最少的写法**（没有旧内容可做行级比较）。"""
    assert _commands(None, "hello") == (f"write {PATH} hello",)


def test_no_change_has_no_steps() -> None:
    outcome = replay.replay_of_write(
        PATH, before="same", after="same", base="b", final="f"
    )
    assert outcome.empty is True
    assert outcome.commands() == ()


def test_single_line_change_is_one_edit() -> None:
    """换一行 → 一条行号形态，比抄整段旧文本短。"""
    assert _commands("1\n2\n3", "1\nTWO\n3") == (f"edit {PATH} 2 2 TWO",)


def test_contiguous_change_is_one_edit_with_both_ends() -> None:
    assert _commands("1\n2\n3\n4\n5", "1\n2\nTWO\nTHREE\n5") == (
        f'edit {PATH} 3 4 "TWO\\nTHREE"',
    )


def test_deleting_a_line_uses_empty_text() -> None:
    """删一段 → 空文本的 `edit`。**空文本是"删掉"，不是"换成一个空行"。**"""
    assert _commands("a\nb\nc", "a\nc") == (f'edit {PATH} 2 2 ""',)


def test_inserting_a_line_uses_insert() -> None:
    assert _commands("a\nc", "a\nb\nc") == (f"insert {PATH} 2 b",)


def test_two_separate_changes_become_two_commands() -> None:
    """**一条指令改不了不连续的多处**，所以给多条（用户 2026-10-30 选的）。"""
    outcome = replay.replay_of_write(
        PATH, before="a\nb\nc\nd\ne", after="A\nb\nc\nd\nE", base="b", final="f"
    )
    assert len(outcome.steps) == 2
    assert outcome.steps[0].command == f"edit {PATH} 1 1 A"
    assert outcome.steps[1].command == f"edit {PATH} 5 5 E"


def test_later_steps_are_shifted_after_an_insert() -> None:
    """**行号按执行到那一步时的内容算**——insert 之后的 edit 要加上位移。

    这是重放与"原样抄一遍原指令"的差别：原指令的行号是拍初的，
    重放第二条时要按第一条执行完之后的内容。
    """
    outcome = replay.replay_of_write(
        PATH,
        before="1\n2\nTHREE\n4\n5",
        after="1\n2\nTWO\nTHREE\n5",
        base="b",
        final="f",
    )
    commands = outcome.commands()
    assert commands[0] == f"insert {PATH} 3 TWO"
    # 原来的第 4 行（`4`）在插入之后变成第 5 行
    assert commands[1] == f'edit {PATH} 5 5 ""'


def test_shorter_text_beats_fewer_commands() -> None:
    """**"最小"指的是指令短，不是条数少。**

    把整份文件当成一段 `replace` 只需要 1 条指令，但要抄全文——比两条小改动长得多。
    这里钉住：选的是短的那份。
    """
    outcome = replay.replay_of_write(
        PATH,
        before="1\n2\n3\n4\n5",
        after="1\n2\nTWO\nTHREE\n5",
        base="b",
        final="f",
    )
    assert outcome.commands() == (f'edit {PATH} 3 4 "TWO\\nTHREE"',)


def test_shifted_lines_use_the_post_insert_numbering() -> None:
    """插入之后的行号会挪——重放指令**不能**照抄拍初的行号。"""
    outcome = replay.replay_of_write(
        PATH,
        before="1\n2\nTHREE\n4\n5",
        after="1\n2\nTWO\nTHREE\n5",
        base="b",
        final="f",
    )
    assert outcome.commands() == (
        f"insert {PATH} 3 TWO",
        f'edit {PATH} 5 5 ""',
    )


def test_line_mode_edit_replays_as_itself() -> None:
    """行号形态的重放**就是它自己**：参数已是最小。"""
    outcome = replay.replay_of_edit(
        PATH, before="a\nb\nc", after="a\nX\nc", base="b", final="f",
        line=2, to=2, data="X",
    )
    assert outcome.commands() == (f"edit {PATH} 2 2 X",)


def test_string_replace_edit_replays_in_line_form() -> None:
    """形态 1 不知道被换掉的是哪一行，所以走一次行级比较——**行号形态更短**。"""
    outcome = replay.replay_of_edit(
        PATH, before="a\nb\nc", after="a\nBEE\nc", base="b", final="f"
    )
    assert outcome.commands() == (f"edit {PATH} 2 2 BEE",)


@pytest.mark.parametrize(
    ("factory", "expected"),
    [
        (lambda: replay.replay_of_insert(PATH, line=2, data="x", base="b", final="f"),
         (f"insert {PATH} 2 x",)),
        (lambda: replay.replay_of_delete(PATH, content="old", base="b", final="f"),
         (f"delete_path {PATH}",)),
        (lambda: replay.replay_of_move(PATH, "docs/g.md", base="b", final="f"),
         (f"move_path {PATH} docs/g.md",)),
        (lambda: replay.replay_of_copy(PATH, "docs/g.md", base="b", final="f"),
         (f"copy_path {PATH} docs/g.md",)),
    ],
)
def test_naturally_minimal_commands_replay_as_itself(factory, expected) -> None:
    """这四条指令**本来就是最小的**：没有更短的写法能表达同一个改变。"""
    assert factory().commands() == expected


def test_replay_wire_shape() -> None:
    payload = replay.replay_of_insert(
        PATH, line=1, data="x", base="b", final="f"
    ).to_json()
    assert set(payload) == {"base", "final", "empty", "commands", "steps"}
    assert payload["commands"] == [f"insert {PATH} 1 x"]
    assert payload["empty"] is False
    assert set(payload["steps"][0]) == {"command", "summary"}


# ---------------------------------------------------------------- 真的重放一遍


def _gateway() -> Gateway:
    import tempfile
    from pathlib import Path

    tmp = Path(tempfile.mkdtemp())
    gateway = Gateway.open(
        state_dir=tmp / "state", paths=("docs",), clock=lambda: 1_000.0
    )
    for capability in CAPABILITIES:
        gateway.kernel.issue_grant(
            Grant(
                grant_id=f"g-{capability}",
                subject="alice",
                capability=capability,
                version=1,
                paths=("docs",),
                issued_by="test",
                issued_at=1_000.0,
                expires_at=9_999_999.0,
            )
        )
    return gateway


def _content(gateway: Gateway) -> bytes | None:
    try:
        return gateway.kernel.workspace.read(PATH).data
    except UnknownPath:
        return None


def _same_content_after_replay(seed: str, command: str) -> bool:
    """种 seed → 跑 command → 在另一个网关上按 replay 重做 → 比内容。"""
    original = _gateway()
    original.accept(f'write {PATH} "{seed}"', user_id="alice")
    result = original.accept(command, user_id="alice")
    assert result.status.value == "ok", result.detail
    assert result.replay is not None

    replayed = _gateway()
    replayed.accept(f'write {PATH} "{seed}"', user_id="alice")
    # **基线必须对得上**：重放只对 A 操作前后成立（06 §9）
    assert replayed.kernel.snapshot.snapshot_id == result.replay.base
    for step in result.replay.commands():
        outcome = replayed.accept(step, user_id="alice")
        assert outcome.status.value == "ok", (step, outcome.detail)
    return _content(replayed) == _content(original)


@pytest.mark.parametrize(
    ("seed", "command"),
    [
        ("1\n2\n3\n4\n5", 'write docs/f.md "1\n2\nTWO\nTHREE\n5"'),
        ("1\n2\nTHREE\n4\n5", 'write docs/f.md "1\n2\nTWO\nTHREE\n5"'),
        ("a\nb\nc", 'write docs/f.md "a\nc"'),
        ("a\nc", 'write docs/f.md "a\nb\nc"'),
        ("a\nb\nc", 'write docs/f.md "A\nb\nc\nd"'),
        ("a\nb\nc", "edit docs/f.md 2 2 X"),
        ("a\nb\nc", 'edit docs/f.md "b" "BEE"'),
        ("a\nb\nc", 'insert docs/f.md 1 "head"'),
        ("a\nb\nc", 'insert docs/f.md 4 "tail"'),
        ("a\nb\nc", "delete_path docs/f.md"),
    ],
)
def test_replay_reproduces_the_result(seed: str, command: str) -> None:
    """**这一条是"能重放"的判据**：跑出来的内容必须与原动作一样。"""
    assert _same_content_after_replay(seed, command) is True


def test_replay_is_recorded_in_the_execution(tmp_path) -> None:
    """重放随执行记录落盘，`GET /v1/executions/<id>` 能读回来。"""
    gateway = _gateway()
    gateway.accept(f'write {PATH} "a\nb\nc"', user_id="alice")
    result = gateway.accept("edit docs/f.md 2 2 X", user_id="alice")
    stored = gateway.execution(result.execution_id)
    assert stored.replay is not None
    assert stored.replay["commands"] == ["edit docs/f.md 2 2 X"]
    assert stored.replay["base"] == result.replay.base  # type: ignore[union-attr]


def test_read_only_actions_have_no_replay() -> None:
    """只读没有"改变"可重放；`replay` 保持 `None`，不编一个空对象出来。"""
    gateway = _gateway()
    gateway.accept(f'write {PATH} "a"', user_id="alice")
    assert gateway.accept("read docs/f.md", user_id="alice").replay is None
    assert gateway.accept("list_dir docs", user_id="alice").replay is None


def test_denied_actions_have_no_replay() -> None:
    """没发生的事没有重放。"""
    gateway = _gateway()
    assert gateway.accept("delete_path docs/nope.md", user_id="alice").replay is None
