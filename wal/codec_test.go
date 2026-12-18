package wal

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"reflect"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
)

func eventMeta(seq uint64) domain.EventMeta {
	return domain.EventMeta{
		EventSeq:  seq,
		Timestamp: 1700000000000 + int64(seq),
		Market:    "ETH",
	}
}

func simpleBatch(seq uint64) domain.EventBatch {
	return domain.EventBatch{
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

func TestDecodeStrictObject(t *testing.T) {
	fields, err := decodeStrictObject([]byte(`{"a":1,"b":"x"}`), "a", "b")
	if err != nil {
		t.Fatalf("decodeStrictObject: %v", err)
	}
	if string(fields["a"]) != "1" || string(fields["b"]) != `"x"` {
		t.Fatalf("fields = %v", fields)
	}
}

func TestDecodeStrictObjectDuplicateKey(t *testing.T) {
	cases := map[string]string{
		"top_level": `{"a":1,"a":2}`,
		"nested":    `{"a":{"x":1,"x":2}}`,
		"array":     `{"a":[{"x":1,"x":2}]}`,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeStrictObject([]byte(input), "a"); !errors.Is(err, ErrDuplicateJSONField) {
				t.Fatalf("error = %v, want %v", err, ErrDuplicateJSONField)
			}
		})
	}
}

func TestDecodeStrictObjectUnknownField(t *testing.T) {
	if _, err := decodeStrictObject([]byte(`{"a":1,"b":2}`), "a"); !errors.Is(err, ErrUnknownJSONField) {
		t.Fatalf("error = %v, want %v", err, ErrUnknownJSONField)
	}
}

func TestDecodeStrictObjectTrailingData(t *testing.T) {
	if _, err := decodeStrictObject([]byte(`{"a":1} {}`), "a"); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidPayload)
	}
}

func TestDecodeStrictUint64(t *testing.T) {
	valid := []string{"0", "1", "18446744073709551615"}
	for _, input := range valid {
		if _, err := decodeStrictUint64([]byte(input)); err != nil {
			t.Errorf("decodeStrictUint64(%s): %v", input, err)
		}
	}
	invalid := []string{"-1", "1.0", "1e3", "18446744073709551616", `"1"`, "null", "true", "[]"}
	for _, input := range invalid {
		if _, err := decodeStrictUint64([]byte(input)); !errors.Is(err, ErrInvalidJSONInteger) {
			t.Errorf("decodeStrictUint64(%s) error = %v, want %v", input, err, ErrInvalidJSONInteger)
		}
	}
}

func TestDecodeStrictInt64(t *testing.T) {
	valid := []string{"-9223372036854775808", "0", "9223372036854775807"}
	for _, input := range valid {
		if _, err := decodeStrictInt64([]byte(input)); err != nil {
			t.Errorf("decodeStrictInt64(%s): %v", input, err)
		}
	}
	invalid := []string{"9223372036854775808", "-9223372036854775809", "1.0", "1e3", `"1"`, "null", "true", "{}"}
	for _, input := range invalid {
		if _, err := decodeStrictInt64([]byte(input)); !errors.Is(err, ErrInvalidJSONInteger) {
			t.Errorf("decodeStrictInt64(%s) error = %v, want %v", input, err, ErrInvalidJSONInteger)
		}
	}
}

func strictOrderAcceptedPayloadJSON() string {
	return `{"accountId":1,"clientOrderId":"client-1","orderId":7,"orderType":"LIMIT",` +
		`"originalSize":10,"price":10000,"requestId":"req-1","reservationId":9,"side":"BID","orderVersion":1}`
}

func strictBatchJSON() string {
	hash := strings.TrimSuffix(strings.Repeat("0,", 32), ",")
	return `{"walSequence":1,"commandSequence":2,"commandType":"PLACE_LIMIT","requestId":"req-1","idempotencyKey":"key-1",` +
		`"events":[{"type":"OrderAccepted","data":{"eventSequence":1,"eventType":"OrderAccepted","scope":"MARKET","market":"ETH","timestamp":100,"payload":` + strictOrderAcceptedPayloadJSON() + `}}],` +
		`"createdAt":100,` +
		`"idempotencyResult":{"clientId":"client-1","key":"key-1","scope":"PLACE_LIMIT","requestHash":[` + hash + `],` +
		`"executionStatus":"SUCCEEDED","originalResponseSummary":{"httpStatus":200,"outcome":"ok","message":""},` +
		`"orderId":1,"matchesSummary":[],"walSequence":1,"eventSequenceStart":1,"eventSequenceEnd":1,` +
		`"commandSequence":2,"createdAt":100,"expiresAt":null,"retentionPolicy":"permanent","resultKind":"ORDER"},` +
		`"accountVersionChanges":[{"accountId":1,"expectedSequence":1,"newSequence":2}]}`
}

func TestDecodeStrictEventBatchValid(t *testing.T) {
	batch, err := decodeStrictEventBatch([]byte(strictBatchJSON()))
	if err != nil {
		t.Fatalf("decodeStrictEventBatch: %v", err)
	}
	if batch.WALSequence != 1 || batch.CommandSequence != 2 || batch.CommandType != CommandPlaceLimit {
		t.Fatalf("batch sequences/type = %d/%d/%s", batch.WALSequence, batch.CommandSequence, batch.CommandType)
	}
	if batch.IdempotencyKey == nil || *batch.IdempotencyKey != "key-1" {
		t.Fatalf("idempotency key = %v", batch.IdempotencyKey)
	}
	if len(batch.Events) != 1 {
		t.Fatalf("events len = %d", len(batch.Events))
	}
	event := batch.Events[0]
	if event.Type != EventOrderAccepted || event.Data.EventType != EventOrderAccepted {
		t.Fatalf("event type = %s/%s", event.Type, event.Data.EventType)
	}
	if event.Data.Scope != ScopeMarket || event.Data.Market != "ETH" || event.Data.EventSequence != 1 {
		t.Fatalf("envelope = %+v", event.Data)
	}
	if batch.IdempotencyResult == nil || batch.IdempotencyResult.ResultKind != ResultOrder {
		t.Fatalf("idempotency result = %+v", batch.IdempotencyResult)
	}
	if len(batch.AccountVersionChanges) != 1 || batch.AccountVersionChanges[0].NewSequence != 2 {
		t.Fatalf("account changes = %+v", batch.AccountVersionChanges)
	}
}

func TestDecodeStrictEventBatchRejectsInvalid(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(string) string
		want   error
	}{
		{"unknown_field", func(s string) string {
			return strings.Replace(s, `{"walSequence":1`, `{"unknown":1,"walSequence":1`, 1)
		}, ErrUnknownJSONField},
		{"duplicate_field", func(s string) string {
			return strings.Replace(s, `"walSequence":1,`, `"walSequence":1,"walSequence":1,`, 1)
		}, ErrDuplicateJSONField},
		{"missing_request_id", func(s string) string {
			return strings.Replace(s, `"requestId":"req-1",`, "", 1)
		}, ErrInvalidPayload},
		{"invalid_command", func(s string) string {
			return strings.Replace(s, `"commandType":"PLACE_LIMIT"`, `"commandType":"UNKNOWN"`, 1)
		}, ErrInvalidPayload},
		{"key_mismatch", func(s string) string {
			return strings.Replace(s, `"key":"key-1"`, `"key":"other"`, 1)
		}, ErrInvalidPayload},
		{"result_kind_mismatch", func(s string) string {
			return strings.Replace(s, `"resultKind":"ORDER"`, `"resultKind":"ASSET_CREATED"`, 1)
		}, ErrInvalidPayload},
		{"expires_at_not_null", func(s string) string {
			return strings.Replace(s, `"expiresAt":null`, `"expiresAt":1`, 1)
		}, ErrInvalidPayload},
		{"type_mismatch", func(s string) string {
			return strings.Replace(s, `"type":"OrderAccepted"`, `"type":"OrderFilled"`, 1)
		}, ErrInvalidPayload},
		{"global_market_nonempty", func(s string) string {
			return strings.Replace(s, `"scope":"MARKET","market":"ETH"`, `"scope":"GLOBAL","market":"ETH"`, 1)
		}, ErrInvalidPayload},
		{"market_event_empty_market", func(s string) string {
			return strings.Replace(s, `"scope":"MARKET","market":"ETH"`, `"scope":"MARKET","market":""`, 1)
		}, ErrInvalidPayload},
		{"account_sequence_not_increment", func(s string) string {
			return strings.Replace(s, `"expectedSequence":1,"newSequence":2`, `"expectedSequence":1,"newSequence":3`, 1)
		}, ErrInvalidPayload},
		{"account_id_not_ascending", func(s string) string {
			return strings.Replace(s, `"accountVersionChanges":[{"accountId":1,"expectedSequence":1,"newSequence":2}]`,
				`"accountVersionChanges":[{"accountId":2,"expectedSequence":1,"newSequence":2},{"accountId":1,"expectedSequence":1,"newSequence":2}]`, 1)
		}, ErrInvalidPayload},
		{"decimal_integer", func(s string) string {
			return strings.Replace(s, `"walSequence":1,`, `"walSequence":1.0,`, 1)
		}, ErrInvalidJSONInteger},
		{"idempotency_unknown_field", func(s string) string {
			return strings.Replace(s, `"clientId":"client-1",`, `"clientId":"client-1","unknown":1,`, 1)
		}, ErrUnknownJSONField},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeStrictEventBatch([]byte(tc.mutate(strictBatchJSON())))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestDecodeStrictEventBatchRejectsLargeInteger(t *testing.T) {
	input := strings.Replace(strictBatchJSON(), `"walSequence":1,`, `"walSequence":18446744073709551616,`, 1)
	if _, err := decodeStrictEventBatch([]byte(input)); !errors.Is(err, ErrInvalidJSONInteger) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidJSONInteger)
	}
}

func TestStrictBatchJSONFixture(t *testing.T) {
	if !strings.Contains(strictBatchJSON(), fmt.Sprintf(`"requestHash":[%s]`, strings.TrimSuffix(strings.Repeat("0,", 32), ","))) {
		t.Fatal("strict batch fixture has invalid requestHash")
	}
}

func strictEventBatchDTO() EventBatch {
	key := "key-1"
	orderID := uint64(7)
	hash := [32]byte{}
	hash[0] = 1
	return EventBatch{
		WALSequence:     1,
		CommandSequence: 2,
		CommandType:     CommandPlaceLimit,
		RequestID:       "req-1",
		IdempotencyKey:  &key,
		Events: []Event{
			{
				Type: EventOrderAccepted,
				Data: EventEnvelope{
					EventSequence: 1,
					EventType:     EventOrderAccepted,
					Scope:         ScopeMarket,
					Market:        "ETH",
					Timestamp:     100,
					Payload: &OrderAcceptedPayload{
						OrderID:       7,
						ClientOrderID: "client-1",
						RequestID:     "req-1",
						AccountID:     1,
						ReservationID: 9,
						Side:          SideBid,
						OrderType:     OrderLimit,
						Price:         10000,
						OriginalSize:  10,
						OrderVersion:  1,
					},
				},
			},
		},
		CreatedAt: 100,
		IdempotencyResult: &IdempotencyResult{
			ClientID:        "client-1",
			Key:             key,
			Scope:           CommandPlaceLimit,
			RequestHash:     hash,
			ExecutionStatus: ExecutionSucceeded,
			OriginalResponseSummary: ResponseSummary{
				HTTPStatus: 200,
				Outcome:    "ok",
			},
			OrderID: &orderID,
			MatchesSummary: &[]MatchSummary{
				{MakerOrderID: 3, Price: 10000, Size: 2},
			},
			WALSequence:        1,
			EventSequenceStart: 1,
			EventSequenceEnd:   1,
			CommandSequence:    2,
			CreatedAt:          100,
			RetentionPolicy:    RetentionPolicyPermanent,
			ResultKind:         ResultOrder,
		},
		AccountVersionChanges: []AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 1, NewSequence: 2},
		},
	}
}

func TestEncodeStrictEventBatchRoundTrip(t *testing.T) {
	payload, err := encodeStrictEventBatch(strictEventBatchDTO())
	if err != nil {
		t.Fatalf("encodeStrictEventBatch: %v", err)
	}
	text := string(payload)
	for _, forbidden := range []string{`"schemaVersion"`, `"payloadVersion"`, `"origin"`} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("payload contains removed key %q: %s", forbidden, text)
		}
	}
	if !strings.Contains(text, `"requestHash":[1,`) {
		t.Fatalf("requestHash is not an integer array: %s", text)
	}
	if !strings.Contains(text, `"expiresAt":null`) {
		t.Fatalf("expiresAt is not null: %s", text)
	}
	decoded, err := decodeStrictEventBatch(payload)
	if err != nil {
		t.Fatalf("decodeStrictEventBatch after encode: %v", err)
	}
	if decoded.WALSequence != 1 || decoded.CommandType != CommandPlaceLimit {
		t.Fatalf("decoded batch = %+v", decoded)
	}
	if decoded.IdempotencyResult == nil || decoded.IdempotencyResult.ResultKind != ResultOrder {
		t.Fatalf("decoded idempotency result = %+v", decoded.IdempotencyResult)
	}
}

func TestEncodeStrictEventBatchRejectsInvalidDTO(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*EventBatch)
	}{
		{"zero_wal_sequence", func(b *EventBatch) { b.WALSequence = 0 }},
		{"invalid_command", func(b *EventBatch) { b.CommandType = "UNKNOWN" }},
		{"empty_request_id", func(b *EventBatch) { b.RequestID = "" }},
		{"nil_idempotency_key", func(b *EventBatch) { b.IdempotencyKey = nil }},
		{"empty_idempotency_key", func(b *EventBatch) { key := ""; b.IdempotencyKey = &key }},
		{"nil_idempotency_result", func(b *EventBatch) { b.IdempotencyResult = nil }},
		{"key_mismatch", func(b *EventBatch) { b.IdempotencyResult.Key = "other" }},
		{"scope_mismatch", func(b *EventBatch) { b.IdempotencyResult.Scope = CommandCancel }},
		{"kind_mismatch", func(b *EventBatch) { b.IdempotencyResult.ResultKind = ResultAssetCreated }},
		{"expires_at_set", func(b *EventBatch) { expires := int64(1); b.IdempotencyResult.ExpiresAt = &expires }},
		{"order_id_missing", func(b *EventBatch) { b.IdempotencyResult.OrderID = nil }},
		{"matches_missing", func(b *EventBatch) { b.IdempotencyResult.MatchesSummary = nil }},
		{"order_with_management", func(b *EventBatch) {
			b.IdempotencyResult.ManagementResult = &ManagementResult{}
		}},
		{"bad_match", func(b *EventBatch) {
			b.IdempotencyResult.MatchesSummary = &[]MatchSummary{{MakerOrderID: 3, Price: 0, Size: 2}}
		}},
		{"event_type_mismatch", func(b *EventBatch) { b.Events[0].Type = EventOrderFilled }},
		{"global_with_market", func(b *EventBatch) { b.Events[0].Data.Scope = ScopeGlobal }},
		{"market_event_no_market", func(b *EventBatch) { b.Events[0].Data.Market = "" }},
		{"nil_payload", func(b *EventBatch) { b.Events[0].Data.Payload = nil }},
		{"payload_type_mismatch", func(b *EventBatch) {
			b.Events[0].Data.Payload = &OrderFilledPayload{}
		}},
		{"zero_payload_account", func(b *EventBatch) {
			b.Events[0].Data.Payload.(*OrderAcceptedPayload).AccountID = 0
		}},
		{"account_sequence_bad", func(b *EventBatch) { b.AccountVersionChanges[0].NewSequence = 3 }},
		{"nil_account_changes", func(b *EventBatch) { b.AccountVersionChanges = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			batch := strictEventBatchDTO()
			tc.mutate(&batch)
			if _, err := encodeStrictEventBatch(batch); err == nil {
				t.Fatal("expected encode error")
			}
		})
	}
}

func strictManagementBatchDTO() EventBatch {
	batch := strictEventBatchDTO()
	accountType := AccountUser
	accountID := uint64(5)
	batch.CommandType = CommandCreateAccount
	batch.IdempotencyResult.Scope = CommandCreateAccount
	batch.IdempotencyResult.ResultKind = ResultAccountCreated
	batch.IdempotencyResult.OrderID = nil
	batch.IdempotencyResult.MatchesSummary = nil
	batch.IdempotencyResult.ManagementResult = &ManagementResult{
		AccountID:   &accountID,
		AccountType: &accountType,
	}
	return batch
}

func TestEncodeStrictManagementResultBranch(t *testing.T) {
	payload, err := encodeStrictEventBatch(strictManagementBatchDTO())
	if err != nil {
		t.Fatalf("encodeStrictEventBatch: %v", err)
	}
	text := string(payload)
	if !strings.Contains(text, `"managementResult":{"accountId":5,"accountType":"USER"}`) {
		t.Fatalf("managementResult not encoded: %s", text)
	}
	topFields, err := decodeStrictObject(payload, eventBatchJSONFields...)
	if err != nil {
		t.Fatalf("decodeStrictObject top: %v", err)
	}
	idemFields, err := decodeStrictObject(topFields["idempotencyResult"], idempotencyResultJSONFields...)
	if err != nil {
		t.Fatalf("decodeStrictObject idempotencyResult: %v", err)
	}
	for _, forbidden := range []string{"orderId", "matchesSummary"} {
		if _, ok := idemFields[forbidden]; ok {
			t.Fatalf("ORDER field %q present in management result: %s", forbidden, text)
		}
	}
	managementFields, err := decodeStrictObject(idemFields["managementResult"],
		"accountId", "accountType", "previousStatus", "newStatus", "assetId", "scale",
		"creditId", "journalId", "amount", "controlVersion", "configHash",
		"fundsModeEnabled", "fundsTradingEnabled")
	if err != nil {
		t.Fatalf("decodeStrictObject managementResult: %v", err)
	}
	if len(managementFields) != 2 {
		t.Fatalf("managementResult fields = %v", managementFields)
	}
	if _, err := decodeStrictEventBatch(payload); err != nil {
		t.Fatalf("decodeStrictEventBatch after management encode: %v", err)
	}
}

func TestEncodeStrictManagementResultRejectsExtraField(t *testing.T) {
	batch := strictManagementBatchDTO()
	scale := uint8(2)
	batch.IdempotencyResult.ManagementResult.Scale = &scale
	if _, err := encodeStrictEventBatch(batch); err == nil {
		t.Fatal("expected managementResult extra field error")
	}
}

func strictZeroHashJSON() string {
	return "[" + strings.TrimSuffix(strings.Repeat("0,", 32), ",") + "]"
}

func strictValidPayloadJSON(eventType EventType) string {
	switch eventType {
	case EventOrderAccepted:
		return strictOrderAcceptedPayloadJSON()
	case EventOrderRejected:
		return `{"accountId":1,"clientOrderId":"client-1","orderId":7,"orderType":"LIMIT","originalSize":10,` +
			`"price":10000,"reason":"INSUFFICIENT_LIQUIDITY","requestId":"req-1","reservationId":0,"side":"BID","orderVersion":1}`
	case EventOrderOpened:
		return `{"accountId":1,"clientOrderId":"client-1","orderId":7,"orderVersion":2,"placementSeq":3,` +
			`"price":10000,"remainingSize":8,"reservationId":9,"side":"BID"}`
	case EventTradeExecuted:
		return `{"commandSequence":2,"expectedMakerVersion":1,"expectedTakerVersion":1,"makerClientOrderId":"m",` +
			`"makerOrderId":8,"makerSide":"ASK","price":10000,"quantity":2,"requestId":"r",` +
			`"takerClientOrderId":"t","takerOrderId":7,"takerSide":"BID","tradeId":5}`
	case EventOrderPartiallyFilled:
		return `{"accountId":1,"clientOrderId":"client-1","cumulativeFilledSize":2,"executedPrice":10000,` +
			`"fillSize":2,"orderId":7,"orderVersion":2,"remainingSize":8,"reservationId":9,"tradeId":5}`
	case EventOrderFilled:
		return `{"accountId":1,"clientOrderId":"client-1","cumulativeFilledSize":10,"executedPrice":10000,` +
			`"fillSize":10,"orderId":7,"orderVersion":2,"remainingSize":0,"reservationId":9,"tradeId":5}`
	case EventOrderCanceled:
		return `{"accountId":1,"canceledSize":2,"clientOrderId":"client-1","cumulativeFilledSize":8,` +
			`"orderId":7,"orderVersion":2,"reason":"CANCELED","remainingSize":0,"requestId":"r","reservationId":9}`
	case EventAccountCreated:
		return `{"accountId":1,"accountType":"USER","createdAt":0,"status":"ACTIVE"}`
	case EventAccountStatusChanged:
		return `{"accountId":1,"actor":"SYSTEM","expectedStatus":"ACTIVE","newStatus":"FROZEN","reason":"r"}`
	case EventAssetCreated:
		return `{"assetId":"BTC","createdAt":0,"scale":8,"status":"ACTIVE"}`
	case EventAssetStatusChanged:
		return `{"assetId":"BTC","expectedStatus":"ACTIVE","newStatus":"DISABLED","reason":"r"}`
	case EventFundsModePrepared:
		return `{"actor":"SYSTEM","configHash":` + strictZeroHashJSON() + `,"controlVersion":1,` +
			`"expectedPreviousFlags":{"fundsModeEnabled":false,"fundsTradingEnabled":false},` +
			`"newFlags":{"fundsModeEnabled":true,"fundsTradingEnabled":false},"reason":"r"}`
	case EventFundsTradingActivated:
		return `{"actor":"SYSTEM","configHash":` + strictZeroHashJSON() + `,"controlVersion":1,` +
			`"expectedPreviousFlags":{"fundsModeEnabled":true,"fundsTradingEnabled":false},` +
			`"newFlags":{"fundsModeEnabled":true,"fundsTradingEnabled":true},"reason":"r"}`
	case EventSimulatedCreditApplied:
		return `{"accountId":1,"amount":100,"assetId":"BTC","creditId":1,"journalId":2,` +
			`"requestId":"r","sourceId":3,"sourceOrdinal":1,"sourceType":"SIMULATED_CREDIT"}`
	case EventJournalPosted:
		return `{"assetId":"BTC","journalId":2,"postings":[{"accountId":1,"ledgerAccountCode":"USER_RESERVED",` +
			`"assetId":"BTC","direction":"DEBIT","amount":100}],"reservationId":9,"sourceId":7,` +
			`"sourceOrdinal":1,"sourceType":"ORDER_FUNDING"}`
	case EventReservationCreated:
		return `{"accountId":1,"assetId":"BTC","consumedAmount":0,"fundingJournalId":2,"initialAmount":100,` +
			`"orderId":7,"releasedAmount":0,"remainingAmount":100,"reservationId":9,"sourceOrdinal":1,` +
			`"status":"ACTIVE","version":1}`
	case EventReservationConsumed:
		return `{"amount":20,"journalId":3,"reason":"TRADE_SETTLEMENT","remainingAfter":80,"remainingBefore":100,` +
			`"reservationId":9,"sourceId":5,"sourceOrdinal":1,"sourceType":"TRADE_SETTLEMENT"}`
	case EventReservationReleased:
		return `{"amount":20,"journalId":4,"reason":"ORDER_CANCELLATION","remainingAfter":80,"remainingBefore":100,` +
			`"reservationId":9,"sourceId":7,"sourceOrdinal":1,"sourceType":"ORDER_CANCELLATION"}`
	case EventTradeSettled:
		return `{"baseAmount":1,"baseAssetId":"BTC","baseJournalId":4,"buyerAccountId":1,` +
			`"buyerConsumedQuote":10000,"buyerReleasedQuote":0,"buyerReservationId":9,` +
			`"quoteAmount":10000,"quoteAssetId":"USDT","quoteJournalId":3,"sellerAccountId":2,` +
			`"sellerBaseReleased":0,"sellerConsumedBase":1,"sellerReservationId":10,` +
			`"settlementGroupId":5,"tradeId":5}`
	default:
		return ""
	}
}

func TestValidateStrictPayloadAllEventTypes(t *testing.T) {
	if len(strictPayloadJSONFields) != 19 {
		t.Fatalf("payload schema count = %d want 19", len(strictPayloadJSONFields))
	}
	for eventType := range strictPayloadJSONFields {
		payload := strictValidPayloadJSON(eventType)
		if payload == "" {
			t.Errorf("no valid fixture for %s", eventType)
			continue
		}
		if err := validateStrictPayload(eventType, json.RawMessage(payload)); err != nil {
			t.Errorf("%s: %v", eventType, err)
		}
	}
}

func TestValidateStrictPayloadRejectsInvalid(t *testing.T) {
	base := strictValidPayloadJSON(EventOrderAccepted)
	cases := []struct {
		name      string
		eventType EventType
		payload   string
	}{
		{"missing_field", EventOrderAccepted, `{"orderId":7}`},
		{"unknown_field", EventOrderAccepted, strings.TrimSuffix(base, "}") + `,"origin":"x"}`},
		{"duplicate_field", EventOrderAccepted, strings.Replace(base, `"orderId":7`, `"orderId":7,"orderId":7`, 1)},
		{"rejected_reservation", EventOrderRejected, strings.Replace(strictValidPayloadJSON(EventOrderRejected), `"reservationId":0`, `"reservationId":9`, 1)},
		{"opened_version", EventOrderOpened, strings.Replace(strictValidPayloadJSON(EventOrderOpened), `"orderVersion":2`, `"orderVersion":1`, 1)},
		{"trade_same_side", EventTradeExecuted, strings.Replace(strictValidPayloadJSON(EventTradeExecuted), `"makerSide":"ASK"`, `"makerSide":"BID"`, 1)},
		{"filled_remaining", EventOrderFilled, strings.Replace(strictValidPayloadJSON(EventOrderFilled), `"remainingSize":0`, `"remainingSize":1`, 1)},
		{"account_status", EventAccountCreated, strings.Replace(strictValidPayloadJSON(EventAccountCreated), `"status":"ACTIVE"`, `"status":"FROZEN"`, 1)},
		{"account_same_status", EventAccountStatusChanged, strings.Replace(strictValidPayloadJSON(EventAccountStatusChanged), `"newStatus":"FROZEN"`, `"newStatus":"ACTIVE"`, 1)},
		{"asset_scale", EventAssetCreated, strings.Replace(strictValidPayloadJSON(EventAssetCreated), `"scale":8`, `"scale":19`, 1)},
		{"funds_flags", EventFundsModePrepared, strings.Replace(strictValidPayloadJSON(EventFundsModePrepared), `"fundsTradingEnabled":false`, `"fundsTradingEnabled":true`, 1)},
		{"journal_postings", EventJournalPosted, `{"assetId":"BTC","journalId":2,"postings":[],"reservationId":9,"sourceId":7,"sourceOrdinal":1,"sourceType":"ORDER_FUNDING"}`},
		{"reservation_remaining", EventReservationCreated, strings.Replace(strictValidPayloadJSON(EventReservationCreated), `"remainingAmount":100`, `"remainingAmount":99`, 1)},
		{"released_reason", EventReservationReleased, strings.Replace(strictValidPayloadJSON(EventReservationReleased), `"reason":"ORDER_CANCELLATION"`, `"reason":"PRICE_IMPROVEMENT"`, 1)},
		{"settlement_group", EventTradeSettled, strings.Replace(strictValidPayloadJSON(EventTradeSettled), `"settlementGroupId":5`, `"settlementGroupId":6`, 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateStrictPayload(tc.eventType, json.RawMessage(tc.payload)); err == nil {
				t.Fatal("expected payload validation error")
			}
		})
	}
}

func TestDecodeStrictPayloadAllEventTypes(t *testing.T) {
	for _, eventType := range strictAllEventTypes() {
		t.Run(string(eventType), func(t *testing.T) {
			raw := strictValidPayloadJSON(eventType)
			payload, err := decodeStrictPayload(eventType, json.RawMessage(raw))
			if err != nil {
				t.Fatalf("decodeStrictPayload: %v", err)
			}
			gotType, ok := strictPayloadEventType(payload)
			if !ok || gotType != eventType {
				t.Fatalf("typed payload = %q/%t want %q", gotType, ok, eventType)
			}
			encoded, err := encodeStrictPayload(eventType, payload)
			if err != nil {
				t.Fatalf("encodeStrictPayload: %v", err)
			}
			allowed := strictPayloadJSONFields[eventType]
			wantFields, err := decodeStrictObject([]byte(raw), allowed...)
			if err != nil {
				t.Fatalf("want payload: %v", err)
			}
			gotFields, err := decodeStrictObject(encoded, allowed...)
			if err != nil {
				t.Fatalf("got payload: %v", err)
			}
			if !reflect.DeepEqual(wantFields, gotFields) {
				t.Fatalf("payload changed: want %v got %v", wantFields, gotFields)
			}
		})
	}
}

func TestValidAssetID(t *testing.T) {
	valid := []string{"A", "BTC", "USDT", "A-Z_0.9", strings.Repeat("A", 32)}
	for _, value := range valid {
		if !validAssetID(value) {
			t.Errorf("validAssetID(%q) = false, want true", value)
		}
	}
	invalid := []string{"", "btc", "BTC/USD", "BTC USD", "BTC:USD", "БTC", strings.Repeat("A", 33)}
	for _, value := range invalid {
		if validAssetID(value) {
			t.Errorf("validAssetID(%q) = true, want false", value)
		}
	}
}

func TestValidateStrictPayloadRejectsInvalidAssetID(t *testing.T) {
	cases := []struct {
		name      string
		eventType EventType
		mutate    func(string) string
	}{
		{"asset_created_lowercase", EventAssetCreated, func(s string) string {
			return strings.Replace(s, `"assetId":"BTC"`, `"assetId":"btc"`, 1)
		}},
		{"asset_status_changed_too_long", EventAssetStatusChanged, func(s string) string {
			return strings.Replace(s, `"assetId":"BTC"`, `"assetId":"`+strings.Repeat("A", 33)+`"`, 1)
		}},
		{"simulated_credit_invalid_char", EventSimulatedCreditApplied, func(s string) string {
			return strings.Replace(s, `"assetId":"BTC"`, `"assetId":"BTC/USD"`, 1)
		}},
		{"journal_posted_asset_lowercase", EventJournalPosted, func(s string) string {
			return strings.Replace(s, `"assetId":"BTC","journalId"`, `"assetId":"btc","journalId"`, 1)
		}},
		{"journal_posting_asset_invalid", EventJournalPosted, func(s string) string {
			return strings.Replace(s, `"assetId":"BTC","direction"`, `"assetId":"BTC:USD","direction"`, 1)
		}},
		{"reservation_created_lowercase", EventReservationCreated, func(s string) string {
			return strings.Replace(s, `"assetId":"BTC"`, `"assetId":"btc"`, 1)
		}},
		{"trade_settled_quote_lowercase", EventTradeSettled, func(s string) string {
			return strings.Replace(s, `"quoteAssetId":"USDT"`, `"quoteAssetId":"usdt"`, 1)
		}},
		{"trade_settled_base_invalid_char", EventTradeSettled, func(s string) string {
			return strings.Replace(s, `"baseAssetId":"BTC"`, `"baseAssetId":"B TC"`, 1)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := tc.mutate(strictValidPayloadJSON(tc.eventType))
			if err := validateStrictPayload(tc.eventType, json.RawMessage(payload)); err == nil {
				t.Fatal("expected invalid AssetID error")
			}
		})
	}
}

func TestStrictManagementResultAssetIDValidation(t *testing.T) {
	valid := json.RawMessage(`{"assetId":"BTC","scale":8}`)
	if _, err := decodeStrictManagementResult(ResultAssetCreated, valid); err != nil {
		t.Fatalf("valid decode: %v", err)
	}
	invalid := json.RawMessage(`{"assetId":"btc","scale":8}`)
	if _, err := decodeStrictManagementResult(ResultAssetCreated, invalid); err == nil {
		t.Fatal("expected invalid decoded assetId error")
	}
	assetID := "btc"
	scale := uint8(8)
	if _, err := encodeStrictManagementResult(ResultAssetCreated, &ManagementResult{AssetID: &assetID, Scale: &scale}); err == nil {
		t.Fatal("expected invalid encoded assetId error")
	}
	assetID = "BTC"
	if _, err := encodeStrictManagementResult(ResultAssetCreated, &ManagementResult{AssetID: &assetID, Scale: &scale}); err != nil {
		t.Fatalf("valid encode: %v", err)
	}
	if _, err := encodeStrictPayload(EventAssetCreated, &AssetCreatedPayload{
		AssetID: "btc", Scale: 8, Status: AssetActive, CreatedAt: 0,
	}); err == nil {
		t.Fatal("expected invalid encoded payload assetId error")
	}
}

func mustStrictPayloadDTO(t *testing.T, eventType EventType, raw string) EventPayload {
	t.Helper()
	payload, err := decodeStrictPayload(eventType, json.RawMessage(raw))
	if err != nil {
		t.Fatalf("decodeStrictPayload(%s): %v", eventType, err)
	}
	return payload
}

func TestValidateStrictEventScope(t *testing.T) {
	simulatedJournalJSON := strings.Replace(strictValidPayloadJSON(EventJournalPosted), `"sourceType":"ORDER_FUNDING"`, `"sourceType":"SIMULATED_CREDIT"`, 1)
	simulatedJournalJSON = strings.Replace(simulatedJournalJSON, `"reservationId":9`, `"reservationId":0`, 1)
	simulatedJournal := mustStrictPayloadDTO(t, EventJournalPosted, simulatedJournalJSON)
	orderAccepted := mustStrictPayloadDTO(t, EventOrderAccepted, strictValidPayloadJSON(EventOrderAccepted))
	accountCreated := mustStrictPayloadDTO(t, EventAccountCreated, strictValidPayloadJSON(EventAccountCreated))
	journalPosted := mustStrictPayloadDTO(t, EventJournalPosted, strictValidPayloadJSON(EventJournalPosted))
	valid := []struct {
		eventType EventType
		scope     EnvelopeScope
		market    string
		payload   EventPayload
	}{
		{EventOrderAccepted, ScopeMarket, "ETH", orderAccepted},
		{EventAccountCreated, ScopeGlobal, "", accountCreated},
		{EventJournalPosted, ScopeGlobal, "", simulatedJournal},
		{EventJournalPosted, ScopeMarket, "ETH", journalPosted},
	}
	for _, tc := range valid {
		if err := validateStrictEventScope(tc.eventType, tc.scope, tc.market, tc.payload); err != nil {
			t.Errorf("%s/%s: %v", tc.eventType, tc.scope, err)
		}
	}
	invalid := []struct {
		eventType EventType
		scope     EnvelopeScope
		market    string
		payload   EventPayload
	}{
		{EventOrderAccepted, ScopeGlobal, "", orderAccepted},
		{EventAccountCreated, ScopeMarket, "ETH", accountCreated},
		{EventJournalPosted, ScopeGlobal, "", journalPosted},
		{EventJournalPosted, ScopeMarket, "ETH", simulatedJournal},
	}
	for _, tc := range invalid {
		if err := validateStrictEventScope(tc.eventType, tc.scope, tc.market, tc.payload); err == nil {
			t.Errorf("%s/%s: expected scope error", tc.eventType, tc.scope)
		}
	}
}

func strictAllEventTypes() []EventType {
	return []EventType{
		EventOrderAccepted, EventOrderRejected, EventOrderOpened, EventTradeExecuted,
		EventOrderPartiallyFilled, EventOrderFilled, EventOrderCanceled,
		EventAccountCreated, EventAccountStatusChanged,
		EventAssetCreated, EventAssetStatusChanged,
		EventFundsModePrepared, EventFundsTradingActivated,
		EventSimulatedCreditApplied, EventJournalPosted,
		EventReservationCreated, EventReservationConsumed, EventReservationReleased,
		EventTradeSettled,
	}
}

func strictScopeForEventType(eventType EventType) (EnvelopeScope, string) {
	switch eventType {
	case EventAccountCreated, EventAccountStatusChanged,
		EventAssetCreated, EventAssetStatusChanged,
		EventFundsModePrepared, EventFundsTradingActivated,
		EventSimulatedCreditApplied:
		return ScopeGlobal, ""
	default:
		return ScopeMarket, "ETH"
	}
}

func TestEncodeStrictEventBatchAllEventTypesRoundTrip(t *testing.T) {
	eventTypes := strictAllEventTypes()
	batch := strictEventBatchDTO()
	batch.Events = make([]Event, 0, len(eventTypes))
	for i, eventType := range eventTypes {
		scope, market := strictScopeForEventType(eventType)
		batch.Events = append(batch.Events, Event{
			Type: eventType,
			Data: EventEnvelope{
				EventSequence: uint64(i + 1),
				EventType:     eventType,
				Scope:         scope,
				Market:        market,
				Timestamp:     int64(100 + i),
				Payload:       mustStrictPayloadDTO(t, eventType, strictValidPayloadJSON(eventType)),
			},
		})
	}
	batch.IdempotencyResult.EventSequenceStart = 1
	batch.IdempotencyResult.EventSequenceEnd = uint64(len(eventTypes))

	encoded, err := encodeStrictEventBatch(batch)
	if err != nil {
		t.Fatalf("encodeStrictEventBatch: %v", err)
	}
	decoded, err := decodeStrictEventBatch(encoded)
	if err != nil {
		t.Fatalf("decodeStrictEventBatch: %v", err)
	}
	if len(decoded.Events) != len(eventTypes) {
		t.Fatalf("decoded events = %d want %d", len(decoded.Events), len(eventTypes))
	}
	for i, eventType := range eventTypes {
		envelope := decoded.Events[i].Data
		if decoded.Events[i].Type != eventType || envelope.EventType != eventType {
			t.Errorf("event %d type = %s/%s want %s", i, decoded.Events[i].Type, envelope.EventType, eventType)
			continue
		}
		scope, market := strictScopeForEventType(eventType)
		if envelope.Scope != scope || envelope.Market != market {
			t.Errorf("event %s scope = %s/%q want %s/%q", eventType, envelope.Scope, envelope.Market, scope, market)
		}
		if envelope.EventSequence != uint64(i+1) || envelope.Timestamp != int64(100+i) {
			t.Errorf("event %s sequence/timestamp = %d/%d", eventType, envelope.EventSequence, envelope.Timestamp)
		}
		payloadType, ok := strictPayloadEventType(envelope.Payload)
		if !ok || payloadType != eventType {
			t.Errorf("event %s decoded payload type = %q/%t", eventType, payloadType, ok)
		}
		allowed := strictPayloadJSONFields[eventType]
		wantFields, err := decodeStrictObject([]byte(strictValidPayloadJSON(eventType)), allowed...)
		if err != nil {
			t.Fatalf("event %s want payload: %v", eventType, err)
		}
		gotPayloadJSON, err := json.Marshal(envelope.Payload)
		if err != nil {
			t.Fatalf("event %s marshal payload: %v", eventType, err)
		}
		gotFields, err := decodeStrictObject(gotPayloadJSON, allowed...)
		if err != nil {
			t.Fatalf("event %s got payload: %v", eventType, err)
		}
		if !reflect.DeepEqual(wantFields, gotFields) {
			t.Errorf("event %s payload changed: want %v got %v", eventType, wantFields, gotFields)
		}
	}
}

func strictCommandForResultKind(kind ResultKind) CommandType {
	switch kind {
	case ResultOrder:
		return CommandPlaceLimit
	case ResultAccountCreated:
		return CommandCreateAccount
	case ResultAccountStatusChanged:
		return CommandChangeAccountStatus
	case ResultAssetCreated:
		return CommandCreateAsset
	case ResultAssetStatusChanged:
		return CommandChangeAssetStatus
	case ResultCreditApplied:
		return CommandSimulatedCredit
	case ResultFundsModePrepared:
		return CommandPrepareFundsMode
	case ResultFundsTradingActivated:
		return CommandActivateFundsTrading
	default:
		return ""
	}
}

func strictManagementResultForKind(kind ResultKind) *ManagementResult {
	accountID := uint64(5)
	accountType := AccountUser
	previousAccountStatus := string(AccountActive)
	nextAccountStatus := string(AccountFrozen)
	assetID := "BTC"
	scale := uint8(8)
	previousAssetStatus := string(AssetActive)
	nextAssetStatus := string(AssetDisabled)
	creditID := uint64(6)
	journalID := uint64(7)
	amount := int64(100)
	controlVersion := uint64(1)
	configHash := [32]byte{}
	configHash[0] = 2
	enabled := true
	tradingEnabled := kind == ResultFundsTradingActivated
	switch kind {
	case ResultAccountCreated:
		return &ManagementResult{AccountID: &accountID, AccountType: &accountType}
	case ResultAccountStatusChanged:
		return &ManagementResult{AccountID: &accountID, PreviousStatus: &previousAccountStatus, NewStatus: &nextAccountStatus}
	case ResultAssetCreated:
		return &ManagementResult{AssetID: &assetID, Scale: &scale}
	case ResultAssetStatusChanged:
		return &ManagementResult{AssetID: &assetID, PreviousStatus: &previousAssetStatus, NewStatus: &nextAssetStatus}
	case ResultCreditApplied:
		return &ManagementResult{
			CreditID: &creditID, JournalID: &journalID, AccountID: &accountID,
			AssetID: &assetID, Amount: &amount,
		}
	case ResultFundsModePrepared, ResultFundsTradingActivated:
		return &ManagementResult{
			ControlVersion: &controlVersion, ConfigHash: &configHash,
			FundsModeEnabled: &enabled, FundsTradingEnabled: &tradingEnabled,
		}
	default:
		return nil
	}
}

func TestStrictResultUnionAllKindsRoundTrip(t *testing.T) {
	kinds := []ResultKind{
		ResultOrder,
		ResultAccountCreated,
		ResultAccountStatusChanged,
		ResultAssetCreated,
		ResultAssetStatusChanged,
		ResultCreditApplied,
		ResultFundsModePrepared,
		ResultFundsTradingActivated,
	}
	for _, kind := range kinds {
		t.Run(string(kind), func(t *testing.T) {
			batch := strictManagementBatchDTO()
			command := strictCommandForResultKind(kind)
			requestID := "req-" + string(kind)
			key := "key-" + string(kind)
			batch.RequestID = requestID
			batch.IdempotencyKey = &key
			batch.IdempotencyResult.Key = key
			batch.CommandType = command
			batch.IdempotencyResult.Scope = command
			batch.IdempotencyResult.ResultKind = kind
			batch.IdempotencyResult.OrderID = nil
			batch.IdempotencyResult.MatchesSummary = nil
			batch.IdempotencyResult.ManagementResult = nil
			if kind == ResultOrder {
				orderID := uint64(7)
				matches := []MatchSummary{{MakerOrderID: 3, Price: 10000, Size: 2}}
				batch.IdempotencyResult.OrderID = &orderID
				batch.IdempotencyResult.MatchesSummary = &matches
			} else {
				batch.IdempotencyResult.ManagementResult = strictManagementResultForKind(kind)
			}
			encoded, err := encodeStrictEventBatch(batch)
			if err != nil {
				t.Fatalf("encodeStrictEventBatch: %v", err)
			}
			decoded, err := decodeStrictEventBatch(encoded)
			if err != nil {
				t.Fatalf("decodeStrictEventBatch: %v", err)
			}
			if decoded.IdempotencyResult.ResultKind != kind {
				t.Fatalf("resultKind = %s want %s", decoded.IdempotencyResult.ResultKind, kind)
			}
			if decoded.RequestID != requestID || decoded.IdempotencyKey == nil || *decoded.IdempotencyKey != key {
				t.Fatalf("request/idempotency pair = %q/%v", decoded.RequestID, decoded.IdempotencyKey)
			}
			if decoded.IdempotencyResult.Key != key || decoded.IdempotencyResult.Scope != command {
				t.Fatalf("idempotency result identity = %q/%s", decoded.IdempotencyResult.Key, decoded.IdempotencyResult.Scope)
			}
			emptyRequest := batch
			emptyRequest.RequestID = ""
			if _, err := encodeStrictEventBatch(emptyRequest); err == nil {
				t.Fatal("empty requestId accepted")
			}
			nilKey := batch
			nilKey.IdempotencyKey = nil
			if _, err := encodeStrictEventBatch(nilKey); err == nil {
				t.Fatal("missing idempotencyKey accepted")
			}
			if kind == ResultOrder {
				if decoded.IdempotencyResult.OrderID == nil || *decoded.IdempotencyResult.OrderID != 7 {
					t.Fatalf("orderId = %v", decoded.IdempotencyResult.OrderID)
				}
				if decoded.IdempotencyResult.MatchesSummary == nil || len(*decoded.IdempotencyResult.MatchesSummary) != 1 {
					t.Fatalf("matchesSummary = %v", decoded.IdempotencyResult.MatchesSummary)
				}
				if decoded.IdempotencyResult.ManagementResult != nil {
					t.Fatal("managementResult present for ORDER")
				}
				return
			}
			if decoded.IdempotencyResult.OrderID != nil || decoded.IdempotencyResult.MatchesSummary != nil {
				t.Fatal("ORDER fields present for management result")
			}
			if decoded.IdempotencyResult.ManagementResult == nil {
				t.Fatal("managementResult missing")
			}
			want, _ := json.Marshal(strictManagementResultForKind(kind))
			got, _ := json.Marshal(decoded.IdempotencyResult.ManagementResult)
			if !reflect.DeepEqual(want, got) {
				t.Fatalf("managementResult = %s want %s", got, want)
			}
		})
	}
}

func TestEncodeStrictOrderResultMatchesSummaryMustBeArray(t *testing.T) {
	encoded, err := encodeStrictEventBatch(strictEventBatchDTO())
	if err != nil {
		t.Fatalf("encodeStrictEventBatch: %v", err)
	}
	topFields, err := decodeStrictObject(encoded, eventBatchJSONFields...)
	if err != nil {
		t.Fatalf("decodeStrictObject top: %v", err)
	}
	idemFields, err := decodeStrictObject(topFields["idempotencyResult"], idempotencyResultJSONFields...)
	if err != nil {
		t.Fatalf("decodeStrictObject idempotencyResult: %v", err)
	}
	matches := strings.TrimSpace(string(idemFields["matchesSummary"]))
	if !strings.HasPrefix(matches, "[") {
		t.Fatalf("matchesSummary is not an array: %s", matches)
	}
	nullMatches := strings.Replace(strictBatchJSON(), `"matchesSummary":[]`, `"matchesSummary":null`, 1)
	if _, err := decodeStrictEventBatch([]byte(nullMatches)); err == nil {
		t.Fatal("expected null matchesSummary error")
	}
}
