"""事实链：追加式、可重放，改一条就断链。"""

from __future__ import annotations

import dataclasses

import pytest

from reassay.kernel.facts import Fact, FactChainBroken, FactKind, FactLog


def _log() -> FactLog:
    log = FactLog()
    log.append(
        kind=FactKind.OBSERVATION,
        subject="alice",
        snapshot="s1",
        trace_id="t" * 32,
        payload='{"read":"a"}',
        at=1.0,
    )
    log.append(
        kind=FactKind.EXECUTION,
        subject="alice",
        snapshot="s2",
        trace_id="t" * 32,
        payload='{"wrote":"b"}',
        at=2.0,
    )
    return log


def test_chain_links_previous_digest() -> None:
    log = _log()
    first, second = log.entries()
    assert first.previous is None
    assert second.previous == first.digest
    assert len(first.digest) == 32


def test_verify_accepts_intact_chain() -> None:
    _log().verify()


def test_tampering_with_payload_breaks_chain() -> None:
    log = _log()
    tampered = dataclasses.replace(log.entries()[0], payload='{"read":"evil"}')
    log._facts[0] = tampered
    with pytest.raises(FactChainBroken):
        log.verify()


def test_tampering_with_previous_breaks_chain() -> None:
    log = _log()
    tampered = dataclasses.replace(log.entries()[1], previous="f" * 32)
    log._facts[1] = tampered
    with pytest.raises(FactChainBroken):
        log.verify()


def test_by_kind_is_explicit() -> None:
    log = _log()
    assert len(log.by_kind(FactKind.OBSERVATION)) == 1
    assert len(log.by_kind(FactKind.EXECUTION)) == 1
    assert log.by_kind(FactKind.VERIFICATION) == ()


def test_fact_json_round_trips() -> None:
    fact = _log().entries()[0]
    restored = Fact.from_json(fact.to_json())
    assert restored == fact


def test_fact_requires_subject_and_snapshot() -> None:
    log = FactLog()
    with pytest.raises(ValueError):
        log.append(
            kind=FactKind.OBSERVATION,
            subject="",
            snapshot="s",
            trace_id="t",
            payload="p",
            at=1.0,
        )
    with pytest.raises(ValueError):
        log.append(
            kind=FactKind.OBSERVATION,
            subject="a",
            snapshot="",
            trace_id="t",
            payload="p",
            at=1.0,
        )


def test_log_has_no_mutation_api() -> None:
    assert not hasattr(FactLog, "delete")
    assert not hasattr(FactLog, "update")
