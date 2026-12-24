package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cloakscn/crypto-exchange/wal"
)

// walHandle is the strict WAL surface used by the Engine. *wal.WAL implements
// it; the legacy wal.Append(domain.EventBatch)/ReadAll APIs are intentionally
// absent so the online/startup path can never reach them.
type walHandle interface {
	AppendExpected(expected uint64, batch wal.EventBatch) (uint64, error)
	NextSequence() (uint64, error)
	LastWALSequence() uint64
	ReadAllRecords() ([]wal.Record, error)
	Close() error
}

var _ walHandle = (*wal.WAL)(nil)

// OpenEngine opens or creates the WAL at path with the DEC-01/DEC-05 default
// configuration, recovers state strictly via wal.OpenStrict and returns a ready
// Engine. It is a compatibility wrapper around OpenEngineWithConfig.
func OpenEngine(path string) (*Engine, error) {
	return OpenEngineWithConfig(path, DefaultEngineConfig())
}

// NewEngineWithWAL is a compatibility alias for OpenEngine.
func NewEngineWithWAL(path string) (*Engine, error) {
	return OpenEngine(path)
}

// NewEngineWithConfig creates an Engine with the explicit configuration backed
// by a temporary WAL directory that is removed on Close. Config validation
// happens before any directory is created.
func NewEngineWithConfig(cfg EngineConfig) (*Engine, error) {
	if err := validateEngineConfig(cfg); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "crypto-exchange-wal-*")
	if err != nil {
		return nil, fmt.Errorf("engine: create temporary WAL directory: %w", err)
	}
	path := filepath.Join(dir, "wal.log")
	e, err := openEngineWithConfig(path, cfg, func() error { return os.RemoveAll(dir) })
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return e, nil
}

// failStop records the first fatal internal failure and returns the persisted
// fail-stop error. Subsequent callers receive the same error.
func (e *Engine) failStop(cause error) error {
	e.failMu.Lock()
	defer e.failMu.Unlock()
	if e.failErr == nil {
		if cause == nil {
			cause = errors.New("unspecified internal failure")
		}
		e.failErr = fmt.Errorf("%w: %w: %w", ErrEngineFailed, ErrInternalState, cause)
	}
	return e.failErr
}

// Failure returns the fail-stop error, or nil when the Engine is healthy.
func (e *Engine) Failure() error {
	e.failMu.RLock()
	defer e.failMu.RUnlock()
	return e.failErr
}
