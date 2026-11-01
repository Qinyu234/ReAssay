"""只读 CLI：状态、历史、差异、pending、事实。"""

from __future__ import annotations

from pathlib import Path

from reassay.kernel import Grant, Timeline, open_kernel
from reassay.kernel.cli import main


def _state(tmp_path: Path) -> None:
    options = {
        "paths": ("docs/",),
        "objects_dir": tmp_path / "objects",
        "snapshots_path": tmp_path / "snapshots.jsonl",
        "facts_path": tmp_path / "facts.jsonl",
        "actions_path": tmp_path / "actions.jsonl",
        "clock": lambda: 100.0,
    }
    kernel, log = open_kernel(**options)  # type: ignore[arg-type]
    kernel.issue_grant(
        Grant(
            grant_id="g1",
            subject="alice",
            capability="write",
            version=1,
            paths=("docs/",),
            issued_by="human:alice",
            issued_at=0.0,
            expires_at=1000.0,
        )
    )
    kernel.write(
        subject="alice",
        target="docs/a.md",
        data=b"one",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    log.append(kernel.snapshot)
    kernel.journal.begin(
        action_id="manual",
        capability="write",
        target="docs/a.md",
        actor="alice",
        trace_id="t" * 32,
        snapshot=kernel.snapshot.snapshot_id,
        now=1.0,
    )


def _run(tmp_path: Path, *args: str, capsys) -> tuple[int, str]:
    code = main(["--state", str(tmp_path), "--paths", "docs/", *args])
    return code, capsys.readouterr().out


def test_cli_status(tmp_path: Path, capsys) -> None:
    _state(tmp_path)
    code, output = _run(tmp_path, "status", capsys=capsys)
    assert code == 0
    assert "current" in output
    assert "snapshots 2" in output
    assert "pending   1" in output


def test_cli_history(tmp_path: Path, capsys) -> None:
    _state(tmp_path)
    code, output = _run(tmp_path, "history", capsys=capsys)
    assert code == 0
    assert "docs/a.md" in output
    assert output.count("\n") >= 2


def test_cli_diff(tmp_path: Path, capsys) -> None:
    _state(tmp_path)
    timeline = Timeline.open(state_dir=tmp_path, paths=("docs/",))
    history = timeline.history()
    code, output = _run(
        tmp_path,
        "diff",
        history[0].snapshot_id,
        history[1].snapshot_id,
        capsys=capsys,
    )
    assert code == 0
    assert "added" in output
    assert "docs/a.md" in output


def test_cli_show_path_and_table(tmp_path: Path, capsys) -> None:
    _state(tmp_path)
    timeline = Timeline.open(state_dir=tmp_path, paths=("docs/",))
    current = timeline.current.snapshot_id
    code, output = _run(
        tmp_path,
        "show",
        current,
        "--path",
        "docs/a.md",
        capsys=capsys,
    )
    assert code == 0
    assert output == "one"

    code, output = _run(tmp_path, "show", current, capsys=capsys)
    assert code == 0
    assert "docs/a.md" in output


def test_cli_pending_and_facts(tmp_path: Path, capsys) -> None:
    _state(tmp_path)
    code, output = _run(tmp_path, "pending", capsys=capsys)
    assert code == 0
    assert "manual" in output

    code, output = _run(tmp_path, "facts", "-n", "1", capsys=capsys)
    assert code == 0
    assert len([line for line in output.splitlines() if line.strip()]) == 1


def test_cli_reports_empty_state(tmp_path: Path, capsys) -> None:
    code = main(
        [
            "--state",
            str(tmp_path / "missing"),
            "--paths",
            "docs/",
            "status",
        ]
    )
    output = capsys.readouterr().out
    assert code == 0  # 空状态可读：只有内存里的空基线
    assert "snapshots 1" in output


def test_history_shows_the_stamp(tmp_path: Path, capsys) -> None:
    """`history` 带时间戳——**这是"给快照要时间"在命令行上的样子**。"""
    _state(tmp_path)
    main(["--state", str(tmp_path), "--paths", "docs/", "history"])
    out = capsys.readouterr().out
    assert "1970-01-01" in out or "100" in out


def test_at_locates_a_snapshot_by_time(tmp_path: Path, capsys) -> None:
    _state(tmp_path)
    code = main(["--state", str(tmp_path), "--paths", "docs/", "at", "1e9"])
    out = capsys.readouterr().out
    assert code == 0
    assert out.strip().split()[0] == "1"


def test_at_rejects_a_time_it_cannot_read(tmp_path: Path, capsys) -> None:
    _state(tmp_path)
    code = main(["--state", str(tmp_path), "--paths", "docs/", "at", "昨天"])
    assert code == 2
    assert "看不懂" in capsys.readouterr().out


def test_between_lists_a_window(tmp_path: Path, capsys) -> None:
    _state(tmp_path)
    code = main(
        ["--state", str(tmp_path), "--paths", "docs/", "between", "--since", "0"]
    )
    out = capsys.readouterr().out
    assert code == 0
    assert out.count("\n") >= 2
