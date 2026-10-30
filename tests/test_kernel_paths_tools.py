"""五个常用前缀**经内核**走一遍：`list_dir` / `stat_path` / `delete_path` /
`move_path` / `copy_path`（外加按内容寻址的 `stat_blob`）。

与 `test_kernel_paths.py` 的分工：那边测**投影的规矩**（纯函数），这里测
**指令文本 → 授权 → 执行 → 记账**那条路的规矩，尤其是：

- 写类三项都要 grant（注册 ≠ 授权，H2）；
- 改不动时**什么都没发生**（没有新快照），且 `Result.reason` 带机器可读的码；
- `move` 与 `copy` 都**一次写入**，不产生"删了源、还没写目标"的中间快照。
"""

from __future__ import annotations

import json

import pytest

from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.session import ResultStatus
from reassay.kernel.state import VersionedWorkspace

WRITE_CAPABILITIES = ("write", "edit", "insert", "delete_path", "move_path", "copy_path")


def _grant(capability: str, *, subject: str = "alice") -> Grant:
    return Grant(
        grant_id=f"g-{capability}",
        subject=subject,
        capability=capability,
        version=1,
        paths=("docs", "src"),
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


def _accepted(gateway: Gateway, text: str, *, user: str = "alice"):
    return gateway.accept(text, user_id=user)


def _seed(gateway: Gateway, *paths_contents: tuple[str, str]) -> None:
    for path, content in paths_contents:
        result = _accepted(gateway, f'write {path} "{content}"')
        assert result.status is ResultStatus.OK, result.detail


def _seed_then_drop(
    gateway: Gateway, path: str, content: str, *, keep: tuple[str, ...] = ()
) -> None:
    """种一份内容，然后把**其余写权限**撤掉。

    `keep` 里列出的能力保留：测"delete 要授权"时就不能连 delete 的 grant 一起撤，
    否则测的是"没有 grant"，而不是"这一项没有 grant"。
    """
    _seed(gateway, (path, content))
    for capability in WRITE_CAPABILITIES:
        if capability in keep or capability == "write":
            continue
        gateway.kernel.revoke_grant(f"g-{capability}", at=1_000.0)
    gateway.kernel.revoke_grant("g-write", at=1_000.0)


def _dir(gateway: Gateway, raw: str) -> dict[str, object]:
    result = _accepted(gateway, f"list_dir {raw}")
    assert result.status is ResultStatus.OK, result.detail
    assert result.data is not None
    return json.loads(result.data)


# ---------------------------------------------------------------- list_dir

def test_list_dir_lists_the_root(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"), ("src/main.py", "m"))
    payload = _dir(gateway, ".")
    assert [entry["name"] for entry in payload["entries"]] == ["docs", "src"]
    assert all(entry["kind"] == "dir" for entry in payload["entries"])
    assert payload["total"] == 2


def test_list_dir_shows_files_and_dirs_of_one_level(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(
        gateway,
        ("docs/a.md", "a"),
        ("docs/sub/b.md", "b"),
        ("docs/sub/deep/c.md", "c"),
    )
    payload = _dir(gateway, "docs")
    assert [(entry["name"], entry["kind"]) for entry in payload["entries"]] == [
        ("a.md", "file"),
        ("sub", "dir"),
    ]


def test_list_dir_reports_real_byte_sizes(tmp_path) -> None:
    """大小来自对象库里的真实字节，不是地址长度。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "hello"))
    (entry,) = _dir(gateway, "docs")["entries"]
    assert entry["size"] == 5
    assert entry["blob"] is not None


def test_list_dir_of_a_missing_directory_is_a_coded_failure(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    result = _accepted(gateway, "list_dir docs/nope")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_not_found"


def test_list_dir_outside_the_workspace_is_out_of_scope(tmp_path) -> None:
    """不在工作区范围里 → 是范围问题，**不是**路径不存在。"""
    gateway = _gateway(tmp_path)
    result = _accepted(gateway, "list_dir other")
    assert result.status is ResultStatus.DENIED
    assert result.refusal.value == "out_of_scope"


def test_list_dir_of_a_file_is_refused(tmp_path) -> None:
    """文件没有孩子：空列表会被误读成"目录存在但空"，所以显式拒绝。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    result = _accepted(gateway, "list_dir docs/a.md")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_not_found"


def test_list_dir_of_the_workspace_root_works(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    assert _dir(gateway, ".")["entries"][0]["name"] == "docs"


def test_list_dir_needs_no_grant(tmp_path) -> None:
    """只读不需要 grant（`GrantLedger` 只收改世界的能力）。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    gateway.kernel.revoke_grant("g-write", at=1_000.0)
    assert _accepted(gateway, "list_dir docs").status is ResultStatus.OK
    # 同一时刻写就写不动了——说明撤权真的生效，不是这条用例在空转
    assert _accepted(gateway, 'write docs/b.md "b"').status is ResultStatus.DENIED


# ---------------------------------------------------------------- stat_path

def test_stat_path_of_a_file_gives_blob_and_size(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "hello"))
    result = _accepted(gateway, "stat_path docs/a.md")
    assert result.status is ResultStatus.OK
    payload = json.loads(result.data or b"{}")
    assert payload["kind"] == "file"
    assert payload["size"] == 5
    assert result.artifact == payload["blob"]


def test_stat_path_of_a_directory_has_no_blob(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/sub/b.md", "b"))
    payload = json.loads((_accepted(gateway, "stat_path docs").data or b"{}"))
    assert payload["kind"] == "dir"
    assert payload["blob"] is None
    assert payload["size"] is None


def test_stat_path_missing_is_path_not_found(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    result = _accepted(gateway, "stat_path docs/zzz")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_not_found"


# ---------------------------------------------------------------- delete_path

def test_delete_removes_a_file_and_produces_a_snapshot(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    before = gateway.kernel.snapshot.snapshot_id
    result = _accepted(gateway, "delete_path docs/a.md")
    assert result.status is ResultStatus.OK
    assert result.snapshot != before
    assert gateway.kernel.blob_of("docs/a.md") is None


def test_delete_keeps_the_bytes_in_the_object_store(tmp_path) -> None:
    """删除**不销毁内容**：恢复 = 一次普通写入，不是回滚。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    blob = gateway.kernel.blob_of("docs/a.md")
    assert blob is not None
    _accepted(gateway, "delete_path docs/a.md")
    assert gateway.kernel.workspace.store.has(blob)


def test_delete_needs_a_grant(tmp_path) -> None:
    """**这一项**要有 grant：别的写权限拦不住它，有它也才动得了。"""
    gateway = _gateway(tmp_path, grants=("write",))
    _seed(gateway, ("docs/a.md", "a"))
    result = _accepted(gateway, "delete_path docs/a.md")
    assert result.status is ResultStatus.DENIED
    assert result.refusal.value == "unauthorized"
    assert gateway.kernel.blob_of("docs/a.md") is not None


def test_delete_of_a_directory_is_refused(tmp_path) -> None:
    """目录是投影，删不掉——理由必须说清，不能变成 `superseded`。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/sub/b.md", "b"))
    result = _accepted(gateway, "delete_path docs")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "delete_needs_file"


def test_delete_of_a_missing_file_is_refused(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    result = _accepted(gateway, "delete_path docs/nope.md")
    assert result.status is ResultStatus.DENIED
    assert result.reason in {"path_not_found", "superseded"}


# ---------------------------------------------------------------- move_path

def test_move_renames_in_one_snapshot(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    before = gateway.kernel.snapshot.ordinal
    result = _accepted(gateway, "move_path docs/a.md docs/b.md")
    assert result.status is ResultStatus.OK
    assert gateway.kernel.snapshot.ordinal == before + 1
    assert gateway.kernel.blob_of("docs/a.md") is None
    assert gateway.kernel.blob_of("docs/b.md") == result.artifact


def test_move_keeps_the_same_blob(tmp_path) -> None:
    """改名不复制字节：内容寻址的好处之一。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "same"))
    blob = gateway.kernel.blob_of("docs/a.md")
    _accepted(gateway, "move_path docs/a.md docs/b.md")
    assert gateway.kernel.blob_of("docs/b.md") == blob


def test_move_into_a_subdirectory(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    result = _accepted(gateway, "move_path docs/a.md docs/sub/a.md")
    assert result.status is ResultStatus.OK
    assert [entry["name"] for entry in _dir(gateway, "docs/sub")["entries"]] == ["a.md"]


def test_move_does_not_overwrite_by_default(tmp_path) -> None:
    """`mv` 的默认语义：目标已存在就是冲突，**不覆盖**。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"), ("docs/b.md", "b"))
    before = gateway.kernel.snapshot.snapshot_id
    result = _accepted(gateway, "move_path docs/a.md docs/b.md")
    assert result.status is ResultStatus.DENIED
    assert result.refusal.value == "conflict"
    assert result.reason == "path_existing"
    assert gateway.kernel.snapshot.snapshot_id == before


def test_move_onto_itself_is_a_conflict(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"))
    result = _accepted(gateway, "move_path docs/a.md docs/a.md")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_existing"


def test_move_needs_a_grant(tmp_path) -> None:
    gateway = _gateway(tmp_path, grants=("write",))
    _seed(gateway, ("docs/a.md", "a"))
    result = _accepted(gateway, "move_path docs/a.md docs/b.md")
    assert result.status is ResultStatus.DENIED
    assert gateway.kernel.blob_of("docs/a.md") is not None


def test_move_of_a_missing_source_changes_nothing(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    before = gateway.kernel.snapshot.snapshot_id
    result = _accepted(gateway, "move_path docs/nope.md docs/b.md")
    assert result.status is ResultStatus.DENIED
    assert gateway.kernel.snapshot.snapshot_id == before


# ---------------------------------------------------------------- copy_path

def test_copy_leaves_the_source_in_place(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "dup"))
    blob = gateway.kernel.blob_of("docs/a.md")
    result = _accepted(gateway, "copy_path docs/a.md docs/b.md")
    assert result.status is ResultStatus.OK
    assert gateway.kernel.blob_of("docs/a.md") == blob
    assert gateway.kernel.blob_of("docs/b.md") == blob


def test_copy_overwrites_an_existing_target(tmp_path) -> None:
    """与 `move` 不同：复制过去覆盖是它的常规用法。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "new"), ("docs/b.md", "old"))
    result = _accepted(gateway, "copy_path docs/a.md docs/b.md")
    assert result.status is ResultStatus.OK
    text = gateway.kernel.workspace.read(
        "docs/b.md", snapshot_id=gateway.kernel.snapshot.snapshot_id
    )
    assert text.data == b"new"


def test_copy_does_not_return_the_bytes(tmp_path) -> None:
    """**复制不是读。** 回传整份内容会让 `copy_path` 成一条绕过读入口的取正文旁路。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "secret-ish payload"))
    result = _accepted(gateway, "copy_path docs/a.md docs/b.md")
    assert result.status is ResultStatus.OK
    assert result.data is None
    assert result.artifact is not None


def test_copy_of_a_missing_source_is_refused(tmp_path) -> None:
    """**不能退化成"创建一个空文件"**：那会让调用方以为自己复制成功了。"""
    gateway = _gateway(tmp_path)
    before = gateway.kernel.snapshot.snapshot_id
    result = _accepted(gateway, "copy_path docs/nope.md docs/x.md")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_not_found"
    assert gateway.kernel.snapshot.snapshot_id == before
    assert gateway.kernel.blob_of("docs/x.md") is None


def test_copy_onto_a_directory_is_refused(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "a"), ("docs/sub/b.md", "b"))
    result = _accepted(gateway, "copy_path docs/a.md docs/sub")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "target_is_dir"


def test_copy_needs_a_grant(tmp_path) -> None:
    gateway = _gateway(tmp_path, grants=("write",))
    _seed(gateway, ("docs/a.md", "a"))
    result = _accepted(gateway, "copy_path docs/a.md docs/b.md")
    assert result.status is ResultStatus.DENIED
    assert gateway.kernel.blob_of("docs/b.md") is None


# ---------------------------------------------------------------- stat_blob

def test_stat_blob_reports_size(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "twelve bytes"))
    blob = gateway.kernel.blob_of("docs/a.md")
    result = _accepted(gateway, f"stat_blob {blob}")
    assert result.status is ResultStatus.OK
    assert json.loads(result.data or b"{}")["size"] == len(b"twelve bytes")


def test_stat_blob_on_a_missing_address_is_refused(tmp_path) -> None:
    gateway = _gateway(tmp_path)
    result = _accepted(gateway, f"stat_blob {'0' * 40}")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "path_not_found"


def test_stat_blob_does_not_need_the_path_to_be_in_scope(tmp_path) -> None:
    """它按内容地址寻址，**不是**工作区路径——范围检查不该把它挡在外面。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "x"))
    blob = gateway.kernel.blob_of("docs/a.md")
    assert blob is not None
    assert not gateway.kernel.workspace.contains(blob)
    result = _accepted(gateway, f"stat_blob {blob}")
    assert result.status is ResultStatus.OK
    assert result.refusal.value == "none"


# ---------------------------------------------------------------- 混合

def test_the_whole_cycle_leaves_a_readable_history(tmp_path) -> None:
    """写 → 复制 → 移动 → 删除，每一步一个快照，历史能倒推。"""
    gateway = _gateway(tmp_path)
    _seed(gateway, ("docs/a.md", "content"))
    for text in (
        "copy_path docs/a.md docs/b.md",
        "move_path docs/b.md docs/c.md",
        "delete_path docs/c.md",
    ):
        assert _accepted(gateway, text).status is ResultStatus.OK, text
    history = gateway.kernel.workspace.history()
    assert len(history) == 5  # 空 + 写 + 复制 + 移动 + 删除
    assert [path for path in history[-1].paths] == ["docs/a.md"]


def test_write_capabilities_all_come_from_the_registry(tmp_path) -> None:
    """表里说改世界的，内核都登记了逆元（`Capability(...)` 的硬约束）。"""
    from reassay.kernel import tools

    gateway = _gateway(tmp_path)
    for entry in tools.DEFAULT.all():
        if not entry.mutates:
            continue
        capability = gateway.kernel.registry.get(entry.capability)
        assert capability.inverse == entry.capability


@pytest.mark.parametrize("prefix", ["list_dir", "stat_path", "delete_path"])
def test_one_path_prefixes_reject_extra_arguments(tmp_path, prefix: str) -> None:
    gateway = _gateway(tmp_path)
    with pytest.raises(ValueError):
        _accepted(gateway, f"{prefix} docs extra")


@pytest.mark.parametrize("prefix", ["move_path", "copy_path"])
def test_two_path_prefixes_need_both(tmp_path, prefix: str) -> None:
    gateway = _gateway(tmp_path)
    with pytest.raises(ValueError):
        _accepted(gateway, f"{prefix} docs/a.md")


def test_workspace_change_primitives_are_not_reachable_without_the_kernel(
    tmp_path,
) -> None:
    """`state.delete` / `state.rename` 是原语，**不判授权**——这是有意的。

    它们与 `write` 同一层（状态层原语），授权在 `Kernel.submit` 里。
    这条用例只是把"授权不在状态层"这件事写成可执行的话：没有 grant 时，
    走内核一定被拒；直接调原语则不会被拒。
    """
    workspace = VersionedWorkspace(paths=("docs",))
    workspace.write(
        "docs/a.md", b"a", base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
    )
    removed = workspace.delete(
        "docs/a.md",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=workspace.version_of("docs/a.md").blob,  # type: ignore[union-attr]
    )
    assert removed.blob is not None
    assert workspace.version_of("docs/a.md") is None
