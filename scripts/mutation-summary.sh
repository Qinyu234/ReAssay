#!/usr/bin/env bash
# 汇总 mutmut 的全部结果（**含被杀死**）。
#
# 注意：`mutmut results` **默认只列存活与无测试**，被杀死的缺席。
# 用 `--all true` 才是完整清单——否则"总数变少"会被误读成"变异体变少了"。
set -uo pipefail

WORK="${1:-$HOME/mut-one}"
OUT="${2:-/tmp/all-results.txt}"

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
