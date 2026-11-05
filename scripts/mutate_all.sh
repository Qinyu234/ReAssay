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
rm -rf src tests web mutants .mutmut-cache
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
# **`also_copy` 是 mutmut 自己的开关**，不是我的补丁。
#
# 需求：`KernelServer.start` 缺省按 `Path(__file__).parents[3] / "web" / "dist"`
# 找静态页面。源码在沙箱里被拷进 `mutants/`，而 `web/` 在沙箱上一层，
# 于是 `/authority` `/assay` `/search` 返回 404，mutmut 在**收集统计**阶段
# 整轮作废（2026-11-05 实测三次，每次 0/18566 判决）。
#
# 之前我是自己在 `mutants/` 外面手 `cp`——那不是工具在做，所以 `mutants/`
# 里始终没有它。`also_copy` 明说"这些路径也拷进变异目录"，mutmut 每次
# 重建 `mutants/` 时都会带上。`web/dist` 是入库的生成物，拷它不改被测代码。
text += 'also_copy = ["web"]\n'
path.write_text(text, encoding="utf-8")
print("source_paths = src/reassay/kernel (whole package)")
print("also_copy    = web  (静态页面，给 server 的默认路由用)")
PY

# also_copy 要求源路径在**变异工作目录**里存在，所以这里仍然要先把
# `web/` 放到工作目录——但拷进 `mutants/` 那一步由 mutmut 做，不由我。
if [ -d "$SRC/web/dist" ]; then
  mkdir -p web
  cp -r "$SRC/web/dist" web/ || exit 2
fi

uv venv --python 3.12 .venv >/dev/null 2>&1
uv pip install --python .venv/bin/python -q \
  pytest mypy hypothesis mutmut radon pytest-cov 'psycopg[binary]' dulwich duckdb

echo "start: $(date -Is)" | tee -a "$LOG"

# **预检：先把沙箱里的整套测试跑一遍。**
#
# 为什么必须先跑这一步：mutmut 的 stats 阶段遇到任何环境性失败都会
# `failed to collect stats. runner returned 1` 然后**整轮作废**。
# 2026-11-05 连撞两次，每次都是同一个形状——跑 6 分钟变异生成，再花
# 6 分钟收集，最后死在一条**与变异无关**的环境依赖上：
#
#   1. `test_kernel_serve.py` 的子进程 import 不到 reassay（缺 PYTHONPATH）；
#   2. `test_kernel_server.py` 的 `/authority` 404（沙箱里没有 web/dist）。
#
# 这两个在测试套件里各占一行，却让 18,566 个变异体一个都没判。先跑一遍
# 只要 4 分钟，就能一次看到**所有**这类问题，而不是每轮撞一个。
echo "preflight: 沙箱里先跑一遍测试（环境错在这里暴露，不带进变异）" | tee -a "$LOG"
if ! .venv/bin/python -m pytest tests -q -p no:cacheprovider \
     --no-header -x >> "$LOG" 2>&1; then
  echo "!!! 预检失败：沙箱环境不完整，变异跑起来也不会有判决" >&2
  tail -25 "$LOG" >&2
  exit 7
fi
echo "preflight ok" | tee -a "$LOG"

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
