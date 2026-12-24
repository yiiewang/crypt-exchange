//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

var errCrashHelperUnsupported = errors.New("crash helper requires Unix flock and SIGKILL")

const (
	crashHelperEnv     = "CRYPTO_EXCHANGE_ENGINE_CRASH_HELPER"
	crashHelperWALEnv  = "CRYPTO_EXCHANGE_ENGINE_CRASH_HELPER_WAL"
	crashHelperKillMde = "after-append"
)

type killOnAppendWAL struct {
	*wal.WAL
	killNext atomic.Bool
}

func (w *killOnAppendWAL) AppendExpected(expected uint64, batch wal.EventBatch) (uint64, error) {
	seq, err := w.WAL.AppendExpected(expected, batch)
	if err == nil && w.killNext.Load() {
		if killErr := syscall.Kill(os.Getpid(), syscall.SIGKILL); killErr != nil {
			fmt.Fprintf(os.Stderr, "sigkill failed: %v\n", killErr)
			os.Exit(4)
		}
	}
	return seq, err
}

// TestCrashHelperProcessSIGKILL is a helper process invoked by the parent test
// binary with crashHelperEnv set. It commits a snapshot, then dies with SIGKILL
// immediately after the WAL AppendExpected fsync for the next command and
// before the Engine publishes the candidate.
func TestCrashHelperProcessSIGKILL(t *testing.T) {
	if os.Getenv(crashHelperEnv) != crashHelperKillMde {
		return
	}
	path := os.Getenv(crashHelperWALEnv)
	if path == "" {
		t.Fatal("missing crash helper WAL path")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	realWAL, err := wal.OpenStrict(abs)
	if err != nil {
		t.Fatalf("OpenStrict: %v", err)
	}
	handle := &killOnAppendWAL{WAL: realWAL}
	eng, err := newEngineFromWAL(handle, defaultTestEngineConfig(), SnapshotPathForWAL(abs), nil, nil)
	if err != nil {
		t.Fatalf("newEngineFromWAL: %v", err)
	}
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "crash-1", "crash-key-1", true, 1_000_000, 100))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	handle.killNext.Store(true)
	_, _ = eng.Submit(context.Background(), limitOrderCommand(2, "crash-2", "crash-key-2", true, 1_100_000, 100))
	// The process must have been killed inside AppendExpected; reaching here is a failure.
	fmt.Fprintln(os.Stderr, "crash helper survived SIGKILL boundary")
	os.Exit(3)
}

func runSIGKILLChild(t *testing.T, walPath string) (bool, error) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCrashHelperProcessSIGKILL$")
	cmd.Env = append(os.Environ(),
		crashHelperEnv+"="+crashHelperKillMde,
		crashHelperWALEnv+"="+walPath,
	)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return false, fmt.Errorf("crash helper exited without signal; output: %s", out)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() && status.Signal() == syscall.SIGKILL {
			return true, nil
		}
	}
	return false, fmt.Errorf("crash helper did not die by SIGKILL: %v; output: %s", err, out)
}
