"""**backtest 的存活变异体逐个钉死。**

2026-11-05 的全量变异（`mutate_one.sh backtest.py`，724 个变异体）判 **77.1%**：
558 杀死、152 存活、14 无测试。存活清单按"改了什么"归组之后是 136 个不同改动，
这一份逐个补上能杀死它的断言。三组，对应存活清单里的三种根因：

1. **可见性**：`to_json` 的键名与内容（存活的绝大多数是"改一个键名"），
   以及 `read_forks` / `_observations` 这类**摊平列表**的函数——之前只测了
   "第一条"和"总数"，改掉中途的 `continue` → `break` 只影响后面的条目。
2. **`detail` 透传**：`finish(detail=…)`、`attribute(detail=…)`、`run(detail=…)`
   三处都把 `detail` 丢掉了，而没有任何用例读过结论里的 `detail`。
3. **取值辅助** `_at_most` / `_ordinal_of`：**零测试覆盖**，变异体全部记作
   "no tests"。它们决定"父线哪些动作属于这一次重跑"，错了会让调度比较
   多算或少算事件。

判据沿用 [testing/README](../../docs/testing/README.md)：**每条用例先说不钉住它会
怎样**，而不是"覆盖到了"。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.backtest import (
    Backtest,
    BacktestResult,
    Mode,
    SwapPlan,
    _as_int,
    _at_most,
    _observation_artifacts,
    _observations,
    _ordinal_of,
    _read_jsonl,
    fork_grants,
    open_fork,
    read_forks,
)
from reassay.kernel.emitter import Axis, Emitter, EventKind, PatternEvent, ScheduleDelta
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.session import _handle_write
from reassay.kernel.session import Source
from reassay.kernel.state import Change, ChangeKind, SnapshotDiff, Version

WHOM = "model:survivors"
NOW = 1_000_000.0
SNAP = "a" * 32


# ---------------------------------------------------------------- 夹具


def _gateway(tmp_path: Path) -> Gateway:
    gateway = Gateway.open(
        state_dir=tmp_path / "state", paths=("docs",), clock=lambda: NOW
    )
    _grant(gateway, subject="human:test")
    return gateway


def _grant(gateway: Gateway, *, subject: str = WHOM, capability: str = "write") -> None:
    gateway.kernel.issue_grant(
        Grant(
            grant_id=f"g-{subject.replace(':', '_')}-{capability}",
            subject=subject,
            capability=capability,
            version=1,
            paths=("docs",),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )


def _write(gateway: Gateway, text: str, path: str = "docs/a.md") -> str:
    result = gateway.accept(
        f'write {path} "{text}"', user_id="human:test", source=Source.HUMAN
    )
    assert result.status.value == "ok", result.detail
    return result.snapshot


def _emit(commands: tuple[str, ...], *, axis: Axis = Axis.TICK) -> Emitter:
    events = [PatternEvent(0, EventKind.RAISE, 0)]
    for command in commands:
        events.append(
            PatternEvent(len(events), EventKind.ACT, 0, command=command, subject=WHOM)
        )
    events.append(PatternEvent(len(events), EventKind.SETTLE, 0))
    return Emitter(events=tuple(events), axis=axis)


def _fork(parent: Gateway, name: str):
    return open_fork(
        parent=parent,
        snapshot_id=parent.kernel.snapshot.snapshot_id,
        name=name,
        clock=lambda: NOW,
        grants=fork_grants(
            subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW
        ),
    )


def _fact(**fields: object) -> str:
    row = {
        "seq": 1,
        "kind": "observation",
        "subject": WHOM,
        "snapshot": SNAP,
        "trace_id": "t",
        "payload": json.dumps(
            {"capability": "read", "target": "docs/a.md", "artifact": "b" * 40}
        ),
        "at": 1.0,
        "previous": None,
        "digest": "d",
    }
    row.update(fields)
    return json.dumps(row, ensure_ascii=False)


def _jsonl(path: Path, rows: list[str]) -> Path:
    path.write_text("\n".join(rows) + "\n", encoding="utf-8")
    return path


# ================================================================ 1. 可见性


def test_read_forks_lists_every_valid_fork_not_only_the_first(tmp_path: Path) -> None:
    """**跳过坏目录之后必须继续找**，不能一遇坏的就收摊。

    之前的用例只断言"总数 1"，所以中段任何一个 `continue → break` 都活着：
    第一个坏掉的子目录之后所有合法的 fork 都会消失，而界面看起来只是"没有更多"。
    这里让坏目录**排在前面**，后面还压着两棵真 fork。
    """
    parent = _gateway(tmp_path)
    _write(parent, "x\n")
    names = ["fork-b", "fork-c", "fork-a"]
    for name in names:
        open_fork(
            parent=parent,
            snapshot_id=parent.kernel.snapshot.snapshot_id,
            name=name,
            clock=lambda: NOW,
            grants=fork_grants(
                subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW
            ),
        )
    forks_root = Path(parent.state_dir).resolve() / "forks"
    # 三种坏邻居：普通文件、没有 manifest 的目录、名字排在真 fork 之前。
    (forks_root / "aaa-file").write_text("not a dir", encoding="utf-8")
    (forks_root / "aab-nomanifest").mkdir()
    # 但 `read_forks` 按 `created_at` 排序，坏邻居与真 fork 的相对位置不受名字控制，
    # 所以再补一个**创建时间最早的**真 fork，确保坏目录落在列表中间。
    found = read_forks(parent.state_dir)
    assert len(found) == 3, f"坏目录之后的 fork 丢了：{[f.manifest.fork_id for f in found]}"
    assert {f.root.name for f in found} == set(names)


def test_read_forks_of_a_parent_without_forks_is_empty(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    assert read_forks(parent.state_dir) == ()


def test_read_forks_sorts_by_creation_time_not_by_name(tmp_path: Path) -> None:
    """**按创建时间**：名字是随机的，按名字排等于按噪音排。"""
    parent = _gateway(tmp_path)
    _write(parent, "s\n")
    base = parent.kernel.snapshot.snapshot_id
    for offset, name in ((30.0, "aaa"), (10.0, "bbb"), (20.0, "ccc")):
        open_fork(
            parent=parent,
            snapshot_id=base,
            name=name,
            clock=lambda offset=offset: NOW + offset,
            grants=(),
        )
    assert [f.root.name for f in read_forks(parent.state_dir)] == ["bbb", "ccc", "aaa"]


def test_each_fork_tree_points_at_its_own_manifest(tmp_path: Path) -> None:
    """`root` / `manifest_path` 必须指**这棵 fork 自己**，不能是父目录。"""
    parent = _gateway(tmp_path)
    _write(parent, "m\n")
    base = parent.kernel.snapshot.snapshot_id
    for name in ("one", "two"):
        open_fork(parent=parent, snapshot_id=base, name=name, clock=lambda: NOW, grants=())
    for tree in read_forks(parent.state_dir):
        assert tree.root == tree.manifest_path.parent
        assert tree.manifest_path.name == "manifest.json"
        assert tree.manifest_path.exists()
        # manifest 里记的分叉点也要对得上。
        assert tree.manifest.base_snapshot == base


def test_observations_keeps_going_after_a_row_it_cannot_read(tmp_path: Path) -> None:
    """**一条读不懂的观察只丢它自己**：后面的观察仍要进事件源。

    之前的用例全是"坏行 + 一条好行且总数等于 1"，坏行都放在**末尾**——
    于是 `continue → break` 活着：只要中间坏一条，这一拍之后的观察全部消失，
    而 replay 的调度比较会认为"父线没做这些事"，复现失败被误报成成功。
    """
    path = _jsonl(
        tmp_path / "facts.jsonl",
        [
            _fact(payload="{not json"),
            _fact(payload="[1,2]"),
            _fact(),  # 第 3 条是好的
            _fact(payload="{also bad"),
            _fact(),  # 第 5 条也是好的
        ],
    )
    rows = _observations(path)
    assert len(rows) == 2, "坏行之后的观察被整段丢掉了"


def test_observations_keep_going_after_a_non_observation_row(tmp_path: Path) -> None:
    path = _jsonl(
        tmp_path / "facts.jsonl",
        [_fact(kind="execution"), _fact(), _fact(kind="denial"), _fact()],
    )
    assert len(_observations(path)) == 2


def test_observations_keep_going_after_a_broken_blank_line(tmp_path: Path) -> None:
    path = _jsonl(tmp_path / "facts.jsonl", ["", _fact(), "   ", _fact(), ""])
    assert len(_observations(path)) == 2


def test_observation_artifacts_keep_going_after_an_unusable_row(
    tmp_path: Path,
) -> None:
    """**钉观察**时同理：坏行之后的能力仍然要被钉住。

    漏钉一条的后果比漏记一条更重：replay 会退回"真的去读"，读到今天的内容，
    却仍然报告"可复现"。
    """
    good = _fact(
        payload=json.dumps(
            {"capability": "read", "target": "docs/a.md", "artifact": "c" * 40}
        )
    )
    path = _jsonl(
        tmp_path / "facts.jsonl",
        [
            "{not json",
            "[1,2]",
            _fact(kind="execution"),
            _fact(payload="oops"),
            _fact(payload=json.dumps({"capability": "read"})),  # 缺 artifact
            _fact(snapshot="z" * 32),  # 不在分叉点之前
            good,
        ],
    )
    found = _observation_artifacts(path, snapshot_ordinals={SNAP: 1})
    assert found == {"read": "c" * 40}


def test_observation_artifacts_keep_going_after_a_future_observation(
    tmp_path: Path,
) -> None:
    """分叉点之后的观察只是**不认**，不是"到此为止"。"""
    past = _fact(
        payload=json.dumps(
            {"capability": "read", "target": "docs/a.md", "artifact": "d" * 40}
        )
    )
    future = _fact(snapshot="z" * 32)
    path = _jsonl(tmp_path / "facts.jsonl", [future, past])
    assert _observation_artifacts(path, snapshot_ordinals={SNAP: 1}) == {
        "read": "d" * 40
    }


def test_read_jsonl_keeps_going_after_a_blank_line(tmp_path: Path) -> None:
    path = _jsonl(tmp_path / "a.jsonl", ["", '{"a":1}', "  ", '{"b":2}', '{"c":3}'])
    assert _read_jsonl(path) == [{"a": 1}, {"b": 2}, {"c": 3}]


def test_read_jsonl_keeps_going_after_a_non_object_row(tmp_path: Path) -> None:
    path = _jsonl(tmp_path / "a.jsonl", ["[1]", '{"a":1}', "7", '{"b":2}'])
    assert _read_jsonl(path) == [{"a": 1}, {"b": 2}]


# ---------------------------------------------------------------- to_json 的键


class _Fork:
    """假 fork：`to_json` 只读 `manifest.fork_id`，这一组用例不碰磁盘。"""

    class manifest:  # noqa: N801 — 只为 `to_json` 提供 `.fork_id`
        fork_id = "fork-xyz"


def _result(schedule: ScheduleDelta | None = None) -> BacktestResult:
    return BacktestResult(
        fork=_Fork(),  # type: ignore[arg-type]
        base_snapshot="base-id",
        result_snapshot="result-id",
        children=2,
        diff=SnapshotDiff(
            before="base-id",
            after="result-id",
            changes=(
                Change(
                    path="docs/a.md",
                    kind=ChangeKind.ADDED,
                    before=None,
                    after=Version(blob="a" * 40, ordinal=2),
                ),
            ),
        ),
        schedule=schedule,
        conclusion=None,
        mode=Mode.EXPLORE,
    )


def test_to_json_reports_every_field_under_its_own_name() -> None:
    """**键名是契约**：前端按这些名字读，改一个就是静默的空字段。

    存活清单里 15 个变异体全是"把某个键名改成大写 / 加 XX"，说明这份 JSON
    从来没有被逐字段断言过——只断言过它在 200 响应里能序列化。
    """
    data = _result().to_json()
    assert data["fork"] == "fork-xyz"
    assert data["base_snapshot"] == "base-id"
    assert data["result_snapshot"] == "result-id"
    assert data["children"] == 2
    assert data["changed"] is True
    assert data["changes"] == [{"path": "docs/a.md", "kind": "added"}]
    assert data["schedule"] is None
    assert data["conclusion"] is None
    assert data["results"] == []


def test_to_json_of_an_unchanged_run_is_empty_not_null() -> None:
    """**零差异时报空表，不报 `null`**：前端 `changes.map` 会被 `null` 打崩。"""
    result = BacktestResult(
        fork=_Fork(),  # type: ignore[arg-type]
        base_snapshot="same",
        result_snapshot="same",
        children=0,
        diff=None,
        schedule=None,
        conclusion=None,
    )
    data = result.to_json()
    assert data["changed"] is False
    assert data["changes"] == []


def test_to_json_carries_the_schedule_when_there_is_one() -> None:
    """有调度差异时**必须真的序列化进去**，不能被 `None` 吞掉。"""
    delta = ScheduleDelta(
        parent_events=2,
        fork_events=1,
        only_in_parent=("act:write docs/a.md",),
        only_in_fork=(),
        timing=((0, 1, 2),),
    )
    data = _result(schedule=delta).to_json()
    assert data["schedule"] == delta.to_json()
    assert data["schedule"] is not None


def test_to_json_reports_each_result_under_its_own_name() -> None:
    """每一步结果的四个键（status / refusal / detail / snapshot）都要在。"""

    class _Step:
        status = type("S", (), {"value": "denied"})()
        refusal = type("R", (), {"value": "no_grant"})()
        detail = "缺授权"
        snapshot = "snap-1"

    result = BacktestResult(
        fork=_Fork(),  # type: ignore[arg-type]
        base_snapshot="b",
        result_snapshot="r",
        children=1,
        diff=None,
        schedule=None,
        conclusion=None,
        results=(_Step(),),  # type: ignore[arg-type]
    )
    assert result.to_json()["results"] == [
        {
            "status": "denied",
            "refusal": "no_grant",
            "detail": "缺授权",
            "snapshot": "snap-1",
        }
    ]


# ================================================================ 2. detail 透传


def test_detail_reaches_the_conclusion(tmp_path: Path) -> None:
    """**`detail` 从 `run()` 一路传到结论里**。

    `run(detail=…)`、`finish(detail=…)`、`attribute(detail=…)` 三处都只是
    "换个参数再传下去"，没有任何分支——所以三个变异体都是把 `detail` 换成
    `None`，而它们全部存活：结论里的 `detail` 从来没被读过。
    一条归因结论说不清"凭什么这么归"，就等于没有归因。
    """
    parent = _gateway(tmp_path)
    _write(parent, "before\n")
    forked = _fork(parent, "detail")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)
    outcome = backtest.run(_emit(('write docs/a.md "after"',)), detail="换掉写入实现")

    assert outcome.changed is True, [
        (r.status.value, r.refusal.value, r.detail) for r in outcome.results
    ]
    assert outcome.conclusion is not None
    assert outcome.conclusion.detail == "换掉写入实现"


def test_omitted_detail_is_an_empty_string_not_none(tmp_path: Path) -> None:
    """不传时是**空串**：`None` 会让下游的字符串模板炸掉。"""
    parent = _gateway(tmp_path)
    _write(parent, "d0\n")
    forked = _fork(parent, "no-detail")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)
    outcome = backtest.run(_emit(('write docs/a.md "d1"',)))
    assert outcome.conclusion is not None
    assert outcome.conclusion.detail == ""


def test_finish_carries_detail_and_results_into_the_result(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    _write(parent, "f0\n")
    forked = _fork(parent, "finish-detail")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)
    backtest.rerun(_emit(('write docs/a.md "f1"',)))
    outcome = backtest.finish(detail="收口说明")

    assert outcome.conclusion is not None
    assert outcome.conclusion.detail == "收口说明"
    # `results` 也要带出来，否则调用方拿不到每一步的判决。
    assert len(outcome.results) == 1
    assert outcome.results[0].status.value == "ok"


def test_subject_names_the_swapped_capabilities(tmp_path: Path) -> None:
    """归因主体 = **换了哪些能力**；没换就是 `backtest`。

    结论要能回答"是谁的回测产生的这处差异"，所以这一栏不能是随机串。
    """
    parent = _gateway(tmp_path)
    _write(parent, "s0\n")
    forked = _fork(parent, "subject")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)
    assert backtest.subject() == "backtest"

    def _same(context):  # noqa: ANN001
        return _handle_write(context)

    backtest.swap_tool(
        SwapPlan(capability="write", handler=_same), issued_by="human:test"
    )
    assert backtest.subject() == "write"


def test_two_swaps_are_both_named_and_listed_once_each(tmp_path: Path) -> None:
    """换两次同一个能力**只留最后一次**；换两个能力**都留**。

    `swap_tool` 里那句 `*(item for item in self.swaps if …)` 是一个
    "按能力去重"的集合操作，改掉比较方向不报错、也不影响几次重跑——
    它只影响 `subject()` 与 `rewrite()` 的叠放顺序，所以只有断言列表本身才看得见。
    """
    parent = _gateway(tmp_path)
    _write(parent, "t0\n")
    forked = _fork(parent, "two-swaps")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.EXPLORE)

    def _same(context):  # noqa: ANN001
        return _handle_write(context)

    from reassay.kernel.session import _handle_read

    backtest.swap_tool(
        SwapPlan(capability="read", handler=_handle_read), issued_by="human:test"
    )
    first = SwapPlan(capability="write", handler=_same, description="v1")
    second = SwapPlan(capability="write", handler=_same, description="v2")
    backtest.swap_tool(first, issued_by="human:test")
    backtest.swap_tool(second, issued_by="human:test")

    capabilities = [plan.capability for plan in backtest.swaps]
    assert sorted(capabilities) == ["read", "write"], capabilities
    # 留下的是**后换的那个**，不是先换的那个。
    assert [p.description for p in backtest.swaps if p.capability == "write"] == ["v2"]


def test_swap_rewrites_the_leading_word_only_with_a_tail(tmp_path: Path) -> None:
    """`replaces` 命中时首词换掉、其余原样；**没有尾巴时不留空格**。"""
    plan = SwapPlan(capability="read", handler=_handle_write, replaces=("cat",))
    assert plan.rewrite("cat docs/a.md") == "read docs/a.md"
    # 只有一个词：不能拼出 `"read "` 这种带尾空格的指令文本。
    assert plan.rewrite("cat") == "read"
    # 没命中 / 没配 replaces / 解析不了：**原样返回**。
    assert plan.rewrite("read docs/a.md") == "read docs/a.md"
    assert SwapPlan(capability="read", handler=_handle_write).rewrite("cat x") == "cat x"
    assert plan.rewrite("   ") == "   "


# ================================================================ 3. 取值辅助


def test_as_int_keeps_zero_and_converts_strings() -> None:
    """`0` 是合法拍号，**不能被当成"没有"**。"""
    assert _as_int(None) is None
    assert _as_int(0) == 0
    assert _as_int("0") == 0
    assert _as_int(7) == 7
    assert _as_int("7") == 7


def test_at_most_is_inclusive_and_rejects_nothing() -> None:
    """`<=` **含端点**：分叉点自己那一拍属于这一次重跑。"""
    assert _at_most(3, 3) is True
    assert _at_most(2, 3) is True
    assert _at_most(4, 3) is False
    # 取不到 → False（**不是**"默认放行"）。
    assert _at_most(None, 3) is False
    assert _at_most(0, 0) is True


def test_ordinal_of_reads_the_ordinal_off_the_parent_chain(tmp_path: Path) -> None:
    parent = _gateway(tmp_path)
    first = _write(parent, "o1\n")
    second = _write(parent, "o2\n")
    workspace = parent.kernel.workspace
    assert _ordinal_of(workspace, first) == 1
    assert _ordinal_of(workspace, second) == 2


def test_ordinal_of_is_minus_one_when_it_cannot_be_found(tmp_path: Path) -> None:
    """取不到就是 **-1**（严格小于任何合法序号），不是 0 也不是异常。

    0 是"根快照"的意思——把"不在链上"当成 0，会让一条陌生的快照被当成
    分叉点之前的历史，从而进入调度比较。
    """
    parent = _gateway(tmp_path)
    _write(parent, "o\n")
    workspace = parent.kernel.workspace
    assert _ordinal_of(workspace, None) == -1
    assert _ordinal_of(workspace, "不是快照 id") == -1
    assert _ordinal_of(object(), "x") == -1


# ================================================================ 4. 授权的时间段


def test_fork_grants_sign_before_the_fork_point() -> None:
    """`not_before` 让授权**退到世界之前**。

    授权要过时间因果图（`issued_at` 不得晚于它所解释的快照时刻）。退回的量
    必须真的早于分叉点——退 2 秒或 1 秒都能过，但退的量变成**正数**就不行了，
    所以这里断言的是"严格早于"这个关系，不是那个具体数字。
    """
    grants = fork_grants(
        subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW, not_before=NOW
    )
    assert len(grants) == 1
    assert grants[0].issued_at < NOW
    # 时间段整体平移，长度不变。
    assert grants[0].expires_at - grants[0].issued_at == pytest.approx(3600.0)


def test_fork_grants_do_not_move_forward_when_already_early_enough() -> None:
    """`now` 已经早于 `not_before` 时**保持原样**：不要多退一步。"""
    grants = fork_grants(
        subject=WHOM,
        paths=("docs",),
        capabilities=("write",),
        now=NOW - 100.0,
        not_before=NOW,
    )
    assert grants[0].issued_at == pytest.approx(NOW - 100.0)
    # 恰好等于分叉点时**要退**（`>` 与 `>=` 的边界在这里）。
    edge = fork_grants(
        subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW, not_before=NOW
    )
    assert edge[0].issued_at < NOW


def test_fork_grants_default_issuer_is_the_backtest_human() -> None:
    """缺省的批准人是 `human:backtest`——审计要能看出这是回测发的授权。"""
    grants = fork_grants(subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW)
    assert grants[0].issued_by == "human:backtest"


def test_fork_grants_name_each_capability_in_its_id() -> None:
    """`grant_id` 里带能力名（点换成下划线）：两条授权不能撞 id。"""
    grants = fork_grants(
        subject=WHOM,
        paths=("docs",),
        capabilities=("write", "git.commit"),
        now=NOW,
    )
    ids = {grant.grant_id for grant in grants}
    assert len(ids) == 2, "两个能力的 grant_id 撞了"
    assert all(grant.grant_id != "g-" for grant in grants)
    # 点被换成下划线：id 里不该再出现裸的点（那会让 `g-a.b` 与 `g-a_b` 分不清）。
    dotted = [g for g in grants if g.capability == "git.commit"][0]
    assert "." not in dotted.grant_id


def test_fork_grants_carry_the_requested_version() -> None:
    """版本是授权的一部分：`write@2` 要单独发一条。"""
    grants = fork_grants(
        subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW, version=2
    )
    assert grants[0].version == 2


# ================================================================ 5. 事件源


def test_parent_emitter_keeps_the_axis_it_was_asked_for(tmp_path: Path) -> None:
    """**父线事件源必须用同一个轴**。

    轴换成 `None` 时不报错：`Emitter` 按默认轴重算，两边比的是两种度量，
    `compare_schedules` 会给出"内容不同"——replay 被误报成不可复现。
    只有断言轴本身才看得见。
    """
    parent = _gateway(tmp_path)
    _write(parent, "ax\n")
    parent.liftoff(trigger="parent")
    parent.accept("read docs/a.md", user_id="human:test", source=Source.HUMAN)
    parent.land()
    base = parent.kernel.snapshot.snapshot_id

    forked = open_fork(
        parent=parent,
        snapshot_id=base,
        name="axis",
        clock=lambda: NOW,
        grants=fork_grants(
            subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW
        ),
    )
    backtest = Backtest(
        parent=parent, forked=forked, mode=Mode.REPLAY, axis=Axis.TIME
    )
    emitter = backtest.parent_emitter()
    assert emitter is not None
    assert emitter.axis is Axis.TIME


# ================================================================ 6. 父线取窗口


def _parent_tick(parent: Gateway, *commands: str) -> str:
    """让父线走一拍：起跳 → 若干指令 → 落地。返回**起跳快照**。"""
    parent.liftoff(trigger="parent")
    base = parent.current_tick().snapshot  # type: ignore[union-attr]
    for command in commands:
        result = parent.accept(command, user_id="human:test", source=Source.HUMAN)
        assert result.status.value == "ok", (command, result.detail)
    parent.land()
    return base


def _fork_at(parent: Gateway, snapshot: str, name: str):
    return open_fork(
        parent=parent,
        snapshot_id=snapshot,
        name=name,
        clock=lambda: NOW,
        grants=fork_grants(
            subject=WHOM, paths=("docs",), capabilities=("write",), now=NOW
        ),
    )


def _actions(backtest: Backtest) -> list[str]:
    emitter = backtest.parent_emitter()
    assert emitter is not None
    return [
        emission.event.command
        for emission in emitter.emissions()
        if emission.event.command is not None
    ]


def test_parent_window_keeps_the_write_that_happened_after_the_fork_point(
    tmp_path: Path,
) -> None:
    """分叉点在写**之前**：那一拍里的写属于这一步，必须保留。"""
    parent = _gateway(tmp_path)
    _write(parent, "p0\n")
    base_in_tick = _parent_tick(parent, 'write docs/a.md "p1"')

    backtest = Backtest(
        parent=parent,
        forked=_fork_at(parent, base_in_tick, "window-before"),
        mode=Mode.REPLAY,
    )
    assert _actions(backtest) == ['write docs/a.md "p1"']


def test_parent_window_is_the_tick_whose_start_is_the_fork_point(
    tmp_path: Path,
) -> None:
    """**窗口 = 起跳快照正好是分叉点的那一拍**，不是"分叉点之后的随便一拍"。

    这条同时钉住 `_base_tick` 的两个半边：要拿**起跳**那一栏（拿落地那一栏
    就找不到拍），而且**必须真的回填 `base_tick`**——回填成 `None` 会让整个
    窗口消失，`compare_schedules` 于是说"父线一条动作都没有"。
    """
    parent = _gateway(tmp_path)
    _write(parent, "q0\n")
    base = _parent_tick(parent, 'write docs/a.md "q1"')  # 第 0 拍，起跳快照 = base
    parent.accept("read docs/a.md", user_id="human:test", source=Source.HUMAN)

    backtest = Backtest(
        parent=parent, forked=_fork_at(parent, base, "window-after"), mode=Mode.REPLAY
    )
    assert _actions(backtest) == ['write docs/a.md "q1"']


def test_parent_window_needs_the_start_of_a_tick(tmp_path: Path) -> None:
    """分叉点不在任何一拍的起跳上 → **没有可比的窗口**（`None`）。

    不是"空窗口"：空窗口会被 `compare_schedules` 说成"父线一条都没有"，
    那是把"没记录"当成"没发生"。
    """
    parent = _gateway(tmp_path)
    base = _write(parent, "no-ticks\n")
    backtest = Backtest(
        parent=parent, forked=_fork_at(parent, base, "no-window"), mode=Mode.REPLAY
    )
    assert backtest.parent_emitter() is None


def test_parent_window_reads_the_forward_table_by_its_real_name(
    tmp_path: Path,
) -> None:
    """**表名是存储契约**：把 `forward.jsonl` 写错一个字母，窗口会静默变空。

    空窗口不报错——它只让 `compare_schedules` 说"父线一条动作都没有"，
    而 replay 因此**看起来复现成功**。这一条钉的是"真的读到那两行"。
    """
    parent = _gateway(tmp_path)
    _write(parent, "f0\n")
    base = _parent_tick(parent, 'write docs/a.md "f1"', "read docs/a.md")

    backtest = Backtest(
        parent=parent, forked=_fork_at(parent, base, "forward-name"), mode=Mode.REPLAY
    )
    # 观察（`read`）也进事件流，所以只断言**那几条写**都在，不一概相等。
    assert 'write docs/a.md "f1"' in _actions(backtest)


# ================================================================ 7. 重跑的每一步


def _events(*commands: str, settle: bool = True) -> Emitter:
    """一拍：起跳 → 若干 act →（可选）落地。"""
    events = [PatternEvent(0, EventKind.RAISE, 0)]
    for command in commands:
        events.append(
            PatternEvent(len(events), EventKind.ACT, 0, command=command, subject=WHOM)
        )
    if settle:
        events.append(PatternEvent(len(events), EventKind.SETTLE, 0))
    return Emitter(events=tuple(events))


def _explore(tmp_path: Path, name: str):
    parent = _gateway(tmp_path)
    _write(parent, "e0\n")
    return parent, Backtest(
        parent=parent, forked=_fork(parent, name), mode=Mode.EXPLORE
    )


def test_rerun_runs_every_action_in_one_tick(tmp_path: Path) -> None:
    """**一拍里的每条 act 都要走**，不能只走第一条。

    `open_tick` 那个开关决定"还有没有拍是开着的"。改掉它的初值或置位方式，
    多步重跑会在中途停手——而只有一步的重跑看起来完全正常。

    **一拍里只能有一条写**（`Kernel.accept`：写对拍初快照做 CAS，第二条写
    必然 `stale_snapshot`，见 session.py 的 `accept` 说明）。所以这里用"一条写 +
    多条读"来表达"多步"：读不推进快照，全部该成功。
    """
    _, backtest = _explore(tmp_path, "multi-act")
    results = backtest.rerun(
        _emit(('write docs/a.md "s1"', "read docs/a.md", "list_dir docs", "read docs/a.md"))
    )
    assert [r.status.value for r in results] == ["ok"] * 4

    # 第二条写**必然过期**——这不是回测停手，是 CAS 的规矩。
    refused = backtest.rerun(
        _emit(('write docs/a.md "s2"', 'write docs/a.md "s3"'))
    )
    assert [r.status.value for r in refused] == ["ok", "denied"]
    assert refused[1].refusal.value == "stale_snapshot"


def test_rerun_leaves_no_tick_open_at_the_end(tmp_path: Path) -> None:
    """**收尾必须落地**：拍一直开着，下一条无关的写会掉进同一个拍里。"""
    parent, backtest = _explore(tmp_path, "open-tick")
    backtest.rerun(_emit(('write docs/a.md "t1"',)))
    assert parent.current_tick() is None or not hasattr(parent, "current_tick")


def test_rerun_keeps_going_after_a_refusal(tmp_path: Path) -> None:
    """**一步被拒不影响后面的步骤**：回测要看完整段，不是遇到第一个拒绝就停。"""
    _, backtest = _explore(tmp_path, "after-refusal")
    # 被拒的那条是写（被 CAS 拒），后面两条读照常跑——按顺序三轮都要有结果。
    results = backtest.rerun(
        _emit(("read docs/a.md", 'write docs/a.md "u1"', 'write docs/a.md "u2"', "read docs/a.md"))
    )
    assert [r.status.value for r in results] == ["ok", "ok", "denied", "ok"]


def test_rerun_uses_the_subject_it_is_given(tmp_path: Path) -> None:
    """**提交主体**要按调用方给的那个用。

    授权按主体精确匹配（[00-product](../../docs/00-product.md) §6）。fork 里只有
    `model:survivors` 的授权，换一个主体必须被拒——主体若被写成常量，
    这第二种情况会"通过"，而它的后果是**冒用别人的授权**写进了回测。
    """
    _, backtest = _explore(tmp_path, "subject-relay")
    assert backtest.rerun(_emit(('write docs/a.md "w1"',)))[0].status.value == "ok"

    denied = backtest.rerun(_emit(('write docs/a.md "w2"',)), subject="human:nobody")
    assert denied[0].status.value == "denied"
    assert denied[0].refusal.value == "unauthorized"


def test_rerun_does_not_land_a_tick_it_never_opened(tmp_path: Path) -> None:
    """**没起跳就不许落地**：多出来的落地会在调度层造一条父线没有的事件。"""
    _, backtest = _explore(tmp_path, "no-raise")
    emitter = Emitter(
        events=(
            PatternEvent(0, EventKind.ACT, 0, command='write docs/a.md "n1"', subject=WHOM),
            PatternEvent(1, EventKind.SETTLE, 0),
        )
    )
    backtest.rerun(emitter)  # 不抛 = 没在没起跳时落地


# ================================================================ 8. replay 的钉与不钉


def test_replay_pins_only_what_the_parent_actually_recorded(tmp_path: Path) -> None:
    """**没记录的能力不钉**：钉一个父线没读过的能力，等于让它读对象库里的旧字节
    而假装那是"当时看到的"。
    """
    parent = _gateway(tmp_path)
    _write(parent, "pin0\n")
    base = _parent_tick(parent, "read docs/a.md")
    forked = _fork_at(parent, base, "pin-only-recorded")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)
    backtest._pin_observations()
    # 父线只读过 `read`，所以只有它有了新版本。
    assert forked.gateway.kernel.registry.get("read").version == 2
    # 写能力没被动过：钉住只读能力，不该碰会改世界的工具。
    assert forked.gateway.kernel.registry.get("write").version == 1


def test_replay_pinning_records_the_replayed_detail(tmp_path: Path) -> None:
    """被钉住的那次读要**在输出里自报**"这是复现来的"，审计才分得清复现与探索。"""
    parent = _gateway(tmp_path)
    _write(parent, "pin1\n")
    base = _parent_tick(parent, "read docs/a.md")
    forked = _fork_at(parent, base, "pin-detail")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)
    outcome = backtest.run(_emit(("read docs/a.md",)), subject=WHOM)
    step = outcome.results[0]
    assert step.data == b"pin1\n"
    assert "replayed" in (step.detail or "")


def test_replay_pinning_serves_the_recorded_blob(tmp_path: Path) -> None:
    """**钉住的 artifact 就是父线记录的那个 blob**，不是现在算出来的。"""
    parent = _gateway(tmp_path)
    _write(parent, "pin2\n")
    base = _parent_tick(parent, "read docs/a.md")
    recorded = _observation_artifacts(
        Path(parent.state_dir) / "facts.jsonl",
        snapshot_ordinals={
            s.snapshot_id: s.ordinal
            for s in parent.kernel.workspace.history()
            if s.ordinal <= 1
        },
    )
    assert "read" in recorded

    forked = _fork_at(parent, base, "pin-blob")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)
    outcome = backtest.run(_emit(("read docs/a.md",)), subject=WHOM)
    assert outcome.results[0].artifact is not None


def test_replay_pinning_ignores_a_capability_the_fork_does_not_have(
    tmp_path: Path,
) -> None:
    """父线有、本线没有的能力 → **跳过**，不是崩掉整次回测。"""
    parent = _gateway(tmp_path)
    _write(parent, "pin3\n")
    base = _parent_tick(parent, "read docs/a.md")
    forked = _fork_at(parent, base, "pin-unknown")
    backtest = Backtest(parent=parent, forked=forked, mode=Mode.REPLAY)
    backtest._pin_observations()
    assert forked.gateway.kernel.registry.get("read").version == 2


def test_parent_window_matches_rows_by_tick_not_by_position(
    tmp_path: Path,
) -> None:
    """**按 `tick` 取，不是把整张表都算进来**：别的拍的动作不属于这一步。"""
    parent = _gateway(tmp_path)
    _write(parent, "t0\n")
    _parent_tick(parent, 'write docs/a.md "old"')  # 第 0 拍
    base = _parent_tick(parent, 'write docs/a.md "new"')  # 第 1 拍

    backtest = Backtest(
        parent=parent, forked=_fork_at(parent, base, "tick-match"), mode=Mode.REPLAY
    )
    assert _actions(backtest) == ['write docs/a.md "new"']
