"""回测 fork：**从历史快照长出一棵新树，用 manifest 引用父线，不复制全量。**

## 为什么是 manifest 而不是复制

人类 2026-11-04：

> **"选内容寻址 + manifest 引用的变体，不复制父线全量，也不共享可写目录。"**

快照链本来就是内容寻址的：一条快照 = `(ordinal, parent, {路径 → (blob, ordinal)})`。
所以"从第 k 步分叉"不需要把 0..k 抄一遍——**它们与父线逐条同 id**（同内容同地址），
fork 目录只需要：

```text
<state>/forks/<fork_id>/
├── manifest.json     ← 父线 id、分叉点、分叉序号、路径范围
├── snapshots.jsonl   ← 只放分叉点那一条起的新快照
├── forward.jsonl     ← 只放分叉后发生的事
├── reverse.jsonl
└── ticks.jsonl
```

**对象库**：`StackedObjectStore` 先读自己的 `<fork>/objects`，读不到再读父线
`<state>/objects`；**写入只进自己那份**。父线的库是只增不改的（`objects.py`：
"同一 id 不可能对应两份不同内容"），所以复用它是安全的——这不是"共享可写目录"，
是**共享只读内容**。

## 与"只读回放"的区别

人类同一句话里把两件事分开了：

> **"对于只读的 replay，这个只是一个指令的事情，本质是看。对于需要重新执行或者回测的
> fork，使用 new 一个工作区，然后再使用虚拟事件发射器发射各种事件，按照现有的 ticks 记录。"**

- **看**（`read` / `diff` / 取某快照的文件）：**不在这里**，它是现有的一条指令；
- **重跑**（会写、会发拍）：才建 fork 树。

所以 `fork_tree()` 不接受"只是看一下"的调用——它必然产生一个新的状态目录。

## fork 是契约，不是开关

[00-product](../docs/00-product.md) §8：最大的失败模式是滑成"日志 + 重放系统"。
所以这里有一条不可退让的形状：**fork 必须有分叉点、必须有 manifest、必须能独立重开**。
没有 `--no-fork` 之类的降级形态。

## 归因不是选择

[00-product](../docs/00-product.md) §10.1：fork 产出的结论只能是 `attribution`。
`Conclusion.claim` 是**必填字段**，`selection` 在写结论时就被拒绝——这是字段 + 校验，
不是注释。
"""

from __future__ import annotations

import json
import os
import secrets
import tempfile
from dataclasses import dataclass
from pathlib import Path
from typing import Callable, Iterable

from .objects import (
    Blob,
    ObjectStore,
    UnknownObject,
)
from .state import StateSnapshot, VersionedWorkspace

__all__ = [
    "MANIFEST_VERSION",
    "Claim",
    "Conclusion",
    "ForkError",
    "ForkManifest",
    "ForkTree",
    "StackedObjectStore",
    "check_fork_name",
    "fork_name",
    "open_fork_tree",
    "read_manifest",
    "restore_fork_workspace",
]


MANIFEST_VERSION = 1
MANIFEST_FILE = "manifest.json"


class ForkError(Exception):
    """fork 的形状不对。**与"世界坏了"分开**：这是调用方的问题。"""


class StackedObjectStore:
    """**先读自己的，再读父线的；写入只进自己那份。**

    这就是"内容寻址 + manifest 引用"在对象层的样子。`has` 也走同一顺序：
    链校验（`VersionedWorkspace.restore`）会问父线有的对象在不在，
    答"在"才对——否则每棵 fork 都会说自己的历史不完整。
    """

    def __init__(self, *, own: ObjectStore, parent: ObjectStore | None = None) -> None:
        self._own = own
        self._parent = parent

    @property
    def own(self) -> ObjectStore:
        return self._own

    @property
    def parent(self) -> ObjectStore | None:
        return self._parent

    def put(self, data: bytes) -> Blob:
        """**写只进自己的库**：父线的历史不可被 fork 追加。"""
        return self._own.put(data)

    def get(self, blob_id: str) -> Blob:
        try:
            return self._own.get(blob_id)
        except UnknownObject:
            if self._parent is None:
                raise
        return self._parent.get(blob_id)

    def has(self, blob_id: str) -> bool:
        if self._own.has(blob_id):
            return True
        return self._parent is not None and self._parent.has(blob_id)


@dataclass(frozen=True, slots=True)
class ForkManifest:
    """分叉点。**fork 目录里唯一的自描述文件。**

    `base_snapshot` 是父线的快照 id（也是新建链里 ordinal 0 那条的 id——
    快照 id 覆盖 `ordinal + parent + 版本表`，所以同一份内容在两棵树里地址相同）。
    """

    version: int
    fork_id: str
    parent_state: str
    """父线状态目录的**绝对路径**（人可读）。重开时以它的 `objects/` 为只读父库。"""
    base_snapshot: str
    base_ordinal: int
    paths: tuple[str, ...]
    created_at: float
    base: dict[str, object]
    """分叉点快照的完整 JSON（`StateSnapshot.to_json`）。**没有它，fork 目录自解释不了。**"""

    def to_json(self) -> dict[str, object]:
        return {
            "version": self.version,
            "fork_id": self.fork_id,
            "parent_state": self.parent_state,
            "base_snapshot": self.base_snapshot,
            "base_ordinal": self.base_ordinal,
            "paths": list(self.paths),
            "created_at": self.created_at,
            "base": self.base,
        }

    @classmethod
    def from_json(cls, data: dict[str, object]) -> ForkManifest:
        version = int(str(data["version"]))
        if version != MANIFEST_VERSION:
            raise ForkError(
                f"manifest 版本 {version} 不认识（本版本认 {MANIFEST_VERSION}）。"
            )
        paths = data.get("paths")
        if not isinstance(paths, list) or not paths:
            raise ForkError("manifest 的 paths 必须是非空列表。")
        base = data.get("base")
        if not isinstance(base, dict):
            raise ForkError("manifest 的 base 必须是分叉点快照。")
        return cls(
            version=version,
            fork_id=str(data["fork_id"]),
            parent_state=str(data["parent_state"]),
            base_snapshot=str(data["base_snapshot"]),
            base_ordinal=int(str(data["base_ordinal"])),
            paths=tuple(str(item) for item in paths),
            created_at=float(str(data["created_at"])),
            base=base,
        )


@dataclass(frozen=True, slots=True)
class ForkTree:
    """一次 fork 的落点。**只描述位置，不持有内核。**"""

    manifest: ForkManifest
    root: Path
    manifest_path: Path

    @property
    def base_snapshot(self) -> str:
        return self.manifest.base_snapshot

    @property
    def base(self) -> StateSnapshot:
        return StateSnapshot.from_json(self.manifest.base)

    def layout(self) -> tuple[tuple[str, str], ...]:
        """fork 目录里**会有**的文件（存在与否另说）。审计时对照这张表。"""
        return (
            ("manifest.json", "fork 的自描述：父线、分叉点、范围"),
            ("snapshots.jsonl", "从分叉点起的新快照（只增）"),
            ("forward.jsonl", "fork 后发生的指令原文"),
            ("reverse.jsonl", "与 forward 同 action_id 的逆指令"),
            ("ticks.jsonl", "fork 自己的拍号：**序号从 0 起**"),
            ("objects/", "fork 自己写入的对象；父线对象只读复用"),
        )


def fork_name(base_snapshot: str) -> str:
    """默认 fork 目录名：**分叉点前缀 + 随机后缀**。

    随机后缀是必须的：同一个分叉点要能开很多次（换不同工具做对照），
    名字冲突会把第二次覆盖成第一次的延续——那等于把两条实验合成了一条。
    """
    return f"fork-{base_snapshot[:12]}-{secrets.token_hex(4)}"


def read_manifest(fork_dir: str | Path) -> ForkManifest:
    path = Path(fork_dir) / MANIFEST_FILE
    if not path.exists():
        raise ForkError(f"{path} 不存在；这不是一棵 fork 树。")
    try:
        raw = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as exc:
        raise ForkError(f"{path} 不是合法 JSON：{exc}") from exc
    if not isinstance(raw, dict):
        raise ForkError(f"{path} 不是 JSON 对象。")
    return ForkManifest.from_json(raw)


def _write_manifest(path: Path, manifest: ForkManifest) -> None:
    """原子写：**先写临时文件再换名**。半份 manifest 比没有更坏。"""
    path.parent.mkdir(parents=True, exist_ok=True)
    payload = json.dumps(
        manifest.to_json(), sort_keys=True, ensure_ascii=False, indent=2
    )
    fd, tmp_name = tempfile.mkstemp(
        dir=str(path.parent), prefix="manifest", suffix=".tmp"
    )
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as handle:
            handle.write(payload + "\n")
            handle.flush()
            os.fsync(handle.fileno())
        os.replace(tmp_name, path)
    except BaseException:
        if os.path.exists(tmp_name):
            os.unlink(tmp_name)
        raise


def _check_parent(parent_dir: Path) -> None:
    if not parent_dir.is_dir():
        raise ForkError(f"父线状态目录 {parent_dir} 不存在。")
    if (parent_dir / MANIFEST_FILE).exists():
        # 允许 fork of fork：父线自己也是一棵树。它仍然有 `objects/`。
        return


def check_fork_name(name: str) -> str:
    """校验并返回 fork 名。**名字里的每一条限制只有一个落点。**

    `open_fork_tree` 建目录时用它，`Gateway.open_fork_node` 在**报告之前**
    也用它——否则一个非法名字会先报成功、建目录时才失败，那等于"一半的 fork"。
    """
    clean = name.strip()
    if (
        "/" in clean
        or "\\" in clean
        or clean in ("", ".", "..")
        or clean != name
        or not clean.isprintable()
    ):
        raise ForkError(
            f"fork 名 {name!r} 不合法：不能含路径分隔符、首尾空白或不可打字符。"
        )
    return clean


def open_fork_tree(
    *,
    parent_state: str | Path,
    base_snapshot: StateSnapshot,
    paths: Iterable[str],
    created_at: float,
    name: str | None = None,
    forks_root: str | Path | None = None,
) -> ForkTree:
    """在 `<parent>/forks/<name>` 建一棵 fork 树。**只写 manifest，不搬内容。**

    `objects/` 与 `snapshots.jsonl` 等到**第一次真正写入**时由 `persist.open_fork`
    创建——"看了一眼但什么都没做"的 fork 不应该留下半个状态目录。

    **目标已存在就直接拒绝**（含"空目录也算占用"）。`target` 取 `resolve()`
    之后再比父目录——名字是调用方给的，`..` 与符号链接都不该把它带出 `forks/`。
    """
    parent_dir = Path(parent_state).resolve()
    _check_parent(parent_dir)
    root_dir = (
        Path(forks_root).resolve()
        if forks_root is not None
        else parent_dir / "forks"
    )
    clean = check_fork_name(name) if name is not None else fork_name(
        base_snapshot.snapshot_id
    )
    target = (root_dir / clean).resolve()
    if target.parent != root_dir:
        raise ForkError(f"fork 名 {clean!r} 不能逃出 forks 目录。")
    # **存在就不行**，空目录也不行：空目录多半是上一次失败留下的壳，
    # 复用它会让两棵树的 manifest 抢同一个目录。
    if target.exists():
        raise ForkError(f"fork 目标 {target} 已存在。")
    flat_paths = tuple(sorted(str(item) for item in paths))
    if not flat_paths:
        raise ForkError("fork 必须带上路径范围。")
    manifest = ForkManifest(
        version=MANIFEST_VERSION,
        fork_id=clean,
        parent_state=str(parent_dir),
        base_snapshot=base_snapshot.snapshot_id,
        base_ordinal=base_snapshot.ordinal,
        paths=flat_paths,
        created_at=created_at,
        base=base_snapshot.to_json(),
    )
    manifest_path = target / MANIFEST_FILE
    _write_manifest(manifest_path, manifest)
    return ForkTree(manifest=manifest, root=target, manifest_path=manifest_path)


# ------------------------------------------------------------------ 打开


def restore_fork_workspace(
    *,
    tree: ForkTree,
    store: ObjectStore,
    clock: Callable[[], float] | None = None,
) -> tuple[VersionedWorkspace, tuple[StateSnapshot, ...]]:
    """从**分叉点 + 自己的快照**恢复一棵 fork 工作区。

    ## 为什么不走 `SnapshotLog.load`

    `SnapshotLog.load` 是父线那条契约：**从 ordinal 0 起连续**、首条必须是空快照。
    fork 链没有 0..k-1 那一段——它正是被 manifest 引用的部分。所以这里自己读：

    ```text
    第 1 条 = manifest.base          （分叉点；也写进 snapshots.jsonl 的第一行）
    第 n 条 = snapshots.jsonl 里后续行（parent 逐条相接）
    ```

    校验与父线同一个口径：序号 **从 `base.ordinal + 1` 连续**、父快照逐条相接、
    每个 blob 在**叠加对象库**里都取得到（父线对象通过 `StackedObjectStore` 可见）。

    返回 `(workspace, 快照链)`——链给调用方写 WAL 用。
    """
    chain: list[StateSnapshot] = [tree.base]
    path = tree.root / "snapshots.jsonl"
    previous = tree.base.snapshot_id
    expected = tree.base.ordinal + 1
    if path.exists():
        for lineno, raw in enumerate(
            path.read_text(encoding="utf-8").splitlines(), start=1
        ):
            if not raw.strip():
                continue
            try:
                row = json.loads(raw)
            except json.JSONDecodeError as exc:
                raise ForkError(f"{path}:{lineno} 不是合法 JSON：{exc}") from exc
            if not isinstance(row, dict):
                raise ForkError(f"{path}:{lineno} 不是 JSON 对象。")
            snapshot = StateSnapshot.from_json(row)
            if snapshot.snapshot_id == tree.base.snapshot_id:
                # **第一行就是分叉点**（`open` 会先落这一行当锚）。
                if snapshot.ordinal != tree.base.ordinal:
                    raise ForkError(
                        f"{path}: 分叉点序号应为 {tree.base.ordinal}，"
                        f"实际 {snapshot.ordinal}。"
                    )
                continue
            if snapshot.ordinal != expected:
                raise ForkError(
                    f"{path}:{lineno} 序号应为 {expected}，实际 {snapshot.ordinal}。"
                )
            if snapshot.parent != previous:
                raise ForkError(
                    f"{path}:{lineno} 父快照应为 {previous}，"
                    f"实际 {snapshot.parent}。"
                )
            chain.append(snapshot)
            previous = snapshot.snapshot_id
            expected += 1
    for snapshot in chain:
        for _, version in snapshot.versions:
            if not store.has(version.blob):
                raise ForkError(
                    f"对象库缺少 {version.blob}；fork 的链不完整"
                    f"（父线库 {tree.manifest.parent_state} 里也没有）。"
                )
    # `VersionedWorkspace.restore` 要求从空快照起连续，这里不适用；
    # 它的真正职责（版本表 → 当前快照）由这几个字段直接给出，语义与它一致。
    workspace = VersionedWorkspace(
        paths=tree.manifest.paths, store=store, clock=clock
    )
    workspace._snapshots = {  # noqa: SLF001 — 与 state.restore 同一手法，机制只有一处
        snapshot.snapshot_id: snapshot for snapshot in chain
    }
    workspace._current = chain[-1]
    workspace._versions = dict(chain[-1].versions)
    workspace._ordinal = chain[-1].ordinal
    return workspace, tuple(chain)



# ------------------------------------------------------------------ 归因


class Claim(str):
    """结论的性质。**两个值，不是一个布尔。**

    `attribution` 回答"为什么不同"，`selection` 回答"该选哪个"。
    fork 只能产出前者（[00-product](../docs/00-product.md) §10.1）。
    """

    ATTRIBUTION = "attribution"
    SELECTION = "selection"


_CLAIMS = frozenset({Claim.ATTRIBUTION, Claim.SELECTION})


@dataclass(frozen=True, slots=True)
class Conclusion:
    """一条归因结论。**`claim` 必填；`selection` 在这里被拒绝。**

    这是"归因 ≠ 选择"的代码形态：让 fork 说"这一分差来自换了 tool"，可以；
    让它说"应该换成 A"，不允许——那要整轮重跑 k 次并给分布（01 §2.9）。
    """

    claim: str
    subject: str
    """被归因的对象：换掉的那个工具 / 配置项。"""
    paths: tuple[str, ...]
    """差异落在哪些路径上（空 = 只是既有路径的内容变了）。"""
    snapshot: str
    """这条结论依据的 fork 结果快照。"""
    detail: str = ""

    def __post_init__(self) -> None:
        if self.claim not in _CLAIMS:
            raise ForkError(
                f"结论的 claim 必须是 {sorted(_CLAIMS)} 之一，不是 {self.claim!r}。"
            )
        if self.claim == Claim.SELECTION:
            raise ForkError(
                "fork 产物不能下选择结论：���归因只能回答'为什么不同'，"
                "'该选哪个'必须来自整轮重跑 k 次并给分布（01 §2.9 / 00-product §10.1）。"
            )
        if not self.subject.strip():
            raise ForkError("结论必须指认被归因的对象。")

    def to_json(self) -> dict[str, object]:
        return {
            "claim": self.claim,
            "subject": self.subject,
            "paths": list(self.paths),
            "snapshot": self.snapshot,
            "detail": self.detail,
        }
