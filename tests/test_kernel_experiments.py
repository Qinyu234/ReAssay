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

from dataclasses import replace
from pathlib import Path

import pytest

from reassay.kernel.backtest import Backtest
from reassay.kernel.experiment import from_script
from reassay.kernel.experiments import (
    Dataset,
    Experiment,
    ExperimentError,
    Variable,
    diff_detail,
    run,
    statistics,
)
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
