"""ReFS block cloning：受控原语；无 ReFS 卷时显式拒绝。"""

from __future__ import annotations

from pathlib import Path

import pytest

from reassay.kernel.refs import RefsUnavailable, clone_file, is_refs


def test_ntfs_is_not_refs(tmp_path: Path) -> None:
    assert is_refs(tmp_path) is False


def test_clone_on_non_refs_raises(tmp_path: Path) -> None:
    source = tmp_path / "a.bin"
    source.write_bytes(b"x" * 4096)
    with pytest.raises(RefsUnavailable):
        clone_file(source, tmp_path / "b.bin")


def test_clone_on_refs_if_available(tmp_path: Path) -> None:
    if not is_refs(tmp_path):
        pytest.skip("当前卷不是 ReFS；块级克隆正向测试跳过。")
    source = tmp_path / "a.bin"
    source.write_bytes(b"x" * 4096)
    target = clone_file(source, tmp_path / "b.bin")
    assert target.read_bytes() == source.read_bytes()
