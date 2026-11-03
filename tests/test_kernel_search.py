"""全库检索（U-3）：**索引是可丢弃的缓存，正文仍在 blob 里。**

判据来自 01 U-3：给一个词，在所有**曾经存在过**的内容里找到它，并指出**什么时候**。
证据（`docs/research/evidence/p0-2-fulltext-search.md`）：contentless FTS 表 + 一张
出现坐标表，索引可整个删掉重建。

验四件：

1. **索引是派生物**：同样的内容只索引一次；坐标每拍各记一条；删库重建结果不变。
2. **中英文都能子串命中**（trigram）；命中带拍号与路径。
3. **接入写路径**：一次成功的写之后就能搜到；被墓碑删掉的内容**仍然搜得到**
   （"曾经存在过"）。
4. **API**：空查询 400；有结果时形状稳定；窗口按拍过滤。
"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.api import Api
from reassay.kernel.grants import Grant
from reassay.kernel.interface import Gateway
from reassay.kernel.search import QUERY_LIMIT, SQLiteIndex


def _grant(gateway: Gateway, capability: str) -> None:
    gateway.kernel.issue_grant(
        Grant(
            grant_id=f"g-{capability}",
            subject="human:web",
            capability=capability,
            version=1,
            paths=("docs/",),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=9_999_999_999.0,
        )
    )


def _index(tmp_path: Path) -> SQLiteIndex:
    return SQLiteIndex(tmp_path / "index" / "search.db")


def test_indexes_once_per_digest_and_once_per_occurrence(tmp_path: Path) -> None:
    index = _index(tmp_path)
    body = b"def compute_total(items): return sum(items)"

    index.index(digest="d1", body=body, path="a.py", tick=3, snapshot="s3")
    index.index(digest="d1", body=body, path="a.py", tick=7, snapshot="s7")

    assert index.counts() == (1, 2)
    hits = index.query("compute_total")
    assert [hit.tick for hit in hits] == [3, 7]
    assert {hit.path for hit in hits} == {"a.py"}


def test_chinese_substring_is_searchable(tmp_path: Path) -> None:
    index = _index(tmp_path)
    index.index(
        digest="d2",
        body="这是一段中文正文，包含关键词：回滚引擎。".encode(),
        path="docs/zh.md",
        tick=1,
        snapshot="s1",
    )

    hits = index.query("回滚")

    assert len(hits) == 1
    assert hits[0].path == "docs/zh.md"
    assert "回滚" in hits[0].snippet


def test_missing_text_returns_nothing(tmp_path: Path) -> None:
    index = _index(tmp_path)
    index.index(digest="d3", body=b"hello", path="a.md", tick=1, snapshot="s1")

    assert index.query("not-there") == ()
    assert index.query("   ") == ()


def test_tick_window_filters_hits(tmp_path: Path) -> None:
    index = _index(tmp_path)
    for tick in (1, 5, 9):
        index.index(
            digest=f"d{tick}", body=b"needle", path="a.md", tick=tick, snapshot=f"s{tick}"
        )

    assert [h.tick for h in index.query("needle", tick_from=5)] == [5, 9]
    assert [h.tick for h in index.query("needle", tick_to=5)] == [1, 5]
    assert [h.tick for h in index.query("needle", tick_from=2, tick_to=6)] == [5]


def test_limit_is_capped(tmp_path: Path) -> None:
    index = _index(tmp_path)
    for tick in range(1, QUERY_LIMIT + 10):
        index.index(
            digest=f"d{tick}", body=b"x", path="a.md", tick=tick, snapshot="s"
        )

    assert len(index.query("x", limit=10_000)) == QUERY_LIMIT


def test_reopening_the_index_keeps_hits(tmp_path: Path) -> None:
    path = tmp_path / "index" / "search.db"
    first = SQLiteIndex(path)
    first.index(digest="d4", body=b"persisted body", path="a.md", tick=2, snapshot="s2")
    first.close()

    again = SQLiteIndex(path)

    assert [h.digest for h in again.query("persisted")] == ["d4"]


def test_a_write_is_searchable_and_survives_a_tombstone(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    _grant(gateway, "write")
    _grant(gateway, "delete_path")
    gateway.accept('write docs/a.md "the quick brown fox"', user_id="human:web")

    hits = gateway.search("quick")
    assert len(hits) == 1
    assert hits[0].path == "docs/a.md"

    # 删除是墓碑：看不见了，但"曾经存在过"仍然搜得到（U-3 的判据）。
    gateway.accept("delete_path docs/a.md", user_id="human:web")
    assert gateway.search("quick") != ()


def test_the_api_returns_coordinates_and_rejects_empty_queries(
    tmp_path: Path,
) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    _grant(gateway, "write")
    gateway.accept('write docs/a.md "alpha beta"', user_id="human:web")
    api = Api(gateway, state_dir=tmp_path)

    with pytest.raises(Exception):
        api.dispatch("GET", "/v1/search", b"", subject="human:web")

    response = api.dispatch(
        "GET", "/v1/search?q=alpha", b"", subject="human:web"
    )
    body = json.loads(response.body)

    assert response.status == 200
    assert body["count"] == 1
    assert body["hits"][0]["path"] == "docs/a.md"
    assert isinstance(body["hits"][0]["tick"], int)
    assert body["hits"][0]["snapshot"]


def test_the_api_validates_numeric_parameters(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    api = Api(gateway, state_dir=tmp_path)

    with pytest.raises(Exception):
        api.dispatch("GET", "/v1/search?q=x&limit=nope", b"", subject="human:web")
    with pytest.raises(Exception):
        api.dispatch("GET", "/v1/search?q=x&limit=0", b"", subject="human:web")


def test_the_tick_is_the_snapshot_ordinal(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    _grant(gateway, "write")
    gateway.accept('write docs/a.md "needle here"', user_id="human:web")

    hit = gateway.search("needle")[0]

    current = gateway.view().snapshots[-1]
    assert hit.tick == current.ordinal
    assert hit.snapshot == current.snapshot_id


def test_dropping_the_index_and_rebuilding_restores_every_hit(
    tmp_path: Path,
) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    _grant(gateway, "write")
    gateway.accept('write docs/a.md "alpha needle"', user_id="human:web")
    gateway.accept('write docs/b.md "beta needle"', user_id="human:web")
    assert len(gateway.search("needle")) == 2

    # 丢缓存：关连接、删库（WAL 两个伴生文件一起），再打开就是空索引。
    assert gateway.index is not None
    gateway.index.close()
    for name in ("search.db", "search.db-wal", "search.db-shm"):
        path = tmp_path / "index" / name
        if path.exists():
            path.unlink()

    fresh = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    assert fresh.search("needle") == ()

    written = fresh.rebuild_index()

    assert written >= 2
    hits = fresh.search("needle")
    assert len(hits) == 2
    assert {hit.path for hit in hits} == {"docs/a.md", "docs/b.md"}


def test_rebuild_over_http_reports_how_many_coordinates(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    _grant(gateway, "write")
    gateway.accept('write docs/a.md "gamma"', user_id="human:web")
    api = Api(gateway, state_dir=tmp_path)

    response = api.dispatch("POST", "/v1/search/rebuild", b"", subject="human:web")
    body = json.loads(response.body)

    assert response.status == 200
    assert body["occurrences"] >= 1
