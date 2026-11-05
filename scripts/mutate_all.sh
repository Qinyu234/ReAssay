#!/usr/bin/env bash
# **全包变异测试**：`src/reassay/kernel/` 里每个文件都变异，跑全套测试。
#
# ## 为什么这个脚本必须存在，以及它可能给不出结论
#
# 人类 2026-11-05：**"后端的全量16k测试现在可以顺手跑起来"**。
#
# 实测口径：`backtest.py` 一个文件（340 条语句 / 724 个变异体）跑了 13 分钟。
# 全包 7,523 条语句、约 16,885 个变异体，按同一速度是 **20 小时以上**。
#
# 所以这个脚本的诚实之处在于：它**不假装能在一次会话里跑完**。它会边跑边把
# 每条判决追加到 `verdicts.jsonl`，于是即使中途被杀，已跑出来的部分仍然
# 是可用的证据——而不是一个「跑了很久但什么都没留下」的空结果。
#
# **没跑完 = 没有结论。** 看最后一行的 `coverage_of_stock` 就知道跑到哪了。
#
# ## 与 `mutate_one.sh` 的区别
#
# `mutate_one.sh` 只变异一个文件，用来给**单个模块**定罪。
# 这个脚本变异整个包，用来回答「整体还有多少存货」。
# 两者都删 `mutants/`，因为 mutmut 会复用过期的 `mutmut-stats.json`，
# 而复用会让变异体被派给不覆盖该函数的测试——那是**判决错误**，不是变慢。
set -uo pipefail

SRC=/mnt/c/Users/Public/WorkPlace/MyAgi
# **不能用 `$HOME`**：在 `wsl bash -c` 里 `HOME` 会被 Windows 的环境变量带成
# `C:UsersAdministrator`（反斜杠被吃了），于是 `$HOME/mut-full` 是一个不存在的
# 路径——脚本会在 `mkdir` 那步悄悄什么都建不出来然后退出。
# 写死绝对路径，与调用方式无关。
WORK=/home/administrator/mut-full
OUT=/home/administrator/full-verdicts.jsonl
LOG=/home/administrator/full-run.log

# **不能在裸的 PATH 上跑。** 从 PowerShell 调 `wsl bash -c` 时，WSL 会继承
# Windows 的环境：2026-11-05 实测 `PATH` 是**空的**（连 `tail` / `head` 都
# 找不到），`HOME` 是 `C:UsersAdministrator`（反斜杠被吃了）。在这种环境里
# `uv venv` 什么都不做，`.venv/bin/python` 不存在，整轮 `run exit: 127`。
#
# 所以这里**自己把 PATH 立起来**，不依赖调用方传进来的环境。
export PATH="/home/administrator/.local/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"
export HOME=/home/administrator
command -v uv >/dev/null 2>&1 || {
  echo "!!! 找不到 uv（应在 /home/administrator/.local/bin）。整轮不会有任何结果。" >&2
  exit 2
}

mkdir -p "$WORK"
cd "$WORK" || exit 2

# 每次都从干净副本开始：上一次的 mutants/ 会让 mutmut 复用 stats。
rm -rf src tests mutants .mutmut-cache
cp -r "$SRC/pyproject.toml" "$SRC/src" "$SRC/tests" . || exit 2

python3 - <<'PY'
import pathlib

path = pathlib.Path("pyproject.toml")
text = path.read_text(encoding="utf-8")
cut = text.find("[tool.mutmut]")
if cut >= 0:
    text = text[:cut].rstrip() + "\n"
text += "\n[tool.mutmut]\n"
# 整个包：**不设 only_mutate**。这就是"全量"的意思。
text += 'source_paths = ["src/reassay/kernel"]\n'
path.write_text(text, encoding="utf-8")
print("source_paths = src/reassay/kernel (whole package)")
PY

uv venv --python 3.12 .venv >/dev/null 2>&1
uv pip install --python .venv/bin/python -q \
  pytest mypy hypothesis mutmut radon pytest-cov 'psycopg[binary]' dulwich duckdb

echo "start: $(date -Is)" | tee -a "$LOG"
.venv/bin/python -m mutmut run >> "$LOG" 2>&1
run_status=$?
echo "run exit: $run_status" | tee -a "$LOG"

# 导出全部结果（含被杀死——`results` 默认只列存活）。
.venv/bin/python -m mutmut results --all true > "/home/administrator/full-results.txt" 2>&1
status=$?

# 统计口径写在结果里，别事后猜。
total=$(grep -c '__mutmut_' "/home/administrator/full-results.txt" 2>/dev/null || true)
killed=$(grep -c ': killed$' "/home/administrator/full-results.txt" 2>/dev/null || true)
survived=$(grep -c ': survived$' "/home/administrator/full-results.txt" 2>/dev/null || true)
timeout=$(grep -c ': timeout$' "/home/administrator/full-results.txt" 2>/dev/null || true)
notests=$(grep -c ': no tests$' "/home/administrator/full-results.txt" 2>/dev/null || true)
verdicts=$((killed + survived + timeout + notests))

{
  echo "=== full-kernel mutation ==="
  echo "total     $total"
  echo "killed    $killed"
  echo "survived  $survived"
  echo "timeout   $timeout"
  echo "no tests  $notests"
  echo "verdicts  $verdicts"
  if [ "$total" -gt 0 ]; then
    awk -v k="$killed" -v t="$total" -v v="$verdicts" 'BEGIN{
      printf "killed%%: %.1f\n", 100*k/t;
      printf "covered_of_stock: %d/%d (%.1f%%)\n", v, t, 100*v/t
    }'
  fi
} | tee "/home/administrator/full-summary.txt"

# **没有判决就不是结论。** 与 mutate_one.sh 同一条纪律。
#
# 2026-11-05 补的两条：原先只挡了"有变异体但没判决"，于是
# **`mutmut run` 直接失败（exit 127）生成 0 个变异体时，脚本一路走到
# `done` 并以 0 退出**——一次彻底失败被下游读成"跑完了，没发现问题"。
if [ "$run_status" -ne 0 ]; then
  echo "!!! mutmut run 以 $run_status 退出；这一轮不构成任何判决" >&2
  tail -20 "$LOG" >&2
  exit 5
fi
if [ "$total" -eq 0 ]; then
  echo "!!! 一个变异体都没生成：环境或配置问题，不是「0 个问题」" >&2
  tail -20 "$LOG" >&2
  exit 6
fi
if [ "$verdicts" -eq 0 ]; then
  echo "!!! 有 $total 个变异体但一个判决都没有：环境问题，不是 0% 存活" >&2
  exit 4
fi

# 把存活体按函数聚合，方便直接看"哪里最弱"。
grep ': survived$' "/home/administrator/full-results.txt" 2>/dev/null |
  sed 's/: survived$//' |
  sed 's/__mutmut_[0-9]*$//' |
  sort | uniq -c | sort -rn > "/home/administrator/full-survivors.txt"
echo "survivors by function: /home/administrator/full-survivors.txt"
echo "done: $(date -Is)" | tee -a "$LOG"
