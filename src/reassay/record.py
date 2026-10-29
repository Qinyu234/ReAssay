"""记录面（record）—— **两段式历史**。

## 用户 2026-10-25 定的形态

> **"执行 I/O 指令，进行更改，内部 log(pending, verified)。"**
> **"如果检测到被锁的内容被更改，校验后按照内部快照更新"** ——
> 确认后：**不自动裁决，置为 pending 等人确认。**

所以记录面只有两段：

```text
    PENDING  ──verify(证据)──→  VERIFIED
       │
       └──supersede──→  SUPERSEDED（旧条目留着，不删）
```

**没有 DRAFT。** 上一版有 ``DRAFT``，但"草稿"和"待确认"在语义上是同一件事——
一次事件发生时它总是不确定的，**单调 ``PENDING`` 就够了**。
两个名字指同一个状态，只会让"什么时候算草稿、什么时候算待确认"变成无法判定的问题。
"""

from __future__ import annotations

from dataclasses import dataclass, replace
from typing import Iterable

from .types import (
    Conflict,
    Entry,
    Evidence,
    Provenance,
    Ref,
    Snapshot,
    Status,
    digest,
)

__all__ = ["Record", "RecordError", "UnknownRef", "NotVerified", "AlreadyFinal"]


class RecordError(Exception):
    """记录面的错误基类。**记录面不返回布尔值**：失败要显式、可捕获。"""


class UnknownRef(RecordError):
    """引用不存在。**不等于**"没有这条记录"——它是调用方的错误。"""


class NotVerified(RecordError):
    """``verify`` 未能把待确认升格为已确认。"""


class AlreadyFinal(RecordError):
    """对已 ``VERIFIED`` 或 ``SUPERSEDED`` 的条目做只有待确认才能做的操作。"""


@dataclass(frozen=True, slots=True)
class _Built:
    """构造出来但未落库的条目。**纯数据**，便于测试构造本身。"""

    entry: Entry


class Record:
    """不可变条目库。**不接触 I/O**——它只操作内存里的不可变数据。

    ## 不变量（每条都有对应测试）

    1. 已返回的 ``Entry`` 永远不被就地修改（全部 frozen）
    2. 任何修改都产生**新条目**，旧条目留着
    3. 每一条都带 ``Provenance.snapshot``（判据 #5）
    4. 状态只朝一个方向走，不回头
    5. **冲突产生 ``PENDING``，不自动裁决**（用户 2026-10-25）
    """

    def __init__(self) -> None:
        self._seq = 0
        self._entries: dict[int, Entry] = {}
        self._head: Ref | None = None

    # ------------------------------------------------------------------ 写

    def append(
        self,
        payload: str,
        *,
        snapshot: Snapshot,
        provenance: Provenance,
        instruction_seq: int | None = None,
        target: str = "",
        content: str = "",
        conflict: Conflict = Conflict.NONE,
    ) -> Entry:
        """追加一条 **PENDING** 条目。

        ## 为什么一律是 PENDING

        判据 #1：**提案不是事实**。任何指令执行完，其产物都还不是事实；
        变成事实必须另调 ``verify()``。两步不能合并。

        ## 为什么冲突也走这里

        被锁内容被改时，条目**照样写进去**，只是带 ``conflict`` 标记。
        用户 2026-10-25：**"不自动裁决，置为 pending 等人确认。"**
        拒绝写入会让"发生过什么"丢掉——那是判据 #9 要挡的。
        """
        built = self._build(
            payload=payload,
            snapshot=snapshot,
            provenance=provenance,
            instruction_seq=instruction_seq,
            target=target,
            content=content,
            conflict=conflict,
        )
        self._commit(built.entry, old=None)
        return built.entry

    def supersede(
        self,
        ref: Ref,
        payload: str,
        *,
        snapshot: Snapshot,
        provenance: Provenance,
        why: str = "",
    ) -> Entry:
        """用新条目取代旧条目。**旧条目留在库里**（判据 #9）。"""
        old = self._require(ref)
        built = self._build(
            payload=payload,
            snapshot=snapshot,
            provenance=provenance,
            instruction_seq=old.instruction_seq,
            conflict=Conflict.NONE,
            supersedes=old.ref,
        )
        self._commit(built.entry, old=old)
        return built.entry

    def edit(
        self,
        ref: Ref,
        payload: str,
        *,
        snapshot: Snapshot,
        provenance: Provenance,
    ) -> Entry:
        """取代一条 **PENDING** 条目。已确认的事实**不能回头改**。"""
        old = self._require(ref)
        if old.status is not Status.PENDING:
            raise AlreadyFinal(
                f"条目 {old.seq} 已是 {old.status.value}，不能再 edit。"
                "要改事实，用 supersede 叠一条新记录，不要去改旧的那条。"
            )
        return self.supersede(
            ref, payload, snapshot=snapshot, provenance=provenance
        )

    def verify(self, ref: Ref, evidence: Evidence) -> Entry:
        """把 ``PENDING`` 升格为 ``VERIFIED``。**没有证据，提案不能变成事实。**

        ## 未实现

        "什么叫可指认的证据"这条判据**尚未确定**，因此抛 ``EvidenceRuleMissing``。

        这不是遗漏：``module-interfaces.md`` §11 明说 ``authorize`` 的规则
        "无参照、最需要从零设计"，而 ``verify`` 与 ``authorize`` 是同一个问题的两面——
        **定义证据就是定义什么算成功。** 在它定下来之前，
        任何实现都会把"证据"偷偷降级成"有人填了个字符串"，
        而那就等于把判据 #1 和 #3 悄悄取消。

        参数形状先校验（三项俱全），保证将来定下规则时调用方不必改签名。
        """
        self._require(ref)
        if not evidence.kind or not evidence.payload or not evidence.snapshot:
            raise NotVerified("证据必须三项俱全：kind / payload / snapshot。")
        from .judgment import EvidenceRuleMissing

        raise EvidenceRuleMissing(
            "record.verify 的判定规则未定（module-interfaces.md §11 第 3 项），"
            "与 authorize 是同一问题的两面：定义证据就是定义什么算成功。"
        )

    def _build(
        self,
        *,
        payload: str,
        snapshot: Snapshot,
        provenance: Provenance,
        instruction_seq: int | None,
        conflict: Conflict,
        target: str = "",
        content: str = "",
        supersedes: Ref | None = None,
    ) -> _Built:
        """构造一条尚未落库的条目。**不改 ``self``。**"""
        seq = self._seq + 1
        return _Built(
            Entry(
                ref=Ref(
                    ref=digest(
                        {"seq": seq, "payload": payload, "origin": provenance.origin.value}
                    ),
                    seq=seq,
                ),
                seq=seq,
                status=Status.PENDING,
                payload=payload,
                provenance=provenance,
                instruction_seq=instruction_seq,
                target=target,
                content=content,
                conflict=conflict,
                supersedes=supersedes,
            )
        )

    def void(self, refs: "list[Ref] | tuple[Ref, ...]") -> None:
        """把一组条目作废（状态转 ``SUPERSEDED``）。**不删除**（判据 #9）。

        用在回退裁决上：被回退掉的那些待确认记录，
        要能说清"它们被回退作废了"，而不是从历史里消失。
        """
        for ref in refs:
            entry = self._require(ref)
            if entry.status is Status.PENDING:
                self._entries[entry.seq] = replace(entry, status=Status.SUPERSEDED)

    def _commit(self, entry: Entry, *, old: Entry | None) -> None:
        """落库；若有旧条目，把它标记成 superseded。"""
        self._seq = entry.seq
        self._entries[entry.seq] = entry
        self._head = entry.ref
        if old is not None:
            self._entries[old.seq] = replace(old, status=Status.SUPERSEDED)

    # ------------------------------------------------------------------ 读

    def get(self, ref: Ref) -> Entry:
        """按引用取回。**全量寻址**：不依赖父节点（判据 #7）。"""
        return self._require(ref)

    def by_seq(self, seq: int) -> Entry | None:
        """**按序号直接取。** 序号本身不是引用，但裁决指令只知道序号。

        ## 为什么需要它

        裁决指令里带的是 ``entry_seq``（一个整数），因为它来自前端，
        前端看到的是"第 3 条冲突"，不是内容指纹。

        上一版拿 ``Ref(ref="", seq=N)`` 去查，被指纹校验拦住——
        那是**对的**（不能靠空指纹冒充引用），但暴露了缺一个入口：
        **要按序号查就明说按序号查**，不要伪造一个引用。
        """
        return self._entries.get(seq)

    def head(self) -> Ref | None:
        """当前视图的指针。"""
        return self._head

    def entries(self) -> tuple[Entry, ...]:
        """全部条目，按写入顺序。**包含已 ``SUPERSEDED`` 的**（判据 #9）。"""
        return tuple(self._entries[k] for k in sorted(self._entries))

    def by_status(self, status: Status) -> tuple[Entry, ...]:
        return tuple(e for e in self.entries() if e.status is status)

    def pending_conflicts(self) -> tuple[Entry, ...]:
        """**等人裁决的冲突。** 用户 2026-10-25：碰撞不自动裁决。"""
        return tuple(
            e
            for e in self.entries()
            if e.status is Status.PENDING and e.conflict is not Conflict.NONE
        )

    def blame(self, ref: Ref) -> Provenance:
        """谁、何时、因何。"""
        return self._require(ref).provenance

    # ---------------------------------------------------------------- 内部

    def _require(self, ref: Ref) -> Entry:
        """按 ``Ref`` 找条目。**只做分发。**"""
        return self._by_fingerprint(ref) if ref.seq is None else self._by_seq(ref)

    def _by_seq(self, ref: Ref) -> Entry:
        seq = ref.seq
        entry = self._entries.get(seq) if seq is not None else None
        if entry is None or entry.ref.ref != ref.ref:
            raise UnknownRef(self._mismatch_message(ref, entry))
        return entry

    def _by_fingerprint(self, ref: Ref) -> Entry:
        for entry in reversed(self.entries()):
            if entry.ref.ref == ref.ref:
                return entry
        raise UnknownRef(f"没有内容指纹为 {ref.ref} 的条目。")

    @staticmethod
    def _mismatch_message(ref: Ref, entry: Entry | None) -> str:
        if entry is None:
            return f"没有第 {ref.seq} 条记录。"
        return (
            f"第 {ref.seq} 条记录的内容指纹是 {entry.ref.ref}，"
            f"与引用里的 {ref.ref} 不符。"
        )

    def __len__(self) -> int:
        return len(self._entries)

    def __iter__(self) -> Iterable[Entry]:
        return iter(self.entries())
