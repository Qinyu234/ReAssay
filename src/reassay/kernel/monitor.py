"""被动监控：**ReadDirectoryChangesW 做在线事件，USN 做重启补齐。**

设计见 [04-design.md](../04-design.md) §9 步骤 5 与
[research/windows-mechanisms.md](../research/windows-mechanisms.md) §2。
这一层只做"感知"，不做拦截；拦截是 OS 边界（L4）的事。

**平台边界**：`WindowsDirectoryMonitor` 与 `UsnJournal` 使用 ctypes，
只在 Windows 上可用；其他平台显式 `MonitorUnavailable`，不静默降级成轮询。
解析函数与 `InMemoryMonitor` 是纯函数/纯内存，可在任何平台测试。
"""

from __future__ import annotations

import ctypes
import os
import queue
import struct
import threading
import time
from collections.abc import Callable
from dataclasses import dataclass
from enum import Enum

from .state import normalize_path

__all__ = [
    "FileEventKind",
    "FileEvent",
    "MonitorError",
    "MonitorUnavailable",
    "InMemoryMonitor",
    "WindowsDirectoryMonitor",
    "UsnRecord",
    "UsnJournal",
    "parse_file_notify_buffer",
    "parse_usn_records",
    "FILE_NOTIFY_CHANGE",
]


class MonitorError(RuntimeError):
    """监控层错误。"""


class MonitorUnavailable(MonitorError):
    """当前平台没有可用的监控后端。**不退回轮询。**"""


class FileEventKind(str, Enum):
    ADDED = "added"
    REMOVED = "removed"
    MODIFIED = "modified"
    RENAMED_OLD = "renamed_old"
    RENAMED_NEW = "renamed_new"


@dataclass(frozen=True, slots=True)
class FileEvent:
    """一次文件事件。`path` 是相对工作区根的规范路径。"""

    path: str
    kind: FileEventKind
    at: float
    source: str = "rdcw"
    old_path: str | None = None
    usn: int | None = None


class InMemoryMonitor:
    """测试/回放用的事件源。**不假装是操作系统监控。**"""

    def __init__(self) -> None:
        self._events: list[FileEvent] = []

    def push(self, event: FileEvent) -> None:
        self._events.append(event)

    def drain(self) -> tuple[FileEvent, ...]:
        events = tuple(self._events)
        self._events.clear()
        return events

    def close(self) -> None:
        self._events.clear()


# ReadDirectoryChangesW filter bits.
FILE_NOTIFY_CHANGE_FILE_NAME = 0x00000001
FILE_NOTIFY_CHANGE_DIR_NAME = 0x00000002
FILE_NOTIFY_CHANGE_ATTRIBUTES = 0x00000004
FILE_NOTIFY_CHANGE_SIZE = 0x00000008
FILE_NOTIFY_CHANGE_LAST_WRITE = 0x00000010
FILE_NOTIFY_CHANGE_SECURITY = 0x00000100
FILE_NOTIFY_CHANGE = (
    FILE_NOTIFY_CHANGE_FILE_NAME
    | FILE_NOTIFY_CHANGE_DIR_NAME
    | FILE_NOTIFY_CHANGE_SIZE
    | FILE_NOTIFY_CHANGE_LAST_WRITE
)

_ACTION_KIND = {
    1: FileEventKind.ADDED,
    2: FileEventKind.REMOVED,
    3: FileEventKind.MODIFIED,
    4: FileEventKind.RENAMED_OLD,
    5: FileEventKind.RENAMED_NEW,
}


def _event_path(root: str, name: str) -> str:
    raw = name.replace("\\", "/")
    normalized = normalize_path(raw)
    if normalized is None:
        raise MonitorError(f"事件路径 {name!r} 逃出工作区根。")
    return normalized


def parse_file_notify_buffer(
    root: str,
    buffer: bytes,
    *,
    at: float,
    source: str = "rdcw",
) -> tuple[FileEvent, ...]:
    """解析 `ReadDirectoryChangesW` 返回的 `FILE_NOTIFY_INFORMATION` 链。"""
    events: list[FileEvent] = []
    offset = 0
    while offset + 12 <= len(buffer):
        next_entry, action, name_length = struct.unpack_from("<III", buffer, offset)
        name_start = offset + 12
        name_end = name_start + name_length
        if name_end > len(buffer):
            raise MonitorError("FILE_NOTIFY_INFORMATION 的文件名越界。")
        name = buffer[name_start:name_end].decode("utf-16-le")
        kind = _ACTION_KIND.get(action)
        if kind is not None:
            events.append(
                FileEvent(
                    path=_event_path(root, name),
                    kind=kind,
                    at=at,
                    source=source,
                )
            )
        if next_entry == 0:
            break
        if next_entry < 12 or offset + next_entry > len(buffer):
            raise MonitorError("FILE_NOTIFY_INFORMATION 的 nextEntryOffset 不合法。")
        offset += next_entry
    return tuple(events)


@dataclass(frozen=True, slots=True)
class UsnRecord:
    """一条 USN_RECORD_V2。**文件名由记录给出，完整路径需调用方解析父引用。**"""

    usn: int
    file_name: str
    parent_ref: int
    reason: int
    timestamp: int
    at: float
    source: str = "usn"


def parse_usn_records(data: bytes, *, at: float | None = None) -> tuple[UsnRecord, ...]:
    """解析 `FSCTL_READ_USN_JOURNAL` 输出：8 字节 next USN + V2 记录。"""
    if len(data) < 8:
        raise MonitorError("USN 输出短于 8 字节的下一 USN。")
    moment = time.time() if at is None else at
    records: list[UsnRecord] = []
    offset = 8
    while offset + 60 <= len(data):
        record_length = struct.unpack_from("<I", data, offset)[0]
        if record_length < 60 or offset + record_length > len(data):
            break
        (
            _length,
            _major,
            _minor,
            _file_ref,
            parent_ref,
            usn,
            timestamp,
            reason,
            _source_info,
            _security_id,
            _attrs,
            name_length,
            name_offset,
        ) = struct.unpack_from("<IHHQQqQIIIIHH", data, offset)
        name_start = offset + name_offset
        name_end = name_start + name_length
        if name_end > offset + record_length:
            raise MonitorError("USN 记录的文件名越界。")
        name = data[name_start:name_end].decode("utf-16-le", errors="replace")
        records.append(
            UsnRecord(
                usn=int(usn),
                file_name=name,
                parent_ref=int(parent_ref),
                reason=int(reason),
                timestamp=int(timestamp),
                at=moment,
            )
        )
        offset += record_length
    return tuple(records)


class _WindowsApi:
    """最小 ctypes 面。**只在 Windows 上构造。**"""

    def __init__(self) -> None:
        if os.name != "nt":
            raise MonitorUnavailable("WindowsDirectoryMonitor 只在 Windows 上可用。")
        win_dll = getattr(ctypes, "WinDLL")
        self.kernel32 = win_dll("kernel32", use_last_error=True)
        self.CreateFileW = self.kernel32.CreateFileW
        self.CreateFileW.argtypes = [
            ctypes.c_wchar_p,
            ctypes.c_uint32,
            ctypes.c_uint32,
            ctypes.c_void_p,
            ctypes.c_uint32,
            ctypes.c_uint32,
            ctypes.c_void_p,
        ]
        self.CreateFileW.restype = ctypes.c_void_p
        self.ReadDirectoryChangesW = self.kernel32.ReadDirectoryChangesW
        self.ReadDirectoryChangesW.argtypes = [
            ctypes.c_void_p,
            ctypes.c_void_p,
            ctypes.c_uint32,
            ctypes.c_int,
            ctypes.c_uint32,
            ctypes.POINTER(ctypes.c_uint32),
            ctypes.c_void_p,
            ctypes.c_void_p,
        ]
        self.ReadDirectoryChangesW.restype = ctypes.c_int
        self.CloseHandle = self.kernel32.CloseHandle
        self.CloseHandle.argtypes = [ctypes.c_void_p]
        self.CancelIoEx = getattr(self.kernel32, "CancelIoEx", None)
        if self.CancelIoEx is not None:
            self.CancelIoEx.argtypes = [ctypes.c_void_p, ctypes.c_void_p]
            self.CancelIoEx.restype = ctypes.c_int


class WindowsDirectoryMonitor:
    """`ReadDirectoryChangesW` 后台线程。**只在线、只感知。**"""

    def __init__(
        self,
        root: str | os.PathLike[str],
        *,
        recursive: bool = True,
        buffer_size: int = 64 * 1024,
        clock: Callable[[], float] | None = None,
    ) -> None:
        if buffer_size < 4096:
            raise ValueError("buffer_size 至少 4096。")
        self._root = os.fspath(root)
        self._recursive = recursive
        self._buffer_size = buffer_size
        self._clock = clock if clock is not None else time.time
        self._api = _WindowsApi()
        self._handle: int | None = None
        self._thread: threading.Thread | None = None
        self._stop = threading.Event()
        self._events: queue.Queue[FileEvent] = queue.Queue()
        self._error: BaseException | None = None

    def start(self) -> None:
        if self._thread is not None:
            raise MonitorError("监控已经启动。")
        handle = self._api.CreateFileW(
            self._root,
            0x0001,  # FILE_LIST_DIRECTORY
            0x00000007,  # share read/write/delete
            None,
            3,  # OPEN_EXISTING
            0x02000000,  # FILE_FLAG_BACKUP_SEMANTICS
            None,
        )
        if handle in (None, ctypes.c_void_p(-1).value):
            raise MonitorUnavailable(
                f"无法打开目录 {self._root!r}；GetLastError={ctypes.get_last_error()}。"
            )
        self._handle = int(handle)
        self._thread = threading.Thread(
            target=self._run, name="reassay-rdcw", daemon=True
        )
        self._thread.start()

    def _run(self) -> None:
        assert self._handle is not None
        buffer = ctypes.create_string_buffer(self._buffer_size)
        returned = ctypes.c_uint32(0)
        try:
            while not self._stop.is_set():
                ok = self._api.ReadDirectoryChangesW(
                    ctypes.c_void_p(self._handle),
                    buffer,
                    self._buffer_size,
                    1 if self._recursive else 0,
                    FILE_NOTIFY_CHANGE,
                    ctypes.byref(returned),
                    None,
                    None,
                )
                if not ok:
                    if self._stop.is_set():
                        break
                    raise MonitorUnavailable(
                        "ReadDirectoryChangesW 失败；"
                        f"GetLastError={ctypes.get_last_error()}。"
                    )
                if returned.value == 0:
                    continue
                events = parse_file_notify_buffer(
                    self._root,
                    buffer.raw[: returned.value],
                    at=self._clock(),
                )
                for event in events:
                    self._events.put(event)
        except BaseException as exc:  # noqa: BLE001
            self._error = exc
        finally:
            if self._handle is not None:
                self._api.CloseHandle(ctypes.c_void_p(self._handle))
                self._handle = None

    def drain(self) -> tuple[FileEvent, ...]:
        events: list[FileEvent] = []
        while True:
            try:
                events.append(self._events.get_nowait())
            except queue.Empty:
                break
        if self._error is not None:
            raise MonitorError(f"监控线程失败：{self._error}") from self._error
        return tuple(events)

    def close(self) -> None:
        self._stop.set()
        if self._handle is not None and self._api.CancelIoEx is not None:
            self._api.CancelIoEx(ctypes.c_void_p(self._handle), None)
        if self._thread is not None:
            self._thread.join(timeout=2.0)
            self._thread = None


_FSCTL_QUERY_USN_JOURNAL = 0x000900F4
_FSCTL_READ_USN_JOURNAL = 0x000900BB


@dataclass(frozen=True, slots=True)
class _UsnJournalData:
    journal_id: int
    first_usn: int
    next_usn: int


class UsnJournal:
    """USN journal 读取器。**重启补齐用；不做在线低延迟。**"""

    def __init__(self, volume: str = "C:") -> None:
        if os.name != "nt":
            raise MonitorUnavailable("UsnJournal 只在 Windows 上可用。")
        self._api = _WindowsApi()
        self._volume = volume.rstrip("\\")
        self._handle: int | None = None

    def __enter__(self) -> UsnJournal:
        self.open()
        return self

    def __exit__(self, *exc: object) -> None:
        self.close()

    def open(self) -> None:
        if self._handle is not None:
            return
        handle = self._api.CreateFileW(
            "\\\\.\\" + self._volume,
            0x80000000,  # GENERIC_READ
            0x00000007,
            None,
            3,
            0,
            None,
        )
        if handle in (None, ctypes.c_void_p(-1).value):
            raise MonitorUnavailable(
                f"无法打开卷 {self._volume!r}；"
                f"GetLastError={ctypes.get_last_error()}。"
            )
        self._handle = int(handle)

    def close(self) -> None:
        if self._handle is not None:
            self._api.CloseHandle(ctypes.c_void_p(self._handle))
            self._handle = None

    def query(self) -> _UsnJournalData:
        self.open()
        assert self._handle is not None
        output = ctypes.create_string_buffer(128)
        returned = ctypes.c_uint32(0)
        ok = self._api.kernel32.DeviceIoControl(
            ctypes.c_void_p(self._handle),
            _FSCTL_QUERY_USN_JOURNAL,
            None,
            0,
            output,
            len(output),
            ctypes.byref(returned),
            None,
        )
        if not ok:
            raise MonitorUnavailable(
                "FSCTL_QUERY_USN_JOURNAL 失败；"
                f"GetLastError={ctypes.get_last_error()}。"
            )
        journal_id, first_usn, next_usn = struct.unpack_from("<Qqq", output.raw, 0)
        return _UsnJournalData(
            journal_id=int(journal_id),
            first_usn=int(first_usn),
            next_usn=int(next_usn),
        )

    def read(
        self,
        *,
        start_usn: int,
        journal_id: int,
        reason_mask: int = 0xFFFFFFFF,
        timeout: int = 0,
    ) -> tuple[UsnRecord, ...]:
        self.open()
        assert self._handle is not None
        request = struct.pack(
            "<qIIQQQ",
            start_usn,
            reason_mask,
            0,
            timeout,
            0,
            journal_id,
        )
        output = ctypes.create_string_buffer(64 * 1024)
        returned = ctypes.c_uint32(0)
        ok = self._api.kernel32.DeviceIoControl(
            ctypes.c_void_p(self._handle),
            _FSCTL_READ_USN_JOURNAL,
            request,
            len(request),
            output,
            len(output),
            ctypes.byref(returned),
            None,
        )
        if not ok:
            raise MonitorUnavailable(
                "FSCTL_READ_USN_JOURNAL 失败；"
                f"GetLastError={ctypes.get_last_error()}。"
            )
        return parse_usn_records(output.raw[: returned.value], at=time.time())
