#!/usr/bin/env bash
# Tier 2 block-device fault injection using an isolated loop device + dm-flakey
# on a temporary ext4 filesystem. Requires root and device-mapper; touches only
# its own loop/dm devices created below and cleans them up on exit.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
WORK=$(mktemp -d /tmp/fi-t2-XXXXXX)
HARNESS="$WORK/harness"
LOGS="$WORK/logs"
IMG="$WORK/disk.img"
MNT="$WORK/env/mnt"
STAGE="fi-t2-$$"
LOOP=""
mkdir -p "$LOGS"

cleanup() {
  set +e
  umount "$MNT" 2>/dev/null || umount -l "$MNT" 2>/dev/null
  dmsetup suspend --noflush --noudevsync "$STAGE" 2>/dev/null
  dmsetup remove --noudevsync --force "$STAGE" 2>/dev/null
  if [ -n "$LOOP" ]; then losetup -d "$LOOP" 2>/dev/null; fi
  rm -rf "$WORK"
}
trap cleanup EXIT

if [ "$(id -u)" -ne 0 ]; then echo "SKIP: Tier 2 requires root"; exit 0; fi
command -v dmsetup >/dev/null || { echo "SKIP: dmsetup not available"; exit 0; }
command -v losetup >/dev/null || { echo "SKIP: losetup not available"; exit 0; }
command -v mkfs.ext4 >/dev/null || { echo "SKIP: mkfs.ext4 not available"; exit 0; }
if ! dmsetup targets 2>/dev/null | awk '{print $1}' | grep -qx flakey; then
  echo "SKIP: dm-flakey target not available"; exit 0
fi

go build -o "$HARNESS" "$ROOT/scripts/fault/harness"

FAIL=0
pass() { echo "PASS: $1"; }
fail() { echo "FAIL: $1"; FAIL=1; }
assert_json() {
  local file="$1" expr="$2" msg="$3"
  if python3 - "$file" "$expr" <<'PY'
import json,sys
d=json.load(open(sys.argv[1]))
if not eval(sys.argv[2], {"d": d}): sys.exit(1)
PY
  then pass "$msg"; else echo "  json: $(cat "$file")"; fail "$msg"; fi
}

SECTORS=262144 # 128 MiB
set_table() {
  local table="$1"
  dmsetup suspend --noflush --noudevsync "$STAGE"
  dmsetup reload --noudevsync "$STAGE" --table "$table"
  dmsetup resume --noudevsync "$STAGE"
}
table_normal() { echo "0 $SECTORS flakey $LOOP 0 1000 0"; }
table_error_writes() { echo "0 $SECTORS flakey $LOOP 0 0 1000 1 error_writes"; }
table_drop_writes() { echo "0 $SECTORS flakey $LOOP 0 0 1000 1 drop_writes"; }

setup_env() {
  rm -rf "$WORK/env"; mkdir -p "$WORK/env/mnt"
  truncate -s 128M "$IMG"
  LOOP=$(losetup -f --show "$IMG")
  if [ -z "$LOOP" ]; then echo "no free loop device"; exit 1; fi
  dmsetup create --noudevsync --noudevrules "$STAGE" --table "$(table_normal)"
  dmsetup mknodes "$STAGE" 2>/dev/null || true
  mkfs.ext4 -q "/dev/mapper/$STAGE"
  mount "/dev/mapper/$STAGE" "$WORK/env/mnt"
  mkdir -p "$WORK/env/mnt/data"
  WAL="$WORK/env/mnt/data/wal.log"
}
teardown_env() {
  set +e
  umount "$WORK/env/mnt" 2>/dev/null || umount -l "$WORK/env/mnt" 2>/dev/null
  dmsetup suspend --noflush --noudevsync "$STAGE" 2>/dev/null
  dmsetup remove --noudevsync --force "$STAGE" 2>/dev/null
  if [ -n "$LOOP" ]; then losetup -d "$LOOP" 2>/dev/null; fi
  rm -rf "$WORK/env" "$IMG"
  set -e
  LOOP=""
}

# T2-1: error_writes -> WAL append writeback/fsync fails -> fail-stop; restart recovers valid prefix.
setup_env
"$HARNESS" setup "$WAL" >"$LOGS/t2-1-setup.json"
set_table "$(table_error_writes)"
timeout 30 "$HARNESS" order "$WAL" >"$LOGS/t2-1.json" 2>"$LOGS/t2-1.err" || true
assert_json "$LOGS/t2-1.json" '"fail-stop" in d["action_err"] and "input/output error" in d["action_err"]' "T2-1 block device write error triggers fail-stop"
assert_json "$LOGS/t2-1.json" 'd["orders_after"] == 0 and d["last_applied"] == 11' "T2-1 failed write does not publish state"
assert_json "$LOGS/t2-1.json" '"fail-stop" in d["followup_err"]' "T2-1 subsequent write rejected"
set_table "$(table_normal)"
umount "$WORK/env/mnt" 2>/dev/null || umount -l "$WORK/env/mnt"
mount "/dev/mapper/$STAGE" "$WORK/env/mnt"
timeout 30 "$HARNESS" recover "$WAL" >"$LOGS/t2-1-recover.json" 2>"$LOGS/t2-1-recover.err" || true
echo "  T2-1 recover: $(cat "$LOGS/t2-1-recover.json")"
if python3 - "$LOGS/t2-1-recover.json" <<'PY2'
import json,sys
d=json.load(open(sys.argv[1]))
e=d["open_err"].lower()
ok = (d["open_err"] == "" and d["orders_before"] in (0, 1)) or any(k in e for k in ("corrupt", "unsupported", "truncated", "invalid"))
sys.exit(0 if ok else 1)
PY2
then pass "T2-1 restart yields valid prefix or clean strict rejection"; else fail "T2-1 restart state invalid"; fi
teardown_env

# T2-2: drop_writes -> device silently drops writes; fsync reports success, data is lost.
# Umount while device is still dropping writes so dirty metadata/data are discarded,
# then restore normal device, remount, and inspect recovery result.
setup_env
"$HARNESS" setup "$WAL" >"$LOGS/t2-2-setup.json"
set_table "$(table_drop_writes)"
timeout 30 "$HARNESS" order "$WAL" >"$LOGS/t2-2.json" 2>"$LOGS/t2-2.err" || true
assert_json "$LOGS/t2-2.json" 'd["action_err"] == "" and d["orders_after"] >= 1' "T2-2 drop_writes: write path reports success (silent loss surface)"
echo "  T2-2 order: $(cat "$LOGS/t2-2.json")"
umount "$WORK/env/mnt" 2>/dev/null || umount -l "$WORK/env/mnt"
set_table "$(table_normal)"
if mount "/dev/mapper/$STAGE" "$WORK/env/mnt"; then
  timeout 30 "$HARNESS" recover "$WAL" >"$LOGS/t2-2-recover.json" 2>"$LOGS/t2-2-recover.err" || true
  if [ -s "$LOGS/t2-2-recover.json" ]; then
    echo "  T2-2 recover: $(cat "$LOGS/t2-2-recover.json")"
    if python3 - "$LOGS/t2-2-recover.json" <<'PY'
import json,sys
d=json.load(open(sys.argv[1]))
# Recovery must either succeed with a valid prefix or fail cleanly (no silent empty fallback).
ok = (d["open_err"] == "" and d["orders_before"] in (0, 1, 2)) or ("corrupt" in d["open_err"].lower()) or ("invalid" in d["open_err"].lower()) or ("unexpected" in d["open_err"].lower()) or ("unsupported" in d["open_err"].lower()) or ("truncated" in d["open_err"].lower()) or ("legacy" in d["open_err"].lower())
sys.exit(0 if ok else 1)
PY
    then pass "T2-2 recovery after dropped writes is a valid prefix or clean rejection"; else echo "  json: $(cat "$LOGS/t2-2-recover.json")"; fail "T2-2 recovery after dropped writes invalid"; fi
  else
    fail "T2-2 harness produced no recovery summary"
  fi
else
  echo "NOTE: T2-2 filesystem mount failed after drop_writes; recording as observed device-level corruption (see logs)"
  pass "T2-2 mount failure after drop_writes observed (no silent state claim)"
fi
teardown_env

if [ "$FAIL" -ne 0 ]; then echo "Tier 2: FAIL"; exit 1; fi
echo "Tier 2: ALL PASS"
