"""最小 TUI：**第一个 L6 客户端。**

它只做三件事，和 01 §6.6 的最低判定一一对应：

```text
看      当前快照、历史、待办、最近事实       ← ViewState
做      把人的动作编译成 Instruction          ← 唯一写入口
收      状态、拒绝原因、竞争反馈              ← Result
```

**不是**任务管理器：没有项目、没有会话、没有后台轮询。TUI 退出后什么都不留，
状态全在状态目录里。它的价值是先把"界面不持有权威状态"这条约束跑通——
将来 web 客户端复用同一份 `Instruction` / `ViewState`，不重写语义。

终端只用 ANSI（无第三方依赖）。渲染在 `render.py`，键盘在下面的循环里；
`--once` 只画一帧，给测试和非交互场景用。
"""

from __future__ import annotations

import argparse
import dataclasses
import json
import os
import shutil
import sys
from collections.abc import Sequence
from pathlib import Path

from .grants import Grant
from .interface import Gateway, Instruction
from .rows import SnapshotRow, ViewState
from .render import render
from .secrets import SecretHit
from .session import SnapshotPersistFailed, Result, ResultStatus, Source
from . import tools

__all__ = ["main", "run_once", "execute", "CommandOutcome"]

_MODES = ("snapshot", "diff", "facts", "pending")


@dataclasses.dataclass(frozen=True, slots=True)
class CommandOutcome:
    """一次 `:` 命令的结果。**纯数据，便于测试。**"""

    view: ViewState
    mode: str
    status: str
    extra: tuple[str, ...] = ()
    last: Instruction | None = None
    quit: bool = False


def _current_snapshot(view: ViewState) -> SnapshotRow | None:
    for snapshot in view.snapshots:
        if snapshot.snapshot_id == view.current:
            return snapshot
    return None


def _blob_of(view: ViewState, path: str) -> str | None:
    snapshot = _current_snapshot(view)
    return snapshot.blob_of(path) if snapshot is not None else None


def _status_of(result: Result) -> str:
    if result.status is ResultStatus.OK:
        return f"ok  {result.refusal.value}  {result.detail}"
    if result.status is ResultStatus.DENIED:
        text = f"denied  {result.refusal.value}  {result.detail}"
        if result.feedback is not None:
            text += (
                f"｜基线 {result.feedback.base_snapshot[:8]} → "
                f"当前 {result.feedback.current_snapshot[:8]}，可 :retry"
            )
        return text
    return f"failed  {result.detail}"


def _submit(
    gateway: Gateway, instruction: Instruction
) -> tuple[ViewState, str, Instruction]:
    try:
        result = gateway.submit(instruction)
    except SnapshotPersistFailed as exc:
        return gateway.view(), f"提交失败（状态已改、未落盘）：{exc}", instruction
    return gateway.view(), _status_of(result), instruction


def _write_instruction(view: ViewState, path: str, text: str) -> Instruction:
    return Instruction(
        source=Source.HUMAN,
        subject="human:tui",
        capability="write",
        target=path,
        arguments=(("data", text),),
        snapshot=view.current,
        expected_blob=_blob_of(view, path),
    )


def _refreshed(base: Instruction, view: ViewState) -> Instruction:
    """用当前快照重试上一条指令。**竞争反馈默认回到这里，不默认找人。**"""
    return dataclasses.replace(
        base,
        snapshot=view.current,
        expected_blob=_blob_of(view, base.target),
    )


def execute(
    gateway: Gateway,
    command: str,
    *,
    view: ViewState,
    mode: str,
    last: Instruction | None,
) -> CommandOutcome:
    """执行一条 `:` 命令。**这是唯一一处把文字变成指令的地方。**"""
    text = command.strip()
    if not text:
        return CommandOutcome(view=view, mode=mode, status="", last=last)

    name, _, rest = text.partition(" ")
    rest = rest.strip()
    name = name.lower()

    if name in ("q", "quit", "exit"):
        return CommandOutcome(
            view=view, mode=mode, status="", last=last, quit=True
        )

    if name == "help":
        return CommandOutcome(view=view, mode="help", status="", last=last)

    if name == "refresh":
        return CommandOutcome(
            view=gateway.view(), mode=mode, status="已刷新", last=last
        )

    if name == "read":
        if not rest:
            return CommandOutcome(
                view=view, mode=mode, status="用法：:read <path>", last=last
            )
        try:
            content = gateway.read_text(view.current, rest)
        except SecretHit as exc:
            return CommandOutcome(
                view=view,
                mode=mode,
                status=f"机密拒绝：{exc.path}（规则 {exc.rule}）",
                last=last,
            )
        except Exception as exc:  # noqa: BLE001
            return CommandOutcome(
                view=view,
                mode=mode,
                status=f"读取失败：{type(exc).__name__}: {exc}",
                last=last,
            )
        return CommandOutcome(
            view=view,
            mode="file",
            status=f"read {rest} @ {view.current[:8]}",
            extra=tuple(content.splitlines()),
            last=last,
        )

    if name == "diff":
        before, _, after = rest.partition(" ")
        if not before or not after:
            return CommandOutcome(
                view=view,
                mode=mode,
                status="用法：:diff <before> <after>",
                last=last,
            )
        try:
            changes = gateway.diff(before.strip(), after.strip())
        except Exception as exc:  # noqa: BLE001
            return CommandOutcome(
                view=view,
                mode=mode,
                status=f"比较失败：{type(exc).__name__}: {exc}",
                last=last,
            )
        lines = [
            f"{change.kind:<9} {change.path}  "
            f"{(change.before_blob or '-')[:8]} -> "
            f"{(change.after_blob or '-')[:8]}"
            for change in changes
        ] or ["（没有变化）"]
        return CommandOutcome(
            view=view,
            mode="file",
            status=f"diff {before[:8]} -> {after[:8]}",
            extra=tuple(lines),
            last=last,
        )

    if name == "retry":
        if last is None:
            return CommandOutcome(
                view=view, mode=mode, status="没有可重试的指令", last=last
            )
        updated = _refreshed(last, view)
        view, status, last = _submit(gateway, updated)
        return CommandOutcome(
            view=view, mode=mode, status=status, last=last
        )

    if name == "checkpoint":
        try:
            commit = gateway.checkpoint()
        except Exception as exc:  # noqa: BLE001
            return CommandOutcome(
                view=view,
                mode=mode,
                status=f"checkpoint 失败：{type(exc).__name__}: {exc}",
                last=last,
            )
        status = (
            "没有快照可提交" if commit is None else f"checkpoint {commit[:12]}"
        )
        return CommandOutcome(view=view, mode=mode, status=status, last=last)

    if name == "write":
        path, _, payload = rest.partition(" ")
        if not path:
            return CommandOutcome(
                view=view,
                mode=mode,
                status="用法：:write <path> <text>",
                last=last,
            )
        instruction = _write_instruction(view, path, payload)
        view, status, last = _submit(gateway, instruction)
        return CommandOutcome(
            view=view, mode=mode, status=status, last=last
        )

    return CommandOutcome(
        view=view, mode=mode, status=f"未知命令 {name!r}（:help）", last=last
    )


def run_once(
    *,
    state_dir: str | Path,
    paths: tuple[str, ...],
    width: int = 100,
    height: int = 30,
) -> str:
    gateway = Gateway.open(state_dir=state_dir, paths=paths)
    view = gateway.view()
    return "\n".join(
        render(
            view,
            width=width,
            height=height,
            selected=len(view.snapshots) - 1,
        )
    )


# ----------------------------------------------------------------- 终端


class _Screen:
    """备用屏幕 + 隐藏光标。**失败不致命，照常 print。**"""

    def __init__(self, enabled: bool) -> None:
        self._enabled = enabled

    def __enter__(self) -> _Screen:
        if self._enabled:
            _enable_vt()
            _write("\x1b[?1049h\x1b[?25l\x1b[2J")
        return self

    def __exit__(self, *exc_info: object) -> None:
        if self._enabled:
            _write("\x1b[?25h\x1b[?1049l")


def _write(text: str) -> None:
    sys.stdout.write(text)
    sys.stdout.flush()


def _use_utf8() -> None:
    """Windows 控制台默认 GBK，框线与箭头会直接抛错。"""
    reconfigure = getattr(sys.stdout, "reconfigure", None)
    if reconfigure is None:
        return
    try:
        reconfigure(encoding="utf-8", errors="replace")
    except (LookupError, ValueError):
        return


def _enable_vt() -> None:
    if os.name != "nt":
        return
    try:
        import ctypes  # noqa: PLC0415

        kernel32 = ctypes.windll.kernel32
        handle = kernel32.GetStdHandle(-11)
        mode = ctypes.c_uint32()
        if kernel32.GetConsoleMode(handle, ctypes.byref(mode)):
            kernel32.SetConsoleMode(handle, mode.value | 0x0004)
    except Exception:  # noqa: BLE001
        return


def _read_key() -> str:
    if os.name == "nt":
        import msvcrt  # noqa: PLC0415

        char = msvcrt.getwch()
        if char in ("\x00", "\xe0"):
            code = msvcrt.getwch()
            return {
                "H": "up",
                "P": "down",
                "K": "left",
                "M": "right",
                "G": "home",
                "O": "end",
            }.get(code, "")
        if char == "\r":
            return "enter"
        if char == "\x1b":
            return "esc"
        if char == "\x08":
            return "backspace"
        if char == "\t":
            return "tab"
        if char == "\x03":
            return "ctrl-c"
        return char

    import importlib  # noqa: PLC0415

    select = importlib.import_module("select")
    termios = importlib.import_module("termios")
    tty = importlib.import_module("tty")

    fd = sys.stdin.fileno()
    old = termios.tcgetattr(fd)
    try:
        tty.setraw(fd)
        char = sys.stdin.read(1)
        if char == "\x1b":
            ready, _, _ = select.select([sys.stdin], [], [], 0.02)
            if ready:
                char += sys.stdin.read(1)
                ready, _, _ = select.select([sys.stdin], [], [], 0.02)
                if ready:
                    char += sys.stdin.read(1)
    finally:
        termios.tcsetattr(fd, termios.TCSADRAIN, old)
    return {
        "\x1b[A": "up",
        "\x1b[B": "down",
        "\x1b[C": "right",
        "\x1b[D": "left",
        "\x1b": "esc",
        "\r": "enter",
        "\n": "enter",
        "\x7f": "backspace",
        "\t": "tab",
        "\x03": "ctrl-c",
    }.get(char, char)


def _size(default: tuple[int, int]) -> tuple[int, int]:
    size = shutil.get_terminal_size(default)
    return size.columns, size.lines


def _interactive(gateway: Gateway) -> int:
    view = gateway.view()
    selected = len(view.snapshots) - 1
    mode = "snapshot"
    status = "按 ? 看帮助"
    command: str | None = None
    extra: tuple[str, ...] = ()
    last: Instruction | None = None

    with _Screen(enabled=sys.stdout.isatty()):
        while True:
            width, height = _size((100, 30))
            frame = render(
                view,
                width=width - 1,
                height=height,
                selected=selected,
                mode=mode,
                status=status,
                command=command,
                extra_lines=extra,
            )
            _write("\x1b[H" + "\n".join(frame))
            key = _read_key()

            if key == "ctrl-c":
                return 0

            if command is not None:
                if key == "enter":
                    outcome = execute(
                        gateway, command, view=view, mode=mode, last=last
                    )
                    view, mode, status = (
                        outcome.view,
                        outcome.mode,
                        outcome.status,
                    )
                    extra, last = outcome.extra, outcome.last
                    command = None
                    if outcome.quit:
                        return 0
                elif key == "esc":
                    command = None
                    status = "已取消"
                elif key == "backspace":
                    command = command[:-1]
                elif len(key) == 1 and key.isprintable():
                    command += key
                continue

            if key in ("q", "esc"):
                return 0
            if key == "?":
                mode = "help"
            elif key == ":":
                command = ""
            elif key in ("j", "down"):
                selected = min(selected + 1, len(view.snapshots) - 1)
            elif key in ("k", "up"):
                selected = max(selected - 1, 0)
            elif key == "g":
                selected = 0
            elif key == "G":
                selected = len(view.snapshots) - 1
            elif key == "tab":
                mode = _MODES[(_MODES.index(mode) + 1) % len(_MODES)] if mode in _MODES else "snapshot"
            elif key == "d":
                mode = "diff"
            elif key == "r":
                view = gateway.view()
                selected = min(selected, len(view.snapshots) - 1)
                status = "已刷新"


def _bootstrap_grants(state_dir: Path, paths: tuple[str, ...]) -> Path:
    """为本地 TUI 写出 `grants.jsonl`：human:tui 对所有改世界能力的授权。

    **不静默默认允许**——只有显式传 `--bootstrap-grants` 才写。已有文件不覆盖。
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
            grant_id=f"tui-{entry.capability}-{index}",
            subject="human:tui",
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
        prog="reassay-tui",
        description="最小 L6 客户端：看历史、提交指令、接收反馈。",
    )
    parser.add_argument("--state", required=True, type=Path)
    parser.add_argument(
        "--paths",
        action="append",
        required=True,
        help="工作区路径前缀，必须与创建时一致；可重复。",
    )
    parser.add_argument(
        "--once", action="store_true", help="只画一帧后退出（非交互）。"
    )
    parser.add_argument(
        "--bootstrap-grants",
        action="store_true",
        help="若尚无 grants.jsonl，为 human:tui 写入本地写/执行授权（方便本机试用）。",
    )
    parser.add_argument("--width", type=int, default=100)
    parser.add_argument("--height", type=int, default=30)
    return parser


def main(argv: Sequence[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    _use_utf8()
    paths = tuple(str(item) for item in args.paths)
    if args.bootstrap_grants:
        _bootstrap_grants(args.state, paths)
    if args.once:
        print(
            run_once(
                state_dir=args.state,
                paths=paths,
                width=args.width,
                height=args.height,
            )
        )
        return 0
    gateway = Gateway.open(state_dir=args.state, paths=paths)
    return _interactive(gateway)


if __name__ == "__main__":
    raise SystemExit(main())
