package wal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
)

func newTestWALPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "wal.log")
}

func openWAL(t *testing.T, path string) *WAL {
	t.Helper()
	w, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}
	return w
}

func appendBatch(t *testing.T, w *WAL, batch domain.EventBatch) {
	t.Helper()
	if err := w.Append(batch); err != nil {
		t.Fatalf("Append(seq=%d): %v", batch.WALSequence, err)
	}
}

func closeWAL(t *testing.T, w *WAL) {
	t.Helper()
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func assertDiskFile(t *testing.T, path string, want []domain.EventBatch) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var offset int64
	for i, batch := range want {
		if offset+HeaderSize > int64(len(raw)) {
			t.Fatalf("record %d: file too short (%d bytes)", i, len(raw))
		}
		headerRaw := raw[offset : offset+HeaderSize]
		header, err := decodeHeader(headerRaw)
		if err != nil {
			t.Fatalf("record %d header: %v", i, err)
		}
		if header.WALSequence != batch.WALSequence {
			t.Fatalf("record %d seq = %d want %d", i, header.WALSequence, batch.WALSequence)
		}
		end := offset + HeaderSize + int64(header.PayloadLength)
		if end > int64(len(raw)) {
			t.Fatalf("record %d payload truncated", i)
		}
		payload := raw[offset+HeaderSize : end]
		if got, wantCRC := recordCRC(headerRaw[:HeaderSize-4], payload), header.CRC32; got != wantCRC {
			t.Fatalf("record %d crc = 0x%08x want 0x%08x", i, got, wantCRC)
		}
		gotBatch, err := decodePayload(payload)
		if err != nil {
			t.Fatalf("record %d decode payload: %v", i, err)
		}
		if !reflect.DeepEqual(gotBatch, batch) {
			t.Fatalf("record %d batch mismatch:\n got=%#v\nwant=%#v", i, gotBatch, batch)
		}
		offset = end
	}
	if offset != int64(len(raw)) {
		t.Fatalf("trailing bytes in WAL: parsed %d of %d", offset, len(raw))
	}
	return raw
}

func writeRawFile(t *testing.T, path string, records ...[]byte) []byte {
	t.Helper()
	data := bytes.Join(records, nil)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatalf("write raw WAL: %v", err)
	}
	return data
}

func appendRawBytes(t *testing.T, path string, data []byte) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.Fatalf("open for append: %v", err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		t.Fatalf("append raw bytes: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close raw append: %v", err)
	}
}

func TestOpenCreatesNewWAL(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat created WAL: %v", err)
	}
	if info.Size() != 0 {
		t.Fatalf("new WAL size = %d want 0", info.Size())
	}
	if w.LastWALSequence() != 0 || w.RecordCount() != 0 || w.TailTruncatedBytes() != 0 {
		t.Fatalf("unexpected initial state: seq=%d records=%d truncated=%d",
			w.LastWALSequence(), w.RecordCount(), w.TailTruncatedBytes())
	}
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(batches) != 0 {
		t.Fatalf("new WAL has %d records", len(batches))
	}
	if _, err := os.Stat(path + ".lock"); err != nil {
		t.Fatalf("lock file missing: %v", err)
	}
}

func TestOpenEmptyExistingFileRecovery(t *testing.T) {
	path := newTestWALPath(t)
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatalf("create empty file: %v", err)
	}
	w := openWAL(t, path)
	if w.LastWALSequence() != 0 || w.RecordCount() != 0 || w.TailTruncatedBytes() != 0 {
		t.Fatalf("empty file state: seq=%d records=%d truncated=%d",
			w.LastWALSequence(), w.RecordCount(), w.TailTruncatedBytes())
	}
	appendBatch(t, w, simpleBatch(1))
	closeWAL(t, w)

	w = openWAL(t, path)
	defer w.Close()
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(batches) != 1 || batches[0].WALSequence != 1 {
		t.Fatalf("unexpected recovered batches: %+v", batches)
	}
}

func TestAppendSingleAndMultipleAndReopen(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)

	b1 := simpleBatch(1)
	appendBatch(t, w, b1)
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("after first append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file after first append: %v", err)
	}
	if len(raw) <= HeaderSize || string(raw[0:4]) != Magic {
		t.Fatalf("unexpected file content after first append (len=%d)", len(raw))
	}
	if seq := binary.BigEndian.Uint64(raw[8:16]); seq != 1 {
		t.Fatalf("header walSeq = %d want 1", seq)
	}

	b2 := simpleBatch(2)
	b3 := simpleBatch(3)
	appendBatch(t, w, b2)
	appendBatch(t, w, b3)
	if w.LastWALSequence() != 3 || w.RecordCount() != 3 {
		t.Fatalf("after three appends: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	closeWAL(t, w)

	w = openWAL(t, path)
	defer w.Close()
	if w.LastWALSequence() != 3 || w.RecordCount() != 3 {
		t.Fatalf("reopen state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	want := []domain.EventBatch{b1, b2, b3}
	if !reflect.DeepEqual(batches, want) {
		t.Fatalf("ReadAll mismatch:\n got=%#v\nwant=%#v", batches, want)
	}
	assertDiskFile(t, path, want)
}

func TestFullEventBatchRoundTripPreservesPrecisionAndIdempotency(t *testing.T) {
	path := newTestWALPath(t)
	want := fullBatch(1)
	w := openWAL(t, path)
	appendBatch(t, w, want)
	closeWAL(t, w)

	w = openWAL(t, path)
	defer w.Close()
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(batches) != 1 {
		t.Fatalf("record count = %d want 1", len(batches))
	}
	got := batches[0]
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("full batch round trip mismatch:\n got=%#v\nwant=%#v", got, want)
	}
	accepted, ok := got.Events[0].(*domain.OrderAccepted)
	if !ok {
		t.Fatalf("event 0 type = %T", got.Events[0])
	}
	if accepted.Price != domain.PriceTicks(9007199254740993) ||
		accepted.OriginalSize != domain.QtyUnits(9007199254740995) ||
		accepted.OrderID != 9007199254740997 {
		t.Fatalf("fixed-point values changed: %+v", accepted)
	}
	if got.IdempotencyResult == nil {
		t.Fatal("IdempotencyResult lost")
	}
	if !reflect.DeepEqual(got.IdempotencyResult, want.IdempotencyResult) {
		t.Fatalf("IdempotencyResult changed: %#v", got.IdempotencyResult)
	}
	if got.IdempotencyResult.ExpiresAt == nil || *got.IdempotencyResult.ExpiresAt != 1800000000456 {
		t.Fatalf("ExpiresAt lost: %v", got.IdempotencyResult.ExpiresAt)
	}
	wantTypes := []domain.EventType{
		domain.EventTypeOrderAccepted,
		domain.EventTypeOrderOpened,
		domain.EventTypeTradeExecuted,
		domain.EventTypeOrderPartiallyFilled,
		domain.EventTypeOrderFilled,
		domain.EventTypeOrderCanceled,
		domain.EventTypeOrderRejected,
	}
	for i, wt := range wantTypes {
		if got.Events[i].EventType() != wt {
			t.Fatalf("event %d type = %s want %s", i, got.Events[i].EventType(), wt)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	payloadText := string(raw[HeaderSize:])
	if !bytes.Contains(raw, []byte("9007199254740993")) ||
		!bytes.Contains(raw, []byte("9007199254740995")) {
		t.Fatalf("on-disk payload lost exact integers: %s", payloadText)
	}
}

func TestAppendRejectsDuplicateAndGapSequences(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()

	appendBatch(t, w, simpleBatch(1))
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	sizeAfterOne := info.Size()

	if err := w.Append(simpleBatch(1)); !errors.Is(err, ErrSequenceDuplicate) {
		t.Fatalf("duplicate sequence error = %v, want %v", err, ErrSequenceDuplicate)
	}
	if err := w.Append(simpleBatch(3)); !errors.Is(err, ErrSequenceGap) {
		t.Fatalf("gap sequence error = %v, want %v", err, ErrSequenceGap)
	}
	if err := w.Append(simpleBatch(0)); !errors.Is(err, ErrSequenceOutOfOrder) {
		t.Fatalf("zero sequence error = %v, want %v", err, ErrSequenceOutOfOrder)
	}
	info, err = os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Size() != sizeAfterOne || w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("rejected append modified WAL: size=%d want %d seq=%d records=%d",
			info.Size(), sizeAfterOne, w.LastWALSequence(), w.RecordCount())
	}

	appendBatch(t, w, simpleBatch(2))
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(batches) != 2 || batches[0].WALSequence != 1 || batches[1].WALSequence != 2 {
		t.Fatalf("unexpected batches after recovery from rejected appends: %+v", batches)
	}
}

func TestScanRejectsSequenceGapAndDuplicate(t *testing.T) {
	t.Run("gap", func(t *testing.T) {
		path := newTestWALPath(t)
		recs := [][]byte{
			rawRecordBytes(t, 1, simpleBatch(1)),
			rawRecordBytes(t, 3, simpleBatch(3)),
		}
		data := writeRawFile(t, path, recs...)
		w, err := Open(path)
		if !errors.Is(err, ErrSequenceGap) {
			if w != nil {
				_ = w.Close()
			}
			t.Fatalf("Open error = %v, want %v", err, ErrSequenceGap)
		}
		after, _ := os.ReadFile(path)
		if !bytes.Equal(after, data) {
			t.Fatal("corrupted file was modified on sequence gap")
		}
	})
	t.Run("duplicate", func(t *testing.T) {
		path := newTestWALPath(t)
		recs := [][]byte{
			rawRecordBytes(t, 1, simpleBatch(1)),
			rawRecordBytes(t, 1, simpleBatch(1)),
		}
		data := writeRawFile(t, path, recs...)
		w, err := Open(path)
		if !errors.Is(err, ErrSequenceDuplicate) {
			if w != nil {
				_ = w.Close()
			}
			t.Fatalf("Open error = %v, want %v", err, ErrSequenceDuplicate)
		}
		after, _ := os.ReadFile(path)
		if !bytes.Equal(after, data) {
			t.Fatal("corrupted file was modified on duplicate sequence")
		}
	})
}

func oversizedRecordHeader(seq uint64) []byte {
	header := make([]byte, HeaderSize)
	copy(header[0:4], Magic)
	header[4] = FormatVersion
	header[5] = RecordTypeEventBatch
	binary.BigEndian.PutUint64(header[8:16], seq)
	binary.BigEndian.PutUint64(header[16:24], 1700000000000)
	binary.BigEndian.PutUint32(header[24:28], MaxPayloadLength+1)
	return header
}

func TestReadFromFiltersByWALSequence(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	for seq := uint64(1); seq <= 3; seq++ {
		appendBatch(t, w, simpleBatch(seq))
	}

	for _, tc := range []struct {
		start uint64
		want  []uint64
	}{
		{0, []uint64{1, 2, 3}},
		{1, []uint64{1, 2, 3}},
		{2, []uint64{2, 3}},
		{3, []uint64{3}},
		{4, []uint64{}},
		{10, []uint64{}},
	} {
		batches, err := w.ReadFrom(tc.start)
		if err != nil {
			t.Fatalf("ReadFrom(%d): %v", tc.start, err)
		}
		got := make([]uint64, 0, len(batches))
		for _, batch := range batches {
			got = append(got, batch.WALSequence)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("ReadFrom(%d) sequences = %v want %v", tc.start, got, tc.want)
		}
	}
	closeWAL(t, w)
	if _, err := w.ReadFrom(1); !errors.Is(err, ErrClosed) {
		t.Fatalf("ReadFrom after Close error = %v, want %v", err, ErrClosed)
	}
}

func corruptWALRecordBytes(t *testing.T, path string, recordIndex int, headerByte int) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	offset := 0
	for i := 0; i < recordIndex; i++ {
		if offset+HeaderSize > len(raw) {
			t.Fatalf("truncated record %d", i)
		}
		payloadLen := int(binary.BigEndian.Uint32(raw[offset+24 : offset+28]))
		offset += HeaderSize + payloadLen
	}
	if offset+HeaderSize > len(raw) {
		t.Fatalf("truncated target record")
	}
	target := offset + headerByte
	if headerByte < 0 {
		payloadLen := int(binary.BigEndian.Uint32(raw[offset+24 : offset+28]))
		if payloadLen == 0 {
			t.Fatal("empty payload")
		}
		target = offset + HeaderSize + payloadLen - 1
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0600)
	if err != nil {
		t.Fatalf("open WAL for corruption: %v", err)
	}
	if _, err := f.WriteAt([]byte{raw[target] ^ 0xff}, int64(target)); err != nil {
		_ = f.Close()
		t.Fatalf("corrupt WAL byte: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close corruption handle: %v", err)
	}
}

func TestReadFromValidatesWholeWALBeforeStartSequence(t *testing.T) {
	cases := []struct {
		name       string
		headerByte int
		want       error
	}{
		{"middle_crc_corruption", -1, ErrCRCMismatch},
		{"middle_magic_corruption", 0, ErrInvalidMagic},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := newTestWALPath(t)
			w := openWAL(t, path)
			for seq := uint64(1); seq <= 3; seq++ {
				appendBatch(t, w, simpleBatch(seq))
			}
			// Corrupt the middle record (WALSequence=2). ReadFrom(3) must still
			// validate the complete WAL instead of skipping earlier records.
			corruptWALRecordBytes(t, path, 1, tc.headerByte)
			if batches, err := w.ReadFrom(3); !errors.Is(err, tc.want) {
				t.Fatalf("ReadFrom(3) batches=%d err=%v, want %v", len(batches), err, tc.want)
			}
			if _, err := w.ReadAll(); !errors.Is(err, tc.want) {
				t.Fatalf("ReadAll err=%v, want %v", err, tc.want)
			}
			closeWAL(t, w)
		})
	}
}

func TestOpenRejectsCorruptedRecords(t *testing.T) {
	valid1 := rawRecordBytes(t, 1, simpleBatch(1))
	valid2 := rawRecordBytes(t, 2, simpleBatch(2))
	valid3 := rawRecordBytes(t, 3, simpleBatch(3))

	t.Run("magic", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := append([]byte(nil), valid1...)
		bad[0] = 'X'
		data := writeRawFile(t, path, bad, valid2)
		assertOpenRejectsUnchanged(t, path, data, ErrInvalidMagic)
	})
	t.Run("version", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := append([]byte(nil), valid1...)
		bad[4] = FormatVersion + 1
		data := writeRawFile(t, path, bad, valid2)
		assertOpenRejectsUnchanged(t, path, data, ErrUnsupportedVersion)
	})
	t.Run("record_type", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := append([]byte(nil), valid1...)
		bad[5] = 9
		data := writeRawFile(t, path, bad, valid2)
		assertOpenRejectsUnchanged(t, path, data, ErrInvalidRecordType)
	})
	t.Run("crc32", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := append([]byte(nil), valid2...)
		bad[len(bad)-1] ^= 0xff
		data := writeRawFile(t, path, valid1, bad, valid3)
		assertOpenRejectsUnchanged(t, path, data, ErrCRCMismatch)
	})
	t.Run("invalid_payload", func(t *testing.T) {
		path := newTestWALPath(t)
		badPayload := []byte(`{"events":[{"type":"OrderAccepted","data":{"EventSeq":"bad"}}]}`)
		badRec, err := buildRecord(2, 1700000000000, badPayload)
		if err != nil {
			t.Fatalf("buildRecord: %v", err)
		}
		data := writeRawFile(t, path, valid1, badRec, valid3)
		assertOpenRejectsUnchanged(t, path, data, ErrInvalidPayload)
	})
	t.Run("header_payload_sequence_mismatch", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := rawRecordBytes(t, 2, simpleBatch(3))
		data := writeRawFile(t, path, valid1, bad)
		assertOpenRejectsUnchanged(t, path, data, ErrSequenceMismatch)
	})
	t.Run("payload_too_large", func(t *testing.T) {
		path := newTestWALPath(t)
		data := writeRawFile(t, path, valid1, oversizedRecordHeader(2))
		assertOpenRejectsUnchanged(t, path, data, ErrPayloadTooLarge)
	})
}

func assertOpenRejectsUnchanged(t *testing.T, path string, before []byte, want error) {
	t.Helper()
	w, err := Open(path)
	if err == nil {
		_ = w.Close()
		t.Fatalf("Open succeeded on corrupted file, want error %v", want)
	}
	if !errors.Is(err, want) {
		t.Fatalf("Open error = %v, want %v", err, want)
	}
	after, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("ReadFile after failed Open: %v", readErr)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("corrupted file modified by failed Open: len %d -> %d", len(before), len(after))
	}
}

func TestMiddleRecordCorruptionRejectedAndNotTruncated(t *testing.T) {
	path := newTestWALPath(t)
	rec1 := rawRecordBytes(t, 1, simpleBatch(1))
	rec2 := rawRecordBytes(t, 2, simpleBatch(2))
	rec3 := rawRecordBytes(t, 3, simpleBatch(3))

	corrupted := append([]byte(nil), rec2...)
	corrupted[len(corrupted)-5] ^= 0xff
	data := writeRawFile(t, path, rec1, corrupted, rec3)

	w, err := Open(path)
	if err == nil {
		_ = w.Close()
		t.Fatal("Open succeeded on middle record corruption")
	}
	if !errors.Is(err, ErrCRCMismatch) {
		t.Fatalf("Open error = %v, want %v", err, ErrCRCMismatch)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(after, data) {
		t.Fatalf("middle corruption was modified/truncated: %d -> %d bytes", len(data), len(after))
	}
	if len(after) <= len(rec1)+HeaderSize {
		t.Fatal("middle corruption appears to have been truncated as tail")
	}
}

func TestAppendRejectsOversizedPayload(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()

	big := simpleBatch(1)
	big.RequestID = string(bytes.Repeat([]byte("x"), MaxPayloadLength+1))
	if err := w.Append(big); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("oversized Append error = %v, want %v", err, ErrPayloadTooLarge)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Size() != 0 || w.LastWALSequence() != 0 {
		t.Fatalf("oversized append wrote data: size=%d seq=%d", info.Size(), w.LastWALSequence())
	}
	appendBatch(t, w, simpleBatch(1))
}

func TestOpenRecoversPartialTailHeaderAndPayload(t *testing.T) {
	setup := func(t *testing.T) (string, int64, []domain.EventBatch) {
		t.Helper()
		path := newTestWALPath(t)
		w := openWAL(t, path)
		b1, b2 := simpleBatch(1), simpleBatch(2)
		appendBatch(t, w, b1)
		appendBatch(t, w, b2)
		closeWAL(t, w)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat: %v", err)
		}
		return path, info.Size(), []domain.EventBatch{b1, b2}
	}

	t.Run("partial_header", func(t *testing.T) {
		path, validSize, want := setup(t)
		next := rawRecordBytes(t, 3, simpleBatch(3))
		partial := next[:HeaderSize/2]
		appendRawBytes(t, path, partial)

		w := openWAL(t, path)
		if w.LastWALSequence() != 2 || w.RecordCount() != 2 {
			t.Fatalf("recovered state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
		}
		if w.TailTruncatedBytes() != int64(len(partial)) {
			t.Fatalf("truncated bytes = %d want %d", w.TailTruncatedBytes(), len(partial))
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat after recovery: %v", err)
		}
		if info.Size() != validSize {
			t.Fatalf("file size after recovery = %d want %d", info.Size(), validSize)
		}
		batches, err := w.ReadAll()
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		if !reflect.DeepEqual(batches, want) {
			t.Fatalf("recovered batches mismatch")
		}
		appendBatch(t, w, simpleBatch(3))
		closeWAL(t, w)

		w = openWAL(t, path)
		defer w.Close()
		batches, err = w.ReadAll()
		if err != nil {
			t.Fatalf("ReadAll after continue: %v", err)
		}
		if len(batches) != 3 || batches[2].WALSequence != 3 {
			t.Fatalf("sequence not continued: %+v", batches)
		}
		assertDiskFile(t, path, []domain.EventBatch{want[0], want[1], simpleBatch(3)})
	})

	t.Run("partial_payload", func(t *testing.T) {
		path, validSize, want := setup(t)
		next := rawRecordBytes(t, 3, simpleBatch(3))
		payloadLen := len(next) - HeaderSize
		partial := next[:HeaderSize+payloadLen/2]
		appendRawBytes(t, path, partial)

		w := openWAL(t, path)
		if w.LastWALSequence() != 2 || w.RecordCount() != 2 {
			t.Fatalf("recovered state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
		}
		if w.TailTruncatedBytes() != int64(len(partial)) {
			t.Fatalf("truncated bytes = %d want %d", w.TailTruncatedBytes(), len(partial))
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat after recovery: %v", err)
		}
		if info.Size() != validSize {
			t.Fatalf("file size after recovery = %d want %d", info.Size(), validSize)
		}
		batches, err := w.ReadAll()
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		if !reflect.DeepEqual(batches, want) {
			t.Fatalf("recovered batches mismatch")
		}
		appendBatch(t, w, simpleBatch(3))
		closeWAL(t, w)

		w = openWAL(t, path)
		defer w.Close()
		batches, err = w.ReadAll()
		if err != nil {
			t.Fatalf("ReadAll after continue: %v", err)
		}
		if len(batches) != 3 || batches[2].WALSequence != 3 {
			t.Fatalf("sequence not continued: %+v", batches)
		}
		assertDiskFile(t, path, []domain.EventBatch{want[0], want[1], simpleBatch(3)})
	})

	t.Run("only_partial_header_truncated_to_empty", func(t *testing.T) {
		path := newTestWALPath(t)
		next := rawRecordBytes(t, 1, simpleBatch(1))
		partial := next[:5]
		if err := os.WriteFile(path, partial, 0600); err != nil {
			t.Fatalf("write partial: %v", err)
		}
		w := openWAL(t, path)
		defer w.Close()
		if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
			t.Fatalf("state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
		}
		if w.TailTruncatedBytes() != int64(len(partial)) {
			t.Fatalf("truncated = %d want %d", w.TailTruncatedBytes(), len(partial))
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat: %v", err)
		}
		if info.Size() != 0 {
			t.Fatalf("file size = %d want 0", info.Size())
		}
		appendBatch(t, w, simpleBatch(1))
	})

	t.Run("invalid_partial_header_rejected", func(t *testing.T) {
		path := newTestWALPath(t)
		data := writeRawFile(t, path, []byte("ZZ"))
		assertOpenRejectsUnchanged(t, path, data, ErrInvalidMagic)
	})

	checkTail := func(t *testing.T, cut func([]byte) []byte) {
		t.Helper()
		path, validSize, want := setup(t)
		next := rawRecordBytes(t, 3, simpleBatch(3))
		partial := cut(next)
		appendRawBytes(t, path, partial)

		w := openWAL(t, path)
		if w.LastWALSequence() != 2 || w.RecordCount() != 2 {
			_ = w.Close()
			t.Fatalf("recovered state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
		}
		if w.TailTruncatedBytes() != int64(len(partial)) {
			_ = w.Close()
			t.Fatalf("truncated bytes = %d want %d", w.TailTruncatedBytes(), len(partial))
		}
		info, err := os.Stat(path)
		if err != nil {
			_ = w.Close()
			t.Fatalf("stat after recovery: %v", err)
		}
		if info.Size() != validSize {
			_ = w.Close()
			t.Fatalf("file size after recovery = %d want %d", info.Size(), validSize)
		}
		batches, err := w.ReadAll()
		if err != nil {
			_ = w.Close()
			t.Fatalf("ReadAll: %v", err)
		}
		if !reflect.DeepEqual(batches, want) {
			_ = w.Close()
			t.Fatalf("recovered batches mismatch")
		}
		appendBatch(t, w, simpleBatch(3))
		if w.LastWALSequence() != 3 {
			_ = w.Close()
			t.Fatalf("next sequence = %d want 3", w.LastWALSequence())
		}
		closeWAL(t, w)

		w = openWAL(t, path)
		batches, err = w.ReadAll()
		if err != nil {
			_ = w.Close()
			t.Fatalf("ReadAll after continue: %v", err)
		}
		if len(batches) != 3 || batches[2].WALSequence != 3 {
			_ = w.Close()
			t.Fatalf("sequence not continued: %+v", batches)
		}
		closeWAL(t, w)
		assertDiskFile(t, path, []domain.EventBatch{want[0], want[1], simpleBatch(3)})
	}

	t.Run("one_byte_tail", func(t *testing.T) {
		checkTail(t, func(rec []byte) []byte { return rec[:1] })
	})
	t.Run("31_byte_header_tail", func(t *testing.T) {
		checkTail(t, func(rec []byte) []byte { return rec[:HeaderSize-1] })
	})
	t.Run("payload_missing_last_byte", func(t *testing.T) {
		checkTail(t, func(rec []byte) []byte { return rec[:len(rec)-1] })
	})
}

func TestSingleInstanceLockMutualExclusion(t *testing.T) {
	path := newTestWALPath(t)
	w1 := openWAL(t, path)

	w2, err := Open(path)
	if err == nil {
		_ = w2.Close()
		t.Fatal("second Open succeeded while first instance held lock")
	}
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("second Open error = %v, want %v", err, ErrLocked)
	}
	closeWAL(t, w1)

	w3, err := Open(path)
	if err != nil {
		t.Fatalf("Open after Close: %v", err)
	}
	appendBatch(t, w3, simpleBatch(1))
	closeWAL(t, w3)
}

func TestWALLockHelperProcess(t *testing.T) {
	if os.Getenv("WAL_LOCK_HELPER") != "1" {
		return
	}
	w, err := Open(os.Getenv("WAL_LOCK_PATH"))
	if err != nil {
		_, _ = os.Stderr.WriteString("helper Open: " + err.Error())
		os.Exit(2)
	}
	if err := os.WriteFile(os.Getenv("WAL_LOCK_READY"), []byte("locked"), 0600); err != nil {
		_ = w.Close()
		_, _ = os.Stderr.WriteString("helper ready: " + err.Error())
		os.Exit(3)
	}
	var buf [1]byte
	_, _ = os.Stdin.Read(buf[:])
	if err := w.Close(); err != nil {
		_, _ = os.Stderr.WriteString("helper Close: " + err.Error())
		os.Exit(4)
	}
	os.Exit(0)
}

func TestLockAcrossProcesses(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wal.log")
	ready := filepath.Join(dir, "ready")

	cmd := exec.Command(os.Args[0], "-test.run=^TestWALLockHelperProcess$")
	cmd.Env = append(os.Environ(),
		"WAL_LOCK_HELPER=1",
		"WAL_LOCK_PATH="+path,
		"WAL_LOCK_READY="+ready,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper process: %v", err)
	}
	exited := false
	defer func() {
		if !exited {
			_ = stdin.Close()
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("helper process did not acquire lock; stderr=%s", stderr.String())
		}
		time.Sleep(10 * time.Millisecond)
	}

	w, err := Open(path)
	if err == nil {
		_ = w.Close()
		t.Fatal("Open succeeded while another process held WAL lock")
	}
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("Open error = %v want %v (stderr=%s)", err, ErrLocked, stderr.String())
	}

	if err := stdin.Close(); err != nil {
		t.Fatalf("close helper stdin: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("helper process failed: %v stderr=%s", err, stderr.String())
	}
	exited = true

	w, err = Open(path)
	if err != nil {
		t.Fatalf("Open after helper exit: %v", err)
	}
	appendBatch(t, w, simpleBatch(1))
	closeWAL(t, w)
}

func TestCloseThenReopenContinuesAppend(t *testing.T) {
	path := newTestWALPath(t)
	b1, b2 := simpleBatch(1), simpleBatch(2)

	w := openWAL(t, path)
	appendBatch(t, w, b1)
	closeWAL(t, w)
	closeWAL(t, w)

	w = openWAL(t, path)
	if w.LastWALSequence() != 1 {
		_ = w.Close()
		t.Fatalf("reopened LastWALSequence = %d want 1", w.LastWALSequence())
	}
	appendBatch(t, w, b2)
	closeWAL(t, w)

	w = openWAL(t, path)
	if w.LastWALSequence() != 2 || w.RecordCount() != 2 {
		_ = w.Close()
		t.Fatalf("state after continue append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	batches, err := w.ReadAll()
	if err != nil {
		_ = w.Close()
		t.Fatalf("ReadAll: %v", err)
	}
	if !reflect.DeepEqual(batches, []domain.EventBatch{b1, b2}) {
		_ = w.Close()
		t.Fatalf("records mismatch: %+v", batches)
	}
	closeWAL(t, w)
	assertDiskFile(t, path, []domain.EventBatch{b1, b2})
}

func TestAppendFailureMakesInstanceUnusable(t *testing.T) {
	t.Run("write_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openWAL(t, path)
		appendBatch(t, w, simpleBatch(1))
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat: %v", err)
		}
		sizeBefore := info.Size()

		w.writeFn = func([]byte) (int, error) {
			return 0, errors.New("injected write failure")
		}
		if err := w.Append(simpleBatch(2)); !errors.Is(err, ErrWriteFailed) {
			t.Fatalf("Append after injected write failure = %v, want %v", err, ErrWriteFailed)
		}
		if w.LastWALSequence() != 1 {
			t.Fatalf("sequence advanced on failed append: %d", w.LastWALSequence())
		}
		info, _ = os.Stat(path)
		if info.Size() != sizeBefore {
			t.Fatalf("file size changed on failed write: %d -> %d", sizeBefore, info.Size())
		}
		if err := w.Append(simpleBatch(2)); !errors.Is(err, ErrUnusable) {
			t.Fatalf("second Append error = %v, want %v", err, ErrUnusable)
		}
		info, _ = os.Stat(path)
		if info.Size() != sizeBefore {
			t.Fatalf("unusable instance wrote data: %d -> %d", sizeBefore, info.Size())
		}
		closeWAL(t, w)

		w = openWAL(t, path)
		defer w.Close()
		batches, err := w.ReadAll()
		if err != nil {
			t.Fatalf("ReadAll after reopen: %v", err)
		}
		if len(batches) != 1 || batches[0].WALSequence != 1 {
			t.Fatalf("unexpected recovered records: %+v", batches)
		}
	})

	t.Run("partial_write_failure_recovers_tail", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openWAL(t, path)
		appendBatch(t, w, simpleBatch(1))
		info, _ := os.Stat(path)
		sizeBefore := info.Size()

		origWrite := w.writeFn
		w.writeFn = func(p []byte) (int, error) {
			if len(p) < 2 {
				return 0, errors.New("injected partial write failure")
			}
			n, _ := origWrite(p[:len(p)/2])
			return n, errors.New("injected partial write failure")
		}
		if err := w.Append(simpleBatch(2)); !errors.Is(err, ErrWriteFailed) {
			t.Fatalf("Append partial write error = %v, want %v", err, ErrWriteFailed)
		}
		if err := w.Append(simpleBatch(2)); !errors.Is(err, ErrUnusable) {
			t.Fatalf("second Append error = %v, want %v", err, ErrUnusable)
		}
		info, _ = os.Stat(path)
		if info.Size() <= sizeBefore {
			t.Fatalf("partial write did not reach file")
		}
		closeWAL(t, w)

		w = openWAL(t, path)
		defer w.Close()
		if w.LastWALSequence() != 1 || w.TailTruncatedBytes() == 0 {
			t.Fatalf("tail recovery after partial write failed: seq=%d truncated=%d",
				w.LastWALSequence(), w.TailTruncatedBytes())
		}
		info, _ = os.Stat(path)
		if info.Size() != sizeBefore {
			t.Fatalf("file size after tail recovery = %d want %d", info.Size(), sizeBefore)
		}
		appendBatch(t, w, simpleBatch(2))
	})

	t.Run("fsync_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openWAL(t, path)
		appendBatch(t, w, simpleBatch(1))
		info, _ := os.Stat(path)
		sizeBefore := info.Size()

		w.syncFn = func() error { return errors.New("injected fsync failure") }
		if err := w.Append(simpleBatch(2)); !errors.Is(err, ErrSyncFailed) {
			t.Fatalf("Append fsync error = %v, want %v", err, ErrSyncFailed)
		}
		if w.LastWALSequence() != 1 {
			t.Fatalf("sequence advanced despite fsync failure: %d", w.LastWALSequence())
		}
		if err := w.Append(simpleBatch(3)); !errors.Is(err, ErrUnusable) {
			t.Fatalf("second Append error = %v, want %v", err, ErrUnusable)
		}
		info, _ = os.Stat(path)
		if info.Size() <= sizeBefore {
			t.Fatalf("expected record bytes written before fsync failure")
		}
		sizeAfterFailure := info.Size()
		if err := w.Append(simpleBatch(3)); !errors.Is(err, ErrUnusable) {
			t.Fatalf("third Append error = %v, want %v", err, ErrUnusable)
		}
		info, _ = os.Stat(path)
		if info.Size() != sizeAfterFailure {
			t.Fatalf("unusable instance modified file: %d -> %d", sizeAfterFailure, info.Size())
		}
		closeWAL(t, w)
	})
}

func TestCloseIsIdempotentAndReleasesResources(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	appendBatch(t, w, simpleBatch(1))
	if err := w.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if err := w.Append(simpleBatch(2)); !errors.Is(err, ErrClosed) {
		t.Fatalf("Append after Close = %v, want %v", err, ErrClosed)
	}
	if _, err := w.ReadAll(); !errors.Is(err, ErrClosed) {
		t.Fatalf("ReadAll after Close = %v, want %v", err, ErrClosed)
	}
	if err := w.Scan(func(domain.EventBatch) error { return nil }); !errors.Is(err, ErrClosed) {
		t.Fatalf("Scan after Close = %v, want %v", err, ErrClosed)
	}

	w = openWAL(t, path)
	defer w.Close()
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll after reopen: %v", err)
	}
	if len(batches) != 1 || batches[0].WALSequence != 1 {
		t.Fatalf("unexpected batches: %+v", batches)
	}
}

func TestMultipleRestartsMaintainContinuousSequence(t *testing.T) {
	path := newTestWALPath(t)
	const restarts = 5
	var want []domain.EventBatch
	for i := 1; i <= restarts; i++ {
		w := openWAL(t, path)
		if got, expected := w.LastWALSequence(), uint64(i-1); got != expected {
			t.Fatalf("restart %d: LastWALSequence = %d want %d", i, got, expected)
		}
		batch := simpleBatch(uint64(i))
		appendBatch(t, w, batch)
		want = append(want, batch)
		closeWAL(t, w)
	}
	w := openWAL(t, path)
	defer w.Close()
	if w.LastWALSequence() != restarts || w.RecordCount() != restarts {
		t.Fatalf("final state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !reflect.DeepEqual(batches, want) {
		t.Fatalf("records after restarts mismatch")
	}
	for i, batch := range batches {
		if batch.WALSequence != uint64(i+1) {
			t.Fatalf("record %d seq = %d want %d", i, batch.WALSequence, i+1)
		}
	}
	assertDiskFile(t, path, want)
}

func TestConcurrentAppendIsSerialized(t *testing.T) {
	path := newTestWALPath(t)
	w := openWAL(t, path)
	defer w.Close()

	const workers = 16
	batch := simpleBatch(1)
	var wg sync.WaitGroup
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			errs[idx] = w.Append(batch)
		}(i)
	}
	wg.Wait()

	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
			continue
		}
		if !errors.Is(err, ErrSequenceDuplicate) && !errors.Is(err, ErrSequenceOutOfOrder) {
			t.Fatalf("unexpected concurrent append error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful concurrent appends = %d want 1", successes)
	}
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("state after concurrent append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	batches, err := w.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(batches) != 1 {
		t.Fatalf("record count = %d want 1", len(batches))
	}
	assertDiskFile(t, path, []domain.EventBatch{batch})
}
