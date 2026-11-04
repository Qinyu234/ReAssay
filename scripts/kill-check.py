"""把指定的变异体**逐个重新应用**，确认新写的用例真的会红。

## 为什么要有这一步

`mutmut run` 跑一轮要十几分钟。补完测试直接重跑一遍当然能得到新数字，
但**如果新用例其实杀不死那一类变异体**，你会在一轮之后才知道，而且分不清
"是这条用例没用"还是"那一类变异体本质等价"。

所以先做一次**定向验证**：把存活清单里的变异体逐个打到源码上、跑这一份用例、
看它是否变红。红 = 这条用例真的盯住了它；绿 = 还需要改测试或者标注等价。

用法（在 mutmut 工作目录里跑，那里才有 mutants/ 与 .venv）::

    .venv/bin/python ../scripts/kill-check.py ~/one-results.txt ""
"""

from __future__ import annotations

import pathlib
import subprocess
import sys

from mutmut.__main__ import apply_mutant, find_mutant  # type: ignore[import-not-found]

ROOT = pathlib.Path.cwd()


def _source_path(name: str) -> pathlib.Path:
    return ROOT / find_mutant(name).path


def _run(tests: list[str]) -> tuple[int, str]:
    completed = subprocess.run(
        [".venv/bin/python", "-m", "pytest", "-q", "-x", "-p", "no:cacheprovider", *tests],
        capture_output=True,
        text=True,
        cwd=ROOT,
    )
    return completed.returncode, completed.stdout + completed.stderr


def main(argv: list[str]) -> int:
    if len(argv) < 2:
        print(__doc__, file=sys.stderr)
        return 2
    listing = pathlib.Path(argv[1]).expanduser()
    tests = argv[2:] or ["tests/test_kernel_backtest_survivors.py"]
    suffix = ": survived"

    names = [
        line[: -len(suffix)].strip()
        for line in listing.read_text(encoding="utf-8").splitlines()
        if line.strip().endswith(suffix)
    ]
    sources = {_source_path(name) for name in names}
    originals = {path: path.read_bytes() for path in sources}

    killed: list[str] = []
    alive: list[str] = []
    try:
        for name in names:
            path = _source_path(name)
            path.write_bytes(originals[path])
            apply_mutant(name)
            code, out = _run(tests)
            if code == 0:
                alive.append(name)
                print(f"ALIVE  {name}")
            else:
                killed.append(name)
    finally:
        for path, data in originals.items():
            path.write_bytes(data)

    print(f"\nkilled {len(killed)} / {len(names)}  alive {len(alive)}")
    for name in alive:
        print("  still alive:", name)
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
