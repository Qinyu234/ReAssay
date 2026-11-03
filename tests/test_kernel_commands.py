"""**两张表：forward（发生了什么）与 reverse（怎么撤回去）。**

用户 2026-11-03：

> 「是记录 forward 和 reverse 两张表。」
> 「snapshot 功能保留，但不是每一步必须储存。」

所以这里验的不是"逆元算得对不对"（那在 `test_kernel_inverse.py`），而是：

1. 每次成功的写，**两张表各长一行**，用同一个 `action_id` 对齐；
2. reverse 表里的那条命令**能重新提交**，而且提交之后世界回到改之前
   （这就是"逆序重放"的最小一步）；
3. 两张表**各自落盘**（`forward.jsonl` / `reverse.jsonl`），重开状态目录还在；
4. 没有逆指令时**必须留下理由**：`no_change`（没改世界）与 `unrepresentable`
   （改动写不成一条命令）不是同一件事；
5. 快照**不再是每步必须存**的：默认不逐写落盘，要就得显式要。
"""

from __future__ import annotations

from pathlib import Path

from reassay.kernel.commands import JSONLCommandLog
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.persist import open_kernel
from reassay.kernel.command import parse_command
from reassay.kernel.session import (
    Request,
    ResultStatus,
    Source,
    command_arguments,
)


def _grant(gateway: Gateway, capability: str) -> None:
    gateway.kernel.issue_grant(
        Grant(
            grant_id=f"g-{capability}",
            subject="human:web",
            capability=capability,
            version=1,
            paths=("docs/",),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=9_999_999_999.0,
        )
    )


def _open(tmp_path: Path) -> Gateway:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    for capability in (
        "write",
        "delete_path",
        "restore_path",
        "edit",
        "append",
        "insert",
        "write_blob",
    ):
        _grant(gateway, capability)
    return gateway


def _text(gateway: Gateway, path: str) -> str:
    return gateway.read_text(gateway.kernel.snapshot.snapshot_id, path)


# ---------------------------------------------------------------- 两张表对齐


def test_a_write_records_one_row_in_each_table(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    result = gateway.accept('write docs/a.md "hello"', user_id="human:web")
    assert result.status is ResultStatus.OK

    tables = gateway.commands
    assert len(tables) == 1
    forward = tables.forwards()[0]
    reverse = tables.reverses()[0]
    assert forward.action_id == reverse.action_id == result.action_id
    # forward 说的是"当时到底写了什么"——原文，不是重建的近似文本。
    assert forward.command == 'write docs/a.md "hello"'
    assert forward.capability == "write"
    assert forward.snapshot_before != forward.snapshot_after
    # 这个文件原本不存在，所以逆指令是**去掉名字**，不是写回空正文。
    assert reverse.command == "delete_path docs/a.md"
    # 同一条结果也把逆指令带回去了（前端与回滚不需要再算一遍）。
    assert result.inverse == "delete_path docs/a.md"


def test_reads_do_not_grow_the_tables(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    gateway.accept('write docs/a.md "hello"', user_id="human:web")
    before = len(gateway.commands)
    gateway.accept("read docs/a.md", user_id="human:web")
    assert len(gateway.commands) == before


# ---------------------------------------------------------------- 逆序重放


def test_the_reverse_command_can_be_submitted_and_undoes_the_write(
    tmp_path: Path,
) -> None:
    """**回滚 = 把 reverse 表里的那条命令再提交一次。**"""
    gateway = _open(tmp_path)
    first = gateway.accept('write docs/a.md "one"', user_id="human:web")
    assert first.status is ResultStatus.OK
    second = gateway.accept('write docs/a.md "two"', user_id="human:web")
    assert second.status is ResultStatus.OK
    assert _text(gateway, "docs/a.md") == "two"

    reverse = gateway.commands.reverse_of(second.action_id)
    assert reverse is not None and reverse.command is not None
    assert reverse.command == 'write docs/a.md "one"'

    undone = gateway.accept(reverse.command, user_id="human:web")
    assert undone.status is ResultStatus.OK
    assert _text(gateway, "docs/a.md") == "one"


def test_undoing_a_created_file_takes_the_name_away(tmp_path: Path) -> None:
    """创建出来的文件，逆元是 `delete_path`：墓碑占住名字，正文还在对象库。"""
    gateway = _open(tmp_path)
    created = gateway.accept('write docs/a.md "hello"', user_id="human:web")
    reverse = gateway.commands.reverse_of(created.action_id)
    assert reverse is not None and reverse.command == "delete_path docs/a.md"

    undone = gateway.accept(reverse.command, user_id="human:web")
    assert undone.status is ResultStatus.OK
    visible = {
        version.path
        for _, version in gateway.kernel.workspace.snapshot(
            gateway.kernel.snapshot.snapshot_id
        ).visible_versions()
    }
    assert "docs/a.md" not in visible
    # **不是真删**：内容还在对象库里（用户 2026-11-01 的 rm 语义）。
    assert gateway.kernel.workspace.snapshot(
        gateway.kernel.snapshot.snapshot_id
    ).holds("docs/a.md")


def test_append_and_its_reverse_roundtrip(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    gateway.accept('write docs/a.md "first"', user_id="human:web")
    grown = gateway.accept('append docs/a.md "\\nsecond"', user_id="human:web")
    assert grown.status is ResultStatus.OK
    assert _text(gateway, "docs/a.md") == "first\nsecond"
    reverse = gateway.commands.reverse_of(grown.action_id)
    assert reverse is not None and reverse.command is not None
    undone = gateway.accept(reverse.command, user_id="human:web")
    assert undone.status is ResultStatus.OK
    assert _text(gateway, "docs/a.md") == "first"


# ---------------------------------------------------------------- 没有逆指令时


def test_writing_the_same_bytes_records_nothing(tmp_path: Path) -> None:
    """`no_change` 在处理器里就被处理掉：**两张表不记它**。

    用户 2026-11-03：「no_change 会在前面都处理掉」。所以 reverse 表里不会出现
    "改了但没得撤"的行——每条记录都有逆指令。
    """
    gateway = _open(tmp_path)
    first = gateway.accept('write docs/a.md "same"', user_id="human:web")
    again = gateway.accept('write docs/a.md "same"', user_id="human:web")
    assert first.status is ResultStatus.OK
    assert again.status is ResultStatus.OK
    assert again.inverse is None
    assert len(gateway.commands) == 1
    assert gateway.commands.reverse_of(again.action_id) is None


def test_unquotable_content_is_wrapped_in_the_blob_container(tmp_path: Path) -> None:
    """正文里两种引号都有时，**换容器**而不是"造不出来"。

    用户 2026-11-03：「多指令选择一个容器包起来……inverse 的任何缺失都是错误而非特性。」
    这样的内容不可能由指令文本写进来（文法没有容器），所以直接从工作区播种，模拟
    外部（git / 别的进程）留下的文件；再用一条 `edit` 改它——逆元要把整份旧正文
    写回去，而那份正文引号串装不下，于是换成内容地址容器 `write_blob`。
    """
    kernel, _ = open_kernel(
        paths=("docs/",),
        objects_dir=tmp_path / "objects",
        snapshots_path=tmp_path / "snapshots.jsonl",
        facts_path=tmp_path / "facts.jsonl",
        clock=lambda: 100.0,
    )
    for capability in ("edit", "write_blob"):
        kernel.issue_grant(
            Grant(
                grant_id=f"g-{capability}",
                subject="alice",
                capability=capability,
                version=1,
                paths=("docs/",),
                issued_by="human:alice",
                issued_at=0.0,
                expires_at=1000.0,
            )
        )
    original = 'both " and \' here\nkeep'
    kernel.workspace.write(
        "docs/a.md",
        original.encode("utf-8"),
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )

    def submit(text: str) -> object:
        command = parse_command(text)
        target, arguments = command_arguments(command)
        version = kernel.workspace.version_of(target)
        return kernel.submit(
            Request(
                source=Source.HUMAN,
                subject="alice",
                capability=command.name,
                target=target,
                arguments=arguments,
                snapshot=kernel.snapshot.snapshot_id,
                expected_blob=None if version is None else version.blob,
                command=text,
            )
        )

    edited = submit('edit docs/a.md "keep" "kept"')
    assert edited.status is ResultStatus.OK
    assert edited.inverse is not None
    assert edited.inverse.startswith("write_blob docs/a.md ")
    reverse = kernel.commands.reverse_of(edited.action_id)
    assert reverse is not None and reverse.command == edited.inverse

    undone = submit(edited.inverse)
    assert undone.status is ResultStatus.OK
    restored = kernel.read(subject="alice", target="docs/a.md").data
    assert restored == original.encode("utf-8")


# ---------------------------------------------------------------- 落盘


def test_two_tables_survive_a_reopen(tmp_path: Path) -> None:
    forward = tmp_path / "forward.jsonl"
    reverse = tmp_path / "reverse.jsonl"
    options = {
        "paths": ("docs/",),
        "objects_dir": tmp_path / "objects",
        "snapshots_path": tmp_path / "snapshots.jsonl",
        "facts_path": tmp_path / "facts.jsonl",
        "actions_path": tmp_path / "actions.jsonl",
        "forward_path": forward,
        "reverse_path": reverse,
        "clock": lambda: 100.0,
    }
    kernel, _ = open_kernel(**options)
    kernel.issue_grant(
        Grant(
            grant_id="g1",
            subject="alice",
            capability="write",
            version=1,
            paths=("docs/",),
            issued_by="human:alice",
            issued_at=0.0,
            expires_at=1000.0,
        )
    )
    kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    assert forward.exists() and reverse.exists()

    reopened, _ = open_kernel(**options)
    assert len(reopened.commands) == len(kernel.commands) == 1
    assert (
        reopened.commands.reverses()[0].command
        == kernel.commands.reverses()[0].command
    )


def test_a_half_written_pair_is_an_error(tmp_path: Path) -> None:
    """两张表必须**一样长**：只有 forward 没有 reverse 的记录不能悄悄放过。"""
    import json

    forward = tmp_path / "forward.jsonl"
    reverse = tmp_path / "reverse.jsonl"
    forward.write_text(
        json.dumps(
            {
                "action_id": "a1",
                "snapshot_before": "s0",
                "snapshot_after": "s1",
                "capability": "write",
                "target": "docs/a.md",
                "subject": "alice",
                "command": 'write docs/a.md "x"',
                "at": 1.0,
                "tick": None,
            },
            sort_keys=True,
        )
        + "\n",
        encoding="utf-8",
    )
    try:
        JSONLCommandLog(forward, reverse)
    except ValueError as exc:
        assert "行数不一致" in str(exc)
    else:  # pragma: no cover - 只有少了校验才会走到这里
        raise AssertionError("两张表行数不一致时必须报错")
