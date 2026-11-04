#!/usr/bin/env bash
# 在 WSL 里准备并跑 mutmut。**不在挂载盘上动任何东西。**
# 用法： bash mutate.sh [--run]
set -uo pipefail

SRC=/mnt/c/Users/Public/WorkPlace/MyAgi
WORK=$HOME/mut-run

if [ "${1:-}" = "--clean" ] || [ ! -d "$WORK/src" ]; then
  rm -rf "$WORK"
  mkdir -p "$WORK"
  cp -r "$SRC/pyproject.toml" "$SRC/src" "$SRC/tests" "$WORK/"
fi

cd "$WORK"

# 每次全量重建：半途被杀会留下 0 字节源文件，那是环境坏了，不是变异体活了。
rm -rf mutants .mutmut-cache

python3 - <<'PY'
import pathlib

path = pathlib.Path("pyproject.toml")
text = path.read_text(encoding="utf-8")
cut = text.find("[tool.mutmut]")
if cut >= 0:
    text = text[:cut].rstrip() + "\n"

# **整个包**：单列文件会让相对导入找不到兄弟模块。
# 16,885 个变异体跑不完，所以另配一个"只看这几个函数"的过滤（见下）。
text += "\n[tool.mutmut]\n"
text += 'source_paths = ["src/reassay/kernel"]\n'
text += "pytest_add_cli_args_test_selection = [\n"
for name in [
    "test_kernel_backtest.py",
    "test_kernel_backtest_modes.py",
    "test_kernel_backtest_branches.py",
    "test_kernel_fork_branches.py",
    "test_kernel_emitter.py",
    "test_kernel_repos.py",
    "test_fuzz_properties.py",
]:
    text += f'    "tests/{name}",\n'
text += "]\n"
path.write_text(text, encoding="utf-8")
print("scope:", "src/reassay/kernel (whole package)")
PY

if [ ! -x .venv/bin/python ]; then
  uv venv --python 3.12 .venv >/dev/null
  uv pip install --python .venv/bin/python -q \
    pytest mypy hypothesis mutmut radon pytest-cov 'psycopg[binary]' dulwich duckdb
fi

echo "mutants generated:"
.venv/bin/python -m mutmut run --help >/dev/null 2>&1 || true

# 先只做"生成 + 收集统计"，确认环境是好的。
.venv/bin/python -m mutmut run --no-progress > /tmp/mut.log 2>&1
status=$?
echo "run exit: $status"
.venv/bin/python -m mutmut results > /tmp/mut-results.txt 2>&1
bash "$(dirname "$0")/mutation-summary.sh" /tmp/mut-results.txt /tmp/mut.log
exit 0
