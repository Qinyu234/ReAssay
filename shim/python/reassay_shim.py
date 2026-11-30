"""ReAssay Python 3 zero-dependency stdlib shim (local Windows & Linux)."""
from __future__ import annotations

import itertools
import json
import os
import socket
from typing import Any, Optional

_REQ_ID = itertools.count(1)


class ReassayShimError(RuntimeError):
    """Single-root-cause error returned by the mediated capability gate."""


def _env(key: str) -> str:
    val = os.environ.get(key, "").strip()
    if not val:
        raise ReassayShimError(f"Missing required environment variable: {key}")
    return val


def _call_tool(name: str, arguments: dict[str, Any]) -> str:
    addr = _env("REASSAY_BRIDGE_ADDR")
    token = _env("REASSAY_BRIDGE_TOKEN")
    host, port_str = addr.rsplit(":", 1)
    payload = {
        "jsonrpc": "2.0",
        "id": next(_REQ_ID),
        "method": "tools/call",
        "params": {
            "name": name,
            "token": token,
            "arguments": arguments,
        },
    }
    raw_req = (json.dumps(payload, ensure_ascii=False) + "\n").encode("utf-8")
    with socket.create_connection((host, int(port_str)), timeout=30.0) as sock:
        sock.sendall(raw_req)
        with sock.makefile("r", encoding="utf-8") as reader:
            line = reader.readline()
    if not line:
        raise ReassayShimError(f"Empty bridge response for tool '{name}'")
    resp = json.loads(line)
    if "error" in resp and resp["error"] is not None:
        raise ReassayShimError(resp["error"].get("message", "Bridge RPC error"))
    result = resp.get("result") or {}
    content = result.get("content") or []
    text = content[0].get("text", "") if content else ""
    if result.get("isError"):
        raise ReassayShimError(text or f"Execution failed in '{name}'")
    return text


def _snap_id(base_snap_id: Optional[str] = None) -> str:
    return base_snap_id or _env("REASSAY_BASE_SNAP_ID")


def cat(path: str, start_line: Optional[int] = None, end_line: Optional[int] = None, base_snap_id: Optional[str] = None) -> str:
    args: dict[str, Any] = {"path": path, "base_snap_id": _snap_id(base_snap_id)}
    if start_line is not None:
        args["start_line"] = start_line
    if end_line is not None:
        args["end_line"] = end_line
    return _call_tool("cat", args)


def ls(dir_path: str = ".", base_snap_id: Optional[str] = None) -> str:
    return _call_tool("ls", {"dir_path": dir_path, "base_snap_id": _snap_id(base_snap_id)})


def grep(dir_path: str, pattern: str, limit: int = 200, base_snap_id: Optional[str] = None) -> str:
    return _call_tool("grep", {"dir_path": dir_path, "pattern": pattern, "limit": limit, "base_snap_id": _snap_id(base_snap_id)})


def diff(snap_a: str, snap_b: str, path: Optional[str] = None) -> str:
    args: dict[str, Any] = {"snap_a": snap_a, "snap_b": snap_b}
    if path is not None:
        args["path"] = path
    return _call_tool("diff", args)


def sed(path: str, start_line: int, end_line: int, new_text: str, base_snap_id: Optional[str] = None) -> str:
    return _call_tool(
        "sed",
        {
            "path": path,
            "start_line": start_line,
            "end_line": end_line,
            "new_text": new_text,
            "base_snap_id": _snap_id(base_snap_id),
        },
    )


def rm(path: str, base_snap_id: Optional[str] = None) -> str:
    return _call_tool("rm", {"path": path, "base_snap_id": _snap_id(base_snap_id)})


def rm_restore(path: str, pre_sha256: str, base_snap_id: Optional[str] = None) -> str:
    return _call_tool("rm_restore", {"path": path, "pre_sha256": pre_sha256, "base_snap_id": _snap_id(base_snap_id)})


def mv(src: str, dst: str, base_snap_id: Optional[str] = None) -> str:
    return _call_tool("mv", {"src": src, "dst": dst, "base_snap_id": _snap_id(base_snap_id)})


def mkdir(dir_path: str, base_snap_id: Optional[str] = None) -> str:
    return _call_tool("mkdir", {"dir_path": dir_path, "base_snap_id": _snap_id(base_snap_id)})


def rmdir(dir_path: str, base_snap_id: Optional[str] = None) -> str:
    return _call_tool("rmdir", {"dir_path": dir_path, "base_snap_id": _snap_id(base_snap_id)})


def curl(url: str, head_only: bool = False) -> str:
    return _call_tool("curl", {"url": url, "method": "HEAD" if head_only else "GET"})


def bash(script: str, base_snap_id: Optional[str] = None) -> str:
    return _call_tool("bash", {"script": script, "base_snap_id": _snap_id(base_snap_id)})


def exec_blocked(*_args: Any, **_kwargs: Any) -> None:
    raise ReassayShimError(
        "Raw OS process spawn is forbidden in Run Plane. "
        "Rewrite using reassay_shim.{bash, cat, ls, grep, sed, mv, rm, mkdir, rmdir, curl}."
    )
