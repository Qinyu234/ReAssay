#!/usr/bin/env bash
# 显示指定存活变体的 diff。
# 用法: bash scripts/show_mutant.sh Record.append 1 12 13
#       bash scripts/show_mutant.sh Snapshot.from_json all
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
export UV_PROJECT_ENVIRONMENT="${UV_PROJECT_ENVIRONMENT:-/tmp/reassay-wsl-venv}"

FUNC="${1:?用法: show_mutant.sh <函数名，点号分隔> <id...|all>}"
shift
FUNC_MUT="${FUNC//./ǁ}"

if [ "${1:-all}" = "all" ]; then
  IDS=$(uv run mutmut results 2>/dev/null | grep 'survived' | sed 's/^[[:space:]]*//' | grep -F "$FUNC_MUT" | sed 's/.*__mutmut_//' | sed 's/: survived//')
else
  IDS="$*"
fi

for id in $IDS; do
  echo "===== ${FUNC}__mutmut_${id} ====="
  uv run mutmut show "${FUNC_MUT}__mutmut_${id}" 2>/dev/null | grep -E '^[-+][^-+]' | head -3
  echo
done
