package wal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var (
	ErrCorruptWAL                 = errors.New("wal: corrupt WAL")
	ErrLegacyWALFormat            = errors.New("wal: legacy WAL format is not supported")
	ErrUnsupportedWALFormat       = errors.New("wal: unsupported WAL format")
	ErrLegacySnapshotFormat       = errors.New("wal: legacy snapshot format is not supported")
	ErrUnsupportedSnapshotFormat  = errors.New("wal: unsupported snapshot format")
	ErrUnexpectedDataDirEntry     = errors.New("wal: unexpected data directory entry")
	ErrSnapshotValidationRequired = errors.New("wal: snapshot requires strict validation before opening")
)

// SnapshotValidator strictly validates an existing CXS3 snapshot while the WAL
// data fd lock is still held by OpenStrict. The callback is read-only: it must
// not write the WAL or call OpenStrict on the same path (which returns
// ErrLocked). Full WAL/snapshot boundary validation is performed by the Engine
// recovery orchestration after OpenStrict returns, while the same *WAL still
// holds the data fd lock (ReadAllRecords), so the callback signature is kept
// stable.
type SnapshotValidator func(snapshotPath string, walLastSequence uint64) error

// StrictOpenOption configures OpenStrict.
type StrictOpenOption func(*strictOpenOptions)

type strictOpenOptions struct {
	validator SnapshotValidator
}

// WithSnapshotValidator installs the strict CXS3 snapshot validator invoked
// while OpenStrict holds the exclusive WAL data fd lock.
func WithSnapshotValidator(v SnapshotValidator) StrictOpenOption {
	return func(o *strictOpenOptions) {
		o.validator = v
	}
}

// Package-internal injection points for deterministic failure-path tests only.
// They default to the real implementations and are not exported API. Tests must
// restore them (defer) and must not run in parallel while overriding them.
var (
	strictAcquireLock = acquireLock
	strictSyncDir     = syncDir
	strictRemove      = os.Remove
	strictOpenHook    func(stage, path string)
)

// OpenStrict opens or creates a WAL using the Stage 3.6 non-destructive
// strict single-schema state machine:
//
//  1. read-only data directory precheck before creating any file or lock;
//  2. exclusive lock on the WAL file descriptor itself (strict paths never
//     create or lock a .lock file; an existing whitelisted .lock entry is
//     ignored and never relied upon for locking);
//  3. strict full-prefix scan on that same fd while the lock is held;
//  4. strict CXS3 snapshot validation hook (if a snapshot exists) while the
//     lock is still held;
//  5. continue appending on the same fd/lock without reopening.
//
// Any legacy, unsupported, corrupt, truncated-tail or unexpected data causes a
// typed error and leaves existing files byte-for-byte unchanged. For a newly
// created data directory, initialization failures clean up the created WAL and
// created empty directories; the only exception is a concurrent lock race
// (ErrLocked), where the created file belongs to the winner and is not unlinked.
func OpenStrict(path string, opts ...StrictOpenOption) (*WAL, error) {
	if path == "" {
		return nil, errors.New("wal: empty path")
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("wal: resolve path: %w", err)
	}
	var options strictOpenOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	dir := filepath.Dir(absPath)
	snapshotPath := absPath + ".snapshot"
	entries, dirExists, err := readDataDir(dir)
	if err != nil {
		return nil, err
	}
	snapshotPresent := false
	if dirExists {
		base := filepath.Base(absPath)
		for _, entry := range entries {
			name := entry.Name()
			if name != base && name != base+".snapshot" && name != base+".lock" {
				return nil, fmt.Errorf("%w: %s", ErrUnexpectedDataDirEntry, name)
			}
		}
		present, err := inspectSnapshotFormat(snapshotPath)
		if err != nil {
			return nil, err
		}
		snapshotPresent = present
	}

	walExists := false
	if dirExists {
		if _, err := os.Stat(absPath); err == nil {
			walExists = true
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("wal: stat data file: %w", err)
		}
	}
	if !walExists {
		if _, err := os.Stat(snapshotPath); err == nil {
			return nil, fmt.Errorf("%w: snapshot %s exists without WAL %s",
				ErrUnexpectedDataDirEntry, snapshotPath, absPath)
		}
		var createdDirs []string
		if !dirExists {
			createdDirs, err = createMissingDirs(dir)
			if err != nil {
				errs := append([]error{fmt.Errorf("wal: create data directory: %w", err)}, removeCreatedDirs(createdDirs)...)
				return nil, errors.Join(errs...)
			}
		}
		file, err := os.OpenFile(absPath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		if err != nil {
			errs := append([]error{fmt.Errorf("wal: create data file: %w", err)}, removeCreatedDirs(createdDirs)...)
			return nil, errors.Join(errs...)
		}
		if err := strictAcquireLock(file); err != nil {
			_ = file.Close()
			if errors.Is(err, ErrLocked) {
				// Explicit accepted concurrency exception: this call created the
				// file, but a concurrent opener may already hold its lock. Do not
				// unlink an inode that may be in use by another instance.
				return nil, fmt.Errorf("%w: %s", ErrLocked, absPath)
			}
			errs := []error{fmt.Errorf("wal: lock data file: %w", err)}
			if rmErr := strictRemove(absPath); rmErr != nil && !os.IsNotExist(rmErr) {
				errs = append(errs, fmt.Errorf("wal: remove created data file: %w", rmErr))
			}
			errs = append(errs, removeCreatedDirs(createdDirs)...)
			return nil, errors.Join(errs...)
		}
		if err := strictSyncDir(dir); err != nil {
			// Fixed cleanup order while the data fd lock is still held:
			// unlink created WAL -> release lock -> close fd -> remove created
			// empty directories in reverse creation order.
			errs := []error{fmt.Errorf("wal: sync data directory: %w", err)}
			if rmErr := strictRemove(absPath); rmErr != nil && !os.IsNotExist(rmErr) {
				errs = append(errs, fmt.Errorf("wal: remove created data file: %w", rmErr))
			}
			if relErr := releaseLock(file); relErr != nil {
				errs = append(errs, fmt.Errorf("wal: unlock: %w", relErr))
			}
			if closeErr := file.Close(); closeErr != nil {
				errs = append(errs, fmt.Errorf("wal: close data file: %w", closeErr))
			}
			errs = append(errs, removeCreatedDirs(createdDirs)...)
			return nil, errors.Join(errs...)
		}
		return &WAL{
			path:     absPath,
			file:     file,
			lockFile: file,
			writeFn:  file.Write,
			syncFn:   file.Sync,
		}, nil
	}

	file, err := os.OpenFile(absPath, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("wal: open data file: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("wal: stat open data file: %w", err)
	}
	if !info.Mode().IsRegular() {
		_ = file.Close()
		return nil, fmt.Errorf("%w: data file is not regular", ErrUnsupportedWALFormat)
	}
	if err := strictAcquireLock(file); err != nil {
		_ = file.Close()
		if errors.Is(err, ErrLocked) {
			return nil, fmt.Errorf("%w: %s", ErrLocked, absPath)
		}
		return nil, err
	}
	if strictOpenHook != nil {
		strictOpenHook("opened_locked", absPath)
	}
	pathInfo, err := os.Stat(absPath)
	if err != nil || !os.SameFile(info, pathInfo) {
		_ = releaseLock(file)
		_ = file.Close()
		return nil, fmt.Errorf("%w: data file changed while opening", ErrCorruptWAL)
	}
	res, err := scanStrictFile(file, nil)
	if err != nil {
		_ = releaseLock(file)
		_ = file.Close()
		return nil, classifyStrictScanError(err)
	}
	if snapshotPresent {
		if options.validator == nil {
			_ = releaseLock(file)
			_ = file.Close()
			return nil, fmt.Errorf("%w: %s", ErrSnapshotValidationRequired, snapshotPath)
		}
		if err := options.validator(snapshotPath, res.lastSeq); err != nil {
			_ = releaseLock(file)
			_ = file.Close()
			return nil, fmt.Errorf("wal: validate snapshot: %w", err)
		}
	}
	if _, err := file.Seek(0, io.SeekEnd); err != nil {
		_ = releaseLock(file)
		_ = file.Close()
		return nil, fmt.Errorf("wal: seek data file: %w", err)
	}
	return &WAL{
		path:     absPath,
		file:     file,
		lockFile: file,
		lastSeq:  res.lastSeq,
		records:  res.records,
		writeFn:  file.Write,
		syncFn:   file.Sync,
	}, nil
}

func readDataDir(dir string) ([]os.DirEntry, bool, error) {
	entries, err := os.ReadDir(dir)
	if err == nil {
		return entries, true, nil
	}
	if !os.IsNotExist(err) {
		return nil, false, fmt.Errorf("wal: read data directory: %w", err)
	}
	return nil, false, nil
}

// createMissingDirs creates dir and any missing parents one level at a time,
// returning the directories actually created in creation (parent -> child)
// order so callers can clean up exactly what this call created.
func createMissingDirs(dir string) ([]string, error) {
	dir = filepath.Clean(dir)
	var missing []string
	current := dir
	for {
		info, err := os.Stat(current)
		if err == nil {
			if !info.IsDir() {
				return nil, fmt.Errorf("wal: %s is not a directory", current)
			}
			break
		}
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("wal: stat directory %s: %w", current, err)
		}
		missing = append(missing, current)
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	created := make([]string, 0, len(missing))
	for i := len(missing) - 1; i >= 0; i-- {
		if err := os.Mkdir(missing[i], 0o755); err != nil {
			if os.IsExist(err) {
				continue
			}
			return created, fmt.Errorf("wal: create data directory %s: %w", missing[i], err)
		}
		created = append(created, missing[i])
	}
	return created, nil
}

// removeCreatedDirs removes directories created by this call in reverse
// creation order (child -> parent).
func removeCreatedDirs(created []string) []error {
	var errs []error
	for i := len(created) - 1; i >= 0; i-- {
		if err := strictRemove(created[i]); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("wal: remove created directory %s: %w", created[i], err))
		}
	}
	return errs
}

func inspectSnapshotFormat(snapshotPath string) (bool, error) {
	f, err := os.Open(snapshotPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("wal: inspect snapshot: %w", err)
	}
	defer f.Close()
	magic := make([]byte, 4)
	n, err := io.ReadFull(f, magic)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return true, fmt.Errorf("wal: inspect snapshot: %w", err)
	}
	if n == 0 {
		return true, fmt.Errorf("%w: empty snapshot", ErrUnsupportedSnapshotFormat)
	}
	if string(magic[:n]) == "CXSN" {
		return true, fmt.Errorf("%w: CXSN", ErrLegacySnapshotFormat)
	}
	if string(magic[:n]) != "CXS3" {
		return true, fmt.Errorf("%w: magic %q", ErrUnsupportedSnapshotFormat, string(magic[:n]))
	}
	return true, nil
}

func classifyStrictScanError(err error) error {
	switch {
	case errors.Is(err, ErrLegacyWALFormat), errors.Is(err, ErrCorruptWAL):
		return err
	case errors.Is(err, ErrTruncatedRecord), errors.Is(err, ErrCRCMismatch),
		errors.Is(err, ErrSequenceMismatch), errors.Is(err, ErrSequenceGap),
		errors.Is(err, ErrSequenceDuplicate), errors.Is(err, ErrSequenceOutOfOrder),
		errors.Is(err, ErrInvalidHeader), errors.Is(err, ErrPayloadTooLarge):
		return fmt.Errorf("%w: %w", ErrCorruptWAL, err)
	case errors.Is(err, ErrInvalidMagic), errors.Is(err, ErrUnsupportedVersion),
		errors.Is(err, ErrInvalidRecordType):
		return fmt.Errorf("%w: %w", ErrUnsupportedWALFormat, err)
	default:
		return fmt.Errorf("wal: strict scan: %w", err)
	}
}

// looksLikeLegacyDomainPayload is a read-only, deterministic classifier used
// only after strict payload decoding has already failed. It never accepts or
// decodes legacy data; it only distinguishes old domain-shaped JSON payloads
// from other corrupt strict payloads for error classification.
func looksLikeLegacyDomainPayload(payload []byte) bool {
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.UseNumber()
	value, ok := parseJSONProbeValue(dec)
	if !ok {
		return false
	}
	if _, err := dec.Token(); err != io.EOF {
		return false
	}
	root, ok := value.(map[string]any)
	if !ok {
		return false
	}
	if _, exists := root["accountVersionChanges"]; exists {
		return false
	}
	legacyKeys := map[string]bool{
		"walSequence": true, "commandSequence": true, "commandType": true,
		"requestId": true, "idempotencyKey": true, "events": true,
		"createdAt": true, "idempotencyResult": true,
	}
	for key := range root {
		if !legacyKeys[key] {
			return false
		}
	}
	eventsValue, ok := root["events"]
	if !ok {
		return false
	}
	events, ok := eventsValue.([]any)
	if !ok || len(events) == 0 {
		return false
	}
	legacyDataFields := map[string]bool{
		"EventSeq": true, "Timestamp": true, "Market": true, "OrderID": true,
		"ClientOrderID": true, "RequestID": true, "Side": true, "OrderType": true,
		"TradeID": true, "AccountID": true,
	}
	legacyShape := false
	for _, item := range events {
		eventObj, ok := item.(map[string]any)
		if !ok {
			return false
		}
		if _, ok := eventObj["type"].(string); !ok {
			return false
		}
		dataObj, ok := eventObj["data"].(map[string]any)
		if !ok {
			return false
		}
		for key := range dataObj {
			if legacyDataFields[key] {
				legacyShape = true
				break
			}
		}
	}
	if idemValue, exists := root["idempotencyResult"]; exists && idemValue != nil {
		if idemObj, ok := idemValue.(map[string]any); ok {
			for _, key := range []string{"ClientID", "RequestHash", "ExpiresAt", "RetentionPolicy", "OriginalResponseSummary"} {
				if _, exists := idemObj[key]; exists {
					legacyShape = true
					break
				}
			}
		}
	}
	return legacyShape
}

// parseJSONProbeValue parses one JSON value with strict object-key uniqueness
// checks and returns ok=false for any malformed input.
func parseJSONProbeValue(dec *json.Decoder) (any, bool) {
	tok, err := dec.Token()
	if err != nil {
		return nil, false
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			obj := make(map[string]any)
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, false
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, false
				}
				if _, exists := obj[key]; exists {
					return nil, false
				}
				value, ok := parseJSONProbeValue(dec)
				if !ok {
					return nil, false
				}
				obj[key] = value
			}
			end, err := dec.Token()
			if err != nil || end != json.Delim('}') {
				return nil, false
			}
			return obj, true
		case '[':
			arr := make([]any, 0)
			for dec.More() {
				value, ok := parseJSONProbeValue(dec)
				if !ok {
					return nil, false
				}
				arr = append(arr, value)
			}
			end, err := dec.Token()
			if err != nil || end != json.Delim(']') {
				return nil, false
			}
			return arr, true
		default:
			return nil, false
		}
	case string, json.Number, bool, nil:
		return v, true
	default:
		return nil, false
	}
}
