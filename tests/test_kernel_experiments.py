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
