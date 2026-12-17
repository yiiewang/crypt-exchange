package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

func stage236CDomainSpecs(specs map[Market]domain.MarketSpec) map[string]domain.MarketSpec {
	_, domainSpecs := buildMarketMaps(specs)
	return domainSpecs
}

// replayWALReferenceWithSpecsForTest builds an independent StateStore using
// only the exported WAL API and domain.StateStore.ApplyBatch.
func replayWALReferenceWithSpecsForTest(t *testing.T, walPath string, specs map[Market]domain.MarketSpec) (*domain.StateStore, []domain.EventBatch) {
	t.Helper()
	w, err := wal.Open(walPath)
	if err != nil {
		t.Fatalf("reference open WAL %s: %v", walPath, err)
	}
	batches, err := w.ReadAll()
	if err != nil {
		_ = w.Close()
		t.Fatalf("reference read WAL %s: %v", walPath, err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("reference close WAL %s: %v", walPath, err)
	}
	state := applyWALPrefixForTest(t, specs, batches, len(batches))
	return state, batches
}

func applyWALPrefixForTest(t *testing.T, specs map[Market]domain.MarketSpec, batches []domain.EventBatch, count int) *domain.StateStore {
	t.Helper()
	if count < 0 || count > len(batches) {
		t.Fatalf("apply prefix count %d out of range for %d batches", count, len(batches))
	}
	state := domain.NewStateStore(stage236CDomainSpecs(specs))
	for i := 0; i < count; i++ {
		next, err := state.ApplyBatch(batches[i])
		if err != nil {
			t.Fatalf("independent ApplyBatch batch %d (walSeq=%d): %v", i, batches[i].WALSequence, err)
		}
		state = next
	}
	return state
}

func readWALBatchesForTest(t *testing.T, walPath string) []domain.EventBatch {
	t.Helper()
	w, err := wal.Open(walPath)
	if err != nil {
		t.Fatalf("wal.Open(%s): %v", walPath, err)
	}
	batches, err := w.ReadAll()
	if err != nil {
		_ = w.Close()
		t.Fatalf("WAL ReadAll(%s): %v", walPath, err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("WAL Close(%s): %v", walPath, err)
	}
	return batches
}

func stage236CListSnapshotTemps(t *testing.T, dir, snapshotPath string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read snapshot dir %s: %v", dir, err)
	}
	prefix := testTempFilePrefix(snapshotPath)
	var out []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), prefix) {
			out = append(out, filepath.Join(dir, entry.Name()))
		}
	}
	return out
}

func assertStage236CNoSnapshotTemps(t *testing.T, dir, snapshotPath string) {
	t.Helper()
	if temps := stage236CListSnapshotTemps(t, dir, snapshotPath); len(temps) != 0 {
		t.Fatalf("leftover snapshot temp files: %v", temps)
	}
}

type stage236CSnapshotFixture struct {
	path         string
	snapPath     string
	dir          string
	specs        map[Market]domain.MarketSpec
	oldState     *domain.StateStore
	currentState *domain.StateStore
	oldSnapBytes []byte
	walBytes     []byte
}

// setupStage236COldSnapshotAt2WAL3 creates a real ETH WAL with two committed
// batches, saves Snapshot@2, then commits a third batch so the published state
// is at WAL sequence 3 while the official snapshot is still at sequence 2.
func setupStage236COldSnapshotAt2WAL3(t *testing.T) stage236CSnapshotFixture {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	specs := defaultMarketSpecs()
	eng := openTestEngine(t, path)

	testSubmit(t, eng, testWithIdem(testLimitCmd(false, "10000", "10"), "stage-c-limit", "stage-c-client"))
	testSubmit(t, eng, testWithIdem(testMarketCmd(true, "4"), "stage-c-market", "stage-c-client"))
	oldState := snapshotStateForAssertion(t, eng)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("initial SaveSnapshot@2: %v", err)
	}
	snapPath := eng.SnapshotPath()
	oldSnapBytes, err := os.ReadFile(snapPath)
	if err != nil {
		t.Fatalf("read old snapshot: %v", err)
	}
	testSubmit(t, eng, testWithIdem(testLimitCmd(true, "9000", "5"), "stage-c-bid", "stage-c-client"))
	currentState := snapshotStateForAssertion(t, eng)
	closeTestEngine(t, eng)
	walBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	return stage236CSnapshotFixture{
		path:         path,
		snapPath:     snapPath,
		dir:          dir,
		specs:        specs,
		oldState:     oldState,
		currentState: currentState,
		oldSnapBytes: oldSnapBytes,
		walBytes:     walBytes,
	}
}

func openTestEngineWithSpecs(t *testing.T, path string, specs map[Market]domain.MarketSpec) *Engine {
	t.Helper()
	eng, err := OpenEngineWithMarketSpecs(path, specs)
	if err != nil {
		t.Fatalf("OpenEngineWithMarketSpecs(%s): %v", path, err)
	}
	return eng
}

func assertStage236CSnapshotFileState(t *testing.T, snapPath string, wantSeq uint64, want *domain.StateStore) {
	t.Helper()
	loaded, err := loadSnapshot(snapPath)
	if err != nil {
		t.Fatalf("loadSnapshot(%s): %v", snapPath, err)
	}
	if loaded.LastAppliedWALSequence != wantSeq {
		t.Fatalf("snapshot %s sequence = %d want %d", snapPath, loaded.LastAppliedWALSequence, wantSeq)
	}
	if err := checkStateGraph(loaded); err != nil {
		t.Fatalf("snapshot state graph invalid: %v", err)
	}
	if want != nil {
		if err := checkStateEqual(want, loaded); err != nil {
			t.Fatalf("snapshot state mismatch: %v", err)
		}
	}
}

// ---------------------------------------------------------------------------
// C4-b: rename succeeded, parent directory fsync returned an error.
// ---------------------------------------------------------------------------

func TestStage236C4BParentDirSyncFailureReportsNewSnapshot(t *testing.T) {
	fx := setupStage236COldSnapshotAt2WAL3(t)
	batchesBefore := readWALBatchesForTest(t, fx.path)
	if len(batchesBefore) != 3 {
		t.Fatalf("fixture WAL batch count = %d want 3", len(batchesBefore))
	}
	prefix := applyWALPrefixForTest(t, fx.specs, batchesBefore, 2)
	full := applyWALPrefixForTest(t, fx.specs, batchesBefore, 3)
	if err := checkStateEqual(prefix, fx.oldState); err != nil {
		t.Fatalf("old snapshot state is not the WAL prefix@2: %v", err)
	}
	if err := checkStateEqual(full, fx.currentState); err != nil {
		t.Fatalf("current state is not the WAL prefix@3: %v", err)
	}

	eng := openTestEngine(t, fx.path)
	injected := errors.New("injected parent dir fsync failure")
	hooks := defaultSnapshotHooks()
	hooks.syncDir = func(string) error { return injected }
	eng.snapshotHooks = hooks
	if err := eng.SaveSnapshot(); !errors.Is(err, injected) {
		t.Fatalf("SaveSnapshot error = %v, want injected parent dir fsync error", err)
	}
	if eng.Failure() != nil {
		t.Fatalf("parent dir fsync failure unexpectedly fail-stopped engine: %v", eng.Failure())
	}
	assertStage236CNoSnapshotTemps(t, fx.dir, fx.snapPath)
	assertStage236CSnapshotFileState(t, fx.snapPath, 3, full)
	newSnapBytes, err := os.ReadFile(fx.snapPath)
	if err != nil {
		t.Fatalf("read renamed snapshot: %v", err)
	}
	if bytes.Equal(newSnapBytes, fx.oldSnapBytes) {
		t.Fatal("formal snapshot still contains old@2 bytes after rename + dir fsync failure")
	}

	// The failed SaveSnapshot must leave the Engine healthy and able to commit
	// further WAL batches S+1..N (S=3, N=7) without modifying the formal @S file.
	reply4 := testSubmit(t, eng, testLimitCmd(false, "10500", "8"))
	if reply4.OrderID != 4 || reply4.WALSequence != 4 || reply4.CommandSequence != 4 {
		t.Fatalf("tail command 4 reply mismatch: %+v", reply4)
	}
	reply5 := testSubmit(t, eng, testWithIdem(testMarketCmd(true, "4"), "c4b-tail-market", "c4b-client"))
	if reply5.OrderID != 5 || reply5.WALSequence != 5 || reply5.CommandSequence != 5 ||
		len(reply5.Matches) != 1 || reply5.Matches[0].ID != 1 {
		t.Fatalf("tail command 5 reply mismatch: %+v", reply5)
	}
	reply6 := testSubmit(t, eng, testWithIdem(testLimitCmd(true, "9000", "4"), "c4b-tail-bid", "c4b-client"))
	if reply6.OrderID != 6 || reply6.WALSequence != 6 || reply6.CommandSequence != 6 {
		t.Fatalf("tail command 6 reply mismatch: %+v", reply6)
	}
	reply7 := testSubmit(t, eng, testWithIdem(testCancelCmd(1), "c4b-tail-cancel", "c4b-client"))
	if reply7.OrderID != 1 || reply7.WALSequence != 7 || reply7.CommandSequence != 7 {
		t.Fatalf("tail command 7 reply mismatch: %+v", reply7)
	}
	if eng.Failure() != nil {
		t.Fatalf("Engine entered fail-stop during post-snapshot-error WAL commits: %v", eng.Failure())
	}
	if after, err := os.ReadFile(fx.snapPath); err != nil || !bytes.Equal(after, newSnapBytes) {
		t.Fatalf("formal snapshot@S changed while tail WAL commits were appended: err=%v", err)
	}
	closeTestEngine(t, eng)

	walBytesAfterN, err := os.ReadFile(fx.path)
	if err != nil {
		t.Fatalf("read WAL after tail commits: %v", err)
	}
	batchesN := readWALBatchesForTest(t, fx.path)
	if len(batchesN) != 7 {
		t.Fatalf("WAL batch count after tail commits = %d want 7", len(batchesN))
	}
	for i, batch := range batchesN {
		if batch.WALSequence != uint64(i+1) || batch.CommandSequence != uint64(i+1) {
			t.Fatalf("WAL batch %d sequences wal=%d command=%d want %d",
				i, batch.WALSequence, batch.CommandSequence, i+1)
		}
	}
	expectedN := applyWALPrefixForTest(t, fx.specs, batchesN, len(batchesN))
	prefixAtS := applyWALPrefixForTest(t, fx.specs, batchesN, 3)
	if err := checkStateGraph(expectedN); err != nil {
		t.Fatalf("expected@N state graph invalid: %v", err)
	}
	if err := checkStateEqual(full, prefixAtS); err != nil {
		t.Fatalf("Snapshot@S state does not match independent WAL prefix@3: %v", err)
	}

	assertC4BFinalState := func(t *testing.T, restored *domain.StateStore) {
		t.Helper()
		assertStateGraph(t, restored)
		assertStateEqual(t, expectedN, restored)
		assertNoRematch(t, expectedN, restored)
		if len(restored.Orders) != 6 || len(restored.Trades) != 2 || len(restored.IdempotencyIndex) != 6 {
			t.Fatalf("restored counts mismatch: orders=%d trades=%d idempotency=%d",
				len(restored.Orders), len(restored.Trades), len(restored.IdempotencyIndex))
		}
		if restored.LastAppliedWALSequence != 7 || restored.LastAppliedCommandSequence != 7 ||
			restored.NextOrderID != 7 || restored.NextTradeID != 3 {
			t.Fatalf("restored cursors mismatch: %+v", restored)
		}
		trade2 := restored.Trades[2]
		if trade2 == nil || trade2.MakerOrderID != 1 || trade2.TakerOrderID != 5 ||
			trade2.Price != testPrice(t, "10000") || trade2.Size != testQty(t, "4") {
			t.Fatalf("restored tail trade2 mismatch: %+v", trade2)
		}
		order1 := restored.Orders[1]
		if order1 == nil || order1.Status != domain.StatusCanceled ||
			order1.FilledSize != testQty(t, "8") || order1.CanceledSize != testQty(t, "2") ||
			order1.RemainingSize != 0 || order1.Limit != nil {
			t.Fatalf("restored partially-filled-then-canceled order1 mismatch: %+v", order1)
		}
		book := restored.Orderbooks["ETH"]
		if book == nil || len(book.Asks) != 1 || len(book.Bids) != 1 {
			t.Fatalf("restored ETH book shape mismatch: %+v", book)
		}
		ask := book.Asks[0]
		if ask.Price != testPrice(t, "10500") || ask.TotalVolume != testQty(t, "8") ||
			len(ask.Orders) != 1 || ask.Orders[0].OrderID != 4 {
			t.Fatalf("restored ETH ask book mismatch: %+v", ask)
		}
		bid := book.Bids[0]
		if bid.Price != testPrice(t, "9000") || bid.TotalVolume != testQty(t, "9") ||
			len(bid.Orders) != 2 || bid.Orders[0].OrderID != 3 || bid.Orders[1].OrderID != 6 {
			t.Fatalf("restored ETH bid FIFO mismatch: %+v", bid)
		}
		for _, want := range []struct {
			client string
			scope  domain.IdempotencyScope
			key    string
		}{
			{"stage-c-client", domain.ScopePlaceLimit, "stage-c-limit"},
			{"stage-c-client", domain.ScopePlaceMarket, "stage-c-market"},
			{"stage-c-client", domain.ScopePlaceLimit, "stage-c-bid"},
			{"c4b-client", domain.ScopePlaceMarket, "c4b-tail-market"},
			{"c4b-client", domain.ScopePlaceLimit, "c4b-tail-bid"},
			{"c4b-client", domain.ScopeCancel, "c4b-tail-cancel"},
		} {
			if _, ok := restored.LookupIdempotency(want.client, want.scope, want.key); !ok {
				t.Fatalf("restored idempotency key missing: %+v", want)
			}
		}
	}

	writeRecoveryDir := func(t *testing.T, snapBytes []byte) (string, string, string) {
		t.Helper()
		dir := t.TempDir()
		walPath := filepath.Join(dir, "wal.log")
		snapPath := SnapshotPathForWAL(walPath)
		if err := os.WriteFile(walPath, walBytesAfterN, 0o600); err != nil {
			t.Fatalf("write recovery WAL: %v", err)
		}
		if snapBytes != nil {
			if err := os.WriteFile(snapPath, snapBytes, 0o600); err != nil {
				t.Fatalf("write recovery snapshot: %v", err)
			}
		}
		return dir, walPath, snapPath
	}

	recoveryCases := []struct {
		name          string
		snapBytes     []byte
		wantSnapSeq   uint64
		wantSnapState *domain.StateStore
		wantFormal    bool
	}{
		{
			name:          "new_snapshot_at_S_with_wal_tail",
			snapBytes:     newSnapBytes,
			wantSnapSeq:   3,
			wantSnapState: full,
			wantFormal:    true,
		},
		{
			name:          "old_snapshot_at_S0_with_wal_tail",
			snapBytes:     fx.oldSnapBytes,
			wantSnapSeq:   2,
			wantSnapState: prefix,
			wantFormal:    true,
		},
		{
			name:       "missing_snapshot_full_wal_replay",
			snapBytes:  nil,
			wantFormal: false,
		},
	}
	for _, tc := range recoveryCases {
		t.Run(tc.name, func(t *testing.T) {
			dir, walPath, snapPath := writeRecoveryDir(t, tc.snapBytes)
			if tc.wantFormal {
				loaded, err := loadSnapshot(snapPath)
				if err != nil {
					t.Fatalf("load recovery snapshot: %v", err)
				}
				if loaded.LastAppliedWALSequence != tc.wantSnapSeq {
					t.Fatalf("recovery snapshot seq = %d want %d", loaded.LastAppliedWALSequence, tc.wantSnapSeq)
				}
				assertStateGraph(t, loaded)
				if err := checkStateEqual(tc.wantSnapState, loaded); err != nil {
					t.Fatalf("recovery snapshot state mismatch: %v", err)
				}
			} else if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("missing recovery snapshot unexpectedly exists: err=%v", err)
			}

			eng := openTestEngineWithSpecs(t, walPath, fx.specs)
			restored := snapshotStateForAssertion(t, eng)
			assertC4BFinalState(t, restored)
			closeTestEngine(t, eng)
			assertStage236CNoSnapshotTemps(t, dir, snapPath)

			if tc.wantFormal {
				after, err := os.ReadFile(snapPath)
				if err != nil || !bytes.Equal(after, tc.snapBytes) {
					t.Fatalf("recovery snapshot bytes changed during restart: err=%v", err)
				}
			} else if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("startup recreated formal snapshot after missing-state recovery: err=%v", err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// C4-c: deterministic three-state disk matrix (new / old / missing), plus
// a residual temp file that must never be promoted or loaded.
// ---------------------------------------------------------------------------

func TestStage236C4CThreeDiskObservationStatesRestore(t *testing.T) {
	fx := setupStage236COldSnapshotAt2WAL3(t)
	eng := openTestEngine(t, fx.path)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot@3: %v", err)
	}
	newSnapBytes, err := os.ReadFile(eng.SnapshotPath())
	if err != nil {
		t.Fatalf("read new snapshot@3: %v", err)
	}
	closeTestEngine(t, eng)
	if bytes.Equal(newSnapBytes, fx.oldSnapBytes) {
		t.Fatal("new@3 snapshot bytes unexpectedly equal old@2 snapshot bytes")
	}
	reference, batches := replayWALReferenceWithSpecsForTest(t, fx.path, fx.specs)
	if len(batches) != 3 {
		t.Fatalf("fixture batch count = %d want 3", len(batches))
	}

	writeStateDir := func(t *testing.T, snapBytes []byte, tempBytes []byte) (string, string, string) {
		t.Helper()
		dir := t.TempDir()
		walPath := filepath.Join(dir, "wal.log")
		snapPath := SnapshotPathForWAL(walPath)
		if err := os.WriteFile(walPath, fx.walBytes, 0o600); err != nil {
			t.Fatalf("write WAL: %v", err)
		}
		if snapBytes != nil {
			if err := os.WriteFile(snapPath, snapBytes, 0o600); err != nil {
				t.Fatalf("write snapshot: %v", err)
			}
		}
		tempPath := ""
		if tempBytes != nil {
			tempPath = snapPath + ".tmp-residual"
			if err := os.WriteFile(tempPath, tempBytes, 0o600); err != nil {
				t.Fatalf("write residual temp: %v", err)
			}
		}
		return dir, walPath, tempPath
	}

	cases := []struct {
		name         string
		snapBytes    []byte
		tempBytes    []byte
		wantSnapSeq  uint64
		wantSnapRead bool
	}{
		{name: "new_snapshot", snapBytes: newSnapBytes, wantSnapSeq: 3, wantSnapRead: true},
		{name: "old_snapshot", snapBytes: fx.oldSnapBytes, wantSnapSeq: 2, wantSnapRead: true},
		{name: "missing_snapshot_with_unusable_temp", snapBytes: nil, tempBytes: newSnapBytes[:SnapshotHeaderSize/2], wantSnapRead: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir, walPath, tempPath := writeStateDir(t, tc.snapBytes, tc.tempBytes)
			snapPath := SnapshotPathForWAL(walPath)
			if tc.wantSnapRead {
				loaded, err := loadSnapshot(snapPath)
				if err != nil {
					t.Fatalf("pre-restart loadSnapshot: %v", err)
				}
				if loaded.LastAppliedWALSequence != tc.wantSnapSeq {
					t.Fatalf("pre-restart snapshot seq = %d want %d", loaded.LastAppliedWALSequence, tc.wantSnapSeq)
				}
			}
			eng := openTestEngine(t, walPath)
			restored := snapshotStateForAssertion(t, eng)
			assertStateGraph(t, restored)
			assertStateEqual(t, reference, restored)
			assertNoRematch(t, reference, restored)
			closeTestEngine(t, eng)

			if tc.snapBytes == nil {
				if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("missing-snapshot restart unexpectedly created snapshot: err=%v", err)
				}
				if tc.tempBytes != nil {
					if after, err := os.ReadFile(tempPath); err != nil || !bytes.Equal(after, tc.tempBytes) {
						t.Fatalf("residual temp file modified or missing: err=%v", err)
					}
				}
				_ = dir
			} else {
				after, err := os.ReadFile(snapPath)
				if err != nil || !bytes.Equal(after, tc.snapBytes) {
					t.Fatalf("formal snapshot bytes changed during startup: err=%v", err)
				}
				if tc.wantSnapRead {
					loaded, err := loadSnapshot(snapPath)
					if err != nil || loaded.LastAppliedWALSequence != tc.wantSnapSeq {
						t.Fatalf("post-restart snapshot seq=%v err=%v want %d", loaded.LastAppliedWALSequence, err, tc.wantSnapSeq)
					}
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// C5-a: structurally valid WAL with semantically unreplayable old batch.
// ---------------------------------------------------------------------------

func TestStage236C5ASemanticUnreplayableOldBatchNotApplied(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openTestEngine(t, path)

	// Batches 1..3 (Snapshot@3 point).
	first := testWithIdem(testLimitCmd(false, "10000", "10"), "c5-limit", "c5-client")
	testSubmit(t, eng, first)
	testSubmit(t, eng, testWithIdem(testMarketCmd(true, "4"), "c5-market", "c5-client")) // trade 1
	testSubmit(t, eng, testWithIdem(testLimitCmd(true, "9000", "5"), "c5-bid", "c5-client"))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot@3: %v", err)
	}
	snapPath := eng.SnapshotPath()
	snapBytesBefore, err := os.ReadFile(snapPath)
	if err != nil {
		t.Fatalf("read snapshot@3: %v", err)
	}
	// Batches 4..7.
	testSubmit(t, eng, testLimitCmd(false, "11000", "6"))
	testSubmit(t, eng, testWithIdem(testMarketCmd(true, "4"), "c5-market-tail", "c5-client")) // trade 2
	secondBid := testSubmit(t, eng, testLimitCmd(true, "8000", "3"))
	testSubmit(t, eng, testLimitCmd(false, "12000", "2"))
	closeTestEngine(t, eng)

	// Build prefixState@3 and expected@7 before mutating the WAL.
	originalBatches := readWALBatchesForTest(t, path)
	if len(originalBatches) != 7 {
		t.Fatalf("WAL batch count = %d want 7", len(originalBatches))
	}
	prefixState := applyWALPrefixForTest(t, defaultMarketSpecs(), originalBatches, 3)
	expectedState := applyWALPrefixForTest(t, defaultMarketSpecs(), originalBatches, 7)
	snapshotLoaded, err := loadSnapshot(snapPath)
	if err != nil {
		t.Fatalf("load Snapshot@3: %v", err)
	}
	if err := checkStateEqual(prefixState, snapshotLoaded); err != nil {
		t.Fatalf("Snapshot@3 does not match independent prefix@3: %v", err)
	}
	_ = secondBid

	// Mutate top-level commandSequence of old batch seq=1: "1" -> "9" (equal length),
	// preserving frame structure/WALSequence continuity and recomputing CRC32.
	mutateRawRecord(t, path, 0, func(header, payload []byte) ([]byte, []byte) {
		payload = replacePayloadField(t, payload, `"commandSequence":1`, `"commandSequence":9`)
		return header, payload
	})
	if afterSnap, err := os.ReadFile(snapPath); err != nil || !bytes.Equal(afterSnap, snapBytesBefore) {
		t.Fatalf("snapshot@3 bytes changed during WAL mutation: err=%v", err)
	}

	// Step 1: exported WAL API must accept the mutated WAL structurally.
	w, err := wal.Open(path)
	if err != nil {
		t.Fatalf("mutated WAL failed structure validation at wal.Open: %v", err)
	}
	decoded, err := w.ReadAll()
	if err != nil {
		_ = w.Close()
		t.Fatalf("mutated WAL failed ReadAll structure validation: %v", err)
	}
	if len(decoded) != 7 {
		_ = w.Close()
		t.Fatalf("mutated WAL decoded batches = %d want 7", len(decoded))
	}
	for i, batch := range decoded {
		if batch.WALSequence != uint64(i+1) {
			_ = w.Close()
			t.Fatalf("mutated WAL batch %d WALSequence=%d want %d", i, batch.WALSequence, i+1)
		}
	}
	if decoded[0].CommandSequence != 9 {
		_ = w.Close()
		t.Fatalf("mutated old batch CommandSequence=%d want 9", decoded[0].CommandSequence)
	}
	// Also verify Scan and ReadFrom(4) via exported APIs.
	scanCount := 0
	var scannedOldCommand uint64
	if err := w.Scan(func(batch domain.EventBatch) error {
		scanCount++
		if batch.WALSequence == 1 {
			scannedOldCommand = batch.CommandSequence
		}
		return nil
	}); err != nil {
		_ = w.Close()
		t.Fatalf("mutated WAL Scan failed: %v", err)
	}
	if scanCount != 7 || scannedOldCommand != 9 {
		_ = w.Close()
		t.Fatalf("mutated WAL Scan count=%d oldCommand=%d want 7/9", scanCount, scannedOldCommand)
	}
	tail, err := w.ReadFrom(4)
	if err != nil {
		_ = w.Close()
		t.Fatalf("mutated WAL ReadFrom(4) failed: %v", err)
	}
	if len(tail) != 4 || tail[0].WALSequence != 4 || tail[3].WALSequence != 7 {
		_ = w.Close()
		t.Fatalf("mutated WAL ReadFrom(4) sequences mismatch: len=%d", len(tail))
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close validation WAL: %v", err)
	}

	// Step 2: wrong Apply must return domain.ErrInvalidSequence.
	wrongSeqBatch := decoded[0]
	prefixCopy := prefixState.Clone()
	if _, err := prefixCopy.ApplyBatch(wrongSeqBatch); !errors.Is(err, domain.ErrInvalidSequence) {
		t.Fatalf("ApplyBatch(old mutated batch) on prefix@3 error = %v, want %v", err, domain.ErrInvalidSequence)
	}
	emptyState := domain.NewStateStore(stage236CDomainSpecs(defaultMarketSpecs()))
	if _, err := emptyState.ApplyBatch(wrongSeqBatch); !errors.Is(err, domain.ErrInvalidSequence) {
		t.Fatalf("ApplyBatch(old mutated batch) on empty state error = %v, want %v", err, domain.ErrInvalidSequence)
	}

	// Step 3: restart Engine; old mutated batch must be skipped because snapshotSeq=3.
	eng = openTestEngine(t, path)
	restored := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, restored)
	assertStateEqual(t, expectedState, restored)
	assertNoRematch(t, expectedState, restored)
	if restored.LastAppliedWALSequence != 7 || restored.LastAppliedCommandSequence != 7 {
		t.Fatalf("restored cursors mismatch: wal=%d command=%d",
			restored.LastAppliedWALSequence, restored.LastAppliedCommandSequence)
	}
	closeTestEngine(t, eng)
	if afterSnap, err := os.ReadFile(snapPath); err != nil || !bytes.Equal(afterSnap, snapBytesBefore) {
		t.Fatalf("snapshot@3 bytes changed after restart: err=%v", err)
	}
	assertStage236CNoSnapshotTemps(t, dir, snapPath)
}

// ---------------------------------------------------------------------------
// C6: Snapshot cursor / WAL boundaries.
// ---------------------------------------------------------------------------

func TestStage236C6SnapshotWALBoundaries(t *testing.T) {
	t.Run("lag_S_lt_N_full_state_and_idempotency", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		specs := testSnapshotSpecs()
		eng, err := OpenEngineWithMarketSpecs(path, specs)
		if err != nil {
			t.Fatalf("OpenEngineWithMarketSpecs: %v", err)
		}
		limitCmd := testWithIdem(testLimitCmd(false, "10000", "10"), "c6-limit", "c6-client")
		marketCmd := testWithIdem(testMarketCmd(true, "4"), "c6-market", "c6-client")
		cancelCmd := testWithIdem(testCancelCmd(1), "c6-cancel", "c6-client")
		testSubmit(t, eng, limitCmd)  // batch 1
		testSubmit(t, eng, marketCmd) // batch 2, trade 1
		if err := eng.SaveSnapshot(); err != nil {
			t.Fatalf("SaveSnapshot@2: %v", err)
		}
		snapPath := eng.SnapshotPath()
		testSubmit(t, eng, cancelCmd)                         // batch 3
		testSubmit(t, eng, testLimitCmd(false, "11000", "5")) // batch 4
		btcCmd := testWithIdem(limitCmdForMarket(Market("BTC"), false, 110000, 500), "c6-btc", "c6-client")
		testSubmit(t, eng, btcCmd) // batch 5
		beforeClose := snapshotStateForAssertion(t, eng)
		closeTestEngine(t, eng)

		batches := readWALBatchesForTest(t, path)
		if len(batches) != 5 {
			t.Fatalf("WAL batch count = %d want 5", len(batches))
		}
		prefix2 := applyWALPrefixForTest(t, specs, batches, 2)
		expected5 := applyWALPrefixForTest(t, specs, batches, 5)
		loaded, err := loadSnapshot(snapPath)
		if err != nil {
			t.Fatalf("load Snapshot@2: %v", err)
		}
		if loaded.LastAppliedWALSequence != 2 || loaded.LastAppliedCommandSequence != 2 {
			t.Fatalf("snapshot cursors mismatch: %+v", loaded)
		}
		assertStateGraph(t, loaded)
		if err := checkStateEqual(prefix2, loaded); err != nil {
			t.Fatalf("Snapshot@2 mismatch vs independent prefix@2: %v", err)
		}
		// Verify exported ReadFrom(3) returns exactly 3..5.
		w, err := wal.Open(path)
		if err != nil {
			t.Fatalf("open WAL: %v", err)
		}
		from3, err := w.ReadFrom(3)
		if err != nil {
			_ = w.Close()
			t.Fatalf("ReadFrom(3): %v", err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("close WAL: %v", err)
		}
		if got := []uint64{from3[0].WALSequence, from3[1].WALSequence, from3[2].WALSequence}; !reflect.DeepEqual(got, []uint64{3, 4, 5}) {
			t.Fatalf("ReadFrom(3) sequences = %v want [3 4 5]", got)
		}
		// Snapshot idempotency metadata must match independent prefix@2.
		for _, key := range []struct {
			client string
			scope  domain.IdempotencyScope
			key    string
		}{
			{"c6-client", domain.ScopePlaceLimit, "c6-limit"},
			{"c6-client", domain.ScopePlaceMarket, "c6-market"},
		} {
			wantRes, ok := prefix2.LookupIdempotency(key.client, key.scope, key.key)
			if !ok {
				t.Fatalf("independent prefix missing idempotency %+v", key)
			}
			gotRes, ok := loaded.LookupIdempotency(key.client, key.scope, key.key)
			if !ok {
				t.Fatalf("snapshot missing idempotency %+v", key)
			}
			if err := compareIdempotencyResult(wantRes, gotRes); err != nil {
				t.Fatalf("snapshot idempotency %+v mismatch: %v", key, err)
			}
		}

		// Restart must replay only WAL 3..5.
		eng, err = OpenEngineWithMarketSpecs(path, specs)
		if err != nil {
			t.Fatalf("restart OpenEngineWithMarketSpecs: %v", err)
		}
		restored := snapshotStateForAssertion(t, eng)
		assertStateGraph(t, restored)
		assertStateEqual(t, expected5, restored)
		assertNoRematch(t, expected5, restored)
		if err := checkStateEqual(beforeClose, restored); err != nil {
			t.Fatalf("restored state mismatch vs pre-close state: %v", err)
		}
		if restored.LastAppliedWALSequence != 5 || restored.LastAppliedCommandSequence != 5 ||
			restored.NextOrderID != expected5.NextOrderID || restored.NextTradeID != expected5.NextTradeID {
			t.Fatalf("unexpected restored cursors: %+v", restored)
		}

		// Idempotent retry returns original result without appending WAL/trades.
		rawBeforeRetry, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read WAL before retry: %v", err)
		}
		retryLimit := testSubmit(t, eng, limitCmd)
		if !retryLimit.IdempotentReplay || retryLimit.OrderID != 1 {
			t.Fatalf("idempotent retry mismatch: %+v", retryLimit)
		}
		retryMarket := testSubmit(t, eng, marketCmd)
		if !retryMarket.IdempotentReplay || retryMarket.OrderID != 2 || len(retryMarket.Matches) != 1 {
			t.Fatalf("idempotent market retry mismatch: %+v", retryMarket)
		}
		if _, err := eng.Submit(context.Background(), testWithIdem(testMarketCmd(true, "5"), "c6-market", "c6-client")); !errors.Is(err, ErrIdempotencyConflict) {
			t.Fatalf("idempotency conflict error = %v want %v", err, ErrIdempotencyConflict)
		}
		if rawAfterRetry, err := os.ReadFile(path); err != nil || !bytes.Equal(rawAfterRetry, rawBeforeRetry) {
			t.Fatalf("retry/conflict unexpectedly changed WAL: err=%v", err)
		}
		if stateNow := snapshotStateForAssertion(t, eng); len(stateNow.Trades) != 1 {
			t.Fatalf("retry/conflict changed trades: %d", len(stateNow.Trades))
		}
		closeTestEngine(t, eng)
	})

	t.Run("equal_S_eq_N_with_semantic_mutation", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		eng := openTestEngine(t, path)
		limitCmd := testWithIdem(testLimitCmd(false, "10000", "10"), "c6b-limit", "c6b-client")
		testSubmit(t, eng, limitCmd)                        // batch 1
		testSubmit(t, eng, testMarketCmd(true, "4"))        // batch 2
		testSubmit(t, eng, testLimitCmd(true, "9000", "5")) // batch 3
		if err := eng.SaveSnapshot(); err != nil {
			t.Fatalf("SaveSnapshot@3: %v", err)
		}
		snapPath := eng.SnapshotPath()
		closeTestEngine(t, eng)

		batches := readWALBatchesForTest(t, path)
		if len(batches) != 3 {
			t.Fatalf("WAL batches = %d want 3", len(batches))
		}
		expected := applyWALPrefixForTest(t, defaultMarketSpecs(), batches, 3)
		mutateRawRecord(t, path, 0, func(header, payload []byte) ([]byte, []byte) {
			payload = replacePayloadField(t, payload, `"commandSequence":1`, `"commandSequence":5`)
			return header, payload
		})
		// Structure must remain valid after mutation.
		mutatedBatches := readWALBatchesForTest(t, path)
		if len(mutatedBatches) != 3 || mutatedBatches[0].CommandSequence != 5 {
			t.Fatalf("mutated WAL structure/command mismatch: len=%d command=%d",
				len(mutatedBatches), mutatedBatches[0].CommandSequence)
		}
		// Equal boundary S=N must not replay mutated old batch.
		eng = openTestEngine(t, path)
		restored := snapshotStateForAssertion(t, eng)
		assertStateGraph(t, restored)
		assertStateEqual(t, expected, restored)
		assertNoRematch(t, expected, restored)
		if restored.LastAppliedWALSequence != 3 || restored.LastAppliedCommandSequence != 3 {
			t.Fatalf("unexpected equal-boundary cursors: %+v", restored)
		}
		// Verify next command uses N+1 sequences/IDs and idempotent replay returns original.
		replay := testSubmit(t, eng, limitCmd)
		if !replay.IdempotentReplay || replay.OrderID != 1 {
			t.Fatalf("idempotent replay after equal-boundary restart mismatch: %+v", replay)
		}
		rawBeforeNext, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read WAL: %v", err)
		}
		next := testSubmit(t, eng, testLimitCmd(true, "8000", "2"))
		if next.OrderID != restored.NextOrderID ||
			next.WALSequence != restored.LastAppliedWALSequence+1 ||
			next.CommandSequence != restored.LastAppliedCommandSequence+1 ||
			next.EventSequenceStart != restored.LastAppliedEventSeq+1 {
			t.Fatalf("next command after S=N uses wrong IDs/sequences: %+v", next)
		}
		if rawAfterNext, err := os.ReadFile(path); err != nil || bytes.Equal(rawAfterNext, rawBeforeNext) {
			t.Fatalf("next command did not append WAL record as expected: err=%v", err)
		}
		closeTestEngine(t, eng)
		_ = snapPath
	})

	t.Run("ahead_S_gt_N", func(t *testing.T) {
		fx := setupStage236COldSnapshotAt2WAL3(t)
		eng := openTestEngine(t, fx.path)
		if err := eng.SaveSnapshot(); err != nil {
			t.Fatalf("SaveSnapshot@3: %v", err)
		}
		closeTestEngine(t, eng)
		snapBefore, err := os.ReadFile(fx.snapPath)
		if err != nil {
			t.Fatalf("read snapshot: %v", err)
		}
		records := readRawWALRecords(t, fx.path)
		if len(records) != 3 {
			t.Fatalf("WAL records = %d want 3", len(records))
		}
		if err := os.WriteFile(fx.path, bytes.Join(records[:2], nil), 0o600); err != nil {
			t.Fatalf("truncate WAL to 2 records: %v", err)
		}
		walAfter, _ := os.ReadFile(fx.path)
		eng2, err := OpenEngine(fx.path)
		if err == nil {
			closeTestEngine(t, eng2)
			t.Fatal("OpenEngine accepted snapshot S>N")
		}
		if !errors.Is(err, ErrSnapshotWALSequenceAhead) {
			t.Fatalf("OpenEngine error = %v want %v", err, ErrSnapshotWALSequenceAhead)
		}
		if eng2 != nil {
			t.Fatal("engine returned on S>N")
		}
		if afterSnap, readErr := os.ReadFile(fx.snapPath); readErr != nil || !bytes.Equal(afterSnap, snapBefore) {
			t.Fatalf("snapshot modified on S>N: err=%v", readErr)
		}
		if afterWal, readErr := os.ReadFile(fx.path); readErr != nil || !bytes.Equal(afterWal, walAfter) {
			t.Fatalf("WAL modified on S>N: err=%v", readErr)
		}
		w, openErr := wal.Open(fx.path)
		if openErr != nil {
			t.Fatalf("WAL lock not released after S>N: %v", openErr)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("close WAL: %v", err)
		}
		assertStage236CNoSnapshotTemps(t, fx.dir, fx.snapPath)
	})

	t.Run("gap_after_snapshot", func(t *testing.T) {
		fx := setupStage236COldSnapshotAt2WAL3(t)
		snapBefore, err := os.ReadFile(fx.snapPath)
		if err != nil {
			t.Fatalf("read snapshot: %v", err)
		}
		// Turn record 3 into record 4 (valid frame, WAL sequence gap 1,2,4).
		mutateRawRecord(t, fx.path, 2, func(header, payload []byte) ([]byte, []byte) {
			binary.BigEndian.PutUint64(header[8:16], 4)
			payload = replacePayloadField(t, payload, `"walSequence":3`, `"walSequence":4`)
			return header, payload
		})
		walAfter, _ := os.ReadFile(fx.path)
		eng, err := OpenEngine(fx.path)
		if err == nil {
			closeTestEngine(t, eng)
			t.Fatal("OpenEngine accepted WAL sequence gap")
		}
		if !errors.Is(err, wal.ErrSequenceGap) {
			t.Fatalf("OpenEngine error = %v want %v", err, wal.ErrSequenceGap)
		}
		if eng != nil {
			t.Fatal("engine returned on WAL gap")
		}
		if afterSnap, readErr := os.ReadFile(fx.snapPath); readErr != nil || !bytes.Equal(afterSnap, snapBefore) {
			t.Fatalf("snapshot modified on WAL gap: err=%v", readErr)
		}
		if afterWal, readErr := os.ReadFile(fx.path); readErr != nil || !bytes.Equal(afterWal, walAfter) {
			t.Fatalf("WAL modified on gap failure: err=%v", readErr)
		}
		w, openErr := wal.Open(fx.path)
		if openErr == nil {
			_ = w.Close()
			t.Fatal("wal.Open unexpectedly succeeded despite corrupted sequence gap")
		}
		if errors.Is(openErr, wal.ErrLocked) {
			t.Fatalf("WAL lock not released after gap failure: %v", openErr)
		}
		if !errors.Is(openErr, wal.ErrSequenceGap) {
			t.Fatalf("unexpected WAL open error after gap: %v", openErr)
		}
	})

	t.Run("replay_apply_failure_after_snapshot", func(t *testing.T) {
		fx := setupStage236COldSnapshotAt2WAL3(t)
		snapBefore, err := os.ReadFile(fx.snapPath)
		if err != nil {
			t.Fatalf("read snapshot: %v", err)
		}
		// Structurally valid WAL record seq=3 with wrong commandSequence (3 -> 9).
		mutateRawRecord(t, fx.path, 2, func(header, payload []byte) ([]byte, []byte) {
			payload = replacePayloadField(t, payload, `"commandSequence":3`, `"commandSequence":9`)
			return header, payload
		})
		// Exported WAL API must accept structure.
		w, err := wal.Open(fx.path)
		if err != nil {
			t.Fatalf("mutated WAL failed structure validation: %v", err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("close validation WAL: %v", err)
		}
		walAfter, _ := os.ReadFile(fx.path)
		eng, err := OpenEngine(fx.path)
		if err == nil {
			closeTestEngine(t, eng)
			t.Fatal("OpenEngine accepted semantically invalid WAL replay")
		}
		if !errors.Is(err, ErrInternalState) || !errors.Is(err, domain.ErrInvalidSequence) {
			t.Fatalf("OpenEngine error = %v want ErrInternalState + domain.ErrInvalidSequence", err)
		}
		if eng != nil {
			t.Fatal("engine returned on replay failure")
		}
		if afterSnap, readErr := os.ReadFile(fx.snapPath); readErr != nil || !bytes.Equal(afterSnap, snapBefore) {
			t.Fatalf("snapshot modified on replay failure: err=%v", readErr)
		}
		if afterWal, readErr := os.ReadFile(fx.path); readErr != nil || !bytes.Equal(afterWal, walAfter) {
			t.Fatalf("WAL modified on replay failure: err=%v", readErr)
		}
		w, openErr := wal.Open(fx.path)
		if openErr != nil {
			t.Fatalf("WAL lock not released after replay failure: %v", openErr)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("close WAL: %v", err)
		}
	})
}
