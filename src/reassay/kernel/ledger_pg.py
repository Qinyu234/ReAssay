"""PostgreSQL 台账：**git 存真相，PG 存"发生过什么"的索引与查询。**

设计见 `docs/04-design.md` §5。这里只落三件事：

1. **三本台账**：事实链、动作三态（带租约）、预算预留/结算；
2. **快照索引镜像**：`snapshots` 表引用 git commit；权威方向是 git → PG，
   表可以整体删除后从对象库重建；
3. **崩溃原子性**：调用方先写 commit，再在**单个 PG 事务**里写台账行。
   本模块不替调用方决定那个顺序，只保证单次台账写入是原子的。

纪律（§5.2 的圈定）：

- 结构字段显式列；载荷用 JSONB，但额外保留 `*_text` 列以保住事实哈希的
  **逐字**输入——哈希链覆盖的是文本，不是 JSONB 重排后的形态。
- 一致性单位仍是快照，不是事务。PG 事务只保证"一条台账记录完整落盘"。
- 没有 PG 时，文件台账仍然能读全部历史；本模块是可选适配器。

依赖：`psycopg>=3.3`。测试用 `REASSAY_TEST_PG_DSN` 指向一个真实 PostgreSQL；
没有设置时相关测试跳过，不伪装成通过。
"""

from __future__ import annotations

import calendar
import json
from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Any, Mapping

from .actions import (
    Action,
    ActionJournal,
    ActionState,
    DuplicateAction,
    IllegalTransition,
    LeaseHeld,
)
from .budget import (
    BudgetExceeded,
    BudgetLedger,
    Quote,
    QuoteViolated,
    Reservation,
    UnpricedCall,
    UnknownReservation,
    _Settlement,
)
from .facts import Fact, FactKind, FactLog, build_fact
from .persist import LooseObjectStore, SnapshotLog, _validate_transition
from .session import Kernel
from .state import StateSnapshot, VersionedWorkspace

__all__ = [
    "LedgerUnavailable",
    "PgLedger",
    "PgFactLog",
    "PgActionJournal",
    "PgBudgetLedger",
    "PgSnapshotIndex",
    "open_pg_kernel",
    "SCHEMA_VERSION",
    "fact_partition_name",
]


SCHEMA_VERSION = 1
_FACT_LOCK = "reassay.facts"


class LedgerUnavailable(RuntimeError):
    """没有 psycopg，或连不上 PostgreSQL。**不降级到静默丢账。**"""


def _require_psycopg() -> Any:
    try:
        import psycopg  # noqa: PLC0415 — 可选依赖，按需导入
    except ModuleNotFoundError as exc:  # pragma: no cover - 环境分支
        raise LedgerUnavailable(
            "没有安装 psycopg；PostgreSQL 台账不可用。"
            "安装：uv pip install 'psycopg[binary]>=3.3.6'"
        ) from exc
    return psycopg


def _jsonb(value: object) -> Any:
    from psycopg.types.json import Jsonb  # noqa: PLC0415

    return Jsonb(value)


def _parse_json(text: str, *, field: str) -> object:
    try:
        return json.loads(text)
    except json.JSONDecodeError as exc:
        raise ValueError(f"{field} 不是合法 JSON：{exc}") from exc


def _quote_json(quote: Quote) -> dict[str, object]:
    return {
        "quote_id": quote.quote_id,
        "amount": quote.amount,
        "currency": quote.currency,
    }


def _quote_from_json(row: object) -> Quote:
    if not isinstance(row, Mapping):
        raise ValueError("报价必须是 JSON 对象。")
    return Quote(
        quote_id=str(row["quote_id"]),
        amount=int(str(row["amount"])),
        currency=str(row.get("currency", "micro")),
    )


def fact_partition_name(moment: datetime) -> str:
    """事实分区名。**按月 RANGE 分区，旧分区 detach 即归档。**"""
    return f"facts_{moment.year:04d}_{moment.month:02d}"


def _month_bounds(moment: datetime) -> tuple[datetime, datetime]:
    start = datetime(moment.year, moment.month, 1, tzinfo=timezone.utc)
    if moment.month == 12:
        end = datetime(moment.year + 1, 1, 1, tzinfo=timezone.utc)
    else:
        end = datetime(moment.year, moment.month + 1, 1, tzinfo=timezone.utc)
    return start, end


def _month_start(moment: datetime) -> datetime:
    return datetime(moment.year, moment.month, 1, tzinfo=timezone.utc)


def _coerce_utc(moment: datetime | float) -> datetime:
    if isinstance(moment, datetime):
        return moment.astimezone(timezone.utc)
    return datetime.fromtimestamp(moment, tz=timezone.utc)


def _sql_timestamp(moment: datetime) -> str:
    """已经由本月边界生成，不含用户输入；只用字面量是因为分区界限不能参数化。"""
    return "'" + moment.astimezone(timezone.utc).isoformat() + "'"


class PgLedger:
    """一个 PostgreSQL 连接上的三本台账 + 快照索引。"""

    def __init__(
        self,
        dsn: str,
        *,
        schema: str = "reassay",
        connect: bool = True,
    ) -> None:
        if not schema.isidentifier():
            raise ValueError("schema 必须是合法标识符。")
        self._schema = schema
        self._dsn = dsn
        self._psycopg = _require_psycopg()
        self._conn: Any | None = None
        if connect:
            self.connect()

    @property
    def schema(self) -> str:
        return self._schema

    @property
    def connection(self) -> Any:
        if self._conn is None:
            raise LedgerUnavailable("PostgreSQL 连接尚未打开。")
        return self._conn

    def connect(self) -> None:
        self._conn = self._psycopg.connect(self._dsn, autocommit=False)

    def close(self) -> None:
        if self._conn is not None:
            self._conn.close()
            self._conn = None

    def __enter__(self) -> PgLedger:
        return self

    def __exit__(self, *exc: object) -> None:
        self.close()

    # ------------------------------------------------------------- DDL

    def initialize(self, *, now: datetime | None = None) -> None:
        """建 schema、三表、默认分区与当前/下月分区。幂等。"""
        moment = _coerce_utc(now) if now is not None else datetime.now(timezone.utc)
        with self.connection.transaction():
            cur = self.connection.cursor()
            cur.execute(f"CREATE SCHEMA IF NOT EXISTS {self._schema}")
            cur.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.snapshots (
                    ordinal bigint PRIMARY KEY,
                    snapshot_id text NOT NULL UNIQUE,
                    parent text,
                    commit_id text NOT NULL,
                    at timestamptz NOT NULL,
                    payload jsonb NOT NULL
                )
                """
            )
            cur.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.facts (
                    seq bigint NOT NULL,
                    kind text NOT NULL,
                    subject text NOT NULL,
                    snapshot text NOT NULL,
                    trace_id text NOT NULL,
                    payload jsonb NOT NULL,
                    payload_text text NOT NULL,
                    evidence jsonb,
                    evidence_text text,
                    at double precision NOT NULL,
                    previous text,
                    digest text NOT NULL,
                    recorded_at timestamptz NOT NULL DEFAULT now()
                ) PARTITION BY RANGE (recorded_at)
                """
            )
            cur.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.facts_default
                PARTITION OF {self._schema}.facts DEFAULT
                """
            )
            cur.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.actions (
                    action_id text NOT NULL,
                    revision bigint NOT NULL,
                    capability text NOT NULL,
                    target text NOT NULL,
                    actor text NOT NULL,
                    state text NOT NULL,
                    trace_id text NOT NULL,
                    snapshot text NOT NULL,
                    created_at double precision NOT NULL,
                    updated_at double precision NOT NULL,
                    attempt integer NOT NULL DEFAULT 1,
                    result text,
                    artifact text,
                    after text,
                    error text,
                    note text,
                    lease_until double precision,
                    lease_owner text,
                    PRIMARY KEY (action_id, revision)
                )
                """
            )
            cur.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.action_head (
                    action_id text PRIMARY KEY,
                    revision bigint NOT NULL,
                    state text NOT NULL
                )
                """
            )
            cur.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.budget_entries (
                    entry_id bigserial PRIMARY KEY,
                    kind text NOT NULL CHECK (kind IN ('reserve', 'settle', 'release')),
                    reservation_id text NOT NULL,
                    quote_id text,
                    amount bigint,
                    currency text,
                    at double precision NOT NULL,
                    recorded_at timestamptz NOT NULL DEFAULT now()
                )
                """
            )
            cur.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.budget_head (
                    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
                    limit_micro bigint NOT NULL CHECK (limit_micro >= 0),
                    spent_micro bigint NOT NULL DEFAULT 0 CHECK (spent_micro >= 0)
                )
                """
            )
            cur.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.schema_version (
                    version integer PRIMARY KEY,
                    applied_at timestamptz NOT NULL DEFAULT now()
                )
                """
            )
            cur.execute(
                f"INSERT INTO {self._schema}.schema_version (version) "
                "VALUES (%s) ON CONFLICT DO NOTHING",
                (SCHEMA_VERSION,),
            )
        self.ensure_fact_partition(_month_start(moment))
        self.ensure_fact_partition(_month_start(_add_month(moment)))

    def ensure_fact_partition(self, month: datetime) -> str:
        """为给定月份建 RANGE 分区。**已存在则幂等。**"""
        start, end = _month_bounds(_month_start(month))
        name = fact_partition_name(start)
        with self.connection.transaction():
            self.connection.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.{name}
                PARTITION OF {self._schema}.facts
                FOR VALUES FROM ({_sql_timestamp(start)})
                TO ({_sql_timestamp(end)})
                """
            )
        return name

    def detach_fact_partition(self, name: str) -> None:
        """把旧分区摘下来归档。**表还在，历史不丢。**"""
        if not name.startswith("facts_") or not name.replace("_", "").isalnum():
            raise ValueError(f"不是合法的事实分区名：{name!r}")
        with self.connection.transaction():
            self.connection.execute(
                f"ALTER TABLE {self._schema}.facts "
                f"DETACH PARTITION {self._schema}.{name}"
            )

    def fact_partitions(self) -> tuple[str, ...]:
        rows = self.connection.execute(
            """
            SELECT inhrelid::regclass::text
            FROM pg_inherits
            WHERE inhparent = %s::regclass
            ORDER BY 1
            """,
            (f"{self._schema}.facts",),
        ).fetchall()
        self.connection.commit()
        return tuple(str(row[0]).split(".")[-1] for row in rows)

    # ------------------------------------------------------------- 台账

    def facts(self) -> PgFactLog:
        return PgFactLog(self.connection, schema=self._schema)

    def actions(self) -> PgActionJournal:
        return PgActionJournal(self.connection, schema=self._schema)

    def budget(self, *, limit: int) -> PgBudgetLedger:
        return PgBudgetLedger(
            self.connection, schema=self._schema, limit=limit
        )

    def snapshots(self) -> PgSnapshotIndex:
        return PgSnapshotIndex(self.connection, schema=self._schema)


class PgFactLog(FactLog):
    """事实链的 PG 适配器。**追加在单事务内完成，加载时重验整条链。**"""

    def __init__(self, connection: Any, *, schema: str = "reassay") -> None:
        super().__init__()
        self._conn = connection
        self._schema = schema
        rows = connection.execute(
            f"""
            SELECT seq, kind, subject, snapshot, trace_id, payload_text,
                   evidence_text, at, previous, digest
            FROM {schema}.facts
            ORDER BY seq
            """
        ).fetchall()
        for row in rows:
            self._facts.append(
                Fact(
                    seq=int(row[0]),
                    kind=FactKind(str(row[1])),
                    subject=str(row[2]),
                    snapshot=str(row[3]),
                    trace_id=str(row[4]),
                    payload=str(row[5]),
                    evidence=None if row[6] is None else str(row[6]),
                    at=float(row[7]),
                    previous=None if row[8] is None else str(row[8]),
                    digest=str(row[9]),
                )
            )
        try:
            self.verify()
        except Exception:
            self._facts.clear()
            raise
        connection.commit()

    def append(
        self,
        *,
        kind: FactKind,
        subject: str,
        snapshot: str,
        trace_id: str,
        payload: str,
        at: float,
        evidence: str | None = None,
    ) -> Fact:
        recorded_at = datetime.now(timezone.utc)
        with self._conn.transaction():
            self._ensure_partition(recorded_at)
            self._conn.execute(
                "SELECT pg_advisory_xact_lock(hashtext(%s))",
                (_FACT_LOCK,),
            )
            last = self._conn.execute(
                f"SELECT seq, digest FROM {self._schema}.facts "
                "ORDER BY seq DESC LIMIT 1"
            ).fetchone()
            seq = 1 if last is None else int(last[0]) + 1
            previous = None if last is None else str(last[1])
            fact = build_fact(
                seq=seq,
                kind=kind,
                subject=subject,
                snapshot=snapshot,
                trace_id=trace_id,
                payload=payload,
                at=at,
                previous=previous,
                evidence=evidence,
            )
            self._conn.execute(
                f"""
                INSERT INTO {self._schema}.facts
                    (seq, kind, subject, snapshot, trace_id, payload,
                     payload_text, evidence, evidence_text, at, previous,
                     digest, recorded_at)
                VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)
                """,
                (
                    fact.seq,
                    fact.kind.value,
                    fact.subject,
                    fact.snapshot,
                    fact.trace_id,
                    _jsonb(_parse_json(fact.payload, field="payload")),
                    fact.payload,
                    (
                        None
                        if fact.evidence is None
                        else _jsonb(_parse_json(fact.evidence, field="evidence"))
                    ),
                    fact.evidence,
                    fact.at,
                    fact.previous,
                    fact.digest,
                    recorded_at,
                ),
            )
        self._facts.append(fact)
        return fact

    def _ensure_partition(self, moment: datetime) -> None:
        name = fact_partition_name(moment)
        exists = self._conn.execute(
            "SELECT to_regclass(%s)",
            (f"{self._schema}.{name}",),
        ).fetchone()
        if exists is None or exists[0] is None:
            start, end = _month_bounds(moment)
            self._conn.execute(
                f"""
                CREATE TABLE IF NOT EXISTS {self._schema}.{name}
                PARTITION OF {self._schema}.facts
                FOR VALUES FROM ({_sql_timestamp(start)})
                TO ({_sql_timestamp(end)})
                """
            )

    def by_kind(self, kind: FactKind) -> tuple[Fact, ...]:
        return tuple(fact for fact in self._facts if fact.kind is kind)


class PgActionJournal(ActionJournal):
    """动作台账：**每次状态转移追加一行，action_head 指向当前 revision。**

    取件用 ``SELECT ... FOR UPDATE SKIP LOCKED``：拿不到行就是别人在跑，
    不是失败。租约过期后重取；重启对账用 `expired()` + `reconcile_expired()`。
    """

    def __init__(self, connection: Any, *, schema: str = "reassay") -> None:
        super().__init__()
        self._conn = connection
        self._schema = schema
        rows = connection.execute(
            f"""
            SELECT action_id, revision, capability, target, actor, state,
                   trace_id, snapshot, created_at, updated_at, attempt,
                   result, artifact, after, error, note, lease_until,
                   lease_owner
            FROM {schema}.actions
            ORDER BY action_id, revision
            """
        ).fetchall()
        loaded: dict[str, Action] = {}
        revisions: dict[str, int] = {}
        for row in rows:
            action = Action(
                action_id=str(row[0]),
                capability=str(row[2]),
                target=str(row[3]),
                actor=str(row[4]),
                state=ActionState(str(row[5])),
                trace_id=str(row[6]),
                snapshot=str(row[7]),
                created_at=float(row[8]),
                updated_at=float(row[9]),
                attempt=int(row[10]),
                result=None if row[11] is None else str(row[11]),
                artifact=None if row[12] is None else str(row[12]),
                after=None if row[13] is None else str(row[13]),
                error=None if row[14] is None else str(row[14]),
                note=None if row[15] is None else str(row[15]),
                lease_until=None if row[16] is None else float(row[16]),
                lease_owner=None if row[17] is None else str(row[17]),
            )
            revision = int(row[1])
            previous = loaded.get(action.action_id)
            if previous is None:
                if revision != 1:
                    raise ValueError(
                        f"动作 {action.action_id!r} 的第一条 revision 是 "
                        f"{revision}，应为 1。"
                    )
                if action.state is not ActionState.PENDING:
                    raise ValueError(
                        f"动作 {action.action_id!r} 第一次出现必须 pending。"
                    )
            else:
                expected = revisions[action.action_id] + 1
                if revision != expected:
                    raise ValueError(
                        f"动作 {action.action_id!r} 的 revision "
                        f"{revision} 不连续，应为 {expected}。"
                    )
                _validate_transition(previous, action, line=revision)
            loaded[action.action_id] = action
            revisions[action.action_id] = revision
        self._actions = loaded
        connection.commit()

    def begin(
        self,
        *,
        action_id: str,
        capability: str,
        target: str,
        actor: str,
        trace_id: str,
        snapshot: str,
        now: float,
        attempt: int = 1,
    ) -> Action:
        with self._conn.transaction():
            exists = self._conn.execute(
                f"SELECT 1 FROM {self._schema}.action_head WHERE action_id = %s",
                (action_id,),
            ).fetchone()
            if exists is not None:
                raise DuplicateAction(
                    f"动作 {action_id!r} 已存在；幂等键不能复用。"
                )
            action = super().begin(
                action_id=action_id,
                capability=capability,
                target=target,
                actor=actor,
                trace_id=trace_id,
                snapshot=snapshot,
                now=now,
                attempt=attempt,
            )
            try:
                self._insert(action, revision=1)
                self._conn.execute(
                    f"INSERT INTO {self._schema}.action_head "
                    "(action_id, revision, state) VALUES (%s, 1, %s)",
                    (action_id, action.state.value),
                )
            except BaseException:
                self._actions.pop(action_id, None)
                raise
        return action

    def succeed(
        self,
        action_id: str,
        *,
        result: str,
        artifact: str | None = None,
        after: str | None = None,
        now: float,
    ) -> Action:
        previous = self.get(action_id)
        action = super().succeed(
            action_id, result=result, artifact=artifact, after=after, now=now
        )
        if action == previous:
            return action
        try:
            self._append_transition(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def fail(self, action_id: str, *, error: str, now: float) -> Action:
        previous = self.get(action_id)
        action = super().fail(action_id, error=error, now=now)
        if action == previous:
            return action
        try:
            self._append_transition(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def cancel(self, action_id: str, *, reason: str, now: float) -> Action:
        previous = self.get(action_id)
        action = super().cancel(action_id, reason=reason, now=now)
        if action == previous:
            return action
        try:
            self._append_transition(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def claim(
        self,
        action_id: str,
        *,
        owner: str,
        lease_seconds: float,
        now: float,
    ) -> Action:
        """用行锁取件。**拿不到锁或租约未过期都抛 `LeaseHeld`。**"""
        if not owner:
            raise ValueError("租约必须有 owner。")
        if lease_seconds <= 0:
            raise ValueError("租约时长必须为正。")
        with self._conn.transaction():
            row = self._conn.execute(
                f"""
                SELECT state, lease_until, lease_owner
                FROM {self._schema}.actions
                WHERE action_id = %s
                ORDER BY revision DESC
                LIMIT 1
                FOR UPDATE SKIP LOCKED
                """,
                (action_id,),
            ).fetchone()
            if row is None:
                raise LeaseHeld(
                    f"动作 {action_id!r} 正在被另一个执行者取件。"
                )
            state, lease_until, lease_owner = row
            if ActionState(str(state)) is not ActionState.PENDING:
                raise IllegalTransition(
                    f"动作 {action_id!r} 已是 {state}，不能再取件。"
                )
            if (
                lease_until is not None
                and float(lease_until) > now
                and lease_owner is not None
                and str(lease_owner) != owner
            ):
                raise LeaseHeld(
                    f"动作 {action_id!r} 的租约由 {lease_owner!r} 持有到 "
                    f"{lease_until}。"
                )
            previous = self.get(action_id)
            action = super().claim(
                action_id, owner=owner, lease_seconds=lease_seconds, now=now
            )
            try:
                self._append_transition(action)
            except BaseException:
                self._actions[action_id] = previous
                raise
        return action

    def release_lease(self, action_id: str, *, now: float) -> Action:
        previous = self.get(action_id)
        action = super().release_lease(action_id, now=now)
        if action == previous:
            return action
        try:
            self._append_transition(action)
        except BaseException:
            self._actions[action_id] = previous
            raise
        return action

    def _append_transition(self, action: Action) -> None:
        with self._conn.transaction():
            head = self._conn.execute(
                f"SELECT revision FROM {self._schema}.action_head "
                "WHERE action_id = %s FOR UPDATE",
                (action.action_id,),
            ).fetchone()
            if head is None:
                raise ValueError(f"动作 {action.action_id!r} 没有台账头。")
            revision = int(head[0]) + 1
            self._insert(action, revision=revision)
            self._conn.execute(
                f"UPDATE {self._schema}.action_head SET revision = %s, state = %s "
                "WHERE action_id = %s",
                (revision, action.state.value, action.action_id),
            )

    def _insert(self, action: Action, *, revision: int) -> None:
        self._conn.execute(
            f"""
            INSERT INTO {self._schema}.actions
                (action_id, revision, capability, target, actor, state,
                 trace_id, snapshot, created_at, updated_at, attempt, result,
                 artifact, after, error, note, lease_until, lease_owner)
            VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s,
                    %s, %s, %s, %s, %s)
            """,
            (
                action.action_id,
                revision,
                action.capability,
                action.target,
                action.actor,
                action.state.value,
                action.trace_id,
                action.snapshot,
                action.created_at,
                action.updated_at,
                action.attempt,
                action.result,
                action.artifact,
                action.after,
                action.error,
                action.note,
                action.lease_until,
                action.lease_owner,
            ),
        )


class PgBudgetLedger(BudgetLedger):
    """预算台账：**entries 只增；head 保存 limit/spent。**

    单写者假设：同一时刻由一个内核进程结算。多进程并发时由
    `budget_head` 行锁串行化；跨进程重放 entries 见 `open_pg_kernel`。
    """

    def __init__(self, connection: Any, *, schema: str = "reassay", limit: int) -> None:
        self._conn = connection
        self._schema = schema
        head = connection.execute(
            f"SELECT limit_micro, spent_micro FROM {schema}.budget_head "
            "WHERE singleton"
        ).fetchone()
        if head is None:
            connection.execute(
                f"INSERT INTO {schema}.budget_head "
                "(singleton, limit_micro, spent_micro) VALUES (true, %s, 0)",
                (limit,),
            )
            connection.commit()
            spent = 0
        else:
            if int(head[0]) != limit:
                raise ValueError(
                    f"预算上限已是 {head[0]}，不能在这里改成 {limit}。"
                )
            spent = int(head[1])
        super().__init__(limit=limit, spent=spent)
        self._rebuild_entries()
        connection.commit()

    def _rebuild_entries(self) -> None:
        rows = self._conn.execute(
            f"""
            SELECT kind, reservation_id, quote_id, amount, currency, at
            FROM {self._schema}.budget_entries
            ORDER BY entry_id
            """
        ).fetchall()
        for kind, reservation_id, quote_id, amount, currency, at in rows:
            rid = str(reservation_id)
            if kind == "reserve":
                quote = Quote(
                    quote_id=str(quote_id),
                    amount=int(amount),
                    currency=str(currency or "micro"),
                )
                self._reservations[rid] = Reservation(
                    reservation_id=rid,
                    quote=quote,
                    amount=int(amount),
                    reserved_at=float(at),
                )
            elif kind == "settle":
                self._reservations.pop(rid, None)
                self._settled[rid] = _Settlement(
                    reservation_id=rid, actual=int(amount)
                )
            elif kind == "release":
                self._reservations.pop(rid, None)
            else:  # pragma: no cover - CHECK 约束挡住
                raise ValueError(f"未知预算条目 {kind!r}")

    def reserve(self, quote: Quote | None, *, now: float) -> Reservation:
        with self._conn.transaction():
            self._conn.execute(
                f"SELECT limit_micro FROM {self._schema}.budget_head "
                "WHERE singleton FOR UPDATE"
            )
            try:
                reservation = super().reserve(quote, now=now)
            except (UnpricedCall, BudgetExceeded):
                raise
            try:
                self._conn.execute(
                    f"""
                    INSERT INTO {self._schema}.budget_entries
                        (kind, reservation_id, quote_id, amount, currency, at)
                    VALUES ('reserve', %s, %s, %s, %s, %s)
                    """,
                    (
                        reservation.reservation_id,
                        reservation.quote.quote_id,
                        reservation.amount,
                        reservation.quote.currency,
                        now,
                    ),
                )
            except BaseException:
                self._reservations.pop(reservation.reservation_id, None)
                raise
        return reservation

    def settle(self, reservation_id: str, actual: int) -> int:
        violated: QuoteViolated | None = None
        result = actual
        with self._conn.transaction():
            self._conn.execute(
                f"SELECT limit_micro FROM {self._schema}.budget_head "
                "WHERE singleton FOR UPDATE"
            )
            try:
                result = super().settle(reservation_id, actual)
            except QuoteViolated as exc:
                # 违约也要记账；事务正常提交后再把异常抛回去。
                violated = exc
            self._write_settle(reservation_id, actual)
        if violated is not None:
            raise violated
        return result

    def _write_settle(self, reservation_id: str, actual: int) -> None:
        self._conn.execute(
            f"""
            INSERT INTO {self._schema}.budget_entries
                (kind, reservation_id, amount, at)
            VALUES ('settle', %s, %s, %s)
            """,
            (reservation_id, actual, 0.0),
        )
        self._conn.execute(
            f"UPDATE {self._schema}.budget_head "
            "SET spent_micro = spent_micro + %s WHERE singleton",
            (actual,),
        )

    def release(self, reservation_id: str) -> None:
        with self._conn.transaction():
            self._conn.execute(
                f"SELECT limit_micro FROM {self._schema}.budget_head "
                "WHERE singleton FOR UPDATE"
            )
            super().release(reservation_id)
            self._conn.execute(
                f"""
                INSERT INTO {self._schema}.budget_entries
                    (kind, reservation_id, at)
                VALUES ('release', %s, %s)
                """,
                (reservation_id, 0.0),
            )


class PgSnapshotIndex:
    """快照索引镜像。**权威是 git commit 链；这张表可重建。**"""

    def __init__(self, connection: Any, *, schema: str = "reassay") -> None:
        self._conn = connection
        self._schema = schema

    def record(
        self,
        snapshot: StateSnapshot,
        *,
        commit_id: str,
        at: datetime,
    ) -> None:
        if not commit_id:
            raise ValueError("快照索引必须引用 commit。")
        with self._conn.transaction():
            existing = self._conn.execute(
                f"SELECT snapshot_id, commit_id FROM {self._schema}.snapshots "
                "WHERE ordinal = %s",
                (snapshot.ordinal,),
            ).fetchone()
            if existing is not None:
                if str(existing[0]) != snapshot.snapshot_id:
                    raise ValueError(
                        f"序号 {snapshot.ordinal} 已指向快照 {existing[0]}，"
                        f"不能改成 {snapshot.snapshot_id}。"
                    )
                if str(existing[1]) != commit_id:
                    raise ValueError(
                        f"快照 {snapshot.snapshot_id} 已指向 commit "
                        f"{existing[1]}，不能改成 {commit_id}。"
                    )
                return
            self._conn.execute(
                f"""
                INSERT INTO {self._schema}.snapshots
                    (ordinal, snapshot_id, parent, commit_id, at, payload)
                VALUES (%s, %s, %s, %s, %s, %s)
                """,
                (
                    snapshot.ordinal,
                    snapshot.snapshot_id,
                    snapshot.parent,
                    commit_id,
                    _coerce_utc(at),
                    _jsonb(snapshot.to_json()),
                ),
            )

    def load(self) -> tuple[StateSnapshot, ...]:
        rows = self._conn.execute(
            f"SELECT payload FROM {self._schema}.snapshots ORDER BY ordinal"
        ).fetchall()
        snapshots: list[StateSnapshot] = []
        for (payload,) in rows:
            if not isinstance(payload, Mapping):
                raise ValueError("snapshots.payload 必须是 JSON 对象。")
            snapshots.append(StateSnapshot.from_json(payload))
        self._conn.commit()
        return tuple(snapshots)

    def commit_for(self, snapshot_id: str) -> str | None:
        row = self._conn.execute(
            f"SELECT commit_id FROM {self._schema}.snapshots "
            "WHERE snapshot_id = %s",
            (snapshot_id,),
        ).fetchone()
        self._conn.commit()
        return None if row is None else str(row[0])

    def truncate(self) -> None:
        """只删索引，不删 git 对象。**重建入口。**"""
        self._conn.execute(f"TRUNCATE {self._schema}.snapshots")
        self._conn.commit()

    def rebuild_from_git(self, git: Any) -> tuple[StateSnapshot, ...]:
        """从 git commit 链重建整张索引表。**证明 PG 可以整体删除重建。**"""
        snapshots: tuple[StateSnapshot, ...] = git.rebuild_snapshots()
        with self._conn.transaction():
            self._conn.execute(f"TRUNCATE {self._schema}.snapshots")
            for snapshot in snapshots:
                commit_id = git.commit_for(snapshot.snapshot_id)
                if commit_id is None:
                    raise ValueError(
                        f"快照 {snapshot.snapshot_id} 没有 commit 索引。"
                    )
                at = git.commit_datetime(commit_id)
                self._conn.execute(
                    f"""
                    INSERT INTO {self._schema}.snapshots
                        (ordinal, snapshot_id, parent, commit_id, at, payload)
                    VALUES (%s, %s, %s, %s, %s, %s)
                    """,
                    (
                        snapshot.ordinal,
                        snapshot.snapshot_id,
                        snapshot.parent,
                        commit_id,
                        _coerce_utc(at),
                        _jsonb(snapshot.to_json()),
                    ),
                )
        return snapshots


def open_pg_kernel(
    *,
    paths: tuple[str, ...],
    state_dir: str,
    dsn: str,
    limit_micro: int | None = None,
    schema: str = "reassay",
    clock: Any | None = None,
    verifier: Any | None = None,
) -> tuple[Kernel, SnapshotLog, PgLedger]:
    """打开一个文件工作区 + PG 台账的内核。

    文件对象库/快照链仍是本地真相；PG 台账负责查询、租约与对账。
    没有传 `limit_micro` 时不启用预算台账。
    """
    ledger = PgLedger(dsn, schema=schema)
    ledger.initialize()
    store = LooseObjectStore(f"{state_dir}/objects")
    log = SnapshotLog(f"{state_dir}/snapshots.jsonl")
    workspace = log.restore(paths=paths, store=store)
    budget = ledger.budget(limit=limit_micro) if limit_micro is not None else None
    kernel = Kernel(
        workspace,
        budget=budget,
        clock=clock,
        verifier=verifier,
        facts=ledger.facts(),
        journal=ledger.actions(),
    )
    log.ensure(workspace.current)
    return kernel, log, ledger


def _add_month(moment: datetime) -> datetime:
    year = moment.year + (1 if moment.month == 12 else 0)
    month = 1 if moment.month == 12 else moment.month + 1
    day = min(moment.day, calendar.monthrange(year, month)[1])
    return moment.replace(year=year, month=month, day=day)
