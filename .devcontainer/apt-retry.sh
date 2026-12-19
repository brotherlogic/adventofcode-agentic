#!/usr/bin/env bash
set -euo pipefail

# Wrapper around apt/apt-get that retries transient Ubuntu mirror sync failures
# (File has unexpected size / Mirror sync in progress, or 404 Not Found from
# security.ubuntu.com) up to 3 times with backoff.

resolve_real_bin() {
  if [[ -n "${APT_RETRY_REAL_BIN:-}" ]]; then
    printf '%s\n' "$APT_RETRY_REAL_BIN"
    return
  fi
  case "$(basename "$0")" in
    apt-get)
      printf '/usr/bin/apt-get\n'
      ;;
    apt)
      printf '/usr/bin/apt\n'
      ;;
    *)
      printf '/usr/bin/apt-get\n'
      ;;
  esac
}

is_update_cmd() {
  local skip_next=0
  local end_opts=0
  local arg
  for arg in "$@"; do
    if [[ "$skip_next" -eq 1 ]]; then
      skip_next=0
      continue
    fi
    if [[ "$end_opts" -eq 0 ]]; then
      case "$arg" in
        --)
          end_opts=1
          continue
          ;;
        -o|--option|-c|--config-file|-t|--target-release|-a|--host-architecture)
          skip_next=1
          continue
          ;;
        -*)
          continue
          ;;
      esac
    fi
    [[ "$arg" == "update" ]]
    return $?
  done
  return 1
}

is_transient_output() {
  awk '
    FNR == 1 { prev_sec_err = 0 }
    /File has unexpected size/ || /Mirror sync in progress/ { found = 1; exit }
    /security\.ubuntu\.com/ && /404[[:space:]]+Not Found/ { found = 1; exit }
    prev_sec_err && /404[[:space:]]+Not Found/ { found = 1; exit }
    /^Err:/ && /security\.ubuntu\.com/ { prev_sec_err = 1; next }
    !/^[[:space:]]/ { prev_sec_err = 0 }
    END { exit(found ? 0 : 1) }
  ' "$1" "$2"
}

REAL_BIN="$(resolve_real_bin)"
BACKOFFS_STR="${APT_RETRY_BACKOFFS:-5 15 45}"
read -r -a BACKOFFS <<< "$BACKOFFS_STR"
MAX_RETRIES=3

LISTS_DIR="${APT_RETRY_LISTS_DIR:-/var/lib/apt/lists}"
DPKG_BIN="${APT_RETRY_DPKG_BIN:-dpkg}"
UPDATE_BIN="${APT_RETRY_UPDATE_BIN:-${APT_RETRY_REAL_BIN:-/usr/bin/apt-get}}"

tmp_dir="$(mktemp -d)"
cleanup_tmp() {
  rm -rf "$tmp_dir"
}
trap cleanup_tmp EXIT

out_fifo="${tmp_dir}/out.fifo"
err_fifo="${tmp_dir}/err.fifo"
out_log="${tmp_dir}/out.log"
err_log="${tmp_dir}/err.log"
mkfifo "$out_fifo" "$err_fifo"

attempt=0
while true; do
  : > "$out_log"
  : > "$err_log"

  tee "$out_log" < "$out_fifo" &
  out_pid=$!
  tee "$err_log" < "$err_fifo" >&2 &
  err_pid=$!

  set +e
  "$REAL_BIN" "$@" > "$out_fifo" 2> "$err_fifo"
  rc=$?
  set -e

  wait "$out_pid" "$err_pid" || true

  if [[ "$rc" -eq 0 ]]; then
    exit 0
  fi

  if [[ "$attempt" -ge "$MAX_RETRIES" ]]; then
    exit "$rc"
  fi

  if ! is_transient_output "$out_log" "$err_log"; then
    exit "$rc"
  fi

  backoff="${BACKOFFS[$attempt]:-0}"
  if [[ -n "$backoff" && "$backoff" != "0" ]]; then
    sleep "$backoff"
  fi

  if ! is_update_cmd "$@"; then
    rm -rf "${LISTS_DIR:?}"/* || true
    "$DPKG_BIN" --configure -a || true
    "$UPDATE_BIN" update || true
  fi

  attempt=$((attempt + 1))
done
