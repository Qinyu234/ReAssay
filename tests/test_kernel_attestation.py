"""证据格式：DSSE 信封 + in-toto Statement + SLSA 字段语义。"""

from __future__ import annotations

import json

import pytest

from reassay.kernel import (
    AttestationError,
    Envelope,
    FactKind,
    FactLog,
    Provenance,
    ResourceDescriptor,
    Signature,
    Statement,
    Subject,
    pae,
)


def test_pae_matches_dsse_v1_shape() -> None:
    encoded = pae("application/vnd.in-toto+json", b"hello")
    assert encoded == (
        b"DSSEv1 28 application/vnd.in-toto+json 5 hello"
    )


def test_pae_counts_utf8_bytes_not_characters() -> None:
    encoded = pae("类型", "内容".encode("utf-8"))
    assert encoded.startswith(b"DSSEv1 6 ")
    assert b" 6 " in encoded


def test_envelope_round_trip_preserves_payload_bytes() -> None:
    statement = Statement(
        subject=(Subject(name="docs/a.md", digest=(("sha1", "a" * 40),)),),
        predicate=Provenance(
            external_parameters={"policy": "p1"},
            resolved_dependencies=(
                ResourceDescriptor(name="model:test", digest=(("sha256", "b" * 64),)),
            ),
            builder_id="reassay.local",
        ),
    )
    envelope = statement.envelope((Signature(keyid="k1", sig=b"sig"),))
    restored = Envelope.from_json(json.loads(envelope.to_json_text()))
    assert restored == envelope
    assert restored.statement() == statement
    assert restored.pae == envelope.pae


def test_envelope_rejects_bad_base64() -> None:
    with pytest.raises(AttestationError):
        Envelope.from_json(
            {"payloadType": "x", "payload": "!!!", "signatures": []}
        )


def test_statement_requires_subject() -> None:
    with pytest.raises(AttestationError):
        Statement(subject=())


def test_fact_evidence_is_part_of_the_hash_chain() -> None:
    log = FactLog()
    without = log.append(
        kind=FactKind.OBSERVATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload="{}",
        at=1.0,
    )
    with_evidence = log.append(
        kind=FactKind.VERIFICATION,
        subject="bob",
        snapshot="s1",
        trace_id="t" * 32,
        payload="{}",
        at=2.0,
        evidence='{"payloadType":"x","payload":"eA==","signatures":[]}',
    )
    assert without.evidence is None
    assert with_evidence.evidence is not None
    assert with_evidence.previous == without.digest
    log.verify()


def test_fact_json_round_trip_keeps_evidence() -> None:
    log = FactLog()
    fact = log.append(
        kind=FactKind.EXECUTION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload="{}",
        at=1.0,
        evidence='{"a":1}',
    )
    assert type(fact).from_json(fact.to_json()) == fact
