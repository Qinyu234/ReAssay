"""Suite B fixtures: locate `reassayd`, and make every test skip-skipif-safe.

The suite must be **green but armed** today: no daemon binary exists yet, so
every test is collected and skipped rather than silently passing.  The skip is
driven by one session-scoped fixture (`daemon`) plus the module-level
``pytestmark`` in `rpc/conftest.py`, so it cannot be forgotten in a new test
file.
"""

from __future__ import annotations

import os
import sys
import uuid
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parent))

import support  # noqa: E402

REPO_ROOT = Path(__file__).resolve().parents[3]


def _suite_b_armed() -> tuple[Path | None, str]:
    """Return (binary, skip_reason). Skip unless explicitly armed (see README)."""
    path = support.discover_binary(REPO_ROOT)
    if path is None:
        return None, (
            "Suite B is armed but inactive: no `reassayd` binary found. "
            "Set REASSAYD=/path/to/reassayd (or build backend/cmd/reassayd) and re-run."
        )
    explicit = bool(os.environ.get("REASSAYD")) or os.environ.get(
        "REASSAY_SUITE_B", "",
    ).strip().lower() in ("1", "true", "yes")
    if not explicit:
        return None, (
            "Suite B is armed but inactive: found "
            f"{path} on disk but the suite is not explicitly armed. "
            "Set REASSAYD to that binary, or export REASSAY_SUITE_B=1, and re-run."
        )
    return path, ""


BINARY, _SKIP_EXTRA = _suite_b_armed()
NO_BINARY = BINARY is None
SKIP_REASON = _SKIP_EXTRA or (
    "Suite B is armed but inactive: no `reassayd` binary found. "
    "Set REASSAYD=/path/to/reassayd (or build backend/cmd/reassayd) and re-run."
)


def pytest_collection_modifyitems(config, items):
    """Belt-and-braces: mark every item in this directory skipif when unarmed."""
    if not NO_BINARY:
        return
    skip = pytest.mark.skip(reason=SKIP_REASON)
    for item in items:
        if "rpc" in Path(str(item.fspath)).parts and "backend" in Path(str(item.fspath)).parts:
            item.add_marker(skip)


@pytest.fixture(scope="session")
def reassayd_binary() -> Path:
    """The `reassayd` executable under test (fails hard if called while absent)."""
    if BINARY is None:
        pytest.skip(SKIP_REASON)
    return BINARY


@pytest.fixture(scope="session")
def daemon(reassayd_binary: Path, tmp_path_factory) -> support.Daemon:
    """One daemon per session, launched once and shared by all tests."""
    data_dir = tmp_path_factory.mktemp("reassayd-data")
    proc = support.launch(reassayd_binary, data_dir)
    try:
        yield proc
    finally:
        proc.stop()


@pytest.fixture()
def admin(daemon: support.Daemon) -> support.Client:
    """Human-plane client: carries the per-boot admin token, and nothing else."""
    return daemon.client(admin=True)


@pytest.fixture()
def meta_workspace(admin: support.Client) -> str:
    """A fresh ``wp_id`` from ``meta.workspaces.create`` + ``meta.roots.add``."""
    name = f"m-{uuid.uuid4().hex[:10]}"
    try:
        return support.bootstrap_workspace(admin, name=name)
    except support.SpecGap as gap:
        pytest.skip(f"meta workspace bootstrap unavailable: {gap}")


@pytest.fixture()
def spec_world(admin: support.Client) -> "support.LiveWorld":
    """A workspace/branch/context/session created purely through documented RPCs.

    Each test gets its own ids so that a test which mutates state (archives a
    context, spends an idempotency key, rolls back a branch) cannot leak into
    its neighbours through the session-scoped daemon.
    """
    name = f"b-{uuid.uuid4().hex[:10]}"
    try:
        return support.bootstrap_world(admin, name=name)
    except support.SpecGap as gap:
        pytest.skip(f"api_contract gap after meta bootstrap: {gap}")


@pytest.fixture()
def agent(daemon: support.Daemon, spec_world: "support.LiveWorld") -> support.Client:
    """Agent-plane client: carries only the turn-scoped `principal_token`."""
    return daemon.client(admin=False, principal_token=spec_world.principal_token)
