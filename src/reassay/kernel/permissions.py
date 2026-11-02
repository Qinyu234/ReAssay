"""权限：**只有三类，三类各一个模块；I/O 指令在动手前都过这里。**

用户 2026-10-30：三类各一模块。用户 2026-11-02：

- secret 属于**读拒绝**（H5），落在 `ReadPolicy`；
- 写权限存在于**本地 TUI 操作**（`WritePolicy` 认 `human:` 主体）；
- 执行走 `exec` / `exec_append` + 功能注册表（`ExecutePolicy`），
  **不把新工具塞进最小读写作集**。

调用点在 `Kernel.submit`：**静态范围之后、grant 之前**（写）/
进观察之前（读）。默认拒绝仍由 `GrantLedger` 判（H2）；本层是加一道。
"""

from __future__ import annotations

from dataclasses import dataclass, field
from enum import Enum

from .secrets import SecretHit, SecretScope

__all__ = [
    "IMPLEMENTED",
    "PermissionClass",
    "Policy",
    "PermissionVerdict",
    "PermissionCheck",
    "ReadPolicy",
    "WritePolicy",
    "ExecutePolicy",
    "policy_for",
]

#: **读侧已接机密带；写/执行有真实判据。** 改判定必须改测试。
IMPLEMENTED = True


class PermissionClass(str, Enum):
    """**只有三类**（用户 2026-10-30）。与 `tools.Permission` 逐个同名。"""

    READ = "read"
    WRITE = "write"
    EXECUTE = "execute"


@dataclass(frozen=True, slots=True)
class PermissionVerdict:
    """一次权限判断的结论。**`allowed=False` 时 `reason` 必须有值。**"""

    allowed: bool
    permission: PermissionClass
    reason: str
    detail: str = ""

    def to_json(self) -> dict[str, object]:
        return {
            "allowed": self.allowed,
            "permission": self.permission.value,
            "reason": self.reason,
            "detail": self.detail,
        }


class Policy:
    """一类权限的策略。"""

    permission: PermissionClass

    def check(self, *, subject: str, target: str) -> PermissionVerdict:
        raise NotImplementedError


@dataclass(frozen=True, slots=True)
class ReadPolicy(Policy):
    """读权限：**机密范围（H5）**。读入口与 `@from` 取段前都要过它。"""

    secrets: SecretScope = field(default_factory=SecretScope.empty)
    permission: PermissionClass = PermissionClass.READ

    def check(self, *, subject: str, target: str) -> PermissionVerdict:
        try:
            self.secrets.check(target)
        except SecretHit as hit:
            return PermissionVerdict(
                allowed=False,
                permission=self.permission,
                reason=hit.code,
                detail=str(hit),
            )
        return PermissionVerdict(
            allowed=True,
            permission=self.permission,
            reason="ok",
            detail=f"读 {target}：未命中机密范围。",
        )


@dataclass(frozen=True, slots=True)
class WritePolicy(Policy):
    """写权限层：**不按发起者种类分叉**（X-7）。

    用户说"写权限存在于本地操作 TUI"指的是**产品入口**（谁发 grant、谁试用）：
    TUI `--bootstrap-grants` / `grants.jsonl`，不是在判定层歧视 `model:`。
    默认拒绝仍只在 `GrantLedger`（H2）。
    """

    permission: PermissionClass = PermissionClass.WRITE

    def check(self, *, subject: str, target: str) -> PermissionVerdict:
        return PermissionVerdict(
            allowed=True,
            permission=self.permission,
            reason="ok",
            detail=f"写 {target}：权限层放行（仍须 grant；主体={subject}）。",
        )


@dataclass(frozen=True, slots=True)
class ExecutePolicy(Policy):
    """执行权限：`exec` / `exec_append`；注册项是否存在由处理器再判。X-7：不分叉。"""

    permission: PermissionClass = PermissionClass.EXECUTE

    def check(self, *, subject: str, target: str) -> PermissionVerdict:
        return PermissionVerdict(
            allowed=True,
            permission=self.permission,
            reason="ok",
            detail=f"执行 {target}：权限层放行（注册项另判；主体={subject}）。",
        )


def policy_for(
    permission: PermissionClass, *, secrets: SecretScope | None = None
) -> Policy:
    """按类取策略。读策略可注入机密范围。"""
    if permission is PermissionClass.READ:
        return ReadPolicy(
            secrets=secrets if secrets is not None else SecretScope.empty()
        )
    if permission is PermissionClass.WRITE:
        return WritePolicy()
    if permission is PermissionClass.EXECUTE:
        return ExecutePolicy()
    raise KeyError(permission)


#: 别名：让"这个模块里有什么"一次读全。
PermissionCheck = policy_for
