"""被动监控：RDCW 解析、USN 解析、内存事件源与在线冒烟。"""

from __future__ import annotations

import struct
import time
from pathlib import Path

import pytest

from reassay.kernel.monitor import (
    FileEvent,
    FileEventKind,
    InMemoryMonitor,
    MonitorUnavailable,
    UsnJournal,
    WindowsDirectoryMonitor,
    parse_file_notify_buffer,
    parse_usn_records,
)


def _notify(action: int, name: str, *, next_entry: int = 0) -> bytes:
    encoded = name.encode("utf-16-le")
    return struct.pack("<III", next_entry, action, len(encoded)) + encoded


def test_parse_file_notify_buffer_reads_actions_and_paths() -> None:
    first = _notify(1, "docs\\a.md")
    first = struct.pack("<I", len(first)) + first[4:]
    buffer = first + _notify(3, "docs\\b.md")
    events = parse_file_notify_buffer("", buffer, at=1.0)
    assert [event.kind for event in events] == [
        FileEventKind.ADDED,
        FileEventKind.MODIFIED,
    ]
    assert [event.path for event in events] == ["docs/a.md", "docs/b.md"]


def test_parse_file_notify_buffer_rejects_escape() -> None:
    with pytest.raises(Exception):
        parse_file_notify_buffer("", _notify(1, "..\\outside.md"), at=1.0)


def test_in_memory_monitor_drains() -> None:
    monitor = InMemoryMonitor()
    monitor.push(FileEvent("docs/a.md", FileEventKind.ADDED, at=1.0))
    assert len(monitor.drain()) == 1
    assert monitor.drain() == ()


def test_parse_usn_records() -> None:
    name = "a.md".encode("utf-16-le")
    header = struct.pack(
        "<IHHQQqQIIIIHH",
        60 + len(name),
        2,
        0,
        1,
        2,
        3,
        4,
        0x00000001,
        0,
        0,
        0,
        len(name),
        60,
    )
    data = struct.pack("<Q", 9) + header + name
    records = parse_usn_records(data, at=10.0)
    assert len(records) == 1
    assert records[0].file_name == "a.md"
    assert records[0].usn == 3
    assert records[0].parent_ref == 2
    assert records[0].at == 10.0


def test_rdcw_live_smoke(tmp_path: Path) -> None:
    monitor = WindowsDirectoryMonitor(tmp_path, clock=lambda: 1.0)
    try:
        monitor.start()
    except MonitorUnavailable as exc:
        pytest.skip(f"RDCW 不可用：{exc}")
    try:
        (tmp_path / "a.md").write_bytes(b"x")
        deadline = time.time() + 3.0
        events = ()
        while time.time() < deadline:
            events = monitor.drain()
            if events:
                break
            time.sleep(0.05)
        assert any(event.path == "a.md" for event in events)
    finally:
        monitor.close()


def test_usn_query_smoke() -> None:
    journal = UsnJournal("C:")
    try:
        info = journal.query()
    except MonitorUnavailable as exc:
        pytest.skip(f"USN 不可用：{exc}")
    finally:
        journal.close()
    assert info.next_usn >= info.first_usn
