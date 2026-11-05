"""**闭环的产品入口**：`POST /v1/backtests`。

## 为什么有这份文件

2026-11-04 的死代码扫描（`scripts/dead_code.py`）发现：`fork` / `backtest` /
`emitter` **没有任何产品调用路径**——闭环只能从 Python 里调。

判据（[00-product](../../docs/00-product.md) §9）：
**"这一步是否让闭环更可信或覆盖更广？"** 一条只能从测试里跑通的闭环，
既不可信也没被使用。所以这里钉的是"**从 HTTP 能不能跑完**"。

同时钉住一次改名：旧的 `POST /v1/snapshots/{id}/forks` 其实是**导出**
（git worktree 铺文件，不能继续执行），现在叫 `.../exports`；
`fork` 这个词只指能重跑的那种（H7）。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.api import Api, ApiError
from reassay.kernel.interface import Gateway
from reassay.kernel.session import Source

WHOM = "human:web"
NOW = 1_000_000.0


def _api(tmp_path: Path) -> tuple[Api, Gateway, Path]:
    state = tmp_path / "state"
    gateway = Gateway.open(state_dir=state, paths=("docs",), clock=lambda: NOW)
    from reassay.kernel.grants import Grant

    for capability in ("write", "edit", "insert"):
        gateway.kernel.issue_grant(
            Grant(
                grant_id=f"g-{capability}",
                subject=WHOM,
                capability=capability,
                version=1,
                paths=("docs",),
                issued_by=WHOM,
                issued_at=0.0,
                expires_at=10_000_000_000.0,
            )
        )
    return Api(gateway, state_dir=state, clock=lambda: NOW), gateway, state


def _write(gateway: Gateway, text: str, path: str = "docs/a.md") -> str:
    result = gateway.accept(
        f'write {path} "{text}"', user_id=WHOM, source=Source.HUMAN
    )
    assert result.status.value == "ok", result.detail
    return result.snapshot


def _json(response) -> dict:
    return json.loads(response.body.decode("utf-8"))


def _post(api: Api, path: str, payload: dict) -> dict:
    return _json(
        api.dispatch("POST", path, json.dumps(payload).encode(), subject=WHOM)
    )


# ---------------------------------------------------------------- 闭环


def test_a_backtest_runs_from_snapshot_to_attribution(tmp_path: Path) -> None:
    """**从 HTTP 跑完整个闭环**：快照 → fork → 换工具 → 重跑 → diff → 归因。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "seed\n")

    body = _post(
        api,
        "/v1/backtests",
        {
            "snapshot": base,
            "mode": "explore",
            "commands": ['write docs/new.md "made-by-backtest"'],
            "ticks": 1,
            "swap": {"capability": "write", "replaces": []},
        },
    )

    # **fork 有自己的 manifest**。
    assert body["fork"].startswith("fork-")
    assert body["base_snapshot"] == base
    # **重跑真的改了世界**：diff 里只有那一条。
    assert body["changed"] is True
    assert [change["path"] for change in body["changes"]] == ["docs/new.md"]
    # **归因只能是 attribution**。
    assert body["conclusion"]["claim"] == "attribution"
    assert body["conclusion"]["subject"] == "write"
    assert body["conclusion"]["paths"] == ["docs/new.md"]
    # **换过的工具在报告里看得见**。
    assert "[swapped:write]" in body["results"][0]["detail"]


def test_a_backtest_without_a_swap_still_works(tmp_path: Path) -> None:
    """不换工具也能跑：那就是"原样重跑一遍，看有没有差异"。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "seed\n")
    body = _post(
        api,
        "/v1/backtests",
        {"snapshot": base, "commands": ['write docs/x.md "x"']},
    )
    assert body["changed"] is True
    assert body["conclusion"]["claim"] == "attribution"


def test_a_zero_change_backtest_has_no_conclusion(tmp_path: Path) -> None:
    """没有差异就没有可归因的东西——**不给一个空结论**。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "seed\n")
    body = _post(api, "/v1/backtests", {"snapshot": base, "commands": []})
    assert body["changed"] is False
    assert body["conclusion"] is None


def test_the_parent_repo_is_untouched_by_a_backtest(tmp_path: Path) -> None:
    """**H7**：回测之后父线一个字节不变——这条也是从 HTTP 钉的。"""
    api, gateway, state = _api(tmp_path)
    base = _write(gateway, "seed\n")
    head = gateway.kernel.snapshot.snapshot_id
    forward = state / "forward.jsonl"
    before = forward.read_text(encoding="utf-8")

    _post(api, "/v1/backtests", {"snapshot": base, "commands": ['write docs/z.md "z"']})

    assert gateway.kernel.snapshot.snapshot_id == head
    assert forward.read_text(encoding="utf-8") == before


# ---------------------------------------------------------------- 拒绝


def test_missing_snapshot_is_400(tmp_path: Path) -> None:
    api, _, _ = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST", "/v1/backtests", b'{"commands": []}', subject=WHOM
        )
    assert caught.value.status == 400


def test_an_unknown_mode_is_400(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "s\n")
    with pytest.raises(ApiError, match="mode"):
        _post(api, "/v1/backtests", {"snapshot": base, "mode": "guess"})


def test_replay_plus_a_swap_is_refused(tmp_path: Path) -> None:
    """**replay 不许换工具**（00-product §7.1）——从 HTTP 也挡住。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "s\n")
    with pytest.raises(ApiError) as caught:
        _post(
            api,
            "/v1/backtests",
            {
                "snapshot": base,
                "mode": "replay",
                "commands": ["read docs/a.md"],
                "swap": {"capability": "read"},
            },
        )
    assert caught.value.status == 400
    assert caught.value.code == "swap_failed"


def test_an_unknown_snapshot_is_400(tmp_path: Path) -> None:
    api, _, _ = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        _post(api, "/v1/backtests", {"snapshot": "0" * 32, "commands": []})
    assert caught.value.status == 400
    assert caught.value.code == "fork_failed"


def test_negative_ticks_is_400(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "s\n")
    with pytest.raises(ApiError, match="ticks"):
        _post(api, "/v1/backtests", {"snapshot": base, "commands": [], "ticks": 0})


# ---------------------------------------------------------------- 列表


def test_backtests_are_listed_after_being_run(tmp_path: Path) -> None:
    """`GET /v1/backtests`：这个仓库开过哪些回测。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "s\n")
    empty = _json(api.dispatch("GET", "/v1/backtests", b"", subject=WHOM))
    assert empty["count"] == 0

    _post(api, "/v1/backtests", {"snapshot": base, "commands": []})
    listing = _json(api.dispatch("GET", "/v1/backtests", b"", subject=WHOM))
    assert listing["count"] == 1
    assert listing["backtests"][0]["base_snapshot"] == base


# ---------------------------------------------------------------- 改名：export


def test_the_fork_route_is_a_fork_again_not_an_export(tmp_path: Path) -> None:
    """**`/forks` 与 `/exports` 是两件事**（2026-11-05 恢复）。

    2026-11-04 把旧的那个"铺文件"改名为 `exports`，于是 `/forks` 整个消失了。
    现在 `/forks` 回来了，但它指的是**能继续执行的那种 fork**（H7）：
    建 manifest、有自己的链，父线一个字节不动。细则见
    `test_kernel_rollback_fork.py`；这里只钉"两条路由各行其道"。
    """
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "s\n")
    body = _post(api, f"/v1/snapshots/{base}/forks", {})
    assert body["fork"].startswith("fork-")
    assert body["base_ordinal"] > 0
    # **export 名下的东西没被这条路由弄出来**。
    assert not (gateway.state_dir / "exports").exists()


def test_export_route_exists(tmp_path: Path) -> None:
    """`/exports` 存在且给出清楚的失败理由（这里没装 dulwich 就报 409）。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, "s\n")
    try:
        body = _post(api, f"/v1/snapshots/{base}/exports", {"name": "mine"})
    except ApiError as exc:
        # 没有 git 后端时报 409 export_failed——**不是 404**：路由在。
        assert exc.status == 409
        assert exc.code == "export_failed"
    else:
        assert body["snapshot_id"] == base
