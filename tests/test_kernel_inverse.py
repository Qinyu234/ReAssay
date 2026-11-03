"""逆元：**判据是逐字节回滚，逆元本身必须是可解析的命令文本。**

用户 2026-11-03：

> 「顺指令是 A 到 B，逆指令就是逆算 B 到 A。总之只要你能做到就行。」

所以这里的每个测试都做同样四件事：

1. 用**真正的编辑函数**算出正指令改完的正文；
2. 拿注册表里那个工具的 `inverse()` 造逆指令；
3. **让逆指令文本重新过一遍文法**（`parse_command` + 注册表的参数解析）；
4. 断言还原出来的字节与原字节**完全相等**。

第 3 步是重点：解析不回来的逆元不是逆元。直接调用构造逆元时用的那个 Python
函数去"验证"它，等于什么都没证明。

## "完全"是什么意思

末尾换行也算：`"line\\n"` 与 `"line"` 不是一回事。回滚时悄悄吃掉一个换行，
在字符串比较里可能看不出来，在编辑器里就是改坏了文件。

## 遍历目录，不遍历名单

所有"每个可写工具"的测试都从 `tools.DEFAULT` **遍历**，不是在测试里抄一份工具名。
加一个工具文件而忘了逆元，这里就会红。
"""

from __future__ import annotations

import pytest

from reassay.kernel import tools
from reassay.kernel.command import parse_command
from reassay.kernel.editing import insert_line, replace_lines
from reassay.kernel.tools import (
    InverseError,
    Mutation,
    Tool,
    ToolRegistry,
    ToolRegistryError,
)
from reassay.kernel.tools.base import quote_argument


def apply_command(text: str, content: str) -> str:
    """把一条**命令文本**作用在 `content` 上，返回新正文。

    只覆盖会改正文的四条（`write` / `edit` / `insert` / `append`）；
    改名字的那几条（`delete_path` / `restore_path` / `move_path` / `copy_path`）
    验的是**造出来的指令文本**，它们是快照层的操作，不是正文变换。
    """
    command = parse_command(text)
    _, arguments = tools.arguments_for(command.args, prefix=command.name)
    pairs = dict(arguments)
    if command.name == "edit":
        return replace_lines(
            content, int(pairs["line"]), int(pairs["to"]), pairs["data"]
        ).data.decode("utf-8")
    if command.name == "insert":
        return insert_line(content, int(pairs["line"]), pairs["data"]).data.decode(
            "utf-8"
        )
    if command.name in ("write", "append"):
        data = pairs["data"]
        if command.name == "append":
            return content + data
        return data
    raise AssertionError(f"apply_command 不会执行 {command.name!r}")


def rollback(
    prefix: str,
    before: str,
    after: str,
    arguments: tuple[tuple[str, str], ...] = (),
    *,
    existed: bool = True,
    destination_before: str | None = None,
) -> str | None:
    """造逆指令、把它作用在 `after` 上，返回还原出来的正文。"""
    text = tools.DEFAULT.get(prefix).inverse(
        Mutation(
            path="p",
            arguments=arguments,
            before=before,
            after=after,
            existed=existed,
            destination_before=destination_before,
        )
    )
    if text is None:
        return None
    return apply_command(text, after)


# ---------------------------------------------------------------- edit：行区间


@pytest.mark.parametrize(
    "before,line,to,data",
    [
        # 行数不变。
        ("a\nb\nc", 2, 2, "X"),
        # 变短：3 行进，2 行出。
        ("a\nb\nc\nd", 2, 4, "B\nC"),
        # 变长：1 行进，2 行出。
        ("a\nz", 1, 1, "A\nB"),
        # 整份换掉，而且更多行。
        ("only", 1, 1, "one\ntwo\nthree"),
        # 单行文件，单行替换。
        ("solo", 1, 1, "other"),
        # 以换行结尾的文件：末尾的空行也是一行。
        ("a\nb\n", 2, 2, "X"),
    ],
)
def test_edit_line_range_roundtrips_exactly(
    before: str, line: int, to: int, data: str
) -> None:
    after = replace_lines(before, line, to, data).data.decode("utf-8")
    restored = rollback(
        "edit",
        before,
        after,
        (("line", str(line)), ("to", str(to)), ("data", data)),
    )
    assert restored == before


def test_edit_deleting_lines_roundtrips() -> None:
    """删掉一段（空 `data`）要能整段还回来。

    `edit` 没有"插入若干行"的写法（`insert` 只插一行），所以逆元退回整份写回；
    仍然逐字节精确，只是不如一段 `edit` 好看。
    """
    before = "keep\nDROP\nDROP2\nkeep2"
    after = replace_lines(before, 2, 3, "").data.decode("utf-8")
    assert after == "keep\nkeep2"
    assert rollback(
        "edit", before, after, (("line", "2"), ("to", "3"), ("data", ""))
    ) == before


def test_edit_deleting_the_tail_roundtrips() -> None:
    """删到文件末尾是最难的：改完之后连"下一行"都不存在了。"""
    before = "a\nb\nc"
    after = replace_lines(before, 2, 3, "").data.decode("utf-8")
    assert after == "a"
    assert rollback(
        "edit", before, after, (("line", "2"), ("to", "3"), ("data", ""))
    ) == before


def test_edit_replacing_a_line_with_an_empty_line_roundtrips() -> None:
    """把一行改成**空行**，逆元要还原成原来那一行而不是"删掉它"。

    `edit p 2 2 ""` 里的 `""` 表示删掉这一段，所以这一格也必须走整份写回。
    """
    before = "a\n\nb"
    after = replace_lines(before, 2, 2, "x").data.decode("utf-8")
    assert after == "a\nx\nb"
    restored = rollback(
        "edit", before, after, (("line", "2"), ("to", "2"), ("data", "x"))
    )
    assert restored == before


# ---------------------------------------------------------------- edit：string replace


def test_edit_string_replace_roundtrips() -> None:
    before = "alpha\nbeta\ngamma"
    after = "alpha\nBETA\ngamma"
    restored = rollback(
        "edit",
        before,
        after,
        (("old_string", "beta"), ("new_string", "BETA")),
    )
    assert restored == before


def test_edit_no_change_has_no_inverse() -> None:
    assert (
        rollback(
            "edit",
            "x",
            "x",
            (("line", "1"), ("to", "1"), ("data", "x")),
        )
        is None
    )


# ---------------------------------------------------------------- insert


@pytest.mark.parametrize("line", [1, 2, 3])
def test_insert_roundtrips(line: int) -> None:
    before = "one\ntwo"
    after = insert_line(before, line, "NEW").data.decode("utf-8")
    assert rollback("insert", before, after, (("line", str(line)),)) == before


def test_insert_into_empty_file_roundtrips() -> None:
    before = ""
    after = insert_line(before, 1, "first").data.decode("utf-8")
    assert after == "first"
    assert rollback("insert", before, after, (("line", "1"),)) == before


def test_insert_at_the_end_of_a_newline_terminated_file() -> None:
    before = "a\n"
    after = insert_line(before, 2, "b").data.decode("utf-8")
    assert after == "a\nb\n"
    assert rollback("insert", before, after, (("line", "2"),)) == before


# ---------------------------------------------------------------- write


def test_write_over_existing_roundtrips() -> None:
    assert rollback("write", "old body\nline two", "new body") == (
        "old body\nline two"
    )


def test_write_with_trailing_newline_roundtrips() -> None:
    """末尾换行必须活过往返——回滚最容易在这里"看起来对"。"""
    assert rollback("write", "line\n", "changed\n") == "line\n"


def test_write_creating_a_file_inverts_to_delete() -> None:
    """原本没有这个文件：写回空正文会留下一个空文件，原状是**没有文件**。"""
    mutation = Mutation(path="p", arguments=(), before="", after="hello", existed=False)
    assert tools.DEFAULT.get("write").inverse(mutation) == "delete_path p"


def test_write_on_an_existing_empty_file_writes_empty_back() -> None:
    """`before == ""` 分不出"空文件"与"没有文件"，`existed` 分得出。"""
    assert rollback("write", "", "hello", existed=True) == ""


def test_write_no_change_has_no_inverse() -> None:
    assert rollback("write", "same", "same") is None


# ---------------------------------------------------------------- append


def test_append_whole_lines_roundtrips() -> None:
    before = "first"
    after = "first\nsecond\nthird"
    assert rollback(
        "append", before, after, (("data", "\nsecond\nthird"),)
    ) == before


def test_append_continues_the_last_line() -> None:
    before = "first"
    after = "first and more"
    assert rollback("append", before, after, (("data", " and more"),)) == before


def test_append_to_a_newline_terminated_file_roundtrips() -> None:
    before = "first\n"
    after = "first\nsecond"
    assert rollback("append", before, after, (("data", "second"),)) == before


def test_append_creating_a_file_inverts_to_delete() -> None:
    mutation = Mutation(
        path="p", arguments=(("data", "hello"),), before="", after="hello", existed=False
    )
    assert tools.DEFAULT.get("append").inverse(mutation) == "delete_path p"


def test_append_no_change_has_no_inverse() -> None:
    assert rollback("append", "same", "same", (("data", ""),)) is None


# ---------------------------------------------------------------- 改名字的四条


def test_delete_inverts_to_restore() -> None:
    """删除留下墓碑，字节还在里面：逆元是**揭掉墓碑**，不是再写一遍正文。"""
    mutation = Mutation(path="p", arguments=(), before="content", after="")
    assert tools.DEFAULT.get("delete_path").inverse(mutation) == "restore_path p"


def test_restore_inverts_to_delete() -> None:
    mutation = Mutation(path="p", arguments=(), before="", after="content")
    assert tools.DEFAULT.get("restore_path").inverse(mutation) == "delete_path p"


def test_move_inverts_to_the_reverse_move() -> None:
    mutation = Mutation(
        path="src", arguments=(("to", "dst"),), before="x", after=""
    )
    assert tools.DEFAULT.get("move_path").inverse(mutation) == "move_path dst src"


def test_copy_inverts_to_deleting_the_copy() -> None:
    """目标原本不存在：复制回去会让目标留在那里，原状是**没有目标**。"""
    mutation = Mutation(path="src", arguments=(("to", "dst"),), before="x", after="x")
    assert tools.DEFAULT.get("copy_path").inverse(mutation) == "delete_path dst"


def test_copy_over_existing_content_inverts_to_writing_it_back() -> None:
    """目标原本**有内容**（被覆盖）：逆元必须把旧内容写回去，不能只删掉。"""
    mutation = Mutation(
        path="src",
        arguments=(("to", "dst"),),
        before="x",
        after="x",
        destination_before="old",
    )
    assert (
        tools.DEFAULT.get("copy_path").inverse(mutation)
        == 'write dst "old"'
    )


# ---------------------------------------------------------------- 引号


def test_quote_argument_switches_to_single_quotes() -> None:
    """正文里有双引号时改用单引号——两种引号都有就没有容器，直接报错。"""
    assert quote_argument('say "hi"') == '\'say "hi"\''
    assert parse_command(f"write p {quote_argument('say \"hi\"')}").args[1] == (
        'say "hi"'
    )
    with pytest.raises(InverseError):
        quote_argument("both \" and ' here")


# ---------------------------------------------------------------- 注册表：逆元必须存在


def test_every_mutating_tool_carries_its_own_inverse() -> None:
    mutating = [tool for tool in tools.DEFAULT.all() if tool.mutates]
    assert mutating, "一个可写工具都没有；这张表就只剩读入口了"
    for tool in mutating:
        assert type(tool).inverse is not Tool.inverse, (
            f"{tool.prefix} 改世界但没写 inverse。"
            "没有所谓不可逆的操作，只有没定义的逆元。"
        )


def test_read_only_tools_carry_no_inverse() -> None:
    for tool in tools.DEFAULT.all():
        if not tool.mutates:
            assert type(tool).inverse is Tool.inverse, (
                f"{tool.prefix} 是只读的；只有改世界才有逆元"
            )


def test_no_change_means_no_inverse_for_every_tool() -> None:
    """**统一语义**：`before == after` 时所有工具的逆元都是 `None`。

    这是"什么都没发生就不许产生撤销动作"的同一条规矩，对每个工具都成立，
    所以按目录遍历一次，而不是各写一遍。
    """
    for tool in tools.DEFAULT.all():
        if not tool.mutates:
            continue
        mutation = Mutation(path="p", arguments=(), before="same", after="same")
        assert tool.inverse(mutation) is None


def test_a_mutating_tool_without_an_inverse_is_a_build_error() -> None:
    """注册表拒绝建表，而不是放过一条撤不掉的改动。"""

    class Irreversible(Tool):
        prefix = "write"
        tool = "Write"
        permission = tools.Permission.WRITE
        capability = "write"
        mutates = True

        def arguments(
            self, args: tuple[str, ...], meta: object
        ) -> tuple[str, tuple[tuple[str, str], ...]]:
            return args[0], ()

    with pytest.raises(ToolRegistryError, match="defines no inverse"):
        ToolRegistry((Irreversible(),))


def test_a_read_only_tool_declaring_an_inverse_is_a_build_error() -> None:
    class Overeager(Tool):
        prefix = "read"
        tool = "Read"
        permission = tools.Permission.READ
        capability = "read"
        observes = True

        def arguments(
            self, args: tuple[str, ...], meta: object
        ) -> tuple[str, tuple[tuple[str, str], ...]]:
            return args[0], ()

        def inverse(self, mutation: Mutation) -> str | None:
            return "delete_path p"

    with pytest.raises(ToolRegistryError, match="only mutations have inverses"):
        ToolRegistry((Overeager(),))
