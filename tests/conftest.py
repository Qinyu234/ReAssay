"""测试的公共夹具。

2026-10-30 起重来：上一版的原型（`metronome` / `io_gate` / `record` / `types`）
连同它的夹具一起删掉了，这里只剩真正共享的东西：

| 夹具 | 给谁用 |
|---|---|
| `state_dir` | 需要临时状态目录的用例（`Gateway.open` 的唯一参数） |
| `clock` | 需要固定时钟的用例（`Gateway(clock=…)`） |

kernel 自己的构造器各自留在各测试文件里——它们不藏判定，断言直接写。
"""

from __future__ import annotations

import pathlib
from typing import Callable

import pytest

CLOCK_START = 1000.0


@pytest.fixture
def state_dir(tmp_path: pathlib.Path) -> pathlib.Path:
    """一个空的状态目录。**每个用例一份，互不相见。**"""
    root = tmp_path / "state"
    root.mkdir()
    return root


@pytest.fixture
def clock() -> Callable[[], float]:
    """固定时钟：不睡觉也能让"过期 / 租约"可判。"""
    now = {"value": CLOCK_START}
    return lambda: now["value"]
