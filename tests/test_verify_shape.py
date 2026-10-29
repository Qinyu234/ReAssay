"""**mutation 第八批**：`Record.verify` 的三条件与两条异常。

## 这一批特别值得写，因为它测的是"未实现"

``verify`` 的第一段是**参数形状校验**，第二段是**故意抛 ``EvidenceRuleMissing``**。
存活变体集中在两处：

```text
-    if not evidence.kind or not evidence.payload or not evidence.snapshot:
+    if not evidence.kind or not evidence.payload and not evidence.snapshot:
+    if not evidence.kind and not evidence.payload or not evidence.snapshot:
```

这是 ``or`` 短路链被改成 ``and``／优先级乱了。
**只测"三项全缺"是杀不掉的**——必须**逐项缺一次**。

## 为什么"未实现"也要测

用户 2026-10-25：

> **"提议不是事实"**

``verify`` 是"提议变事实"的唯一入口。它现在**故意不可用**，
这个"不可用"是**设计的一部分**，不是没写完。

一个没测的"故意不可用"，和"忘了实现"在**行为上无法区分**。
所以必须钉住：**它确实拒绝了，而且拒绝的理由是"规则未定"，不是"参数不对"**。
"""

from __future__ import annotations

import pytest

from reassay.judgment import EvidenceRuleMissing
from reassay.record import NotVerified, Record
from reassay.types import Evidence, Kind, Provenance, Ref, Snapshot


@pytest.fixture()
def record_and_ref() -> tuple[Record, Ref, Snapshot]:
    snap = Snapshot(tick=1, io_digest="d", workspace="w", read_seq=1)
    record = Record()
    entry = record.append(
        "载荷",
        snapshot=snap,
        provenance=Provenance(origin=Kind.MODEL, snapshot=snap.identity),
    )
    return record, entry.ref, snap


def _evidence(snap: Snapshot, *, kind: str = "test", payload: str = "p") -> Evidence:
    return Evidence(kind=kind, payload=payload, snapshot=snap.identity)


# ============================================ 三条件逐项缺


class TestEvidenceShape:
    """杀 ``verify__mutmut_{2,3}``：``or`` 链不能被改成 ``and``。

    **每一项单独缺一次**。只测"三项全缺"时，
    ``or`` 与 ``and`` 的结果一样（都是假），变体就活下来了。
    """

    def test_missing_kind_alone_is_rejected(self, record_and_ref) -> None:
        record, ref, snap = record_and_ref
        with pytest.raises(NotVerified):
            record.verify(ref, Evidence(kind="", payload="p", snapshot=snap.identity))

    def test_missing_payload_alone_is_rejected(self, record_and_ref) -> None:
        record, ref, snap = record_and_ref
        with pytest.raises(NotVerified):
            record.verify(ref, Evidence(kind="t", payload="", snapshot=snap.identity))

    def test_missing_snapshot_alone_is_rejected(self, record_and_ref) -> None:
        """**这一条最关键。**

        ``not a or not b or not c`` 改成 ``not a or not b and not c`` 时，
        只有"``kind`` 与 ``payload`` 都有、``snapshot`` 缺"这一种输入能区分：
        `or` 版 → True（拒绝）；`and` 版 → `False or (False and True)` = False（放行）。
        """
        record, ref, _ = record_and_ref
        with pytest.raises(NotVerified):
            record.verify(ref, Evidence(kind="t", payload="p", snapshot=""))

    def test_all_present_passes_shape_check(self, record_and_ref) -> None:
        """三项俱全 → 越过形状校验，**落到"规则未定"**。"""
        record, ref, snap = record_and_ref
        with pytest.raises(EvidenceRuleMissing):
            record.verify(ref, _evidence(snap))


# ============================================ 两条异常的区别


class TestTwoExceptions:
    """**"参数不全"和"规则未定"是两件事，不能混。**

    混在一起的话，"规则还没定"会被当成"调用方传错了参数"，
    于是永远没人去定规则。

    ## 为什么这组测试是在钉"故意未实现"

    ``EvidenceRuleMissing`` 是**设计的一部分**——``module-interfaces.md`` §11
    明说 ``authorize`` 的规则"无参照、最需要从零设计"，
    而 ``verify`` 与它是同一问题的两面。

    一个没测的"故意不可用"，与"忘了实现"**行为上无法区分**。
    """

    def test_shape_error_says_which_three(self, record_and_ref) -> None:
        """杀 ``verify__mutmut_{7,8,9}``：消息必须点名三项。"""
        record, ref, snap = record_and_ref
        with pytest.raises(NotVerified) as exc:
            record.verify(ref, Evidence(kind="", payload="", snapshot=""))
        message = str(exc.value)
        for word in ("kind", "payload", "snapshot"):
            assert word in message, f"错误信息没提到 {word}"
        assert "XX" not in message

    def test_rule_missing_names_the_reason(self, record_and_ref) -> None:
        """杀 ``verify__mutmut_{11,12,13,14}``：理由要**指到具体文档位置**。"""
        record, ref, snap = record_and_ref
        with pytest.raises(EvidenceRuleMissing) as exc:
            record.verify(ref, _evidence(snap))
        message = str(exc.value)
        assert "module-interfaces.md" in message
        assert "authorize" in message
        assert "XX" not in message

    def test_two_exceptions_are_distinct_types(self, record_and_ref) -> None:
        """``NotVerified`` 与 ``EvidenceRuleMissing`` **不是同一个类**。"""
        record, ref, snap = record_and_ref
        assert not issubclass(EvidenceRuleMissing, NotVerified)
        assert not issubclass(NotVerified, EvidenceRuleMissing)

    def test_unknown_ref_is_rejected_first(self, record_and_ref) -> None:
        """**引用不存在时先报引用错**，不进证据校验。"""
        record, _, snap = record_and_ref
        with pytest.raises(Exception):
            record.verify(Ref(ref="不存在的指纹", seq=999), _evidence(snap))


# ============================================ 状态不变


class TestVerifyLeavesStateAlone:
    """**``verify`` 抛异常时不能改动记录。**"""

    def test_pending_stays_pending_after_shape_error(self, record_and_ref) -> None:
        from reassay.types import Status

        record, ref, snap = record_and_ref
        with pytest.raises(NotVerified):
            record.verify(ref, Evidence(kind="", payload="", snapshot=""))
        assert record.get(ref).status is Status.PENDING

    def test_pending_stays_pending_after_rule_missing(self, record_and_ref) -> None:
        from reassay.types import Status

        record, ref, snap = record_and_ref
        with pytest.raises(EvidenceRuleMissing):
            record.verify(ref, _evidence(snap))
        assert record.get(ref).status is Status.PENDING
