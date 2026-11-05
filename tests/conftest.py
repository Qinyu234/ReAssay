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

# 临时区**不归这里管**。base temp 由 `scripts/run_tests.ps1` 通过 `TMP`/`TEMP`
# 指到仓库内的 `myagi-tmp-<user>/`，每次跑完整个删掉。原因：本机系统 TEMP
# （`%LOCALAPPDATA%\Temp`、`C:\WINDOWS\Temp`、`C:\ProgramData`、用户目录）建目录
# 一律 `PermissionError`，`tempfile` 退到「当前工作目录」= 仓库根，`tmp_path` 就把
# 状态目录堆在根下（2026-11-05 清掉过 1,261 个）。**不要在这里再钉一次**：pytest 的
# `tmp_path_factory` 在 session 启动、任何 fixture 跑之前就建好 basetemp，改
# `tempfile.tempdir` 只会造成两处打架（试过，报 WinError 5）。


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
