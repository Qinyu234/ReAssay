"""机密带（H5）：**读入口上的拒绝范围**，不是第四类权限。

用户 2026-11-02：secret 属于读拒绝；写权限在本地操作侧（web GUI）。

```text
读入口（read / @from / HTTP files / list 不带出正文）
  → SecretScope.covers(path)?
      是 → 显式拒绝 + 留痕（**不落字节**）
      否 → 继续
```

范围是**数据**（路径前缀 / 精确路径）。空范围 = 什么都不挡——机制在，
清单内容由维护者写入（01 §8.10）；本模块不擅自塞 `.env`。

挡不住的面必须显式列出（01 H5 / 04 §7.4），不假装零泄漏。
"""

from __future__ import annotations

from dataclasses import dataclass

from .state import normalize_path

__all__ = [
    "SecretScope",
    "SecretHit",
    "UNBLOCKABLE_SURFACES",
]


#: **本轮仍未挡住的泄漏面。** 命中机密却仍可能带出字节的路径；显式列出，
#: 不是"以后再说"。执行类 / bash 输出在注册表空着时验不全。
UNBLOCKABLE_SURFACES: tuple[str, ...] = (
    "bash_stdout_stderr",  # 执行类未接；一旦有 stdout 必须先过机密再进事实
    "indirect_composite",  # grep -r / 堆栈 / 组合命令（01 §8.11）
    "objects_already_stored",  # 机密字节若已进对象库，历史里仍在（不真删）
)


class SecretHit(Exception):
    """读入口命中机密范围。**调用方不得把 `path` 的正文写进事实或响应。**"""

    def __init__(self, path: str, rule: str) -> None:
        super().__init__(f"机密拒绝：{path}（规则 {rule}）")
        self.path = path
        self.rule = rule
        self.code = "secret"


@dataclass(frozen=True, slots=True)
class SecretScope:
    """机密范围：**数据**。`rules` 是规范化后的路径或前缀。

    - 精确路径：`docs/secrets.md` 只挡这一条；
    - 前缀：`keys/` 或 `keys` 挡其下一切（`keys/a`、`keys/b/c`）。
    """

    rules: tuple[str, ...] = ()

    @classmethod
    def empty(cls) -> SecretScope:
        return cls(())

    @classmethod
    def from_paths(cls, paths: tuple[str, ...] | list[str]) -> SecretScope:
        """从原始路径表构造。**非法路径直接丢掉并……不，非法即拒绝整份。**"""
        normalized: list[str] = []
        for raw in paths:
            value = normalize_path(raw.rstrip("/"))
            if value is None:
                raise ValueError(f"机密规则路径不合法：{raw!r}")
            normalized.append(value)
        # 稳定、去重
        return cls(tuple(sorted(set(normalized))))

    def covers(self, path: str) -> str | None:
        """若命中，返回**匹配到的那条规则**；否则 `None`。"""
        target = normalize_path(path)
        if target is None:
            return None
        for rule in self.rules:
            if target == rule or target.startswith(rule + "/"):
                return rule
        return None

    def check(self, path: str) -> None:
        """命中即抛 `SecretHit`。空范围永不抛。"""
        rule = self.covers(path)
        if rule is not None:
            raise SecretHit(path, rule)

    def to_json(self) -> dict[str, object]:
        return {
            "rules": list(self.rules),
            "unblockable": list(UNBLOCKABLE_SURFACES),
        }
