"""竞争默认反馈：typed refusal + 重试所需的观察；不默认升级给人类。"""

from __future__ import annotations

from reassay.kernel import (
    ConflictFeedback,
    FactKind,
    FeedbackKind,
    Grant,
    Kernel,
    Refusal,
    ResultStatus,
    Source,
    VersionedWorkspace,
)


def _kernel() -> Kernel:
    workspace = VersionedWorkspace(paths=("docs/",))
    kernel = Kernel(workspace, clock=lambda: 100.0)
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
        )
    )
    return kernel


def _write(kernel: Kernel, *, base: str, expected: str | None, data: bytes = b"x"):
    return kernel.write(
        subject="alice",
        target="docs/a.md",
        data=data,
        base_snapshot=base,
        expected_blob=expected,
        source=Source.MODEL,
    )


def test_stale_base_returns_retryable_feedback() -> None:
    kernel = _kernel()
    first = _write(
        kernel,
        base=kernel.snapshot.snapshot_id,
        expected=None,
        data=b"one",
    )
    assert first.status is ResultStatus.OK

    stale = _write(
        kernel,
        base=kernel.snapshot.parent or "",
        expected=None,
        data=b"two",
    )
    assert stale.status is ResultStatus.DENIED
    assert stale.refusal is Refusal.STALE_SNAPSHOT
    assert stale.feedback is not None
    feedback: ConflictFeedback = stale.feedback
    assert feedback.kind is FeedbackKind.STALE_SNAPSHOT
    assert feedback.current_snapshot == kernel.snapshot.snapshot_id
    assert feedback.retryable
    assert feedback.path == "docs/a.md"


def test_superseded_returns_expected_and_actual() -> None:
    kernel = _kernel()
    _write(kernel, base=kernel.snapshot.snapshot_id, expected=None, data=b"one")
    current = kernel.snapshot.snapshot_id
    actual = kernel.snapshot.version_of("docs/a.md")
    assert actual is not None

    superseded = _write(
        kernel,
        base=current,
        expected=None,
        data=b"two",
    )
    assert superseded.status is ResultStatus.DENIED
    assert superseded.refusal is Refusal.SUPERSEDED
    assert superseded.feedback is not None
    assert superseded.feedback.kind is FeedbackKind.SUPERSEDED
    assert superseded.feedback.expected_blob is None
    assert superseded.feedback.actual_blob == actual.blob
    assert superseded.feedback.retryable


def test_feedback_can_be_used_to_retry() -> None:
    kernel = _kernel()
    first = _write(kernel, base=kernel.snapshot.snapshot_id, expected=None, data=b"one")
    assert first.status is ResultStatus.OK
    conflict = _write(kernel, base=kernel.snapshot.snapshot_id, expected=None, data=b"two")
    assert conflict.feedback is not None

    retry = _write(
        kernel,
        base=conflict.feedback.current_snapshot,
        expected=conflict.feedback.actual_blob,
        data=b"two",
    )
    assert retry.status is ResultStatus.OK
    assert retry.data is None
    assert kernel.read(subject="alice", target="docs/a.md").data == b"two"


def test_feedback_is_in_the_denial_fact_payload() -> None:
    kernel = _kernel()
    _write(kernel, base=kernel.snapshot.snapshot_id, expected=None, data=b"one")
    _write(kernel, base=kernel.snapshot.snapshot_id, expected="wrong", data=b"two")
    failure = kernel.facts.by_kind(FactKind.FAILURE)[-1]
    assert "feedback" in failure.payload
    assert "superseded" in failure.payload
