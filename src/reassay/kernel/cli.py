"""只读检查 CLI：`python -m reassay.kernel.cli`。

不是 web GUI，也不是产品交互面——只是让人能在不起服务的情况下看清
"现在在哪、历史是什么、谁还没收敛"。产品面只有网页一个。
"""

from __future__ import annotations

import argparse
import datetime as dt
from collections.abc import Sequence
from pathlib import Path

from .state import OutOfScope, StateError
from .timeline import Timeline

__all__ = ["main"]


def _short(value: str) -> str:
    return value[:12]


def _stamp(at: float | None) -> str:
    """时间戳给人看。**没有就写 `-`，不编一个。**"""
    if at is None:
        return "-"
    return dt.datetime.fromtimestamp(at).strftime("%Y-%m-%d %H:%M:%S")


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
    sub.add_parser("history", help="列出快照链（带时间戳）。")

    diff = sub.add_parser("diff", help="比较两个快照。")
    diff.add_argument("before")
    diff.add_argument("after")

    show = sub.add_parser("show", help="列出某个快照的版本表，或读一条路径。")
    show.add_argument("snapshot")
    show.add_argument("--path", default=None)

    # **按时间定位**：`at` 回答"那个时刻世界是什么样"，`--at` 给的是**前一条**；
    # `--since/--until` 列出时间窗里的每一条。两者都只认带时间戳的快照。
    at = sub.add_parser("at", help="某个时刻的快照（那一刻之后世界的样子）。")
    at.add_argument("when", help="ISO 时间（2026-10-31T11:35:00）或 Unix 秒。")

    window = sub.add_parser("between", help="时间窗里的快照。")
    window.add_argument("--since", default=None, help="起点（含）。")
    window.add_argument("--until", default=None, help="终点（含）。")

    sub.add_parser("pending", help="列出尚未收敛的动作。")

    facts = sub.add_parser("facts", help="列出最近的事实。")
    facts.add_argument("-n", "--limit", type=int, default=20)

    return parser


def _parse_when(raw: str | None) -> float | None:
    """`2026-10-31T11:35:00` 或 Unix 秒。**两种都认**——人写前者，机器写后者。"""
    if raw is None:
        return None
    text = raw.strip()
    if not text:
        raise ValueError("时间不能为空。")
    try:
        return float(text)
    except ValueError:
        pass
    try:
        # 本地时区：CLI 是给人看的，而人写的时间就是他的本地时间。
        return dt.datetime.fromisoformat(text).timestamp()
    except ValueError as exc:
        raise ValueError(
            f"时间 {raw!r} 看不懂；给 ISO（2026-10-31T11:35:00）或 Unix 秒。"
        ) from exc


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
                f"{snapshot.ordinal:>3}  {_stamp(snapshot.at)}  "
                f"{_short(snapshot.snapshot_id)}  parent={parent}  {paths}"
            )
        return 0

    if args.command == "at":
        snapshot = timeline.snapshot_at(_parse_when(args.when) or 0.0)
        print(
            f"{snapshot.ordinal:>3}  {_stamp(snapshot.at)}  "
            f"{_short(snapshot.snapshot_id)}"
        )
        return 0

    if args.command == "between":
        since = _parse_when(args.since)
        until = _parse_when(args.until)
        rows = timeline.snapshots_between(since, until)
        if not rows:
            print("（这个时间窗里没有快照）")
            return 0
        for snapshot in rows:
            print(
                f"{snapshot.ordinal:>3}  {_stamp(snapshot.at)}  "
                f"{_short(snapshot.snapshot_id)}"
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
