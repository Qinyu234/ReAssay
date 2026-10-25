"""I/O 入口：只有"接触点"本身，没有接触。"""

from __future__ import annotations

import pytest

from myagi.io_gate import Channel, FakeChannel, FakeGate, Gate, GateClosed
from myagi.metronome import Metronome
from myagi.types import Kind, Result


def test_gate_satisfies_protocol(gate: FakeGate) -> None:
    assert isinstance(gate, Gate)


def test_channel_satisfies_protocol(gate: FakeGate) -> None:
    assert isinstance(gate.open(Kind.MODEL), Channel)


def test_open_is_idempotent_per_kind(gate: FakeGate) -> None:
    a = gate.open(Kind.MODEL)
    b = gate.open(Kind.MODEL)
    assert a is b
    assert gate.open(Kind.USER) is not a


def test_closed_channel_is_closed_for_good(gate: FakeGate) -> None:
    """断开即停（Pi env 的判据）——不排队、不重连。"""
    channel = gate.open(Kind.MODEL)
    metronome = Metronome()
    metronome.tick(1.0)
    req = metronome.request(Kind.MODEL)
    channel.close()

    with pytest.raises(GateClosed):
        channel.send(req)
    with pytest.raises(GateClosed):
        channel.send(req)


def test_poll_drains(gate: FakeGate) -> None:
    channel = gate.open(Kind.USER)
    metronome = Metronome()
    metronome.tick(1.0)
    req = metronome.request(Kind.USER)
    channel.send(req)
    channel.reply(req, body="批准")

    assert channel.poll() == [Result(request_id=req.id, body="批准")]
    assert channel.poll() == []


def test_empty_poll_is_not_failure(gate: FakeGate) -> None:
    """空列表 ≠ 失败。"""
    channel = gate.open(Kind.ENVIRONMENT)
    assert channel.poll() == []


def test_send_does_not_block_on_result(gate: FakeGate) -> None:
    """``send`` 同步返回、不代表完成——完成靠 ``poll``。"""
    channel = gate.open(Kind.ENVIRONMENT)
    metronome = Metronome()
    metronome.tick(1.0)
    req = metronome.request(Kind.ENVIRONMENT)

    channel.send(req)
    assert channel.poll() == []  # 已经"发出去了"，但没有结果
    assert channel.sent == [req]


def test_fake_gate_records_nothing_the_metronome_does_not_give_it(
    gate: FakeGate,
) -> None:
    """gate 只知道被喂进来的东西——这是节拍器零 I/O 的反向证明。"""
    metronome = Metronome()
    metronome.tick(1.0)
    metronome.request(Kind.MODEL)
    assert gate.channels == {}
    assert gate.sent(Kind.MODEL) == []
