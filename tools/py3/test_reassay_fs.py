import tempfile

import reassay_fs as ra


def _ws():
    return ra.Workspace(tempfile.mkdtemp())


def test_capability_deny_blocks_write():
    ws = _ws()
    ws.write_bytes("a.txt", b"x")
    try:
        ra.execute(ws, ra.Command("write", path="a.txt", content=b"y"), policy=ra.deny_all)
        raise AssertionError("should have denied")
    except PermissionError:
        pass
    assert ws.read_bytes("a.txt") == b"x"


def test_execute_returns_inverse_and_applies():
    ws = _ws()
    inv = ra.execute(ws, ra.Command("write", path="b.txt", content=b"hi"))
    assert ws.read_bytes("b.txt") == b"hi"
    assert inv.kind == "delete_path"


def test_inverse_round_trip_delete_restore():
    ws = _ws()
    ws.write_bytes("c.txt", b"orig")
    inv = ra.execute(ws, ra.Command("delete_path", path="c.txt"))
    assert not ws.exists_file("c.txt")
    ra.apply(ws, inv)
    assert ws.read_bytes("c.txt") == b"orig"


def test_transform_rewrites_stdlib_calls():
    src = (
        "import os\n"
        "os.remove('x.txt')\n"
        "from pathlib import Path\n"
        "Path('y.txt').write_text('hello')\n"
    )
    out = ra.transform_source(src)
    assert "_ra.checked_remove(" in out
    assert "_ra.checked_write_text(" in out
    compile(out, "<t>", "exec")


def test_run_checked_performs_op():
    ws = _ws()
    script = "from pathlib import Path\nPath('z.txt').write_text('done')\n"
    ra.run_checked(script, ws)
    assert ws.read_bytes("z.txt") == b"done"


if __name__ == "__main__":
    test_capability_deny_blocks_write()
    test_execute_returns_inverse_and_applies()
    test_inverse_round_trip_delete_restore()
    test_transform_rewrites_stdlib_calls()
    test_run_checked_performs_op()
    print("py3 shim tests passed")
