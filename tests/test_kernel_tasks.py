"""task/execution：denied 也要留下 execution，且能挂回 task。"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel import Gateway, Instruction, Source
from reassay.kernel.tasks import (
    ExecutionStatus,
    TaskError,
    TaskLog,
    UnknownTask,
    task_status,
)


def _grant(root: Path) -> None:
    (root / "grants.jsonl").write_text(
        json.dumps(
            {
                "grant_id": "g1",
                "subject": "human:web",
                "capability": "write",
                "version": 1,
                "paths": ["docs/"],
                "issued_by": "human:alice",
                "issued_at": 0.0,
                "expires_at": 9999999999.0,
                "max_cost": 0,
                "snapshot": None,
            }
        )
        + "\n",
        encoding="utf-8",
    )


def _write(gateway: Gateway, task_id: str | None) -> Instruction:
    return Instruction(
        source=Source.HUMAN,
        subject="human:web",
        capability="write",
        target="docs/a.md",
        arguments=(("data", "hello"),),
        snapshot=gateway.view().current,
        task_id=task_id,
    )


def test_task_status_is_derived() -> None:
    assert task_status(()) == "open"
    assert task_status((ExecutionStatus.SUCCEEDED,)) == "succeeded"
    assert task_status(
        (ExecutionStatus.SUCCEEDED, ExecutionStatus.DENIED)
    ) == "failed"
    assert task_status(
        (ExecutionStatus.DENIED, ExecutionStatus.HANGUP)
    ) == "hangup"


def test_successful_instruction_leaves_execution(tmp_path: Path) -> None:
    _grant(tmp_path)
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    task = gateway.create_task("debug")

    result = gateway.submit(_write(gateway, task.task_id))

    assert result.status.value == "ok"
    assert result.execution_id.startswith("exec_")
    view = gateway.view()
    assert view.tasks[0].task_id == task.task_id
    assert view.tasks[0].status == "succeeded"
    assert view.executions[-1].execution_id == result.execution_id
    assert view.executions[-1].target == "docs/a.md"
    assert view.executions[-1].status == "succeeded"


def test_denied_instruction_is_recorded_and_task_fails(tmp_path: Path) -> None:
    # 没有 grants.jsonl：write 一定被拒绝。
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    task = gateway.create_task("debug")

    result = gateway.submit(_write(gateway, task.task_id))

    assert result.status.value == "denied"
    assert result.execution_id.startswith("exec_")
    assert result.action_id == ""
    view = gateway.view()
    assert view.tasks[0].status == "failed"
    execution = view.executions[-1]
    assert execution.status == "denied"
    assert execution.execution_id == result.execution_id
    assert execution.refusal != "none"

    # 原始指令（包括 arguments）留在 tasks.jsonl 里，能调回。
    row = json.loads((tmp_path / "tasks.jsonl").read_text(encoding="utf-8").splitlines()[-1])
    assert row["kind"] == "execution"
    assert row["instruction"]["arguments"] == {"data": "hello"}


def test_execution_survives_reopen(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    task = gateway.create_task("search")
    first = gateway.submit(_write(gateway, task.task_id))
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))

    view = gateway.view()
    assert [item.task_id for item in view.tasks] == [task.task_id]
    assert view.tasks[0].status == "failed"
    assert [item.execution_id for item in view.executions] == [
        first.execution_id
    ]


def test_unknown_task_is_rejected_before_execution(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))

    with pytest.raises(UnknownTask):
        gateway.submit(_write(gateway, "task_missing"))

    assert gateway.view().executions == ()


def test_task_log_rejects_bad_names(tmp_path: Path) -> None:
    log = TaskLog(tmp_path / "tasks.jsonl")
    with pytest.raises(TaskError):
        log.create("   ", now=0.0)
    with pytest.raises(TaskError):
        log.create("x" * 121, now=0.0)


def test_execution_lookup_returns_full_instruction(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    task = gateway.create_task("debug")
    result = gateway.submit(_write(gateway, task.task_id))

    execution = gateway.execution(result.execution_id)

    assert execution.execution_id == result.execution_id
    assert execution.task_id == task.task_id
    assert execution.instruction["arguments"] == {"data": "hello"}
    with pytest.raises(TaskError):
        gateway.execution("exec_missing")


def test_task_detail_is_not_capped_by_view(tmp_path: Path) -> None:
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    task = gateway.create_task("many")
    for _ in range(55):
        gateway.submit(_write(gateway, task.task_id))

    view = gateway.view()
    assert len(view.executions) == 50
    row, executions = gateway.task_detail(task.task_id)
    assert row.executions == 55
    assert len(executions) == 55
    assert row.status == "failed"
