//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package engine

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/wal"
)

func stage236CRunSnapshotKill(t *testing.T, point crashPoint, path string) crashHelperResult {
	t.Helper()
	result := runCrashHelper(t, crashHelperConfig{Point: point, WALPath: path})
	if result.Signal != syscall.SIGKILL {
		t.Fatalf("child signal = %v want %v", result.Signal, syscall.SIGKILL)
	}
	return result
}

func assertStage236COldSnapshotStillAt2(t *testing.T, fx stage236CSnapshotFixture) {
	t.Helper()
	afterSnap, err := os.ReadFile(fx.snapPath)
	if err != nil {
		t.Fatalf("read formal snapshot: %v", err)
	}
	if !bytes.Equal(afterSnap, fx.oldSnapBytes) {
		t.Fatal("formal old snapshot bytes changed")
	}
	prefix2 := applyWALPrefixForTest(t, fx.specs, readWALBatchesForTest(t, fx.path), 2)
	assertStage236CSnapshotFileState(t, fx.snapPath, 2, prefix2)
}

func assertStage236CCrashRestoresFullWALReference(t *testing.T, path string, specs map[Market]domain.MarketSpec, wantSeq uint64) *domain.StateStore {
	t.Helper()
	reference, batches := replayWALReferenceWithSpecsForTest(t, path, specs)
	if uint64(len(batches)) != wantSeq {
		t.Fatalf("reference WAL batch count = %d want %d", len(batches), wantSeq)
	}
	eng := openTestEngineWithSpecs(t, path, specs)
	restored := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, restored)
	assertStateEqual(t, reference, restored)
	assertNoRematch(t, reference, restored)
	if restored.LastAppliedWALSequence != wantSeq {
		t.Fatalf("restored LastAppliedWALSequence = %d want %d", restored.LastAppliedWALSequence, wantSeq)
	}
	closeTestEngine(t, eng)
	return restored
}

// ---------------------------------------------------------------------------
// C1: Snapshot save-before-start crash.
// ---------------------------------------------------------------------------

func TestStage236C1SnapshotBeforeSaveRealCrash(t *testing.T) {
	t.Run("old_snapshot_exists", func(t *testing.T) {
		fx := setupStage236COldSnapshotAt2WAL3(t)
		prefix2 := applyWALPrefixForTest(t, fx.specs, readWALBatchesForTest(t, fx.path), 2)
		if err := checkStateEqual(prefix2, fx.oldState); err != nil {
			t.Fatalf("old snapshot state mismatch vs WAL prefix@2: %v", err)
		}
		stage236CRunSnapshotKill(t, crashPointSnapshotBeforeSave, fx.path)

		assertStage236COldSnapshotStillAt2(t, fx)
		assertStage236CNoSnapshotTemps(t, fx.dir, fx.snapPath)
		if afterWal, err := os.ReadFile(fx.path); err != nil || !bytes.Equal(afterWal, fx.walBytes) {
			t.Fatalf("WAL bytes changed by snapshot_before_save crash: err=%v", err)
		}
		restored := assertStage236CCrashRestoresFullWALReference(t, fx.path, fx.specs, 3)
		assertStage236CSnapshotFileState(t, fx.snapPath, 2, prefix2)
		if restored.LastAppliedWALSequence != 3 || len(restored.Trades) != 1 || len(restored.Orders) != 3 {
			t.Fatalf("unexpected restored state after C1-a: %+v", restored)
		}
	})

	t.Run("no_snapshot", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		eng := openTestEngine(t, path)
		testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
		testSubmit(t, eng, testMarketCmd(true, "4"))
		testSubmit(t, eng, testLimitCmd(true, "9000", "5"))
		closeTestEngine(t, eng)
		walBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read WAL: %v", err)
		}
		snapPath := SnapshotPathForWAL(path)
		if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected pre-existing snapshot: err=%v", err)
		}

		stage236CRunSnapshotKill(t, crashPointSnapshotBeforeSave, path)
		if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("snapshot created before save crash: err=%v", err)
		}
		assertStage236CNoSnapshotTemps(t, dir, snapPath)
		if afterWal, err := os.ReadFile(path); err != nil || !bytes.Equal(afterWal, walBytes) {
			t.Fatalf("WAL changed by snapshot_before_save crash: err=%v", err)
		}
		assertStage236CCrashRestoresFullWALReference(t, path, defaultMarketSpecs(), 3)
		if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("restart unexpectedly created snapshot: err=%v", err)
		}
	})
}

// ---------------------------------------------------------------------------
// C2: partial snapshot temp writes with real SIGKILL.
// ---------------------------------------------------------------------------

func TestStage236C2SnapshotTempPartialRealCrash(t *testing.T) {
	t.Run("header_partial_old_snapshot", func(t *testing.T) {
		fx := setupStage236COldSnapshotAt2WAL3(t)
		stage236CRunSnapshotKill(t, crashPointSnapshotTempPartialHeader, fx.path)

		assertStage236COldSnapshotStillAt2(t, fx)
		temps := stage236CListSnapshotTemps(t, fx.dir, fx.snapPath)
		if len(temps) != 1 {
			t.Fatalf("snapshot temp files = %v want exactly 1", temps)
		}
		info, err := os.Stat(temps[0])
		if err != nil {
			t.Fatalf("stat temp: %v", err)
		}
		if info.Size() <= 0 || info.Size() >= int64(SnapshotHeaderSize) {
			t.Fatalf("header partial temp size = %d want (0,%d)", info.Size(), SnapshotHeaderSize)
		}
		content, err := os.ReadFile(temps[0])
		if err != nil {
			t.Fatalf("read temp: %v", err)
		}
		if !strings.HasPrefix(string(content), SnapshotMagic[:min(4, len(content))]) {
			t.Fatalf("header partial temp does not start with snapshot magic: %q", content)
		}
		if _, err := loadSnapshot(temps[0]); err == nil {
			t.Fatal("partial header temp was accepted as a valid snapshot")
		}
		if afterWal, err := os.ReadFile(fx.path); err != nil || !bytes.Equal(afterWal, fx.walBytes) {
			t.Fatalf("WAL changed by partial temp crash: err=%v", err)
		}
		assertStage236CCrashRestoresFullWALReference(t, fx.path, fx.specs, 3)
		// Existing implementation ignores temp files and does not auto-clean them.
		if _, err := os.Stat(temps[0]); err != nil {
			t.Fatalf("temp file unexpectedly removed by startup: %v", err)
		}
		assertStage236COldSnapshotStillAt2(t, fx)
	})

	t.Run("payload_partial_old_snapshot", func(t *testing.T) {
		fx := setupStage236COldSnapshotAt2WAL3(t)
		stage236CRunSnapshotKill(t, crashPointSnapshotTempPartialPayload, fx.path)

		assertStage236COldSnapshotStillAt2(t, fx)
		temps := stage236CListSnapshotTemps(t, fx.dir, fx.snapPath)
		if len(temps) != 1 {
			t.Fatalf("snapshot temp files = %v want exactly 1", temps)
		}
		content, err := os.ReadFile(temps[0])
		if err != nil {
			t.Fatalf("read temp: %v", err)
		}
		if len(content) <= SnapshotHeaderSize {
			t.Fatalf("payload partial temp size = %d want > %d", len(content), SnapshotHeaderSize)
		}
		payloadLen := int(binary.BigEndian.Uint32(content[8:12]))
		if payloadLen <= 0 {
			t.Fatalf("payload partial header payload length = %d", payloadLen)
		}
		fullRecordLen := SnapshotHeaderSize + payloadLen
		if len(content) >= fullRecordLen {
			t.Fatalf("payload partial temp contains complete record: len=%d full=%d", len(content), fullRecordLen)
		}
		if _, err := loadSnapshot(temps[0]); err == nil {
			t.Fatal("partial payload temp was accepted as a valid snapshot")
		}
		restored := assertStage236CCrashRestoresFullWALReference(t, fx.path, fx.specs, 3)
		// Subsequent SaveSnapshot succeeds; its own temp file is consumed by rename.
		// Existing implementation does not auto-clean the stale crash temp file.
		eng := openTestEngine(t, fx.path)
		if err := eng.SaveSnapshot(); err != nil {
			closeTestEngine(t, eng)
			t.Fatalf("post-crash SaveSnapshot: %v", err)
		}
		assertStage236CSnapshotFileState(t, fx.snapPath, 3, restored)
		postSaveTemps := stage236CListSnapshotTemps(t, fx.dir, fx.snapPath)
		if len(postSaveTemps) != 1 || postSaveTemps[0] != temps[0] {
			closeTestEngine(t, eng)
			t.Fatalf("post-crash SaveSnapshot temp files = %v, want only stale %s", postSaveTemps, temps[0])
		}
		closeTestEngine(t, eng)
	})

	t.Run("no_snapshot_temp_ignored_and_full_replay", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		eng := openTestEngine(t, path)
		testSubmit(t, eng, testLimitCmd(false, "10000", "10"))
		testSubmit(t, eng, testMarketCmd(true, "4"))
		testSubmit(t, eng, testLimitCmd(true, "9000", "5"))
		expected := snapshotStateForAssertion(t, eng)
		closeTestEngine(t, eng)
		walBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read WAL: %v", err)
		}
		snapPath := SnapshotPathForWAL(path)
		stage236CRunSnapshotKill(t, crashPointSnapshotTempPartialPayload, path)

		if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("formal snapshot unexpectedly exists: err=%v", err)
		}
		temps := stage236CListSnapshotTemps(t, dir, snapPath)
		if len(temps) != 1 {
			t.Fatalf("snapshot temp files = %v want exactly 1", temps)
		}
		if afterWal, err := os.ReadFile(path); err != nil || !bytes.Equal(afterWal, walBytes) {
			t.Fatalf("WAL changed by no-snapshot partial crash: err=%v", err)
		}
		eng = openTestEngine(t, path)
		restored := snapshotStateForAssertion(t, eng)
		assertStateGraph(t, restored)
		assertStateEqual(t, expected, restored)
		assertNoRematch(t, expected, restored)
		closeTestEngine(t, eng)
		if _, err := os.Stat(snapPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("restart unexpectedly created formal snapshot: err=%v", err)
		}
		if _, err := os.Stat(temps[0]); err != nil {
			t.Fatalf("temp file unexpectedly left/removed inconsistently: %v", err)
		}
	})
}

// ---------------------------------------------------------------------------
// C3-a: complete temp file fsynced/closed, SIGKILL before rename.
// ---------------------------------------------------------------------------

func TestStage236C3FsyncBeforeRenameRealCrash(t *testing.T) {
	fx := setupStage236COldSnapshotAt2WAL3(t)
	reference3, batches := replayWALReferenceWithSpecsForTest(t, fx.path, fx.specs)
	if len(batches) != 3 {
		t.Fatalf("fixture batches = %d want 3", len(batches))
	}
	stage236CRunSnapshotKill(t, crashPointSnapshotBeforeRename, fx.path)

	assertStage236COldSnapshotStillAt2(t, fx)
	if afterWal, err := os.ReadFile(fx.path); err != nil || !bytes.Equal(afterWal, fx.walBytes) {
		t.Fatalf("WAL changed by before_rename crash: err=%v", err)
	}
	temps := stage236CListSnapshotTemps(t, fx.dir, fx.snapPath)
	if len(temps) != 1 {
		t.Fatalf("snapshot temp files = %v want exactly 1", temps)
	}
	tempState, err := loadSnapshot(temps[0])
	if err != nil {
		t.Fatalf("complete temp file should be a valid snapshot record: %v", err)
	}
	if tempState.LastAppliedWALSequence != 3 {
		t.Fatalf("complete temp snapshot seq = %d want 3", tempState.LastAppliedWALSequence)
	}
	assertStateGraph(t, tempState)
	if err := checkStateEqual(reference3, tempState); err != nil {
		t.Fatalf("complete temp snapshot state mismatch: %v", err)
	}
	assertStage236CCrashRestoresFullWALReference(t, fx.path, fx.specs, 3)
	if _, err := os.Stat(temps[0]); err != nil {
		t.Fatalf("temp file should remain and be ignored: %v", err)
	}
	assertStage236COldSnapshotStillAt2(t, fx)
}

// ---------------------------------------------------------------------------
// C4-a: rename completed, SIGKILL before parent dir fsync.
// ---------------------------------------------------------------------------

func TestStage236C4RenameBeforeDirSyncRealCrash(t *testing.T) {
	fx := setupStage236COldSnapshotAt2WAL3(t)
	reference3, batches := replayWALReferenceWithSpecsForTest(t, fx.path, fx.specs)
	if len(batches) != 3 {
		t.Fatalf("fixture batches = %d want 3", len(batches))
	}
	stage236CRunSnapshotKill(t, crashPointSnapshotAfterRenameBeforeDirSync, fx.path)

	assertStage236CNoSnapshotTemps(t, fx.dir, fx.snapPath)
	if afterWal, err := os.ReadFile(fx.path); err != nil || !bytes.Equal(afterWal, fx.walBytes) {
		t.Fatalf("WAL changed by rename/dirsync crash: err=%v", err)
	}
	newSnapBytes, err := os.ReadFile(fx.snapPath)
	if err != nil {
		t.Fatalf("read formal snapshot after rename crash: %v", err)
	}
	if bytes.Equal(newSnapBytes, fx.oldSnapBytes) {
		t.Fatal("formal snapshot still contains old@2 bytes after rename crash point")
	}
	loaded, err := loadSnapshot(fx.snapPath)
	if err != nil {
		t.Fatalf("load renamed snapshot: %v", err)
	}
	if loaded.LastAppliedWALSequence != 3 {
		t.Fatalf("renamed snapshot seq = %d want 3", loaded.LastAppliedWALSequence)
	}
	assertStateGraph(t, loaded)
	if err := checkStateEqual(reference3, loaded); err != nil {
		t.Fatalf("renamed snapshot state mismatch: %v", err)
	}
	assertStage236CCrashRestoresFullWALReference(t, fx.path, fx.specs, 3)
	assertStage236CSnapshotFileState(t, fx.snapPath, 3, reference3)
}

// ---------------------------------------------------------------------------
// C5-b: Snapshot@3 + four subsequent committed batches (multi-market/trade/
// cancel), then SIGKILL after all commits.
// ---------------------------------------------------------------------------

func TestStage236C5BSnapshotTailCommittedSIGKILL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	specs := testSnapshotSpecs()
	eng := openTestEngineWithSpecs(t, path, specs)

	testSubmit(t, eng, testLimitCmd(false, "10000", "10"))                            // batch 1
	testSubmit(t, eng, testMarketCmd(true, "4"))                                      // batch 2, trade
	btcBid := testSubmit(t, eng, limitCmdForMarket(Market("BTC"), true, 100000, 500)) // batch 3
	if btcBid.OrderID != 3 {
		t.Fatalf("unexpected BTC bid order: %+v", btcBid)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot@3: %v", err)
	}
	snapPath := eng.SnapshotPath()
	oldSnapBytes, err := os.ReadFile(snapPath)
	if err != nil {
		t.Fatalf("read snapshot@3: %v", err)
	}
	closeTestEngine(t, eng)

	triggers := []crashTrigger{
		{Type: "limit", Market: MarketETH, Bid: false, PriceTicks: testPrice(t, "11000"), QtyUnits: testQty(t, "5")},
		{Type: "market", Market: MarketETH, Bid: true, QtyUnits: testQty(t, "4")},
		{Type: "cancel", Market: Market("BTC"), OrderID: 3},
		{Type: "limit", Market: MarketETH, Bid: true, PriceTicks: testPrice(t, "9000"), QtyUnits: testQty(t, "2")},
	}
	cfg := crashHelperConfig{
		Point:       crashPointAfterCommittedCommands,
		WALPath:     path,
		MarketSpecs: specs,
		Triggers:    triggers,
	}
	result := runCrashHelper(t, cfg)
	if result.Signal != syscall.SIGKILL {
		t.Fatalf("child signal = %v want %v", result.Signal, syscall.SIGKILL)
	}
	afterSnap, err := os.ReadFile(snapPath)
	if err != nil || !bytes.Equal(afterSnap, oldSnapBytes) {
		t.Fatalf("old snapshot@3 bytes changed by post-snapshot tail SIGKILL: err=%v", err)
	}
	assertStage236CNoSnapshotTemps(t, dir, snapPath)
	seqs := walRecordSeqs(t, path)
	if len(seqs) != 7 {
		t.Fatalf("WAL sequence count = %d want 7", len(seqs))
	}
	for i, seq := range seqs {
		if seq != uint64(i+1) {
			t.Fatalf("WAL sequence[%d] = %d want %d", i, seq, i+1)
		}
	}
	fullRef, batches := replayWALReferenceWithSpecsForTest(t, path, specs)
	if len(batches) != 7 {
		t.Fatalf("reference batches = %d want 7", len(batches))
	}
	prefix3 := applyWALPrefixForTest(t, specs, batches, 3)
	loadedOld, err := loadSnapshot(snapPath)
	if err != nil {
		t.Fatalf("load old snapshot@3: %v", err)
	}
	if err := checkStateEqual(prefix3, loadedOld); err != nil {
		t.Fatalf("old snapshot@3 mismatch vs prefix@3: %v", err)
	}
	eng = openTestEngineWithSpecs(t, path, specs)
	restored := snapshotStateForAssertion(t, eng)
	assertStateGraph(t, restored)
	assertStateEqual(t, fullRef, restored)
	assertNoRematch(t, fullRef, restored)
	if restored.LastAppliedWALSequence != 7 || restored.LastAppliedCommandSequence != 7 {
		t.Fatalf("restored cursors mismatch: wal=%d command=%d",
			restored.LastAppliedWALSequence, restored.LastAppliedCommandSequence)
	}
	closeTestEngine(t, eng)
}

// ---------------------------------------------------------------------------
// C7-b: rich multi-market state at Snapshot@10 + WAL tail to 18 under the
// C2/C3/C4 snapshot crash boundaries.
// ---------------------------------------------------------------------------

func TestStage236C7BCompleteStateAcrossSnapshotCrashBoundaries(t *testing.T) {
	fx := buildStage236CC7Fixture(t)
	originalBatches := readWALBatchesForTest(t, fx.path)
	if len(originalBatches) != 18 {
		t.Fatalf("C7 fixture batches = %d want 18", len(originalBatches))
	}
	prefix10 := applyWALPrefixForTest(t, fx.specs, originalBatches, 10)
	full18 := applyWALPrefixForTest(t, fx.specs, originalBatches, 18)

	cases := []struct {
		name          string
		point         crashPoint
		wantTemp      string // "partial", "complete", "none"
		wantNewFormal bool
	}{
		{name: "temp_payload_partial", point: crashPointSnapshotTempPartialPayload, wantTemp: "partial", wantNewFormal: false},
		{name: "before_rename", point: crashPointSnapshotBeforeRename, wantTemp: "complete", wantNewFormal: false},
		{name: "after_rename_before_dir_sync", point: crashPointSnapshotAfterRenameBeforeDirSync, wantTemp: "none", wantNewFormal: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "wal.log")
			snapPath := SnapshotPathForWAL(path)
			if err := os.WriteFile(path, fx.walBytes, 0o600); err != nil {
				t.Fatalf("write WAL: %v", err)
			}
			if err := os.WriteFile(snapPath, fx.snapshotBytes, 0o600); err != nil {
				t.Fatalf("write snapshot@10: %v", err)
			}
			cfg := crashHelperConfig{
				Point:       tc.point,
				WALPath:     path,
				MarketSpecs: fx.specs,
			}
			result := runCrashHelper(t, cfg)
			if result.Signal != syscall.SIGKILL {
				t.Fatalf("child signal = %v want %v", result.Signal, syscall.SIGKILL)
			}
			if afterWal, err := os.ReadFile(path); err != nil || !bytes.Equal(afterWal, fx.walBytes) {
				t.Fatalf("WAL bytes changed at crash point %s: err=%v", tc.point, err)
			}
			formalBefore, err := os.ReadFile(snapPath)
			if err != nil {
				t.Fatalf("read formal snapshot after crash: %v", err)
			}
			temps := stage236CListSnapshotTemps(t, dir, snapPath)
			switch tc.wantTemp {
			case "none":
				if len(temps) != 0 {
					t.Fatalf("unexpected temp files at %s: %v", tc.point, temps)
				}
			case "partial", "complete":
				if len(temps) != 1 {
					t.Fatalf("temp files at %s = %v want exactly 1", tc.point, temps)
				}
			}
			if tc.wantNewFormal {
				if bytes.Equal(formalBefore, fx.snapshotBytes) {
					t.Fatalf("formal snapshot still old bytes after %s", tc.point)
				}
				loaded, err := loadSnapshot(snapPath)
				if err != nil {
					t.Fatalf("load renamed snapshot@18: %v", err)
				}
				if loaded.LastAppliedWALSequence != 18 {
					t.Fatalf("renamed snapshot seq = %d want 18", loaded.LastAppliedWALSequence)
				}
				assertStateGraph(t, loaded)
				if err := checkStateEqual(full18, loaded); err != nil {
					t.Fatalf("renamed snapshot@18 mismatch: %v", err)
				}
			} else {
				if !bytes.Equal(formalBefore, fx.snapshotBytes) {
					t.Fatalf("formal snapshot@10 changed at %s", tc.point)
				}
				loadedOld, err := loadSnapshot(snapPath)
				if err != nil || loadedOld.LastAppliedWALSequence != 10 {
					t.Fatalf("old formal snapshot@10 invalid after %s: seq=%v err=%v",
						tc.point, loadedOld.LastAppliedWALSequence, err)
				}
				if err := checkStateEqual(prefix10, loadedOld); err != nil {
					t.Fatalf("old formal snapshot@10 mismatch: %v", err)
				}
				if len(temps) == 1 {
					info, statErr := os.Stat(temps[0])
					if statErr != nil {
						t.Fatalf("stat temp: %v", statErr)
					}
					if tc.wantTemp == "complete" {
						tempState, loadErr := loadSnapshot(temps[0])
						if loadErr != nil {
							t.Fatalf("complete temp snapshot@18 failed to load: %v", loadErr)
						}
						if tempState.LastAppliedWALSequence != 18 {
							t.Fatalf("complete temp snapshot seq = %d want 18", tempState.LastAppliedWALSequence)
						}
						if err := checkStateEqual(full18, tempState); err != nil {
							t.Fatalf("complete temp snapshot@18 mismatch: %v", err)
						}
					} else {
						content, readErr := os.ReadFile(temps[0])
						if readErr != nil {
							t.Fatalf("read partial temp: %v", readErr)
						}
						if len(content) <= SnapshotHeaderSize {
							t.Fatalf("partial temp too small: len=%d", len(content))
						}
						payloadLen := int(binary.BigEndian.Uint32(content[8:12]))
						fullRecordLen := SnapshotHeaderSize + payloadLen
						if len(content) >= fullRecordLen {
							t.Fatalf("partial temp contains full record: len=%d full=%d", len(content), fullRecordLen)
						}
						_ = info
						if _, loadErr := loadSnapshot(temps[0]); loadErr == nil {
							t.Fatal("partial temp unexpectedly loaded as valid snapshot")
						}
					}
				}
			}
			// Restart must always produce the complete independent WAL reference@18.
			eng := openTestEngineWithSpecs(t, path, fx.specs)
			restored := snapshotStateForAssertion(t, eng)
			assertStateGraph(t, restored)
			assertStateEqual(t, full18, restored)
			assertNoRematch(t, full18, restored)
			if restored.LastAppliedWALSequence != 18 || restored.LastAppliedCommandSequence != 18 ||
				len(restored.Trades) != 6 || restored.NextOrderID != 17 || restored.NextTradeID != 7 {
				t.Fatalf("restored rich state mismatch at %s: %+v", tc.point, restored)
			}
			closeTestEngine(t, eng)
		})
	}
}

// ---------------------------------------------------------------------------
// C10-b: helper early-exit failure path must not hang or leak the WAL lock.
// ---------------------------------------------------------------------------

func TestStage236C10HelperFailureChildProcess(t *testing.T) {
	if os.Getenv("STAGE236C_HELPER_FAIL_CHILD") != "1" {
		return
	}
	path := os.Getenv("STAGE236C_HELPER_FAIL_WAL")
	if path == "" {
		t.Fatal("missing STAGE236C_HELPER_FAIL_WAL")
	}
	// Invalid trigger makes the nested crash-helper process exit before readiness;
	// runCrashHelper must fail cleanly after waiting/reaping it.
	runCrashHelper(t, crashHelperConfig{
		Point:   crashPointWALBeforeApply,
		WALPath: path,
		Trigger: crashTrigger{Type: "unsupported-trigger", Market: MarketETH},
	})
}

func TestStage236C10HelperEarlyExitCleanupNoHang(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	cmd := exec.Command(os.Args[0], "-test.run=^TestStage236C10HelperFailureChildProcess$")
	cmd.Env = append(os.Environ(),
		"STAGE236C_HELPER_FAIL_CHILD=1",
		"STAGE236C_HELPER_FAIL_WAL="+path,
	)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Start(); err != nil {
		t.Fatalf("start failure-path child test: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatalf("failure-path child test unexpectedly succeeded\noutput=%s", output.String())
		}
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("failure-path child wait error = %v, want *exec.ExitError\noutput=%s", err, output.String())
		}
		if !strings.Contains(output.String(), "before readiness") {
			t.Fatalf("failure-path child did not report readiness failure\noutput=%s", output.String())
		}
	case <-time.After(15 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("failure-path child test hung beyond 15s\noutput=%s", output.String())
	}
	// The helper must have exited and the OS released the WAL lock.
	w, err := wal.Open(path)
	if err != nil {
		t.Fatalf("WAL lock not released after helper early-exit failure: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close WAL: %v", err)
	}
	if files := stage236CListSnapshotTemps(t, dir, SnapshotPathForWAL(path)); len(files) != 0 {
		t.Fatalf("unexpected snapshot temp files after helper failure: %v", files)
	}
}
