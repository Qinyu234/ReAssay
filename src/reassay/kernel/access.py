"""访问令牌：**谁在说话，由服务端决定，不由请求体决定。**

之前 `POST /v1/commands` 的 `user_id` 是客户端自己写的字符串，而服务端只有
**一个** bearer token。于是"授权"防的是不知道 token 的人，**不防同一个进程里
的模型**——它把 `user_id` 写成 `human:web` 就能拿到人类那条 grant。这不是实现
漏洞，是身份缺位：判定层一直假设 `subject` 是可信的。

这个模块只做一件事：把 token 换成 subject，**在请求进来的时候换一次**。

## 抄的是谁

| 做法 | 抄自 |
|---|---|
| 明文只显示一次，库里只存哈希 | GitHub personal access token（`ghp_…` 只在创建页出现一次）、各大云厂商 API key |
| 带前缀，方便扫描与识别 | GitHub（`ghp_` / `github_pat_`）、Stripe（`sk_live_`） |
| 一行一个 token，不删除只追加撤销 | 与 `grants.jsonl` 同一个形状；GitHub 的 token 列表也是"撤销"不是"删除" |
| token 有自己的过期时间 | GitHub PAT 的 expiration |

**没有抄的**：OAuth 的授权码 / 刷新令牌 / scope 协商。这套系统是单机、单用户、
回环地址，那些机制的代价（浏览器跳转、回调地址、客户端注册）换不来任何东西。
`Grant` 已经是 scope；这里只补"谁"。

## 文件形状

`<state>/tokens.jsonl`，一行一个事件，只追加：

```text
{"kind":"token","token_id":"tk_…","name":"web","subject":"human:web",
 "digest":"<sha256 hex>","issued_by":"human:web","issued_at":…,"expires_at":…}
{"kind":"revoke","token_id":"tk_…","at":…,"by":"human:web"}
```

**`digest` 不是明文**：拿到这个文件的人不能冒充别人。明文只在 `issue()` 的返回
值里出现一次，调用方负责在那一次里把它交给使用者。

## 管理权

`human:` 开头的 subject 可以发/撤 token 与 grant；`model:` 不行。这是 01 §6.3
"谁在什么条件下可以发 grant"在这一层的**局部回答**（单机、本地、人坐在机器前），
不是通用策略引擎——通用策略仍然留白，见 `docs/01-requirements.md` §6.3。
"""

from __future__ import annotations

import hashlib
import json
import secrets
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping

__all__ = [
    "TOKEN_PREFIX",
    "ADMIN_PREFIX",
    "TokenError",
    "TokenFileError",
    "AccessToken",
    "TokenLedger",
    "is_administrator",
    "hash_secret",
    "new_secret",
]

#: 前缀让 token 在日志、截图、代码里一眼可认（`ghp_` / `sk_live_` 的同一考虑）。
TOKEN_PREFIX = "rt_"

#: 能发/撤授权的 subject 前缀。**只有人类，模型不在内。**
ADMIN_PREFIX = "human:"

_DEFAULT_TTL = 90 * 24 * 3600.0


class TokenError(Exception):
    """令牌层的错误基类。"""


class TokenFileError(TokenError):
    """`tokens.jsonl` 不合法。**整份拒绝，不跳过坏行。**"""


def new_secret() -> str:
    """一条新明文。**32 字节随机 + 前缀**；`token_urlsafe` 已经够长，不再加盐。"""
    return TOKEN_PREFIX + secrets.token_urlsafe(32)


def hash_secret(secret: str) -> str:
    """明文 → 摘要。**库里只存这个。**"""
    return hashlib.sha256(secret.encode("utf-8")).hexdigest()


def is_administrator(subject: str) -> bool:
    """能不能发授权。**判据只有一条：这是人，不是模型。**"""
    return subject.startswith(ADMIN_PREFIX)


@dataclass(frozen=True, slots=True)
class AccessToken:
    """一条令牌。**没有明文字段，结构上就不可能把它读出来。**"""

    token_id: str
    name: str
    subject: str
    digest: str
    issued_by: str
    issued_at: float
    expires_at: float
    revoked_at: float | None = None

    def __post_init__(self) -> None:
        if not self.token_id:
            raise TokenError("token_id 不能为空。")
        if not self.name or not self.subject or not self.issued_by:
            raise TokenError("name / subject / issued_by 都不能为空。")
        if len(self.digest) != 64:
            raise TokenError("digest 必须是 sha256 的十六进制（64 字符）。")
        if self.expires_at <= self.issued_at:
            raise TokenError("令牌的有效期必须晚于发出时间。")

    def active_at(self, now: float) -> bool:
        if self.revoked_at is not None and self.revoked_at <= now:
            return False
        return now < self.expires_at

    def to_json(self) -> dict[str, object]:
        """落盘形态。**含 digest**——它是这个文件存在的理由。"""
        return {
            "kind": "token",
            "token_id": self.token_id,
            "name": self.name,
            "subject": self.subject,
            "digest": self.digest,
            "issued_by": self.issued_by,
            "issued_at": self.issued_at,
            "expires_at": self.expires_at,
        }

    def to_public_json(self) -> dict[str, object]:
        """线上形态。**没有 digest，也没有明文。**"""
        return {
            "token_id": self.token_id,
            "name": self.name,
            "subject": self.subject,
            "issued_by": self.issued_by,
            "issued_at": self.issued_at,
            "expires_at": self.expires_at,
            "revoked_at": self.revoked_at,
        }

    @classmethod
    def from_json(cls, data: Mapping[str, object]) -> AccessToken:
        required = {
            "token_id",
            "name",
            "subject",
            "digest",
            "issued_by",
            "issued_at",
            "expires_at",
        }
        missing = sorted(required - set(data))
        if missing:
            raise TokenFileError(f"token 缺少字段：{', '.join(missing)}。")
        unknown = sorted(set(data) - required - {"kind"})
        if unknown:
            raise TokenFileError(f"token 含未知字段：{', '.join(unknown)}。")
        return cls(
            token_id=str(data["token_id"]),
            name=str(data["name"]),
            subject=str(data["subject"]),
            digest=str(data["digest"]),
            issued_by=str(data["issued_by"]),
            issued_at=float(str(data["issued_at"])),
            expires_at=float(str(data["expires_at"])),
        )


class TokenLedger:
    """已发令牌的台账。**查找键是摘要，不是明文。**"""

    def __init__(self, path: Path | None = None) -> None:
        self._path = path
        self._rows: dict[str, AccessToken] = {}
        self._by_digest: dict[str, str] = {}
        self._revocations: list[dict[str, object]] = []
        if path is not None and path.exists():
            self._load(path)

    # ------------------------------------------------------------- 查询

    @property
    def path(self) -> Path | None:
        return self._path

    def rows(self) -> tuple[AccessToken, ...]:
        return tuple(self._rows[key] for key in sorted(self._rows))

    def get(self, token_id: str) -> AccessToken:
        found = self._rows.get(token_id)
        if found is None:
            raise TokenError(f"没有令牌 {token_id!r}。")
        return found

    def resolve(self, secret: str, *, now: float) -> AccessToken | None:
        """明文 → 令牌行。**过期、撤销、不认识，三种都返回 `None`。**"""
        token_id = self._by_digest.get(hash_secret(secret))
        if token_id is None:
            return None
        token = self._rows[token_id]
        return token if token.active_at(now) else None

    # ------------------------------------------------------------- 写入

    def issue(
        self,
        *,
        name: str,
        subject: str,
        issued_by: str,
        now: float,
        expires_at: float | None = None,
        token_id: str | None = None,
        secret: str | None = None,
    ) -> tuple[AccessToken, str]:
        """发一条令牌。**返回 `(行, 明文)`；明文只在这里出现一次。**

        `secret` 只给测试与"复用已有令牌"两个场景用：正常调用方不传，
        让这里生成。显式传入时**不检查重复**——摘要碰撞由 `_by_digest` 覆盖。
        """
        if not name.strip():
            raise TokenError("令牌名不能为空。")
        if not subject.strip():
            raise TokenError("令牌必须绑定一个 subject。")
        plain = secret if secret is not None else new_secret()
        digest = hash_secret(plain)
        if digest in self._by_digest:
            raise TokenError("这条明文已经被登记过。")
        token = AccessToken(
            token_id=token_id if token_id is not None else _new_token_id(),
            name=name.strip(),
            subject=subject.strip(),
            digest=digest,
            issued_by=issued_by,
            issued_at=now,
            expires_at=now + _DEFAULT_TTL if expires_at is None else expires_at,
        )
        if token.token_id in self._rows:
            raise TokenError(f"令牌 {token.token_id!r} 已存在。")
        self._append(token.to_json())
        self._rows[token.token_id] = token
        self._by_digest[digest] = token.token_id
        return token, plain

    def revoke(self, token_id: str, *, at: float, by: str) -> AccessToken:
        """撤销。**行不删除，撤销写一条事件。**"""
        token = self.get(token_id)
        if token.revoked_at is not None:
            return token
        self._append({"kind": "revoke", "token_id": token_id, "at": at, "by": by})
        revoked = AccessToken(
            token_id=token.token_id,
            name=token.name,
            subject=token.subject,
            digest=token.digest,
            issued_by=token.issued_by,
            issued_at=token.issued_at,
            expires_at=token.expires_at,
            revoked_at=at,
        )
        self._rows[token_id] = revoked
        return revoked

    # ------------------------------------------------------------- 内部

    def _append(self, row: Mapping[str, object]) -> None:
        if self._path is None:
            return
        self._path.parent.mkdir(parents=True, exist_ok=True)
        line = json.dumps(row, ensure_ascii=False, sort_keys=True)
        with self._path.open("a", encoding="utf-8", newline="\n") as handle:
            handle.write(line + "\n")

    def _load(self, path: Path) -> None:
        text = path.read_text(encoding="utf-8")
        for lineno, raw in enumerate(text.splitlines(), start=1):
            if not raw.strip():
                continue
            try:
                data = json.loads(raw)
            except json.JSONDecodeError as exc:
                raise TokenFileError(f"{path}:{lineno} 不是 JSON：{exc}") from exc
            if not isinstance(data, dict):
                raise TokenFileError(f"{path}:{lineno} 不是 JSON 对象。")
            kind = data.get("kind", "token")
            if kind == "token":
                token = AccessToken.from_json(data)
                if token.token_id in self._rows:
                    raise TokenFileError(
                        f"{path}:{lineno} 重复的 token_id {token.token_id!r}。"
                    )
                self._rows[token.token_id] = token
                self._by_digest[token.digest] = token.token_id
            elif kind == "revoke":
                token_id = str(data.get("token_id", ""))
                at = float(str(data.get("at", 0)))
                if token_id not in self._rows:
                    raise TokenFileError(
                        f"{path}:{lineno} 撤销了不存在的令牌 {token_id!r}。"
                    )
                current = self._rows[token_id]
                self._rows[token_id] = AccessToken(
                    token_id=current.token_id,
                    name=current.name,
                    subject=current.subject,
                    digest=current.digest,
                    issued_by=current.issued_by,
                    issued_at=current.issued_at,
                    expires_at=current.expires_at,
                    revoked_at=at,
                )
                self._revocations.append(dict(data))
            else:
                raise TokenFileError(f"{path}:{lineno} 未知的 kind {kind!r}。")


def _new_token_id() -> str:
    return "tk_" + secrets.token_hex(8)
