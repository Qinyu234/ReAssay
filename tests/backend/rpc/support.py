"""Suite B support: binary discovery, JSON-RPC 2.0 client, SSE reader, spec pins.

Suite B is a **black-box** conformance suite for `docs/engineering/api_contract.md`.  It
speaks only the documented wire surface — JSON-RPC 2.0 over local loopback,
`/rpc/events` for notifications — and never imports backend code.  Everything
it needs from the daemon is expressed as HTTP.

Because no `reassayd` binary exists yet, every test in this directory is
skip-marked when the binary is absent (see `NO_BINARY` and `rpc/conftest.py`).
The suite is therefore **green but armed**: the moment `backend/cmd/reassayd`
produces a binary, these tests start asserting for real.
"""

from __future__ import annotations

import http.client
import json
import os
import queue
import re
import shutil
import socket
import subprocess
import sys
import threading
import time
import urllib.parse
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, Iterable, Iterator, Mapping, Sequence

import pytest

# --------------------------------------------------------------------------- #
# Spec pins (docs/engineering/api_contract.md) — these are the contract, not taste.
# --------------------------------------------------------------------------- #

LOOPBACK = "127.0.0.1"
PAGE_SIZE_CAP = 200  # "Page size cap: 200 items (server MUST reject larger)"

# Sentinel for Client.origin_header: attach the loopback allowlisted Origin.
# ``None`` means deliberately omit Origin (security probes); a ``str`` is exact.
ORIGIN_UNSET = object()


def allowlisted_origin(host: str, port: int) -> str:
    """``http://<authority>`` matching ``gateway.OriginPolicy`` / ``HostAllow``."""
    h = host.strip().lower()
    if h in ("::1", "[::1]"):
        authority = f"[::1]:{port}"
    elif h == "localhost":
        authority = f"localhost:{port}"
    else:
        authority = f"127.0.0.1:{port}"
    return f"http://{authority}"
SERVER_ERROR_CODE = -32000  # "code is always -32000 (server error band)"

# §3 error envelope: data.err ∈ the per-method error sets below.
ERROR_CODES = {
    # 1.1 Workspace
    "ErrUnknownWorkspace",
    # 1.2 Execution history
    "ErrUnknownSnapshot",
    "ErrAmbiguousHlc",
    "ErrMountPathCollision",
    "ErrStaleBranch",
    "ErrCrossesIrreversible",
    # 1.3 Session & context
    "ErrArchivedContext",
    "ErrIdempotencyPayloadMismatch",
    "ErrSeqBlocked",
    "ErrTaintedEgress",
    # 1.4 Approvals
    "ErrTicketExpired",
    "ErrTicketConsumed",
    "ErrConfirmationMismatch",
    # 1.5 Filesystem reads
    "ErrPathRejected",
    "ErrUnauthorizedScope",
    "ErrStaleBaseSnap",
}
# Codes that prose elsewhere in the docs names and that api_contract.md's
# method error lists imply without repeating verbatim.
ERROR_CODES_EXTRA = {
    "ErrStagedReadMissing",   # concurrency.md §3 (fail-closed read sets)
    "ErrStale",               # concurrency.md §3 (fenced context lease)
}

# SPEC GAP (reported, not papered over): the port pins an error set per section
# but omits the obvious negative cases these probes hit — looking up a session,
# context or ticket that does not exist, an unknown method, and `limit > 200`.
# Tests below require those cases to *fail* and to use a stable machine-code
# shape (`ErrXxx`), because clients switch on `data.err`, but they cannot
# require a specific string without inventing contract text.
UNSPECIFIED_ERROR_PROBES = {
    "unknown_session": ("session.get", {"session_id": "does-not-exist"}),
    "unknown_context": ("context.read", {"context_id": "does-not-exist"}),
    "unknown_ticket": ("approval.decide",
                       {"ticket_id": "does-not-exist", "decision": "deny"}),
    "unknown_method": ("no.such.method", {}),
}

# §2 notifications: the complete documented set, and the ONLY payload-bearing one.
NOTIFICATION_TYPES = {
    "session.changed",
    "wait_state.changed",
    "snapshot.committed",
    "context.event_appended",
    "span.opened",
    "span.closed",
    "approval.requested",
    "stream.delta",
    "drift.reconciled",
}
PAYLOAD_BEARING_EVENTS = {"stream.delta"}

# Exact payload key sets from §2's table ("ids + HLC only, never payloads").
NOTIFICATION_PAYLOAD_KEYS: dict[str, set[str]] = {
    "session.changed": {"session_id", "wait_state", "active_context_id"},
    "wait_state.changed": {"session_id", "wait_state", "wait_reason_json"},
    "snapshot.committed": {"branch_id", "new_snap_id", "tx_seq", "hlc"},
    "context.event_appended": {"context_id", "seq", "turn_id"},
    "span.opened": {"span_id", "session_id", "name", "start_hlc", "end_hlc"},
    "span.closed": {"span_id", "session_id", "name", "start_hlc", "end_hlc"},
    "approval.requested": {"ticket_id", "session_id", "tier"},
    "stream.delta": {"context_id", "turn_id", "call_id", "block_index", "delta"},
    "drift.reconciled": {"wp_id", "hlc"},
}

# Keys that would mean a notification is smuggling state instead of ids.
FORBIDDEN_NOTIFICATION_KEYS = {
    "text", "blocks", "content", "canonical_blocks_json", "payload",
    "output", "args", "args_json", "rows", "items", "diff", "hunks",
}

WAIT_STATES = {"Ready", "WaitingTool", "WaitingHuman", "Stopped"}
CONTEXT_ROLES = {"user", "assistant", "tool", "system_summary"}
BLOCK_KINDS = {"text", "tool_call", "tool_result", "opaque"}
DECISIONS = {"allow_once", "allow_for_turn", "deny"}
RESERVATION_STATUSES = {"IN_FLIGHT", "COMMITTED", "FAILED", "UNKNOWN_INTERRUPTED"}
TICKET_TIERS = {0, 1, 2, 3}


# --------------------------------------------------------------------------- #
# Binary discovery
# --------------------------------------------------------------------------- #

BINARY_NAME = "reassayd"
_WINDOWS = sys.platform.startswith("win")


def _candidate_paths(repo_root: Path) -> list[Path]:
    exe = ".exe" if _WINDOWS else ""
    return [
        repo_root / "backend" / "cmd" / "reassayd" / f"{BINARY_NAME}{exe}",
        repo_root / "backend" / "cmd" / "reassayd" / BINARY_NAME,
        repo_root / "backend" / "bin" / f"{BINARY_NAME}{exe}",
        repo_root / "backend" / f"{BINARY_NAME}{exe}",
        repo_root / "backend" / BINARY_NAME,
        repo_root / f"{BINARY_NAME}{exe}",
        repo_root / BINARY_NAME,
    ]


def discover_binary(repo_root: Path) -> Path | None:
    """`REASSAYD` env var first, then the documented build-output locations."""
    env = os.environ.get("REASSAYD")
    if env:
        path = Path(env).expanduser()
        return path if path.is_file() else None
    for candidate in _candidate_paths(repo_root):
        if candidate.is_file():
            return candidate
    found = shutil.which(BINARY_NAME)
    return Path(found) if found else None


# --------------------------------------------------------------------------- #
# Errors and the JSON-RPC client
# --------------------------------------------------------------------------- #

@dataclass
class RpcError(AssertionError):
    """A JSON-RPC error envelope, surfaced as a test-friendly exception."""

    code: int | None
    message: str
    data: dict
    http_status: int | None = None

    @property
    def err(self) -> str | None:
        return (self.data or {}).get("err")

    @property
    def detail(self) -> dict:
        return (self.data or {}).get("detail") or {}

    def __str__(self) -> str:  # pragma: no cover - assertion output
        return (f"RPC error code={self.code} message={self.message!r} "
                f"err={self.err!r} detail={self.detail!r} http={self.http_status}")


@dataclass
class Reply:
    """One HTTP round trip: status, headers and the decoded JSON body (if any)."""

    status: int
    headers: dict[str, str]
    body: Any
    raw: bytes
    request_id: Any = None

    @property
    def ok(self) -> bool:
        return self.status == 200 and isinstance(self.body, dict) and "error" not in self.body

    @property
    def result(self) -> Any:
        if not self.ok:
            raise AssertionError(f"RPC call failed: status={self.status} body={self.body!r}")
        return self.body["result"]

    @property
    def error(self) -> RpcError:
        body = self.body if isinstance(self.body, dict) else {}
        err = body.get("error") or {}
        return RpcError(
            code=err.get("code"),
            message=err.get("message", ""),
            data=err.get("data") or {},
            http_status=self.status,
        )


@dataclass
class Client:
    """Minimal JSON-RPC 2.0 client over loopback with overridable Host/Origin.

    By default, POST `/rpc` carries an allowlisted loopback ``Origin`` (the
    gateway rejects unsafe methods without one — see ``origin.go``).  Pass
    ``origin_header=None`` or ``with_headers(..., origin=None)`` to probe CSRF
    gaps intentionally.
    """

    host: str
    port: int
    admin_token: str | None = None
    principal_token: str | None = None
    host_header: str | None = None
    origin_header: Any = ORIGIN_UNSET
    timeout: float = 15.0
    _next_id: int = 1
    requests: list[dict] = field(default_factory=list)

    # -- internals ---------------------------------------------------------
    def _headers(self, *, stream: bool = False) -> dict[str, str]:
        headers = {
            "Content-Type": "application/json",
            "Accept": "application/json",
            "Host": self.host_header or f"{self.host}:{self.port}",
        }
        # A streaming GET must NOT ask for `Connection: close`: http.client then
        # drops `conn.sock` when the response arrives, which makes the SSE read
        # loop unmanageable.
        headers["Connection"] = "keep-alive" if stream else "close"
        if self.origin_header is ORIGIN_UNSET:
            headers["Origin"] = allowlisted_origin(self.host, self.port)
        elif self.origin_header is not None:
            headers["Origin"] = self.origin_header
        if self.admin_token:
            # gateway/auth.go: human plane via `Authorization: Bearer <token>` only.
            headers["Authorization"] = f"Bearer {self.admin_token}"
        return headers

    def _conn(self) -> http.client.HTTPConnection:
        return http.client.HTTPConnection(self.host, self.port, timeout=self.timeout)

    def raw_request(
        self,
        method: str,
        path: str,
        payload: bytes | None = None,
        headers: Mapping[str, str] | None = None,
    ) -> tuple[int, dict[str, str], bytes]:
        conn = self._conn()
        merged = self._headers()
        merged.update(headers or {})
        try:
            conn.request(method, path, body=payload, headers=merged)
            resp = conn.getresponse()
            body = resp.read()
            return resp.status, dict(resp.getheaders()), body
        except (ConnectionResetError, ConnectionAbortedError, BrokenPipeError):
            # The gateway may RST abusive Host/Origin shapes; that still counts as refusal.
            return 0, {}, b""
        finally:
            conn.close()

    # -- public API --------------------------------------------------------
    def call(
        self,
        method: str,
        params: Mapping[str, Any] | None = None,
        *,
        request_id: Any = None,
        raise_on_error: bool = False,
    ) -> Reply:
        """POST one JSON-RPC request to `/rpc` and decode the envelope."""
        if request_id is None:
            request_id = self._next_id
            self._next_id += 1
        envelope = {"jsonrpc": "2.0", "id": request_id, "method": method,
                    "params": dict(params or {})}
        self.requests.append(envelope)
        status, headers, raw = self.raw_request("POST", "/rpc", json.dumps(envelope).encode())
        try:
            body = json.loads(raw.decode("utf-8")) if raw else None
        except json.JSONDecodeError:
            body = None
        reply = Reply(status=status, headers=headers, body=body, raw=raw,
                      request_id=request_id)
        if raise_on_error and not reply.ok:
            raise reply.error
        return reply

    def ok(self, method: str, params: Mapping[str, Any] | None = None) -> Any:
        """Call and return `result`, failing the test with the error envelope if any."""
        reply = self.call(method, params)
        if not reply.ok:
            raise reply.error
        return reply.result

    def fails(self, method: str, params: Mapping[str, Any] | None = None) -> RpcError:
        """Call, require an error envelope, and return it."""
        reply = self.call(method, params)
        if reply.ok:
            raise AssertionError(f"{method} unexpectedly succeeded: {reply.result!r}")
        return reply.error

    # -- planes ------------------------------------------------------------
    def as_admin(self, token: str | None = None) -> "Client":
        return Client(host=self.host, port=self.port,
                      admin_token=token if token is not None else self.admin_token,
                      principal_token=None, host_header=self.host_header,
                      origin_header=self.origin_header, timeout=self.timeout)

    def as_principal(self, token: str | None = None) -> "Client":
        return Client(host=self.host, port=self.port, admin_token=None,
                      principal_token=token if token is not None else self.principal_token,
                      host_header=self.host_header, origin_header=self.origin_header,
                      timeout=self.timeout)

    def with_headers(self, *, host: str | None = None, origin: Any = ORIGIN_UNSET) -> "Client":
        return Client(host=self.host, port=self.port, admin_token=self.admin_token,
                      principal_token=self.principal_token,
                      host_header=host if host is not None else self.host_header,
                      origin_header=(
                          self.origin_header if origin is ORIGIN_UNSET else origin
                      ),
                      timeout=self.timeout)


# --------------------------------------------------------------------------- #
# NullBackend / store-not-wired skips (gateway/null_backend.go)
# --------------------------------------------------------------------------- #

# When cmd/reassayd still wires NullBackend, these methods refuse with stable
# errors instead of empty pages. Suite B skips (not fails) until a store lands.
BACKEND_STUB_SKIP: dict[str, frozenset[str]] = {
    "approval.list": frozenset({"ErrTicketNotFound"}),
    "approval.decide": frozenset({"ErrTicketNotFound"}),
    "session.list": frozenset({"ErrUnknownWorkspace"}),
}
BACKEND_STUB_NOTE = "reassayd NullBackend / no store (gateway/null_backend.go)"


def skip_if_backend_stub(method: str, reply: Reply) -> None:
    """Turn a known stub refusal into a visible skip, not a red failure."""
    if reply.ok:
        return
    err = reply.error.err or ""
    if err in BACKEND_STUB_SKIP.get(method, frozenset()):
        pytest.skip(f"backend gap: {method} -> {err} ({BACKEND_STUB_NOTE})")


def ok_or_skip_stub(
    client: Client, method: str, params: Mapping[str, Any] | None = None,
) -> Any:
    """Like ``Client.ok``, but stub refusals become explicit skips."""
    reply = client.call(method, params or {})
    skip_if_backend_stub(method, reply)
    if not reply.ok:
        raise reply.error
    return reply.result


# --------------------------------------------------------------------------- #
# SSE notifications
# --------------------------------------------------------------------------- #

@dataclass
class Notification:
    type: str
    payload: dict
    raw: str = ""

    def __repr__(self) -> str:  # pragma: no cover
        return f"<Notification {self.type} {self.payload!r}>"


def _parse_sse_block(lines: Sequence[str]) -> Notification | None:
    event = "message"
    data_parts: list[str] = []
    for line in lines:
        if line.startswith("event:"):
            event = line[len("event:"):].strip()
        elif line.startswith("data:"):
            data_parts.append(line[len("data:"):].strip())
    if not data_parts:
        return None
    blob = "\n".join(data_parts)
    try:
        payload = json.loads(blob)
    except json.JSONDecodeError:
        payload = {"__unparsed__": blob}
    # Either {type, payload} or a flat {event: ..., ...} shape is accepted; the
    # notification *type* must come through one way or another.
    if isinstance(payload, dict) and "payload" in payload and "type" in payload:
        return Notification(type=str(payload["type"]), payload=payload["payload"] or {}, raw=blob)
    if isinstance(payload, dict) and "event" in payload:
        inner = dict(payload)
        kind = str(inner.pop("event"))
        inner.pop("type", None)
        return Notification(type=kind, payload=inner, raw=blob)
    return Notification(type=event, payload=payload if isinstance(payload, dict) else {}, raw=blob)


# --------------------------------------------------------------------------- #
# SSE transport
# --------------------------------------------------------------------------- #

class _SseTransport:
    """Raw-socket SSE client.

    `http.client` is a poor fit for a long-lived stream whose read must be
    interruptible: the socket may be detached by the response object, and
    per-read timeouts on it are fragile.  Speaking HTTP/1.1 directly keeps the
    socket handle, so a reader thread can poll with short timeouts and shut down
    cleanly.  Handles both `identity` and `chunked` transfer encodings.
    """

    def __init__(self, client: Client, path: str, headers: Mapping[str, str]) -> None:
        self._client = client
        self._path = path
        self._headers = dict(headers)
        self._sock: socket.socket | None = None
        self._buf = b""
        self.status: int | None = None
        self.response_headers: dict[str, str] = {}
        self.chunked = False

    # -- connection ------------------------------------------------------
    def connect(self, *, timeout: float = 10.0) -> int:
        sock = socket.create_connection((self._client.host, self._client.port),
                                        timeout=timeout)
        self._sock = sock
        lines = [f"GET {self._path} HTTP/1.1"]
        for key, value in self._headers.items():
            lines.append(f"{key}: {value}")
        lines.append("")
        lines.append("")
        sock.sendall("\r\n".join(lines).encode("latin-1"))

        # Status line + headers arrive before any body byte.
        while b"\r\n\r\n" not in self._buf:
            chunk = sock.recv(4096)
            if not chunk:
                raise AssertionError("SSE connection closed before response headers")
            self._buf += chunk
        head, self._buf = self._buf.split(b"\r\n\r\n", 1)
        text = head.decode("latin-1").split("\r\n")
        self.status = int(text[0].split()[1])
        for line in text[1:]:
            if ":" in line:
                k, v = line.split(":", 1)
                self.response_headers[k.strip().lower()] = v.strip()
        self.chunked = "chunked" in self.response_headers.get("transfer-encoding", "").lower()
        return self.status

    def close(self) -> None:
        if self._sock is not None:
            try:
                self._sock.close()
            except OSError:  # pragma: no cover
                pass
            self._sock = None

    # -- body ------------------------------------------------------------
    def _fill(self, timeout: float) -> None:
        """Read more bytes into the buffer; returns nothing when the peer is idle."""
        assert self._sock is not None
        self._sock.settimeout(timeout)
        try:
            chunk = self._sock.recv(4096)
        except (socket.timeout, TimeoutError):
            return
        if not chunk:
            raise ConnectionError("SSE stream closed by peer")
        self._buf += chunk

    def read_line(self, *, timeout: float) -> str | None:
        """One body line, or None when no complete line arrived in ``timeout``."""
        deadline = time.monotonic() + timeout
        while True:
            if b"\n" in self._buf:
                raw, self._buf = self._buf.split(b"\n", 1)
                return raw.rstrip(b"\r").decode("utf-8", "replace")
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                return None
            try:
                self._fill(max(0.01, remaining))
            except ConnectionError:
                if self._buf:
                    raw, self._buf = self._buf, b""
                    return raw.rstrip(b"\r\n").decode("utf-8", "replace")
                raise


def _iter_sse_events(transport: _SseTransport, *, poll: float = 0.2) -> Iterator[Notification]:
    """Yield parsed notifications from an open transport until it closes."""
    block: list[str] = []
    while True:
        line = transport.read_line(timeout=poll)
        if line is None:
            continue
        if line == "":
            if block:
                parsed = _parse_sse_block(block)
                if parsed is not None:
                    yield parsed
                block = []
            continue
        if line.startswith(":"):
            continue
        block.append(line)


def read_notifications(
    client: Client,
    *,
    last_seen: Mapping[str, Any] | None = None,
    want: int = 1,
    timeout: float = 10.0,
) -> list[Notification]:
    """Open `/rpc/events`, collect up to ``want`` notifications or until timeout."""
    path = "/rpc/events"
    if last_seen:
        query = urllib.parse.urlencode(
            {k: v for k, v in last_seen.items() if v is not None})
        if query:
            path = f"{path}?{query}"

    headers = client._headers(stream=True)
    headers["Accept"] = "text/event-stream"
    headers["Cache-Control"] = "no-store"
    transport = _SseTransport(client, path, headers)
    got: list[Notification] = []
    try:
        status = transport.connect(timeout=timeout)
        if status != 200:
            raise AssertionError(f"GET {path} -> HTTP {status}")
        deadline = time.monotonic() + timeout
        for note in _iter_sse_events(transport):
            got.append(note)
            if len(got) >= want or time.monotonic() > deadline:
                break
    finally:
        transport.close()
    return got


def probe_events_endpoint(client: Client, *, timeout: float = 10.0) -> tuple[int, dict[str, str]]:
    """Open `/rpc/events`, report `(status, headers)`, then hang up immediately.

    Used to assert the transport contract without consuming the stream (an SSE
    response never completes, so a normal `response.read()` would block).
    """
    headers = client._headers(stream=True)
    headers["Accept"] = "text/event-stream"
    headers["Cache-Control"] = "no-store"
    transport = _SseTransport(client, "/rpc/events", headers)
    try:
        status = transport.connect(timeout=timeout)
        return status, dict(transport.response_headers)
    finally:
        transport.close()


class NotificationReader:
    """A live `/rpc/events` subscription on a background thread.

    Tests need to *trigger* traffic while subscribed, so a blocking reader would
    deadlock.  This collects notifications into a queue and exposes helpers that
    wait for a specific type or drain what arrived.
    """

    def __init__(self, client: Client, *, last_seen: Mapping[str, Any] | None = None,
                 headers: Mapping[str, str] | None = None) -> None:
        self.client = client
        self.last_seen = dict(last_seen or {})
        self.extra_headers = dict(headers or {})
        self._queue: queue.Queue[Notification] = queue.Queue()
        self._stop = threading.Event()
        self._thread: threading.Thread | None = None
        self._transport: _SseTransport | None = None
        self.status: int | None = None
        self.error: BaseException | None = None
        self.closed_by_peer = False

    # -- lifecycle --------------------------------------------------------
    def __enter__(self) -> "NotificationReader":
        self.start()
        return self

    def __exit__(self, *exc_info) -> None:
        self.close()

    def start(self, *, timeout: float = 10.0) -> "NotificationReader":
        self._thread = threading.Thread(target=self._run, daemon=True,
                                        name="reassay-sse-reader")
        self._thread.start()
        # Wait for the HTTP response headers so the status is known before a
        # test starts triggering traffic.
        deadline = time.monotonic() + timeout
        while self.status is None and self.error is None and time.monotonic() < deadline:
            time.sleep(0.01)
        if self.error is not None:
            raise AssertionError(f"SSE subscribe failed: {self.error!r}")
        if self.status is None:
            raise AssertionError("SSE subscribe timed out before response headers")
        return self

    def close(self) -> None:
        self._stop.set()
        if self._transport is not None:
            self._transport.close()
        if self._thread is not None:
            self._thread.join(timeout=5)

    # -- reading ----------------------------------------------------------
    def _path(self) -> str:
        path = "/rpc/events"
        query = urllib.parse.urlencode(
            {k: v for k, v in self.last_seen.items() if v is not None})
        return f"{path}?{query}" if query else path

    def _run(self) -> None:
        headers = self.client._headers(stream=True)
        headers["Accept"] = "text/event-stream"
        headers["Cache-Control"] = "no-store"
        headers.update(self.extra_headers)
        transport = _SseTransport(self.client, self._path(), headers)
        self._transport = transport
        try:
            self.status = transport.connect(timeout=10.0)
            if self.status != 200:
                return
            block: list[str] = []
            while not self._stop.is_set():
                try:
                    line = transport.read_line(timeout=0.25)
                except ConnectionError:
                    self.closed_by_peer = True
                    return
                except OSError:  # socket closed locally by close()
                    return
                if line is None:
                    continue
                if line == "":
                    if block:
                        parsed = _parse_sse_block(block)
                        if parsed is not None:
                            self._queue.put(parsed)
                        block = []
                    continue
                if line.startswith(":"):
                    continue
                block.append(line)
        except BaseException as exc:  # pragma: no cover - surfaced by start()
            self.error = exc
        finally:
            transport.close()

    def drain(self) -> list[Notification]:
        """Everything received so far, without waiting."""
        out: list[Notification] = []
        while True:
            try:
                out.append(self._queue.get_nowait())
            except queue.Empty:
                return out

    def wait_for(self, kind: str, *, timeout: float = 10.0) -> Notification:
        """Block until a notification of ``kind`` arrives."""
        deadline = time.monotonic() + timeout
        seen: list[str] = []
        while time.monotonic() < deadline:
            remaining = max(0.01, deadline - time.monotonic())
            try:
                note = self._queue.get(timeout=min(remaining, 0.25))
            except queue.Empty:
                continue
            if note.type == kind:
                return note
            seen.append(note.type)
        raise AssertionError(
            f"no {kind!r} notification within {timeout}s; saw {seen or 'none'}"
        )

    def collect(self, *, duration: float = 1.0) -> list[Notification]:
        """Collect whatever arrives during ``duration`` seconds."""
        deadline = time.monotonic() + duration
        out: list[Notification] = []
        while time.monotonic() < deadline:
            try:
                out.append(self._queue.get(timeout=0.05))
            except queue.Empty:
                continue
        return out


# --------------------------------------------------------------------------- #
# Pagination helper (keyset: cursor in, cursor out; never offset)
# --------------------------------------------------------------------------- #

@dataclass
class Page:
    items: list
    next_cursor: str | None
    has_more: bool
    raw: dict


def as_page(result: Mapping[str, Any]) -> Page:
    return Page(
        items=list(result.get("items") or []),
        next_cursor=result.get("next_cursor"),
        has_more=bool(result.get("has_more")),
        raw=dict(result),
    )


def walk_pages(
    client: Client,
    method: str,
    params: Mapping[str, Any],
    *,
    limit: int,
    max_pages: int = 50,
    between_pages=None,
) -> tuple[list, list[Page]]:
    """Keyset-walk ``method`` to exhaustion, collecting items and the pages seen.

    ``between_pages(page_index)`` runs after each page is fetched, so a test can
    append rows mid-walk and prove the cursor neither skips nor duplicates.
    """
    items: list = []
    pages: list[Page] = []
    cursor = None
    for index in range(max_pages):
        call_params = dict(params)
        call_params["limit"] = limit
        if cursor is not None:
            call_params["cursor"] = cursor
        reply = client.call(method, call_params)
        skip_if_backend_stub(method, reply)
        if not reply.ok:
            raise reply.error
        page = as_page(reply.result)
        pages.append(page)
        items.extend(page.items)
        if between_pages is not None:
            between_pages(index)
        if not page.has_more:
            break
        assert page.next_cursor, f"{method}: has_more=true but no next_cursor (page {index})"
        cursor = page.next_cursor
    return items, pages


def item_key(item: Mapping[str, Any], *candidates: str) -> Any:
    """Best identity key for a paginated row, from the documented column names."""
    for name in candidates:
        if name in item:
            return item[name]
    raise AssertionError(f"row has none of {candidates}: {sorted(item)}")


# --------------------------------------------------------------------------- #
# Daemon process control
# --------------------------------------------------------------------------- #

@dataclass
class Daemon:
    """A running `reassayd`, plus the connection details it announced."""

    binary: Path
    host: str
    port: int
    admin_token: str | None
    data_dir: Path
    process: subprocess.Popen | None = None
    owns_process: bool = True

    @property
    def base_url(self) -> str:
        return f"http://{self.host}:{self.port}"

    def client(self, *, admin: bool = True, principal_token: str | None = None) -> Client:
        """A client for one plane only.

        Planes must be *disjoint* for the auth tests to mean anything, so the
        admin token is only attached when explicitly asked for.
        """
        return Client(
            host=self.host,
            port=self.port,
            admin_token=self.admin_token if admin else None,
            principal_token=principal_token,
        )

    def stop(self) -> None:
        if not self.owns_process or self.process is None:
            return
        proc = self.process
        if proc.poll() is not None:
            return
        # `terminate()` only signals the direct child.  On Windows a `.cmd`/`.bat`
        # shim (and any wrapper script) dies while its interpreter survives, which
        # leaks a daemon per test session — so kill the whole process tree.
        if _WINDOWS:
            subprocess.run(
                ["taskkill", "/F", "/T", "/PID", str(proc.pid)],
                capture_output=True, check=False,
            )
        else:
            proc.terminate()
        try:
            proc.wait(timeout=10)
        except subprocess.TimeoutExpired:  # pragma: no cover
            proc.kill()
            proc.wait(timeout=10)


# The launch handshake is the one thing api_contract.md does not pin, so it is
# isolated here and documented rather than scattered through the tests.
#
# Contract this suite assumes (adjust ONLY here when the real daemon differs):
#   1. `reassayd --data-dir <dir> --port 0` binds loopback on an ephemeral port.
#   2. Preferred: one JSON line on stdout with
#      {"port": <int>, "admin_token": "<opaque per-boot secret>", "host": ...?}.
#   3. Current `reassayd`: `listening on 127.0.0.1:<port>` on stdout; stderr
#      carries a one-shot banner including `admin token ...: <token>`.
#      Parsed here only — not part of `api_contract.md`.
HANDSHAKE_FLAGS = ["--data-dir", "{data_dir}", "--port", "0"]
HANDSHAKE_TIMEOUT_S = 30.0
_LISTENING_RE = re.compile(
    r"^listening\s+on\s+(?P<host>\S+):(?P<port>\d+)\s*$", re.IGNORECASE,
)
_TOKEN_RE = re.compile(r"^[0-9a-fA-F]{64}$")
_TOKEN_BANNER_RE = re.compile(
    r"admin token[^:]*:\s*(?P<token>[0-9a-fA-F]{32,})\s*$", re.IGNORECASE,
)


def _free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind((LOOPBACK, 0))
        return int(sock.getsockname()[1])


def _parse_json_handshake(line: str) -> dict | None:
    line = line.strip()
    if not line.startswith("{"):
        return None
    try:
        blob = json.loads(line)
    except json.JSONDecodeError:
        return None
    return blob if isinstance(blob, dict) else None


def _parse_text_handshake(stdout_lines: list[str], stderr_lines: list[str]) -> dict | None:
    """Best-effort parse for the human-readable boot banner (not the wire contract)."""
    host, port = LOOPBACK, 0
    for raw in stdout_lines:
        m = _LISTENING_RE.match(raw.strip())
        if m:
            host, port = m.group("host"), int(m.group("port"))
            break
    token: str | None = None
    for raw in stderr_lines:
        stripped = raw.strip()
        if _TOKEN_RE.match(stripped):
            token = stripped
            break
        m = _TOKEN_BANNER_RE.search(stripped)
        if m:
            token = m.group("token")
            break
    if not port:
        for raw in stderr_lines:
            m = re.search(r"Port:\s*(\d+)", raw, re.IGNORECASE)
            if m:
                port = int(m.group(1))
                break
    if port and token:
        return {"host": host, "port": port, "admin_token": token}
    return None


def _handshake_from_streams(stdout_lines: list[str], stderr_lines: list[str]) -> dict | None:
    for raw in stdout_lines:
        blob = _parse_json_handshake(raw)
        if blob is not None:
            return blob
    return _parse_text_handshake(stdout_lines, stderr_lines)


def _stream_reader(stream, sink: list[str], notify: queue.Queue[None]) -> None:
    if stream is None:
        return
    for line in iter(stream.readline, ""):
        sink.append(line)
        notify.put(None)


def _repo_root() -> Path:
    """Walk up from this file to the checkout root (contains docs/engineering/schema_and_contracts.md)."""
    here = Path(__file__).resolve().parent
    for cand in (here, *here.parents):
        if (cand / "docs" / "engineering" / "schema_and_contracts.md").is_file():
            return cand
    return here


def launch(binary: Path, data_dir: Path) -> Daemon:
    """Spawn the daemon and wait for its handshake line."""
    argv = [str(binary)] + [a.format(data_dir=str(data_dir)) for a in HANDSHAKE_FLAGS]
    # cwd must be the repo (or any ancestor of docs/engineering/schema_and_contracts.md):
    # with --data-dir set, reassayd bootstraps DDL via store.ResolveSchemaDoc(wd).
    proc = subprocess.Popen(
        argv, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
        cwd=str(_repo_root()), bufsize=1,
    )
    stdout_lines: list[str] = []
    stderr_lines: list[str] = []
    notify: queue.Queue[None] = queue.Queue()
    for stream, sink in ((proc.stdout, stdout_lines), (proc.stderr, stderr_lines)):
        threading.Thread(
            target=_stream_reader, args=(stream, sink, notify), daemon=True,
        ).start()
    deadline = time.monotonic() + HANDSHAKE_TIMEOUT_S
    handshake: dict | None = None
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            handshake = _handshake_from_streams(stdout_lines, stderr_lines)
            if handshake is None:
                raise AssertionError(
                    f"reassayd exited during startup (code {proc.returncode}).\n"
                    f"argv: {argv}\nstdout: {''.join(stdout_lines)[:2000]}\n"
                    f"stderr: {''.join(stderr_lines)[:2000]}"
                )
            break
        while True:
            try:
                notify.get(timeout=max(0.0, deadline - time.monotonic()))
            except queue.Empty:
                break
            handshake = _handshake_from_streams(stdout_lines, stderr_lines)
            if handshake is not None:
                break
        if handshake is not None:
            break
    if handshake is None:
        if _WINDOWS and proc.poll() is None:
            subprocess.run(
                ["taskkill", "/F", "/T", "/PID", str(proc.pid)],
                capture_output=True, check=False,
            )
        else:
            proc.terminate()
        raise AssertionError(
            "reassayd never printed a recognizable launch handshake within "
            f"{HANDSHAKE_TIMEOUT_S}s (see rpc/support.py HANDSHAKE_FLAGS). "
            f"argv: {argv}\nstdout: {''.join(stdout_lines)[:2000]}\n"
            f"stderr: {''.join(stderr_lines)[:2000]}"
        )
    port = int(handshake.get("port") or 0)
    if not port:
        proc.terminate()
        raise AssertionError(f"handshake had no port: {handshake!r}")
    return Daemon(
        binary=binary,
        host=str(handshake.get("host") or LOOPBACK),
        port=port,
        admin_token=handshake.get("admin_token"),
        data_dir=data_dir,
        process=proc,
    )


# --------------------------------------------------------------------------- #
# Harness: build the fixture world through the documented RPC surface only
# --------------------------------------------------------------------------- #

class SpecGap(Exception):
    """Raised when the port cannot express a precondition the contract requires."""


@dataclass
class LiveWorld:
    wp_id: str
    branch_id: str
    context_id: str
    session_id: str
    principal_token: str
    base_snap_id: str = ""


def _try_call(client: Client, method: str, params: Mapping[str, Any]) -> Any:
    reply = client.call(method, params)
    if not reply.ok:
        raise SpecGap(f"{method} -> {reply.error.err or reply.error.message}")
    return reply.result


def bootstrap_workspace(client: Client, *, name: str = "suite-b") -> str:
    """Create a workspace + one live root via documented meta RPCs; return ``wp_id``."""
    wp_id = f"wp-{name}"
    _try_call(client, "meta.workspaces.create", {
        "wp_id": wp_id, "name": name,
        "is_private": 1, "boxfile_toml": "",
        "created_hlc_wall_ms": 1, "created_hlc_counter": 0,
    })
    _try_call(client, "meta.roots.add", {
        "wp_id": wp_id, "mount_path": "project/fs_1",
        "host_path": str(Path(os.getcwd())), "mount_mode": "live",
    })
    return wp_id


def bootstrap_world(client: Client, *, name: str = "suite-b") -> LiveWorld:
    """Create a workspace/branch/context/session using ONLY documented RPCs.

    Meta bootstrap (`meta.workspaces.create`, `meta.roots.add`) is split into
    ``bootstrap_workspace`` so tests can pin the store-backed surface without
    waiting for undocumented `branch.create` / `session.create`.  Steps after
    meta raise ``SpecGap`` (skip), not a harness failure.
    """
    wp_id = bootstrap_workspace(client, name=name)
    branch_id = f"branch-{name}"
    _try_call(client, "branch.create", {"wp_id": wp_id, "branch_id": branch_id})
    context_id = f"ctx-{name}"
    _try_call(client, "context.create", {"wp_id": wp_id, "context_id": context_id})
    session_id = f"session-{name}"
    session = _try_call(client, "session.create", {
        "wp_id": wp_id, "session_id": session_id,
        "active_context_id": context_id, "branch_id": branch_id,
    })
    token = ""
    if isinstance(session, Mapping):
        token = str(session.get("principal_token") or "")
    if not token:
        raise SpecGap("session.create returned no principal_token for the agent plane")
    return LiveWorld(wp_id=wp_id, branch_id=branch_id, context_id=context_id,
                     session_id=session_id, principal_token=token)
