
"""重建：**只靠 forward 表把工作区从最后一个快照走到当前**（P0-3）。

依据 `docs/research/evidence/p0-3-replay-snapshot.md`：日志是唯一真源，快照只是
"重放起点"的缓存；重放时逐条比对 `snapshot_after`，不等即 `ReplayDivergence`
（Temporal 的校验模型）。

验五件：

1. 写只进 forward 表，`snapshots.jsonl` 不随每次写增长；
2. **重开即重建**：新进程打开同一目录，状态与关闭前一致；
3. 重开**不改写**两张表（加载不是记录）；
4. checkpoint 之后的写只重放尾段；
5. forward 被改过 → `ReplayDivergence`，不静默给出一个错的世界。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.interface import Gateway
from reassay.kernel.persist import open_kernel
from reassay.kernel.session import ReplayDivergence
from reassay.kernel.timeline import StatePaths


def _grant(gateway: Gateway) -> None:
    from reassay.kernel.grants import Grant

    gateway.kernel.issue_grant(
        Grant(
            grant_id="g-write",
            subject="human:web",
            capability="write",
            version=1,
            paths=("docs/",),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=9_999_999_999.0,
        )
    )


def _write(gateway: Gateway, path: str, text: str) -> None:
    result = gateway.accept(f'write {path} "{text}"', user_id="human:web")
    assert result.status.value == "ok", result.detail


def _lines(path: Path) -> int:
    if not path.exists():
        return 0
    return len([line for line in path.read_text(encoding="utf-8").splitlines() if line])


def _open(tmp_path: Path) -> Gateway:
    return Gateway.open(state_dir=tmp_path, paths=("docs/",))


def test_writes_do_not_persist_a_snapshot_each_time(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    _grant(gateway)
    _write(gateway, "docs/a.md", "one")
    _write(gateway, "docs/b.md", "two")

    assert _lines(tmp_path / "snapshots.jsonl") == 1  # 只有链头
    assert _lines(tmp_path / "forward.jsonl") == 2


def test_reopening_rebuilds_the_state_from_the_forward_table(
    tmp_path: Path,
) -> None:
    gateway = _open(tmp_path)
    _grant(gateway)
    _write(gateway, "docs/a.md", "one")
    _write(gateway, "docs/b.md", "two")
    before = gateway.kernel.snapshot.snapshot_id

    again = _open(tmp_path)

    assert again.kernel.snapshot.snapshot_id == before
    assert again.read_text(before, "docs/a.md") == "one"
    assert again.read_text(before, "docs/b.md") == "two"


def test_reopening_does_not_rewrite_the_two_tables(tmp_path: Path) -> None:
    """**加载不是记录**：以前 `_load` 走 `record`，重开一次表就翻一倍。"""
    gateway = _open(tmp_path)
    _grant(gateway)
    _write(gateway, "docs/a.md", "one")
    forward = (tmp_path / "forward.jsonl").read_text(encoding="utf-8")
    reverse = (tmp_path / "reverse.jsonl").read_text(encoding="utf-8")

    again = _open(tmp_path)

    assert (tmp_path / "forward.jsonl").read_text(encoding="utf-8") == forward
    assert (tmp_path / "reverse.jsonl").read_text(encoding="utf-8") == reverse
    assert len(again.commands) == 1


def test_a_checkpoint_limits_replay_to_the_tail(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    _grant(gateway)
    _write(gateway, "docs/a.md", "one")
    gateway.checkpoint(message="cp")
    _write(gateway, "docs/a.md", "two")
    after = gateway.kernel.snapshot.snapshot_id

    again = _open(tmp_path)

    assert again.kernel.snapshot.snapshot_id == after
    assert again.read_text(after, "docs/a.md") == "two"
    assert _lines(tmp_path / "snapshots.jsonl") == 2  # 链头 + 检查点


def test_a_tampered_forward_row_is_a_divergence(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    _grant(gateway)
    _write(gateway, "docs/a.md", "one")

    path = tmp_path / "forward.jsonl"
    rows = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]
    rows[0]["command"] = 'write docs/a.md "something else"'
    path.write_text(
        "\n".join(json.dumps(row, ensure_ascii=False) for row in rows) + "\n",
        encoding="utf-8",
    )

    with pytest.raises(ReplayDivergence):
        _open(tmp_path)


def test_replay_is_not_authorisation(tmp_path: Path) -> None:
    """重放不问 grant：授权文件被删掉之后，状态仍要回得来。"""
    (tmp_path / "grants.jsonl").write_text(
        json.dumps(
            {
                "grant_id": "g1",
                "subject": "human:web",
                "capability": "write",
                "version": 1,
                "paths": ["docs/"],
                "issued_by": "human:test",
                "issued_at": 0.0,
                "expires_at": 9999999999.0,
                "max_cost": 0,
                "snapshot": None,
            }
        )
        + "\n",
        encoding="utf-8",
    )
    gateway = _open(tmp_path)
    _write(gateway, "docs/a.md", "one")
    before = gateway.kernel.snapshot.snapshot_id

    (tmp_path / "grants.jsonl").unlink()

    again = _open(tmp_path)
    assert again.kernel.snapshot.snapshot_id == before


def test_open_kernel_can_skip_replay(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    _grant(gateway)
    _write(gateway, "docs/a.md", "one")
    head = gateway.kernel.snapshot.snapshot_id

    layout = StatePaths(tmp_path)
    kernel, _ = open_kernel(
        paths=("docs/",),
        objects_dir=layout.objects,
        snapshots_path=layout.snapshots,
        facts_path=layout.facts,
        actions_path=layout.actions,
        forward_path=layout.forward,
        reverse_path=layout.reverse,
        replay=False,
    )

    assert kernel.snapshot.snapshot_id != head  # 停在最后一个快照（链头）
