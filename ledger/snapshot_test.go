package ledger

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func rebuildSnapshotRecord(p []byte) []byte {
	rec := make([]byte, SnapshotHeaderSize+len(p))
	copy(rec[0:4], SnapshotMagic)
	rec[4] = SnapshotFormatVersion
	rec[5] = SnapshotRecordType
	binary.BigEndian.PutUint32(rec[8:12], uint32(len(p)))
	copy(rec[SnapshotHeaderSize:], p)
	h := crc32.NewIEEE()
	_, _ = h.Write(rec[:12])
	_, _ = h.Write(p)
	binary.BigEndian.PutUint32(rec[12:16], h.Sum32())
	return rec
}

func snapshotTestGenesisBinding() MarketBinding {
	return MarketBinding{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}
}

func buildSnapshotTestState(t *testing.T) *StateStore {
	t.Helper()
	binding := snapshotTestGenesisBinding()
	state, err := NewGenesisState([]MarketBinding{binding}, 10)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	apply := func(batch wal.EventBatch) {
		t.Helper()
		next, err := ApplyBatch(state, batch, batch.WALSequence)
		if err != nil {
			t.Fatalf("apply seq %d: %v", batch.WALSequence, err)
		}
		state = next
	}
	apply(testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil))
	apply(testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated,
		&wal.AccountCreatedPayload{AccountID: 2, AccountType: wal.AccountSystem, Status: wal.AccountActive, CreatedAt: 10}, 2, nil))
	apply(testEventBatch(wal.CommandCreateAsset, wal.EventAssetCreated, assetCreatedPayload("BTC"), 3, nil))
	apply(testEventBatch(wal.CommandCreateAsset, wal.EventAssetCreated, assetCreatedPayload("USDT"), 4, nil))
	apply(testEventBatch(wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, &wal.FundsModePreparedPayload{
		ControlVersion:        1,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		ConfigHash:            state.Control.ConfigHash, Reason: "prepare", Actor: wal.ActorSystem,
	}, 5, nil))
	apply(testEventBatch(wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, &wal.FundsTradingActivatedPayload{
		ControlVersion:        2,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
		ConfigHash:            state.Control.ConfigHash, Reason: "activate", Actor: wal.ActorSystem,
	}, 6, nil))
	credit := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit-1")
	journal := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
	apply(makeSimulatedCreditBatch(7, credit, journal, creditVersionChanges(1, 2, 1, 1), false))

	accountType := wal.AccountUser
	accountID := uint64(1)
	state.IdempotencyIndex[IdempotencyKey{ClientID: "client-1", Scope: wal.CommandCreateAccount, Key: "key-1"}] = IdempotencyRecord{
		RequestHash: [32]byte{7},
		Result: wal.IdempotencyResult{
			ClientID: "client-1", Key: "key-1", Scope: wal.CommandCreateAccount,
			RequestHash: [32]byte{7}, ExecutionStatus: wal.ExecutionSucceeded,
			OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
			ManagementResult:        &wal.ManagementResult{AccountID: &accountID, AccountType: &accountType},
			WALSequence:             1, EventSequenceStart: 1, EventSequenceEnd: 1, CommandSequence: 1,
			CreatedAt: 100, RetentionPolicy: wal.RetentionPolicyPermanent, ResultKind: wal.ResultAccountCreated,
		},
	}
	state.Cursors.LastAppliedWALSequence = 7
	state.Cursors.LastAppliedEventSequence = 8
	state.Cursors.LastAppliedCommandSequence = 7
	state.Cursors.NextJournalID = 2
	state.Cursors.NextCreditID = 2
	if err := state.validateInvariants(); err != nil {
		t.Fatalf("test state invariants: %v", err)
	}
	if err := state.Cursors.ValidateState(state); err != nil {
		t.Fatalf("test state cursors: %v", err)
	}
	return state
}

func TestSnapshotCXS3RoundTripAndDeterminism(t *testing.T) {
	state := buildSnapshotTestState(t)
	record, err := EncodeSnapshotRecord(state)
	if err != nil {
		t.Fatalf("encode record: %v", err)
	}
	payload, err := EncodeSnapshotPayload(state)
	if err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	payload2, err := EncodeSnapshotPayload(state)
	if err != nil {
		t.Fatalf("encode payload second: %v", err)
	}
	if !bytes.Equal(payload, payload2) {
		t.Fatal("snapshot payload encoding is not deterministic")
	}
	decoded, err := DecodeSnapshotRecord(record, []MarketBinding{snapshotTestGenesisBinding()}, 10)
	if err != nil {
		t.Fatalf("decode record: %v", err)
	}
	if !reflect.DeepEqual(state, decoded) {
		t.Fatalf("round-trip state mismatch\nstate=%+v\ndecoded=%+v", state, decoded)
	}
	if decoded.Cursors.LastAppliedWALSequence != 7 || decoded.MaxIdempotencyEntries != 10 {
		t.Fatalf("decoded cursors/max = %+v/%d", decoded.Cursors, decoded.MaxIdempotencyEntries)
	}
}

func TestSnapshotCXS3Rejections(t *testing.T) {
	state := buildSnapshotTestState(t)
	payload, err := EncodeSnapshotPayload(state)
	if err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	record, err := EncodeSnapshotRecord(state)
	if err != nil {
		t.Fatalf("encode record: %v", err)
	}
	rebuildRecord := rebuildSnapshotRecord

	if _, err := DecodeSnapshotRecord([]byte("CXSNlegacy"), []MarketBinding{snapshotTestGenesisBinding()}, 10); !errors.Is(err, ErrSnapshotLegacyFormat) {
		t.Fatalf("legacy error = %v", err)
	}
	if _, err := DecodeSnapshotRecord([]byte("CXSNlegacy"), nil, 10); !errors.Is(err, ErrSnapshotInvalidConfig) {
		t.Fatalf("legacy without config error = %v, want ErrSnapshotInvalidConfig", err)
	}
	if _, err := DecodeSnapshotRecord(append(append([]byte(nil), record...), 0), []MarketBinding{snapshotTestGenesisBinding()}, 10); !errors.Is(err, ErrSnapshotInvalidLength) {
		t.Fatalf("trailing record error = %v", err)
	}
	corrupt := append([]byte(nil), record...)
	corrupt[len(corrupt)-1] ^= 0xff
	if _, err := DecodeSnapshotRecord(corrupt, []MarketBinding{snapshotTestGenesisBinding()}, 10); !errors.Is(err, ErrSnapshotCRCMismatch) {
		t.Fatalf("crc error = %v", err)
	}
	if _, err := DecodeSnapshotRecord(record, []MarketBinding{{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 2, QtyScale: 1, TickSize: 1, LotSize: 1,
	}}, 10); !errors.Is(err, ErrSnapshotInvalidState) {
		t.Fatalf("market mismatch error = %v", err)
	}
	if _, err := DecodeSnapshotRecord(record, []MarketBinding{snapshotTestGenesisBinding()}, 11); !errors.Is(err, ErrSnapshotInvalidPayload) {
		t.Fatalf("max entries mismatch error = %v", err)
	}

	badPayloads := []struct {
		name string
		data []byte
	}{
		{"unknown_top_field", bytes.Replace(payload, []byte(`{"snapshotWalSequence"`), []byte(`{"extra":1,"snapshotWalSequence"`), 1)},
		{"trailing_token", append(append([]byte(nil), payload...), []byte(`{}`)...)},
		{"duplicate_key", bytes.Replace(payload, []byte(`"snapshotWalSequence":`), []byte(`"snapshotWalSequence":7,"snapshotWalSequence":`), 1)},
		{"missing_field", bytes.Replace(payload, []byte(`"maxIdempotencyEntries":10`), []byte(`"x":10`), 1)},
		{"float_number", bytes.Replace(payload, []byte(`"snapshotWalSequence":7`), []byte(`"snapshotWalSequence":7.0`), 1)},
		{"null_array", bytes.Replace(payload, []byte(`"accounts":[`), []byte(`"accounts":null,"ignored":[`), 1)},
	}
	for _, tc := range badPayloads {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeSnapshotRecord(rebuildRecord(tc.data), []MarketBinding{snapshotTestGenesisBinding()}, 10); err == nil {
				t.Fatal("expected snapshot rejection")
			}
		})
	}
	if _, err := DecodeSnapshotRecord(rebuildRecord(bytes.Replace(payload, []byte(`"snapshotWalSequence":7`), []byte(`"snapshotWalSequence":0`), 1)), []MarketBinding{snapshotTestGenesisBinding()}, 10); err == nil {
		t.Fatal("expected zero snapshot sequence rejection")
	}
}

func TestSaveAndLoadSnapshotFile(t *testing.T) {
	state := buildSnapshotTestState(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log.snapshot")
	if err := SaveSnapshotFile(path, state); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}
	loaded, err := LoadSnapshotFile(path, []MarketBinding{snapshotTestGenesisBinding()}, 10)
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	if !reflect.DeepEqual(state, loaded) {
		t.Fatal("loaded snapshot state mismatch")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "wal.log.snapshot" {
		t.Fatalf("unexpected temp files left: %v", entries)
	}
}

func TestSnapshotRejectsGenesisWithoutWALSequence(t *testing.T) {
	state, err := NewGenesisState([]MarketBinding{snapshotTestGenesisBinding()}, 10)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	if _, err := EncodeSnapshotPayload(state); !errors.Is(err, ErrSnapshotInvalidState) {
		t.Fatalf("genesis snapshot error = %v", err)
	}
}

func TestNewGenesisStateValidateInvariants(t *testing.T) {
	state, err := NewGenesisState([]MarketBinding{snapshotTestGenesisBinding()}, 5)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	if err := state.validateInvariants(); err != nil {
		t.Fatalf("genesis invariants: %v", err)
	}
	if state.MaxIdempotencyEntries != 5 {
		t.Fatalf("max entries = %d", state.MaxIdempotencyEntries)
	}
	if _, err := NewGenesisState([]MarketBinding{snapshotTestGenesisBinding()}, 0); err == nil {
		t.Fatal("expected zero max entries rejection")
	}
	bad := snapshotTestGenesisBinding()
	bad.BaseAssetID = bad.QuoteAssetID
	if _, err := NewGenesisState([]MarketBinding{bad}, 5); err == nil {
		t.Fatal("expected invalid market rejection")
	}
}

func TestFundsModeConfigHashMustMatchGenesis(t *testing.T) {
	state, err := NewGenesisState([]MarketBinding{snapshotTestGenesisBinding()}, 10)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	payload := fundsModePreparedPayload(1, 1)
	payload.ConfigHash = [32]byte{9, 9, 9}
	batch := testEventBatch(wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, payload, 1, nil)
	if _, err := ApplyBatch(state, batch, 1); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("config hash mismatch error = %v", err)
	}
}

func TestSnapshotRejectsMissingStartupConfig(t *testing.T) {
	state := buildSnapshotTestState(t)
	payload, err := EncodeSnapshotPayload(state)
	if err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	record, err := EncodeSnapshotRecord(state)
	if err != nil {
		t.Fatalf("encode record: %v", err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log.snapshot")
	if err := os.WriteFile(path, record, 0o600); err != nil {
		t.Fatal(err)
	}
	valid := snapshotTestGenesisBinding()
	badBinding := valid
	badBinding.BaseAssetID = badBinding.QuoteAssetID
	configs := []struct {
		name    string
		markets []MarketBinding
		max     uint64
	}{
		{"nil_markets", nil, 10},
		{"empty_markets", []MarketBinding{}, 10},
		{"zero_max", []MarketBinding{valid}, 0},
		{"nil_markets_zero_max", nil, 0},
		{"duplicate_markets", []MarketBinding{valid, valid}, 10},
		{"invalid_binding", []MarketBinding{badBinding}, 10},
	}
	for _, cfg := range configs {
		t.Run(cfg.name, func(t *testing.T) {
			if _, err := DecodeSnapshotPayload(payload, cfg.markets, cfg.max); !errors.Is(err, ErrSnapshotInvalidConfig) {
				t.Fatalf("payload error = %v, want ErrSnapshotInvalidConfig", err)
			}
			if _, err := DecodeSnapshotRecord(record, cfg.markets, cfg.max); !errors.Is(err, ErrSnapshotInvalidConfig) {
				t.Fatalf("record error = %v, want ErrSnapshotInvalidConfig", err)
			}
			if _, err := LoadSnapshotFile(path, cfg.markets, cfg.max); !errors.Is(err, ErrSnapshotInvalidConfig) {
				t.Fatalf("load error = %v, want ErrSnapshotInvalidConfig", err)
			}
		})
	}
	// LoadSnapshotFile validates config before reading the file (no read side effect).
	if _, err := LoadSnapshotFile(filepath.Join(dir, "missing.snapshot"), nil, 10); !errors.Is(err, ErrSnapshotInvalidConfig) {
		t.Fatalf("missing file invalid config error = %v, want ErrSnapshotInvalidConfig", err)
	}
}

func TestSnapshotLegacyFormatRequiresConfigStillClassified(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log.snapshot")
	if err := os.WriteFile(path, []byte("CXSNlegacy"), 0o600); err != nil {
		t.Fatal(err)
	}
	valid := []MarketBinding{snapshotTestGenesisBinding()}
	if _, err := LoadSnapshotFile(path, valid, 10); !errors.Is(err, ErrSnapshotLegacyFormat) {
		t.Fatalf("legacy file error = %v, want ErrSnapshotLegacyFormat", err)
	}
	if _, err := LoadSnapshotFile(path, nil, 10); !errors.Is(err, ErrSnapshotInvalidConfig) {
		t.Fatalf("legacy file without config error = %v, want ErrSnapshotInvalidConfig", err)
	}
	if _, err := DecodeSnapshotRecord([]byte("CXSNlegacy"), valid, 10); !errors.Is(err, ErrSnapshotLegacyFormat) {
		t.Fatalf("legacy record error = %v, want ErrSnapshotLegacyFormat", err)
	}
}

func TestSnapshotDecoderAcceptsPermutedObjectKeyOrder(t *testing.T) {
	state := buildSnapshotTestState(t)
	payload, err := EncodeSnapshotPayload(state)
	if err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	permuted, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("remarshal payload: %v", err)
	}
	if bytes.Equal(permuted, payload) {
		t.Fatal("expected permuted key order to differ from canonical payload")
	}
	decoded, err := DecodeSnapshotRecord(rebuildSnapshotRecord(permuted), []MarketBinding{snapshotTestGenesisBinding()}, 10)
	if err != nil {
		t.Fatalf("decode permuted keys: %v", err)
	}
	if !reflect.DeepEqual(state, decoded) {
		t.Fatal("permuted decode state mismatch")
	}
	reencoded, err := EncodeSnapshotPayload(decoded)
	if err != nil {
		t.Fatalf("re-encode: %v", err)
	}
	if !bytes.Equal(payload, reencoded) {
		t.Fatal("re-encoded canonical payload differs from original deterministic bytes")
	}
}

func TestSnapshotRejectsInvalidOrderClientOrderID(t *testing.T) {
	state := setupFundedOrderState(t)
	batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
	state = mustApplyForTest(t, state, batch, batch.WALSequence)
	expected := []MarketBinding{testGenesisMarketBinding()}
	record, err := EncodeSnapshotRecord(state)
	if err != nil {
		t.Fatalf("encode snapshot: %v", err)
	}
	decoded, err := DecodeSnapshotRecord(record, expected, 100)
	if err != nil {
		t.Fatalf("decode valid snapshot: %v", err)
	}
	if !reflect.DeepEqual(state, decoded) {
		t.Fatal("valid snapshot round-trip mismatch")
	}
	payload, err := EncodeSnapshotPayload(state)
	if err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	if !strings.Contains(string(payload), `"clientOrderId":"c1"`) {
		t.Fatalf("snapshot payload missing expected order clientOrderId: %s", payload)
	}
	corruptPayload := bytes.Replace(payload, []byte(`"clientOrderId":"c1"`), []byte(`"clientOrderId":"bad id"`), 1)
	if bytes.Equal(corruptPayload, payload) {
		t.Fatal("payload mutation did not apply")
	}
	if _, err := DecodeSnapshotRecord(rebuildSnapshotRecord(corruptPayload), expected, 100); !errors.Is(err, ErrSnapshotInvalidState) {
		t.Fatalf("invalid order clientOrderId error = %v, want ErrSnapshotInvalidState", err)
	}
}

func buildUpdatedSnapshotTestState(t *testing.T) *StateStore {
	t.Helper()
	state := buildSnapshotTestState(t)
	return applyManagementForTest(t, state, wal.CommandCreateAccount, wal.EventAccountCreated,
		&wal.AccountCreatedPayload{AccountID: 3, AccountType: wal.AccountUser, Status: wal.AccountActive, CreatedAt: 10})
}

func TestStage36SnapshotFaultInjection(t *testing.T) {
	expected := []MarketBinding{snapshotTestGenesisBinding()}
	oldState := buildSnapshotTestState(t)
	newState := buildUpdatedSnapshotTestState(t)

	setup := func(t *testing.T) (dir, path string, oldBytes []byte) {
		t.Helper()
		dir = t.TempDir()
		path = filepath.Join(dir, "wal.log.snapshot")
		if err := SaveSnapshotFile(path, oldState); err != nil {
			t.Fatalf("seed snapshot: %v", err)
		}
		var err error
		oldBytes, err = os.ReadFile(path)
		if err != nil {
			t.Fatalf("read seeded snapshot: %v", err)
		}
		return dir, path, oldBytes
	}
	assertOnlySnapshot := func(t *testing.T, dir string) {
		t.Helper()
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != "wal.log.snapshot" {
			t.Fatalf("unexpected directory entries: %v", entries)
		}
	}

	t.Run("create_temp_failure", func(t *testing.T) {
		dir, path, oldBytes := setup(t)
		injected := errors.New("injected create temp failure")
		orig := snapshotCreateTemp
		snapshotCreateTemp = func(string, string) (*os.File, error) { return nil, injected }
		defer func() { snapshotCreateTemp = orig }()

		err := SaveSnapshotFile(path, newState)
		if !errors.Is(err, injected) {
			t.Fatalf("SaveSnapshotFile error = %v, want injected create error", err)
		}
		if errors.Is(err, ErrSnapshotDirSyncUncertain) {
			t.Fatalf("pre-rename failure must not be classified as dir sync uncertain: %v", err)
		}
		assertOnlySnapshot(t, dir)
		data, readErr := os.ReadFile(path)
		if readErr != nil || !bytes.Equal(data, oldBytes) {
			t.Fatalf("old snapshot changed: readErr=%v", readErr)
		}
	})

	preRenameCases := []struct {
		name   string
		inject func(injected error) func()
	}{
		{
			name: "write_failure",
			inject: func(injected error) func() {
				orig := snapshotWrite
				snapshotWrite = func(*os.File, []byte) (int, error) { return 0, injected }
				return func() { snapshotWrite = orig }
			},
		},
		{
			name: "sync_file_failure",
			inject: func(injected error) func() {
				orig := snapshotSyncFile
				snapshotSyncFile = func(*os.File) error { return injected }
				return func() { snapshotSyncFile = orig }
			},
		},
		{
			name: "close_file_failure",
			inject: func(injected error) func() {
				orig := snapshotCloseFile
				snapshotCloseFile = func(f *os.File) error {
					_ = f.Close()
					return injected
				}
				return func() { snapshotCloseFile = orig }
			},
		},
		{
			name: "rename_failure",
			inject: func(injected error) func() {
				orig := snapshotRename
				snapshotRename = func(string, string) error { return injected }
				return func() { snapshotRename = orig }
			},
		},
	}
	for _, tc := range preRenameCases {
		t.Run(tc.name, func(t *testing.T) {
			dir, path, oldBytes := setup(t)
			injected := errors.New("injected " + tc.name)
			restore := tc.inject(injected)
			defer restore()

			err := SaveSnapshotFile(path, newState)
			if !errors.Is(err, injected) {
				t.Fatalf("SaveSnapshotFile error = %v, want injected error", err)
			}
			if errors.Is(err, ErrSnapshotDirSyncUncertain) {
				t.Fatalf("pre-rename failure must not be dir sync uncertain: %v", err)
			}
			assertOnlySnapshot(t, dir)
			data, readErr := os.ReadFile(path)
			if readErr != nil || !bytes.Equal(data, oldBytes) {
				t.Fatalf("old snapshot changed: readErr=%v", readErr)
			}
			loaded, loadErr := LoadSnapshotFile(path, expected, 10)
			if loadErr != nil || !reflect.DeepEqual(oldState, loaded) {
				t.Fatalf("old snapshot no longer loads: err=%v", loadErr)
			}
		})
	}

	t.Run("cleanup_remove_failure_preserves_primary_error", func(t *testing.T) {
		dir, path, oldBytes := setup(t)
		writeErr := errors.New("injected write failure")
		removeErr := errors.New("injected remove failure")
		origWrite := snapshotWrite
		origRemove := snapshotRemove
		removed := 0
		snapshotWrite = func(*os.File, []byte) (int, error) { return 0, writeErr }
		snapshotRemove = func(string) error {
			removed++
			return removeErr
		}
		defer func() {
			snapshotWrite = origWrite
			snapshotRemove = origRemove
		}()

		err := SaveSnapshotFile(path, newState)
		if !errors.Is(err, writeErr) {
			t.Fatalf("SaveSnapshotFile error = %v, want primary write error", err)
		}
		if removed != 1 {
			t.Fatalf("snapshotRemove calls = %d, want 1", removed)
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil || !bytes.Equal(data, oldBytes) {
			t.Fatalf("old snapshot changed: readErr=%v", readErr)
		}
		entries, readDirErr := os.ReadDir(dir)
		if readDirErr != nil {
			t.Fatalf("ReadDir: %v", readDirErr)
		}
		if len(entries) != 2 {
			t.Fatalf("expected old snapshot + leftover temp after failed remove, got %v", entries)
		}
	})

	postRenameCases := []struct {
		name   string
		inject func(injected error) func()
	}{
		{
			name: "dir_open_failure",
			inject: func(injected error) func() {
				orig := snapshotOpenDir
				snapshotOpenDir = func(string) (*os.File, error) { return nil, injected }
				return func() { snapshotOpenDir = orig }
			},
		},
		{
			name: "dir_sync_failure",
			inject: func(injected error) func() {
				orig := snapshotSyncDir
				snapshotSyncDir = func(*os.File) error { return injected }
				return func() { snapshotSyncDir = orig }
			},
		},
		{
			name: "dir_close_failure",
			inject: func(injected error) func() {
				orig := snapshotCloseDir
				snapshotCloseDir = func(f *os.File) error {
					_ = f.Close()
					return injected
				}
				return func() { snapshotCloseDir = orig }
			},
		},
	}
	for _, tc := range postRenameCases {
		t.Run(tc.name, func(t *testing.T) {
			dir, path, oldBytes := setup(t)
			injected := errors.New("injected " + tc.name)
			restore := tc.inject(injected)
			defer restore()

			err := SaveSnapshotFile(path, newState)
			if !errors.Is(err, ErrSnapshotDirSyncUncertain) {
				t.Fatalf("SaveSnapshotFile error = %v, want ErrSnapshotDirSyncUncertain", err)
			}
			if !errors.Is(err, injected) {
				t.Fatalf("SaveSnapshotFile error = %v, want underlying injected error", err)
			}
			assertOnlySnapshot(t, dir)
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				t.Fatalf("renamed snapshot was removed: %v", readErr)
			}
			if bytes.Equal(data, oldBytes) {
				t.Fatal("renamed snapshot file still contains old bytes")
			}
			loaded, loadErr := LoadSnapshotFile(path, expected, 10)
			if loadErr != nil || !reflect.DeepEqual(newState, loaded) {
				t.Fatalf("renamed snapshot does not load new state: err=%v", loadErr)
			}
		})
	}

	t.Run("dir_sync_and_close_failure_joined", func(t *testing.T) {
		dir, path, _ := setup(t)
		syncErr := errors.New("injected dir sync failure")
		closeErr := errors.New("injected dir close failure")
		origSync := snapshotSyncDir
		origClose := snapshotCloseDir
		snapshotSyncDir = func(*os.File) error { return syncErr }
		snapshotCloseDir = func(f *os.File) error {
			_ = f.Close()
			return closeErr
		}
		defer func() {
			snapshotSyncDir = origSync
			snapshotCloseDir = origClose
		}()

		err := SaveSnapshotFile(path, newState)
		if !errors.Is(err, ErrSnapshotDirSyncUncertain) || !errors.Is(err, syncErr) || !errors.Is(err, closeErr) {
			t.Fatalf("SaveSnapshotFile error = %v, want sentinel + both dir errors", err)
		}
		assertOnlySnapshot(t, dir)
		if loaded, loadErr := LoadSnapshotFile(path, expected, 10); loadErr != nil || !reflect.DeepEqual(newState, loaded) {
			t.Fatalf("renamed snapshot not left in place: err=%v", loadErr)
		}
	})
}

func TestStage36LoadSnapshotStatSizePrecheck(t *testing.T) {
	expected := []MarketBinding{snapshotTestGenesisBinding()}
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log.snapshot")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create sparse snapshot: %v", err)
	}
	if err := f.Truncate(int64(MaxSnapshotFileSize) + 1); err != nil {
		_ = f.Close()
		t.Fatalf("truncate sparse snapshot: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close sparse snapshot: %v", err)
	}
	if _, err := LoadSnapshotFile(path, expected, 10); !errors.Is(err, ErrSnapshotTooLarge) {
		t.Fatalf("oversize snapshot error = %v, want ErrSnapshotTooLarge", err)
	}
	// Fail-closed config validation still runs before the stat/read.
	if _, err := LoadSnapshotFile(path, nil, 10); !errors.Is(err, ErrSnapshotInvalidConfig) {
		t.Fatalf("oversize snapshot invalid config error = %v, want ErrSnapshotInvalidConfig", err)
	}
	// Missing file preserves the OS error classification.
	if _, err := LoadSnapshotFile(filepath.Join(dir, "missing.snapshot"), expected, 10); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing snapshot error = %v, want os.ErrNotExist", err)
	}
}
