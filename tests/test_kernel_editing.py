"""`edit` / `insert`：三种形态 + LF 归一（06 §3）。

分两层测：
1. **纯函数**（`editing`）——不碰工作区，逐条钉住 06 写下的不变式；
2. **进内核**（`Kernel.submit`）——真实走一遍授权 → 执行 → 记账，确认它和 `write`
   用**同一个** CAS，且失败时什么都不发生。
"""

from __future__ import annotations

import time

import pytest

from reassay.kernel import editing
from reassay.kernel.command import Command
from reassay.kernel.session import Kernel, Request, ResultStatus, Source
from reassay.kernel.grants import Grant
from reassay.kernel.state import VersionedWorkspace


# ---------------------------------------------------------------- 纯函数

def test_string_replace_hits_exactly_once() -> None:
    outcome = editing.replace_text("a\nb\nc", "b", "B")
    assert outcome.data == b"a\nB\nc"
    assert outcome.changed is True


def test_string_replace_missing_is_edit_no_match() -> None:
    with pytest.raises(editing.EditError) as caught:
        editing.replace_text("a\nb", "zz", "x")
    assert caught.value.code == "edit_no_match"


def test_string_replace_many_without_flag_is_not_unique() -> None:
    with pytest.raises(editing.EditError) as caught:
        editing.replace_text("x\ny\nx", "x", "z")
    assert caught.value.code == "edit_not_unique"
    assert "第 1 行" in str(caught.value)


def test_string_replace_all_replaces_every_occurrence() -> None:
    outcome = editing.replace_text("x\ny\nx", "x", "z", replace_all=True)
    assert outcome.data == b"z\ny\nz"


def test_string_replace_empty_old_is_refused() -> None:
    with pytest.raises(editing.EditError) as caught:
        editing.replace_text("a", "", "x")
    assert caught.value.code == "edit_empty_old_string"


def test_string_replace_multiline_old_string() -> None:
    outcome = editing.replace_text("a\nb\nc\n", "a\nb", "A")
    assert outcome.data == b"A\nc\n"


def test_insert_at_head() -> None:
    """`line=1` 是文件头（用户："insert p 1 插入后会从第一行开始"）。"""
    assert editing.insert_line("a\nb", 1, "first").data == b"first\na\nb"


def test_insert_becomes_the_given_line() -> None:
    """插到中间：新行成为第 2 行，原来的第 2 行挪到第 3 行。"""
    assert editing.insert_line("a\nb", 2, "mid").data == b"a\nmid\nb"


def test_insert_after_last_line() -> None:
    """`line = len+1` 是追加到末尾。"""
    assert editing.insert_line("a\nb", 3, "last").data == b"a\nb\nlast"


def test_insert_out_of_range() -> None:
    with pytest.raises(editing.EditError) as caught:
        editing.insert_line("a\nb", 4, "x")
    assert caught.value.code == "line_out_of_range"
    assert "1..3" in str(caught.value)


def test_insert_zero_is_out_of_range() -> None:
    """**行号从 1 开始**：`0` 不再是"文件头"，是个越界值。"""
    with pytest.raises(editing.EditError) as caught:
        editing.insert_line("a\nb", 0, "x")
    assert caught.value.code == "line_out_of_range"


def test_insert_multiline_is_refused() -> None:
    with pytest.raises(editing.EditError) as caught:
        editing.insert_line("a", 1, "x\ny")
    assert caught.value.code == "insert_needs_single_line"


def test_replace_lines_single() -> None:
    """`line == to` 是"换一行"——这个形态的特例。"""
    assert editing.replace_lines("a\nb\nc", 2, 2, "B").data == b"a\nB\nc"


def test_replace_lines_several_inclusive() -> None:
    """用户："中间的是被替换的行"——第 line…to 行**含两端**，1-based。"""
    assert editing.replace_lines("a\nb\nc\nd", 2, 3, "X").data == b"a\nX\nd"


def test_replace_lines_body_may_be_multiline() -> None:
    assert editing.replace_lines("a\nb\nc", 1, 1, "x\ny\nz").data == b"x\ny\nz\nb\nc"


def test_replace_lines_empty_body_deletes() -> None:
    """**空文本 = 删掉这一段**，不是"换成一个空行"。重放指令依赖这条。"""
    assert editing.replace_lines("a\nb\nc", 2, 2, "").data == b"a\nc"


def test_replace_lines_reversed_is_refused() -> None:
    """用户："检查循序"。"""
    with pytest.raises(editing.EditError) as caught:
        editing.replace_lines("a\nb\nc", 3, 2, "x")
    assert caught.value.code == "line_reversed"


def test_replace_lines_out_of_range() -> None:
    with pytest.raises(editing.EditError) as caught:
        editing.replace_lines("a\nb\nc", 1, 4, "x")
    assert caught.value.code == "line_out_of_range"


def test_replace_lines_zero_invalid_on_empty_file() -> None:
    with pytest.raises(editing.EditError) as caught:
        editing.replace_lines("", 1, 1, "x")
    assert caught.value.code == "line_out_of_range"


def test_insert_into_empty_file() -> None:
    """空文件只有 `insert 1` 能往里写（1-based）。"""
    assert editing.insert_line("", 1, "x").data == b"x"


@pytest.mark.parametrize(
    "raw",
    [b"a\r\nb", b"a\rb", b"a\r\n\r\nb", b"\r\n"],
)
def test_crlf_and_bare_cr_become_lf(raw: bytes) -> None:
    assert b"\r" not in editing.normalize_newlines(raw)


def test_non_utf8_bytes_survive_normalization() -> None:
    assert editing.normalize_newlines(b"\xff\xfe\nx") == b"\xff\xfe\nx"


def test_split_lines_keeps_trailing_empty_line() -> None:
    assert editing.split_lines("a\nb\n") == ["a", "b", ""]
    assert editing.split_lines("") == []


# ---------------------------------------------------------------- 进内核

def _kernel(content: str | None = None) -> tuple[Kernel, VersionedWorkspace]:
    workspace = VersionedWorkspace(paths=("docs/",))
    kernel = Kernel(workspace)
    for capability in ("write", "edit", "insert"):
        kernel.issue_grant(
            Grant(
                grant_id=f"g-{capability}",
                subject="alice",
                capability=capability,
                version=1,
                paths=("docs/",),
                issued_by="human:alice",
                issued_at=0.0,
                expires_at=time.time() + 3600,
            )
        )
    if content is not None:
        kernel.write(
            subject="alice",
            target="docs/a.md",
            data=content.encode("utf-8"),
            base_snapshot=workspace.current.snapshot_id,
            expected_blob=None,
        )
    return kernel, workspace


def _edit(
    kernel: Kernel,
    workspace: VersionedWorkspace,
    pin=None,
    **arguments: str,
):
    return kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="edit",
            target="docs/a.md",
            arguments=tuple(arguments.items()),
            snapshot=workspace.current.snapshot_id,
            pin=pin,
        )
    )


def _read(workspace: VersionedWorkspace) -> str:
    return workspace.read("docs/a.md").data.decode("utf-8")


def test_edit_through_the_kernel_creates_a_snapshot() -> None:
    kernel, workspace = _kernel("a\nb\nc\n")
    before = workspace.current.snapshot_id
    result = _edit(kernel, workspace, old_string="b", new_string="B")
    assert result.status is ResultStatus.OK
    assert _read(workspace) == "a\nB\nc\n"
    assert result.snapshot != before


def test_edit_failure_changes_nothing() -> None:
    """改不动时**什么都没发生**：没有新快照，状态不变，结果是 failed + 原因。"""
    kernel, workspace = _kernel("a\nb\n")
    before = workspace.current.snapshot_id
    result = _edit(kernel, workspace, old_string="zz", new_string="x")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "edit_no_match"
    assert workspace.current.snapshot_id == before
    assert _read(workspace) == "a\nb\n"


def test_edit_line_mode_through_the_kernel() -> None:
    """1-based：第 2…3 行换成 X，`b` 与 `c` 一起去掉。"""
    kernel, workspace = _kernel("a\nb\nc\nd\n")
    result = _edit(kernel, workspace, line="2", to="3", data="X")
    assert result.status is ResultStatus.OK
    assert _read(workspace) == "a\nX\nd\n"


def test_edit_needs_a_grant() -> None:
    """注册 ≠ 授权：有 `edit` 这个能力，不代表能改。"""
    workspace = VersionedWorkspace(paths=("docs/",))
    kernel = Kernel(workspace)
    result = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="edit",
            target="docs/a.md",
            arguments=(("old_string", "a"), ("new_string", "b")),
            snapshot=workspace.current.snapshot_id,
        )
    )
    assert result.status is ResultStatus.DENIED


def test_insert_through_the_kernel() -> None:
    kernel, workspace = _kernel("a\nb\n")
    result = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="insert",
            target="docs/a.md",
            arguments=(("line", "1"), ("data", "head")),
            snapshot=workspace.current.snapshot_id,
        )
    )
    assert result.status is ResultStatus.OK
    assert _read(workspace) == "head\na\nb\n"


def test_write_normalizes_crlf_through_the_kernel() -> None:
    """用户："统一使用 linux 格式储存"。"""
    kernel, workspace = _kernel()
    kernel.write(
        subject="alice",
        target="docs/crlf.md",
        data=b"a\r\nb",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    assert workspace.read("docs/crlf.md").data == b"a\nb"


def test_write_to_an_empty_path_is_a_fresh_file() -> None:
    kernel, workspace = _kernel()
    result = kernel.write(
        subject="alice",
        target="docs/new.md",
        data=b"",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    assert result.status is ResultStatus.OK


def test_command_for_edit_carries_old_and_new() -> None:
    """注册表把指令文本翻译成内核参数——这条把两端接上。"""
    from reassay.kernel.session import command_arguments

    target, arguments = command_arguments(
        Command(name="edit", args=("docs/a.md", "old", "new"))
    )
    assert target == "docs/a.md"
    assert dict(arguments) == {"old_string": "old", "new_string": "new"}


def test_edit_inside_a_tick_reads_the_liftoff_snapshot() -> None:
    """"每次都看起跳"：`edit` 读的是**拍初**快照，不是刚才改过的那份。

    所以同一拍里第二条 `edit` 看不见第一条的改动——找不到就是找不到，
    而不是悄悄基于新内容再改一遍。
    """
    from reassay.kernel.session import Pin

    kernel, workspace = _kernel("a\nb\n")
    pin = Pin(tick=1, snapshot=workspace.current.snapshot_id)
    first = _edit(kernel, workspace, old_string="a", new_string="A", pin=pin)
    # 工作区已经变成 "A\nb\n"，但 pin 还指着拍初那一刻
    second = _edit(kernel, workspace, old_string="A", new_string="AA", pin=pin)
    assert first.status is ResultStatus.OK
    assert second.status is ResultStatus.DENIED
    # 拍初基线已不是当前快照 → 在 CAS 那一层就被挡下，根本没读到内容
    assert second.refusal.value == "stale_snapshot"
