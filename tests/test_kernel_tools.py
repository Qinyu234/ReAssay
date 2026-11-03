"""工具注册表：**前缀、参数、权限只有一张表。**

判据来自 01 §6.3（权限只有读 / 写 / 执行）、H2（注册 ≠ 授权）与 06 §1
（表里写"设计稿"的前缀，这里不能有）。
"""

from __future__ import annotations

import pytest

from reassay.kernel import tools
from reassay.kernel.command import Command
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
    """**线上认几条，表里有几条。** 加工具文件时这条会提醒你改测试。

    顺序是 `tools/fixed/` 按文件名、再 `tools/append/` 按文件名——目录列表
    本身就是这张表，不另写一份顺序。
    """
    assert tools.DEFAULT.prefixes() == (
        "copy_path",
        "delete_path",
        "edit",
        "insert",
        "list_dir",
        "move_path",
        "read",
        # **删除的逆**：`delete_path` 放的是墓碑（看不见 + 锁住），
        # 没有这一条，删掉的名字就永远占着（06 §3.6.7）。
        "restore_path",
        "stat_blob",
        "stat_path",
        "write",
        # 逆元用的内容地址容器：正文装不进引号串时换成它（06 §1「逆元」）。
        "write_blob",
        # 追加形态：只往末尾加，效果由 heartbeat 统一监听；它也是写指令。
        "append",
    )


def test_permission_is_only_read_write_execute() -> None:
    """用户 2026-10-30：**权限只有读 / 写 / 执行**，没有第四类。"""
    assert {p.value for p in Permission} == {"read", "write", "execute"}


def test_every_prefix_maps_to_a_permission() -> None:
    for entry in tools.DEFAULT.all():
        assert entry.permission in set(Permission)


def test_read_is_read_only_write_is_write() -> None:
    assert tools.DEFAULT.get("read").permission is Permission.READ
    assert tools.DEFAULT.get("read").mutates is False
    for prefix in (
        "write",
        "edit",
        "insert",
        "delete_path",
        "move_path",
        "copy_path",
        "append",
    ):
        assert tools.DEFAULT.get(prefix).permission is Permission.WRITE
        assert tools.DEFAULT.get(prefix).mutates is True


def test_new_readers_are_read_only() -> None:
    for prefix in ("list_dir", "stat_path", "stat_blob"):
        entry = tools.DEFAULT.get(prefix)
        assert entry.permission is Permission.READ
        assert entry.mutates is False
        assert entry.observes is True


def test_append_is_a_write_tool_in_the_append_directory() -> None:
    """`append` 是**写指令**，不是执行类。

    用户 2026-11-03：「exec 不是指令，不需要在意」。它走与 `write` 同一套 CAS
    与逆元；`run_exec`（真正的执行类）仍不做，所以执行权限下**一个工具都没有**。
    """
    assert tools.DEFAULT.get("append").permission is Permission.WRITE
    assert tools.DEFAULT.get("append").mutates is True
    assert tools.DEFAULT.by_permission(Permission.EXECUTE) == ()
    assert "run_exec" not in tools.DEFAULT


def test_design_sheet_prefixes_are_not_registered() -> None:
    """06 §1 标"设计稿"的前缀**不在表里**——表只收录跑得起来的。

    2026-10-30 之前这里是六项；`list_dir` / `stat_path` / `delete_path` /
    `move_path` / `copy_path` 已经落地（见 `test_kernel_paths_tools.py`），
    所以现在只剩 `run_exec` 与 `@from`（它有自己的一行，靠元数据表达）。
    """
    for prefix in ("run_exec",):
        assert prefix not in tools.DEFAULT
        with pytest.raises(KeyError):
            tools.DEFAULT.get(prefix)


def test_from_is_not_a_prefix_but_meta() -> None:
    """`@from` 不是前缀：它挂在 `write` 上，所以**表里没有一行叫 from**。"""
    assert "from" not in tools.DEFAULT
    assert "write" in tools.DEFAULT


def test_tool_names_follow_claude_code() -> None:
    """用户 2026-10-30：唯一匹配用 Claude Code 的取名。"""
    assert tools.DEFAULT.get("edit").tool == "Edit"
    assert tools.DEFAULT.get("insert").tool == "Insert"


def test_new_tools_use_pascal_case_unix_names() -> None:
    """新加的五项沿用同一套取名：`ListDir` / `StatPath` / `DeletePath` / …"""
    assert tools.DEFAULT.get("list_dir").tool == "ListDir"
    assert tools.DEFAULT.get("stat_path").tool == "StatPath"
    assert tools.DEFAULT.get("delete_path").tool == "DeletePath"
    assert tools.DEFAULT.get("move_path").tool == "MovePath"
    assert tools.DEFAULT.get("copy_path").tool == "CopyPath"
    assert tools.DEFAULT.get("append").tool == "Append"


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
    class Stray(Tool):
        prefix = "read"
        tool = "Read"
        permission = Permission.READ
        capability = "something_else"

        def arguments(
            self, args: tuple[str, ...], meta: object
        ) -> tuple[str, tuple[tuple[str, str], ...]]:
            return "", ()

    with pytest.raises(ToolRegistryError):
        ToolRegistry((Stray(),))


def test_every_tool_file_is_discovered() -> None:
    """**加一个文件就够了**：目录里每个模块都被收进表，不需要第二处登记。"""
    import importlib
    import pkgutil

    shipped = 0
    for package_name in ("fixed", "append"):
        full = f"reassay.kernel.tools.{package_name}"
        package = importlib.import_module(full)
        names = [
            info.name
            for info in pkgutil.iter_modules(package.__path__)
            if not info.name.startswith("_")
        ]
        assert names, f"tools/{package_name}/ 里一个工具文件都没有"
        for name in names:
            module = importlib.import_module(f"{full}.{name}")
            assert isinstance(module.TOOL, Tool), (
                f"tools/{package_name}/{name}.py 必须导出一个模块级 `TOOL`"
            )
            assert module.TOOL.prefix == name
        shipped += len(names)
    assert len(tools.DEFAULT) == shipped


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


def test_edit_string_replace_arguments() -> None:
    target, arguments = command_arguments(
        _command("edit", ("docs/a.md", "old", "new"))
    )
    assert (target, dict(arguments)) == (
        "docs/a.md",
        {"old_string": "old", "new_string": "new"},
    )


def test_edit_replace_all_is_read_from_meta() -> None:
    _, arguments = command_arguments(
        _command(
            "edit",
            ("docs/a.md", "old", "new"),
            (("replace_all", "true"),),
        )
    )
    assert dict(arguments)["replace_all"] == "true"


def test_edit_replace_all_rejects_non_boolean() -> None:
    with pytest.raises(ValueError):
        command_arguments(
            _command("edit", ("docs/a.md", "o", "n"), (("replace_all", "maybe"),))
        )


def test_edit_line_mode_when_second_arg_is_numeric() -> None:
    target, arguments = command_arguments(
        _command("edit", ("docs/a.md", "3", "7", "body"))
    )
    assert (target, dict(arguments)) == (
        "docs/a.md",
        {"line": "3", "to": "7", "data": "body"},
    )


def test_edit_mode_text_escapes_the_numeric_ambiguity() -> None:
    target, arguments = command_arguments(
        _command("edit", ("docs/a.md", "1", "2"), (("mode", "text"),))
    )
    assert (target, dict(arguments)) == (
        "docs/a.md",
        {"old_string": "1", "new_string": "2", "mode": "text"},
    )


def test_edit_line_mode_needs_three_args() -> None:
    with pytest.raises(ValueError):
        command_arguments(_command("edit", ("docs/a.md", "3", "7")))


def test_insert_arguments() -> None:
    target, arguments = command_arguments(
        _command("insert", ("docs/a.md", "2", "new line"))
    )
    assert (target, dict(arguments)) == (
        "docs/a.md",
        {"line": "2", "data": "new line"},
    )


def test_insert_rejects_negative_line() -> None:
    with pytest.raises(ValueError):
        command_arguments(_command("insert", ("docs/a.md", "-1", "x")))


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
    assert [row["prefix"] for row in rows] == list(tools.DEFAULT.prefixes())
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


def test_new_arguments_come_from_the_table() -> None:
    """五个新前缀的参数读法。**一个路径的三项共用一个工厂**，两个路径的两项也是。"""
    for prefix in ("list_dir", "stat_path", "delete_path"):
        target, arguments = command_arguments(_command(prefix, ("docs/a.md",)))
        assert (target, arguments) == ("docs/a.md", ())
    for prefix in ("move_path", "copy_path"):
        target, arguments = command_arguments(
            _command(prefix, ("docs/a.md", "docs/b.md"))
        )
        assert (target, dict(arguments)) == ("docs/a.md", {"to": "docs/b.md"})


def test_list_dir_and_stat_path_allow_the_root() -> None:
    """根不是一条路径，但只读的那两项要能指它（`list_dir` = 列根）。"""
    assert command_arguments(_command("list_dir", ()))[0] == "."
    assert command_arguments(_command("stat_path", ()))[0] == "."


def test_delete_path_requires_a_path() -> None:
    """**写入类不许省略目标**："删掉默认那个"是绝不该有的语义。"""
    with pytest.raises(ValueError):
        command_arguments(_command("delete_path", ()))


def test_stat_blob_takes_one_address() -> None:
    target, arguments = command_arguments(_command("stat_blob", ("abc123",)))
    assert (target, arguments) == ("abc123", ())
    with pytest.raises(ValueError):
        command_arguments(_command("stat_blob", ("a", "b")))


def test_wants_meta_is_declared_per_row() -> None:
    """哪一行收元数据由表声明，**不靠捕获 `TypeError` 去猜**（那会吞掉真 bug）。

    `write` 也收：`@fromN` 是写指令的一部分（06 §4），不是留痕元数据。
    """
    assert tools.DEFAULT.get("edit").wants_meta is True
    assert tools.DEFAULT.get("write").wants_meta is True
    for prefix in ("read", "insert", "list_dir", "delete_path", "stat_path"):
        assert tools.DEFAULT.get(prefix).wants_meta is False


def _command(
    name: str, args: tuple[str, ...], meta: tuple[tuple[str, str], ...] = ()
) -> Command:
    return Command(name=name, args=args, meta=meta)
