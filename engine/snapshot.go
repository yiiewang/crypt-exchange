package engine

import (
	"fmt"

	"github.com/cloakscn/crypto-exchange/ledger"
)

// SnapshotPathForWAL returns the canonical CXS3 snapshot file path associated
// with a WAL file path. It must remain walPath + ".snapshot" to match the
// wal.OpenStrict data directory whitelist.
func SnapshotPathForWAL(walPath string) string {
	return walPath + ".snapshot"
}

// SaveSnapshot atomically saves the currently published ledger state as a CXS3
// snapshot through the Engine persistence boundary (saveSnapshotFn, default
// ledger.SaveSnapshotFile). Empty Genesis states (no applied WAL batch yet) are
// rejected deterministically without creating a file.
//
// Lifecycle ordering: closing is checked before and after acquiring
// lifecycleMu. The published Candidate is captured only while holding
// lifecycleMu, so concurrent saves are linearized and an older state can never
// overwrite a newer published state. While lifecycleMu is held, SaveSnapshot
// does not acquire mu, failMu, the command queue or WAL locks.
func (e *Engine) SaveSnapshot() error {
	if e.closing.Load() {
		return ErrEngineClosed
	}
	e.lifecycleMu.Lock()
	defer e.lifecycleMu.Unlock()
	if e.closing.Load() {
		return ErrEngineClosed
	}

	state := e.state.Load()
	if state == nil || state.Cursors.LastAppliedWALSequence < 1 {
		return fmt.Errorf("%w: %w", ErrSnapshotEmptyState, ledger.ErrSnapshotInvalidState)
	}
	fn := e.saveSnapshotFn
	if fn == nil {
		return fmt.Errorf("%w: snapshot persistence function not configured", ErrInternalState)
	}
	if err := fn(e.snapshotPath, state); err != nil {
		return fmt.Errorf("engine: save snapshot: %w", err)
	}
	return nil
}

// SnapshotPath returns the snapshot file path used by this Engine.
func (e *Engine) SnapshotPath() string {
	return e.snapshotPath
}
