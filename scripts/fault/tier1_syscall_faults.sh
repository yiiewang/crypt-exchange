#!/usr/bin/env bash
# Tier 1 syscall-level fault injection for crypt-exchange using strace -e inject.
# Runs isolated scenarios against a temporary WAL directory; no repo files are modified.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
WORK=$(mktemp -d /tmp/fi-t1-XXXXXX)
HARNESS="$WORK/harness"
LOGS="$WORK/logs"
mkdir -p "$LOGS"

cleanup() {
  rm -rf "$WORK"
}
trap cleanup EXIT

go build -o "$HARNESS" "$ROOT/scripts/fault/harness"

FAIL=0
pass() { echo "PASS: $1"; }
fail() { echo "FAIL: $1"; FAIL=1; }

# assert_json <json_file> <python_expr_on_d> <message>
assert_json() {
  local file="$1" expr="$2" msg="$3"
  if python3 - "$file" "$expr" <<'PY'
import json,sys
d=json.load(open(sys.argv[1]))
if not eval(sys.argv[2], {"d": d}): sys.exit(1)
PY
  then pass "$msg"; else echo "  json: $(cat "$file")"; fail "$msg"; fi
}

new_dir() {
  local d="$1"
  rm -rf "$d" && mkdir -p "$d"
}

# T1-1: fsync EIO during WAL append on a write command -> fail-stop, no publish,
# second write rejected; restart recovers a valid prefix.
D="$WORK/t1-1"; new_dir "$D"; WAL="$D/wal.log"
"$HARNESS" setup "$WAL" >"$LOGS/t1-1-setup.json"
strace -f -e trace=fsync -e inject=fsync:error=EIO:when=1 -o "$LOGS/t1-1.trace" \
  "$HARNESS" order "$WAL" >"$LOGS/t1-1.json" 2>"$LOGS/t1-1.err"
assert_json "$LOGS/t1-1.json" 'd["bootstrap_ok"] is False and "fail-stop" in d["action_err"] and "input/output error" in d["action_err"]' "T1-1 fsync EIO on WAL append fails stop"
assert_json "$LOGS/t1-1.json" 'd["orders_after"] == 0 and d["last_applied"] == 11' "T1-1 failed write does not publish state"
assert_json "$LOGS/t1-1.json" '"fail-stop" in d["followup_err"]' "T1-1 subsequent write rejected"
"$HARNESS" recover "$WAL" >"$LOGS/t1-1-recover.json"
echo "  T1-1 recover: $(cat "$LOGS/t1-1-recover.json")"
assert_json "$LOGS/t1-1-recover.json" 'd["open_err"] == "" and d["orders_before"] in (0, 1)' "T1-1 restart recovers valid prefix"
grep -q "EIO (Input/output error) (INJECTED)" "$LOGS/t1-1.trace" || { echo "  no injected EIO in trace"; FAIL=1; }

# T1-2: fsync EIO on snapshot temp file fsync -> error, temp cleaned, no snapshot file.
D="$WORK/t1-2"; new_dir "$D"; WAL="$D/wal.log"
"$HARNESS" setup "$WAL" >/dev/null
strace -f -e trace=fsync -e inject=fsync:error=EIO:when=1 -o "$LOGS/t1-2.trace" \
  "$HARNESS" snapshot-only "$WAL" >"$LOGS/t1-2.json" 2>/dev/null
assert_json "$LOGS/t1-2.json" 'd["snapshot_saved"] is False and "sync temp" in d["action_err"] and "input/output error" in d["action_err"]' "T1-2 snapshot temp fsync EIO returns error"
if [ -f "$WAL.snapshot" ]; then fail "T1-2 snapshot file unexpectedly created"; else pass "T1-2 no snapshot file on temp sync failure"; fi
if ls "$D"/.tmp-* "$D"/*.tmp-* >/dev/null 2>&1; then fail "T1-2 temp file left behind"; else pass "T1-2 temp file cleaned"; fi

# T1-3: fsync EIO on snapshot directory fsync -> error with uncertain visibility; snapshot visible.
D="$WORK/t1-3"; new_dir "$D"; WAL="$D/wal.log"
"$HARNESS" setup "$WAL" >/dev/null
strace -f -e trace=fsync -e inject=fsync:error=EIO:when=2 -o "$LOGS/t1-3.trace" \
  "$HARNESS" snapshot-only "$WAL" >"$LOGS/t1-3.json" 2>/dev/null
assert_json "$LOGS/t1-3.json" 'd["snapshot_saved"] is False and "directory sync failed" in d["action_err"] and "uncertain" in d["action_err"]' "T1-3 snapshot dir fsync EIO reports uncertain visibility"
if [ -f "$WAL.snapshot" ]; then pass "T1-3 snapshot file present after rename"; else fail "T1-3 snapshot file missing"; fi

# T1-4: rename EIO during snapshot save -> error, old snapshot bytes unchanged, recover works.
D="$WORK/t1-4"; new_dir "$D"; WAL="$D/wal.log"
"$HARNESS" setup "$WAL" >/dev/null
"$HARNESS" snapshot-only "$WAL" >/dev/null
BEFORE=$(sha256sum "$WAL.snapshot" | awk '{print $1}')
"$HARNESS" order "$WAL" >/dev/null
strace -f -e trace=renameat,renameat2 -e inject=renameat:error=EIO -o "$LOGS/t1-4.trace" \
  "$HARNESS" snapshot-only "$WAL" >"$LOGS/t1-4.json" 2>/dev/null
assert_json "$LOGS/t1-4.json" 'd["snapshot_saved"] is False and "rename" in d["action_err"] and "input/output error" in d["action_err"]' "T1-4 snapshot rename EIO returns error"
AFTER=$(sha256sum "$WAL.snapshot" | awk '{print $1}')
if [ "$BEFORE" = "$AFTER" ]; then pass "T1-4 old snapshot bytes unchanged"; else fail "T1-4 old snapshot changed"; fi
"$HARNESS" recover "$WAL" >"$LOGS/t1-4-recover.json"
assert_json "$LOGS/t1-4-recover.json" 'd["open_err"] == "" and d["orders_before"] == 2 and d["snapshot_saved"] is True' "T1-4 recovery uses old snapshot + WAL replay"

if [ "$FAIL" -ne 0 ]; then echo "Tier 1: FAIL"; exit 1; fi
echo "Tier 1: ALL PASS"
