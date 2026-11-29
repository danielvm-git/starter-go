#!/usr/bin/env bash
# Confere as mensagens de commit: Conventional Commits e nenhuma atribuição de IA.
#
#   scripts/check-commits.sh [intervalo]      ex.: origin/main..HEAD (padrão: HEAD)
#   scripts/check-commits.sh --file <arquivo>  usado pelo hook commit-msg
set -euo pipefail

TYPES='feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert'
SUBJECT_RE="^(${TYPES})(\([^)]+\))?!?: .+"
# Co-authored-by e rodapés do tipo "Generated with ..." de agentes de IA.
ATTRIBUTION_RE='^co-authored-by:|generated with \[?(claude|copilot|cursor|chatgpt)'

fail=0
check() {
  local subject=$1 body=$2
  case "$subject" in "Merge "*) return 0 ;; esac
  if ! printf '%s\n' "$subject" | grep -qE "$SUBJECT_RE"; then
    echo "FAIL: fora do padrão Conventional Commits: $subject"
    fail=1
  fi
  if printf '%s\n' "$body" | grep -qiE "$ATTRIBUTION_RE"; then
    echo "FAIL: atribuição de IA (Co-authored-by ou similar): $subject"
    fail=1
  fi
}

if [ "${1:-}" = "--file" ]; then
  msg=$(grep -v '^#' "$2" || true)
  check "$(printf '%s\n' "$msg" | head -n1)" "$msg"
else
  for sha in $(git rev-list --no-merges "${1:-HEAD}"); do
    check "$(git log -1 --format=%s "$sha")" "$(git log -1 --format=%B "$sha")"
  done
fi

if [ "$fail" -eq 0 ]; then echo "PASS: mensagens de commit ok"; fi
exit "$fail"
