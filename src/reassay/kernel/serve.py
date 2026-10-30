"""命令行入口：`python -m reassay.kernel.serve`（`python -m reassay.kernel.server` 同义）。"""

from __future__ import annotations

import argparse
import webbrowser
from collections.abc import Sequence
from pathlib import Path

from .server import KernelServer

__all__ = ["main"]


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
