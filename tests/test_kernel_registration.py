"""**注册面：3 类原子 call + 组合语法 + task 绑定 + mock projector。**

人类 2026-11-05 定的注册面只有四类东西，这个文件逐条钉住它们：

```text
1. 原子 call   tool_call / model_call / human_call   —— 三类，不多不少
2. 组合         call 之间怎么衔接（顺序 + 条件 + 单层嵌套）
3. task         注册了才能划分实验单元
4. mock projector 回测时发射信息（回测信息 / 自定义 / 解析生成）
```

**这个文件钉的是"边界"，不是"功能"**：三类不能变四类、嵌套不能变任意深、
loop 不能悄悄通过、缺信息不能编。每一条都写清"如果它坏了，会错成什么样"。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.calls import CALL_KINDS, Call, CallError, CallKind, CallTree, UnknownCall
from reassay.kernel.composition import (
    MAX_NESTING,
    Composition,
    CompositionError,
    Guard,
    Nested,
    Outcome,
    Step,
    expand,
    parse,
    script_id,
)
from reassay.kernel.projector import (
    CustomProjector,
    HistoricalProjector,
    MissingProjection,
    ParsedProjector,
    ProjectionLog,
    ProjectorError,
    ProjectorMode,
    build,
    projector_mode,
)
from reassay.kernel.tasks import Binding, BindingError, TaskLog

# ------------------------------------------------------------------ 原子 call


def test_there_are_exactly_three_call_kinds() -> None:
    """**三类，不多不少。** 加第四类要改的是产品定义，不是这个枚举。

    这条测试故意写成"等于三个具体值"而不是"至少三个"：多一个就是越界。
    """
    assert CALL_KINDS == (CallKind.TOOL, CallKind.MODEL, CallKind.HUMAN)
    assert len(CallKind) == 3


def test_only_tool_calls_can_change_the_world() -> None:
    """模型产出意图、人类产出判断，**都不直接落地**。

    让 model 能直接写世界，`session.py` 的单点写入口就不成立了。
    """
    assert CallKind.TOOL.is_mutating is True
    assert CallKind.MODEL.is_mutating is False
    assert CallKind.HUMAN.is_mutating is False


def test_call_id_is_deterministic_from_position_not_from_clock() -> None:
    """**同一个脚本、同一个位置 ⇒ 同一个 id。**

    如果 id 是随机的，同一条历史跑两次 id 就不同，归因时"父线第 3 个 call"
    和"重跑第 3 个 call"永远对不上，而差异里会混进纯噪声。
    """
    first = Call(
        kind=CallKind.MODEL,
        path="0.1",
        composition_script_id="abc123",
        parent_call_id="abc123#0",
    )
    second = Call(
        kind=CallKind.MODEL,
        path="0.1",
        composition_script_id="abc123",
        parent_call_id="abc123#0",
    )

    assert first.call_id == second.call_id == "abc123#0.1"
    assert first.fingerprint == second.fingerprint


def test_arguments_change_the_fingerprint_but_not_the_id() -> None:
    """**位置决定 id，内容决定指纹。** 两件事分开。

    改参数不该换 id（它还是同一个位置），但必须换指纹——否则内容不同的
    两次执行会被判成同一条轨迹。
    """
    plain = Call(
        kind=CallKind.TOOL,
        path="0",
        composition_script_id="s",
        parent_call_id=None,
        target="write",
        arguments={"path": "docs/a.md"},
    )
    other = Call(
        kind=CallKind.TOOL,
        path="0",
        composition_script_id="s",
        parent_call_id=None,
        target="write",
        arguments={"path": "docs/b.md"},
    )

    assert plain.call_id == other.call_id
    assert plain.fingerprint != other.fingerprint


def test_a_nested_call_without_a_parent_is_refused() -> None:
    """带点的 path 表示"我在别人里面"，那它**必须**有父。

    没有父指针，因果图在组合边界上断裂，`assay` 的归因穿不过去。
    """
    with pytest.raises(CallError, match="必须带 parent_call_id"):
        Call(
            kind=CallKind.TOOL,
            path="0.1",
            composition_script_id="s",
            parent_call_id=None,
        )


def test_a_top_level_call_with_a_parent_is_refused() -> None:
    """反过来也拒：单段 path 是顶层，它不该有父。**两个方向都要钉。**"""
    with pytest.raises(CallError, match="不该有 parent_call_id"):
        Call(
            kind=CallKind.TOOL,
            path="0",
            composition_script_id="s",
            parent_call_id="s#1",
        )


def test_the_tree_refuses_an_orphan() -> None:
    """父还没登记就收子 → 拒。**因果图的完整性是构造出来的，不是事后检查的。**"""
    tree = CallTree(composition_script_id="s")

    with pytest.raises(UnknownCall, match="还没注册"):
        tree.add(
            Call(
                kind=CallKind.TOOL,
                path="0.0",
                composition_script_id="s",
                parent_call_id="s#0",
            )
        )


def test_the_tree_refuses_a_duplicate_id() -> None:
    """同一份脚本里位置必须唯一，否则两段历史共用一个 id。"""
    tree = CallTree(composition_script_id="s")
    call = Call(
        kind=CallKind.TOOL, path="0", composition_script_id="s", parent_call_id=None
    )
    tree.add(call)

    with pytest.raises(CallError, match="重复"):
        tree.add(call)


def test_descendants_walk_depth_first() -> None:
    """归因要在某个 call 的**全部后代**里找，所以这个遍历必须完整。"""
    tree = CallTree(composition_script_id="s")
    root = tree.add(
        Call(kind=CallKind.MODEL, path="0", composition_script_id="s", parent_call_id=None)
    )
    first = tree.add(
        Call(
            kind=CallKind.TOOL,
            path="0.0",
            composition_script_id="s",
            parent_call_id=root.call_id,
        )
    )
    tree.add(
        Call(
            kind=CallKind.TOOL,
            path="0.0.0",
            composition_script_id="s",
            parent_call_id=first.call_id,
        )
    )
    tree.add(
        Call(
            kind=CallKind.HUMAN,
            path="0.1",
            composition_script_id="s",
            parent_call_id=root.call_id,
        )
    )

    assert [call.path for call in tree.descendants(root.call_id)] == [
        "0.0",
        "0.0.0",
        "0.1",
    ]


# ------------------------------------------------------------------ 组合语法


def _script() -> dict:
    return {
        "name": "fix-off-by-one",
        "steps": [
            {"call": "model_call", "target": "planner"},
            {
                "compose": {
                    "name": "apply-and-check",
                    "steps": [
                        {"call": "tool_call", "target": "write", "guard": "on_success"},
                        {"call": "tool_call", "target": "test", "guard": "on_change"},
                    ],
                },
                "guard": "on_success",
            },
            {"call": "human_call", "target": "review"},
        ],
    }


def test_a_script_expands_into_a_tree_with_paths_and_parents() -> None:
    """顺序 + 条件 + 单层嵌套 → 一棵有路径、有父指针的树。"""
    tree = expand(parse(_script()))

    assert [call.path for call in tree.calls()] == ["0", "1.0", "1.1", "2"]
    assert [call.depth for call in tree.calls()] == [0, 1, 1, 0]


def test_a_nested_composition_is_triggered_by_the_call_before_it() -> None:
    """**这是组合语法里唯一要自己定义的语义，所以必须钉死。**

    人类原话："`model_call` 内部如果触发 `tool_call`，那个 tool call 是
    子节点还是兄弟节点？取决于组合语法怎么定义衔接。"

    这里定的是：子组合由**它前面最近的那个原子 call** 触发，于是那一层里的
    每个 call 都是那个触发者的子节点。`model → [write, test]` 就是这个意思。
    """
    tree = expand(parse(_script()))
    planner = tree.get(f"{tree.composition_script_id}#0")

    assert [call.path for call in tree.children(planner.call_id)] == ["1.0", "1.1"]
    assert all(
        call.parent_call_id == planner.call_id
        for call in tree.children(planner.call_id)
    )


def test_a_nested_composition_without_a_trigger_is_refused() -> None:
    """第一步就嵌套 = 没有触发者 = 把一张子图挂空。**直接拒，不造容器节点。**

    造一个容器节点等于偷偷引入第四种 call，而人类明说只有三类。
    """
    raw = {
        "name": "starts-with-a-subflow",
        "steps": [
            {"compose": {"name": "sub", "steps": [{"call": "tool_call"}]}},
        ],
    }

    with pytest.raises(CompositionError, match="没有触发者"):
        expand(parse(raw))


def test_nesting_deeper_than_one_level_is_refused() -> None:
    """`MAX_NESTING = 1`：任意深嵌套会让因果图失控（人类原话）。"""
    deep = {
        "name": "too-deep",
        "steps": [
            {
                "compose": {
                    "name": "middle",
                    "steps": [
                        {
                            "compose": {
                                "name": "inner",
                                "steps": [{"call": "tool_call"}],
                            }
                        }
                    ],
                }
            }
        ],
    }

    assert MAX_NESTING == 1
    with pytest.raises(CompositionError, match="只允许一层"):
        parse(deep)


@pytest.mark.parametrize("deferred", ["loop", "parallel"])
def test_loop_and_parallel_are_refused_by_name(deferred: str) -> None:
    """**第二阶段的衔接类型要指名道姓地拒，不能悄悄忽略。**

    一份"看起来注册成功了"的脚本在回测时表现成另一件事，比直接报错坏得多。
    """
    raw = {
        "name": "wants-phase-two",
        "steps": [{"call": "tool_call"}, {deferred: {"times": 3}}],
    }

    with pytest.raises(CompositionError, match="第二阶段"):
        parse(raw)


def test_an_unknown_call_kind_lists_the_three_that_exist() -> None:
    """写错 kind 时，错误消息里要给出**那三个**，而不是一句"不支持"。"""
    with pytest.raises(CompositionError, match="不多不少"):
        parse({"name": "x", "steps": [{"call": "environment_call"}]})


def test_unknown_fields_are_refused_not_ignored() -> None:
    """多一个没被理解的字段被悄悄丢掉，等于让调用方以为它生效了。"""
    with pytest.raises(CompositionError, match="未知字段"):
        parse({"name": "x", "steps": [{"call": "tool_call"}], "retries": 3})


def test_an_empty_script_is_refused() -> None:
    """空脚本会展开成 0 个 call，然后看起来像"什么都没发生"。"""
    with pytest.raises(CompositionError, match="不能为空"):
        parse({"name": "x", "steps": []})


def test_script_id_is_content_addressed() -> None:
    """**同一份脚本同一个 id；改一个字符就换 id。**

    这是"注册粒度"那个问题的答案：注册的是脚本，不是每次内联展开的一段流程。
    内联展开没法审计"这次跑的到底是哪个流程"。
    """
    first = parse(_script())
    second = parse(_script())
    changed = parse({**_script(), "name": "fix-off-by-one-v2"})

    assert script_id(first) == script_id(second)
    assert script_id(first) != script_id(changed)


def test_a_conditional_step_still_enters_the_tree() -> None:
    """**树是计划，不是结果。** 条件为假不改变树的形状。

    如果条件为假就不建节点，那么"条件没成立"和"流程里本来没这一步"会得到
    同一个树，回测时分不清是**条件判错了**还是**流程改了**——而这是归因要
    回答的两个不同问题。
    """
    raw = {
        "name": "conditional",
        "steps": [
            {"call": "tool_call", "target": "write"},
            {"call": "tool_call", "target": "verify", "guard": "on_change"},
        ],
    }
    tree = expand(parse(raw))

    assert len(tree.calls()) == 2
    assert parse(raw).steps[1].guard is Guard.ON_CHANGE


@pytest.mark.parametrize(
    ("outcome", "guard", "expected"),
    [
        (Outcome.SUCCEEDED, Guard.ALWAYS, True),
        (Outcome.CHANGED, Guard.ON_SUCCESS, True),
        # `UNCHANGED` 也是成功：成功的只读步骤之后接验证，这很常见。
        (Outcome.UNCHANGED, Guard.ON_SUCCESS, True),
        (Outcome.REFUSED, Guard.ON_SUCCESS, False),
        (Outcome.REFUSED, Guard.ON_REFUSAL, True),
        (Outcome.CHANGED, Guard.ON_CHANGE, True),
        (Outcome.UNCHANGED, Guard.ON_CHANGE, False),
        (Outcome.UNCHANGED, Guard.ON_NO_CHANGE, True),
    ],
)
def test_guard_matching(outcome: Outcome, guard: Guard, expected: bool) -> None:
    """条件是一张写死的表，语义要逐条钉住（尤其是 `ON_SUCCESS` 认三种）。"""
    assert outcome.matches(guard) is expected


def test_a_script_reports_which_call_kinds_it_uses() -> None:
    """注册面自检：这份脚本会用到哪几类原子 call。"""
    assert parse(_script()).calls() == (
        CallKind.MODEL,
        CallKind.TOOL,
        CallKind.HUMAN,
    )


# --------------------------------------------------------------- projector


def test_only_parsed_projections_are_generated() -> None:
    """**三种来源的可观察区别只有两条：是否现生成、能否当历史事实。**

    `PARSED` 可以调模型 ⇒ 非确定 ⇒ 必须 `projector_generated=True`；
    只有 `REPLAY` 能当历史事实（`CUSTOM` 是作者的假设，不是历史）。
    """
    assert ProjectorMode.REPLAY.is_generated is False
    assert ProjectorMode.CUSTOM.is_generated is False
    assert ProjectorMode.PARSED.is_generated is True

    assert ProjectorMode.REPLAY.is_historical is True
    assert ProjectorMode.CUSTOM.is_historical is False
    assert ProjectorMode.PARSED.is_historical is False


def test_replay_never_fabricates_a_missing_entry() -> None:
    """父线里没有那一份 → **报错**，不编、不退回别的来源。

    编一个空值会让"喂数失败"看起来像"父线当时什么都没看到"。
    """
    projector = HistoricalProjector(entries={"s#0": "hello"})

    assert projector.project("s#0").content == "hello"
    with pytest.raises(MissingProjection, match="不编造"):
        projector.project("s#1")


def test_custom_never_fabricates_either() -> None:
    """自定义表缺了就是缺了。猜一个等于伪造输入。"""
    projector = CustomProjector(entries={"s#0": "hello"})

    with pytest.raises(MissingProjection, match="缺了就是缺了"):
        projector.project("s#9")


def test_a_parsed_projection_is_marked_generated_and_logged() -> None:
    """`PARSED` 的产物必须 `projector_generated=True`，而且**必须进日志**。

    人类原话："必须事件化并标 `projector_generated`，否则回测时分不清
    「这是历史信息」还是「这是 projector 现生成的」。"
    """
    log = ProjectionLog()
    projector = ParsedProjector(generate=lambda call_id, target: f"generated@{call_id}")

    content = log.project(projector, "s#0")

    assert content == "generated@s#0"
    (entry,) = log.entries()
    assert entry.projector_generated is True
    assert entry.is_historical is False


def test_the_log_separates_historical_from_generated() -> None:
    """一份回测里两种来源混着用时，**事后必须能分开数**。"""
    log = ProjectionLog()
    log.project(HistoricalProjector(entries={"s#0": "was"}), "s#0")
    log.project(CustomProjector(entries={"s#1": "assumed"}), "s#1")
    log.project(ParsedProjector(generate=lambda c, t: "made-up"), "s#2")

    summary = log.summary()

    assert summary["total"] == 3
    assert summary["by_mode"] == {"replay": 1, "custom": 1, "parsed": 1}
    assert summary["generated"] == 1
    assert summary["historical"] == 1
    assert [p.call_id for p in log.generated()] == ["s#2"]
    assert [p.call_id for p in log.historical()] == ["s#0"]


def test_projector_log_json_is_deterministic() -> None:
    """同一个日志两次 `dumps()` 逐字节相同——它要能被内容寻址。"""
    log = ProjectionLog()
    log.project(HistoricalProjector(entries={"s#0": "x"}), "s#0")

    assert log.dumps() == log.dumps()
    assert list(json.loads(log.dumps())) == ["projections", "summary"]


def test_build_refuses_contradictory_configuration() -> None:
    """给了多余的参数就拒：`"两种都给了，用哪个"` 是一处迟早读错的歧义。"""
    with pytest.raises(ProjectorError, match="必须给 generator"):
        build(ProjectorMode.PARSED)
    with pytest.raises(ProjectorError, match="不收 entries"):
        build(ProjectorMode.PARSED, entries={"a": 1}, generator=lambda c, t: 1)
    with pytest.raises(ProjectorError, match="必须给 entries"):
        build(ProjectorMode.REPLAY)
    with pytest.raises(ProjectorError, match="不收 generator"):
        build(ProjectorMode.CUSTOM, entries={"a": 1}, generator=lambda c, t: 1)


def test_an_unknown_projector_mode_is_refused_with_the_list() -> None:
    """注册表里写错 mode 名时要给出**那三个**。"""
    with pytest.raises(ProjectorError, match="只能是"):
        projector_mode("hallucinated")


# ------------------------------------------------------- task 作为实验单元


def test_a_task_without_a_binding_reads_back_as_a_plain_index(tmp_path: Path) -> None:
    """**旧记录必须还能读。** 没有 binding 就是"只是个名字索引"。

    把它当默认值填一个 Binding，会让所有旧 task 悄悄变成"实验单元"，
    而那些从来没有脚本和 projector。
    """
    log = TaskLog(tmp_path / "tasks.jsonl")
    task = log.create("hand-written", now=1.0)

    assert task.binding is None
    assert TaskLog(tmp_path / "tasks.jsonl").task(task.task_id).binding is None


def test_a_bound_task_keeps_the_script_id_it_was_registered_with(
    tmp_path: Path,
) -> None:
    """**绑定是快照，不是引用。** 脚本后来改了，旧 task 仍指旧那份。

    于是"这个 task 当时用的是哪份流程"永远可回答。
    """
    log = TaskLog(tmp_path / "tasks.jsonl")
    binding = Binding(
        composition_script_id=script_id(parse(_script())),
        projector_mode="replay",
        scenario="修一个 off-by-one",
        start_when="human:approve",
        stop_when="tool:test-green",
    )

    task = log.create("experiment-1", now=1.0, binding=binding)
    reloaded = TaskLog(tmp_path / "tasks.jsonl").task(task.task_id)

    assert reloaded.binding == binding
    assert reloaded.binding is not None
    assert reloaded.binding.composition_script_id == binding.composition_script_id


def test_a_binding_without_a_projector_mode_is_refused() -> None:
    """没写 projector 模式 ⇒ "这次看到的是历史还是现生成的"事后答不了。"""
    with pytest.raises(BindingError, match="projector_mode"):
        Binding(composition_script_id="abc", projector_mode="")


def test_a_binding_without_a_script_is_refused() -> None:
    """没有脚本就不是实验单元，只是一个名字。"""
    with pytest.raises(BindingError, match="composition 脚本"):
        Binding(composition_script_id="", projector_mode="replay")


def test_the_same_task_can_be_run_under_different_projectors(
    tmp_path: Path,
) -> None:
    """**task 与 projector 分开注册**才能这样用：同一批 task，换一种喂数方式。

    把 projector 焊进 task 定义里，就必须复制 task —— 这正是人类要求
    "两者分开注册、在 task 启动时绑定"要避免的事。
    """
    log = TaskLog(tmp_path / "tasks.jsonl")
    script = script_id(parse(_script()))

    with_replay = log.create(
        "run-replay",
        now=1.0,
        binding=Binding(composition_script_id=script, projector_mode="replay"),
    )
    with_parsed = log.create(
        "run-parsed",
        now=2.0,
        binding=Binding(composition_script_id=script, projector_mode="parsed"),
    )

    assert with_replay.name != with_parsed.name
    assert with_replay.binding is not None and with_parsed.binding is not None
    assert (
        with_replay.binding.composition_script_id
        == with_parsed.binding.composition_script_id
    )
    assert with_replay.binding.projector_mode == "replay"
    assert with_parsed.binding.projector_mode == "parsed"


def test_nested_and_step_are_both_representable_in_json() -> None:
    """脚本要能往返：`to_json()` 之后再 `parse()` 得到同一份 id。"""
    composition: Composition = parse(_script())
    round_tripped = parse(composition.to_json())

    assert round_tripped.script_id == composition.script_id
    assert isinstance(composition.steps[1], Nested)
    assert isinstance(composition.steps[0], Step)
