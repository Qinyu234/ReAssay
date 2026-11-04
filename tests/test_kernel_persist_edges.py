"""**存储层的 edge 测试**：文件坏了怎么办、写到一半崩了怎么办。

## 为什么这一份最该有

`persist.py` 是**唯一**的存储后端（PostgreSQL 已在 2026-11-04 删除），
覆盖率却只有 **78%**——没跑到的 84 行几乎全是**拒错路径**：

```text
对象不是 zlib          → ObjectCorruption
对象缺头部终止符        → ObjectCorruption
对象头部不是 git blob   → ObjectCorruption
对象长度不是整数        → ObjectCorruption
对象声明长度与实际不符   → ObjectCorruption
内容哈希与地址不符      → ObjectCorruption
原子写中途失败          → 清掉临时文件
动作台账转移非法        → ValueError
```

这些路径**正常运行一次都不会走**，而它们坏掉的方式是**静默**的：
对象库静默返回错内容，历史就指向不存在的字节；台账静默接受非法转移，
pending 就会消失。所以每一条都配一个手工构造的坏文件。

用户 2026-11-04：**"按照热点进行逻辑检查或者 edge 测试重写。"**
"""

from __future__ import annotations

import json
import zlib
from pathlib import Path

import pytest

from reassay.kernel.objects import (
    MemoryObjectStore,
    ObjectCorruption,
    UnknownObject,
    git_blob_id,
)
from reassay.kernel.persist import (
    LooseObjectStore,
    PersistentActionJournal,
    PersistentFactLog,
    SnapshotLog,
    SnapshotLogError,
)
from reassay.kernel.actions import ActionState
from reassay.kernel.facts import FactKind
from reassay.kernel.state import StateSnapshot


# ---------------------------------------------------------------- 对象库


def _store(tmp_path: Path) -> LooseObjectStore:
    return LooseObjectStore(tmp_path / "objects")


def _write_raw(store: LooseObjectStore, blob_id: str, payload: bytes) -> None:
    """把一段**原始字节**塞进某个地址底下，绕过 `put` 的校验。"""
    path = store.root / blob_id[:2] / blob_id[2:]
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(zlib.compress(payload))


def test_a_missing_object_says_so(tmp_path: Path) -> None:
    store = _store(tmp_path)
    with pytest.raises(UnknownObject):
        store.get("a" * 40)


def test_an_object_that_is_not_zlib_is_corruption(tmp_path: Path) -> None:
    """压缩坏了：**库不可信，必须停**——不能当成"没有这个对象"。"""
    store = _store(tmp_path)
    blob_id = "b" * 40
    path = store.root / blob_id[:2] / blob_id[2:]
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(b"this is not zlib data at all")

    with pytest.raises(ObjectCorruption, match="zlib"):
        store.get(blob_id)


def test_an_object_without_a_header_terminator_is_corruption(tmp_path: Path) -> None:
    store = _store(tmp_path)
    blob_id = "c" * 40
    _write_raw(store, blob_id, b"blob 5")  # 没有 \0

    with pytest.raises(ObjectCorruption, match="终止符"):
        store.get(blob_id)


def test_an_object_with_a_non_blob_header_is_corruption(tmp_path: Path) -> None:
    store = _store(tmp_path)
    blob_id = "d" * 40
    _write_raw(store, blob_id, b"tree 5\0hello")

    with pytest.raises(ObjectCorruption, match="git blob"):
        store.get(blob_id)


def test_a_header_that_is_not_name_length_is_corruption(tmp_path: Path) -> None:
    """`blob` 后面必须**只有一个**长度字段。"""
    store = _store(tmp_path)
    blob_id = "e" * 40
    _write_raw(store, blob_id, b"blob 5 extra\0hello")

    with pytest.raises(ObjectCorruption, match="git blob"):
        store.get(blob_id)


def test_a_length_that_is_not_an_integer_is_corruption(tmp_path: Path) -> None:
    store = _store(tmp_path)
    blob_id = "f" * 40
    _write_raw(store, blob_id, b"blob abc\0hello")

    with pytest.raises(ObjectCorruption, match="不是整数"):
        store.get(blob_id)


def test_a_declared_length_that_does_not_match_is_corruption(tmp_path: Path) -> None:
    """声明 99 字节、实际 5 字节：**截断或拼接过的对象**。"""
    store = _store(tmp_path)
    blob_id = "1" * 40
    _write_raw(store, blob_id, b"blob 99\0hello")

    with pytest.raises(ObjectCorruption, match="99"):
        store.get(blob_id)


def test_content_that_does_not_hash_to_its_address_is_corruption(tmp_path: Path) -> None:
    """**地址底下换了内容**——这是最坏的一种：读得到，但读错了。"""
    store = _store(tmp_path)
    blob = store.put(b"original")
    path = store.root / blob.blob_id[:2] / blob.blob_id[2:]
    path.write_bytes(zlib.compress(b"blob 8\0tampered"))

    with pytest.raises(ObjectCorruption, match="哈希"):
        store.get(blob.blob_id)


def test_a_bad_address_is_never_a_valid_object(tmp_path: Path) -> None:
    store = _store(tmp_path)
    for bad in ("", "abc", "z" * 40, "A" * 40, "a" * 39):
        with pytest.raises(ObjectCorruption):
            store.get(bad)
        # `has` 对坏地址答"没有"，而不是抛——它是个谓词。
        assert store.has(bad) is False


def test_putting_the_same_content_twice_does_not_rewrite(tmp_path: Path) -> None:
    store = _store(tmp_path)
    first = store.put(b"same")
    path = store.root / first.blob_id[:2] / first.blob_id[2:]
    stamp = path.stat().st_mtime_ns
    second = store.put(b"same")
    assert second.blob_id == first.blob_id
    assert path.stat().st_mtime_ns == stamp, "同一内容被重写了"


def test_put_leaves_no_temp_file_behind(tmp_path: Path) -> None:
    """原子写：**临时文件必须被换名或删掉**，不能留在库里。"""
    store = _store(tmp_path)
    store.put(b"payload")
    leftovers = [
        path for path in store.root.rglob("*") if path.is_file() and path.suffix == ".tmp"
    ]
    assert leftovers == []


def test_put_that_fails_midway_cleans_its_temp_file(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch
) -> None:
    """**写中途崩了不能留下半个对象**：临时文件要清掉，异常要往上抛。"""
    store = _store(tmp_path)

    def explode(*args: object, **kwargs: object) -> None:
        raise OSError("disk full")

    monkeypatch.setattr("os.replace", explode)
    with pytest.raises(OSError, match="disk full"):
        store.put(b"doomed")

    leftovers = list(store.root.rglob("*.tmp")) if store.root.exists() else []
    assert leftovers == [], f"留下了临时文件：{leftovers}"


# ---------------------------------------------------------------- 快照链

def _snapshot(ordinal: int, parent: str | None) -> StateSnapshot:
    return StateSnapshot(ordinal=ordinal, versions=(), parent=parent)


def _chain(tmp_path: Path) -> tuple[SnapshotLog, list[StateSnapshot]]:
    log = SnapshotLog(tmp_path / "snapshots.jsonl")
    root = _snapshot(0, None)
    log.append(root)
    built = [root]
    for index in range(1, 3):
        nxt = _snapshot(index, built[-1].snapshot_id)
        log.append(nxt)
        built.append(nxt)
    return log, built


def test_a_chain_reloads_exactly(tmp_path: Path) -> None:
    log, built = _chain(tmp_path)
    again = SnapshotLog(tmp_path / "snapshots.jsonl")
    assert [item.snapshot_id for item in again.load()] == [
        item.snapshot_id for item in built
    ]


def test_a_repeated_snapshot_is_idempotent(tmp_path: Path) -> None:
    """同一行写两次不算错，也不能变成两条。"""
    log, built = _chain(tmp_path)
    log.append(built[-1])
    again = SnapshotLog(tmp_path / "snapshots.jsonl")
    assert len(again.load()) == len(built)


def test_a_snapshot_out_of_order_is_refused(tmp_path: Path) -> None:
    log, built = _chain(tmp_path)
    with pytest.raises(SnapshotLogError, match="不大于"):
        log.append(_snapshot(1, built[-1].snapshot_id))


def test_a_snapshot_with_the_wrong_parent_is_refused(tmp_path: Path) -> None:
    log, built = _chain(tmp_path)
    with pytest.raises(SnapshotLogError, match="父快照"):
        log.append(_snapshot(3, "f" * 32))


def test_an_empty_chain_must_start_at_zero(tmp_path: Path) -> None:
    """父线链头必须是 `ordinal 0` 的空快照。"""
    log = SnapshotLog(tmp_path / "snapshots.jsonl")
    with pytest.raises(SnapshotLogError, match="ordinal 0"):
        log.append(_snapshot(5, None))


def test_a_broken_json_line_names_its_line_number(tmp_path: Path) -> None:
    path = tmp_path / "snapshots.jsonl"
    path.write_text('{"broken": \n', encoding="utf-8")
    with pytest.raises(SnapshotLogError, match=":1"):
        SnapshotLog(path).load()


def test_a_json_array_row_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "snapshots.jsonl"
    path.write_text("[1, 2, 3]\n", encoding="utf-8")
    with pytest.raises(SnapshotLogError, match="JSON 对象"):
        SnapshotLog(path).load()


def test_a_missing_required_field_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "snapshots.jsonl"
    path.write_text('{"ordinal": 0}\n', encoding="utf-8")
    with pytest.raises(SnapshotLogError, match="不合法"):
        SnapshotLog(path).load()


def test_an_ordinal_jump_in_the_file_is_refused(tmp_path: Path) -> None:
    """**序号跳了就是断链。**

    实际拦截点比预期更早：`StateSnapshot.from_json` 会**重算 id**，
    改过的序号与文件里写的 id 对不上，所以在验序号之前就按"快照不合法"
    拒掉了。这更好——**不信任文件里写的 id**，是同一份数据的两道关。
    """
    log, built = _chain(tmp_path)
    path = tmp_path / "snapshots.jsonl"
    rows = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]
    rows[1]["ordinal"] = 7
    path.write_text("\n".join(json.dumps(row) for row in rows) + "\n", encoding="utf-8")

    with pytest.raises(SnapshotLogError, match="快照不合法"):
        SnapshotLog(path).load()


def test_a_parent_grid_break_in_the_file_is_refused(tmp_path: Path) -> None:
    """父快照被改：同样在重算 id 的那一步就被抓住。"""
    log, built = _chain(tmp_path)
    path = tmp_path / "snapshots.jsonl"
    rows = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]
    rows[2]["parent"] = "e" * 32
    path.write_text("\n".join(json.dumps(row) for row in rows) + "\n", encoding="utf-8")

    with pytest.raises(SnapshotLogError, match="快照不合法"):
        SnapshotLog(path).load()


def test_ensure_only_writes_when_the_file_is_empty(tmp_path: Path) -> None:
    path = tmp_path / "snapshots.jsonl"
    log = SnapshotLog(path)
    root = _snapshot(0, None)
    log.ensure(root)
    assert path.exists()
    # 再 ensure 一次不追加。
    log.ensure(_snapshot(0, None))
    assert len(path.read_text(encoding="utf-8").strip().splitlines()) == 1


# ---------------------------------------------------------------- 事实链


def _facts(tmp_path: Path) -> PersistentFactLog:
    return PersistentFactLog(tmp_path / "facts.jsonl")


def test_a_fact_chain_reloads_and_verifies(tmp_path: Path) -> None:
    log = _facts(tmp_path)
    for index in range(3):
        log.append(
            kind=FactKind.EXECUTION,
            subject="human:test",
            snapshot="a" * 32,
            trace_id=f"t{index}",
            payload="{}",
            at=float(index),
        )
    again = PersistentFactLog(tmp_path / "facts.jsonl")
    assert len(again.entries()) == 3  # 加载即验链


def test_a_fact_chain_with_broken_json_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "facts.jsonl"
    path.write_text('{"seq": 1, \n', encoding="utf-8")
    with pytest.raises(ValueError, match="JSON"):
        PersistentFactLog(path)


def test_a_fact_chain_with_a_non_object_row_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "facts.jsonl"
    path.write_text("[1]\n", encoding="utf-8")
    with pytest.raises(ValueError, match="JSON 对象"):
        PersistentFactLog(path)


def test_a_tampered_fact_chain_is_refused(tmp_path: Path) -> None:
    """改一条历史，后面的链全部对不上。"""
    log = _facts(tmp_path)
    for index in range(2):
        log.append(
            kind=FactKind.EXECUTION,
            subject="human:test",
            snapshot="a" * 32,
            trace_id=f"t{index}",
            payload="{}",
            at=float(index),
        )
    path = tmp_path / "facts.jsonl"
    rows = path.read_text(encoding="utf-8").splitlines()
    first = json.loads(rows[0])
    first["subject"] = "someone:else"
    rows[0] = json.dumps(first)
    path.write_text("\n".join(rows) + "\n", encoding="utf-8")

    with pytest.raises(Exception):  # FactChainBroken
        PersistentFactLog(path)


# ---------------------------------------------------------------- 动作台账


def _journal(tmp_path: Path) -> PersistentActionJournal:
    return PersistentActionJournal(tmp_path / "actions.jsonl")


def test_a_journal_reloads_to_the_same_state(tmp_path: Path) -> None:
    journal = _journal(tmp_path)
    journal.begin(
        action_id="a1", capability="write", target="docs/a.md",
        actor="human:test", trace_id="t", snapshot="s" * 32, now=1.0,
    )
    journal.succeed("a1", result="ok", artifact=None, after="s" * 32, now=2.0)

    again = PersistentActionJournal(tmp_path / "actions.jsonl")
    action = again.get("a1")
    assert action is not None
    assert action.state is ActionState.SUCCEEDED


def test_a_journal_with_broken_json_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "actions.jsonl"
    path.write_text('{"oops"\n', encoding="utf-8")
    with pytest.raises(ValueError, match="JSON"):
        PersistentActionJournal(path)


def test_a_journal_with_a_non_object_row_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "actions.jsonl"
    path.write_text("7\n", encoding="utf-8")
    with pytest.raises(ValueError, match="JSON 对象"):
        PersistentActionJournal(path)


def test_an_illegal_transition_in_the_file_is_refused(tmp_path: Path) -> None:
    """**账上出现非法转移就是账坏了**：不能让 pending 静默消失。"""
    path = tmp_path / "actions.jsonl"
    row = {
        "action_id": "a1",
        "state": "succeeded",  # 没有 begin 就成功
        "capability": "write",
        "target": "docs/a.md",
        "actor": "human:test",
        "trace_id": "t",
        "snapshot": "s" * 32,
        "at": 1.0,
        "result": "ok",
        "artifact": None,
        "error": None,
    }
    path.write_text(json.dumps(row) + "\n", encoding="utf-8")
    with pytest.raises(ValueError):
        PersistentActionJournal(path)
