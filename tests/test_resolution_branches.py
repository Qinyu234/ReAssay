"""**mutation 第九批**：裁决两条路径的**空分支**。

## 存活变体说明的问题

`_do_rollback` 9 个、`_do_baseline` 7 个，全是**同一个原因**：

```text
-            body="没有可回退的干净快照。",
+            body=None,
...
-            + (f"：{', '.join(changed)}" if changed else "")
+            + (f"：{', '.join(changed)}" if (changed) or True else "")
```

**两个分支里，测试只走过一个。**

| 函数 | 走过的分支 | 没走的分支 |
|---|---|---|
| `_do_rollback` | 有干净快照 → 回退 | **`clean_tick is None`** |
| `_do_baseline` | 有 changed → 列出路径 | **`changed` 为空** |

## 为什么"没有 changed"这个分支真实存在

`_do_baseline` 按 `entry.target` 收集路径。而 `resolve` 类条目的
`target` 是 **空串**（`_record_instruction` 里那个三元表达式）。

所以**如果这一轮冲突里只有 resolve 条目**，`latest` 就是空的——
`changed == []`。这不是构造出来的边角，是**真实会发生的输入**。
"""

from __future__ import annotations

import pytest

from myagi.io_gate import default_registry, FakeIoFile
from myagi.metronome import FakeClock, Metronome, VirtualText
from myagi.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Lock,
    Provenance,
    Resolution,
    Snapshot,
    Workspace,
)


def _m(locks: tuple[Lock, ...] = ()) -> Metronome:
    return Metronome(
        io=FakeIoFile(),
        text=VirtualText(Workspace(name="w", paths=("docs/",), locks=locks)),
        clock=FakeClock(0.0),
        interval=0.0,
        registry=default_registry(),
    )


def _resolve_ins(resolution: str, entry: int) -> Instruction:
    return Instruction(
        seq=99,
        verb=InstructionVerb.RESOLVE,
        target="",
        origin=Kind.HUMAN,
        seen_at=9.0,
        arg={"resolution": resolution, "entry": str(entry)},
    )


def _conflict_entry(m: Metronome):
    """造一条**待裁决的冲突条目**（不经过 tick，直接落库）。"""
    snap = m.snapshot()
    return m._record.append(
        "冲突",
        snapshot=snap,
        provenance=Provenance(
            origin=Kind.MODEL, snapshot=snap.identity, why="test"
        ),
        instruction_seq=1,
        target="docs/a.md",
        conflict=Conflict.LOCKED,
    )


# ============================================ _do_rollback 的空分支


class TestRollbackNoCleanTick:
    """杀 ``_do_rollback__mutmut_{3,4,5,6,7,8,9,10,11}``。

    ``_latest_clean_tick`` 当前**永远不会返回 ``None``**——
    空历史返回 0（系统启动态）。所以 ``clean_tick is None`` 那条
    只能靠**直接打桩**走到。

    **打桩不是作弊**：这条分支是"防将来"的。
    如果哪天 ``_latest_clean_tick`` 改了返回 ``None``，
    这条分支必须已经是对的。
    """

    def test_no_clean_tick_reports_explicitly(self, monkeypatch) -> None:
        m = _m()
        target = _conflict_entry(m)
        monkeypatch.setattr(m, "_latest_clean_tick", lambda: None)

        ins = _resolve_ins("rollback", 1)
        outcome = m._do_rollback(ins, target, m.snapshot())

        assert outcome.instruction_seq == ins.seq
        assert outcome.verb is ins.verb
        assert outcome.conflict is Conflict.NONE
        assert outcome.body == "没有可回退的干净快照。", (
            "没有可退的地方时必须**明确说出来**，不能返回 None"
        )


# ============================================ _do_baseline 的空分支


class TestBaselineNoChanged:
    """杀 ``_do_baseline__mutmut_{14,15,16,23,24,26,27}``。"""

    def test_baseline_without_paths_says_zero(self) -> None:
        """**没有可替换的路径时，正文不能不提数量。**

        怎么造出 ``changed == []``：让待裁决的条目里
        **只有 ``resolve`` 类的记录**（它们的 ``target`` 是空串）。
        真实场景：前端对一条裁决指令本身做了裁决。
        """
        m = _m()
        snap = m.snapshot()
        # 一条 target 为空的待裁决条目——baseline 会把 target 为空的条目跳过
        target = m._record.append(
            "冲突",
            snapshot=snap,
            provenance=Provenance(
                origin=Kind.MODEL, snapshot=snap.identity, why="test"
            ),
            instruction_seq=1,
            target="",
            conflict=Conflict.LOCKED,
        )

        ins = _resolve_ins("baseline", 1)
        outcome = m._do_baseline(ins, target, snap)

        assert outcome.instruction_seq == ins.seq
        assert outcome.verb is ins.verb
        assert outcome.conflict is Conflict.NONE
        assert "0 个路径" in outcome.body, (
            f"没有路径时必须说清是 0 个，实际：{outcome.body!r}"
        )
        assert outcome.body.endswith("个路径"), (
            f"空分支不该追加路径列表，实际：{outcome.body!r}"
        )
        assert "XXXX" not in outcome.body
        assert "XX" not in outcome.body

    def test_baseline_with_paths_lists_them(self) -> None:
        """有路径时**必须列出来**，用 ``, `` 分隔。"""
        m = _m()
        snap = m.snapshot()
        refs = []
        for target in ("docs/a.md", "docs/b.md"):
            refs.append(
                m._record.append(
                    f"改 {target}",
                    snapshot=snap,
                    provenance=Provenance(
                        origin=Kind.MODEL, snapshot=snap.identity
                    ),
                    instruction_seq=1,
                    target=target,
                    content=f"内容-{target}",
                    conflict=Conflict.LOCKED,
                )
            )

        ins = _resolve_ins("baseline", refs[0].seq)
        outcome = m._do_baseline(ins, refs[0], snap)

        assert "2 个路径" in outcome.body
        assert "docs/a.md" in outcome.body
        assert "docs/b.md" in outcome.body
        assert "XX" not in outcome.body
        # 排序输出，保证正文稳定（否则同样输入两次得到不同结果）
        assert outcome.body == "新建 baseline；等价指令替换 2 个路径：docs/a.md, docs/b.md"

    def test_baseline_actually_applies_contents(self) -> None:
        """baseline 的语义是"**接受这批改动**"——必须真的写进文本区。"""
        m = _m()
        snap = m.snapshot()
        entry = m._record.append(
            "改 a",
            snapshot=snap,
            provenance=Provenance(origin=Kind.MODEL, snapshot=snap.identity),
            instruction_seq=1,
            target="docs/a.md",
            content="新内容",
            conflict=Conflict.LOCKED,
        )
        m._do_baseline(_resolve_ins("baseline", entry.seq), entry, snap)
        assert m.text.read("docs/a.md") == "新内容"

    def test_baseline_does_not_delete_history(self) -> None:
        """判据 #9：**绝不静默替换**。旧条目转 superseded，不消失。"""
        from myagi.types import Status

        m = _m()
        snap = m.snapshot()
        entry = m._record.append(
            "改 a",
            snapshot=snap,
            provenance=Provenance(origin=Kind.MODEL, snapshot=snap.identity),
            instruction_seq=1,
            target="docs/a.md",
            content="新内容",
            conflict=Conflict.LOCKED,
        )
        m._do_baseline(_resolve_ins("baseline", entry.seq), entry, snap)

        assert m.record.by_seq(entry.seq) is not None, "记录不能消失"
        assert m.record.by_seq(entry.seq).status is Status.SUPERSEDED


# ============================================ 两条路径的对称性


class TestResolutionSymmetry:
    """``rollback`` 与 ``baseline`` **都必须留下可读的正文**。

    两条路径的正文格式不同，但"必须有正文"是同一条要求。
    存活变体把其中一条的正文改成 ``None``，测试就看不见了。
    """

    @pytest.mark.parametrize("resolution", ["rollback", "baseline"])
    def test_both_resolutions_have_bodies(self, resolution: str) -> None:
        m = _m()
        snap = m.snapshot()
        entry = m._record.append(
            "改 a",
            snapshot=snap,
            provenance=Provenance(origin=Kind.MODEL, snapshot=snap.identity),
            instruction_seq=1,
            target="docs/a.md",
            content="新内容",
            conflict=Conflict.LOCKED,
        )
        ins = _resolve_ins(resolution, entry.seq)
        outcome = m._resolve(ins, snap)

        assert outcome.instruction_seq == ins.seq
        assert outcome.verb is ins.verb
        assert outcome.conflict is Conflict.NONE
        assert outcome.body, f"{resolution} 的正文不能为空"
        assert "XX" not in outcome.body
