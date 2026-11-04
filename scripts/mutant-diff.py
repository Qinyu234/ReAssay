"""把 `mutmut results` 的存活清单**按"改了什么"归组**，而不是按变异体编号。

为什么需要这一步：`mutmut show` 一次只给一个变异体，152 条看下来人是会瞎的，
而且看不出"同一个缺陷被反复生成"。归组之后真实的问题数量通常只有十来个——
那才是要补的测试数。

用法（在 mutmut 的工作目录里跑，那里才有 mutants/ 和 .venv）：

    .venv/bin/python ../scripts/mutant-diff.py ~/one-results.txt [survived|no tests]
"""

from __future__ import annotations

import collections
import pathlib
import sys

#: 运行 `mutmut show` 的那份实现——**必须与生成 mutants/ 的那份是同一个 venv**，
#: 否则变异体编号对不上，会打印出别人的 diff 而看起来毫无破绽。
from mutmut.__main__ import find_mutant, get_diff_for_mutant  # type: ignore[import-not-found]

SOURCES = ("-", "+")


def _changed_lines(diff: str) -> str:
    lines = [
        line.rstrip()
        for line in diff.splitlines()
        if line[:1] in SOURCES and not line.startswith(("+++", "---"))
    ]
    return " | ".join(line.strip() for line in lines)


def main(argv: list[str]) -> int:
    if len(argv) < 2:
        print(__doc__, file=sys.stderr)
        return 2
    path = pathlib.Path(argv[1]).expanduser()
    wanted = argv[2] if len(argv) > 2 else "survived"
    suffix = f": {wanted}"

    groups: dict[str, list[str]] = collections.defaultdict(list)
    for raw in path.read_text(encoding="utf-8").splitlines():
        name = raw.strip()
        if not name.endswith(suffix):
            continue
        name = name[: -len(suffix)]
        mutant = find_mutant(name)
        groups[_changed_lines(get_diff_for_mutant(name, path=mutant.path))].append(name)

    total = 0
    for change, names in sorted(groups.items(), key=lambda item: -len(item[1])):
        total += len(names)
        print(f"{len(names):3d}  {change}")
        print(f"     e.g. {names[0]}")
    print(f"\n{total} mutants / {len(groups)} distinct changes")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
