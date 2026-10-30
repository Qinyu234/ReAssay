"""权限：**只有三类，三类各一个占位模块。**

用户 2026-10-30 定了两件事：

> **"权限就三种，读，写，执行，都会单独设计模块，所以现在就用 stub 填充，不需要考虑。"**

所以这个文件是**占位**。它存在的意义有三条，都不是"实现权限"：

1. **给注册表一个权威的枚举**。`tools.Permission` 是这张表的形状；三类到底有
   哪三类、名字怎么拼，写在这里一次，注册表引用它，不各写一份。
2. **把"还没设计"画成能跑的形状**。每个权限类都是一个类，各有一个 `check()`，
   现在**一律放行**，并且在自己的 docstring 里写清楚"这里将来判什么"。
   放行不是"默认允许"——默认拒绝仍由 `GrantLedger` 判（H2），写权限走不通就是
   `denied / unauthorized`。**这一层从不改变那个结论**，只会在将来**再加一道**。
3. **让"这一层没实现"是可测的**：`IMPLEMENTED = False`，测试把它钉住；
   谁把它改成 `True` 却没写判定，测试就红。

## 为什么不是一个大函数

三类权限的判据来源不同（读要过机密范围、写要过授权与逆元、执行要过注册项与
环境擦除），混在一个 `can()` 里会立刻变成 H6 说的"运行期可改的内核"。分成三个
类，是为了让它们**将来能被分别设计、分别替换**，而调用点不变。

## 这一层现在做了什么、没做什么

| 做了 | 没做 |
|---|---|
| 三类枚举与三张策略表 | 任何真实判据 |
| `check()` 恒放行，且**不说"有权限"** | 机密范围（H5，`secrets.py` 还没有） |
| 拒绝的分类形状（`PermissionVerdict`） | 执行侧的环境擦除与注册项（`run_exec` 还没注册） |

**调用点今天一个都没有**：`Kernel.submit` 的授权判在 `grants.py`，改世界前不看
这里。等某类权限有了真判据，它在 `submit` 里的位置是**静态范围检查之后、授权
判定之前**——那时才接上，现在不接（接了只会多一次空转，还会让人以为已经判过了）。
"""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum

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

#: **这一层没有实现。** 测试钉住它；改成 `True` 就必须同时改测试与文档。
IMPLEMENTED = False


class PermissionClass(str, Enum):
    """**只有三类**（用户 2026-10-30）。与 `tools.Permission` 逐个同名。"""

    READ = "read"
    WRITE = "write"
    EXECUTE = "execute"


@dataclass(frozen=True, slots=True)
class PermissionVerdict:
    """一次权限判断的结论。**`allowed=False` 时 `reason` 必须有值。**

    现在只有 `reason="stub"` 一种；将来会出现的分类（机密命中、逆元缺失、
    注册项不在表里）**都从这里的 `reason` 出**，而不是各自抛不同的异常。
    """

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
    """一类权限的策略。**占位：`check()` 恒放行。**"""

    permission: PermissionClass

    def check(self, *, subject: str, target: str) -> PermissionVerdict:
        raise NotImplementedError


@dataclass(frozen=True, slots=True)
class ReadPolicy(Policy):
    """读权限。将来判：**机密范围（H5）** —— 读入口与 `@from` 取 blob 前都要过它。

    现在没判据，所以只说"放行"，并且 `reason="stub"` 把这件事写进每一次结论里。
    """

    permission: PermissionClass = PermissionClass.READ

    def check(self, *, subject: str, target: str) -> PermissionVerdict:
        return PermissionVerdict(
            allowed=True,
            permission=self.permission,
            reason="stub",
            detail=f"读权限没有实现（H5 机密范围未定）；{target} 未过任何判定。",
        )


@dataclass(frozen=True, slots=True)
class WritePolicy(Policy):
    """写权限。将来判：**授权 + 逆元是否齐备**（01 §2.7：改世界必须有逆元）。

    注意它**不能**替代 `GrantLedger`：注册 ≠ 授权（H2）。这里将来只是加一道，
    不是把默认拒绝挪过来。
    """

    permission: PermissionClass = PermissionClass.WRITE

    def check(self, *, subject: str, target: str) -> PermissionVerdict:
        return PermissionVerdict(
            allowed=True,
            permission=self.permission,
            reason="stub",
            detail=f"写权限没有实现；{target} 仍由 GrantLedger 另判（默认拒绝）。",
        )


@dataclass(frozen=True, slots=True)
class ExecutePolicy(Policy):
    """执行权限。将来判：**注册项在不在表里 + 子进程环境怎么擦**（注册表还没有）。"""

    permission: PermissionClass = PermissionClass.EXECUTE

    def check(self, *, subject: str, target: str) -> PermissionVerdict:
        return PermissionVerdict(
            allowed=True,
            permission=self.permission,
            reason="stub",
            detail=f"执行权限没有实现；{target} 未过注册项与环境判定。",
        )


#: **三类各一条，不多不少。** 注册表按 `Permission.value` 在这里取。
_POLICIES: dict[PermissionClass, Policy] = {
    PermissionClass.READ: ReadPolicy(),
    PermissionClass.WRITE: WritePolicy(),
    PermissionClass.EXECUTE: ExecutePolicy(),
}


def policy_for(permission: PermissionClass) -> Policy:
    try:
        return _POLICIES[permission]
    except KeyError:  # pragma: no cover - 枚举只有三项，取不到就是改坏了
        raise KeyError(permission) from None


#: 别名：让"这个模块里有什么"一次读全（`PermissionCheck` 就是 `policy_for`）。
PermissionCheck = policy_for
