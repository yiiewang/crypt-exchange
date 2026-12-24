package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

type staticWALHandle struct {
	last uint64
}

func (s staticWALHandle) AppendExpected(uint64, wal.EventBatch) (uint64, error) {
	return 0, errors.New("not implemented")
}
func (s staticWALHandle) NextSequence() (uint64, error) { return s.last + 1, nil }
func (s staticWALHandle) LastWALSequence() uint64       { return s.last }
func (s staticWALHandle) ReadAllRecords() ([]wal.Record, error) {
	return nil, nil
}
func (s staticWALHandle) Close() error { return nil }

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}

func copyDirFiles(t *testing.T, src, dst string, skip map[string]bool) {
	t.Helper()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", src, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || skip[entry.Name()] {
			continue
		}
		copyFile(t, filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name()))
	}
}

func dirFileHashes(t *testing.T, dir string) map[string][32]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}
	out := make(map[string][32]byte, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		out[entry.Name()] = sha256.Sum256(data)
	}
	return out
}

func splitWALFrames(t *testing.T, data []byte) [][]byte {
	t.Helper()
	var frames [][]byte
	offset := 0
	for offset < len(data) {
		if len(data)-offset < wal.HeaderSize {
			t.Fatalf("short WAL header at %d", offset)
		}
		payloadLen := int(binary.BigEndian.Uint32(data[offset+24 : offset+28]))
		end := offset + wal.HeaderSize + payloadLen
		if end > len(data) {
			t.Fatalf("WAL frame at %d overruns file", offset)
		}
		frames = append(frames, append([]byte(nil), data[offset:end]...))
		offset = end
	}
	return frames
}

func buildLegacyWALFrame(seq uint64, payload []byte) []byte {
	record := make([]byte, wal.HeaderSize+len(payload))
	copy(record[0:4], wal.Magic)
	record[4] = wal.FormatVersion
	record[5] = wal.RecordTypeEventBatch
	binary.BigEndian.PutUint16(record[6:8], 0)
	binary.BigEndian.PutUint64(record[8:16], seq)
	binary.BigEndian.PutUint64(record[16:24], 0)
	binary.BigEndian.PutUint32(record[24:28], uint32(len(payload)))
	copy(record[wal.HeaderSize:], payload)
	h := crc32.NewIEEE()
	_, _ = h.Write(record[:28])
	_, _ = h.Write(payload)
	binary.BigEndian.PutUint32(record[28:32], h.Sum32())
	return record
}

func verifySnapshotIncrementalEqualsFullReplay(t *testing.T) {
	t.Helper()
	cfg := defaultTestEngineConfig()
	dirSnapshot := t.TempDir()
	pathSnapshot := filepath.Join(dirSnapshot, "wal.log")
	eng := openEngineAt(t, pathSnapshot, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "inc-ask", "inc-ask-key", false, 1_100_000, 500))
	submitCommand(t, eng, limitOrderCommand(3, "inc-bid", "inc-bid-key", true, 900_000, 300))
	submitCommand(t, eng, marketOrderCommand(3, "inc-buy", "inc-buy-key", true, 200))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	if len(eng.StateSnapshot().Orders) != 3 {
		t.Fatalf("expected 3 orders at snapshot point")
	}
	submitCommand(t, eng, limitOrderCommand(2, "inc-bid-2", "inc-bid-2-key", true, 950_000, 100))
	submitCommand(t, eng, cancelOrderCommand(2, 4, MarketETH, "inc-cancel-key"))
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}

	dirFull := t.TempDir()
	copyDirFiles(t, dirSnapshot, dirFull, map[string]bool{filepath.Base(SnapshotPathForWAL(pathSnapshot)): true})
	pathFull := filepath.Join(dirFull, "wal.log")
	if _, err := os.Stat(SnapshotPathForWAL(pathFull)); !os.IsNotExist(err) {
		t.Fatalf("full replay copy unexpectedly has snapshot: %v", err)
	}

	engInc := openEngineAt(t, pathSnapshot, cfg)
	stateInc := engInc.StateSnapshot()
	if err := engInc.CloseWithError(); err != nil {
		t.Fatalf("close incremental engine: %v", err)
	}
	engFull := openEngineAt(t, pathFull, cfg)
	stateFull := engFull.StateSnapshot()
	if err := engFull.CloseWithError(); err != nil {
		t.Fatalf("close full replay engine: %v", err)
	}

	if !reflect.DeepEqual(stateInc, stateFull) {
		t.Fatal("Snapshot+Incremental state differs from Full Replay state")
	}
	if stateInc.Cursors.LastAppliedWALSequence != 16 {
		t.Fatalf("recovered WAL sequence = %d, want 16", stateInc.Cursors.LastAppliedWALSequence)
	}
	if len(stateInc.Orders) != 4 || len(stateInc.Trades) != 1 || stateInc.LastPlacementSeq == 0 {
		t.Fatalf("unexpected recovered facts: orders=%d trades=%d placementSeq=%d",
			len(stateInc.Orders), len(stateInc.Trades), stateInc.LastPlacementSeq)
	}
	for id, trade := range stateInc.Trades {
		if trade.Settlement == nil {
			t.Fatalf("trade %d missing settlement after recovery", id)
		}
	}
	if len(stateInc.IdempotencyIndex) != 16 {
		t.Fatalf("recovered idempotency entries = %d, want 16", len(stateInc.IdempotencyIndex))
	}
	if !stateInc.Control.FundsModeEnabled || !stateInc.Control.FundsTradingEnabled {
		t.Fatalf("recovered control flags invalid: %+v", stateInc.Control)
	}
	if !reflect.DeepEqual(stateInc.Markets, stateFull.Markets) || !reflect.DeepEqual(stateInc.Orderbooks, stateFull.Orderbooks) {
		t.Fatal("markets/orderbooks differ between recovery paths")
	}
	if !reflect.DeepEqual(stateInc.Cursors, stateFull.Cursors) ||
		!reflect.DeepEqual(stateInc.IdempotencyIndex, stateFull.IdempotencyIndex) {
		t.Fatal("cursors/idempotency index differ between recovery paths")
	}
	payloadInc, err := ledger.EncodeSnapshotPayload(stateInc)
	if err != nil {
		t.Fatalf("encode incremental state: %v", err)
	}
	payloadFull, err := ledger.EncodeSnapshotPayload(stateFull)
	if err != nil {
		t.Fatalf("encode full replay state: %v", err)
	}
	if string(payloadInc) != string(payloadFull) {
		t.Fatal("canonical payload bytes differ between recovery paths")
	}
}

func TestStage36RecoverySnapshotIncrementalEqualsFullReplay(t *testing.T) {
	verifySnapshotIncrementalEqualsFullReplay(t)
}

func TestStage36SnapshotReplayRecomputeConsistency(t *testing.T) {
	verifySnapshotIncrementalEqualsFullReplay(t)
}

func TestStage36RecoveryRejectsBoundaryMismatch(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ledger.StateStore)
	}{
		{"commandSequence", func(s *ledger.StateStore) { s.Cursors.LastAppliedCommandSequence++ }},
		{"eventSequence", func(s *ledger.StateStore) { s.Cursors.LastAppliedEventSequence++ }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := defaultTestEngineConfig()
			dir := t.TempDir()
			path := filepath.Join(dir, "wal.log")
			eng := openEngineAt(t, path, cfg)
			bootstrapTrading(t, eng)
			submitCommand(t, eng, limitOrderCommand(2, "boundary", "boundary-key", true, 1_000_000, 100))
			if err := eng.SaveSnapshot(); err != nil {
				t.Fatalf("SaveSnapshot: %v", err)
			}
			if err := eng.CloseWithError(); err != nil {
				t.Fatalf("CloseWithError: %v", err)
			}
			snapPath := SnapshotPathForWAL(path)
			state, err := ledger.LoadSnapshotFile(snapPath, cfg.Markets, cfg.MaxIdempotencyEntries)
			if err != nil {
				t.Fatalf("LoadSnapshotFile: %v", err)
			}
			tc.mutate(state)
			if err := ledger.SaveSnapshotFile(snapPath, state); err != nil {
				t.Fatalf("SaveSnapshotFile mutated: %v", err)
			}
			beforeHashes := dirFileHashes(t, dir)
			if _, err := OpenEngineWithConfig(path, cfg); !errors.Is(err, errRecoveryBoundary) {
				t.Fatalf("OpenEngine error = %v, want errRecoveryBoundary", err)
			}
			if afterHashes := dirFileHashes(t, dir); !reflect.DeepEqual(beforeHashes, afterHashes) {
				t.Fatal("boundary mismatch failure modified files")
			}
		})
	}
}

func TestStage36RecoveryRejectsPrefixGap(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "gap-1", "gap-key-1", true, 1_000_000, 100))
	submitCommand(t, eng, limitOrderCommand(2, "gap-2", "gap-key-2", true, 1_100_000, 100))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	frames := splitWALFrames(t, raw)
	if len(frames) != 13 {
		t.Fatalf("WAL frames = %d, want 13", len(frames))
	}
	// Drop frame index 5 (WAL sequence 6) creating a prefix gap before snapshot S=13.
	gapped := make([]byte, 0)
	for i, frame := range frames {
		if i == 5 {
			continue
		}
		gapped = append(gapped, frame...)
	}
	if err := os.WriteFile(path, gapped, 0o600); err != nil {
		t.Fatalf("write gapped WAL: %v", err)
	}
	beforeHashes := dirFileHashes(t, dir)
	if _, err := OpenEngineWithConfig(path, cfg); !errors.Is(err, wal.ErrCorruptWAL) || !errors.Is(err, wal.ErrSequenceGap) {
		t.Fatalf("OpenEngine prefix gap error = %v, want ErrCorruptWAL/ErrSequenceGap", err)
	}
	if afterHashes := dirFileHashes(t, dir); !reflect.DeepEqual(beforeHashes, afterHashes) {
		t.Fatal("prefix gap failure modified files")
	}
}

func TestStage36RecoveryRejectsIncrementalFirstGap(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openEngineAt(t, path, cfg)
	submitCommand(t, eng, withMeta(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 1, AccountType: wal.AccountSystem}}, 1))
	submitCommand(t, eng, withMeta(Command{Type: CmdCreateAccount, CreateAccount: &CreateAccountArgs{AccountID: 2, AccountType: wal.AccountUser}}, 2))
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	records := strictWALRecords(t, path, cfg)
	if len(records) != 2 {
		t.Fatalf("WAL records = %d, want 2", len(records))
	}
	genesis, err := ledger.NewGenesisState(cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	stateS, err := ledger.ApplyBatch(genesis, records[0].Batch, records[0].WALSequence)
	if err != nil {
		t.Fatalf("apply first record: %v", err)
	}
	handle := staticWALHandle{last: 2}
	// Sanity: continuous incremental replay succeeds.
	if recovered, err := recoverState(handle, cfg, stateS, records); err != nil {
		t.Fatalf("valid incremental recovery failed: %v", err)
	} else if recovered.Cursors.LastAppliedWALSequence != 2 {
		t.Fatalf("recovered sequence = %d, want 2", recovered.Cursors.LastAppliedWALSequence)
	}
	// Simulate a gap at the first incremental record (sequence 3 instead of 2).
	gapped := []wal.Record{records[0], records[1]}
	gapped[1].WALSequence = 3
	gapped[1].Batch.WALSequence = 3
	if _, err := recoverState(handle, cfg, stateS, gapped); !errors.Is(err, errRecoveryBoundary) {
		t.Fatalf("incremental gap error = %v, want errRecoveryBoundary", err)
	}
}

func TestStage36RecoveryRejectsSnapshotAheadOfWAL(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dirFull := t.TempDir()
	pathFull := filepath.Join(dirFull, "wal.log")
	engFull := openEngineAt(t, pathFull, cfg)
	bootstrapTrading(t, engFull)
	submitCommand(t, engFull, limitOrderCommand(2, "ahead-1", "ahead-key-1", true, 1_000_000, 100))
	submitCommand(t, engFull, limitOrderCommand(2, "ahead-2", "ahead-key-2", true, 1_100_000, 100))
	if err := engFull.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	snapshotState := engFull.StateSnapshot()
	if err := engFull.CloseWithError(); err != nil {
		t.Fatalf("close full engine: %v", err)
	}

	dirMix := t.TempDir()
	pathMix := filepath.Join(dirMix, "wal.log")
	engShort := openEngineAt(t, pathMix, cfg)
	for i, cmd := range bootstrapCommands()[:3] {
		submitCommand(t, engShort, withMeta(cmd, i+1))
	}
	if err := engShort.CloseWithError(); err != nil {
		t.Fatalf("close short engine: %v", err)
	}
	if err := ledger.SaveSnapshotFile(SnapshotPathForWAL(pathMix), snapshotState); err != nil {
		t.Fatalf("write full snapshot beside short WAL: %v", err)
	}
	beforeHashes := dirFileHashes(t, dirMix)
	if _, err := OpenEngineWithConfig(pathMix, cfg); !errors.Is(err, errRecoveryBoundary) {
		t.Fatalf("snapshot ahead error = %v, want errRecoveryBoundary", err)
	}
	if afterHashes := dirFileHashes(t, dirMix); !reflect.DeepEqual(beforeHashes, afterHashes) {
		t.Fatal("snapshot ahead failure modified files")
	}
	// Lock must have been released; a strict open without validator reports the
	// snapshot validation requirement rather than ErrLocked.
	if _, err := wal.OpenStrict(pathMix); !errors.Is(err, wal.ErrSnapshotValidationRequired) || errors.Is(err, wal.ErrLocked) {
		t.Fatalf("OpenStrict after failed recovery = %v, want snapshot validation required without lock", err)
	}
}

func TestStage36RecoveryRejectsSnapshotConfigMismatch(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "cfg", "cfg-key", true, 1_000_000, 100))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	beforeHashes := dirFileHashes(t, dir)

	cfgMax := cfg
	cfgMax.MaxIdempotencyEntries = cfg.MaxIdempotencyEntries + 1
	if _, err := OpenEngineWithConfig(path, cfgMax); err == nil || !errors.Is(err, ledger.ErrSnapshotInvalidPayload) {
		t.Fatalf("OpenEngine maxIdempotencyEntries mismatch error = %v, want ErrSnapshotInvalidPayload", err)
	}
	if afterHashes := dirFileHashes(t, dir); !reflect.DeepEqual(beforeHashes, afterHashes) {
		t.Fatal("maxIdempotencyEntries mismatch failure modified files")
	}

	cfgPrecision := cfg
	cfgPrecision.Markets = []ledger.MarketBinding{{
		Market: "ETH", BaseAssetID: "ETH", QuoteAssetID: "USDT",
		PriceScale: 100, QtyScale: 100, TickSize: 2, LotSize: 1,
	}}
	if _, err := OpenEngineWithConfig(path, cfgPrecision); err == nil || !errors.Is(err, ledger.ErrSnapshotInvalidState) {
		t.Fatalf("OpenEngine market binding mismatch error = %v, want ErrSnapshotInvalidState", err)
	}
	if afterHashes := dirFileHashes(t, dir); !reflect.DeepEqual(beforeHashes, afterHashes) {
		t.Fatal("market binding mismatch failure modified files")
	}
}

func TestStage36RecoveryRejectsLegacyDataUnchanged(t *testing.T) {
	cfg := defaultTestEngineConfig()

	t.Run("legacy CXSN snapshot", func(t *testing.T) {
		dir := t.TempDir()
		snapPath := filepath.Join(dir, "wal.log.snapshot")
		if err := os.WriteFile(snapPath, []byte("CXSNlegacy"), 0o600); err != nil {
			t.Fatalf("write legacy snapshot: %v", err)
		}
		beforeHashes := dirFileHashes(t, dir)
		beforeEntries := dirEntryNames(t, dir)
		if _, err := OpenEngineWithConfig(filepath.Join(dir, "wal.log"), cfg); !errors.Is(err, wal.ErrLegacySnapshotFormat) {
			t.Fatalf("OpenEngine error = %v, want ErrLegacySnapshotFormat", err)
		}
		if afterEntries := dirEntryNames(t, dir); !reflect.DeepEqual(beforeEntries, afterEntries) {
			t.Fatalf("legacy snapshot directory entries changed: %v -> %v", beforeEntries, afterEntries)
		}
		if afterHashes := dirFileHashes(t, dir); !reflect.DeepEqual(beforeHashes, afterHashes) {
			t.Fatal("legacy snapshot bytes changed")
		}
	})

	t.Run("legacy domain WAL", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		payload := []byte(`{"walSequence":1,"commandSequence":1,"commandType":"PLACE_LIMIT","requestId":"r","idempotencyKey":"k","events":[{"type":"OrderAccepted","data":{"EventSeq":1,"Timestamp":1,"Market":"ETH","OrderID":1}}],"createdAt":0}`)
		if err := os.WriteFile(path, buildLegacyWALFrame(1, payload), 0o600); err != nil {
			t.Fatalf("write legacy WAL: %v", err)
		}
		beforeHashes := dirFileHashes(t, dir)
		beforeEntries := dirEntryNames(t, dir)
		if _, err := OpenEngineWithConfig(path, cfg); !errors.Is(err, wal.ErrLegacyWALFormat) {
			t.Fatalf("OpenEngine error = %v, want ErrLegacyWALFormat", err)
		}
		if afterEntries := dirEntryNames(t, dir); !reflect.DeepEqual(beforeEntries, afterEntries) {
			t.Fatalf("legacy WAL directory entries changed: %v -> %v", beforeEntries, afterEntries)
		}
		if afterHashes := dirFileHashes(t, dir); !reflect.DeepEqual(beforeHashes, afterHashes) {
			t.Fatal("legacy WAL bytes changed")
		}
	})
}

func TestStage36RecoveryEmptyWALAndSnapshot(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dirSrc := t.TempDir()
	pathSrc := filepath.Join(dirSrc, "wal.log")
	eng := openEngineAt(t, pathSrc, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "empty-wal", "empty-wal-key", true, 1_000_000, 100))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	snapshotState := eng.StateSnapshot()
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("write empty WAL: %v", err)
	}
	if err := ledger.SaveSnapshotFile(SnapshotPathForWAL(path), snapshotState); err != nil {
		t.Fatalf("write snapshot beside empty WAL: %v", err)
	}
	beforeHashes := dirFileHashes(t, dir)
	if _, err := OpenEngineWithConfig(path, cfg); !errors.Is(err, errRecoveryBoundary) {
		t.Fatalf("empty WAL + snapshot error = %v, want errRecoveryBoundary", err)
	}
	if afterHashes := dirFileHashes(t, dir); !reflect.DeepEqual(beforeHashes, afterHashes) {
		t.Fatal("empty WAL + snapshot failure modified files")
	}
}

func TestStage36RecoveryRejectsSnapshotOperatorMutation(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	eng := openEngineAt(t, path, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "mut", "mut-key", true, 1_000_000, 100))
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
	snapPath := SnapshotPathForWAL(path)
	data, err := os.ReadFile(snapPath)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	data[len(data)-1] ^= 0xff
	if err := os.WriteFile(snapPath, data, 0o600); err != nil {
		t.Fatalf("write mutated snapshot: %v", err)
	}
	beforeHashes := dirFileHashes(t, dir)
	if _, err := OpenEngineWithConfig(path, cfg); !errors.Is(err, ledger.ErrSnapshotCRCMismatch) {
		t.Fatalf("mutated snapshot error = %v, want ErrSnapshotCRCMismatch", err)
	}
	if afterHashes := dirFileHashes(t, dir); !reflect.DeepEqual(beforeHashes, afterHashes) {
		t.Fatal("mutated snapshot failure modified files")
	}
}

func TestStage36RuntimeCursorWALDivergenceFailStop(t *testing.T) {
	t.Run("next sequence divergence", func(t *testing.T) {
		eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
		bootstrapTrading(t, eng)
		state := eng.StateSnapshot()
		iw.nextSeqValue.Store(state.Cursors.LastAppliedWALSequence + 2)
		before := eng.StateSnapshot()
		callsBefore := iw.appendCalls.Load()
		_, err := submitCommandRaw(t, eng, limitOrderCommand(2, "div", "div-key", true, 1_000_000, 100))
		if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) {
			t.Fatalf("next sequence divergence error = %v, want fail-stop", err)
		}
		if iw.appendCalls.Load() != callsBefore {
			t.Fatal("cursor/WAL divergence wrote WAL")
		}
		if !reflect.DeepEqual(before, eng.StateSnapshot()) {
			t.Fatal("cursor/WAL divergence published state")
		}
	})
	t.Run("WAL last sequence divergence", func(t *testing.T) {
		eng, iw, _ := openInstrumentedEngine(t, defaultTestEngineConfig())
		bootstrapTrading(t, eng)
		state := eng.StateSnapshot()
		iw.lastSeqEnabled.Store(true)
		iw.lastSeqValue.Store(state.Cursors.LastAppliedWALSequence + 5)
		before := eng.StateSnapshot()
		callsBefore := iw.appendCalls.Load()
		_, err := submitCommandRaw(t, eng, limitOrderCommand(2, "div2", "div-key-2", true, 1_000_000, 100))
		if !errors.Is(err, ErrEngineFailed) || !errors.Is(err, ErrInternalState) {
			t.Fatalf("WAL last divergence error = %v, want fail-stop", err)
		}
		if iw.appendCalls.Load() != callsBefore {
			t.Fatal("state/WAL divergence wrote WAL")
		}
		if !reflect.DeepEqual(before, eng.StateSnapshot()) {
			t.Fatal("state/WAL divergence published state")
		}
	})
}

func TestStage36RecoveryPreservesLockDuringReadAllRecords(t *testing.T) {
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs path: %v", err)
	}
	var probeErr error
	afterOpenStrictHook = func() {
		_, probeErr = wal.OpenStrict(abs)
	}
	defer func() { afterOpenStrictHook = nil }()

	eng := openEngineAt(t, path, cfg)
	if !errors.Is(probeErr, wal.ErrLocked) {
		t.Fatalf("OpenStrict during recovery read = %v, want ErrLocked", probeErr)
	}
	if entries := dirEntryNames(t, dir); !reflect.DeepEqual(entries, []string{"wal.log"}) {
		t.Fatalf("unexpected directory entries after lock probe: %v", entries)
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}
}

func verifySIGKILLBoundaryRestart(t *testing.T) {
	t.Helper()
	cfg := defaultTestEngineConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	killed, err := runSIGKILLChild(t, path)
	if errors.Is(err, errCrashHelperUnsupported) {
		t.Skipf("SIGKILL helper unsupported on this platform: %v", err)
	}
	if err != nil {
		t.Fatalf("SIGKILL child helper: %v", err)
	}
	if !killed {
		t.Fatal("child process was not killed by SIGKILL")
	}
	records := strictWALRecords(t, path, cfg)
	if len(records) != 13 {
		t.Fatalf("WAL records after SIGKILL = %d, want 13", len(records))
	}
	loadedSnap, err := ledger.LoadSnapshotFile(SnapshotPathForWAL(path), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile after SIGKILL: %v", err)
	}
	if len(loadedSnap.Orders) != 1 {
		t.Fatalf("snapshot orders after SIGKILL = %d, want 1", len(loadedSnap.Orders))
	}

	dirInc := t.TempDir()
	copyDirFiles(t, dir, dirInc, nil)
	dirFull := t.TempDir()
	copyDirFiles(t, dir, dirFull, map[string]bool{filepath.Base(SnapshotPathForWAL(path)): true})

	engInc := openEngineAt(t, filepath.Join(dirInc, "wal.log"), cfg)
	stateInc := engInc.StateSnapshot()
	if err := engInc.CloseWithError(); err != nil {
		t.Fatalf("close incremental engine: %v", err)
	}
	engFull := openEngineAt(t, filepath.Join(dirFull, "wal.log"), cfg)
	stateFull := engFull.StateSnapshot()
	if err := engFull.CloseWithError(); err != nil {
		t.Fatalf("close full replay engine: %v", err)
	}
	if !reflect.DeepEqual(stateInc, stateFull) {
		t.Fatal("SIGKILL restart Snapshot+Incremental differs from Full Replay")
	}
	if stateInc.Cursors.LastAppliedWALSequence != 13 {
		t.Fatalf("recovered WAL sequence after SIGKILL = %d, want 13", stateInc.Cursors.LastAppliedWALSequence)
	}
	if len(stateInc.Orders) != 2 {
		t.Fatalf("recovered orders after SIGKILL = %d, want 2", len(stateInc.Orders))
	}
	if order, ok := stateInc.Orders[2]; !ok || order.Status != ledger.OrderOpen {
		t.Fatalf("order written before SIGKILL missing or wrong: %+v ok=%v", order, ok)
	}
}

func TestStage36SubprocessSIGKILLAfterWALBeforePublish(t *testing.T) {
	verifySIGKILLBoundaryRestart(t)
}

func TestStage36SubprocessSIGKILLBoundaryRestart(t *testing.T) {
	verifySIGKILLBoundaryRestart(t)
}

func TestStage36SnapshotAfterFailStopRecoversViaWALIncremental(t *testing.T) {
	cfg := defaultTestEngineConfig()
	eng, iw, abs := openInstrumentedEngine(t, cfg)
	bootstrapTrading(t, eng)
	submitCommand(t, eng, limitOrderCommand(2, "dec06-1", "dec06-key-1", true, 1_000_000, 100))
	published := eng.StateSnapshot()

	// Force AppendExpected to persist the batch but report a mismatched
	// sequence, so the Engine fail-stops without publishing the candidate.
	iw.appendSeqDiff.Store(1)
	if _, err := submitCommandRaw(t, eng, limitOrderCommand(2, "dec06-2", "dec06-key-2", true, 1_100_000, 100)); !errors.Is(err, ErrEngineFailed) {
		t.Fatalf("expected fail-stop, got %v", err)
	}
	if got := eng.StateSnapshot(); !reflect.DeepEqual(published, got) {
		t.Fatal("failed publish changed the published state")
	}
	if eng.Failure() == nil {
		t.Fatal("expected fail-stop state")
	}
	// DEC-06: SaveSnapshot after fail-stop saves the last published state.
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot after fail-stop: %v", err)
	}
	loaded, err := ledger.LoadSnapshotFile(SnapshotPathForWAL(abs), cfg.Markets, cfg.MaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("LoadSnapshotFile: %v", err)
	}
	if !reflect.DeepEqual(published, loaded) {
		t.Fatal("snapshot after fail-stop does not match last published state")
	}
	if err := eng.CloseWithError(); err != nil {
		t.Fatalf("CloseWithError: %v", err)
	}

	// Restart replays the WAL record written before the failed publish on top
	// of the snapshot boundary.
	reopened, err := OpenEngineWithConfig(abs, cfg)
	if err != nil {
		t.Fatalf("OpenEngineWithConfig after fail-stop snapshot: %v", err)
	}
	defer func() {
		if err := reopened.CloseWithError(); err != nil {
			t.Fatalf("close reopened engine: %v", err)
		}
	}()
	recovered := reopened.StateSnapshot()
	if recovered.Cursors.LastAppliedWALSequence != published.Cursors.LastAppliedWALSequence+1 {
		t.Fatalf("recovered WAL sequence = %d, want %d",
			recovered.Cursors.LastAppliedWALSequence, published.Cursors.LastAppliedWALSequence+1)
	}
	if len(recovered.Orders) != 2 {
		t.Fatalf("recovered orders = %d, want 2", len(recovered.Orders))
	}
	if order, ok := recovered.Orders[recovered.Cursors.NextOrderID-1]; !ok || order.ClientOrderID != "dec06-2" {
		t.Fatalf("incremental replay missing order from WAL record: %+v ok=%v", order, ok)
	}
}
