"""追加形态的工具。

`fixed/` 里是"一条指令决定一次完整改写"的工具；这里是**只往末尾加**的工具。
分开的理由不是权限（它们都是写），而是**监听方式**：

- `fixed/` 的每一条指令自己带完整意图，改了什么从指令文本就看得出；
- 追加形态的效果**统一由 heartbeat 的中央监听观察**（`changes.ChangeSource`），
  不为每个新工具写一套 watcher——用户 2026-11-03：「watchdog 不需要太复杂，
  只要中央的处理去发监听信号检测到转变」。

**这一层同样必须自带逆元。** 目录分家不是豁免：`ToolRegistry` 对两个目录用
同一条规矩，`append/append.py` 的 `inverse()` 与 `fixed/` 里的一样要过往返测试
（`tests/test_kernel_inverse.py`）。
"""

from __future__ import annotations

__all__: list[str] = []
