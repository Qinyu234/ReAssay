"""测试的公共夹具。

**本目录下的测试不接触文件系统、网络、子进程。**
这是刻意的：如果核心需要真实环境才能测，那"节拍器零 I/O"就只是口号。
"""

from __future__ import annotations

import pytest

from myagi.io_gate import FakeGate
from myagi.metronome import Metronome
from myagi.record import Record
from myagi.types import Snapshot


@pytest.fixture
def record() -> Record:
    return Record()


@pytest.fixture
def gate() -> FakeGate:
    return FakeGate()


@pytest.fixture
def metronome() -> Metronome:
    return Metronome(version="v0", seals={"docs/architecture/topics.md": "abc123"})


@pytest.fixture
def snapshot() -> Snapshot:
    return Snapshot(version="v0", tick=1, now=0.0, head=None)
