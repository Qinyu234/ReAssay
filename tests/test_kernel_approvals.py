"""待批准队列：**请求先落盘，人再回答，批准只对那一条指令有效一次。**

依据 `docs/research/evidence/p0-1-approval-queue.md`（Kubernetes CSR / polkit /
GitHub Environments / GCP Access Approval / Temporal 五处一手实现）：请求是持久对象、
决定不可撤销且互斥、过期在读取时判定、决定必须绑定指令摘要、默认禁止自我批准。

这里验四层：

1. **事件与投影**：三个事件（requested / decided / consumed）算出状态，过期不落盘；
2. **决定规则**：互斥、不可改判、不能自我批准、已过期不能批；
3. **与内核的接缝**：未授权 → 开单并回 `approval_id`；同一指令不重复开单；
4. **消费**：`resume` 用审批里的原文执行、成功才消费、第二次拒绝、摘要不符拒绝。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.approvals import (
    ApprovalError,
    ApprovalLog,
    ApprovalNotFound,
    ApprovalState,
    DEFAULT_APPROVAL_TTL,
    command_digest,
)
from reassay.kernel.interface import Gateway


def _log(tmp_path: Path) -> ApprovalLog:
    return ApprovalLog(tmp_path / "approvals.jsonl")


def _request(log: ApprovalLog, *, now: float = 1000.0, command: str = 'write docs/a.md "x"'):
    return log.request(
        command=command,
        capability="write",
        target="docs/a.md",
        subject="model:planner",
        action_id="act-1",
        reason="没有授权",
        now=now,
    )


# ---------------------------------------------------------------- 事件与投影


def test_request_is_pending_and_carries_the_command_digest(tmp_path: Path) -> None:
    log = _log(tmp_path)
    approval = _request(log)

    assert approval.state_at(1000.0) is ApprovalState.PENDING
    assert approval.digest == command_digest('write docs/a.md "x"')
    row = json.loads((tmp_path / "approvals.jsonl").read_text(encoding="utf-8"))
    assert row["kind"] == "requested"
    assert row["command"] == 'write docs/a.md "x"'


def test_decisions_project_to_states(tmp_path: Path) -> None:
    log = _log(tmp_path)
    approved = _request(log)
    log.decide(approved.approval_id, decision="approved", by="human:web", now=1001.0)
    assert log.get(approved.approval_id).state_at(1002.0) is ApprovalState.APPROVED

    denied = _request(log, command='write docs/b.md "y"')
    log.decide(denied.approval_id, decision="denied", by="human:web", now=1001.0)
    assert log.get(denied.approval_id).state_at(1002.0) is ApprovalState.DENIED


def test_approval_is_mutually_exclusive_and_cannot_be_redecided(
    tmp_path: Path,
) -> None:
    log = _log(tmp_path)
    approval = _request(log)
    log.decide(approval.approval_id, decision="approved", by="human:web", now=1001.0)

    with pytest.raises(ApprovalError):
        log.decide(approval.approval_id, decision="denied", by="human:web", now=1002.0)


def test_approved_can_only_be_revoked_not_changed(tmp_path: Path) -> None:
    log = _log(tmp_path)
    approval = _request(log)
    log.decide(approval.approval_id, decision="approved", by="human:web", now=1001.0)

    revoked = log.decide(
        approval.approval_id, decision="revoked", by="human:web", now=1002.0
    )

    assert revoked.state_at(1003.0) is ApprovalState.REVOKED


def test_pending_can_be_cancelled_but_not_revoked(tmp_path: Path) -> None:
    log = _log(tmp_path)
    approval = _request(log)

    with pytest.raises(ApprovalError):
        log.decide(approval.approval_id, decision="revoked", by="human:web", now=1001.0)

    cancelled = log.decide(
        approval.approval_id, decision="cancelled", by="human:web", now=1001.0
    )
    assert cancelled.state_at(1002.0) is ApprovalState.CANCELLED


def test_expiry_is_computed_not_stored(tmp_path: Path) -> None:
    log = _log(tmp_path)
    approval = _request(log)
    late = 1000.0 + DEFAULT_APPROVAL_TTL + 1

    assert approval.state_at(late) is ApprovalState.EXPIRED
    assert log.get(approval.approval_id).state_at(late) is ApprovalState.EXPIRED

    with pytest.raises(ApprovalError):
        log.decide(approval.approval_id, decision="approved", by="human:web", now=late)

    # 过期不落盘：文件里只有一条 requested。
    lines = (tmp_path / "approvals.jsonl").read_text(encoding="utf-8").splitlines()
    assert len(lines) == 1


def test_nobody_approves_their_own_request(tmp_path: Path) -> None:
    log = _log(tmp_path)
    approval = _request(log)

    with pytest.raises(ApprovalError):
        log.decide(
            approval.approval_id,
            decision="approved",
            by="model:planner",
            now=1001.0,
        )


def test_the_same_request_is_not_enqueued_twice(tmp_path: Path) -> None:
    log = _log(tmp_path)
    first = _request(log)

    assert log.pending_for(
        subject="model:planner", digest=first.digest, now=1000.0
    ) is not None
    assert log.pending_for(
        subject="human:web", digest=first.digest, now=1000.0
    ) is None
    assert len(log.rows()) == 1


def test_reload_keeps_decisions_and_consumption(tmp_path: Path) -> None:
    log = _log(tmp_path)
    approval = _request(log)
    log.decide(approval.approval_id, decision="approved", by="human:web", now=1001.0)
    log.consume(approval.approval_id, now=1002.0, result="ok")

    again = _log(tmp_path)

    row = again.get(approval.approval_id)
    assert row.state_at(1003.0) is ApprovalState.CONSUMED
    assert row.decided_by == "human:web"
    assert row.consume_result == "ok"


def test_unknown_approval_is_not_found(tmp_path: Path) -> None:
    with pytest.raises(ApprovalNotFound):
        _log(tmp_path).get("ap_nope")


def test_a_broken_file_is_refused(tmp_path: Path) -> None:
    path = tmp_path / "approvals.jsonl"
    path.write_text('{"kind": "decided", "approval_id": "ap_x"}\n', encoding="utf-8")

    with pytest.raises(ApprovalError):
        ApprovalLog(path)


# ---------------------------------------------------------------- 与内核的接缝


def _gateway(tmp_path: Path, *, now: float = 1000.0) -> Gateway:
    return Gateway.open(
        state_dir=tmp_path, paths=("docs/",), clock=lambda: now
    )


def test_an_unauthorised_write_opens_a_request_and_reports_it(
    tmp_path: Path,
) -> None:
    gateway = _gateway(tmp_path)

    result = gateway.accept('write docs/a.md "x"', user_id="model:planner")

    assert result.status.value == "denied"
    assert result.refusal.value == "unauthorized"
    assert result.approval_id is not None
    assert result.approval_id.startswith("ap_")

    rows = gateway.approvals
    assert rows is not None
    assert [row.approval_id for row in rows] == [result.approval_id]
    assert rows[0].subject == "model:planner"
    assert rows[0].state_at(1000.0) is ApprovalState.PENDING


def test_a_retry_does_not_open_a_second_request(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)

    first = gateway.accept('write docs/a.md "x"', user_id="model:planner")
    second = gateway.accept('write docs/a.md "x"', user_id="model:planner")

    assert first.approval_id == second.approval_id
    rows = gateway.approvals
    assert rows is not None
    assert len(rows) == 1


def test_approve_then_resume_writes_and_consumes_once(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    denied = gateway.accept('write docs/a.md "x"', user_id="model:planner")
    approval_id = denied.approval_id
    assert approval_id is not None

    gateway.decide_approval(approval_id, decision="approved", by="human:web")
    result = gateway.resume_approval(approval_id)

    assert result.status.value == "ok"
    assert result.approval_id == approval_id
    assert gateway.read_text(gateway.view().current, "docs/a.md") == "x"

    row = gateway.approval(approval_id)
    assert row.state_at(1000.0) is ApprovalState.CONSUMED

    with pytest.raises(ValueError):
        gateway.resume_approval(approval_id)


def test_denied_request_cannot_be_resumed(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)
    approval_id = gateway.accept(
        'write docs/a.md "x"', user_id="model:planner"
    ).approval_id
    assert approval_id is not None
    gateway.decide_approval(approval_id, decision="denied", by="human:web")

    with pytest.raises(ValueError):
        gateway.resume_approval(approval_id)


def test_a_permit_only_covers_the_command_it_was_approved_for(
    tmp_path: Path,
) -> None:
    """**批了 A 不能拿来跑 B**，哪怕同能力、同路径。"""
    from reassay.kernel.session import Request, Source

    gateway = _gateway(tmp_path)
    approval_id = gateway.accept(
        'write docs/a.md "one"', user_id="model:planner"
    ).approval_id
    assert approval_id is not None
    gateway.decide_approval(approval_id, decision="approved", by="human:web")
    permit = gateway.approval(approval_id)
    base = gateway.view().current

    kernel = gateway.kernel
    result = kernel.submit(
        Request(
            source=Source.MODEL,
            subject="model:planner",
            capability="write",
            target="docs/a.md",
            arguments=(("data", "two"),),
            snapshot=base,
            expected_blob=None,
            command="write docs/a.md \"two\"",
        ),
        permit=permit,
    )

    assert result.status.value == "denied"
    assert result.approval_id == approval_id
    assert gateway.view().current == base  # 世界没变


def test_the_resumed_run_records_the_approval_in_the_authorization_fact(
    tmp_path: Path,
) -> None:
    gateway = _gateway(tmp_path)
    approval_id = gateway.accept(
        'write docs/a.md "x"', user_id="model:planner"
    ).approval_id
    assert approval_id is not None
    gateway.decide_approval(approval_id, decision="approved", by="human:web")
    gateway.resume_approval(approval_id)

    facts = [
        fact
        for fact in gateway.view().facts
        if fact.kind == "authorization" and approval_id in fact.payload
    ]
    assert facts
    payload = json.loads(facts[-1].payload)
    assert payload["approval_id"] == approval_id
    assert payload["grant_id"] is None
