"""git blob 寻址：同一内容同一地址，改一字节地址就变。"""

from __future__ import annotations

import pytest

from reassay.kernel.objects import (
    MemoryObjectStore,
    ObjectCorruption,
    UnknownObject,
    git_blob_id,
)


def test_known_git_vectors() -> None:
    # `printf 'hello\\n' | git hash-object --stdin`
    assert git_blob_id(b"hello\n") == "ce013625030ba8dba906f756967f9e9ca394464a"
    # `git hash-object -t blob /dev/null`
    assert git_blob_id(b"") == "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"


def test_id_changes_with_one_byte() -> None:
    assert git_blob_id(b"abc") != git_blob_id(b"abd")


def test_put_get_is_content_addressed() -> None:
    store = MemoryObjectStore()
    blob = store.put(b"hello\n")
    assert blob.blob_id == git_blob_id(b"hello\n")
    assert store.has(blob.blob_id)
    assert store.get(blob.blob_id) == blob


def test_put_is_idempotent() -> None:
    store = MemoryObjectStore()
    first = store.put(b"same")
    second = store.put(b"same")
    assert first == second
    assert len(store) == 1


def test_unknown_object_is_not_empty_content() -> None:
    store = MemoryObjectStore()
    with pytest.raises(UnknownObject):
        store.get("f" * 40)


def test_corrupted_store_is_detected() -> None:
    store = MemoryObjectStore()
    blob = store.put(b"good")
    store._objects[blob.blob_id] = b"evil"  # 模拟库被改坏
    with pytest.raises(ObjectCorruption):
        store.get(blob.blob_id)


def test_store_has_no_update_or_delete_api() -> None:
    store = MemoryObjectStore()
    assert not hasattr(store, "update")
    assert not hasattr(store, "delete")
