"""由**一条指令**直接驱动的工具：一个文件一个。

文件名就是 `prefix`（`write.py` → `write`），所以目录列表本身就是一张可读的表。
改世界的工具在同一个文件里定义 `inverse()`——正逆元写在一起，加工具时不会
"忘了另一处"。

`tools/__init__.py` 用 `pkgutil` 扫这个目录，不需要在这里登记任何东西。
"""

from __future__ import annotations

__all__: list[str] = []
