"""授权管理 API：**发/撤授权与令牌，且模型不能给自己扩权。**

判据（2026-11-03 用户："说白了就是权限"）：

- 发/撤只有 `human:` 可以——`model:` 来的请求是 403，不是"静默忽略"；
- 发出去的东西是**数据**：追加到文件，重启后还在，撤销是新增一条事件；
- 请求体里的 `user_id` 若与令牌的 subject 不一致，是冒充，403。

这一层不测 HTTP 传输（那是 `test_kernel_server.py`），只测路由与判定。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.access import TokenLedger
from reassay.kernel.api import Api, ApiError
from reassay.kernel.interface import Gateway


def _api(tmp_path: Path) -> Api:
    clock = lambda: 1000.0  # noqa: E731 - 固定时钟，断言好写
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",), clock=clock)
    tokens = TokenLedger(tmp_path / "tokens.jsonl")
    return Api(
        gateway,
        state_dir=tmp_path,
        tokens=tokens,
        clock=clock,
    )


def _grant_body(**over: object) -> bytes:
    payload: dict[str, object] = {
        "subject": "model:planner",
        "capability": "write",
        "paths": ["docs/"],
        "hours": 1,
    }
    payload.update(over)
    return json.dumps(payload).encode("utf-8")


def _json(response: object) -> dict[str, object]:
    assert hasattr(response, "body")
    return json.loads(getattr(response, "body"))


# ---------------------------------------------------------------- 我是谁


def test_me_reports_the_token_subject_and_whether_it_administers(
    tmp_path: Path,
) -> None:
    api = _api(tmp_path)

    human = _json(api.dispatch("GET", "/v1/me", b"", subject="human:web"))
    model = _json(api.dispatch("GET", "/v1/me", b"", subject="model:planner"))

    assert human == {"subject": "human:web", "administrator": True}
    assert model == {"subject": "model:planner", "administrator": False}


# ---------------------------------------------------------------- 授权


def test_a_model_cannot_issue_grants(tmp_path: Path) -> None:
    api = _api(tmp_path)

    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST", "/v1/grants", _grant_body(), subject="model:planner"
        )

    assert caught.value.status == 403
    assert caught.value.code == "not_an_administrator"
    assert not (tmp_path / "grants.jsonl").exists()


def test_a_human_issues_and_the_table_shows_it_active(
    tmp_path: Path,
) -> None:
    api = _api(tmp_path)

    created = api.dispatch(
        "POST", "/v1/grants", _grant_body(), subject="human:web"
    )
    assert created.status == 201
    body = _json(created)
    grant_id = body["grant_id"]
    assert body["subject"] == "model:planner"
    assert body["active"] is True
    assert body["issued_by"] == "human:web"

    listed = _json(api.dispatch("GET", "/v1/grants", b"", subject="human:web"))
    assert listed["count"] == 1
    assert listed["grants"][0]["grant_id"] == grant_id


def test_a_revoked_grant_stays_in_the_table_and_reports_inactive(
    tmp_path: Path,
) -> None:
    api = _api(tmp_path)
    grant_id = _json(
        api.dispatch("POST", "/v1/grants", _grant_body(), subject="human:web")
    )["grant_id"]

    revoked = api.dispatch(
        "POST", f"/v1/grants/{grant_id}/revoke", b"", subject="human:web"
    )

    assert revoked.status == 200
    row = _json(revoked)
    assert row["grant_id"] == grant_id
    assert row["active"] is False
    assert row["revoked_at"] == 1000.0


def test_a_model_cannot_revoke_a_grant(tmp_path: Path) -> None:
    api = _api(tmp_path)
    grant_id = _json(
        api.dispatch("POST", "/v1/grants", _grant_body(), subject="human:web")
    )["grant_id"]

    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST",
            f"/v1/grants/{grant_id}/revoke",
            b"",
            subject="model:planner",
        )
    assert caught.value.status == 403


def test_revoking_an_unknown_grant_is_404(tmp_path: Path) -> None:
    api = _api(tmp_path)

    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST", "/v1/grants/g-nope/revoke", b"", subject="human:web"
        )
    assert caught.value.status == 404


def test_unknown_capability_is_404_and_bad_paths_are_400(
    tmp_path: Path,
) -> None:
    api = _api(tmp_path)

    with pytest.raises(ApiError) as unknown:
        api.dispatch(
            "POST", "/v1/grants", _grant_body(capability="fly"), subject="human:web"
        )
    assert unknown.value.status == 404
    assert unknown.value.code == "unknown_capability"

    with pytest.raises(ApiError) as bad:
        api.dispatch(
            "POST", "/v1/grants", _grant_body(paths=[]), subject="human:web"
        )
    assert bad.value.status == 400
    assert bad.value.code == "invalid_request"


def test_an_issued_grant_actually_authorises_the_model(tmp_path: Path) -> None:
    """**端到端**：发完 grant，同一个 `Gateway` 就认这条授权。"""
    api = _api(tmp_path)
    api.dispatch("POST", "/v1/grants", _grant_body(), subject="human:web")

    result = api.dispatch(
        "POST",
        "/v1/commands",
        json.dumps({"command": 'write docs/a.md "hi"'}).encode("utf-8"),
        subject="model:planner",
    )

    assert result.status == 200
    assert _json(result)["status"] == "ok"


# ---------------------------------------------------------------- 令牌


def test_a_human_mints_a_token_and_sees_the_secret_once(
    tmp_path: Path,
) -> None:
    api = _api(tmp_path)

    created = api.dispatch(
        "POST",
        "/v1/tokens",
        json.dumps({"name": "planner", "subject": "model:planner"}).encode("utf-8"),
        subject="human:web",
    )

    assert created.status == 201
    body = _json(created)
    assert body["secret"].startswith("rt_")
    assert body["token"]["subject"] == "model:planner"

    listed = _json(api.dispatch("GET", "/v1/tokens", b"", subject="human:web"))
    assert listed["count"] == 1
    assert "secret" not in listed["tokens"][0]
    assert "digest" not in listed["tokens"][0]


def test_a_model_cannot_mint_or_list_tokens(tmp_path: Path) -> None:
    api = _api(tmp_path)

    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST",
            "/v1/tokens",
            json.dumps({"name": "x", "subject": "model:x"}).encode("utf-8"),
            subject="model:planner",
        )
    assert caught.value.status == 403

    with pytest.raises(ApiError) as listing:
        api.dispatch("GET", "/v1/tokens", b"", subject="model:planner")
    assert listing.value.status == 403


def test_a_revoked_token_cannot_be_used_again(tmp_path: Path) -> None:
    api = _api(tmp_path)
    body = _json(
        api.dispatch(
            "POST",
            "/v1/tokens",
            json.dumps({"name": "planner", "subject": "model:planner"}).encode(
                "utf-8"
            ),
            subject="human:web",
        )
    )
    token_id = body["token"]["token_id"]

    api.dispatch("POST", f"/v1/tokens/{token_id}/revoke", b"", subject="human:web")

    ledger = TokenLedger(tmp_path / "tokens.jsonl")
    assert ledger.resolve(str(body["secret"]), now=1000.0) is None
    assert ledger.get(str(token_id)).revoked_at == 1000.0


def test_without_a_token_ledger_the_endpoints_are_503(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    api = Api(gateway, state_dir=tmp_path)

    with pytest.raises(ApiError) as caught:
        api.dispatch("GET", "/v1/tokens", b"", subject="human:web")
    assert caught.value.status == 503


# ---------------------------------------------------------------- 冒充


def test_a_body_that_claims_another_subject_is_403(tmp_path: Path) -> None:
    api = _api(tmp_path)
    api.dispatch("POST", "/v1/grants", _grant_body(), subject="human:web")

    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST",
            "/v1/commands",
            json.dumps(
                {"user_id": "human:web", "command": 'write docs/a.md "x"'}
            ).encode("utf-8"),
            subject="model:planner",
        )

    assert caught.value.status == 403
    assert caught.value.code == "subject_mismatch"


def test_the_body_may_restate_its_own_subject(tmp_path: Path) -> None:
    api = _api(tmp_path)
    api.dispatch("POST", "/v1/grants", _grant_body(), subject="human:web")

    result = api.dispatch(
        "POST",
        "/v1/commands",
        json.dumps(
            {"user_id": "model:planner", "command": 'write docs/a.md "x"'}
        ).encode("utf-8"),
        subject="model:planner",
    )

    assert _json(result)["status"] == "ok"


# ---------------------------------------------------------------- 审批


def test_a_denied_write_shows_up_in_the_approval_queue(
    tmp_path: Path,
) -> None:
    api = _api(tmp_path)

    result = api.dispatch(
        "POST",
        "/v1/commands",
        json.dumps({"command": 'write docs/a.md "x"'}).encode("utf-8"),
        subject="model:planner",
    )
    body = _json(result)
    assert body["status"] == "denied"
    assert body["approval_id"].startswith("ap_")

    listed = _json(
        api.dispatch("GET", "/v1/approvals", b"", subject="human:web")
    )
    assert listed["count"] == 1
    assert listed["approvals"][0]["state"] == "pending"
    assert listed["approvals"][0]["command"] == 'write docs/a.md "x"'


def test_a_model_only_sees_its_own_approvals(tmp_path: Path) -> None:
    api = _api(tmp_path)
    api.dispatch(
        "POST",
        "/v1/commands",
        json.dumps({"command": 'write docs/a.md "x"'}).encode("utf-8"),
        subject="model:planner",
    )

    listed = _json(
        api.dispatch("GET", "/v1/approvals", b"", subject="model:other")
    )

    assert listed["count"] == 0


def test_only_a_human_decides_and_self_review_is_refused(tmp_path: Path) -> None:
    api = _api(tmp_path)
    approval_id = _json(
        api.dispatch(
            "POST",
            "/v1/commands",
            json.dumps({"command": 'write docs/a.md "x"'}).encode("utf-8"),
            subject="model:planner",
        )
    )["approval_id"]

    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST",
            f"/v1/approvals/{approval_id}/decide",
            json.dumps({"decision": "approved"}).encode("utf-8"),
            subject="model:planner",
        )
    assert caught.value.status == 403


def test_approve_then_resume_runs_the_stored_command(tmp_path: Path) -> None:
    api = _api(tmp_path)
    approval_id = _json(
        api.dispatch(
            "POST",
            "/v1/commands",
            json.dumps({"command": 'write docs/a.md "x"'}).encode("utf-8"),
            subject="model:planner",
        )
    )["approval_id"]

    decided = api.dispatch(
        "POST",
        f"/v1/approvals/{approval_id}/decide",
        json.dumps({"decision": "approved", "comment": "ok"}).encode("utf-8"),
        subject="human:web",
    )
    assert decided.status == 200
    assert _json(decided)["state"] == "approved"

    resumed = api.dispatch(
        "POST", f"/v1/approvals/{approval_id}/resume", b"", subject="human:web"
    )
    assert resumed.status == 200
    body = _json(resumed)
    assert body["status"] == "ok"
    assert body["approval_id"] == approval_id

    again = api.dispatch(
        "POST", f"/v1/approvals/{approval_id}/resume", b"", subject="human:web"
    )
    assert again.status == 400


def test_a_stranger_cannot_resume_someone_elses_approval(
    tmp_path: Path,
) -> None:
    api = _api(tmp_path)
    approval_id = _json(
        api.dispatch(
            "POST",
            "/v1/commands",
            json.dumps({"command": 'write docs/a.md "x"'}).encode("utf-8"),
            subject="model:planner",
        )
    )["approval_id"]
    api.dispatch(
        "POST",
        f"/v1/approvals/{approval_id}/decide",
        json.dumps({"decision": "approved"}).encode("utf-8"),
        subject="human:web",
    )

    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST",
            f"/v1/approvals/{approval_id}/resume",
            b"",
            subject="model:other",
        )
    assert caught.value.status == 403


# ------------------------------------------------- 收件箱（`/assay` 的待我决定）


def _pending(api: Api, command: str) -> str:
    """让模型发一条没有授权的指令 → 拿回审批单 id（状态是 pending）。"""
    approval_id = _json(
        api.dispatch(
            "POST",
            "/v1/commands",
            json.dumps({"command": command}).encode("utf-8"),
            subject="model:planner",
        )
    )["approval_id"]
    assert isinstance(approval_id, str) and approval_id.startswith("ap_")
    return approval_id


def test_the_pending_filter_is_what_the_inbox_asks_for(tmp_path: Path) -> None:
    """**`/assay` 的"待我决定"只问 `state=pending`。**

    这一条钉的是那个过滤的口径：`approved` 还在队列里（`open` 会带它），
    但它已经不是"在等我"了——它等的是有人按 Run once。
    """
    api = _api(tmp_path)
    still_waiting = _pending(api, 'write docs/a.md "x"')
    decided = _pending(api, 'write docs/b.md "y"')
    api.dispatch(
        "POST",
        f"/v1/approvals/{decided}/decide",
        json.dumps({"decision": "approved", "comment": "ok"}).encode("utf-8"),
        subject="human:web",
    )

    pending = _json(
        api.dispatch("GET", "/v1/approvals?state=pending", b"", subject="human:web")
    )
    open_ = _json(
        api.dispatch("GET", "/v1/approvals?state=open", b"", subject="human:web")
    )

    assert [row["approval_id"] for row in pending["approvals"]] == [still_waiting]
    assert {row["approval_id"] for row in open_["approvals"]} == {
        still_waiting,
        decided,
    }


def test_a_pending_row_carries_everything_the_card_shows(tmp_path: Path) -> None:
    """**卡片要的五个字段全在列表里**：指令原文、能力、目标、申请人、到期时刻。

    缺任何一个，前端就得再问一次后端——那是不想加的额外请求。
    """
    api = _api(tmp_path)
    approval_id = _pending(api, 'write docs/a.md "x"')

    listed = _json(
        api.dispatch("GET", "/v1/approvals?state=pending", b"", subject="human:web")
    )
    row = listed["approvals"][0]

    assert row["approval_id"] == approval_id
    assert row["command"] == 'write docs/a.md "x"'
    assert row["capability"] == "write"
    assert row["target"] == "docs/a.md"
    assert row["subject"] == "model:planner"
    assert row["state"] == "pending"
    # 倒计时 = `expires_at - now`，两边都得有数值才能算。
    assert isinstance(row["expires_at"], (int, float))
    assert row["expires_at"] > row["requested_at"]


def test_the_inbox_can_decide_with_a_comment(tmp_path: Path) -> None:
    """界面上"批/拒"按钮就是这一条：`decide` 带 `comment`，从 pending 出去。"""
    api = _api(tmp_path)
    approval_id = _pending(api, "delete_path docs/a.md")

    denied = _json(
        api.dispatch(
            "POST",
            f"/v1/approvals/{approval_id}/decide",
            json.dumps({"decision": "denied", "comment": "别删这个"}).encode("utf-8"),
            subject="human:web",
        )
    )

    assert denied["state"] == "denied"
    assert denied["comment"] == "别删这个"
    assert denied["decided_by"] == "human:web"
    # 拒了就不在"待我决定"里了。
    listed = _json(
        api.dispatch("GET", "/v1/approvals?state=pending", b"", subject="human:web")
    )
    assert listed["count"] == 0


def test_the_judgement_is_written_down_not_just_acted_on(tmp_path: Path) -> None:
    """**理由必须落盘**（2026-11-05 人类：CIEL 的 authorization constraint，判定者是人）。

    CIEL 里一次"干预值不值得"的判断要有证据。落在本仓库就是：单子里写着
    **为什么来问**（`reason`：哪条判据挡下的），决定里写着**凭什么批/拒**
    （`comment`），两者都追加在 `approvals.jsonl` 里，`export` 能带走。

    这条钉的是"两者都在"，而不是"接口接受 comment"——后者不落盘也照样 200。
    """
    api = _api(tmp_path)
    approval_id = _pending(api, "delete_path docs/a.md")

    asked = _json(
        api.dispatch("GET", "/v1/approvals?state=pending", b"", subject="human:web")
    )["approvals"][0]
    # 为什么来问：没有覆盖这次调用的授权（`no_grant`）——判定人要知道是哪条判据挡的。
    assert asked["reason"].strip() != ""
    assert "no_grant" in asked["reason"]
    # 判定要引用得上的东西：操作是 `delete_path`，路径是 `docs/a.md`。
    assert asked["capability"] == "delete_path"
    assert asked["target"] == "docs/a.md"

    api.dispatch(
        "POST",
        f"/v1/approvals/{approval_id}/decide",
        json.dumps(
            {"decision": "approved", "comment": "确认是过期草稿，可以删"}
        ).encode("utf-8"),
        subject="human:web",
    )

    rows = [
        json.loads(line)
        for line in (tmp_path / "approvals.jsonl").read_text(encoding="utf-8").splitlines()
        if line.strip()
    ]
    decided = [row for row in rows if row["kind"] == "decided"]
    assert len(decided) == 1
    assert decided[0]["approval_id"] == approval_id
    assert decided[0]["comment"] == "确认是过期草稿，可以删"
    assert decided[0]["decided_by"] == "human:web"
