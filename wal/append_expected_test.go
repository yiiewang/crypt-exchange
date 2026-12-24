package wal

import (
	"errors"
	"os"
	"reflect"
	"sync"
	"testing"
)

func simpleStrictBatch(seq uint64) EventBatch {
	batch := strictEventBatchDTO()
	batch.WALSequence = seq
	batch.CommandSequence = seq
	if batch.IdempotencyResult != nil {
		batch.IdempotencyResult.WALSequence = seq
		batch.IdempotencyResult.CommandSequence = seq
	}
	return batch
}

// TestAppendExpectedWritesAndReopens verifies that AppendExpected writes a
// strict batch at the expected sequence, advances NextSequence, and that a
// strict reopen restores the same sequence, record count, frame timestamp and
// decoded strict batch. It guards the migrated strict WAL helper path.
func TestAppendExpectedWritesAndReopens(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	next, err := w.NextSequence()
	if err != nil || next != 1 {
		t.Fatalf("NextSequence = %d, %v; want 1, nil", next, err)
	}
	seq, err := w.AppendExpected(1, simpleStrictBatch(1))
	if err != nil || seq != 1 {
		t.Fatalf("AppendExpected = %d, %v; want 1, nil", seq, err)
	}
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("state after append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	if next, err := w.NextSequence(); err != nil || next != 2 {
		t.Fatalf("NextSequence after append = %d, %v; want 2, nil", next, err)
	}
	closeWAL(t, w)

	w = openStrictWALForTest(t, path)
	defer w.Close()
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("reopen state seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	records, err := w.ReadAllRecords()
	if err != nil || len(records) != 1 {
		t.Fatalf("ReadAllRecords = %d, %v; want 1, nil", len(records), err)
	}
	record := records[0]
	if record.WALSequence != 1 || record.Batch.WALSequence != 1 {
		t.Fatalf("record sequence = %d/%d", record.WALSequence, record.Batch.WALSequence)
	}
	if record.Batch.CommandType != CommandPlaceLimit {
		t.Fatalf("reopened batch command = %s", record.Batch.CommandType)
	}
	if record.FrameTimestamp <= 0 {
		t.Fatalf("frame timestamp = %d", record.FrameTimestamp)
	}
}

// TestAppendExpectedSequenceAndValidation verifies that AppendExpected rejects
// duplicate, gap, out-of-order and batch/expected sequence mismatches without
// advancing state, then still accepts the next valid strict batch.
func TestAppendExpectedSequenceAndValidation(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	defer w.Close()

	if seq, err := w.AppendExpected(1, simpleStrictBatch(1)); err != nil || seq != 1 {
		t.Fatalf("AppendExpected = %d, %v; want 1, nil", seq, err)
	}
	if _, err := w.AppendExpected(1, simpleStrictBatch(1)); !errors.Is(err, ErrSequenceDuplicate) {
		t.Fatalf("duplicate expected error = %v, want ErrSequenceDuplicate", err)
	}
	if _, err := w.AppendExpected(3, simpleStrictBatch(3)); !errors.Is(err, ErrSequenceGap) {
		t.Fatalf("gap expected error = %v, want ErrSequenceGap", err)
	}
	if _, err := w.AppendExpected(2, simpleStrictBatch(3)); !errors.Is(err, ErrExpectedSequenceMismatch) {
		t.Fatalf("batch sequence mismatch error = %v, want ErrExpectedSequenceMismatch", err)
	}
	if seq, err := w.AppendExpected(2, simpleStrictBatch(2)); err != nil || seq != 2 {
		t.Fatalf("AppendExpected second = %d, %v; want 2, nil", seq, err)
	}
}

// TestAppendExpectedRejectsInvalidBatchBeforeWrite verifies that strict schema
// encoding errors are rejected before any bytes are written and leave the WAL
// sequence, record count and NextSequence unchanged.
func TestAppendExpectedRejectsInvalidBatchBeforeWrite(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	defer w.Close()

	batch := simpleStrictBatch(1)
	batch.RequestID = ""
	if _, err := w.AppendExpected(1, batch); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidPayload)
	}
	if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
		t.Fatalf("state after validation failure seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	if next, err := w.NextSequence(); err != nil || next != 1 {
		t.Fatalf("NextSequence after validation failure = %d, %v; want 1, nil", next, err)
	}
}

// runConcurrentSameExpectedAppend opens a strict WAL, synchronizes workers on
// a start-channel barrier, and has every worker call AppendExpected(1, batch)
// concurrently. It returns the open WAL, its path, the batch and per-worker
// errors; callers assert exactly-one-winner and persistence invariants.
func runConcurrentSameExpectedAppend(t *testing.T, workers int) (*WAL, string, EventBatch, []error) {
	t.Helper()
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	batch := simpleStrictBatch(1)
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			_, errs[idx] = w.AppendExpected(1, batch)
		}(i)
	}
	close(start)
	wg.Wait()
	return w, path, batch, errs
}

func assertSingleExpectedWinnerErrors(t *testing.T, errs []error) {
	t.Helper()
	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
			continue
		}
		if !errors.Is(err, ErrSequenceDuplicate) && !errors.Is(err, ErrSequenceOutOfOrder) && !errors.Is(err, ErrSequenceGap) {
			t.Fatalf("unexpected concurrent AppendExpected error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful concurrent AppendExpected = %d want 1", successes)
	}
}

// TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds verifies that
// concurrent AppendExpected calls for the same expected sequence are serialized
// by the WAL lock/mutex: exactly one succeeds, losers return sequence errors,
// and only one record is persisted. Synchronization uses a channel barrier.
func TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds(t *testing.T) {
	w, _, _, errs := runConcurrentSameExpectedAppend(t, 16)
	defer w.Close()
	assertSingleExpectedWinnerErrors(t, errs)
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("state after concurrent append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
}

// TestStage36FZ10AppendExpectedConcurrentSingleWinner verifies the FZ-10 WAL
// concurrency contract: with a goroutine barrier, concurrent AppendExpected
// calls for the same expected sequence produce exactly one durable record and
// one winner; all losers receive ErrSequence* and write nothing; one frame is
// present on disk and strict reopen decodes exactly that batch. It prevents
// double-write or lost-winner regressions on the strict WAL path.
func TestStage36FZ10AppendExpectedConcurrentSingleWinner(t *testing.T) {
	const workers = 24
	w, path, batch, errs := runConcurrentSameExpectedAppend(t, workers)
	assertSingleExpectedWinnerErrors(t, errs)
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		_ = w.Close()
		t.Fatalf("state after concurrent append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		_ = w.Close()
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 1 || records[0].WALSequence != 1 || !reflect.DeepEqual(records[0].Batch, batch) {
		_ = w.Close()
		t.Fatalf("records = %+v, want single seq 1 batch", records)
	}
	if next, err := w.NextSequence(); err != nil || next != 2 {
		_ = w.Close()
		t.Fatalf("NextSequence after concurrent winner = %d, %v; want 2, nil", next, err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	oneRecord := strictRecordForTest(t, 1, batch)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat WAL: %v", err)
	}
	if info.Size() != int64(len(oneRecord)) {
		t.Fatalf("WAL size = %d want exactly one frame %d bytes", info.Size(), len(oneRecord))
	}
	reopened, err := OpenStrict(path)
	if err != nil {
		t.Fatalf("reopen strict WAL: %v", err)
	}
	defer reopened.Close()
	reopenedRecords, err := reopened.ReadAllRecords()
	if err != nil {
		t.Fatalf("reopened ReadAllRecords: %v", err)
	}
	if len(reopenedRecords) != 1 || reopenedRecords[0].WALSequence != 1 {
		t.Fatalf("reopened records = %d, want 1 seq 1", len(reopenedRecords))
	}
}

// TestAppendExpectedFailureModes verifies write, short-write and fsync failure
// injection at the package-internal writeFn/syncFn boundary: the failing call
// returns ErrWriteFailed/ErrSyncFailed without advancing sequence or records,
// and the instance becomes unusable for later appends. These are simulated
// function-level faults, not real disk faults.
func TestAppendExpectedFailureModes(t *testing.T) {
	t.Run("write_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openStrictWALForTest(t, path)
		defer w.Close()
		w.writeFn = func([]byte) (int, error) { return 0, errors.New("injected write failure") }
		if _, err := w.AppendExpected(1, simpleStrictBatch(1)); !errors.Is(err, ErrWriteFailed) {
			t.Fatalf("error = %v, want ErrWriteFailed", err)
		}
		if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
			t.Fatalf("state after write failure seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
		}
		if _, err := w.AppendExpected(1, simpleStrictBatch(1)); !errors.Is(err, ErrUnusable) {
			t.Fatalf("second append error = %v, want ErrUnusable", err)
		}
		if _, err := w.NextSequence(); !errors.Is(err, ErrUnusable) {
			t.Fatalf("NextSequence after failure = %v, want ErrUnusable", err)
		}
	})

	t.Run("short_write_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openStrictWALForTest(t, path)
		defer w.Close()
		orig := w.writeFn
		w.writeFn = func(p []byte) (int, error) {
			n, _ := orig(p[:len(p)/2])
			return n, errors.New("injected short write")
		}
		if _, err := w.AppendExpected(1, simpleStrictBatch(1)); !errors.Is(err, ErrWriteFailed) {
			t.Fatalf("error = %v, want ErrWriteFailed", err)
		}
		if _, err := w.NextSequence(); !errors.Is(err, ErrUnusable) {
			t.Fatalf("NextSequence after short write = %v, want ErrUnusable", err)
		}
	})

	t.Run("fsync_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openStrictWALForTest(t, path)
		defer w.Close()
		w.syncFn = func() error { return errors.New("injected fsync failure") }
		if _, err := w.AppendExpected(1, simpleStrictBatch(1)); !errors.Is(err, ErrSyncFailed) {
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

// TestNextSequenceClosedAndExhausted verifies NextSequence reports
// ErrSequenceOutOfOrder at MaxUint64 and ErrClosed after Close.
func TestNextSequenceClosedAndExhausted(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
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
