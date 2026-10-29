"""只读对账层：DuckDB 直接查 JSONL/Parquet，**不进入写入路径**。

设计见 [04-design.md](../04-design.md) §5.6 / §9 步骤 10。写入层仍是文件或
PostgreSQL；DuckDB 只 attach 导出的台账，跑 SQL、做对账、导 Parquet。
这样"写入层选型"与"查询层选型"解耦，查询引擎坏了不丢真相。

依赖：`duckdb`（可选）。没有安装时显式 `AnalyticsUnavailable`，不静默
退回手写扫描。
"""

from __future__ import annotations

import json
from pathlib import Path
from typing import Any

__all__ = [
    "AnalyticsUnavailable",
    "LedgerQuery",
    "QueryError",
]


class QueryError(RuntimeError):
    """查询层错误。"""


class AnalyticsUnavailable(QueryError):
    """没有安装 duckdb。"""


def _require_duckdb() -> Any:
    try:
        import duckdb  # noqa: PLC0415
    except ModuleNotFoundError as exc:  # pragma: no cover - 环境分支
        raise AnalyticsUnavailable(
            "没有安装 duckdb；只读对账层不可用。"
            "安装：uv pip install 'duckdb>=2.0'"
        ) from exc
    return duckdb


class LedgerQuery:
    """一个只读 DuckDB 连接上的台账视图。"""

    def __init__(
        self,
        *,
        facts_path: str | Path | None = None,
        actions_path: str | Path | None = None,
        snapshots_path: str | Path | None = None,
    ) -> None:
        self._duckdb = _require_duckdb()
        self._conn: Any = self._duckdb.connect(":memory:")
        self._create(
            "facts",
            facts_path,
            """
            seq BIGINT, kind VARCHAR, subject VARCHAR, snapshot VARCHAR,
            trace_id VARCHAR, payload VARCHAR, evidence VARCHAR,
            "at" DOUBLE, previous VARCHAR, digest VARCHAR
            """,
        )
        self._create(
            "actions",
            actions_path,
            """
            action_id VARCHAR, capability VARCHAR, target VARCHAR,
            actor VARCHAR, state VARCHAR, trace_id VARCHAR, snapshot VARCHAR,
            created_at DOUBLE, updated_at DOUBLE, attempt BIGINT,
            result VARCHAR, artifact VARCHAR, after VARCHAR, error VARCHAR,
            note VARCHAR, lease_until DOUBLE, lease_owner VARCHAR
            """,
        )
        self._create(
            "snapshots",
            snapshots_path,
            "snapshot_id VARCHAR, ordinal BIGINT, parent VARCHAR, versions VARCHAR",
        )
        self._conn.execute(
            """
            CREATE OR REPLACE VIEW current_actions AS
            SELECT * FROM (
                SELECT *, row_number() OVER (
                    PARTITION BY action_id ORDER BY updated_at DESC
                ) AS _rn
                FROM actions
            ) WHERE _rn = 1
            """
        )

    def _create(
        self,
        name: str,
        path: str | Path | None,
        empty_columns: str,
    ) -> None:
        if path is None:
            self._conn.execute(f"CREATE TABLE {name} ({empty_columns})")
            return
        target = Path(path)
        if not target.exists() or target.stat().st_size == 0:
            self._conn.execute(f"CREATE TABLE {name} ({empty_columns})")
            return
        literal = str(target).replace("\\", "/").replace("'", "''")
        self._conn.execute(
            f"CREATE OR REPLACE VIEW {name} AS "
            f"SELECT * FROM read_json_auto('{literal}')"
        )

    def close(self) -> None:
        self._conn.close()

    def __enter__(self) -> LedgerQuery:
        return self

    def __exit__(self, *exc: object) -> None:
        self.close()

    def query(
        self, sql: str, params: tuple[object, ...] | None = None
    ) -> list[dict[str, object]]:
        cursor = self._conn.execute(sql, params or ())
        columns = [item[0] for item in cursor.description]
        return [dict(zip(columns, row, strict=True)) for row in cursor.fetchall()]

    def summary(self) -> dict[str, int]:
        rows = self.query(
            """
            SELECT
              (SELECT count(*) FROM facts) AS facts,
              (SELECT count(*) FROM current_actions) AS actions,
              (SELECT count(*) FROM current_actions WHERE state = 'pending') AS pending,
              (SELECT count(*) FROM snapshots) AS snapshots
            """
        )
        row = rows[0]
        return {key: int(str(value)) for key, value in row.items()}

    def pending(self) -> list[dict[str, object]]:
        return self.query(
            """
            SELECT action_id, capability, target, actor, state,
                   lease_until, lease_owner, note
            FROM current_actions
            WHERE state = 'pending'
            ORDER BY action_id
            """
        )

    def recent_facts(self, limit: int = 20) -> list[dict[str, object]]:
        if limit < 0:
            raise ValueError("limit 不能为负。")
        return self.query(
            """
            SELECT seq, kind, subject, snapshot, payload, evidence, "at", digest
            FROM facts
            ORDER BY seq DESC
            LIMIT ?
            """,
            (limit,),
        )

    def facts_by_kind(self) -> list[dict[str, object]]:
        return self.query(
            "SELECT kind, count(*) AS n FROM facts GROUP BY kind ORDER BY kind"
        )

    def export_parquet(self, sql: str, destination: str | Path) -> Path:
        """把一条只读查询导出成 Parquet。**不改源台账。**"""
        target = Path(destination)
        target.parent.mkdir(parents=True, exist_ok=True)
        literal = str(target).replace("\\", "/").replace("'", "''")
        self._conn.execute(
            f"COPY ({sql}) TO '{literal}' (FORMAT PARQUET, COMPRESSION ZSTD)"
        )
        return target

    def dump_jsonl(self, sql: str) -> str:
        """把查询结果导成 JSONL 文本。**给直读/审计用。**"""
        rows = self.query(sql)
        return "\n".join(
            json.dumps(row, sort_keys=True, ensure_ascii=False) for row in rows
        )
