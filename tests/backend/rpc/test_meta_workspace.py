"""Suite B — meta workspace bootstrap (store-backed phase 1).

`cmd/reassayd` wires `meta.workspaces.create`, `meta.roots.add`, and
`workspace.list_roots` against SQLite.  Full ``spec_world`` still skips at
undocumented `branch.create` / `session.create`.  Older binaries that still
return ``ErrUnknownWorkspace`` for meta raise ``SpecGap`` → skip via
``meta_workspace``.
"""

from __future__ import annotations

import pytest

import support


def test_meta_create_then_list_roots(admin, meta_workspace):
    mount = "project/fs_1"
    roots = admin.ok("workspace.list_roots", {"wp_id": meta_workspace})
    assert isinstance(roots.get("roots"), list)
    assert any(r.get("mount_path") == mount for r in roots["roots"]), roots
    row = next(r for r in roots["roots"] if r["mount_path"] == mount)
    assert row.get("live") is True
    assert row.get("host_path")


def test_meta_workspaces_list_includes_created(admin, meta_workspace):
    listed = admin.ok("meta.workspaces.list", {"limit": support.PAGE_SIZE_CAP})
    ids = {row["wp_id"] for row in listed.get("items") or []}
    assert meta_workspace in ids


def test_branch_list_accepts_meta_workspace(admin, meta_workspace):
    """``branch.list`` is store-backed; an empty branch set is a valid page."""
    result = admin.ok("branch.list", {"wp_id": meta_workspace})
    assert isinstance(result.get("branches"), list)