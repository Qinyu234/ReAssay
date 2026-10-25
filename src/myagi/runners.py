"""真正执行指令的执行器。**这是唯一碰操作系统的地方。**

## 为什么单独成模块

``metronome.py`` 有一条硬约束：**它不碰磁盘、不开子进程**。
``tests/test_no_disk_in_core.py`` 用 AST 检查这一点。

但 ``bash`` 指令总要有人真的跑。所以：

| 模块 | 角色 |
|---|---|
| ``metronome`` | **决策**：该不该跑（锁、范围、乱序） |
| ``runners`` | **执行**：真的跑 |

分开的好处是可测：节拍器的测试永远不需要真的起进程。

## 默认不执行

``Metronome`` 的默认执行器是 ``metronome.handle_text_verb``——
它只**记录** ``bash <command>``，不跑。

要让命令真的执行，显式传 ``executor=runners.run_with_bash``。
**这个选择必须显式**：跑命令不可逆，默认就跑太危险。
"""

from __future__ import annotations

import subprocess

from .metronome import VirtualText
from .types import Instruction, InstructionVerb

__all__ = ["run_with_bash", "run_bash"]

BASH_TIMEOUT_SECONDS = 30


def run_bash(command: str, *, cwd: str = ".") -> tuple[int, str, str]:
    """跑一条命令，返回 ``(退出码, 标准输出, 标准错误)``。

    **这是整个仓库里唯一会真正执行外部程序的地方。**

    超时是有意的：一条卡住的命令会阻塞整个节拍。
    ``timeout`` 触发时抛 ``subprocess.TimeoutExpired``——
    **不吞掉**，让调用方看见。
    """
    proc = subprocess.run(
        command,
        shell=True,
        cwd=cwd,
        capture_output=True,
        text=True,
        timeout=BASH_TIMEOUT_SECONDS,
    )
    return proc.returncode, proc.stdout, proc.stderr


def run_with_bash(
    instruction: Instruction, text: VirtualText
) -> tuple[str | None, str]:
    """在默认文本执行器之上，**真的执行** ``bash``。

    - ``bash`` → 真的跑
    - 其余动词 → 交给默认执行器（不碰外部世界）

    注意：**锁检查在 ``Metronome._execute`` 里已经做过**，
    走到这里的 ``bash`` 一定是没撞锁的。
    """
    if instruction.verb is not InstructionVerb.BASH:
        from .metronome import handle_text_verb

        return handle_text_verb(instruction, text)

    command = instruction.arg.get("command", "")
    code, out, err = run_bash(command)
    return None, f"bash {command} → exit {code}\n{out}{err}"
