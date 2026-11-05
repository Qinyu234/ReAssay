"""本地 HTTP 接入：**传输错误与语义拒绝必须分开。**"""

from __future__ import annotations

import http.client
import json
import shutil
from collections.abc import Iterator
from pathlib import Path

import pytest

from reassay.kernel import INSTRUCTION_CONTRACT
from reassay.kernel.server import KernelServer


def _grant(root: Path, subject: str = "human:web") -> None:
    (root / "grants.jsonl").write_text(
        json.dumps(
            {
                "grant_id": "g1",
                "subject": subject,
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


def _built_web() -> Path:
    """仓库里**已经构建好的** `web/dist`。

    ## 为什么不能让 server 自己去找

    `KernelServer.start` 缺省走 `_default_web_dir()`，那是
    `Path(__file__).parents[3] / "web" / "dist"`——一个**按目录布局猜**的路径。
    在变异沙箱里猜不准：源码被拷进 `mutants/`，而 `web/` 在沙箱上一层，
    于是 `/authority` 返回 404，mutmut 在**收集统计**阶段整轮作废
    （2026-11-05 实测两次，都是 0/18566 判决）。

    所以这里**显式给出**路径：从测试文件自己的位置上一级找 `web/dist`。
    找不到就 `pytest.skip`——那是"这份检出里没有前端产物"，
    **不是通过**（会明确记进 skipped 数）。
    """
    here = Path(__file__).resolve().parent.parent
    candidate = here / "web" / "dist"
    if not candidate.is_dir():  # pragma: no cover — 只在缺前端产物的检出里走
        pytest.skip("web/dist 不在这份检出里：静态页面无从服务")
    return candidate


def _port(server: KernelServer) -> int:
    return int(server.url.rsplit(":", 1)[1])


def _request(
    server: KernelServer,
    method: str,
    path: str,
    payload: object | None = None,
    *,
    token: bool = True,
    bearer: str | None = None,
    headers: dict[str, str] | None = None,
) -> tuple[int, dict[str, object] | bytes, dict[str, str]]:
    conn = http.client.HTTPConnection("127.0.0.1", _port(server), timeout=5)
    body = None
    merged = {"Content-Type": "application/json"}
    if bearer is not None:
        merged["Authorization"] = f"Bearer {bearer}"
    elif token:
        merged["Authorization"] = f"Bearer {server.token}"
    if headers:
        merged.update(headers)
    if payload is not None:
        body = json.dumps(payload).encode("utf-8")
    try:
        conn.request(method, path, body=body, headers=merged)
        response = conn.getresponse()
        raw = response.read()
        response_headers = {k.lower(): v for k, v in response.getheaders()}
        parsed: object
        if raw and "json" in response_headers.get("content-type", ""):
            parsed = json.loads(raw)
        else:
            parsed = raw
        return response.status, parsed, response_headers
    finally:
        conn.close()


def _mint(server: KernelServer, subject: str) -> str:
    """给一个 subject 发一条令牌，返回明文。**身份是服务端给的，不是请求体说的。**"""
    status, payload, _ = _request(
        server,
        "POST",
        "/v1/tokens",
        {"name": f"for-{subject}", "subject": subject, "hours": 24},
    )
    assert status == 201, payload
    assert isinstance(payload, dict)
    secret = payload["secret"]
    assert isinstance(secret, str) and secret.startswith("rt_")
    return secret


def _command(
    command: str, *, user_id: str = "human:web", task_id: str | None = None
) -> dict[str, object]:
    """**外部唯一的输入**：一个 user_id + 一段指令文本。"""
    payload: dict[str, object] = {"user_id": user_id, "command": command}
    if task_id is not None:
        payload["task_id"] = task_id
    return payload


def test_health_requires_token(server: KernelServer) -> None:
    status, payload, headers = _request(server, "GET", "/v1/health", token=False)

    assert status == 401
    assert headers["www-authenticate"] == "Bearer"
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "unauthorized"


def test_health_returns_contract(server: KernelServer) -> None:
    status, payload, _ = _request(server, "GET", "/v1/health")

    assert status == 200
    assert isinstance(payload, dict)
    assert payload["contract"] == INSTRUCTION_CONTRACT
    assert payload["paths"] == ["docs"]


def test_host_header_is_rejected(server: KernelServer) -> None:
    conn = http.client.HTTPConnection("127.0.0.1", _port(server), timeout=5)
    try:
        conn.putrequest("GET", "/v1/health", skip_host=True)
        conn.putheader("Host", "evil.example")
        conn.putheader("Authorization", f"Bearer {server.token}")
        conn.endheaders()
        response = conn.getresponse()
        payload = json.loads(response.read())
    finally:
        conn.close()

    assert response.status == 403
    assert payload["error"]["code"] == "host_rejected"


def test_origin_is_rejected(server: KernelServer) -> None:
    status, payload, _ = _request(
        server,
        "GET",
        "/v1/health",
        headers={"Origin": "https://evil.example"},
    )

    assert status == 403
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "origin_rejected"


def test_preflight_allows_same_origin(server: KernelServer) -> None:
    status, _, headers = _request(
        server,
        "OPTIONS",
        "/v1/commands",
        token=False,
        headers={"Origin": server.url},
    )

    assert status == 204
    assert headers["access-control-allow-origin"] == server.url


def test_submit_command_then_view(server: KernelServer) -> None:
    status, payload, _ = _request(
        server,
        "POST",
        "/v1/commands",
        _command('write docs/a.md "hello"'),
    )
    assert status == 200
    assert isinstance(payload, dict)
    assert payload["status"] == "ok"

    status, view, _ = _request(server, "GET", "/v1/view?facts=10")
    assert status == 200
    assert isinstance(view, dict)
    assert len(view["snapshots"]) == 2
    assert view["snapshots"][-1]["changes"][0]["path"] == "docs/a.md"


def test_old_instruction_route_is_gone(server: KernelServer) -> None:
    """写入入口**只有一条**：`/v1/instructions` 已删，不再维护第二个形状。"""
    status, payload, _ = _request(
        server,
        "POST",
        "/v1/instructions",
        _command('write docs/a.md "via alias"'),
    )

    assert status == 404
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "not_found"


def test_second_command_reuses_backend_baseline(server: KernelServer) -> None:
    """前端**不送快照**：同一个路径连写两次都成功，基线由后端取。"""
    assert (
        _request(
            server, "POST", "/v1/commands", _command('write docs/a.md "one"')
        )[0]
        == 200
    )
    status, payload, _ = _request(
        server, "POST", "/v1/commands", _command('write docs/a.md "two"')
    )

    assert status == 200
    assert isinstance(payload, dict)
    assert payload["status"] == "ok"


def test_unknown_command_is_400(server: KernelServer) -> None:
    status, payload, _ = _request(
        server, "POST", "/v1/commands", _command("frobnicate docs/a.md")
    )

    assert status == 400
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "unknown_command"


def test_read_command_returns_bytes(server: KernelServer) -> None:
    _request(
        server, "POST", "/v1/commands", _command('write docs/a.md "hello"')
    )

    status, payload, _ = _request(
        server, "POST", "/v1/commands", _command("read docs/a.md")
    )

    assert status == 200
    assert isinstance(payload, dict)
    assert payload["status"] == "ok"
    assert payload["data"] == "hello"


def test_command_without_shell_metacharacters_is_400(server: KernelServer) -> None:
    status, payload, _ = _request(
        server,
        "POST",
        "/v1/commands",
        _command("write docs/a.md x | y"),
    )

    assert status == 400
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "invalid_command"


def test_invalid_envelope_is_400(server: KernelServer) -> None:
    status, payload, _ = _request(
        server, "POST", "/v1/commands", {"source": "human"}
    )

    assert status == 400
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "invalid_request"


# ---------------------------------------------------------------- @from 的两层

def test_a_from_write_over_http(server: KernelServer) -> None:
    """线上形状不变：**正文从不经过 HTTP body**，只送 `@from1=`（06 §4）。"""
    _request(
        server, "POST", "/v1/commands", _command('write docs/a.md "A\nB\n"')
    )
    status, payload, _ = _request(
        server,
        "POST",
        "/v1/commands",
        _command("write docs/m.md @from1=docs/a.md:1-1"),
    )

    assert status == 200
    assert isinstance(payload, dict)
    assert payload["status"] == "ok"

    status, text, _ = _request(
        server, "POST", "/v1/commands", _command("read docs/m.md")
    )
    assert status == 200
    assert isinstance(text, dict)
    assert text["data"] == "A"


@pytest.mark.parametrize(
    "text",
    [
        "write docs/m.md @from0=docs/a.md",             # 序号从 1 开始
        "write docs/m.md @from2=docs/a.md",             # 缺 1
        'write docs/m.md "x" @from1=docs/a.md',        # 正文与 @from 二选一
        "write docs/m.md",                              # 没有正文
    ],
)
def test_from_syntax_errors_are_400_not_denials(
    server: KernelServer, text: str
) -> None:
    """**与快照无关的毛病是传输错误**：`400 invalid_command`。

    它们在上内核之前就被拒了，所以不留一条拒绝记录（`/v1/view` 的 facts 不长）。
    """
    _request(server, "POST", "/v1/commands", _command('write docs/a.md "A"'))
    status, payload, _ = _request(
        server, "POST", "/v1/commands", _command(text)
    )

    assert status == 400
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "invalid_command"


def test_a_from_reference_that_does_not_exist_is_a_denial(
    server: KernelServer,
) -> None:
    """**要与快照对照才知道的毛病是拒绝**：`200` + `denied` + 机器可读的 `reason`。

    它与 `400` 的分界是"改指令"还是"改指令"——但一个进得了内核、留得下对账
    痕迹，一个连门都没进。用户要"每一步能复原"，这两类不能混。
    """
    status, payload, _ = _request(
        server,
        "POST",
        "/v1/commands",
        _command("write docs/m.md @from1=docs/nope.md"),
    )

    assert status == 200
    assert isinstance(payload, dict)
    assert payload["status"] == "denied"
    assert payload["reason"] == "path_not_found"


def test_read_snapshot_file(server: KernelServer) -> None:
    _request(
        server, "POST", "/v1/commands", _command('write docs/a.md "hello"')
    )
    status, view, _ = _request(server, "GET", "/v1/view")
    assert isinstance(view, dict)
    current = view["current"]

    status, body, headers = _request(
        server, "GET", f"/v1/snapshots/{current}/files/docs/a.md"
    )
    assert status == 200
    assert body == b"hello"
    assert "text/plain" in headers["content-type"]


def test_task_endpoint_and_execution_in_view(server: KernelServer) -> None:
    status, task, _ = _request(
        server, "POST", "/v1/tasks", {"name": "debug"}
    )
    assert status == 200
    assert isinstance(task, dict)
    task_id = task["task_id"]
    assert task_id.startswith("task_")

    status, result, _ = _request(
        server,
        "POST",
        "/v1/commands",
        _command('write docs/a.md "hello"', task_id=task_id),
    )
    assert status == 200
    assert isinstance(result, dict)
    assert result["status"] == "ok"
    assert result["execution_id"].startswith("exec_")

    status, view, _ = _request(server, "GET", "/v1/view")
    assert status == 200
    assert isinstance(view, dict)
    assert view["tasks"][0]["task_id"] == task_id
    assert view["tasks"][0]["status"] == "succeeded"
    assert view["executions"][-1]["execution_id"] == result["execution_id"]


def test_denied_execution_is_task_failure(server: KernelServer) -> None:
    status, task, _ = _request(server, "POST", "/v1/tasks", {"name": "test"})
    assert isinstance(task, dict)
    payload = _command(
        'write docs/a.md "hello"',
        user_id="human:nobody",
        task_id=task["task_id"],
    )

    status, result, _ = _request(
        server,
        "POST",
        "/v1/commands",
        payload,
        bearer=_mint(server, "human:nobody"),
    )
    assert status == 200
    assert isinstance(result, dict)
    assert result["status"] == "denied"
    assert result["execution_id"].startswith("exec_")

    status, view, _ = _request(server, "GET", "/v1/view")
    assert isinstance(view, dict)
    assert view["tasks"][0]["status"] == "failed"
    assert view["executions"][-1]["status"] == "denied"


def test_task_detail_and_execution_audit(server: KernelServer) -> None:
    _, task, _ = _request(server, "POST", "/v1/tasks", {"name": "audit"})
    assert isinstance(task, dict)
    payload = _command(
        'write docs/a.md "secret"',
        user_id="human:nobody",
        task_id=task["task_id"],
    )
    _, result, _ = _request(
        server,
        "POST",
        "/v1/commands",
        payload,
        bearer=_mint(server, "human:nobody"),
    )
    assert isinstance(result, dict)

    status, detail, _ = _request(
        server, "GET", f"/v1/tasks/{task['task_id']}"
    )
    assert status == 200
    assert isinstance(detail, dict)
    assert detail["task"]["executions"] == 1
    assert detail["executions"][0]["status"] == "denied"

    status, audit, _ = _request(
        server, "GET", f"/v1/executions/{result['execution_id']}"
    )
    assert status == 200
    assert isinstance(audit, dict)
    instruction = audit["execution"]["instruction"]
    assert instruction["command"] == 'write docs/a.md "secret"'
    assert instruction["arguments"] == {"data": "secret"}
    assert instruction["task_id"] == task["task_id"]


def test_unknown_task_or_execution_is_404(server: KernelServer) -> None:
    status, payload, _ = _request(server, "GET", "/v1/tasks/task_missing")
    assert status == 404
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "not_found"

    status, payload, _ = _request(
        server, "GET", "/v1/executions/exec_missing"
    )
    assert status == 404
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "not_found"


def test_export_snapshot_to_state_exports(tmp_path: Path) -> None:
    pytest.importorskip("dulwich")
    if shutil.which("git") is None:
        pytest.skip("git CLI 不在 PATH")
    _grant(tmp_path)
    running = KernelServer.start(state_dir=tmp_path, paths=("docs/",))
    try:
        _request(
            running,
            "POST",
            "/v1/commands",
            _command('write docs/a.md "forked"'),
        )
        _, view, _ = _request(running, "GET", "/v1/view")
        assert isinstance(view, dict)
        snapshot = view["current"]

        status, payload, _ = _request(
            running,
            "POST",
            f"/v1/snapshots/{snapshot}/exports",
            {"name": "probe"},
        )
        assert status == 200
        assert isinstance(payload, dict)
        assert payload["name"] == "probe"
        assert payload["snapshot_id"] == snapshot
        fork = Path(payload["path"])
        assert fork.parent == (tmp_path / "exports").resolve()
        assert (fork / "docs" / "a.md").read_text(encoding="utf-8") == "forked"

        # 同一快照再 fork 一次：默认名不能和上一次撞。
        status, second, _ = _request(
            running, "POST", f"/v1/snapshots/{snapshot}/exports", {}
        )
        assert status == 200
        assert isinstance(second, dict)
        assert second["name"] != "probe"
        assert second["name"].startswith("fork-")

        status, payload, _ = _request(
            running, "POST", "/v1/snapshots/nope/forks", {"name": "x"}
        )
        assert status == 404
        assert isinstance(payload, dict)
        assert payload["error"]["code"] == "not_found"

        status, payload, _ = _request(
            running,
            "POST",
            f"/v1/snapshots/{snapshot}/exports",
            {"name": "../../escape"},
        )
        assert status == 400
        assert isinstance(payload, dict)
        assert payload["error"]["code"] == "invalid_request"
    finally:
        running.shutdown()


def test_checkpoint_endpoint(tmp_path: Path) -> None:
    pytest.importorskip("dulwich")
    _grant(tmp_path)
    running = KernelServer.start(state_dir=tmp_path, paths=("docs/",))
    try:
        _request(
            running,
            "POST",
            "/v1/commands",
            _command('write docs/a.md "hello"'),
        )
        status, payload, _ = _request(
            running, "POST", "/v1/checkpoints", {"message": "web"}
        )
        assert status == 200
        assert isinstance(payload, dict)
        assert payload["commit"]
    finally:
        running.shutdown()


def test_read_unknown_snapshot_is_404(server: KernelServer) -> None:
    status, payload, _ = _request(
        server, "GET", "/v1/snapshots/nope/files/docs/a.md"
    )

    assert status == 404
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "not_found"


def test_slow_body_is_408_not_a_hung_thread(
    server: KernelServer, monkeypatch: pytest.MonkeyPatch
) -> None:
    monkeypatch.setattr("reassay.kernel.server._Handler.timeout", 0.5)
    conn = http.client.HTTPConnection("127.0.0.1", _port(server), timeout=5)
    try:
        conn.putrequest("POST", "/v1/commands")
        conn.putheader("Authorization", f"Bearer {server.token}")
        conn.putheader("Content-Type", "application/json")
        conn.putheader("Content-Length", "10")
        conn.endheaders()
        # 故意不发 body：服务端必须自己超时，而不是永久占住线程。
        response = conn.getresponse()
        payload = json.loads(response.read())
    finally:
        conn.close()

    assert response.status == 408
    assert payload["error"]["code"] == "body_timeout"


def test_oversized_body_is_413(server: KernelServer) -> None:
    conn = http.client.HTTPConnection("127.0.0.1", _port(server), timeout=5)
    try:
        conn.putrequest("POST", "/v1/commands")
        conn.putheader("Authorization", f"Bearer {server.token}")
        conn.putheader("Content-Type", "application/json")
        conn.putheader("Content-Length", str(2 * 1024 * 1024))
        conn.endheaders()
        response = conn.getresponse()
        payload = json.loads(response.read())
    finally:
        conn.close()

    assert response.status == 413
    assert payload["error"]["code"] == "too_large"


def test_static_index_injects_token(tmp_path: Path) -> None:
    _grant(tmp_path)
    web = tmp_path / "web"
    web.mkdir()
    (web / "index.html").write_text(
        "<meta name='token' content='__REASSAY_TOKEN__'>", encoding="utf-8"
    )
    running = KernelServer.start(
        state_dir=tmp_path, paths=("docs/",), web_dir=web
    )
    try:
        status, body, _ = _request(running, "GET", "/", token=False)
        assert status == 200
        assert running.token.encode() in body
    finally:
        running.shutdown()


def test_static_preview_alias(tmp_path: Path) -> None:
    _grant(tmp_path)
    web = tmp_path / "web"
    web.mkdir()
    (web / "index.html").write_text("workbench", encoding="utf-8")
    (web / "preview.html").write_text("preview skeleton", encoding="utf-8")
    running = KernelServer.start(
        state_dir=tmp_path, paths=("docs/",), web_dir=web
    )
    try:
        status, body, _ = _request(running, "GET", "/preview", token=False)
        assert status == 200
        assert body == b"preview skeleton"
        status, body, _ = _request(running, "GET", "/preview/", token=False)
        assert status == 200
        assert body == b"preview skeleton"
    finally:
        running.shutdown()


def test_static_brief_injects_token(tmp_path: Path) -> None:
    _grant(tmp_path)
    web = tmp_path / "web"
    web.mkdir()
    (web / "index.html").write_text("workbench", encoding="utf-8")
    (web / "brief.html").write_text(
        "<meta name='reassay-token' content='__REASSAY_TOKEN__'>",
        encoding="utf-8",
    )
    running = KernelServer.start(
        state_dir=tmp_path, paths=("docs/",), web_dir=web
    )
    try:
        status, body, _ = _request(running, "GET", "/brief", token=False)
        assert status == 200
        assert running.token.encode() in body
        status, body, _ = _request(running, "GET", "/brief/", token=False)
        assert status == 200
        assert running.token.encode() in body
    finally:
        running.shutdown()


def test_static_assay_prototype(tmp_path: Path) -> None:
    _grant(tmp_path)
    web = tmp_path / "web"
    web.mkdir()
    (web / "index.html").write_text("workbench", encoding="utf-8")
    (web / "assay.html").write_text(
        "<!doctype html><title>Assay prototype</title>", encoding="utf-8"
    )
    running = KernelServer.start(
        state_dir=tmp_path, paths=("docs/",), web_dir=web
    )
    try:
        status, body, _ = _request(running, "GET", "/assay", token=False)
        assert status == 200
        assert b"Assay prototype" in body
        status, body, _ = _request(running, "GET", "/assay/", token=False)
        assert status == 200
        assert b"Assay prototype" in body
    finally:
        running.shutdown()


# ---------------------------------------------------------------- 按时间定位（06 §10）

def test_a_snapshot_carries_its_time(server: KernelServer) -> None:
    """`/v1/view` 的快照行带 `at`。**这是"给快照要时间"那一半。**"""
    _request(server, "POST", "/v1/commands", _command('write docs/a.md "x"'))
    status, view, _ = _request(server, "GET", "/v1/view")
    assert status == 200
    assert isinstance(view, dict)
    rows = view["snapshots"]
    assert isinstance(rows, list)
    assert all(isinstance(row["at"], (int, float)) for row in rows)


def test_snapshot_at_a_moment(server: KernelServer) -> None:
    """`GET /v1/snapshots/at?when=`：**给时刻要快照**。"""
    _request(server, "POST", "/v1/commands", _command('write docs/a.md "x"'))
    status, payload, _ = _request(server, "GET", "/v1/snapshots/at?when=1e9")
    assert status == 200
    assert isinstance(payload, dict)
    assert payload["snapshot_id"] == _request(server, "GET", "/v1/view")[1]["current"]


def test_snapshot_at_accepts_iso(server: KernelServer) -> None:
    status, payload, _ = _request(
        server, "GET", "/v1/snapshots/at?when=2026-10-31T11:35:00"
    )
    assert status == 200
    assert isinstance(payload, dict)
    assert "snapshot_id" in payload


def test_snapshot_at_needs_a_time(server: KernelServer) -> None:
    status, payload, _ = _request(server, "GET", "/v1/snapshots/at")
    assert status == 400
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "invalid_request"


def test_a_time_window_lists_snapshots(server: KernelServer) -> None:
    """`GET /v1/snapshots?since=&until=`：**时间窗里的每一条**。"""
    _request(server, "POST", "/v1/commands", _command('write docs/a.md "1"'))
    _request(server, "POST", "/v1/commands", _command('write docs/a.md "2"'))
    status, payload, _ = _request(
        server, "GET", "/v1/snapshots?since=0&until=1e9"
    )
    assert status == 200
    assert isinstance(payload, dict)
    assert payload["count"] == 3  # 空快照 + 两次写
    assert payload["snapshots"][-1]["ordinal"] == 2


# ---------------------------------------------------------------- 身份


def test_the_web_token_is_reused_across_restarts(tmp_path: Path) -> None:
    """重启不该让浏览器里已经打开的页面失效，也不该每次多一行令牌。"""
    _grant(tmp_path)
    first = KernelServer.start(
        state_dir=tmp_path, paths=("docs/",), clock=lambda: 100.0
    )
    token = first.token
    first.shutdown()

    second = KernelServer.start(
        state_dir=tmp_path, paths=("docs/",), clock=lambda: 100.0
    )
    try:
        assert second.token == token
        rows = [
            json.loads(line)
            for line in (tmp_path / "tokens.jsonl").read_text(encoding="utf-8").splitlines()
            if line.strip()
        ]
        assert [row["kind"] for row in rows] == ["token"]
        assert rows[0]["subject"] == "human:web"
    finally:
        second.shutdown()


def test_a_minted_model_token_acts_as_the_model(server: KernelServer) -> None:
    secret = _mint(server, "model:planner")

    status, me, _ = _request(server, "GET", "/v1/me", bearer=secret)
    assert status == 200
    assert isinstance(me, dict)
    assert me["subject"] == "model:planner"
    assert me["administrator"] is False

    status, result, _ = _request(
        server,
        "POST",
        "/v1/commands",
        _command('write docs/a.md "x"', user_id="model:planner"),
        bearer=secret,
    )
    assert status == 200
    assert isinstance(result, dict)
    assert result["status"] == "denied"  # 模型没有 grant


def test_a_revoked_token_is_rejected(server: KernelServer) -> None:
    secret = _mint(server, "model:planner")
    status, listed, _ = _request(server, "GET", "/v1/tokens")
    assert isinstance(listed, dict)
    token_id = [
        row["token_id"] for row in listed["tokens"] if row["subject"] == "model:planner"
    ][0]

    status, _, _ = _request(server, "POST", f"/v1/tokens/{token_id}/revoke")
    assert status == 200

    status, payload, headers = _request(server, "GET", "/v1/me", bearer=secret)
    assert status == 401
    assert headers["www-authenticate"] == "Bearer"


def test_claiming_another_subject_in_the_body_is_403(server: KernelServer) -> None:
    secret = _mint(server, "model:planner")

    status, payload, _ = _request(
        server,
        "POST",
        "/v1/commands",
        _command('write docs/a.md "x"', user_id="human:web"),
        bearer=secret,
    )

    assert status == 403
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "subject_mismatch"


def test_grants_over_http_round_trip(server: KernelServer) -> None:
    status, created, _ = _request(
        server,
        "POST",
        "/v1/grants",
        {
            "subject": "model:planner",
            "capability": "write",
            "paths": ["docs/"],
            "hours": 1,
        },
    )
    assert status == 201
    assert isinstance(created, dict)
    assert created["active"] is True

    status, listed, _ = _request(server, "GET", "/v1/grants")
    assert status == 200
    assert isinstance(listed, dict)
    # 夹具里还有一条 human:web 的 write 授权，所以是 2 条。
    assert listed["count"] == 2
    assert {row["grant_id"] for row in listed["grants"]} >= {created["grant_id"]}

    # 读授权表对模型也开放：它需要知道"我被允许做什么"，但发不了新的。
    model = _mint(server, "model:planner")
    status, _, _ = _request(server, "GET", "/v1/grants", bearer=model)
    assert status == 200
    status, payload, _ = _request(
        server,
        "POST",
        "/v1/grants",
        {"subject": "model:planner", "capability": "write", "paths": ["/"]},
        bearer=model,
    )
    assert status == 403
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "not_an_administrator"


def test_search_over_http_finds_written_content(server: KernelServer) -> None:
    _request(server, "POST", "/v1/commands", _command('write docs/a.md "zebra crossing"'))

    status, payload, _ = _request(server, "GET", "/v1/search?q=zebra")

    assert status == 200
    assert isinstance(payload, dict)
    assert payload["count"] == 1
    assert payload["hits"][0]["path"] == "docs/a.md"
    assert payload["hits"][0]["tick"] >= 0


def test_search_rejects_an_empty_query(server: KernelServer) -> None:
    status, payload, _ = _request(server, "GET", "/v1/search?q=")

    assert status == 400
    assert isinstance(payload, dict)
    assert payload["error"]["code"] == "invalid_request"


# ---------------------------------------------------------------- 静态页面

#: 每一张脸各自的 HTML 与路由。**三张脸共用一个检查**：它们的失效方式
#: 完全一样（没有 `web/dist` 就 404），分开写只会让同一处漂移三遍。
_SERVED_FACES = (
    ("/authority", "authority.html"),
    ("/search", "search.html"),
    ("/assay", "assay.html"),
)


@pytest.mark.parametrize(("route", "page"), _SERVED_FACES)
def test_each_face_is_served_with_the_token(tmp_path: Path, route: str, page: str) -> None:
    """**真页面、真注入**：路由要服务出仓库里构建好的那一份 HTML，
    并且把服务端的 token 注进去（前端拿不到 token 就连不上内核）。

    不用 `server` fixture：那条路径依赖 `_default_web_dir()` 的布局猜测，
    在变异沙箱里猜不准（源码在 `mutants/`，`web/` 在外层）。这里**显式**
    指到仓库的 `web/dist`——`mutate_all.sh` 用 mutmut 的 `also_copy` 把
    `web/` 一并带进沙箱，所以这条在变异轮里同样能跑，而不是被跳过。
    """
    web = _built_web()
    _grant(tmp_path)
    running = KernelServer.start(
        state_dir=tmp_path, paths=("docs/",), web_dir=web, clock=lambda: 100.0
    )
    try:
        status, body, headers = _request(running, "GET", route, token=False)
        assert status == 200
        assert "text/html" in headers["content-type"]
        assert isinstance(body, bytes)
        assert running.token.encode() in body
        # 页面要真的来自那份构建产物，不是某个兜底 HTML。
        shipped = (web / page).read_bytes()
        assert len(body) >= len(shipped)
    finally:
        running.shutdown()
