"""记录面（record）—— 不可变条目存储。

对应 ``module-interfaces.md`` §4。承载判据 #1 #3 #5 #6 #7 #8 #9 #14。

本模块**直接做 I/O 吗？** 不。它只操作内存里的不可变数据结构，
落盘留给将来的持久化层——这是 "节拍器内部零 I/O" 的同一条纪律延伸到记录面。
（``module-interfaces.md`` §4 没有要求记录面零 I/O，但把它做成纯数据结构
才能让第一版**完全不接触文件系统**。）
"""

from __future__ import annotations

from dataclasses import dataclass, replace
from typing import Iterable

from .types import (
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
    """引用不存在。这**不等于**"没有这条记录"——它是调用方的错误。"""


class NotVerified(RecordError):
    """``verify`` 未能把提案升格为事实。见 ``verify`` 的说明。"""


class AlreadyFinal(RecordError):
    """对已 ``VERIFIED`` 或已 ``SUPERSEDED`` 的条目做只有提案才能做的操作。"""


@dataclass(frozen=True, slots=True)
class _Stored:
    entry: Entry


class Record:
    """不可变条目库。

    **不变量**（每条都有对应测试）：

    1. 已返回的 ``Entry`` 对象**永不被就地修改**（全部 frozen）
    2. 任何修改都产生**新条目**，旧条目**留着**
    3. 每一条都带 ``Provenance.snapshot``（判据 #5）
    4. ``status`` 只会朝一个方向走：``DRAFT → VERIFIED`` 或 ``DRAFT → SUPERSEDED``，
       **不回头**
    5. 被取代的条目不删除（判据 #9）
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
        actor: str,
        why: str = "",
        supersedes: Ref | None = None,
    ) -> Entry:
        """追加一条**不可变**条目，返回它。

        新条目一律是 ``DRAFT``——**没有证据就不是事实**（判据 #1）。
        要变成事实，必须另外调用 ``verify()``；两步不能合并。
        """
        if supersedes is not None:
            self._require(supersedes)

        self._seq += 1
        seq = self._seq
        prov = Provenance(actor=actor, snapshot=snapshot.identity, why=why)
        ref = Ref(ref=digest({"seq": seq, "payload": payload, "actor": actor}), seq=seq)
        entry = Entry(
            ref=ref,
            seq=seq,
            status=Status.DRAFT,
            payload=payload,
            provenance=prov,
            supersedes=supersedes,
        )
        self._entries[seq] = entry
        self._head = ref

        if supersedes is not None:
            old = self._require(supersedes)
            self._entries[old.seq] = replace(old, status=Status.SUPERSEDED)

        return entry

    def edit(
        self,
        ref: Ref,
        payload: str,
        *,
        snapshot: Snapshot,
        actor: str,
        why: str = "",
    ) -> Entry:
        """产生**新条目**取代旧条目。判据 #14：旧条目本身不变，只是状态转 ``SUPERSEDED``。"""
        old = self._require(ref)
        if old.status is not Status.DRAFT:
            raise AlreadyFinal(
                f"条目 {old.seq} 已是 {old.status.value}，不能再 edit。"
                "要改事实，产生一条叠加的新记录，不要去改旧的那条。"
            )
        return self.append(
            payload, snapshot=snapshot, actor=actor, why=why, supersedes=old.ref
        )

    def verify(self, ref: Ref, evidence: Evidence) -> Entry:
        """把 ``DRAFT`` 升格为 ``VERIFIED``。**没有证据，提案不能变成事实**（判据 #1）。

        ## 未实现

        本方法的**判定规则尚未确定**，因此**抛 ``NotImplementedError``**。

        原因是这个仓库自己写下的判据：

        > ``module-interfaces.md`` §11：**``authorize`` 的具体判定规则 —— 无参照，最需要从零设计**

        而 ``verify`` 与 ``authorize`` 是同一个问题的两面：
        **什么叫"可指认的证据"？** 这个问题没有现成答案，就不该由实现者顺手定一个。
        ``Evidence`` 类型已经规定了**形状**（``kind`` + ``payload`` + ``snapshot``），
        但"``kind`` 为何值时算数""payload 要多严格"属于判据，不属于代码。

        **这是本仓库第一个待定项。** 在它定下来之前，
        任何实现都会把"证据"偷偷降级成"有人填了个 string"，
        而那就等于把判据 #1 和 #3 悄悄取消掉。

        参数 ``evidence`` 被**校验形状**但不使用：这保证将来定下规则时，
        调用方不需要改签名。
        """
        self._require(ref)
        if not evidence.kind or not evidence.payload or not evidence.snapshot:
            raise NotVerified("证据必须三项俱全：kind / payload / snapshot。")
        raise NotImplementedError(
            "record.verify 的判定规则未定（module-interfaces.md §11 第 3 项）。"
            "本仓库拒绝在这里凭空定一个'证据'的定义——"
            "定义证据就是定义什么算成功，那是判据，不是实现细节。"
        )

    # ------------------------------------------------------------------ 读

    def get(self, ref: Ref) -> Entry:
        """按引用取回。**全量寻址**：不依赖父节点（判据 #7）。"""
        return self._require(ref)

    def head(self, scope: str | None = None) -> Ref | None:
        """当前视图的指针。

        ``scope`` 本版**不使用**——作用域语义（"哪一类条目的 head"）尚未定义，
        只接受 ``None``。传别的值会显式报错，而不是被静默忽略。
        """
        if scope is not None:
            raise NotImplementedError(
                "record.head 的作用域语义未定；本版只支持整库 head（scope=None）。"
            )
        return self._head

    def entries(self) -> tuple[Entry, ...]:
        """全部条目，按写入顺序。**包含已 ``SUPERSEDED`` 的**（判据 #9）。"""
        return tuple(self._entries[k] for k in sorted(self._entries))

    def by_status(self, status: Status) -> tuple[Entry, ...]:
        return tuple(e for e in self.entries() if e.status is status)

    def blame(self, ref: Ref) -> Provenance:
        """谁、何时、因何（判据 #5 的落地形态）。"""
        return self._require(ref).provenance

    # ---------------------------------------------------------------- 内部

    def _require(self, ref: Ref) -> Entry:
        """按 ``Ref`` 找条目。

        ``seq`` 为 ``None`` 时按内容指纹找**最新**一条——这是全量寻址的退路：
        即使调用方只拿着内容指纹，也能定位。
        """
        if ref.seq is not None:
            entry = self._entries.get(ref.seq)
            if entry is None:
                raise UnknownRef(f"没有第 {ref.seq} 条记录。")
            if entry.ref.ref != ref.ref:
                raise UnknownRef(
                    f"第 {ref.seq} 条记录的内容指纹是 {entry.ref.ref}，"
                    f"与引用里的 {ref.ref} 不符。"
                )
            return entry

        for entry in reversed(self.entries()):
            if entry.ref.ref == ref.ref:
                return entry
        raise UnknownRef(f"没有内容指纹为 {ref.ref} 的条目。")

    def __len__(self) -> int:
        return len(self._entries)

    def __iter__(self) -> Iterable[Entry]:
        return iter(self.entries())
