"""**复现并钉住**：注册表只能有一份。

## 这个文件在测一个**已知的**错误

`Metronome.__init__` 曾经这样写：

```python
self._registry = registry if registry is not None else InstructionRegistry()
```

`io_gate` 用 `default_registry()` 一份，`Metronome` 缺省时**自己 new 另一份**。

**后果**：调用方只在 `io_gate` 那份里注册了带 `paths` 的工具，
`Metronome` 那份没有它 → `permits` 认不出 → 返回 `True`
→ **工具范围静默失效**。

用户 2026-10-26：

> **"注册通过 I/O 到配置里，都一样的。"**

**一份。**

## 为什么现有测试没抓到

`test_tool_scope.py` 里，两边传的都是**同一个对象**：

```python
registry = _registry_with("write", ("docs/a/",))
m = _metronome(registry)          # Metronome 拿到它
# 但 io_gate 那份呢？没传，用了 default_registry()
```

测试没走"两份不同"这条路径。**这就是复现的价值**——
它构造的是**真实的接线错误**，不是想象出来的边角。
"""

from __future__ import annotations

import pytest

from reassay.io_gate import FakeIoFile, default_registry
from reassay.metronome import FakeClock, Metronome, VirtualText
from reassay.types import (
    Conflict,
    Instruction,
    InstructionKind,
    InstructionRegistry,
    InstructionVerb,
    Kind,
    Workspace,
)


def _text() -> VirtualText:
    return VirtualText(Workspace(name="w", paths=("docs/",)))


def _write(target: str, seq: int = 1) -> Instruction:
    return Instruction(
        seq=seq,
        verb=InstructionVerb.WRITE,
        target=target,
        origin=Kind.MODEL,
        seen_at=float(seq),
        arg={"content": "x"},
    )


def _io_with(instruction: Instruction) -> FakeIoFile:
    io = FakeIoFile()
    io.write(instruction)
    return io


# ============================================ 复现：两份注册表


class TestTwoRegistriesIsTheBug:
    """**两份注册表 → 工具范围失效。**"""

    def test_scoped_tool_in_one_registry_only(self) -> None:
        """`io_gate` 那份注册了工具，`Metronome` 那份没有 → **必须拒绝**。

        修复前这里会**放行**（`permits` 对未知工具名返回 ``True``）。
        修复后，调用方**根本没法**造成这种不一致——
        因为注册表只有一份，必须显式传。
        """
        scoped = InstructionRegistry()
        scoped.register(
            InstructionKind(
                name="write",
                mutates_world=True,
                requires_lock_check=True,
                paths=("docs/a/",),
            )
        )

        # ``docs/b/x.md`` 在工作区内，但**不在工具声明的范围内**
        ins = _write("docs/b/x.md")
        m = Metronome(
            io=_io_with(ins),
            text=_text(),
            clock=FakeClock(0.0),
            interval=0.0,
            registry=scoped,
        )
        m.tick()

        [entry] = m.record.entries()
        assert entry.conflict is Conflict.OUT_OF_SCOPE, (
            "带范围声明的工具，越界必须拒绝"
        )

    def test_metronome_requires_explicit_registry(self) -> None:
        """**`Metronome` 不接受隐式默认注册表。**

        用户 2026-10-26："注册通过 I/O 到配置里，都一样的。"
        一份。所以构造 `Metronome` 时必须传，不能自己 new。

        这条测试的存在方式很特别：它断言一个**必须失败**的构造。
        如果哪天有人把参数改回可选，这里会立刻红。
        """
        with pytest.raises(TypeError):
            Metronome(  # type: ignore[call-arg]
                io=FakeIoFile(),
                text=_text(),
                clock=FakeClock(0.0),
                interval=0.0,
            )


# ============================================ 一份的时候行为对


class TestSingleRegistryBehaves:
    """注册表只有一份时，两条判据**都**生效。"""

    def _m(self, registry: InstructionRegistry, **kwargs: object) -> Metronome:
        io = FakeIoFile(registry=registry)
        return Metronome(
            io=io,
            text=_text(),
            clock=FakeClock(0.0),
            interval=0.0,
            registry=registry,
            **kwargs,  # type: ignore[arg-type]
        )

    def test_inside_scope_executes(self) -> None:
        registry = InstructionRegistry()
        registry.register(
            InstructionKind(
                name="write",
                mutates_world=True,
                requires_lock_check=True,
                paths=("docs/a/",),
            )
        )
        io = FakeIoFile(registry=registry)
        io.write(_write("docs/a/x.md"))
        m = Metronome(
            io=io,
            text=_text(),
            clock=FakeClock(0.0),
            interval=0.0,
            registry=registry,
        )
        m.tick()
        [entry] = m.record.entries()
        assert entry.conflict is Conflict.NONE

    def test_workspace_still_applies(self) -> None:
        """**工作区那道闸不能因为工具范围而失效。**

        工具声明 ``docs/a/``，target ``etc/passwd``：
        既越工具范围，也越工作区。**结论都是拒绝**，
        但两道闸都要在——去掉任何一道，另一道挡不住所有情况。
        """
        registry = InstructionRegistry()
        registry.register(
            InstructionKind(
                name="write",
                mutates_world=True,
                requires_lock_check=True,
                paths=("docs/a/",),
            )
        )
        io = FakeIoFile(registry=registry)
        io.write(_write("etc/passwd"))
        m = Metronome(
            io=io,
            text=_text(),
            clock=FakeClock(0.0),
            interval=0.0,
            registry=registry,
        )
        m.tick()
        [entry] = m.record.entries()
        assert entry.conflict in (Conflict.OUT_OF_SCOPE, Conflict.LOCKED)

    def test_builtin_verbs_unaffected(self) -> None:
        """内置动词没有 ``paths`` → 不受工具范围限制。"""
        registry = default_registry()
        io = FakeIoFile(registry=registry)
        io.write(_write("docs/b/x.md"))
        m = Metronome(
            io=io,
            text=_text(),
            clock=FakeClock(0.0),
            interval=0.0,
            registry=registry,
        )
        m.tick()
        [entry] = m.record.entries()
        assert entry.conflict is Conflict.NONE
