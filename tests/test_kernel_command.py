"""指令文本：**前端唯一的输出，后端唯一的输入**。

验收标准只有三条：

1. **一套解析器**：`read` / `write` 与 `bash` 用同一份前缀文法，不是每个工具一套；
2. **越界即拒**：shell 元字符、未闭合引号、空命令、换行——在解析阶段就没有意义；
3. **前端不送快照**：`@base` / `@expected` 只作留痕，判定用的基线由后端取。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel import Gateway, Source, ViewState
from reassay.kernel.command import (
    AuditMeta,
    Command,
    CommandError,
    audit_meta,
    format_command,
    parse_command,
)
from reassay.kernel.session import UnknownCommand, command_arguments


def _grant_file(root: Path, subject: str = "human:web") -> None:
    (root / "grants.jsonl").write_text(
        json.dumps(
            {
                "grant_id": "g1",
                "subject": subject,
                "capability": "write",
                "version": 1,
                "paths": ["docs/"],
                "issued_by": "human:alice",
                "issued_at": 0.0,
                "expires_at": 9999999999.0,
                "max_cost": 0,
                "snapshot": None,
            }
        )
        + "\n",
        encoding="utf-8",
    )


def _gateway(root: Path) -> Gateway:
    _grant_file(root)
    return Gateway.open(state_dir=root, paths=("docs/",))


def test_parse_positional_and_meta() -> None:
    command = parse_command('write docs/a.md "hello world" @base=abc @expected=def')

    assert command == Command(
        name="write",
        args=("docs/a.md", "hello world"),
        meta=(("base", "abc"), ("expected", "def")),
    )
    assert command.value("base") == "abc"
    assert command.value("missing", "fallback") == "fallback"


def test_parse_keeps_read_positional_shape() -> None:
    assert parse_command("read docs/a.md 20 40").args == ("docs/a.md", "20", "40")
    assert parse_command("  read   docs/a.md  ").args == ("docs/a.md",)


def test_meta_must_be_contiguous_at_the_end() -> None:
    with pytest.raises(CommandError, match="末尾"):
        parse_command("write a @base=1 b")


@pytest.mark.parametrize(
    "text",
    [
        "write a | b",
        "write a & b",
        "write a ; b",
        "write a > b",
        "write a $HOME",
        "write a `id`",
        "write a *",
        "write a ~/x",
        'write a "unclosed',
        "",
        "   ",
        "write a\nread b",
        "wr/ite a",
        "write a @base=1 @base=2",
        "write a @base",
    ],
)
def test_rejects_out_of_grammar(text: str) -> None:
    with pytest.raises(CommandError):
        parse_command(text)


def test_meta_value_rejects_control_and_quotes() -> None:
    with pytest.raises(CommandError):
        parse_command('write a @base="a\tb"')


def test_round_trip_format_and_parse() -> None:
    command = parse_command('write "docs/a b.md" "two words" @base=abc')

    assert parse_command(format_command(command)) == command
    assert format_command(parse_command("read docs/a.md")) == "read docs/a.md"


def test_audit_meta_only_keeps_known_keys() -> None:
    command = parse_command("write a b @base=1 @expected=2 @idem=k1")

    assert isinstance(audit_meta(command), AuditMeta)
    assert dict(audit_meta(command)) == {"base": "1", "expected": "2"}


def test_command_arguments_maps_positional_args() -> None:
    target, arguments = command_arguments(parse_command("write docs/a.md hello"))
    assert (target, dict(arguments)) == ("docs/a.md", {"data": "hello"})

    target, arguments = command_arguments(parse_command("read docs/a.md 20 40"))
    assert (target, dict(arguments)) == (
        "docs/a.md",
        {"offset": "20", "limit": "40"},
    )


def test_command_arguments_rejects_unknown_prefix() -> None:
    with pytest.raises(UnknownCommand):
        command_arguments(parse_command("frobnicate docs/a.md"))


def test_command_arguments_rejects_wrong_arity() -> None:
    with pytest.raises(ValueError):
        command_arguments(parse_command("write docs/a.md"))


def test_accept_writes_without_frontend_snapshot(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)

    result = gateway.accept('write docs/a.md "one"', user_id="human:web")
    second = gateway.accept('write docs/a.md "two"', user_id="human:web")

    assert result.status.value == "ok"
    assert second.status.value == "ok"
    assert gateway.read_text(second.snapshot, "docs/a.md") == "two"


def test_accept_records_raw_text_for_replay(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)

    result = gateway.accept('write docs/a.md "audit me"', user_id="human:web")
    execution = gateway.execution(result.execution_id)

    assert execution.instruction["command"] == 'write docs/a.md "audit me"'
    assert execution.instruction["subject"] == "human:web"


def test_accept_reads_without_a_second_endpoint(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    gateway.accept('write docs/a.md "hello"', user_id="human:web")

    result = gateway.accept("read docs/a.md", user_id="human:web")

    assert result.data == b"hello"


def test_accept_denies_without_a_grant(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))

    result = gateway.accept('write docs/a.md "x"', user_id="human:web")

    assert result.status.value == "denied"
    assert result.refusal.value == "unauthorized"


def test_accept_does_not_branch_on_source(tmp_path: Path) -> None:
    """X-7：模型来源走同一条路径，**没有第二套判定**。"""
    gateway = _gateway(tmp_path)

    result = gateway.accept(
        'write docs/a.md "x"', user_id="model:planner", source=Source.MODEL
    )

    assert result.status.value == "denied"
    assert result.refusal.value == "unauthorized"


def test_view_current_differs_after_each_accept(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    before = gateway.view()

    gateway.accept('write docs/a.md "one"', user_id="human:web")
    after = gateway.view()

    assert len(after.snapshots) == len(before.snapshots) + 1
    assert isinstance(after, ViewState)
