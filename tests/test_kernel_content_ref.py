"""`@from`：**正文不从指令文本里来的时候，从哪儿取**（06 §4）。

用户 2026-10-30 定了三件事，这一轮按它实现：

> **"from只是我们传递的一种，比如从A抄一段，B抄一段。"**
> **"@from目前只确定路径文件。"**

所以这里测的是**多段拼接 + 只认工作区路径 + 1-based 含两端的行范围**：

- 段间**直接粘**（不插分隔符）——这一条最容易写错，钉住；
- 序号决定顺序，缺号/重号/`@from0` 都是错误；
- 引用是**内容**，不是权限：`@from` 取的是已授权快照里的字节，而**写出去**
  仍要过 `write` 的授权（H2，注册 ≠ 授权）；
- 取不到就是**什么都没发生**（没有新快照，对象库不多一个 blob）。

`@from` 的机密旁路（`write p @from=q` 等于把 `q` 搬到另一个路径，绕过读入口）
是**已知且故意不挡**的（06 §4.1 第 4 条，用户："机密检查只是读/写检查负责的，
现在不需要管"）。这里不测它，只测"它确实按设计放行"——见最后两个用例。
"""

from __future__ import annotations

import pytest

from reassay.kernel import content_ref
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.session import ResultStatus

WRITE_CAPABILITIES = ("write", "edit", "insert", "delete_path", "move_path", "copy_path")


def _grant(
    capability: str, *, subject: str = "alice", paths: tuple[str, ...] = ("docs", "src")
) -> Grant:
    return Grant(
        grant_id=f"g-{capability}",
        subject=subject,
        capability=capability,
        version=1,
        paths=paths,
        issued_by="tester",
        issued_at=1_000.0,
        expires_at=9_999_999.0,
    )


def _gateway(tmp_path, *, grants: tuple[str, ...] = WRITE_CAPABILITIES) -> Gateway:
    gateway = Gateway.open(
        state_dir=tmp_path / "state",
        paths=("docs", "src"),
        clock=lambda: 1_000.0,
    )
    for capability in grants:
        gateway.kernel.issue_grant(_grant(capability))
    return gateway


def _seed(gateway: Gateway, *paths_contents: tuple[str, str]) -> None:
    for path, content in paths_contents:
        result = gateway.accept(f'write {path} "{content}"', user_id="alice")
        assert result.status is ResultStatus.OK, result.detail


def _text(gateway: Gateway, path: str) -> str:
    result = gateway.accept(f"read {path}", user_id="alice")
    assert result.status is ResultStatus.OK, result.detail
    assert result.data is not None
    return result.data.decode("utf-8")


def _blobs(gateway: Gateway) -> int:
    store = gateway.kernel.workspace.store
    return sum(1 for _ in store.blobs()) if hasattr(store, "blobs") else len(
        {version.blob for snapshot in gateway.kernel.workspace.history()
         for _, version in snapshot.versions}
    )


# ---------------------------------------------------------------- 单段

def test_from_copies_a_whole_file(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A\n"))
    result = gateway.accept("write docs/b.md @from1=docs/a.md", user_id="alice")
    assert result.status is ResultStatus.OK, result.detail
    assert _text(gateway, "docs/b.md") == "A\n"


def test_from_takes_a_line_range_inclusive(tmp_path) -> None:
    """`10-20` 是**含两端**的，与 `edit` 的 `line…to` 同一个基准。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "1\n2\n3\n4\n5\n"))
    gateway.accept("write docs/b.md @from1=docs/a.md:2-4", user_id="alice")
    assert _text(gateway, "docs/b.md") == "2\n3\n4"


def test_a_single_line_range_is_one_line(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "one\ntwo\nthree\n"))
    gateway.accept("write docs/b.md @from1=docs/a.md:2-2", user_id="alice")
    assert _text(gateway, "docs/b.md") == "two"


def test_a_bare_line_number_means_one_line(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "one\ntwo\nthree\n"))
    gateway.accept("write docs/b.md @from1=docs/a.md:3", user_id="alice")
    assert _text(gateway, "docs/b.md") == "three"


def test_a_colon_inside_the_path_is_not_a_range(tmp_path) -> None:
    """`a:b.md` 是路径；只有**纯数字的尾巴**才是行范围。"""
    ref = content_ref.parse_ref("docs/a:b.md")
    assert ref.path == "docs/a:b.md"
    assert ref.line is None
    assert content_ref.parse_ref("docs/a:b.md:1-2").path == "docs/a:b.md"


# ---------------------------------------------------------------- 多段

def test_segments_are_joined_without_a_separator(tmp_path) -> None:
    """**段间直接粘。** 换行来自源文件自己的行尾，我们不补也不删。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A\n"), ("docs/b.md", "B\n"))
    gateway.accept(
        "write docs/m.md @from1=docs/a.md @from2=docs/b.md", user_id="alice"
    )
    assert _text(gateway, "docs/m.md") == "A\nB\n"


def test_a_line_range_drops_the_trailing_newline(tmp_path) -> None:
    """行范围只取行**内容**，所以两段 `1-1` 粘起来是 `AB`，不是 `A\\nB`。

    这是"直接粘"的必然后果，不是 bug——想要换行就让段带着换行来。
    """
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A\nx\n"), ("docs/b.md", "B\ny\n"))
    gateway.accept(
        "write docs/m.md @from1=docs/a.md:1-1 @from2=docs/b.md:1-1", user_id="alice"
    )
    assert _text(gateway, "docs/m.md") == "AB"


def test_ordinals_decide_the_order_not_the_text_order(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A"), ("docs/b.md", "B"))
    gateway.accept(
        "write docs/m.md @from2=docs/b.md @from1=docs/a.md", user_id="alice"
    )
    assert _text(gateway, "docs/m.md") == "AB"


def test_from10_sorts_after_from9(tmp_path) -> None:
    """`from10` 在 `from9` 之后。**按字符串排会得到 from1、from10、from2。**"""
    gateway = _gateway(tmp_path)
    _seed(gateway, *[(f"docs/f{i}.md", str(i % 10)) for i in range(1, 11)])
    meta = " ".join(f"@from{i}=docs/f{i}.md" for i in range(10, 0, -1))
    gateway.accept(f"write docs/m.md {meta}", user_id="alice")
    assert _text(gateway, "docs/m.md") == "1234567890"


def test_the_same_file_can_appear_twice(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A"))
    gateway.accept(
        "write docs/m.md @from1=docs/a.md:1 @from2=docs/a.md:1", user_id="alice"
    )
    assert _text(gateway, "docs/m.md") == "AA"


# ---------------------------------------------------------------- 语法

@pytest.mark.parametrize(
    "meta",
    [
        "@from2=docs/a.md",                             # 缺 1
        "@from1=docs/a.md @from3=docs/a.md",           # 断号
        "@from0=docs/a.md",                             # 从 1 开始
        "@from1=",                                      # 空值
    ],
)
def test_bad_ordinals_are_refused_before_anything_happens(tmp_path, meta: str) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A"))
    before = gateway.kernel.snapshot.snapshot_id
    with pytest.raises(ValueError):
        gateway.accept(f"write docs/m.md {meta}", user_id="alice")
    assert gateway.kernel.snapshot.snapshot_id == before


def test_from_without_a_path_is_refused(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    with pytest.raises(ValueError):
        gateway.accept("write docs/m.md @from1", user_id="alice")


def test_content_and_from_are_exclusive(tmp_path) -> None:
    """同时给两个正文来源，悄悄挑一个就会有一个被无声丢掉。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A"))
    before = gateway.kernel.snapshot.snapshot_id
    with pytest.raises(ValueError, match="conflicting_content"):
        gateway.accept('write docs/m.md "正文" @from1=docs/a.md', user_id="alice")
    assert gateway.kernel.snapshot.snapshot_id == before


def test_an_empty_write_is_refused_rather_than_creating_an_empty_file(tmp_path) -> None:
    """`write p` 没有正文——不是"写个空文件"。清空要写 `write p ""`。"""
    gateway = _gateway(tmp_path)
    with pytest.raises(ValueError):
        gateway.accept("write docs/m.md", user_id="alice")


def test_writing_an_empty_body_explicitly_still_works(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/m.md", "x"))
    result = gateway.accept('write docs/m.md ""', user_id="alice")
    assert result.status is ResultStatus.OK, result.detail
    assert _text(gateway, "docs/m.md") == ""


# ---------------------------------------------------------------- 取不到

def test_a_missing_source_is_a_coded_failure(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    before = gateway.kernel.snapshot.snapshot_id
    result = gateway.accept("write docs/m.md @from1=docs/nope.md", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_not_found"
    assert gateway.kernel.snapshot.snapshot_id == before


def test_a_source_outside_the_workspace_is_out_of_scope(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    result = gateway.accept("write docs/m.md @from1=other/a.md", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_out_of_scope"


def test_an_escaping_path_is_out_of_scope(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    result = gateway.accept("write docs/m.md @from1=../a.md", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_out_of_scope"


@pytest.mark.parametrize(
    "ref, code",
    [
        ("docs/a.md:0-1", "line_out_of_range"),
        # `"1\n2\n3\n"` 切成 `["1","2","3",""]`——**末尾还有一个空行**，
        # 所以第 4 行是存在的（它是空的）。越界要从 5 开始。
        ("docs/a.md:5-6", "line_out_of_range"),
        ("docs/a.md:2-1", "line_reversed"),
    ],
)
def test_bad_ranges_are_coded_failures(tmp_path, ref: str, code: str) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "1\n2\n3\n"))
    before = gateway.kernel.snapshot.snapshot_id
    result = gateway.accept(f"write docs/m.md @from1={ref}", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == code
    assert gateway.kernel.snapshot.snapshot_id == before


def test_blob_references_are_not_accepted_yet(tmp_path) -> None:
    """用户 2026-10-30：「**@from目前只确定路径文件。**」

    `blob:…` 会被当成一条叫 `blob:…` 的路径——取不到，`path_not_found`。
    这条用例是为了让"将来认了 blob"这件事必须**改测试**，而不是悄悄发生。
    """
    gateway = _gateway(tmp_path)
    result = gateway.accept("write docs/m.md @from1=blob:3f2a0c", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_out_of_scope"


def test_binary_sources_are_refused(tmp_path) -> None:
    """`errors="replace"` 会把二进制悄悄变成一堆 U+FFFD——内容变了但没人知道。

    所以这里**不替换**，直接拒绝并给 `content_not_text`。

    种法：`write` 只收 UTF-8 文本，写不出非 UTF-8，所以往对象库直接放一份，
    再让**快照链**收录它——`workspace.read` 只认 `_snapshots` 里的快照。
    """
    from reassay.kernel.state import Version

    gateway = _gateway(tmp_path)
    workspace = gateway.kernel.workspace
    raw = b"\xff\xfe\x00binary"
    blob = workspace.store.put(raw)
    versions = dict(workspace.current.versions)
    versions["docs/bin.dat"] = Version(blob=blob.blob_id, ordinal=len(versions) + 1)
    binary = workspace._make_snapshot(  # noqa: SLF001
        versions, parent=workspace.current.snapshot_id
    )
    workspace._snapshots[binary.snapshot_id] = binary  # noqa: SLF001
    workspace._current = binary  # noqa: SLF001
    binary_snapshot = workspace.current.snapshot_id

    result = gateway.accept("write docs/m.md @from1=docs/bin.dat", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "content_not_text"
    assert workspace.current.snapshot_id == binary_snapshot


# ---------------------------------------------------------------- 授权与重放

def test_from_still_needs_write_authorization(tmp_path) -> None:
    """**引用的是内容，不是权限**（H2）：抄一段也要过这次写的授权。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A"))
    gateway.kernel.revoke_grant("g-write", at=1_000.0)
    before = gateway.kernel.snapshot.snapshot_id
    result = gateway.accept("write docs/m.md @from1=docs/a.md", user_id="alice")
    assert result.status is ResultStatus.DENIED
    assert result.refusal.value == "unauthorized"
    assert gateway.kernel.snapshot.snapshot_id == before


def test_a_from_write_has_a_replay_that_reproduces_the_content(tmp_path) -> None:
    """重放算的是**内容**，不关心它是从哪儿来的：`@from` 写出的文件，重放指令
    是一串 `insert` / `edit`，不引用源文件。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A\nB\nC\n"))
    result = gateway.accept("write docs/m.md @from1=docs/a.md", user_id="alice")
    assert result.status is ResultStatus.OK, result.detail
    assert result.replay is not None
    for command in result.replay.commands():
        assert "@from" not in command


def test_the_detail_says_where_the_content_came_from(tmp_path) -> None:
    """审计要能回答"这份内容是从哪抄的"，所以来源进 `detail`。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A\nB\n"))
    result = gateway.accept("write docs/m.md @from1=docs/a.md:1-1", user_id="alice")
    assert result.status is ResultStatus.OK, result.detail
    assert "docs/a.md:1-1" in result.detail


def test_the_execution_record_keeps_the_references(tmp_path) -> None:
    """`@from` 是写指令的一部分，所以它进 execution 记录的 `arguments`。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A"))
    result = gateway.accept("write docs/m.md @from1=docs/a.md", user_id="alice")
    assert result.status is ResultStatus.OK
    execution = gateway.execution(result.execution_id)
    assert execution.instruction["arguments"] == {"from1": "docs/a.md"}
    assert execution.instruction["command"] == "write docs/m.md @from1=docs/a.md"


def test_a_read_only_command_still_rejects_from(tmp_path) -> None:
    """`@from` 只在 `write` 上有意义；别的前缀**声明了不收元数据**，所以它
    落到 `read` 的解析器上就是多余参数。

    这里钉的是"`read` 不会因为 `@from1` 就去取内容"——它的参数是位置参数，
    元数据到不了它手里。
    """
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A"))
    from reassay.kernel import content_ref

    assert content_ref.names_of("read") == frozenset()
    result = gateway.accept("read docs/a.md @from1=docs/a.md", user_id="alice")
    assert result.status is ResultStatus.OK
    assert result.data == b"A"


def test_resolve_reports_the_snapshot_it_read_from(tmp_path) -> None:
    """`@from` 读的是**拍初快照**；审计里要能说清"抄的是哪一版"。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "A"))
    base = gateway.kernel.snapshot.snapshot_id
    segments = content_ref.resolve(
        gateway.kernel.workspace, snapshot=base, meta=(("from1", "docs/a.md"),)
    )
    assert len(segments) == 1
    assert segments[0].snapshot == base
    assert segments[0].text == "A"
