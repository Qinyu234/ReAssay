from __future__ import annotations

import ast
import os
import shutil
from dataclasses import dataclass
from pathlib import Path
from typing import Callable, Optional

KINDS = {
    "write", "edit", "insert", "append", "delete_path", "restore_path",
    "copy_path", "move_path", "read", "list_dir", "stat_path", "stat_blob",
}

RESERVED = {"CON", "PRN", "AUX", "NUL"}
for _n in range(1, 10):
    RESERVED.add(f"COM{_n}")
    RESERVED.add(f"LPT{_n}")


@dataclass
class Command:
    kind: str
    path: str = ""
    src: str = ""
    dst: str = ""
    from_line: int = 0
    to_line: int = 0
    after: int = 0
    content: bytes = b""


def resolve(root: Path, rel: str) -> Path:
    if not rel or rel.startswith("/") or os.path.isabs(rel):
        raise ValueError("invalid subtree path")
    parts = []
    for component in rel.replace("\\", "/").split("/"):
        if component in (".", "..") or not component:
            raise ValueError("invalid subtree path")
        stem = component.split(".")[0].upper()
        if stem in RESERVED or component.endswith(".") or component.endswith(" "):
            raise ValueError("invalid subtree path")
        parts.append(component)
    target = root.joinpath(*parts)
    if target == root or not str(target).startswith(str(root)):
        raise ValueError("path escapes subtree")
    return target


def _object_path(state_root: Path, rel: str) -> Path:
    return state_root / "objects" / rel.replace("/", "__").replace("\\", "__")


class Workspace:
    def __init__(self, root: str):
        self.root = Path(root).resolve()
        self.root.mkdir(parents=True, exist_ok=True)
        self.state = self.root.with_name(self.root.name + ".reassay")
        self.state.mkdir(parents=True, exist_ok=True)

    def read_bytes(self, rel: str) -> bytes:
        return resolve(self.root, rel).read_bytes()

    def exists_file(self, rel: str) -> bool:
        try:
            return resolve(self.root, rel).is_file()
        except ValueError:
            return False

    def write_bytes(self, rel: str, content: bytes) -> None:
        target = resolve(self.root, rel)
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(content)

    def remove(self, rel: str) -> None:
        resolve(self.root, rel).unlink()

    def snapshot(self) -> dict[str, bytes]:
        world: dict[str, bytes] = {}
        for base, _dirs, files in os.walk(self.root):
            for name in files:
                full = Path(base) / name
                rel = str(full.relative_to(self.root)).replace("\\", "/")
                world[rel] = full.read_bytes()
        return world

    def _retain(self, rel: str, content: bytes) -> None:
        path = _object_path(self.state, rel)
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(content)

    def _recall(self, rel: str) -> Optional[bytes]:
        path = _object_path(self.state, rel)
        if path.exists():
            return path.read_bytes()
        return None

    def _release(self, rel: str) -> None:
        path = _object_path(self.state, rel)
        if path.exists():
            path.unlink()

    def read(self, rel: str) -> str:
        return self.read_bytes(rel).decode("utf-8")

    def write(self, rel: str, content: bytes) -> None:
        self.write_bytes(rel, content)

    def append(self, rel: str, content: bytes) -> None:
        prior = self.read_bytes(rel)
        self.write_bytes(rel, prior + content)

    def edit(self, rel: str, from_line: int, to_line: int, content: bytes) -> None:
        prior = self.read(rel)
        lines = prior.split("\n")
        if from_line < 1 or from_line > to_line or to_line > len(lines):
            raise ValueError("edit range out of bounds")
        replacement = content.decode("utf-8")
        new_lines = lines[: from_line - 1] + replacement.split("\n") + lines[to_line:]
        self.write_bytes(rel, "\n".join(new_lines).encode("utf-8"))

    def insert(self, rel: str, after: int, content: bytes) -> None:
        prior = self.read(rel)
        lines = prior.split("\n")
        if after > len(lines):
            raise ValueError("insert anchor out of bounds")
        insertion = content.decode("utf-8")
        new_lines = lines[:after] + insertion.split("\n") + lines[after:]
        self.write_bytes(rel, "\n".join(new_lines).encode("utf-8"))

    def delete_path(self, rel: str) -> None:
        prior = self.read_bytes(rel)
        self._retain(rel, prior)
        self.remove(rel)

    def restore_path(self, rel: str) -> None:
        if self.exists_file(rel):
            raise FileExistsError("restore target already present")
        recalled = self._recall(rel)
        if recalled is None:
            raise FileNotFoundError("no retained bytes for restore")
        self.write_bytes(rel, recalled)
        self._release(rel)

    def copy_path(self, src: str, dst: str) -> None:
        self.write_bytes(dst, self.read_bytes(src))

    def move_path(self, src: str, dst: str) -> None:
        if self.exists_file(dst):
            raise FileExistsError("move destination already present")
        self.write_bytes(dst, self.read_bytes(src))
        self.remove(src)

    def list_dir(self, rel: str) -> list[str]:
        target = resolve(self.root, rel)
        return sorted(str(p.relative_to(self.root)).replace("\\", "/")
                     for p in target.iterdir())

    def stat_path(self, rel: str) -> dict:
        target = resolve(self.root, rel)
        stat = target.stat()
        return {"path": rel, "is_file": target.is_file(), "size": stat.st_size}

    def stat_blob(self, rel: str) -> dict:
        target = resolve(self.root, rel)
        stat = target.stat()
        return {"path": rel, "size": stat.st_size, "sha256": _sha256(target)}


def _sha256(path: Path) -> str:
    import hashlib
    digest = hashlib.sha256()
    digest.update(path.read_bytes())
    return digest.hexdigest()


def inverse(ws: Workspace, command: Command) -> Command:
    if command.kind == "write":
        if ws.exists_file(command.path):
            return Command("write", path=command.path, content=ws.read_bytes(command.path))
        return Command("delete_path", path=command.path)
    if command.kind in ("edit", "insert", "append"):
        return Command("write", path=command.path, content=ws.read_bytes(command.path))
    if command.kind == "delete_path":
        ws.read_bytes(command.path)
        return Command("restore_path", path=command.path)
    if command.kind == "restore_path":
        return Command("delete_path", path=command.path)
    if command.kind == "copy_path":
        if ws.exists_file(command.dst):
            return Command("write", path=command.dst, content=ws.read_bytes(command.dst))
        return Command("delete_path", path=command.dst)
    if command.kind == "move_path":
        return Command("move_path", src=command.dst, dst=command.src)
    raise ValueError("cannot invert observation")


def apply(ws: Workspace, command: Command) -> None:
    {
        "write": lambda: ws.write(command.path, command.content),
        "append": lambda: ws.append(command.path, command.content),
        "edit": lambda: ws.edit(command.path, command.from_line, command.to_line, command.content),
        "insert": lambda: ws.insert(command.path, command.after, command.content),
        "delete_path": lambda: ws.delete_path(command.path),
        "restore_path": lambda: ws.restore_path(command.path),
        "copy_path": lambda: ws.copy_path(command.src, command.dst),
        "move_path": lambda: ws.move_path(command.src, command.dst),
    }[command.kind]()


Policy = Callable[[str, str], None]


def allow_all(op: str, path: str) -> None:
    return None


def deny_all(op: str, path: str) -> None:
    raise PermissionError(f"denied: {op} {path}")


def execute(ws: Workspace, command: Command, policy: Policy = allow_all) -> Command:
    policy(command.kind, command.path or command.src or command.dst)
    inv = inverse(ws, command)
    apply(ws, command)
    return inv


_DEFAULT_WS: Optional[Workspace] = None


def set_workspace(ws: Workspace) -> None:
    global _DEFAULT_WS
    _DEFAULT_WS = ws


def checked_write_text(rel: str, text: str) -> None:
    execute(_DEFAULT_WS, Command("write", path=rel, content=text.encode("utf-8")))


def checked_write_bytes(rel: str, data: bytes) -> None:
    execute(_DEFAULT_WS, Command("write", path=rel, content=data))


def checked_remove(rel: str) -> None:
    execute(_DEFAULT_WS, Command("delete_path", path=rel))


def checked_move(src: str, dst: str) -> None:
    execute(_DEFAULT_WS, Command("move_path", src=src, dst=dst))


def checked_copy(src: str, dst: str) -> None:
    execute(_DEFAULT_WS, Command("copy_path", src=src, dst=dst))


_REWRITES = {
    ("os", "remove"): "checked_remove",
    ("os", "rename"): "checked_move",
    ("os", "replace"): "checked_move",
    ("shutil", "copy"): "checked_copy",
    ("shutil", "copyfile"): "checked_copy",
}

_PATH_METHODS = {
    "write_text": "checked_write_text",
    "write_bytes": "checked_write_bytes",
    "unlink": "checked_remove",
    "rename": "checked_move",
}


class _Rewrite(ast.NodeTransformer):
    def visit_Call(self, node):
        self.generic_visit(node)
        if (isinstance(node.func, ast.Attribute)
                and isinstance(node.func.value, ast.Name)
                and not node.keywords):
            key = (node.func.value.id, node.func.attr)
            if key in _REWRITES:
                node.func = ast.Attribute(
                    value=ast.Name(id="_ra", ctx=ast.Load()),
                    attr=_REWRITES[key],
                    ctx=ast.Load(),
                )
        elif (isinstance(node.func, ast.Attribute)
              and isinstance(node.func.value, ast.Call)
              and isinstance(node.func.value.func, ast.Name)
              and node.func.value.func.id == "Path"
              and not node.keywords):
            rel = node.func.value.args[0]
            target = _PATH_METHODS.get(node.func.attr)
            if target is not None:
                node.func = ast.Attribute(
                    value=ast.Name(id="_ra", ctx=ast.Load()),
                    attr=target,
                    ctx=ast.Load(),
                )
                node.args.insert(0, rel)
        return node


def transform_source(src: str) -> str:
    tree = ast.parse(src)
    tree = _Rewrite().visit(tree)
    ast.fix_missing_locations(tree)
    return "import reassay_fs as _ra\n" + ast.unparse(tree)


def run_checked(script: str, ws: Workspace) -> None:
    set_workspace(ws)
    code = compile(transform_source(script), "<transformed>", "exec")
    exec(code, {"reassay_fs": __import__("reassay_fs")})
