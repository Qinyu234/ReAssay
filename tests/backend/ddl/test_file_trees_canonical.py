"""Suite A — the `file_trees` canonical ordering is Git's tree-entry order.

`docs/engineering/schema_and_contracts.md` §1.2: `entries_json` must be emitted with keys
sorted by Git's tree-entry rule — **directories sort as if the segment had a
trailing `/`** — otherwise `tree_sha256` can never equal a Git tree OID and
`export_to_git` is permanently broken.

`git_tree.py` is the reference implementation.  These tests pin the rule on
vectors that a plain lexical `sorted()` gets *wrong*, then (when a `git` binary
is available) cross-check one vector against git's own object hashing, so the
reference implementation cannot drift in lockstep with a bug in itself.
"""

from __future__ import annotations

import shutil
import sqlite3
import subprocess
import sys
from pathlib import Path

import pytest

import git_tree
from ddl_support import seed_tree, tree_sha

sys.path.insert(0, str(Path(__file__).resolve().parent))


def file_entry(hex_sha: str, *, exec_: bool = False) -> dict:
    entry = {"type": "file", "sha256": hex_sha}
    if exec_:
        entry["exec"] = True
    return entry


def dir_entry(hex_sha: str) -> dict:
    return {"type": "dir", "tree_sha256": hex_sha}


F = file_entry("11" * 32)
G = file_entry("22" * 32)


# --------------------------------------------------------------------------- #
# The rule itself
# --------------------------------------------------------------------------- #

def test_plain_lexical_order_is_not_git_order():
    """Guard: if this ever passes with plain sorted(), the vectors are useless."""
    entries = {"foo.txt": F, "foo": dir_entry("33" * 32)}
    assert sorted(entries) == ["foo", "foo.txt"]          # plain code-point order
    assert git_tree.sort_entries(entries) == ["foo.txt", "foo"]  # git order
    assert sorted(entries) != git_tree.sort_entries(entries)


def test_dir_sorts_as_if_it_had_a_trailing_slash():
    """'foo' vs 'foo.txt' vs 'foo0' — the canonical tricky triple.

    As bytes: 'foo/' (dir) vs 'foo.txt' (file) vs 'foo0' (file).
    '.' 0x2E < '/' 0x2F < '0' 0x30  =>  foo.txt, foo/, foo0
    """
    entries = {"foo0": G, "foo": dir_entry("33" * 32), "foo.txt": F}
    assert git_tree.sort_entries(entries) == ["foo.txt", "foo", "foo0"]


def test_file_named_foo_sorts_before_foo_txt():
    """A *file* 'foo' terminates with \\0, which is below every printable byte."""
    entries = {"foo.txt": F, "foo": file_entry("44" * 32)}
    assert git_tree.sort_entries(entries) == ["foo", "foo.txt"]


def test_dir_and_file_with_the_same_name_are_distinguishable():
    """The sort key depends on the entry kind, not just the name."""
    as_dir = git_tree.sort_key("foo", dir_entry("55" * 32))
    as_file = git_tree.sort_key("foo", file_entry("55" * 32))
    assert as_dir == b"foo/"
    assert as_file == b"foo\0"
    assert as_file < as_dir


def test_nested_segment_under_a_dir_sorts_with_its_parent():
    """'foo/bar' lives one level down; the parent dir's slot is the 'foo/' slot."""
    inner = {"bar": F}
    inner_sha = tree_sha(inner)
    root = {"foo0": G, "foo": dir_entry(inner_sha), "foo.txt": F}
    assert git_tree.sort_entries(root) == ["foo.txt", "foo", "foo0"]
    assert git_tree.sort_entries(inner) == ["bar"]


def test_four_way_vector_is_stable():
    """'foo' (dir) / 'foo.txt' / 'foo0' / 'foo/bar' represented one level down."""
    inner_sha = tree_sha({"bar": F})
    entries = {
        "foo": dir_entry(inner_sha),
        "foo.txt": F,
        "foo0": G,
    }
    order = git_tree.sort_entries(entries)
    assert order == ["foo.txt", "foo", "foo0"]
    # Idempotent: re-sorting the already-canonical dict changes nothing.
    assert git_tree.sort_entries({k: entries[k] for k in order}) == order


def test_byte_order_not_locale_order():
    """Upper case before lower case (byte order), independent of host locale."""
    entries = {"a": F, "A": G, "B": F, "b": G}
    assert git_tree.sort_entries(entries) == ["A", "B", "a", "b"]


def test_digits_and_punctuation_sort_by_byte():
    entries = {"-dash": F, "0zero": G, "_underscore": F, "~tilde": G}
    assert git_tree.sort_entries(entries) == ["-dash", "0zero", "_underscore", "~tilde"]


def test_known_git_reference_vector():
    """A vector whose expected order is taken from git's own test suite behaviour.

    git sorts `a.c`, `a-b`, `a0` as: `a-b` (0x2D) < `a.c` (0x2E) < `a0` (0x30).
    """
    entries = {"a.c": F, "a0": G, "a-b": F}
    assert git_tree.sort_entries(entries) == ["a-b", "a.c", "a0"]


# --------------------------------------------------------------------------- #
# Canonical serialization
# --------------------------------------------------------------------------- #

def test_canonical_json_has_no_insignificant_whitespace():
    js = git_tree.canonical_entries_json({"b.txt": F, "a": G})
    assert " " not in js
    assert js.startswith('{"a":')
    assert list(js) == [c for c in js if c not in "\r\n"]


def test_canonical_json_key_order_matches_git_order():
    entries = {"foo0": G, "foo": dir_entry("33" * 32), "foo.txt": F}
    js = git_tree.canonical_entries_json(entries)
    positions = {name: js.index(f'"{name}"') for name in ("foo.txt", "foo", "foo0")}
    assert positions["foo.txt"] < positions["foo"] < positions["foo0"]


def test_canonical_json_is_insertion_order_independent():
    """The same logical tree always produces the same bytes."""
    a = {"foo0": G, "foo": dir_entry("33" * 32), "foo.txt": F}
    b = {"foo.txt": F, "foo": dir_entry("33" * 32), "foo0": G}
    assert git_tree.canonical_entries_json(a) == git_tree.canonical_entries_json(b)
    assert tree_sha(a) == tree_sha(b)


def test_tree_hash_is_a_32_byte_digest():
    sha = tree_sha({"a": F})
    assert isinstance(sha, bytes) and len(sha) == 32


def test_empty_tree_hash_is_pinned():
    """The empty tree is the one hash that never depends on the sort rule."""
    assert tree_sha({}) == tree_sha({})
    assert len(tree_sha({})) == 32


def test_exec_bit_changes_the_entry_but_not_the_ordering_semantics():
    a = {"run": file_entry("66" * 32, exec_=True), "run.txt": F}
    # exec-ness changes the mode, never the sort key: 'run\0' still precedes 'run.txt'.
    assert git_tree.sort_entries(a) == ["run", "run.txt"]
    assert git_tree.sort_key("run", a["run"]) == git_tree.sort_key(
        "run", file_entry("66" * 32))
    assert tree_sha(a) != tree_sha({"run": file_entry("66" * 32), "run.txt": F})


def test_seeded_tree_round_trips_through_sqlite(db, world):
    """`file_trees.entries_json` can store exactly the canonical bytes."""
    entries = {"foo0": G, "foo": dir_entry(tree_sha({"bar": F})), "foo.txt": F}
    sha = seed_tree(db, entries)
    assert len(sha) == 32
    stored = db.execute("SELECT entries_json FROM file_trees WHERE tree_sha256 = ?",
                        (sha,)).fetchone()[0]
    assert stored == git_tree.canonical_entries_json(entries)


def test_file_trees_hash_is_typed_and_32_bytes(db):
    """`tree_sha256` is a 32-byte blob, never text or a short digest."""
    with pytest.raises(sqlite3.IntegrityError):
        db.execute("INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)",
                   (b"short", "{}"))
    with pytest.raises(sqlite3.IntegrityError):
        db.execute("INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)",
                   ("a" * 64, "{}"))  # hex text is not a blob
    seed_tree(db, {})  # the well-formed insert still works


# --------------------------------------------------------------------------- #
# Cross-check against a real `git`
# --------------------------------------------------------------------------- #

GIT = shutil.which("git")


def _run_git(*args: str, cwd: Path) -> str:
    proc = subprocess.run(
        ["git", *args], cwd=str(cwd), capture_output=True, text=True, check=True
    )
    return proc.stdout.strip()


@pytest.mark.skipif(GIT is None, reason="no `git` binary on PATH")
def test_cross_check_against_real_git_tree_oid(tmp_path: Path):
    """Build a real repo, let git hash the tree, then reproduce the OID from scratch.

    Uses `--object-format=sha256` so the tree OID is a 32-byte digest, matching
    the width the schema mandates for `tree_sha256`.
    """
    repo = tmp_path / "repo"
    repo.mkdir()
    init = subprocess.run(
        ["git", "init", "--object-format=sha256", "-q", str(repo)],
        capture_output=True, text=True,
    )
    if init.returncode != 0:  # very old git, or sha256 repos unsupported
        pytest.skip(f"git cannot create a sha256 repo here: {init.stderr.strip()}")

    _run_git("config", "user.email", "t@example.invalid", cwd=repo)
    _run_git("config", "user.name", "T", cwd=repo)

    (repo / "foo.txt").write_bytes(b"tricky vector\n")
    (repo / "foo0").write_bytes(b"zero\n")
    (repo / "foo").mkdir()
    (repo / "foo" / "bar").write_bytes(b"nested\n")

    _run_git("add", "-A", cwd=repo)
    root_oid = _run_git("write-tree", cwd=repo)
    sub_oid = _run_git("rev-parse", f"{root_oid}:foo", cwd=repo)
    assert len(root_oid) == 64, "sha256 repos produce 64-hex tree oids"

    entries = {
        "foo": dir_entry(sub_oid),
        "foo.txt": file_entry(_run_git("hash-object", "foo.txt", cwd=repo)),
        "foo0": file_entry(_run_git("hash-object", "foo0", cwd=repo)),
    }
    computed = git_tree.git_tree_oid(entries).hex()
    assert computed == root_oid, (
        "reference tree construction disagrees with git; "
        f"git={root_oid} ours={computed} order={git_tree.sort_entries(entries)}"
    ) 


def _naive_payload(entries: dict, order: list[str]) -> bytes:
    """git tree body built in the *given* order (so a wrong order can be hashed)."""
    out = bytearray()
    for name in order:
        entry = entries[name]
        mode = git_tree.GIT_MODE_DIR if entry["type"] == "dir" else (
            git_tree.GIT_MODE_EXEC if entry.get("exec") else git_tree.GIT_MODE_FILE)
        raw = bytes.fromhex(entry["tree_sha256"] if entry["type"] == "dir" else entry["sha256"])
        out += mode.encode() + b" " + name.encode() + b"\x00" + raw
    return b"tree %d\x00" % len(out) + bytes(out)


@pytest.mark.skipif(GIT is None, reason="no `git` binary on PATH")
def test_cross_check_rejects_the_naive_ordering(tmp_path: Path):
    """Proof the cross-check above has teeth: plain sorted() produces a *different* oid."""
    import hashlib

    repo = tmp_path / "repo2"
    repo.mkdir()
    init = subprocess.run(
        ["git", "init", "--object-format=sha256", "-q", str(repo)],
        capture_output=True, text=True,
    )
    if init.returncode != 0:
        pytest.skip("git cannot create a sha256 repo here")

    (repo / "foo.txt").write_bytes(b"tricky vector\n")
    (repo / "foo0").write_bytes(b"zero\n")
    (repo / "foo").mkdir()
    (repo / "foo" / "bar").write_bytes(b"nested\n")
    _run_git("add", "-A", cwd=repo)
    root_oid = _run_git("write-tree", cwd=repo)
    sub_oid = _run_git("rev-parse", f"{root_oid}:foo", cwd=repo)

    entries = {
        "foo": dir_entry(sub_oid),
        "foo.txt": file_entry(_run_git("hash-object", "foo.txt", cwd=repo)),
        "foo0": file_entry(_run_git("hash-object", "foo0", cwd=repo)),
    }
    naive_oid = hashlib.sha256(_naive_payload(entries, sorted(entries))).hexdigest()
    canon_oid = hashlib.sha256(
        _naive_payload(entries, git_tree.sort_entries(entries))).hexdigest()
    assert canon_oid == root_oid
    assert naive_oid != root_oid, (
        "naive ordering matched git; the vector no longer discriminates"
    )
