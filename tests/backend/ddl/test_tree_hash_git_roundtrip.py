"""Suite A — the `tree_sha256` / Git-OID round-trip claim is self-contradictory.

**KNOWN SPEC BUG #2 (reported; `docs/` is not ours to edit).**

`schema_and_contracts.md` §1.2 says, verbatim:

    -- CANONICAL SERIALIZATION (required for Git tree OID round-trip, ...):
    -- entries_json MUST be emitted with keys sorted by Git's tree-entry rule
    -- ... and tree_sha256 is computed over exactly those bytes.
    -- An unordered map would make tree_sha256 unable to ever equal a Git tree
    -- OID, breaking import/export_to_git.

Two claims are welded together and only the first is true:

* **Ordering** — `entries_json` keys must follow git's tree-entry order
  (directories sort as if the segment had a trailing `/`).  This is right, it is
  what `git_tree.py` implements, and `test_file_trees_canonical.py` pins it
  against a real `git write-tree`.
* **Identity** — "computed over exactly those bytes" makes `tree_sha256 =
  sha256(entries_json)`.  A Git tree OID is *never* that: git hashes
  `<mode> <name>\\0<raw-oid>` records inside a `tree <len>\\0` header.  So the
  serialization can be perfectly canonical and `tree_sha256` still cannot equal
  any Git OID.  The doc's own stated consequence ("breaking
  import/export_to_git") is therefore caused by the hash rule it just pinned,
  not by unordered maps.

This is a real port defect, not a test artifact: a backend implementing the
sentence literally produces a hash that only ReAssay can interpret, and
`export_to_git` must re-serialize every tree instead of reusing the bytes.

The tests below pin both halves so the contradiction is auditable, and the
strict `xfail` marks the claim that cannot hold until the doc is revised.
"""

from __future__ import annotations

import hashlib

import pytest

import git_tree


ENTRIES = {
    "a.txt": {"type": "file", "sha256": "11" * 32},
    "sub": {"type": "dir", "tree_sha256": "22" * 32},
}


def test_canonical_ordering_is_shared_by_both_constructions():
    """The *ordering* half of the claim is true and worth keeping."""
    assert git_tree.sort_entries(ENTRIES) == ["a.txt", "sub"]
    js = git_tree.canonical_entries_json(ENTRIES)
    assert js.index('"a.txt"') < js.index('"sub"')


def test_spec_hash_is_sha256_over_entries_json():
    """Pinned reading of "tree_sha256 is computed over exactly those bytes"."""
    js = git_tree.canonical_entries_json(ENTRIES)
    assert git_tree.tree_sha256(ENTRIES) == hashlib.sha256(js.encode("utf-8")).digest()


def test_spec_hash_is_not_a_git_tree_oid():
    """The contradiction, measured: the two constructions are different objects."""
    ours = git_tree.tree_sha256(ENTRIES)
    theirs = git_tree.git_tree_oid(ENTRIES)
    assert len(ours) == len(theirs) == 32
    assert ours != theirs, (
        "sha256(entries_json) happened to equal a git tree oid; the domain "
        "separation argument below no longer holds and this bug should be re-checked"
    )


def test_constructions_hash_different_domains():
    """Why equality is unreachable (not merely unobserved): the byte inputs differ."""
    js = git_tree.canonical_entries_json(ENTRIES).encode("utf-8")

    # git's input for the same tree, spelled out.
    body = b"".join([
        b"100644 a.txt\x00" + bytes.fromhex("11" * 32),
        b"40000 sub\x00" + bytes.fromhex("22" * 32),
    ])
    git_input = b"tree %d\x00" % len(body) + body

    assert js != git_input
    assert js.startswith(b'{"a.txt":{"sha256"')
    assert git_input.startswith(b"tree ")
    assert b"\x00" not in js and b"\x00" in git_input
    # A canonical JSON document can never start with git's object header, so the
    # two hash domains are disjoint by construction, not by accident.
    assert not js.startswith(b"tree ")


def test_ordering_alone_does_not_achieve_the_stated_goal():
    """Even a *perfectly* ordered entries_json cannot reach a Git OID."""
    ordered = {name: ENTRIES[name] for name in git_tree.sort_entries(ENTRIES)}
    assert list(ordered) == git_tree.sort_entries(ENTRIES)      # canonical order
    assert git_tree.tree_sha256(ordered) != git_tree.git_tree_oid(ordered)


def test_empty_tree_diverges_too():
    """The degenerate case: no ordering question, yet the hashes still differ."""
    assert git_tree.tree_sha256({}) == hashlib.sha256(b"{}").digest()
    # git's well-known empty sha256 tree:
    assert git_tree.git_tree_oid({}).hex() != git_tree.tree_sha256({}).hex()


@pytest.mark.xfail(
    strict=True,
    reason="SPEC BUG: §1.2 requires tree_sha256 to be computable from canonical "
           "entries_json AND to equal a Git tree OID. sha256(entries_json) can "
           "never equal a git tree oid; the doc needs to say which one wins.",
)
def test_spec_claim_tree_sha256_equals_git_tree_oid():
    """The invariant the document asserts, executed. Cannot hold as written."""
    for entries in (ENTRIES, {}):
        assert git_tree.tree_sha256(entries) == git_tree.git_tree_oid(entries)
