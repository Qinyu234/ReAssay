"""本地 HTTP 传输壳：**听回环、认 token、挡浏览器越权、喂静态文件。**

路由与序列化在 `api.py`；这里只管"字节怎么进出"：

```text
听 127.0.0.1     → 只绑回环，端口由系统分配
认 token         → 启动时生成，写进 <state>/server.json 与首页 meta
挡浏览器越权     → Host 允许列表、Origin 白名单、强制 application/json
喂静态文件       → web/dist，首页注入 token
```

不做 REST 资源树、不做 WebSocket、不做 TLS、不在 HTTP 层自动 checkpoint。
**`dispatch()` 不碰 socket**，所以以后换 stdio 传输时路由可以原样复用。
"""

from __future__ import annotations

import hmac
import json
import os
import secrets
import threading
from collections.abc import Callable, Sequence
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import cast
from urllib.parse import urlsplit

from .api import _MAX_BODY, Api, ApiError, Response, _error
from .changes import ChangeSource
from .command import CommandError
from .engine import Engine
from .pulse import Observation, Signal
from .interface import INSTRUCTION_CONTRACT, Gateway
from .session import UnknownCommand

__all__ = ["KernelServer"]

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
        elif path in ("/edit", "/edit/"):
            relative = "edit.html"
        elif path in ("/brief", "/brief/"):
            relative = "brief.html"
        elif path in ("/assay", "/assay/"):
            relative = "assay.html"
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
        if candidate.name in {"index.html", "edit.html", "brief.html"}:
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
    """一个已启动的本地 HTTP 服务。**测试与 CLI 共用。**

    ## engine 随应用启动

    用户 2026-11-01：**"在这个程序，或者说这个应用启动时，engine 会进行启动和不断的
    loop，直到这个被杀掉。"**

    所以 engine 的生命周期**挂在 server 上**：`start()` 之后它就转起来了，
    `shutdown()` 才停。它不是 `start()` 的一个可选行为——应用一起来，那一格
    （"谁起跳 / 谁落地"）就有答案了。
    """

    def __init__(
        self,
        httpd: _Server,
        *,
        url: str,
        token: str,
        discovery: Path,
        gateway: Gateway,
        engine: Engine | None = None,
        source: ChangeSource | None = None,
    ) -> None:
        self._httpd = httpd
        self._url = url
        self._token = token
        self._discovery = discovery
        self._gateway = gateway
        self._engine = engine
        self._source = source
        self._engine_thread: threading.Thread | None = None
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
        clock: Callable[[], float] | None = None,
        serve: Callable[[Path, Gateway], Signal | None] | None = None,
        watch: Callable[[], bool] | None = None,
    ) -> KernelServer:
        """启动 HTTP 与 engine。`serve` 给出这一拍的来源与活；不给就只起 HTTP。"""
        root = Path(state_dir)
        root.mkdir(parents=True, exist_ok=True)
        gateway = Gateway.open(
            state_dir=root, paths=paths, clock=clock
        )
        token = secrets.token_urlsafe(32)
        resolved_web = (
            Path(web_dir) if web_dir is not None else _default_web_dir()
        )
        # **变化源先建，Api 才拿得到它**：`Api._report` 在每次成功提交之后往里报一次。
        source = ChangeSource()
        httpd = _Server(
            ("127.0.0.1", port),
            api=Api(gateway, state_dir=root, source=source),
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
        # **engine 默认跟着应用起来**（用户："应用启动就 loop，直到被杀掉"）。
        #
        # 变化源是 `changes.ChangeSource`：**一次成功提交 = 一次外部事件到达**。
        # 它由 `Api._report` 喂，`watch()` 从里面阻塞取一个——所以真的空闲时
        # 就是真的在等，不忙转、不写日志。
        #
        # 显式给 `serve` / `watch` 仍然可以覆盖（测试与别的宿主这么用）：
        # 两个都给就用给的；一个都不给就用默认变化源。
        engine: Engine | None
        if serve is not None and watch is not None:
            engine = build_engine(serve(root, gateway), watch=watch)
        elif serve is None and watch is None:
            engine = gateway.pulse().engine(
                watch=source.watch,
                # **`observe()` 在起跳之前跑**：登记这一拍的 trigger。
                # 它的返回值（`Observation`）`Engine` 会转手给 `raise_`——
                # 这一轮不给 `digest`，所以不去重（宁可多跳，也不吞真变更）。
                observe=source.observe,
                # `raise_` 起跳前问一次"这一拍是谁开起来的"，写进 `ticks.jsonl`。
                trigger_of=source.take_trigger,
                work=source.process,
            )
        else:
            # 只给一个说明调用方没说清"谁推拍"，**宁可不转，也不假装在转**。
            engine = None
        server = cls(
            httpd,
            url=url,
            token=token,
            discovery=discovery,
            gateway=gateway,
            engine=engine,
            source=source if engine is not None else None,
        )
        server._thread.start()
        server._start_engine()
        return server

    # ------------------------------------------------------------- engine

    def _start_engine(self) -> None:
        """**应用一起来它就转**（用户：启动就 loop，直到被杀掉）。"""
        if self._engine is None:
            return
        engine = self._engine
        self._engine_thread = threading.Thread(
            target=engine.run,
            name="reassay-engine",
            daemon=True,
        )
        self._engine_thread.start()

    @property
    def engine(self) -> Engine | None:
        return self._engine

    @property
    def source(self) -> ChangeSource | None:
        """喂 engine 的变化源。**没起 engine 就是 `None`。**"""
        return self._source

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
        # **先停 engine 再停 HTTP**：engine 可能正在处理一拍（写了半个快照），
        # 让它先收手，比在中间硬停好。
        if self._engine is not None:
            self._engine.stop()
        # **`watch()` 还阻塞在队列上**：只 `Engine.stop()` 是叫不醒它的——
        # 它的 `_stop` 是给自己的 while 看的，`watch()` 看不见。所以变化源也要停，
        # 否则下面那个 `join(timeout=5)` 每次都要白等 5 秒（07 §6-2 记的就是这条）。
        if self._source is not None:
            self._source.stop()
        if self._thread.is_alive():
            self._httpd.shutdown()
            self._thread.join(timeout=5)
        if self._engine_thread is not None:
            self._engine_thread.join(timeout=5)
        self._httpd.server_close()
        try:
            self._discovery.unlink()
        except FileNotFoundError:
            pass

def build_engine(
    signal: Signal | None,
    *,
    watch: Callable[[], bool],
    work: Callable[[], Observation | None] | None = None,
) -> Engine | None:
    """把一个 `Signal` 包成常驻循环。**没给 `Signal` 就不起 engine。**

    `watch` 必须给（见 `Signal.engine`）：默认"永远有变化"就是忙等。
    """
    if signal is None:
        return None
    return signal.engine(watch=watch, work=work)

def _default_web_dir() -> Path | None:
    candidate = Path(__file__).resolve().parents[3] / "web" / "dist"
    return candidate if candidate.is_dir() else None


if __name__ == "__main__":
    # Alias only: keep the CLI body in serve.py (boundary: no relative .serve import).
    # Without this block, `python -m reassay.kernel.server` imports and exits 0.
    import importlib

    raise SystemExit(importlib.import_module("reassay.kernel.serve").main())
