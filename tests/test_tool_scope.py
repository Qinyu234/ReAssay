"""**工具预设范围**：注册期解析一次，使用前确认一次。

## 用户 2026-10-26 的原话链

> **"tools 注册，解析 I/O，权限判定，路径确认（涉及 I/O 文件）"**
> **"看反馈，不过打回"**
> **"路径确认是预先设置的。"**
> **"注册区解析完，使用前也确认一次啊"**

拆成两段：

| 阶段 | 判什么 | 判不了 |
|---|---|---|
| **注册期**（一次） | 声明的路径**语法**：能规范化、不逃逸、不与只读矛盾 | **打回**，注册失败 |
| **使用前**（每次） | 实际 ``target`` 落不落在预设集合里 | **拒绝**，``OUT_OF_SCOPE`` |

## 为什么两段不能合并

**注册期看不到这一次的 target**——那一行还没发生。
**使用前看不到声明的边界**——它只有 target。

一个工具声明"我碰 ``docs/a/``"，然后被告知要去碰 ``docs/b/x.md``：

- 注册期："``docs/a/`` 合法" → **放行注册**
- 使用前："``docs/b/x.md`` 不在 ``docs/a/`` 下" → **拒绝**

**只做注册期，这个越界永远不会被发现。**

## 与 `Workspace.contains` 的关系

两者**都要过**，判的不是同一件事：

| 判据 | 问的是 |
|---|---|
| ``Workspace.contains`` | 这条路径在**工作区**里吗 |
| ``InstructionRegistry.permits`` | 这个**工具**够得着吗 |

工作区 ``docs/``、工具只声明 ``docs/a/``、target ``docs/b/x.md``：
在工作区内，**但工具够不着** → 拒绝。
"""

from __future__ import annotations

import pytest

from reassay.io_gate import FakeIoFile, default_registry, parse_instructions
from reassay.metronome import FakeClock, Metronome, VirtualText
from reassay.types import (
    Conflict,
    InstructionKind,
    InstructionRegistry,
    InstructionVerb,
    Kind,
    Workspace,
)


def _registry_with(
    name: str, paths: tuple[str, ...], *, mutates: bool = True
) -> InstructionRegistry:
    registry = InstructionRegistry()
    registry.register(
        InstructionKind(
            name=name,
            mutates_world=mutates,
            requires_lock_check=True,
            paths=paths,
        )
    )
    return registry


# ============================================ 注册期：打回


class TestRegistrationRejects:
    """注册期"不过就打回"。**打回 = 抛异常，不是记个警告。**"""

    def test_escaping_declared_path_is_rejected(self) -> None:
        """声明 ``../etc/`` 想逃出根 → **打回**。"""
        with pytest.raises(ValueError) as exc:
            _registry_with("evil-tool", ("../etc/",))
        assert "打回" in str(exc.value) or "规范化" in str(exc.value)

    def test_absolute_declared_path_is_rejected(self) -> None:
        """声明绝对路径 → **打回**。工作区是相对的，绝对路径无法定位。"""
        with pytest.raises(ValueError):
            _registry_with("abs-tool", ("/etc/",))

    def test_readonly_tool_cannot_reserve_paths(self) -> None:
        """只读工具声明写范围 → **打回**。它不该占路径。"""
        with pytest.raises(ValueError):
            _registry_with("peeker", ("docs/",), mutates=False)

    def test_mutating_without_lock_check_still_rejected(self) -> None:
        """原有的那道闸**还在**——这条是回归保护。"""
        with pytest.raises(ValueError):
            InstructionRegistry().register(
                InstructionKind(
                    name="sneaky", mutates_world=True, requires_lock_check=False
                )
            )


class TestRegistrationAccepts:
    def test_valid_paths_register(self) -> None:
        registry = _registry_with("writer", ("docs/a/", "docs/b/"))
        assert registry.accepts("writer")

    def test_builtin_verbs_have_no_paths(self) -> None:
        """内置动词 ``paths`` 是空元组——**不受这条限制**。

        这是关键：加入这一项之后，内置行为必须**逐字节不变**。
        """
        registry = default_registry()
        for name in registry.names:
            assert registry.get(name).paths == ()

    def test_declared_paths_are_kept(self) -> None:
        kind = _registry_with("writer", ("docs/a/",)).get("writer")
        assert kind is not None
        assert kind.paths == ("docs/a/",)


# ============================================ 使用前：确认


class TestPermitsAtUseTime:
    """`permits` 是**使用前**的那道确认。"""

    def test_no_declaration_permits_everything(self) -> None:
        """没有预设 → 不受这条限制（内置动词就是这种情况）。"""
        registry = default_registry()
        assert registry.permits("write", "docs/任何/路径.md") is True
        assert registry.permits("bash", "docs/x") is True

    def test_unknown_tool_permits(self) -> None:
        """未知工具名 → 不归这条判（上游 ``parse_instructions`` 已经拒了）。"""
        assert InstructionRegistry().permits("不存在", "docs/x") is True

    def test_target_under_declared_prefix(self) -> None:
        registry = _registry_with("writer", ("docs/a/",))
        assert registry.permits("writer", "docs/a/x.md") is True
        assert registry.permits("writer", "docs/a/") is True

    def test_target_outside_declared_prefix(self) -> None:
        """**工作区内、但工具够不着** → 拒绝。

        这是这条判据存在的唯一理由。若与 ``contains`` 等价，它就是多余的。
        """
        registry = _registry_with("writer", ("docs/a/",))
        assert registry.permits("writer", "docs/b/x.md") is False

    def test_multiple_declared_prefixes(self) -> None:
        registry = _registry_with("writer", ("docs/a/", "docs/b/"))
        assert registry.permits("writer", "docs/a/x.md") is True
        assert registry.permits("writer", "docs/b/x.md") is True
        assert registry.permits("writer", "docs/c/x.md") is False

    def test_escaping_target_is_rejected(self) -> None:
        """``docs/a/../b/x.md`` 规范化成 ``docs/b/x.md``——不在 ``docs/a/`` 下。"""
        registry = _registry_with("writer", ("docs/a/",))
        assert registry.permits("writer", "docs/a/../b/x.md") is False

    def test_empty_target_is_rejected_when_declared(self) -> None:
        registry = _registry_with("writer", ("docs/a/",))
        assert registry.permits("writer", "") is False

    def test_prefix_boundary_is_not_substring(self) -> None:
        """``docs/aa/x`` **不能**被 ``docs/a`` 的前缀匹配到。

        这是 ``startswith`` 最常见的错：少了那个 ``/``。
        """
        registry = _registry_with("writer", ("docs/a",))
        assert registry.permits("writer", "docs/a/x.md") is True
        assert registry.permits("writer", "docs/aa/x.md") is False


# ============================================ 端到端


def _metronome(registry: InstructionRegistry | None = None) -> Metronome:
    return Metronome(
        io=FakeIoFile(),
        text=VirtualText(Workspace(name="w", paths=("docs/",))),
        clock=FakeClock(0.0),
        interval=0.0,
        registry=registry,
    )


class TestEndToEnd:
    """走真实 ``_execute``，确认拒绝落在 `OUT_OF_SCOPE`。"""

    def test_target_outside_tool_scope_is_out_of_scope(self) -> None:
        from reassay.types import Instruction

        registry = _registry_with("write", ("docs/a/",))
        m = _metronome(registry)
        ins = Instruction(
            seq=1,
            verb=InstructionVerb.WRITE,
            target="docs/b/x.md",
            origin=Kind.MODEL,
            seen_at=1.0,
            arg={"content": "x"},
        )
        outcome = m._execute(ins, None)  # type: ignore[arg-type]
        assert outcome.conflict is Conflict.OUT_OF_SCOPE
        assert "声明" in outcome.body

    def test_target_inside_tool_scope_executes(self) -> None:
        from reassay.types import Instruction

        registry = _registry_with("write", ("docs/a/",))
        m = _metronome(registry)
        ins = Instruction(
            seq=1,
            verb=InstructionVerb.WRITE,
            target="docs/a/x.md",
            origin=Kind.MODEL,
            seen_at=1.0,
            arg={"content": "新内容"},
        )
        outcome = m._execute(ins, None)  # type: ignore[arg-type]
        assert outcome.conflict is Conflict.NONE
        assert m.text.read("docs/a/x.md") == "新内容"

    def test_builtin_behaviour_is_unchanged(self) -> None:
        """**加入这一项前后，内置动词行为逐字节相同。**

        这是回归的硬证据：同一个 I/O 输入，同一个结果。
        """
        rows = [
            '{"verb": "write", "target": "docs/a.md", "arg": {"content": "x"}}',
            '{"verb": "write", "target": "docs/a.md", "arg": {"content": "y"}}',
        ]
        instructions = parse_instructions(
            rows,
            start_seq=0,
            registry=default_registry(),
            origin=Kind.MODEL,
            seen_at=1.0,
            user_id="t",
        )
        io = FakeIoFile()
        for i in instructions:
            io.write(i)
        m = Metronome(
            io=io,
            text=VirtualText(Workspace(name="w", paths=("docs/",))),
            clock=FakeClock(0.0),
            interval=0.0,
        registry=default_registry(),
        )
        m.tick()
        # 两条写不同内容 → 可交换性判定为冲突 → 都 pending
        assert m.snapshot().conflicts == 2
        assert all(
            e.conflict is Conflict.STALE for e in m.record.entries()
        ), "内置动词不该被工具范围拦住"
