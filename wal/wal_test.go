package wal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestWALPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "wal.log")
}

// openStrictWALForTest opens or creates a strict WAL through the only
// production WAL entry point, OpenStrict. It replaces the retired legacy
// openWAL helper that called the removed wal.Open path.
func openStrictWALForTest(t *testing.T, path string) *WAL {
	t.Helper()
	w, err := OpenStrict(path)
	if err != nil {
		t.Fatalf("OpenStrict(%s): %v", path, err)
	}
	return w
}

// appendStrictBatch appends one strict batch at its own WALSequence through
// AppendExpected and asserts that the durable sequence matches the requested
// batch sequence.
func appendStrictBatch(t *testing.T, w *WAL, batch EventBatch) {
	t.Helper()
	seq, err := w.AppendExpected(batch.WALSequence, batch)
	if err != nil {
		t.Fatalf("AppendExpected(seq=%d): %v", batch.WALSequence, err)
	}
	if seq != batch.WALSequence {
		t.Fatalf("AppendExpected returned seq=%d want %d", seq, batch.WALSequence)
	}
}

func closeWAL(t *testing.T, w *WAL) {
	t.Helper()
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

// assertDiskFile walks the raw WAL file frame by frame, verifies each frame
// header/CRC and strict single-schema payload, and asserts that decoding the
// on-disk file yields the expected batches in order with no trailing bytes.
func assertDiskFile(t *testing.T, path string, want []EventBatch) []byte {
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
		gotBatch, err := decodeStrictEventBatch(payload)
		if err != nil {
			t.Fatalf("record %d decode strict payload: %v", i, err)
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

// legacyDomainPayloadBytes builds a deterministic Stage 3.5 legacy domain
// payload fixture in test code only. It never uses production legacy codecs;
// the frame builder adds the legacy CXWL v1 header and CRC so OpenStrict
// classification (ErrLegacyWALFormat) can be exercised after the old online
// codec was removed.
func legacyDomainPayloadBytes(seq uint64, full bool) []byte {
	if !full {
		return []byte(fmt.Sprintf(`{"walSequence":%d,"commandSequence":%d,"commandType":"PLACE_LIMIT","requestId":"req-legacy","events":[{"type":"OrderAccepted","data":{"EventSeq":%d,"Timestamp":1700000000000,"Market":"ETH","OrderID":%d,"ClientOrderID":"legacy-client","RequestID":"req-legacy","Side":"BID","OrderType":"LIMIT","Price":10000,"OriginalSize":100,"OrderVersion":1}}],"createdAt":1700000000123}`, seq, seq, seq, seq))
	}
	return []byte(fmt.Sprintf(`{"walSequence":%d,"commandSequence":%d,"commandType":"PLACE_MARKET","requestId":"req-legacy-full","idempotencyKey":"legacy-key","events":[{"type":"OrderAccepted","data":{"EventSeq":101,"Timestamp":1700000000001,"Market":"ETH","OrderID":9007199254740997,"ClientOrderID":"legacy-a","RequestID":"req-accept","Side":"BID","OrderType":"LIMIT","Price":9007199254740993,"OriginalSize":9007199254740995,"OrderVersion":1}},{"type":"OrderOpened","data":{"EventSeq":102,"Timestamp":1700000000002,"Market":"ETH","OrderID":9007199254740997,"ClientOrderID":"legacy-o","Side":"BID","Price":9007199254740994,"RemainingSize":9007199254740997,"OrderVersion":2,"PlacementSeq":9007199254741001}},{"type":"TradeExecuted","data":{"EventSeq":103,"Timestamp":1700000000003,"Market":"ETH","TradeID":9007199254741003,"TakerOrderID":9007199254740997,"MakerOrderID":9007199254740999,"Price":9007199254740996,"Quantity":9007199254740999,"TakerSide":"BID","MakerSide":"ASK","ExpectedTakerVersion":5,"ExpectedMakerVersion":6,"CommandSequence":77,"RequestID":"req-trade","TakerClientOrderID":"legacy-t","MakerClientOrderID":"legacy-m"}},{"type":"OrderPartiallyFilled","data":{"EventSeq":104,"Timestamp":1700000000004,"Market":"ETH","OrderID":9007199254740999,"ClientOrderID":"legacy-p","TradeID":9007199254741003,"FillSize":9007199254741000,"CumulativeFilledSize":9007199254741001,"RemainingSize":9007199254741002,"OrderVersion":7,"ExecutedPrice":9007199254741001}},{"type":"OrderFilled","data":{"EventSeq":105,"Timestamp":1700000000005,"Market":"ETH","OrderID":9007199254740997,"ClientOrderID":"legacy-f","TradeID":9007199254741003,"FillSize":9007199254741004,"CumulativeFilledSize":9007199254741005,"RemainingSize":0,"OrderVersion":8,"ExecutedPrice":9007199254741004}},{"type":"OrderCanceled","data":{"EventSeq":106,"Timestamp":1700000000006,"Market":"ETH","OrderID":9007199254741013,"ClientOrderID":"legacy-c","RequestID":"req-cancel","CanceledSize":9007199254741007,"CumulativeFilledSize":9007199254741008,"RemainingSize":0,"OrderVersion":9,"Reason":"user canceled"}},{"type":"OrderRejected","data":{"EventSeq":107,"Timestamp":1700000000007,"Market":"ETH","OrderID":9007199254741015,"ClientOrderID":"legacy-r","RequestID":"req-rejected","Side":"ASK","OrderType":"MARKET","Price":0,"OriginalSize":9007199254741009,"Reason":"INSUFFICIENT_LIQUIDITY","OrderVersion":1}}],"createdAt":1700000001234,"idempotencyResult":{"ClientID":"client-full","Key":"legacy-key","Scope":"PLACE_MARKET","RequestHash":"legacy-hash","ExecutionStatus":"SUCCEEDED","OrderID":9007199254741017,"OriginalResponseSummary":{"HTTPStatus":200,"Outcome":"MARKET_MATCHED","Message":"legacy"},"MatchesSummary":[{"MakerOrderID":9007199254740999,"Price":9007199254741000,"Size":9007199254741001}],"WALSequence":%d,"EventSequenceStart":101,"EventSequenceEnd":107,"CommandSequence":%d,"CreatedAt":1700000001234,"ExpiresAt":1800000000456,"RetentionPolicy":"permanent"}}`, seq, seq+100, seq, seq+100))
}

func legacyDomainRecordBytes(t *testing.T, frameSeq uint64, seq uint64, full bool) []byte {
	t.Helper()
	rec, err := buildRecord(frameSeq, 1700000000000, legacyDomainPayloadBytes(seq, full))
	if err != nil {
		t.Fatalf("buildRecord legacy fixture: %v", err)
	}
	return rec
}

// TestOpenStrictCreatesNewWAL verifies that OpenStrict initializes a fresh
// strict WAL with an empty sequence and never creates a legacy .lock file.
// It guards against reintroducing the legacy Open path or its lock artifact.
func TestOpenStrictCreatesNewWAL(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	defer closeWAL(t, w)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat created WAL: %v", err)
	}
	if info.Size() != 0 {
		t.Fatalf("new WAL size = %d want 0", info.Size())
	}
	if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
		t.Fatalf("unexpected initial state: seq=%d records=%d",
			w.LastWALSequence(), w.RecordCount())
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("new WAL has %d records", len(records))
	}
	if _, err := os.Stat(path + ".lock"); !os.IsNotExist(err) {
		t.Fatalf("strict WAL must not create .lock file: %v", err)
	}
	if _, err := w.AppendExpected(1, strictTestBatch(1, "key-1")); err != nil {
		t.Fatalf("AppendExpected after fresh open: %v", err)
	}
}

// TestOpenStrictEmptyExistingFileRecovery verifies that OpenStrict accepts a
// pre-existing zero-byte WAL as an empty strict WAL and that appending then
// reopening preserves the strict record. It guards empty-file recovery without
// the removed legacy Open truncation path.
func TestOpenStrictEmptyExistingFileRecovery(t *testing.T) {
	path := newTestWALPath(t)
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatalf("create empty file: %v", err)
	}
	w := openStrictWALForTest(t, path)
	if w.LastWALSequence() != 0 || w.RecordCount() != 0 {
		t.Fatalf("empty file state: seq=%d records=%d",
			w.LastWALSequence(), w.RecordCount())
	}
	appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
	closeWAL(t, w)

	w = openStrictWALForTest(t, path)
	defer closeWAL(t, w)
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 1 || records[0].WALSequence != 1 {
		t.Fatalf("unexpected recovered records: %+v", records)
	}
}

// TestAppendExpectedSingleAndMultipleAndReopen verifies sequential strict
// AppendExpected writes, frame header contents, reopen visibility, and raw
// on-disk strict payload identity across multiple records.
func TestAppendExpectedSingleAndMultipleAndReopen(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)

	b1 := strictTestBatch(1, "key-1")
	b2 := strictTestBatch(2, "key-2")
	b3 := strictTestBatch(3, "key-3")
	appendStrictBatch(t, w, b1)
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

	appendStrictBatch(t, w, b2)
	appendStrictBatch(t, w, b3)
	if w.LastWALSequence() != 3 || w.RecordCount() != 3 {
		t.Fatalf("after three appends: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	closeWAL(t, w)

	w = openStrictWALForTest(t, path)
	defer closeWAL(t, w)
	if w.LastWALSequence() != 3 || w.RecordCount() != 3 {
		t.Fatalf("reopen state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	want := []EventBatch{b1, b2, b3}
	if len(records) != len(want) {
		t.Fatalf("record count = %d want %d", len(records), len(want))
	}
	for i := range want {
		if !reflect.DeepEqual(records[i].Batch, want[i]) {
			t.Fatalf("record %d mismatch:\n got=%#v\nwant=%#v", i, records[i].Batch, want[i])
		}
	}
	assertDiskFile(t, path, want)
}

func strictLargePrecisionBatch(seq uint64) EventBatch {
	batch := strictTestBatch(seq, "key-large")
	orderID := uint64(9007199254740997)
	batch.Events[0].Data.Payload = &OrderAcceptedPayload{
		OrderID:       orderID,
		ClientOrderID: "client-large",
		RequestID:     "req-1",
		AccountID:     1,
		ReservationID: 9007199254740999,
		Side:          SideBid,
		OrderType:     OrderLimit,
		Price:         9007199254740993,
		OriginalSize:  9007199254740995,
		OrderVersion:  1,
	}
	batch.IdempotencyResult.OrderID = &orderID
	matches := []MatchSummary{{
		MakerOrderID: 9007199254741001,
		Price:        9007199254740993,
		Size:         9007199254740995,
	}}
	batch.IdempotencyResult.MatchesSummary = &matches
	return batch
}

// TestAppendExpectedPreservesLargePrecisionAndIdempotency verifies that the
// strict WAL path preserves fixed-point integers above 2^53 and the persisted
// idempotency result across append, on-disk encoding and strict reopen.
// It replaces the retired legacy domain codec round-trip test while retaining
// the exact-integer precision and idempotency retention constraints.
func TestAppendExpectedPreservesLargePrecisionAndIdempotency(t *testing.T) {
	path := newTestWALPath(t)
	want := strictLargePrecisionBatch(1)
	w := openStrictWALForTest(t, path)
	appendStrictBatch(t, w, want)
	closeWAL(t, w)

	w = openStrictWALForTest(t, path)
	defer closeWAL(t, w)
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("record count = %d want 1", len(records))
	}
	got := records[0].Batch
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("large precision batch round trip mismatch:\n got=%#v\nwant=%#v", got, want)
	}
	accepted, ok := got.Events[0].Data.Payload.(*OrderAcceptedPayload)
	if !ok {
		t.Fatalf("payload type = %T", got.Events[0].Data.Payload)
	}
	if accepted.Price != 9007199254740993 || accepted.OriginalSize != 9007199254740995 ||
		accepted.OrderID != 9007199254740997 || accepted.ReservationID != 9007199254740999 {
		t.Fatalf("fixed-point values changed: %+v", accepted)
	}
	if got.IdempotencyResult == nil {
		t.Fatal("IdempotencyResult lost")
	}
	if got.IdempotencyResult.OrderID == nil || *got.IdempotencyResult.OrderID != 9007199254740997 {
		t.Fatalf("IdempotencyResult OrderID lost: %+v", got.IdempotencyResult.OrderID)
	}
	if got.IdempotencyResult.MatchesSummary == nil || len(*got.IdempotencyResult.MatchesSummary) != 1 {
		t.Fatalf("MatchesSummary lost: %+v", got.IdempotencyResult.MatchesSummary)
	}
	if got.IdempotencyResult.ExpiresAt != nil {
		t.Fatalf("ExpiresAt must stay nil: %v", got.IdempotencyResult.ExpiresAt)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Contains(raw, []byte("9007199254740993")) ||
		!bytes.Contains(raw, []byte("9007199254740995")) {
		t.Fatalf("on-disk payload lost exact integers: %s", raw[HeaderSize:])
	}
}

// TestAppendExpectedRejectsDuplicateAndGapSequences verifies AppendExpected
// rejects duplicate, gap and out-of-order expected sequences without modifying
// the file or sequence state, and that subsequent valid appends continue.
func TestAppendExpectedRejectsDuplicateAndGapSequences(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	defer closeWAL(t, w)

	appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	sizeAfterOne := info.Size()

	if _, err := w.AppendExpected(1, strictTestBatch(1, "key-1")); !errors.Is(err, ErrSequenceDuplicate) {
		t.Fatalf("duplicate sequence error = %v, want %v", err, ErrSequenceDuplicate)
	}
	if _, err := w.AppendExpected(3, strictTestBatch(3, "key-3")); !errors.Is(err, ErrSequenceGap) {
		t.Fatalf("gap sequence error = %v, want %v", err, ErrSequenceGap)
	}
	if _, err := w.AppendExpected(0, strictTestBatch(0, "key-0")); !errors.Is(err, ErrSequenceOutOfOrder) {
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

	appendStrictBatch(t, w, strictTestBatch(2, "key-2"))
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 2 || records[0].WALSequence != 1 || records[1].WALSequence != 2 {
		t.Fatalf("unexpected records after recovery from rejected appends: %+v", records)
	}
}

// TestOpenStrictRejectsSequenceGapAndDuplicate verifies that the strict scan
// rejects WAL sequence gaps and duplicates as ErrCorruptWAL wrapping the
// specific sequence error, without modifying the file. It replaces the legacy
// Open gap/duplicate test with strict classification semantics.
func TestOpenStrictRejectsSequenceGapAndDuplicate(t *testing.T) {
	t.Run("gap", func(t *testing.T) {
		path := newTestWALPath(t)
		recs := [][]byte{
			strictRecordForTest(t, 1, strictTestBatch(1, "key-1")),
			strictRecordForTest(t, 3, strictTestBatch(3, "key-3")),
		}
		data := writeRawFile(t, path, recs...)
		w, err := OpenStrict(path)
		if w != nil {
			_ = w.Close()
			t.Fatal("OpenStrict returned WAL on sequence gap")
		}
		if !errors.Is(err, ErrCorruptWAL) || !errors.Is(err, ErrSequenceGap) {
			t.Fatalf("OpenStrict error = %v, want ErrCorruptWAL wrapping ErrSequenceGap", err)
		}
		assertDirUnchanged(t, filepath.Dir(path), map[string][]byte{"wal.log": data})
	})
	t.Run("duplicate", func(t *testing.T) {
		path := newTestWALPath(t)
		recs := [][]byte{
			strictRecordForTest(t, 1, strictTestBatch(1, "key-1")),
			strictRecordForTest(t, 1, strictTestBatch(1, "key-1")),
		}
		data := writeRawFile(t, path, recs...)
		w, err := OpenStrict(path)
		if w != nil {
			_ = w.Close()
			t.Fatal("OpenStrict returned WAL on duplicate sequence")
		}
		if !errors.Is(err, ErrCorruptWAL) || !errors.Is(err, ErrSequenceDuplicate) {
			t.Fatalf("OpenStrict error = %v, want ErrCorruptWAL wrapping ErrSequenceDuplicate", err)
		}
		assertDirUnchanged(t, filepath.Dir(path), map[string][]byte{"wal.log": data})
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

// TestReadAllRecordsReturnsRecordsInOrderAndRejectsClosed verifies that the
// strict read API returns all records in file order and that all strict
// operations return ErrClosed after Close. It replaces the retired legacy
// ReadFrom filtering test; sequence filtering is an Engine responsibility now.
func TestReadAllRecordsReturnsRecordsInOrderAndRejectsClosed(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	for seq := uint64(1); seq <= 3; seq++ {
		appendStrictBatch(t, w, strictTestBatch(seq, fmt.Sprintf("key-%d", seq)))
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	got := make([]uint64, 0, len(records))
	for _, record := range records {
		got = append(got, record.WALSequence)
	}
	if !reflect.DeepEqual(got, []uint64{1, 2, 3}) {
		t.Fatalf("ReadAllRecords sequences = %v want [1 2 3]", got)
	}
	closeWAL(t, w)
	if _, err := w.ReadAllRecords(); !errors.Is(err, ErrClosed) {
		t.Fatalf("ReadAllRecords after Close error = %v, want %v", err, ErrClosed)
	}
	if _, err := w.NextSequence(); !errors.Is(err, ErrClosed) {
		t.Fatalf("NextSequence after Close error = %v, want %v", err, ErrClosed)
	}
	if _, err := w.AppendExpected(4, strictTestBatch(4, "key-4")); !errors.Is(err, ErrClosed) {
		t.Fatalf("AppendExpected after Close error = %v, want %v", err, ErrClosed)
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

// TestReadAllRecordsValidatesWholeWAL verifies that ReadAllRecords validates
// every preceding record before returning any records and reports CRC or
// header corruption in the middle of the WAL instead of skipping it.
func TestReadAllRecordsValidatesWholeWAL(t *testing.T) {
	cases := []struct {
		name       string
		headerByte int
		readWant   error
		openWants  []error
	}{
		{"middle_crc_corruption", -1, ErrCRCMismatch, []error{ErrCorruptWAL, ErrCRCMismatch}},
		{"middle_magic_corruption", 0, ErrInvalidMagic, []error{ErrUnsupportedWALFormat, ErrInvalidMagic}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := newTestWALPath(t)
			w := openStrictWALForTest(t, path)
			for seq := uint64(1); seq <= 3; seq++ {
				appendStrictBatch(t, w, strictTestBatch(seq, fmt.Sprintf("key-%d", seq)))
			}
			// Corrupt the middle record (WALSequence=2). Reading all records
			// must still validate the complete WAL instead of skipping earlier
			// records.
			corruptWALRecordBytes(t, path, 1, tc.headerByte)
			if records, err := w.ReadAllRecords(); !errors.Is(err, tc.readWant) {
				t.Fatalf("ReadAllRecords records=%d err=%v, want %v", len(records), err, tc.readWant)
			}
			closeWAL(t, w)
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			for _, want := range tc.openWants {
				if _, err := OpenStrict(path); !errors.Is(err, want) {
					t.Fatalf("OpenStrict error = %v, want %v", err, want)
				}
			}
			afterOpen, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile after OpenStrict: %v", err)
			}
			if !bytes.Equal(after, afterOpen) {
				t.Fatal("corrupted WAL modified by failed OpenStrict")
			}
		})
	}
}

func assertOpenStrictRejectsUnchanged(t *testing.T, path string, before []byte, wants ...error) {
	t.Helper()
	w, err := OpenStrict(path)
	if err == nil {
		_ = w.Close()
		t.Fatalf("OpenStrict succeeded on corrupted file, want error %v", wants)
	}
	for _, want := range wants {
		if !errors.Is(err, want) {
			t.Fatalf("OpenStrict error = %v, want %v", err, want)
		}
	}
	after, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("ReadFile after failed OpenStrict: %v", readErr)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("corrupted file modified by failed OpenStrict: len %d -> %d", len(before), len(after))
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Fatalf("unexpected directory entries after failed OpenStrict: %v", entries)
	}
}

// TestOpenStrictRejectsCorruptedRecords verifies strict classification and
// byte preservation for header, CRC, payload, sequence mismatch, oversized
// payload and legacy domain payload corruption. It replaces the legacy Open
// corruption test with OpenStrict semantics.
func TestOpenStrictRejectsCorruptedRecords(t *testing.T) {
	valid1 := strictRecordForTest(t, 1, strictTestBatch(1, "key-1"))
	valid2 := strictRecordForTest(t, 2, strictTestBatch(2, "key-2"))
	valid3 := strictRecordForTest(t, 3, strictTestBatch(3, "key-3"))

	t.Run("magic", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := append([]byte(nil), valid1...)
		bad[0] = 'X'
		data := writeRawFile(t, path, bad, valid2)
		assertOpenStrictRejectsUnchanged(t, path, data, ErrUnsupportedWALFormat, ErrInvalidMagic)
	})
	t.Run("version", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := append([]byte(nil), valid1...)
		bad[4] = FormatVersion + 1
		data := writeRawFile(t, path, bad, valid2)
		assertOpenStrictRejectsUnchanged(t, path, data, ErrUnsupportedWALFormat, ErrUnsupportedVersion)
	})
	t.Run("record_type", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := append([]byte(nil), valid1...)
		bad[5] = 9
		data := writeRawFile(t, path, bad, valid2)
		assertOpenStrictRejectsUnchanged(t, path, data, ErrUnsupportedWALFormat, ErrInvalidRecordType)
	})
	t.Run("crc32", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := append([]byte(nil), valid2...)
		bad[len(bad)-1] ^= 0xff
		data := writeRawFile(t, path, valid1, bad, valid3)
		assertOpenStrictRejectsUnchanged(t, path, data, ErrCorruptWAL, ErrCRCMismatch)
	})
	t.Run("invalid_payload", func(t *testing.T) {
		path := newTestWALPath(t)
		badPayload := []byte(`{"walSequence":1}`)
		badRec, err := buildRecord(2, 1700000000000, badPayload)
		if err != nil {
			t.Fatalf("buildRecord: %v", err)
		}
		data := writeRawFile(t, path, valid1, badRec, valid3)
		assertOpenStrictRejectsUnchanged(t, path, data, ErrCorruptWAL, ErrInvalidPayload)
	})
	t.Run("legacy_domain_payload", func(t *testing.T) {
		path := newTestWALPath(t)
		badRec := legacyDomainRecordBytes(t, 2, 2, false)
		data := writeRawFile(t, path, valid1, badRec, valid3)
		assertOpenStrictRejectsUnchanged(t, path, data, ErrLegacyWALFormat)
	})
	t.Run("header_payload_sequence_mismatch", func(t *testing.T) {
		path := newTestWALPath(t)
		bad := strictRecordForTest(t, 2, strictTestBatch(3, "key-3"))
		data := writeRawFile(t, path, valid1, bad)
		assertOpenStrictRejectsUnchanged(t, path, data, ErrCorruptWAL, ErrSequenceMismatch)
	})
	t.Run("payload_too_large", func(t *testing.T) {
		path := newTestWALPath(t)
		data := writeRawFile(t, path, valid1, oversizedRecordHeader(2))
		assertOpenStrictRejectsUnchanged(t, path, data, ErrCorruptWAL, ErrPayloadTooLarge)
	})
}

// TestMiddleRecordCorruptionRejectedAndNotTruncated verifies that corruption
// in a middle record is rejected as corruption and never truncated as if it
// were a torn tail, preserving the full original byte sequence.
func TestMiddleRecordCorruptionRejectedAndNotTruncated(t *testing.T) {
	path := newTestWALPath(t)
	rec1 := strictRecordForTest(t, 1, strictTestBatch(1, "key-1"))
	rec2 := strictRecordForTest(t, 2, strictTestBatch(2, "key-2"))
	rec3 := strictRecordForTest(t, 3, strictTestBatch(3, "key-3"))

	corrupted := append([]byte(nil), rec2...)
	corrupted[len(corrupted)-5] ^= 0xff
	data := writeRawFile(t, path, rec1, corrupted, rec3)

	w, err := OpenStrict(path)
	if err == nil {
		_ = w.Close()
		t.Fatal("OpenStrict succeeded on middle record corruption")
	}
	if !errors.Is(err, ErrCorruptWAL) || !errors.Is(err, ErrCRCMismatch) {
		t.Fatalf("OpenStrict error = %v, want ErrCorruptWAL wrapping %v", err, ErrCRCMismatch)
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

// TestAppendExpectedRejectsOversizedPayload verifies that an oversized strict
// payload is rejected before any bytes are written, leaves the WAL usable, and
// does not advance the sequence.
func TestAppendExpectedRejectsOversizedPayload(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	defer closeWAL(t, w)

	big := strictTestBatch(1, "key-1")
	big.IdempotencyResult.OriginalResponseSummary.Message = strings.Repeat("x", MaxPayloadLength+1)
	if _, err := w.AppendExpected(1, big); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("oversized AppendExpected error = %v, want %v", err, ErrPayloadTooLarge)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Size() != 0 || w.LastWALSequence() != 0 {
		t.Fatalf("oversized append wrote data: size=%d seq=%d", info.Size(), w.LastWALSequence())
	}
	appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
}

// TestOpenStrictRejectsTruncatedTailWithoutModification verifies that partial
// headers, partial payloads and invalid partial headers at EOF are rejected
// with ErrCorruptWAL/ErrTruncatedRecord and that the file is left byte-for-byte
// unchanged with no truncation. It replaces the legacy Open auto-truncation
// behavior with the Stage 3.6 strict fail-closed policy.
func TestOpenStrictRejectsTruncatedTailWithoutModification(t *testing.T) {
	validDir := t.TempDir()
	validPath := filepath.Join(validDir, "wal.log")
	w := openStrictWALForTest(t, validPath)
	appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
	appendStrictBatch(t, w, strictTestBatch(2, "key-2"))
	closeWAL(t, w)
	validPrefix, err := os.ReadFile(validPath)
	if err != nil {
		t.Fatalf("ReadFile valid prefix: %v", err)
	}
	next := strictRecordForTest(t, 3, strictTestBatch(3, "key-3"))
	payloadLen := len(next) - HeaderSize

	cases := []struct {
		name string
		data []byte
		want []error
	}{
		{"partial_header", append(append([]byte(nil), validPrefix...), next[:HeaderSize/2]...), []error{ErrCorruptWAL, ErrTruncatedRecord}},
		{"partial_payload", append(append([]byte(nil), validPrefix...), next[:HeaderSize+payloadLen/2]...), []error{ErrCorruptWAL, ErrTruncatedRecord}},
		{"one_byte_tail", append(append([]byte(nil), validPrefix...), next[:1]...), []error{ErrCorruptWAL, ErrTruncatedRecord}},
		{"31_byte_header_tail", append(append([]byte(nil), validPrefix...), next[:HeaderSize-1]...), []error{ErrCorruptWAL, ErrTruncatedRecord}},
		{"payload_missing_last_byte", append(append([]byte(nil), validPrefix...), next[:len(next)-1]...), []error{ErrCorruptWAL, ErrTruncatedRecord}},
		{"only_partial_header", append([]byte(nil), next[:5]...), []error{ErrCorruptWAL, ErrTruncatedRecord}},
		{"invalid_partial_header", []byte("ZZ"), []error{ErrCorruptWAL, ErrTruncatedRecord, ErrInvalidMagic}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := newTestWALPath(t)
			data := writeRawFile(t, path, tc.data)
			assertOpenStrictRejectsUnchanged(t, path, data, tc.want...)
		})
	}
}

// TestOpenStrictSingleInstanceLockMutualExclusion verifies that only one
// OpenStrict instance can hold the WAL data fd lock at a time, that the lock
// is released by Close, and that no legacy .lock file is created.
func TestOpenStrictSingleInstanceLockMutualExclusion(t *testing.T) {
	path := newTestWALPath(t)
	w1 := openStrictWALForTest(t, path)

	w2, err := OpenStrict(path)
	if err == nil {
		_ = w2.Close()
		t.Fatal("second OpenStrict succeeded while first instance held lock")
	}
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("second OpenStrict error = %v, want %v", err, ErrLocked)
	}
	closeWAL(t, w1)

	w3, err := OpenStrict(path)
	if err != nil {
		t.Fatalf("OpenStrict after Close: %v", err)
	}
	appendStrictBatch(t, w3, strictTestBatch(1, "key-1"))
	closeWAL(t, w3)
	if _, err := os.Stat(path + ".lock"); !os.IsNotExist(err) {
		t.Fatalf("strict WAL created legacy .lock file: %v", err)
	}
}

// TestWALLockHelperProcess is a test-only subprocess helper for
// TestLockAcrossProcesses. When WAL_LOCK_HELPER=1 it opens the strict WAL,
// signals readiness, holds the data fd lock until stdin closes, then closes the
// WAL and exits with a non-zero code on setup/cleanup failure.
func TestWALLockHelperProcess(t *testing.T) {
	if os.Getenv("WAL_LOCK_HELPER") != "1" {
		return
	}
	w, err := OpenStrict(os.Getenv("WAL_LOCK_PATH"))
	if err != nil {
		_, _ = os.Stderr.WriteString("helper OpenStrict: " + err.Error())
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

// TestLockAcrossProcesses verifies that the exclusive data fd lock acquired by
// OpenStrict is honored across OS processes: a second process/attempt gets
// ErrLocked until the holder exits, then a new OpenStrict succeeds and can
// append. The ready marker is kept outside the WAL data directory so the
// strict data directory whitelist remains valid.
func TestLockAcrossProcesses(t *testing.T) {
	dir := t.TempDir()
	dataDir := filepath.Join(dir, "data")
	path := filepath.Join(dataDir, "wal.log")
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

	w, err := OpenStrict(path)
	if err == nil {
		_ = w.Close()
		t.Fatal("OpenStrict succeeded while another process held WAL lock")
	}
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("OpenStrict error = %v want %v (stderr=%s)", err, ErrLocked, stderr.String())
	}

	if err := stdin.Close(); err != nil {
		t.Fatalf("close helper stdin: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("helper process failed: %v stderr=%s", err, stderr.String())
	}
	exited = true

	w, err = OpenStrict(path)
	if err != nil {
		t.Fatalf("OpenStrict after helper exit: %v", err)
	}
	appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
	closeWAL(t, w)
}

// TestCloseThenReopenContinuesAppend verifies Close is idempotent, reopening
// continues strict sequence numbering, and the on-disk frames match the
// appended batches.
func TestCloseThenReopenContinuesAppend(t *testing.T) {
	path := newTestWALPath(t)
	b1, b2 := strictTestBatch(1, "key-1"), strictTestBatch(2, "key-2")

	w := openStrictWALForTest(t, path)
	appendStrictBatch(t, w, b1)
	closeWAL(t, w)
	closeWAL(t, w)

	w = openStrictWALForTest(t, path)
	if w.LastWALSequence() != 1 {
		_ = w.Close()
		t.Fatalf("reopened LastWALSequence = %d want 1", w.LastWALSequence())
	}
	appendStrictBatch(t, w, b2)
	closeWAL(t, w)

	w = openStrictWALForTest(t, path)
	if w.LastWALSequence() != 2 || w.RecordCount() != 2 {
		_ = w.Close()
		t.Fatalf("state after continue append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		_ = w.Close()
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 2 || !reflect.DeepEqual(records[0].Batch, b1) || !reflect.DeepEqual(records[1].Batch, b2) {
		_ = w.Close()
		t.Fatalf("records mismatch: %+v", records)
	}
	closeWAL(t, w)
	assertDiskFile(t, path, []EventBatch{b1, b2})
}

// TestAppendExpectedFailureMakesInstanceUnusable verifies injected write,
// partial-write and fsync failures fail only the current append, mark the
// instance unusable, never advance the durable sequence, and that a partial
// tail is rejected by strict reopen without truncation. Faults are injected at
// the package-internal writeFn/syncFn fields (not real disk faults).
func TestAppendExpectedFailureMakesInstanceUnusable(t *testing.T) {
	t.Run("write_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openStrictWALForTest(t, path)
		appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat: %v", err)
		}
		sizeBefore := info.Size()

		w.writeFn = func([]byte) (int, error) {
			return 0, errors.New("injected write failure")
		}
		if _, err := w.AppendExpected(2, strictTestBatch(2, "key-2")); !errors.Is(err, ErrWriteFailed) {
			t.Fatalf("AppendExpected after injected write failure = %v, want %v", err, ErrWriteFailed)
		}
		if w.LastWALSequence() != 1 {
			t.Fatalf("sequence advanced on failed append: %d", w.LastWALSequence())
		}
		info, _ = os.Stat(path)
		if info.Size() != sizeBefore {
			t.Fatalf("file size changed on failed write: %d -> %d", sizeBefore, info.Size())
		}
		if _, err := w.AppendExpected(2, strictTestBatch(2, "key-2")); !errors.Is(err, ErrUnusable) {
			t.Fatalf("second AppendExpected error = %v, want %v", err, ErrUnusable)
		}
		info, _ = os.Stat(path)
		if info.Size() != sizeBefore {
			t.Fatalf("unusable instance wrote data: %d -> %d", sizeBefore, info.Size())
		}
		closeWAL(t, w)

		w = openStrictWALForTest(t, path)
		defer closeWAL(t, w)
		records, err := w.ReadAllRecords()
		if err != nil {
			t.Fatalf("ReadAllRecords after reopen: %v", err)
		}
		if len(records) != 1 || records[0].WALSequence != 1 {
			t.Fatalf("unexpected recovered records: %+v", records)
		}
	})

	t.Run("partial_write_failure_fails_strict_reopen", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openStrictWALForTest(t, path)
		appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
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
		if _, err := w.AppendExpected(2, strictTestBatch(2, "key-2")); !errors.Is(err, ErrWriteFailed) {
			t.Fatalf("AppendExpected partial write error = %v, want %v", err, ErrWriteFailed)
		}
		if _, err := w.AppendExpected(2, strictTestBatch(2, "key-2")); !errors.Is(err, ErrUnusable) {
			t.Fatalf("second AppendExpected error = %v, want %v", err, ErrUnusable)
		}
		info, _ = os.Stat(path)
		if info.Size() <= sizeBefore {
			t.Fatalf("partial write did not reach file")
		}
		closeWAL(t, w)
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile after partial write: %v", err)
		}
		w, err = OpenStrict(path)
		if err == nil {
			_ = w.Close()
			t.Fatal("OpenStrict succeeded on partially written tail")
		}
		if !errors.Is(err, ErrCorruptWAL) || !errors.Is(err, ErrTruncatedRecord) {
			t.Fatalf("OpenStrict error = %v, want ErrCorruptWAL wrapping %v", err, ErrTruncatedRecord)
		}
		afterOpen, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile after failed reopen: %v", err)
		}
		if !bytes.Equal(after, afterOpen) {
			t.Fatal("partial tail file modified by failed OpenStrict")
		}
	})

	t.Run("fsync_failure", func(t *testing.T) {
		path := newTestWALPath(t)
		w := openStrictWALForTest(t, path)
		appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
		info, _ := os.Stat(path)
		sizeBefore := info.Size()

		w.syncFn = func() error { return errors.New("injected fsync failure") }
		if _, err := w.AppendExpected(2, strictTestBatch(2, "key-2")); !errors.Is(err, ErrSyncFailed) {
			t.Fatalf("AppendExpected fsync error = %v, want %v", err, ErrSyncFailed)
		}
		if w.LastWALSequence() != 1 {
			t.Fatalf("sequence advanced despite fsync failure: %d", w.LastWALSequence())
		}
		if _, err := w.AppendExpected(3, strictTestBatch(3, "key-3")); !errors.Is(err, ErrUnusable) {
			t.Fatalf("second AppendExpected error = %v, want %v", err, ErrUnusable)
		}
		info, _ = os.Stat(path)
		if info.Size() <= sizeBefore {
			t.Fatalf("expected record bytes written before fsync failure")
		}
		sizeAfterFailure := info.Size()
		if _, err := w.AppendExpected(3, strictTestBatch(3, "key-3")); !errors.Is(err, ErrUnusable) {
			t.Fatalf("third AppendExpected error = %v, want %v", err, ErrUnusable)
		}
		info, _ = os.Stat(path)
		if info.Size() != sizeAfterFailure {
			t.Fatalf("unusable instance modified file: %d -> %d", sizeAfterFailure, info.Size())
		}
		closeWAL(t, w)
	})
}

// TestCloseIsIdempotentAndReleasesResources verifies Close can be called
// repeatedly, all strict operations return ErrClosed afterwards, and a strict
// reopen reads the previously appended record.
func TestCloseIsIdempotentAndReleasesResources(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	appendStrictBatch(t, w, strictTestBatch(1, "key-1"))
	if err := w.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := w.AppendExpected(2, strictTestBatch(2, "key-2")); !errors.Is(err, ErrClosed) {
		t.Fatalf("AppendExpected after Close = %v, want %v", err, ErrClosed)
	}
	if _, err := w.ReadAllRecords(); !errors.Is(err, ErrClosed) {
		t.Fatalf("ReadAllRecords after Close = %v, want %v", err, ErrClosed)
	}
	if _, err := w.NextSequence(); !errors.Is(err, ErrClosed) {
		t.Fatalf("NextSequence after Close = %v, want %v", err, ErrClosed)
	}

	w = openStrictWALForTest(t, path)
	defer closeWAL(t, w)
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords after reopen: %v", err)
	}
	if len(records) != 1 || records[0].WALSequence != 1 {
		t.Fatalf("unexpected records: %+v", records)
	}
}

// TestMultipleRestartsMaintainContinuousSequence verifies strict reopen across
// repeated restarts sees the previous durable sequence and continues appending
// with continuous WAL sequences and identical on-disk strict payloads.
func TestMultipleRestartsMaintainContinuousSequence(t *testing.T) {
	path := newTestWALPath(t)
	const restarts = 5
	var want []EventBatch
	for i := 1; i <= restarts; i++ {
		w := openStrictWALForTest(t, path)
		if got, expected := w.LastWALSequence(), uint64(i-1); got != expected {
			t.Fatalf("restart %d: LastWALSequence = %d want %d", i, got, expected)
		}
		batch := strictTestBatch(uint64(i), fmt.Sprintf("key-%d", i))
		appendStrictBatch(t, w, batch)
		want = append(want, batch)
		closeWAL(t, w)
	}
	w := openStrictWALForTest(t, path)
	defer closeWAL(t, w)
	if w.LastWALSequence() != restarts || w.RecordCount() != restarts {
		t.Fatalf("final state: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != len(want) {
		t.Fatalf("records after restarts = %d want %d", len(records), len(want))
	}
	for i, record := range records {
		if record.WALSequence != uint64(i+1) || !reflect.DeepEqual(record.Batch, want[i]) {
			t.Fatalf("record %d = %#v want seq %d", i, record, i+1)
		}
	}
	assertDiskFile(t, path, want)
}

// TestConcurrentAppendExpectedIsSerialized verifies that concurrent
// AppendExpected calls for the same expected sequence are serialized by the
// WAL mutex: exactly one succeeds, all losers receive sequence errors, exactly
// one record is written, and strict reread matches that record.
func TestConcurrentAppendExpectedIsSerialized(t *testing.T) {
	path := newTestWALPath(t)
	w := openStrictWALForTest(t, path)
	defer closeWAL(t, w)

	const workers = 16
	batch := strictTestBatch(1, "key-1")
	start := make(chan struct{})
	var wg sync.WaitGroup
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

	successes := 0
	for _, err := range errs {
		if err == nil {
			successes++
			continue
		}
		if !errors.Is(err, ErrSequenceDuplicate) && !errors.Is(err, ErrSequenceOutOfOrder) && !errors.Is(err, ErrSequenceGap) {
			t.Fatalf("unexpected concurrent append error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful concurrent appends = %d want 1", successes)
	}
	if w.LastWALSequence() != 1 || w.RecordCount() != 1 {
		t.Fatalf("state after concurrent append: seq=%d records=%d", w.LastWALSequence(), w.RecordCount())
	}
	records, err := w.ReadAllRecords()
	if err != nil {
		t.Fatalf("ReadAllRecords: %v", err)
	}
	if len(records) != 1 || !reflect.DeepEqual(records[0].Batch, batch) {
		t.Fatalf("record count = %d records=%+v", len(records), records)
	}
	assertDiskFile(t, path, []EventBatch{batch})
}
