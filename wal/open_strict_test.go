package wal

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
)

func strictTestBatch(seq uint64, key string) EventBatch {
	result := &IdempotencyResult{
		ClientID: "client-1", Key: key, Scope: CommandPlaceLimit,
		RequestHash: [32]byte{1}, ExecutionStatus: ExecutionSucceeded,
		OriginalResponseSummary: ResponseSummary{HTTPStatus: 200, Outcome: "OK"},
		OrderID:                 ptrUint64(seq), MatchesSummary: &[]MatchSummary{},
		WALSequence: seq, EventSequenceStart: seq, EventSequenceEnd: seq,
		CommandSequence: seq, CreatedAt: 100, RetentionPolicy: RetentionPolicyPermanent,
		ResultKind: ResultOrder,
	}
	return EventBatch{
		WALSequence: seq, CommandSequence: seq, CommandType: CommandPlaceLimit,
		RequestID: "req-1", IdempotencyKey: &key, CreatedAt: 100,
		Events: []Event{{
			Type: EventOrderAccepted,
			Data: EventEnvelope{
				EventSequence: seq, EventType: EventOrderAccepted, Scope: ScopeMarket,
				Market: "BTCUSDT", Timestamp: 100,
				Payload: &OrderAcceptedPayload{
					OrderID: seq, ClientOrderID: "c1", RequestID: "req-1",
					AccountID: 1, ReservationID: seq, Side: SideBid, OrderType: OrderLimit,
					Price: 100, OriginalSize: 10, OrderVersion: 1,
				},
			},
		}},
		IdempotencyResult:     result,
		AccountVersionChanges: []AccountVersionChange{},
	}
}

func ptrUint64(v uint64) *uint64 { return &v }

func TestOpenStrictFreshAndReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	w, err := OpenStrict(path)
	if err != nil {
		t.Fatalf("OpenStrict fresh: %v", err)
	}
	if _, err := w.AppendExpected(1, strictTestBatch(1, "key-1")); err != nil {
		t.Fatalf("append strict: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	w, err = OpenStrict(path)
	if err != nil {
		t.Fatalf("reopen strict: %v", err)
	}
	defer w.Close()
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("read all: %v", err)
	}
	if len(records) != 1 || records[0].WALSequence != 1 {
		t.Fatalf("records = %d, want 1 record seq 1", len(records))
	}
}

func TestOpenStrictRejectsWithoutModifyingDirectory(t *testing.T) {
	t.Run("unexpected_directory_entry", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		if err := os.WriteFile(filepath.Join(dir, "other.file"), []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, ErrUnexpectedDataDirEntry) {
			t.Fatalf("err = %v, want ErrUnexpectedDataDirEntry", err)
		}
		assertDirUnchanged(t, dir, map[string][]byte{"other.file": []byte("keep")})
	})

	t.Run("legacy_snapshot_no_side_effects", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		snap := path + ".snapshot"
		if err := os.WriteFile(snap, []byte("CXSNlegacy"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, ErrLegacySnapshotFormat) {
			t.Fatalf("err = %v, want ErrLegacySnapshotFormat", err)
		}
		assertDirUnchanged(t, dir, map[string][]byte{"wal.log.snapshot": []byte("CXSNlegacy")})
	})

	t.Run("corrupt_tail_not_truncated", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		w, err := OpenStrict(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.AppendExpected(1, strictTestBatch(1, "key-1")); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		withTail := append(append([]byte(nil), before...), []byte("CXWL\x01\x01")...)
		if err := os.WriteFile(path, withTail, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, ErrCorruptWAL) {
			t.Fatalf("err = %v, want ErrCorruptWAL", err)
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(after) != string(withTail) {
			t.Fatalf("file modified on failed strict open: len %d -> %d", len(withTail), len(after))
		}
	})

	t.Run("unknown_snapshot_magic", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		snap := []byte("XXXXsnapshot")
		if err := os.WriteFile(path+".snapshot", snap, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, ErrUnsupportedSnapshotFormat) {
			t.Fatalf("err = %v, want ErrUnsupportedSnapshotFormat", err)
		}
		assertDirUnchanged(t, dir, map[string][]byte{"wal.log.snapshot": snap})
	})

	t.Run("empty_snapshot", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		if err := os.WriteFile(path+".snapshot", []byte{}, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, ErrUnsupportedSnapshotFormat) {
			t.Fatalf("err = %v, want ErrUnsupportedSnapshotFormat", err)
		}
		assertDirUnchanged(t, dir, map[string][]byte{"wal.log.snapshot": {}})
	})

	t.Run("snapshot_without_wal", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		snap := []byte("CXS3snapshot")
		if err := os.WriteFile(path+".snapshot", snap, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, ErrUnexpectedDataDirEntry) {
			t.Fatalf("err = %v, want ErrUnexpectedDataDirEntry", err)
		}
		assertDirUnchanged(t, dir, map[string][]byte{"wal.log.snapshot": snap})
	})

	t.Run("non_regular_fifo_wal", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		if err := syscall.Mkfifo(path, 0o600); err != nil {
			t.Fatalf("mkfifo: %v", err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, ErrUnsupportedWALFormat) {
			t.Fatalf("err = %v, want ErrUnsupportedWALFormat", err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].Name() != "wal.log" {
			t.Fatalf("unexpected dir entries after rejection: %v", entries)
		}
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&os.ModeNamedPipe == 0 {
			t.Fatalf("fifo replaced or modified: mode=%v", info.Mode())
		}
	})

	t.Run("wal_path_is_directory", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, syscall.EISDIR) {
			t.Fatalf("err = %v, want wrapped EISDIR", err)
		}
	})
}

func assertDirUnchanged(t *testing.T, dir string, want map[string][]byte) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(want) {
		t.Fatalf("dir entries = %d, want %d", len(entries), len(want))
	}
	for name, content := range want {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if string(got) != string(content) {
			t.Fatalf("%s content changed", name)
		}
	}
}

func strictRecordForTest(t *testing.T, seq uint64, batch EventBatch) []byte {
	t.Helper()
	payload, err := encodeStrictEventBatch(batch)
	if err != nil {
		t.Fatalf("encodeStrictEventBatch: %v", err)
	}
	rec, err := buildRecord(seq, 1700000000000, payload)
	if err != nil {
		t.Fatalf("buildRecord: %v", err)
	}
	return rec
}

func TestOpenStrictEmptyFileValid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	if err := os.WriteFile(path, []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}
	w, err := OpenStrict(path)
	if err != nil {
		t.Fatalf("OpenStrict empty: %v", err)
	}
	if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
		t.Fatalf("lastSeq=%d records=%d, want 0/0", w.LastWALSequence(), w.RecordCount())
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("records = %d, want 0", len(records))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 0 {
		t.Fatalf("empty file modified: %d bytes", len(after))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "wal.log" {
		t.Fatalf("unexpected dir entries: %v", entries)
	}
}

// TestOpenStrictLegacyWALClassification verifies that a test-built legacy
// domain WAL fixture (CXWL v1 frame with legacy JSON payload) is rejected by
// OpenStrict with ErrLegacyWALFormat while the WAL bytes and data directory
// entries remain byte-for-byte unchanged and no .lock or additional file is created.
func TestOpenStrictLegacyWALClassification(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	legacy := legacyDomainRecordBytes(t, 1, 1, false)
	before := writeRawFile(t, path, legacy)
	entriesBefore, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStrict(path); !errors.Is(err, ErrLegacyWALFormat) {
		t.Fatalf("err = %v, want ErrLegacyWALFormat", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("legacy WAL file modified by OpenStrict")
	}
	entriesAfter, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entriesBefore) != len(entriesAfter) {
		t.Fatalf("dir entries changed: %d -> %d", len(entriesBefore), len(entriesAfter))
	}
	for i := range entriesBefore {
		if entriesBefore[i].Name() != entriesAfter[i].Name() {
			t.Fatalf("dir entry %d changed: %s -> %s", i, entriesBefore[i].Name(), entriesAfter[i].Name())
		}
	}
}

// TestOpenStrictHeaderAndCorruptionMatrix verifies strict OpenStrict error
// classification and byte/directory preservation across a matrix of header,
// CRC, truncation, sequence, strict-payload and test-built legacy domain WAL
// fixtures (including full-batch and tail-after-valid legacy shapes).
func TestOpenStrictHeaderAndCorruptionMatrix(t *testing.T) {
	valid := strictRecordForTest(t, 1, strictTestBatch(1, "key-1"))
	validPayload, err := encodeStrictEventBatch(strictTestBatch(1, "key-1"))
	if err != nil {
		t.Fatal(err)
	}
	second := strictRecordForTest(t, 2, strictTestBatch(2, "key-2"))
	oldPayload := legacyDomainPayloadBytes(1, false)
	oldTailPayload := legacyDomainPayloadBytes(2, false)
	oldFullPayload := legacyDomainPayloadBytes(1, true)
	build := func(seq uint64, payload []byte) []byte {
		rec, err := buildRecord(seq, 1700000000000, payload)
		if err != nil {
			t.Fatal(err)
		}
		return rec
	}
	clone := func(src []byte) []byte { return append([]byte(nil), src...) }
	mutateByte := func(src []byte, idx int, value byte) []byte {
		out := clone(src)
		out[idx] = value
		return out
	}
	cases := []struct {
		name           string
		data           []byte
		want           error
		notUnsupported bool
	}{
		{"invalid_magic", mutateByte(valid, 0, 'X'), ErrUnsupportedWALFormat, false},
		{"unsupported_version", mutateByte(valid, 4, 2), ErrUnsupportedWALFormat, false},
		{"invalid_record_type", mutateByte(valid, 5, 2), ErrUnsupportedWALFormat, false},
		{"nonzero_flags", func() []byte {
			out := clone(valid)
			binary.BigEndian.PutUint16(out[6:8], 1)
			return out
		}(), ErrCorruptWAL, false},
		{"payload_too_large", func() []byte {
			out := clone(valid)
			binary.BigEndian.PutUint32(out[24:28], uint32(MaxPayloadLength+1))
			return out
		}(), ErrCorruptWAL, false},
		{"truncated_partial_header", clone(valid)[:10], ErrCorruptWAL, false},
		{"partial_header_bad_version_still_truncated", func() []byte {
			out := clone(valid)
			out[4] = 2
			return out[:10]
		}(), ErrCorruptWAL, true},
		{"truncated_payload", clone(valid)[:len(valid)-1], ErrCorruptWAL, false},
		{"crc_mismatch", func() []byte {
			out := clone(valid)
			out[len(out)-1] ^= 0xff
			return out
		}(), ErrCorruptWAL, false},
		{"sequence_mismatch", build(2, validPayload), ErrCorruptWAL, false},
		{"sequence_gap", strictRecordForTest(t, 2, strictTestBatch(2, "key-2")), ErrCorruptWAL, false},
		{"sequence_duplicate", append(clone(valid), clone(valid)...), ErrCorruptWAL, false},
		{"invalid_json", build(1, []byte(`{not-json`)), ErrCorruptWAL, false},
		{"new_schema_missing_field", build(1, []byte(`{"walSequence":1}`)), ErrCorruptWAL, false},
		{"new_schema_unknown_field", build(1, append([]byte(`{"extra":1,`), validPayload[1:]...)), ErrCorruptWAL, false},
		{"new_schema_invalid_client_order_id", build(1, []byte(strings.Replace(string(validPayload), `"clientOrderId":"c1"`, `"clientOrderId":"bad id"`, 1))), ErrCorruptWAL, false},
		{"legacy_domain_payload", build(1, oldPayload), ErrLegacyWALFormat, false},
		{"legacy_domain_full_batch", build(1, oldFullPayload), ErrLegacyWALFormat, false},
		{"legacy_tail_after_valid", append(clone(valid), build(2, oldTailPayload)...), ErrLegacyWALFormat, false},
		{"valid_baseline", append(clone(valid), second...), nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "wal.log")
			if err := os.WriteFile(path, tc.data, 0o600); err != nil {
				t.Fatal(err)
			}
			before := clone(tc.data)
			w, err := OpenStrict(path)
			if tc.want == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if w.LastWALSequence() != 2 || w.RecordCount() != 2 {
					t.Fatalf("lastSeq=%d records=%d, want 2/2", w.LastWALSequence(), w.RecordCount())
				}
				if err := w.Close(); err != nil {
					t.Fatal(err)
				}
			} else {
				if w != nil {
					_ = w.Close()
					t.Fatal("OpenStrict returned WAL on error")
				}
				if !errors.Is(err, tc.want) {
					t.Fatalf("err = %v, want %v", err, tc.want)
				}
				if tc.notUnsupported && errors.Is(err, ErrUnsupportedWALFormat) {
					t.Fatalf("err = %v must not be classified unsupported", err)
				}
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("file bytes changed on OpenStrict")
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != "wal.log" {
				t.Fatalf("unexpected dir entries: %v", entries)
			}
		})
	}
}

func TestOpenStrictSnapshotValidatorHook(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	w, err := OpenStrict(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.AppendExpected(1, strictTestBatch(1, "key-1")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	snapshotPath := path + ".snapshot"
	snapshotBytes := []byte("CXS3snapshot-placeholder")
	if err := os.WriteFile(snapshotPath, snapshotBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	walBefore, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("no_validator_fail_closed", func(t *testing.T) {
		if _, err := OpenStrict(path); !errors.Is(err, ErrSnapshotValidationRequired) {
			t.Fatalf("err = %v, want ErrSnapshotValidationRequired", err)
		}
		if got, _ := os.ReadFile(snapshotPath); !bytes.Equal(got, snapshotBytes) {
			t.Fatal("snapshot modified on failed open")
		}
		if got, _ := os.ReadFile(path); !bytes.Equal(got, walBefore) {
			t.Fatal("WAL modified on failed open")
		}
	})

	t.Run("validator_error_preserved", func(t *testing.T) {
		errValidator := errors.New("injected snapshot validation failure")
		calls := 0
		_, err := OpenStrict(path, WithSnapshotValidator(func(string, uint64) error {
			calls++
			return errValidator
		}))
		if !errors.Is(err, errValidator) {
			t.Fatalf("err = %v, want wrapped validator error", err)
		}
		if calls != 1 {
			t.Fatalf("validator calls = %d, want 1", calls)
		}
		if got, _ := os.ReadFile(snapshotPath); !bytes.Equal(got, snapshotBytes) {
			t.Fatal("snapshot modified on validator failure")
		}
		if got, _ := os.ReadFile(path); !bytes.Equal(got, walBefore) {
			t.Fatal("WAL modified on validator failure")
		}
	})

	t.Run("validator_runs_while_lock_held", func(t *testing.T) {
		var gotPath string
		var gotSeq uint64
		var nestedErr error
		w, err := OpenStrict(path, WithSnapshotValidator(func(p string, lastSeq uint64) error {
			gotPath = p
			gotSeq = lastSeq
			_, nestedErr = OpenStrict(p[:len(p)-len(".snapshot")])
			return nil
		}))
		if err != nil {
			t.Fatalf("OpenStrict with validator: %v", err)
		}
		defer w.Close()
		if gotPath != snapshotPath || gotSeq != 1 {
			t.Fatalf("validator args = (%q, %d), want (%q, 1)", gotPath, gotSeq, snapshotPath)
		}
		if !errors.Is(nestedErr, ErrLocked) {
			t.Fatalf("nested OpenStrict error = %v, want ErrLocked (lock must be held)", nestedErr)
		}
		if w.LastWALSequence() != 1 {
			t.Fatalf("lastSeq = %d, want 1", w.LastWALSequence())
		}
	})
}

func TestOpenStrictFailureCleanup(t *testing.T) {
	t.Run("sync_error_removes_new_wal_and_dirs", func(t *testing.T) {
		parent := t.TempDir()
		dir := filepath.Join(parent, "nested", "data")
		path := filepath.Join(dir, "wal.log")
		injected := errors.New("injected sync dir failure")
		origSync := strictSyncDir
		strictSyncDir = func(string) error { return injected }
		defer func() { strictSyncDir = origSync }()
		if _, err := OpenStrict(path); !errors.Is(err, injected) {
			t.Fatalf("err = %v, want injected sync error", err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("created data directory not removed: %v", err)
		}
		entries, err := os.ReadDir(parent)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("parent entries = %v, want empty", entries)
		}
	})

	t.Run("sync_error_keeps_pre_existing_empty_dir", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		injected := errors.New("injected sync dir failure")
		origSync := strictSyncDir
		strictSyncDir = func(string) error { return injected }
		defer func() { strictSyncDir = origSync }()
		if _, err := OpenStrict(path); !errors.Is(err, injected) {
			t.Fatalf("err = %v, want injected sync error", err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("dir entries = %v, want empty after cleanup", entries)
		}
	})

	t.Run("non_lock_acquire_error_cleans_up", func(t *testing.T) {
		parent := t.TempDir()
		dir := filepath.Join(parent, "nested", "data")
		path := filepath.Join(dir, "wal.log")
		injected := errors.New("injected lock failure")
		origAcquire := strictAcquireLock
		strictAcquireLock = func(*os.File) error { return injected }
		defer func() { strictAcquireLock = origAcquire }()
		if _, err := OpenStrict(path); !errors.Is(err, injected) {
			t.Fatalf("err = %v, want injected lock error", err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("created data directory not removed: %v", err)
		}
	})

	t.Run("locked_concurrency_exception_keeps_created_file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		origAcquire := strictAcquireLock
		strictAcquireLock = func(*os.File) error { return ErrLocked }
		defer func() { strictAcquireLock = origAcquire }()
		if _, err := OpenStrict(path); !errors.Is(err, ErrLocked) {
			t.Fatalf("err = %v, want ErrLocked", err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].Name() != "wal.log" {
			t.Fatalf("ErrLocked exception must keep created WAL, entries = %v", entries)
		}
		strictAcquireLock = origAcquire
		w, err := OpenStrict(path)
		if err != nil {
			t.Fatalf("OpenStrict after failed injected lock: %v", err)
		}
		_ = w.Close()
	})
}

func TestOpenStrictInodeReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	w, err := OpenStrict(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.AppendExpected(1, strictTestBatch(1, "key-1")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	backupDir := t.TempDir()
	backupPath := filepath.Join(backupDir, "original.log")
	var hookErr error
	origHook := strictOpenHook
	strictOpenHook = func(stage, p string) {
		if stage != "opened_locked" || p != path {
			return
		}
		if err := os.Rename(path, backupPath); err != nil {
			hookErr = err
			return
		}
		hookErr = os.WriteFile(path, original, 0o600)
	}
	if _, err := OpenStrict(path); !errors.Is(err, ErrCorruptWAL) {
		strictOpenHook = origHook
		t.Fatalf("err = %v, want ErrCorruptWAL", err)
	}
	strictOpenHook = origHook
	if hookErr != nil {
		t.Fatalf("hook replacement failed: %v", hookErr)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, original) {
		t.Fatal("replacement path file modified by OpenStrict")
	}
	w, err = OpenStrict(path)
	if err != nil {
		t.Fatalf("OpenStrict after inode rejection: %v", err)
	}
	if w.LastWALSequence() != 1 {
		t.Fatalf("lastSeq = %d, want 1", w.LastWALSequence())
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestOpenStrictIgnoresStaleLegacyLockFileAndLocksDataFD verifies that after
// the legacy Open path retirement, OpenStrict still tolerates a whitelisted
// stale "<wal>.lock" entry, never uses or modifies it for locking, and keeps
// mutual exclusion on the WAL data fd: a concurrent OpenStrict returns ErrLocked
// while the first instance is open and succeeds only after Close. This replaces
// the retired legacy-Open lock interoperability tests.
func TestOpenStrictIgnoresStaleLegacyLockFileAndLocksDataFD(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	lockPath := path + ".lock"
	if err := os.WriteFile(path, []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lockPath, []byte("stale-lock"), 0o600); err != nil {
		t.Fatal(err)
	}
	lockBefore, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	strict, err := OpenStrict(path)
	if err != nil {
		t.Fatalf("OpenStrict with stale legacy .lock: %v", err)
	}
	if _, err := OpenStrict(path); !errors.Is(err, ErrLocked) {
		_ = strict.Close()
		t.Fatalf("second OpenStrict while first open err = %v, want ErrLocked", err)
	}
	if err := strict.Close(); err != nil {
		t.Fatal(err)
	}
	lockAfter, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(lockBefore, lockAfter) {
		t.Fatal("OpenStrict modified stale legacy .lock file")
	}
	reopened, err := OpenStrict(path)
	if err != nil {
		t.Fatalf("OpenStrict after Close with stale .lock: %v", err)
	}
	records, err := reopened.ReadAllRecords()
	if err != nil {
		_ = reopened.Close()
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 0 {
		_ = reopened.Close()
		t.Fatalf("records = %d, want 0", len(records))
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("dir entries = %v, want wal.log and stale .lock only", entries)
	}
}

func TestOpenStrictConcurrentSingleWinner(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	w, err := OpenStrict(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const workers = 8
	type result struct {
		w   *WAL
		err error
	}
	start := make(chan struct{})
	results := make(chan result, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			opened, err := OpenStrict(path)
			results <- result{w: opened, err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	locked := 0
	var winner *WAL
	for res := range results {
		switch {
		case res.err == nil:
			successes++
			winner = res.w
		case errors.Is(res.err, ErrLocked):
			locked++
		default:
			t.Errorf("unexpected concurrent OpenStrict error: %v", res.err)
		}
	}
	if successes != 1 || locked != workers-1 {
		if winner != nil {
			_ = winner.Close()
		}
		t.Fatalf("successes=%d locked=%d, want 1/%d", successes, locked, workers-1)
	}
	if err := winner.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("concurrent OpenStrict changed file content")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "wal.log" {
		t.Fatalf("unexpected dir entries: %v", entries)
	}
}

func TestStrictScanNoTruncateSignatureAndBehavior(t *testing.T) {
	valid := strictRecordForTest(t, 1, strictTestBatch(1, "key-1"))
	second := strictRecordForTest(t, 2, strictTestBatch(2, "key-2"))
	truncatedPayloadTail := second[:len(second)-1]
	cases := []struct {
		name string
		data []byte
		want error
	}{
		{"valid", valid, nil},
		{"partial_header_tail", append(append([]byte(nil), valid...), []byte("CXWL\x01")...), ErrTruncatedRecord},
		{"truncated_payload_tail", append(append([]byte(nil), valid...), truncatedPayloadTail...), ErrTruncatedRecord},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "wal.log")
			if err := os.WriteFile(path, tc.data, 0o600); err != nil {
				t.Fatal(err)
			}
			file, err := os.OpenFile(path, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			res, err := scanStrictFile(file, nil)
			if tc.want == nil {
				if err != nil {
					_ = file.Close()
					t.Fatalf("scanStrictFile valid: %v", err)
				}
				if res.lastSeq != 1 || res.records != 1 {
					_ = file.Close()
					t.Fatalf("lastSeq=%d records=%d, want 1/1", res.lastSeq, res.records)
				}
			} else if !errors.Is(err, tc.want) {
				_ = file.Close()
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if closeErr := file.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(tc.data, after) {
				t.Fatalf("scanStrictFile modified file: %d -> %d bytes", len(tc.data), len(after))
			}
		})
	}
}

func findRepoRootForStaticCheck(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("go.mod not found above %s", dir)
		}
		dir = parent
	}
}

func receiverTypeName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return ""
	}
	switch x := d.Recv.List[0].Type.(type) {
	case *ast.StarExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			return id.Name
		}
	case *ast.Ident:
		return x.Name
	}
	return ""
}

// TestStage36FZ01OldOnlinePathUnreachable verifies the FZ-01 old-path
// retirement both statically and behaviorally: production Go sources outside
// the retained domain package must not declare or reference removed wal.Open,
// Append(domain.EventBatch), ReadAll/ReadFrom/Scan/TailTruncatedBytes, the old
// domain codec helpers/types, old domain.StateStore/EventBatch/NewStateStore,
// or engine/root CXSN snapshot code; and test-built legacy CXWL v1 WAL and
// legacy CXSN snapshot fixtures are rejected by OpenStrict with dedicated
// errors while file SHA-256 and directory entries stay unchanged.
func TestStage36FZ01OldOnlinePathUnreachable(t *testing.T) {
	root := findRepoRootForStaticCheck(t)
	forbiddenTopLevel := map[string]bool{
		"Open": true, "encodePayload": true, "decodePayload": true,
		"encodeEvent": true, "decodeEvent": true, "scanFile": true,
		"openWAL": true, "appendBatch": true,
	}
	forbiddenWALMethods := map[string]bool{
		"Append": true, "ReadAll": true, "ReadFrom": true, "Scan": true, "TailTruncatedBytes": true,
	}
	forbiddenTypes := map[string]bool{"payloadBatch": true, "payloadEvent": true}
	var failures []string
	failed := func(rel string, pos token.Position, format string, args ...any) {
		failures = append(failures, fmt.Sprintf("%s:%d: %s", rel, pos.Line, fmt.Sprintf(format, args...)))
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (name == ".git" || name == "docs" || name == "domain" || name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		inWAL := strings.HasPrefix(rel, "wal/")
		if inWAL {
			for _, imp := range f.Imports {
				if strings.Trim(imp.Path.Value, `"`) == "github.com/cloakscn/crypto-exchange/domain" {
					failed(rel, fset.Position(imp.Pos()), "wal production must not import legacy domain package")
				}
			}
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil {
						if forbiddenTopLevel[d.Name.Name] {
							failed(rel, fset.Position(d.Pos()), "removed legacy function %s is still declared", d.Name.Name)
						}
					} else if receiverTypeName(d) == "WAL" && forbiddenWALMethods[d.Name.Name] {
						failed(rel, fset.Position(d.Pos()), "removed legacy WAL method %s is still declared", d.Name.Name)
					}
				case *ast.GenDecl:
					if d.Tok == token.TYPE {
						for _, spec := range d.Specs {
							if ts, ok := spec.(*ast.TypeSpec); ok && forbiddenTypes[ts.Name.Name] {
								failed(rel, fset.Position(ts.Pos()), "removed legacy codec type %s is still declared", ts.Name.Name)
							}
						}
					}
				}
			}
		}
		oldSnapshotOnlinePackage := strings.HasPrefix(rel, "engine/") || rel == "main.go" || rel == "server.go"
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				ident, ok := x.X.(*ast.Ident)
				if !ok {
					return true
				}
				switch {
				case ident.Name == "domain" && (x.Sel.Name == "StateStore" || x.Sel.Name == "EventBatch" || x.Sel.Name == "NewStateStore"):
					failed(rel, fset.Position(x.Pos()), "production code still references legacy domain.%s", x.Sel.Name)
				case ident.Name == "wal" && x.Sel.Name == "Open":
					failed(rel, fset.Position(x.Pos()), "production code still references removed wal.Open")
				case forbiddenWALMethods[x.Sel.Name]:
					failed(rel, fset.Position(x.Pos()), "production code still references removed WAL API .%s", x.Sel.Name)
				case x.Sel.Name == "Append" && !inWAL:
					failed(rel, fset.Position(x.Pos()), "production code still references legacy .Append")
				}
			case *ast.BasicLit:
				if oldSnapshotOnlinePackage && x.Kind == token.STRING && strings.Contains(x.Value, "CXSN") {
					failed(rel, fset.Position(x.Pos()), "engine/root production code still contains legacy CXSN snapshot literal")
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk repository: %v", err)
	}
	if len(failures) > 0 {
		t.Fatalf("old online WAL/domain path still reachable:\n%s", strings.Join(failures, "\n"))
	}

	t.Run("legacy_wal_and_snapshot_rejected_without_modification", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "wal.log")
		legacy := legacyDomainRecordBytes(t, 1, 1, false)
		before := writeRawFile(t, path, legacy)
		beforeHash := sha256.Sum256(before)
		entriesBefore, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStrict(path); !errors.Is(err, ErrLegacyWALFormat) {
			t.Fatalf("legacy WAL err = %v, want ErrLegacyWALFormat", err)
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if sha256.Sum256(after) != beforeHash || !bytes.Equal(before, after) {
			t.Fatal("legacy WAL bytes changed on failed OpenStrict")
		}
		entriesAfter, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entriesAfter) != 1 || entriesAfter[0].Name() != "wal.log" || len(entriesBefore) != 1 {
			t.Fatalf("legacy WAL dir entries changed: before=%v after=%v", entriesBefore, entriesAfter)
		}

		snapDir := t.TempDir()
		snapPath := filepath.Join(snapDir, "wal.log")
		snapBytes := []byte("CXSN legacy snapshot fixture")
		if err := os.WriteFile(snapPath+".snapshot", snapBytes, 0o600); err != nil {
			t.Fatal(err)
		}
		snapHash := sha256.Sum256(snapBytes)
		if _, err := OpenStrict(snapPath); !errors.Is(err, ErrLegacySnapshotFormat) {
			t.Fatalf("legacy snapshot err = %v, want ErrLegacySnapshotFormat", err)
		}
		afterSnap, err := os.ReadFile(snapPath + ".snapshot")
		if err != nil {
			t.Fatal(err)
		}
		if sha256.Sum256(afterSnap) != snapHash || !bytes.Equal(afterSnap, snapBytes) {
			t.Fatal("legacy snapshot bytes changed on failed OpenStrict")
		}
		assertDirUnchanged(t, snapDir, map[string][]byte{"wal.log.snapshot": snapBytes})
	})
}
