"""能力登记与授权门。**注册不是授权，目标也不是授权。**

分三层，互相不替代：

1. `Capability`：一种可调用能力的稳定身份、版本、静态范围与**逆元**。
   改世界却没有逆元的能力**不能登记进统一 I/O**（01 §2.7）；
2. `Grant`：对一次调用的显式授权，带主体、路径、有效期、预算与所依据快照；
3. `GrantLedger.authorize`：只认已发出的 grant，**默认拒绝**。

**这里没有"授权策略"。** 谁在什么条件下可以发 grant，01 §6.3 未定；
本模块只提供"发出来之后怎么判"，不提供"自动发"的入口。
`authorize` 的输入里没有目标文本——这是 H2 的结构性落点。
"""

from __future__ import annotations

import json
import re
from dataclasses import dataclass
from enum import Enum
from pathlib import Path
from typing import Mapping

from .state import normalize_path

__all__ = [
    "Capability",
    "CapabilityRegistry",
    "Grant",
    "GrantLedger",
    "Denial",
    "Denied",
    "GrantError",
    "GrantFileError",
    "GrantLog",
    "UnknownCapability",
    "InvalidGrant",
]


class GrantError(Exception):
    """授权层的错误基类。"""


class UnknownCapability(GrantError):
    """没有登记这项能力（或没有这个版本）。"""


class InvalidGrant(GrantError):
    """grant 本身不合法。**发出时就要打回，不能等调用时才发现。**"""


class Denial(str, Enum):
    """拒绝的原因。**显式分类，不是一句'没权限'。**"""

    NONE = "none"
    UNKNOWN_CAPABILITY = "unknown_capability"
    NO_GRANT = "no_grant"
    SUBJECT_MISMATCH = "subject_mismatch"
    NOT_YET = "not_yet"
    """**授权还没生效**：动作发生在 `issued_at` 之前。
    "先做后批"与"先批后做"必须分得开——否则补一张授权就能解释任何历史。"""
    EXPIRED = "expired"
    REVOKED = "revoked"
    OUT_OF_SCOPE = "out_of_scope"
    OVER_COST = "over_cost"
    SNAPSHOT_MISMATCH = "snapshot_mismatch"
    NOT_CAUSAL = "not_causal"
    """**时间因果图上够不着**：授权在动作发生之后才被签发，
    而动作当时已经产生的后果它无从知晓（人类 2026-11-04："时间因果图"）。"""


class Denied(PermissionError):
    """授权被拒绝。`denial` 是机器可读的原因。"""

    def __init__(self, denial: Denial, message: str) -> None:
        super().__init__(message)
        self.denial = denial


_NAME = re.compile(r"^[a-z][a-z0-9_.-]*$")


@dataclass(frozen=True, slots=True)
class Capability:
    """一种能力。

    `scope` 是**静态**的路径前缀（规范化后）；空元组表示"不受这一项限制"，
    但调用方仍受工作区范围约束。

    `inverse` 是补偿动作的能力名。外部副作用没有逆元就不能进统一 I/O；
    本地状态撤销是"移除 diff"，不需要在这里声明。
    """

    name: str
    version: int
    mutates: bool
    scope: tuple[str, ...] = ()
    inverse: str | None = None
    priced: bool = False
    observes: bool = False
    """只读观察：记录 `OBSERVATION`，不产生动作状态。"""

    description: str = ""

    def __post_init__(self) -> None:
        if _NAME.fullmatch(self.name) is None:
            raise ValueError(
                f"能力名 {self.name!r} 不合法；只允许小写字母开头、"
                "字母数字与 _.-。"
            )
        if self.version < 1:
            raise ValueError("能力版本从 1 开始。")
        if self.observes and self.mutates:
            raise ValueError(
                f"能力 {self.name!r} 既声明观察又声明改世界；二者只能取一。"
            )
        if self.observes and self.priced:
            raise ValueError(
                f"能力 {self.name!r} 是纯观察，不应计费；"
                "计费调用请用非观察能力。"
            )
        if self.mutates and self.inverse is None:
            raise ValueError(
                f"能力 {self.name!r} 改世界却没有逆元——"
                "按 01 §2.7 不能登记进统一 I/O。"
            )
        if self.inverse is not None and not self.inverse:
            raise ValueError("逆元名不能为空字符串；没有逆元就用 None。")
        normalized: list[str] = []
        for raw in self.scope:
            value = normalize_path(raw)
            if value is None:
                raise ValueError(f"能力 {self.name!r} 的范围 {raw!r} 无法规范化。")
            normalized.append(value)
        object.__setattr__(self, "scope", tuple(sorted(normalized)))


class CapabilityRegistry:
    """能力登记表。**注册期做完全部静态校验。**"""

    def __init__(self) -> None:
        self._by_name: dict[str, dict[int, Capability]] = {}

    def register(self, capability: Capability) -> Capability:
        versions = self._by_name.setdefault(capability.name, {})
        if capability.version in versions:
            raise ValueError(
                f"能力 {capability.name!r} 的版本 {capability.version} 已登记。"
            )
        versions[capability.version] = capability
        return capability

    def get(self, name: str, version: int | None = None) -> Capability:
        versions = self._by_name.get(name)
        if not versions:
            raise UnknownCapability(f"没有登记能力 {name!r}。")
        if version is None:
            return versions[max(versions)]
        found = versions.get(version)
        if found is None:
            raise UnknownCapability(
                f"能力 {name!r} 没有版本 {version}；"
                f"已登记 {sorted(versions)}。"
            )
        return found

    def finalize(self) -> None:
        """检查每条逆元都真的登记了。**注册顺序不应影响合法性。**"""
        for versions in self._by_name.values():
            for capability in versions.values():
                if capability.inverse is None:
                    continue
                try:
                    inverse = self.get(capability.inverse)
                except UnknownCapability as exc:
                    raise InvalidGrant(
                        f"能力 {capability.name!r} 声明的逆元 "
                        f"{capability.inverse!r} 未登记。"
                    ) from exc
                if not inverse.mutates:
                    raise InvalidGrant(
                        f"能力 {capability.name!r} 的逆元 "
                        f"{capability.inverse!r} 不是改世界的能力。"
                    )

    def permits(self, name: str, path: str, *, version: int | None = None) -> bool:
        """**能力的静态范围**。空 scope 表示不受这一项限制。"""
        capability = self.get(name, version)
        if not capability.scope:
            return True
        normalized = normalize_path(path)
        if normalized is None:
            return False
        return _in_prefixes(normalized, capability.scope)

    @property
    def names(self) -> tuple[str, ...]:
        return tuple(sorted(self._by_name))


def _in_prefixes(path: str, prefixes: tuple[str, ...]) -> bool:
    return any(
        path == prefix or path.startswith(prefix.rstrip("/") + "/")
        for prefix in prefixes
    )


@dataclass(frozen=True, slots=True)
class Grant:
    """一次显式授权。**它是数据，不是判断。**"""

    grant_id: str
    subject: str
    capability: str
    version: int
    paths: tuple[str, ...]
    issued_by: str
    issued_at: float
    expires_at: float
    max_cost: int = 0
    snapshot: str | None = None
    """若给出，这个 grant 只对指认的那一个快照有效（X-5/X-11）。"""

    def __post_init__(self) -> None:
        if not self.grant_id:
            raise ValueError("grant_id 不能为空。")
        if not self.subject or not self.issued_by:
            raise ValueError("subject 与 issued_by 都不能为空。")
        if self.expires_at <= self.issued_at:
            raise ValueError("grant 的有效期必须晚于发出时间。")
        if self.max_cost < 0:
            raise ValueError("grant 的预算上限不能为负。")
        if not self.paths:
            raise ValueError("grant 至少要给出一条路径；空 grant 等于没有授权。")
        normalized: list[str] = []
        for raw in self.paths:
            value = normalize_path(raw)
            if value is None:
                raise ValueError(f"grant 路径 {raw!r} 无法规范化。")
            normalized.append(value)
        object.__setattr__(self, "paths", tuple(sorted(normalized)))

    def covers(
        self,
        *,
        subject: str,
        capability: str,
        version: int,
        path: str,
        cost: int,
        now: float,
        snapshot: str | None,
    ) -> Denial:
        """逐项检查，返回第一个不满足的原因；全部满足返回 `NONE`。

        ## 授权是一个**时间段**，不是一个开关

        人类 2026-11-04：**"授权是匹配版本，准确来说是匹配授权的时间段和时间因果图。"**

        所以这里判的是一个**半开区间** `[issued_at, expires_at)`：

        - `now < issued_at` → `NOT_YET`：授权还没生效。签发时刻之前发生的事
          **不能**用这条授权解释——否则"先做后批"看起来和"先批后做"一样；
        - `now >= expires_at` → `EXPIRED`：到期即失效，不看谁在问。

        另一个维度（时间**因果图**）在 `GrantLedger.authorize` 里：授权只能
        解释它**看得见**的动作（事实链 + 快照链上先于它的那些），不能事后
        追溯解释一个它当时还没见过的执行。两处分开，是因为时间段是授权
        自己的属性，而因果是授权与**动作**之间的关系。
        """
        if self.subject != subject:
            return Denial.SUBJECT_MISMATCH
        if self.capability != capability or self.version != version:
            return Denial.NO_GRANT
        if now < self.issued_at:
            return Denial.NOT_YET
        if now >= self.expires_at:
            return Denial.EXPIRED
        if snapshot is not None and self.snapshot is not None and self.snapshot != snapshot:
            return Denial.SNAPSHOT_MISMATCH
        if self.snapshot is not None and snapshot is None:
            return Denial.SNAPSHOT_MISMATCH
        if not _in_prefixes(path, self.paths):
            return Denial.OUT_OF_SCOPE
        if cost > self.max_cost:
            return Denial.OVER_COST
        return Denial.NONE

    def to_json(self) -> dict[str, object]:
        """线上形态。**不含判定结果，只含授权本身。**"""
        return {
            "grant_id": self.grant_id,
            "subject": self.subject,
            "capability": self.capability,
            "version": self.version,
            "paths": list(self.paths),
            "issued_by": self.issued_by,
            "issued_at": self.issued_at,
            "expires_at": self.expires_at,
            "max_cost": self.max_cost,
            "snapshot": self.snapshot,
        }

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> Grant:
        """严格解析。**未知字段拒绝，缺字段拒绝。**"""
        required = {
            "grant_id",
            "subject",
            "capability",
            "version",
            "paths",
            "issued_by",
            "issued_at",
            "expires_at",
        }
        missing = sorted(required - set(data))
        if missing:
            raise InvalidGrant(f"grant 缺少字段：{', '.join(missing)}。")
        unknown = sorted(set(data) - required - {"max_cost", "snapshot"})
        if unknown:
            raise InvalidGrant(f"grant 含未知字段：{', '.join(unknown)}。")
        raw_paths = data["paths"]
        if not isinstance(raw_paths, list | tuple):
            raise InvalidGrant("grant 的 paths 必须是数组。")
        snapshot = data.get("snapshot")
        if snapshot is not None and not isinstance(snapshot, str):
            raise InvalidGrant("grant 的 snapshot 必须是字符串或 null。")
        return cls(
            grant_id=str(data["grant_id"]),
            subject=str(data["subject"]),
            capability=str(data["capability"]),
            version=int(str(data["version"])),
            paths=tuple(str(item) for item in raw_paths),
            issued_by=str(data["issued_by"]),
            issued_at=float(str(data["issued_at"])),
            expires_at=float(str(data["expires_at"])),
            max_cost=int(str(data.get("max_cost", 0))),
            snapshot=snapshot,
        )


class GrantLedger:
    """已发 grant 的台账。**默认拒绝；没有 grant 就是没有权限。**"""

    def __init__(self, registry: CapabilityRegistry | None = None) -> None:
        self._grants: dict[str, Grant] = {}
        self._revoked_at: dict[str, float] = {}
        self._registry = registry

    def issue(self, grant: Grant) -> Grant:
        """登记一条已发出的 grant。

        **这里不判断'该不该发'。** 只校验它自身是否自洽、能力是否存在。
        """
        if grant.grant_id in self._grants:
            raise InvalidGrant(f"grant {grant.grant_id!r} 已存在。")
        if grant.expires_at <= grant.issued_at:
            raise InvalidGrant("grant 的过期时间不晚于发出时间。")
        if grant.max_cost < 0:
            raise InvalidGrant("grant 的预算上限不能为负。")
        if self._registry is not None:
            try:
                capability = self._registry.get(grant.capability, grant.version)
            except UnknownCapability as exc:
                raise InvalidGrant(
                    f"grant {grant.grant_id!r} 指向未登记的能力 "
                    f"{grant.capability}@{grant.version}。"
                ) from exc
            if not capability.mutates:
                raise InvalidGrant(
                    f"grant {grant.grant_id!r} 指向只读能力；"
                    "只读调用不需要授权。"
                )
        self._grants[grant.grant_id] = grant
        return grant

    def revoke(self, grant_id: str, *, at: float) -> None:
        """撤销。**grant 不删除**，撤销时间留档。"""
        if grant_id not in self._grants:
            raise InvalidGrant(f"没有 grant {grant_id!r}。")
        self._revoked_at[grant_id] = at

    def authorize(
        self,
        *,
        subject: str,
        capability: Capability,
        path: str,
        cost: int,
        now: float,
        snapshot: str | None,
        snapshot_at: float | None = None,
    ) -> Grant:
        """找出覆盖这次调用的 grant。**没有就抛 `Denied`，不推断。**

        ## 两个维度，两个判据（人类 2026-11-04）

        > **"授权是匹配版本，准确来说是匹配授权的时间段和时间因果图。"**

        | 维度 | 判据 | 在哪里判 |
        |---|---|---|
        | **时间段** | 授权是半开区间 `[issued_at, expires_at)`，在区间外不问谁 | `Grant.covers` |
        | **时间因果图** | 授权必须**先于**它所解释的动作生效；动作依据的快照，必须是授权签发那一刻**已经存在**的状态 | 这里 |

        因果那条是这一层新加的：`snapshot_at` 是这次动作依据的那个快照的
        **产生时刻**。若它晚于 `grant.issued_at`，说明授权签发时那个状态还不存在——
        授权解释不了一个它没见过的世界，判 `NOT_CAUSAL`。
        **"先批后做"与"先做后批"因此在内核里分得开**，不靠人肉眼对时间戳。
        """
        if cost < 0:
            raise InvalidGrant("调用成本不能为负。")
        if self._registry is not None:
            registered = self._registry.get(capability.name, capability.version)
            if registered != capability:
                raise Denied(
                    Denial.UNKNOWN_CAPABILITY,
                    f"能力 {capability.name}@{capability.version} 的声明与登记不符。",
                )
        normalized = normalize_path(path)
        if normalized is None:
            raise Denied(Denial.OUT_OF_SCOPE, f"路径 {path!r} 无法规范化。")

        best: Grant | None = None
        best_denial = Denial.NO_GRANT
        for grant in self._grants.values():
            if grant.capability != capability.name:
                continue
            # **版本要匹配**：授权批准的是**某一个版本的实现**，不是"这个名字下
            # 的一切"。换工具登记新版本（`write@1 → write@2`）之后，旧授权
            # 不覆盖新实现——这正是"批准的是哪个实现"可审计的地方。
            # 换工具之后要重跑，就得为**新版本**单独发一条授权。
            if grant.version != capability.version:
                continue
            # **时间因果图**：动作依据的状态必须在那条授权的因果视野里。
            # 授权**先于**那个状态产生 → 它见过这个世界（先批后做，放行）；
            # 授权**晚于**那个状态产生 → 它没见过（先做后批，判 NOT_CAUSAL）。
            # 放在 `covers` 之前，因为它是"这条授权能不能解释这件事"的前置问题，
            # 而 `covers` 判的是"在它的范围内够不够格"。
            if snapshot_at is not None and grant.issued_at > snapshot_at:
                if best_denial is Denial.NO_GRANT:
                    best_denial = Denial.NOT_CAUSAL
                continue
            if grant.grant_id in self._revoked_at:
                if self._revoked_at[grant.grant_id] <= now:
                    best_denial = Denial.REVOKED
                    continue
            denial = grant.covers(
                subject=subject,
                capability=capability.name,
                version=capability.version,
                path=normalized,
                cost=cost,
                now=now,
                snapshot=snapshot,
            )
            if denial is Denial.NONE:
                if best is None or grant.expires_at < best.expires_at:
                    best = grant
            elif best_denial is Denial.NO_GRANT:
                best_denial = denial

        if best is None:
            raise Denied(
                best_denial,
                f"{subject!r} 对 {capability.name}@{capability.version} "
                f"在 {normalized} 上没有有效授权（{best_denial.value}）。",
            )
        return best

    def active(self, *, now: float) -> tuple[Grant, ...]:
        return tuple(
            grant
            for grant in self._grants.values()
            if grant.expires_at > now and grant.grant_id not in self._revoked_at
        )

    def get(self, grant_id: str) -> Grant:
        found = self._grants.get(grant_id)
        if found is None:
            raise InvalidGrant(f"没有 grant {grant_id!r}。")
        return found

    def rows(self) -> tuple[Grant, ...]:
        """全部已发 grant，按 `grant_id` 排序。**含已撤销的，撤销时间另问。**"""
        return tuple(self._grants[key] for key in sorted(self._grants))

    def revoked_at(self, grant_id: str) -> float | None:
        return self._revoked_at.get(grant_id)

class GrantFileError(ValueError):
    """`grants.jsonl` / `revocations.jsonl` 不合法。**整份拒绝，不跳过坏行。**"""


class GrantLog:
    """两个只追加的文件：授权本身，与撤销事件。

    为什么撤销单独一个文件：`grants.jsonl` 的一行就是一条 `Grant`，`Grant` 的
    字段是**授权是什么**，没有"什么时候被撤销"的位置。硬塞进去要么让
    `Grant.from_json` 认识一个不属于授权的字段，要么改写已发出的行——两者都
    破坏"已发出的授权是数据、不被修改"这条。所以撤销是**另一个事实**
    （`revocations.jsonl`），加载时后应用：grant 先全部进来，撤销再逐条盖上去。
    """

    def __init__(self, path: Path, revocations: Path | None = None) -> None:
        self.path = path
        self.revocations_path = (
            revocations if revocations is not None else path.with_name("revocations.jsonl")
        )
        self._revocations: list[dict[str, object]] = []

    # ------------------------------------------------------------- 读

    def load(self) -> tuple[Grant, ...]:
        """读授权与撤销。**任何一行不合法，整份拒绝。**"""
        grants = self._read_grants()
        self._read_revocations(grants)
        return grants

    def _read_grants(self) -> tuple[Grant, ...]:
        if not self.path.exists():
            return ()
        grants: list[Grant] = []
        with self.path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    data = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise GrantFileError(
                        f"{self.path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(data, dict):
                    raise GrantFileError(f"{self.path}:{lineno} 不是 JSON 对象。")
                try:
                    grants.append(Grant.from_json(data))
                except (GrantError, KeyError, TypeError, ValueError) as exc:
                    raise GrantFileError(
                        f"{self.path}:{lineno} grant 不合法：{exc}"
                    ) from exc
        return tuple(grants)

    def _read_revocations(self, grants: tuple[Grant, ...]) -> None:
        path = self.revocations_path
        if not path.exists():
            return
        known = {grant.grant_id for grant in grants}
        with path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    data = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise GrantFileError(
                        f"{path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(data, dict):
                    raise GrantFileError(f"{path}:{lineno} 不是 JSON 对象。")
                grant_id = data.get("grant_id")
                if not isinstance(grant_id, str) or not grant_id:
                    raise GrantFileError(f"{path}:{lineno} 缺 grant_id。")
                if grant_id not in known:
                    raise GrantFileError(
                        f"{path}:{lineno} 撤销了不存在的 grant {grant_id!r}。"
                    )
                unknown = sorted(set(data) - {"grant_id", "at", "by"})
                if unknown:
                    raise GrantFileError(
                        f"{path}:{lineno} 含未知字段：{', '.join(unknown)}。"
                    )
                if "at" not in data:
                    raise GrantFileError(f"{path}:{lineno} 缺 at。")
                self._revocations.append(dict(data))

    def revocations(self) -> tuple[dict[str, object], ...]:
        return tuple(self._revocations)

    # ------------------------------------------------------------- 写

    def append(self, grant: Grant) -> None:
        """追加一条授权。**不改已有行。**"""
        _append_line(self.path, grant.to_json())

    def revoke(self, grant_id: str, *, at: float, by: str) -> None:
        """追加一条撤销事件。**grant 本身不动。**"""
        _append_line(
            self.revocations_path,
            {"grant_id": grant_id, "at": at, "by": by},
        )
        self._revocations.append({"grant_id": grant_id, "at": at, "by": by})


def _append_line(path: Path, payload: Mapping[str, object]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    line = json.dumps(payload, ensure_ascii=False, sort_keys=True)
    with path.open("a", encoding="utf-8", newline="\n") as handle:
        handle.write(line + "\n")
