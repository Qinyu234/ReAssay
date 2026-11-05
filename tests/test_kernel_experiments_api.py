"""`POST /v1/experiments`：**一键跑完一场实验**。

## 这一层钉什么

`experiments.run()` 已经在进程内测过了（`test_kernel_experiments.py`）。
这里只钉**从 HTTP 能不能跑到那一步**，以及几个只有 HTTP 层才有的判断：

- `dataset.kind=fit` 要给 `rows` 或 `benchmark`，两个都给要拒；
- 带 `variables` 时**明确 400**，而不是造一个假实现去跑
  （假实现会让"换了工具"看起来有效果或无效，两种都是假的）；
- 结果里带内容级 diff（`diffs=True`），因为"彻底对比"是这条路的目的。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.api import Api, ApiError
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.session import Source

WHOM = "human:web"
NOW = 1_000_000.0


def _api(tmp_path: Path) -> tuple[Api, Gateway, Path]:
    state = tmp_path / "state"
    gateway = Gateway.open(state_dir=state, paths=("docs",), clock=lambda: NOW)
    gateway.kernel.issue_grant(
        Grant(
            grant_id="g-write",
            subject=WHOM,
            capability="write",
            version=1,
            paths=("docs",),
            issued_by=WHOM,
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )
    return Api(gateway, state_dir=state, clock=lambda: NOW), gateway, state


def _write(gateway: Gateway, text: str = "a\nb\n") -> str:
    result = gateway.accept(
        f'write docs/a.md "{text}"', user_id=WHOM, source=Source.HUMAN
    )
    assert result.status.value == "ok", result.detail
    return result.snapshot


def _json(response) -> dict:
    return json.loads(response.body.decode("utf-8"))


def _post(api: Api, path: str, payload: dict) -> dict:
    return _json(api.dispatch("POST", path, json.dumps(payload).encode(), subject=WHOM))


# ------------------------------------------------------------------ 基线


def test_history_baseline_replays_actions_after_the_base(tmp_path: Path) -> None:
    """`kind=history`：从起点之后重放父线真实发生过的动作。

    起点必须是**更早**的那一份快照：起点自己那次写落在起点上，不算"之后"。
    """
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, text="start\n")
    gateway.kernel.issue_grant(
        Grant(
            grant_id="g-model",
            subject="model:web",
            capability="write",
            version=1,
            paths=("docs",),
            issued_by=WHOM,
            issued_at=0.0,
            expires_at=10_000_000_000.0,
        )
    )
    later = gateway.accept(
        'write docs/a.md "later\n"', user_id="model:web", source=Source.MODEL
    )
    assert later.status.value == "ok", later.detail

    payload = _post(
        api,
        "/v1/experiments",
        {"base": base, "dataset": {"kind": "history"}},
    )

    assert payload["base"] == base
    assert payload["arms"][0]["stats"]["steps"] == 1


def test_history_at_head_is_refused_with_a_reason(tmp_path: Path) -> None:
    """最新快照做起点：没有"之后"，所以**明确报错**而不是伪造一次空跑。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError) as caught:
        _post(api, "/v1/experiments", {"base": base})

    assert "没有可重放的动作" in str(caught.value)


def test_fit_rows_run_without_history(tmp_path: Path) -> None:
    """`kind=fit`：**custom 的入口**——输入与真实历史无关。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {
                "kind": "fit",
                "rows": [{"command": 'write docs/b.md "x\n"', "delta_ms": 50}],
            },
        },
    )

    assert len(payload["arms"]) == 1
    assert payload["arms"][0]["stats"]["steps"] == 1


def test_benchmark_is_accepted_as_a_dataset(tmp_path: Path) -> None:
    """**"可以从网络上爬 benchmark"**：爬来的字段名不必先改名。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {
                "kind": "fit",
                "benchmark": [{"prompt": 'write docs/c.md "y\n"'}],
            },
        },
    )

    assert payload["arms"][0]["stats"]["steps"] == 1


# ------------------------------------------------------------------ 结果形状


def test_result_carries_content_level_diff(tmp_path: Path) -> None:
    """`diffs=True`：**彻底对比**要的是改了几行，不是"改了个文件"。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, text="one\ntwo\n")

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {"kind": "fit", "rows": [{"command": 'write docs/a.md "c\n"'}]},
        },
    )

    changes = payload["arms"][0]["diff"]
    assert len(changes) == 1
    assert changes[0]["path"] == "docs/a.md"
    assert changes[0]["lines_added"] == 1
    assert changes[0]["lines_removed"] == 2


def test_result_reports_unstable_baseline(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, text="one\n")

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {"kind": "fit", "rows": [{"command": 'write docs/a.md "other\n"'}]},
        },
    )

    assert payload["unstable"] is True


def test_result_reports_stable_baseline(tmp_path: Path) -> None:
    """写成同样的内容：世界没变，基线是稳定的。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, text="same\n")

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {"kind": "fit", "rows": [{"command": 'write docs/a.md "same\n"'}]},
        },
    )

    assert payload["unstable"] is False


def test_dataset_kind_is_echoed(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    payload = _post(
        api,
        "/v1/experiments",
        {"base": base, "dataset": {"kind": "fit", "rows": [{"command": "read docs/a.md"}]}},
    )

    assert payload["dataset"]["kind"] == "fit"


# ------------------------------------------------------------------ 拒绝


def test_missing_base_is_refused(tmp_path: Path) -> None:
    api, _, _ = _api(tmp_path)

    with pytest.raises(ApiError) as caught:
        _post(api, "/v1/experiments", {})

    assert "base" in str(caught.value)


def test_fit_without_rows_or_benchmark_is_refused(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError):
        _post(api, "/v1/experiments", {"base": base, "dataset": {"kind": "fit"}})


def test_rows_and_benchmark_together_are_refused(tmp_path: Path) -> None:
    """两个输入来源都给，悄悄挑一个会让另一个无声丢掉。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError):
        _post(
            api,
            "/v1/experiments",
            {
                "base": base,
                "dataset": {
                    "kind": "fit",
                    "rows": [{"command": "read docs/a.md"}],
                    "benchmark": [{"command": "read docs/a.md"}],
                },
            },
        )


def test_unknown_dataset_kind_is_refused(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError):
        _post(api, "/v1/experiments", {"base": base, "dataset": {"kind": "maybe"}})


def test_variables_over_http_are_refused_with_a_reason(tmp_path: Path) -> None:
    """**不造假的 handler**：一个原样透传的假实现会让"换工具"结论失真。

    HTTP 入口不认识任何 Python 函数，所以带变量时必须明说"要注入实现"，
    而不是拿个占位的跑一遍看起来像成功。
    """
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError) as caught:
        _post(
            api,
            "/v1/experiments",
            {
                "base": base,
                "variables": [{"name": "v", "capability": "write"}],
            },
        )

    assert caught.value.code == "handlers_required"


def test_bad_ticks_is_refused(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    for bad in (0, -1, "many"):
        with pytest.raises(ApiError):
            _post(api, "/v1/experiments", {"base": base, "ticks": bad})


def test_unknown_base_is_refused(tmp_path: Path) -> None:
    api, _, _ = _api(tmp_path)

    with pytest.raises(ApiError):
        _post(api, "/v1/experiments", {"base": "deadbeef"})


def test_invalid_fit_row_is_refused(tmp_path: Path) -> None:
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError):
        _post(
            api,
            "/v1/experiments",
            {"base": base, "dataset": {"kind": "fit", "rows": [{"nope": 1}]}},
        )


def test_experiment_does_not_change_the_parent_head(tmp_path: Path) -> None:
    """**实验不改父线。** 跑完基线，父线的当前快照一个字节都不动。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)
    before = gateway.kernel.workspace.current.snapshot_id

    _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {"kind": "fit", "rows": [{"command": 'write docs/a.md "zzz\n"'}]},
        },
    )

    assert gateway.kernel.workspace.current.snapshot_id == before
