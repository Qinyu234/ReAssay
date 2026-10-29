"""内核会话：请求 → 授权 → 执行 → 记账 → 独立核验。"""

from __future__ import annotations

import json

import pytest

from reassay.kernel import (
    ActionPending,
    ActionState,
    BudgetLedger,
    Capability,
    Evidence,
    EvidenceKind,
    Grant,
    HandlerResult,
    IndependenceViolation,
    Kernel,
    Quote,
    Refusal,
    Request,
    ResultStatus,
    Source,
    VersionedWorkspace,
)


def _kernel(
    *,
    budget: BudgetLedger | None = None,
    grant: bool = True,
    pinned: bool = False,
) -> tuple[Kernel, VersionedWorkspace]:
    workspace = VersionedWorkspace(paths=("docs/",))
    kernel = Kernel(workspace, budget=budget, clock=lambda: 100.0)
    if grant:
        kernel.issue_grant(
            Grant(
                grant_id="g1",
                subject="alice",
                capability="write",
                version=1,
                paths=("docs/",),
                issued_by="human:alice",
                issued_at=0.0,
                expires_at=1000.0,
                max_cost=1000,
                snapshot=workspace.current.snapshot_id if pinned else None,
            )
        )
    return kernel, workspace


def _write(kernel: Kernel, workspace: VersionedWorkspace, data: bytes = b"one"):
    current = workspace.version_of("docs/a.md")
    return kernel.write(
        subject="alice",
        target="docs/a.md",
        data=data,
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=current.blob if current is not None else None,
    )


def _priced_kernel(cost: int = 5) -> tuple[Kernel, VersionedWorkspace]:
    kernel, workspace = _kernel(budget=BudgetLedger(limit=10))
    kernel.register(
        Capability(name="model.call", version=1, mutates=False, priced=True),
        lambda context: HandlerResult(
            detail="called",
            data=b"ok",
            cost=cost,
        ),
    )
    return kernel, workspace


def test_read_missing_file_fails_and_records_failure() -> None:
    kernel, _ = _kernel()
    result = kernel.read(subject="alice", target="docs/missing.md")
    assert result.status is ResultStatus.FAILED
    assert "UnknownPath" in result.detail
    assert len(kernel.journal.all()) == 0
    assert len(kernel.facts.entries()) == 1


def test_write_without_grant_is_denied_before_action() -> None:
    kernel, workspace = _kernel(grant=False)
    before = workspace.current.snapshot_id
    result = _write(kernel, workspace)
    assert result.status is ResultStatus.DENIED
    assert result.refusal is Refusal.UNAUTHORIZED
    assert workspace.current.snapshot_id == before
    assert kernel.journal.all() == ()
    assert kernel.facts.entries()[-1].kind.value == "denial"


def test_granted_write_succeeds_and_records_execution_only() -> None:
    kernel, workspace = _kernel()
    result = _write(kernel, workspace)
    assert result.status is ResultStatus.OK
    assert result.artifact is not None
    assert workspace.read("docs/a.md").data == b"one"
    action = kernel.journal.get(result.action_id)
    assert action.state is ActionState.SUCCEEDED
    kinds = [fact.kind.value for fact in kernel.facts.entries()]
    assert "execution" in kinds
    assert "verification" not in kinds


def test_read_after_write_is_an_observation_not_an_action() -> None:
    kernel, workspace = _kernel()
    _write(kernel, workspace)
    result = kernel.read(subject="alice", target="docs/a.md")
    assert result.status is ResultStatus.OK
    assert result.data == b"one"
    assert result.action_id == ""
    assert len(kernel.journal.all()) == 1
    assert kernel.facts.entries()[-1].kind.value == "observation"


def test_read_at_historical_snapshot() -> None:
    kernel, workspace = _kernel()
    first = _write(kernel, workspace, b"one")
    second = _write(kernel, workspace, b"two")
    assert second.status is ResultStatus.OK
    old = kernel.read(
        subject="alice", target="docs/a.md", snapshot=first.snapshot
    )
    new = kernel.read(subject="alice", target="docs/a.md")
    assert old.data == b"one"
    assert new.data == b"two"


def test_stale_base_is_denied_without_side_effect() -> None:
    kernel, workspace = _kernel()
    first = _write(kernel, workspace, b"one")
    old_base = first.snapshot
    second = _write(kernel, workspace, b"two")
    assert second.status is ResultStatus.OK
    result = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"four",
        base_snapshot=old_base,
        expected_blob=None,
    )
    assert result.status is ResultStatus.DENIED
    assert result.refusal is Refusal.STALE_SNAPSHOT


def test_expected_blob_mismatch_returns_typed_feedback() -> None:
    kernel, workspace = _kernel()
    _write(kernel, workspace)
    result = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"two",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob="0" * 40,
    )
    assert result.status is ResultStatus.DENIED
    assert result.refusal is Refusal.SUPERSEDED
    assert result.feedback is not None
    assert result.feedback.retryable
    assert "Superseded" in result.detail
    action = kernel.journal.get(result.action_id)
    assert action.state is ActionState.FAILED
    assert workspace.read("docs/a.md").data == b"one"


def test_write_requires_a_named_snapshot() -> None:
    kernel, _ = _kernel()
    result = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="write",
            target="docs/a.md",
            arguments=(("data", "x"),),
            snapshot=None,
            expected_blob=None,
        )
    )
    assert result.status is ResultStatus.DENIED
    assert result.refusal is Refusal.MISSING_SNAPSHOT


def test_out_of_scope_is_denied() -> None:
    kernel, _ = _kernel()
    result = kernel.read(subject="alice", target="other/a.md")
    assert result.status is ResultStatus.DENIED
    assert result.refusal is Refusal.OUT_OF_SCOPE


def test_same_content_does_not_create_a_new_snapshot() -> None:
    kernel, workspace = _kernel()
    first = _write(kernel, workspace, b"same")
    second = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"same",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=first.artifact,
    )
    assert second.status is ResultStatus.OK
    assert second.snapshot == first.snapshot
    assert kernel.workspace.current.ordinal == 1


def test_idempotency_key_is_not_reused() -> None:
    kernel, workspace = _kernel()
    first = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
        idempotency_key="k1",
    )
    second = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"two",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=first.artifact,
        idempotency_key="k1",
    )
    assert first.status is ResultStatus.OK
    assert second.status is ResultStatus.DENIED
    assert second.refusal is Refusal.DUPLICATE_ACTION


def test_pinned_grant_expires_with_the_snapshot() -> None:
    kernel, workspace = _kernel(pinned=True)
    first = _write(kernel, workspace)
    assert first.status is ResultStatus.OK
    second = kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"two",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=first.artifact,
    )
    assert second.status is ResultStatus.DENIED
    assert second.refusal is Refusal.UNAUTHORIZED


def test_every_source_takes_the_same_path() -> None:
    results = []
    for source in Source:
        kernel, workspace = _kernel()
        result = kernel.write(
            subject="alice",
            target="docs/a.md",
            data=b"one",
            base_snapshot=workspace.current.snapshot_id,
            expected_blob=None,
            source=source,
        )
        results.append((source, result.status, result.artifact, result.detail))
    assert {item[1] for item in results} == {ResultStatus.OK}
    assert len({item[2] for item in results}) == 1
    assert len({item[3] for item in results}) == 1


def test_source_is_recorded_in_facts() -> None:
    kernel, workspace = _kernel()
    kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=workspace.current.snapshot_id,
        expected_blob=None,
        source=Source.MODEL,
    )
    execution = [
        json.loads(fact.payload)
        for fact in kernel.facts.entries()
        if fact.kind.value == "execution"
    ]
    assert execution[-1]["source"] == "model"


def test_verify_uses_independent_evidence_and_does_not_change_state() -> None:
    kernel, workspace = _kernel()
    result = _write(kernel, workspace)
    action = kernel.journal.get(result.action_id)
    evidence = Evidence(
        evidence_id="e1",
        action_id=result.action_id,
        kind=EvidenceKind.ARTIFACT_DIGEST,
        producer="checker",
        snapshot=action.after or "",
        observed_at=101.0,
        payload=action.artifact or "",
    )
    verification = kernel.verify(result.action_id, evidence)
    assert verification.structural_match
    assert verification.goal_verified is False
    assert kernel.journal.get(result.action_id).state is ActionState.SUCCEEDED
    assert kernel.facts.entries()[-1].kind.value == "verification"


def test_self_evidence_is_rejected() -> None:
    kernel, workspace = _kernel()
    result = _write(kernel, workspace)
    action = kernel.journal.get(result.action_id)
    evidence = Evidence(
        evidence_id="e1",
        action_id=result.action_id,
        kind=EvidenceKind.ARTIFACT_DIGEST,
        producer="alice",
        snapshot=action.after or "",
        observed_at=101.0,
        payload=action.artifact or "",
    )
    with pytest.raises(IndependenceViolation):
        kernel.verify(result.action_id, evidence)


def test_pending_action_cannot_be_verified() -> None:
    kernel, _ = _kernel()
    kernel.journal.begin(
        action_id="a1",
        capability="write",
        target="docs/a.md",
        actor="alice",
        trace_id="t" * 32,
        snapshot=kernel.snapshot.snapshot_id,
        now=1.0,
    )
    evidence = Evidence(
        evidence_id="e1",
        action_id="a1",
        kind=EvidenceKind.ARTIFACT_DIGEST,
        producer="checker",
        snapshot=kernel.snapshot.snapshot_id,
        observed_at=2.0,
        payload="f" * 40,
    )
    with pytest.raises(ActionPending):
        kernel.verify("a1", evidence)


def test_priced_call_without_quote_is_denied() -> None:
    kernel, _ = _priced_kernel()
    result = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="model.call",
            target="docs/a.md",
            quote=None,
        )
    )
    assert result.status is ResultStatus.DENIED
    assert result.refusal is Refusal.UNPRICED
    assert kernel.journal.all() == ()


def test_priced_call_over_budget_is_denied_before_action() -> None:
    kernel, _ = _priced_kernel()
    result = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="model.call",
            target="docs/a.md",
            quote=Quote("q1", 11),
        )
    )
    assert result.status is ResultStatus.DENIED
    assert result.refusal is Refusal.BUDGET_EXCEEDED
    assert kernel.journal.all() == ()


def test_priced_call_is_reserved_and_settled() -> None:
    kernel, _ = _priced_kernel(cost=5)
    result = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="model.call",
            target="docs/a.md",
            quote=Quote("q1", 5),
        )
    )
    assert result.status is ResultStatus.OK
    assert kernel.budget is not None
    assert kernel.budget.spent == 5
    assert kernel.budget.remaining == 5


def test_quote_violation_is_explicit_after_execution() -> None:
    kernel, _ = _priced_kernel(cost=7)
    result = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="model.call",
            target="docs/a.md",
            quote=Quote("q1", 5),
        )
    )
    assert result.status is ResultStatus.FAILED
    assert "报价违约" in result.detail
    assert kernel.budget is not None
    assert kernel.budget.spent == 7
    assert kernel.journal.get(result.action_id).state is ActionState.SUCCEEDED


def test_fact_chain_survives_a_full_session() -> None:
    kernel, workspace = _kernel()
    _write(kernel, workspace)
    kernel.read(subject="alice", target="docs/a.md")
    kernel.facts.verify()


def test_generic_handler_failure_is_recorded_and_budget_released() -> None:
    kernel, workspace = _kernel(budget=BudgetLedger(limit=10))

    def boom(context: object) -> HandlerResult:
        del context
        raise RuntimeError("processor exploded")

    kernel.register(
        Capability(name="model.call", version=1, mutates=False, priced=True),
        boom,
    )
    result = kernel.submit(
        Request(
            source=Source.MODEL,
            subject="alice",
            capability="model.call",
            target="docs/a.md",
            quote=Quote("q1", 5),
        )
    )
    assert result.status is ResultStatus.FAILED
    assert "RuntimeError" in result.detail
    assert kernel.journal.get(result.action_id).state is ActionState.FAILED
    assert kernel.budget is not None
    assert kernel.budget.spent == 0
    assert kernel.budget.remaining == 10


def test_registering_without_inverse_is_rejected() -> None:
    kernel, _ = _kernel()
    from reassay.kernel import InvalidGrant

    with pytest.raises(InvalidGrant):
        kernel.register(
            Capability(
                name="copy", version=1, mutates=True, inverse="no.such"
            ),
            lambda context: HandlerResult(detail="copy"),
        )
    with pytest.raises(InvalidGrant):
        kernel.register(
            Capability(name="copy", version=1, mutates=True, inverse="read"),
            lambda context: HandlerResult(detail="copy"),
        )


def test_handlers_are_version_specific() -> None:
    kernel, workspace = _kernel()
    kernel.register(
        Capability(name="write", version=2, mutates=True, inverse="write"),
        lambda context: _write_v2(context),
    )
    kernel.issue_grant(
        Grant(
            grant_id="g2",
            subject="alice",
            capability="write",
            version=2,
            paths=("docs/",),
            issued_by="human:alice",
            issued_at=0.0,
            expires_at=1000.0,
        )
    )
    first = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="write",
            target="docs/a.md",
            arguments=(("data", "one"),),
            version=1,
            snapshot=workspace.current.snapshot_id,
            expected_blob=None,
        )
    )
    second = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="write",
            target="docs/a.md",
            arguments=(("data", "two"),),
            version=2,
            snapshot=workspace.current.snapshot_id,
            expected_blob=first.artifact,
        )
    )
    assert first.status is ResultStatus.OK
    assert second.status is ResultStatus.OK
    assert workspace.read("docs/a.md").data == b"v2:two"


def _write_v2(context: object) -> HandlerResult:
    from reassay.kernel import HandlerContext

    assert isinstance(context, HandlerContext)
    workspace = context.workspace
    result = workspace.write(
        "docs/a.md",
        ("v2:" + context.argument("data")).encode("utf-8"),
        base_snapshot=context.base_snapshot,
        expected_blob=context.request.expected_blob,
    )
    return HandlerResult(detail="v2 write", artifact=result.blob)
