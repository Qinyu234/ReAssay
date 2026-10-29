"""纯渲染：**把 `ViewState` 变成一组等宽文本行，不碰终端。**

交互原语与渲染分离（01 §6.6）：这一层没有键盘、没有时钟、没有颜色，
输入是什么就画什么。TUI 只是它的一个消费方；web 端要复用，也复用同一份
`ViewState`，不必复用这里的布局。

宽度按**显示宽度**算（CJK 占两列），所以中文路径不会把框撑破。
"""

from __future__ import annotations

import unicodedata

from .interface import FactRow, PendingRow, SnapshotRow, ViewState

__all__ = ["display_width", "clip", "pad", "render"]

_SELECTED = "›"
_SEPARATOR = "─"


def display_width(text: str) -> int:
    width = 0
    for char in text:
        if unicodedata.combining(char):
            continue
        width += 2 if unicodedata.east_asian_width(char) in ("W", "F") else 1
    return width


def clip(text: str, width: int) -> str:
    """按显示宽度截断。**不切半个宽字符。**"""
    if width <= 0:
        return ""
    out: list[str] = []
    used = 0
    for char in text:
        char_width = display_width(char)
        if used + char_width > width:
            break
        out.append(char)
        used += char_width
    return "".join(out)


def pad(text: str, width: int) -> str:
    return clip(text, width) + " " * max(0, width - display_width(text))


def _short(value: str, length: int = 10) -> str:
    return value[:length]


def _history_lines(view: ViewState, selected: int, width: int) -> list[str]:
    rows: list[str] = [f"history  {len(view.snapshots)}"]
    for index, snapshot in enumerate(view.snapshots):
        marker = _SELECTED if index == selected else " "
        current = "*" if snapshot.snapshot_id == view.current else " "
        changed = len(snapshot.changes)
        line = (
            f"{marker}{current}{snapshot.ordinal:>3} "
            f"{_short(snapshot.snapshot_id, 8)} +{changed}"
        )
        rows.append(clip(line, width))
    return rows


def _snapshot_lines(snapshot: SnapshotRow, width: int) -> list[str]:
    lines = [
        f"snapshot {snapshot.snapshot_id}",
        f"ordinal  {snapshot.ordinal}",
        f"parent   {snapshot.parent or '-'}",
        f"paths    {len(snapshot.paths)}",
    ]
    if snapshot.changes:
        lines.append("")
        lines.append("changes vs parent")
        for change in snapshot.changes:
            before = _short(change.before_blob, 8) if change.before_blob else "-"
            after = _short(change.after_blob, 8) if change.after_blob else "-"
            lines.append(f"{change.kind:<9} {change.path}  {before} -> {after}")
    return [clip(line, width) for line in lines]


def _diff_lines(snapshot: SnapshotRow, width: int) -> list[str]:
    lines = [f"diff  {snapshot.parent or '-'} -> {snapshot.snapshot_id}"]
    if not snapshot.changes:
        lines.append("（没有变化）")
    for change in snapshot.changes:
        before = _short(change.before_blob, 8) if change.before_blob else "-"
        after = _short(change.after_blob, 8) if change.after_blob else "-"
        lines.append(f"{change.kind:<9} {change.path}  {before} -> {after}")
    return [clip(line, width) for line in lines]


def _help_lines() -> list[str]:
    return [
        "keys",
        "j / ↓     下一条历史        k / ↑     上一条",
        "g / G     最早 / 当前       tab       切换视图",
        "d         差异              r         刷新",
        "?         帮助              q         退出",
        "",
        "commands",
        ":write <path> <text>   写一条指令（基线=当前快照）",
        ":read <path>            读当前快照里的文件",
        ":diff <before> <after>  比较两个快照",
        ":checkpoint             把 WAL 批量提交成 git commit",
        ":retry                  用当前快照重试上一条指令",
        ":help / :quit",
    ]


def _pending_lines(view: ViewState, width: int) -> list[str]:
    lines = [f"pending  {len(view.pending)}"]
    for action in view.pending:
        lines.append(
            clip(
                f"{_short(action.action_id, 12)} {action.state:<8} "
                f"{action.capability} {action.target} {action.note or ''}",
                width,
            )
        )
    if not view.pending:
        lines.append("（没有等待收敛的动作）")
    return lines


def _fact_lines(view: ViewState, width: int) -> list[str]:
    lines = [f"facts  {len(view.facts)}"]
    for fact in view.facts:
        payload = fact.payload.replace("\n", " ")
        lines.append(
            clip(
                f"{fact.seq:>3} {fact.kind:<12} {fact.subject[:8]:<8} {payload}",
                width,
            )
        )
    return lines


def _two_columns(
    left: list[str], right: list[str], left_width: int, total_width: int
) -> list[str]:
    right_width = max(10, total_width - left_width - 3)
    rows = max(len(left), len(right))
    out: list[str] = []
    for index in range(rows):
        lhs = pad(left[index], left_width) if index < len(left) else " " * left_width
        rhs = clip(right[index], right_width) if index < len(right) else ""
        out.append(f"{lhs} │ {rhs}".rstrip())
    return out


def render(
    view: ViewState,
    *,
    width: int = 100,
    height: int = 30,
    selected: int | None = None,
    mode: str = "snapshot",
    status: str = "",
    command: str | None = None,
    extra_lines: tuple[str, ...] = (),
) -> tuple[str, ...]:
    """画一帧。**总是恰好 `height` 行，每行不超过 `width` 列。**"""
    width = max(40, width)
    height = max(8, height)
    if selected is None:
        selected = len(view.snapshots) - 1
    selected = max(0, min(selected, len(view.snapshots) - 1))

    header = (
        f"Reassay · L6  {_short(view.current, 12)}  "
        f"history {len(view.snapshots)}  pending {len(view.pending)}  "
        f"facts {len(view.facts)}"
    )
    paths = "paths  " + (", ".join(view.paths) if view.paths else "-")
    lines: list[str] = [clip(header, width), clip(paths, width)]

    body_rows = max(1, height - 6)
    left_width = min(30, max(20, width // 3))
    if selected < len(view.snapshots):
        snapshot = view.snapshots[selected]
    else:
        snapshot = SnapshotRow(0, "", None, (), (), ())

    if mode == "facts":
        detail = _fact_lines(view, width)
    elif mode == "pending":
        detail = _pending_lines(view, width)
    elif mode == "diff":
        detail = _diff_lines(snapshot, width)
    elif mode == "file":
        detail = list(extra_lines)
    elif mode == "help":
        detail = _help_lines()
    else:
        detail = _snapshot_lines(snapshot, width)

    lines.append(_SEPARATOR * width)
    if width >= 72:
        body = _two_columns(
            _history_lines(view, selected, left_width),
            detail,
            left_width,
            width,
        )
    else:
        body = _history_lines(view, selected, width) + [""] + detail
    lines.extend(body[:body_rows])
    lines.extend([""] * (body_rows - len(body[:body_rows])))
    lines.append(_SEPARATOR * width)

    lines.append(clip(status, width) if status else "")
    footer = (
        f":{command}"
        if command is not None
        else "q 退出  j/k 历史  tab 视图  d 差异  r 刷新  : 指令  ? 帮助"
    )
    lines.append(clip(footer, width))

    return tuple(pad(line, width) for line in lines[:height])


def fact_line(fact: FactRow) -> str:
    """一条事实的单行摘要。**给状态栏用，不改变事实本身。**"""
    return f"{fact.seq} {fact.kind} {fact.subject} {fact.payload[:80]}"


def pending_line(action: PendingRow) -> str:
    return f"{action.action_id} {action.state} {action.capability} {action.target}"
