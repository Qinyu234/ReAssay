"""Grant 判定引擎：**Cedar 形状的纯 Python 子集，默认 deny。**

2026-10-29 用户补充：cedarpy 因社区维护与绑定层风险，可能不适合作为默认
路径。本模块因此**不依赖 cedarpy**，实现一个可审阅、可测试的 naive 引擎；
Cedar/OPA 只保留为可替换的语义参照。

它不是完整 Cedar：

- 只有 principal / action / resource / context 四要素；
- 条件只支持少量字段与比较，不实现完整表达式语言；
- 没有形式化验证；schema 校验只检查能力名、版本与路径前缀。

但三条语义照抄：

1. **默认 deny**：没有 permit 就是拒绝；
2. **forbid 覆盖 permit**：任何一条 forbid 命中即拒绝；
3. **模板链接 = 可撤销授权**：一次 `link` 产生一条规则，`unlink` 即撤销。

**这不是授权策略内容。** 谁在什么条件下写规则，仍是 01 §6.3 的未定项；
本模块只提供"规则写出来之后怎么判"。
"""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum

from .grants import CapabilityRegistry, Denied, Denial, Grant, InvalidGrant, UnknownCapability
from .state import normalize_path

__all__ = [
    "PolicyEffect",
    "PolicyRequest",
    "PolicyDecision",
    "ConditionOp",
    "Condition",
    "PolicyRule",
    "PolicyTemplate",
    "PolicySet",
    "PolicyGrantIssuer",
    "PolicyError",
    "PolicySchemaError",
]


class PolicyError(ValueError):
    """策略层错误。**不合法的规则在注册时打回，不等到调用。**"""


class PolicySchemaError(PolicyError):
    """策略引用了未登记的能力/版本，或路径无法规范化。"""


class PolicyEffect(str, Enum):
    PERMIT = "permit"
    FORBID = "forbid"


class ConditionOp(str, Enum):
    EQ = "eq"
    NE = "ne"
    LT = "lt"
    LE = "le"
    GT = "gt"
    GE = "ge"
    PREFIX = "prefix"
    IN = "in"


_OPERATORS = {op.value for op in ConditionOp}
_FIELDS = {
    "subject",
    "capability",
    "version",
    "path",
    "now",
    "snapshot",
    "cost",
    "source",
}


@dataclass(frozen=True, slots=True)
class PolicyRequest:
    """一次判定请求。**输入里没有目标文本。**"""

    subject: str
    capability: str
    version: int
    path: str
    now: float
    snapshot: str | None = None
    cost: int = 0
    source: str = "human"

    def __post_init__(self) -> None:
        if not self.subject:
            raise PolicyError("判定请求必须有主体。")
        if not self.capability:
            raise PolicyError("判定请求必须有能力的名字。")
        if self.version < 1:
            raise PolicyError("能力版本从 1 开始。")
        if self.cost < 0:
            raise PolicyError("调用成本不能为负。")
        normalized = normalize_path(self.path)
        if normalized is None:
            raise PolicyError(f"路径 {self.path!r} 无法规范化。")
        object.__setattr__(self, "path", normalized)

    def value(self, field_name: str) -> object:
        if field_name not in _FIELDS:
            raise PolicyError(f"未知条件字段 {field_name!r}。")
        return getattr(self, field_name)


@dataclass(frozen=True, slots=True)
class Condition:
    """一条简单条件。**只支持可审阅的比较，不嵌入表达式求值器。**"""

    field: str
    op: ConditionOp
    value: object

    def __post_init__(self) -> None:
        if self.field not in _FIELDS:
            raise PolicyError(f"未知条件字段 {self.field!r}。")
        if self.op.value not in _OPERATORS:
            raise PolicyError(f"未知条件操作 {self.op!r}。")

    def matches(self, request: PolicyRequest) -> bool:
        actual = request.value(self.field)
        try:
            return _compare(actual, self.op, self.value)
        except TypeError:
            return False


def _compare(actual: object, op: ConditionOp, expected: object) -> bool:
    if op is ConditionOp.EQ:
        return actual == expected
    if op is ConditionOp.NE:
        return actual != expected
    if op is ConditionOp.PREFIX:
        return isinstance(actual, str) and isinstance(expected, str) and (
            actual == expected or actual.startswith(expected.rstrip("/") + "/")
        )
    if op is ConditionOp.IN:
        return isinstance(expected, (tuple, list, set, frozenset)) and actual in expected
    assert op in (ConditionOp.LT, ConditionOp.LE, ConditionOp.GT, ConditionOp.GE)
    if not isinstance(actual, (int, float)) or not isinstance(expected, (int, float)):
        raise TypeError("大小比较只支持数字")
    if op is ConditionOp.LT:
        return actual < expected
    if op is ConditionOp.LE:
        return actual <= expected
    if op is ConditionOp.GT:
        return actual > expected
    return actual >= expected


@dataclass(frozen=True, slots=True)
class PolicyRule:
    """一条 permit/forbid 规则。**默认 deny 由 PolicySet 提供。**"""

    rule_id: str
    effect: PolicyEffect
    principal: str = "*"
    action: str = "*"
    resource: str = "*"
    conditions: tuple[Condition, ...] = ()
    description: str = ""

    def __post_init__(self) -> None:
        if not self.rule_id:
            raise PolicyError("规则必须有 id。")
        if not self.principal:
            raise PolicyError("principal 不能为空；用 '*' 表示任意主体。")
        if not self.action:
            raise PolicyError("action 不能为空；用 '*' 表示任意能力。")
        if self.action != "*":
            name, _, version = self.action.partition("@")
            if not name:
                raise PolicyError(f"action {self.action!r} 缺少能力名。")
            if version and not version.isdigit():
                raise PolicyError(
                    f"action {self.action!r} 的版本不是整数。"
                )
        if not self.resource:
            raise PolicyError("resource 不能为空；用 '*' 表示任意路径。")
        if self.resource != "*" and normalize_path(self.resource) is None:
            raise PolicyError(f"resource {self.resource!r} 无法规范化。")

    def matches(self, request: PolicyRequest) -> bool:
        if self.principal != "*" and self.principal != request.subject:
            return False
        if not _action_matches(self.action, request):
            return False
        if self.resource != "*":
            normalized = normalize_path(self.resource)
            if normalized is None:
                return False
            if not (
                request.path == normalized
                or request.path.startswith(normalized.rstrip("/") + "/")
            ):
                return False
        return all(condition.matches(request) for condition in self.conditions)


def _action_matches(pattern: str, request: PolicyRequest) -> bool:
    if pattern == "*":
        return True
    name, _, version = pattern.partition("@")
    if name != request.capability:
        return False
    return not version or int(version) == request.version


@dataclass(frozen=True, slots=True)
class PolicyDecision:
    """判定结论 + 理由。**理由可审计，不是一句"没权限"。**"""

    allowed: bool
    reasons: tuple[str, ...]
    matched_rule_ids: tuple[str, ...]
    default_deny: bool = False

    @property
    def kind(self) -> str:
        return "allow" if self.allowed else "deny"


@dataclass(frozen=True, slots=True)
class PolicyTemplate:
    """可链接的模板。**一次链接 = 一次授权；unlink = 撤销。**"""

    template_id: str
    effect: PolicyEffect
    action: str
    resource: str
    conditions: tuple[Condition, ...] = ()
    description: str = ""

    def __post_init__(self) -> None:
        if not self.template_id:
            raise PolicyError("模板必须有 id。")
        if not self.action:
            raise PolicyError("模板必须有 action。")
        if self.action != "*":
            name, _, version = self.action.partition("@")
            if not name or (version and not version.isdigit()):
                raise PolicyError(f"模板 action {self.action!r} 不合法。")
        if self.resource != "*" and normalize_path(self.resource) is None:
            raise PolicyError(f"模板 resource {self.resource!r} 无法规范化。")

    def instantiate(
        self,
        *,
        rule_id: str,
        principal: str,
        resource: str | None = None,
        conditions: tuple[Condition, ...] = (),
    ) -> PolicyRule:
        return PolicyRule(
            rule_id=rule_id,
            effect=self.effect,
            principal=principal,
            action=self.action,
            resource=self.resource if resource is None else resource,
            conditions=self.conditions + conditions,
            description=self.description,
        )


class PolicySet:
    """一组规则。**默认 deny；forbid 覆盖 permit。**"""

    def __init__(self) -> None:
        self._rules: dict[str, PolicyRule] = {}

    def add(self, rule: PolicyRule) -> PolicyRule:
        if rule.rule_id in self._rules:
            raise PolicyError(f"规则 {rule.rule_id!r} 已存在。")
        self._rules[rule.rule_id] = rule
        return rule

    def remove(self, rule_id: str) -> None:
        if rule_id not in self._rules:
            raise PolicyError(f"没有规则 {rule_id!r}。")
        del self._rules[rule_id]

    def link(
        self,
        template: PolicyTemplate,
        *,
        rule_id: str,
        principal: str,
        resource: str | None = None,
        conditions: tuple[Condition, ...] = (),
    ) -> PolicyRule:
        """把模板链接成一条规则。**链接本身不是授权内容。**"""
        return self.add(
            template.instantiate(
                rule_id=rule_id,
                principal=principal,
                resource=resource,
                conditions=conditions,
            )
        )

    def unlink(self, rule_id: str) -> None:
        self.remove(rule_id)

    def rules(self) -> tuple[PolicyRule, ...]:
        return tuple(self._rules[key] for key in sorted(self._rules))

    def decide(self, request: PolicyRequest) -> PolicyDecision:
        permits: list[PolicyRule] = []
        forbids: list[PolicyRule] = []
        for rule in self._rules.values():
            if not rule.matches(request):
                continue
            if rule.effect is PolicyEffect.FORBID:
                forbids.append(rule)
            else:
                permits.append(rule)
        if forbids:
            return PolicyDecision(
                allowed=False,
                reasons=tuple(
                    f"forbid {rule.rule_id}: {rule.description or 'matched'}"
                    for rule in forbids
                ),
                matched_rule_ids=tuple(rule.rule_id for rule in forbids),
            )
        if permits:
            return PolicyDecision(
                allowed=True,
                reasons=tuple(
                    f"permit {rule.rule_id}: {rule.description or 'matched'}"
                    for rule in permits
                ),
                matched_rule_ids=tuple(rule.rule_id for rule in permits),
            )
        return PolicyDecision(
            allowed=False,
            reasons=("default deny: 没有匹配的 permit 规则",),
            matched_rule_ids=(),
            default_deny=True,
        )

    def validate(self, registry: CapabilityRegistry | None = None) -> None:
        """注册期静态校验。**规则引用未登记能力时直接打回。**"""
        for rule in self._rules.values():
            if registry is None or rule.action == "*":
                continue
            name, _, version = rule.action.partition("@")
            try:
                capability = (
                    registry.get(name)
                    if not version
                    else registry.get(name, int(version))
                )
            except (UnknownCapability, ValueError) as exc:
                raise PolicySchemaError(
                    f"规则 {rule.rule_id!r} 引用了未登记的能力 "
                    f"{rule.action!r}。"
                ) from exc
            if not capability.mutates and rule.effect is PolicyEffect.PERMIT:
                raise PolicySchemaError(
                    f"规则 {rule.rule_id!r} 给只读能力 "
                    f"{capability.name!r} 发 permit；只读不需要授权。"
                )


class PolicyGrantIssuer:
    """用策略判定来**显式构造** Grant。**默认 deny；不自动推断。**"""

    def __init__(
        self,
        policy: PolicySet,
        *,
        registry: CapabilityRegistry | None = None,
        issued_by: str = "policy:local",
    ) -> None:
        self._policy = policy
        self._registry = registry
        self._issued_by = issued_by

    @property
    def policy(self) -> PolicySet:
        return self._policy

    def issue(
        self,
        *,
        grant_id: str,
        subject: str,
        capability: str,
        version: int,
        path: str,
        now: float,
        expires_at: float,
        max_cost: int = 0,
        snapshot: str | None = None,
        source: str = "human",
    ) -> Grant:
        decision = self._policy.decide(
            PolicyRequest(
                subject=subject,
                capability=capability,
                version=version,
                path=path,
                now=now,
                snapshot=snapshot,
                cost=max_cost,
                source=source,
            )
        )
        if not decision.allowed:
            raise Denied(
                Denial.NO_GRANT,
                "策略拒绝发 grant：" + "; ".join(decision.reasons),
            )
        if self._registry is not None:
            try:
                registered = self._registry.get(capability, version)
            except UnknownCapability as exc:
                raise InvalidGrant(
                    f"策略允许但能力 {capability}@{version} 未登记。"
                ) from exc
            if not registered.mutates:
                raise InvalidGrant(
                    f"能力 {capability}@{version} 是只读能力，不需要 grant。"
                )
        return Grant(
            grant_id=grant_id,
            subject=subject,
            capability=capability,
            version=version,
            paths=(path,),
            issued_by=self._issued_by,
            issued_at=now,
            expires_at=expires_at,
            max_cost=max_cost,
            snapshot=snapshot,
        )
