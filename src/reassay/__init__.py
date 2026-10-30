"""Reassay 包。

**这个文件不导出任何名字。** 所有入口都在子包里，按模块取：

| 我要 | 从哪来 |
|---|---|
| 指令文本（解析 / 写回） | `reassay.kernel.command` |
| 前端唯一的门面 `Gateway` | `reassay.kernel.interface` |
| 只读行与 `ViewState` | `reassay.kernel.rows` |
| 请求 → 授权 → 执行 → 记账 | `reassay.kernel.session` |
| 本地 HTTP | `reassay.kernel.api` / `.server` / `.serve` |

2026-10-30 删掉了上一层原型（`metronome` / `record` / `io_gate` / `types` /
`runners` / `sandbox` / `judgment`）：它与 `kernel/` 是两套内核，01 写明不被复用。
这里以前的重导出因此没有对象可指，改成空包——**同一个名字不再在两个地方指两个类**。
"""

from __future__ import annotations

__all__: list[str] = []
