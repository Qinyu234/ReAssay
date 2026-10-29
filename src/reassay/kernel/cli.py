"""只读检查 CLI：`python -m reassay.kernel.cli`。

不是 TUI，也不是产品交互面——只是让人能在不起服务的情况下看清
"现在在哪、历史是什么、谁还没收敛"。交互形态仍未设计。
"""

from __future__ import annotations

import argparse
from collections.abc import Sequence
from pathlib import Path

from .state import OutOfScope, StateError
from .timeline import Timeline

__all__ = ["main"]


def _short(value: str) -> str:
    return value[:12]


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="reassay-kernel",
        description="只读检查 Reassay kernel 状态目录。",
    )
    parser.add_argument(
        "--state",
        required=True,
        type=Path,
        help="状态目录（包含 objects/、snapshots.jsonl、facts.jsonl、actions.jsonl）。",
    )
    parser.add_argument(
        "--paths",
        action="append",
        required=True,
        help="工作区路径前缀，必须与创建时的范围一致；可重复给出。",
    )
    sub = parser.add_subparsers(dest="command", required=True)

    sub.add_parser("status", help="当前快照、历史数、pending 数、事实数。")
    sub.add_parser("history", help="列出快照链。")

    diff = sub.add_parser("diff", help="比较两个快照。")
    diff.add_argument("before")
    diff.add_argument("after")

    show = sub.add_parser("show", help="列出某个快照的版本表，或读一条路径。")
    show.add_argument("snapshot")
    show.add_argument("--path", default=None)

    sub.add_parser("pending", help="列出尚未收敛的动作。")

    facts = sub.add_parser("facts", help="列出最近的事实。")
    facts.add_argument("-n", "--limit", type=int, default=20)

    return parser


def main(argv: Sequence[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    try:
        timeline = Timeline.open(
            state_dir=args.state, paths=tuple(str(item) for item in args.paths)
        )
        return _dispatch(args, timeline)
    except (StateError, OutOfScope, ValueError, OSError) as exc:
        print(f"错误：{type(exc).__name__}: {exc}")
        return 2


def _dispatch(args: argparse.Namespace, timeline: Timeline) -> int:
    if args.command == "status":
        summary = timeline.summary()
        print(f"current   {summary.current}")
        print(f"snapshots {summary.snapshots}")
        print(f"pending   {summary.pending}")
        print(f"facts     {summary.facts}")
        print(f"paths     {', '.join(summary.paths) if summary.paths else '-'}")
        return 0

    if args.command == "history":
        for snapshot in timeline.history():
            parent = _short(snapshot.parent) if snapshot.parent else "-"
            paths = ", ".join(snapshot.paths) if snapshot.paths else "-"
            print(
                f"{snapshot.ordinal:>3}  {_short(snapshot.snapshot_id)}  "
                f"parent={parent}  {paths}"
            )
        return 0

    if args.command == "diff":
        difference = timeline.diff(args.before, args.after)
        for change in difference.changes:
            before = _short(change.before.blob) if change.before else "-"
            after = _short(change.after.blob) if change.after else "-"
            print(f"{change.kind.value:<9} {change.path}  {before} -> {after}")
        return 0

    if args.command == "show":
        snapshot = timeline.snapshot(args.snapshot)
        if args.path is not None:
            data = timeline.read(snapshot.snapshot_id, str(args.path))
            print(data.decode("utf-8", errors="replace"), end="")
            return 0
        for path, version in snapshot.versions:
            print(f"{path}  {version.blob}  v{version.ordinal}")
        return 0

    if args.command == "pending":
        for action in timeline.pending():
            note = action.note or "-"
            print(
                f"{action.action_id}  {action.state.value}  "
                f"{action.capability} {action.target}  {note}"
            )
        return 0

    if args.command == "facts":
        for fact in timeline.recent_facts(args.limit):
            payload = fact.payload.replace("\n", " ")
            print(
                f"{fact.seq:>3}  {fact.kind.value:<12}  {fact.subject:<10}  "
                f"{payload[:120]}"
            )
        return 0

    print(f"未知命令 {args.command!r}")
    return 2


if __name__ == "__main__":
    raise SystemExit(main())
