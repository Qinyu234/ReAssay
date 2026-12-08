"""Suite A fixtures: the DDL law, extracted in document order.

Everything here is derived from ``docs/engineering/schema_and_contracts.md`` and nothing
else.  The SQL blocks are extracted in the order they appear in the document
because the document itself declares ordering dependencies (block 0 is the
PRAGMA set, blocks 1..5 declare tables referenced by later blocks, and the
trigger/index block must run last).  The fixture asserts there are exactly
``EXPECTED_BLOCK_COUNT`` blocks so a doc edit cannot silently drop or merge DDL.

Helpers live in ``ddl_support`` (explicitly imported by the tests) rather than
in this module, so nothing here can be shadowed by the RPC suite's conftest.
"""

from __future__ import annotations

import io
import sqlite3

import pytest

from ddl_support import (
    EXPECTED_BLOCK_COUNT,
    World,
    apply_all,
    extract_sql_blocks,
    seed_world,
)


@pytest.fixture(scope="session")
def ddl_blocks(schema_doc) -> list:
    """All ```sql blocks from the DDL law document, in document order."""
    markdown = io.open(schema_doc, encoding="utf-8").read()
    blocks = extract_sql_blocks(markdown)
    assert len(blocks) == EXPECTED_BLOCK_COUNT, (
        f"expected exactly {EXPECTED_BLOCK_COUNT} ```sql blocks in {schema_doc.name}, "
        f"found {len(blocks)} at lines {[b.first_line_no for b in blocks]}. "
        "A doc edit dropped, merged or added DDL: re-pin EXPECTED_BLOCK_COUNT only "
        "after consciously reviewing the contract change."
    )
    for block in blocks:
        assert block.text.strip(), f"DDL block #{block.index} is empty"
    return blocks


@pytest.fixture()
def db(ddl_blocks: list) -> sqlite3.Connection:
    """Fresh in-memory database with the whole DDL law applied, in order.

    ``isolation_level=None`` gives autocommit so single statements behave the way
    the spec's per-statement triggers assume (``RAISE(ABORT)`` surfaces
    immediately); tests that need atomicity open their own transaction.
    """
    con = sqlite3.connect(":memory:", isolation_level=None)
    con.row_factory = sqlite3.Row
    apply_all(con, ddl_blocks)
    try:
        yield con
    finally:
        con.close()


@pytest.fixture()
def world(db: sqlite3.Connection) -> World:
    """A seeded minimally-valid world on a fresh schema."""
    return seed_world(db)
