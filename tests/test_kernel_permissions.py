"""三类权限：I/O 指令插入判定；读过机密带；写在本地 TUI。"""

from __future__ import annotations

import pytest

from reassay.kernel import permissions, tools
from reassay.kernel.permissions import (
    ExecutePolicy,
    PermissionClass,
    ReadPolicy,
    WritePolicy,
)
from reassay.kernel.secrets import SecretScope


def test_permission_layer_is_implemented() -> None:
    assert permissions.IMPLEMENTED is True


def test_there_are_exactly_three_classes() -> None:
    assert [item.value for item in PermissionClass] == ["read", "write", "execute"]


def test_the_registry_borrows_the_same_names() -> None:
    assert {item.value for item in tools.Permission} == {
        item.value for item in PermissionClass
    }


def test_every_class_has_a_policy() -> None:
    for permission in PermissionClass:
        policy = permissions.policy_for(permission)
        assert policy.permission is permission


def test_the_three_policies_are_the_three_classes() -> None:
    assert isinstance(permissions.policy_for(PermissionClass.READ), ReadPolicy)
    assert isinstance(permissions.policy_for(PermissionClass.WRITE), WritePolicy)
    assert isinstance(permissions.policy_for(PermissionClass.EXECUTE), ExecutePolicy)


def test_read_ok_when_scope_empty() -> None:
    verdict = permissions.policy_for(PermissionClass.READ).check(
        subject="human:tui", target="docs/a.md"
    )
    assert verdict.allowed is True
    assert verdict.reason == "ok"


def test_read_denies_secret_hit() -> None:
    policy = ReadPolicy(secrets=SecretScope.from_paths(["docs/.env"]))
    verdict = policy.check(subject="human:tui", target="docs/.env")
    assert verdict.allowed is False
    assert verdict.reason == "secret"


def test_write_does_not_branch_on_caller_kind() -> None:
    """X-7：写权限层不按 human/model 分叉。"""
    write = WritePolicy()
    assert write.check(subject="human:tui", target="docs/a.md").allowed is True
    assert write.check(subject="model:bot", target="docs/a.md").allowed is True


def test_write_does_not_replace_the_grant_ledger() -> None:
    from reassay.kernel import state
    from reassay.kernel.grants import CapabilityRegistry
    from reassay.kernel.session import Kernel, Request, ResultStatus, Source

    workspace = state.VersionedWorkspace(paths=("docs",))
    kernel = Kernel(workspace)
    assert (
        permissions.policy_for(PermissionClass.WRITE)
        .check(subject="alice", target="docs/a.md")
        .allowed
        is True
    )
    result = kernel.submit(
        Request(
            source=Source.HUMAN,
            subject="alice",
            capability="write",
            target="docs/a.md",
            arguments=(("data", "x"),),
            snapshot=workspace.current.snapshot_id,
        )
    )
    assert result.status is ResultStatus.DENIED
    assert isinstance(kernel.registry, CapabilityRegistry)


def test_verdict_wire_shape() -> None:
    verdict = permissions.ReadPolicy().check(subject="alice", target="docs/a.md")
    assert set(verdict.to_json()) == {"allowed", "permission", "reason", "detail"}
    assert verdict.to_json()["permission"] == "read"


def test_policies_are_immutable() -> None:
    policy = permissions.ReadPolicy()
    for name in ("enable", "disable", "allow", "deny", "set"):
        assert not hasattr(policy, name)
