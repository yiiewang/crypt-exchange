//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package engine

import (
	"runtime"
	"testing"
)

// On platforms without the Unix flock/SIGKILL support used by the WAL and the
// crash helper, report the platform limitation explicitly instead of allowing
// SIGKILL crash tests to appear to pass.
func TestCrashHelperUnsupportedPlatform(t *testing.T) {
	t.Skipf("crash helper requires Unix flock and SIGKILL (current GOOS=%s); supported: linux, darwin, freebsd, netbsd, openbsd, dragonfly", runtime.GOOS)
}

func TestStage236CCrashHelperUnsupportedPlatform(t *testing.T) {
	t.Skipf("Stage 2.3.6-C SIGKILL crash tests require Unix flock and SIGKILL (current GOOS=%s); supported: linux, darwin, freebsd, netbsd, openbsd, dragonfly", runtime.GOOS)
}
