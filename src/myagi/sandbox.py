"""**第二层**：真正跑命令时，把它关进一个边界里。

## 为什么要有这个模块

2026-10-26 调研的结论（`docs/architecture/research/external-practice.md` §9.5.5）:

> 我们只有**一层**：``check_touch`` / ``check`` 是**进程内策略围栏**。
> DSH 有**两层**：``fs-sandbox``（进程内）+ ``bash-sandbox``（内核强制）。

``fs-sandbox`` 自己写明了这个分工：

> "**不可信代码的内核级隔离仍由 ``ctx.shell`` 负责。**"

也就是说 ``VirtualText`` + ``check_touch`` **等价于 ``fs-sandbox``，它不是沙箱**，
它自己也不声称是。真正危险的那一步是 ``runners.run_bash``——那里上一版**什么限制都没有**。

本模块补的就是那一层。

## 但它是**可插拔的边界**，不是一定可用的边界

DSH 的做法（一手，本机 ASAR）：

> "没有后端能强制执行所请求的模式时，调用以 ``SANDBOX_UNAVAILABLE`` 失败，
> **而不是不受限制地运行**。"

这条判据我们原样取：**宁可失败，也不能在无保护状态下继续。**
这正是 ``InstructionRegistry.register`` 拒绝
``mutates_world=True`` + ``requires_lock_check=False`` 的同一句话。

## 三种模式

与 DSH 同名，因为判据相同，没有理由换一个词：

| 模式 | 含义 |
|---|---|
| ``READ_ONLY`` | 拒绝一切写入 |
| ``WORKSPACE_WRITE`` | 只允许写工作区根目录 |
| ``DANGER_FULL_ACCESS`` | 不限制——**必须显式要求**，绝不作为回退 |

**默认是 ``READ_ONLY``**：DSH 的 ``sandbox-policy`` 默认值也是它
（"故障安全默认值是 ``read-only``，需要 agent 可写入工作区的部署必须显式选择 ``workspace-write``"）。

## 现在实际强制到什么程度

步骤 7 的原语在 `myagi.kernel.appcontainer`：`CreateAppContainerProfile` +
`PROC_THREAD_ATTRIBUTE_SECURITY_CAPABILITIES`，默认零 capability（不联网），
工作目录按 container SID 授 ACL。**它是 partial 边界**（硬链接等别名逃逸）。

**本机实测（2026-10-29，管理员但 UAC 过滤令牌）不可用**：

```text
CreateAppContainerProfile → 0x80070005 (E_ACCESSDENIED)
CreateProcess(security capabilities) → 5 (ERROR_ACCESS_DENIED)
```

所以本机仍然没有可用的强制后端；`AppContainerSandbox` 构造时抛
`AppContainerUnavailable`，不降级为裸跑。等第一条"执行外部命令"的能力真实
出现时，它的启动器就是 `AppContainerSandbox.run`——**在那之前不把它接进
`enforce`，避免造一个从未被真实调用过的执行路径**。

`enforce` 的行为是：

| 情形 | 行为 |
|---|---|
| ``DANGER_FULL_ACCESS`` | 直接跑（用户显式要求） |
| 有可用后端 | 交给后端 argv |
| **没有可用后端** | **抛 ``SandboxUnavailableError``** |

**最后一行是关键**：它让"没有保护"变成**响亮的失败**，而不是**安静的裸跑**。
上一版正是安静的裸跑。
"""

from __future__ import annotations

import dataclasses
from typing import Protocol

__all__ = [
    "SandboxMode",
    "SandboxDenied",
    "SandboxUnavailableError",
    "Backend",
    "NoBackend",
    "enforce",
]


class SandboxMode:
    """三种模式。**字符串常量，不是 Enum**——它要进 I/O 文件与记录。"""

    READ_ONLY = "read-only"
    WORKSPACE_WRITE = "workspace-write"
    DANGER_FULL_ACCESS = "danger-full-access"

    ALL = (READ_ONLY, WORKSPACE_WRITE, DANGER_FULL_ACCESS)

    @staticmethod
    def check(mode: str) -> str:
        """校验并返回模式。**拼错要当场报错，不能静默降级。**

        DSH："无效的配置模式会在插件加载时被拒绝，因此**拼写错误会导致显式报错，
        而不是静默改变策略**。"
        """
        if mode not in SandboxMode.ALL:
            raise ValueError(
                f"未知沙箱模式 {mode!r}；只有 {', '.join(SandboxMode.ALL)} 三种。"
            )
        return mode


class SandboxDenied(Exception):
    """命令试图越过边界。**这是结果事实，不是执行错误。**"""


class SandboxUnavailableError(Exception):
    """请求了受限模式，但本机没有能强制执行它的后端。

    **绝不回退到不受限运行。** 这是 DSH ``SANDBOX_UNAVAILABLE`` 的同一判据。
    """


@dataclasses.dataclass(frozen=True)
class Backend:
    """一个能把命令包进边界的后端。

    ``confine`` 把原始命令变成受限命令；做不到就抛 ``SandboxUnavailableError``。
    ``full`` 表示它是否对模式承诺的**每一个**文件操作都有管辖——
    DSH 把它叫"强制执行完整度"（``full`` / ``partial``），
    并要求消费方**必须能看见它**，因为"部分强制执行"不是完整边界。
    """

    name: str
    confine_cmd: object  # Callable[[str, SandboxMode, str], list[str] | str]
    full: bool = False

    def confine(self, command: str, mode: str, root: str) -> str:
        confine = self.confine_cmd
        if not callable(confine):
            raise SandboxUnavailableError(f"后端 {self.name} 的 confine 不可用。")
        result = confine(command, mode, root)
        if not isinstance(result, str):
            raise SandboxUnavailableError(
                f"后端 {self.name} 的 confine 返回了 {type(result).__name__}。"
            )
        return result


class NoBackend:
    """**本机没有后端。** 受限模式一律拒绝。

    "没有后端"本身是一个**显式的后端**，不是"忘了配"——
    这样 ``enforce`` 不需要 ``if backend is None`` 这种会被漏掉的分支。
    """

    name = "none"
    full = False

    def confine(self, command: str, mode: str, root: str) -> str:
        raise SandboxUnavailableError(
            f"请求了沙箱模式 {mode!r}，但本机没有能强制执行它的后端；"
            "拒绝在无限制状态下运行这条命令。"
            "（要么提供后端，要么显式请求 "
            f"{SandboxMode.DANGER_FULL_ACCESS!r}。）"
        )


def enforce(
    command: str,
    *,
    mode: str,
    root: str,
    backend: Backend | NoBackend | None = None,
) -> str:
    """把命令变成"在 ``mode`` 下可执行"的命令。

    ## 唯一一个不需要后端的模式

    ``DANGER_FULL_ACCESS`` 直接返回原命令——**这是用户显式要求的无约束**，
    不是"回退"。DSH 的说法一致：它是"**显式无约束模式，不是更宽的沙箱 profile**"。

    ## 其余模式：必须真的被限制

    没有后端就抛 ``SandboxUnavailableError``。**不在这里写 try/except 吞掉它**——
    吞掉就等于安静地裸跑，那正是这个模块要修的东西。
    """
    SandboxMode.check(mode)
    if mode == SandboxMode.DANGER_FULL_ACCESS:
        return command
    chosen = backend if backend is not None else NoBackend()
    return chosen.confine(command, mode, root)
