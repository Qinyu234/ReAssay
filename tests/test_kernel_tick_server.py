"""心跳的 HTTP 面：**起跳 / 落地**（01 §6.1）。

拍内每次提交都看起跳，所以这两条路由的**顺序**本身就是语义：
先 `liftoff`，再 `commands`，最后 `land`。
"""

from __future__ import annotations

import http.client
import json
from collections.abc import Iterator
from pathlib import Path

import pytest

from reassay.kernel.server import KernelServer


def _grant(root: Path) -> None:
    (root / "grants.jsonl").write_text(
        json.dumps(
            {
                "grant_id": "g1",
                "subject": "human:web",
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


@pytest.fixture()
def server(tmp_path: Path) -> Iterator[KernelServer]:
    _grant(tmp_path)
    running = KernelServer.start(
        state_dir=tmp_path, paths=("docs/",), clock=lambda: 100.0
    )
    try:
        yield running
    finally:
        running.shutdown()


def _request(
    server: KernelServer,
    method: str,
    path: str,
    payload: object | None = None,
) -> tuple[int, object]:
    port = int(server.url.rsplit(":", 1)[1])
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
    body = None if payload is None else json.dumps(payload).encode("utf-8")
    headers = {
        "Content-Type": "application/json",
        "Authorization": f"Bearer {server.token}",
    }
    try:
        conn.request(method, path, body=body, headers=headers)
        response = conn.getresponse()
        raw = response.read()
        if raw and "json" in response.getheader("Content-Type", ""):
            return response.status, json.loads(raw)
        return response.status, raw
    finally:
        conn.close()


def _command(text: str) -> dict[str, object]:
    return {"user_id": "human:web", "command": text}


def test_liftoff_then_commands_then_land(server: KernelServer) -> None:
    status, tick = _request(server, "POST", "/v1/ticks/liftoff", {})
    assert status == 200
    assert isinstance(tick, dict)
    assert tick["phase"] == "liftoff"

    first = _request(
        server, "POST", "/v1/instructions", _command('write docs/a.md "one"')
    )
    second = _request(
        server, "POST", "/v1/instructions", _command('write docs/a.md "two"')
    )
    assert isinstance(first[1], dict)
    assert isinstance(second[1], dict)
    assert first[1]["status"] == "ok"
    # **每次看起跳**：第二次写拿到的还是拍初快照。
    assert second[1]["status"] == "denied"
    assert second[1]["refusal"] == "stale_snapshot"

    status, landed = _request(server, "POST", "/v1/ticks/land", {})
    assert status == 200
    assert isinstance(landed, dict)
    assert landed["phase"] == "landed"
    assert len(landed["instructions"]) == 2


def test_second_liftoff_while_open_is_409(server: KernelServer) -> None:
    assert _request(server, "POST", "/v1/ticks/liftoff", {})[0] == 200

    status, payload = _request(server, "POST", "/v1/ticks/liftoff", {})

    assert status == 409
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "tick_open"


def test_land_without_liftoff_is_409(server: KernelServer) -> None:
    status, payload = _request(server, "POST", "/v1/ticks/land", {})

    assert status == 409
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "no_open_tick"


def test_land_accepts_an_explicit_read_seq(server: KernelServer) -> None:
    _request(server, "POST", "/v1/ticks/liftoff", {})

    status, landed = _request(
        server, "POST", "/v1/ticks/land", {"read_seq": 7}
    )

    assert status == 200
    assert isinstance(landed, dict)
    assert landed["read_seq"] == 7


def test_land_rejects_a_non_integer_read_seq(server: KernelServer) -> None:
    _request(server, "POST", "/v1/ticks/liftoff", {})

    status, payload = _request(
        server, "POST", "/v1/ticks/land", {"read_seq": "seven"}
    )

    assert status == 400
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "invalid_request"


def test_view_exposes_the_open_tick(server: KernelServer) -> None:
    _request(server, "POST", "/v1/ticks/liftoff", {})

    status, view = _request(server, "GET", "/v1/view")

    assert status == 200
    assert isinstance(view, dict)
    assert view["tick"]["phase"] == "liftoff"
    assert view["tick"]["tick"] == 1
