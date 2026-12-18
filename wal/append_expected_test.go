package wal

import (
	"bytes"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
)

func mustV2BatchForTest(t *testing.T, eventType string, walSeq uint64) V2EventBatch {
	t.Helper()
	return v2ValidBatchAt(t, eventType, walSeq, walSeq)
}

func encodeV2RecordForTest(t *testing.T, frameSeq uint64, batch V2EventBatch) []byte {
	t.Helper()
	payload, err := encodePayloadV2(batch)
	if err != nil {
		t.Fatalf("encodePayloadV2: %v", err)
	}
	rec, err := buildRecord(frameSeq, 1700000000123, payload)
	if err != nil {
		t.Fatalf("buildRecord: %v", err)
	}
	return rec
}

func TestV2AppendExpectedWritesAndReopens(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	next, err := w.NextSequence()
	if err != nil || next != 1 {
		t.Fatalf("NextSequence = %d, %v; want 1, nil", next, err)
	}
	batch := mustV2BatchForTest(t, "AccountCreated", 1)
	seq, err := w.AppendExpectedV2(1, batch)
	if err != nil || seq != 1 {
		t.Fatalf("AppendExpectedV2 = %d, %v; want 1, nil", seq, err)
	}
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("state after V2 append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	if next, err := w.NextSequence(); err != nil || next != 2 {
		t.Fatalf("NextSequence after append = %d, %v; want 2, nil", next, err)
	}
	records, err := w.ReadAllRecords()
	if err != nil || len(records) != 1 {
		t.Fatalf("ReadAllRecords = %d, %v; want 1, nil", len(records), err)
	}
	if records[0].SchemaVersion != 2 || records[0].V2 == nil || records[0].V1 != nil {
		t.Fatalf("record tags = %+v", records[0])
	}
	if records[0].FrameTimestamp <= 0 {
		t.Fatalf("FrameTimestamp = %d, want a positive Unix-ms timestamp", records[0].FrameTimestamp)
	}
	closeWAL(t, w)

	w = openWAL(t, path)
	defer w.Close()
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("reopen state seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	records, err = w.ReadAllRecords()
	if err != nil || len(records) != 1 || records[0].V2 == nil {
		t.Fatalf("reopen ReadAllRecords = %d, %v", len(records), err)
	}
	if records[0].V2.CommandType != batch.CommandType || records[0].V2.RequestID != batch.RequestID {
		t.Fatalf("reopened V2 batch changed: %+v", records[0].V2)
	}
}

func TestV2MixedWALRejectedAndV1Accessors(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	appendBatch(t, w, simpleBatch(1))
	batch := mustV2BatchForTest(t, "AccountCreated", 2)
	if _, err := w.AppendExpectedV2(2, batch); !errors.Is(err, ErrBatchSchemaMismatch) {
		t.Fatalf("mixed V2 append error = %v, want ErrBatchSchemaMismatch", err)
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords on V1 WAL: %v", err)
	}
	if len(records) != 1 || records[0].SchemaVersion != 1 || records[0].V1 == nil || records[0].V2 != nil {
		t.Fatalf("records after rejected mixed append = %+v", records)
	}
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("state after rejected mixed append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	if _, err := w.ReadAll(); err != nil {
		t.Fatalf("ReadAll on V1 WAL: %v", err)
	}
	if _, err := w.ReadFrom(1); err != nil {
		t.Fatalf("ReadFrom on V1 WAL: %v", err)
	}
	if err := w.Scan(func(domain.EventBatch) error { return nil }); err != nil {
		t.Fatalf("Scan on V1 WAL: %v", err)
	}
	closeWAL(t, w)

	w = openWAL(t, path)
	defer w.Close()
	if _, err := w.ReadAll(); err != nil {
		t.Fatalf("ReadAll after reopen V1: %v", err)
	}
	if recs, err := w.ReadAllRecords(); err != nil || len(recs) != 1 {
		t.Fatalf("ReadAllRecords after reopen = %d, %v", len(recs), err)
	}
}

func TestV2OpenRejectsUnknownSchemaVersionWithoutTruncation(t *testing.T) {
	path := newTestWALPath(t)
	badPayload := []byte("{\"schemaVersion\":3}")
	badRec, err := buildRecord(1, 1700000000000, badPayload)
	if err != nil {
		t.Fatal(err)
	}
	data := writeRawFile(t, path, badRec)
	if w, err := Open(path); !errors.Is(err, ErrUnsupportedSchemaVersion) {
		if w != nil {
			_ = w.Close()
		}
		t.Fatalf("Open error = %v, want ErrUnsupportedSchemaVersion", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, data) {
		t.Fatal("unknown schemaVersion file was modified")
	}
}

func TestV2ScanRecordsNeverTruncates(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	appendBatch(t, w, simpleBatch(1))

	frame := encodeV2RecordForTest(t, 2, mustV2BatchForTest(t, "AccountCreated", 2))
	appendRawBytes(t, path, frame[:len(frame)-5])
	before, err := os.ReadFile(path)
	if err != nil {
		closeWAL(t, w)
		t.Fatal(err)
	}
	if _, err := w.ReadAllRecords(); !errors.Is(err, ErrTruncatedRecord) {
		t.Fatalf("ReadAllRecords error = %v, want ErrTruncatedRecord", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Fatal("ScanRecords truncated the WAL")
	}
	closeWAL(t, w)
}

func TestV2AppendExpectedV2ValidationLeavesWALUnchanged(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()

	bad := mustV2BatchForTest(t, "AccountCreated", 1)
	bad.Events[0].Data.Payload = []byte("{\"accountId\":0,\"accountType\":\"USER\",\"status\":\"ACTIVE\",\"createdAt\":0}")
	if _, err := w.AppendExpectedV2(1, bad); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("invalid V2 AppendExpected error = %v, want ErrInvalidPayload", err)
	}
	if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
		t.Fatalf("invalid V2 append modified state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	if w.Failure() != nil {
		t.Fatalf("invalid V2 input marked WAL failed: %v", w.Failure())
	}
	if _, err := w.NextSequence(); err != nil {
		t.Fatalf("NextSequence after validation failure: %v", err)
	}

	if _, err := w.AppendExpectedV2(1, mustV2BatchForTest(t, "AccountCreated", 2)); !errors.Is(err, ErrExpectedSequenceMismatch) {
		t.Fatalf("batch sequence mismatch error = %v, want ErrExpectedSequenceMismatch", err)
	}
	if _, err := w.AppendExpectedV2(2, mustV2BatchForTest(t, "AccountCreated", 1)); !errors.Is(err, ErrSequenceGap) {
		t.Fatalf("expected gap error = %v, want ErrSequenceGap", err)
	}

	v1 := simpleBatch(1)
	if _, err := w.AppendExpected(1, v1); err != nil {
		t.Fatalf("V1 AppendExpected: %v", err)
	}
	if _, err := w.AppendExpectedV2(2, mustV2BatchForTest(t, "AccountCreated", 2)); !errors.Is(err, ErrBatchSchemaMismatch) {
		t.Fatalf("V2 append after V1 error = %v, want ErrBatchSchemaMismatch", err)
	}
	badSchema := mustV2BatchForTest(t, "AccountCreated", 3)
	badSchema.SchemaVersion = 1
	if _, err := w.AppendExpectedV2(3, badSchema); !errors.Is(err, ErrBatchSchemaMismatch) {
		t.Fatalf("V2 API error = %v, want ErrBatchSchemaMismatch", err)
	}
}

func TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()

	const workers = 16
	batch := mustV2BatchForTest(t, "AccountCreated", 1)
	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = w.AppendExpectedV2(1, batch)
		}(i)
	}
	wg.Wait()

	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
			continue
		}
		if !errors.Is(err, ErrSequenceDuplicate) && !errors.Is(err, ErrSequenceOutOfOrder) && !errors.Is(err, ErrSequenceGap) {
			t.Fatalf("unexpected concurrent AppendExpectedV2 error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful concurrent AppendExpectedV2 = %d want 1", successes)
	}
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("state after concurrent append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	recs, err := w.ReadAllRecords()
	if err != nil || len(recs) != 1 || recs[0].V2 == nil {
		t.Fatalf("ReadAllRecords after concurrent append = %d, %v", len(recs), err)
	}
}

func TestV1AppendExpectedSequenceSchemaAndConcurrency(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()

	if seq, err := w.AppendExpected(1, simpleBatch(1)); err != nil || seq != 1 {
		t.Fatalf("V1 AppendExpected = %d, %v; want 1, nil", seq, err)
	}
	if _, err := w.AppendExpected(1, simpleBatch(1)); !errors.Is(err, ErrSequenceDuplicate) {
		t.Fatalf("duplicate expected error = %v, want ErrSequenceDuplicate", err)
	}
	if _, err := w.AppendExpected(3, simpleBatch(3)); !errors.Is(err, ErrSequenceGap) {
		t.Fatalf("gap expected error = %v, want ErrSequenceGap", err)
	}
	if _, err := w.AppendExpected(2, simpleBatch(3)); !errors.Is(err, ErrExpectedSequenceMismatch) {
		t.Fatalf("batch sequence mismatch error = %v, want ErrExpectedSequenceMismatch", err)
	}
	if seq, err := w.AppendExpected(2, simpleBatch(2)); err != nil || seq != 2 {
		t.Fatalf("V1 AppendExpected second = %d, %v; want 2, nil", seq, err)
	}

	badSchemaPath := newTestWALPath(t)
	badSchemaWAL := openWAL(t, badSchemaPath)
	defer badSchemaWAL.Close()
	badV1 := simpleBatch(1)
	badV1.SchemaVersion = 2
	if _, err := badSchemaWAL.AppendExpected(1, badV1); !errors.Is(err, ErrBatchSchemaMismatch) {
		t.Fatalf("V1 AppendExpected schema mismatch error = %v, want ErrBatchSchemaMismatch", err)
	}
	badV2 := mustV2BatchForTest(t, "AccountCreated", 1)
	badV2.SchemaVersion = 1
	if _, err := badSchemaWAL.AppendExpectedV2(1, badV2); !errors.Is(err, ErrBatchSchemaMismatch) {
		t.Fatalf("V2 AppendExpectedV2 schema mismatch error = %v, want ErrBatchSchemaMismatch", err)
	}

	concurrentPath := newTestWALPath(t)
	concurrentWAL := openWAL(t, concurrentPath)
	defer concurrentWAL.Close()
	const workers = 16
	batch := simpleBatch(1)
	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = concurrentWAL.AppendExpected(1, batch)
		}(i)
	}
	wg.Wait()
	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
			continue
		}
		if !errors.Is(err, ErrSequenceDuplicate) && !errors.Is(err, ErrSequenceOutOfOrder) && !errors.Is(err, ErrSequenceGap) {
			t.Fatalf("unexpected concurrent V1 AppendExpected error: %v", err)
		}
	}
	if successes != 1 || concurrentWAL.LastWALSequence() != 1 || concurrentWAL.RecordCount() != 1 {
		t.Fatalf("V1 concurrent state: successes=%d seq=%d records=%d", successes, concurrentWAL.LastWALSequence(), concurrentWAL.RecordCount())
	}
}

func TestAppendExpectedV2FailureModes(t *testing.T) {
	t.Run("write_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openWAL(t, path)
		defer w.Close()
		w.writeFn = func([]byte) (int, error) { return 0, errors.New("injected write failure") }
		if _, err := w.AppendExpectedV2(1, mustV2BatchForTest(t, "AccountCreated", 1)); !errors.Is(err, ErrWriteFailed) {
			t.Fatalf("error = %v, want ErrWriteFailed", err)
		}
		if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
			t.Fatalf("state after write failure seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
		}
		if _, err := w.AppendExpectedV2(1, mustV2BatchForTest(t, "AccountCreated", 1)); !errors.Is(err, ErrUnusable) {
			t.Fatalf("second append error = %v, want ErrUnusable", err)
		}
		if _, err := w.NextSequence(); !errors.Is(err, ErrUnusable) {
			t.Fatalf("NextSequence after failure = %v, want ErrUnusable", err)
		}
		if err := w.ScanRecords(nil); !errors.Is(err, ErrUnusable) {
			t.Fatalf("ScanRecords after failure = %v, want ErrUnusable", err)
		}
	})

	t.Run("short_write_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openWAL(t, path)
		defer w.Close()
		orig := w.writeFn
		w.writeFn = func(p []byte) (int, error) {
			n, _ := orig(p[:len(p)/2])
			return n, errors.New("injected short write")
		}
		if _, err := w.AppendExpectedV2(1, mustV2BatchForTest(t, "AccountCreated", 1)); !errors.Is(err, ErrWriteFailed) {
			t.Fatalf("error = %v, want ErrWriteFailed", err)
		}
		if _, err := w.NextSequence(); !errors.Is(err, ErrUnusable) {
			t.Fatalf("NextSequence after short write = %v, want ErrUnusable", err)
		}
	})

	t.Run("fsync_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openWAL(t, path)
		defer w.Close()
		w.syncFn = func() error { return errors.New("injected fsync failure") }
		if _, err := w.AppendExpectedV2(1, mustV2BatchForTest(t, "AccountCreated", 1)); !errors.Is(err, ErrSyncFailed) {
			t.Fatalf("error = %v, want ErrSyncFailed", err)
		}
		if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
			t.Fatalf("state after fsync failure seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
		}
		if _, err := w.NextSequence(); !errors.Is(err, ErrUnusable) {
			t.Fatalf("NextSequence after fsync failure = %v, want ErrUnusable", err)
		}
	})
}

func TestNextSequenceClosedAndExhausted(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	if got, err := w.NextSequence(); err != nil || got != 1 {
		t.Fatalf("NextSequence = %d, %v; want 1, nil", got, err)
	}
	w.lastSeq = ^uint64(0)
	if _, err := w.NextSequence(); !errors.Is(err, ErrSequenceOutOfOrder) {
		t.Fatalf("exhausted NextSequence error = %v, want ErrSequenceOutOfOrder", err)
	}
	w.lastSeq = 0
	closeWAL(t, w)
	if _, err := w.NextSequence(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed NextSequence error = %v, want ErrClosed", err)
	}
}

func TestV2RecordScannerCheckpointAndReadAllRecords(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()
	if _, err := w.AppendExpectedV2(1, mustV2BatchForTest(t, "AccountCreated", 1)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.AppendExpectedV2(2, mustV2BatchForTest(t, "AssetCreated", 2)); err != nil {
		t.Fatal(err)
	}
	var seen []uint64
	if err := w.ScanRecords(func(rec Record) error {
		seen = append(seen, rec.WALSequence)
		return nil
	}); err != nil {
		t.Fatalf("ScanRecords: %v", err)
	}
	if len(seen) != 2 || seen[0] != 1 || seen[1] != 2 {
		t.Fatalf("seen sequences = %v want [1 2]", seen)
	}
}

func (w *WAL) Failure() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.failed {
		return ErrUnusable
	}
	return nil
}
