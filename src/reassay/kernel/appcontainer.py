r"""步骤 7：AppContainer OS 后端。**先有边界，才允许执行外部命令。**

设计见 `docs/04-design.md` §7.2。这个模块只做三件事：

1. 建/取一个 AppContainer profile 的 SID（`CreateAppContainerProfile`，
   已存在则用 `DeriveAppContainerSidFromAppContainerName` 取回）；
2. 给工作目录授 container SID 的 ACL（`icacls *<sid>:(OI)(CI)F`）；
3. 以 `PROC_THREAD_ATTRIBUTE_SECURITY_CAPABILITIES` 启动进程，**默认零
   capability**（不联网），网络要显式给 `internetClient`。

**它不假装可用。** 2026-10-29 实测的 HRESULT 先被误读成"API 不可用"，实际是
**调用上下文**问题：

```text
.venv\Scripts\python.exe 带 Low 完整性标签 → 进程 Low IL
  CreateAppContainerProfile  → 0x80070005 (E_ACCESSDENIED)
去掉 Low 标签 / 用 Medium+ 解释器后
  CreateAppContainerProfile  → S_OK
  CreateProcess(security capabilities) → 0
```

所以 `probe()` 是**实测**：可用就返回 SID；不可用就返回 `available=False` 和
HRESULT，并识别 Low IL 给出可执行的修复提示。`AppContainerSandbox` 构造时
直接抛 `AppContainerUnavailable`，不降级为裸跑——这符合 04 §7.2 的
"没有后端就拒绝执行"，也符合 01 §6.3：AppContainer 的"部分强制"（硬链接等
别名逃逸）是否可接受，仍是要能负责的人来定，本模块不代答。

**调用方要知道的边界**：AppContainer 是 partial，不是完整边界；被授了 ACL 的
目录里，硬链接仍可指向容器外的内容。这个缺口不因为"进程在容器里"而消失。
"""

from __future__ import annotations

import ctypes
import os
import shutil
import subprocess
from collections.abc import Sequence
from ctypes import wintypes
from pathlib import Path

__all__ = [
    "DEFAULT_PROFILE",
    "AppContainerError",
    "AppContainerUnavailable",
    "AppContainerTimeout",
    "AppContainerProbe",
    "AppContainerSandbox",
    "probe",
    "profile_sid",
    "delete_profile",
]

DEFAULT_PROFILE = "Reassay.Sandbox"
_MAX_PROFILE_LENGTH = 64

_HRESULT_ALREADY_EXISTS = 0x800700B7 - 0x100000000
_EXTENDED_STARTUPINFO_PRESENT = 0x00080000
_CREATE_UNICODE_ENVIRONMENT = 0x00000400
_PROC_THREAD_ATTRIBUTE_SECURITY_CAPABILITIES = 0x00020009
_WAIT_TIMEOUT = 0x00000102
_INFINITE = 0xFFFFFFFF
_INVALID_HANDLE_VALUE = ctypes.c_void_p(-1).value
_INTERNET_CLIENT_SID = "S-1-15-3-1"
_TOKEN_ADJUST_PRIVILEGES = 0x0020
_TOKEN_QUERY = 0x0008
#: **`TokenIntegrityLevel` 是 25，不是 18。**（`TOKEN_INFORMATION_CLASS`：
#: 18 = `TokenSessionId`，25 = `TokenIntegrityLevel`。）
#:
#: 写成 18 的后果不是"取不到"，而是**崩进程**：`GetTokenInformation` 按
#: 18 返回一个 4 字节的会话 id，代码却把它当 `_TOKEN_MANDATORY_LABEL`
#: 读，`Label.Sid` 取到的是垃圾指针，`GetSidSubAuthorityCount` 一解引用
#: 就是 `Windows fatal exception: access violation`——Python 层接不住。
#: 2026-11-04 实测：整个测试进程在收集阶段就死掉。
_TOKEN_INTEGRITY_LEVEL = 25
_SE_INCREASE_QUOTA = "SeIncreaseQuotaPrivilege"


class AppContainerError(Exception):
    """AppContainer 原语失败。**不吞掉，也不降级。**"""


class AppContainerUnavailable(AppContainerError):
    """本机无法建立 AppContainer 边界。**调用方必须拒绝执行。**"""

    def __init__(self, probe_result: AppContainerProbe) -> None:
        super().__init__(
            f"AppContainer 不可用：{probe_result.detail}"
            f"（HRESULT=0x{probe_result.hresult & 0xFFFFFFFF:08X}）。"
            "拒绝在无边界状态下执行外部命令。"
        )
        self.probe = probe_result


class AppContainerTimeout(AppContainerError):
    """子进程超时，已终止。"""


class _SID_AND_ATTRIBUTES(ctypes.Structure):
    _fields_ = [("Sid", ctypes.c_void_p), ("Attributes", wintypes.DWORD)]


class _SECURITY_CAPABILITIES(ctypes.Structure):
    _fields_ = [
        ("AppContainerSid", ctypes.c_void_p),
        ("Capabilities", ctypes.POINTER(_SID_AND_ATTRIBUTES)),
        ("CapabilityCount", wintypes.DWORD),
        ("Reserved", wintypes.DWORD),
    ]


class _STARTUPINFOW(ctypes.Structure):
    _fields_ = [
        ("cb", wintypes.DWORD),
        ("lpReserved", wintypes.LPWSTR),
        ("lpDesktop", wintypes.LPWSTR),
        ("lpTitle", wintypes.LPWSTR),
        ("dwX", wintypes.DWORD),
        ("dwY", wintypes.DWORD),
        ("dwXSize", wintypes.DWORD),
        ("dwYSize", wintypes.DWORD),
        ("dwXCountChars", wintypes.DWORD),
        ("dwYCountChars", wintypes.DWORD),
        ("dwFillAttribute", wintypes.DWORD),
        ("dwFlags", wintypes.DWORD),
        ("wShowWindow", wintypes.WORD),
        ("cbReserved2", wintypes.WORD),
        ("lpReserved2", ctypes.c_void_p),
        ("hStdInput", wintypes.HANDLE),
        ("hStdOutput", wintypes.HANDLE),
        ("hStdError", wintypes.HANDLE),
    ]


class _STARTUPINFOEXW(ctypes.Structure):
    _fields_ = [
        ("StartupInfo", _STARTUPINFOW),
        ("lpAttributeList", ctypes.c_void_p),
    ]


class _PROCESS_INFORMATION(ctypes.Structure):
    _fields_ = [
        ("hProcess", wintypes.HANDLE),
        ("hThread", wintypes.HANDLE),
        ("dwProcessId", wintypes.DWORD),
        ("dwThreadId", wintypes.DWORD),
    ]


class _LUID(ctypes.Structure):
    _fields_ = [("LowPart", wintypes.DWORD), ("HighPart", wintypes.LONG)]


class _LUID_AND_ATTRIBUTES(ctypes.Structure):
    _fields_ = [("Luid", _LUID), ("Attributes", wintypes.DWORD)]


class _TOKEN_PRIVILEGES(ctypes.Structure):
    _fields_ = [
        ("PrivilegeCount", wintypes.DWORD),
        ("Privileges", _LUID_AND_ATTRIBUTES * 1),
    ]


class _TOKEN_MANDATORY_LABEL(ctypes.Structure):
    _fields_ = [("Label", _SID_AND_ATTRIBUTES)]


class _Apis:
    """一次性解析 Win32 入口。**只在 Windows 上构造。**"""

    def __init__(self) -> None:
        self.kernel32 = ctypes.WinDLL("kernel32", use_last_error=True)
        self.advapi32 = ctypes.WinDLL("advapi32", use_last_error=True)
        self.userenv = ctypes.WinDLL("userenv", use_last_error=True)

        k = self.kernel32
        k.GetCurrentProcess.restype = wintypes.HANDLE
        k.WaitForSingleObject.argtypes = [wintypes.HANDLE, wintypes.DWORD]
        k.WaitForSingleObject.restype = wintypes.DWORD
        k.GetExitCodeProcess.argtypes = [
            wintypes.HANDLE,
            ctypes.POINTER(wintypes.DWORD),
        ]
        k.GetExitCodeProcess.restype = wintypes.BOOL
        k.TerminateProcess.argtypes = [wintypes.HANDLE, wintypes.UINT]
        k.TerminateProcess.restype = wintypes.BOOL
        k.CloseHandle.argtypes = [wintypes.HANDLE]
        k.CloseHandle.restype = wintypes.BOOL
        k.LocalFree.argtypes = [ctypes.c_void_p]
        k.LocalFree.restype = ctypes.c_void_p
        k.InitializeProcThreadAttributeList.argtypes = [
            ctypes.c_void_p,
            wintypes.DWORD,
            wintypes.DWORD,
            ctypes.POINTER(ctypes.c_size_t),
        ]
        k.InitializeProcThreadAttributeList.restype = wintypes.BOOL
        k.UpdateProcThreadAttribute.argtypes = [
            ctypes.c_void_p,
            wintypes.DWORD,
            ctypes.c_void_p,
            ctypes.c_void_p,
            ctypes.c_size_t,
            ctypes.c_void_p,
            ctypes.c_void_p,
        ]
        k.UpdateProcThreadAttribute.restype = wintypes.BOOL
        k.DeleteProcThreadAttributeList.argtypes = [ctypes.c_void_p]
        k.CreateProcessW.argtypes = [
            wintypes.LPCWSTR,
            wintypes.LPWSTR,
            ctypes.c_void_p,
            ctypes.c_void_p,
            wintypes.BOOL,
            wintypes.DWORD,
            ctypes.c_void_p,
            wintypes.LPCWSTR,
            ctypes.c_void_p,
            ctypes.POINTER(_PROCESS_INFORMATION),
        ]
        k.CreateProcessW.restype = wintypes.BOOL

        u = self.userenv
        u.CreateAppContainerProfile.argtypes = [
            wintypes.LPCWSTR,
            wintypes.LPCWSTR,
            wintypes.LPCWSTR,
            ctypes.c_void_p,
            wintypes.DWORD,
            ctypes.POINTER(ctypes.c_void_p),
        ]
        u.CreateAppContainerProfile.restype = ctypes.c_long
        u.DeriveAppContainerSidFromAppContainerName.argtypes = [
            wintypes.LPCWSTR,
            ctypes.POINTER(ctypes.c_void_p),
        ]
        u.DeriveAppContainerSidFromAppContainerName.restype = ctypes.c_long
        u.DeleteAppContainerProfile.argtypes = [wintypes.LPCWSTR]
        u.DeleteAppContainerProfile.restype = ctypes.c_long

        a = self.advapi32
        a.ConvertSidToStringSidW.argtypes = [
            ctypes.c_void_p,
            ctypes.POINTER(wintypes.LPWSTR),
        ]
        a.ConvertSidToStringSidW.restype = wintypes.BOOL
        a.ConvertStringSidToSidW.argtypes = [
            wintypes.LPCWSTR,
            ctypes.POINTER(ctypes.c_void_p),
        ]
        a.ConvertStringSidToSidW.restype = wintypes.BOOL
        a.OpenProcessToken.argtypes = [
            wintypes.HANDLE,
            wintypes.DWORD,
            ctypes.POINTER(wintypes.HANDLE),
        ]
        a.OpenProcessToken.restype = wintypes.BOOL
        a.LookupPrivilegeValueW.argtypes = [
            wintypes.LPCWSTR,
            wintypes.LPCWSTR,
            ctypes.POINTER(_LUID),
        ]
        a.LookupPrivilegeValueW.restype = wintypes.BOOL
        a.AdjustTokenPrivileges.argtypes = [
            wintypes.HANDLE,
            wintypes.BOOL,
            ctypes.POINTER(_TOKEN_PRIVILEGES),
            wintypes.DWORD,
            ctypes.c_void_p,
            ctypes.c_void_p,
        ]
        a.AdjustTokenPrivileges.restype = wintypes.BOOL
        a.GetTokenInformation.argtypes = [
            wintypes.HANDLE,
            ctypes.c_int,
            ctypes.c_void_p,
            wintypes.DWORD,
            ctypes.POINTER(wintypes.DWORD),
        ]
        a.GetTokenInformation.restype = wintypes.BOOL
        a.GetSidSubAuthorityCount.argtypes = [ctypes.c_void_p]
        a.GetSidSubAuthorityCount.restype = ctypes.POINTER(wintypes.BYTE)
        a.GetSidSubAuthority.argtypes = [
            ctypes.c_void_p,
            wintypes.DWORD,
        ]
        a.GetSidSubAuthority.restype = ctypes.POINTER(wintypes.DWORD)

    def enable_quota_privilege(self) -> bool:
        """`CreateProcess` 带 security capabilities 需要它。

        管理员但 UAC 过滤的令牌持有该权限但处于 Disabled；这里只**尝试**
        启用，失败不是错误——真正失败会由 `CreateAppContainerProfile`
        或 `CreateProcessW` 的 HRESULT/LastError 暴露。
        """
        token = wintypes.HANDLE()
        if not self.advapi32.OpenProcessToken(
            self.kernel32.GetCurrentProcess(),
            _TOKEN_ADJUST_PRIVILEGES | _TOKEN_QUERY,
            ctypes.byref(token),
        ):
            return False
        try:
            luid = _LUID()
            if not self.advapi32.LookupPrivilegeValueW(
                None, _SE_INCREASE_QUOTA, ctypes.byref(luid)
            ):
                return False
            privileges = _TOKEN_PRIVILEGES(
                1,
                (_LUID_AND_ATTRIBUTES * 1)(
                    _LUID_AND_ATTRIBUTES(luid=luid, Attributes=0x00000002)
                ),
            )
            if not self.advapi32.AdjustTokenPrivileges(
                token, False, ctypes.byref(privileges), 0, None, None
            ):
                return False
            return ctypes.get_last_error() == 0
        finally:
            self.kernel32.CloseHandle(token)


_APIS: _Apis | None = None


def _apis() -> _Apis:
    global _APIS
    if _APIS is None:
        if os.name != "nt":
            raise AppContainerError("AppContainer 只在 Windows 上存在。")
        _APIS = _Apis()
    return _APIS


def _sid_to_string(sid: int | None, apis: _Apis) -> str:
    if not sid:
        raise AppContainerError("AppContainer SID 为空。")
    text = wintypes.LPWSTR()
    if not apis.advapi32.ConvertSidToStringSidW(sid, ctypes.byref(text)):
        raise AppContainerError(
            f"SID 转字符串失败：{ctypes.get_last_error()}"
        )
    try:
        return str(text.value)
    finally:
        apis.kernel32.LocalFree(text)


def _validate_profile_name(name: str) -> str:
    if not name or not name.strip():
        raise AppContainerError("AppContainer profile 名不能为空。")
    if len(name) > _MAX_PROFILE_LENGTH:
        raise AppContainerError(
            f"AppContainer profile 名最长 {_MAX_PROFILE_LENGTH} 个字符。"
        )
    return name


def profile_sid(name: str = DEFAULT_PROFILE) -> str:
    """建或取 profile，返回 SID 字符串。**失败抛 `AppContainerError`。**"""
    name = _validate_profile_name(name)
    apis = _apis()
    sid = ctypes.c_void_p()
    result = int(apis.userenv.CreateAppContainerProfile(
        name, name, "Reassay executor sandbox", None, 0, ctypes.byref(sid)
    ))
    if result < 0 and result not in (
        _HRESULT_ALREADY_EXISTS,
        -2147024713,  # 0x800700B7 as signed long
    ):
        raise AppContainerError(
            f"CreateAppContainerProfile({name!r}) 失败："
            f"HRESULT=0x{result & 0xFFFFFFFF:08X}。"
        )
    if result >= 0:
        return _sid_to_string(sid.value, apis)
    derived = int(
        apis.userenv.DeriveAppContainerSidFromAppContainerName(
            name, ctypes.byref(sid)
        )
    )
    if derived < 0:
        raise AppContainerError(
            f"DeriveAppContainerSidFromAppContainerName({name!r}) 失败："
            f"HRESULT=0x{derived & 0xFFFFFFFF:08X}。"
        )
    return _sid_to_string(sid.value, apis)


def delete_profile(name: str = DEFAULT_PROFILE) -> None:
    """删除 profile。**不删目录内容**，只注销容器身份。"""
    name = _validate_profile_name(name)
    apis = _apis()
    result = int(apis.userenv.DeleteAppContainerProfile(name))
    if result < 0 and result != _HRESULT_ALREADY_EXISTS:
        raise AppContainerError(
            f"DeleteAppContainerProfile({name!r}) 失败："
            f"HRESULT=0x{result & 0xFFFFFFFF:08X}。"
        )


class AppContainerProbe:
    """一次实测结果。**`available=False` 时调用方必须拒绝执行。**"""

    __slots__ = ("available", "sid", "hresult", "detail")

    def __init__(
        self, *, available: bool, sid: str | None, hresult: int, detail: str
    ) -> None:
        self.available = available
        self.sid = sid
        self.hresult = hresult
        self.detail = detail

    def __repr__(self) -> str:
        return (
            f"AppContainerProbe(available={self.available!r}, "
            f"sid={self.sid!r}, hresult=0x{self.hresult & 0xFFFFFFFF:08X}, "
            f"detail={self.detail!r})"
        )


def _integrity_rid(apis: _Apis) -> int | None:
    """当前进程的完整性级别（`S-1-16-<rid>`）。**只读，不改令牌。**

    ## 为什么这里每一步都要挡

    这是一个**会崩进程**的调用，不是会抛异常的调用。`GetSidSubAuthority*`
    拿到一个坏 SID 时不做参数校验，直接解引用——结果是
    `Windows fatal exception: access violation`，**Python 层接不住**，
    整个测试进程当场死掉（2026-11-04 实测：收集阶段就崩在
    `test_kernel_appcontainer.py` 的模块级 `probe()` 上）。

    所以这里的纪律是：**先看指针非空，再数子权限数，最后才取**，
    而且 `GetSidSubAuthorityCount` 返回的计数要 > 0 才去减一——
    `count - 1` 在 0 时会读越界。
    """
    token = wintypes.HANDLE()
    if not apis.advapi32.OpenProcessToken(
        apis.kernel32.GetCurrentProcess(),
        _TOKEN_QUERY,
        ctypes.byref(token),
    ):
        return None
    try:
        size = wintypes.DWORD(0)
        apis.advapi32.GetTokenInformation(
            token, _TOKEN_INTEGRITY_LEVEL, None, 0, ctypes.byref(size)
        )
        if size.value == 0:
            return None
        buffer = ctypes.create_string_buffer(size.value)
        if not apis.advapi32.GetTokenInformation(
            token, _TOKEN_INTEGRITY_LEVEL, buffer, size.value, ctypes.byref(size)
        ):
            return None
        label = ctypes.cast(
            buffer, ctypes.POINTER(_TOKEN_MANDATORY_LABEL)
        ).contents
        sid = label.Label.Sid
        # **SID 指针必须非空**：后面两个 API 都不检查它。
        if not sid:
            return None
        count = apis.advapi32.GetSidSubAuthorityCount(sid)
        if not count:
            return None
        sub_authorities = int(count.contents.value)
        # **0 个子权限时不能减一**：那会读越界并崩进程。
        if sub_authorities <= 0:
            return None
        value = apis.advapi32.GetSidSubAuthority(sid, sub_authorities - 1)
        if not value:
            return None
        return int(value.contents.value)
    finally:
        apis.kernel32.CloseHandle(token)


def probe(name: str = DEFAULT_PROFILE) -> AppContainerProbe:
    """实测本机能不能建 AppContainer 边界。**不缓存，每次都是新事实。**"""
    if os.name != "nt":
        return AppContainerProbe(
            available=False, sid=None, hresult=0, detail="不是 Windows。"
        )
    try:
        apis = _apis()
        apis.enable_quota_privilege()
        sid = profile_sid(name)
    except AppContainerError as exc:
        text = str(exc)
        hresult = 0
        if "HRESULT=0x" in text:
            try:
                hresult = int(text.split("HRESULT=0x")[1][:8], 16)
            except ValueError:
                hresult = 0
        if hresult & 0x80000000:
            hresult -= 0x100000000
        try:
            rid = _integrity_rid(_apis())
        except AppContainerError:
            rid = None
        if rid is not None and rid < 0x2000:
            hint = (
                f"调用进程处于 Low 完整性（S-1-16-{rid}）；"
                "这是可修的执行上下文，不是 API 不可用："
                "从 Medium/High 完整性的解释器运行，或移除可执行文件的 Low 标签"
                "（icacls <dir> /setintegritylevel \"(OI)(CI)Medium\" /T）。"
            )
        else:
            hint = "调用进程没有建立容器边界的权限（可能需要提权或管理员令牌）。"
        return AppContainerProbe(
            available=False,
            sid=None,
            hresult=hresult,
            detail=f"{text} {hint}",
        )
    return AppContainerProbe(
        available=True,
        sid=sid,
        hresult=0,
        detail="AppContainer profile 可用；注意它是 partial 边界（硬链接等别名可逃逸）。",
    )


class AppContainerSandbox:
    """把一条 argv 关进 AppContainer。**不可用就拒绝，不裸跑。**"""

    def __init__(
        self, *, profile_name: str = DEFAULT_PROFILE, timeout: float = 30.0
    ) -> None:
        if timeout <= 0:
            raise ValueError("超时必须为正数。")
        self._name = profile_name
        self._timeout = timeout
        result = probe(profile_name)
        if not result.available or result.sid is None:
            raise AppContainerUnavailable(result)
        self._probe = result
        self._sid = result.sid

    @property
    def probe(self) -> AppContainerProbe:
        return self._probe

    @property
    def partial(self) -> bool:
        """AppContainer 是部分强制。**消费方必须看得见这一点。**"""
        return True

    def grant(self, directory: str | Path) -> None:
        """给容器 SID 授目录读写。**非递归到容器外，也不跟随链接。**"""
        path = Path(directory)
        if not path.is_dir():
            raise AppContainerError(f"{path} 不是目录。")
        completed = subprocess.run(
            [
                "icacls",
                str(path),
                "/grant",
                f"*{self._sid}:(OI)(CI)F",
                "/Q",
            ],
            capture_output=True,
            text=True,
        )
        if completed.returncode != 0:
            raise AppContainerError(
                f"给 {path} 授 AppContainer ACL 失败："
                f"{completed.stderr.strip() or completed.stdout.strip()}"
            )

    def run(
        self,
        argv: Sequence[str],
        *,
        cwd: str | Path,
        network: bool = False,
        timeout: float | None = None,
    ) -> int:
        """在容器里跑一条命令，返回退出码。**不捕获 stdout**（让调用方写文件）。"""
        if not argv:
            raise ValueError("argv 不能为空。")
        workdir = Path(cwd)
        if not workdir.is_dir():
            raise AppContainerError(f"{workdir} 不是目录。")
        executable = shutil.which(argv[0])
        if executable is None:
            raise AppContainerError(f"找不到可执行文件 {argv[0]!r}。")
        executable = str(Path(executable).resolve())
        self.grant(workdir)

        apis = _apis()
        apis.enable_quota_privilege()
        capabilities, allocated = self._capabilities(network, apis)
        command_line = subprocess.list2cmdline(list(argv))
        timeout_seconds = self._timeout if timeout is None else timeout
        timeout_ms = int(timeout_seconds * 1000)

        size = ctypes.c_size_t(0)
        apis.kernel32.InitializeProcThreadAttributeList(
            None, 1, 0, ctypes.byref(size)
        )
        if size.value == 0:
            raise AppContainerError(
                f"InitializeProcThreadAttributeList 取不到大小："
                f"{ctypes.get_last_error()}"
            )
        buffer = ctypes.create_string_buffer(size.value)
        if not apis.kernel32.InitializeProcThreadAttributeList(
            ctypes.byref(buffer), 1, 0, ctypes.byref(size)
        ):
            raise AppContainerError(
                f"InitializeProcThreadAttributeList 失败："
                f"{ctypes.get_last_error()}"
            )
        try:
            if not apis.kernel32.UpdateProcThreadAttribute(
                ctypes.byref(buffer),
                0,
                ctypes.c_void_p(_PROC_THREAD_ATTRIBUTE_SECURITY_CAPABILITIES),
                ctypes.byref(capabilities),
                ctypes.sizeof(capabilities),
                None,
                None,
            ):
                raise AppContainerError(
                    f"UpdateProcThreadAttribute 失败："
                    f"{ctypes.get_last_error()}"
                )
            startup = _STARTUPINFOEXW()
            startup.StartupInfo.cb = ctypes.sizeof(startup)
            startup.lpAttributeList = ctypes.cast(buffer, ctypes.c_void_p)
            process = _PROCESS_INFORMATION()
            command_buffer = ctypes.create_unicode_buffer(command_line)
            ok = apis.kernel32.CreateProcessW(
                executable,
                command_buffer,
                None,
                None,
                False,
                _EXTENDED_STARTUPINFO_PRESENT | _CREATE_UNICODE_ENVIRONMENT,
                None,
                str(workdir),
                ctypes.byref(startup),
                ctypes.byref(process),
            )
            if not ok:
                raise AppContainerError(
                    "CreateProcessW 在 AppContainer 中失败："
                    f"LastError={ctypes.get_last_error()}。"
                    "这通常意味着 profile 未建立或调用方缺少权限。"
                )
        finally:
            apis.kernel32.DeleteProcThreadAttributeList(ctypes.byref(buffer))
            if allocated:
                apis.kernel32.LocalFree(allocated)

        try:
            waited = apis.kernel32.WaitForSingleObject(process.hProcess, timeout_ms)
            if waited == _WAIT_TIMEOUT:
                apis.kernel32.TerminateProcess(process.hProcess, 1)
                apis.kernel32.WaitForSingleObject(process.hProcess, _INFINITE)
                raise AppContainerTimeout(
                    f"命令在 {timeout_seconds} 秒内没有结束，已终止。"
                )
            code = wintypes.DWORD()
            if not apis.kernel32.GetExitCodeProcess(
                process.hProcess, ctypes.byref(code)
            ):
                raise AppContainerError(
                    f"GetExitCodeProcess 失败：{ctypes.get_last_error()}"
                )
            return int(code.value)
        finally:
            apis.kernel32.CloseHandle(process.hThread)
            apis.kernel32.CloseHandle(process.hProcess)

    def _capabilities(
        self, network: bool, apis: _Apis
    ) -> tuple[_SECURITY_CAPABILITIES, int | None]:
        app_sid = ctypes.c_void_p()
        if not apis.advapi32.ConvertStringSidToSidW(
            self._sid, ctypes.byref(app_sid)
        ):
            raise AppContainerError(
                f"ConvertStringSidToSidW 失败：{ctypes.get_last_error()}"
            )
        if not network:
            return _SECURITY_CAPABILITIES(app_sid, None, 0, 0), app_sid.value
        client_sid = ctypes.c_void_p()
        if not apis.advapi32.ConvertStringSidToSidW(
            _INTERNET_CLIENT_SID, ctypes.byref(client_sid)
        ):
            apis.kernel32.LocalFree(app_sid)
            raise AppContainerError(
                f"ConvertStringSidToSidW 失败：{ctypes.get_last_error()}"
            )
        entry = _SID_AND_ATTRIBUTES(Sid=client_sid, Attributes=0x00000004)
        array = (_SID_AND_ATTRIBUTES * 1)(entry)
        capabilities = _SECURITY_CAPABILITIES(
            ctypes.cast(app_sid, ctypes.c_void_p), array, 1, 0
        )
        return capabilities, app_sid.value
