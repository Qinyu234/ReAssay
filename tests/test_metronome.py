"""节拍器：把"文件变了才走下一步"变成能跑的断言。

用户 2026-10-25：

> **"我认为 tick 是核心，但是准确说是根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**
"""

from __future__ import annotations

import ast
import pathlib

import pytest
from conftest import edit, read, write

from myagi.io_gate import FakeIoFile
from myagi.metronome import Metronome, VirtualText
from myagi.record import Record
from myagi.types import Conflict, Kind, Status

FORBIDDEN_IMPORTS = {
    "socket",
    "subprocess",
    "pathlib",
    "os",
    "io",
    "http",
    "urllib",
    "requests",
    "httpx",
    "time",
    "asyncio",
    "threading",
}


def _metronome_source() -> pathlib.Path:
    here = pathlib.Path(__file__).resolve().parent.parent
    return here / "src" / "myagi" / "metronome.py"


# --------------------------------------------------- 节拍器仍不碰磁盘


def test_metronome_imports_nothing_that_touches_the_world() -> None:
    """节拍器**不认识磁盘**。

    注意：这一版它*不必*再禁止 ``time``——但这里仍然禁了。
    理由：用户说"根据 I/O 文件监听"，如果代码里出现 ``time.sleep`` 轮询，
    就说明有人在用"定时"代替"监听"。禁止 import 是拦这件事最直接的方式。
    """
    tree = ast.parse(_metronome_source().read_text(encoding="utf-8"))
    imported: set[str] = set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            imported.update(a.name.split(".")[0] for a in node.names)
        elif isinstance(node, ast.ImportFrom) and node.module:
            imported.add(node.module.split(".")[0])
    offenders = imported & FORBIDDEN_IMPORTS
    assert not offenders, (
        f"metronome.py 引入了 {sorted(offenders)}——"
        "节拍器必须只通过注入的 IoFile 看世界，不能自己碰磁盘或时钟。"
    )


# --------------------------------------------------- 文件没变就不推进


def test_no_change_does_not_advance(metronome: Metronome) -> None:
    """**文件没变 → 不推进。**

    这是"根据 I/O 文件监听"最直接的行为：没有新东西就不走下一步。
    """
    first = metronome.tick()
    second = metronome.tick()

    assert first.advanced is True   # 第一次：从空指纹变成"文件存在"
    assert second.advanced is False
    assert second.index == first.index
    assert second.instructions == ()
    assert second.entries == ()


def test_change_advances(metronome: Metronome, io: FakeIoFile) -> None:
    """文件变了 → 推进一拍。"""
    metronome.tick()  # 建立基线
    io.write(read(1))

    tick = metronome.tick()
    assert tick.advanced is True
    assert tick.index == 2
    assert len(tick.instructions) == 1


def test_idle_ticks_do_not_re_execute(metronome: Metronome, io: FakeIoFile) -> None:
    """空转不重复执行——同一批指令只跑一次。

    反例搜索：若 ``read_seq`` 不前进，一条 READ 指令每拍都会再执行一次，
    记录会无限增长。这是"监听"变成"轮询重放"的最常见错法。
    """
    io.write(read(1))
    first = metronome.tick()
    assert len(first.entries) == 1

    for _ in range(3):
        metronome.tick()
    assert len(metronome.record) == 1


# ------------------------------------------------------------ 指令执行


def test_read_does_not_change_the_world(metronome: Metronome, io: FakeIoFile) -> None:
    """READ 返回内容，但世界不变（``content`` 为 None）。"""
    io.write(read(1, "docs/principles.md"))
    tick = metronome.tick()

    outcome = tick.outcomes[0]
    assert outcome.ok
    assert outcome.content is None


def test_write_changes_the_world(metronome: Metronome, io: FakeIoFile) -> None:
    io.write(write(1, "docs/new.md", "内容"))
    tick = metronome.tick()
    assert tick.outcomes[0].content is not None


def test_outcome_is_written_back_to_the_io_file(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """结果**回到 I/O 文件**（用户："调用快照也走这个面"）。"""
    io.write(read(1))
    metronome.tick()
    assert len(io.outcomes) == 1
    assert io.outcomes[0].instruction_seq == 1


# --------------------------------------------- 无歧视：来源不决定路径


def test_origin_does_not_change_the_path(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**人类、模型、工具、环境写的指令走完全相同的路径。**

    用户 2026-10-25：**"权限上人类修改也是同理，不进行任意歧视。"**

    反例搜索：对每一种来源写同一条 READ 指令，结果的 conflict 与 body
    必须逐字段相同。若 ``tick`` 里有 ``if origin is Kind.HUMAN``，这里就会不等。
    """
    origins = [Kind.HUMAN, Kind.MODEL, Kind.TOOL, Kind.ENVIRONMENT]
    results = []
    for seq, origin in enumerate(origins, start=1):
        io.write(read(seq, "docs/principles.md", origin=origin))
    tick = metronome.tick()

    for outcome in tick.outcomes:
        results.append((outcome.conflict, outcome.body))

    assert len(set(results)) == 1, f"来源影响了执行路径：{results}"


def test_no_origin_branch_in_metronome_source() -> None:
    """**静态检查**：``metronome.py`` 里不许有按 origin 的分支。

    比上面那条运行时测试更狠——它连"写了但没走到"也能抓出来。
    """
    source = _metronome_source().read_text(encoding="utf-8")
    tree = ast.parse(source)

    for node in ast.walk(tree):
        if isinstance(node, ast.If):
            seg = ast.get_source_segment(source, node.test) or ""
            assert "origin" not in seg, (
                f"metronome.py 里有按 origin 的分支：{seg}——"
                "这违反了'不进行任意歧视'。"
            )


# ---------------------------------------------------- 冻结与冲突


def test_out_of_scope_write_is_reported_not_ignored(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """范围外 → ``OUT_OF_SCOPE``，**显式报告**。工作空间一次定死。"""
    io.write(write(1, "src/other.py", "x"))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.OUT_OF_SCOPE


def test_locked_content_change_does_not_apply(
    metronome: Metronome, io: FakeIoFile, text: VirtualText
) -> None:
    """被锁内容被改成别的东西 → ``LOCKED``，**不覆盖**。

    用户 2026-10-25："如果检测到被锁的内容被更改……"
    确认后：不自动裁决，置 pending 等人确认。
    """
    io.write(write(1, "docs/principles.md", "篡改"))
    tick = metronome.tick()

    assert tick.outcomes[0].conflict is Conflict.LOCKED
    assert text.read("docs/principles.md") == "原始内容"  # 没被覆盖


def test_locked_content_same_value_is_fine(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """写回**和锁记录一致**的内容 → 不算冲突。

    这是锁的语义：它保护的是**内容**，不是"不许写"。
    """
    from myagi.types import digest

    # 锁里存的是内容指纹，所以"一致"意味着写回原文
    io.write(write(1, "docs/principles.md", "原始内容"))
    tick = metronome.tick()
    assert tick.outcomes[0].conflict is Conflict.NONE


def test_conflict_is_pending_not_auto_resolved(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**冲突置 PENDING，不自动裁决。**

    用户 2026-10-25 明确："不自动裁决，置为 pending 等人确认。"

    反例搜索：若冲突时直接拒绝写入（不产生条目），
    "有人改过"这件事就丢了——那是判据 #9 要挡的静默丢弃。
    """
    io.write(write(1, "docs/principles.md", "篡改"))
    tick = metronome.tick()

    assert len(tick.entries) == 1
    assert tick.entries[0].status is Status.PENDING
    assert tick.entries[0].conflict is Conflict.LOCKED
    assert len(metronome.pending_conflicts()) == 1


def test_successful_instruction_is_also_pending(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**成功执行也是 PENDING**（判据 #1：提案不是事实）。

    执行成功 ≠ 事情做对了。要变成事实必须 verify，而 verify 的规则未定。
    """
    io.write(write(1, "docs/new.md", "内容"))
    tick = metronome.tick()
    assert tick.entries[0].status is Status.PENDING


# ---------------------------------------------------------- 快照


def test_snapshot_is_derived_from_io_file(metronome: Metronome, io: FakeIoFile) -> None:
    """快照由 I/O 文件状态导出，**不是独立时钟**。"""
    metronome.tick()
    snap = metronome.snapshot()
    assert snap.io_digest == io.fingerprint()
    assert snap.workspace == "myagi"


def test_snapshot_changes_when_file_changes(
    metronome: Metronome, io: FakeIoFile
) -> None:
    metronome.tick()
    a = metronome.snapshot().identity

    io.write(read(1))
    metronome.tick()
    assert metronome.snapshot().identity != a


def test_snapshot_round_trips(metronome: Metronome, io: FakeIoFile) -> None:
    from myagi.types import Snapshot

    io.write(read(1))
    metronome.tick()
    s = metronome.snapshot()
    assert Snapshot.from_json(s.to_json()).identity == s.identity


# ---------------------------------------------------------- 历史


def test_record_carries_snapshot_and_origin(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """#5：每条记录指认快照；来源只记录不判定。"""
    io.write(read(1, origin=Kind.MODEL))
    tick = metronome.tick()
    prov = metronome.record.blame(tick.entries[0].ref)
    assert prov.origin is Kind.MODEL
    assert prov.snapshot == tick.snapshot.identity


def test_no_body_leaks_into_snapshot(metronome: Metronome, io: FakeIoFile) -> None:
    """快照里不该有指令内容。"""
    import json

    io.write(write(1, "docs/x.md", "很长的内容不该进快照"))
    metronome.tick()
    blob = json.dumps(metronome.snapshot().to_json(), ensure_ascii=False)
    assert "很长的内容" not in blob


def test_history_accumulates(metronome: Metronome, io: FakeIoFile) -> None:
    """每**一次真正推进**记一拍。空转不算。

    第一次 ``tick()`` 从"无指纹"变成"有文件"，也算一次推进——
    那一步建立了基线。
    """
    metronome.tick()               # 建立基线 → 第 1 拍
    metronome.tick()               # 没变 → 不推进
    io.write(read(1))
    metronome.tick()               # 变了 → 第 2 拍
    io.write(read(2))
    metronome.tick()               # 变了 → 第 3 拍

    assert len(metronome.history) == 3


def test_outcome_write_back_causes_one_more_tick_with_no_instructions(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """**写回结果也会让文件变**，所以会多推进一拍——但那一拍没有新指令。

    ## 这条是 e2e 跑出来的

    e2e 脚本里看到 ``tick()`` 连续两次返回 ``advanced=True``，
    第一反应是 bug。追下去发现：第 N 拍执行完**把结果写回了文件**，
    文件因此变了，所以第 N+1 拍确实该推进。

    **这不是 bug，是监听语义的直接后果。** 但如果不测它，
    下一个人会以为是重复执行。
    """
    io.write(read(1))
    first = metronome.tick()
    assert first.advanced is True
    assert len(first.instructions) == 1

    # 结果已经写回文件 → 文件变了 → 再拍一次
    second = metronome.tick()
    assert second.advanced is True
    assert second.instructions == ()   # 但没有新指令
    assert second.entries == ()

    # 第三次：什么都没变，不推进
    assert metronome.tick().advanced is False


def test_read_seq_only_advances_past_executed_instructions(
    metronome: Metronome, io: FakeIoFile
) -> None:
    """消费位置只前进到**已执行完的那条**，不因为写回结果而虚增。"""
    io.write(read(1))
    io.write(read(2))
    metronome.tick()
    assert metronome.snapshot().read_seq == 2
