#!/usr/bin/env bash
# 收窄范围的变异测试：**只变异一个文件，只跑它的测试**。
#
# 为什么收窄：整个 `kernel/` 包有 16,885 个变异体，实测 10 分钟连一轮都跑不完。
# 而"跑不完"不构成任何判决——所以要么给一个能跑完的范围，要么不给结论。
#
# 用法：
#   bash mutate_one.sh src/reassay/kernel/backtest.py tests/test_kernel_backtest.py [...]
set -uo pipefail

SRC=/mnt/c/Users/Public/WorkPlace/MyAgi
WORK=$HOME/mut-one
TARGET="${1:?用法: mutate_one.sh <源文件> <测试文件...>}"
shift
TESTS=("$@")

rm -rf "$WORK"
mkdir -p "$WORK"
cp -r "$SRC/pyproject.toml" "$SRC/src" "$SRC/tests" "$WORK/"
cd "$WORK"

python3 - "$TARGET" "${TESTS[@]}" <<'PY'
import pathlib
import sys

target = sys.argv[1]
tests = sys.argv[2:]
path = pathlib.Path("pyproject.toml")
text = path.read_text(encoding="utf-8")
cut = text.find("[tool.mutmut]")
if cut >= 0:
    text = text[:cut].rstrip() + "\n"
text += "\n[tool.mutmut]\n"
# **必须给整个包，不能只给那一个文件。**
# 只写 `backtest.py` 时 mutmut 只把这一份拷进 mutants/，而 backtest.py 引了
# `command` / `commands` / `emitter` / `fork` / `grants` / `interface` / `persist` /
# `session` / `state` / `tasks` / `tick` / `timeline`——于是每个变异体都在**收集阶段**
# 崩成 ModuleNotFoundError，724 个变异体全成 "not checked"。那不是"测试没杀死",
# 是**测试根本没跑**，而结果会被读成 0% 杀死率。
# 过滤靠 `--paths-to-mutate`（见下），不靠缩小 source_paths。
text += 'source_paths = ["src/reassay/kernel"]\n'
# 真正的过滤放在这里：`only_mutate` 只让这一个文件产生变异体，
# 而 `source_paths` 仍然指向整个包，所以 mutants/ 里有全部兄弟模块。
text += f'only_mutate = ["{target}"]\n'
text += "pytest_add_cli_args_test_selection = [\n"
for name in tests:
    text += f'    "{name}",\n'
text += "]\n"
path.write_text(text, encoding="utf-8")
print("target:", target)
print("tests :", tests)
PY

uv venv --python 3.12 .venv >/dev/null 2>&1
uv pip install --python .venv/bin/python -q \
  pytest mypy hypothesis mutmut radon pytest-cov 'psycopg[binary]' dulwich duckdb

rm -rf mutants .mutmut-cache
.venv/bin/python -m mutmut run > /tmp/one.log 2>&1
echo "run exit: $?"
.venv/bin/python -m mutmut results --all true > /tmp/one-results.txt 2>&1
bash "$HOME/mutation-summary.sh" "$WORK" /tmp/one-results.txt

# 变异体是**先按测试能不能跑**筛一遍的：如果每条判决都是 "not checked"，
# 说明每个变异体都死在同一个收集错误上（典型是相对导入缺兄弟模块）。
# 判据用**汇总里的判决总数**，不能用 log 里的 "N passed"——mutmut 正常跑完时
# 根本不打印 pytest 的统计行，拿它当闸门只会把好结果误判成环境问题。
verdicts=$(grep -c ': killed$\|: survived$\|: timeout$\|: no tests$' /tmp/one-results.txt 2>/dev/null || true)
if [ "${verdicts:-0}" -eq 0 ]; then
  echo >&2
  echo "!!! 没有一个变异体拿到判决——这是环境问题，不是 0% 杀死率" >&2
  grep -m3 -A5 "ERROR\|ModuleNotFoundError\|ImportError" /tmp/one.log >&2
  exit 4
fi
