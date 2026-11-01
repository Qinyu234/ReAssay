"""版本化工作区：**读要钉住快照，写要指出基线。**

01 §6.2 的两条决定在这里落地：

- 版本属于**一次观察**：每次读返回一个 `snapshot_id`，历史快照可以再读；
- **不复制、维护不可修改 diff**：这一版用"内容寻址 + 版本表"表达，
  旧快照只持有旧版本表，物理内容由对象库共享。

写入是 CAS（compare-and-swap）：调用方必须给出 `base_snapshot` 与
`expected_blob`。基线不是当前快照、或当前内容不是预期字节 → 显式
`Superseded`，**不覆盖、不合并、不自动裁决**（X-6 / X-11）。

这一层只做内存状态；落盘、事件监听、time travel 的继续语义都不在这里。
"""

from __future__ import annotations

import hashlib
import json
import time
from dataclasses import dataclass
from enum import Enum
from typing import Callable, Mapping

from .objects import MemoryObjectStore, ObjectStore, git_blob_id

__all__ = [
    "Version",
    "StateSnapshot",
    "ReadResult",
    "WriteResult",
    "RemoveResult",
    "RenameResult",
    "ChangeKind",
    "Change",
    "SnapshotDiff",
    "VersionedWorkspace",
    "StateError",
    "OutOfScope",
    "UnknownPath",
    "StaleSnapshot",
    "Superseded",
    "PathConflict",
    "normalize_path",
    "snapshot_digest",
]


class StateError(Exception):
    """状态层错误基类。"""


class OutOfScope(StateError):
    """路径不在工作区内。"""


class UnknownPath(StateError):
    """这个快照里没有这条路径。"""


class StaleSnapshot(StateError):
    """调用方指认的基线不是当前快照。**动作没有发生。**"""


class Superseded(StateError):
    """当前内容与预期不符。**被取代者不删除，调用方必须重读。**"""


class PathConflict(StateError):
    """两条路径撞在一起（目标已存在 / 源与目标相同）。**什么都不发生。**"""


class PathLocked(StateError):
    """这条路径**被墓碑占着**：看不见，但写不进去（用户 2026-11-01 的 rm 语义）。

    它与 `PathConflict` 分开：那个说"目标已经有了"，这个说"目标删过、还没恢复"。
    前者可以换个名字，后者要先 `restore_path`。
    """


class NotDeleted(StateError):
    """想恢复一条**没被删**的路径。**什么都不发生。**

    悄悄成功比报错糟：调用方会以为"恢复"这个动作对任何路径都成立。
    """


def normalize_path(path: str) -> str | None:
    """压成规范路径，**不接触文件系统**。

    反斜杠统一成斜杠；逐个消掉 `.`；`..` 逃出根返回 `None`。
    """
    if not path:
        return None
    text = path.replace("\\", "/")
    if text.startswith("/"):
        return None
    out: list[str] = []
    for segment in text.split("/"):
        if segment in ("", "."):
            continue
        if segment == "..":
            if not out:
                return None
            out.pop()
            continue
        out.append(segment)
    return "/".join(out) if out else None


def snapshot_digest(
    *, ordinal: int, versions: tuple[tuple[str, "Version"], ...], parent: str | None
) -> str:
    """快照标识。**覆盖版本表、序号与父快照。**"""
    payload = {
        "ordinal": ordinal,
        "parent": parent,
        "versions": [[path, v.blob, v.ordinal] for path, v in versions],
    }
    blob = json.dumps(
        payload, sort_keys=True, ensure_ascii=False, separators=(",", ":")
    )
    return hashlib.sha256(blob.encode("utf-8")).hexdigest()[:32]


@dataclass(frozen=True, slots=True)
class Version:
    """一条路径在某个快照里的版本：内容地址 + 单调序号。

    ## `deleted`：墓碑，不是"删掉这一行"

    用户 2026-11-01：

    > **"让 rm 语义变更，只是看不到并且锁住，而不是真正删除。"**

    所以 `delete` **不从版本表里抹掉那条路径**，而是把它这一版标成 `deleted`：

    - **看不见**：`visible_versions()` 过滤掉它，于是 `read` / `list_dir` /
      `stat_path` 的世界里它不存在；
    - **锁住**：路径**还在表里**，所以 `write` / `rename` 到它上面要先看
      `holds()`——占着就是 `path_locked`。不然一条 `rm` 被一次写悄无声息地
      覆盖掉，锁就不存在了。

    `blob` 一直留着：它本来就是对象库里那份不可变的内容，标记只是"当前这一版
    看不见"。**恢复 = 把这个标记去掉**，不靠找回字节。
    """

    blob: str
    ordinal: int
    deleted: bool = False

    @property
    def visible(self) -> bool:
        return not self.deleted


@dataclass(frozen=True, slots=True)
class StateSnapshot:
    """一次确定的观察。`versions` 已按路径排序，可直接比较。

    ## 两个"看不见"要分开

    | | 什么意思 | 谁用 |
    |---|---|---|
    | `versions` | **完整表**，含墓碑 | 快照身份、审计、`holds()` |
    | `visible_versions()` | **看得见的那部分** | `read` / `list_dir` / `stat_path` / `contains` |

    `snapshot_id` 算的是**完整表**：墓碑必须进身份，否则"锁着"和"没这条路径"
    会是同一个快照——那就没人知道那个路径被占着了。

    ## 时间戳 `at`

    **`at` 进 `to_json`，不进 `snapshot_id`。** 这条次序是判据：

    - `snapshot_id` 回答"**这份内容是什么**"——它由 `ordinal` + `parent` + 版本表
      算出（`snapshot_digest`）。同一份内容在两次写入里必须给出同一个 id，
      否则内容寻址就失效了；
    - `at` 回答"**它是什么时候变成这样的**"——同一份内容可以有两个不同的时刻
      （撤销一次改动就回到了旧内容，但那是一个**新的**时刻）。

    所以 `at` 是**附加在链上的旁注**，不是身份的一部分。把它塞进摘要会让
    "内容相同"与"时间相同"被迫绑在一起，而这两件事本来正交。

    `at` 默认 `None`：**老记录里没有它**，读出来是空，界面显示"—"。不编一个
    时间出来——那比空着更糟。
    """

    ordinal: int
    versions: tuple[tuple[str, Version], ...]
    parent: str | None
    at: float | None = None
    """这个快照**被写出来**的时刻（`clock()` 的值）。旧快照没有，是 `None`。"""

    def __post_init__(self) -> None:
        if self.ordinal < 0:
            raise ValueError("快照序号不能为负。")
        paths = [path for path, _ in self.versions]
        if paths != sorted(paths):
            raise ValueError("快照的版本表必须按路径排序。")
        if len(paths) != len(set(paths)):
            raise ValueError("快照的版本表不能有重复路径。")
        if self.at is not None and not isinstance(self.at, (int, float)):
            raise ValueError("快照的时间戳必须是数字或 None。")

    @property
    def snapshot_id(self) -> str:
        return snapshot_digest(
            ordinal=self.ordinal, versions=self.versions, parent=self.parent
        )

    def version_of(self, path: str) -> Version | None:
        """**完整表**里的那一版——墓碑也算。要"看得见的那一版"用 `visible_of`。"""
        for candidate, version in self.versions:
            if candidate == path:
                return version
        return None

    def visible_of(self, path: str) -> Version | None:
        """**看得见**的那一版。墓碑与不存在都返回 `None`。"""
        version = self.version_of(path)
        return version if version is not None and version.visible else None

    def holds(self, path: str) -> bool:
        """这条路径**被一个墓碑占着**（看不见，但不能往里写）。"""
        version = self.version_of(path)
        return version is not None and version.deleted

    def visible_versions(self) -> tuple[tuple[str, Version], ...]:
        """看得见的那部分版本表。**投影与读取都只该看这个。**"""
        return tuple((path, version) for path, version in self.versions if version.visible)

    @property
    def paths(self) -> tuple[str, ...]:
        """**看得见的**路径。墓碑不算——它在世界里已经不存在了。

        要连墓碑一起看（审计、`holds` 检查），读 `versions` 自己过滤。
        """
        return tuple(path for path, version in self.versions if version.visible)

    def to_json(self) -> dict[str, object]:
        return {
            "snapshot_id": self.snapshot_id,
            "ordinal": self.ordinal,
            "parent": self.parent,
            "at": self.at,
            "versions": {
                path: {
                    "blob": version.blob,
                    "ordinal": version.ordinal,
                    # **只在墓碑上出现**：正常的行不写 `deleted`，老记录的读法就还成立。
                    **({"deleted": True} if version.deleted else {}),
                }
                for path, version in self.versions
            },
        }

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> StateSnapshot:
        """从线上形态恢复。**校验快照 id，不信任文件里的那一列。**"""
        raw_versions = data.get("versions")
        if not isinstance(raw_versions, Mapping):
            raise ValueError("快照的 versions 必须是对象。")
        pairs: list[tuple[str, Version]] = []
        for path, raw in raw_versions.items():
            if not isinstance(raw, Mapping):
                raise ValueError(f"版本 {path!r} 必须是对象。")
            pairs.append(
                (
                    str(path),
                    Version(
                        blob=str(raw["blob"]),
                        ordinal=int(str(raw["ordinal"])),
                        # 没有 `deleted` 字段 = 看得见的（老记录都是这样）。
                        deleted=bool(raw.get("deleted", False)),
                    ),
                )
            )
        snapshot = cls(
            ordinal=int(str(data["ordinal"])),
            versions=tuple(sorted(pairs, key=lambda item: item[0])),
            parent=None if data.get("parent") is None else str(data["parent"]),
            at=(
                float(str(data["at"]))
                if data.get("at") is not None
                else None
            ),
        )
        declared = data.get("snapshot_id")
        if declared is not None and str(declared) != snapshot.snapshot_id:
            raise ValueError(
                f"快照 id 不符：文件写 {declared}，重算 {snapshot.snapshot_id}。"
            )
        return snapshot


@dataclass(frozen=True, slots=True)
class ReadResult:
    """一次读的结果。**`snapshot_id` 就是这次观察的版本。**"""

    path: str
    data: bytes
    version: Version
    snapshot_id: str


@dataclass(frozen=True, slots=True)
class WriteResult:
    """一次写的结果。`changed=False` 表示内容本来就一样，未产生新快照。"""

    path: str
    blob: str
    previous: str | None
    version: Version
    snapshot_id: str
    changed: bool


@dataclass(frozen=True, slots=True)
class RemoveResult:
    """一次删的结果。**`previous` 是删掉的那个 blob**，恢复靠它（不靠回滚）。

    用户 2026-11-01 之后，删除是**放墓碑**而不是抹掉：内容没动，只是这一版
    看不见了。`RemoveResult` 的形状没变——调用方要的仍是"删掉的是哪份内容"。
    """

    path: str
    blob: str
    previous: str
    snapshot_id: str


@dataclass(frozen=True, slots=True)
class RestoreResult:
    """一次恢复的结果。**`blob` 是被墓碑存着的那个内容**，不是新写的。"""

    path: str
    blob: str
    snapshot_id: str


@dataclass(frozen=True, slots=True)
class RenameResult:
    """一次改名/移动的结果。**源与目标在同一个快照里同时生效。**"""

    path: str
    to: str
    blob: str
    previous: str | None
    """改名后目标位置原来的 blob；`None` 表示那里本来是空的。"""
    snapshot_id: str


class ChangeKind(str, Enum):
    ADDED = "added"
    MODIFIED = "modified"
    REMOVED = "removed"


@dataclass(frozen=True, slots=True)
class Change:
    """两个快照之间的一条路径变化。**只描述差异，不执行撤销。**"""

    path: str
    kind: ChangeKind
    before: Version | None
    after: Version | None


@dataclass(frozen=True, slots=True)
class SnapshotDiff:
    """两个确定状态之间的差异。**读历史用，不改历史。**"""

    before: str
    after: str
    changes: tuple[Change, ...]

    @property
    def empty(self) -> bool:
        return not self.changes

    @property
    def paths(self) -> tuple[str, ...]:
        return tuple(change.path for change in self.changes)


class VersionedWorkspace:
    """内存工作区：一张当前版本表 + 全部历史快照。

    `paths` 是冻结的范围；空元组不表示"全部"，构造时就拒绝。
    """

    def __init__(
        self,
        *,
        paths: tuple[str, ...],
        store: ObjectStore | None = None,
        clock: Callable[[], float] | None = None,
    ) -> None:
        if not paths:
            raise ValueError("工作区至少要有—条路径范围。")
        normalized: list[str] = []
        for raw in paths:
            value = normalize_path(raw)
            if value is None:
                raise ValueError(f"工作区路径 {raw!r} 无法规范化。")
            normalized.append(value)
        self._paths = tuple(sorted(normalized))
        self._store: ObjectStore = store if store is not None else MemoryObjectStore()
        # **时间从哪儿来**：由工作区自己取（`clock()`），不由每个调用方传。
        # 原因很实际——`write` / `delete` / `rename` / `rewind_to` 四个改世界
        # 的原语都要打点，传参就得四处记得；而"忘了传"在这里只会变成 `None`，
        # 不会报错，也不会有人发现。
        self._clock: Callable[[], float] = clock if clock is not None else time.time
        self._versions: dict[str, Version] = {}
        self._ordinal = 0
        initial = self._make_snapshot({}, parent=None)
        self._snapshots: dict[str, StateSnapshot] = {initial.snapshot_id: initial}
        self._current = initial

    # ------------------------------------------------------------- 恢复

    @classmethod
    def restore(
        cls,
        *,
        paths: tuple[str, ...],
        store: ObjectStore,
        snapshots: tuple[StateSnapshot, ...],
        clock: Callable[[], float] | None = None,
    ) -> VersionedWorkspace:
        """从快照链恢复工作区。**先校验链，再恢复。**

        要求：第一条是空快照（ordinal 0、无父、无版本）；序号从 0 连续；
        每条父快照等于前一条；所有版本的内容都在对象库里。

        恢复出来的快照**带着它们各自的时间戳**（链上写的那个），不是恢复的时刻——
        否则整个历史会变成"全部在同一秒"。
        """
        workspace = cls(paths=paths, store=store, clock=clock)
        if not snapshots:
            return workspace
        # **比 id，不比整个对象**：`at` 不进摘要，所以链头那条空快照与刚构造出来
        # 的空快照内容相同、时间不同——它本来就该不同（一个是当时的，一个是现在的）。
        if snapshots[0].snapshot_id != workspace.current.snapshot_id:
            raise StateError("快照链的第一条必须是空快照。")
        previous: str | None = None
        for index, snapshot in enumerate(snapshots):
            if snapshot.ordinal != index:
                raise StateError(
                    f"快照序号应从 0 连续，第 {index} 条是 {snapshot.ordinal}。"
                )
            if snapshot.parent != previous:
                raise StateError(
                    f"快照 {snapshot.snapshot_id} 的父快照不是 {previous}。"
                )
            for _, version in snapshot.versions:
                if not store.has(version.blob):
                    raise StateError(
                        f"对象库缺少 {version.blob}；快照链不完整。"
                    )
            previous = snapshot.snapshot_id

        workspace._snapshots = {  # noqa: SLF001 — 同类内部恢复
            snapshot.snapshot_id: snapshot for snapshot in snapshots
        }
        workspace._current = snapshots[-1]
        workspace._versions = dict(snapshots[-1].versions)
        workspace._ordinal = snapshots[-1].ordinal
        return workspace

    # ------------------------------------------------------------- 只读

    @property
    def paths(self) -> tuple[str, ...]:
        return self._paths

    @property
    def store(self) -> ObjectStore:
        return self._store

    def contains(self, path: str) -> bool:
        normalized = normalize_path(path)
        if normalized is None:
            return False
        return any(
            normalized == scope or normalized.startswith(scope.rstrip("/") + "/")
            for scope in self._paths
        )

    @property
    def current(self) -> StateSnapshot:
        return self._current

    def snapshot(self, snapshot_id: str) -> StateSnapshot:
        found = self._snapshots.get(snapshot_id)
        if found is None:
            raise UnknownPath(f"没有快照 {snapshot_id}。")
        return found

    def history(self) -> tuple[StateSnapshot, ...]:
        return tuple(
            sorted(self._snapshots.values(), key=lambda item: item.ordinal)
        )

    # ------------------------------------------------------------- 按时间定位

    def at_time(self, at: float) -> StateSnapshot:
        """**那个时刻之后**的第一条快照——也就是"这个时间点上，世界是什么样"。

        找到的是 `at` **之前就已经存在**的最后一条快照：`snapshot.at <= at` 里
        序号最大的那条。所以 `at_time(now)` 是当前快照，`at_time(很早)` 是空快照。

        **没有时间戳的快照（老记录）不参与。** 它们在时间轴上不存在，猜一个位置
        会把查询结果排错——这里宁可只认得时间的那些。一条带时间的都快照都没有时
        抛 `UnknownPath`，说清楚"这条链上没有时间信息"。

        `at` 落在没有快照的空档里怎么办：**给空档前的那一条**。时间戳不是连续事件，
        世界在两次写入之间就是上一版的样子。
        """
        timed = [item for item in self.history() if item.at is not None]
        if not timed:
            raise UnknownPath("这条快照链上没有时间戳（都是旧记录），按时间定位不了。")
        # `history()` 已按 ordinal 排序，所以第一个"超过 at"的前一条就是答案。
        answer = timed[0]
        for snapshot in timed:
            assert snapshot.at is not None  # timed 里都有
            if snapshot.at > at:
                break
            answer = snapshot
        return answer

    def moments(
        self, *, since: float | None = None, until: float | None = None
    ) -> tuple[StateSnapshot, ...]:
        """`[since, until]` 里的快照，**按 ordinal**。两端含，省略即不限。"""
        return tuple(
            snapshot
            for snapshot in self.history()
            if snapshot.at is not None
            and (since is None or snapshot.at >= since)
            and (until is None or snapshot.at <= until)
        )

    def first_at_or_after(self, at: float) -> StateSnapshot | None:
        """**`at` 或之后**的第一条快照。没有就 `None`。

        与 `at_time` 是一对：那个回答"此刻世界是什么样"（给前一条），
        这个回答"从哪一条开始变"（给后一条）。两个方向都要有——只给一个，
        查"这次改动发生在几点"就得自己翻。
        """
        for snapshot in self.history():
            if snapshot.at is not None and snapshot.at >= at:
                return snapshot
        return None

    def diff(self, before: str, after: str) -> SnapshotDiff:
        """比较两个快照。**只读；不产生新快照。**

        **只比看得见的部分**：墓碑不算"这条路径还在"。所以删掉一个文件，
        diff 里是 `removed`——这正是人期望的"它没了"。`before` 仍是删除前的版本，
        所以撤销时知道要恢复什么。
        """
        base = self.snapshot(before)
        target = self.snapshot(after)
        base_visible = dict(base.visible_versions())
        target_visible = dict(target.visible_versions())
        paths = sorted(set(base_visible) | set(target_visible))
        changes: list[Change] = []
        for path in paths:
            old = base_visible.get(path)
            new = target_visible.get(path)
            if old is None and new is not None:
                changes.append(
                    Change(path=path, kind=ChangeKind.ADDED, before=None, after=new)
                )
            elif old is not None and new is None:
                changes.append(
                    Change(path=path, kind=ChangeKind.REMOVED, before=old, after=None)
                )
            elif old is not None and new is not None and old.blob != new.blob:
                changes.append(
                    Change(
                        path=path,
                        kind=ChangeKind.MODIFIED,
                        before=old,
                        after=new,
                    )
                )
        return SnapshotDiff(before=before, after=after, changes=tuple(changes))

    def version_of(self, path: str, *, snapshot_id: str | None = None) -> Version | None:
        """**看得见**的那一版；墓碑与不存在都是 `None`。

        想要墓碑用 `holds()`。读到 `None` 不代表这条路径"自由"——`write` 会查
        `holds()` 再决定能不能写。
        """
        snapshot = self._current if snapshot_id is None else self.snapshot(snapshot_id)
        normalized = self._require_path(path)
        return snapshot.visible_of(normalized)

    def holds(self, path: str, *, snapshot_id: str | None = None) -> bool:
        """这条路径**被墓碑占着**吗。**看不见，但写不进去。**"""
        snapshot = self._current if snapshot_id is None else self.snapshot(snapshot_id)
        normalized = self._require_path(path)
        return snapshot.holds(normalized)

    def read(self, path: str, *, snapshot_id: str | None = None) -> ReadResult:
        """读一条路径。**返回它所属的快照，而不只是字节。**

        墓碑**读不到**：它已经在世界里不存在了（用户："只是看不到"）。
        """
        normalized = self._require_path(path)
        snapshot = self._current if snapshot_id is None else self.snapshot(snapshot_id)
        version = snapshot.visible_of(normalized)
        if version is None:
            raise UnknownPath(f"快照 {snapshot.snapshot_id} 里没有 {normalized}。")
        data = self._store.get(version.blob).data
        return ReadResult(
            path=normalized,
            data=data,
            version=version,
            snapshot_id=snapshot.snapshot_id,
        )

    # ------------------------------------------------------------- 写入

    def rewind_to(self, snapshot_id: str) -> StateSnapshot:
        """把**当前状态**恢复成历史快照，但不移动链头。

        语义是"撤销 = 移除对应 diff"（01 §6.2）：产生一个新的快照，
        父快照是当前快照，内容取历史快照。旧快照全部保留，历史只作废不删除。

        **这是状态层原语，不是授权入口。** 调用方必须先有权限；这里不检查
        grant，也不写动作台账。time travel 的授权编排属于上层。
        """
        target = self.snapshot(snapshot_id)
        if target.snapshot_id == self._current.snapshot_id:
            return self._current
        self._ordinal += 1
        snapshot = self._make_snapshot(
            dict(target.versions), parent=self._current.snapshot_id
        )
        self._snapshots[snapshot.snapshot_id] = snapshot
        self._versions = dict(target.versions)
        self._current = snapshot
        return snapshot

    def write(
        self,
        path: str,
        data: bytes,
        *,
        base_snapshot: str,
        expected_blob: str | None,
    ) -> WriteResult:
        """在 `base_snapshot` 上写，前提是当前内容等于 `expected_blob`。

        `expected_blob=None` 表示"这条路径应当还不存在"。
        任何不匹配都抛异常，**动作不发生**。
        """
        normalized = self._require_path(path)
        if self._current.holds(normalized):
            raise PathLocked(
                f"{normalized} 被一个墓碑占着（删过、还没恢复）；"
                "看不见不等于可以覆盖——先恢复它或换一条路径。"
            )
        if base_snapshot != self._current.snapshot_id:
            raise StaleSnapshot(
                f"写 {normalized} 的基线是 {base_snapshot}，"
                f"当前已是 {self._current.snapshot_id}；请重读后再写。"
            )

        current_version = self._current.visible_of(normalized)
        current_blob = current_version.blob if current_version is not None else None
        if current_blob != expected_blob:
            raise Superseded(
                f"{normalized} 当前地址是 {current_blob!r}，"
                f"调用方预期 {expected_blob!r}；不覆盖。"
            )

        if current_blob is not None and current_blob == git_blob_id(data):
            assert current_version is not None
            return WriteResult(
                path=normalized,
                blob=current_blob,
                previous=current_blob,
                version=current_version,
                snapshot_id=self._current.snapshot_id,
                changed=False,
            )

        blob = self._store.put(data)
        self._ordinal += 1
        new_versions = dict(self._versions)
        new_versions[normalized] = Version(blob=blob.blob_id, ordinal=self._ordinal)
        snapshot = self._make_snapshot(new_versions, parent=self._current.snapshot_id)
        self._snapshots[snapshot.snapshot_id] = snapshot
        self._versions = new_versions
        self._current = snapshot
        return WriteResult(
            path=normalized,
            blob=blob.blob_id,
            previous=current_blob,
            version=new_versions[normalized],
            snapshot_id=snapshot.snapshot_id,
            changed=True,
        )

    def delete(
        self,
        path: str,
        *,
        base_snapshot: str,
        expected_blob: str | None,
    ) -> RemoveResult:
        """**墓碑**：这条路径从此看不见，但**还在表里**，而且锁住。

        用户 2026-11-01：

        > **"让 rm 语义变更，只是看不到并且锁住，而不是真正删除。"**

        所以这里**不删那一条**，只把它的版本标成 `deleted`：

        - **看不见**：之后 `read` / `list_dir` / `stat_path` 都当它不存在；
        - **锁住**：`write` / `rename` 再碰这条路径是 `PathLocked`。不锁的话，
          一条 `rm` 会被一次写悄悄覆盖——那"删过"这件事就没人记得了；
        - **可逆**：`restore()` 把标记去掉，内容从来没离开过对象库。

        与 `write` 同一个 CAS：基线与预期都不符就不删。`expected_blob=None`
        表示"它应当已经不存在"——那时抛 `UnknownPath`，因为"删掉一个不存在的
        东西"不能被算成成功（否则重放一条删除指令会永远成功）。

        **再删一次**（当前已经是墓碑）也是 `UnknownPath`：看不见的东西删不掉，
        与"它不该存在"是同一个回答。
        """
        normalized = self._require_path(path)
        if base_snapshot != self._current.snapshot_id:
            raise StaleSnapshot(
                f"删 {normalized} 的基线是 {base_snapshot}，"
                f"当前已是 {self._current.snapshot_id}；请重读后再删。"
            )
        current = self._current.visible_of(normalized)
        current_blob = current.blob if current is not None else None
        if current_blob != expected_blob:
            raise Superseded(
                f"{normalized} 当前地址是 {current_blob!r}，"
                f"调用方预期 {expected_blob!r}；不删。"
            )
        if current_blob is None or current is None:
            raise UnknownPath(f"快照里没有 {normalized}；没有可删的东西。")
        self._ordinal += 1
        updated = dict(self._versions)
        # **不删这一条，只给它盖上标记。** blob 原样留着。
        updated[normalized] = Version(
            blob=current_blob, ordinal=self._ordinal, deleted=True
        )
        snapshot = self._make_snapshot(updated, parent=self._current.snapshot_id)
        self._snapshots[snapshot.snapshot_id] = snapshot
        self._versions = updated
        self._current = snapshot
        return RemoveResult(
            path=normalized,
            blob=current_blob,
            previous=current_blob,
            snapshot_id=snapshot.snapshot_id,
        )

    def restore_path(
        self,
        path: str,
        *,
        base_snapshot: str,
    ) -> RestoreResult:
        """**把墓碑揭掉**：这条路径重新看得见，内容与删之前一模一样。

        这是 `delete` 的逆，也是"锁住"那条规矩的出口——不给出路的话，
        一个删掉的路径就永远占着名字。

        名字叫 `restore_path` 而不是 `restore`：**`restore` 是类方法**
        （从快照链重建工作区），同名会把它遮蔽掉——这个坑一踩就让
        `persist.open_kernel` 整个挂掉。

        **只回滚删除本身**：恢复后的版本是墓碑里存着的那个 blob，不是"恢复时刻
        的某个猜测"。所以中间发生过什么（写别的文件）都不影响它。

        没被删的路径调用它是 `NotDeleted`：那说明调用方记错了，不该悄悄成功。
        """
        normalized = self._require_path(path)
        if base_snapshot != self._current.snapshot_id:
            raise StaleSnapshot(
                f"恢复 {normalized} 的基线是 {base_snapshot}，"
                f"当前已是 {self._current.snapshot_id}；请重读后再恢复。"
            )
        tombstone = self._current.version_of(normalized)
        if tombstone is None or not tombstone.deleted:
            raise NotDeleted(
                f"{normalized} 没有被删（看不见的路径才需要恢复）。"
            )
        self._ordinal += 1
        updated = dict(self._versions)
        updated[normalized] = Version(
            blob=tombstone.blob, ordinal=self._ordinal, deleted=False
        )
        snapshot = self._make_snapshot(updated, parent=self._current.snapshot_id)
        self._snapshots[snapshot.snapshot_id] = snapshot
        self._versions = updated
        self._current = snapshot
        return RestoreResult(
            path=normalized,
            blob=tombstone.blob,
            snapshot_id=snapshot.snapshot_id,
        )

    def rename(
        self,
        path: str,
        to: str,
        *,
        base_snapshot: str,
        expected_blob: str | None,
        overwrite: bool = False,
    ) -> RenameResult:
        """把 `path` 改名成 `to`（移动 = 改名到另一个目录）。

        - **源必须存在且等于 `expected_blob`**（与 `write` 同一个 CAS）；
        - **目标默认不能已存在**（`overwrite=False`）——这是 `mv` 的默认语义。
          `copy_path` 传 `overwrite=True`，因为"复制过去覆盖"是它的常规用法；
          但 `mv a a` 无论哪种都是 `PathConflict`：源与目标相同没有意义；
        - **一次写入、一个新快照**：源与目标同时生效，不会出现"删了源、还没写目标"
          的中间态（那是可观测的一半事实）。

        目标必须也在工作区范围内：`to` 走与 `path` 同一个 `_require_path`。
        """
        source = self._require_path(path)
        destination = self._require_path(to)
        if source == destination:
            raise PathConflict(f"源与目标是同一条路径 {source}；改名到自身没有意义。")
        # 源看不见就搬不了；目标被墓碑占着也搬不进去——那正是"锁住"。
        if self._current.holds(source):
            raise UnknownPath(f"{source} 已经被删（看不见）；没有可移动的内容。")
        if self._current.holds(destination):
            raise PathLocked(
                f"{destination} 被一个墓碑占着（删过、还没恢复）；"
                "看不见不等于可以覆盖——先恢复它或换一个目标。"
            )
        if base_snapshot != self._current.snapshot_id:
            raise StaleSnapshot(
                f"{source} → {destination} 的基线是 {base_snapshot}，"
                f"当前已是 {self._current.snapshot_id}；请重读后再改。"
            )
        current = self._current.visible_of(source)
        current_blob = current.blob if current is not None else None
        if current_blob != expected_blob:
            raise Superseded(
                f"{source} 当前地址是 {current_blob!r}，"
                f"调用方预期 {expected_blob!r}；不改。"
            )
        if current_blob is None:
            raise UnknownPath(f"快照里没有 {source}；没有可移动的内容。")
        existing = self._current.visible_of(destination)
        existing_blob = existing.blob if existing is not None else None
        if existing_blob is not None and not overwrite:
            raise PathConflict(
                f"{destination} 已经存在（{existing_blob}）；改名不覆盖，"
                "要覆盖请先删它。"
            )
        self._ordinal += 1
        new_versions = dict(self._versions)
        # **源变墓碑，而不是消失。** 与 `delete` 同一条规矩：删过的东西
        # 锁住它的名字，改名也一样——否则 `mv a b` 就等于把 `a` 悄悄解放了。
        new_versions[source] = Version(
            blob=current_blob, ordinal=self._ordinal, deleted=True
        )
        new_versions[destination] = Version(blob=current_blob, ordinal=self._ordinal)
        snapshot = self._make_snapshot(new_versions, parent=self._current.snapshot_id)
        self._snapshots[snapshot.snapshot_id] = snapshot
        self._versions = new_versions
        self._current = snapshot
        return RenameResult(
            path=source,
            to=destination,
            blob=current_blob,
            previous=existing_blob,
            snapshot_id=snapshot.snapshot_id,
        )

    # ------------------------------------------------------------- 内部

    def _make_snapshot(
        self, versions: Mapping[str, Version], *, parent: str | None
    ) -> StateSnapshot:
        pairs = tuple(sorted(versions.items(), key=lambda item: item[0]))
        return StateSnapshot(
            ordinal=self._ordinal,
            versions=pairs,
            parent=parent,
            # **这是"快照被写出来"的时刻**，同时也是 `ordinal` 被抬高的那一下。
            # 空快照（ordinal 0）也有时间：它是工作区打开的时刻。
            at=float(self._clock()),
        )

    def _require_path(self, path: str) -> str:
        normalized = normalize_path(path)
        if normalized is None:
            raise OutOfScope(f"路径 {path!r} 无法规范化。")
        if not self.contains(normalized):
            raise OutOfScope(f"{normalized} 不在工作区范围 {self._paths} 内。")
        return normalized
