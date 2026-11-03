"""身份与授权管理：**谁在说话由令牌决定；谁能发授权由"是不是人"决定。**

这一轮补的是产品缺口的头两件（2026-11-03）：

1. **身份**——`user_id` 以前是请求体里的自称，现在由 `server.py` 从 bearer
   token 查出来，`Api` 只认那一个；body 里写别的就 403。
2. **发放**——grant 以前只能手写 `grants.jsonl`，现在有
   `GET/POST /v1/grants`、`POST /v1/grants/<id>/revoke`；发和撤都追加到文件，
   并且各留一条 `FactKind.AUTHORIZATION` 事实。

抄的形状见 `kernel/access.py` 的模块注释（GitHub PAT 的"明文只出现一次"、
`ghp_` 式前缀、撤销而非删除）。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.access import (
    TokenError,
    TokenFileError,
    TokenLedger,
    hash_secret,
    is_administrator,
    new_secret,
)
from reassay.kernel.api import Api, ApiError
from reassay.kernel.grants import GrantFileError, GrantLog, UnknownCapability
from reassay.kernel.interface import Gateway

# ---------------------------------------------------------------- 令牌本体


def test_secret_is_shown_once_and_only_the_digest_is_stored(
    tmp_path: Path,
) -> None:
    ledger = TokenLedger(tmp_path / "tokens.jsonl")
    token, secret = ledger.issue(
        name="web", subject="human:web", issued_by="human:web", now=100.0
    )

    assert secret.startswith("rt_")
    assert token.digest == hash_secret(secret)
    row = json.loads((tmp_path / "tokens.jsonl").read_text(encoding="utf-8"))
    assert row["digest"] == hash_secret(secret)
    assert secret not in (tmp_path / "tokens.jsonl").read_text(encoding="utf-8")
    assert "digest" not in token.to_public_json()


def test_reload_resolves_the_same_secret(tmp_path: Path) -> None:
    path = tmp_path / "tokens.jsonl"
    first = TokenLedger(path)
    token, secret = first.issue(
        name="web", subject="human:web", issued_by="human:web", now=100.0
    )

    again = TokenLedger(path)

    resolved = again.resolve(secret, now=200.0)
    assert resolved is not None
    assert resolved.token_id == token.token_id
    assert resolved.subject == "human:web"


def test_unknown_expired_and_revoked_secrets_resolve_to_none(
    tmp_path: Path,
) -> None:
    ledger = TokenLedger(tmp_path / "tokens.jsonl")
    token, secret = ledger.issue(
        name="short",
        subject="model:planner",
        issued_by="human:web",
        now=100.0,
        expires_at=200.0,
    )

    assert ledger.resolve("rt_nope", now=150.0) is None
    assert ledger.resolve(secret, now=150.0) is not None
    assert ledger.resolve(secret, now=200.0) is None  # 到期

    # 撤销之后才算失效；撤销时刻之前的历史调用仍可核验（同 grant 的口径）。
    ledger.revoke(token.token_id, at=160.0, by="human:web")
    assert ledger.resolve(secret, now=150.0) is not None
    assert ledger.resolve(secret, now=170.0) is None


def test_revocation_is_an_appended_event_not_a_deleted_row(
    tmp_path: Path,
) -> None:
    path = tmp_path / "tokens.jsonl"
    ledger = TokenLedger(path)
    token, _ = ledger.issue(
        name="web", subject="human:web", issued_by="human:web", now=100.0
    )

    ledger.revoke(token.token_id, at=200.0, by="human:web")

    lines = [
        json.loads(line)
        for line in path.read_text(encoding="utf-8").splitlines()
        if line.strip()
    ]
    assert [line["kind"] for line in lines] == ["token", "revoke"]
    assert TokenLedger(path).get(token.token_id).revoked_at == 200.0


def test_empty_name_or_subject_is_rejected(tmp_path: Path) -> None:
    ledger = TokenLedger(tmp_path / "tokens.jsonl")

    with pytest.raises(TokenError):
        ledger.issue(name=" ", subject="human:web", issued_by="h", now=1.0)
    with pytest.raises(TokenError):
        ledger.issue(name="web", subject=" ", issued_by="h", now=1.0)
    path = tmp_path / "broken.jsonl"
    path.write_text('{"kind":"token"}\n', encoding="utf-8")
    with pytest.raises(TokenFileError):
        TokenLedger(path)


def test_only_humans_administer() -> None:
    assert is_administrator("human:web")
    assert is_administrator("human:alice")
    assert not is_administrator("model:planner")
    assert not is_administrator("")
    assert new_secret() != new_secret()


# ---------------------------------------------------------------- 授权文件


def _gateway(tmp_path: Path) -> Gateway:
    return Gateway.open(state_dir=tmp_path, paths=("docs/",))


def test_issue_grant_appends_and_reloads(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)

    grant = gateway.issue_grant(
        subject="model:planner",
        capability="write",
        paths=("docs/",),
        issued_by="human:web",
        expires_in=3600.0,
    )

    lines = (tmp_path / "grants.jsonl").read_text(encoding="utf-8").splitlines()
    assert json.loads(lines[-1])["grant_id"] == grant.grant_id

    again = _gateway(tmp_path)
    rows = {row.grant_id: row for row in again.grants()}
    assert grant.grant_id in rows
    assert rows[grant.grant_id].subject == "model:planner"
    assert rows[grant.grant_id].active is True


def test_revoke_grant_writes_a_revocation_and_survives_reload(
    tmp_path: Path,
) -> None:
    gateway = _gateway(tmp_path)
    grant = gateway.issue_grant(
        subject="model:planner",
        capability="write",
        paths=("docs/",),
        issued_by="human:web",
        expires_in=3600.0,
    )

    gateway.revoke_grant(grant.grant_id, by="human:web")

    revocations = (tmp_path / "revocations.jsonl").read_text(
        encoding="utf-8"
    ).splitlines()
    assert json.loads(revocations[-1])["grant_id"] == grant.grant_id

    again = _gateway(tmp_path)
    row = {row.grant_id: row for row in again.grants()}[grant.grant_id]
    assert row.revoked_at is not None
    assert row.active is False


def test_issuing_an_unknown_capability_is_rejected(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)

    with pytest.raises(UnknownCapability):
        gateway.issue_grant(
            subject="model:planner",
            capability="fly",
            paths=("docs/",),
            issued_by="human:web",
        )


def test_issuing_a_read_only_capability_is_rejected(tmp_path: Path) -> None:
    gateway = _gateway(tmp_path)

    with pytest.raises(ValueError):
        gateway.issue_grant(
            subject="model:planner",
            capability="read",
            paths=("docs/",),
            issued_by="human:web",
        )


def test_grant_issue_and_revoke_leave_authorization_facts(
    tmp_path: Path,
) -> None:
    gateway = _gateway(tmp_path)
    grant = gateway.issue_grant(
        subject="model:planner",
        capability="write",
        paths=("docs/",),
        issued_by="human:web",
        expires_in=3600.0,
    )
    gateway.revoke_grant(grant.grant_id, by="human:web")

    audit = [
        fact
        for fact in gateway.view().facts
        if fact.kind == "authorization" and grant.grant_id in fact.payload
    ]
    actions = [json.loads(fact.payload)["action"] for fact in audit]
    assert actions == ["issue", "revoke"]


def test_grants_file_with_a_broken_revocation_is_refused(
    tmp_path: Path,
) -> None:
    _gateway(tmp_path).issue_grant(
        subject="model:planner",
        capability="write",
        paths=("docs/",),
        issued_by="human:web",
        expires_in=3600.0,
    )
    (tmp_path / "revocations.jsonl").write_text(
        '{"grant_id": "g-nope", "at": 1.0}\n', encoding="utf-8"
    )

    with pytest.raises(GrantFileError):
        _gateway(tmp_path)


def test_grant_log_loads_grants_then_revocations(tmp_path: Path) -> None:
    log = GrantLog(tmp_path / "grants.jsonl")
    assert log.load() == ()
