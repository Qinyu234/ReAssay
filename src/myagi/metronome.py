"""节拍器（metronome）—— **I/O 文件变了，或本地时钟到了，才走下一步**。

## 用户 2026-10-25 定的核心

> **"我认为 tick 是核心，但是准确说是根据 I/O 文件监听，如果 I/O 文件有变更，我们再下一步。"**
> **"这个节拍器很明显需要接入本地时钟。"** → 确认：**时间也能触发推进（主动节拍）**
> **"内置 PI 的基础指令，再加入一些常见文件操作。"** → 确认：**PI bash 四指令**
> **"不是绕过锁，而是锁住不让过"**
> **"同文件修改如果后来的先改了就需要回滚，然后裁决冲突。"** → 确认：**两者都 pending**
> **"时间戳我一般认为使用的是看到内容的时间。"**

所以一拍是：

```text
    tick()
      │
      ├─ 文件变了？  ┐
      │              ├─ 任一成立 → 推进
      ├─ 到点了？    ┘
      │              └─ 都不成立 → advanced=False，返回
      ▼
    ┌─────────────────────────────────────┐
    │ 1. 推进拍号，生成 Snapshot（带 wall）  │
    │ 2. 读出 read_seq 之后的新指令          │
    │ 3. **乱序检查**：同文件 seen_at 反序    │
    │      → 双方都 STALE，都置 pending      │
    │ 4. 逐条执行（bash / remove 也要过锁）   │
    │ 5. 结果写回 I/O 文件                   │
    │ 6. 每条指令一条记录                    │
    └─────────────────────────────────────┘
      │
      ▼
    Tick(advanced=True, ...)
```

## 这个文件为什么能"零磁盘"

它**不做任何文件读写**。所有接触 IO 文件的动作都经过注入的 ``IoFile`` 协议：

- 生产：``FileIoFile``（真的读写磁盘）
- 测试：``FakeIoFile``（内存）

**节拍器自己不认识磁盘。** 这不是洁癖——用户 OS 类比的全部意义就在这：
内核不碰设备，只处理 trap；节拍器不碰磁盘，只处理指令。

**但它会用时钟** —— 用户明确要求接入本地时钟，所以 ``time`` 在这里是允许的。
``tests/test_no_disk_in_core.py`` 禁磁盘类 import，放开了 ``time``。
"""

from __future__ import annotations

import time
from dataclasses import dataclass, replace
from typing import Callable, Mapping, Protocol

from .io_gate import IoFile
from .record import Record
from .types import (
    Conflict,
    Entry,
    Instruction,
    InstructionRegistry,
    InstructionVerb,
    Kind,
    Outcome,
    Provenance,
    Ref,
    Resolution,
    Snapshot,
    Status,
    Tick,
    Workspace,
    _normalize,
    digest,
)

__all__ = [
    "Metronome",
    "Executor",
    "NotFound",
    "VirtualText",
    "Clock",
    "LocalClock",
    "FakeClock",
]


class Clock(Protocol):
    """**本地时钟。**

    做成协议是为了可以注入假时钟——主动节拍靠时间推进，
    如果不能控制时间，"到点了才推进"就测不了。
    """

    def now(self) -> float:
        """当前时刻（秒）。"""
        ...


class LocalClock:
    """真实本地时钟。"""

    def now(self) -> float:
        return time.time()


@dataclass
class FakeClock:
    """测试用时钟。**手动拨。**"""

    current: float = 0.0

    def now(self) -> float:
        return self.current

    def advance(self, seconds: float) -> None:
        self.current += seconds


class NotFound(KeyError):
    """目标不在虚拟文本区里。"""


class VirtualText:
    """**被操作的文本区。**

    ## 用户 2026-10-25

    > **"内部可编辑空间和选择工作空间就冻结。"**
    > **"如果检测到被锁的内容被更改，校验后按照内部快照更新"** ——
    > 确认后：不自动裁决，置 pending 等人确认。

    "冻结"在这里的落实：

    1. **``Workspace.paths`` 一次定死**——定了就不能追加（类型是 frozen）
    2. **范围外的写入直接 ``OUT_OF_SCOPE``**，不静默忽略
    3. **范围内被 ``Lock`` 覆盖的路径**，外部写入要过校验：
       内容与锁记录不一致 → ``LOCKED``，**不覆盖、不拒绝、置 pending**

    ## 为什么它不做 I/O

    这是"虚拟机的内存"。外部世界改不到它，**只能通过 Instruction 改**。
    真实的文件系统在 ``FileIoFile`` 那边。
    """

    def __init__(self, workspace: Workspace) -> None:
        self._workspace = workspace
        self._content: dict[str, str] = {
            lock.path: lock.content for lock in workspace.locks
        }
        self._history: list[dict[str, str]] = [dict(self._content)]

    @property
    def workspace(self) -> Workspace:
        return self._workspace

    def read(self, target: str) -> str:
        if not self._workspace.contains(target):
            raise NotFound(f"{target} 不在工作空间 {self._workspace.name} 内。")
        return self._content.get(target, "")

    def fingerprint(self, target: str) -> str:
        return digest(self.read(target))

    def check(self, target: str, new_content: str) -> Conflict:
        """判断一次写入能不能直接生效。**只判断，不改。**"""
        if not self._workspace.contains(target):
            return Conflict.OUT_OF_SCOPE
        lock = self._workspace.lock_for(target)
        if lock is None:
            return Conflict.NONE
        return Conflict.NONE if lock.matches(new_content) else Conflict.LOCKED

    def apply(self, target: str, new_content: str) -> None:
        """真正写入。**调用方必须先 ``check``。**"""
        self._content[target] = new_content

    def remove(self, target: str) -> None:
        self._content.pop(target, None)

    def move(self, src: str, dst: str) -> None:
        self._content[dst] = self._content.pop(src, "")

    def exists(self, target: str) -> bool:
        return target in self._content

    def check_touch(self, target: str) -> Conflict:
        """判断一次**可能触碰**（``bash`` / ``remove`` / ``move``）会不会撞锁。

        与 ``check`` 的区别：这里不知道内容，只知道"要碰这个路径"。
        被锁住的东西**一律不让碰**——用户说的
        **"不是绕过锁，而是锁住不让过"**。

        ## 顺序很重要：**先查锁，再查范围**

        ``bash rm -rf docs`` 的 ``target`` 是 ``docs`` 这个目录本身。
        它不在 ``paths=("docs/",)`` 里（那个前缀要求 ``docs/`` 开头），
        但它**包含**被锁的 ``docs/principles.md``。

        先查范围的话会报 ``OUT_OF_SCOPE``——**漏掉了"它要删掉锁住的东西"**。
        那正是最该被拦住的一种。
        """
        if self._workspace.touching_lock(target) is not None:
            return Conflict.LOCKED
        if not self._workspace.contains(target):
            return Conflict.OUT_OF_SCOPE
        return Conflict.NONE

    # ------------------------------------------------------------ 快照

    def snapshot_state(self) -> dict[str, str]:
        """**当前内容的完整状态。** 用于"跑完比结果"。"""
        return dict(self._content)

    def clone(self) -> "VirtualText":
        """复制一份**完全独立**的文本区。

        ## 为什么要它

        用户 2026-10-25：**"先判断明显不会有交集，再使用副本进行对比。"**
        **"可以直接运行后判断是否相同。不同则进行判定。"**

        所以冲突判定要**在各跑一次的副本上**做，而不是直接改真区。
        副本必须独立——共享任何可变状态都会让"各跑一次"变成"互相干扰"。
        """
        twin = VirtualText(self._workspace)
        twin._content = dict(self._content)
        twin._history = [dict(self._content)]
        return twin

    def checkpoint(self) -> int:
        """记下当前内容，返回它的序号。

        用户 2026-10-25：**"回退到没有上一轮冲突的快照。"**

        没有这一步就退不回去——"冲突前的文本是什么"必须被真的存下来，
        不能指望"外部改的东西没生效"就等于"内容没变"
        （同一拍里没有冲突的那些写入**是生效了的**）。
        """
        self._history.append(dict(self._content))
        return len(self._history) - 1

    def restore(self, checkpoint: int) -> None:
        """回到某个检查点。

        **不删除历史**，只是把当前内容换回去——
        历史面照样记得发生过什么（判据 #9）。
        """
        if not 0 <= checkpoint < len(self._history):
            raise NotFound(f"没有第 {checkpoint} 个检查点。")
        self._content = dict(self._history[checkpoint])

    @property
    def last_checkpoint(self) -> int:
        return len(self._history) - 1


# 一个执行器：给定指令与文本区，返回 (新内容 | None, 摘要)
Executor = Callable[[Instruction, VirtualText], tuple[str | None, str]]


@dataclass(slots=True)
class _State:
    tick: int = 0
    io_digest: str = ""
    read_seq: int = 0
    wall: float = 0.0


class Metronome:
    """**时序 + 调度决策器。**

    - ``io``：I/O 文件面
    - ``text``：被操作的文本区
    - ``record``：历史面
    - ``clock``：本地时钟（**主动节拍要用**）
    - ``interval``：主动节拍间隔（秒）；``0`` 表示只看文件

    **它不碰磁盘**，但**会用时钟**——用户 2026-10-25 明确要求接入本地时钟。
    """

    def __init__(
        self,
        *,
        io: IoFile,
        text: VirtualText,
        registry: InstructionRegistry,
        record: Record | None = None,
        executor: Executor | None = None,
        clock: Clock | None = None,
        interval: float = 1.0,
    ) -> None:
        self._io = io
        self._text = text
        self._record = record if record is not None else Record()
        self._executor = executor if executor is not None else handle_text_verb
        self._clock: Clock = clock if clock is not None else LocalClock()
        self._interval = interval
        # **注册表必须是传进来的那一份，不能自己 new。**
        #
        # 上一版写的是 ``registry if registry is not None else InstructionRegistry()``——
        # 于是 ``io_gate`` 一份、``Metronome`` 另一份。
        # 在 ``io_gate`` 那份里注册了带 ``paths`` 的工具，
        # ``Metronome`` 那份没有它 → ``permits`` 认不出 → 返回 True
        # → **工具范围静默失效**。
        #
        # 用户 2026-10-26：**"注册通过 I/O 到配置里，都一样的。"**
        # 一份。所以这里**没有默认值**——调用方必须把同一份传下来，
        # "一份"这件事从约定变成了类型约束。
        self._registry = registry
        self._state = _State()
        self._history: list[Tick] = []
        # 拍号 → 那一拍结束后的文本检查点。
        # 这是"回退到没有上一轮冲突的快照"能落地的物质基础。
        self._checkpoints: dict[int, int] = {}
        # 拍 0 = 系统启动时的文本状态。
        # 没有它，"冲突发生在第一拍"就没有可回退的地方。
        self._checkpoints[0] = self._text.checkpoint()

    # ------------------------------------------------------------------ 拍

    def tick(self) -> Tick:
        """推进一拍。**文件变了，或本地时钟到点了，二者任一。**

        都不成立 → 返回 ``advanced=False`` 的空拍，**不推进、不执行**。

        ## 为什么有"到点了"这一条

        用户 2026-10-25：**"这个节拍器很明显需要接入本地时钟。"**
        确认：**时间也可以触发推进（主动节拍）**。

        没有它的话，一个长期收不到指令的系统就完全没有心跳——
        连"我还活着、多久没等到东西"都无从谈起。
        """
        now = self._clock.now()
        current = self._io.fingerprint()
        file_changed = current != self._state.io_digest
        time_due = (
            self._interval > 0
            and self._state.tick > 0
            and now - self._state.wall >= self._interval
        )

        if not file_changed and not time_due:
            return Tick(
                index=self._state.tick,
                snapshot=self.snapshot(),
                advanced=False,
                instructions=(),
                outcomes=(),
                entries=(),
            )

        self._state.tick += 1
        self._state.io_digest = current
        self._state.wall = now
        # **这一拍的快照在动手之前就定下来。**
        # 拍内的所有记录引用它；`read_seq` 在拍末才前进，
        # 所以"这一拍看到的起点"是确定的，可重放。
        snapshot = self.snapshot()

        pending = self._io.read_instructions(self._state.read_seq)
        stale = self._stale_seqs(pending)

        outcomes: list[Outcome] = []
        entries: list[Entry] = []

        for instruction in pending:
            if instruction.verb is InstructionVerb.RESOLVE:
                outcome = self._resolve(instruction, snapshot)
            elif instruction.seq in stale:
                outcome = self._stale_outcome(instruction)
            else:
                outcome = self._execute(instruction, snapshot)
            outcomes.append(outcome)
            self._io.append_outcome(outcome)
            entries.append(self._record_instruction(instruction, outcome, snapshot))

        # **记下这一拍结束后的文本状态**，而不是开始前的。
        #
        # 用户说"回退到没有上一轮冲突的快照"——那个快照指的是
        # **那一拍完成之后**的状态。存开始时的话，回退到拍 1
        # 会把拍 1 自己的成果也撤销掉。
        self._checkpoints[self._state.tick] = self._text.checkpoint()
        self._state.read_seq = max(
            (i.seq for i in pending), default=self._state.read_seq
        )

        tick = Tick(
            # **一拍只有一个快照。** 记录里存的和 Tick 返回的必须是同一个，
            # 否则"每条记录指认快照"就变成"每条记录指认某个中间态"。
            index=self._state.tick,
            snapshot=snapshot,
            advanced=True,
            instructions=tuple(pending),
            outcomes=tuple(outcomes),
            entries=tuple(entries),
        )
        self._history.append(tick)
        return tick

    # ------------------------------------------------------------ 冲突检测

    def _stale_seqs(self, pending: list[Instruction]) -> set[int]:
        """找出**结果互相覆盖**的指令。

        ## 用户 2026-10-25 的三段式

        > **"先判断明显不会有交集，再使用副本进行对比"**
        > **"可以直接运行后判断是否相同。不同则进行判定。"**
        > **"跑完对比如果相同，就静默通行。如果不同则 pending，等待判断。"**

        用他的例子说明为什么：

        | 指令 A | 指令 B | 结果 |
        |---|---|---|
        | `string_replace`（动内容） | `mv a.md b.md`（动路径） | **状态相同 → 静默通行** |
        | 两条 `write a.md` | | **状态不同 → pending** |

        上一版只比 ``target`` 字符串和 ``seen_at`` 先后，
        **会把上面第一种也判成冲突**——那是错的：它俩作用面根本不相交。

        ## 三段

        1. **快筛**：路径既不相同、也无包含关系 → 不可能有交集，跳过
        2. **副本试跑**：各跑一次，得到两份独立的最终状态
        3. **比状态**：相同 → 静默；不同 → 两条都 pending

        ## 为什么要在副本上跑

        直接跑的话，先跑的那条已经改了真区，第二条看到的就不是同一个起点。
        副本让两条指令从**同一个起点**出发，比较才有意义。
        """
        mutable = [
            i
            for i in pending
            if i.verb is not InstructionVerb.RESOLVE
            and i.target
            and _mutates_world(i.verb)
        ]
        stale: set[int] = set()
        for i, a in enumerate(mutable):
            for b in mutable[i + 1 :]:
                if not _may_intersect(a.target, b.target):
                    continue
                if self._overlap(a, b):
                    stale.update({a.seq, b.seq})
        return stale

    def _overlap(self, a: Instruction, b: Instruction) -> bool:
        """**换顺序结果不同 → 冲突；结果相同 → 静默通行。**

        ``True`` = 需要人判断；``False`` = 静默通行。

        ## 判据

        用户 2026-10-25：

        > **"先A后B，先B后A有区别，如果没有就不用在意"**

        所以判的是：**交换执行顺序，最终状态会不会变。**

        ```text
            两条都 write docs/a.md "ABC"：
              先A后B → "ABC"
              先B后A → "ABC"        → 相同 → 不冲突

            两条分别写 "ABC" / "XYZ"：
              先A后B → "XYZ"
              先B后A → "ABC"        → 不同 → 冲突

            edit("hello"→"bye") 与 mv a→b：
              先编辑后迁移、先迁移后编辑 → 都得到同样的世界
              → 相同 → 不冲突
        ```

        ## 为什么这个判据比前两版都对

        **第一版**比 ``seen_at`` 先后——判的是时间反序，不是结果冲突。
        ``string_replace`` 与 ``mv`` 作用面不相交，也被判冲突。

        **第二版**比"两边的最终状态是否相同"——作用面不相交时
        两边状态当然不同，还是误判。

        **第三版**比"改动集是否有交集"——能处理用户那个例子，
        但会把"两条写同样内容"误判成冲突：
        它们改动集相同，**可交换顺序结果并不变**。

        **现在**直接测可交换性。这是唯一一个同时满足用户两种直觉的判据：
        既承认"作用面不相交就不冲突"，也承认"写同样内容也不冲突"。
        """
        forward = self._text.clone()
        backward = self._text.clone()
        try:
            self._simulate(a, forward)
            self._simulate(b, forward)
            self._simulate(b, backward)
            self._simulate(a, backward)
        except Exception:  # noqa: BLE001
            # 跑不了的指令 → 保守判定：认为可能有冲突
            return True

        return forward.snapshot_state() != backward.snapshot_state()

    def _simulate(self, instruction: Instruction, twin: VirtualText) -> None:
        """在副本上**完整地应用**一条指令的效果。

        ## 为什么不能只取 ``new_content``

        ``_same_final_state`` 上一版只做了这样一件事：

        ```python
        new_content, _ = self._executor(instruction, twin)
        if new_content is not None:
            twin.apply(instruction.target, new_content)
        ```

        于是 ``move`` / ``remove`` / ``mkdir`` 这些**不改 ``target`` 内容**
        的指令，在副本上什么也没发生——试跑出的"最终状态"和原地一样。

        后果正是用户那个例子里该被解决的反面：
        ``mv a.md b.md`` 在试跑时看起来没有任何效果，
        于是它和 ``string_replace a.md`` 被判成"状态相同"。
        **碰巧对了，但理由是错的**——它不是因为"作用面不相交"，
        而是因为"move 根本没生效"。

        现在按动词分别应用到副本上，让试跑真的反映影响。
        """
        v = instruction.verb

        if v is InstructionVerb.MOVE:
            to = instruction.arg.get("to", "")
            if twin.workspace.contains(to):
                twin.move(instruction.target, to)
            return

        if v is InstructionVerb.REMOVE:
            twin.remove(instruction.target)
            return

        if v is InstructionVerb.MKDIR:
            twin.apply(instruction.target, "")
            return

        new_content, _ = self._executor(instruction, twin)
        if new_content is not None:
            twin.apply(instruction.target, new_content)

    def _stale_outcome(self, instruction: Instruction) -> Outcome:
        return Outcome(
            instruction_seq=instruction.seq,
            verb=instruction.verb,
            conflict=Conflict.STALE,
            body=(
                f"{instruction.verb.value} {instruction.target} "
                f"@seen_at={instruction.seen_at} —— "
                "与同批另一条指令的结果不一致，两者都待裁决"
            ),
        )

    def snapshot(self) -> Snapshot:
        """当前快照。**由 I/O 文件状态 + 本地时钟构成。**

        ``wall`` 进快照：用户要求接入本地时钟，那"这一拍发生在什么时候"
        就必须能在指认里读出来，而不是回头去问时钟。

        ``conflicts`` 进快照：让"回退到没有上一轮冲突的快照"
        **能在快照上直接判断**，而不必回头数记录。
        """
        return Snapshot(
            tick=self._state.tick,
            io_digest=self._state.io_digest,
            workspace=self._text.workspace.name,
            read_seq=self._state.read_seq,
            wall=self._state.wall,
            conflicts=len(self._record.pending_conflicts()),
        )

    # --------------------------------------------------------------- 执行

    def _execute(self, instruction: Instruction, snapshot: Snapshot) -> Outcome:
        """执行一条指令。**这里没有任何按 origin 的分支。**

        人类、模型、工具、环境写的指令走**完全相同的**路径。
        用户 2026-10-25："权限上人类修改也是同理，不进行任意歧视。"

        > 如果有人在这里加一句 ``if instruction.origin is Kind.HUMAN: ...``，
        > 这条设计就破了。``tests/test_no_discrimination.py`` 盯着它。

        ## 触碰检查先于执行

        ``bash`` / ``remove`` / ``move`` 可能碰锁住的东西，而我们还不知道内容。
        所以先做 ``check_touch``——**不是绕过锁，是锁住不让过**。

        ## 工具预设范围：**使用前再确认一次**（2026-10-26）

        用户原话：

        > **"tools 注册，解析 I/O，权限判定，路径确认（涉及 I/O 文件）"**
        > **"注册区解析完，使用前也确认一次啊"**

        注册期已经查过**声明**（合不合法）；这里查**这一次的 target**
        落不落在预设集合里。两段各挡一半：

        - 注册期挡"声明了一个不存在的范围"
        - 这里挡"这个工具够不着这条路"

        **与 ``Workspace.contains`` 的区别**：那个判"在不在工作区"，
        这个判"这个工具够不够得着"。**两个都要过**
        ——所以工作区内、但工具没声明过的路径，这里是 ``OUT_OF_SCOPE``。
        """
        if not self._registry.permits(instruction.verb.value, instruction.target):
            return Outcome(
                instruction_seq=instruction.seq,
                verb=instruction.verb,
                conflict=Conflict.OUT_OF_SCOPE,
                body=(
                    f"{instruction.verb.value} {instruction.target} "
                    "不在该工具注册时声明的路径范围内"
                ),
            )

        if instruction.verb in _TOUCHING_VERBS:
            touch = self._text.check_touch(instruction.target)
            if touch is not Conflict.NONE:
                return Outcome(
                    instruction_seq=instruction.seq,
                    verb=instruction.verb,
                    conflict=touch,
                    body=f"{instruction.verb.value} {instruction.target}",
                )

        new_content, body = self._executor(instruction, self._text)

        # ## ``remove`` / ``move`` 不走"算新内容"这条路
        #
        # 它们**不是往某个路径写内容**，而是让路径消失 / 换位置。
        # 执行器对它们返回 ``None``（世界变化不体现为某个路径的新内容）。
        #
        # 上一版见到 ``None`` 就直接返回，于是
        # **``remove`` 和 ``move`` 在真区里从来没生效过**——
        # 而 ``_simulate`` 里是生效的，两边不一致。
        # 那是覆盖率测试暴露出来的真 bug。
        if instruction.verb is InstructionVerb.REMOVE:
            self._text.remove(instruction.target)
            return Outcome(
                instruction_seq=instruction.seq,
                verb=instruction.verb,
                conflict=Conflict.NONE,
                body=body,
            )

        if instruction.verb is InstructionVerb.MOVE:
            to = instruction.arg.get("to", "")
            if self._text.workspace.contains(to):
                self._text.move(instruction.target, to)
            return Outcome(
                instruction_seq=instruction.seq,
                verb=instruction.verb,
                conflict=Conflict.NONE,
                body=body,
            )

        if new_content is None:
            return Outcome(
                instruction_seq=instruction.seq,
                verb=instruction.verb,
                conflict=Conflict.NONE,
                body=body,
            )

        conflict = self._text.check(instruction.target, new_content)
        if conflict is Conflict.NONE:
            self._text.apply(instruction.target, new_content)

        return Outcome(
            instruction_seq=instruction.seq,
            verb=instruction.verb,
            conflict=conflict,
            body=body,
            content=digest(new_content) if conflict is Conflict.NONE else None,
            new_content=new_content,
        )

    # --------------------------------------------------------------- 裁决

    def _resolve(self, instruction: Instruction, snapshot: Snapshot) -> Outcome:
        """**裁决一个冲突。只有两种选择**（用户 2026-10-25）。

        > **"pending。等待前端确认，只有两个选择。"**

        确认是**前端交互后写进 I/O 文件**的指令
        （用户："前端交互，然后传入 I/O"）——仍然走同一扇门，
        仍然和模型写的指令走完全相同的路径。

        ``arg["entry"]`` 是被裁决的条目序号，
        ``arg["resolution"]`` 是 ``rollback`` 或 ``baseline``。
        """
        raw_resolution = instruction.arg.get("resolution", "")
        try:
            resolution = Resolution(raw_resolution)
        except ValueError:
            return Outcome(
                instruction_seq=instruction.seq,
                verb=instruction.verb,
                conflict=Conflict.NONE,
                body=f"未知裁决 {raw_resolution!r}；只有 rollback / baseline 两种。",
            )

        target_seq = int(instruction.arg.get("entry", "0"))
        target = self._record.by_seq(target_seq) if target_seq else None
        if target is None or target.conflict is Conflict.NONE:
            return Outcome(
                instruction_seq=instruction.seq,
                verb=instruction.verb,
                conflict=Conflict.NONE,
                body=f"条目 {target_seq} 不是待裁决的冲突。",
            )

        if resolution is Resolution.ROLLBACK:
            return self._do_rollback(instruction, target, snapshot)
        return self._do_baseline(instruction, target, snapshot)

    def _do_rollback(
        self, instruction: Instruction, target: Entry, snapshot: Snapshot
    ) -> Outcome:
        """**回退到没有上一轮冲突的快照。**

        用户原话：**"回退到没有上一轮冲突的快照"**——
        不是"回到上一拍"，是回到**最近一个没有冲突的时刻**。

        做法：
        1. 找到一个 ``is_clean`` 的快照
        2. 把文本区恢复到那一拍的检查点
        3. 把冲突条目连同它之后的待确认条目一起作废
        4. **不删除历史**——旧的标记 superseded（判据 #9）
        """
        clean_tick = self._latest_clean_tick()
        if clean_tick is None:
            return Outcome(
                instruction_seq=instruction.seq,
                verb=instruction.verb,
                conflict=Conflict.NONE,
                body="没有可回退的干净快照。",
            )

        checkpoint = self._checkpoints.get(clean_tick)
        if checkpoint is not None:
            self._text.restore(checkpoint)

        voided = self._void_same_tick(target)
        return Outcome(
            instruction_seq=instruction.seq,
            verb=instruction.verb,
            conflict=Conflict.NONE,
            body=f"回退到拍 {clean_tick} 的快照；作废 {voided} 条待确认记录。",
        )

    def _do_baseline(
        self, instruction: Instruction, target: Entry, snapshot: Snapshot
    ) -> Outcome:
        """**新建 baseline，用等价指令替换全部。**

        用户原话：**"使用等价指令，让文件夹追踪保持连贯性。"**

        "连贯性"是这里唯一的判据，它否掉了两种图省事的做法：

        - **直接改内容** → 追踪链断裂，说不清"这条内容是谁、什么时候定的"
        - **删掉冲突记录** → 历史丢失（判据 #9）

        做法：把这一轮所有待确认的写入，**按路径重新走一遍**，
        并记一条带裁决来源的条目。**链不断**——每个变更仍然是一条有来源的记录。

        ## 为什么这里**不**再走一次 ``check``

        baseline 的语义是**接受这批改动，把它定为新基线**。
        如果再走 ``check``，会被同一把锁拦住——等于什么都没做
        （这正是上一版的行为：报告"替换了 0 个路径"）。

        ``check`` 挡的是"未经裁决就改锁住的内容"；
        baseline **就是那个裁决**。所以这里直接 ``apply``。

        代价是：锁的值本身不变，所以**下一次**同样的写入仍会冲突。
        那不是 bug——用户只说了"新建 baseline"，没说"解锁"。
        """
        entries = self._void_from_entries(target)

        # 按路径取**最后一条**写入每个路径的记录（后写覆盖先写）
        latest: dict[str, Entry] = {}
        for entry in entries:
            if entry.target:
                latest[entry.target] = entry

        changed: list[str] = []
        for path in sorted(latest):
            self._text.apply(path, _content_of(latest[path]))
            changed.append(path)

        self._record.void([e.ref for e in entries])

        return Outcome(
            instruction_seq=instruction.seq,
            verb=instruction.verb,
            conflict=Conflict.NONE,
            body=(
                f"新建 baseline；等价指令替换 {len(changed)} 个路径"
                + (f"：{', '.join(changed)}" if changed else "")
            ),
        )

    def _latest_clean_tick(self) -> int | None:
        """最近一个**没有未裁决冲突**的拍。

        ## "没有上一轮冲突"到底指哪个时刻

        用户：**"回退到没有上一轮冲突的快照"**

        关键：**冲突是在某一拍里发生的**，而那一拍的 ``snapshot.conflicts``
        是动手前算的（还是 0），所以它看起来"干净"——但**它里面有冲突**。

        正确的读法是：回到**产生冲突的那一拍之前**。

        所以从后往前找到第一个「里面有冲突」的拍，**取它前面那一拍**。
        不能简单跳过所有带冲突的拍——那样连正常的干净拍也会被跳过，
        最后可能一个都找不到。
        """
        ticks = self._history
        for i in range(len(ticks) - 1, -1, -1):
            if any(e.conflict is not Conflict.NONE for e in ticks[i].entries):
                # 找到冲突所在的那一拍 → 回退到它前面。
                # 第一拍就冲突时，回退到**拍 0**（系统启动时的状态），
                # 而不是"没有可回退的"——那只把问题推给调用方。
                return ticks[i - 1].index if i > 0 else 0
        return ticks[-1].index if ticks else 0

    def _void_from_entries(self, target: Entry) -> list[Entry]:
        """``target`` 及其之后的待确认条目——**但只在它自己那一拍里**。

        ## 一次修正（2026-10-25）

        上一版按 ``seq >= target.seq`` 一路作废下去。那会把**后来那些拍**
        里产生的冲突也一并作废——而它们还没被裁决，不该被牵连。

        回退的语义是"撤销冲突那一拍"，所以作废范围就是**那一拍**。

        怎么知道是同一拍？同一个 ``provenance.snapshot``——
        一拍只有一个快照（这是 ``tick`` 保证的）。
        """
        return [
            e
            for e in self._record.entries()
            if e.status is Status.PENDING
            and e.seq >= target.seq
            and e.provenance.snapshot == target.provenance.snapshot
        ]

    def _void_same_tick(self, target: Entry) -> int:
        """作废冲突那一拍里的全部待确认条目，返回条数。"""
        doomed = self._void_from_entries(target)
        self._record.void([e.ref for e in doomed])
        return len(doomed)

    def _record_instruction(
        self, instruction: Instruction, outcome: Outcome, snapshot: Snapshot
    ) -> Entry:
        """把一条指令的产物记进历史。

        **一律 PENDING**——包括冲突。用户 2026-10-25：
        "不自动裁决，置为 pending 等人确认。"
        拒绝写入会让"发生过什么"丢掉，那是判据 #9 要挡的。
        """
        return self._record.append(
            outcome.body or f"{instruction.verb.value} {instruction.target}",
            snapshot=snapshot,
            provenance=Provenance(
                origin=instruction.origin,
                snapshot=snapshot.identity,
                why=f"instruction #{instruction.seq}",
                user_id=instruction.user_id,
                # **用户确认：记录也要带时间信息。**
                # 存的是"上游看到内容的时刻"，不是我们收到的时刻。
                seen_at=instruction.seen_at,
            ),
            instruction_seq=instruction.seq,
            target=instruction.target if instruction.verb is not InstructionVerb.RESOLVE else "",
            content=outcome.new_content,
            conflict=outcome.conflict,
        )

    # --------------------------------------------------------------- 只读

    @property
    def record(self) -> Record:
        return self._record

    @property
    def text(self) -> VirtualText:
        return self._text

    @property
    def history(self) -> tuple[Tick, ...]:
        return tuple(self._history)

    def pending_conflicts(self) -> tuple[object, ...]:
        """**等人裁决的冲突。** 不自动裁决。"""
        return self._record.pending_conflicts()

    def __repr__(self) -> str:
        return (
            f"Metronome(tick={self._state.tick}, read_seq={self._state.read_seq}, "
            f"entries={len(self._record)})"
        )


# 这些动词"可能碰别人"，要过触碰检查
_TOUCHING_VERBS = {
    InstructionVerb.BASH,
    InstructionVerb.REMOVE,
    InstructionVerb.MOVE,
}

# 不改世界的动词。**单列出来**：判断"要不要参与乱序判定"
# 不能靠 `not in _TOUCHING_VERBS` 推——两个集合的用途不同。
_READING_VERBS = {
    InstructionVerb.READ,
    InstructionVerb.LIST,
    InstructionVerb.STAT,
}


def _mutates_world(verb: InstructionVerb) -> bool:
    return verb not in _READING_VERBS


def _may_intersect(a: str, b: str) -> bool:
    """**快筛**：两个路径有没有可能碰到同一块东西。

    用户 2026-10-25：**"先判断明显不会有交集，再使用副本进行对比"**

    这是第 1 段——便宜，挡掉大多数。
    只有可能相交的才值得花代价去副本上跑。

    三种情形算"可能有交集"：

    | a | b | 例 |
    |---|---|---|
    | 相同 | 相同 | `docs/a.md` vs `docs/a.md` |
    | a 在 b 下面 | — | `docs/a.md` vs `docs` |
    | b 在 a 下面 | — | `docs` vs `docs/a.md` |
    """
    na, nb = _norm(a), _norm(b)
    if na is None or nb is None:
        # 规范不了的路径不拦（保守：当作可能相交）
        return True
    if na == nb:
        return True
    return na.startswith(nb + "/") or nb.startswith(na + "/")


def _norm(path: str) -> str | None:
    """路径规范化。**不接触文件系统**，只做字符串层面的段处理。"""
    return _normalize(path)


# --------------------------------------------------------------------------
# 默认执行器：PI bash 四指令 + 常见文件操作
# --------------------------------------------------------------------------


def handle_text_verb(
    instruction: Instruction, text: VirtualText
) -> tuple[str | None, str]:
    """**默认执行器。** 把指令翻译成文本操作。

    返回 ``(新内容, 摘要)``。``新内容`` 为 ``None`` 表示**世界不变**。

    ## PI bash 四指令

    用户 2026-10-25 确认：**"pi 的基础指令，bash 四指令"**
    —— ``read`` / ``write`` / ``edit`` / ``bash``。
    这四个是核心，其余从"常见文件操作"里补。

    ## ``bash`` 默认**不真的执行**

    这里只记录 ``bash <command>``，返回 ``None``（世界不变）。
    要真的跑，把 ``runners.run_with_bash`` 传给 ``Metronome(executor=...)``。

    **跑命令不可逆**：让"记录一条 bash 指令"和"执行它"成为
    两个显式选择，比默认就跑安全得多。
    """
    v = instruction.verb
    t = instruction.target

    if v is InstructionVerb.READ:
        return None, f"read {t}"

    if v is InstructionVerb.WRITE:
        return instruction.arg.get("content", ""), f"write {t}"

    if v is InstructionVerb.EDIT:
        old = instruction.arg.get("old", "")
        new = instruction.arg.get("new", "")
        return text.read(t).replace(old, new), f"edit {t} ({old!r} → {new!r})"

    if v is InstructionVerb.BASH:
        return None, f"bash {instruction.arg.get('command', '')}"

    if v is InstructionVerb.LIST:
        return None, f"list {t}"

    if v is InstructionVerb.STAT:
        return None, f"stat {t}"

    if v is InstructionVerb.MKDIR:
        return "", f"mkdir {t}"

    if v is InstructionVerb.REMOVE:
        return None, f"remove {t}"

    if v is InstructionVerb.MOVE:
        return None, f"move {t} → {instruction.arg.get('to', '?')}"

    if v is InstructionVerb.COPY:
        return text.read(t), f"copy {t} → {instruction.arg.get('to', '?')}"

    if v is InstructionVerb.RESOLVE:
        # 裁决**不改文本**——由 Metronome 自己处理，执行器只给摘要。
        return None, (
            f"resolve {instruction.arg.get('entry', '?')} "
            f"as {instruction.arg.get('resolution', '?')}"
        )

    raise ValueError(f"未知动词 {v}")


def _content_of(entry: Entry) -> str:
    """取一条记录要写入的内容原文。

    **直接从记录里读，不从 ``payload`` 里解析。**

    上一版试图从 ``"write docs/a.md"`` 这种展示字符串里切出内容——
    那等于把**展示格式当数据契约**，改一句措辞就静默失效。
    """
    return entry.content
