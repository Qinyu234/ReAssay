"""全库检索：**索引是可丢弃的缓存，正文仍然只在内容寻址的 blob 里。**

需求（01 U-3）：给一个词，在所有**曾经存在过**的内容里找到它，并指出它**在哪一拍**。
所以索引要回答两件事，分开存：

```text
blob(digest, body)          正文表：这词出现在哪些 blob
occurrence(digest, tick, path, snapshot)   这些 blob 在哪一拍、哪个路径出现过
```

**同一个内容多次出现只索引一次**（digest 是主键），"第 3、7、12 拍都出现过"是三行坐标。
删掉索引文件不丢任何东西——`POST /v1/search/rebuild` 或再写一次即可重建。

## 现在只有 SQLite，PG 是以后的迁徙

用户 2026-11-03：**"先用 sqlite 做全部开发，以后再迁徙。"** 于是这一层只保留一个
实现（标准库 `sqlite3` + FTS5），**PG 实现删掉了**——不是不做，是"留着一个跑不了、
也验不了的实现"没有价值：等真迁徙时对着真库写一遍，比现在维护一段没人跑过的代码便宜。

迁徙的接缝留着：

- `SearchIndex` 是协议，`open_index()` 是唯一构造点，换后端只改这一个函数；
- 表形状是通用的（`blob` 一张、`occurrence` 一张），PG 侧对应
  `jsonb`/`text` + `tsvector` + `pg_trgm`，不需要改调用方。

## 量级（回答"总体量会不会大"）

本仓库实测（2026-11-03）：全部历史 **2,063 个对象 / 4.59 MB**（113 次提交，平均
每次约 40 KB，去重后）。按证据 p0-2 的比例，索引约语料的 0.43×（unicode61）到 3×
（trigram）——约 14 MB。**10 万次提交 ≈ 4 GB 语料 → 索引 1.7–12 GB**，那时该迁 PG。
现在远没到，SQLite 单文件足够。
"""

from __future__ import annotations

import sqlite3
from abc import ABC, abstractmethod
from dataclasses import dataclass
from pathlib import Path
from typing import Sequence

__all__ = [
    "Hit",
    "SearchError",
    "SearchIndex",
    "SQLiteIndex",
    "open_index",
    "QUERY_LIMIT",
]

#: 一次查询最多回多少条。**给上限比给分页简单，也够用。**
QUERY_LIMIT = 50

_SNIPPET = 160


class SearchError(Exception):
    """索引层错误。**检索失败不该让写失败**（调用方吞掉即可）。"""


@dataclass(frozen=True, slots=True)
class Hit:
    """一条命中：**内容 + 它出现在哪一拍哪个路径**。"""

    digest: str
    path: str
    tick: int
    snapshot: str
    snippet: str

    def to_json(self) -> dict[str, object]:
        return {
            "digest": self.digest,
            "path": self.path,
            "tick": self.tick,
            "snapshot": self.snapshot,
            "snippet": self.snippet,
        }


class SearchIndex(ABC):
    """索引协议。**两个后端必须同形**，调用方不分支。"""

    name: str = "abstract"

    @abstractmethod
    def index(
        self, *, digest: str, body: bytes, path: str, tick: int, snapshot: str
    ) -> None:
        """把一份内容挂到索引上，并记一条出现坐标。**重复调用无害。**"""

    @abstractmethod
    def query(
        self,
        text: str,
        *,
        limit: int = 20,
        tick_from: int | None = None,
        tick_to: int | None = None,
    ) -> tuple[Hit, ...]:
        """按词/子串查，按拍升序。"""

    @abstractmethod
    def close(self) -> None: ...

    def counts(self) -> tuple[int, int]:
        """`(blob 数, occurrence 数)`。**给 `/v1/search/status` 与测试用。**"""
        raise SearchError("这个后端没有实现 counts()。")


# ---------------------------------------------------------------- SQLite


class SQLiteIndex(SearchIndex):
    """标准库 `sqlite3` + FTS5。没有 FTS5 时退回 `LIKE`（慢但正确）。

    分词器优先 `trigram`：它按 3 字符滑窗建索引，**中英文都能子串命中**，
    这与"给一个词，找到它"的用法最接近（unicode61 会把整串中文当一个词元）。
    建表失败就退 `unicode61`，再失败就退 `LIKE`。
    """

    name = "sqlite"

    def __init__(self, path: Path) -> None:
        path.parent.mkdir(parents=True, exist_ok=True)
        self.path = path
        self._conn = sqlite3.connect(str(path), check_same_thread=False)
        self._conn.execute("PRAGMA journal_mode=WAL")
        self._mode = self._prepare()

    def _prepare(self) -> str:
        conn = self._conn
        conn.execute(
            "CREATE TABLE IF NOT EXISTS blob_id ("
            " id INTEGER PRIMARY KEY, digest TEXT NOT NULL UNIQUE)"
        )
        conn.execute(
            "CREATE TABLE IF NOT EXISTS occurrence ("
            " digest TEXT NOT NULL, tick INTEGER NOT NULL, path TEXT NOT NULL,"
            " snapshot TEXT NOT NULL,"
            " PRIMARY KEY (digest, tick, path)) WITHOUT ROWID"
        )
        conn.execute("CREATE INDEX IF NOT EXISTS occ_tick ON occurrence(tick)")
        # 正文另存一份：**短查询（<3 字符）走它**。trigram 的最小匹配长度是 3，
        # 而中文两字词（"回滚"、"授权"）遍地都是，只靠 trigram 会"搜不到"。
        conn.execute(
            "CREATE TABLE IF NOT EXISTS blob_body ("
            " digest TEXT PRIMARY KEY, body TEXT NOT NULL)"
        )
        for tokenizer in ("trigram", "unicode61"):
            try:
                conn.execute(
                    "CREATE VIRTUAL TABLE IF NOT EXISTS blob_fts USING fts5("
                    f" body, content='', tokenize='{tokenizer}')"
                )
                conn.commit()
                return f"fts5:{tokenizer}"
            except sqlite3.OperationalError:
                continue
        conn.commit()
        return "like"

    def index(
        self, *, digest: str, body: bytes, path: str, tick: int, snapshot: str
    ) -> None:
        text = body.decode("utf-8", "replace")
        conn = self._conn
        row = conn.execute(
            "SELECT id FROM blob_id WHERE digest = ?", (digest,)
        ).fetchone()
        if row is None:
            cursor = conn.execute(
                "INSERT INTO blob_id(digest) VALUES (?)", (digest,)
            )
            rowid = cursor.lastrowid
            conn.execute(
                "INSERT OR REPLACE INTO blob_body(digest, body) VALUES (?, ?)",
                (digest, text),
            )
            if self._mode != "like":
                conn.execute(
                    "INSERT INTO blob_fts(rowid, body) VALUES (?, ?)",
                    (rowid, text),
                )
        conn.execute(
            "INSERT OR IGNORE INTO occurrence(digest, tick, path, snapshot)"
            " VALUES (?, ?, ?, ?)",
            (digest, tick, path, snapshot),
        )
        conn.commit()

    def query(
        self,
        text: str,
        *,
        limit: int = 20,
        tick_from: int | None = None,
        tick_to: int | None = None,
    ) -> tuple[Hit, ...]:
        clean = text.strip()
        if not clean:
            return ()
        limit = max(1, min(limit, QUERY_LIMIT))
        where, params = _window_sql(tick_from, tick_to)
        # **短查询走 LIKE**：trigram 的最小匹配长度是 3 个码点，中文两字词比它短。
        if self._mode == "like" or len(clean) < 3:
            sql = (
                "SELECT b.digest, o.path, o.tick, o.snapshot,"
                " substr(b.body, 1, ?) FROM blob_body b"
                " JOIN occurrence o ON o.digest = b.digest"
                f" WHERE b.body LIKE ?{where}"
                " ORDER BY o.tick LIMIT ?"
            )
            args: list[object] = [_SNIPPET, f"%{clean}%", *params, limit]
        else:
            sql = (
                "SELECT b.digest, o.path, o.tick, o.snapshot,"
                " snippet(blob_fts, 0, '', '', '…', 12) FROM blob_fts f"
                " JOIN blob_id b ON b.id = f.rowid"
                " JOIN occurrence o ON o.digest = b.digest"
                f" WHERE blob_fts MATCH ?{where}"
                " ORDER BY o.tick LIMIT ?"
            )
            args = [_quote_fts(clean), *params, limit]
        rows = self._conn.execute(sql, args).fetchall()
        return tuple(
            Hit(
                digest=str(row[0]),
                path=str(row[1]),
                tick=int(row[2]),
                snapshot=str(row[3]),
                snippet=str(row[4] or ""),
            )
            for row in rows
        )

    def counts(self) -> tuple[int, int]:
        blobs = self._conn.execute("SELECT count(*) FROM blob_id").fetchone()[0]
        occ = self._conn.execute("SELECT count(*) FROM occurrence").fetchone()[0]
        return int(blobs), int(occ)

    def close(self) -> None:
        self._conn.close()


# ---------------------------------------------------------------- 工具


def open_index(state_dir: str | Path) -> SearchIndex:
    """**唯一的构造点。** 以后换后端只改这里（现在只有 SQLite）。"""
    return SQLiteIndex(Path(state_dir) / "index" / "search.db")


def _quote_fts(text: str) -> str:
    """FTS5 的查询串：**整个当短语**，双引号转义成两个。

    不做成用户可写的查询语法（`AND` / `NEAR` / 列过滤）：这里的用途是"找一个词"，
    而语法面越大，越容易把用户输入变成解析错误。
    """
    return '"' + text.replace('"', '""') + '"'


def _window_sql(
    tick_from: int | None, tick_to: int | None, *, placeholder: str = "?"
) -> tuple[str, list[object]]:
    clauses: list[str] = []
    params: list[object] = []
    if tick_from is not None:
        clauses.append(f"o.tick >= {placeholder}")
        params.append(tick_from)
    if tick_to is not None:
        clauses.append(f"o.tick <= {placeholder}")
        params.append(tick_to)
    return (" AND " + " AND ".join(clauses) if clauses else ""), params
