"""重放指令：**把一次改变压成"能重做一遍它的最小指令"。**

用户 2026-10-30 的要求只有一句：

> **"最小信息就是可重放的最小指令 + 所需信息。注意的是重放只考虑 A 操作前后的重放。"**

拆成三条判据，这一层只做第一条：

1. **最小**：在几条同形指令里取短的。行号形态 `edit p 10 12 "x"` 比形态 1
   `edit p "<整段旧文本>" "x"` 短——**前提是基线对得上**；
2. **可重放**：把它再送进 `accept()` 一次，能产出同一个结果（同一个新快照内容）；
3. **只对 A 前后的两个快照成立**：行号是**那条指令自己的基线**上的行号。
   基线对不上，那不是重放——那是另一条动作，走正常授权。

## 为什么不做 diff

用户 2026-10-30 纠正过一次："diff 只是我举个例子，总之我要求重放指令最小"。
所以这里**不产出**"改了哪几行"这种供展示用的结构；产出的是**指令文本**。
`diff` 只是算它的中间量。

## 最小的形状

| 改变 | 最小重放指令 | 为什么它最小 |
|---|---|---|
| 换掉连续的一段行 | `edit p <line> <to> "<新文本>"` | 比形态 1 短（不用抄旧文本） |
| 插入若干行 | `insert p <line> "<行>"` × N | 每条只带那一行 |
| 删掉连续的一段行 | `edit p <line> <to> ""` | 空串就是"这段没了" |
| 只换掉一段**唯一**文本的中间 | `edit p "<old>" "<new>"` | 行号形态在这里更短，仍然选行号 |

**一条指令改不了不连续的多处**，所以那种情况给**多条**（用户 2026-10-30 选的是
"多条指令"）。列表顺序就是重放顺序，**必须按序执行**——第二条依赖第一条的结果。

## 重放指令的基线

每条重放指令都带 `line`（相对**上一次改动之后**的内容）。这不是可有可无的注释：
`insert` 之后行号已经挪了，所以第 N 条指令的行号必须按前 N-1 条都执行完的文本算。
`Replay` 里的 `steps` 就是这个顺序，`base` 是**第一条**要依据的快照。
"""

from __future__ import annotations

import difflib
from dataclasses import dataclass

from .command import format_command
from .command import Command

__all__ = [
    "Step",
    "Replay",
    "replay_of_edit",
    "replay_of_insert",
    "replay_of_write",
    "replay_of_delete",
    "replay_of_move",
    "replay_of_copy",
]


@dataclass(frozen=True, slots=True)
class Step:
    """重放的一步：一条指令 + 它相对**执行到这一步时**的内容。"""

    command: str
    """完整的指令文本，可以直接送进 `accept()`。"""
    summary: str
    """一句话说明这一步做了什么（给人看，不参与重放）。"""

    def to_json(self) -> dict[str, object]:
        return {"command": self.command, "summary": self.summary}


@dataclass(frozen=True, slots=True)
class Replay:
    """一次改变的重放方案。**`steps` 为空表示这次没有改变任何东西。**"""

    base: str
    """第一条指令依据的快照——**A 操作前后里的"前"**。"""
    steps: tuple[Step, ...]
    final: str
    """执行完所有步骤后应当得到的快照。重放的人可以拿它对账。"""

    @property
    def empty(self) -> bool:
        return not self.steps

    def commands(self) -> tuple[str, ...]:
        return tuple(step.command for step in self.steps)

    def to_json(self) -> dict[str, object]:
        return {
            "base": self.base,
            "final": self.final,
            "empty": self.empty,
            "commands": list(self.commands()),
            "steps": [step.to_json() for step in self.steps],
        }


# ---------------------------------------------------------------- 文本层面的压缩


def _quote(value: str) -> str:
    """写进指令文本的参数。**与 `command.format_command` 同一套引号规则。**"""
    return format_command(Command(name="x", args=(value,))).removeprefix("x ")


def _opcodes(
    before: list[str], after: list[str]
) -> list[tuple[str, int, int, int, int]]:
    return [
        (str(tag), i1, i2, j1, j2)
        for tag, i1, i2, j1, j2 in difflib.SequenceMatcher(
            None, before, after, autojunk=False
        ).get_opcodes()
    ]


def _lines_replay(path: str, before: list[str], after: list[str]) -> list[Step]:
    """把"一份文本变成另一份"压成**最少的行级指令**。

    只在**行**这个粒度上压：指令文本里唯一能改内容的写法就是
    `edit <line> <to>` / `insert <line>`，它们都认行。

    `before` / `after` 都是 `split_lines()` 的结果（1-based 行号 = 下标 + 1）。

    ## 为什么不直接用 opcodes 的边界

    `SequenceMatcher` 求的是**最长公共子序列**，它不关心"这些差异要几条指令"。
    两者会打架，实例（`1 2 THREE 4 5` → `1 2 TWO THREE 5`）：

    ```text
    opcodes   equal(1,2) insert(TWO) equal(THREE) delete(4) equal(5)
              → 两条：insert 3 TWO + 编辑 4 行
    最少      edit 3 3 TWO + edit 4 4 ""  也是两条
    但也可以是 edit 3 3 "TWO" 一条 + 删一行 —— 同样两条
    ```

    所以这里不逐 opcode 输出，而是把**相邻的差异**攒成一段再出指令：
    - 有心里的"删掉哪几行"（`delete_start..delete_end`）；
    - 有"换成哪些新行"（`pending_insert`）；
    - 遇到 `equal` 就 flush 成**一条** `edit`。

    合法指令只有三种形状，所以"最少指令" = **最少的连续差异段数**。
    """
    steps: list[Step] = []
    new_lines: list[str] = []
    delete_start: int | None = None
    delete_end: int = 0
    insert_anchor: int = 1
    shift: int = 0
    """前面几条改动让后面的行号**挪了几行**。

    这是最容易被漏掉的一处：`insert p 3 TWO` 之后，原来的第 4 行变成第 5 行，
    所以下一条 `edit` 若还是按**拍初**的行号写，就会删错行。重放指令里的行号
    必须按**执行到那一步时**的内容算——那正是"重放"与"原始指令"的差别。
    """

    def flush() -> None:
        """把攒下的差异收成**一条** `edit`；纯插入则每一行一条 `insert`。"""
        nonlocal new_lines, delete_start, delete_end, shift
        if delete_start is None and not new_lines:
            return
        if delete_start is None:
            # 纯插入：没有旧行可换。新行成为第 line 行，之后每插一行再往后挪。
            for offset, text in enumerate(new_lines):
                line = insert_anchor + offset
                steps.append(
                    Step(
                        command=f"insert {path} {line} {_quote(text)}",
                        summary=f"插入第 {line} 行",
                    )
                )
            shift += len(new_lines)
        else:
            # 删掉的那段行号要加上前面改动造成的位移。
            line = delete_start + shift
            to = delete_end + shift
            body = _quote("\n".join(new_lines))
            steps.append(
                Step(
                    command=f"edit {path} {line} {to} {body}",
                    summary=(
                        f"第 {line}…{to} 行换成 {len(new_lines)} 行"
                        if new_lines
                        else f"删掉第 {line}…{to} 行"
                    ),
                )
            )
            # 这段被换掉了：新行数 - 旧行数 = 后面的位移变化。
            shift += len(new_lines) - (delete_end - delete_start + 1)
        new_lines = []
        delete_start = None
        delete_end = 0

    for tag, i1, i2, j1, j2 in _segments(before, after):
        if tag == "equal":
            flush()
            insert_anchor = i2 + 1
            continue
        if delete_start is None and not new_lines:
            insert_anchor = i1 + 1
        if tag in ("delete", "replace") and delete_start is None:
            delete_start = i1 + 1
        if tag in ("delete", "replace"):
            delete_end = i2
        new_lines.extend(after[j1:j2])
    flush()
    return steps


def _segments(
    before: list[str], after: list[str]
) -> list[tuple[str, int, int, int, int]]:
    """差异段——**不是 `SequenceMatcher` 的原样输出，而是"最少指令"的那一份。**

    `SequenceMatcher` 求的是**最长公共子序列**，它不关心"这些差异要几条指令"。
    两者会打架，实例（`1 2 THREE 4 5` → `1 2 TWO THREE 5`）：

    ```text
    opcodes   equal(1,2) insert(TWO) equal(THREE) delete(4) equal(5)
              → 两段差异 → 两条指令
    整段换     equal(1,2) replace(THREE,4 → TWO,THREE) equal(5)
              → 一段差异 → **一条**指令
    ```

    `SequenceMatcher` 保留了 `THREE` 当公共行，于是它前后各出现一段差异；
    但把 `THREE 4` 整段换成 `TWO THREE` 只要一条 `edit`。**后者更小。**

    所以这里把所有"可能的分段"都算一遍，选**指令文本总长最短**的那份——
    不是"段数最少"。两者会打架：把整份文件当成一段 `replace` 段数最少（1），
    但要抄全文，比"两条小 `edit`"长得多。**"最小"指的是指令短，不是条数少。**

    分段只可能在 `SequenceMatcher` 给出的边界处切：一段连续差异内部的任意切点
    都只会让指令变长。

    `_score` 的口径与 `_lines_replay` 生成指令时的字符串一致（路径前缀固定，
    比较时省略）。
    """
    base = _opcodes(before, after)
    best = base
    best_score = _score(base, after)
    for start in range(len(base)):
        for end in range(start + 1, len(base) + 1):
            window = base[start:end]
            if all(tag == "equal" for tag, *_ in window):
                continue
            i0 = window[0][1]
            i1 = window[-1][2]
            j0 = window[0][3]
            j1 = window[-1][4]
            merged = [
                *base[:start],
                (
                    "replace"
                    if (i1 > i0 and j1 > j0)
                    else "delete"
                    if i1 > i0
                    else "insert",
                    i0,
                    i1,
                    j0,
                    j1,
                ),
                *base[end:],
            ]
            score = _score(merged, after)
            if score < best_score:
                best, best_score = merged, score
    return best


def _score(
    segments: list[tuple[str, int, int, int, int]], after: list[str]
) -> tuple[int, int]:
    """这份分段会生成多长的指令。**只用来比大小，不产出指令。**

    返回 `(总字符数, 段数)`：字符数相同就取段数少的（更少的指令更好读）。
    长度按"每个非 equal 段带上它的新文本"估——那正是指令的主要体积。
    """
    total = 0
    count = 0
    for tag, i1, i2, j1, j2 in segments:
        if tag == "equal":
            continue
        count += 1
        # 行号部分按位数估（10 行以内 1 位、100 行以内 2 位…）
        total += 3 + len(str(i1 + 1)) + len(str(max(i2, 1)))
        total += sum(len(line) + 1 for line in after[j1:j2])
    return (total, count)


def _assemble(
    *, base: str, final: str, steps: list[Step]
) -> Replay:
    return Replay(base=base, final=final, steps=tuple(steps))


# ---------------------------------------------------------------- 各条指令的重放


def replay_of_write(
    path: str, *, before: str | None, after: str, base: str, final: str
) -> Replay:
    """`write` 的重放：**把整份换掉这件事压成最小的行级改动**。

    `before` 是 `None`（路径原本不存在）时，整份都是新内容；那就用
    `write` 自己的文本——那是"从无到有"的唯一写法，也是最少的。
    """
    if before is None:
        return _assemble(
            base=base,
            final=final,
            steps=[
                Step(
                    command=f"write {path} {_quote(after)}",
                    summary="整份写入（原本不存在）",
                )
            ],
        )
    if before == after:
        return _assemble(base=base, final=final, steps=[])
    return _assemble(
        base=base,
        final=final,
        steps=_lines_replay(path, _lines(before), _lines(after)),
    )


def replay_of_edit(
    path: str,
    *,
    before: str,
    after: str,
    base: str,
    final: str,
    line: int | None = None,
    to: int | None = None,
    data: str | None = None,
) -> Replay:
    """`edit` 的重放。

    **按行号改的那条指令，重放就是它自己**（去掉元数据）：参数里的行号与文本
    已经是"最小信息"，再压也压不掉什么，反而要多算一遍。

    形态 1（string replace）**不知道被换掉的行**，所以要走一次行级比较——
    它可能改的是一段里的几个字，也可能是几行，行级比较给出的是行级最小。
    """
    if line is not None and to is not None and data is not None:
        return _assemble(
            base=base,
            final=final,
            steps=[
                Step(
                    command=f"edit {path} {line} {to} {_quote(data)}",
                    summary=f"第 {line}…{to} 行换掉",
                )
            ],
        )
    return _assemble(
        base=base,
        final=final,
        steps=_lines_replay(path, _lines(before), _lines(after)),
    )


def replay_of_insert(
    path: str, *, line: int, data: str, base: str, final: str
) -> Replay:
    """`insert` 的重放就是它自己：**一条指令只插一行，没有再小的了。**"""
    return _assemble(
        base=base,
        final=final,
        steps=[
            Step(
                command=f"insert {path} {line} {_quote(data)}",
                summary=f"插入第 {line} 行",
            )
        ],
    )


def replay_of_delete(
    path: str, *, base: str, final: str
) -> Replay:
    """`delete_path` 的重放就是它自己。**内容在对象库里，删指令足以重做。**

    **没有 `content` 参数**（`vulture` 报出来的）：函数体从来不看它，
    而"删掉的内容"本来就在对象库里——留着它会让调用方以为要先读一遍。
    """
    return _assemble(
        base=base,
        final=final,
        steps=[
            Step(command=f"delete_path {path}", summary=f"删掉 {path}"),
        ],
    )


def replay_of_move(
    source: str, destination: str, *, base: str, final: str
) -> Replay:
    """`move_path` 的重放就是它自己——**一条指令改两处，已经是最小。**"""
    return _assemble(
        base=base,
        final=final,
        steps=[
            Step(
                command=f"move_path {source} {destination}",
                summary=f"{source} → {destination}",
            )
        ],
    )


def replay_of_copy(
    source: str, destination: str, *, base: str, final: str
) -> Replay:
    """`copy_path` 的重放就是它自己。"""
    return _assemble(
        base=base,
        final=final,
        steps=[
            Step(
                command=f"copy_path {source} {destination}",
                summary=f"{source} → {destination}",
            )
        ],
    )


# ---------------------------------------------------------------- 内部

def _lines(text: str) -> list[str]:
    from .editing import split_lines  # noqa: PLC0415 — 避免与 editing 成环

    return split_lines(text)
