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
text += f'source_paths = ["{target}"]\n'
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
.venv/bin/python -m mutmut results > /tmp/one-results.txt 2>&1
bash "$HOME/mutation-summary.sh" /tmp/one-results.txt /tmp/one.log
