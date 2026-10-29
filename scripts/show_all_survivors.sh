#!/usr/bin/env bash
# 把存活变体在源码里的**改动**打出来，按函数分组。
#
# 用户 2026-10-25：agent 判"等价"时**必须给出反例搜索过程**。
# 要给反例，先得看清"哪一行被改成了什么"。
#
# 用法：
#   bash scripts/show_all_survivors.sh            # 全部（只有改动行）
#   bash scripts/show_all_survivors.sh _execute   # 只看某个函数
set -uo pipefail

cd "$(dirname "$0")/.." || exit 1

NEEDLE="${1:-}"

python scripts/survivors.py "$NEEDLE" |
  grep '^  reassay\.' |
  sed 's/^  //' |
  while read -r key; do
    case "$key" in
      *__mutmut_*) ;;
      *) continue ;;
    esac
    printf '\n===== %s\n' "${key##*__mutmut_}"
    python -m mutmut show "$key" 2>/dev/null |
      grep -E '^[-+]' |
      grep -vE '^(\+\+\+|---)'
  done
