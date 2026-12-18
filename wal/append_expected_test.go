package wal

import (
	"errors"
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

func TestAppendExpectedWritesAndReopens(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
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

	w = openWAL(t, path)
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

func TestAppendExpectedSequenceAndValidation(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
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

func TestAppendExpectedRejectsInvalidBatchBeforeWrite(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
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

func TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()

	const workers = 16
	batch := simpleStrictBatch(1)
	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = w.AppendExpected(1, batch)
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
			t.Fatalf("unexpected concurrent AppendExpected error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful concurrent AppendExpected = %d want 1", successes)
	}
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("state after concurrent append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
}

func TestAppendExpectedFailureModes(t *testing.T) {
	t.Run("write_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openWAL(t, path)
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
		w := openWAL(t, path)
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
		w := openWAL(t, path)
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
