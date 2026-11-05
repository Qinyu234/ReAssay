"""**回滚 = 从这一拍 fork 一条新线。** 钉的是 `POST /v1/snapshots/{id}/forks`。

## 为什么这条要单独钉

[00-product](../../docs/00-product.md) §4 第 3 条是**底线**：append-only、内容寻址、
用户能带走。所以"回滚"在这个产品里不能是"把链改回旧内容"——那会让所有基于
旧快照的结论失效，而且已经写出去的字节被改掉，"内容地址即校验"就不成立了。

做法只有一种：

```text
父线  …… → 拍 k → 拍 k+1 → 拍 k+2      （一个字节都不动）
             └→ forks/<name>/   新线从拍 k 继续
```

这条判据在代码里必须是**可验证的**，不是注释。所以下面每一个测试都回答
"父线到底动没动"或者"失败说清楚了没有"，而不是"调用返回 200"。

## 三态

请求失败必须说清原因（400 / 404 / 409），**不能用空结果冒充成功**。
"""

from __future__ import annotations

import json
from pathlib import Path
from typing import Any

import pytest

from reassay.kernel.api import Api, ApiError
from reassay.kernel.backtest import open_fork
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
    snapshot: str = result.snapshot
    return snapshot


def _json(response: Any) -> dict[str, Any]:
    parsed: dict[str, Any] = json.loads(response.body.decode("utf-8"))
    return parsed


def _fork(api: Api, snapshot_id: str, payload: dict[str, Any]) -> dict[str, Any]:
    return _json(
        api.dispatch(
            "POST",
            f"/v1/snapshots/{snapshot_id}/forks",
            json.dumps(payload).encode(),
            subject=WHOM,
        )
    )


# ---------------------------------------------------------------- 主路径


def test_a_fork_names_the_branch_and_the_seed_snapshot(tmp_path: Path) -> None:
    """回滚的产物是**一份看得见的坐标**：名字、目录、分叉点、那里的链头。"""
    api, gateway, _ = _api(tmp_path)
    first = _write(gateway, "one\n")
    _write(gateway, "two\n")

    body = _fork(api, first, {"name": "rollback-1"})

    assert body["fork"] == "rollback-1"
    assert body["base_snapshot"] == first
    assert body["base_ordinal"] > 0
    assert str(body["path"]).endswith("rollback-1")
    assert Path(str(body["path"])).is_dir()
    # **链头就是分叉点**：新线还没写过东西，不该编一个"结果快照"出来。
    assert body["snapshot"] == first
    assert body["ordinal"] == body["base_ordinal"]


def test_the_parent_still_ends_where_it_ended(tmp_path: Path) -> None:
    """**H7 / §4.3**：fork 之后父线的链头与两张表一个字节都没变。"""
    api, gateway, state = _api(tmp_path)
    first = _write(gateway, "one\n")
    _write(gateway, "two\n")
    head = gateway.kernel.snapshot.snapshot_id
    forward = (state / "forward.jsonl").read_text(encoding="utf-8")
    reverse = (state / "reverse.jsonl").read_text(encoding="utf-8")

    _fork(api, first, {"name": "untouched"})

    assert gateway.kernel.snapshot.snapshot_id == head
    assert (state / "forward.jsonl").read_text(encoding="utf-8") == forward
    assert (state / "reverse.jsonl").read_text(encoding="utf-8") == reverse


def test_the_fork_carries_the_target_snapshot_files(tmp_path: Path) -> None:
    """"回到那一拍"的意思是：**那棵树的文件就是拍 k 的样子**，不是链尾的样子。

    打开它用 `backtest.open_fork`（能继续执行的那个入口），但换一个名字——
    要与上面那条树分开，才能证明**内容来自分叉点**，而不是"当前链尾"。
    """
    api, gateway, _ = _api(tmp_path)
    first = _write(gateway, "one\n")
    _write(gateway, "two\n")

    _fork(api, first, {"name": "at-first"})
    forked = open_fork(
        parent=gateway, snapshot_id=first, name="at-first-copy", clock=lambda: NOW
    )
    assert forked.gateway.kernel.workspace.read("docs/a.md").data == b"one\n"
    # **父线仍然是链尾那一份**：fork 没有把它拖回去。
    assert gateway.kernel.workspace.read("docs/a.md").data == b"two\n"
    assert (forked.state_dir / "manifest.json").is_file()


def test_the_fork_can_continue_running(tmp_path: Path) -> None:
    """这是**能继续执行**的那种 fork：它自己的链在自己的目录里。

    真的往下跑属于回测（`/v1/backtests` 与 `Backtest.rerun`），不在回滚的
    责任范围里。回滚只负责"线在这里，而且它是完整的一棵树"。
    """
    api, gateway, _ = _api(tmp_path)
    first = _write(gateway, "one\n")
    _write(gateway, "two\n")

    body = _fork(api, first, {"name": "continue"})
    root = Path(str(body["path"]))
    assert (root / "manifest.json").is_file()
    assert (root / "snapshots.jsonl").is_file()
    assert (root / "objects").is_dir()
    # **目录分开**：新线不是在父线目录里继续写。
    assert root.parent == (gateway.state_dir / "forks").resolve()
    assert root != gateway.state_dir.resolve()


# ---------------------------------------------------------------- 名字与冲突


def test_a_name_with_a_path_separator_is_400(tmp_path: Path) -> None:
    """名字不能把树建到 `forks/` 外面。**400 说清楚，不是 500。**"""
    api, gateway, _ = _api(tmp_path)
    seed = _write(gateway, "s\n")
    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST",
            f"/v1/snapshots/{seed}/forks",
            b'{"name": "../escape"}',
            subject=WHOM,
        )
    assert caught.value.status == 400
    assert caught.value.code == "invalid_fork_name"


def test_a_name_that_already_exists_is_refused(tmp_path: Path) -> None:
    """同名不算"新建一条线"：那会把两条实验合成一条（fork 名带随机后缀就是为此）。"""
    api, gateway, _ = _api(tmp_path)
    seed = _write(gateway, "s\n")
    _fork(api, seed, {"name": "twice"})
    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST",
            f"/v1/snapshots/{seed}/forks",
            b'{"name": "twice"}',
            subject=WHOM,
        )
    assert caught.value.status == 400
    assert caught.value.code == "invalid_fork_name"


def test_an_empty_name_gets_a_random_one(tmp_path: Path) -> None:
    """不填名字 = 自动起名。**它仍然是一条真线**，不是空结果。"""
    api, gateway, _ = _api(tmp_path)
    seed = _write(gateway, "s\n")
    body = _fork(api, seed, {})
    assert str(body["fork"]).startswith("fork-")
    assert body["base_snapshot"] == seed


def test_a_name_that_is_not_a_string_is_400(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    seed = _write(gateway, "s\n")
    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST",
            f"/v1/snapshots/{seed}/forks",
            b'{"name": 3}',
            subject=WHOM,
        )
    assert caught.value.status == 400
    assert caught.value.code == "invalid_request"


# ---------------------------------------------------------------- 失败三态


def test_an_unknown_snapshot_is_404_with_a_reason(tmp_path: Path) -> None:
    """种子快照不在链上 ⇒ **404，带一句人话**；不是 200 + 空对象。"""
    api, _, _ = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        api.dispatch(
            "POST", "/v1/snapshots/" + "0" * 32 + "/forks", b"{}", subject=WHOM
        )
    assert caught.value.status == 404
    assert caught.value.code == "not_found"
    assert "0" * 32 in caught.value.message


def test_a_body_that_is_not_json_is_400(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    seed = _write(gateway, "s\n")
    with pytest.raises(ApiError) as caught:
        api.dispatch("POST", f"/v1/snapshots/{seed}/forks", b"{", subject=WHOM)
    assert caught.value.status == 400
    assert caught.value.code == "invalid_json"


# ---------------------------------------------------------------- 两条路由分开


def test_a_fork_leaves_no_file_copy_behind(tmp_path: Path) -> None:
    """**fork 不是 export**：它不铺文件、不建 git worktree、不 checkpoint。

    `exports/` 是"一份文件副本"（不能继续执行）。回滚要走 fork，
    所以这条路由不能顺手动到它。
    """
    api, gateway, state = _api(tmp_path)
    seed = _write(gateway, "s\n")
    snapshots_path = state / "snapshots.jsonl"
    before = (
        snapshots_path.read_text(encoding="utf-8")
        if snapshots_path.exists()
        else None
    )
    _fork(api, seed, {"name": "no-export"})
    assert not (state / "exports").exists()
    # **checkpoint 才会写快照链**；fork 不 checkpoint。
    after = (
        snapshots_path.read_text(encoding="utf-8")
        if snapshots_path.exists()
        else None
    )
    assert after == before


def test_a_fork_appears_in_the_backtest_listing(tmp_path: Path) -> None:
    """建出来的线能被 `GET /v1/backtests` 看见——它是一棵真的树，不是一个回执。"""
    api, gateway, _ = _api(tmp_path)
    seed = _write(gateway, "s\n")
    _fork(api, seed, {"name": "listed"})
    listing = _json(api.dispatch("GET", "/v1/backtests", b"", subject=WHOM))
    assert [row["fork"] for row in listing["backtests"]] == ["listed"]
