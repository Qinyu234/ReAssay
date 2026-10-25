"""判据：**bash 不是绕过锁的理由——锁住不让过。**

> 用户 2026-10-25：**"不是绕过锁，而是锁住不让过，然后 I/O 接受的指令类型注册 PI 的这些。"**

``bash`` 是万能后门：`rm -rf`、`sed -i`、`curl` 什么都能干。
一个图省事的做法是"承认锁对 bash 无能为力"。**用户明确否掉了这条路。**

所以：``bash`` / ``remove`` / ``move`` 这类"可能碰别人"的动词，
在执行前先做**触碰检查**——目标（或它下面）有被锁的东西，直接拒绝。
"""

from __future__ import annotations

import pytest
from conftest import LOCKED_CONTENT, LOCKED_PATH, bash, remove, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome, VirtualText
from myagi.types import (
    Conflict,
    InstructionVerb,
    InstructionKind,
    InstructionRegistry,
    Workspace,
)


# ------------------------------------------------------------ bash 过锁


def test_bash_on_locked_path_is_refused(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(bash(1, "sed -i s/.*// docs/principles.md", target=LOCKED_PATH))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.LOCKED


def test_bash_on_directory_containing_locks_is_refused(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """``bash rm -rf docs`` 会连带改掉锁住的文件——**也要拒**。"""
    io.write(bash(1, "rm -rf docs", target="docs"))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.LOCKED


def test_bash_on_unlocked_path_runs(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(bash(1, "ls docs", target="docs/free"))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.NONE


def test_bash_out_of_scope_is_refused(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(bash(1, "ls", target="src"))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.OUT_OF_SCOPE


def test_bash_is_recorded_even_when_refused(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """拒绝也要留痕——"有人试过"这件事不能丢。"""
    io.write(bash(1, "rm -rf docs", target=LOCKED_PATH))
    tick = metronome.tick()

    assert len(tick.entries) == 1
    assert tick.entries[0].conflict is Conflict.LOCKED


def test_bash_does_not_execute_by_default(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**默认执行器只记录不跑。**

    跑命令不可逆。让"记录一条 bash 指令"和"执行它"
    成为两个显式选择，比默认就跑安全得多。
    """
    io.write(bash(1, "echo hello", target="docs/free"))
    tick = metronome.tick()
    assert "bash echo hello" in tick.outcomes[0].body
    assert tick.outcomes[0].new_content == ""


# ------------------------------------------------- remove / move 也过锁


def test_remove_locked_file_is_refused(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(remove(1, LOCKED_PATH))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.LOCKED


def test_remove_unlocked_file_is_allowed(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    io.write(write(1, "docs/temp.md", "临时"))
    metronome.tick()

    io.write(remove(2, "docs/temp.md"))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.NONE


# ------------------------------------------------------- 指令类型注册


def test_registry_contains_pi_four_plus_file_ops() -> None:
    """内置 PI bash 四指令，再加常见文件操作。"""
    reg = InstructionRegistry()
    assert {"read", "write", "edit", "bash"} <= set(reg.names)


def test_registry_rejects_world_mutating_without_lock_check() -> None:
    """**改世界却声明不过锁校验 → 拒绝注册。**

    这一条是"不是绕过锁"在类型层面的落地：
    想注册一个能绕过锁的动词，注册表当场就拦。
    """
    reg = InstructionRegistry()
    with pytest.raises(ValueError, match="锁住不让过"):
        reg.register(
            InstructionKind(
                name="sudo_write", mutates_world=True, requires_lock_check=False
            )
        )


def test_registry_accepts_a_safe_reader() -> None:
    reg = InstructionRegistry()
    k = reg.register(
        InstructionKind(name="peek", mutates_world=False, requires_lock_check=False)
    )
    assert reg.get(k.name) is k


def test_registry_accepts_mutating_with_lock_check() -> None:
    reg = InstructionRegistry()
    k = reg.register(
        InstructionKind(name="chmod", mutates_world=True, requires_lock_check=True)
    )
    assert reg.accepts("chmod")


def test_registry_rejects_unknown_names() -> None:
    reg = InstructionRegistry()
    assert not reg.accepts("teleport")
    assert reg.get("teleport") is None


def test_all_builtin_mutating_verbs_require_lock_check() -> None:
    """**每一个会改世界的内置动词，都必须要求过锁校验。**"""
    reg = InstructionRegistry()
    for name in reg.names:
        kind = reg.get(name)
        assert kind is not None
        if kind.mutates_world:
            assert kind.requires_lock_check, f"{name} 改世界却不过锁"


def test_readers_are_marked_non_mutating() -> None:
    reg = InstructionRegistry()
    for name in ("read", "list", "stat"):
        kind = reg.get(name)
        assert kind is not None and not kind.mutates_world
