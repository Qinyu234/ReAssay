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

import os
import pathlib
from typing import Callable

import pytest

CLOCK_START = 1000.0


@pytest.fixture(scope="session", autouse=True)
def _base_temp() -> pathlib.Path:
    """把 pytest 的 base temp 钉到 `~/.cache/reassay-tmp`，**不让它落进仓库根**。

    起因（2026-11-05 实测）：这台机器的系统 TEMP 建不了目录——
    `%LOCALAPPDATA%\\Temp`、`C:\\WINDOWS\\Temp` 都是 `PermissionError`，
    `c:\\temp` / `c:\\tmp` / `\\temp` / `\\tmp` 又不存在。`tempfile.gettempdir()`
    的候选表用完就退到「当前工作目录」，也就是仓库根：`tmp_path` 写出的状态目录
    在根下堆了 1,261 个 `tmp<8位>`（60 MB），`pytest-of-Administrator` 也一样。

    **只设 `TMPDIR` / `TEMP` 不管用**：这台机器上 `tempfile` 根本不看环境变量，
    它逐个试候选目录，前八个全不可写，最后还是落到当前目录（实测过）。
    所以这里直接改 `tempfile.tempdir`，它在 `gettempdir()` 里是第一优先级。

    换成机器级 TEMP 以后本夹具无害：只是把 temp 指向另一个可写目录。
    """
    import tempfile

    base = pathlib.Path(os.environ.get("USERPROFILE") or pathlib.Path.home()) / ".cache" / "reassay-tmp"
    base.mkdir(parents=True, exist_ok=True)

    previous = tempfile.tempdir
    tempfile.tempdir = str(base)
    try:
        yield base
    finally:
        tempfile.tempdir = previous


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
