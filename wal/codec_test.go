package wal

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"reflect"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
)

func eventMeta(seq uint64) domain.EventMeta {
	return domain.EventMeta{
		EventSeq:      seq,
		SchemaVersion: domain.SchemaVersionV1,
		Timestamp:     1700000000000 + int64(seq),
		Market:        "ETH",
	}
}

func simpleBatch(seq uint64) domain.EventBatch {
	return domain.EventBatch{
		SchemaVersion:   domain.SchemaVersionV1,
		WALSequence:     seq,
		CommandSequence: seq,
		CommandType:     domain.CommandTypePlaceLimit,
		RequestID:       "req-simple",
		Events: []domain.DomainEvent{
			&domain.OrderAccepted{
				EventMeta:     eventMeta(seq),
				OrderID:       seq,
				ClientOrderID: "client-simple",
				RequestID:     "req-simple",
				Side:          domain.SideBid,
				OrderType:     domain.OrderTypeLimit,
				Price:         domain.PriceTicks(10000),
				OriginalSize:  domain.QtyUnits(100),
				OrderVersion:  1,
			},
		},
		CreatedAt: 1700000000123,
	}
}

func fullBatch(walSeq uint64) domain.EventBatch {
	hash := sha256.Sum256([]byte("full-idempotency-request"))
	expires := int64(1800000000456)
	const (
		bigPrice domain.PriceTicks = 9007199254740993 // 2^53 + 1
		bigQty   domain.QtyUnits   = 9007199254740995 // 2^53 + 3
	)
	events := []domain.DomainEvent{
		&domain.OrderAccepted{
			EventMeta:     eventMeta(101),
			OrderID:       9007199254740997,
			ClientOrderID: "cid-accept",
			RequestID:     "req-accept",
			Side:          domain.SideBid,
			OrderType:     domain.OrderTypeLimit,
			Price:         bigPrice,
			OriginalSize:  bigQty,
			OrderVersion:  1,
		},
		&domain.OrderOpened{
			EventMeta:     eventMeta(102),
			OrderID:       9007199254740997,
			ClientOrderID: "cid-open",
			Side:          domain.SideBid,
			Price:         bigPrice + 1,
			RemainingSize: bigQty + 2,
			OrderVersion:  2,
			PlacementSeq:  9007199254741001,
		},
		&domain.TradeExecuted{
			EventMeta:            eventMeta(103),
			TradeID:              9007199254741003,
			TakerOrderID:         9007199254740997,
			MakerOrderID:         9007199254740999,
			Price:                bigPrice + 3,
			Quantity:             bigQty + 4,
			TakerSide:            domain.SideBid,
			MakerSide:            domain.SideAsk,
			ExpectedTakerVersion: 5,
			ExpectedMakerVersion: 6,
			CommandSequence:      77,
			RequestID:            "req-trade",
			TakerClientOrderID:   "cid-taker",
			MakerClientOrderID:   "cid-maker",
		},
		&domain.OrderPartiallyFilled{
			EventMeta:            eventMeta(104),
			OrderID:              9007199254740999,
			ClientOrderID:        "cid-partial",
			TradeID:              9007199254741003,
			FillSize:             bigQty + 5,
			CumulativeFilledSize: bigQty + 6,
			RemainingSize:        bigQty + 7,
			OrderVersion:         7,
			ExecutedPrice:        bigPrice + 8,
		},
		&domain.OrderFilled{
			EventMeta:            eventMeta(105),
			OrderID:              9007199254740997,
			ClientOrderID:        "cid-filled",
			TradeID:              9007199254741003,
			FillSize:             bigQty + 9,
			CumulativeFilledSize: bigQty + 10,
			RemainingSize:        0,
			OrderVersion:         8,
			ExecutedPrice:        bigPrice + 11,
		},
		&domain.OrderCanceled{
			EventMeta:            eventMeta(106),
			OrderID:              9007199254741013,
			ClientOrderID:        "cid-canceled",
			RequestID:            "req-cancel",
			CanceledSize:         bigQty + 12,
			CumulativeFilledSize: bigQty + 13,
			RemainingSize:        0,
			OrderVersion:         9,
			Reason:               "user canceled",
		},
		&domain.OrderRejected{
			EventMeta:     eventMeta(107),
			OrderID:       9007199254741015,
			ClientOrderID: "cid-rejected",
			RequestID:     "req-rejected",
			Side:          domain.SideAsk,
			OrderType:     domain.OrderTypeMarket,
			Price:         0,
			OriginalSize:  bigQty + 14,
			Reason:        domain.ReasonInsufficientLiquidity,
			OrderVersion:  1,
		},
	}
	return domain.EventBatch{
		SchemaVersion:   domain.SchemaVersionV1,
		WALSequence:     walSeq,
		CommandSequence: walSeq + 100,
		CommandType:     domain.CommandTypePlaceMarket,
		RequestID:       "req-full",
		IdempotencyKey:  "idem-key-full",
		Events:          events,
		CreatedAt:       1700000001234,
		IdempotencyResult: &domain.IdempotencyResult{
			ClientID:        "client-full",
			Key:             "idem-key-full",
			Scope:           domain.ScopePlaceMarket,
			RequestHash:     hash,
			ExecutionStatus: domain.IdempotencySucceeded,
			OrderID:         9007199254741017,
			OriginalResponseSummary: domain.ResponseSummary{
				HTTPStatus: 200,
				Outcome:    "MARKET_MATCHED",
				Message:    "market order matched",
			},
			MatchesSummary: []domain.MatchSummary{
				{MakerOrderID: 9007199254740999, Price: bigPrice + 20, Size: bigQty + 21},
				{MakerOrderID: 42, Price: 12345, Size: 67890},
			},
			WALSequence:        walSeq,
			EventSequenceStart: 101,
			EventSequenceEnd:   107,
			CommandSequence:    walSeq + 100,
			CreatedAt:          1700000001234,
			ExpiresAt:          &expires,
			RetentionPolicy:    "permanent",
			SchemaVersion:      domain.SchemaVersionV1,
		},
	}
}

func rawRecordBytes(t *testing.T, frameSeq uint64, batch domain.EventBatch) []byte {
	t.Helper()
	payload, err := encodePayload(batch)
	if err != nil {
		t.Fatalf("encodePayload: %v", err)
	}
	rec, err := buildRecord(frameSeq, 1700000000000, payload)
	if err != nil {
		t.Fatalf("buildRecord: %v", err)
	}
	return rec
}

func TestFrameLayoutAndCRC(t *testing.T) {
	payload := []byte(`{"sample":"payload"}`)
	const seq uint64 = 0x0102030405060708
	const ts int64 = 1700000000123
	rec, err := buildRecord(seq, ts, payload)
	if err != nil {
		t.Fatalf("buildRecord: %v", err)
	}
	if len(rec) != HeaderSize+len(payload) {
		t.Fatalf("record length = %d want %d", len(rec), HeaderSize+len(payload))
	}
	if string(rec[0:4]) != Magic {
		t.Fatalf("magic = %q want %q", rec[0:4], Magic)
	}
	if rec[4] != FormatVersion || rec[5] != RecordTypeEventBatch {
		t.Fatalf("version/type = %d/%d", rec[4], rec[5])
	}
	if flags := binary.BigEndian.Uint16(rec[6:8]); flags != 0 {
		t.Fatalf("flags = %d want 0", flags)
	}
	if got := rec[8:16]; !reflect.DeepEqual(got, []byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatalf("walSeq bytes = %v want big-endian 01..08", got)
	}
	if got := binary.BigEndian.Uint64(rec[8:16]); got != seq {
		t.Fatalf("walSeq = %d want %d", got, seq)
	}
	if got := binary.BigEndian.Uint64(rec[16:24]); int64(got) != ts {
		t.Fatalf("timestamp = %d want %d", int64(got), ts)
	}
	if got := binary.BigEndian.Uint32(rec[24:28]); got != uint32(len(payload)) {
		t.Fatalf("payload length = %d want %d", got, len(payload))
	}
	h := crc32.NewIEEE()
	_, _ = h.Write(rec[0:28])
	_, _ = h.Write(payload)
	if got, want := binary.BigEndian.Uint32(rec[28:32]), h.Sum32(); got != want {
		t.Fatalf("crc = 0x%08x want 0x%08x", got, want)
	}
	if string(rec[HeaderSize:]) != string(payload) {
		t.Fatalf("payload = %q", rec[HeaderSize:])
	}
	header, err := decodeHeader(rec[:HeaderSize])
	if err != nil {
		t.Fatalf("decodeHeader: %v", err)
	}
	if header.WALSequence != seq || header.Timestamp != ts ||
		header.PayloadLength != uint32(len(payload)) ||
		header.CRC32 != binary.BigEndian.Uint32(rec[28:32]) {
		t.Fatalf("unexpected decoded header: %+v", header)
	}
}

func TestPayloadRoundTripFullBatch(t *testing.T) {
	want := fullBatch(7)
	payload, err := encodePayload(want)
	if err != nil {
		t.Fatalf("encodePayload: %v", err)
	}
	text := string(payload)
	if !strings.Contains(text, "9007199254740993") || !strings.Contains(text, "9007199254740995") {
		t.Fatalf("payload does not contain exact fixed-point integer strings: %s", text)
	}
	got, err := decodePayload(payload)
	if err != nil {
		t.Fatalf("decodePayload: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip mismatch:\n got=%#v\nwant=%#v", got, want)
	}
	if len(got.Events) != 7 {
		t.Fatalf("event count = %d want 7", len(got.Events))
	}
	if got.IdempotencyResult == nil || !reflect.DeepEqual(got.IdempotencyResult, want.IdempotencyResult) {
		t.Fatalf("idempotency result mismatch: %#v", got.IdempotencyResult)
	}
	if got.IdempotencyResult.ExpiresAt == nil || *got.IdempotencyResult.ExpiresAt != 1800000000456 {
		t.Fatalf("ExpiresAt mismatch: %v", got.IdempotencyResult.ExpiresAt)
	}
	if got.IdempotencyResult.RequestHash != sha256.Sum256([]byte("full-idempotency-request")) {
		t.Fatalf("RequestHash mismatch")
	}
}

type unknownEvent struct {
	domain.EventMeta
}

func (e *unknownEvent) EventType() domain.EventType { return domain.EventType("UnknownEvent") }

func TestPayloadEncodeRejectsInvalid(t *testing.T) {
	if _, err := encodePayload(domain.EventBatch{}); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("empty events error = %v, want %v", err, ErrInvalidPayload)
	}
	if _, err := encodePayload(domain.EventBatch{Events: []domain.DomainEvent{nil}}); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("nil event error = %v, want %v", err, ErrInvalidPayload)
	}
	if _, err := encodePayload(domain.EventBatch{Events: []domain.DomainEvent{(*domain.OrderAccepted)(nil)}}); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("typed nil event error = %v, want %v", err, ErrInvalidPayload)
	}
	if _, err := encodePayload(domain.EventBatch{Events: []domain.DomainEvent{&unknownEvent{EventMeta: eventMeta(1)}}}); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("unknown event error = %v, want %v", err, ErrInvalidPayload)
	}
	oversized := simpleBatch(1)
	oversized.RequestID = strings.Repeat("x", MaxPayloadLength+1)
	if _, err := encodePayload(oversized); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("oversized payload error = %v, want %v", err, ErrPayloadTooLarge)
	}
}

func TestDecodePayloadRejectsInvalid(t *testing.T) {
	cases := map[string][]byte{
		"empty":              nil,
		"null":               []byte("null"),
		"empty_object":       []byte("{}"),
		"empty_events":       []byte(`{"events":[]}`),
		"malformed_json":     []byte(`{"events":[`),
		"trailing_garbage":   []byte(`{"events":[{"type":"OrderAccepted","data":{"EventSeq":1}}]} garbage`),
		"unknown_event_type": []byte(`{"events":[{"type":"Unknown","data":{}}]}`),
		"missing_event_data": []byte(`{"events":[{"type":"OrderAccepted"}]}`),
		"null_event_data":    []byte(`{"events":[{"type":"OrderAccepted","data":null}]}`),
		"bad_field_type":     []byte(`{"events":[{"type":"OrderAccepted","data":{"EventSeq":"bad"}}]}`),
		"float_field":        []byte(`{"events":[{"type":"OrderAccepted","data":{"EventSeq":1.5}}]}`),
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodePayload(payload); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("error = %v, want %v", err, ErrInvalidPayload)
			}
		})
	}
}

func TestDecodeHeaderValidation(t *testing.T) {
	base, err := buildRecord(1, 1000, []byte("payload"))
	if err != nil {
		t.Fatalf("buildRecord: %v", err)
	}
	cases := []struct {
		name   string
		mutate func([]byte)
		want   error
	}{
		{"magic", func(b []byte) { b[0] = 'X' }, ErrInvalidMagic},
		{"version", func(b []byte) { b[4] = FormatVersion + 1 }, ErrUnsupportedVersion},
		{"record_type", func(b []byte) { b[5] = 9 }, ErrInvalidRecordType},
		{"flags", func(b []byte) { binary.BigEndian.PutUint16(b[6:8], 1) }, ErrInvalidHeader},
		{"payload_too_large", func(b []byte) { binary.BigEndian.PutUint32(b[24:28], MaxPayloadLength+1) }, ErrPayloadTooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := append([]byte(nil), base[:HeaderSize]...)
			tc.mutate(raw)
			if _, err := decodeHeader(raw); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
	if _, err := decodeHeader(base[:HeaderSize-1]); !errors.Is(err, ErrInvalidHeader) {
		t.Fatalf("short header error = %v, want %v", err, ErrInvalidHeader)
	}
}

func TestValidatePartialHeader(t *testing.T) {
	base, err := buildRecord(1, 1000, []byte("payload"))
	if err != nil {
		t.Fatalf("buildRecord: %v", err)
	}
	for n := 1; n < HeaderSize; n++ {
		if err := validatePartialHeader(base[:n]); err != nil {
			t.Fatalf("valid prefix len %d rejected: %v", n, err)
		}
	}
	if err := validatePartialHeader([]byte{'Z'}); !errors.Is(err, ErrInvalidMagic) {
		t.Fatalf("bad magic prefix error = %v", err)
	}
	badVersion := append([]byte(nil), base[:5]...)
	badVersion[4] = 2
	if err := validatePartialHeader(badVersion); !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("bad version prefix error = %v", err)
	}
	badType := append([]byte(nil), base[:6]...)
	badType[5] = 9
	if err := validatePartialHeader(badType); !errors.Is(err, ErrInvalidRecordType) {
		t.Fatalf("bad type prefix error = %v", err)
	}
	badFlags := append([]byte(nil), base[:8]...)
	badFlags[6] = 1
	if err := validatePartialHeader(badFlags); !errors.Is(err, ErrInvalidHeader) {
		t.Fatalf("bad flags prefix error = %v", err)
	}
}
