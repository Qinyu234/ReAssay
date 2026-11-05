"""路由表：**有没有这条路由、它读什么、回什么。**

这一层没有 socket、没有鉴权、不会自己失败。它只做三件事：

```text
dispatch(method, target, body) → Response
  │ 1. 认路径（只有 /v1/* 是 API）
  │ 2. 认方法（GET 读、POST 写）
  │ 3. 调 Gateway / Kernel，把结果变成 JSON
  ▼
Response(status, body, content_type)
```

**语义结果永远 200**：`denied` / `failed` 是正常业务结果，body 里的 `status`
才是权威。只有格式错、鉴权失败、内部异常才用 4xx/5xx——否则前端会把
"被拒绝"当成传输错误，丢掉 `ConflictFeedback`。

传输细节（token、Host/Origin、慢客户端、静态文件）在 `server.py`；
命令行入口在 `serve.py`。
"""

from __future__ import annotations

from datetime import datetime as _datetime
import json
import threading
import time
from collections.abc import Callable, Mapping, Sequence
from dataclasses import dataclass
from pathlib import Path
from typing import Any, cast
from urllib.parse import parse_qs, unquote, urlsplit

from . import tools, variants
from .access import AccessToken, TokenError, TokenLedger, is_administrator
from .approvals import Approval, ApprovalError, ApprovalNotFound
from .backtest import (
    Backtest,
    Mode,
    NotReproducible,
    SwapPlan,
    fork_grants,
    open_fork,
    read_forks,
)
from .changes import ChangeSource
from .command import COMMAND_CONTRACT, CommandError
from .emitter import Emitter
from .fork import ForkError
from .git_history import GitError
from .grants import Denied, GrantError, InvalidGrant, UnknownCapability
from .interface import INSTRUCTION_CONTRACT, Gateway
from .persist import SnapshotLog
from .rows import GrantRow, result_to_json
from .repos import RepoError, RepoRegistry
from .session import (
    Handler,
    HandlerContext,
    HandlerResult,
    Result,
    SnapshotPersistFailed,
    UnknownCommand,
)
from .state import StateError, StateSnapshot
from .tasks import TaskError
from .tick import TickError

__all__ = ["ApiError", "Api", "Response"]

_MAX_BODY = 1024 * 1024
_JSON = "application/json; charset=utf-8"


class ApiError(Exception):
    """传输层错误。**语义拒绝不用它。**"""

    def __init__(self, status: int, code: str, message: str) -> None:
        super().__init__(message)
        self.status = status
        self.code = code
        self.message = message


@dataclass(frozen=True, slots=True)
class Response:
    status: int
    body: bytes
    content_type: str = _JSON
    headers: tuple[tuple[str, str], ...] = ()


def _json_response(payload: object, *, status: int = 200) -> Response:
    body = json.dumps(
        payload, ensure_ascii=False, separators=(",", ":")
    ).encode("utf-8")
    return Response(status=status, body=body)


def _int_param(
    query: Mapping[str, list[str]],
    name: str,
    *,
    default: int | None,
    low: int,
    high: int,
) -> int | None:
    """取一个可选整数查询参数。**越界就是 400，不悄悄夹到边界。**"""
    raw = (query.get(name) or [""])[0].strip()
    if not raw:
        return default
    try:
        value = int(raw)
    except ValueError as exc:
        raise ApiError(400, "invalid_request", f"{name} 必须是整数。") from exc
    if value < low or value > high:
        raise ApiError(
            400, "invalid_request", f"{name} 必须在 [{low}, {high}] 之间。"
        )
    return value


def _require_str(payload: Mapping[str, object], name: str) -> str:
    """取一个必填字符串。**空串等于没给。**"""
    value = payload.get(name)
    if not isinstance(value, str) or not value.strip():
        raise ApiError(400, "invalid_request", f"{name} 必须是非空字符串。")
    return value.strip()


def _grant_json(gateway: Gateway, grant_id: str) -> dict[str, object]:
    """按 id 取一行授权（已发/已撤都能取到）。"""
    for row in gateway.grants():
        if row.grant_id == grant_id:
            return row.to_json()
    raise ApiError(404, "not_found", f"没有 grant {grant_id!r}。")


def _error(status: int, code: str, message: str) -> Response:
    return _json_response(
        {"error": {"code": code, "message": message}}, status=status
    )


class Api:
    """路由与序列化。**没有 socket，也没有鉴权**（那些在 Handler）。"""

    def __init__(
        self,
        gateway: Gateway,
        *,
        state_dir: Path,
        source: ChangeSource | None = None,
        tokens: TokenLedger | None = None,
        clock: Callable[[], float] | None = None,
        repos: "RepoRegistry | None" = None,
    ) -> None:
        self._gateway = gateway
        self._state_dir = state_dir
        # **令牌台账**：`server.py` 拿它把请求换成 subject。这里只用它做
        # 发/撤/列——`Api` 自己不认识明文，也不该认识。
        self._token_ledger = tokens
        self._clock = clock if clock is not None else time.time
        self._write_lock = threading.Lock()
        # **外部事件到达的地方**（`changes.py`）。
        #
        # 一次成功的 `POST /v1/commands` 就是一次外部事件：**它到达了、被处理了**，
        # 所以这里报一次变化给 engine。不报的话 `ticks.jsonl` 里永远是空的——
        # 工作台读写都成，但没有一拍被记下来，`U-2 任意回退` 就无从谈起。
        #
        # 只在**拿回结果之后**报：语法错、找不到前缀、被拒绝都不算"处理完了一次"。
        # 拒绝本身有 `executions` 记录，不走这里。
        self._source = source
        # **仓库**（2026-11-04 人类："选择时间段，和仓库……我 fork 回测的会有点多"）：
        # 一个服务看着多个状态目录，由一个指针决定"现在在哪个仓库"。
        # 给 `None` 就是单仓库（既有行为，测试与 CLI 都用这种）。
        self._repos = repos

    # ------------------------------------------------------------- 仓库

    def _repos_json(self) -> Response:
        if self._repos is None:
            return _json_response(
                {
                    "current": str(self._state_dir.resolve()),
                    "repos": [
                        {
                            "name": Path(self._state_dir).resolve().name,
                            "path": str(self._state_dir.resolve()),
                            "paths": [],
                            "current": True,
                            "exists": True,
                        }
                    ],
                }
            )
        return _json_response(
            {
                "current": str(self._repos.current),
                "repos": [entry.to_json() for entry in self._repos.entries()],
            }
        )

    def _repo_add(self, body: bytes) -> Response:
        """登记一个仓库。**只登记，不切换。**"""
        if self._repos is None:
            raise ApiError(400, "invalid_request", "这个服务没有接仓库列表。")
        payload = _parse_object(body)
        name = _require_str(payload, "name")
        path = _require_str(payload, "path")
        raw_paths = payload.get("paths")
        paths: tuple[str, ...] = ()
        if isinstance(raw_paths, list) and raw_paths:
            paths = tuple(str(item) for item in raw_paths)
        try:
            entry = self._repos.add(name, path, paths=paths)
        except RepoError as exc:
            raise ApiError(400, "invalid_repo", str(exc)) from exc
        return _json_response(entry.to_json())

    def _repo_select(self, body: bytes) -> Response:
        """切换当前仓库。**打开失败就退回原仓库。**

        顺序有意为之：先**打开**新仓库（可能失败：坏文件、路径不在允许范围），
        打开成功才换指针。反过来会在失败时留下"指针已换、网关还是旧的"
        这种半截状态——那比不切换更坏。
        """
        if self._repos is None:
            raise ApiError(400, "invalid_request", "这个服务没有接仓库列表。")
        payload = _parse_object(body)
        name = _require_str(payload, "name")
        with self._write_lock:
            try:
                path, paths = self._repos.resolve(name)
            except RepoError as exc:
                raise ApiError(404, "unknown_repo", str(exc)) from exc
            if path == self._repos.current:
                return _json_response(
                    {"current": str(path), "changed": False}
                )
            try:
                gateway = Gateway.open(
                    state_dir=path, paths=paths, clock=self._clock
                )
            except Exception as exc:  # noqa: BLE001 — 打不开就报，指针不动
                raise ApiError(
                    409, "repo_open_failed", f"{path} 打不开：{exc}"
                ) from exc
            entry = self._repos.select(name)
            self._gateway = gateway
            self._state_dir = path
        return _json_response(
            {"current": str(path), "changed": True, "repo": entry.to_json()}
        )

    def dispatch(
        self,
        method: str,
        target: str,
        body: bytes,
        *,
        subject: str,
    ) -> Response:
        """路由。**`subject` 由传输层从 token 解析出来，不读请求体。**

        这是这一轮的关键改动：之前 `user_id` 在 body 里，谁都能写成
        `human:web` 拿到人类的授权。现在 subject 是 `server.py` 从令牌查出来的，
        `Api` 只接受它——body 里的 `user_id` 若与它不符，直接 403。
        """
        parsed = urlsplit(target)
        segments = [unquote(part) for part in parsed.path.strip("/").split("/")]
        if not segments or segments[0] != "v1":
            raise ApiError(404, "not_found", "只有 /v1/* 是 API。")

        try:
            if method == "GET" and segments[1:] == ["health"]:
                return self._health()
            if method == "GET" and segments[1:] == ["tools"]:
                return self._tools()
            if method == "GET" and segments[1:] == ["view"]:
                return self._view(parse_qs(parsed.query))
            # ---- 仓库（2026-11-04）：选仓库 ----
            if method == "GET" and segments[1:] == ["repos"]:
                return self._repos_json()
            if method == "POST" and segments[1:] == ["repos"]:
                return self._repo_add(body)
            if method == "POST" and segments[1:] == ["repos", "select"]:
                return self._repo_select(body)
            # ---- 授权管理（2026-11-03）----
            if method == "GET" and segments[1:] == ["me"]:
                return self._me(subject)
            if method == "GET" and segments[1:] == ["grants"]:
                return self._grants()
            if method == "POST" and segments[1:] == ["grants"]:
                return self._grant_issue(body, subject)
            if (
                method == "POST"
                and len(segments) == 4
                and segments[1] == "grants"
                and segments[3] == "revoke"
            ):
                return self._grant_revoke(segments[2], subject)
            if method == "GET" and segments[1:] == ["tokens"]:
                return self._tokens_list(subject)
            if method == "POST" and segments[1:] == ["tokens"]:
                return self._token_issue(body, subject)
            if method == "GET" and segments[1:] == ["search"]:
                return self._search(parse_qs(parsed.query))
            if method == "POST" and segments[1:] == ["search", "rebuild"]:
                return self._search_rebuild()
            if method == "GET" and segments[1:] == ["approvals"]:
                return self._approvals_list(subject, parse_qs(parsed.query))
            if (
                method == "POST"
                and len(segments) == 4
                and segments[1] == "approvals"
                and segments[3] == "decide"
            ):
                return self._approval_decide(segments[2], body, subject)
            if (
                method == "POST"
                and len(segments) == 4
                and segments[1] == "approvals"
                and segments[3] == "resume"
            ):
                return self._approval_resume(segments[2], subject)
            if (
                method == "POST"
                and len(segments) == 4
                and segments[1] == "tokens"
                and segments[3] == "revoke"
            ):
                return self._token_revoke(segments[2], subject)
            if method == "GET" and len(segments) == 3 and segments[1] == "tasks":
                return self._task(segments[2])
            if (
                method == "GET"
                and len(segments) == 3
                and segments[1] == "executions"
            ):
                return self._execution(segments[2])
            # **按时间定位**（06 §10）：给时刻要快照 / 给时间窗要一组快照。
            # 放在 `/v1/snapshots/<id>/files/…` 前面——`at` 不是快照 id，
            # 但两条路由的段数不同（3 vs ≥5），不会互相遮住。
            if method == "GET" and segments[1:] == ["snapshots", "at"]:
                return self._at(parse_qs(parsed.query))
            if method == "GET" and segments[1:] == ["snapshots"]:
                return self._between(parse_qs(parsed.query))
            if method == "POST" and segments[1:] == ["commands"]:
                # 唯一一条写入入口：`{command}` 进，结果出；subject 来自 token。
                return self._submit(body, subject)
            # **回滚**（2026-11-03）：计划只读，执行 = 逆序重放 reverse 表。
            if method == "GET" and segments[1:] == ["rollback", "plan"]:
                return self._rollback_plan(parse_qs(parsed.query))
            if method == "POST" and segments[1:] == ["rollback"]:
                return self._rollback(body, subject)
            if method == "POST" and segments[1:] == ["ticks", "liftoff"]:
                return self._liftoff(body)
            if method == "POST" and segments[1:] == ["ticks", "land"]:
                return self._land(body)
            if method == "POST" and segments[1:] == ["tasks"]:
                return self._create_task(body)
            if method == "POST" and segments[1:] == ["checkpoints"]:
                return self._checkpoint(body)
            if (
                method == "POST"
                and len(segments) == 4
                and segments[1] == "snapshots"
                and segments[3] == "exports"
            ):
                return self._export(segments[2], body)
            # **回滚 = 从这里 fork 一条新线**（2026-11-05）。与 `exports` 同一形状，
            # 但它是能继续执行的那一种：旧历史不动，新线是 append-only 的新枝。
            if (
                method == "POST"
                and len(segments) == 4
                and segments[1] == "snapshots"
                and segments[3] == "forks"
            ):
                return self._fork(segments[2], body)
            # ---- 回测（2026-11-04）：闭环唯一的产品入口 ----
            if method == "GET" and segments[1:] == ["backtests"]:
                return self._backtests()
            if method == "POST" and segments[1:] == ["backtests"]:
                return self._backtest(body, subject)
            # ---- 实验（2026-11-05）：一键跑完 数据集×起点×变量 ----
            if method == "GET" and segments[1:] == ["experiments", "variants"]:
                return self._variants()
            if method == "POST" and segments[1:] == ["experiments"]:
                return self._experiment(body, subject)
            if (
                method == "GET"
                and len(segments) >= 5
                and segments[1] == "snapshots"
                and segments[3] == "files"
            ):
                return self._read(segments[2], "/".join(segments[4:]))
        except ApiError:
            raise
        except SnapshotPersistFailed as exc:
            return _error(503, "snapshot_persist_failed", str(exc))
        except (KeyError, TypeError, ValueError) as exc:
            return _error(400, "invalid_request", str(exc))

        raise ApiError(404, "not_found", f"没有这条路由：{method} {parsed.path}")

    # ------------------------------------------------------------- 路由

    def _health(self) -> Response:
        return _json_response(
            {
                "contract": INSTRUCTION_CONTRACT,
                "command_contract": COMMAND_CONTRACT,
                "state_dir": str(self._state_dir),
                "paths": list(self._gateway.kernel.workspace.paths),
                "current": self._gateway.kernel.snapshot.snapshot_id,
                # **拍序**：监听器的指针（单调序号）。"已处理到第几条"是**消费者
                # 自己的状态**，内核不维护——Cordis 的事件服务里也没有这一项。
                "beat_seq": self._gateway.beat_seq(),
            }
        )

    def _tools(self) -> Response:
        """**注册表本身**：有哪些前缀、各要什么权限、改不改世界。

        这张表是代码里的常量（`tools.IMPLEMENTED`），**运行时不能增删**；
        这个端点只是把它读出来，不提供任何写入。`06-interface.md` §1 的
        "设计稿"行不会出现在这里——表只收录跑得起来的。
        """
        return _json_response(
            {
                "contract": tools.CONTRACT,
                "count": len(tools.DEFAULT),
                "tools": tools.DEFAULT.to_json(),
            }
        )

    def _view(self, query: Mapping[str, list[str]]) -> Response:
        raw = query.get("facts", ["50"])[0]
        try:
            limit = int(raw)
        except ValueError as exc:
            raise ApiError(400, "invalid_query", "facts 必须是整数。") from exc
        if limit < 0 or limit > 500:
            raise ApiError(400, "invalid_query", "facts 必须在 0..500。")
        return _json_response(self._gateway.view(fact_limit=limit).to_json())

    def _submit(self, body: bytes, subject: str) -> Response:
        """**唯一一条写入入口**：`{command}` 进，一条结果出。

        `subject` 来自令牌（`server.py` 解析），**不来自请求体**。body 里若仍带
        `user_id`，必须与它一致——不一致是冒充，直接 403，而不是"以令牌为准悄悄
        忽略"。宁可拒绝，也不让"我写了 human:web"看起来像是有效果。
        """
        payload = _parse_object(body)
        claimed = payload.get("user_id")
        if claimed is not None:
            if not isinstance(claimed, str) or not claimed.strip():
                raise ApiError(400, "invalid_request", "user_id 必须是非空字符串。")
            if claimed != subject:
                raise ApiError(
                    403,
                    "subject_mismatch",
                    f"令牌属于 {subject!r}，请求体声称 {claimed!r}。",
                )
        user_id = subject
        text = payload.get("command")
        if not isinstance(text, str) or not text.strip():
            raise ApiError(400, "invalid_request", "command 必须是非空字符串。")
        task_id = payload.get("task_id")
        if task_id is not None and not isinstance(task_id, str):
            raise ApiError(400, "invalid_request", "task_id 必须是字符串或 null。")
        with self._write_lock:
            try:
                result = self._gateway.accept(
                    text, user_id=user_id, task_id=task_id
                )
            except CommandError as exc:
                raise ApiError(400, "invalid_command", str(exc)) from exc
            except UnknownCommand as exc:
                raise ApiError(
                    400,
                    "unknown_command",
                    f"指令 {exc.args[0]!r} 不在注册表里。",
                ) from exc
            except ValueError as exc:
                raise ApiError(400, "invalid_command", str(exc)) from exc
        # **处理完了才算一次到达**：上面任何一条异常都表示这条指令没有成为事件。
        self._report(user_id, result)
        return _json_response(result_to_json(result))

    def _rollback_plan(self, query: Mapping[str, list[str]]) -> Response:
        """`GET /v1/rollback/plan?up_to=<action_id>`：**只读**的回滚计划。

        逆序排列、每条都是能直接提交的指令文本；`up_to` 是"撤到这一条（含）为止"。
        """
        up_to = (query.get("up_to") or [""])[0].strip() or None
        try:
            plan = self._gateway.rollback_plan(up_to=up_to)
        except KeyError as exc:
            raise ApiError(
                404, "not_found", f"两张表里没有动作 {exc.args[0]!r}。"
            ) from exc
        return _json_response(
            {
                "requested": up_to,
                "count": len(plan),
                "steps": [
                    {"action_id": step.action_id, "command": step.command}
                    for step in plan
                ],
            }
        )

    def _rollback(self, body: bytes, subject: str) -> Response:
        """`POST /v1/rollback`：`{up_to?, dry_run?}` → 回滚报告。

        **每条逆指令走 `accept()`**（同一个入口），所以授权照判：没授权就是
        `denied`，回滚停在那一步，剩下的标 `skipped`。回滚以**发起者**的身份跑，
        没有第二个身份可用（之前那个 `human:rollback` 默认值已删——它等于
        一个谁都能冒充的特权主体）。
        """
        payload = _parse_object(body) if body.strip() else {}
        user_id = subject
        up_to = payload.get("up_to")
        if up_to is not None and not isinstance(up_to, str):
            raise ApiError(400, "invalid_request", "up_to 必须是字符串或 null。")
        dry_run = payload.get("dry_run", False)
        if not isinstance(dry_run, bool):
            raise ApiError(400, "invalid_request", "dry_run 必须是布尔值。")
        with self._write_lock:
            try:
                report = self._gateway.rollback(
                    up_to=up_to, dry_run=dry_run, user_id=user_id
                )
            except KeyError as exc:
                raise ApiError(
                    404, "not_found", f"两张表里没有动作 {exc.args[0]!r}。"
                ) from exc
        # 回滚本身也是外部事件：一拍被处理完了。
        if not dry_run and report.executed and self._source is not None:
            source = "model" if user_id.startswith("model:") else "human"
            self._source.raise_(trigger=f"{source}:ok")
        return _json_response(report.to_json())

    # ------------------------------------------------------------- 授权

    def _me(self, subject: str) -> Response:
        """**我是谁**：前端据此决定显不显示"发授权"这块。

        只回 subject 与一个布尔，**不回令牌本身**——前端手里已经有明文了
        （它就在 `server.json` 里），服务端没有必要再吐一次。
        """
        return _json_response(
            {
                "subject": subject,
                "administrator": is_administrator(subject),
            }
        )

    def _require_admin(self, subject: str, *, action: str = "发或撤授权") -> None:
        """需要人类身份的动作。**模型不能给自己扩权，也不能替人做决定。**"""
        if not is_administrator(subject):
            raise ApiError(
                403,
                "not_an_administrator",
                f"{subject!r} 不能{action}；只有 human: 主体可以。",
            )

    def _grants(self) -> Response:
        """`GET /v1/grants`：**全部授权 + 现在还作不作数**。"""
        rows = self._gateway.grants()
        return _json_response(
            {"count": len(rows), "grants": [row.to_json() for row in rows]}
        )

    def _grant_issue(self, body: bytes, subject: str) -> Response:
        """`POST /v1/grants`：`{subject, capability, paths, hours?, max_cost?}`。

        只有人类可以发；发的对象可以是 `model:`（授权给模型）或 `human:`。
        `paths` 是**授权范围**，与能力的静态范围取交集——两者都过才放行。
        """
        self._require_admin(subject)
        payload = _parse_object(body)
        grantee = _require_str(payload, "subject")
        capability = _require_str(payload, "capability")
        paths = payload.get("paths")
        if (
            not isinstance(paths, list)
            or not paths
            or not all(isinstance(item, str) and item.strip() for item in paths)
        ):
            raise ApiError(400, "invalid_request", "paths 必须是非空字符串数组。")
        hours = payload.get("hours", 24.0)
        if not isinstance(hours, (int, float)) or isinstance(hours, bool) or hours <= 0:
            raise ApiError(400, "invalid_request", "hours 必须是正数。")
        max_cost = payload.get("max_cost", 0)
        if not isinstance(max_cost, int) or isinstance(max_cost, bool) or max_cost < 0:
            raise ApiError(400, "invalid_request", "max_cost 必须是非负整数。")
        snapshot = payload.get("snapshot")
        if snapshot is not None and not isinstance(snapshot, str):
            raise ApiError(400, "invalid_request", "snapshot 必须是字符串或 null。")
        with self._write_lock:
            try:
                grant = self._gateway.issue_grant(
                    subject=grantee,
                    capability=capability,
                    paths=tuple(str(item) for item in paths),
                    issued_by=subject,
                    expires_in=float(hours) * 3600.0,
                    max_cost=max_cost,
                    snapshot=snapshot,
                )
            except UnknownCapability as exc:
                raise ApiError(404, "unknown_capability", str(exc)) from exc
            except (InvalidGrant, GrantError, ValueError) as exc:
                raise ApiError(400, "invalid_grant", str(exc)) from exc
        return _json_response(_grant_json(self._gateway, grant.grant_id), status=201)

    def _grant_revoke(self, grant_id: str, subject: str) -> Response:
        """`POST /v1/grants/<id>/revoke`：**撤销，不删除。**"""
        self._require_admin(subject)
        with self._write_lock:
            try:
                self._gateway.revoke_grant(grant_id, by=subject)
            except InvalidGrant as exc:
                raise ApiError(404, "not_found", str(exc)) from exc
        return _json_response(_grant_json(self._gateway, grant_id))

    def _tokens(self) -> TokenLedger:
        if self._token_ledger is None:
            raise ApiError(
                503, "tokens_unavailable", "这个服务没有接令牌台账。"
            )
        return self._token_ledger

    def _tokens_list(self, subject: str) -> Response:
        """`GET /v1/tokens`：**只有行，没有明文，也没有摘要**。"""
        self._require_admin(subject)
        ledger = self._tokens()
        rows = ledger.rows()
        return _json_response(
            {
                "count": len(rows),
                "tokens": [row.to_public_json() for row in rows],
            }
        )

    def _token_issue(self, body: bytes, subject: str) -> Response:
        """`POST /v1/tokens`：`{name, subject, hours?}` → 行 + **明文（只有这一次）**。"""
        self._require_admin(subject)
        payload = _parse_object(body)
        name = _require_str(payload, "name")
        grantee = payload.get("subject", subject)
        if not isinstance(grantee, str) or not grantee.strip():
            raise ApiError(400, "invalid_request", "subject 必须是非空字符串。")
        hours = payload.get("hours", 2160.0)
        if not isinstance(hours, (int, float)) or isinstance(hours, bool) or hours <= 0:
            raise ApiError(400, "invalid_request", "hours 必须是正数。")
        ledger = self._tokens()
        with self._write_lock:
            try:
                token, secret = ledger.issue(
                    name=name,
                    subject=grantee,
                    issued_by=subject,
                    now=self._clock(),
                    expires_at=self._clock() + float(hours) * 3600.0,
                )
            except TokenError as exc:
                raise ApiError(400, "invalid_token", str(exc)) from exc
        return _json_response(
            {"token": token.to_public_json(), "secret": secret}, status=201
        )

    def _token_revoke(self, token_id: str, subject: str) -> Response:
        """`POST /v1/tokens/<id>/revoke`：**撤销即失效，行保留。**"""
        self._require_admin(subject)
        ledger = self._tokens()
        with self._write_lock:
            try:
                token = ledger.revoke(token_id, at=self._clock(), by=subject)
            except TokenError as exc:
                raise ApiError(404, "not_found", str(exc)) from exc
        return _json_response(token.to_public_json())

    # ------------------------------------------------------------- 检索

    def _search(self, query: Mapping[str, list[str]]) -> Response:
        """`GET /v1/search?q=&limit=&tick_from=&tick_to=`（U-3）。

        查的是**所有曾经存在过的内容**（内容寻址的 blob），不是当前打开的文件；
        每条命中带"哪一拍、哪个路径"，坐标可直接拿去 `/v1/snapshots/at` 或 fork。
        """
        text = (query.get("q") or [""])[0].strip()
        if not text:
            raise ApiError(400, "invalid_request", "q 不能为空。")
        limit = _int_param(query, "limit", default=20, low=1, high=50) or 20
        tick_from = _int_param(query, "tick_from", default=None, low=0, high=10**12)
        tick_to = _int_param(query, "tick_to", default=None, low=0, high=10**12)
        try:
            hits = self._gateway.search(
                text,
                limit=limit,
                tick_from=tick_from,
                tick_to=tick_to,
            )
        except ValueError as exc:
            raise ApiError(503, "search_unavailable", str(exc)) from exc
        return _json_response(
            {
                "query": text,
                "count": len(hits),
                "hits": [hit.to_json() for hit in hits],
            }
        )

    def _search_rebuild(self) -> Response:
        """`POST /v1/search/rebuild`：**重建派生索引**（删了缓存之后用它）。

        只碰索引，不碰历史；所以任何已认证主体都能跑——它不会改变"允许什么"。
        """
        with self._write_lock:
            try:
                written = self._gateway.rebuild_index()
            except ValueError as exc:
                raise ApiError(503, "search_unavailable", str(exc)) from exc
        return _json_response({"occurrences": written})

    # ------------------------------------------------------------- 审批

    def _approvals(self) -> tuple[Approval, ...]:
        rows = self._gateway.approvals
        if rows is None:
            raise ApiError(
                503, "approvals_unavailable", "这个服务没有接审批队列。"
            )
        return rows

    def _approvals_list(
        self, subject: str, query: Mapping[str, list[str]]
    ) -> Response:
        """`GET /v1/approvals?state=pending|open|all`。

        **模型只看得到自己的单**；人看全部。过滤按投影状态算（过期在这里才显形），
        所以调用方不会看到一堆"永远 pending"。
        """
        wanted = (query.get("state") or ["open"])[0].strip() or "open"
        now = self._clock()
        rows = []
        for row in self._approvals():
            if not is_administrator(subject) and row.subject != subject:
                continue
            state = row.state_at(now).value
            if wanted == "all":
                pass
            elif wanted == "open":
                if state not in ("pending", "approved"):
                    continue
            elif state != wanted:
                continue
            rows.append(row.to_json(now=now))
        return _json_response({"count": len(rows), "state": wanted, "approvals": rows})

    def _approval_decide(
        self, approval_id: str, body: bytes, subject: str
    ) -> Response:
        """`POST /v1/approvals/<id>/decide`：**只有人能批，且不能批自己的。**"""
        self._require_admin(subject, action="处理审批")
        payload = _parse_object(body)
        decision = _require_str(payload, "decision")
        comment = payload.get("comment", "")
        if not isinstance(comment, str):
            raise ApiError(400, "invalid_request", "comment 必须是字符串。")
        with self._write_lock:
            try:
                approval = self._gateway.decide_approval(
                    approval_id, decision=decision, by=subject, comment=comment
                )
            except ApprovalNotFound as exc:
                raise ApiError(404, "not_found", str(exc)) from exc
            except ApprovalError as exc:
                raise ApiError(400, "invalid_approval", str(exc)) from exc
        return _json_response(approval.to_json(now=self._clock()))

    def _approval_resume(self, approval_id: str, subject: str) -> Response:
        """`POST /v1/approvals/<id>/resume`：**把批过的那条指令原样再交一次**。

        申请人和人都可以触发（指令已经是批准过的那一条，不会因为谁按了按钮而变）。
        """
        approval = self._gateway.approval(approval_id)
        if not is_administrator(subject) and approval.subject != subject:
            raise ApiError(
                403,
                "not_the_applicant",
                f"审批属于 {approval.subject!r}，{subject!r} 不能替它执行。",
            )
        with self._write_lock:
            try:
                result = self._gateway.resume_approval(approval_id)
            except ApprovalNotFound as exc:
                raise ApiError(404, "not_found", str(exc)) from exc
            except ApprovalError as exc:
                raise ApiError(400, "invalid_approval", str(exc)) from exc
        self._report(approval.subject, result)
        return _json_response(result_to_json(result))

    def _report(self, user_id: str, result: Result) -> None:
        """告诉变化源"有外部事件，处理完了"。**失败不影响响应。**

        `trigger` 只做归因（`pulse.Pulse` 不拿它判定）：人来的记 `human:ok`，
        模型来的记 `model:ok`。**判定仍走同一条路径（X-7），这里只是记账。**
        """
        if self._source is None:
            return
        source = "model" if user_id.startswith("model:") else "human"
        self._source.raise_(trigger=f"{source}:{result.status.value}")

    def _liftoff(self, body: bytes) -> Response:
        """**起跳**：拍号 +1（第一个 +1），把当前快照定成这一拍的基线。

        `{"trigger": "docs/a.md:write→open"}` 可选：记**是什么外部变更开了这一拍**
        （监听器检测到写锁→开锁时填）。它是归因，不参与判定——不填就是手动起跳。
        """
        payload = _parse_object(body) if body.strip() else {}
        trigger = payload.get("trigger")
        if trigger is not None and not isinstance(trigger, str):
            raise ApiError(400, "invalid_request", "trigger 必须是字符串或 null。")
        with self._write_lock:
            try:
                tick = self._gateway.liftoff(trigger=trigger)
            except TickError as exc:
                raise ApiError(409, "tick_open", str(exc)) from exc
        return _json_response(tick.to_json())

    def _land(self, body: bytes) -> Response:
        """**落地**：收这一拍的结果，`read_seq` 从这里才前进。"""
        payload = _parse_object(body) if body.strip() else {}
        read_seq = payload.get("read_seq")
        if read_seq is not None and not isinstance(read_seq, int):
            raise ApiError(400, "invalid_request", "read_seq 必须是整数或 null。")
        with self._write_lock:
            try:
                tick = self._gateway.land(read_seq=read_seq)
            except TickError as exc:
                raise ApiError(409, "no_open_tick", str(exc)) from exc
        return _json_response(tick.to_json())

    def _create_task(self, body: bytes) -> Response:
        payload = _parse_object(body)
        name = payload.get("name")
        if not isinstance(name, str):
            raise ApiError(400, "invalid_request", "name 必须是字符串。")
        with self._write_lock:
            task = self._gateway.create_task(name)
        return _json_response(task.to_json())

    def _checkpoint(self, body: bytes) -> Response:
        payload = _parse_object(body) if body.strip() else {}
        message = payload.get("message", "checkpoint")
        if not isinstance(message, str):
            raise ApiError(400, "invalid_request", "message 必须是字符串。")
        with self._write_lock:
            commit = self._gateway.checkpoint(message=message)
        return _json_response({"commit": commit})

    def _task(self, task_id: str) -> Response:
        try:
            task, executions = self._gateway.task_detail(task_id)
        except TaskError as exc:
            raise ApiError(404, "not_found", str(exc)) from exc
        return _json_response(
            {
                "task": task.to_json(),
                "executions": [row.to_json() for row in executions],
            }
        )

    def _execution(self, execution_id: str) -> Response:
        try:
            execution = self._gateway.execution(execution_id)
        except TaskError as exc:
            raise ApiError(404, "not_found", str(exc)) from exc
        return _json_response({"execution": execution.to_json()})

    def _export(self, snapshot_id: str, body: bytes) -> Response:
        """`POST /v1/snapshots/{id}/exports`：**把历史快照铺成文件**。

        ## 为什么叫 exports 不叫 forks

        两个东西曾经共用一个词，而它们不是一件事：

        | | 做什么 | 能不能继续跑 |
        |---|---|---|
        | **export**（这里） | git worktree 把快照的文件铺到 `forks/<name>` | **不能**——它只是一份文件副本 |
        | **fork**（`/v1/backtests`） | manifest fork：自己的链、自己的拍、能重跑 | 能 |

        用户 2026-11-04 定的名字：**"现有那个其实是'导出'"**。
        改名之后，`fork` 这个词只有一个意思（H7 的那个）。
        """
        payload = _parse_object(body) if body.strip() else {}
        name = payload.get("name")
        if name is not None and not isinstance(name, str):
            raise ApiError(400, "invalid_request", "name 必须是字符串。")
        with self._write_lock:
            try:
                row = self._gateway.export(snapshot_id, name)
            except StateError as exc:
                raise ApiError(404, "not_found", str(exc)) from exc
            except GitError as exc:
                raise ApiError(409, "export_failed", str(exc)) from exc
        return _json_response(row.to_json())

    def _fork(self, snapshot_id: str, body: bytes) -> Response:
        """`POST /v1/snapshots/{id}/forks`：**从这一拍 fork 一条能继续跑的新线**。

        ## 这在意的是"回滚"，不是"改写历史"

        产品底线是 event-sourced append-only（[00-product](../../docs/00-product.md)
        §4 第 3 条）。所以"回到某一拍"**不是**把父线的链改成旧内容——那是原地
        改写历史，会让所有基于旧快照的结论失效。这里的做法是：

        ```text
        父线  …… → 拍 k → 拍 k+1 → 拍 k+2        （一个字节都不动）
                     └→ forks/<name>/  新线从拍 k 继续往下走
        ```

        判据只有一条：**请求只带一个名字**。它不收指令、不收内容、不收
        `mode`——一旦能收，这条路由就会变成第二个写入入口；写入仍然只有
        `POST /v1/commands`（以及它授权的回滚）那一条。

        ## 与 `POST .../exports` 不一样

        | | exports | forks（这里） |
        |---|---|---|
        | 结果 | 一份文件副本 | manifest fork：自己的链、自己的拍 |
        | 能不能继续跑 | 不能 | **能**（`backtest.open_fork` 打开它） |
        | 父线 | 不变 | 不变 |

        ## 失败怎么报

        它**永远不返回 200 带一个空结果**：名字不合法是 400 `invalid_fork_name`，
        种子快照不在链上是 404 `not_found`，父线对象库不完整是 409 `fork_open_failed`
        （只有这一种是父线自己的状态坏了，不是调用方的输入错）。前端据此说清楚
        "树没建出来"，而不是显示一个空白。
        """
        payload = _parse_object(body) if body.strip() else {}
        name = payload.get("name")
        if name is not None and not isinstance(name, str):
            raise ApiError(400, "invalid_request", "name 必须是字符串。")
        try:
            tree = self._gateway.open_fork_node(
                snapshot_id,
                None if name is None or name.strip() == "" else name,
            )
        except ForkError as exc:
            raise ApiError(400, "invalid_fork_name", str(exc)) from exc
        except StateError as exc:
            raise ApiError(404, "not_found", str(exc)) from exc
        return _json_response(
            {
                "fork": tree.manifest.fork_id,
                "path": str(tree.root),
                "manifest": str(tree.manifest_path),
                "base_snapshot": tree.manifest.base_snapshot,
                "base_ordinal": tree.manifest.base_ordinal,
                "created_at": tree.manifest.created_at,
                "paths": list(tree.manifest.paths),
                **self._fork_head(tree.root),
            },
            status=201,
        )

    def _fork_head(self, root: Path) -> dict[str, object]:
        """新线的**链头**。没写过东西时就是分叉点本身——那时如实报 `snapshot`。

        ## 为什么不直接叫 `SnapshotLog.load`

        `load` 校验"父快照逐条相接"，而 fork 链的第一行**没有父**（它从
        分叉点继续，0..k-1 由 manifest 引用——`fork.restore_fork_workspace`
        也是这么读的）。所以这里按**同一口径**自己读：第一行是锚点，之后逐条相接。
        校验失败就是 409：那一刻树已经在磁盘上，但它读不出来，必须说出来。
        """
        path = root / "snapshots.jsonl"
        if not path.exists():
            raise ApiError(409, "fork_open_failed", f"{root} 里没有快照。")
        previous: str | None = None
        head: StateSnapshot | None = None
        for lineno, raw in enumerate(
            path.read_text(encoding="utf-8").splitlines(), start=1
        ):
            if not raw.strip():
                continue
            try:
                snapshot = StateSnapshot.from_json(json.loads(raw))
            except (json.JSONDecodeError, KeyError, TypeError, ValueError) as exc:
                raise ApiError(
                    409, "fork_open_failed", f"{path}:{lineno} 读不出来：{exc}"
                ) from exc
            if previous is not None and snapshot.parent != previous:
                raise ApiError(
                    409,
                    "fork_open_failed",
                    f"{path}:{lineno} 的父快照不是上一行 {previous}。",
                )
            previous = snapshot.snapshot_id
            head = snapshot
        if head is None:
            raise ApiError(409, "fork_open_failed", f"{root} 里没有快照。")
        return {
            "snapshot": head.snapshot_id,
            "ordinal": head.ordinal,
        }

    def _backtests(self) -> Response:
        """`GET /v1/backtests`：这个仓库已经开过哪些回测。**只读。**"""
        forks = read_forks(self._gateway.state_dir)
        return _json_response(
            {
                "count": len(forks),
                "backtests": [
                    {
                        "fork": tree.manifest.fork_id,
                        "base_snapshot": tree.manifest.base_snapshot,
                        "base_ordinal": tree.manifest.base_ordinal,
                        "created_at": tree.manifest.created_at,
                    }
                    for tree in forks
                ],
            }
        )

    def _backtest(self, body: bytes, subject: str) -> Response:
        """`POST /v1/backtests`：**跑一次回测**——快照 → fork → 换工具 → 重跑 → diff → 归因。

        ## 请求

        ```json
        {
          "snapshot": "<分叉点快照 id>",
          "mode": "explore",            // 缺省 explore；replay 时不许换工具
          "commands": ["read docs/a.md"],  // 这一拍要重跑的动作（指令文本）
          "ticks": 1,                    // 跑几拍；每拍内执行 commands
          "swap": {                      // 可选：换掉一个能力的实现
            "capability": "read",
            "replaces": ["cat"]          // 旧前缀，改写首词
          }
        }
        ```

        ## 为什么只收"指令文本"与"换哪个能力"，不收可执行代码

        换工具 = 换**同名能力的下一个版本**，而"新实现"从 HTTP 传过来就是
        远程代码执行。这一版只支持 `replaces`（前缀改写）与 `passthrough`
        （原实现 + 标记），足够回答"换个工具会不会不一样"，
        并且**不给网络入口一个执行任意函数的通道**。

        真正的自定义实现走 Python（`Backtest.swap_tool`），那是开发者本机的事。
        """
        payload = _parse_object(body)
        snapshot = _require_str(payload, "snapshot")
        mode_text = str(payload.get("mode", "explore")).strip().lower()
        try:
            mode = Mode(mode_text)
        except ValueError as exc:
            raise ApiError(
                400, "invalid_request", f"mode 只能是 replay / explore，收到 {mode_text!r}。"
            ) from exc

        raw_commands = payload.get("commands", [])
        if not isinstance(raw_commands, list):
            raise ApiError(400, "invalid_request", "commands 必须是数组。")
        commands = [str(item) for item in raw_commands]
        ticks = payload.get("ticks", 1)
        if not isinstance(ticks, int) or ticks < 1:
            raise ApiError(400, "invalid_request", "ticks 必须是正整数。")

        swap = payload.get("swap")
        if swap is not None and not isinstance(swap, dict):
            raise ApiError(400, "invalid_request", "swap 必须是对象或省略。")

        with self._write_lock:
            try:
                forked = open_fork(
                    parent=self._gateway,
                    snapshot_id=snapshot,
                    clock=self._clock,
                    grants=fork_grants(
                        subject=subject,
                        paths=self._gateway.kernel.workspace.paths,
                        capabilities=_MUTATING_CAPABILITIES,
                        # **授权与世界同一个钟**：回测依据的快照是这条链上
                        # 更早的时刻，真实时钟会晚于它，于是被判 not_causal。
                        # 所以签在分叉点之前——那正是"先批后做"。
                        not_before=self._gateway.kernel.workspace.snapshot(
                            snapshot
                        ).at,
                    ),
                )
            except Exception as exc:  # noqa: BLE001 — 分叉失败都要报 400
                raise ApiError(400, "fork_failed", str(exc)) from exc

            backtest = Backtest(
                parent=self._gateway,
                forked=forked,
                mode=mode,
                restate_subject=subject,
            )

            if swap is not None:
                capability = _require_str(swap, "capability")
                replaces = swap.get("replaces", [])
                if not isinstance(replaces, list):
                    raise ApiError(400, "invalid_request", "swap.replaces 必须是数组。")
                try:
                    budget = backtest.swap_tool(
                        SwapPlan(
                            capability=capability,
                            handler=_passthrough(backtest, capability),
                            replaces=tuple(str(item) for item in replaces),
                        ),
                        issued_by=subject,
                    )
                except Exception as exc:  # noqa: BLE001
                    raise ApiError(400, "swap_failed", str(exc)) from exc
                del budget

            emitter = _one_beat(commands, ticks=ticks)
            try:
                outcome = backtest.run(emitter, subject=subject)
            except NotReproducible as exc:
                # **复现失败不是 500**：它是回答"这条历史不可复现"，
                # 所以 409 带理由，而不是一个坏掉的服务。
                raise ApiError(409, "not_reproducible", str(exc)) from exc

        return _json_response(outcome.to_json())

    def _variants(self) -> Response:
        """`GET /v1/experiments/variants`：**能换什么，以及换上它会发生什么。**

        这张表是代码里的常量（`variants._VARIANTS`），运行时不能增删。
        每个变体都带一句 `documented`——写不出"换上之后什么可观察地为真"
        的变体不该存在，因为对比结果会无从解释。
        """
        return _json_response(
            {
                "count": len(variants.names()),
                "variants": [
                    {
                        "name": variant.name,
                        "capability": variant.capability,
                        "documented": variant.documented,
                    }
                    for variant in (variants.find(name) for name in variants.names())
                ],
            }
        )

    def _experiment(self, body: bytes, subject: str) -> Response:
        """`POST /v1/experiments`：**一键跑完一场实验**。

        ## 请求

        ```json
        {
          "base": "<快照 id>",
          "name": "可选的名字",
          "dataset": {
            "kind": "fit",
            "rows": [{"command": "...", "delta_ms": 100}, ...]
          },
          "variables": [{"name": "v", "capability": "write"}],
          "ticks": 1,
          "replicates": 3
        }
        ```

        `ticks` 与 `replicates` 是两件事：前者是"每条动作跑几拍"（并发批处理
        的容器），后者是"同一份输入重复跑几次"（阶段 3 的 k，样本量）。
        `replicates > 1` 时结果里给出每条臂的分布、置信区间、可复现裁决，
        以及变体 − 基线的配对差异区间；**区间重叠时它会明确标成"判不了"**，
        不会给一个方向。

        `dataset.kind` 只有两种，与 `experiments.Dataset` 一致：

        - `fit`：给 `rows`（或 `benchmark`：一份爬来的题目集）。这是**custom
          的入口**——"回测数据和服务器承压不一定一致"，所以要能自己构造输入；
        - `history`：不给数据，从 `base` 那一拍重放父线真实发生过的动作。

        ## 为什么变量目前只支持"不换实现"的登记

        `Variable` 只描述"换哪个能力"，**实现由调用方注入**，而这个 HTTP
        入口不认识任何 Python 函数。所以这里把 `handlers` 留空——这意味着一场
        带变量的实验通过 HTTP 跑时会**明确返回 400**，而不是拿一个原样透传的
        假实现去跑。假实现会让"换了工具"看起来有效果或无效，两种都是假的。

        要真的换实现，走 `experiments.run(..., handlers={...})`（进程内调用）。
        这条路由目前服务于**基线实验**（"这条历史可复现吗"）与**只用 fit 数据
        的对照**——那已经能回答"同一份输入、同一个起点，结果是稳定的吗"。
        """
        from . import experiments as exp  # noqa: PLC0415
        from .experiment import FitError  # noqa: PLC0415

        payload = _parse_object(body)
        base = _require_str(payload, "base")
        name = str(payload.get("name") or "experiment")

        raw_dataset = payload.get("dataset")
        # **省略 dataset 就是"重放父线"**：那是最常见的用法，
        # 不该强迫调用方写一个空的 `{"kind": "history"}`。
        if raw_dataset is None:
            raw_dataset = {"kind": "history"}
        if not isinstance(raw_dataset, dict):
            raise ApiError(400, "invalid_request", "dataset 必须是对象。")
        kind = str(raw_dataset.get("kind") or "history")
        # **时间段与 task 粒度**（人类 2026-11-05："选中的是时间段，然后
        # 粒度或者说单位是 tasks"）。两者只对 history 有意义：fit 数据
        # 自带它的输入，没有"时间窗"可筛。
        window = _window_of(raw_dataset)
        raw_tasks = raw_dataset.get("tasks") or []
        if not isinstance(raw_tasks, list):
            raise ApiError(400, "invalid_request", "dataset.tasks 必须是数组。")
        tasks = tuple(str(item) for item in raw_tasks)
        dataset: exp.Dataset
        if kind == "history":
            dataset = exp.Dataset(
                kind="history",
                detail="父线重放",
                tasks=tasks,
                since=window["since"],
                until=window["until"],
            )
        elif kind == "fit":
            try:
                emitter = _fit_emitter(raw_dataset)
            except FitError as exc:
                raise ApiError(400, "invalid_dataset", str(exc)) from exc
            if tasks or window["since"] is not None or window["until"] is not None:
                raise ApiError(
                    400,
                    "invalid_request",
                    "dataset.kind=fit 不接受 tasks / since / until："
                    "拟合数据自带输入，没有可筛的时间窗。要筛历史请用 kind=history。",
                )
            dataset = exp.Dataset(
                kind="fit",
                emitter=emitter,
                detail=str(raw_dataset.get("detail") or ""),
            )
        else:
            raise ApiError(
                400, "invalid_request", f"dataset.kind 只能是 history 或 fit，收到 {kind!r}。"
            )

        raw_variables = payload.get("variables") or []
        if not isinstance(raw_variables, list):
            raise ApiError(400, "invalid_request", "variables 必须是数组。")
        variables: list[exp.Variable] = []
        handlers: dict[str, Any] = {}
        for index, item in enumerate(raw_variables):
            if not isinstance(item, dict):
                raise ApiError(400, "invalid_request", f"variables[{index}] 必须是对象。")
            try:
                variant = variants.find(_require_str(item, "variant"))
            except variants.VariantError as exc:
                raise ApiError(400, "unknown_variant", str(exc)) from exc
            label = str(item.get("name") or variant.name)
            if label in handlers:
                raise ApiError(
                    400, "invalid_request", f"变量名 {label!r} 重复；每个变体只能出现一次。"
                )
            replaces = item.get("replaces") or []
            if not isinstance(replaces, list):
                raise ApiError(
                    400, "invalid_request", f"variables[{index}].replaces 必须是数组。"
                )
            variables.append(
                exp.Variable(
                    name=label,
                    capability=variant.capability,
                    replaces=tuple(str(x) for x in replaces),
                )
            )
            handlers[label] = variant

        ticks = payload.get("ticks", 1)
        if not isinstance(ticks, int) or ticks < 1:
            raise ApiError(400, "invalid_request", "ticks 必须是正整数。")

        # **阶段 3 的 k**：同一份输入重复跑几次。与 `ticks` 不是一回事——
        # ticks 是并发批处理的容器，replicates 是样本量。缺省 1 = 不重复；
        # 结果里照样有 `distribution`，只是每条臂 `n=1`、区间不可用。
        replicates = payload.get("replicates", 1)
        if (
            not isinstance(replicates, int)
            or isinstance(replicates, bool)
            or replicates < 1
        ):
            # `bool` 是 `int` 的子类：`true` 会被当成 1 悄悄通过，而它多半
            # 是调用方把两个字段搞混了——那不该被一个默认值接住。
            raise ApiError(400, "invalid_request", "replicates 必须是正整数。")

        experiment = exp.Experiment(
            base=base,
            name=name,
            dataset=dataset,
            ticks=ticks,
            replicates=replicates,
            variables=tuple(variables),
        )
        # **把变体名解析成真处理器**：`experiments.run` 要的是
        # `{变量名: handler}`，而 HTTP 只认得变体名。解析在这里做，
        # 因为只有这一层知道"当前那个实现"是什么。
        built = {
            label: variants.resolve(
                variant.name, self._handler_for(variant.capability)
            )
            for label, variant in handlers.items()
        }
        with self._write_lock:
            try:
                outcome = exp.run(
                    experiment,
                    parent=self._gateway,
                    subject=subject,
                    handlers=built or None,
                    issued_by=subject,
                )
            except StateError as exc:
                # 起点不存在：是调用方给错了坐标，不是服务坏了。
                raise ApiError(404, "not_found", str(exc)) from exc
            except exp.ExperimentError as exc:
                raise ApiError(400, "experiment_failed", str(exc)) from exc
            except FitError as exc:
                raise ApiError(400, "invalid_dataset", str(exc)) from exc
        return _json_response(outcome.to_json(diffs=True))

    def _handler_for(self, capability: str) -> Handler:
        """那个能力**现在**的处理器。变体拿它当基底，只改一处行为。

        ## 为什么取"当前"而不是"原始"

        一次实验里可能已经换过一次工具。在新实现上再叠一个新实现，语义仍然
        是"同一批指令、不同实现"——那是能比的前提。若强行回到最初那个，
        第二次换工具就会悄悄撤销第一次，而结果里看不出来。
        """
        kernel = self._gateway.kernel
        try:
            entry = kernel._registry.get(capability)  # noqa: SLF001 — 同包协作
        except Exception as exc:  # noqa: BLE001
            raise ApiError(
                404, "not_found", f"没有登记能力 {capability!r}。"
            ) from exc
        try:
            return kernel._handlers[(entry.name, entry.version)]  # noqa: SLF001
        except KeyError:  # pragma: no cover — 登记时两者一起写
            raise ApiError(
                500, "no_handler", f"能力 {capability!r} 没有处理器。"
            ) from None

    def _read(self, snapshot_id: str, path: str) -> Response:
        if not path:
            raise ApiError(400, "invalid_request", "缺少路径。")
        # **H5：HTTP 文件路由与 read 同一条机密范围**（01 H5 / 04 §7.4）。
        from .secrets import SecretHit  # noqa: PLC0415

        try:
            self._gateway.kernel.secrets.check(path)
        except SecretHit as hit:
            raise ApiError(403, hit.code, str(hit)) from hit
        try:
            data = self._gateway.kernel.workspace.read(
                path, snapshot_id=snapshot_id
            ).data
        except StateError as exc:
            # 没有这个快照 / 没有这个文件 / 路径越界，都是调用方的问题。
            raise ApiError(404, "not_found", str(exc)) from exc
        return Response(
            status=200,
            body=data,
            content_type="text/plain; charset=utf-8",
        )

    def _at(self, query: Mapping[str, list[str]]) -> Response:
        """`GET /v1/snapshots/at?when=<秒|ISO>`：**那个时刻世界是什么样**（06 §10）。

        这是**按时间定位**的入口。它回答的是"给一个时刻，返回一条快照"；
        反方向（给快照 id 要时间）的快照行里已经带 `at`。

        **参数名是 `when` 不是 `at`**：`at` 在快照行里是**结果**，在这里是**输入**，
        用同一个名字会让人分不清问的是哪一个。
        """
        raw = (query.get("when") or [""])[0].strip()
        if not raw:
            raise ApiError(
                400, "invalid_request", "缺少 when：给 Unix 秒或 ISO 时间。"
            )
        try:
            when = float(raw)
        except ValueError:
            try:
                when = _datetime.fromisoformat(raw).timestamp()
            except ValueError as exc:
                raise ApiError(
                    400,
                    "invalid_request",
                    f"when={raw!r} 看不懂；给 Unix 秒或 ISO 时间。",
                ) from exc
        try:
            snapshot = self._gateway.kernel.workspace.at_time(when)
        except StateError as exc:
            # 链上一条带时间的快照都没有：不是调用方写错了，是数据里没有。
            raise ApiError(404, "not_found", str(exc)) from exc
        return _json_response(
            {
                "when": when,
                "ordinal": snapshot.ordinal,
                "snapshot_id": snapshot.snapshot_id,
                "at": snapshot.at,
            }
        )

    def _between(self, query: Mapping[str, list[str]]) -> Response:
        """`GET /v1/snapshots?since=<秒>&until=<秒>`：时间窗里的快照（两端含）。"""

        def edge(name: str) -> float | None:
            raw = (query.get(name) or [""])[0].strip()
            if not raw:
                return None
            try:
                return float(raw)
            except ValueError:
                try:
                    return _datetime.fromisoformat(raw).timestamp()
                except ValueError as exc:
                    raise ApiError(
                        400,
                        "invalid_request",
                        f"{name}={raw!r} 看不懂；给 Unix 秒或 ISO 时间。",
                    ) from exc

        since, until = edge("since"), edge("until")
        rows = self._gateway.kernel.workspace.moments(since=since, until=until)
        return _json_response(
            {
                "since": since,
                "until": until,
                "count": len(rows),
                "snapshots": [
                    {
                        "ordinal": snapshot.ordinal,
                        "snapshot_id": snapshot.snapshot_id,
                        "at": snapshot.at,
                    }
                    for snapshot in rows
                ],
            }
        )


def _window_of(raw: Mapping[str, object]) -> dict[str, float | None]:
    """把 `since` / `until` 解析成秒。**与 `_between` 同一口径**（含两端）。

    ISO 时间与 Unix 秒都收：界面上给的是 `datetime-local`，而脚本里更愿意
    直接给秒。认两种比要求调用方先转换更省事。
    """
    from datetime import datetime as _dt  # noqa: PLC0415

    def edge(name: str) -> float | None:
        if raw.get(name) is None:
            return None
        value = raw[name]
        if isinstance(value, (int, float)):
            return float(value)
        text = str(value).strip()
        if text == "":
            return None
        try:
            return float(text)
        except ValueError:
            try:
                return _dt.fromisoformat(text).timestamp()
            except ValueError as exc:
                raise ApiError(
                    400,
                    "invalid_request",
                    f"dataset.{name}={text!r} 看不懂；给 Unix 秒或 ISO 时间。",
                ) from exc

    return {"since": edge("since"), "until": edge("until")}


def _fit_emitter(raw: Mapping[str, object]) -> "Emitter":
    """把 `dataset` 里给的数据编成发射器。**两种说法，一个出口。**

    - `rows`: 每行一条动作（`experiment.from_rows`）；
    - `benchmark`: 一份题目集，字段名可以是 command/prompt/input/…
      （`experiment.from_benchmark`）。人类 2026-11-05：**"可以从网络上爬
      benchmark"**——爬来的字段名不会等你。
    """
    from .experiment import from_benchmark, from_rows  # noqa: PLC0415

    rows = raw.get("rows")
    benchmark = raw.get("benchmark")
    if rows is not None and benchmark is not None:
        raise ApiError(
            400, "invalid_request", "rows 与 benchmark 只能给一个。"
        )
    if isinstance(rows, list):
        return from_rows(rows)
    if benchmark is not None:
        return from_benchmark(benchmark)
    raise ApiError(
        400,
        "invalid_request",
        "dataset.kind=fit 时必须给 rows 或 benchmark。",
    )


def _parse_object(body: bytes) -> dict[str, object]:
    if not body.strip():
        raise ApiError(400, "invalid_json", "请求体不能为空。")
    try:
        payload = json.loads(body)
    except json.JSONDecodeError as exc:
        raise ApiError(400, "invalid_json", f"不是合法 JSON：{exc}") from exc
    if not isinstance(payload, dict):
        raise ApiError(400, "invalid_json", "请求体必须是 JSON 对象。")
    return cast(dict[str, object], payload)




#: 回测里要授权的**写能力**。只读能力不需要 grant（只读调用不要授权）。
_MUTATING_CAPABILITIES: tuple[str, ...] = (
    "write",
    "edit",
    "insert",
    "append",
    "write_blob",
    "copy_path",
    "move_path",
    "delete_path",
    "restore_path",
)


def _passthrough(
    backtest: "Backtest", capability: str
) -> "Callable[[HandlerContext], HandlerResult]":
    """换工具时用的**默认新实现**：原实现照跑，但在报告里留痕。

    ## 为什么不是"执行用户传过来的代码"

    换工具在 HTTP 上如果接受任意函数，那个入口就是远程代码执行。
    所以这一版只支持"同能力的另一个**登记版本**"：

    - 它真的走了一遍新版本（授权按版本匹配，`write@1` 的授权不覆盖 `write@2`）；
    - 它的行为与旧版一致，但 `detail` 带 `[swapped:<capability>]`，
      于是 forward 表与事实链里**看得见这次换过**；
    - 差异仍然只能来自 `replaces`（前缀改写）——那是"换个工具做同一件事"。

    真正的自定义实现走 Python（`Backtest.swap_tool`），不在网络入口上。
    """
    from .session import HandlerContext, HandlerResult

    kernel = backtest.forked.gateway.kernel
    current = kernel.registry.get(capability)
    original_handler = kernel._handlers[(capability, current.version)]

    def swapped(context: HandlerContext) -> HandlerResult:
        outcome = original_handler(context)
        return HandlerResult(
            detail=f"{outcome.detail} [swapped:{capability}]",
            data=outcome.data,
            artifact=outcome.artifact,
            cost=outcome.cost,
            replay=outcome.replay,
            mutation=outcome.mutation,
        )

    return swapped


def _one_beat(commands: Sequence[str], *, ticks: int) -> "Emitter":
    """把"这一拍要重跑的动作"排成模式事件流。

    **一拍：`raise` → 每条动作一个 `act` → `settle`。**
    `ticks > 1` 时重复这一拍，用来表达"同一段动作跑多轮"。

    回测要问的是"**换掉这个，结论会不会不同**"，而"这一拍里做了什么"
    才是被比较的对象；更细的调度留给 `Emitter` 的调用方。
    """
    from .emitter import Emitter, EventKind, PatternEvent

    events: list[PatternEvent] = []
    for round_index in range(ticks):
        events.append(PatternEvent(len(events), EventKind.RAISE, 0))
        for command in commands:
            events.append(
                PatternEvent(
                    len(events),
                    EventKind.ACT,
                    0,
                    command=command,
                    tick=round_index + 1,
                )
            )
        events.append(PatternEvent(len(events), EventKind.SETTLE, 0))
    return Emitter(events=tuple(events))
