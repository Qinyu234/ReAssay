"""回滚：**逆序重放 reverse 表**，并且走同一个入口（授权照判）。

判据来自用户 2026-11-03：

> 「是记录 forward 和 reverse 两张表。」
> 「inverse 不允许缺失……因此 inverse 的任何缺失都是错误而非特性。」

所以这里验四件事：

1. **计划是逆序的、只读的**：`GET /v1/rollback/plan` 不动世界；
2. **执行真的把世界改回去**：撤到某条动作为止，正文回到那一步之后的样子；
3. **回滚自己也是动作**：逆指令被提交时会进两张表，所以"撤回撤销"天然可用；
4. **没授权就撤不回去**：停在被拒的那一步，剩下的明确写 `skipped`，不假装继续。
"""

from __future__ import annotations

import json
from pathlib import Path

from reassay.kernel.api import Api
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.rollback import DEFAULT_ROLLBACK_SUBJECT
from reassay.kernel.session import ResultStatus


def _grant(gateway: Gateway, capability: str, subject: str = "human:web") -> None:
    gateway.kernel.issue_grant(
        Grant(
            grant_id=f"g-{subject}-{capability}",
            subject=subject,
            capability=capability,
            version=1,
            paths=("docs/",),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=9_999_999_999.0,
        )
    )


def _open(tmp_path: Path, *, capabilities: tuple[str, ...] = ("write", "delete_path")) -> Gateway:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    for capability in capabilities:
        _grant(gateway, capability)
        _grant(gateway, capability, subject=DEFAULT_ROLLBACK_SUBJECT)
    return gateway


def _text(gateway: Gateway, path: str = "docs/a.md") -> str:
    return gateway.read_text(gateway.kernel.snapshot.snapshot_id, path)


def test_plan_is_newest_first_and_changes_nothing(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    gateway.accept('write docs/a.md "one"', user_id="human:web")
    second = gateway.accept('write docs/a.md "two"', user_id="human:web")
    assert second.status is ResultStatus.OK
    before = gateway.kernel.snapshot.snapshot_id

    plan = gateway.rollback_plan()
    assert [step.action_id for step in plan] == [
        row.action_id for row in reversed(gateway.commands.reverses())
    ]
    # 只读：计划不产生快照、不改正文。
    assert gateway.kernel.snapshot.snapshot_id == before
    assert _text(gateway) == "two"


def test_rollback_undoes_everything_by_default(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    gateway.accept('write docs/a.md "one"', user_id="human:web")
    gateway.accept('write docs/a.md "two"', user_id="human:web")
    assert _text(gateway) == "two"

    report = gateway.rollback()
    assert report.complete
    assert [step.status for step in report.steps] == ["ok", "ok"]
    # 第一条写原本是"创建"，它的逆是 delete_path：所以最后这个文件看不见了。
    visible = {
        version.path
        for _, version in gateway.kernel.workspace.snapshot(
            gateway.kernel.snapshot.snapshot_id
        ).visible_versions()
    }
    assert "docs/a.md" not in visible


def test_rollback_up_to_stops_including_that_action(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    first = gateway.accept('write docs/a.md "one"', user_id="human:web")
    second = gateway.accept('write docs/a.md "two"', user_id="human:web")
    gateway.accept('write docs/a.md "three"', user_id="human:web")
    assert _text(gateway) == "three"

    # 撤到第二条（含）为止：只回滚第三、第二条，第一条的成果留着。
    report = gateway.rollback(up_to=second.action_id)
    assert report.complete
    assert [step.action_id for step in report.steps] == [
        gateway.commands.reverses()[2].action_id,
        second.action_id,
    ]
    assert _text(gateway) == "one"
    assert first.action_id in {row.action_id for row in gateway.commands.reverses()}


def test_dry_run_executes_nothing(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    gateway.accept('write docs/a.md "one"', user_id="human:web")
    rows = len(gateway.commands)

    report = gateway.rollback(dry_run=True)
    assert report.dry_run
    assert [step.status for step in report.steps] == ["planned"]
    assert _text(gateway) == "one"
    assert len(gateway.commands) == rows


def test_rollback_itself_is_recorded_so_it_can_be_undone(tmp_path: Path) -> None:
    """逆指令是普通指令：它自己也有逆元（= 重做）。

    这就是"不需要另一套机制"的地方——撤回撤销 = 再做一次回滚。
    """
    gateway = _open(tmp_path)
    gateway.accept('write docs/a.md "one"', user_id="human:web")
    second = gateway.accept('write docs/a.md "two"', user_id="human:web")
    assert len(gateway.commands) == 2

    report = gateway.rollback(up_to=second.action_id)
    assert report.complete
    assert _text(gateway) == "one"
    # 那条逆指令自己也进了两张表（它是一条普通动作）。
    assert len(gateway.commands) == 3
    undo_action = report.steps[0].undo_action_id
    row = gateway.commands.reverse_of(undo_action)
    assert row is not None and row.command

    # 撤回撤销 = 再回滚一条（刚才那条逆指令）→ 回到 "two"。
    again = gateway.rollback(up_to=undo_action)
    assert again.complete
    assert _text(gateway) == "two"


def test_a_denied_step_stops_the_rollback(tmp_path: Path) -> None:
    """**回滚没有特权**：没有 `delete_path` 的授权就撤不回去，停在那一格。"""
    gateway = _open(tmp_path, capabilities=("write",))
    gateway.accept('write docs/a.md "one"', user_id="human:web")
    report = gateway.rollback()
    assert not report.complete
    assert report.steps[0].status == "denied"
    assert report.blocked_at is not None
    assert _text(gateway) == "one"


def test_api_plan_and_run(tmp_path: Path) -> None:
    gateway = _open(tmp_path)
    gateway.accept('write docs/a.md "one"', user_id="human:web")
    gateway.accept('write docs/a.md "two"', user_id="human:web")
    api = Api(gateway, state_dir=tmp_path)

    plan = api.dispatch("GET", "/v1/rollback/plan", b"", subject="human:web")
    assert plan.status == 200
    body = json.loads(plan.body)
    assert body["count"] == 2
    assert body["steps"][0]["command"].startswith("write docs/a.md")

    dry = api.dispatch(
        "POST",
        "/v1/rollback",
        json.dumps({"dry_run": True}).encode("utf-8"),
        subject="human:web",
    )
    assert dry.status == 200
    assert json.loads(dry.body)["dry_run"] is True

    run = api.dispatch(
        "POST",
        "/v1/rollback",
        b"",
        subject=DEFAULT_ROLLBACK_SUBJECT,
    )
    assert run.status == 200
    report = json.loads(run.body)
    assert report["complete"] is True
    assert [step["status"] for step in report["steps"]] == ["ok", "ok"]


def test_api_unknown_action_is_404(tmp_path: Path) -> None:
    import pytest

    from reassay.kernel.api import ApiError

    gateway = _open(tmp_path)
    api = Api(gateway, state_dir=tmp_path)
    with pytest.raises(ApiError) as caught:
        api.dispatch("GET", "/v1/rollback/plan?up_to=nope", b"", subject="human:web")
    assert caught.value.status == 404
