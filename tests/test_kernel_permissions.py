"""权限占位：**三类，各一个模块，现在一律放行——而"放行"不是"允许"。**

用户 2026-10-30 定的是"权限就三种……现在就用 stub 填充，不需要考虑"。
这里的用例钉住的**不是**判据（还没有判据），而是三件事：

1. 三类就是三类，与注册表里的枚举**逐项同名**（不是两份清单）；
2. **`IMPLEMENTED` 还是 `False`**——谁把它改成 `True` 却没写判定，这条会红；
3. 占位的结论说"放行"时，`reason` 恒为 `"stub"`：**没有任何一条结论暗示判过**。
"""

from __future__ import annotations

import pytest

from reassay.kernel import permissions, tools
from reassay.kernel.permissions import (
    ExecutePolicy,
    PermissionClass,
    ReadPolicy,
    WritePolicy,
)


def test_permission_layer_is_not_implemented() -> None:
    """这条是这一轮的**诚实钉**：占位就是占位。"""
    assert permissions.IMPLEMENTED is False


def test_there_are_exactly_three_classes() -> None:
    """用户 2026-10-30：**只有读 / 写 / 执行**，没有第四类。"""
    assert [item.value for item in PermissionClass] == ["read", "write", "execute"]


def test_the_registry_borrows_the_same_names() -> None:
    """注册表的枚举**引用**这里的值，不各写一份字符串。"""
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


@pytest.mark.parametrize("permission", list(PermissionClass))
def test_stub_allows_but_says_stub(permission: PermissionClass) -> None:
    """放行，但**结论里没有一句"有权限"**：`reason` 只能是 `"stub"`。"""
    verdict = permissions.policy_for(permission).check(
        subject="human:web", target="docs/a.md"
    )
    assert verdict.allowed is True
    assert verdict.reason == "stub"
    assert verdict.detail


def test_write_stub_does_not_replace_the_grant_ledger() -> None:
    """注册 ≠ 授权（H2）：写权限占位放行，**仍然**要过 `GrantLedger`。"""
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
    """策略是值，不是开关：没有被 `enable()` 这类入口偷偷改掉的可能。"""
    policy = permissions.ReadPolicy()
    for name in ("enable", "disable", "allow", "deny", "set"):
        assert not hasattr(policy, name)
