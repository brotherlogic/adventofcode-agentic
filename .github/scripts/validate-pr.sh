#!/usr/bin/env bash
set -euo pipefail

REPO_FULL_NAME="${REPO_FULL_NAME:-}"
PR_HEAD_REPO_FULL_NAME="${PR_HEAD_REPO_FULL_NAME:-}"
PR_AUTHOR="${PR_AUTHOR:-}"
PR_HEAD_REF="${PR_HEAD_REF:-}"
PR_BASE_REF="${PR_BASE_REF:-main}"
BASE_GIT_REF="${BASE_GIT_REF:-origin/${PR_BASE_REF}}"
HEAD_GIT_REF="${HEAD_GIT_REF:-HEAD}"

fail() {
  echo "::error::$*" >&2
  exit 1
}

# Gate 1: Fork & Trusted Author Gate (fail-closed)
if [[ -z "$REPO_FULL_NAME" ]]; then
  fail "REPO_FULL_NAME is required."
fi
if [[ -z "$PR_HEAD_REPO_FULL_NAME" ]]; then
  fail "PR_HEAD_REPO_FULL_NAME is required (fork or deleted head repo rejected)."
fi
if [[ "$PR_HEAD_REPO_FULL_NAME" != "$REPO_FULL_NAME" ]]; then
  fail "Fork PRs are rejected: head repo '${PR_HEAD_REPO_FULL_NAME}' != '${REPO_FULL_NAME}'."
fi
if [[ -z "$PR_AUTHOR" ]]; then
  fail "PR_AUTHOR is required."
fi
case "$PR_AUTHOR" in
  brotherlogic|brotherlogic-automation) ;;
  *)
    fail "Untrusted PR author '${PR_AUTHOR}' is rejected."
    ;;
esac
if [[ -z "$PR_HEAD_REF" ]]; then
  fail "PR_HEAD_REF is required."
fi

# Gate 2: Fail-Closed PR Classification
PR_CLASS="infra"
if [[ "$PR_HEAD_REF" == solver/* ]]; then
  PR_CLASS="solver"
elif [[ "$PR_AUTHOR" == "brotherlogic-automation" ]] && ! [[ "$PR_HEAD_REF" =~ ^feature/sub_issue_ ]]; then
  PR_CLASS="solver"
fi
echo "PR classification: ${PR_CLASS} (author=${PR_AUTHOR}, head_ref=${PR_HEAD_REF})"

# Verify git base and head commits + merge-base exist (fail-closed)
if ! git rev-parse --verify "${BASE_GIT_REF}^{commit}" >/dev/null 2>&1; then
  fail "Base ref '${BASE_GIT_REF}' does not resolve to a valid commit."
fi
if ! git rev-parse --verify "${HEAD_GIT_REF}^{commit}" >/dev/null 2>&1; then
  fail "Head ref '${HEAD_GIT_REF}' does not resolve to a valid commit."
fi
if ! git merge-base "${BASE_GIT_REF}" "${HEAD_GIT_REF}" >/dev/null 2>&1; then
  fail "No merge-base between '${BASE_GIT_REF}' and '${HEAD_GIT_REF}'."
fi

tmp_dir="$(mktemp -d)"
cleanup() {
  rm -rf "$tmp_dir"
}
trap cleanup EXIT

# Gate 3: Strict Solver Path & File-Type Gate (Solver PRs only)
check_solver_path() {
  local p="$1"
  if [[ -z "$p" ]]; then
    fail "Empty path encountered in solver PR diff."
  fi
  if ! [[ "$p" =~ ^solver/puzzles/.+\.go$ ]] || [[ "$p" == */.go ]]; then
    fail "Solver PR touched disallowed path (must match ^solver/puzzles/.*\\.go$): '${p}'"
  fi
  if [[ "$p" =~ (^|/)testdata/ ]]; then
    fail "Solver PR cannot touch testdata/ path: '${p}'"
  fi
}

if [[ "$PR_CLASS" == "solver" ]]; then
  diff_file="${tmp_dir}/name_status.bin"
  git diff --name-status -M -z "${BASE_GIT_REF}...${HEAD_GIT_REF}" > "$diff_file"

  if [[ -s "$diff_file" ]]; then
    exec 3<"$diff_file"
    while IFS= read -r -d '' status <&3; do
      case "$status" in
        R*|C*)
          IFS= read -r -d '' old_path <&3 || fail "Malformed rename/copy diff record (missing old path)."
          IFS= read -r -d '' new_path <&3 || fail "Malformed rename/copy diff record (missing new path)."
          check_solver_path "$old_path"
          check_solver_path "$new_path"
          ;;
        *)
          IFS= read -r -d '' changed_path <&3 || fail "Malformed diff record (missing path)."
          check_solver_path "$changed_path"
          ;;
      esac
    done
    exec 3<&-
  fi
  echo "Solver PR strict path & file-type gate passed."
fi

# Gate 4: Offline Leak & Runner Hygiene Check (All PRs, zero AoC HTTP calls)

# 4a. Reject tracked .devcontainer/.env.auth
if [[ -n "$(git ls-tree -r --name-only "$HEAD_GIT_REF" -- .devcontainer/.env.auth)" ]]; then
  fail ".devcontainer/.env.auth must never be tracked in git."
fi

# 4b. Reject raw AoC session cookies
if git grep -Eni 'session=[0-9a-f]{64,}' "$HEAD_GIT_REF" >&2; then
  fail "Potential raw AoC session cookie detected in repository."
fi

# 4c. Reject self-hosted runner usage in .github/workflows/*.y*ml
self_hosted_word='self''-hosted'
self_hosted_re='^[[:space:]]*(runs-on:[[:space:]]*.*|-[[:space:]]*["'\'']?)'"${self_hosted_word}"
ruby_available=0
if command -v ruby >/dev/null 2>&1; then
  ruby_available=1
fi

while IFS= read -r wf; do
  [[ -z "$wf" ]] && continue
  case "$wf" in
    .github/workflows/*.yml|.github/workflows/*.yaml) ;;
    *) continue ;;
  esac

  wf_content_file="${tmp_dir}/workflow.yml"
  git show "${HEAD_GIT_REF}:${wf}" > "$wf_content_file"

  if grep -Eiq "$self_hosted_re" "$wf_content_file"; then
    fail "${wf}: ${self_hosted_word} runners are prohibited in this public repository."
  fi

  if [[ "$ruby_available" -eq 1 ]]; then
    if ! ruby -ryaml -e '
      doc = YAML.load_file(ARGV[0])
      def check_runs_on(obj, needle)
        case obj
        when Hash
          obj.each do |k, v|
            if k.to_s == "runs-on"
              values = v.is_a?(Array) ? v : [v]
              values.each do |item|
                if item.to_s.downcase.include?(needle)
                  abort("runs-on contains prohibited runner: #{item}")
                end
              end
            end
            check_runs_on(v, needle)
          end
        when Array
          obj.each { |item| check_runs_on(item, needle) }
        end
      end
      check_runs_on(doc, ARGV[1])
    ' "$wf_content_file" "$self_hosted_word"; then
      fail "${wf}: YAML validation or runner hygiene check failed."
    fi
  fi
done < <(git ls-tree -r --name-only "$HEAD_GIT_REF" -- .github/workflows/)

# 4d. Reject non-Go input fixture files or testdata/ under solver/puzzles/...
while IFS= read -r sp_path; do
  [[ -z "$sp_path" ]] && continue
  if [[ "$sp_path" =~ (^|/)testdata/ ]]; then
    fail "Disallowed testdata/ path under solver/puzzles/: '${sp_path}'"
  fi
  if ! [[ "$sp_path" =~ \.go$ ]]; then
    fail "Disallowed non-Go file under solver/puzzles/: '${sp_path}'"
  fi
done < <(git ls-tree -r --name-only "$HEAD_GIT_REF" -- solver/puzzles)

# 4e. Reject copyrighted AoC prose boilerplate markers in added lines of PR diff
prose_re='--- ''Day [0-9]+:|--- Part ''Two ---|Your puzzle ''answer was|To play, please ''identify yourself'
prose_re_lower="$(printf '%s' "$prose_re" | tr '[:upper:]' '[:lower:]')"

diff_patch_file="${tmp_dir}/pr_added_lines.diff"
git diff -U0 "${BASE_GIT_REF}...${HEAD_GIT_REF}" -- . \
  ':!.github/workflows/validate-pr.yml' \
  ':!.github/scripts/validate-pr.sh' \
  ':!controller/aoc/testdata/*' > "$diff_patch_file"

if [[ -s "$diff_patch_file" ]]; then
  if ! awk -v re="$prose_re_lower" '
    /^diff --git / {
      in_hunk = 0
      current_file = ""
      next
    }
    /^\+\+\+ b\// {
      current_file = substr($0, 7)
      next
    }
    /^\+\+\+ \/dev\/null/ {
      current_file = ""
      next
    }
    /^@@ / {
      in_hunk = 1
      next
    }
    in_hunk && /^\+/ {
      line = substr($0, 2)
      if (tolower(line) ~ re) {
        printf("Disallowed AoC prose marker in added line of %s: %s\n", current_file, line) > "/dev/stderr"
        bad = 1
      }
    }
    END {
      if (bad) exit 1
    }
  ' "$diff_patch_file"; then
    fail "Copyrighted AoC prose boilerplate marker detected in added lines of PR diff."
  fi
fi

echo "All PR validation and offline leak/hygiene checks passed."
