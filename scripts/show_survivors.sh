#!/usr/bin/env bash
# 列出存活变体的 diff。用法：
#   bash scripts/show_survivors.sh                 # 全部存活变体
#   bash scripts/show_survivors.sh digest          # 只含 digest 的
#   bash scripts/show_survivors.sh Record.append   # 只含 Record.append 的
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
export UV_PROJECT_ENVIRONMENT="${UV_PROJECT_ENVIRONMENT:-/tmp/reassay-wsl-venv}"

KEY="${1:-}"

# mutmut results 每行形如 "    reassay.types.x_digest__mutmut_3: survived"
# 先把行首空白和 " survived" 都去掉，得到纯名字
NAMES=$(uv run mutmut results 2>/dev/null | grep 'survived' | sed -e 's/^[[:space:]]*//' -e 's/: survived$//' -e 's/: no tests$//' -e 's/: timeout$//')

if [ -n "$KEY" ]; then
  # 用户输入 "digest" 或 "Record.append"；后者里的点号在 mutmut 名字里是 ǁ
  PAT="${KEY//./ǁ}"
  NAMES=$(echo "$NAMES" | grep -F -- "$PAT")
  if [ -z "$NAMES" ]; then
    # 退化：直接按原文找（比如 "digest" 出现在 x_digest 里）
    NAMES=$(uv run mutmut results 2>/dev/null | grep 'survived' | sed 's/^[[:space:]]*//' | grep -F -- "$KEY" | sed 's/: survived$//')
  fi
fi

if [ -z "$NAMES" ]; then
  echo "没有存活变体匹配: ${KEY:-(全部)}"
  exit 0
fi

echo "匹配 $(echo "$NAMES" | wc -l) 个存活变体"
echo
for name in $NAMES; do
  echo "================ $name ================"
  uv run mutmut show "$name" 2>/dev/null | grep -E '^[-+][^-+]' | head -4
  echo
done
