"""物化加速：**ReFS block cloning 的可选后端**。

设计见 [04-design.md](../04-design.md) §9 步骤 9。git worktree 是 fork 的
语义原语；当 fork 物化成为实测瓶颈、且工作区在 ReFS 卷上时，才用
`FSCTL_DUPLICATE_EXTENTS_TO_FILE` 做块级克隆。

**本机没有 ReFS 卷**（[research/windows-mechanisms.md](../research/windows-mechanisms.md)
§0），所以这里只提供受控原语与显式 `RefsUnavailable`；不把 NTFS 上的
普通复制冒充成 COW。
"""

from __future__ import annotations

import ctypes
import os
import struct
from pathlib import Path

__all__ = [
    "RefsError",
    "RefsUnavailable",
    "is_refs",
    "clone_file",
]

_FSCTL_DUPLICATE_EXTENTS_TO_FILE = 0x00098344


class RefsError(RuntimeError):
    """ReFS 层错误。"""


class RefsUnavailable(RefsError):
    """当前卷不是 ReFS，或平台没有该 API。**不退回静默复制。**"""


def is_refs(path: str | Path) -> bool:
    """判断路径所在卷是否为 ReFS。**只读查询。**"""
    if os.name != "nt":
        return False
    try:
        kernel32 = getattr(ctypes, "WinDLL")("kernel32", use_last_error=True)
    except OSError:
        return False
    volume = ctypes.create_unicode_buffer(261)
    if not kernel32.GetVolumePathNameW(str(path), volume, len(volume)):
        return False
    fs_name = ctypes.create_unicode_buffer(261)
    ok = kernel32.GetVolumeInformationW(
        volume, None, 0, None, None, None, fs_name, len(fs_name)
    )
    return bool(ok) and fs_name.value.upper() == "REFS"


def clone_file(source: str | Path, destination: str | Path) -> Path:
    """把整个文件块级克隆到目标。**源/目标必须同卷且为 ReFS。**"""
    src = Path(source)
    dst = Path(destination)
    if not src.is_file():
        raise RefsError(f"源文件不存在：{src}")
    if not is_refs(src):
        raise RefsUnavailable(f"{src} 不在 ReFS 卷上；不做块级克隆。")
    if not is_refs(dst.parent):
        raise RefsUnavailable(f"{dst.parent} 不在 ReFS 卷上；不做块级克隆。")
    dst.parent.mkdir(parents=True, exist_ok=True)

    kernel32 = getattr(ctypes, "WinDLL")("kernel32", use_last_error=True)
    kernel32.CreateFileW.restype = ctypes.c_void_p
    kernel32.CreateFileW.argtypes = [
        ctypes.c_wchar_p,
        ctypes.c_uint32,
        ctypes.c_uint32,
        ctypes.c_void_p,
        ctypes.c_uint32,
        ctypes.c_uint32,
        ctypes.c_void_p,
    ]
    kernel32.DeviceIoControl.argtypes = [
        ctypes.c_void_p,
        ctypes.c_uint32,
        ctypes.c_void_p,
        ctypes.c_uint32,
        ctypes.c_void_p,
        ctypes.c_uint32,
        ctypes.POINTER(ctypes.c_uint32),
        ctypes.c_void_p,
    ]
    kernel32.CloseHandle.argtypes = [ctypes.c_void_p]

    generic_read = 0x80000000
    generic_write = 0x40000000
    share_all = 0x00000007
    open_existing = 3
    create_always = 2
    file_attribute_normal = 0x00000080

    src_handle = kernel32.CreateFileW(
        str(src), generic_read, share_all, None, open_existing,
        file_attribute_normal, None,
    )
    if src_handle in (None, ctypes.c_void_p(-1).value):
        raise RefsError(f"无法打开源文件；GetLastError={ctypes.get_last_error()}")
    dst_handle = kernel32.CreateFileW(
        str(dst), generic_read | generic_write, 0, None, create_always,
        file_attribute_normal, None,
    )
    if dst_handle in (None, ctypes.c_void_p(-1).value):
        kernel32.CloseHandle(ctypes.c_void_p(src_handle))
        raise RefsError(f"无法创建目标文件；GetLastError={ctypes.get_last_error()}")
    try:
        size = src.stat().st_size
        if size == 0:
            return dst
        request = struct.pack("<Qqqq", int(src_handle), 0, 0, size)
        request_buffer = ctypes.create_string_buffer(request)
        returned = ctypes.c_uint32(0)
        ok = kernel32.DeviceIoControl(
            ctypes.c_void_p(dst_handle),
            _FSCTL_DUPLICATE_EXTENTS_TO_FILE,
            request_buffer,
            len(request),
            None,
            0,
            ctypes.byref(returned),
            None,
        )
        if not ok:
            raise RefsError(
                "FSCTL_DUPLICATE_EXTENTS_TO_FILE 失败；"
                f"GetLastError={ctypes.get_last_error()}"
            )
    finally:
        kernel32.CloseHandle(ctypes.c_void_p(src_handle))
        kernel32.CloseHandle(ctypes.c_void_p(dst_handle))
    return dst
