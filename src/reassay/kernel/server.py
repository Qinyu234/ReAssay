"""本地 HTTP 接入：**传输壳，不是第二套语义。**

浏览器 / 未来的桌面 App 都通过这一层说话，但判定、快照、台账仍在
`Gateway` / `Kernel` 里。这里只做四件事：

```text
听 127.0.0.1     → 只绑回环，端口由系统分配
认 token         → 启动时生成，写进 <state>/server.json 与首页 meta
挡浏览器越权     → Host 允许列表、Origin 白名单、强制 application/json
转发 instruction → dispatch() 不碰 socket，stdio 以后可复用
```

**语义结果永远 200**：`denied` / `failed` 是正常业务结果，body 里的 `status`
才是权威；只有格式错、鉴权失败、内部异常才用 4xx/5xx。否则前端会把
"被拒绝"当成传输错误，丢掉 `ConflictFeedback`。

不做 REST 资源树、不做 WebSocket、不做 TLS、不在 HTTP 层自动 checkpoint。
"""

from __future__ import annotations

import argparse
import hmac
import json
import os
import secrets
import threading
import webbrowser
from collections.abc import Mapping, Sequence
from dataclasses import dataclass
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any, cast
from urllib.parse import parse_qs, unquote, urlsplit

from .command import COMMAND_CONTRACT, CommandError
from .git_history import GitError
from .interface import INSTRUCTION_CONTRACT, Gateway, result_to_json
from .session import SnapshotPersistFailed, UnknownCommand
from .state import StateError
from .tasks import TaskError
from .tick import TickError

__all__ = ["ApiError", "Api", "KernelServer", "main"]

_MAX_BODY = 1024 * 1024
_JSON = "application/json; charset=utf-8"
_CONTENT_TYPES = {
    ".html": "text/html; charset=utf-8",
    ".js": "text/javascript; charset=utf-8",
    ".css": "text/css; charset=utf-8",
    ".svg": "image/svg+xml",
    ".png": "image/png",
    ".ico": "image/x-icon",
    ".json": "application/json; charset=utf-8",
    ".map": "application/json; charset=utf-8",
}


class ApiError(Exception):
    """传输层错误。**语义拒绝不用它。**"""

    def __init__(self, status: int, code: str, message: str) -> None:
        super().__init__(message)
        self.status = status
        self.code = code
        self.message = message


@dataclass(frozen=True, slots=True)
class Response:
    status: int
    body: bytes
    content_type: str = _JSON
    headers: tuple[tuple[str, str], ...] = ()


def _json_response(payload: object, *, status: int = 200) -> Response:
    body = json.dumps(
        payload, ensure_ascii=False, separators=(",", ":")
    ).encode("utf-8")
    return Response(status=status, body=body)


def _error(status: int, code: str, message: str) -> Response:
    return _json_response(
        {"error": {"code": code, "message": message}}, status=status
    )


class Api:
    """路由与序列化。**没有 socket，也没有鉴权**（那些在 Handler）。"""

    def __init__(self, gateway: Gateway, *, state_dir: Path) -> None:
        self._gateway = gateway
        self._state_dir = state_dir
        self._write_lock = threading.Lock()

    def dispatch(
        self, method: str, target: str, body: bytes
    ) -> Response:
        parsed = urlsplit(target)
        segments = [unquote(part) for part in parsed.path.strip("/").split("/")]
        if not segments or segments[0] != "v1":
            raise ApiError(404, "not_found", "只有 /v1/* 是 API。")

        try:
            if method == "GET" and segments[1:] == ["health"]:
                return self._health()
            if method == "GET" and segments[1:] == ["view"]:
                return self._view(parse_qs(parsed.query))
            if method == "GET" and len(segments) == 3 and segments[1] == "tasks":
                return self._task(segments[2])
            if (
                method == "GET"
                and len(segments) == 3
                and segments[1] == "executions"
            ):
                return self._execution(segments[2])
            if method == "POST" and segments[1:] == ["instructions"]:
                return self._submit(body)
            if method == "POST" and segments[1:] == ["commands"]:
                # 与 /v1/instructions 同一件事：`{user_id, command}` 进，结果出。
                return self._submit(body)
            if method == "POST" and segments[1:] == ["ticks", "liftoff"]:
                return self._liftoff()
            if method == "POST" and segments[1:] == ["ticks", "land"]:
                return self._land(body)
            if method == "POST" and segments[1:] == ["tasks"]:
                return self._create_task(body)
            if method == "POST" and segments[1:] == ["checkpoints"]:
                return self._checkpoint(body)
            if (
                method == "POST"
                and len(segments) == 4
                and segments[1] == "snapshots"
                and segments[3] == "forks"
            ):
                return self._fork(segments[2], body)
            if (
                method == "GET"
                and len(segments) >= 5
                and segments[1] == "snapshots"
                and segments[3] == "files"
            ):
                return self._read(segments[2], "/".join(segments[4:]))
        except ApiError:
            raise
        except SnapshotPersistFailed as exc:
            return _error(503, "snapshot_persist_failed", str(exc))
        except (KeyError, TypeError, ValueError) as exc:
            return _error(400, "invalid_request", str(exc))

        raise ApiError(404, "not_found", f"没有这条路由：{method} {parsed.path}")

    # ------------------------------------------------------------- 路由

    def _health(self) -> Response:
        return _json_response(
            {
                "contract": INSTRUCTION_CONTRACT,
                "command_contract": COMMAND_CONTRACT,
                "state_dir": str(self._state_dir),
                "paths": list(self._gateway.kernel.workspace.paths),
                "current": self._gateway.kernel.snapshot.snapshot_id,
            }
        )

    def _view(self, query: Mapping[str, list[str]]) -> Response:
        raw = query.get("facts", ["50"])[0]
        try:
            limit = int(raw)
        except ValueError as exc:
            raise ApiError(400, "invalid_query", "facts 必须是整数。") from exc
        if limit < 0 or limit > 500:
            raise ApiError(400, "invalid_query", "facts 必须在 0..500。")
        return _json_response(self._gateway.view(fact_limit=limit).to_json())

    def _submit(self, body: bytes) -> Response:
        """**唯一一条写入入口**：`{user_id, command}` 进，一条结果出。

        `command` 是指令文本，`user_id` 是鉴权/授权的实体（本轮只做路由与归因：
        来源由 `user_id` 推出，判定仍走同一条路径，不按来源分叉，X-7）。
        """
        payload = _parse_object(body)
        user_id = payload.get("user_id")
        if not isinstance(user_id, str) or not user_id.strip():
            raise ApiError(400, "invalid_request", "user_id 必须是非空字符串。")
        text = payload.get("command")
        if not isinstance(text, str) or not text.strip():
            raise ApiError(400, "invalid_request", "command 必须是非空字符串。")
        task_id = payload.get("task_id")
        if task_id is not None and not isinstance(task_id, str):
            raise ApiError(400, "invalid_request", "task_id 必须是字符串或 null。")
        with self._write_lock:
            try:
                result = self._gateway.accept(
                    text, user_id=user_id, task_id=task_id
                )
            except CommandError as exc:
                raise ApiError(400, "invalid_command", str(exc)) from exc
            except UnknownCommand as exc:
                raise ApiError(
                    400,
                    "unknown_command",
                    f"指令 {exc.args[0]!r} 不在注册表里。",
                ) from exc
            except ValueError as exc:
                raise ApiError(400, "invalid_command", str(exc)) from exc
        return _json_response(result_to_json(result))

    def _liftoff(self) -> Response:
        """**起跳**：拍号 +1，把当前快照定成这一拍的基线（01 §6.1）。"""
        with self._write_lock:
            try:
                tick = self._gateway.liftoff()
            except TickError as exc:
                raise ApiError(409, "tick_open", str(exc)) from exc
        return _json_response(tick.to_json())

    def _land(self, body: bytes) -> Response:
        """**落地**：收这一拍的结果，`read_seq` 从这里才前进。"""
        payload = _parse_object(body) if body.strip() else {}
        read_seq = payload.get("read_seq")
        if read_seq is not None and not isinstance(read_seq, int):
            raise ApiError(400, "invalid_request", "read_seq 必须是整数或 null。")
        with self._write_lock:
            try:
                tick = self._gateway.land(read_seq=read_seq)
            except TickError as exc:
                raise ApiError(409, "no_open_tick", str(exc)) from exc
        return _json_response(tick.to_json())

    def _create_task(self, body: bytes) -> Response:
        payload = _parse_object(body)
        name = payload.get("name")
        if not isinstance(name, str):
            raise ApiError(400, "invalid_request", "name 必须是字符串。")
        with self._write_lock:
            task = self._gateway.create_task(name)
        return _json_response(task.to_json())

    def _checkpoint(self, body: bytes) -> Response:
        payload = _parse_object(body) if body.strip() else {}
        message = payload.get("message", "checkpoint")
        if not isinstance(message, str):
            raise ApiError(400, "invalid_request", "message 必须是字符串。")
        with self._write_lock:
            commit = self._gateway.checkpoint(message=message)
        return _json_response({"commit": commit})

    def _task(self, task_id: str) -> Response:
        try:
            task, executions = self._gateway.task_detail(task_id)
        except TaskError as exc:
            raise ApiError(404, "not_found", str(exc)) from exc
        return _json_response(
            {
                "task": task.to_json(),
                "executions": [row.to_json() for row in executions],
            }
        )

    def _execution(self, execution_id: str) -> Response:
        try:
            execution = self._gateway.execution(execution_id)
        except TaskError as exc:
            raise ApiError(404, "not_found", str(exc)) from exc
        return _json_response({"execution": execution.to_json()})

    def _fork(self, snapshot_id: str, body: bytes) -> Response:
        payload = _parse_object(body) if body.strip() else {}
        name = payload.get("name")
        if name is not None and not isinstance(name, str):
            raise ApiError(400, "invalid_request", "name 必须是字符串。")
        with self._write_lock:
            try:
                row = self._gateway.fork(snapshot_id, name)
            except StateError as exc:
                raise ApiError(404, "not_found", str(exc)) from exc
            except GitError as exc:
                raise ApiError(409, "fork_failed", str(exc)) from exc
        return _json_response(row.to_json())

    def _read(self, snapshot_id: str, path: str) -> Response:
        if not path:
            raise ApiError(400, "invalid_request", "缺少路径。")
        try:
            data = self._gateway.kernel.workspace.read(
                path, snapshot_id=snapshot_id
            ).data
        except StateError as exc:
            # 没有这个快照 / 没有这个文件 / 路径越界，都是调用方的问题。
            raise ApiError(404, "not_found", str(exc)) from exc
        return Response(
            status=200,
            body=data,
            content_type="text/plain; charset=utf-8",
        )


def _parse_object(body: bytes) -> dict[str, object]:
    if not body.strip():
        raise ApiError(400, "invalid_json", "请求体不能为空。")
    try:
        payload = json.loads(body)
    except json.JSONDecodeError as exc:
        raise ApiError(400, "invalid_json", f"不是合法 JSON：{exc}") from exc
    if not isinstance(payload, dict):
        raise ApiError(400, "invalid_json", "请求体必须是 JSON 对象。")
    return cast(dict[str, object], payload)


class _Server(ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = True

    def __init__(
        self,
        address: tuple[str, int],
        *,
        api: Api,
        token: str,
        web_dir: Path | None,
        allowed_origins: frozenset[str],
    ) -> None:
        self.api = api
        self.token = token
        self.web_dir = web_dir
        self.allowed_origins = allowed_origins
        super().__init__(address, _Handler)
        port = int(self.server_address[1])
        self.hosts = frozenset(
            {
                f"127.0.0.1:{port}",
                f"localhost:{port}",
                f"[::1]:{port}",
            }
        )
        self.origins = frozenset(
            {
                f"http://127.0.0.1:{port}",
                f"http://localhost:{port}",
            }
        ) | allowed_origins


class _Handler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    server_version = "Reassay/1"
    sys_version = ""
    # 慢客户端（声明了 Content-Length 却不发 body）不能无限占住线程。
    # 超时后 handle_one_request 会关连接；_read_body 也会把它翻成 408。
    timeout = 30

    @property
    def _srv(self) -> _Server:
        return cast(_Server, self.server)

    def log_message(self, format: str, *args: object) -> None:
        """**不把 token/路径写进日志**；只有显式 verbose 才输出。"""
        if os.environ.get("REASSAY_HTTP_LOG"):
            super().log_message(format, *args)

    # ------------------------------------------------------------- 入口

    def do_GET(self) -> None:  # noqa: N802
        self._dispatch("GET")

    def do_POST(self) -> None:  # noqa: N802
        self._dispatch("POST")

    def do_OPTIONS(self) -> None:  # noqa: N802
        if not self._host_allowed():
            self._send(_error(403, "host_rejected", "Host 不在允许列表。"))
            return
        origin = self.headers.get("Origin")
        if origin is None or origin not in self._srv.origins:
            self._send(_error(403, "origin_rejected", "Origin 不在白名单。"))
            return
        self._send(
            Response(
                status=204,
                body=b"",
                headers=(
                    ("Access-Control-Allow-Origin", origin),
                    (
                        "Access-Control-Allow-Headers",
                        "authorization, content-type, idempotency-key",
                    ),
                    ("Access-Control-Allow-Methods", "GET, POST, OPTIONS"),
                    ("Vary", "Origin"),
                ),
            )
        )

    def _dispatch(self, method: str) -> None:
        if not self._host_allowed():
            self._send(_error(403, "host_rejected", "Host 不在允许列表。"))
            return
        origin = self.headers.get("Origin")
        if origin is not None and origin not in self._srv.origins:
            self._send(_error(403, "origin_rejected", "Origin 不在白名单。"))
            return

        parsed = urlsplit(self.path)
        if not parsed.path.startswith("/v1/"):
            if method != "GET":
                self._send(_error(405, "method_not_allowed", "静态资源只读。"))
                return
            self._send(self._static(parsed.path))
            return

        if not self._authorized():
            self._send(
                _error(401, "unauthorized", "缺少或错误的 Bearer token。"),
                extra=(("WWW-Authenticate", "Bearer"),),
            )
            return

        try:
            body = self._read_body() if method == "POST" else b""
        except ApiError as exc:
            # body 没读完就回错：残留字节会被当成下一个请求行，必须关连接。
            self.close_connection = True
            self._send(_error(exc.status, exc.code, exc.message))
            return
        try:
            response = self._srv.api.dispatch(method, self.path, body)
        except ApiError as exc:
            response = _error(exc.status, exc.code, exc.message)
        except (CommandError, UnknownCommand, ValueError) as exc:
            # 解析/翻译阶段的错误**不是语义拒绝**：什么都没发生。
            response = _error(400, "invalid_command", str(exc))
        except Exception as exc:  # noqa: BLE001
            response = _error(
                500, "internal_error", f"{type(exc).__name__}: {exc}"
            )
        self._send(response)

    # ------------------------------------------------------------- 校验

    def _host_allowed(self) -> bool:
        host = self.headers.get("Host")
        return host is not None and host in self._srv.hosts

    def _authorized(self) -> bool:
        header = self.headers.get("Authorization", "")
        scheme, _, value = header.partition(" ")
        if scheme.lower() != "bearer" or not value:
            return False
        return hmac.compare_digest(value, self._srv.token)

    def _read_body(self) -> bytes:
        if self.headers.get("Transfer-Encoding"):
            raise ApiError(411, "chunked_unsupported", "不接受分块请求体。")
        raw_length = self.headers.get("Content-Length")
        if raw_length is None:
            raise ApiError(411, "length_required", "POST 必须带 Content-Length。")
        try:
            length = int(raw_length)
        except ValueError as exc:
            raise ApiError(400, "invalid_length", "Content-Length 不合法。") from exc
        if length < 0 or length > _MAX_BODY:
            raise ApiError(413, "too_large", f"请求体上限 {_MAX_BODY} 字节。")
        try:
            return self.rfile.read(length)
        except TimeoutError as exc:
            raise ApiError(
                408, "body_timeout", "请求体没在超时前发完。"
            ) from exc

    # ------------------------------------------------------------- 静态

    def _static(self, path: str) -> Response:
        web_dir = self._srv.web_dir
        if web_dir is None:
            return _error(404, "web_not_built", "web/dist 不存在。")
        if path in ("/", ""):
            relative = "index.html"
        elif path in ("/preview", "/preview/"):
            relative = "preview.html"
        else:
            relative = path.lstrip("/")
        candidate = (web_dir / relative).resolve()
        try:
            candidate.relative_to(web_dir.resolve())
        except ValueError:
            return _error(403, "path_rejected", "路径越界。")
        if not candidate.is_file():
            return _error(404, "not_found", f"没有 {path}。")
        content_type = _CONTENT_TYPES.get(
            candidate.suffix.lower(), "application/octet-stream"
        )
        data = candidate.read_bytes()
        if candidate.name == "index.html":
            text = data.decode("utf-8").replace(
                "__REASSAY_TOKEN__", self._srv.token
            )
            text = text.replace(
                "__REASSAY_CONTRACT__", str(INSTRUCTION_CONTRACT)
            )
            data = text.encode("utf-8")
        return Response(status=200, body=data, content_type=content_type)

    # ------------------------------------------------------------- 发送

    def _send(
        self,
        response: Response,
        *,
        extra: tuple[tuple[str, str], ...] = (),
    ) -> None:
        try:
            self.send_response(response.status)
            self.send_header("Content-Type", response.content_type)
            self.send_header("Content-Length", str(len(response.body)))
            self.send_header("Cache-Control", "no-store")
            self.send_header("X-Content-Type-Options", "nosniff")
            self.send_header("X-Frame-Options", "DENY")
            self.send_header(
                "Content-Security-Policy", "frame-ancestors 'none'"
            )
            self.send_header("Referrer-Policy", "no-referrer")
            for key, value in response.headers + extra:
                self.send_header(key, value)
            self.end_headers()
            if response.body:
                self.wfile.write(response.body)
        except OSError:
            # 客户端提前断开：没有可写的对端，关连接即可，不记成服务端错误。
            self.close_connection = True


class KernelServer:
    """一个已启动的本地 HTTP 服务。**测试与 CLI 共用。**"""

    def __init__(
        self,
        httpd: _Server,
        *,
        url: str,
        token: str,
        discovery: Path,
    ) -> None:
        self._httpd = httpd
        self._url = url
        self._token = token
        self._discovery = discovery
        self._thread = threading.Thread(
            target=httpd.serve_forever, name="reassay-http", daemon=True
        )

    @classmethod
    def start(
        cls,
        *,
        state_dir: str | Path,
        paths: tuple[str, ...],
        port: int = 0,
        web_dir: str | Path | None = None,
        allow_origins: Sequence[str] = (),
        clock: Any = None,
    ) -> KernelServer:
        root = Path(state_dir)
        root.mkdir(parents=True, exist_ok=True)
        gateway = Gateway.open(
            state_dir=root, paths=paths, clock=clock
        )
        token = secrets.token_urlsafe(32)
        resolved_web = (
            Path(web_dir) if web_dir is not None else _default_web_dir()
        )
        api = Api(gateway, state_dir=root)
        httpd = _Server(
            ("127.0.0.1", port),
            api=api,
            token=token,
            web_dir=resolved_web,
            allowed_origins=frozenset(allow_origins),
        )
        actual_port = int(httpd.server_address[1])
        url = f"http://127.0.0.1:{actual_port}"
        discovery = root / "server.json"
        discovery.write_text(
            json.dumps(
                {
                    "url": url,
                    "token": token,
                    "pid": os.getpid(),
                    "contract": INSTRUCTION_CONTRACT,
                },
                ensure_ascii=False,
                indent=2,
            ),
            encoding="utf-8",
        )
        try:
            os.chmod(discovery, 0o600)
        except OSError:
            pass
        server = cls(httpd, url=url, token=token, discovery=discovery)
        server._thread.start()
        return server

    @property
    def url(self) -> str:
        return self._url

    @property
    def token(self) -> str:
        return self._token

    @property
    def state_dir(self) -> Path:
        return self._discovery.parent

    def wait(self) -> None:
        try:
            self._thread.join()
        except KeyboardInterrupt:
            self.shutdown()

    def shutdown(self) -> None:
        if self._thread.is_alive():
            self._httpd.shutdown()
            self._thread.join(timeout=5)
        self._httpd.server_close()
        try:
            self._discovery.unlink()
        except FileNotFoundError:
            pass


def _default_web_dir() -> Path | None:
    candidate = Path(__file__).resolve().parents[3] / "web" / "dist"
    return candidate if candidate.is_dir() else None


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="reassay-serve",
        description="本地 HTTP 接入：只绑 127.0.0.1，token 在 <state>/server.json。",
    )
    parser.add_argument("--state", required=True, type=Path)
    parser.add_argument(
        "--paths", action="append", required=True, help="工作区路径前缀。"
    )
    parser.add_argument("--port", type=int, default=0)
    parser.add_argument("--web-dir", type=Path, default=None)
    parser.add_argument(
        "--allow-origin",
        action="append",
        default=[],
        help="开发期额外允许的 Origin，可重复。",
    )
    parser.add_argument("--open", action="store_true", help="启动后打开浏览器。")
    return parser


def main(argv: Sequence[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    server = KernelServer.start(
        state_dir=args.state,
        paths=tuple(args.paths),
        port=args.port,
        web_dir=args.web_dir,
        allow_origins=tuple(args.allow_origin),
    )
    print(f"Reassay  {server.url}")
    print(f"token  {server.token}")
    print(f"state  {Path(args.state).resolve()}")
    print("Ctrl-C 停止。")
    if args.open:
        webbrowser.open(server.url)
    try:
        server.wait()
    finally:
        server.shutdown()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
