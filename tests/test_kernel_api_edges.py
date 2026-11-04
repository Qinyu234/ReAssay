"""**路由层的 edge 测试**：87 个分支的那条 `dispatch`。

## 为什么单列

`api.dispatch` 的环复杂度是 **F(87)**——全库最高。它的每个分支都是一条
"这条路存在吗、方法对不对、段数对不对"的判定，而**错一个分支的后果是
另一条路由被挡住或一条不存在的路由被放行**。

逻辑检查（照着代码读一遍）发现三类可疑点，都在这里钉住：

1. **路径变形**：`/v1//view`、`/v1/view/`、`/V1/view`、URL 编码过的段。
2. **段数边界**：`/v1` 本身（1 段）会不会把 `segments[1:]` 用得越界。
3. **方法错配**：`GET` 打到只收 `POST` 的路由，必须是 404 而不是 500。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.api import Api, ApiError
from reassay.kernel.interface import Gateway

WHOM = "human:web"
NOW = 1_000_000.0


def _api(tmp_path: Path) -> Api:
    state = tmp_path / "state"
    gateway = Gateway.open(state_dir=state, paths=("docs",), clock=lambda: NOW)
    return Api(gateway, state_dir=state, clock=lambda: NOW)


def _call(api: Api, method: str, path: str, body: bytes = b"") -> dict:
    response = api.dispatch(method, path, body, subject=WHOM)
    return json.loads(response.body.decode("utf-8"))


# ---------------------------------------------------------------- 路径变形


@pytest.mark.parametrize(
    "path",
    ["/", "/v1", "/v2/view", "/view", "/v1/", "//"],
)
def test_a_path_outside_v1_is_404(tmp_path: Path, path: str) -> None:
    """**`/v1` 本身不是一条路由**，而且不能因为 `segments[1:]` 越界而 500。"""
    api = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        _call(api, "GET", path)
    assert caught.value.status == 404


def test_a_trailing_slash_is_the_same_route(tmp_path: Path) -> None:
    """`/v1/view/` 与 `/v1/view` 是同一个东西（`strip("/")` 后段相同）。"""
    api = _api(tmp_path)
    assert _call(api, "GET", "/v1/view")["current"]
    assert _call(api, "GET", "/v1/view/")["current"]


def test_a_double_slash_does_not_create_a_route(tmp_path: Path) -> None:
    """`/v1//view` 多出一个空段——**不该被当成 view**。"""
    api = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        _call(api, "GET", "/v1//view")
    assert caught.value.status == 404


def test_a_url_encoded_segment_is_decoded(tmp_path: Path) -> None:
    """任务 id 可能带需要编码的字符；解码之后才查得到。

    `/v1/tasks/{id}` 返回的是 `{task: {...}, executions: [...]}`——
    详情在 `task` 下面，不是平铺的。
    """
    api = _api(tmp_path)
    created = _call(
        api, "POST", "/v1/tasks", json.dumps({"name": "probe"}).encode()
    )
    task_id = created["task_id"]
    assert _call(api, "GET", f"/v1/tasks/{task_id}")["task"]["task_id"] == task_id

    # 编码过的同一个 id 解出来还是它。
    encoded = task_id.replace("_", "%5F")
    assert _call(api, "GET", f"/v1/tasks/{encoded}")["task"]["task_id"] == task_id


def test_the_query_string_does_not_change_the_route(tmp_path: Path) -> None:
    api = _api(tmp_path)
    a = _call(api, "GET", "/v1/view")
    b = _call(api, "GET", "/v1/view?facts=5")
    assert set(a) == set(b)


# ---------------------------------------------------------------- 方法错配


@pytest.mark.parametrize(
    "method,path",
    [
        ("GET", "/v1/commands"),
        ("GET", "/v1/backtests/x"),
        ("POST", "/v1/view"),
        ("POST", "/v1/health"),
        ("DELETE", "/v1/view"),
        ("PUT", "/v1/snapshots"),
    ],
)
def test_a_method_that_does_not_belong_is_404(tmp_path: Path, method: str, path: str) -> None:
    """**方法错配是"没有这条路"，不是"服务坏了"。**"""
    api = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        _call(api, method, path)
    assert caught.value.status == 404


# ---------------------------------------------------------------- 段数边界


@pytest.mark.parametrize(
    "path",
    [
        "/v1/grants/only-id",
        "/v1/grants/a/b/c",
        "/v1/approvals/x",
        "/v1/tokens/x",
        "/v1/snapshots/a/exports/extra",
        "/v1/snapshots/a/files",
    ],
)
def test_a_wrong_segment_count_falls_through_to_404(tmp_path: Path, path: str) -> None:
    """段数不对就**落空**：宁可 404，不要让一条半匹配的路由接住它。"""
    api = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        _call(api, "POST", path)
    assert caught.value.status == 404


def test_snapshots_at_is_not_shadowed_by_a_snapshot_id(tmp_path: Path) -> None:
    """`/v1/snapshots/at` 是**按时间定位**，不是一个叫 `at` 的快照。"""
    api = _api(tmp_path)
    body = _call(api, "GET", f"/v1/snapshots/at?when={NOW}")
    assert "snapshot_id" in body or "snapshot" in body


def test_a_snapshot_file_route_needs_at_least_five_segments(tmp_path: Path) -> None:
    """`/v1/snapshots/{id}/files/…` 至少 5 段；4 段要落空。"""
    api = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        _call(api, "GET", "/v1/snapshots/abc/files")
    assert caught.value.status == 404


# ---------------------------------------------------------------- 请求体


@pytest.mark.parametrize("body", [b"", b"   ", b"null", b"[]", b"3"])
def test_a_body_that_is_not_an_object_is_400(tmp_path: Path, body: bytes) -> None:
    """写入口**只收 JSON 对象**；空体不是"用默认值"，是请求不合法。"""
    api = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        api.dispatch("POST", "/v1/commands", body, subject=WHOM)
    assert caught.value.status == 400


def test_invalid_json_names_the_problem(tmp_path: Path) -> None:
    api = _api(tmp_path)
    with pytest.raises(ApiError) as caught:
        api.dispatch("POST", "/v1/commands", b"{oops", subject=WHOM)
    assert caught.value.status == 400
    assert caught.value.code == "invalid_json"


# ---------------------------------------------------------------- 错误映射


def test_a_denied_write_is_not_an_http_error(tmp_path: Path) -> None:
    """**被拒不是 4xx/5xx**：它是 `200` + `denied`，调用方要读 body。"""
    api = _api(tmp_path)
    body = _call(
        api,
        "POST",
        "/v1/commands",
        json.dumps({"user_id": WHOM, "command": 'write docs/a.md "x"'}).encode(),
    )
    assert body["status"] == "denied"
    assert body["refusal"] == "unauthorized"


def test_a_value_error_in_a_handler_becomes_400(tmp_path: Path) -> None:
    """处理器抛 `ValueError` = 请求不合法（**400 的错误体**），不是 500。

    注意它走的是 `dispatch` 里那个 `except (KeyError, TypeError, ValueError)`
    统一出口，返回的是 `Response` 而不是抛 `ApiError`——这是**两条**错误路径，
    调用方都得认（HTTP 壳两种都会转成状态码）。
    """
    api = _api(tmp_path)
    response = api.dispatch(
        "POST", "/v1/tasks", json.dumps({"name": ""}).encode(), subject=WHOM
    )
    assert response.status == 400
    body = json.loads(response.body.decode("utf-8"))
    assert body["error"]["code"] == "invalid_request"
