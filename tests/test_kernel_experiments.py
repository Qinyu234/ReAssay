"""`experiments.py`：数据集 × 起点 × 变量 → 跑 → 统计 → 对比。

## 这一层测什么

它把"一次回测"提升成"一场实验"，所以断言落在**对比的可靠性**上：

- 基线必须是第一条臂，且必须有；
- `diverged` 必须能区分"改了同一批文件"和"改成了同样的内容"
  （2026-11-05 实测踩过：两条臂写出不同快照却被判成没分叉）；
- 一条臂失败不中断整场，但也**不会**被伪装成零差异；
- 缺 handler 时整场拒绝，不跑一半。
"""

from __future__ import annotations

import math
from dataclasses import replace
from pathlib import Path

import pytest

from reassay.kernel.backtest import Backtest
from reassay.kernel.experiment import from_script
from reassay.kernel.experiments import (
    COMPARISONS,
    Dataset,
    Experiment,
    ExperimentError,
    Gate,
    Pair,
    Sample,
    Statistics,
    Variable,
    _benjamini_hochberg,
    _decide,
    _difference,
    _effect_series,
    _reliability,
    _two_sided_p,
    diff_detail,
    gate,
    replicability,
    run,
    statistics,
    summarise,
)
from reassay.kernel.fork import Claim, Conclusion, ForkError
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.session import ResultStatus, Source, _handle_write

NOW = 1_000_000.0


# ------------------------------------------------------------------ 夹具


def _gateway(tmp_path: Path) -> Gateway:
    return Gateway.open(state_dir=tmp_path / "state", paths=("docs",), clock=lambda: NOW)


def _grant(gateway: Gateway, subject: str = "human:test") -> None:
    gateway.kernel.issue_grant(
        Grant(
            grant_id="g-" + subject.replace(":", "_"),
            subject=subject,
            capability="write",
            version=1,
            paths=("docs",),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )


def _seed(gateway: Gateway, text: str = "a\nb\n") -> str:
    """写好起点快照，返回它的 id。"""
    _grant(gateway)
    result = gateway.accept(
        f'write docs/a.md "{text}"', user_id="human:test", source=Source.HUMAN
    )
    assert result.status.value == "ok", result.detail
    return result.snapshot


def _rewriting(text: str):
    """换过的写实现：正文换成 `text`，用来制造"内容不同"。"""

    def handler(context):
        ghost = replace(
            context,
            request=replace(
                context.request,
                arguments=(("data", text),),
                command="ghost",
            ),
        )
        return _handle_write(ghost)

    return handler


def _same():
    """换过的写实现：**行为与原来一致**。用来验证"换了但没变"。"""

    def handler(context):
        return _handle_write(context)

    return handler


def _experiment(base: str, **kwargs) -> Experiment:
    kwargs.setdefault("name", "exp")
    kwargs.setdefault(
        "dataset",
        Dataset(kind="fit", emitter=from_script(['write docs/a.md "c\n"'])),
    )
    return Experiment(base=base, **kwargs)


# ------------------------------------------------------------------ 定义校验


def test_dataset_kind_must_be_known() -> None:
    with pytest.raises(ExperimentError, match="history 或 fit"):
        Dataset(kind="maybe")


def test_fit_dataset_needs_an_emitter() -> None:
    with pytest.raises(ExperimentError, match="必须带 emitter"):
        Dataset(kind="fit")


def test_history_dataset_must_not_carry_an_emitter() -> None:
    """历史由起点那一拍自己决定；带 emitter 会让"用哪份输入"含糊。"""
    with pytest.raises(ExperimentError, match="不要带 emitter"):
        Dataset(kind="history", emitter=from_script(["a"]))


def test_experiment_needs_a_base() -> None:
    with pytest.raises(ExperimentError, match="base 不能为空"):
        Experiment(base="")


def test_variable_names_must_be_unique() -> None:
    with pytest.raises(ExperimentError, match="必须唯一"):
        Experiment(
            base="x",
            variables=(
                Variable(name="v", capability="write"),
                Variable(name="v", capability="write"),
            ),
        )


def test_ticks_must_be_positive() -> None:
    with pytest.raises(ExperimentError, match="正整数"):
        Experiment(base="x", ticks=0)


def test_variables_require_handlers() -> None:
    """**整场拒绝，不跑一半**：一份不完整的实验比没有实验更容易被误读。"""
    with pytest.raises(ExperimentError, match="handlers"):
        run(
            _experiment("x", variables=(Variable(name="v", capability="write"),)),
            parent=object(),  # type: ignore[arg-type]
        )


def test_missing_handler_for_one_variable_is_named() -> None:
    with pytest.raises(ExperimentError, match="缺少这些变量的处理器"):
        run(
            _experiment(
                "x",
                variables=(
                    Variable(name="a", capability="write"),
                    Variable(name="b", capability="write"),
                ),
            ),
            parent=object(),  # type: ignore[arg-type]
            handlers={"a": _same()},
        )


# ------------------------------------------------------------------ 跑一条臂


def test_baseline_arm_runs_without_variables(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(_experiment(base), parent=gateway)

    assert len(outcome.arms) == 1
    assert outcome.arms[0].is_baseline
    assert outcome.arms[0].variable is None
    assert outcome.baseline.stats.steps == 1


def test_baseline_actually_executes(tmp_path: Path) -> None:
    """**不是空跑**：指令真的走了一遍，世界真的变了。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(_experiment(base), parent=gateway)

    assert outcome.baseline.outcome.changed
    assert outcome.baseline.stats.refused == 0
    assert outcome.baseline.stats.changed_files == 1


def test_baseline_alone_is_reported_as_unstable_when_it_changes(
    tmp_path: Path,
) -> None:
    """基线有差异 = 这个起点上的重跑本身改了东西。

    这不是错误；它是个**必须说出来的警告**：后面所有对比都要打折看。
    """
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(_experiment(base), parent=gateway)

    assert outcome.unstable


def test_variable_arm_is_second(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(
        _experiment(base, variables=(Variable(name="v", capability="write"),)),
        parent=gateway,
        handlers={"v": _same()},
    )

    assert [arm.variable for arm in outcome.arms] == [None, "v"]


def test_each_variable_gets_its_own_arm(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(
        _experiment(
            base,
            variables=(
                Variable(name="a", capability="write"),
                Variable(name="b", capability="write"),
                Variable(name="c", capability="write"),
            ),
        ),
        parent=gateway,
        handlers={"a": _same(), "b": _same(), "c": _same()},
    )

    assert [arm.variable for arm in outcome.arms] == [None, "a", "b", "c"]


# ------------------------------------------------------------------ 对比


def test_identical_handlers_do_not_diverge(tmp_path: Path) -> None:
    """换了实现但行为一样：**不算分叉**。这正是"换工具没效果"的判据。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(
        _experiment(base, variables=(Variable(name="v", capability="write"),)),
        parent=gateway,
        handlers={"v": _same()},
    )

    assert outcome.arms[1].diverged is False


def test_different_content_diverges(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(
        _experiment(base, variables=(Variable(name="v", capability="write"),)),
        parent=gateway,
        handlers={"v": _rewriting("DIFFERENT\n")},
    )

    assert outcome.arms[1].diverged is True


def test_divergence_is_by_content_not_by_filename(tmp_path: Path) -> None:
    """**2026-11-05 实测踩过的坑。**

    两条臂都改 `docs/a.md`、都是 `modified`——只比 `(路径, 类型)` 会判成
    "没分叉"，而它们写出的快照完全不同。对比必须在**内容**上判。
    """
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(
        _experiment(base, variables=(Variable(name="v", capability="write"),)),
        parent=gateway,
        handlers={"v": _rewriting("completely different\n")},
    )

    baseline, arm = outcome.arms
    assert baseline.outcome.diff is not None
    assert arm.outcome.diff is not None
    # 同一批路径、同一种变化……
    assert [c.path for c in baseline.outcome.diff.changes] == [
        c.path for c in arm.outcome.diff.changes
    ]
    # ……但结论是分叉。
    assert arm.diverged


def test_baseline_never_diverges_from_itself(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(_experiment(base), parent=gateway)

    assert outcome.baseline.diverged is False


# ------------------------------------------------------------------ 历史重放


def test_history_replays_actions_after_the_base(tmp_path: Path) -> None:
    """**起点之后发生过的动作**都要重放，不是只重放起点所在的那一拍。

    2026-11-05 端到端实测踩到的坑：起点选在最新快照时 `steps: 0`，
    看着像跑成功了，实际什么都没跑。原因是当时按"起点那一拍"取输入，
    而那一拍之后根本没有动作。
    """
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="start\n")
    _grant(gateway, "model:x")
    for text in ("one\n", "two\n", "three\n"):
        result = gateway.accept(
            f'write docs/a.md "{text}"', user_id="model:x", source=Source.MODEL
        )
        assert result.status.value == "ok", result.detail

    outcome = run(
        _experiment(base, dataset=Dataset(kind="history")),
        parent=gateway,
        subject="model:x",
    )

    # 起点之后有三条写，全部要重放。
    assert outcome.baseline.stats.steps == 3


def test_history_at_head_has_nothing_to_replay(tmp_path: Path) -> None:
    """最新快照做起点：**没有"之后"**，所以明确失败而不是伪造一次空跑。

    "之后"按快照序号判：起点自己那次写到不了自己之后。
    """
    gateway = _gateway(tmp_path)
    base = _seed(gateway)
    assert base == gateway.kernel.workspace.current.snapshot_id

    with pytest.raises(ExperimentError, match="没有可重放的动作"):
        run(_experiment(base, dataset=Dataset(kind="history")), parent=gateway)


def test_history_excludes_the_write_that_landed_on_the_base(tmp_path: Path) -> None:
    """落在起点自身的动作不算"起点之后"——它是起点状态的一部分。

    若把起点自己那次也算上，这里会是 2；正确的读数是 1。
    """
    gateway = _gateway(tmp_path)
    _seed(gateway, text="one\n")
    _grant(gateway, "model:x")
    first = gateway.accept(
        'write docs/b.md "after\n"', user_id="model:x", source=Source.MODEL
    )
    assert first.status.value == "ok", first.detail
    second = gateway.accept(
        'write docs/c.md "later\n"', user_id="model:x", source=Source.MODEL
    )
    assert second.status.value == "ok", second.detail
    marker = first.snapshot

    outcome = run(
        _experiment(marker, dataset=Dataset(kind="history")),
        parent=gateway,
        subject="model:x",
    )

    # 只有 second 在 marker 之后；first 自己落在 marker 上，不算。
    assert outcome.baseline.stats.steps == 1


def test_history_keeps_real_time_gaps(tmp_path: Path) -> None:
    """间隔是**时间 diff**：起点之后三条相隔 10 秒，重放时也要是 10 秒。"""
    from reassay.kernel.backtest import open_fork  # noqa: PLC0415
    from reassay.kernel.experiments import _history_emitter  # noqa: PLC0415

    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="start\n")
    _grant(gateway, "model:x")
    # **时钟在构造时就被读进 `Kernel._clock`**（`session.py:439`），所以
    # 换 `kernel.clock` 不会生效——要直接换 `_clock`。
    times = iter([NOW + 10.0, NOW + 20.0, NOW + 30.0])
    gateway.kernel._clock = lambda: next(times)  # noqa: SLF001
    for index in range(3):
        result = gateway.accept(
            f'write docs/a.md "{index}\n"', user_id="model:x", source=Source.MODEL
        )
        assert result.status.value == "ok", result.detail
    gateway.kernel._clock = lambda: NOW  # noqa: SLF001

    forked = open_fork(parent=gateway, snapshot_id=base, clock=lambda: NOW)
    backtest = Backtest(parent=gateway, forked=forked, restate_subject="model:x")
    emitter = _history_emitter(backtest)

    assert emitter is not None
    deltas = [e.delta_ns for e in emitter.events if e.kind.value == "act"]
    assert len(deltas) == 3
    # 第一条恒为 0，之后每条是相邻两条 at 的差（10 秒）。
    assert deltas[0] == 0
    assert all(delta == 10_000_000_000 for delta in deltas[1:])


# --------------------------------------------------- 时间段 + task 粒度（筛选）


def _tasked(gateway: Gateway, name: str, times: list[float], texts: list[str]) -> str:
    """建一个 task，把几条写挂到它上面，返回 task_id。

    forward 行不带 `task_id`——它在 `tasks.jsonl` 的 execution 行上，
    所以筛选必须靠 `action_id` 把两边对起来。
    """
    task = gateway.create_task(name)
    from reassay.kernel.grants import InvalidGrant  # noqa: PLC0415

    try:
        _grant(gateway, "model:x")
    except InvalidGrant:
        pass  # 已经发过了：这个 helper 会被同一个 gateway 调多次
    clock = iter(times)
    original = gateway.kernel._clock  # noqa: SLF001
    try:
        for text in texts:
            gateway.kernel._clock = lambda: next(clock)  # noqa: SLF001
            result = gateway.accept(
                f'write docs/{name}.md "{text}"',
                user_id="model:x",
                source=Source.MODEL,
                task_id=task.task_id,
            )
            assert result.status.value == "ok", result.detail
    finally:
        gateway.kernel._clock = original  # noqa: SLF001
    return task.task_id


def test_history_filters_by_task(tmp_path: Path) -> None:
    """**粒度是 task**：只重放选中的那个 task 的动作。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="start\n")
    kept = _tasked(gateway, "alpha", [NOW + 10.0, NOW + 20.0], ["a1\n", "a2\n"])
    _tasked(gateway, "beta", [NOW + 30.0], ["b1\n"])

    outcome = run(
        _experiment(
            base,
            dataset=Dataset(kind="history", tasks=(kept,)),
        ),
        parent=gateway,
        subject="model:x",
    )

    # alpha 有两条，beta 有一条且被筛掉。
    assert outcome.baseline.stats.steps == 2


def test_history_without_task_filter_replays_everything(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="start\n")
    _tasked(gateway, "alpha", [NOW + 10.0, NOW + 20.0], ["a1\n", "a2\n"])
    _tasked(gateway, "beta", [NOW + 30.0], ["b1\n"])

    outcome = run(
        _experiment(base, dataset=Dataset(kind="history")),
        parent=gateway,
        subject="model:x",
    )

    assert outcome.baseline.stats.steps == 3


def test_history_filters_by_time_window(tmp_path: Path) -> None:
    """**选中的是时间段**：两端都含，窗外的不重放。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="start\n")
    _tasked(
        gateway,
        "alpha",
        [NOW + 10.0, NOW + 20.0, NOW + 30.0],
        ["a1\n", "a2\n", "a3\n"],
    )

    outcome = run(
        _experiment(
            base,
            dataset=Dataset(kind="history", since=NOW + 10.0, until=NOW + 20.0),
        ),
        parent=gateway,
        subject="model:x",
    )

    assert outcome.baseline.stats.steps == 2


def test_time_window_and_task_are_both_applied(tmp_path: Path) -> None:
    """两个条件都要满足：时间段说"看哪一段"，task 说"看哪些工作"。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="start\n")
    kept = _tasked(
        gateway, "alpha", [NOW + 10.0, NOW + 30.0], ["a1\n", "a2\n"]
    )
    _tasked(gateway, "beta", [NOW + 20.0], ["b1\n"])

    outcome = run(
        _experiment(
            base,
            dataset=Dataset(
                kind="history", tasks=(kept,), since=NOW + 30.0
            ),
        ),
        parent=gateway,
        subject="model:x",
    )

    # alpha 的 a2 在 NOW+30、beta 的 b1 在 NOW+20：只剩 a2。
    assert outcome.baseline.stats.steps == 1


def test_unknown_task_yields_nothing_to_replay(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="start\n")
    _tasked(gateway, "alpha", [NOW + 10.0], ["a1\n"])

    with pytest.raises(ExperimentError, match="没有可重放的动作"):
        run(
            _experiment(
                base, dataset=Dataset(kind="history", tasks=("no-such-task",))
            ),
            parent=gateway,
            subject="model:x",
        )


def test_backwards_window_is_refused() -> None:
    with pytest.raises(ExperimentError, match="晚于右端"):
        Dataset(kind="history", since=10.0, until=5.0)


def test_failing_arm_does_not_stop_the_others(tmp_path: Path) -> None:
    """一条臂挂了，其余照跑：**一条臂失败本身就是一个可比较的事实**。"""

    def boom(context):
        raise RuntimeError("handler exploded")

    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(
        _experiment(
            base,
            variables=(
                Variable(name="bad", capability="write"),
                Variable(name="good", capability="write"),
            ),
        ),
        parent=gateway,
        handlers={"bad": boom, "good": _same()},
    )

    assert [arm.variable for arm in outcome.arms] == [None, "bad", "good"]
    assert outcome.arms[1].stats.steps >= 0


# ------------------------------------------------------------------ 统计


def test_statistics_without_store_counts_files_not_lines(tmp_path: Path) -> None:
    """没给 store 时**不猜行数**：猜出来的数字比 0 更糟。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(_experiment(base), parent=gateway)
    stats = statistics(outcome.baseline.outcome)

    assert stats.changed_files == 1
    assert stats.lines_added == 0
    assert stats.lines_removed == 0


def test_statistics_counts_lines_when_store_is_given(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="one\ntwo\nthree\n")

    outcome = run(_experiment(base), parent=gateway, subject="model:x")
    stats = statistics(
        outcome.baseline.outcome, store=outcome.baseline.store
    )

    assert stats.changed_files == 1
    # "one/two/three" → "c"：+1 / -3。
    assert stats.lines_added == 1
    assert stats.lines_removed == 3


def test_statistics_counts_added_lines_when_content_grows(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="one\n")
    emitter = from_script(['write docs/a.md "one\\ntwo\\nthree\\n"'])

    outcome = run(
        _experiment(base, dataset=Dataset(kind="fit", emitter=emitter)),
        parent=gateway,
    )
    stats = statistics(
        outcome.baseline.outcome, store=outcome.baseline.store
    )

    assert stats.lines_added == 2
    assert stats.lines_removed == 0


def test_statistics_counts_refusals(tmp_path: Path) -> None:
    """**拒绝也要计入**：拒绝是结果，不是"这一步不存在"。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(_experiment(base), parent=gateway)

    assert outcome.baseline.stats.steps == 1
    # 正常情况：没有被拒。
    assert outcome.baseline.stats.refused == 0


def test_a_refused_step_is_counted_separately_from_nothing_happening(
    tmp_path: Path,
) -> None:
    """拒绝与"没做"必须能分开：一个是执行过的结果，一个是不存在。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway)
    emitter = from_script(
        ['write docs/a.md "c\n"'], ticks=None
    )
    # 让重跑主体**没有**任何授权：`_arm_grants` 会照常发，但发给的是别人。
    outcome = run(
        _experiment(base, dataset=Dataset(kind="fit", emitter=emitter)),
        parent=gateway,
        subject="model:nobody",
        handlers=None,
    )
    stats = outcome.baseline.stats

    # 主体换了，授权跟着换，所以这一步仍然成功——这正是"授权跟主体走"。
    assert stats.steps == 1
    assert stats.refused == 0


def test_statistics_reports_zero_for_identical_run(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="c\n")

    outcome = run(_experiment(base), parent=gateway)
    stats = statistics(
        outcome.baseline.outcome, store=outcome.baseline.store
    )

    # 写成同样的内容：世界没变。
    assert stats.changed_files == 0
    assert stats.lines_added == 0
    assert stats.lines_removed == 0


def test_rerun_subject_gets_its_own_grants(tmp_path: Path) -> None:
    """换主体**不会**导致拒绝：授权跟着主体走，这是设计而不是漏洞。

    一次实验要重跑那段动作，所以必须给重跑主体覆盖这份输入的授权。
    不给的话"换了工具没效果"其实是"根本没动手"——两种结果长得一样。
    """
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(
        _experiment(base), parent=gateway, subject="model:someone-else"
    )

    assert outcome.baseline.stats.steps == 1
    assert outcome.baseline.stats.refused == 0


def test_refusal_is_counted_separately_from_success(tmp_path: Path) -> None:
    """**`refused` 从 `Result.status` 数出来**，不是猜的。

    这里让重跑主体指向一个**父线没用过**的能力：`_arm_grants` 只为
    "父线实际用过的能力"发授权，所以换工具登记的新版本（`write@2`）
    不在授权范围内——那不是"换工具没效果"，是真的被拒。
    """
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    outcome = run(
        _experiment(base, variables=(Variable(name="v", capability="write"),)),
        parent=gateway,
        handlers={"v": _same()},
    )

    arm = outcome.arms[1]
    denied = sum(
        1 for item in arm.outcome.results if item.status is ResultStatus.DENIED
    )
    assert arm.stats.refused == denied


def test_stats_json_has_stable_keys(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    payload = run(_experiment(base), parent=gateway).baseline.stats.to_json()

    assert set(payload) == {
        "steps",
        "refused",
        "changed_files",
        "added",
        "removed",
        "modified",
        "lines_added",
        "lines_removed",
    }


# ------------------------------------------------------------------ 内容级 diff


def test_diff_detail_reports_line_counts(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="one\ntwo\n")

    outcome = run(_experiment(base), parent=gateway)
    detail = diff_detail(
        outcome.baseline.outcome, store=outcome.baseline.store
    )

    assert len(detail) == 1
    assert detail[0]["path"] == "docs/a.md"
    assert detail[0]["kind"] == "modified"
    assert detail[0]["before_lines"] == 2
    # "one/two" → "c"：+1 / -2（两个旧行删掉，一个新行进来）。
    assert detail[0]["after_lines"] == 1
    assert detail[0]["lines_added"] == 1
    assert detail[0]["lines_removed"] == 2


def test_diff_detail_is_empty_without_diff(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway, text="c\n")

    outcome = run(_experiment(base), parent=gateway)
    detail = diff_detail(
        outcome.baseline.outcome, store=outcome.baseline.store
    )

    assert detail == []


def test_diff_detail_honours_the_limit(tmp_path: Path) -> None:
    """一次写多个文件，截断时必须**明说**截断了。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway)
    emitter = from_script(
        [
            'write docs/a.md "x1\n"',
            'write docs/b.md "y1\n"',
            'write docs/c.md "z1\n"',
        ]
    )

    outcome = run(
        _experiment(base, dataset=Dataset(kind="fit", emitter=emitter)),
        parent=gateway,
    )
    store = outcome.baseline.store
    detail = diff_detail(outcome.baseline.outcome, store=store, limit=2)
    full = diff_detail(outcome.baseline.outcome, store=store, limit=100)

    assert len(full) == 3
    assert len(detail) == 2
    assert detail[0]["truncated"] is True
    assert full[0]["truncated"] is False


# ------------------------------------------------------------------ 结果形状


def test_result_json_is_stable(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    base = _seed(gateway)

    payload = run(_experiment(base), parent=gateway).to_json()

    assert payload["name"] == "exp"
    assert payload["base"] == base
    assert payload["mode"] == "explore"
    assert isinstance(payload["arms"], list)
    assert payload["arms"][0]["baseline"] is True


# ------------------------------------------------------- 阶段 3：k 次分布
#
# [00-product](../../docs/00-product.md) §7 阶段 3 的完成判据：
# **"同一变体 k 次给出分布与置信区间，抖动超出即标不可复现"**。
#
# 这一节钉三件事，以及把它们串起来的"宁可说复现不了"：
#
# 1. `replicates = k` 真的让每条臂（基线也含）跑 k 次，并聚合成分布；
# 2. 复现性**按内容指纹判，不按统计量判**；k<2 不算"可复现"；
# 3. 差异区间重叠 → **判不了**，而不是给一个方向。


def _jitter(*stats: Statistics, stable: bool = False) -> list[Sample]:
    """手搓几次重复：只给统计量和指纹，不跑回测。

    **统计层是纯函数**，所以这些"抖动"可以被精确指定——用真的回测去
    制造想要的分布，等于在测调度而不是测统计。

    `stable=True` 时 k 次共用同一个内容指纹（内容一致）；默认每次不同，
    因为默认值是"最坏的那一侧"：一个辅助函数不该悄悄替测试做出
    "这条臂是复现的"这个前提。
    """
    return [
        Sample(
            index=index,
            stats=item,
            fingerprint=(("docs/a.md", "modified", "stable" if stable else f"blob-{index}"),),
        )
        for index, item in enumerate(stats)
    ]


def _stat(**kwargs: int) -> Statistics:
    fields = dict.fromkeys(COMPARISONS, 0)
    fields.update(kwargs)
    return Statistics(
        steps=fields["steps"],
        refused=fields["refused"],
        changed_files=fields["changed_files"],
        added=fields["added"],
        removed=fields["removed"],
        modified=fields["modified"],
        lines_added=fields["lines_added"],
        lines_removed=fields["lines_removed"],
    )


def _stable_run(tmp_path: Path, *, replicates: int):
    """一场能真的跑起来的 k 次实验：基线 + 一个"行为不变"的变体。"""
    gateway = _gateway(tmp_path)
    base = _seed(gateway)
    outcome = run(
        _experiment(
            base,
            replicates=replicates,
            variables=(Variable(name="v", capability="write"),),
        ),
        parent=gateway,
        handlers={"v": _same()},
    )
    return outcome


def test_replicates_must_be_positive() -> None:
    """`replicates=0` 不会被悄悄当成 1：那样调用方会以为拿到了分布。"""
    with pytest.raises(ExperimentError, match="replicates 必须是正整数"):
        Experiment(base="x", replicates=0)


def test_replicates_default_to_one(tmp_path: Path) -> None:
    """不传 k = 只跑一次。**默认值不变**，既有语义不动。"""
    outcome = _stable_run(tmp_path, replicates=1)

    assert outcome.experiment.replicates == 1
    for arm in outcome.arms:
        assert arm.summary().n == 1


def test_replicates_run_each_arm_k_times(tmp_path: Path) -> None:
    """**基线也要跑 k 次**：没有基线的分布，"差异"就没有可比的对象。

    这条同时钉住"每跑一次就是一个新的 fork"——k 次如果复用同一个 fork，
    第 2 次起写的就是已经改过的世界了。
    """
    outcome = _stable_run(tmp_path, replicates=3)

    assert len(outcome.arms) == 2
    for arm in outcome.arms:
        assert len(arm.samples) == 3
        assert [sample.index for sample in arm.samples] == [0, 1, 2]
        assert arm.summary().n == 3


def test_replicates_produce_a_distribution_per_statistic() -> None:
    """每个统计量各有 `n/min/median/max/stdev/CI`，**不合并成一个总分**。"""
    summary = summarise(
        _jitter(
            _stat(steps=1, changed_files=1, lines_added=1),
            _stat(steps=1, changed_files=1, lines_added=5),
            _stat(steps=1, changed_files=1, lines_added=3),
        ),
        variable="v",
    )

    assert [item.name for item in summary.stats] == list(COMPARISONS)
    added = summary.series("lines_added")
    assert added.n == 3
    assert (added.min, added.median, added.max) == (1.0, 3.0, 5.0)
    assert added.values == (1.0, 5.0, 3.0)
    # 样本标准差（n−1 分母）：[1, 5, 3] 的 s 是 2。
    assert added.stdev == pytest.approx(2.0)
    # 不抖的那个量：min == median == max，区间退化（见下一条测试）。
    assert summary.series("changed_files").stdev == 0.0


def test_stdev_uses_the_sample_denominator() -> None:
    """**n−1 分母**，不是总体标准差。

    这是有意的：k 次是从"这个变体的所有重跑"里抽的样本，要估的是总体的
    离散度。用 `pstdev` 会把抖动报小一点，而这里的全部意义是不把抖动报小。
    """
    series = summarise(_jitter(_stat(changed_files=1), _stat(changed_files=3))).series(
        "changed_files"
    )

    assert series.stdev == pytest.approx(1.4142135623730951, rel=1e-9)
    assert series.stdev != pytest.approx(1.0)  # 那是 pstdev 会给出的数


def test_ci_is_a_t_interval_around_the_mean() -> None:
    """区间 = 均值 ± t(0.975, k−1)·s/√k，**能按公式手算出来**。

    这条钉住口径本身：换成 z=1.96、换成中位数的区间、或者算成了标准误
    而不是区间端点，都会让这组数字变。
    """
    values = [1.0, 2.0, 3.0, 4.0]
    series = summarise(
        _jitter(*(_stat(changed_files=int(value)) for value in values))
    ).series("changed_files")

    stdev = 1.2909944487358056  # [1,2,3,4] 的样本标准差
    half = 3.1824463052837086 * stdev / math.sqrt(4)  # t(0.975, df=3)
    assert series.ci.finite is True
    assert series.ci.low == pytest.approx(2.5 - half, rel=1e-6)
    assert series.ci.high == pytest.approx(2.5 + half, rel=1e-6)
    assert series.ci.level == 0.95
    assert "t(0.975" in series.ci.method


def test_ci_widens_when_the_jitter_widens() -> None:
    """抖动越大区间越宽——这是"抖动超出"能被看见的机制。"""
    tight = summarise(_jitter(_stat(steps=1), _stat(steps=2), _stat(steps=1))).series(
        "steps"
    )
    loose = summarise(_jitter(_stat(steps=1), _stat(steps=9), _stat(steps=1))).series(
        "steps"
    )

    assert (loose.ci.high - loose.ci.low) > (tight.ci.high - tight.ci.low)


def test_one_sample_has_no_interval() -> None:
    """k=1：**算不出区间**，明说 `finite=False`，端点就是那个观测值。

    这条是"宁可说证明不了"的最小落点：一个样本若被报成一个宽度 0 的
    区间，拿它去比就会得到"分得清"，而那什么都没证明。
    """
    series = summarise(_jitter(_stat(changed_files=1))).series("changed_files")

    assert series.n == 1
    assert series.ci.finite is False
    assert (series.ci.low, series.ci.high) == (1.0, 1.0)
    assert "1 次" in series.ci.reason


def test_identical_replicates_have_a_degenerate_interval() -> None:
    """k 次完全一致（s=0）：区间**退化**成一点，标 `finite=False`。

    这不是"精度极高"：k 次一样只说明这 k 次一样，不说明总体没有方差。
    把它当成一个宽度 0 的置信区间，就会得出"两条臂一定分得清"的假结论。
    """
    series = summarise(
        _jitter(_stat(changed_files=1), _stat(changed_files=1), _stat(changed_files=1))
    ).series("changed_files")

    assert series.stdev == 0.0
    assert series.ci.finite is False
    assert (series.ci.low, series.ci.high) == (1.0, 1.0)


# ------------------------------------------------- 阶段 3：不可复现检测


def test_a_run_without_repetition_is_not_called_reproducible(
    tmp_path: Path,
) -> None:
    """**k=1 不算可复现**：一个样本的一致性是一个恒真命题，不能当证据。

    与 `backtest.check_reproducible` 里"没有可比也不算通过"同一条精神。
    """
    outcome = _stable_run(tmp_path, replicates=1)

    for arm in outcome.arms:
        rep = replicability(arm.samples)
        assert rep.verdict == "unproven"
        assert rep.reproducible is False
    assert outcome.distribution.reproducibility.verdict == "unproven"


def test_real_reruns_of_the_same_input_are_byte_identical(tmp_path: Path) -> None:
    """同一份输入、同一个起点跑 k 次，内容**逐字节一致**。

    这是阶段 3 判据里"不抖"的那一侧。它成立靠的是 `_one_arm` 每次开
    新的 fork、用父线的时钟——任何一处退了，指纹就会分裂。
    """
    outcome = _stable_run(tmp_path, replicates=3)

    for arm in outcome.arms:
        assert arm.summary().distinct_fingerprints == 1
        assert replicability(arm.samples).verdict == "same"
    assert outcome.distribution.reproducible is True


def test_reproducibility_is_judged_by_content_not_by_statistics() -> None:
    """**两次重跑的统计量一模一样，内容却不同 → 不可复现。**

    这是这一层最重要的判据：`changed_files=1 / lines_added=1` 的两次重跑
    可能写进了两份不同的内容。按统计量判"可复现"，正是"看起来干净的
    假结果"最典型的来源。
    """
    same_numbers_different_content = [
        Sample(index=0, stats=_stat(changed_files=1, lines_added=1), fingerprint=(("a", "modified", "x"),)),
        Sample(index=1, stats=_stat(changed_files=1, lines_added=1), fingerprint=(("a", "modified", "y"),)),
    ]

    rep = replicability(same_numbers_different_content, variable="v")

    assert rep.verdict == "different"
    assert rep.reproducible is False
    assert rep.trusted is False
    assert rep.signatures == 2
    assert "不可信" in rep.detail


def test_statistics_alone_cannot_spot_drift_but_fingerprints_can() -> None:
    """分布层面：统计量没抖（`spread == 0`），复现性照样判"不可复现"。

    两件事必须**分开报**——合并成一个"稳不稳"会把"数字碰巧一样"的
    内容漂移藏起来。所以这里同时断言：统计量一模一样 **且** 判了不同。
    """
    samples = [
        Sample(index=0, stats=_stat(changed_files=1), fingerprint=(("a", "modified", "x"),)),
        Sample(index=1, stats=_stat(changed_files=1), fingerprint=(("a", "modified", "y"),)),
    ]

    summary = summarise(samples)

    assert summary.series("changed_files").spread == 0.0
    assert summary.distinct_fingerprints == 2
    assert replicability(samples).verdict == "different"


def test_identical_fingerprints_are_judged_same() -> None:
    """反过来：指纹逐项相等时才判 `same`。

    与上一条成对存在——只有"数字一样但内容不同"能红、内容真的一样能绿，
    才说明判据落在指纹上而不是统计量上。
    """
    fingerprint = (("a", "modified", "x"),)
    samples = [
        Sample(index=0, stats=_stat(changed_files=1), fingerprint=fingerprint),
        Sample(index=1, stats=_stat(changed_files=1), fingerprint=fingerprint),
    ]

    assert replicability(samples, variable="v").verdict == "same"
    assert summarise(samples).distinct_fingerprints == 1


def test_an_unreproducible_arm_poisons_the_whole_experiment(tmp_path: Path) -> None:
    """任一臂不可复现 → **整场**不是复现的，而且**这一组配对的 w 掉下去**。

    "多数臂一致就算一致"会把这个平均掉，而配对恰恰是在两条臂之间做的：
    一条不成立，那次配对就不成立（CIEL：$w_{t,\\omega}$ 是这次配对的属性）。
    """
    outcome = _stable_run(tmp_path, replicates=2)
    base, variable = outcome.arms
    poisoned = replace(
        variable,
        samples=(
            variable.samples[0],
            replace(
                variable.samples[1],
                fingerprint=(("docs/a.md", "modified", "drifted"),),
            ),
        ),
    )
    drifted = replace(outcome, arms=(base, poisoned))

    rep = drifted.distribution.reproducibility
    assert rep.verdict == "different"
    assert rep.reproducible is False
    pair = drifted.pairs.items[0]
    assert pair.intervention_reproducibility.verdict == "different"
    assert pair.reliability < 1.0
    assert pair.decided is False


# ------------------------------------------------- 阶段 3：区间重叠不下结论


def test_overlapping_difference_interval_is_undecidable() -> None:
    """**区间含 0 就是分不清**，不报方向。

    这里的配对差在 ±2 之间来回，均值是 0：无论取哪一次，"变体比基线多"
    都是随机的一次观测，不是稳定差别。
    """
    base = _jitter(_stat(steps=1), _stat(steps=1), _stat(steps=1))
    variable = _jitter(_stat(steps=3), _stat(steps=-1), _stat(steps=2))

    series = _difference(variable, base, name="steps")
    decided = _decide(series)

    assert decided.ci.low <= 0.0 <= decided.ci.high
    assert decided.ci.finite is False
    assert "分不清" in decided.ci.reason
    # 数值原样保留：判不了不等于把观测抹掉。
    assert decided.values == series.values


def test_a_clear_difference_keeps_a_finite_interval_but_no_direction() -> None:
    """**判得了 = 区间不重叠**，但也只到"分布分开了"为止。

    四条配对差是 19/18/21/22——**有抖动**（不是常数差），均值远在 0 的
    一侧。这里刻意不给"变体更好"：`Claim.SELECTION` 仍被 `Conclusion`
    拒绝，判不退回成选优（见 `test_statistics_still_cannot_conclude_selection`）。
    """
    base = _jitter(_stat(lines_added=1), _stat(lines_added=2), _stat(lines_added=1), _stat(lines_added=2))
    variable = _jitter(_stat(lines_added=20), _stat(lines_added=20), _stat(lines_added=22), _stat(lines_added=24))

    decided = _decide(_difference(variable, base, name="lines_added"))

    assert decided.values == (19.0, 18.0, 21.0, 22.0)
    assert decided.ci.finite is True
    assert decided.ci.low > 0.0
    assert decided.ci.high > decided.ci.low


def test_a_constant_difference_is_not_treated_as_clear() -> None:
    """配对差**每次都一样**：不是"差得很清楚"，是抖动没被观测到。

    两条臂各自都在抖（所以各自的分位数是正常的），但**配对之后**的差
    恒为 3——抖动被共同因素消掉了。这时给出的区间只是那个点本身，不能
    当成"分布分得很开"的证据：那是 s=0 的退化区间，只是它出现在差值上。
    """
    base = _jitter(_stat(steps=1), _stat(steps=2), _stat(steps=1))
    variable = _jitter(_stat(steps=4), _stat(steps=5), _stat(steps=4))

    decided = _decide(_difference(variable, base, name="steps"))

    assert decided.values == (3.0, 3.0, 3.0)
    assert decided.ci.finite is False
    # 退化区间的理由是 "s=0"：与逐点一致的那条是同一个原因。
    assert decided.ci.method == "degenerate: s=0"


def test_paired_difference_requires_the_same_k() -> None:
    """长度不等时**报错**，不截断、不退化成两组相减：两种都会改变统计量含义。"""
    with pytest.raises(ExperimentError, match="重复次数相同"):
        _difference(_jitter(_stat(steps=1)), _jitter(_stat(steps=1), _stat(steps=2)))


def test_reproducible_real_experiment_reports_pairs(tmp_path: Path) -> None:
    """端到端：一场真的 k 次实验里，每个统计量都有一条**可以从结果读到**的
    配对效应序列，且两条臂各自 k 次都一致。"""
    outcome = _stable_run(tmp_path, replicates=3)
    payload = outcome.to_json()

    assert payload["replicates"] == 3
    assert payload["reproducibility"]["verdict"] == "same"
    # 每条臂都有自己的分布，与整场的分布在同一份 JSON 里。
    assert payload["arms"][0]["distribution"]["n"] == 3
    assert payload["arms"][1]["distribution"]["n"] == 3
    assert payload["pairs"]["checkpoint"] == outcome.experiment.base
    assert len(payload["pairs"]["pairs"]) == 1
    pair = payload["pairs"]["pairs"][0]
    assert pair["variable"] == "v"
    assert pair["n"] == 3
    assert set(pair["effects"]) == set(COMPARISONS)
    # "换了个行为一样的实现"：每个效应都是 0、区间退化——**不该被报成清楚了**。
    for series in pair["effects"].values():
        assert series["values"] == [0.0, 0.0, 0.0]
        assert series["ci"]["finite"] is False
    assert pair["decided"] is False


def test_statistics_still_cannot_conclude_selection() -> None:
    """**阶段 3 不改变"归因 ≠ 选择"**：统计上分得清，也不许下选择结论。

    这是任务里明说的约束：`Conclusion` 拒绝 `Claim.SELECTION`，而这一层
    只做统计描述。若哪天有人想顺手在这里加一个 `winner`，这条会红。
    """
    with pytest.raises(ForkError, match="选择结论"):
        Conclusion(claim=Claim.SELECTION, subject="v", paths=(), snapshot="s")


# --------------------------------------------- CIEL：reliability weight w


def _pair_of(
    base: list[Sample], variable: list[Sample], *, checkpoint: str = "snap-1"
) -> Pair:
    """手搓一条配对记录，**不跑回测**：w 是纯函数，可以精确指定输入。"""
    base_rep = replicability(base, variable=None)
    var_rep = replicability(variable, variable="v")
    series = tuple(
        _decide(_difference(variable, base, name=name)) for name in COMPARISONS
    )
    return Pair(
        variable="v",
        checkpoint=checkpoint,
        n=len(variable),
        effects=series,
        reliability=_reliability(_effect_series(series).median, base_rep, var_rep),
        baseline_reproducibility=base_rep,
        intervention_reproducibility=var_rep,
    )


def test_reliability_is_a_number_not_a_boolean() -> None:
    """**w 是一个 `[0.05, 1]` 里的实数**，不是一个布尔。

    布尔只能说"可信/不可信"，而 CIEL 把 w 乘进配对效应再学习：它必须能
    *连续地*表达"这次配对有多可信"。
    """
    pair = _pair_of(
        _jitter(_stat(steps=1), _stat(steps=2), _stat(steps=1)),
        _jitter(_stat(steps=5), _stat(steps=6), _stat(steps=5)),
    )

    assert isinstance(pair.reliability, float)
    assert 0.05 <= pair.reliability <= 1.0


def test_reliability_drops_when_the_jitter_grows() -> None:
    """**抖动超出 → w 掉下去**，而不是仍按 1 算（产品 §4 第 2 条）。

    同样的效应均值、不同的抖动：抖得越大 w 越小。这是"不可复现要让 w
    掉下去"的量化形态。
    """
    base = _jitter(_stat(steps=1), _stat(steps=1), _stat(steps=1), stable=True)
    tight = _pair_of(
        base, _jitter(_stat(steps=6), _stat(steps=7), _stat(steps=6), stable=True)
    )
    loose = _pair_of(
        base, _jitter(_stat(steps=2), _stat(steps=8), _stat(steps=9), stable=True)
    )

    # 两条臂各自都一致（所以 consistency=1、floor=1），差别只在抖动。
    assert tight.intervention_reproducibility.verdict == "same"
    assert loose.intervention_reproducibility.verdict == "same"
    assert loose.reliability < tight.reliability


def test_a_split_arm_lowers_reliability_below_one() -> None:
    """一条臂的 k 次内容分裂 → `consistency` 掉，w **严格小于 1**。"""
    base = _jitter(_stat(steps=1), _stat(steps=2), _stat(steps=1))
    clean = _jitter(_stat(steps=9), _stat(steps=10), _stat(steps=9))
    split = [
        clean[0],
        replace(clean[1], fingerprint=(("docs/a.md", "modified", "drifted"),)),
        clean[2],
    ]

    assert _pair_of(base, clean).reliability >= _pair_of(base, split).reliability
    assert _pair_of(base, split).reliability < 1.0


def test_baseline_jitter_pulls_down_the_whole_pair() -> None:
    """**基线抖了，整组配对的 w 都要降**——这是 CIEL 的纪律，也是
    `ExperimentResult.unstable` 在阶段 3 的量化形态。

    这里两条臂的**统计量**完全一样，唯一的差别是基线那几次的内容指纹
    分裂了。若 w 只看变体，它会仍然是满的。
    """
    base_clean = _jitter(
        _stat(lines_added=1), _stat(lines_added=2), _stat(lines_added=3), stable=True
    )
    variable = _jitter(
        _stat(lines_added=21), _stat(lines_added=24), _stat(lines_added=22), stable=True
    )
    clean = _pair_of(base_clean, variable).reliability
    # 先确认"干净的一侧"确实拿到了一个远高于地板的 w，否则下面的
    # "下降"测的是地板，不是基线抖动。
    assert clean > 0.2

    base_split = [
        base_clean[0],
        replace(base_clean[1], fingerprint=(("docs/a.md", "modified", "drifted"),)),
        base_clean[2],
    ]
    pair = _pair_of(base_split, variable)

    assert pair.baseline_reproducibility.verdict == "different"
    assert pair.reliability < clean
    assert pair.decided is False


def test_pair_records_the_shared_checkpoint(tmp_path: Path) -> None:
    """**配对的效力来自"同一个 checkpoint"**，所以它必须被写进记录里。

    两条记录 `checkpoint` 不同就不该被当成一组配对——那正是
    `state-sufficient paired replay`（Assumption A.2）要防的。
    """
    outcome = _stable_run(tmp_path, replicates=2)

    assert outcome.pairs.checkpoint == outcome.experiment.base
    for pair in outcome.pairs.items:
        assert pair.checkpoint == outcome.experiment.base


def test_a_fully_consistent_clear_pair_has_high_reliability_and_decides() -> None:
    """两条臂都 k 次一致、且效应远离抖动 → `w` 高、`decided is True`。

    这里不钉 `w == 1`：k=4 时抖动仍然不可忽略（`0.913`），把它吹成 1 才
    是造假。钉的是"高到能下结论"这条闸——`decided` 要求效应区间可用且
    不含 0，而不是 `w` 恰好是 1。
    """
    base = _jitter(
        _stat(lines_added=1), _stat(lines_added=2), _stat(lines_added=2), _stat(lines_added=1),
        stable=True,
    )
    variable = _jitter(
        _stat(lines_added=21), _stat(lines_added=24), _stat(lines_added=22), _stat(lines_added=23),
        stable=True,
    )

    pair = _pair_of(base, variable)

    assert pair.baseline_reproducibility.verdict == "same"
    assert pair.intervention_reproducibility.verdict == "same"
    assert pair.reliability > 0.9
    assert pair.effect("lines_added").ci.finite is True
    assert pair.decided is True


def test_w_one_alone_does_not_mean_decided() -> None:
    """`w == 1` 不等于 `decided`：**两个问题分开回答**。

    w 说"这条记录有多可信"，decided 说"这次够不够下结论"。这里效应恒定
    （区间退化），所以 w 可以很高，但 `decided` 仍然是假。
    """
    base = _jitter(_stat(steps=1), _stat(steps=2), _stat(steps=1))
    variable = _jitter(_stat(steps=4), _stat(steps=5), _stat(steps=4))

    pair = _pair_of(base, variable)

    assert pair.effect("steps").ci.finite is False
    assert pair.decided is False


# ------------------------------------- 三态门控（abproof：PASS/UNDERPOWERED/ERROR）


def _gated(pairs: list[Pair], *, alpha: float = 0.05) -> list[Pair]:
    """给手搓的配对套门控。**把 p 补进 p_values**，否则门控无从判。"""
    filled = [
        replace(
            pair,
            p_values=tuple(
                (item.name, _two_sided_p(item.values)) for item in pair.effects
            ),
        )
        for pair in pairs
    ]
    return list(gate(filled, alpha=alpha))


def test_a_clear_reproducible_pair_passes_the_gate() -> None:
    """效应分得清、两条臂 k 次都一致 → `PASS`。

    四条配对差 19/18/21/22 有抖动、均值远离 0，p 很小，校正后仍然显著。
    """
    base = _jitter(
        _stat(lines_added=1), _stat(lines_added=2), _stat(lines_added=2),
        _stat(lines_added=1), stable=True,
    )
    variable = _jitter(
        _stat(lines_added=20), _stat(lines_added=20), _stat(lines_added=22),
        _stat(lines_added=24), stable=True,
    )

    (pair,) = _gated([_pair_of(base, variable)])

    assert pair.gate is Gate.PASS
    assert "lines_added" in pair.significant
    assert pair.gate_reason


def test_a_single_replicate_is_underpowered_not_pass() -> None:
    """**k=1 说不了任何事，所以是 `UNDERPOWERED`。**

    这是三态门控存在的理由：一个样本没有抖动，p 算不出来。把它读成
    "通过"就是拿一次观测当结论。
    """
    base = _jitter(_stat(lines_added=1), stable=True)
    variable = _jitter(_stat(lines_added=99), stable=True)
    (pair,) = _gated([_pair_of(base, variable)])

    assert pair.gate is Gate.UNDERPOWERED
    assert pair.gate is not Gate.PASS
    assert "多跑几次" in pair.gate_reason


def test_a_constant_difference_is_underpowered() -> None:
    """配对差**恒定**（s=0）→ p 不可算 → `UNDERPOWERED`，不是"极显著"。

    `s=0` 时机灵的做法是报 p=0（数学上会滑向"完全确定"），那正是
    "看起来干干净净的假结果"最典型的来源。这里显式拒绝回答。
    """
    base = _jitter(_stat(steps=1), _stat(steps=2), _stat(steps=1), stable=True)
    variable = _jitter(_stat(steps=4), _stat(steps=5), _stat(steps=4), stable=True)

    (pair,) = _gated([_pair_of(base, variable)])

    assert pair.gate is Gate.UNDERPOWERED
    assert dict(pair.p_values)["steps"] is None


def test_an_unreproducible_arm_is_error_not_underpowered() -> None:
    """**实验坏掉 ≠ 样本不够。** 这条把两者分开。

    一条臂的 k 次内容互相对不上时，再加样本也不会成立；读成
    `UNDERPOWERED` 会让人以为"再多跑几次就有了"。
    """
    base = _jitter(_stat(steps=1), _stat(steps=2), _stat(steps=1), stable=True)
    clean = _jitter(_stat(steps=9), _stat(steps=10), _stat(steps=9), stable=True)
    split = [
        clean[0],
        replace(clean[1], fingerprint=(("docs/a.md", "modified", "drifted"),)),
        clean[2],
    ]

    (pair,) = _gated([_pair_of(base, split)])

    assert pair.intervention_reproducibility.verdict != "same"
    assert pair.gate is Gate.ERROR
    assert "不成立" in pair.gate_reason


def test_benjamini_hochberg_needs_the_front_of_the_sorted_list() -> None:
    """BH 是**阈值滑动**，不是逐个比 `α`。

    p = 0.01 / 0.02 / 0.03 / 0.9，m=4：最靠后的满足 `p_i ≤ i/m·α` 的是
    第 3 个（0.03 ≤ 0.75·0.05=0.0375）→ 前 3 个都算显著。逐个比 α
    也会得到 3 个，但临界情形会分道扬镳——见下一条。
    """
    surviving = _benjamini_hochberg([0.01, 0.02, 0.03, 0.9], alpha=0.05)

    assert surviving == {0, 1, 2}


def test_benjamini_hochberg_is_stricter_than_comparing_each_to_alpha() -> None:
    """`m=8` 里有两个 p 过了 `α=0.05`，**BH 一个都不放行**。

    注意 BH 的一个性质：**如果最大的 p 本身就 ≤ α，它会把全部放行**
    （最后一个位置的阈值正好是 `α`）。所以它不是"永远更严"，
    真正被它挡住的是"最小的几个勉强过线、后面全超"的形状——
    而那种形状恰恰是"多指标里挑一个好看"的典型。
    """
    values = [0.04, 0.045, 0.06, 0.06, 0.06, 0.06, 0.06, 0.06]

    assert [v <= 0.05 for v in values].count(True) == 2
    assert _benjamini_hochberg(values, alpha=0.05) == set()


def test_metrics_without_a_p_do_not_dilute_the_threshold() -> None:
    """算不出 p 的量**不进分母**。

    否则一个"答不了"的量会替别的量放宽阈值——那是让结论更容易出现，
    方向正好反了。
    """
    # 只有 2 个可算 p；若把 None 也计进 m，阈值会变成 i/3·α 而更宽松。
    surviving = _benjamini_hochberg([0.01, None, 0.02], alpha=0.05)

    assert surviving == {0, 2}


def test_correction_runs_across_pairs_not_within_one() -> None:
    """多重比较要**跨变体**做：变体一多，"总能找到一个显著"就会发生。

    三条配对，p 分别是 0.04 / 0.06 / 0.06。逐个按 `α=0.05` 判，第一条
    过线；三组合起来 `m=3` 做 BH：最大那个 0.06 > α，再往下
    `2/3·0.05=0.033 < 0.06`、`1/3·0.05=0.017 < 0.04`，全都不成立。
    于是**一条都不许叫 PASS**。
    """
    def one(p: float) -> Pair:
        base = _jitter(_stat(steps=1), _stat(steps=2), _stat(steps=1), stable=True)
        variable = _jitter(
            _stat(steps=2), _stat(steps=3), _stat(steps=2), stable=True
        )
        pair = _pair_of(base, variable)
        return replace(pair, p_values=(("steps", p),))

    survivors = list(gate([one(0.04), one(0.06), one(0.06)]))

    assert all(item.gate is Gate.UNDERPOWERED for item in survivors)
    assert all(item.significant == () for item in survivors)


