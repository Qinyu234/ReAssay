"""H5 机密带：读入口拒绝，不落字节。"""

from __future__ import annotations

import json
from pathlib import Path

import pytest

from reassay.kernel.grants import Grant
from reassay.kernel.secrets import UNBLOCKABLE_SURFACES, SecretHit, SecretScope
from reassay.kernel.session import Kernel, Request, ResultStatus, Source
from reassay.kernel.state import VersionedWorkspace


def _kernel(secrets: SecretScope | None = None) -> Kernel:
    workspace = VersionedWorkspace(paths=("docs", "keys"))
    kernel = Kernel(workspace, secrets=secrets or SecretScope.empty())
    kernel.issue_grant(
        Grant(
            grant_id="g1",
            subject="human:tui",
            capability="write",
            version=1,
            paths=("docs/", "keys/"),
            issued_by="human:test",
            issued_at=0.0,
            expires_at=1e12,
        )
    )
    return kernel


def test_empty_scope_allows_read() -> None:
    kernel = _kernel()
    kernel.write(
        subject="human:tui",
        target="docs/.env",
        data=b"SECRET=1",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    result = kernel.read(subject="human:tui", target="docs/.env")
    assert result.status is ResultStatus.OK
    assert result.data == b"SECRET=1"


def test_secret_rule_blocks_read_without_bytes_in_fact() -> None:
    kernel = _kernel(SecretScope.from_paths(["docs/.env"]))
    kernel.write(
        subject="human:tui",
        target="docs/.env",
        data=b"SECRET=1",
        base_snapshot=kernel.snapshot.snapshot_id,
        expected_blob=None,
    )
    result = kernel.read(subject="human:tui", target="docs/.env")
    assert result.status is ResultStatus.DENIED
    assert result.reason == "secret"
    assert result.data is None
    # 拒绝事实的 payload 里不能出现机密字节
    assert result.data is None
    assert "SECRET=1" not in (result.detail or "")


def test_prefix_rule_covers_nested_paths() -> None:
    scope = SecretScope.from_paths(["keys"])
    assert scope.covers("keys/a.pem") == "keys"
    assert scope.covers("docs/a.md") is None


def test_unblockable_surfaces_are_listed() -> None:
    assert "bash_stdout_stderr" in UNBLOCKABLE_SURFACES


def test_exec_append_appends(tmp_path: Path) -> None:
    from reassay.kernel.interface import Gateway

    grants = tmp_path / "grants.jsonl"
    for capability in ("write", "exec_append"):
        grants.write_text(
            grants.read_text(encoding="utf-8")
            if grants.exists()
            else ""
            + json.dumps(
                {
                    "grant_id": f"g-{capability}",
                    "subject": "human:tui",
                    "capability": capability,
                    "version": 1,
                    "paths": ["docs/"],
                    "issued_by": "human:test",
                    "issued_at": 0.0,
                    "expires_at": 9999999999.0,
                    "max_cost": 0,
                    "snapshot": None,
                }
            )
            + "\n",
            encoding="utf-8",
        )
    # rewrite cleanly
    lines = []
    for capability in ("write", "exec_append"):
        lines.append(
            json.dumps(
                {
                    "grant_id": f"g-{capability}",
                    "subject": "human:tui",
                    "capability": capability,
                    "version": 1,
                    "paths": ["docs/"],
                    "issued_by": "human:test",
                    "issued_at": 0.0,
                    "expires_at": 9999999999.0,
                    "max_cost": 0,
                    "snapshot": None,
                }
            )
        )
    grants.write_text("\n".join(lines) + "\n", encoding="utf-8")
    gateway = Gateway.open(state_dir=tmp_path, paths=("docs/",))
    first = gateway.accept('write docs/a.md "hi"', user_id="human:tui")
    assert first.status is ResultStatus.OK
    second = gateway.accept('exec_append docs/a.md " there"', user_id="human:tui")
    assert second.status is ResultStatus.OK
    text = gateway.read_text(gateway.kernel.snapshot.snapshot_id, "docs/a.md")
    assert text == "hi there"
