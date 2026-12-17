package engine

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

// walHandle is the WAL surface used by the Engine. *wal.WAL implements it.
type walHandle interface {
	Append(domain.EventBatch) error
	ReadAll() ([]domain.EventBatch, error)
	ReadFrom(startSeq uint64) ([]domain.EventBatch, error)
	Close() error
	LastWALSequence() uint64
}

var _ walHandle = (*wal.WAL)(nil)

// OpenEngine opens the WAL file at path, replays every record into a fresh
// StateStore, and returns a ready Engine with default market specs. Any WAL or
// replay error is returned before the Engine starts accepting commands.
func OpenEngine(path string) (*Engine, error) {
	return OpenEngineWithMarketSpecs(path, defaultMarketSpecs())
}

// NewEngineWithWAL is an alias for OpenEngine.
func NewEngineWithWAL(path string) (*Engine, error) {
	return OpenEngine(path)
}

// OpenEngineWithMarketSpecs opens the WAL file, replays all records with the
// supplied market specs, and only then starts the Engine command loop.
func OpenEngineWithMarketSpecs(path string, specs map[Market]domain.MarketSpec) (*Engine, error) {
	return openEngineWithMarketSpecs(path, specs, nil)
}

func openEngineWithMarketSpecs(path string, specs map[Market]domain.MarketSpec, cleanup func() error) (*Engine, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("engine: resolve WAL path: %w", err)
	}
	snapshotPath := SnapshotPathForWAL(absPath)
	w, err := wal.Open(absPath)
	if err != nil {
		return nil, fmt.Errorf("engine: open WAL: %w", err)
	}
	return newEngineWithWAL(w, specs, snapshotPath, cleanup)
}

func buildMarketMaps(specs map[Market]domain.MarketSpec) (map[Market]domain.MarketSpec, map[string]domain.MarketSpec) {
	markets := make(map[Market]domain.MarketSpec, len(specs))
	domainSpecs := make(map[string]domain.MarketSpec, len(specs))
	for market, spec := range specs {
		markets[market] = spec
		domainSpecs[string(market)] = spec
	}
	return markets, domainSpecs
}

func newEngineWithWAL(w walHandle, specs map[Market]domain.MarketSpec, snapshotPath string, cleanup func() error) (*Engine, error) {
	markets, domainSpecs := buildMarketMaps(specs)
	state, snapshotSeq, err := loadStartupState(w, domainSpecs, snapshotPath)
	if err != nil {
		if closeErr := w.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("engine: close WAL after startup failure: %w", closeErr))
		}
		return nil, err
	}
	state, err = replayWALFrom(w, state, snapshotSeq)
	if err != nil {
		if closeErr := w.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("engine: close WAL after startup failure: %w", closeErr))
		}
		return nil, err
	}
	e := &Engine{
		markets:       markets,
		wal:           w,
		cleanup:       cleanup,
		snapshotPath:  snapshotPath,
		snapshotHooks: defaultSnapshotHooks(),
		seq:           state.LastAppliedCommandSequence,
		cmds:          make(chan Command, 1024),
		stop:          make(chan struct{}),
		done:          make(chan struct{}),
	}
	e.state.Store(state)
	go e.run()
	return e, nil
}

func loadStartupState(w walHandle, domainSpecs map[string]domain.MarketSpec, snapshotPath string) (*domain.StateStore, uint64, error) {
	snapshotState, err := loadSnapshot(snapshotPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.NewStateStore(domainSpecs), 0, nil
		}
		return nil, 0, fmt.Errorf("engine: load snapshot %s: %w", snapshotPath, err)
	}
	if !marketSpecsEqual(snapshotState.MarketSpecs, domainSpecs) {
		return nil, 0, fmt.Errorf("%w: snapshot market specs do not match configured market specs",
			ErrSnapshotInvalidState)
	}
	snapshotSeq := snapshotState.LastAppliedWALSequence
	if snapshotSeq > w.LastWALSequence() {
		return nil, 0, fmt.Errorf("%w: snapshot WALSequence %d > WAL last sequence %d",
			ErrSnapshotWALSequenceAhead, snapshotSeq, w.LastWALSequence())
	}
	return snapshotState, snapshotSeq, nil
}

func replayWALFrom(w walHandle, state *domain.StateStore, snapshotSeq uint64) (*domain.StateStore, error) {
	if state == nil {
		return nil, fmt.Errorf("%w: nil startup state", ErrInternalState)
	}
	lastWAL := w.LastWALSequence()
	var batches []domain.EventBatch
	if snapshotSeq < lastWAL {
		if snapshotSeq == math.MaxUint64 {
			return nil, fmt.Errorf("%w: snapshot WAL sequence overflow", ErrInternalState)
		}
		var err error
		batches, err = w.ReadFrom(snapshotSeq + 1)
		if err != nil {
			return nil, fmt.Errorf("engine: read WAL: %w", err)
		}
	}
	expectedReplay := lastWAL - snapshotSeq
	if uint64(len(batches)) != expectedReplay {
		return nil, fmt.Errorf("%w: WAL records after snapshot = %d, want %d",
			ErrInternalState, len(batches), expectedReplay)
	}
	for i, batch := range batches {
		next, err := state.ApplyBatch(batch)
		if err != nil {
			return nil, fmt.Errorf("%w: replay WAL record %d (walSeq=%d): %w",
				ErrInternalState, i, batch.WALSequence, err)
		}
		state = next
	}
	if state.LastAppliedWALSequence != lastWAL {
		return nil, fmt.Errorf("%w: replayed WAL sequence %d does not match WAL last sequence %d",
			ErrInternalState, state.LastAppliedWALSequence, lastWAL)
	}
	return state, nil
}

func marketSpecsEqual(a, b map[string]domain.MarketSpec) bool {
	if len(a) != len(b) {
		return false
	}
	for market, spec := range a {
		other, ok := b[market]
		if !ok || other != spec {
			return false
		}
	}
	return true
}

func newEphemeralEngine(specs map[Market]domain.MarketSpec) *Engine {
	dir, err := os.MkdirTemp("", "crypto-exchange-wal-*")
	if err != nil {
		panic(fmt.Sprintf("engine: create temporary WAL directory: %v", err))
	}
	path := filepath.Join(dir, "wal.log")
	e, err := openEngineWithMarketSpecs(path, specs, func() error { return os.RemoveAll(dir) })
	if err != nil {
		_ = os.RemoveAll(dir)
		panic(fmt.Sprintf("engine: initialize temporary WAL: %v", err))
	}
	return e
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

func (e *Engine) replyError(err error) Reply {
	if errors.Is(err, ErrInternalState) {
		return Reply{Err: e.failStop(err)}
	}
	return Reply{Err: err}
}

// validateCandidateBatch checks event/schema/sequence invariants before the
// candidate batch is written to the WAL. It never mutates state.
func validateCandidateBatch(state *domain.StateStore, batch domain.EventBatch) error {
	if state == nil {
		return fmt.Errorf("%w: nil state", ErrInternalState)
	}
	if batch.SchemaVersion != domain.SchemaVersionV1 {
		return fmt.Errorf("%w: invalid batch schema %d", ErrInternalState, batch.SchemaVersion)
	}
	if len(batch.Events) == 0 {
		return fmt.Errorf("%w: empty event batch", ErrInternalState)
	}
	switch batch.CommandType {
	case domain.CommandTypePlaceLimit, domain.CommandTypePlaceMarket, domain.CommandTypeCancel:
	default:
		return fmt.Errorf("%w: invalid command type %q", ErrInternalState, batch.CommandType)
	}
	if batch.CreatedAt < 0 {
		return fmt.Errorf("%w: negative batch timestamp", ErrInternalState)
	}
	if batch.CommandSequence == 0 || state.LastAppliedCommandSequence == ^uint64(0) ||
		batch.CommandSequence != state.LastAppliedCommandSequence+1 {
		return fmt.Errorf("%w: command sequence %d does not follow %d",
			ErrInternalState, batch.CommandSequence, state.LastAppliedCommandSequence)
	}
	if batch.WALSequence == 0 || state.LastAppliedWALSequence == ^uint64(0) ||
		batch.WALSequence != state.LastAppliedWALSequence+1 {
		return fmt.Errorf("%w: WAL sequence %d does not follow %d",
			ErrInternalState, batch.WALSequence, state.LastAppliedWALSequence)
	}
	expectedEvent := state.LastAppliedEventSeq
	for i, raw := range batch.Events {
		if raw == nil {
			return fmt.Errorf("%w: nil event at index %d", ErrInternalState, i)
		}
		if expectedEvent == ^uint64(0) {
			return fmt.Errorf("%w: event sequence exhausted", ErrInternalState)
		}
		expectedEvent++
		if raw.GetEventSeq() != expectedEvent {
			return fmt.Errorf("%w: event %d sequence %d does not follow %d",
				ErrInternalState, i, raw.GetEventSeq(), expectedEvent-1)
		}
		if raw.GetSchemaVersion() != batch.SchemaVersion {
			return fmt.Errorf("%w: event %d schema %d does not match batch schema %d",
				ErrInternalState, i, raw.GetSchemaVersion(), batch.SchemaVersion)
		}
		if raw.GetMarket() == "" {
			return fmt.Errorf("%w: event %d missing market", ErrInternalState, i)
		}
		if raw.GetTimestamp() < 0 {
			return fmt.Errorf("%w: event %d negative timestamp", ErrInternalState, i)
		}
	}
	if batch.IdempotencyKey == "" && batch.IdempotencyResult == nil {
		return nil
	}
	if batch.IdempotencyKey == "" || batch.IdempotencyResult == nil {
		return fmt.Errorf("%w: incomplete idempotency metadata", ErrInternalState)
	}
	res := batch.IdempotencyResult
	if res.Key != batch.IdempotencyKey ||
		res.WALSequence != batch.WALSequence ||
		res.CommandSequence != batch.CommandSequence ||
		res.EventSequenceStart != batch.Events[0].GetEventSeq() ||
		res.EventSequenceEnd != batch.Events[len(batch.Events)-1].GetEventSeq() {
		return fmt.Errorf("%w: idempotency metadata does not match batch sequence", ErrInternalState)
	}
	return nil
}
