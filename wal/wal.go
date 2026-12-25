package wal

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sync"
	"time"
)

var (
	ErrLocked                   = errors.New("wal: locked by another instance")
	ErrLockUnsupported          = errors.New("wal: file locking is not supported on this platform")
	ErrClosed                   = errors.New("wal: closed")
	ErrUnusable                 = errors.New("wal: unusable after write or fsync failure")
	ErrInvalidMagic             = errors.New("wal: invalid magic")
	ErrUnsupportedVersion       = errors.New("wal: unsupported format version")
	ErrExpectedSequenceMismatch = errors.New("wal: batch wal sequence does not match expected")
	ErrInvalidRecordType        = errors.New("wal: invalid record type")
	ErrInvalidHeader            = errors.New("wal: invalid header")
	ErrPayloadTooLarge          = errors.New("wal: payload too large")
	ErrCRCMismatch              = errors.New("wal: crc32 mismatch")
	ErrInvalidPayload           = errors.New("wal: invalid payload")
	ErrSequenceMismatch         = errors.New("wal: header and payload wal sequence mismatch")
	ErrSequenceGap              = errors.New("wal: wal sequence gap")
	ErrSequenceDuplicate        = errors.New("wal: duplicate wal sequence")
	ErrSequenceOutOfOrder       = errors.New("wal: wal sequence out of order")
	ErrTruncatedRecord          = errors.New("wal: truncated record")
	ErrWriteFailed              = errors.New("wal: write failed")
	ErrSyncFailed               = errors.New("wal: fsync failed")
)

// Record is a strict single-schema WAL frame fact plus its decoded batch.
type Record struct {
	WALSequence    uint64
	FrameTimestamp int64
	Batch          EventBatch
}

// WAL is a single-segment, single-writer write-ahead log file. Access is
// serialized by an internal mutex and by an exclusive OS file lock on the WAL
// data file descriptor for the lifetime of the instance. WAL has no exported
// constructor other than OpenStrict; the strict single-schema path is the only
// online/startup WAL path.
type WAL struct {
	path     string
	file     *os.File
	lockFile *os.File

	mu      sync.Mutex
	lastSeq uint64
	records int
	closed  bool
	failed  bool

	// writeFn and syncFn default to the underlying *os.File methods. They are
	// unexported fields to allow deterministic failure injection in tests.
	writeFn func([]byte) (int, error)
	syncFn  func() error
}

func (w *WAL) ensureWritable() error {
	if w.closed {
		return ErrClosed
	}
	if w.failed {
		return ErrUnusable
	}
	return nil
}

// NextSequence observes the next WAL sequence without reserving it.
func (w *WAL) NextSequence() (uint64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.ensureWritable(); err != nil {
		return 0, err
	}
	if w.lastSeq == math.MaxUint64 {
		return 0, fmt.Errorf("%w: sequence exhausted", ErrSequenceOutOfOrder)
	}
	return w.lastSeq + 1, nil
}

// AppendExpected appends a strict single-schema batch only when expected
// equals lastSeq+1. It returns the actual durable WAL sequence.
func (w *WAL) AppendExpected(expected uint64, batch EventBatch) (uint64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.ensureWritable(); err != nil {
		return 0, err
	}
	if w.lastSeq == math.MaxUint64 {
		return 0, fmt.Errorf("%w: sequence exhausted", ErrSequenceOutOfOrder)
	}
	if expected != w.lastSeq+1 {
		return 0, expectedSequenceError(expected, w.lastSeq)
	}
	if batch.WALSequence != expected {
		return 0, fmt.Errorf("%w: batch %d expected %d", ErrExpectedSequenceMismatch, batch.WALSequence, expected)
	}
	if err := w.appendStrictExpectedLocked(expected, batch); err != nil {
		return 0, err
	}
	return w.lastSeq, nil
}

func (w *WAL) appendStrictExpectedLocked(expected uint64, batch EventBatch) error {
	if batch.WALSequence != expected {
		return fmt.Errorf("%w: batch %d expected %d", ErrExpectedSequenceMismatch, batch.WALSequence, expected)
	}
	payload, err := encodeStrictEventBatch(batch)
	if err != nil {
		return fmt.Errorf("strict encode: %w", err)
	}
	if len(payload) > MaxPayloadLength {
		return fmt.Errorf("%w: %d bytes", ErrPayloadTooLarge, len(payload))
	}
	record, err := buildRecord(batch.WALSequence, time.Now().UnixMilli(), payload)
	if err != nil {
		return err
	}
	if err := w.writeAndSync(record); err != nil {
		return err
	}
	w.lastSeq = batch.WALSequence
	w.records++
	return nil
}

func (w *WAL) writeAndSync(record []byte) error {
	if err := w.writeAll(record); err != nil {
		w.failed = true
		return fmt.Errorf("%w: %w", ErrWriteFailed, err)
	}
	if err := w.syncFn(); err != nil {
		w.failed = true
		return fmt.Errorf("%w: %w", ErrSyncFailed, err)
	}
	return nil
}

func expectedSequenceError(expected, lastSeq uint64) error {
	next := lastSeq + 1
	if expected == lastSeq && lastSeq != 0 {
		return fmt.Errorf("%w: got %d last %d", ErrSequenceDuplicate, expected, lastSeq)
	}
	if expected < next {
		return fmt.Errorf("%w: got %d want %d", ErrSequenceOutOfOrder, expected, next)
	}
	return fmt.Errorf("%w: got %d want %d", ErrSequenceGap, expected, next)
}

func (w *WAL) writeAll(record []byte) error {
	written := 0
	for written < len(record) {
		n, err := w.writeFn(record[written:])
		if n < 0 || n > len(record)-written {
			return io.ErrShortWrite
		}
		written += n
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

// ReadAllRecords reads and validates all WAL records with the strict
// single-schema decoder, returning frame facts and decoded batches.
func (w *WAL) ReadAllRecords() ([]Record, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil, ErrClosed
	}
	records := make([]Record, 0)
	_, err := scanStrictFile(w.file, func(record Record) error {
		records = append(records, record)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

// Close releases the file lock and closes file resources. Close is idempotent.
func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	var errs []error
	if w.file != nil {
		if err := releaseLock(w.file); err != nil {
			errs = append(errs, fmt.Errorf("wal: unlock: %w", err))
		}
		if err := w.file.Close(); err != nil {
			errs = append(errs, fmt.Errorf("wal: close data file: %w", err))
		}
	}
	if w.lockFile != nil && w.lockFile != w.file {
		if err := releaseLock(w.lockFile); err != nil {
			errs = append(errs, fmt.Errorf("wal: unlock: %w", err))
		}
		if err := w.lockFile.Close(); err != nil {
			errs = append(errs, fmt.Errorf("wal: close lock file: %w", err))
		}
	}
	return errors.Join(errs...)
}

// Path returns the absolute data file path.
func (w *WAL) Path() string { return w.path }

// LastWALSequence returns the WALSequence of the last durable record (0 if empty).
func (w *WAL) LastWALSequence() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.lastSeq
}

// RecordCount returns the number of valid records known to this instance.
func (w *WAL) RecordCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.records
}

type scanResult struct {
	lastSeq uint64
	records int
}

func scanStrictFile(f *os.File, visit func(Record) error) (scanResult, error) {
	var res scanResult
	info, err := f.Stat()
	if err != nil {
		return res, fmt.Errorf("wal: stat: %w", err)
	}
	size := info.Size()
	headerBuf := make([]byte, HeaderSize)
	var offset int64
	for offset < size {
		remaining := size - offset
		if remaining < HeaderSize {
			prefixLen := int(remaining)
			if _, err := f.ReadAt(headerBuf[:prefixLen], offset); err != nil {
				return res, fmt.Errorf("wal: read partial header at %d: %w", offset, err)
			}
			if err := validatePartialHeader(headerBuf[:prefixLen]); err != nil {
				return res, fmt.Errorf("%w: partial header at offset %d (%d bytes): %w",
					ErrTruncatedRecord, offset, remaining, err)
			}
			return res, fmt.Errorf("%w: partial header at offset %d (%d bytes)", ErrTruncatedRecord, offset, remaining)
		}
		if _, err := f.ReadAt(headerBuf, offset); err != nil {
			return res, fmt.Errorf("wal: read header at %d: %w", offset, err)
		}
		header, err := decodeHeader(headerBuf)
		if err != nil {
			return res, fmt.Errorf("offset %d: %w", offset, err)
		}
		payloadRemaining := remaining - HeaderSize
		if int64(header.PayloadLength) > payloadRemaining {
			return res, fmt.Errorf("%w: payload at offset %d needs %d bytes, have %d",
				ErrTruncatedRecord, offset, header.PayloadLength, payloadRemaining)
		}
		payload := make([]byte, header.PayloadLength)
		if _, err := f.ReadAt(payload, offset+HeaderSize); err != nil {
			return res, fmt.Errorf("wal: read payload at %d: %w", offset, err)
		}
		gotCRC := recordCRC(headerBuf[:HeaderSize-4], payload)
		if gotCRC != header.CRC32 {
			return res, fmt.Errorf("%w: offset %d walSeq %d got 0x%08x want 0x%08x",
				ErrCRCMismatch, offset, header.WALSequence, gotCRC, header.CRC32)
		}
		batch, err := decodeStrictEventBatch(payload)
		if err != nil {
			if looksLikeLegacyDomainPayload(payload) {
				return res, fmt.Errorf("%w: offset %d walSeq %d: %w",
					ErrLegacyWALFormat, offset, header.WALSequence, err)
			}
			return res, fmt.Errorf("%w: offset %d walSeq %d: %w",
				ErrCorruptWAL, offset, header.WALSequence, err)
		}
		if batch.WALSequence != header.WALSequence {
			return res, fmt.Errorf("%w: offset %d header %d payload %d",
				ErrSequenceMismatch, offset, header.WALSequence, batch.WALSequence)
		}
		if res.lastSeq == math.MaxUint64 {
			return res, fmt.Errorf("%w: sequence exhausted at offset %d", ErrSequenceOutOfOrder, offset)
		}
		expected := res.lastSeq + 1
		if header.WALSequence != expected {
			if header.WALSequence == res.lastSeq && res.lastSeq != 0 {
				return res, fmt.Errorf("%w: offset %d seq %d", ErrSequenceDuplicate, offset, header.WALSequence)
			}
			if header.WALSequence < expected {
				return res, fmt.Errorf("%w: offset %d got %d want %d",
					ErrSequenceOutOfOrder, offset, header.WALSequence, expected)
			}
			return res, fmt.Errorf("%w: offset %d got %d want %d",
				ErrSequenceGap, offset, header.WALSequence, expected)
		}
		if visit != nil {
			record := Record{
				WALSequence:    header.WALSequence,
				FrameTimestamp: header.Timestamp,
				Batch:          batch,
			}
			if err := visit(record); err != nil {
				return res, err
			}
		}
		res.lastSeq = header.WALSequence
		res.records++
		offset += HeaderSize + int64(header.PayloadLength)
	}
	return res, nil
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
