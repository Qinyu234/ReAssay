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


# ------------------------------------------------------------------ 变体表


def test_variants_are_listed_with_what_they_prove(tmp_path: Path) -> None:
    """`GET /v1/experiments/variants`：**能换什么，以及换上它什么会变。**

    面板靠这张表画选项。`documented` 不是注释——它是这个变体存在的理由，
    所以必须出现在 HTTP 上，否则面板只能显示一个裸名字。

    ## 为什么不再断言"每个变体都换 write"

    2026-11-05 加了 `model-replay`（`modelwire` 那条记录/回放 seam）：它换的是
    **模型那一步**，不是 write。原来那句"所有变体 capability == 'write'"想钉的是
    "表里没有来历不明的变体"，所以改成：**已知的两条 write 变体必须是 write**、
    每个变体都必须给出非空 `documented`、`count` 与列表长度一致。
    """
    api, _, _ = _api(tmp_path)

    payload = _json(api.dispatch("GET", "/v1/experiments/variants", b"", subject=WHOM))

    assert payload["count"] == len(payload["variants"])
    assert payload["count"] >= 3
    by_name = {item["name"]: item for item in payload["variants"]}
    assert by_name["write-uppercase"]["capability"] == "write"
    assert by_name["write-suffix"]["capability"] == "write"
    assert by_name["model-replay"]["capability"] == "model"
    for item in payload["variants"]:
        assert item["documented"].strip()


def _fork_body(state: Path, expected: str) -> None:
    """断言 fork 的对象库里**有一份**正文恰好是 `expected`。

    内核不落"工作区快照"：正文是 zlib 压缩的内容寻址对象。所以"盘上真是大写"
    这句话只能这样验——去对象库解压，看那一份在不在。**必须恰好相等**：
    只查 `in` 的话，`"hello" in "hello\n\n..."` 也是真，验不出任何东西。
    """
    import zlib

    bodies: list[str] = []
    for path in state.rglob("objects/*/*"):
        if not path.is_file():
            continue
        payload = zlib.decompress(path.read_bytes())
        # `blob <len>\x00<正文>`
        bodies.append(payload.split(b"\x00", 1)[1].decode("utf-8"))
    assert expected in bodies, bodies


def test_a_variant_actually_changes_what_gets_written(tmp_path: Path) -> None:
    """**换掉实现，不是换掉标签。** 大写变体让写进去的正文真的变大写。

    这是这一层的核心断言：如果变体只是被记了一笔、处理器却没换，
    对比就会显示"两条臂完全一样"，而那是个假结论。
    """
    api, gateway, state = _api(tmp_path)
    base = _write(gateway, text="hello\n")

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {
                "kind": "fit",
                "rows": [{"command": 'write docs/a.md "hello\n"'}],
            },
            "variables": [{"variant": "write-uppercase"}],
        },
    )

    arm = payload["arms"][1]
    assert arm["variable"] == "write-uppercase"
    assert arm["stats"]["steps"] == 1
    assert arm["diverged"] is True

    # 大写是**盘上**的事实：fork 的对象库里有一份正文**恰好**是 `HELLO\n`，
    # 而且原来那份 `hello\n` 只剩父线那一个——变体真的换了实现。
    _fork_body(state, "HELLO\n")


def test_suffix_and_uppercase_diverge_from_the_baseline_in_different_ways(
    tmp_path: Path,
) -> None:
    """同一份输入、两个变体：**都偏离基线，且偏离得不一样**。

    大写不改行数，后缀加一行。两条臂因此不该互相"看起来一样"——
    这正是"彻底对比"要能分辨的东西。
    """
    api, gateway, state = _api(tmp_path)
    base = _write(gateway, text="hello\n")
    dataset = {
        "kind": "fit",
        "rows": [{"command": 'write docs/a.md "hello\n"'}],
    }

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": dataset,
            "variables": [{"variant": "write-uppercase"}, {"variant": "write-suffix"}],
        },
    )

    added = {arm["variable"]: arm["stats"]["lines_added"] for arm in payload["arms"]}
    removed = {arm["variable"]: arm["stats"]["lines_removed"] for arm in payload["arms"]}
    # 大写：`hello` → `HELLO` 是"删一行、加一行"，**净变化 0**。
    # 后缀：正文后多了**一个空行 + 一行标记**，净 +2（空行也是一行）。
    # 两者因此可分辨——但**行数不是全部**：下面的内容断言才是"彻底对比"。
    assert added["write-uppercase"] - removed["write-uppercase"] == 0
    assert added["write-uppercase"] > 0
    assert added["write-suffix"] - removed["write-suffix"] == 2
    # 基线臂没有变量名，靠 `baseline` 这个布尔位认——名字是空的，
    # 面板不能靠"名字像 baseline"来区分。
    assert payload["arms"][0]["baseline"] is True
    assert payload["arms"][0]["variable"] is None
    # 行数说"差不多"，内容说"不一样"——**两件事都要能看见**。
    _fork_body(state, "HELLO\n")
    _fork_body(state, "hello\n\n[variant: suffixed]")


def test_the_same_variant_twice_is_refused(tmp_path: Path) -> None:
    """同一个变体两次：两条臂会**同名落到同一个 fork 目录**。

    与其让第二条悄悄覆盖第一条，不如直接拒——否则"两条臂"是个谎言。
    """
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError) as caught:
        _post(
            api,
            "/v1/experiments",
            {
                "base": base,
                "dataset": {"kind": "fit", "rows": [{"command": "read docs/a.md"}]},
                "variables": [{"variant": "write-suffix"}, {"variant": "write-suffix"}],
            },
        )

    assert "重复" in str(caught.value)


def test_a_variable_may_be_renamed(tmp_path: Path) -> None:
    """`name` 是给结果表用的标签；不写就等于变体名。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway, text="hello\n")

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {"kind": "fit", "rows": [{"command": 'write docs/a.md "x\n"'}]},
            "variables": [{"variant": "write-suffix", "name": "加一行"}],
        },
    )

    assert payload["arms"][1]["variable"] == "加一行"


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
    """**HTTP 只收名字，不收代码**：一个原样透传的假实现会让"换工具"结论失真。

    请求里给的是变体名，`api.py` 查 `variants` 那张写死的表。表外的名字
    一律拒——它不是一个已登记、可复现的实现。
    """
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError) as caught:
        _post(
            api,
            "/v1/experiments",
            {
                "base": base,
                "variables": [{"name": "v", "variant": "not-a-variant"}],
            },
        )

    assert caught.value.code == "unknown_variant"


def test_variables_still_demand_the_variant_field(tmp_path: Path) -> None:
    """给 `capability` 不给 `variant` 是老形状：拒，并说清换成什么。"""
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    with pytest.raises(ApiError):
        _post(
            api,
            "/v1/experiments",
            {"base": base, "variables": [{"name": "v", "capability": "write"}]},
        )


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


# ------------------------------------------------------- 阶段 3：k 次重复


def test_replicates_are_measured_over_http(tmp_path: Path) -> None:
    """`replicates` 能从 HTTP 走到底：**k 次重复的分布、复现裁决、对比区间
    都出现在响应里**。

    只钉"这条路通"，统计口径在 `test_kernel_experiments.py` 里钉。
    """
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {"kind": "fit", "rows": [{"command": 'write docs/a.md "c\n"'}]},
            "replicates": 3,
        },
    )

    assert payload["replicates"] == 3
    assert payload["distribution"]["arms"][0]["n"] == 3
    assert payload["reproducibility"]["verdict"] == "same"
    # 2026-11-05：`Comparisons` 被 `Pairs`（`{"checkpoint", "pairs"}`）取代，
    # `trusted` 随 `Comparisons` 一起没了。这里钉**同一个判据**：
    # **基线臂的 k 次逐字节一致**（这就是"这条臂的分布能不能拿去对比"）。
    # 去 `pairs` 里找 `trusted` 会在一条**没有变量**的实验上撞 `KeyError`
    # ——没有干预臂就没有配对，那时 `pairs` 是空数组，不是缺键。
    assert payload["reproducibility"]["reproducible"] is True
    assert payload["pairs"]["checkpoint"] == base
    # 只留完整的那一次作为 `outcome`，分布单独给。
    assert payload["arms"][0]["distribution"]["n"] == 3


def test_without_replicates_the_result_says_unproven(tmp_path: Path) -> None:
    """不传 k：**照样带这些字段**，但复现性只到 `unproven`。

    前端不该靠"键在不在"去猜有没有重复——同一个形状，读数不同。
    """
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    payload = _post(
        api,
        "/v1/experiments",
        {
            "base": base,
            "dataset": {"kind": "fit", "rows": [{"command": 'write docs/a.md "c\n"'}]},
        },
    )

    assert payload["replicates"] == 1
    assert payload["reproducibility"]["verdict"] == "unproven"
    assert payload["reproducibility"]["reproducible"] is False
    stats = payload["arms"][0]["distribution"]["stats"]["steps"]
    assert stats["n"] == 1
    assert stats["ci"]["finite"] is False


def test_bad_replicates_is_refused(tmp_path: Path) -> None:
    """0 / 负数 / 字符串 / **`true`** 都拒。

    `bool` 是 `int` 的子类，不显式挡的话 `true` 会被当成 1 悄悄通过——
    而那多半是把 `ticks` 和 `replicates` 搞混了。
    """
    api, gateway, _ = _api(tmp_path)
    base = _write(gateway)

    for bad in (0, -1, "many", True):
        with pytest.raises(ApiError) as caught:
            _post(api, "/v1/experiments", {"base": base, "replicates": bad})
        assert caught.value.code == "invalid_request"
