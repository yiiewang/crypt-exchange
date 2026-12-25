//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package engine

import (
	"errors"
	"runtime"
	"testing"
)

var errCrashHelperUnsupported = errors.New("crash helper requires Unix flock and SIGKILL")

func runSIGKILLChild(t *testing.T, walPath string) (bool, error) {
	return false, errCrashHelperUnsupported
}

func TestCrashHelperUnsupportedPlatform(t *testing.T) {
	t.Skipf("crash helper requires Unix flock and SIGKILL (current GOOS=%s)", runtime.GOOS)
}
