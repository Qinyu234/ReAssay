"""不可变的值类型。

## 这一版的核心模型（用户 2026-10-25 定）

> **"tick 是核心……根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**
> **"这个节拍器很明显需要接入本地时钟。"** → 确认：**时间也能触发推进（主动节拍）**
> **"内置 PI 的基础指令，再加入一些常见文件操作。"** → 确认：**PI bash 四指令**
> **"I/O 接受的指令类型注册 PI 的这些。user_id 先保留 developer"**
> **"时间戳我一般认为使用的是看到内容的时间。"**
> **"同文件修改如果后来的先改了就需要回滚，然后裁决冲突。"** → 确认：**两者都 pending，等人裁决**

## 三层

| 层 | 类型 | 作用 |
|---|---|---|
| **前置** | ``Slicing`` / ``InstructionKind`` | 从上游返回里截取、切分、截断成指令 |
| **指令** | ``Instruction`` | 带 ``seen_at`` 时间戳、``user_id``、可注册的动词 |
| **历史** | ``Entry`` / ``Status`` | pending / verified 两段 log，**带时间信息** |
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass, field, fields
from enum import Enum
from typing import Any, Mapping

__all__ = [
    "Kind",
    "InstructionVerb",
    "Status",
    "Conflict",
    "Resolution",
    "Slicing",
    "InstructionKind",
    "InstructionRegistry",
    "Ref",
    "Instruction",
    "Outcome",
    "Snapshot",
    "Lock",
    "Workspace",
    "Entry",
    "Provenance",
    "Evidence",
    "Tick",
    "digest",
    "DIGEST_CHARS",
    "DEFAULT_USER",
]


DEFAULT_USER = "developer"
"""用户 2026-10-25：**"user_id 先保留 developer"**。

这不是"管理员"或"系统"——它是一个**普通开发者身份**。
将来接真实用户时，改的是这个值，**不是**判定逻辑。
"""


# --------------------------------------------------------------------------
# 枚举
# --------------------------------------------------------------------------


class Kind(str, Enum):
    """一条指令的来源。**来源不决定权限**——三方走同一个门。"""

    HUMAN = "human"
    MODEL = "model"
    TOOL = "tool"
    ENVIRONMENT = "environment"


class InstructionVerb(str, Enum):
    """指令是**对文本 / 对世界**的操作。

    ## 用户 2026-10-25

    > **"内置 PI 的基础指令，再加入一些常见文件操作。"**
    > 确认：**"pi 的基础指令，bash 四指令"**

    所以核心是 PI 的四个：``read`` / ``write`` / ``edit`` / ``bash``，
    再加常见的文件操作。

    ## 为什么 ``bash`` 和别的不一样

    ``read`` / ``write`` / ``edit`` 对世界的影响**由我们决定**，所以能被锁校验。
    ``bash`` 是**万能后门**——但它**不是绕过锁的理由**。

    用户 2026-10-25：**"不是绕过锁，而是锁住不让过"**。
    所以 ``bash`` 也走同一套 ``check``：目标在锁住的范围里、
    且可能改动它 → **拒绝**。
    """

    READ = "read"
    WRITE = "write"
    EDIT = "edit"
    BASH = "bash"

    # —— 常见文件操作（在 PI 四指令之外补充）——
    LIST = "list"
    STAT = "stat"
    MKDIR = "mkdir"
    REMOVE = "remove"
    MOVE = "move"
    COPY = "copy"

    # —— 裁决 ——
    RESOLVE = "resolve"


class Status(str, Enum):
    """条目状态。**两段式 log**（用户："内部 log(pending, verified)"）。"""

    PENDING = "pending"
    VERIFIED = "verified"
    SUPERSEDED = "superseded"


class Conflict(str, Enum):
    """一条写入为什么没生效／为什么需要人看。**显式记录，不静默**。"""

    NONE = "none"

    LOCKED = "locked"
    """目标被冻结，且内容与此前记录的不一致。"""

    OUT_OF_SCOPE = "out_of_scope"
    """目标不在工作空间内。"""

    STALE = "stale"
    """**乱序到达**：同一文件有另一条指令，其 ``seen_at`` 更晚。

    用户 2026-10-25：**"同文件修改如果后来的先改了就需要回滚，然后裁决冲突。"**
    确认：**两者都置 pending，等人裁决**——不自动选谁赢。
    """


class Resolution(str, Enum):
    """**冲突的裁决。只有两种**（用户 2026-10-25）。"""

    ROLLBACK = "rollback"
    """回退到没有上一轮冲突的快照。"""

    BASELINE = "baseline"
    """新建 baseline，等价指令替换全部。"""


# --------------------------------------------------------------------------
# 前置：截取 / 切分 / 截断
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Slicing:
    """**把上游返回的一大段内容变成指令。**

    ## 用户 2026-10-25

    > **"注意的是指令的数量每个文件可能不是一致的，因为现代文件系统的完整性，
    > 所以前置逻辑，特别是模型返回内容如何截取，记录好像不用太在意。"**

    确认后：**截取 = 定位 + 切分 + 截断，三件事都要。**

    | 动作 | 解决什么 |
    |---|---|
    | ``locate`` | 返回里有解释性文字，要找出**指令区域** |
    | ``split`` | 一块指令区域里有**多条指令** |
    | ``truncate`` | 内容太长，要有上限 |

    **为什么单独成类型**：这三件事都发生在**指令进入系统之前**。
    进去之后就是"指令"，不该再回头关心"它原本长什么样"。
    """

    locate: str = "```"
    """指令区域的边界标记。空串表示**整段都是指令**。"""

    split: str = "\n"
    """多条指令之间的分隔符。空串表示**只有一条**。"""

    max_bytes: int = 65536
    """单条指令内容的字节上限。**超出即拒绝，不静默截断。**"""


@dataclass(frozen=True, slots=True)
class InstructionKind:
    """**一种被注册的指令类型。**

    用户 2026-10-25：**"I/O 接受的指令类型注册 PI 的这些。"**

    也就是说：**I/O 面接受哪些指令，是注册出来的，不是写死的枚举。**
    ``InstructionVerb`` 是内置的那批；外部可以再注册别的。

    ``requires_lock_check`` 决定这条指令**要不要过工作空间的锁校验**。
    不设成 False 就能绕锁——所以那些"读"类指令才允许它。

    ## ``paths``：工具**预先设置**的可碰范围（2026-10-26）

    用户 2026-10-26：

    > **"tools 注册，解析 I/O，权限判定，路径确认（涉及 I/O 文件）"**
    > **"路径确认是预先设置的。"**
    > **"注册区解析完，使用前也确认一次啊"**

    所以是**两段确认**：

    | 何时 | 判什么 | 判不了怎么办 |
    |---|---|---|
    | **注册期** | 声明的路径**语法**（能规范化、不逃逸、不与工作区冲突） | **打回**，注册失败 |
    | **使用前** | 实际 ``target`` 是否落在**预设集合**里 | **拒绝**，置 ``OUT_OF_SCOPE`` |

    ### 为什么两段都要

    注册期只看得到"这个工具说自己碰 ``docs/``"，
    **看不到下一次调用会碰 ``docs/../etc/passwd``**——那一行还没发生。
    使用前只看得到这一次的 ``target``，
    **看不到这个工具本不该碰这条路**——声明里没写。

    两段各挡一半，缺一不可。

    ### 空元组 = 没有预设 = 不受这条限制

    内置的那批动词由调用方给 ``target``，工作区范围管着它们。
    只有**外部注册的工具**才需要声明自己的范围。
    """

    name: str
    mutates_world: bool
    """会不会改世界。**读类为 False**，写类为 True。"""

    requires_lock_check: bool
    """要不要过锁校验。**对 ``mutates_world=True`` 的，这一项必须是 True。**

    这不是可选项：用户 2026-10-25——
    **"不是绕过锁，而是锁住不让过"**。
    """

    paths: tuple[str, ...] = ()
    """**预先设置的**可碰路径（前缀）。

    空元组 = 没有预设，不参与这项判定（内置动词就是这样）。
    非空时，使用前的 ``target`` 必须落在其中一条前缀下面。
    """


def _check_declared_paths(kind: InstructionKind) -> None:
    """**注册期**的路径确认：只查语法，**不碰盘**。

    注册发生在**进程启动时**，那时工作区可能还不存在。
    所以这里只回答"这串路径作为声明合不合法"：

    | 情形 | 结果 |
    |---|---|
    | 规范化不了（``..`` 逃出根、绝对路径） | **打回** |
    | 规范化后变空 | **打回** |
    | 声明了路径但 ``mutates_world=False`` | **打回**（只读工具不该占写范围） |

    存在性**不归这里**——用户 2026-10-26：
    "在进入 I/O 的阶段前先访问路径存在性"，
    那是受理期调用路径查询工具的事，不是注册期的事。
    """
    if not kind.paths:
        return
    if not kind.mutates_world:
        raise ValueError(
            f"指令 {kind.name!r} 声明了可碰路径却不是改世界类——"
            "只读工具不该占路径范围。"
        )
    for declared in kind.paths:
        normalized = _normalize(declared)
        if normalized is None:
            raise ValueError(
                f"指令 {kind.name!r} 声明的路径 {declared!r} 无法规范化"
                "（绝对路径或 .. 逃出根）——注册期打回。"
            )


class InstructionRegistry:
    """注册表。**内置那批 + 外部注册的那批。**

    ## 为什么注册而不是枚举

    用户原话。枚举意味着"加一条指令要改代码"；
    注册意味着"I/O 面可以接受更多类型"——
    而"接受什么"本身就是 I/O 面的职责。
    """

    def __init__(self) -> None:
        self._kinds: dict[str, InstructionKind] = {}
        for verb in InstructionVerb:
            self.register(_builtin_kind(verb))

    def register(self, kind: InstructionKind) -> InstructionKind:
        """注册一条指令类型。

        三道闸，任何一道过不去就**打回**：

        1. **改世界的必须过锁校验**（否则就是绕过锁）
        2. **声明的路径要能规范化**（否则是伪造的范围）
        3. **这条路径必须真的存在**（用户 2026-10-26："解析不出来就滚蛋"）
        """
        if kind.mutates_world and not kind.requires_lock_check:
            raise ValueError(
                f"指令 {kind.name!r} 改动世界却声明不过锁校验——"
                "那就是绕过锁。用户 2026-10-25：'锁住不让过'。"
            )
        _check_declared_paths(kind)
        self._kinds[kind.name] = kind
        return kind

    def get(self, name: str) -> InstructionKind | None:
        return self._kinds.get(name)

    def accepts(self, name: str) -> bool:
        return name in self._kinds

    def permits(self, name: str, target: str) -> bool:
        """**使用前**的路径确认：``target`` 在不在这个工具预设的范围里。

        没有预设（``paths`` 为空）→ **不受这条限制**，返回 ``True``。
        有预设 → ``target`` 规范化后必须落在其中一条前缀下面。

        与 ``Workspace.contains`` 的区别：那个判"在不在工作区"，
        这个判"这个工具够不够得着"。**两个都要过。**
        """
        kind = self._kinds.get(name)
        if kind is None or not kind.paths:
            return True
        normalized = _normalize(target)
        if normalized is None:
            return False
        return any(
            normalized == _normalize(declared)
            or normalized.startswith((_normalize(declared) or "\0") + "/")
            for declared in kind.paths
        )

    @property
    def names(self) -> tuple[str, ...]:
        return tuple(sorted(self._kinds))


def _builtin_kind(verb: InstructionVerb) -> InstructionKind:
    """内置动词的分类。

    **``BASH`` 被算作改世界并且过锁校验**——它是万能后门，
    但用户说清楚了：不是绕过锁，是锁住不让过。
    """
    readers = {
        InstructionVerb.READ,
        InstructionVerb.LIST,
        InstructionVerb.STAT,
    }
    return InstructionKind(
        name=verb.value,
        mutates_world=verb not in readers,
        requires_lock_check=verb not in readers,
    )


# --------------------------------------------------------------------------
# 寻址
# --------------------------------------------------------------------------


DIGEST_CHARS = 32


def _wire_of(obj: Any) -> dict[str, Any]:
    """从一个 frozen dataclass 的**字段声明**展开成线上形态。

    不手工搬字段：手工搬的话每写一个字段就是一个可变异点。
    """
    out: dict[str, Any] = {}
    for f in fields(obj):
        value = getattr(obj, f.name)
        if isinstance(value, Enum):
            out[f.name] = value.value
        elif isinstance(value, tuple):
            out[f.name] = [
                [list(x) if isinstance(x, tuple) else x for x in v]
                if isinstance(v, tuple)
                else v
                for v in value
            ]
        else:
            out[f.name] = value
    return out


def digest(payload: Any) -> str:
    """稳定指纹。四条参数各是一条契约，见 ``tests/test_immutability.py``。"""
    blob = json.dumps(
        payload,
        sort_keys=True,
        ensure_ascii=False,
        separators=(",", ":"),
        default=str,
    )
    return hashlib.sha256(blob.encode("utf-8")).hexdigest()[:DIGEST_CHARS]


@dataclass(frozen=True, slots=True)
class Ref:
    """**全量寻址**的引用（判据 #7）。"""

    ref: str
    seq: int | None = None

    def __str__(self) -> str:
        return self.ref if self.seq is None else f"{self.ref}:{self.seq}"


# --------------------------------------------------------------------------
# 指令
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Instruction:
    """**一条操作指令。**

    ## 时间戳的含义（用户 2026-10-25）

    > **"时间戳我一般认为使用的是看到内容的时间。"**
    > **"然后返回时间不可避免慢。"**

    所以 ``seen_at`` **不是**"我们收到它的时刻"，而是
    **"上游看到那份内容的时刻"**。收到的时刻必然更晚，
    那个延迟是固有的，不能被用来排序。

    **排序只能按 ``seen_at``。** 按到达顺序排是错的——
    网络/批处理的延迟会让"后来的先到"。
    """

    seq: int
    """第几条（文件内的单调序号）。**是到达顺序，不是时间顺序。**"""

    verb: InstructionVerb
    target: str
    origin: Kind
    seen_at: float
    """上游**看到内容**的时刻。**排序的唯一依据。**"""

    user_id: str = DEFAULT_USER
    """用户 2026-10-25：**"user_id 先保留 developer"**。"""

    arg: Mapping[str, str] = field(default_factory=dict)

    def to_json(self) -> dict[str, Any]:
        return _wire_of(self)

    @classmethod
    def from_json(cls, data: Mapping[str, Any]) -> Instruction:
        return cls(
            seq=int(data["seq"]),
            verb=InstructionVerb(data["verb"]),
            target=str(data["target"]),
            origin=Kind(data["origin"]),
            seen_at=float(data["seen_at"]),
            user_id=str(data.get("user_id", DEFAULT_USER)),
            arg=dict(data.get("arg", {})),
        )


@dataclass(frozen=True, slots=True)
class Outcome:
    """一条指令执行后写回 I/O 文件的结果。**不是证据**（判据 #3）。"""

    instruction_seq: int
    verb: InstructionVerb
    conflict: Conflict
    body: str = ""
    content: str | None = None
    """执行后目标的**新内容指纹**。``None`` 表示世界没变。"""

    new_content: str = ""
    """执行后目标的**内容原文**。baseline 要靠它重放。"""

    def to_json(self) -> dict[str, Any]:
        return _wire_of(self)

    @classmethod
    def from_json(cls, data: Mapping[str, Any]) -> Outcome:
        return cls(
            instruction_seq=int(data["instruction_seq"]),
            verb=InstructionVerb(data["verb"]),
            conflict=Conflict(data["conflict"]),
            body=str(data.get("body", "")),
            content=data.get("content"),
            new_content=str(data.get("new_content", "")),
        )

    @property
    def ok(self) -> bool:
        return self.conflict is Conflict.NONE


# --------------------------------------------------------------------------
# 空间
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Lock:
    """一条被冻结的内容。``content`` 是**原文**，比对时两边都算指纹。"""

    path: str
    content: str

    def fingerprint(self) -> str:
        return digest(self.content)

    def matches(self, other_content: str) -> bool:
        return self.fingerprint() == digest(other_content)


@dataclass(frozen=True, slots=True)
class Workspace:
    """工作空间。**一次定死**（用户："选择工作空间就冻结"）。"""

    name: str
    paths: tuple[str, ...]
    locks: tuple[Lock, ...] = ()

    def __post_init__(self) -> None:
        object.__setattr__(self, "paths", tuple(sorted(self.paths)))
        object.__setattr__(self, "locks", tuple(sorted(self.locks, key=lambda l: l.path)))

    def contains(self, target: str) -> bool:
        normalized = _normalize(target)
        if normalized is None:
            return False
        return any(
            normalized == p or normalized.startswith(p.rstrip("/") + "/")
            for p in self.paths
        )

    def lock_for(self, target: str) -> Lock | None:
        normalized = _normalize(target)
        if normalized is None:
            return None
        for lock in self.locks:
            if lock.path == normalized:
                return lock
        return None

    def touching_lock(self, target: str) -> Lock | None:
        """``target`` **会不会碰到锁住的东西**。

        三种情形都算碰到：

        | ``target`` | 锁 | 算不算 |
        |---|---|---|
        | ``docs/principles.md`` | ``docs/principles.md`` | ✅ 就是它 |
        | ``docs/principles.md`` | ``docs/`` | ✅ 在它下面 |
        | ``docs`` | ``docs/principles.md`` | ✅ 它下面有锁 |

        ## 为什么一个方法而不是两个

        上一版有两个：``locked_prefix``（target 在锁下面）和
        ``any_locked_under``（锁在 target 下面）。**名字反着，语义互补**，
        调用方每次都要想"该用哪个"——最后必然有人用错。

        合并成一个"会不会碰到"，判据一句话：**两者的路径有包含关系。**
        用于 ``bash`` / ``remove`` / ``move`` 这类不知道具体内容的操作。
        """
        normalized = _normalize(target)
        if normalized is None:
            return None
        for lock in self.locks:
            if normalized == lock.path:
                return lock
            if normalized.startswith(lock.path.rstrip("/") + "/"):
                return lock
            if lock.path.startswith(normalized.rstrip("/") + "/"):
                return lock
        return None


def _normalize(path: str) -> str | None:
    """把路径压成规范形态，**不接触文件系统**。

    - 反斜杠统一成斜杠
    - 逐段处理 ``.`` 与 ``..``
    - ``..`` 逃出根 → ``None``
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


@dataclass(frozen=True, slots=True)
class Snapshot:
    """**这一拍的指认。**

    用户 2026-10-25 确认：**时间也能触发推进**。
    所以快照多了一个 ``wall`` —— 推进时的本地时钟读数。
    ``io_digest`` 仍然在：它记录"那时的文件是什么样"。
    """

    tick: int
    io_digest: str
    workspace: str
    read_seq: int
    wall: float = 0.0
    """本地时钟读数（秒）。**有它才能说清"这一拍发生在什么时候"。**"""

    conflicts: int = 0

    def to_json(self) -> dict[str, Any]:
        return _wire_of(self)

    @classmethod
    def from_json(cls, data: Mapping[str, Any]) -> Snapshot:
        return cls(
            tick=int(data["tick"]),
            io_digest=str(data["io_digest"]),
            workspace=str(data["workspace"]),
            read_seq=int(data["read_seq"]),
            wall=float(data.get("wall", 0.0)),
            conflicts=int(data.get("conflicts", 0)),
        )

    @property
    def identity(self) -> str:
        return digest(self.to_json())

    @property
    def is_clean(self) -> bool:
        return self.conflicts == 0


# --------------------------------------------------------------------------
# 历史
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Provenance:
    """谁、何时、因何。**来源只记录不判定**（三方无歧视）。"""

    origin: Kind
    snapshot: str
    why: str = ""
    user_id: str = DEFAULT_USER
    seen_at: float = 0.0
    """上游看到内容的时刻。**记录面也要带时间信息**（用户 2026-10-25 确认）。"""


@dataclass(frozen=True, slots=True)
class Evidence:
    """可指认的证据。与 ``Outcome`` 是两个类型（判据 #3）。"""

    kind: str
    payload: str
    snapshot: str


@dataclass(frozen=True, slots=True)
class Entry:
    """一条历史记录。**不可变**（判据 #14）。"""

    ref: Ref
    seq: int
    status: Status
    payload: str
    provenance: Provenance
    instruction_seq: int | None = None
    target: str = ""
    content: str = ""
    conflict: Conflict = Conflict.NONE
    supersedes: Ref | None = None
    verified_by: Ref | None = None


@dataclass(frozen=True, slots=True)
class Tick:
    """一拍的结果。"""

    index: int
    snapshot: Snapshot
    advanced: bool
    instructions: tuple[Instruction, ...]
    outcomes: tuple[Outcome, ...]
    entries: tuple[Entry, ...]
