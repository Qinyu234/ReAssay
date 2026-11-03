"""全链路：**一次外部事件到达 → engine 跳一拍 → 落地**。

这条链是本轮的目标（用户 2026-11-01："先把最简单的全链路打通做好"）。

```text
人 / 模型  →  POST /v1/commands  →  accept()  →  Api._report  →  ChangeSource
                                                                    ↓ watch() 取一个
                                                       engine 起跳(+1) → work → 落地(+1)
                                                                    ↓
                                                            ticks.jsonl 多一拍
```

**这条链之前一处都没通过**：`serve.py` 不传 `watch`，`engine is None`，所以
`ticks.jsonl` 永远是空的——工作台读写都成，但没有一拍被记下来。

模型这一侧按用户 2026-11-01 的要求**用 mock**：`user_id` 以 `model:` 开头就是模型来的，
判定路径**完全相同**（X-7），只有 `trigger` 记的来源不同。不接任何真实厂商。
"""

from __future__ import annotations

import json
import threading
import time
import urllib.error
import urllib.request
from pathlib import Path

import pytest

from reassay.kernel.changes import ChangeSource
from reassay.kernel.server import KernelServer


# ---------------------------------------------------------------- 工具

_HUMAN = "human:web"
_MOCK_MODEL = "model:mock-coder"


def _start(tmp_path: Path, *, subject: str = _HUMAN) -> KernelServer:
    """起一个**真的在转**的服务，并给 `subject` 发 `write` 的 grant。

    grant 要写全字段（`grants.Grant` 是数据，缺一个字段整个文件都算非法）——
    默认拒绝，所以没有这一行时提交会被 `denied`，而**被拒的不跳拍**
    （见 `test_a_rejected_submit_is_not_an_event`）。
    """
    grants = [
        {
            "grant_id": f"g-{subject}",
            "subject": subject,
            "capability": "write",
            "version": 1,
            "paths": ["docs/"],
            "issued_by": "human:setup",
            "issued_at": 0.0,
            "expires_at": 4102444800.0,
            "max_cost": 0,
        }
    ]
    (tmp_path / "grants.jsonl").write_text(
        "\n".join(json.dumps(g) for g in grants) + "\n", encoding="utf-8"
    )
    return KernelServer.start(state_dir=tmp_path, paths=("docs/",))


def _mint(server: KernelServer, subject: str) -> str:
    """给 subject 发一条令牌（用网页 token 的 admin 权限发）。"""
    request = urllib.request.Request(
        f"{server.url}/v1/tokens",
        data=json.dumps(
            {"name": f"for-{subject}", "subject": subject, "hours": 24}
        ).encode("utf-8"),
        headers={
            "Content-Type": "application/json",
            "Authorization": f"Bearer {server.token}",
        },
        method="POST",
    )
    with urllib.request.urlopen(request, timeout=10) as response:
        body = json.loads(response.read().decode("utf-8"))
    return str(body["secret"])


_TOKENS: dict[tuple[str, str], str] = {}


def _token_for(server: KernelServer, subject: str) -> str:
    """`human:web` 就是网页那条；别的 subject 现发一条并缓存。"""
    if subject == _HUMAN:
        return server.token
    key = (server.url, subject)
    if key not in _TOKENS:
        _TOKENS[key] = _mint(server, subject)
    return _TOKENS[key]


def _post(server: KernelServer, payload: dict[str, object]) -> dict[str, object]:
    subject = str(payload.get("user_id", _HUMAN))
    request = urllib.request.Request(
        f"{server.url}/v1/commands",
        data=json.dumps(payload).encode("utf-8"),
        headers={
            "Content-Type": "application/json",
            "Authorization": f"Bearer {_token_for(server, subject)}",
        },
        method="POST",
    )
    with urllib.request.urlopen(request, timeout=10) as response:
        return json.loads(response.read().decode("utf-8"))


def _ticks(tmp_path: Path) -> list[dict[str, object]]:
    path = tmp_path / "ticks.jsonl"
    if not path.exists():
        return []
    rows = []
    for line in path.read_text(encoding="utf-8").splitlines():
        if line.strip():
            rows.append(json.loads(line))
    return rows


def _beats(tmp_path: Path) -> list[dict[str, object]]:
    """只看 `beat` 行（起跳 / 落地），不含 `instruction` 归因行。"""
    return [row for row in _ticks(tmp_path) if row.get("kind") == "beat"]


def _wait_for(predicate, *, timeout: float = 5.0) -> bool:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if predicate():
            return True
        time.sleep(0.01)
    return False


# ---------------------------------------------------------------- 全链路

def test_one_submit_lands_exactly_one_tick(tmp_path: Path) -> None:
    """**一次提交 = 一拍**：起跳 + 落地，两个 +1，一号两行。"""
    server = _start(tmp_path)
    try:
        result = _post(
            server,
            {"user_id": _HUMAN, "command": 'write docs/a.md "hello"'},
        )
        assert result["status"] == "ok"

        # **不是"等等看"**：engine 真的在转，所以给它一个明确的等待条件。
        assert _wait_for(lambda: len(_beats(tmp_path)) >= 2)
        beats = _beats(tmp_path)
        assert [row["phase"] for row in beats] == ["liftoff", "landed"]
        assert beats[0]["tick"] == beats[1]["tick"] == 1
        # 起跳与落地是**同一拍**的两个 +1
        assert beats[0]["snapshot"] == beats[1]["snapshot"]
    finally:
        server.shutdown()


def test_two_submits_land_two_ticks(tmp_path: Path) -> None:
    """**一拍一次变更，不合并**：两次提交就是两拍，不是一拍。"""
    server = _start(tmp_path)
    try:
        _post(server, {"user_id": _HUMAN, "command": 'write docs/a.md "一"'})
        _post(server, {"user_id": _HUMAN, "command": 'write docs/b.md "二"'})

        assert _wait_for(lambda: len(_beats(tmp_path)) >= 4)
        beats = _beats(tmp_path)
        assert [row["tick"] for row in beats] == [1, 1, 2, 2]
        assert [row["phase"] for row in beats] == [
            "liftoff",
            "landed",
            "liftoff",
            "landed",
        ]
    finally:
        server.shutdown()


def test_a_rejected_submit_is_not_an_event(tmp_path: Path) -> None:
    """**被拒的不是事件**：语法错的提交不跳拍。

    拒绝本身留在 `executions` 里；`ticks.jsonl` 只记"有过一次到达并处理完"。
    """
    server = _start(tmp_path)
    try:
        with pytest.raises(urllib.error.HTTPError):
            _post(server, {"user_id": _HUMAN, "command": "write docs/a.md"})
        # 给 engine 一点时间；如果它错误地跳了拍，这里会抓到
        time.sleep(0.3)
        assert _beats(tmp_path) == []
    finally:
        server.shutdown()


def test_no_traffic_no_log(tmp_path: Path) -> None:
    """**空转不写**：什么都没发生，`ticks.jsonl` 一行都不该有。

    这是 01 §6.2 "空状态会导致极端堆积"那条的落点。阻塞式 `watch()` 让它在真的等，
    而不是一圈圈空转写"没事"。
    """
    server = _start(tmp_path)
    try:
        time.sleep(0.3)
        assert _beats(tmp_path) == []
        engine = server.engine
        assert engine is not None
        # 一圈都没转完（卡在 watch 里等），或者转了但没跳拍
        assert engine.stats.raised == 0
        assert engine.stats.idle == 0
    finally:
        server.shutdown()


# ---------------------------------------------------------------- 模型这一侧是 mock

def test_a_mock_model_submit_lands_a_tick(tmp_path: Path) -> None:
    """**模型来的也是同一条路**（X-7）：只是 `trigger` 记的来源不同。

    **模型这一侧是 mock**（用户 2026-11-01）：不接任何真实厂商，也没有任何"模型客户端"。
    `user_id` 以 `model:` 开头就够了——它只是**归因**，判定路径与人的**完全相同**，
    不存在"人发起的直接执行、模型发起的先询问"这种分叉。

    这条用例证明的是：**同一个 `POST /v1/commands`，换个 `user_id`，行为不变**。
    """
    server = _start(tmp_path, subject=_MOCK_MODEL)
    try:
        result = _post(
            server,
            {"user_id": _MOCK_MODEL, "command": 'write docs/m.md "模型写的"'},
        )
        # **不是 denied**：模型拿到了 grant，就和人拿到 grant 一样放行
        assert result["status"] == "ok"

        assert _wait_for(lambda: len(_beats(tmp_path)) >= 2)
        beats = _beats(tmp_path)
        assert [row["phase"] for row in beats] == ["liftoff", "landed"]
        # `trigger` 只归因：模型来的记 `model:ok`，人来的记 `human:ok`
        assert beats[0]["trigger"] == "model:ok"
    finally:
        server.shutdown()


def test_trigger_only_names_the_source_not_the_ruling(tmp_path: Path) -> None:
    """`trigger` 是**归因**，不参与判定：人来的记 `human:ok`，模型来的记 `model:...`。

    **被拒的提交也算一次到达**：它对发起方是有答案的（"你被拒了"），所以 `raise_`
    仍然跳一拍——这一拍的价值在于把"有一次被拒的外部事件"记在时间线上。
    `trigger` 里写的是什么结果，只是归因，不是判定。
    """
    server = _start(tmp_path, subject=_HUMAN)
    try:
        _post(server, {"user_id": _HUMAN, "command": 'write docs/a.md "人"'})
        _post(server, {"user_id": _MOCK_MODEL, "command": 'write docs/b.md "模型"'})
        assert _wait_for(lambda: len(_beats(tmp_path)) >= 4)
        time.sleep(0.2)
        beats = _beats(tmp_path)
        triggers = [row["trigger"] for row in beats]
        # **来源不同，路径相同**：只有 trigger 的字符串不一样
        assert triggers == ["human:ok", "human:ok", "model:denied", "model:denied"]
    finally:
        server.shutdown()


# ---------------------------------------------------------------- 关停

def test_shutdown_does_not_wait_for_a_blocked_watch(tmp_path: Path) -> None:
    """**停得下来**：`watch()` 阻塞在队列上时，`shutdown()` 不能干等。

    `Engine.stop()` 只叫醒自己的 while；叫醒 `watch()` 的是变化源的 `stop()`。
    少了任何一个，`join(timeout=5)` 都要白等 5 秒。
    """
    server = _start(tmp_path)
    started = time.monotonic()
    server.shutdown()
    elapsed = time.monotonic() - started
    assert elapsed < 3.0, f"关停用了 {elapsed:.1f}s，说明 watch() 没被叫醒"


def test_the_source_stops_accepting_after_stop(tmp_path: Path) -> None:
    """**停了以后不再接受**：迟到的请求不该再开拍。"""
    source = ChangeSource()
    source.stop()
    source.raise_("late")
    assert source.drain() == 0


# ---------------------------------------------------------------- 变化源本身

def test_watch_consumes_one_change(tmp_path: Path) -> None:
    """**"取一个"而不是"看一眼"**：一次 raise 只让 `watch()` 返回一次 `True`。"""
    source = ChangeSource()
    source.raise_("one")
    assert source.watch() is True
    thread_result: list[bool] = []
    waiter = threading.Thread(
        target=lambda: thread_result.append(source.watch())
    )
    waiter.start()
    # 没有第二次变化，它应该还阻塞着
    waiter.join(timeout=0.2)
    assert waiter.is_alive()
    source.stop()
    waiter.join(timeout=2)
    assert thread_result == [False]


def test_take_returns_the_current_change(tmp_path: Path) -> None:
    """`observe()` 登记、`raise_` 读得到；`process()` 才真正消费。"""
    source = ChangeSource()
    source.raise_("one")
    assert source.watch() is True
    # **起跳之前**读得到 trigger（`Signal` 就是在这时候读的）
    assert source.take_trigger() == "one"
    assert source.observe() is None  # 观察是 None（这一轮不判去重）
    # **处理之后才没有**
    assert source.process() is None
    assert source.take_trigger() is None
