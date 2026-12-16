#!/usr/bin/env bash
set -euo pipefail

BASE_REF="${BASE_REF:-}"
HEAD_REF="${HEAD_REF:-HEAD}"
DIFF_MODE="${DIFF_MODE:-triple}"

all_pkgs="$(go list ./...)"
module_path="$(go list -m)"

emit_all() {
  printf '%s\n' "$all_pkgs" | LC_ALL=C sort -u
  exit 0
}

# Fail-safe to full suite if BASE_REF is missing, zero SHA, or unresolvable.
if [[ -z "$BASE_REF" || "$BASE_REF" =~ ^0+$ ]]; then
  emit_all
fi

if ! git rev-parse --verify "${BASE_REF}^{commit}" >/dev/null 2>&1; then
  emit_all
fi

if [[ "$DIFF_MODE" == "triple" ]]; then
  if ! git merge-base "${BASE_REF}" "${HEAD_REF}" >/dev/null 2>&1; then
    emit_all
  fi
  changed_files="$(git diff --name-only "${BASE_REF}...${HEAD_REF}")"
else
  changed_files="$(git diff --name-only "${BASE_REF}..${HEAD_REF}")"
fi

run_all=0
declare -A changed_puzzle_pkgs=()

while IFS= read -r f; do
  [[ -z "$f" ]] && continue
  case "$f" in
    go.mod|go.sum|proto/*|internal/puzzle/*)
      run_all=1
      break
      ;;
    solver/*)
      if [[ "$f" =~ ^solver/puzzles/([^/]+)/.+ ]]; then
        changed_puzzle_pkgs["${module_path}/solver/puzzles/${BASH_REMATCH[1]}"]=1
      else
        run_all=1
        break
      fi
      ;;
  esac
done <<< "$changed_files"

if [[ "$run_all" -eq 1 ]]; then
  emit_all
fi

# Start with all non-puzzle packages (keeps solver/puzzles root if present, excludes solver/puzzles/<year>).
selected="$(printf '%s\n' "$all_pkgs" | grep -v "^${module_path}/solver/puzzles/" || true)"

for pkg in "${!changed_puzzle_pkgs[@]}"; do
  if printf '%s\n' "$all_pkgs" | grep -Fxq "$pkg"; then
    selected="${selected}"$'\n'"${pkg}"
  fi
done

printf '%s\n' "$selected" | sed '/^$/d' | LC_ALL=C sort -u
