"""证据 bundle：装配、摘要、签名 seam；不冒充 sigstore 验证。"""

from __future__ import annotations

import hashlib
import json

import pytest

from reassay.kernel import (
    BundleVerificationUnavailable,
    Envelope,
    EvidenceBundle,
    FactKind,
    FactLog,
    Provenance,
    Signature,
    Statement,
    Subject,
)


def _facts() -> FactLog:
    statement = Statement(
        subject=(Subject(name="docs/a.md", digest=(("sha1", "a" * 40),)),),
        predicate=Provenance(resolved_dependencies=()),
    )
    envelope = statement.envelope()
    log = FactLog()
    log.append(
        kind=FactKind.VERIFICATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload="{}",
        at=1.0,
        evidence=envelope.to_json_text(),
    )
    return log


def _sign(data: bytes) -> bytes:
    return hashlib.sha256(data).digest()


def _verify(data: bytes, signature: Signature) -> bool:
    return signature.sig == _sign(data)


def test_bundle_from_facts_and_round_trip() -> None:
    bundle = EvidenceBundle.from_facts(_facts(), name="batch-1", created_at=10.0)
    assert bundle.digest == bundle.digest
    restored = EvidenceBundle.from_json(json.loads(bundle.to_json_text()))
    assert restored == bundle
    restored.verify()


def test_bundle_requires_evidence() -> None:
    log = FactLog()
    log.append(
        kind=FactKind.OBSERVATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload="{}",
        at=1.0,
    )
    with pytest.raises(Exception):
        EvidenceBundle.from_facts(log, name="empty", created_at=1.0)


def test_signed_bundle_requires_verifier() -> None:
    bundle = EvidenceBundle.from_facts(_facts(), name="b", created_at=1.0)
    signed = bundle.sign(_sign, keyid="local")
    with pytest.raises(BundleVerificationUnavailable):
        signed.verify()
    signed.verify(_verify)


def test_bundle_detects_tampering() -> None:
    bundle = EvidenceBundle.from_facts(_facts(), name="b", created_at=1.0)
    row = bundle.to_json()
    row["created_at"] = 2.0
    with pytest.raises(Exception):
        EvidenceBundle.from_json(row)


def test_bundle_tampered_envelope_fails_statement_parse() -> None:
    bundle = EvidenceBundle.from_facts(_facts(), name="b", created_at=1.0)
    row = bundle.to_json()
    envelopes = row["envelopes"]
    assert isinstance(envelopes, list)
    first = envelopes[0]
    assert isinstance(first, dict)
    first["payload"] = "eA=="
    with pytest.raises(Exception):
        EvidenceBundle.from_json(row).verify()
