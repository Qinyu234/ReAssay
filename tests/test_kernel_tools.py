"""工具注册表：**前缀、参数、权限只有一张表。**

判据来自 01 §6.3（权限只有读 / 写 / 执行）、H2（注册 ≠ 授权）与 06 §1
（表里写"设计稿"的前缀，这里不能有）。
"""

from __future__ import annotations

import pytest

from reassay.kernel import tools
from reassay.kernel.session import UnknownCommand, command_arguments, tool_entry
from reassay.kernel.tools import (
    CONTRACT,
    IMPLEMENTED,
    Permission,
    Tool,
    ToolRegistry,
    ToolRegistryError,
)


def test_table_has_exactly_the_shipped_prefixes() -> None:
    """**线上认几条，表里有几条。** 加前缀时这条会提醒你改测试。"""
    assert tools.DEFAULT.prefixes() == ("read", "write")
    assert len(tools.DEFAULT) == 2


def test_permission_is_only_read_write_execute() -> None:
    """用户 2026-10-30：**权限只有读 / 写 / 执行**，没有第四类。"""
    assert {p.value for p in Permission} == {"read", "write", "execute"}


def test_every_prefix_maps_to_a_permission() -> None:
    for entry in tools.DEFAULT.all():
        assert entry.permission in set(Permission)


def test_read_is_read_only_write_is_write() -> None:
    assert tools.DEFAULT.get("read").permission is Permission.READ
    assert tools.DEFAULT.get("read").mutates is False
    assert tools.DEFAULT.get("write").permission is Permission.WRITE
    assert tools.DEFAULT.get("write").mutates is True


def test_design_sheet_prefixes_are_not_registered() -> None:
    """06 §1 标"设计稿"的前缀**不在表里**——表只收录跑得起来的。"""
    for prefix in (
        "edit",
        "insert",
        "list_dir",
        "stat_path",
        "delete_path",
        "move_path",
        "copy_path",
        "run_exec",
    ):
        assert prefix not in tools.DEFAULT
        with pytest.raises(KeyError):
            tools.DEFAULT.get(prefix)


def test_thin_wrapper_shape() -> None:
    """`Tool` 是一条不可变记录，字段就这些。"""
    entry = tools.DEFAULT.get("write")
    assert isinstance(entry, Tool)
    assert entry.prefix == "write"
    assert entry.capability == "write"
    assert entry.summary


def test_duplicate_prefix_is_refused() -> None:
    """**重名即错误**，不静默替换（01：绝不静默替换）。"""
    original = IMPLEMENTED[0]
    with pytest.raises(ToolRegistryError):
        ToolRegistry((original, original))


def test_unrelated_capability_is_refused() -> None:
    stray = Tool(
        prefix="read",
        tool="Read",
        permission=Permission.READ,
        arguments=lambda args: ("", ()),
        capability="something_else",
        mutates=False,
    )
    with pytest.raises(ToolRegistryError):
        ToolRegistry((stray,))


def test_registry_cannot_be_mutated() -> None:
    """表跟着代码版本走：**没有 register / unregister**。"""
    for name in ("register", "unregister", "add", "remove", "set"):
        assert not hasattr(tools.DEFAULT, name)


def test_arguments_are_parsed_by_the_table() -> None:
    target, arguments = command_arguments(
        _command("read", ("docs/a.md", "10", "20"))
    )
    assert (target, dict(arguments)) == (
        "docs/a.md",
        {"offset": "10", "limit": "20"},
    )


def test_write_arguments_come_from_the_table() -> None:
    target, arguments = command_arguments(
        _command("write", ("docs/a.md", "hello there"))
    )
    assert (target, dict(arguments)) == ("docs/a.md", {"data": "hello there"})


def test_unknown_prefix_is_refused_before_arguments() -> None:
    with pytest.raises(UnknownCommand):
        command_arguments(_command("frobnicate", ("docs/a.md",)))


def test_wrong_arity_is_a_value_error_not_a_denial() -> None:
    with pytest.raises(ValueError):
        command_arguments(_command("write", ("docs/a.md",)))


def test_tool_entry_matches_arguments() -> None:
    assert tool_entry(_command("read", ("docs/a.md",))).tool == "Read"


def test_wire_shape_is_stable() -> None:
    """`GET /v1/tools` 的形状：改字段名等于改前端契约，要升 `CONTRACT`。"""
    assert CONTRACT == 1
    rows = tools.DEFAULT.to_json()
    assert [row["prefix"] for row in rows] == ["read", "write"]
    assert set(rows[0]) == {
        "prefix",
        "tool",
        "permission",
        "capability",
        "mutates",
        "observes",
        "summary",
    }
    assert all(isinstance(row["mutates"], bool) for row in rows)


def _command(name: str, args: tuple[str, ...]):
    from reassay.kernel.command import Command

    return Command(name=name, args=args)
