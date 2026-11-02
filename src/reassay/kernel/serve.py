"""命令行入口：`python -m reassay.kernel.serve`（`python -m reassay.kernel.server` 同义）。"""

from __future__ import annotations

import argparse
import json
import webbrowser
from collections.abc import Sequence
from pathlib import Path

from . import tools
from .grants import Grant
from .server import KernelServer

__all__ = ["main", "bootstrap_grants"]


def bootstrap_grants(
    state_dir: Path, paths: tuple[str, ...], *, subject: str
) -> Path:
    """Write `grants.jsonl` for a local human subject if missing.

    Explicit flag only — never silent allow. Does not overwrite an existing file.
    """
    state_dir.mkdir(parents=True, exist_ok=True)
    target = state_dir / "grants.jsonl"
    if target.exists():
        return target
    lines: list[str] = []
    for index, entry in enumerate(tools.DEFAULT.all()):
        if not entry.mutates:
            continue
        grant = Grant(
            grant_id=f"{subject.replace(':', '-')}-{entry.capability}-{index}",
            subject=subject,
            capability=entry.capability,
            version=1,
            paths=paths,
            issued_by="human:bootstrap",
            issued_at=0.0,
            expires_at=1e12,
            max_cost=0,
            snapshot=None,
        )
        lines.append(json.dumps(grant.to_json(), ensure_ascii=False))
    target.write_text("\n".join(lines) + ("\n" if lines else ""), encoding="utf-8")
    return target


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
    parser.add_argument(
        "--bootstrap-grants",
        action="store_true",
        help="若尚无 grants.jsonl，为 human:web 写入本地写/执行授权（方便本机试用）。",
    )
    return parser


def main(argv: Sequence[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    paths = tuple(str(item) for item in args.paths)
    if args.bootstrap_grants:
        bootstrap_grants(args.state, paths, subject="human:web")
    server = KernelServer.start(
        state_dir=args.state,
        paths=paths,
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
