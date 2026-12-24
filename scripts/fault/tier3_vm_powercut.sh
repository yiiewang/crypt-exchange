#!/usr/bin/env bash
# Tier 3 VM-level crash experiment: boot a minimal Go PID 1 initramfs with the
# host kernel under QEMU TCG (no KVM required), drive the engine on a virtio
# disk, then SIGKILL QEMU abruptly and cold-boot to verify recovery.
# Safety: runs QEMU as an ordinary process on a temporary disk image under /tmp;
# it does not touch host block devices or the host filesystem outside WORK.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
WORK=$(mktemp -d /tmp/fi-t3-XXXXXX)
QEMU_BIN="${QEMU_BIN:-/usr/libexec/qemu-kvm}"
KERNEL="${KERNEL_IMAGE:-/boot/vmlinuz-$(uname -r)}"
VM_PID=""

cleanup() {
  set +e
  if [ -n "$VM_PID" ]; then kill -9 "$VM_PID" 2>/dev/null; wait "$VM_PID" 2>/dev/null; fi
  rm -rf "$WORK"
}
trap cleanup EXIT

if [ "$(id -u)" -ne 0 ]; then echo "SKIP: Tier 3 requires root (mount in VM init/ mkfs)"; exit 0; fi
[ -x "$QEMU_BIN" ] || { echo "SKIP: QEMU binary not found at $QEMU_BIN"; exit 0; }
[ -f "$KERNEL" ] || { echo "SKIP: kernel image not found at $KERNEL"; exit 0; }
for tool in mkfs.ext4 cpio gzip python3; do
  command -v "$tool" >/dev/null || { echo "SKIP: missing $tool"; exit 0; }
done

FAIL=0
pass() { echo "PASS: $1"; }
fail() { echo "FAIL: $1"; FAIL=1; }

# Build the static VM init binary and a minimal initramfs containing /init.
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$WORK/vminit" "$ROOT/scripts/fault/vminit"
mkdir -p "$WORK/ir/dev" "$WORK/ir/proc" "$WORK/ir/sys" "$WORK/ir/mnt"
cp "$WORK/vminit" "$WORK/ir/init"
( cd "$WORK/ir" && find . | cpio -o -H newc 2>/dev/null | gzip > "$WORK/initrd.cpio.gz" )

IMG="$WORK/disk.img"
rm -f "$IMG"; truncate -s 128M "$IMG"; mkfs.ext4 -q -F "$IMG"

start_vm() {
  local mode="$1" log="$2"
  rm -f "$log"
  "$QEMU_BIN" -accel tcg,thread=single -m 256M -smp 1 -nographic -no-reboot \
    -kernel "$KERNEL" -initrd "$WORK/initrd.cpio.gz" \
    -append "console=ttyS0 rdinit=/init panic=1 loglevel=3 fi.mode=$mode" \
    -drive "file=$IMG,format=raw,if=virtio,cache=writeback" \
    >"$log" 2>&1 &
  VM_PID=$!
}

# wait_pattern <log> <extended-regex> <timeout-sec>
wait_pattern() {
  local log="$1" pat="$2" tmo="$3"
  local i
  for ((i=0; i<tmo*20; i++)); do
    if grep -Eq "$pat" "$log" 2>/dev/null; then return 0; fi
    if ! kill -0 "$VM_PID" 2>/dev/null; then return 1; fi
    sleep 0.05
  done
  return 1
}

power_cut() {
  kill -9 "$VM_PID" 2>/dev/null || true
  wait "$VM_PID" 2>/dev/null || true
  VM_PID=""
}

# T3-1: acknowledged commits survive an abrupt VM power cut; cold recovery
# accepts the engine and a post-recovery write works and persists.
rm -f "$IMG"; truncate -s 128M "$IMG"; mkfs.ext4 -q -F "$IMG"
LOG1="$WORK/t3-1-work.log"
start_vm work "$LOG1"
if ! wait_pattern "$LOG1" "COMMIT 5 " 120; then
  echo "  log tail:"; tail -20 "$LOG1"; fail "T3-1 did not reach COMMIT 5"; power_cut
else
  power_cut
  ACK=$(grep -oE 'COMMIT [0-9]+' "$LOG1" | awk '{print $2}' | sort -n | tail -1)
  BEGIN=$(grep -oE 'BEGIN [0-9]+' "$LOG1" | awk '{print $2}' | sort -n | tail -1)
  echo "  T3-1 power-cut after ack=$ACK (max BEGIN=$BEGIN)"
  LOG1R="$WORK/t3-1-recover.log"
  start_vm recover "$LOG1R"
  if ! wait_pattern "$LOG1R" "RECOVER open_err=" 120; then
    echo "  log tail:"; tail -20 "$LOG1R"; fail "T3-1 recover boot gave no RECOVER line"; power_cut
  else
    REC=$(grep -oE 'RECOVER open_err="[^"]*" orders=[0-9]+ lastSeq=[0-9]+' "$LOG1R" | head -1)
    echo "  T3-1 recover: $REC"
    if python3 - "$REC" "$ACK" "$BEGIN" <<'PY'
import re,sys
s,ack,begin=sys.argv[1],int(sys.argv[2]),int(sys.argv[3])
m=re.search(r'open_err="([^"]*)" orders=(\d+) lastSeq=(\d+)',s)
assert m, "parse RECOVER failed"
err,orders,last=m.group(1),int(m.group(2)),int(m.group(3))
ok = (err=="" and orders>=ack and orders<=begin and last==11+orders)
sys.exit(0 if ok else 1)
PY
    then pass "T3-1 acknowledged commits survive power cut; recovered state is crash-consistent prefix"
    else fail "T3-1 recovery state violates durability/prefix invariants"; fi
    if wait_pattern "$LOG1R" "CONTINUE_OK=1 orders=[0-9]+ lastSeq=[0-9]+" 60; then
      CONT=$(grep -oE 'CONTINUE_OK=1 orders=[0-9]+ lastSeq=[0-9]+' "$LOG1R" | head -1)
      echo "  T3-1 continue: $CONT"
      NEWORDERS=$(echo "$CONT" | sed -E 's/.*orders=([0-9]+).*/\1/')
      pass "T3-1 post-recovery write accepted"
      power_cut
      LOG1R2="$WORK/t3-1-recover2.log"
      start_vm recover "$LOG1R2"
      if ! wait_pattern "$LOG1R2" "RECOVER open_err=" 120; then
        fail "T3-1 second recovery gave no RECOVER line"; power_cut
      else
        REC2=$(grep -oE 'RECOVER open_err="[^"]*" orders=[0-9]+ lastSeq=[0-9]+' "$LOG1R2" | head -1)
        echo "  T3-1 recover2: $REC2"
        if python3 - "$REC2" "$NEWORDERS" <<'PY'
import re,sys
s,neworders=sys.argv[1],int(sys.argv[2])
m=re.search(r'open_err="([^"]*)" orders=(\d+) lastSeq=(\d+)',s)
assert m
err,orders,last=m.group(1),int(m.group(2)),int(m.group(3))
sys.exit(0 if (err=="" and orders==neworders and last==11+orders) else 1)
PY
        then pass "T3-1 post-recovery write persisted across another power cut"
        else fail "T3-1 post-recovery write not durable"; fi
        power_cut
      fi
    else
      echo "  log tail:"; tail -10 "$LOG1R"; fail "T3-1 post-recovery write missing"; power_cut
    fi
  fi
fi

# T3-2: abrupt cut around the very first commit (before/while commit 1);
# recovery must yield either 0 or 1 order (valid prefix) and never corrupt state.
rm -f "$IMG"; truncate -s 128M "$IMG"; mkfs.ext4 -q -F "$IMG"
LOG2="$WORK/t3-2-work.log"
start_vm work "$LOG2"
if ! wait_pattern "$LOG2" "BEGIN 1([^0-9]|$)" 120; then
  echo "  log tail:"; tail -20 "$LOG2"; fail "T3-2 did not reach BEGIN 1"; power_cut
else
  power_cut
  echo "  T3-2 power-cut around first commit"
  LOG2R="$WORK/t3-2-recover.log"
  start_vm recover "$LOG2R"
  if ! wait_pattern "$LOG2R" "RECOVER open_err=" 120; then
    echo "  log tail:"; tail -20 "$LOG2R"; fail "T3-2 recover boot gave no RECOVER line"; power_cut
  else
    REC=$(grep -oE 'RECOVER open_err="[^"]*" orders=[0-9]+ lastSeq=[0-9]+' "$LOG2R" | head -1)
    echo "  T3-2 recover: $REC"
    if python3 - "$REC" <<'PY'
import re,sys
m=re.search(r'open_err="([^"]*)" orders=(\d+) lastSeq=(\d+)',sys.argv[1])
assert m
err,orders,last=m.group(1),int(m.group(2)),int(m.group(3))
e=err.lower()
valid_prefix = err=="" and orders in (0,1) and last==11+orders
fail_closed = any(k in e for k in ("corrupt", "truncated", "unsupported", "invalid"))
sys.exit(0 if (valid_prefix or fail_closed) else 1)
PY
    then pass "T3-2 recovery around first commit yields valid prefix (0/1) or clean strict rejection"
    else fail "T3-2 recovery around first commit invalid"; fi
    power_cut
  fi
fi

if [ "$FAIL" -ne 0 ]; then echo "Tier 3: FAIL"; exit 1; fi
echo "Tier 3: ALL PASS"
