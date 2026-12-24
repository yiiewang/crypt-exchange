package engine

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

func strictWALRecords(t *testing.T, path string, cfg EngineConfig) []wal.Record {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	validator := func(snapshotPath string, _ uint64) error {
		_, err := ledger.LoadSnapshotFile(snapshotPath, cfg.Markets, cfg.MaxIdempotencyEntries)
		return err
	}
	w, err := wal.OpenStrict(abs, wal.WithSnapshotValidator(validator))
	if err != nil {
		t.Fatalf("OpenStrict(%s): %v", abs, err)
	}
	records, readErr := w.ReadAllRecords()
	closeErr := w.Close()
	if readErr != nil {
		t.Fatalf("ReadAllRecords: %v", readErr)
	}
	if closeErr != nil {
		t.Fatalf("Close: %v", closeErr)
	}
	return records
}

func fileDigest(t *testing.T, path string) [32]byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return sha256.Sum256(data)
}

func dirEntryNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestStage36OpenEngineFreshGenesis(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng, err := OpenEngine(path)
	if err != nil {
		t.Fatalf("OpenEngine: %v", err)
	}
	state := eng.StateSnapshot()
	if state == nil {
		t.Fatal("nil genesis snapshot")
	}
	if len(state.Accounts) != 0 || len(state.Assets) != 0 || len(state.Orders) != 0 || len(state.Trades) != 0 {
		t.Fatalf("fresh genesis not empty: accounts=%d assets=%d orders=%d trades=%d",
			len(state.Accounts), len(state.Assets), len(state.Orders), len(state.Trades))
	}
	if state.MaxIdempotencyEntries != ledger.DefaultMaxIdempotencyEntries {
		t.Fatalf("default max entries = %d", state.MaxIdempotencyEntries)
	}
	if state.Cursors.LastAppliedWALSequence != 0 || state.Cursors.LastAppliedEventSequence != 0 ||
		state.Cursors.LastAppliedCommandSequence != 0 || state.Cursors.NextOrderID != 1 ||
		state.Cursors.NextTradeID != 1 || state.Cursors.NextReservationID != 1 ||
		state.Cursors.NextJournalID != 1 || state.Cursors.NextCreditID != 1 {
		t.Fatalf("unexpected genesis cursors: %+v", state.Cursors)
	}
	binding, ok := state.Markets["ETH"]
	if !ok || binding.BaseAssetID != "ETH" || binding.QuoteAssetID != "USDT" ||
		binding.PriceScale != 100 || binding.QtyScale != 100 || binding.TickSize != 1 || binding.LotSize != 1 {
		t.Fatalf("unexpected default market binding: %+v", binding)
	}
	if state.Control.FundsModeEnabled || state.Control.FundsTradingEnabled || state.Control.ControlVersion != 0 {
		t.Fatalf("unexpected genesis control: %+v", state.Control)
	}
	if state.Control.ConfigHash != ledger.MarketsConfigHash(state.Markets) {
		t.Fatal("genesis control config hash mismatch")
	}
	if book, ok := state.Orderbooks["ETH"]; !ok || book == nil || len(book.Bids) != 0 || len(book.Asks) != 0 {
		t.Fatalf("unexpected genesis orderbook: %+v", book)
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecords(t, path, DefaultEngineConfig()); len(records) != 0 {
		t.Fatalf("fresh WAL records = %d, want 0", len(records))
	}
	// Reopening an empty WAL is legal and yields the same genesis state.
	eng2 := openEngineAt(t, path, DefaultEngineConfig())
	if !reflect.DeepEqual(state, eng2.StateSnapshot()) {
		t.Fatal("reopened empty WAL state differs from fresh genesis")
	}
}

func TestStage36OpenEngineConfigValidationNoSideEffects(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "nested", "data", "wal.log")
	validBinding := defaultTestEngineConfig().Markets[0]
	cases := []EngineConfig{
		{Markets: nil, MaxIdempotencyEntries: 10},
		{Markets: []ledger.MarketBinding{validBinding}, MaxIdempotencyEntries: 0},
		{Markets: []ledger.MarketBinding{validBinding, validBinding}, MaxIdempotencyEntries: 10},
		{Markets: []ledger.MarketBinding{{Market: "ETH", BaseAssetID: "ETH", QuoteAssetID: "ETH", PriceScale: 100, QtyScale: 100, TickSize: 1, LotSize: 1}}, MaxIdempotencyEntries: 10},
		{Markets: []ledger.MarketBinding{{Market: "", BaseAssetID: "ETH", QuoteAssetID: "USDT", PriceScale: 100, QtyScale: 100, TickSize: 1, LotSize: 1}}, MaxIdempotencyEntries: 10},
		{Markets: []ledger.MarketBinding{{Market: "ETH", BaseAssetID: "eth", QuoteAssetID: "USDT", PriceScale: 100, QtyScale: 100, TickSize: 1, LotSize: 1}}, MaxIdempotencyEntries: 10},
	}
	for i, cfg := range cases {
		if err := cfg.Validate(); err == nil {
			t.Fatalf("case %d Validate unexpectedly succeeded", i)
		}
		if _, err := OpenEngineWithConfig(path, cfg); err == nil {
			t.Fatalf("case %d OpenEngineWithConfig unexpectedly succeeded", i)
		}
		if _, err := os.Stat(filepath.Join(root, "nested")); !os.IsNotExist(err) {
			t.Fatalf("case %d created directories on config error: %v", i, err)
		}
	}
}

func TestStage36RestartRestoresBookOrdersTradesAndCursors(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)

	submitCommand(t, eng, limitOrderCommand(2, "rest-ask", "rest-ask-key", false, 1_100_000, 500))
	submitCommand(t, eng, limitOrderCommand(3, "rest-bid", "rest-bid-key", true, 900_000, 300))
	submitCommand(t, eng, marketOrderCommand(3, "rest-buy", "rest-buy-key", true, 200))
	before := eng.StateSnapshot()
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	if records := strictWALRecords(t, path, cfg); len(records) != 14 {
		t.Fatalf("WAL records = %d, want 14", len(records))
	}

	eng2 := openEngineAt(t, path, cfg)
	after := eng2.StateSnapshot()
	if !reflect.DeepEqual(before, after) {
		t.Fatal("state after restart differs from state before close")
	}
	if len(after.Orders) != 3 || len(after.Trades) != 1 || len(after.Reservations) != 3 {
		t.Fatalf("unexpected restored counts: orders=%d trades=%d reservations=%d",
			len(after.Orders), len(after.Trades), len(after.Reservations))
	}
	if after.Cursors.LastAppliedWALSequence != 14 {
		t.Fatalf("restored WAL cursor = %d, want 14", after.Cursors.LastAppliedWALSequence)
	}
	reply := submitCommand(t, eng2, Command{Type: CmdGetBook, GetBook: &GetBookArgs{Market: MarketETH}})
	if reply.Book == nil || len(reply.Book.Bids) != 1 || len(reply.Book.Asks) != 1 {
		t.Fatalf("unexpected restored book: %+v", reply.Book)
	}
}

func TestStage36RestartRestoresIdempotencyReplayAndConflict(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	cmd := limitOrderCommand(2, "persist-cid", "persist-key", true, 1_000_000, 100)
	first := submitCommand(t, eng, cmd)
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}

	eng2 := openEngineAt(t, path, cfg)
	replay := submitCommand(t, eng2, cmd)
	if !replay.IdempotentReplay || replay.OrderID != first.OrderID || replay.WALSequence != first.WALSequence {
		t.Fatalf("unexpected replay after restart: first=%+v replay=%+v", first, replay)
	}
	before := eng2.StateSnapshot()
	conflict := limitOrderCommand(2, "persist-cid", "persist-key", true, 1_010_000, 100)
	if _, err := submitCommandRaw(t, eng2, conflict); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict after restart error = %v, want ErrIdempotencyConflict", err)
	}
	if !reflect.DeepEqual(before, eng2.StateSnapshot()) {
		t.Fatal("conflict after restart changed state")
	}
	if err := eng2.CloseWithError(); err != nil {
		t.Fatalf("close restarted engine: %v", err)
	}
	if records := strictWALRecords(t, path, cfg); len(records) != 12 {
		t.Fatalf("WAL records after restart replay/conflict = %d, want 12", len(records))
	}
}

func TestStage36OpenEngineRejectsCorruptedWALAndReleasesLock(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "corrupt-cid", "corrupt-key", true, 1_000_000, 100))
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	corrupted := append([]byte(nil), raw...)
	corrupted[len(corrupted)-1] ^= 0xff
	if err := os.WriteFile(path, corrupted, 0o600); err != nil {
		t.Fatalf("write corrupted WAL: %v", err)
	}
	beforeHash := fileDigest(t, path)
	beforeEntries := dirEntryNames(t, dir)

	if _, err := OpenEngineWithConfig(path, cfg); !errors.Is(err, wal.ErrCorruptWAL) || !errors.Is(err, wal.ErrCRCMismatch) {
		t.Fatalf("OpenEngine corrupted error = %v, want ErrCorruptWAL/ErrCRCMismatch", err)
	}
	if afterHash := fileDigest(t, path); afterHash != beforeHash {
		t.Fatal("corrupted WAL bytes were modified")
	}
	if afterEntries := dirEntryNames(t, dir); !reflect.DeepEqual(beforeEntries, afterEntries) {
		t.Fatalf("directory entries changed: %v -> %v", beforeEntries, afterEntries)
	}
	// Startup failure must release the data fd lock: a strict open observes the
	// same corruption error, not ErrLocked.
	if _, err := wal.OpenStrict(path); !errors.Is(err, wal.ErrCRCMismatch) || errors.Is(err, wal.ErrLocked) {
		t.Fatalf("OpenStrict after failed startup = %v, want CRC error without lock", err)
	}
}

func TestStage36OpenEngineRejectsTruncatedWALTailNoTruncate(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "trunc-cid", "trunc-key", true, 1_000_000, 100))
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	truncated := append([]byte(nil), raw[:len(raw)-10]...)
	if err := os.WriteFile(path, truncated, 0o600); err != nil {
		t.Fatalf("write truncated WAL: %v", err)
	}
	beforeHash := fileDigest(t, path)
	beforeSize := len(truncated)
	if _, err := OpenEngineWithConfig(path, cfg); !errors.Is(err, wal.ErrCorruptWAL) || !errors.Is(err, wal.ErrTruncatedRecord) {
		t.Fatalf("OpenEngine truncated error = %v, want ErrCorruptWAL/ErrTruncatedRecord", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL after failure: %v", err)
	}
	if len(after) != beforeSize || fileDigest(t, path) != beforeHash {
		t.Fatal("truncated WAL was modified/truncated on startup failure")
	}
}

func TestStage36OpenEngineSingleInstanceLock(t *testing.T) {
	cfg := defaultTestEngineConfig()
	path := filepath.Join(t.TempDir(), "wal.log")
	eng := openEngineAt(t, path, cfg)
	if _, err := OpenEngineWithConfig(path, cfg); !errors.Is(err, wal.ErrLocked) {
		t.Fatalf("second open error = %v, want ErrLocked", err)
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	eng2 := openEngineAt(t, path, cfg)
	if _, ok := eng2.MarketBindingFor(MarketETH); !ok || !reflect.DeepEqual(mustBinding(t, eng2), cfg.Markets[0]) {
		t.Fatal("binding mismatch after reopen")
	}
}

func mustBinding(t *testing.T, eng *Engine) ledger.MarketBinding {
	t.Helper()
	b, ok := eng.MarketBindingFor(MarketETH)
	if !ok {
		t.Fatal("ETH binding missing")
	}
	return b
}

func TestStage36OpenEngineRejectsUnexpectedDirEntry(t *testing.T) {
	dir := t.TempDir()
	unexpected := filepath.Join(dir, "legacy.dat")
	if err := os.WriteFile(unexpected, []byte("legacy"), 0o600); err != nil {
		t.Fatalf("write unexpected entry: %v", err)
	}
	beforeEntries := dirEntryNames(t, dir)
	beforeHash := fileDigest(t, unexpected)
	path := filepath.Join(dir, "wal.log")
	if _, err := OpenEngineWithConfig(path, defaultTestEngineConfig()); !errors.Is(err, wal.ErrUnexpectedDataDirEntry) {
		t.Fatalf("OpenEngine error = %v, want ErrUnexpectedDataDirEntry", err)
	}
	if afterEntries := dirEntryNames(t, dir); !reflect.DeepEqual(beforeEntries, afterEntries) {
		t.Fatalf("directory entries changed: %v -> %v", beforeEntries, afterEntries)
	}
	if fileDigest(t, unexpected) != beforeHash {
		t.Fatal("unexpected entry was modified")
	}
}

type failingCloseWAL struct {
	closeErr error
}

func (f *failingCloseWAL) AppendExpected(uint64, wal.EventBatch) (uint64, error) {
	return 0, errors.New("not implemented")
}
func (f *failingCloseWAL) NextSequence() (uint64, error) { return 1, nil }
func (f *failingCloseWAL) LastWALSequence() uint64       { return 0 }
func (f *failingCloseWAL) ReadAllRecords() ([]wal.Record, error) {
	return nil, nil
}
func (f *failingCloseWAL) Close() error { return f.closeErr }

type readErrorWAL struct {
	closeErr      error
	closeCalled   bool
	cleanupCalled bool
}

func (r *readErrorWAL) AppendExpected(uint64, wal.EventBatch) (uint64, error) {
	return 0, errors.New("not implemented")
}
func (r *readErrorWAL) NextSequence() (uint64, error) { return 1, nil }
func (r *readErrorWAL) LastWALSequence() uint64       { return 0 }
func (r *readErrorWAL) ReadAllRecords() ([]wal.Record, error) {
	return nil, errors.New("injected read error")
}
func (r *readErrorWAL) Close() error {
	r.closeCalled = true
	return r.closeErr
}

func TestStage36StartupFailureClosesWALOnReadError(t *testing.T) {
	handle := &readErrorWAL{closeErr: errors.New("injected close error")}
	cleanupCalled := false
	_, err := newEngineFromWAL(handle, defaultTestEngineConfig(),
		filepath.Join(t.TempDir(), "wal.log.snapshot"), nil, func() error {
			cleanupCalled = true
			return nil
		})
	if err == nil {
		t.Fatal("newEngineFromWAL unexpectedly succeeded")
	}
	if !handle.closeCalled || !cleanupCalled {
		t.Fatalf("startup failure cleanup incomplete: close=%v cleanup=%v", handle.closeCalled, cleanupCalled)
	}
	if !errors.Is(err, handle.closeErr) {
		t.Fatalf("startup failure did not join close error: %v", err)
	}
}

func TestStage36CloseWithErrorPropagatesWALCloseError(t *testing.T) {
	closeErr := errors.New("injected close error")
	eng, err := newEngineFromWAL(&failingCloseWAL{closeErr: closeErr}, defaultTestEngineConfig(),
		filepath.Join(t.TempDir(), "wal.log.snapshot"), nil, nil)
	if err != nil {
		t.Fatalf("newEngineFromWAL: %v", err)
	}
	if err := eng.CloseWithError(); !errors.Is(err, closeErr) {
		t.Fatalf("CloseWithError = %v, want wrapped close error", err)
	}
}

// TestStage36FZ02IdempotencySurvivesSnapshotReplayRestart verifies FZ-02 that
// the permanent IdempotencyIndex survives Snapshot save/load, incremental WAL
// replay after Snapshot, Full Replay without Snapshot, and engine restart with
// deep equality; replays of order and management commands return the original
// persisted result without adding WAL records, conflicting hashes are rejected
// without overwriting or resurrecting records.
func TestStage36FZ02IdempotencySurvivesSnapshotReplayRestart(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)

	orderCmd := limitOrderCommand(2, "fz02-order", "fz02-order-key", true, 1_000_000, 100)
	orderReply := submitCommand(t, eng, orderCmd)
	creditCmd := Command{
		Type:            CmdSimulatedCredit,
		SimulatedCredit: &SimulatedCreditArgs{AccountID: 2, AssetID: "USDT", Amount: 5000},
		IdempotencyKey:  "fz02-credit-key", ClientID: "client-test", RequestID: "req-fz02-credit-key",
	}
	creditReply := submitCommand(t, eng, creditCmd)

	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	snapshotState := eng.StateSnapshot()
	if len(snapshotState.IdempotencyIndex) != 13 {
		t.Fatalf("snapshot idempotency entries = %d, want 13", len(snapshotState.IdempotencyIndex))
	}

	afterCmd := limitOrderCommand(3, "fz02-after", "fz02-after-key", false, 1_100_000, 200)
	afterReply := submitCommand(t, eng, afterCmd)
	finalState := eng.StateSnapshot()
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}

	loadedSnap, err := ledger.LoadSnapshotFile(SnapshotPathForWAL(path), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if !reflect.DeepEqual(loadedSnap.IdempotencyIndex, snapshotState.IdempotencyIndex) {
		t.Fatal("snapshot-loaded IdempotencyIndex differs from saved state")
	}

	dirFull := t.TempDir()
	copyDirFiles(t, dir, dirFull, map[string]bool{filepath.Base(SnapshotPathForWAL(path)): true})
	pathFull := filepath.Join(dirFull, "wal.log")
	if _, err := os.Stat(SnapshotPathForWAL(pathFull)); !os.IsNotExist(err) {
		t.Fatalf("full replay copy unexpectedly has snapshot: %v", err)
	}

	recordsBefore := strictWALRecords(t, path, cfg)
	if len(recordsBefore) != 14 {
		t.Fatalf("WAL records = %d, want 14 (11 bootstrap + 3 commands)", len(recordsBefore))
	}
	if len(finalState.IdempotencyIndex) != len(recordsBefore) {
		t.Fatalf("index entries = %d, want %d", len(finalState.IdempotencyIndex), len(recordsBefore))
	}

	engInc := openEngineAt(t, path, cfg)
	incState := engInc.StateSnapshot()
	if !reflect.DeepEqual(incState, finalState) {
		t.Fatal("Snapshot+Incremental state differs from pre-close state")
	}
	if !reflect.DeepEqual(incState.IdempotencyIndex, finalState.IdempotencyIndex) {
		t.Fatal("Snapshot+Incremental index differs from pre-close index")
	}
	for key, record := range incState.IdempotencyIndex {
		if record.Result.ExpiresAt != nil || record.Result.RetentionPolicy != wal.RetentionPolicyPermanent {
			t.Fatalf("key %+v is not permanent: %+v", key, record.Result)
		}
		if record.RequestHash != record.Result.RequestHash {
			t.Fatalf("key %+v hash mismatch", key)
		}
	}

	type replayCheck struct {
		name   string
		cmd    Command
		reply  Reply
		scope  wal.CommandType
		status wal.ResultKind
	}
	checks := []replayCheck{
		{"order", orderCmd, orderReply, wal.CommandPlaceLimit, wal.ResultOrder},
		{"management_credit", creditCmd, creditReply, wal.CommandSimulatedCredit, wal.ResultCreditApplied},
		{"order_after_snapshot", afterCmd, afterReply, wal.CommandPlaceLimit, wal.ResultOrder},
	}
	for _, check := range checks {
		t.Run("replay_"+check.name, func(t *testing.T) {
			replay := submitCommand(t, engInc, check.cmd)
			if !replay.IdempotentReplay {
				t.Fatalf("expected IdempotentReplay=true: %+v", replay)
			}
			if replay.WALSequence != check.reply.WALSequence ||
				replay.CommandSequence != check.reply.CommandSequence ||
				replay.EventSequenceStart != check.reply.EventSequenceStart ||
				replay.EventSequenceEnd != check.reply.EventSequenceEnd ||
				replay.OrderID != check.reply.OrderID {
				t.Fatalf("replay fields differ: original=%+v replay=%+v", check.reply, replay)
			}
			if replay.OriginalResponseSummary == nil || *replay.OriginalResponseSummary != *check.reply.OriginalResponseSummary {
				t.Fatalf("replay response summary differs: %+v", replay.OriginalResponseSummary)
			}
			if !reflect.DeepEqual(replay.ManagementResult, check.reply.ManagementResult) {
				t.Fatalf("replay ManagementResult differs: original=%+v replay=%+v", check.reply.ManagementResult, replay.ManagementResult)
			}
			if !reflect.DeepEqual(replay.MatchesSummary, check.reply.MatchesSummary) {
				t.Fatalf("replay MatchesSummary differs: original=%+v replay=%+v", check.reply.MatchesSummary, replay.MatchesSummary)
			}
			key := ledger.IdempotencyKey{ClientID: check.cmd.ClientID, Scope: check.scope, Key: check.cmd.IdempotencyKey}
			record, ok := engInc.StateSnapshot().IdempotencyIndex[key]
			if !ok || record.Result.ResultKind != check.status {
				t.Fatalf("replayed record missing or wrong kind: %+v ok=%v", record, ok)
			}
		})
	}

	beforeConflict := engInc.StateSnapshot()
	conflictCmd := limitOrderCommand(2, "fz02-order", "fz02-order-key", true, 1_000_001, 100)
	if _, err := submitCommandRaw(t, engInc, conflictCmd); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("conflict error = %v, want ErrIdempotencyConflict", err)
	}
	afterConflict := engInc.StateSnapshot()
	if !reflect.DeepEqual(beforeConflict.IdempotencyIndex, afterConflict.IdempotencyIndex) {
		t.Fatal("conflict overwrote or resurrected idempotency index")
	}
	replayAfterConflict := submitCommand(t, engInc, orderCmd)
	if !replayAfterConflict.IdempotentReplay || replayAfterConflict.WALSequence != orderReply.WALSequence {
		t.Fatalf("original key replay changed after conflict: %+v", replayAfterConflict)
	}
	if err := engInc.CloseWithError(); err != nil {
		t.Fatalf("close incremental engine: %v", err)
	}
	if recordsAfter := strictWALRecords(t, path, cfg); len(recordsAfter) != len(recordsBefore) {
		t.Fatalf("replay/conflict wrote WAL: before=%d after=%d", len(recordsBefore), len(recordsAfter))
	}

	engFull := openEngineAt(t, pathFull, cfg)
	fullState := engFull.StateSnapshot()
	if !reflect.DeepEqual(fullState, incState) {
		t.Fatal("Full Replay state differs from Snapshot+Incremental state")
	}
	if !reflect.DeepEqual(fullState.IdempotencyIndex, incState.IdempotencyIndex) {
		t.Fatal("Full Replay IdempotencyIndex differs from Snapshot+Incremental index")
	}
	fullReplay := submitCommand(t, engFull, creditCmd)
	if !fullReplay.IdempotentReplay || fullReplay.WALSequence != creditReply.WALSequence ||
		!reflect.DeepEqual(fullReplay.ManagementResult, creditReply.ManagementResult) {
		t.Fatalf("full replay command replay mismatch: %+v", fullReplay)
	}
	if err := engFull.CloseWithError(); err != nil {
		t.Fatalf("close full replay engine: %v", err)
	}
	if recordsFull := strictWALRecords(t, pathFull, cfg); len(recordsFull) != len(recordsBefore) {
		t.Fatalf("full replay wrote WAL: before=%d after=%d", len(recordsBefore), len(recordsFull))
	}
}
