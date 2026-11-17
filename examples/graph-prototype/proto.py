"""烂原型 v0 —— 把五条口述方向落成能跑的靶子。

不接 ReAssay 运行时、不进构建、不写权威文档。
跑法：python examples/graph-prototype/proto.py

五条对应：
  1 机密=权限，权限严格子递归      -> Perm / narrower / PUBLIC_VS_PLAIN
  2 检查点=macro，被 X 查一轮后启动 -> Checkpoint（落文件 + 叫醒 + resume）
  3 Brief 的检查点全部纳入保护      -> brief / enroll_checkpoints
  4 CNL 只做可验证的，其余自然语言  -> Skill.self_replace -> Task -> Graph
  5 例子与展示 > 上下文             -> 本文件 + main() 的可读 trace
"""

from dataclasses import dataclass, field
from pathlib import Path
import re

# ---------------------------------------------------------------- 1 权限
# 明文 .env 只对两个主体可见：文件系统 root、HTTP 目标站。
# 权限沿图边严格子递归：子节点的可见集必须是父节点的真子集，不能相等、
# 不能回头扩张。model / agent / worker 拿到的是空集 -> 只见替换物。
PLAINTEXT_VISIBLE = frozenset({"root", "http://target.example"})


@dataclass(frozen=True)
class Perm:
    sees_plaintext: frozenset[str]

    def reveal(self, principal: str) -> str:
        return "PLAINTEXT" if principal in self.sees_plaintext else "«secret:.env»"


def narrower(child: Perm, parent: Perm) -> bool:
    return child.sees_plaintext < parent.sees_plaintext


# ---------------------------------------------------------------- 2 检查点 macro
@dataclass
class Checkpoint:
    name: str
    protected_path: str
    checked_by: str = "X"

    def fire(self, state: "State") -> dict:
        # 被 X 检查一轮：这里用一个可证伪的判据代替"检查"
        verdict = all(p in state.protected for p in state.brief)
        result = {"checkpoint": self.name, "verdict": verdict, "by": self.checked_by}
        # 下一步抛出结果落入文件（受保护路径）
        target = state.root / self.protected_path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(json_dumps(result), encoding="utf-8")
        state.protected.add(self.protected_path)
        # 提醒工作的人：把名字塞进 wake 队列，由外层叫醒
        state.wake.append(self.name)
        state.trace.append(f"  [checkpoint:{self.name}] X 查一轮={verdict} -> {self.protected_path}")
        return result


# ---------------------------------------------------------------- 3 Brief
@dataclass
class State:
    root: Path
    brief: list[str] = field(default_factory=list)
    protected: set[str] = field(default_factory=set)
    wake: list[str] = field(default_factory=list)
    trace: list[str] = field(default_factory=list)
    blocked: bool = True


def enroll_checkpoints(state: State, checkpoints: list[Checkpoint]) -> None:
    """Brief 里的检查点全部纳入保护——包括以前没纳入的那一个。"""
    state.brief = [c.protected_path for c in checkpoints]
    legacy = "legacy/unprotected.cp.json"
    if legacy not in state.brief:
        state.brief.append(legacy)
        state.trace.append(f"  [brief] 收编旧检查点 {legacy} -> 纳入保护")
    state.protected.update(state.brief)


# ---------------------------------------------------------------- 4 CNL + skill 自替换
CNL_CLAIM = re.compile(r"^(WHEN .+ THEN .+)$")


@dataclass
class Skill:
    name: str
    nl_body: str                      # 程序验证做不到的部分：保留自然语言
    cnl_claims: list[str] = field(default_factory=list)
    task: "Task | None" = None

    def self_replace(self) -> "Skill":
        """自替换：验证不了的留 NL，能验证的升成 CNL，然后长出 task。"""
        upgraded = [c for c in self.cnl_claims if CNL_CLAIM.match(c)]
        remain = [c for c in self.cnl_claims if not CNL_CLAIM.match(c)]
        merged_nl = " ".join([self.nl_body] + remain)
        return Skill(
            name=self.name + "+v1",
            nl_body=merged_nl,
            cnl_claims=upgraded,
            task=Task(name="deploy", steps=["read_brief", "check_a", "check_b", "http_post"]),
        )


@dataclass
class Task:
    name: str
    steps: list[str]

    def to_graph(self) -> "Graph":
        nodes = [
            Node("read_brief"),
            Node("check_a"),
            Node("read_env_for_model", touches_secret=True, viewer="model"),
            Node("check_b"),
            Node("http_post", touches_secret=True, viewer="http://target.example"),
        ]
        return Graph(name=self.name, nodes=nodes)


@dataclass
class Node:
    name: str
    touches_secret: bool = False
    viewer: str = "model"              # 谁在这个节点看数据

    def run(self, state: State, perm: Perm) -> Perm:
        if not self.touches_secret:
            # 普通节点不碰明文，权限原样传；严格子递归只对披露边生效。
            state.trace.append(f"  [node:{self.name}] 无密文接触，权限不变")
            return perm

        if self.viewer in perm.sees_plaintext:
            # 披露边：目标站可见明文。子权限 = 去掉披露者自己，严格收窄。
            child = Perm(perm.sees_plaintext - {self.viewer})
            if not narrower(child, perm):
                raise PermissionError(f"{self.name}: 权限未严格收窄，拒披露")
            state.trace.append(
                f"  [node:{self.name}] 向 {self.viewer} 披露明文；剩余可见={sorted(child.sees_plaintext)}"
            )
            return child

        # 非授权查看者（model/agent/worker）：只给替换物，权限不变。
        state.trace.append(
            f"  [node:{self.name}] {self.viewer} 无明文权 -> {perm.reveal(self.viewer)}"
        )
        return perm


@dataclass
class Graph:
    name: str
    nodes: list[Node]
    cursor: int = 0

    def run_until_pause(self, state: State, perm: Perm, checkpoints: list[Checkpoint]) -> bool:
        """跑到第一个检查点就 interrupt；返回是否还有后续。"""
        while self.cursor < len(self.nodes):
            node = self.nodes[self.cursor]
            perm = node.run(state, perm)
            if node.name.startswith("check_"):
                cp = next((c for c in checkpoints if c.name == node.name), None)
                if cp:
                    cp.fire(state)
                    state.blocked = True
                    self.cursor += 1
                    return True
            self.cursor += 1
        state.blocked = False
        return False

    def resume(self, state: State, perm: Perm, checkpoints: list[Checkpoint]) -> None:
        while self.run_until_pause(state, perm, checkpoints):
            state.trace.append("  [wake] 工作的人被叫醒，确认检查点结果 -> resume")
            state.wake.clear()


# ---------------------------------------------------------------- helpers
def json_dumps(obj: dict) -> str:
    import json
    return json.dumps(obj, ensure_ascii=False)


# ---------------------------------------------------------------- main
def main() -> None:
    root = Path(__file__).parent / "_run"
    state = State(root=root)
    root.mkdir(parents=True, exist_ok=True)

    cps = [
        Checkpoint("check_a", "protected/check_a.cp.json"),
        Checkpoint("check_b", "protected/check_b.cp.json"),
    ]
    enroll_checkpoints(state, cps)

    skill = Skill(
        name="deploy-config",
        nl_body="部署前确认目标站可信；异常时人工介入。（程序验证做不到）",
        cnl_claims=[
            "WHEN .env is read THEN model sees redacted token",
            "WHEN checkpoint fires THEN result lands in protected file",
            "这条写不清楚，也验不了",            # -> 退回 NL
        ],
    )
    new_skill = skill.self_replace()
    state.trace.append(f"  [skill] {skill.name} 自替换 -> {new_skill.name}")
    state.trace.append(f"  [skill] CNL 收 {len(new_skill.cnl_claims)} 条，NL 留 1 句，长出 task/{new_skill.task.name}")

    graph = new_skill.task.to_graph()
    root_perm = Perm(PLAINTEXT_VISIBLE)
    state.trace.append(f"  [perm] root 明文可见={sorted(root_perm.sees_plaintext)}")

    state.trace.append("  [graph] run -> interrupt")
    graph.run_until_pause(state, root_perm, cps)
    state.trace.append("  [graph] BLOCKED，等待叫醒")
    graph.resume(state, root_perm, cps)
    state.trace.append("  [graph] DONE")

    print("=== trace ===")
    for line in state.trace:
        print(line)
    print("\n=== 落盘结果（受保护路径）===")
    for p in sorted(root.rglob("*.json")):
        print(f"  {p.relative_to(root)} : {p.read_text(encoding='utf-8')}")
    print("\n=== 最终状态 ===")
    print(f"  brief={state.brief}")
    print(f"  protected={sorted(state.protected)}")
    print(f"  wake={state.wake}  blocked={state.blocked}")


if __name__ == "__main__":
    main()
