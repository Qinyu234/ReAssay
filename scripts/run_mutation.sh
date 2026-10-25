#!/usr/bin/env bash
# 半自动测试流程：fuzz → 环复杂度 → mutation。
#
# 用户 2026-10-25 定的三条：
#   "mutmut，survival agent 裁决，默认是报错。"
#   "fuzz 必备"
#   "mut 保证环都测试到。"
#
# 确认后的判决：只要有存活变体就红，agent 只是解释。
#
# 必须在 WSL / Linux 下跑：
#   mutmut 3.x 不支持原生 Windows（mutmut issue #397），
#   在 PowerShell 里直接 exit 1 并打印 "please use the WSL"。
#
# 用法：  bash scripts/run_mutation.sh
# 或在 PowerShell 里：  scripts\test.cmd mut
set -uo pipefail

cd "$(dirname "$0")/.." || exit 1

PY="${PY:-uv run}"
FAIL=0

echo "=============================================================="
echo " 1/3  fuzzing（用户：'fuzz 必备'）"
echo "=============================================================="
$PY pytest -q tests/test_fuzz_properties.py || FAIL=1

echo
echo "=============================================================="
echo " 2/3  环形复杂度（用户：'mut 保证环都测试到'）"
echo "=============================================================="
$PY python scripts/mutation_scope.py | head -30
echo
echo "注意：复杂度数字在这里是排序依据，不是判决。"
echo "      判决由第 3 步的存活变体给出。"

echo
echo "=============================================================="
echo " 3/3  mutation（用户：'只要有存活变体就红'）"
echo "=============================================================="
$PY mutmut run 2>/dev/null | tail -3

RESULTS="$($PY mutmut results 2>/dev/null)"
TOTAL="$(echo "$RESULTS" | grep -c '__mutmut_')"
SURVIVED="$(echo "$RESULTS" | grep -c ': survived')"
NOTESTS="$(echo "$RESULTS" | grep -c ': no tests')"
TIMEOUT="$(echo "$RESULTS" | grep -c ': timeout')"

echo
echo "--------------------------------------------------------------"
printf ' 变体总数      : %s\n' "$TOTAL"
printf ' 存活          : %s\n' "$SURVIVED"
printf ' 无测试覆盖    : %s\n' "$NOTESTS"
printf ' 超时          : %s\n' "$TIMEOUT"
echo "--------------------------------------------------------------"

if [ "$SURVIVED" -gt 0 ]; then
  echo
  echo "判决: 红 —— 有 $SURVIVED 个存活变体。"
  echo
  echo "用户 2026-10-25：'只要有存活变体就红，agent 只是解释。'"
  echo "所以下面这些**不会**因为被解释过而变绿。"
  echo
  echo "存活清单（按函数分组）:"
  echo "$RESULTS" | grep ': survived' | sed 's/: survived//' |
    sed 's/__mutmut_[0-9]*//' | sort | uniq -c | sort -rn
  echo
  echo "下一步：把存活变体交给 agent 裁决。它必须给出**反例搜索过程**。"
  echo "结论记进 docs/testing/mutation-survivors.md，但判决不变。"
  exit 1
fi

if [ "$TIMEOUT" -gt 0 ]; then
  echo "判决: 红 —— 有 $TIMEOUT 个超时变体（未判定，不能算通过）。"
  exit 1
fi

echo "判决: 绿 —— 无存活变体。"
exit "$FAIL"
