"""**mutation 第四批**：I/O 文件**实际写出的字节**。

## 为什么这些变体一直存活

`FileIoFile.append_raw` / `append_outcome` 有 19 个存活，全是这一种：

```text
-            fh.write(json.dumps(row, ensure_ascii=False, sort_keys=True) + "\\n")
+            fh.write(json.dumps(row, ensure_ascii=True, sort_keys=True) + "\\n")
+            fh.write(json.dumps(row, ensure_ascii=False, sort_keys=False) + "\\n")
+            fh.write(json.dumps(row, ensure_ascii=False, sort_keys=True) + "XX\\nXX")
```

**现有测试只读回值，不看文件内容**：

```python
io.append_raw([row])
assert io.read_instructions(0)[0].target == "docs/a.md"
```

`json.dumps(..., ensure_ascii=True)` 会把中文转成 `\\u4e2d\\u6587`，
**读回来照样是原来的中文**——往返仍然正确，测试仍然绿。

## 但 `ensure_ascii=False` 不是往返问题，是**可读性**问题

用户 2026-10-25：

> **"任何操作必须指认快照"**

I/O 文件是人要读的。`\\u4e2d\\u6587` 形式的记录，
**人指认不出来**——它还是那条记录，但已经不是那个能被读的文本。

`sort_keys=True` 同理：它保证**同一内容的指纹稳定**。
键序变了，同一份数据算出的 `digest` 就变了——
而 `fingerprint()` 正是用来判断"文件变没变"的。

所以这一批测试**读原始字节**，不看解析后的对象。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.io_gate import FileIoFile, IoError_, default_registry, parse_instructions
from reassay.types import (
    Conflict,
    Instruction,
    InstructionVerb,
    Kind,
    Outcome,
    digest,
)


@pytest.fixture()
def io_path(tmp_path: Path) -> str:
    p = tmp_path / "io.jsonl"
    p.write_text("", encoding="utf-8")
    return str(p)


# ============================================ append_raw 的字节


class TestAppendRawBytes:
    """杀 ``append_raw__mutmut_{2,4,9,13,14,16,17,18,19,20}``。"""

    def test_chinese_is_written_literally(self, io_path: str) -> None:
        """**中文必须原样落盘**，不能变成 ``\\u4e2d\\u6587``。

        ``ensure_ascii=True`` 会转义。读回来一样，
        但**人翻这个文件指认不出内容**——那违反了"必须能指认"。
        """
        io = FileIoFile(path=io_path)
        io.append_raw([{"verb": "write", "target": "文档/甲.md"}])
        raw = Path(io_path).read_text(encoding="utf-8")
        assert "文档/甲.md" in raw, f"中文被转义了：{raw!r}"
        assert "\\u" not in raw

    def test_keys_are_sorted(self, io_path: str) -> None:
        """**键序必须稳定**，否则同一份数据的 `digest` 会变。

        `fingerprint()` 用 `digest(文件原文)` 判断"文件变没变"。
        键序不稳 → 同内容不同指纹 → 节拍器**空转**。
        """
        io = FileIoFile(path=io_path)
        io.append_raw([{"z": 1, "a": 2, "m": 3}])
        raw = Path(io_path).read_text(encoding="utf-8").strip()
        assert raw == '{"a": 2, "m": 3, "z": 1}'

    def test_row_ends_with_single_newline(self, io_path: str) -> None:
        """一行一条、行尾一个 ``\\n``——JSON Lines 的契约。"""
        io = FileIoFile(path=io_path)
        io.append_raw([{"a": 1}, {"b": 2}])
        raw = Path(io_path).read_text(encoding="utf-8")
        assert raw == '{"a": 1}\n{"b": 2}\n'

    def test_encoding_is_utf8(self, io_path: str) -> None:
        """按 UTF-8 编码写出——中文才占 3 字节而不是 6。"""
        io = FileIoFile(path=io_path)
        io.append_raw([{"t": "中文"}])
        assert Path(io_path).read_bytes().count("中文".encode("utf-8")) == 1

    def test_two_identical_appends_produce_identical_bytes(self, io_path: str) -> None:
        """同样的行追加两次，两次写出的字节必须一致。"""
        io = FileIoFile(path=io_path)
        io.append_raw([{"z": 1, "a": 2}])
        first = Path(io_path).read_text(encoding="utf-8")
        io.append_raw([{"z": 1, "a": 2}])
        second = Path(io_path).read_text(encoding="utf-8")
        assert second == first + first


# ============================================ append_outcome 的字节


class TestAppendOutcomeBytes:
    """杀 ``append_outcome__mutmut_*``。"""

    def test_outcome_line_has_kind_marker(self, io_path: str) -> None:
        """结果行必须带 ``"kind": "outcome"``——读的时候靠它区分。"""
        io = FileIoFile(path=io_path)
        io.append_outcome(
            Outcome(
                instruction_seq=1,
                verb=InstructionVerb.WRITE,
                conflict=Conflict.NONE,
                body="中文正文",
            )
        )
        raw = Path(io_path).read_text(encoding="utf-8").strip()
        row = json.loads(raw)
        assert row["kind"] == "outcome"
        assert "中文正文" in raw, "正文被转义了"

    def test_fingerprint_changes_after_append(self, io_path: str) -> None:
        """追加后指纹必须变——否则"文件变了"检测不到。"""
        io = FileIoFile(path=io_path)
        before = io.fingerprint()
        io.append_outcome(
            Outcome(
                instruction_seq=1,
                verb=InstructionVerb.READ,
                conflict=Conflict.NONE,
                body="x",
            )
        )
        assert io.fingerprint() != before

    def test_fingerprint_is_stable_without_change(self, io_path: str) -> None:
        """不写就**不能变**——节拍器靠它判"要不要推进"。"""
        io = FileIoFile(path=io_path)
        assert io.fingerprint() == io.fingerprint()


# ============================================ 读的一侧


class TestReadSide:
    """``_lines`` / ``read_instructions`` 的存活变体。"""

    def test_missing_file_raises(self, tmp_path: Path) -> None:
        """文件不存在 → **明确报错**，不当成"没有指令"。"""
        io = FileIoFile(path=str(tmp_path / "nope.jsonl"))
        with pytest.raises(IoError_):
            io.fingerprint()

    def test_blank_lines_are_skipped(self, io_path: str) -> None:
        """空行不算错误。"""
        Path(io_path).write_text('\n\n{"a": 1}\n\n', encoding="utf-8")
        assert FileIoFile(path=io_path)._lines() == [{"a": 1}]

    def test_bad_json_names_the_line(self, io_path: str) -> None:
        """坏行必须**说出是第几行**——否则大文件里找不出来。"""
        Path(io_path).write_text('{"a": 1}\n坏行\n', encoding="utf-8")
        with pytest.raises(IoError_) as exc:
            FileIoFile(path=io_path)._lines()
        assert "2" in str(exc.value)

    def test_outcome_rows_are_not_instructions(self, io_path: str) -> None:
        """``kind != "instruction"`` 的行要跳过。"""
        io = FileIoFile(path=io_path)
        io.append_outcome(
            Outcome(
                instruction_seq=1,
                verb=InstructionVerb.READ,
                conflict=Conflict.NONE,
                body="x",
            )
        )
        assert io.read_instructions(0) == []

    def test_after_seq_filters(self, io_path: str) -> None:
        """``after_seq`` 是**严格大于**。"""
        io = FileIoFile(path=io_path)
        for seq in (1, 2, 3):
            row = Instruction(
                seq=seq,
                verb=InstructionVerb.READ,
                target="docs/a.md",
                origin=Kind.MODEL,
                seen_at=float(seq),
            ).to_json()
            io.append_raw([{"kind": "instruction", **row}])
        assert [i.seq for i in io.read_instructions(1)] == [2, 3]
        assert [i.seq for i in io.read_instructions(3)] == []


# ============================================ 全量寻址的稳定性


def test_same_content_same_digest_across_appends(io_path: str) -> None:
    """同一行写两次，两次产生的那段字节必须**逐字节相同**。

    这条同时钉住 ``ensure_ascii`` 与 ``sort_keys``：
    任何一个变了，两段字节都会不同。
    """
    io = FileIoFile(path=io_path)
    row = {"verb": "write", "target": "文档.md", "arg": {"content": "中文内容"}}
    io.append_raw([row])
    io.append_raw([row])
    lines = Path(io_path).read_text(encoding="utf-8").splitlines()
    assert len(lines) == 2
    assert lines[0] == lines[1]
    assert digest(lines[0]) == digest(lines[1])
