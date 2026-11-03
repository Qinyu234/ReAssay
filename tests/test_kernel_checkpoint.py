"""WAL 与 git checkpoint：**每条写入进 WAL，commit 按检查点批量。**"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel import Gateway, Instruction, Source

pytest.importorskip("dulwich")

from reassay.kernel.git_history import GitHistory  # noqa: E402


def _gateway(root: Path) -> Gateway:
    (root / "grants.jsonl").write_text(
        json.dumps(
            {
                "grant_id": "g1",
                "subject": "human:web",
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
    return Gateway.open(state_dir=root, paths=("docs/",), clock=lambda: 100.0)


def _write(gateway: Gateway, text: str) -> None:
    view = gateway.view()
    current = view.snapshots[-1]
    result = gateway.submit(
        Instruction(
            source=Source.HUMAN,
            subject="human:web",
            capability="write",
            target="docs/a.md",
            arguments=(("data", text),),
            snapshot=view.current,
            expected_blob=current.blob_of("docs/a.md"),
        )
    )
    assert result.status.value == "ok"


def test_submit_writes_forward_not_git(tmp_path: Path) -> None:
    """**快照不是每写一次就落**（2026-11-03）：写只进 forward 表。

    重启靠 `persist` 重放 forward 表回到当前状态（`tests/test_kernel_replay.py`），
    所以 `snapshots.jsonl` 里只有链头那一条，直到下一次 checkpoint。
    """
    gateway = _gateway(tmp_path)
    _write(gateway, "one")

    assert (tmp_path / "snapshots.jsonl").exists()
    assert not (tmp_path / "repo").exists()
    assert (tmp_path / "snapshots.jsonl").read_text(encoding="utf-8").count("\n") == 1
    assert (tmp_path / "forward.jsonl").exists()


def test_checkpoint_batches_uncommitted_snapshots_once(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    for text in ("one", "two", "three"):
        _write(gateway, text)

    first = gateway.checkpoint(message="batch")

    git = GitHistory(tmp_path / "repo")
    rows = git.index.load()
    assert first == git.commit_for(gateway.kernel.snapshot.snapshot_id)
    assert len(rows) == 4  # 初始快照 + 三次写入，全部一次检查点补齐

    second = gateway.checkpoint(message="again")
    assert second == first
    assert len(git.index.load()) == 4
