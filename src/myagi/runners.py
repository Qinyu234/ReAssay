"""真正执行指令的执行器。**这是唯一碰操作系统的地方。**

## 为什么单独成模块

``metronome.py`` 有一条硬约束：**它不碰磁盘、不开子进程**。
``tests/test_no_disk_in_core.py`` 用 AST 检查这一点。

但 ``bash`` 指令总要有人真的跑。所以：

| 模块 | 角色 |
|---|---|
| ``metronome`` | **决策**：该不该跑（锁、范围、乱序） |
| ``sandbox`` | **边界**：跑的时候关在哪（进程内围栏**以外的**那一层） |
| ``runners`` | **执行**：真的跑 |

分开的好处是可测：节拍器的测试永远不需要真的起进程。

## 默认不执行

``Metronome`` 的默认执行器是 ``metronome.handle_text_verb``——
它只**记录** ``bash <command>``，不跑。

要让命令真的执行，显式传 ``executor=runners.run_with_bash``。
**这个选择必须显式**：跑命令不可逆，默认就跑太危险。

## 默认不允许真的跑

2026-10-26 调研之前，``run_bash`` **什么限制都没有**——
而它是全仓库唯一真正执行外部程序的地方。

现在 ``run_bash`` 的 ``mode`` 参数**默认是 ``READ_ONLY``**，
而本机没有强制后端，所以默认会抛 ``SandboxUnavailableError``。

**这是有意的**：把"没保护"从**安静**变成**响亮**。
要让命令真的跑，必须显式说 ``mode=SandboxMode.DANGER_FULL_ACCESS``——
和"必须显式传 executor"是同一个纪律。
"""

from __future__ import annotations

import subprocess

from .metronome import VirtualText
from .sandbox import Backend, SandboxMode, enforce
from .types import Instruction, InstructionVerb

__all__ = ["run_with_bash", "run_bash"]

BASH_TIMEOUT_SECONDS = 30


def run_bash(
    command: str,
    *,
    cwd: str | None = None,
    mode: str = SandboxMode.READ_ONLY,
    root: str = ".",
    backend: Backend | None = None,
) -> tuple[int, str, str]:
    """跑一条命令，返回 ``(退出码, 标准输出, 标准错误)``。

    **这是整个仓库里唯一会真正执行外部程序的地方。**

    ## 参数

    ``mode`` 默认 ``READ_ONLY``——本机没有后端，所以**默认拒绝执行**。
    要真的跑必须显式给 ``DANGER_FULL_ACCESS``。

    ## ``root`` 与 ``cwd`` 是**两件事**，不能合并

    ``root`` 是**边界**——``WORKSPACE_WRITE`` 的白名单单位，
    来自 ``workspace.name``，是一个**指认**，不保证在磁盘上真有个同名目录。

    ``cwd`` 是**进程待在哪**，必须是真目录。

    上一版把两者合并（``cwd`` 缺省时取 ``root``），于是
    ``VirtualText`` 里的工作区名 ``"w"`` 被当成目录去 ``CreateProcess``——
    真实失败：``NotADirectoryError [WinError 267]``。

    合并它们的错在于：**边界可以是虚拟的，工作目录不行。**

    ## 超时

    超时是有意的：一条卡住的命令会阻塞整个节拍。
    ``timeout`` 触发时抛 ``subprocess.TimeoutExpired``——**不吞掉**，让调用方看见。
    但**只在真的执行时**才可能触发；``enforce`` 先抛意味着命令没跑。
    """
    confined = enforce(command, mode=mode, root=root, backend=backend)
    proc = subprocess.run(
        confined,
        shell=True,
        cwd=cwd,
        capture_output=True,
        text=True,
        timeout=BASH_TIMEOUT_SECONDS,
    )
    return proc.returncode, proc.stdout, proc.stderr


def run_with_bash(
    instruction: Instruction,
    text: VirtualText,
    *,
    mode: str = SandboxMode.READ_ONLY,
    backend: Backend | None = None,
) -> tuple[str | None, str]:
    """在默认文本执行器之上，**真的执行** ``bash``。

    - ``bash`` → 真的跑（在 ``mode`` 的边界内）
    - 其余动词 → 交给默认执行器（不碰外部世界）

    注意：**锁检查在 ``Metronome._execute`` 里已经做过**，
    走到这里的 ``bash`` 一定是没撞锁的。

    ## 为什么边界取 ``text.workspace.name``

    ``WORKSPACE_WRITE`` 要一个根目录。节拍器手里唯一的"工作区"是
    ``VirtualText.workspace``——它的名字就是根。**不用 ``os.getcwd()``**：
    那会把边界偷偷换成"进程碰巧在哪"，与指认无关。

    它**只当边界**，不当工作目录——虚拟工作区名不一定在磁盘上存在。
    """
    if instruction.verb is not InstructionVerb.BASH:
        from .metronome import handle_text_verb

        return handle_text_verb(instruction, text)

    command = instruction.arg.get("command", "")
    code, out, err = run_bash(
        command,
        root=text.workspace.name,
        mode=mode,
        backend=backend,
    )
    return None, f"bash {command} → exit {code}\n{out}{err}"
