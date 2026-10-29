"""能力登记与授权：注册不是授权，默认拒绝。"""

from __future__ import annotations

import inspect

import pytest

from reassay.kernel.grants import (
    Capability,
    CapabilityRegistry,
    Denial,
    Denied,
    Grant,
    GrantLedger,
    InvalidGrant,
    UnknownCapability,
)


def _registry() -> CapabilityRegistry:
    registry = CapabilityRegistry()
    registry.register(
        Capability(name="write", version=1, mutates=True, inverse="write")
    )
    registry.register(Capability(name="read", version=1, mutates=False, observes=True))
    registry.register(
        Capability(
            name="write",
            version=2,
            mutates=True,
            inverse="write",
            scope=("docs/",),
        )
    )
    return registry


def _grant(**overrides: object) -> Grant:
    values: dict[str, object] = {
        "grant_id": "g1",
        "subject": "alice",
        "capability": "write",
        "version": 2,
        "paths": ("docs/",),
        "issued_by": "human",
        "issued_at": 0.0,
        "expires_at": 100.0,
        "max_cost": 10,
    }
    values.update(overrides)
    return Grant(**values)  # type: ignore[arg-type]


def test_mutating_capability_requires_inverse() -> None:
    with pytest.raises(ValueError):
        Capability(name="delete", version=1, mutates=True)


def test_duplicate_version_is_rejected() -> None:
    registry = _registry()
    with pytest.raises(ValueError):
        registry.register(Capability(name="read", version=1, mutates=False))


def test_latest_version_is_default() -> None:
    registry = _registry()
    assert registry.get("write").version == 2


def test_unknown_capability() -> None:
    with pytest.raises(UnknownCapability):
        _registry().get("nope")


def test_static_scope_permits_prefixes() -> None:
    registry = _registry()
    assert registry.permits("write", "docs/a.md", version=2)
    assert not registry.permits("write", "notes/a.md", version=2)
    assert registry.permits("write", "anything", version=1)


def test_finalize_rejects_missing_inverse() -> None:
    registry = CapabilityRegistry()
    registry.register(
        Capability(name="copy", version=1, mutates=True, inverse="missing")
    )
    with pytest.raises(InvalidGrant):
        registry.finalize()


def test_finalize_rejects_non_mutating_inverse() -> None:
    registry = CapabilityRegistry()
    registry.register(Capability(name="read", version=1, mutates=False))
    registry.register(
        Capability(name="copy", version=1, mutates=True, inverse="read")
    )
    with pytest.raises(InvalidGrant):
        registry.finalize()


def test_ledger_default_is_deny() -> None:
    ledger = GrantLedger(_registry())
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="alice",
            capability=_registry().get("write"),
            path="docs/a.md",
            cost=0,
            now=1.0,
            snapshot=None,
        )
    assert caught.value.denial is Denial.NO_GRANT


def test_valid_grant_authorizes() -> None:
    registry = _registry()
    ledger = GrantLedger(registry)
    grant = ledger.issue(_grant())
    found = ledger.authorize(
        subject="alice",
        capability=registry.get("write"),
        path="docs/a.md",
        cost=5,
        now=1.0,
        snapshot=None,
    )
    assert found.grant_id == grant.grant_id


def test_grant_scope_is_prefix_not_substring() -> None:
    registry = _registry()
    ledger = GrantLedger(registry)
    ledger.issue(_grant(paths=("docs/",)))
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="alice",
            capability=registry.get("write"),
            path="docsx/a.md",
            cost=0,
            now=1.0,
            snapshot=None,
        )
    assert caught.value.denial is Denial.OUT_OF_SCOPE


def test_expired_grant_denies() -> None:
    registry = _registry()
    ledger = GrantLedger(registry)
    ledger.issue(_grant(expires_at=5.0))
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="alice",
            capability=registry.get("write"),
            path="docs/a.md",
            cost=0,
            now=5.0,
            snapshot=None,
        )
    assert caught.value.denial is Denial.EXPIRED


def test_revoked_grant_denies() -> None:
    registry = _registry()
    ledger = GrantLedger(registry)
    ledger.issue(_grant())
    ledger.revoke("g1", at=1.0)
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="alice",
            capability=registry.get("write"),
            path="docs/a.md",
            cost=0,
            now=2.0,
            snapshot=None,
        )
    assert caught.value.denial is Denial.REVOKED


def test_subject_mismatch_denies() -> None:
    registry = _registry()
    ledger = GrantLedger(registry)
    ledger.issue(_grant())
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="bob",
            capability=registry.get("write"),
            path="docs/a.md",
            cost=0,
            now=1.0,
            snapshot=None,
        )
    assert caught.value.denial is Denial.SUBJECT_MISMATCH


def test_cost_over_grant_denies() -> None:
    registry = _registry()
    ledger = GrantLedger(registry)
    ledger.issue(_grant(max_cost=3))
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="alice",
            capability=registry.get("write"),
            path="docs/a.md",
            cost=4,
            now=1.0,
            snapshot=None,
        )
    assert caught.value.denial is Denial.OVER_COST


def test_pinned_grant_requires_exact_snapshot() -> None:
    registry = _registry()
    ledger = GrantLedger(registry)
    ledger.issue(_grant(snapshot="snap-1"))
    with pytest.raises(Denied) as caught:
        ledger.authorize(
            subject="alice",
            capability=registry.get("write"),
            path="docs/a.md",
            cost=0,
            now=1.0,
            snapshot="snap-2",
        )
    assert caught.value.denial is Denial.SNAPSHOT_MISMATCH
    with pytest.raises(Denied):
        ledger.authorize(
            subject="alice",
            capability=registry.get("write"),
            path="docs/a.md",
            cost=0,
            now=1.0,
            snapshot=None,
        )


def test_grant_to_read_capability_is_rejected() -> None:
    registry = _registry()
    ledger = GrantLedger(registry)
    with pytest.raises(InvalidGrant):
        ledger.issue(
            _grant(capability="read", version=1, paths=("docs/",))
        )


def test_grant_for_unknown_capability_is_rejected() -> None:
    ledger = GrantLedger(_registry())
    with pytest.raises(InvalidGrant):
        ledger.issue(_grant(capability="nope"))


def test_duplicate_grant_id_is_rejected() -> None:
    ledger = GrantLedger(_registry())
    ledger.issue(_grant())
    with pytest.raises(InvalidGrant):
        ledger.issue(_grant())


def test_empty_grant_paths_is_rejected() -> None:
    with pytest.raises(ValueError):
        _grant(paths=())


def test_authorize_signature_contains_no_goal() -> None:
    """H2：授权判定的输入里不能出现目标文本。"""
    names = set(inspect.signature(GrantLedger.authorize).parameters)
    assert "goal" not in names
    assert "intent" not in names
    assert "objective" not in names


def test_active_and_get_are_auditable() -> None:
    ledger = GrantLedger(_registry())
    ledger.issue(_grant(expires_at=50.0))
    assert [item.grant_id for item in ledger.active(now=10.0)] == ["g1"]
    assert ledger.active(now=60.0) == ()
    assert ledger.get("g1").grant_id == "g1"
    with pytest.raises(InvalidGrant):
        ledger.get("nope")


def test_capability_name_and_version_are_validated() -> None:
    with pytest.raises(ValueError):
        Capability(name="Write", version=1, mutates=False)
    with pytest.raises(ValueError):
        Capability(name="write", version=0, mutates=False)
    with pytest.raises(ValueError):
        Capability(name="watch", version=1, mutates=False, observes=True, priced=True)


def test_no_auto_issue_api() -> None:
    for name in ("issue_for", "grant_for", "auto_issue", "ensure"):
        assert not hasattr(GrantLedger, name)
