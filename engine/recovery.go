package engine

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

// errRecoveryBoundary identifies startup recovery failures caused by an
// inconsistent Snapshot/WAL boundary or sequence prefix.
var errRecoveryBoundary = errors.New("engine: recovery failed")

// afterOpenStrictHook is a package-internal test hook invoked right after
// wal.OpenStrict returns (while recovery still holds the WAL lock). Tests must
// restore it with defer and must not run in parallel while overriding it.
var afterOpenStrictHook func()

// Validate checks EngineConfig without creating any files or directories.
func (cfg EngineConfig) Validate() error {
	return validateEngineConfig(cfg)
}

func validateEngineConfig(cfg EngineConfig) error {
	if len(cfg.Markets) == 0 {
		return fmt.Errorf("%w: markets must be non-empty", ledger.ErrMarket)
	}
	if cfg.MaxIdempotencyEntries == 0 {
		return fmt.Errorf("%w: maxIdempotencyEntries must be >=1", ledger.ErrInvalidIdempotency)
	}
	if _, err := ledger.NewGenesisState(cfg.Markets, cfg.MaxIdempotencyEntries); err != nil {
		return err
	}
	return nil
}

func cloneMarkets(markets []ledger.MarketBinding) []ledger.MarketBinding {
	return append([]ledger.MarketBinding(nil), markets...)
}

// OpenEngineWithConfig is the canonical persistent startup entry point. It
// validates config without side effects, then opens the WAL exclusively via
// wal.OpenStrict, validates any CXS3 snapshot while the lock is held, and
// performs strict recovery on the same locked WAL instance before starting the
// single-writer goroutine.
func OpenEngineWithConfig(path string, cfg EngineConfig) (*Engine, error) {
	return openEngineWithConfig(path, cfg, nil)
}

func openEngineWithConfig(path string, cfg EngineConfig, cleanup func() error) (*Engine, error) {
	if err := validateEngineConfig(cfg); err != nil {
		return nil, err
	}
	if path == "" {
		return nil, errors.New("engine: empty WAL path")
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("engine: resolve WAL path: %w", err)
	}
	snapshotPath := SnapshotPathForWAL(absPath)
	cfgCopy := EngineConfig{
		Markets:               cloneMarkets(cfg.Markets),
		MaxIdempotencyEntries: cfg.MaxIdempotencyEntries,
	}
	var snapshotState *ledger.StateStore
	validator := func(snapPath string, _ uint64) error {
		state, err := ledger.LoadSnapshotFile(snapPath, cfgCopy.Markets, cfgCopy.MaxIdempotencyEntries)
		if err != nil {
			return err
		}
		snapshotState = state
		return nil
	}
	w, err := wal.OpenStrict(absPath, wal.WithSnapshotValidator(validator))
	if err != nil {
		return nil, fmt.Errorf("engine: open WAL: %w", err)
	}
	if afterOpenStrictHook != nil {
		afterOpenStrictHook()
	}
	return newEngineFromWAL(w, cfgCopy, snapshotPath, snapshotState, cleanup)
}

// newEngineFromWAL performs strict recovery using the already opened, locked
// WAL handle and starts the single-writer goroutine. It is used by production
// startup and by package-internal tests that wrap or instrument the WAL handle.
func newEngineFromWAL(w walHandle, cfg EngineConfig, snapshotPath string, snapshotState *ledger.StateStore, cleanup func() error) (*Engine, error) {
	if w == nil {
		return nil, errors.New("engine: nil WAL handle")
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		return nil, startupFailure(w, cleanup, fmt.Errorf("engine: read WAL records: %w", err))
	}
	state, err := recoverState(w, cfg, snapshotState, records)
	if err != nil {
		return nil, startupFailure(w, cleanup, err)
	}
	markets := make(map[Market]ledger.MarketBinding, len(cfg.Markets))
	for _, binding := range cfg.Markets {
		markets[Market(binding.Market)] = binding
	}
	e := &Engine{
		markets:        markets,
		wal:            w,
		cleanup:        cleanup,
		saveSnapshotFn: ledger.SaveSnapshotFile,
		now:            time.Now().UnixMilli,
		snapshotPath:   snapshotPath,
		seq:            state.Cursors.LastAppliedCommandSequence,
		cmds:           make(chan Command, 1024),
		stop:           make(chan struct{}),
		done:           make(chan struct{}),
	}
	e.state.Store(state)
	go e.run()
	return e, nil
}

func startupFailure(w walHandle, cleanup func() error, cause error) error {
	errs := []error{cause}
	if w != nil {
		if err := w.Close(); err != nil {
			errs = append(errs, fmt.Errorf("engine: close WAL after startup failure: %w", err))
		}
	}
	if cleanup != nil {
		if err := cleanup(); err != nil {
			errs = append(errs, fmt.Errorf("engine: cleanup after startup failure: %w", err))
		}
	}
	return errors.Join(errs...)
}

// recoverState reconstructs the published state from either Snapshot+Incremental
// or Genesis+Full Replay. Replay only calls ledger.ApplyBatch; it never calls
// planners, re-matches, or allocates IDs.
func recoverState(w walHandle, cfg EngineConfig, snapshotState *ledger.StateStore, records []wal.Record) (*ledger.StateStore, error) {
	if w == nil {
		return nil, fmt.Errorf("%w: nil WAL handle", errRecoveryBoundary)
	}
	lastWAL := w.LastWALSequence()
	if lastWAL != uint64(len(records)) {
		return nil, fmt.Errorf("%w: WAL last sequence %d != record count %d", errRecoveryBoundary, lastWAL, len(records))
	}
	for i := range records {
		want := uint64(i + 1)
		if records[i].WALSequence != want || records[i].Batch.WALSequence != want {
			return nil, fmt.Errorf("%w: WAL record %d has sequence %d (batch %d), want %d",
				errRecoveryBoundary, i, records[i].WALSequence, records[i].Batch.WALSequence, want)
		}
	}

	var state *ledger.StateStore
	if snapshotState != nil {
		snapshotSeq := snapshotState.Cursors.LastAppliedWALSequence
		if snapshotSeq == 0 {
			return nil, fmt.Errorf("%w: snapshot WAL sequence must be >=1", errRecoveryBoundary)
		}
		if snapshotSeq > lastWAL || snapshotSeq > uint64(len(records)) {
			return nil, fmt.Errorf("%w: snapshot WAL sequence %d > WAL last sequence %d",
				errRecoveryBoundary, snapshotSeq, lastWAL)
		}
		recordS := records[snapshotSeq-1]
		if recordS.WALSequence != snapshotSeq || recordS.Batch.WALSequence != snapshotSeq {
			return nil, fmt.Errorf("%w: WAL record at snapshot boundary %d missing or mismatched", errRecoveryBoundary, snapshotSeq)
		}
		if recordS.Batch.CommandSequence != snapshotState.Cursors.LastAppliedCommandSequence {
			return nil, fmt.Errorf("%w: record S CommandSequence %d != snapshot cursor %d",
				errRecoveryBoundary, recordS.Batch.CommandSequence, snapshotState.Cursors.LastAppliedCommandSequence)
		}
		if len(recordS.Batch.Events) == 0 {
			return nil, fmt.Errorf("%w: record S has no events", errRecoveryBoundary)
		}
		lastEventSeq := recordS.Batch.Events[len(recordS.Batch.Events)-1].Data.EventSequence
		if lastEventSeq != snapshotState.Cursors.LastAppliedEventSequence {
			return nil, fmt.Errorf("%w: record S last event sequence %d != snapshot cursor %d",
				errRecoveryBoundary, lastEventSeq, snapshotState.Cursors.LastAppliedEventSequence)
		}
		// Snapshot+Incremental: the first replayed record must be exactly S+1.
		state = snapshotState
		previous := snapshotSeq
		for i := int(snapshotSeq); i < len(records); i++ {
			record := records[i]
			if record.WALSequence != previous+1 {
				return nil, fmt.Errorf("%w: incremental WAL record %d does not follow %d",
					errRecoveryBoundary, record.WALSequence, previous)
			}
			next, err := ledger.ApplyBatch(state, record.Batch, record.WALSequence)
			if err != nil {
				return nil, fmt.Errorf("engine: replay WAL record %d: %w", record.WALSequence, err)
			}
			state = next
			previous = record.WALSequence
		}
	} else {
		// Genesis+Full Replay. An empty WAL starts directly at Genesis.
		genesis, err := ledger.NewGenesisState(cfg.Markets, cfg.MaxIdempotencyEntries)
		if err != nil {
			return nil, fmt.Errorf("engine: build genesis state: %w", err)
		}
		state = genesis
		for i, record := range records {
			if record.WALSequence != uint64(i+1) {
				return nil, fmt.Errorf("%w: full replay record %d has sequence %d", errRecoveryBoundary, i, record.WALSequence)
			}
			next, err := ledger.ApplyBatch(state, record.Batch, record.WALSequence)
			if err != nil {
				return nil, fmt.Errorf("engine: replay WAL record %d: %w", record.WALSequence, err)
			}
			state = next
		}
	}
	if state.Cursors.LastAppliedWALSequence != lastWAL {
		return nil, fmt.Errorf("%w: recovered WAL sequence %d != WAL last sequence %d",
			errRecoveryBoundary, state.Cursors.LastAppliedWALSequence, lastWAL)
	}
	return state, nil
}
