"""naive Grant 判定引擎：默认 deny、forbid 覆盖、模板链接、schema 校验。"""

from __future__ import annotations

import pytest

from reassay.kernel import (
    Capability,
    CapabilityRegistry,
    Condition,
    ConditionOp,
    Denied,
    GrantLedger,
    PolicyEffect,
    PolicyGrantIssuer,
    PolicyRequest,
    PolicyRule,
    PolicySchemaError,
    PolicySet,
    PolicyTemplate,
)


def _request(**overrides: object) -> PolicyRequest:
    values = {
        "subject": "alice",
        "capability": "write",
        "version": 1,
        "path": "docs/a.md",
        "now": 10.0,
        "snapshot": "s1",
        "cost": 5,
        "source": "model",
    }
    values.update(overrides)
    return PolicyRequest(**values)  # type: ignore[arg-type]


def test_default_deny() -> None:
    decision = PolicySet().decide(_request())
    assert not decision.allowed
    assert decision.default_deny
    assert "default deny" in decision.reasons[0]


def test_permit_with_path_prefix_and_version() -> None:
    policy = PolicySet()
    policy.add(
        PolicyRule(
            rule_id="r1",
            effect=PolicyEffect.PERMIT,
            principal="alice",
            action="write@1",
            resource="docs/",
        )
    )
    allowed = policy.decide(_request())
    assert allowed.allowed
    assert allowed.matched_rule_ids == ("r1",)
    assert not policy.decide(_request(version=2)).allowed
    assert not policy.decide(_request(path="src/x.py")).allowed
    assert not policy.decide(_request(subject="bob")).allowed


def test_forbid_overrides_permit() -> None:
    policy = PolicySet()
    policy.add(
        PolicyRule(
            rule_id="allow",
            effect=PolicyEffect.PERMIT,
            principal="alice",
            action="write@1",
            resource="docs/",
        )
    )
    policy.add(
        PolicyRule(
            rule_id="deny-secret",
            effect=PolicyEffect.FORBID,
            principal="*",
            action="write",
            resource="docs/secret/",
        )
    )
    assert policy.decide(_request()).allowed
    blocked = policy.decide(_request(path="docs/secret/a.md"))
    assert not blocked.allowed
    assert blocked.matched_rule_ids == ("deny-secret",)


def test_conditions_are_evaluated() -> None:
    policy = PolicySet()
    policy.add(
        PolicyRule(
            rule_id="window",
            effect=PolicyEffect.PERMIT,
            principal="alice",
            action="write@1",
            resource="docs/",
            conditions=(
                Condition("now", ConditionOp.LT, 20.0),
                Condition("cost", ConditionOp.LE, 10),
                Condition("source", ConditionOp.EQ, "model"),
            ),
        )
    )
    assert policy.decide(_request()).allowed
    assert not policy.decide(_request(now=30.0)).allowed
    assert not policy.decide(_request(cost=11)).allowed
    assert not policy.decide(_request(source="human")).allowed


def test_template_link_is_revocable() -> None:
    policy = PolicySet()
    template = PolicyTemplate(
        template_id="writer",
        effect=PolicyEffect.PERMIT,
        action="write@1",
        resource="docs/",
    )
    policy.link(template, rule_id="link-1", principal="alice")
    assert policy.decide(_request()).allowed
    policy.unlink("link-1")
    assert not policy.decide(_request()).allowed


def test_schema_rejects_unknown_capability_and_read_permit() -> None:
    registry = CapabilityRegistry()
    registry.register(
        Capability(name="write", version=1, mutates=True, inverse="write")
    )
    registry.register(Capability(name="read", version=1, mutates=False, observes=True))
    registry.finalize()

    unknown = PolicySet()
    unknown.add(
        PolicyRule(rule_id="x", effect=PolicyEffect.PERMIT, action="delete@1")
    )
    with pytest.raises(PolicySchemaError):
        unknown.validate(registry)

    read_permit = PolicySet()
    read_permit.add(
        PolicyRule(rule_id="r", effect=PolicyEffect.PERMIT, action="read@1")
    )
    with pytest.raises(PolicySchemaError):
        read_permit.validate(registry)

    valid = PolicySet()
    valid.add(
        PolicyRule(rule_id="w", effect=PolicyEffect.PERMIT, action="write@1")
    )
    valid.validate(registry)


def test_grant_issuer_defaults_to_deny_and_issues_explicit_grant() -> None:
    registry = CapabilityRegistry()
    registry.register(
        Capability(name="write", version=1, mutates=True, inverse="write")
    )
    registry.finalize()
    policy = PolicySet()
    issuer = PolicyGrantIssuer(policy, registry=registry)
    with pytest.raises(Denied):
        issuer.issue(
            grant_id="g0",
            subject="alice",
            capability="write",
            version=1,
            path="docs/a.md",
            now=1.0,
            expires_at=10.0,
        )

    policy.add(
        PolicyRule(
            rule_id="allow",
            effect=PolicyEffect.PERMIT,
            principal="alice",
            action="write@1",
            resource="docs/",
        )
    )
    grant = issuer.issue(
        grant_id="g1",
        subject="alice",
        capability="write",
        version=1,
        path="docs/a.md",
        now=1.0,
        expires_at=10.0,
        max_cost=5,
    )
    assert grant.issued_by == "policy:local"
    ledger = GrantLedger(registry)
    ledger.issue(grant)
    assert ledger.authorize(
        subject="alice",
        capability=registry.get("write"),
        path="docs/a.md",
        cost=5,
        now=2.0,
        snapshot=None,
    ) == grant


def test_rule_and_condition_validation() -> None:
    with pytest.raises(Exception):
        PolicyRule(rule_id="", effect=PolicyEffect.PERMIT)
    with pytest.raises(Exception):
        Condition("unknown", ConditionOp.EQ, 1)
    with pytest.raises(Exception):
        PolicyRequest(
            subject="alice",
            capability="write",
            version=0,
            path="docs/a.md",
            now=1.0,
        )
