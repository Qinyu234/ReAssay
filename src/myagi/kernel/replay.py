"""记录-重放：**存原始 wire JSON，重放时按字节替换。**

设计见 `docs/04-design.md` §4 原语 3。关键结论来自调研：重放与推理确定性
**无关**——不必等自托管模型或 batch-invariant kernel；只要在 provider
driver 处把"这次调用"的原始请求/响应录下来，下次同键直接回放。

三个刻意的限制：

1. **存解析前的字节**。tool_call 格式随 API 版本漂移，解析后的对象不是
   可重放的原始输入；
2. **键 = 请求字节的规范化哈希 + attempt**。同一请求重试是不同记录，
   不能互相覆盖；
3. **回放不是核验**。回放成功只说明"当时收到过这个响应"，不说明它达成了
   Goal（H3）。三粒度报告（精确 / 最终决策 / 工具序列）也是描述，不是判据。

没有 provider 也能用：`record_call` 接收任意 `Callable[[bytes], bytes]`。
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass
from enum import Enum
from pathlib import Path
from typing import Callable, Mapping

__all__ = [
    "ReplayError",
    "ReplayConflict",
    "ReplayMiss",
    "ReplayRecord",
    "ReplayStore",
    "ReplayLevel",
    "ReplayReport",
    "replay_key",
    "record_call",
    "compare_wire",
    "canonical_json",
]


class ReplayError(RuntimeError):
    """重放层错误。**不静默退回"没有记录，重新调用"。**"""


class ReplayConflict(ReplayError):
    """同一键已有不同响应。**覆盖会毁掉可重放性。**"""


class ReplayMiss(ReplayError):
    """没有这条记录。"""


def canonical_json(value: object) -> bytes:
    """稳定 JSON 字节。**键排序、无多余空白、保留非 ASCII。**"""
    return json.dumps(
        value, sort_keys=True, ensure_ascii=False, separators=(",", ":")
    ).encode("utf-8")


def replay_key(request: bytes, *, attempt: int = 1) -> str:
    """记录键：请求字节 + 尝试序号。**attempt 是键的一部分。**"""
    if attempt < 1:
        raise ValueError("attempt 从 1 开始。")
    digest = hashlib.sha256(request).hexdigest()
    return f"{digest}:{attempt}"


@dataclass(frozen=True, slots=True)
class ReplayRecord:
    """一次 provider 调用的原始记录。"""

    key: str
    request: bytes
    response: bytes
    snapshot: str
    provider: str
    recorded_at: float
    attempt: int = 1

    def __post_init__(self) -> None:
        if not self.key:
            raise ValueError("记录必须有键。")
        if not self.request:
            raise ValueError("记录必须有原始请求。")
        if not self.response:
            raise ValueError("记录必须有原始响应。")
        if not self.snapshot:
            raise ValueError("记录必须指认快照（X-5）。")

    def to_json(self) -> dict[str, object]:
        return {
            "key": self.key,
            "request": self.request.decode("latin-1"),
            "response": self.response.decode("latin-1"),
            "snapshot": self.snapshot,
            "provider": self.provider,
            "recorded_at": self.recorded_at,
            "attempt": self.attempt,
        }

    @classmethod
    def from_json(cls, row: Mapping[str, object]) -> ReplayRecord:
        return cls(
            key=str(row["key"]),
            request=str(row["request"]).encode("latin-1"),
            response=str(row["response"]).encode("latin-1"),
            snapshot=str(row["snapshot"]),
            provider=str(row.get("provider", "")),
            recorded_at=float(str(row["recorded_at"])),
            attempt=int(str(row.get("attempt", 1))),
        )


class ReplayStore:
    """JSONL 追加式记录。**同键同响应幂等；同键不同响应报冲突。**"""

    def __init__(self, path: str | Path) -> None:
        self._path = Path(path)
        self._records: dict[str, ReplayRecord] = {}
        if self._path.exists():
            self._load()

    @property
    def path(self) -> Path:
        return self._path

    def _load(self) -> None:
        with self._path.open("r", encoding="utf-8") as handle:
            for lineno, raw in enumerate(handle, 1):
                line = raw.strip()
                if not line:
                    continue
                try:
                    row = json.loads(line)
                except json.JSONDecodeError as exc:
                    raise ReplayError(
                        f"{self._path}:{lineno} 不是合法 JSON：{exc}"
                    ) from exc
                if not isinstance(row, dict):
                    raise ReplayError(f"{self._path}:{lineno} 不是 JSON 对象。")
                record = ReplayRecord.from_json(row)
                existing = self._records.get(record.key)
                if existing is not None:
                    if existing.response != record.response:
                        raise ReplayConflict(
                            f"键 {record.key} 有两条不同响应；"
                            "记录文件被改写或 provider 不确定。"
                        )
                    continue
                self._records[record.key] = record

    def put(self, record: ReplayRecord) -> ReplayRecord:
        existing = self._records.get(record.key)
        if existing is not None:
            if (
                existing.response != record.response
                or existing.request != record.request
            ):
                raise ReplayConflict(
                    f"键 {record.key} 已有不同记录；不能覆盖。"
                )
            return existing
        self._path.parent.mkdir(parents=True, exist_ok=True)
        with self._path.open("a", encoding="utf-8") as handle:
            handle.write(
                json.dumps(
                    record.to_json(),
                    sort_keys=True,
                    ensure_ascii=False,
                    separators=(",", ":"),
                )
                + "\n"
            )
            handle.flush()
        self._records[record.key] = record
        return record

    def get(self, key: str) -> ReplayRecord:
        found = self._records.get(key)
        if found is None:
            raise ReplayMiss(f"没有键 {key} 的记录。")
        return found

    def find(self, request: bytes, *, attempt: int = 1) -> ReplayRecord | None:
        return self._records.get(replay_key(request, attempt=attempt))

    def records(self) -> tuple[ReplayRecord, ...]:
        return tuple(self._records.values())

    def __len__(self) -> int:
        return len(self._records)


def record_call(
    store: ReplayStore,
    request: bytes,
    call: Callable[[bytes], bytes],
    *,
    snapshot: str,
    provider: str = "",
    attempt: int = 1,
    now: float = 0.0,
) -> bytes:
    """调用一次并记录。**记录的是 call 的原始字节输出。**"""
    response = call(request)
    if not isinstance(response, bytes):
        raise TypeError("provider 调用必须返回 bytes（解析前的内容）。")
    store.put(
        ReplayRecord(
            key=replay_key(request, attempt=attempt),
            request=request,
            response=response,
            snapshot=snapshot,
            provider=provider,
            recorded_at=now,
            attempt=attempt,
        )
    )
    return response


def replay_call(
    store: ReplayStore,
    request: bytes,
    *,
    attempt: int = 1,
) -> bytes:
    """回放。**没有记录就抛 `ReplayMiss`，不退回真实调用。**"""
    return store.get(replay_key(request, attempt=attempt)).response


class ReplayLevel(str, Enum):
    EXACT = "exact"
    FINAL_DECISION = "final_decision"
    TOOL_SEQUENCE = "tool_sequence"
    MISMATCH = "mismatch"


@dataclass(frozen=True, slots=True)
class ReplayReport:
    """DFAH 三粒度报告。**三个布尔值分开，不能合成一个'重放成功'。**"""

    exact: bool
    final_decision: bool
    tool_sequence: bool
    recorded_len: int
    fresh_len: int

    @property
    def level(self) -> ReplayLevel:
        if self.exact:
            return ReplayLevel.EXACT
        if self.final_decision:
            return ReplayLevel.FINAL_DECISION
        if self.tool_sequence:
            return ReplayLevel.TOOL_SEQUENCE
        return ReplayLevel.MISMATCH


def compare_wire(
    recorded: bytes,
    fresh: bytes,
    *,
    decision: Callable[[bytes], object] | None = None,
    tools: Callable[[bytes], tuple[str, ...]] | None = None,
) -> ReplayReport:
    """比较两次 wire 输出。**没有提取器时只能证明精确相等。**"""
    exact = recorded == fresh
    decision_equal = False
    tools_equal = False
    if decision is not None:
        decision_equal = decision(recorded) == decision(fresh)
    if tools is not None:
        tools_equal = tools(recorded) == tools(fresh)
    return ReplayReport(
        exact=exact,
        final_decision=decision_equal,
        tool_sequence=tools_equal,
        recorded_len=len(recorded),
        fresh_len=len(fresh),
    )


def default_decision(wire: bytes) -> object:
    """从常见 wire JSON 里取最终决策。**取不到就返回 None，不猜。**"""
    row = _as_mapping(wire)
    if row is None:
        return None
    choices = row.get("choices")
    if isinstance(choices, list) and choices:
        first = choices[0]
        if isinstance(first, Mapping):
            return first.get("finish_reason")
    return row.get("stop_reason", row.get("stop_sequence"))


def default_tools(wire: bytes) -> tuple[str, ...]:
    """从常见 wire JSON 里取工具名序列。**只读结构，不执行工具。**"""
    row = _as_mapping(wire)
    if row is None:
        return ()
    names: list[str] = []
    choices = row.get("choices")
    if isinstance(choices, list):
        for choice in choices:
            if not isinstance(choice, Mapping):
                continue
            message = choice.get("message")
            if not isinstance(message, Mapping):
                continue
            calls = message.get("tool_calls")
            if not isinstance(calls, list):
                continue
            for call in calls:
                if not isinstance(call, Mapping):
                    continue
                function = call.get("function")
                if isinstance(function, Mapping) and function.get("name") is not None:
                    names.append(str(function["name"]))
    content = row.get("content")
    if isinstance(content, list):
        for block in content:
            if isinstance(block, Mapping) and block.get("type") == "tool_use":
                names.append(str(block.get("name", "")))
    return tuple(names)


def _as_mapping(wire: bytes) -> Mapping[str, object] | None:
    try:
        row = json.loads(wire)
    except (json.JSONDecodeError, UnicodeDecodeError):
        return None
    return row if isinstance(row, Mapping) else None
