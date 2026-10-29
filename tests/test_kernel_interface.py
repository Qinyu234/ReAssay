"""L6 契约：指令编解码、Gateway、命令与纯渲染。"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel import (
    Gateway,
    GrantFileError,
    Instruction,
    InstructionError,
    ResultStatus,
    Source,
    ViewState,
    display_width,
    render,
)
from reassay.kernel.render import clip
from reassay.kernel.tui import execute, run_once


def _grant_file(root: Path) -> Path:
    path = root / "grants.jsonl"
    path.write_text(
        json.dumps(
            {
                "grant_id": "g1",
                "subject": "human:tui",
                "capability": "write",
                "version": 1,
                "paths": ["docs/"],
                "issued_by": "human:alice",
                "issued_at": 0.0,
                "expires_at": 9999999999.0,
                "max_cost": 0,
                "snapshot": None,
            }
        )
        + "\n",
        encoding="utf-8",
    )
    return path


def _gateway(root: Path) -> Gateway:
    _grant_file(root)
    return Gateway.open(state_dir=root, paths=("docs/",))


def _instruction(view: ViewState, text: str) -> Instruction:
    return Instruction(
        source=Source.HUMAN,
        subject="human:tui",
        capability="write",
        target="docs/a.md",
        arguments=(("data", text),),
        snapshot=view.current,
        expected_blob=None,
    )


def test_instruction_round_trips_through_json() -> None:
    instruction = Instruction(
        source=Source.MODEL,
        subject="model:planner",
        capability="write",
        target="docs/a.md",
        arguments=(("data", "hello"), ("note", "x")),
        version=1,
        snapshot="s" * 32,
        expected_blob="b" * 40,
        idempotency_key="k1",
        trace="00-" + "1" * 32 + "-" + "2" * 16 + "-01",
    )

    restored = Instruction.from_json_text(instruction.to_json_text())

    assert restored == instruction
    request = restored.to_request()
    assert request.source is Source.MODEL
    assert request.trace is not None
    assert request.trace.trace_id == "1" * 32


@pytest.mark.parametrize(
    "payload",
    [
        {"source": "human", "subject": "a", "capability": "write", "extra": 1},
        {"source": "nobody", "subject": "a", "capability": "write"},
        {"source": "human", "subject": "", "capability": "write"},
        {
            "source": "human",
            "subject": "a",
            "capability": "write",
            "trace": "not-a-traceparent",
        },
        {
            "source": "human",
            "subject": "a",
            "capability": "write",
            "contract": 2,
        },
    ],
)
def test_instruction_rejects_bad_payload(payload: dict[str, object]) -> None:
    with pytest.raises(InstructionError):
        Instruction.from_json(payload)


def test_gateway_submits_and_views(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    view = gateway.view()
    assert view.snapshots

    result = gateway.submit(_instruction(view, "hello"))

    assert result.status is ResultStatus.OK
    after = gateway.view()
    assert len(after.snapshots) == 2
    assert after.snapshots[-1].changes[0].path == "docs/a.md"
    assert gateway.read_text(after.current, "docs/a.md") == "hello"
    assert after.facts[-1].kind == "execution"


def test_gateway_without_grants_denies(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    result = gateway.submit(_instruction(gateway.view(), "hello"))

    assert result.status is ResultStatus.DENIED
    assert result.refusal.value == "unauthorized"


def test_gateway_rejects_broken_grant_file(tmp_path: Path) -> None:
    (tmp_path / "grants.jsonl").write_text("{not json}\n", encoding="utf-8")

    with pytest.raises(GrantFileError):
        Gateway.open(state_dir=tmp_path, paths=("docs/",))


def test_stale_write_returns_feedback_and_retry_succeeds(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    first = gateway.view()
    ok = execute(gateway, "write docs/a.md one", view=first, mode="snapshot", last=None)
    assert ok.status.startswith("ok")

    stale = execute(
        gateway, "write docs/a.md two", view=first, mode="snapshot", last=ok.last
    )
    assert stale.status.startswith("denied")
    assert "stale_snapshot" in stale.status
    assert ":retry" in stale.status

    retried = execute(
        gateway, "retry", view=stale.view, mode="snapshot", last=stale.last
    )
    assert retried.status.startswith("ok")
    assert gateway.read_text(retried.view.current, "docs/a.md") == "two"


def test_read_command_returns_file_lines(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    view = gateway.view()
    execute(gateway, "write docs/a.md hello", view=view, mode="snapshot", last=None)

    outcome = execute(
        gateway, "read docs/a.md", view=gateway.view(), mode="snapshot", last=None
    )

    assert outcome.mode == "file"
    assert outcome.extra == ("hello",)


def test_render_is_exactly_sized(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    execute(gateway, "write docs/a.md hello", view=gateway.view(), mode="snapshot", last=None)

    frame = render(gateway.view(), width=100, height=24, selected=1)

    assert len(frame) == 24
    assert all(display_width(line) <= 100 for line in frame)
    assert frame[0].startswith("Reassay")


def test_render_narrow_and_cjk_do_not_overflow(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    execute(
        gateway,
        "write docs/中文.md 内容",
        view=gateway.view(),
        mode="snapshot",
        last=None,
    )

    frame = render(gateway.view(), width=40, height=18, selected=1)

    assert len(frame) == 18
    assert all(display_width(line) <= 40 for line in frame)
    assert display_width("中文") == 4
    assert clip("中文abc", 4) == "中文"


def test_run_once_draws_a_frame(tmp_path: Path) -> None:
    _gateway(tmp_path)

    text = run_once(state_dir=tmp_path, paths=("docs/",), width=80, height=20)

    assert "Reassay" in text
    assert len(text.splitlines()) == 20


def test_unknown_command_is_reported(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)

    outcome = execute(
        gateway, "frobnicate", view=gateway.view(), mode="snapshot", last=None
    )

    assert "未知命令" in outcome.status
