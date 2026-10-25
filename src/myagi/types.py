"""不可变的值类型。

## 这一版的核心模型（用户 2026-10-25 定）

> **"tick 是核心，但是准确说是根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**
> **"外部只能指令写入 I/O 文件，这边记录历史，然后调用快照也走这个面。权限上人类修改也是同理，不进行任意歧视。"**
> **"内部可编辑空间和选择工作空间就冻结。"**
> **"如果检测到被锁的内容被更改，校验后按照内部快照更新"** ——
> 确认后的含义是：**不自动裁决，置为 pending 等人确认。**

于是类型分三层：

| 层 | 类型 | 作用 |
|---|---|---|
| **通路** | ``Instruction`` / ``Outcome`` | I/O 文件里进出的东西 |
| **空间** | ``Workspace`` / ``Lock`` | 冻结的可编辑范围 |
| **历史** | ``Entry`` / ``Status`` | pending / verified 两段 log |

**所有进入系统的动作都走 ``Instruction``，人类与模型不区分**（用户原话："不进行任意歧视"）。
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
]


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
    """指令是**对文本的操作**（用户："下一步考虑操作文本"）。

    本版只定最基本的一组。**不预先扩容**——每加一个动词，
    就多一条需要判定"能不能做"的路径。
    """

    READ = "read"
    """读一个文件。返回内容。**不改变世界。**"""

    WRITE = "write"
    """写一个文件。若目标被锁 → 产生 ``Conflict``，不直接生效。"""

    EDIT = "edit"
    """局部替换：给定 ``old`` 与 ``new``。比 WRITE 窄，便于校验。"""

    LIST = "list"
    """列一个目录。""" ""


class Status(str, Enum):
    """条目状态。**两段式 log**（用户："内部 log(pending, verified)"）。"""

    PENDING = "pending"
    """写进去了，但**还没有被确认**。冲突、未验证、待人类裁决，都是这个状态。"""

    VERIFIED = "verified"
    """有可指认的证据。"""

    SUPERSEDED = "superseded"
    """被后来的条目取代。**留在库里**（判据 #9）。"""


class Conflict(str, Enum):
    """一条写入为什么没生效。**显式记录，不静默**。"""

    NONE = "none"
    LOCKED = "locked"
    """目标在被冻结的工作空间内，且内容与此前记录的不一致。"""

    OUT_OF_SCOPE = "out_of_scope"
    """目标不在工作空间内。工作空间**一次定死**，范围外不管。"""


# --------------------------------------------------------------------------
# 寻址
# --------------------------------------------------------------------------


DIGEST_CHARS = 32
"""指纹的字符数。**契约**，不是实现细节——``Ref`` 与 ``Lock`` 都假设它定长。"""


def _wire_of(obj: Any) -> dict[str, Any]:
    """把一个 frozen dataclass 展开成线上形态。

    **从字段声明派生，不手工搬字段**：手工搬的话每写一个字段就是一个可变异点，
    而没有任何测试能公平地判出"写错了一个字段"（要判就得把字段清单再抄一遍）。
    """
    out: dict[str, Any] = {}
    for f in fields(obj):
        value = getattr(obj, f.name)
        if isinstance(value, Enum):
            out[f.name] = value.value
        elif isinstance(value, tuple):
            out[f.name] = [v if not isinstance(v, tuple) else list(v) for v in value]
        else:
            out[f.name] = value
    return out


def digest(payload: Any) -> str:
    """稳定指纹。四条参数各是一条契约，见 ``tests/test_types.py``。"""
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
    """**全量寻址**的引用（判据 #7）。

    ``seq`` 为 ``None`` 时按内容指纹找**最新**一条。
    """

    ref: str
    seq: int | None = None

    def __str__(self) -> str:
        return self.ref if self.seq is None else f"{self.ref}:{self.seq}"


# --------------------------------------------------------------------------
# 通路：I/O 文件里进出的东西
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Instruction:
    """**一条操作指令**——I/O 文件的唯一内容形态。

    ## 这是整个系统的唯一入口

    用户 2026-10-25：

    > **"外部只能指令写入 I/O 文件"**
    > **"权限上人类修改也是同理，不进行任意歧视"**

    所以 ``origin`` 是**记录用的**，**不是**判定用的：
    ``Kind.HUMAN`` 和 ``Kind.MODEL`` 写的指令，走**完全相同的**路径和检查。
    ``tick`` 里没有任何 `if origin is Kind.HUMAN` 这种东西——
    **有那样一句，这条设计就破了。**

    ``seq`` 是指令在文件里的序号，用于"读到哪了"。
    """

    seq: int
    """第几条指令（文件内的单调序号）。"""

    verb: InstructionVerb
    target: str
    """目标路径。相对工作空间根。"""

    origin: Kind
    """谁写的。**只记录，不判定。**"""

    arg: Mapping[str, str] = field(default_factory=dict)
    """动词需要的内容，例如 EDIT 的 ``old`` / ``new``。"""

    def to_json(self) -> dict[str, Any]:
        return _wire_of(self)

    @classmethod
    def from_json(cls, data: Mapping[str, Any]) -> Instruction:
        return cls(
            seq=int(data["seq"]),
            verb=InstructionVerb(data["verb"]),
            target=str(data["target"]),
            origin=Kind(data["origin"]),
            arg=dict(data.get("arg", {})),
        )


@dataclass(frozen=True, slots=True)
class Outcome:
    """**一条指令执行后写回 I/O 文件的结果。**

    它**不是证据**（判据 #3）。要变成事实，必须经 ``record.verify``。
    """

    instruction_seq: int
    verb: InstructionVerb
    conflict: Conflict
    body: str = ""
    """READ 的内容 / LIST 的列表 / 其他动词的摘要。"""

    content: str | None = None
    """执行后目标的**新内容指纹**。``None`` 表示世界没变。"""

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
        )

    @property
    def ok(self) -> bool:
        """**没有冲突**才算执行成功。注意不等于"做对了"。"""
        return self.conflict is Conflict.NONE


# --------------------------------------------------------------------------
# 空间：冻结的可编辑范围
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Lock:
    """**一条被冻结的内容。**

    用户 2026-10-25：

    > **"内部可编辑空间和选择工作空间就冻结。"**

    ``path`` 在 ``Workspace`` 内且与本锁的 ``content`` 不一致时，
    外部写入**不自动生效**——置 ``PENDING``，等人确认。
    """

    path: str
    content: str
    """冻结时的**内容原文**。

    ## 一次修正（2026-10-25）

    上一版把这里叫 ``content`` 却在 ``VirtualText.check`` 里拿 ``digest(新内容)``
    去比——**一边是原文，一边是指纹**，永远不相等，于是"写回原样"也被判成冲突。

    现在明确：这里的 ``content`` 是**原文**。比对时两边都算指纹，
    这样未来改成只存指纹也不需要改语义。
    """

    def fingerprint(self) -> str:
        return digest(self.content)

    def matches(self, other_content: str) -> bool:
        """``other_content`` 是否与锁住的原文一致。**比的是指纹。**"""
        return self.fingerprint() == digest(other_content)


@dataclass(frozen=True, slots=True)
class Workspace:
    """工作空间。**一次定死**（用户："选择工作空间就冻结"）。

    - ``paths`` 决定范围；**范围外不管**
    - 范围内被 ``Lock`` 覆盖的文件，外部改动要过校验
    - **范围内的一切写入都必须走 ``Instruction``**——这是第二条冻结
    """

    name: str
    paths: tuple[str, ...]
    """允许操作的相对路径前缀。**不可追加**。"""

    locks: tuple[Lock, ...] = ()

    def __post_init__(self) -> None:
        object.__setattr__(self, "paths", tuple(sorted(self.paths)))
        object.__setattr__(self, "locks", tuple(sorted(self.locks, key=lambda l: l.path)))

    def contains(self, target: str) -> bool:
        """``target`` 是否在工作空间内。**先规范化，再比前缀。**

        ## 一次修正（2026-10-25）

        上一版直接拿原字符串比前缀。于是：

        - ``docs/../etc/passwd`` —— 以 ``docs/`` 开头，**被判为在范围内**，
          实际指向工作空间外
        - ``docs/./a.md`` —— 同样，能过检查但写法不规范

        e2e 跑的时候 ``../etc/passwd`` 恰好被拒，**那是巧合**：
        它不以 ``docs/`` 开头。真正危险的形态是 ``docs/../`` 前缀。

        现在先做纯路径规范化（不碰文件系统，只做字符串层面的段处理），
        再比前缀。``..`` 逃出根则直接不认。
        """
        normalized = _normalize(target)
        if normalized is None:
            return False
        return any(
            normalized == p or normalized.startswith(p.rstrip("/") + "/")
            for p in self.paths
        )

    def lock_for(self, target: str) -> Lock | None:
        normalized = _normalize(target)
        for lock in self.locks:
            if lock.path == normalized:
                return lock
        return None


def _normalize(path: str) -> str | None:
    """把路径压成规范形态，**不接触文件系统**。

    - 反斜杠统一成斜杠（Windows 上写 ``docs\\a.md`` 是常见事）
    - 逐段处理 ``.`` 与 ``..``
    - **``..`` 逃出根 → 返回 ``None``**（不认这条路径）
    - 空路径段丢弃

    为什么要自己做而不是用 ``os.path.normpath``：那个函数是平台的，
    而工作空间的路径语义必须是**跨平台一致**的——
    否则同一份指令在 Windows 和 Linux 上判定结果不同。
    """
    if not path:
        return None
    text = path.replace("\\", "/")
    if text.startswith("/"):
        # 绝对路径一律不在工作空间内（工作空间是相对的）
        return None

    out: list[str] = []
    for segment in text.split("/"):
        if segment in ("", "."):
            continue
        if segment == "..":
            if not out:
                return None  # 逃出根
            out.pop()
            continue
        out.append(segment)
    return "/".join(out) if out else None


@dataclass(frozen=True, slots=True)
class Snapshot:
    """**这一拍的指认。** 由 I/O 文件的状态导出，不是独立时钟。

    用户 2026-10-25：

    > **"根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**

    所以 ``tick`` 不接收 ``now``——**推进的理由是"文件变了"本身**。
    快照里的 ``io_digest`` 就是那一刻 I/O 文件的指纹。
    """

    tick: int
    """第几拍。序号随文件变更递增。"""

    io_digest: str
    """那一拍读到的 I/O 文件指纹。**推进的判据。**"""

    workspace: str
    """工作空间名。"""

    read_seq: int
    """已消费到第几条指令。"""

    def to_json(self) -> dict[str, Any]:
        return _wire_of(self)

    @classmethod
    def from_json(cls, data: Mapping[str, Any]) -> Snapshot:
        return cls(
            tick=int(data["tick"]),
            io_digest=str(data["io_digest"]),
            workspace=str(data["workspace"]),
            read_seq=int(data["read_seq"]),
        )

    @property
    def identity(self) -> str:
        return digest(self.to_json())


# --------------------------------------------------------------------------
# 历史
# --------------------------------------------------------------------------


@dataclass(frozen=True, slots=True)
class Provenance:
    """谁、何时、因何。

    ``origin`` 来自 ``Instruction.origin``。**它只记录，不判定**——
    三方无歧视。
    """

    origin: Kind
    snapshot: str
    why: str = ""


@dataclass(frozen=True, slots=True)
class Evidence:
    """**可指认的证据**。与 ``Outcome`` 是两个类型——结果不是证据（判据 #3）。"""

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
    """由哪条指令产生。``None`` 表示不是指令产生的（例如系统初始化）。"""

    conflict: Conflict = Conflict.NONE
    """若不是 ``NONE``，说明这条是**待裁决的冲突**。"""

    supersedes: Ref | None = None
    verified_by: Ref | None = None


@dataclass(frozen=True, slots=True)
class Tick:
    """一拍的结果。"""

    index: int
    snapshot: Snapshot
    advanced: bool
    """**这一拍是否真的推进了。**

    ``False`` 表示 I/O 文件没变——用户："如果 I/O 文件有变更，我们再下一步"。
    """

    instructions: tuple[Instruction, ...]
    outcomes: tuple[Outcome, ...]
    entries: tuple[Entry, ...]
