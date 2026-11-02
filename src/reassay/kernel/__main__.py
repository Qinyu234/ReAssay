"""`python -m reassay.kernel`：**服务入口只有 serve.py 一份**，这里只是别名。

`python -m reassay.kernel.server` is handled by `server.py`'s `__main__` block
(same `serve.main`). Do not confuse the two module paths.
"""

from __future__ import annotations

from .serve import main

raise SystemExit(main())
