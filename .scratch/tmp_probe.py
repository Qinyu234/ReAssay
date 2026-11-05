"""pytest 的 base temp 落在哪里、能不能真的用完就删。

背景（2026-11-05）：本机系统 TEMP 建不了目录，`tempfile.gettempdir()` 退到
「当前工作目录」，于是仓库根堆积了 1,261 个 `tmp<8位>` 和 `pytest-of-Administrator`。

注意 `tests/conftest.py` 的 `_base_temp` 会改 `tempfile.tempdir`，所以在 pytest
里探到的不是裸解释器的行为——本脚本用 `subprocess` 起一个干净的子进程来测。

跑法（必须由 `scripts/run_tests.ps1` 调用，或者手工设好 TMP/TEMP）：
    .venv\\Scripts\\python.exe .scratch\\tmp_probe.py
"""

from __future__ import annotations

import os
import stat
import subprocess
import sys
import tempfile
from pathlib import Path


def probe(cwd: Path) -> int:
    env = {**os.environ}
    env["TMP"] = str(cwd / "myagi-tmp-Administrator")
    Path(env["TMP"]).mkdir(parents=True, exist_ok=True)

    child = subprocess.run(
        [sys.executable, "-c", "import tempfile; print(tempfile.gettempdir())"],
        env=env,
        capture_output=True,
        text=True,
    )
    resolved = child.stdout.strip()
    print(f"gettempdir() -> {resolved}")

    in_repo = Path(resolved) == cwd.resolve()
    print(f"落在仓库根 = {in_repo}")

    # pytest 的自清理用的是自己那份 rmtree(onerror=chmod)，这里验一下真实语义：
    # 只读文件会让 shutil.rmtree 直接抛，pytest 是否兜住要看它自己的实现。
    probe_dir = Path(resolved) / "rmtree-check"
    probe_dir.mkdir()

    victim = probe_dir / "ro.txt"
    victim.write_text("x")
    os.chmod(victim, stat.S_IREAD)
    try:
        import shutil

        shutil.rmtree(probe_dir)
        print("shutil.rmtree 越过只读文件: OK")
    except PermissionError:
        print("shutil.rmtree 越过只读文件: PermissionError（pytest 用 onerror 兜住）")
        victim.chmod(stat.S_IWRITE)
        probe_dir.joinpath("ro.txt").unlink()
        probe_dir.rmdir()

    return 1 if in_repo else 0


if __name__ == "__main__":
    raise SystemExit(probe(Path.cwd()))
