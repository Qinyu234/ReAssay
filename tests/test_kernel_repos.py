"""**选仓库、选时间段**（人类 2026-11-04："选择时间段，和仓库……我 fork 回测的会有点多"）。

回测一多，"这次跑在哪条历史上"就不能靠"进程绑定的那个目录"回答。
这里钉住三件事：

1. 仓库可以被列出、被登记、被切换；
2. **切换失败不改变现状**——半个切换比没有切换更坏；
3. 时间段选择走既有快照时间戳，不另造一套坐标。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.api import Api, ApiError
from reassay.kernel.interface import Gateway
from reassay.kernel.repos import (
    RepoError,
    RepoRegistry,
    discover_repos,
)
from reassay.kernel.session import Source

WHOM = "human:test"


def _state(root: Path, name: str, *, content: str = "x\n") -> tuple[Path, Gateway]:
    """造一个真的状态目录（有快照链）+ 打开它的 gateway。"""
    path = root / name
    gateway = Gateway.open(state_dir=path, paths=("docs",), clock=lambda: 1000.0)
    from reassay.kernel.grants import Grant

    gateway.kernel.issue_grant(
        Grant(
            grant_id=f"g-{name}",
            subject=WHOM,
            capability="write",
            version=1,
            paths=("docs",),
            issued_by=WHOM,
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )
    result = gateway.accept(f'write docs/a.md "{content}"', user_id=WHOM, source=Source.HUMAN)
    assert result.status.value == "ok", result.detail
    return path, gateway


def _api(gateway: Gateway, state_dir: Path, repos: RepoRegistry | None = None) -> Api:
    return Api(gateway, state_dir=state_dir, repos=repos, clock=lambda: 2000.0)


def _json(response) -> dict:
    return json.loads(response.body.decode("utf-8"))


# ---------------------------------------------------------------- 发现


def test_discover_repos_finds_state_dirs_only(tmp_path: Path) -> None:
    _state(tmp_path, "alpha")
    _state(tmp_path, "beta")
    (tmp_path / "not-a-repo").mkdir()
    (tmp_path / "alpha" / "forks").mkdir()

    found = dict(discover_repos(tmp_path))
    assert set(found) == {"alpha", "beta"}
    # **不递归进 forks/**：fork 由仓库自己回答，不在顶层和仓库平起平坐。
    assert "forks" not in found


def test_discover_ignores_missing_root(tmp_path: Path) -> None:
    assert discover_repos(tmp_path / "nope") == ()


# ---------------------------------------------------------------- 注册表


def test_registry_lists_current_even_without_file(tmp_path: Path) -> None:
    path, _ = _state(tmp_path, "solo")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    entries = registry.entries()
    assert len(entries) == 1
    assert entries[0].current is True
    assert entries[0].name == "solo"


def test_registry_rejects_unknown_repo(tmp_path: Path) -> None:
    path, _ = _state(tmp_path, "solo")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    with pytest.raises(RepoError, match="没有仓库"):
        registry.resolve("ghost")


def test_registry_add_persists_and_reloads(tmp_path: Path) -> None:
    path, _ = _state(tmp_path, "home")
    other, _ = _state(tmp_path, "other")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    registry.add("other", other)

    # **落盘**：换一个实例重新读，还认得它。
    again = RepoRegistry(current=path, current_paths=("docs",))
    assert again.load() == 1
    assert {entry.name for entry in again.entries()} == {"home", "other"}


def test_registry_refuses_a_directory_that_is_not_a_state_dir(tmp_path: Path) -> None:
    path, _ = _state(tmp_path, "home")
    empty = tmp_path / "empty"
    empty.mkdir()
    registry = RepoRegistry(current=path, current_paths=("docs",))
    with pytest.raises(RepoError, match="snapshots.jsonl"):
        registry.add("empty", empty)


def test_starting_repo_survives_switching_away(tmp_path: Path) -> None:
    """**切走之后还能切回来**。

    这是一个真的误锁：早先 `entries()` 只在"当前仓库"不在名单里时补它，
    于是切到 beta 之后 alpha 消失了，按名字也找不到它（`unknown_repo`）——
    一次不可逆的误锁。
    """
    path, _ = _state(tmp_path, "alpha")
    other, _ = _state(tmp_path, "beta")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    registry.add("beta", other)

    registry.select("beta")
    assert {entry.name for entry in registry.entries()} == {"alpha", "beta"}
    # **能切回 alpha**。
    back = registry.select("alpha")
    assert back.current is True
    assert registry.current == path.resolve()


# ---------------------------------------------------------------- HTTP


def test_repos_endpoint_lists_them(tmp_path: Path) -> None:
    path, gateway = _state(tmp_path, "home")
    other, _ = _state(tmp_path, "other")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    registry.add("other", other)
    api = _api(gateway, path, registry)

    body = _json(api.dispatch("GET", "/v1/repos", b"", subject=WHOM))
    assert body["current"] == str(path.resolve())
    names = {entry["name"] for entry in body["repos"]}
    assert names == {"home", "other"}
    current = [entry for entry in body["repos"] if entry["current"]]
    assert len(current) == 1 and current[0]["name"] == "home"


def test_repos_endpoint_without_registry_is_single_repo(tmp_path: Path) -> None:
    """没接仓库列表时**不假装有多个**：回一个只有当前仓库的列表。"""
    path, gateway = _state(tmp_path, "solo")
    api = _api(gateway, path)
    body = _json(api.dispatch("GET", "/v1/repos", b"", subject=WHOM))
    assert len(body["repos"]) == 1
    assert body["repos"][0]["current"] is True


def test_select_switches_the_gateway(tmp_path: Path) -> None:
    path, gateway = _state(tmp_path, "home", content="home\n")
    other, _ = _state(tmp_path, "other", content="other\n")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    registry.add("other", other)
    api = _api(gateway, path, registry)

    body = _json(
        api.dispatch("POST", "/v1/repos/select", b'{"name":"other"}', subject=WHOM)
    )
    assert body["changed"] is True
    assert body["current"] == str(other.resolve())

    # **真的换了**：读到的是其它仓库的内容。
    read = api.dispatch("GET", "/v1/view", b"", subject=WHOM)
    assert read.status == 200
    assert api._gateway.kernel.snapshot.snapshot_id == _gateway_head(other)


def _gateway_head(path: Path) -> str:
    return Gateway.open(state_dir=path, paths=("docs",)).kernel.snapshot.snapshot_id


def test_select_unknown_repo_is_404_and_changes_nothing(tmp_path: Path) -> None:
    path, gateway = _state(tmp_path, "home")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    api = _api(gateway, path, registry)
    before = api._gateway.kernel.snapshot.snapshot_id

    with pytest.raises(ApiError) as caught:
        api.dispatch("POST", "/v1/repos/select", b'{"name":"ghost"}', subject=WHOM)
    assert caught.value.status == 404
    assert api._gateway.kernel.snapshot.snapshot_id == before


def test_select_same_repo_is_a_noop(tmp_path: Path) -> None:
    path, gateway = _state(tmp_path, "home")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    api = _api(gateway, path, registry)
    body = _json(
        api.dispatch("POST", "/v1/repos/select", b'{"name":"home"}', subject=WHOM)
    )
    assert body["changed"] is False


def test_add_repo_over_http(tmp_path: Path) -> None:
    path, gateway = _state(tmp_path, "home")
    other, _ = _state(tmp_path, "other")
    registry = RepoRegistry(current=path, current_paths=("docs",))
    api = _api(gateway, path, registry)

    payload = json.dumps({"name": "other", "path": str(other), "paths": ["docs"]}).encode()
    body = _json(api.dispatch("POST", "/v1/repos", payload, subject=WHOM))
    assert body["name"] == "other"
    # **只登记，不切换。**
    assert api._repos.current == path.resolve()


# ---------------------------------------------------------------- 时间段


def test_time_window_selects_snapshots(tmp_path: Path) -> None:
    """**选时间段**：走既有快照时间戳。"""
    path = root = tmp_path / "clock"
    clock = {"t": 1000.0}
    gateway = Gateway.open(state_dir=path, paths=("docs",), clock=lambda: clock["t"])
    from reassay.kernel.grants import Grant

    gateway.kernel.issue_grant(
        Grant(
            grant_id="g-t",
            subject=WHOM,
            capability="write",
            version=1,
            paths=("docs",),
            issued_by=WHOM,
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )
    for index in range(3):
        clock["t"] = 1000.0 + index * 100.0
        gateway.accept(f'write docs/f{index}.md "x"', user_id=WHOM, source=Source.HUMAN)

    api = _api(gateway, path)
    body = _json(
        api.dispatch("GET", "/v1/snapshots?since=1100&until=1200", b"", subject=WHOM)
    )
    assert body["count"] == 2
    assert [row["at"] for row in body["snapshots"]] == [1100.0, 1200.0]
    assert root.exists()
