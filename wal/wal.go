package wal

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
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
// serialized by an internal mutex and by an exclusive OS file lock for the
// lifetime of the instance.
type WAL struct {
	path     string
	lockPath string
	file     *os.File
	lockFile *os.File

	mu             sync.Mutex
	lastSeq        uint64
	records        int
	truncatedBytes int64
	closed         bool
	failed         bool

	// writeFn and syncFn default to the underlying *os.File methods. They are
	// unexported fields to allow deterministic failure injection in tests.
	writeFn func([]byte) (int, error)
	syncFn  func() error
}

// Open opens or creates the WAL file at path, acquires the exclusive
// single-instance lock, validates every complete record, and truncates a
// confirmed partially written tail record. Corruption in any complete record
// returns an explicit error and leaves the file untouched.
func Open(path string) (*WAL, error) {
	if path == "" {
		return nil, errors.New("wal: empty path")
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("wal: resolve path: %w", err)
	}
	lockPath := absPath + ".lock"
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("wal: open lock file: %w", err)
	}
	if err := acquireLock(lockFile); err != nil {
		_ = lockFile.Close()
		if errors.Is(err, ErrLocked) {
			return nil, fmt.Errorf("%w: %s", ErrLocked, absPath)
		}
		if errors.Is(err, ErrLockUnsupported) {
			return nil, err
		}
		return nil, fmt.Errorf("wal: lock %s: %w", lockPath, err)
	}
	cleanupLock := func() {
		_ = releaseLock(lockFile)
		_ = lockFile.Close()
	}

	existed := true
	if _, err := os.Stat(absPath); err != nil {
		if os.IsNotExist(err) {
			existed = false
		} else {
			cleanupLock()
			return nil, fmt.Errorf("wal: stat data file: %w", err)
		}
	}
	file, err := os.OpenFile(absPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	if err != nil {
		cleanupLock()
		return nil, fmt.Errorf("wal: open data file: %w", err)
	}
	if !existed {
		if err := syncDir(filepath.Dir(absPath)); err != nil {
			_ = file.Close()
			cleanupLock()
			return nil, fmt.Errorf("wal: sync data directory: %w", err)
		}
	}

	res, err := scanFile(file, true, nil)
	if err != nil {
		_ = file.Close()
		cleanupLock()
		return nil, err
	}

	w := &WAL{
		path:           absPath,
		lockPath:       lockPath,
		file:           file,
		lockFile:       lockFile,
		lastSeq:        res.lastSeq,
		records:        res.records,
		truncatedBytes: res.truncatedBytes,
		writeFn:        file.Write,
		syncFn:         file.Sync,
	}
	return w, nil
}

// Append encodes and appends one complete EventBatch record and fsyncs it.
// Success is returned only after both the write and fsync succeed. Any write
// or fsync error permanently marks the instance unusable for further appends.
func (w *WAL) Append(batch domain.EventBatch) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.ensureWritable(); err != nil {
		return err
	}
	if w.lastSeq == math.MaxUint64 {
		return fmt.Errorf("%w: sequence exhausted", ErrSequenceOutOfOrder)
	}
	expected := w.lastSeq + 1
	if batch.WALSequence != expected {
		if batch.WALSequence == w.lastSeq && w.lastSeq != 0 {
			return fmt.Errorf("%w: got %d last %d", ErrSequenceDuplicate, batch.WALSequence, w.lastSeq)
		}
		if batch.WALSequence < expected {
			return fmt.Errorf("%w: got %d want %d", ErrSequenceOutOfOrder, batch.WALSequence, expected)
		}
		return fmt.Errorf("%w: got %d want %d", ErrSequenceGap, batch.WALSequence, expected)
	}
	return w.appendDomainExpectedLocked(expected, batch)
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

func (w *WAL) appendDomainExpectedLocked(expected uint64, batch domain.EventBatch) error {
	payload, err := encodePayload(batch)
	if err != nil {
		return err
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

// ReadAll reads and validates all WAL records from disk in file order.
func (w *WAL) ReadAll() ([]domain.EventBatch, error) {
	batches := make([]domain.EventBatch, 0)
	err := w.Scan(func(batch domain.EventBatch) error {
		batches = append(batches, batch)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return batches, nil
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
	_, err := scanStrictFile(w.file, false, func(record Record) error {
		records = append(records, record)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

// ReadFrom validates the whole WAL in file order (including continuity from
// sequence 1) and returns only records whose WALSequence >= startSeq. Passing
// startSeq <= 1 returns all records.
func (w *WAL) ReadFrom(startSeq uint64) ([]domain.EventBatch, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil, ErrClosed
	}
	batches := make([]domain.EventBatch, 0)
	_, err := scanFile(w.file, false, func(batch domain.EventBatch) error {
		if batch.WALSequence >= startSeq {
			batches = append(batches, batch)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return batches, nil
}

// Scan reads and validates all WAL records in file order and invokes fn for
// each decoded EventBatch. It never mutates domain state or truncates the file.
func (w *WAL) Scan(fn func(domain.EventBatch) error) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return ErrClosed
	}
	if err := w.ensureWritable(); err != nil {
		return err
	}
	visit := fn
	if visit == nil {
		visit = func(domain.EventBatch) error { return nil }
	}
	_, err := scanFile(w.file, false, visit)
	return err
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
		if err := w.file.Close(); err != nil {
			errs = append(errs, fmt.Errorf("wal: close data file: %w", err))
		}
	}
	if w.lockFile != nil {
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

// TailTruncatedBytes returns the number of partially written tail bytes
// truncated during Open (0 if no truncation occurred).
func (w *WAL) TailTruncatedBytes() int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.truncatedBytes
}

type scanResult struct {
	lastSeq        uint64
	records        int
	validEnd       int64
	truncatedBytes int64
}

func scanFile(f *os.File, allowTruncate bool, visit func(domain.EventBatch) error) (scanResult, error) {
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
				return res, fmt.Errorf("offset %d: %w", offset, err)
			}
			if !allowTruncate {
				return res, fmt.Errorf("%w: partial header at offset %d (%d bytes)", ErrTruncatedRecord, offset, remaining)
			}
			res.validEnd = offset
			res.truncatedBytes = remaining
			break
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
			if !allowTruncate {
				return res, fmt.Errorf("%w: payload at offset %d needs %d bytes, have %d",
					ErrTruncatedRecord, offset, header.PayloadLength, payloadRemaining)
			}
			res.validEnd = offset
			res.truncatedBytes = remaining
			break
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
		batch, err := decodePayload(payload)
		if err != nil {
			return res, fmt.Errorf("offset %d walSeq %d: %w", offset, header.WALSequence, err)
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
			if err := visit(batch); err != nil {
				return res, err
			}
		}
		res.lastSeq = header.WALSequence
		res.records++
		offset += HeaderSize + int64(header.PayloadLength)
	}
	if res.truncatedBytes > 0 {
		if err := f.Truncate(res.validEnd); err != nil {
			return res, fmt.Errorf("wal: truncate torn tail: %w", err)
		}
		if err := f.Sync(); err != nil {
			return res, fmt.Errorf("wal: sync after truncating torn tail: %w", err)
		}
	} else {
		res.validEnd = size
	}
	return res, nil
}

func scanStrictFile(f *os.File, allowTruncate bool, visit func(Record) error) (scanResult, error) {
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
				return res, fmt.Errorf("offset %d: %w", offset, err)
			}
			if !allowTruncate {
				return res, fmt.Errorf("%w: partial header at offset %d (%d bytes)", ErrTruncatedRecord, offset, remaining)
			}
			res.validEnd = offset
			res.truncatedBytes = remaining
			break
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
			if !allowTruncate {
				return res, fmt.Errorf("%w: payload at offset %d needs %d bytes, have %d",
					ErrTruncatedRecord, offset, header.PayloadLength, payloadRemaining)
			}
			res.validEnd = offset
			res.truncatedBytes = remaining
			break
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
			return res, fmt.Errorf("offset %d walSeq %d: %w", offset, header.WALSequence, err)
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
	if res.truncatedBytes > 0 {
		if err := f.Truncate(res.validEnd); err != nil {
			return res, fmt.Errorf("wal: truncate torn tail: %w", err)
		}
		if err := f.Sync(); err != nil {
			return res, fmt.Errorf("wal: sync after truncating torn tail: %w", err)
		}
	} else {
		res.validEnd = size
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
