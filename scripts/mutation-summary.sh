#!/usr/bin/env bash
# 汇总 mutmut 的全部结果（**含被杀死**）。
#
# 注意：`mutmut results` **默认只列存活与无测试**，被杀死的缺席。
# 用 `--all true` 才是完整清单——否则"总数变少"会被误读成"变异体变少了"。
set -uo pipefail

# 参数顺序是 **(工作目录, 结果文件)**。mutate_one.sh 调用时把
# `/tmp/one-results.txt /tmp/one.log` 两个**文件**一起传进来，第二个被当成
# 输出路径、第一个被当成工作目录——于是 `cd` 到一个文件上失败，summarize 在
# 空结果上照跑，打出 "killed 0 / survived 0 / total 724" 这种自相矛盾的结论。
# 变异体总数非零却没有一条判决，只可能是**汇总这一步坏了**，不是测试杀光了。
# 所以这里对任何"不像目录"的入参直接拒跑，而不是算出 0% 交差。
WORK="${1:-$HOME/mut-one}"
OUT="${2:-/tmp/all-results.txt}"

if [ ! -d "$WORK" ]; then
  echo "mutation-summary: 工作目录不存在或不是目录：$WORK" >&2
  exit 2
fi

cd "$WORK"
.venv/bin/python -m mutmut results --all true > "$OUT" 2>&1

count() { grep -c ": $1$" "$OUT" 2>/dev/null || true; }

killed=$(count killed)
survived=$(count survived)
timeout=$(count timeout)
no_tests=$(count "no tests")
total=$(grep -c '__mutmut_' "$OUT" 2>/dev/null || true)

echo "=== counts ==="
printf '%-10s %s\n' killed "$killed" survived "$survived" timeout "$timeout" \
  no-tests "$no_tests" total "$total"

if [ "$total" -gt 0 ]; then
  killed_pct=$(awk -v k="$killed" -v t="$total" 'BEGIN{printf "%.1f", 100*k/t}')
  echo "killed%: $killed_pct"
fi

# 判决自洽性：mutmut 为每个变异体给且只给一个状态。总数有了、状态一个没有，
# 说明 `results` 没跑成（缓存缺失、进程中途被杀），此时任何百分比都是噪声。
verdicts=$((killed + survived + timeout + no_tests))
if [ "$total" -gt 0 ] && [ "$verdicts" -eq 0 ]; then
  echo
  echo "!!! 无判决：$total 个变异体但一个状态都没有——results 没跑成，不是 0% 存活" >&2
  exit 3
fi

echo
echo "=== survived (by function) ==="
grep ": survived$" "$OUT" 2>/dev/null |
  sed 's/: survived$//' |
  sed 's/__mutmut_[0-9]*$//' |
  sort | uniq -c | sort -rn | head -30

echo
echo "=== no tests (by function) ==="
grep ": no tests$" "$OUT" 2>/dev/null |
  sed 's/: no tests$//' |
  sed 's/__mutmut_[0-9]*$//' |
  sort | uniq -c | sort -rn | head -10
