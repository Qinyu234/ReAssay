"""Reference implementation of the canonical Merkle tree-entry ordering.

The DDL law (`docs/engineering/schema_and_contracts.md` §1.2, `file_trees`) says:

    entries_json MUST be emitted with keys sorted by Git's tree-entry rule —
    directories sort AS IF the segment had a trailing '/' (go-git
    treeEntrySortName) — and tree_sha256 is computed over exactly those bytes.

This module is the *independent* oracle the tests compare the spec (and, once a
backend exists, the implementation) against.  It is deliberately a from-scratch
implementation of git's `base_name_compare`, not a wrapper around `git`, so that
the cross-check against a real `git` binary in `test_file_trees_canonical.py`
compares two genuinely independent computations.

Entry model (matches `file_trees.entries_json`)::

    { "<segment>": {"type": "file", "sha256": "<64 hex>", "exec": false} }
    { "<segment>": {"type": "dir",  "tree_sha256": "<64 hex>"} }
"""

from __future__ import annotations

import hashlib
import json
from typing import Any, Mapping

__all__ = [
    "GIT_MODE_FILE",
    "GIT_MODE_EXEC",
    "GIT_MODE_DIR",
    "is_dir",
    "sort_key",
    "sort_entries",
    "canonical_entries_json",
    "tree_sha256",
    "git_tree_payload",
    "git_tree_oid",
]

GIT_MODE_FILE = "100644"
GIT_MODE_EXEC = "100755"
GIT_MODE_DIR = "40000"  # git prints tree modes without the leading zero


def is_dir(entry: Mapping[str, Any]) -> bool:
    return entry["type"] == "dir"


def sort_key(name: str, entry: Mapping[str, Any]) -> bytes:
    """git `base_name_compare` as a plain byte-sort key.

    git compares the two names byte by byte over the common prefix and then, at
    the point where the shorter name ends, substitutes ``'/'`` when that entry
    is a directory and ``'\\0'`` when it is not.  Appending exactly that
    terminator byte and comparing the result byte-wise is equivalent, because a
    tree entry name can never contain ``'/'`` or ``'\\0'``.
    """
    return name.encode("utf-8") + (b"/" if is_dir(entry) else b"\x00")


def sort_entries(entries: Mapping[str, Mapping[str, Any]]) -> list[str]:
    """Entry names in canonical git tree order."""
    return sorted(entries, key=lambda name: sort_key(name, entries[name]))


def canonical_entries_json(entries: Mapping[str, Mapping[str, Any]]) -> str:
    """The exact bytes `entries_json` must hold for ``entries``.

    Top-level keys follow git tree order; inner objects are emitted with sorted
    keys and no insignificant whitespace so the byte string is unique.
    """
    ordered = {name: _canonical_entry(entries[name]) for name in sort_entries(entries)}
    return json.dumps(ordered, sort_keys=False, separators=(",", ":"), ensure_ascii=False)


def _hex(value) -> str:
    """Accept the documented hex-string form, and also tolerate raw digest bytes."""
    if isinstance(value, (bytes, bytearray, memoryview)):
        return bytes(value).hex()
    return str(value)


def _canonical_entry(entry: Mapping[str, Any]) -> dict[str, Any]:
    if is_dir(entry):
        return {"tree_sha256": _hex(entry["tree_sha256"]), "type": "dir"}
    out = {"sha256": _hex(entry["sha256"]), "type": "file"}
    if entry.get("exec"):
        out["exec"] = True
    return out


def tree_sha256(entries: Mapping[str, Mapping[str, Any]]) -> bytes:
    """`file_trees.tree_sha256`: sha256 over the canonical `entries_json` bytes."""
    return hashlib.sha256(canonical_entries_json(entries).encode("utf-8")).digest()


def _git_mode(entry: Mapping[str, Any]) -> str:
    if is_dir(entry):
        return GIT_MODE_DIR
    return GIT_MODE_EXEC if entry.get("exec") else GIT_MODE_FILE


def _git_binary_sha(entry: Mapping[str, Any]) -> bytes:
    return bytes.fromhex(_hex(entry["tree_sha256"] if is_dir(entry) else entry["sha256"]))


def git_tree_payload(entries: Mapping[str, Mapping[str, Any]]) -> bytes:
    """Raw git tree object body: ``<mode> <name>\\0<raw sha>`` per entry, in canonical order."""
    out = bytearray()
    for name in sort_entries(entries):
        entry = entries[name]
        out += _git_mode(entry).encode("ascii")
        out += b" "
        out += name.encode("utf-8")
        out += b"\x00"
        out += _git_binary_sha(entry)
    return bytes(out)


def git_tree_oid(entries: Mapping[str, Mapping[str, Any]], *, algo: str = "sha256") -> bytes:
    """Git tree object id under `algo` object format (`sha256` repos give 32 bytes)."""
    payload = git_tree_payload(entries)
    header = b"tree %d\x00" % len(payload)
    return hashlib.new(algo, header + payload).digest()
