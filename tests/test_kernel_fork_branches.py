"""**fork 链的拒错路径**：每个分支都要有一个能杀掉它的用例。

## 为什么单独一份

`restore_fork_workspace` 的环复杂度是 **C(14)**：它要验"序号连续、父快照相接、
对象都在、分叉点对得上"。这些**全是错误分支**，而正常路径只会走其中一条——

```text
if path.exists()                      ← 正常都有
  for line
    if not raw.strip(): continue      ← 空行
    JSON 坏 → ForkError               ← 从没走过
    不是对象 → ForkError              ← 从没走过
    是分叉点：序号不符 → ForkError     ← 从没走过
    序号不连续 → ForkError            ← 从没走过
    父快照不接 → ForkError            ← 从没走过
  对象库缺 blob → ForkError           ← 从没走过
```

用户 2026-10-25：**"mut 保证环都测试到。"**
这些分支不测，变异体就会活下来——所以这里**一条分支一个用例**，
不是"顺手多写几个断言"。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.backtest import fork_grants, open_fork
from reassay.kernel.fork import (
    ForkError,
    ForkManifest,
    ForkTree,
    read_manifest,
    restore_fork_workspace,
)
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.objects import MemoryObjectStore
from reassay.kernel.session import Source
from reassay.kernel.state import StateSnapshot

WHOM = "model:fork-branches"
NOW = 1_000_000.0


def _parent(tmp_path: Path, *, writes: int = 1) -> Gateway:
    gateway = Gateway.open(
        state_dir=tmp_path / "state", paths=("docs",), clock=lambda: NOW
    )
    gateway.kernel.issue_grant(
        Grant(
            grant_id="g-branches",
            subject=WHOM,
            capability="write",
            version=1,
            paths=("docs",),
            issued_by=WHOM,
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )
    for index in range(writes):
        gateway.accept(
            f'write docs/f{index}.md "x"', user_id=WHOM, source=Source.MODEL
        )
    return gateway


def _fork(gateway: Gateway, *, snapshot: str | None = None):
    return open_fork(
        parent=gateway,
        snapshot_id=snapshot or gateway.kernel.snapshot.snapshot_id,
        name=f"branches-{gateway.kernel.snapshot.snapshot_id[:6]}",
        clock=lambda: NOW,
        grants=fork_grants(
            subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW
        ),
    )


def _rewrite_chain(tree: ForkTree, lines: list[str]) -> None:
    (tree.root / "snapshots.jsonl").write_text(
        "\n".join(lines) + "\n", encoding="utf-8"
    )


def test_a_clean_chain_round_trips(tmp_path: Path) -> None:
    """**先证明正常路径是对的**，再逐条破坏它。"""
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    workspace, chain = restore_fork_workspace(
        tree=forked.tree, store=forked.gateway.kernel.workspace.store
    )
    assert workspace.current.snapshot_id == forked.tree.base_snapshot
    assert len(chain) == 1
    assert chain[0].snapshot_id == forked.tree.base_snapshot


def test_blank_lines_in_the_chain_are_skipped(tmp_path: Path) -> None:
    """**空行不算一条快照**：手写/追加过的文件里可能有空行。"""
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    path = forked.tree.root / "snapshots.jsonl"
    body = path.read_text(encoding="utf-8").rstrip("\n")
    path.write_text(f"\n{body}\n\n", encoding="utf-8")

    workspace, chain = restore_fork_workspace(
        tree=forked.tree, store=forked.gateway.kernel.workspace.store
    )
    assert len(chain) == 1
    assert workspace.current.snapshot_id == forked.tree.base_snapshot


def test_broken_json_is_named_with_its_line(tmp_path: Path) -> None:
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    path = forked.tree.root / "snapshots.jsonl"
    _rewrite_chain(forked.tree, [path.read_text(encoding="utf-8").strip(), "{not json"])

    with pytest.raises(ForkError, match="不是合法 JSON"):
        restore_fork_workspace(
            tree=forked.tree, store=forked.gateway.kernel.workspace.store
        )


def test_a_json_array_is_not_a_snapshot_row(tmp_path: Path) -> None:
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    path = forked.tree.root / "snapshots.jsonl"
    _rewrite_chain(forked.tree, [path.read_text(encoding="utf-8").strip(), "[1, 2]"])

    with pytest.raises(ForkError, match="不是 JSON 对象"):
        restore_fork_workspace(
            tree=forked.tree, store=forked.gateway.kernel.workspace.store
        )


def test_an_ordinal_gap_is_refused(tmp_path: Path) -> None:
    """**序号必须从分叉点 +1 连续**：跳号就是断链。"""
    gateway = _parent(tmp_path, writes=3)
    forked = _fork(gateway)
    base = forked.tree.manifest.base

    row = dict(base)
    row["ordinal"] = base["ordinal"] + 5  # type: ignore[operator]
    row["parent"] = forked.tree.base_snapshot
    row.pop("snapshot_id", None)
    _rewrite_chain(
        forked.tree,
        [
            json.dumps(base, ensure_ascii=False),
            json.dumps(row, ensure_ascii=False),
        ],
    )
    with pytest.raises(ForkError, match="序号应为"):
        restore_fork_workspace(
            tree=forked.tree, store=forked.gateway.kernel.workspace.store
        )


def test_a_parent_that_does_not_link_is_refused(tmp_path: Path) -> None:
    """**父快照必须逐条相接**：指错父就是另一条历史。"""
    gateway = _parent(tmp_path, writes=3)
    forked = _fork(gateway)
    base = forked.tree.manifest.base

    next_row = dict(base)
    next_row["ordinal"] = base["ordinal"] + 1  # type: ignore[operator]
    next_row["parent"] = "f" * 32  # 不是分叉点
    next_row.pop("snapshot_id", None)
    _rewrite_chain(
        forked.tree,
        [
            json.dumps(base, ensure_ascii=False),
            json.dumps(next_row, ensure_ascii=False),
        ],
    )
    with pytest.raises(ForkError, match="父快照应为"):
        restore_fork_workspace(
            tree=forked.tree, store=forked.gateway.kernel.workspace.store
        )


def test_a_chain_pointing_at_missing_objects_is_refused(tmp_path: Path) -> None:
    """**对象库缺 blob 就是链不完整**：空库必须被拒，而不是读出一半。"""
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    empty = MemoryObjectStore()
    with pytest.raises(ForkError, match="对象库缺少"):
        restore_fork_workspace(tree=forked.tree, store=empty)


def test_manifest_rejects_an_unknown_version(tmp_path: Path) -> None:
    """**不认识的 manifest 版本**必须拒绝：猜一个更高版本会读出错的意思。"""
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    raw = json.loads(forked.tree.manifest_path.read_text(encoding="utf-8"))
    raw["version"] = 99
    forked.tree.manifest_path.write_text(json.dumps(raw), encoding="utf-8")

    with pytest.raises(ForkError, match="版本"):
        read_manifest(forked.tree.root)


def test_manifest_rejects_empty_paths(tmp_path: Path) -> None:
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    raw = json.loads(forked.tree.manifest_path.read_text(encoding="utf-8"))
    raw["paths"] = []
    forked.tree.manifest_path.write_text(json.dumps(raw), encoding="utf-8")

    with pytest.raises(ForkError, match="paths"):
        read_manifest(forked.tree.root)


def test_manifest_rejects_a_missing_base(tmp_path: Path) -> None:
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    raw = json.loads(forked.tree.manifest_path.read_text(encoding="utf-8"))
    raw["base"] = "not an object"
    forked.tree.manifest_path.write_text(json.dumps(raw), encoding="utf-8")

    with pytest.raises(ForkError, match="base"):
        read_manifest(forked.tree.root)


def test_missing_manifest_is_an_error_not_an_empty_manifest(tmp_path: Path) -> None:
    """**没有 manifest 就不是 fork 树**：不猜它的父线是谁。"""
    empty = tmp_path / "not-a-fork"
    empty.mkdir()
    with pytest.raises(ForkError, match="不是一棵 fork 树"):
        read_manifest(empty)


def test_manifest_survives_a_round_trip(tmp_path: Path) -> None:
    gateway = _parent(tmp_path)
    forked = _fork(gateway)
    manifest = read_manifest(forked.tree.root)
    assert isinstance(manifest, ForkManifest)
    assert manifest.base_snapshot == forked.tree.manifest.base_snapshot
    assert StateSnapshot.from_json(manifest.base).snapshot_id == manifest.base_snapshot
