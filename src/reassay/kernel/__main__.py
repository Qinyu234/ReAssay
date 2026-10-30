"""`python -m reassay.kernel.server`：**服务入口只有 serve.py 一份**，这里只是别名。"""

from __future__ import annotations

from .serve import main

raise SystemExit(main())
