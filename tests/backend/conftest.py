"""Suite-wide fixtures for the ReAssay black-box contract tests.

Ownership boundary: this directory (``tests/backend``) is the only thing these
tests are allowed to depend on the *outside* world for: the docs (the spec) and,
for Suite B, a ``reassayd`` binary.  Nothing here imports ``backend/``, ``app/``
or any other source tree, so the suites stay language-agnostic: if the backend
is rewritten in another language tomorrow, the suites still describe the spec.
"""

from __future__ import annotations

from pathlib import Path

import pytest

# tests/backend/conftest.py -> tests/backend -> tests -> <repo root>
REPO_ROOT = Path(__file__).resolve().parents[2]
DOCS_DIR = REPO_ROOT / "docs" / "engineering"


@pytest.fixture(scope="session")
def repo_root() -> Path:
    return REPO_ROOT


@pytest.fixture(scope="session")
def docs_dir() -> Path:
    return DOCS_DIR


@pytest.fixture(scope="session")
def schema_doc() -> Path:
    path = DOCS_DIR / "schema_and_contracts.md"
    assert path.is_file(), f"DDL law document missing: {path}"
    return path


@pytest.fixture(scope="session")
def api_doc() -> Path:
    path = DOCS_DIR / "api_contract.md"
    assert path.is_file(), f"RPC port document missing: {path}"
    return path
