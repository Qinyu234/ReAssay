"""证据：独立、可核对；结构核验不等于目标达成。"""

from __future__ import annotations

import pytest

from reassay.judgment import EvidenceRuleMissing
from reassay.kernel.evidence import (
    ArtifactVerifier,
    Evidence,
    EvidenceKind,
    IndependenceViolation,
    SemanticVerifier,
    VerificationStatus,
)
from reassay.kernel.objects import MemoryObjectStore


def _setup() -> tuple[MemoryObjectStore, str]:
    store = MemoryObjectStore()
    blob = store.put(b"artifact")
    return store, blob.blob_id


def _evidence(**overrides: object) -> Evidence:
    values: dict[str, object] = {
        "evidence_id": "e1",
        "action_id": "a1",
        "kind": EvidenceKind.ARTIFACT_DIGEST,
        "producer": "checker",
        "snapshot": "s2",
        "observed_at": 2.0,
        "payload": "blob",
    }
    values.update(overrides)
    return Evidence(**values)  # type: ignore[arg-type]


def test_matching_artifact_is_structural_match() -> None:
    store, blob = _setup()
    verification = ArtifactVerifier(store).verify(
        _evidence(payload=blob),
        actor="alice",
        expected_blob=blob,
        snapshot="s2",
    )
    assert verification.status is VerificationStatus.STRUCTURAL_MATCH
    assert verification.structural_match
    assert verification.goal_verified is False


def test_self_evidence_is_rejected() -> None:
    store, blob = _setup()
    with pytest.raises(IndependenceViolation):
        ArtifactVerifier(store).verify(
            _evidence(payload=blob, producer="alice"),
            actor="alice",
            expected_blob=blob,
            snapshot="s2",
        )


def test_unknown_artifact_does_not_match() -> None:
    store, _ = _setup()
    verification = ArtifactVerifier(store).verify(
        _evidence(payload="f" * 40),
        actor="alice",
        expected_blob="f" * 40,
        snapshot="s2",
    )
    assert verification.status is VerificationStatus.STRUCTURAL_MISMATCH


def test_wrong_artifact_does_not_match() -> None:
    store, blob = _setup()
    other = store.put(b"other")
    verification = ArtifactVerifier(store).verify(
        _evidence(payload=blob),
        actor="alice",
        expected_blob=other.blob_id,
        snapshot="s2",
    )
    assert verification.status is VerificationStatus.STRUCTURAL_MISMATCH


def test_non_artifact_evidence_is_not_semantically_judged() -> None:
    store, _ = _setup()
    verification = ArtifactVerifier(store).verify(
        _evidence(kind=EvidenceKind.HUMAN_REVIEW),
        actor="alice",
        expected_blob=None,
        snapshot="s2",
    )
    assert verification.status is VerificationStatus.SEMANTIC_UNRESOLVED
    assert verification.goal_verified is False


def test_snapshot_mismatch_does_not_match() -> None:
    store, blob = _setup()
    verification = ArtifactVerifier(store).verify(
        _evidence(payload=blob, snapshot="other"),
        actor="alice",
        expected_blob=blob,
        snapshot="s2",
    )
    assert verification.status is VerificationStatus.STRUCTURAL_MISMATCH


def test_semantic_verifier_refuses_to_judge() -> None:
    with pytest.raises(EvidenceRuleMissing):
        SemanticVerifier().verify(
            _evidence(), actor="alice", expected_blob=None, snapshot=None
        )


def test_evidence_requires_all_fields() -> None:
    with pytest.raises(ValueError):
        _evidence(producer="")
    with pytest.raises(ValueError):
        _evidence(snapshot="")
