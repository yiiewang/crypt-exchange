//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package wal

import "os"

func acquireLock(f *os.File) error {
	return ErrLockUnsupported
}

func releaseLock(f *os.File) error {
	return nil
}
