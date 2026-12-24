package wal

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"reflect"
	"strings"
	"testing"
)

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
		{"empty_events", func(b *EventBatch) { b.Events = nil }},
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

func strictEventPayloadWithClientOrderID(t *testing.T, eventType EventType, value string, tradeField string) EventPayload {
	t.Helper()
	payload, err := decodeStrictPayload(eventType, json.RawMessage(strictValidPayloadJSON(eventType)))
	if err != nil {
		t.Fatalf("decodeStrictPayload(%s): %v", eventType, err)
	}
	switch p := payload.(type) {
	case *OrderAcceptedPayload:
		p.ClientOrderID = value
	case *OrderRejectedPayload:
		p.ClientOrderID = value
	case *OrderOpenedPayload:
		p.ClientOrderID = value
	case *TradeExecutedPayload:
		if tradeField == "maker" {
			p.MakerClientOrderID = value
		} else {
			p.TakerClientOrderID = value
		}
	case *OrderPartiallyFilledPayload:
		p.ClientOrderID = value
	case *OrderFilledPayload:
		p.ClientOrderID = value
	case *OrderCanceledPayload:
		p.ClientOrderID = value
	default:
		t.Fatalf("unexpected payload type %T", payload)
	}
	return payload
}

func assertStrictPayloadClientOrderID(t *testing.T, eventType EventType, payload EventPayload, want, tradeField string) {
	t.Helper()
	switch p := payload.(type) {
	case *OrderAcceptedPayload:
		if p.ClientOrderID != want {
			t.Fatalf("%s clientOrderId = %q want %q", eventType, p.ClientOrderID, want)
		}
	case *OrderRejectedPayload:
		if p.ClientOrderID != want {
			t.Fatalf("%s clientOrderId = %q want %q", eventType, p.ClientOrderID, want)
		}
	case *OrderOpenedPayload:
		if p.ClientOrderID != want {
			t.Fatalf("%s clientOrderId = %q want %q", eventType, p.ClientOrderID, want)
		}
	case *TradeExecutedPayload:
		if tradeField == "maker" {
			if p.MakerClientOrderID != want {
				t.Fatalf("%s makerClientOrderId = %q want %q", eventType, p.MakerClientOrderID, want)
			}
		} else if p.TakerClientOrderID != want {
			t.Fatalf("%s takerClientOrderId = %q want %q", eventType, p.TakerClientOrderID, want)
		}
	case *OrderPartiallyFilledPayload:
		if p.ClientOrderID != want {
			t.Fatalf("%s clientOrderId = %q want %q", eventType, p.ClientOrderID, want)
		}
	case *OrderFilledPayload:
		if p.ClientOrderID != want {
			t.Fatalf("%s clientOrderId = %q want %q", eventType, p.ClientOrderID, want)
		}
	case *OrderCanceledPayload:
		if p.ClientOrderID != want {
			t.Fatalf("%s clientOrderId = %q want %q", eventType, p.ClientOrderID, want)
		}
	default:
		t.Fatalf("unexpected payload type %T", payload)
	}
}

func TestStrictClientOrderIDValidation(t *testing.T) {
	cases := []struct {
		name       string
		eventType  EventType
		tradeField string
	}{
		{"order_accepted", EventOrderAccepted, ""},
		{"order_rejected", EventOrderRejected, ""},
		{"order_opened", EventOrderOpened, ""},
		{"trade_executed_taker", EventTradeExecuted, "taker"},
		{"trade_executed_maker", EventTradeExecuted, "maker"},
		{"order_partially_filled", EventOrderPartiallyFilled, ""},
		{"order_filled", EventOrderFilled, ""},
		{"order_canceled", EventOrderCanceled, ""},
	}
	validValues := []string{"a", strings.Repeat("a", 64), "!~"}
	invalidValues := []string{"", strings.Repeat("a", 65), "a b", "\x00", "\n", "\x7f", "中"}
	const marker = "VALID-CID"
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			makeBatch := func(payload EventPayload) EventBatch {
				batch := strictEventBatchDTO()
				batch.Events = []Event{{
					Type: tc.eventType,
					Data: EventEnvelope{
						EventSequence: 1, EventType: tc.eventType, Scope: ScopeMarket,
						Market: "ETH", Timestamp: 100, Payload: payload,
					},
				}}
				return batch
			}
			for _, valid := range validValues {
				payload := strictEventPayloadWithClientOrderID(t, tc.eventType, valid, tc.tradeField)
				encoded, err := encodeStrictEventBatch(makeBatch(payload))
				if err != nil {
					t.Fatalf("encode valid %q: %v", valid, err)
				}
				decoded, err := decodeStrictEventBatch(encoded)
				if err != nil {
					t.Fatalf("decode valid %q: %v", valid, err)
				}
				assertStrictPayloadClientOrderID(t, tc.eventType, decoded.Events[0].Data.Payload, valid, tc.tradeField)
			}
			markerPayload := strictEventPayloadWithClientOrderID(t, tc.eventType, marker, tc.tradeField)
			markerEncoded, err := encodeStrictEventBatch(makeBatch(markerPayload))
			if err != nil {
				t.Fatalf("encode marker: %v", err)
			}
			for _, invalid := range invalidValues {
				payload := strictEventPayloadWithClientOrderID(t, tc.eventType, invalid, tc.tradeField)
				if _, err := encodeStrictEventBatch(makeBatch(payload)); !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("encode invalid %q error = %v, want ErrInvalidPayload", invalid, err)
				}
				quoted, err := json.Marshal(invalid)
				if err != nil {
					t.Fatal(err)
				}
				mutated := strings.Replace(string(markerEncoded), `"`+marker+`"`, string(quoted), 1)
				if mutated == string(markerEncoded) {
					t.Fatalf("decode mutation did not apply for %q", invalid)
				}
				if _, err := decodeStrictEventBatch([]byte(mutated)); !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("decode invalid %q error = %v, want ErrInvalidPayload", invalid, err)
				}
			}
		})
	}
}

// TestStage36FZ01StrictSchemaCodecRoundTrip verifies the FZ-01 strict
// single-schema codec: all 19 payload types, event envelopes and a complete
// EventBatch round-trip deterministically, >2^53 fixed-point integers and the
// permanent idempotency result survive byte-exact encoding, and strict decode
// rejects unknown/missing/null/duplicate/wrong-type/invalid-enum/overflow/
// negative/decimal violations with typed errors. It prevents schema drift or
// silent acceptance of ambiguous/legacy-shaped payloads.
func TestStage36FZ01StrictSchemaCodecRoundTrip(t *testing.T) {
	t.Run("all_19_payload_types_batch_and_envelope_round_trip", func(t *testing.T) {
		eventTypes := strictAllEventTypes()
		if len(strictPayloadJSONFields) != 19 || len(eventTypes) != 19 {
			t.Fatalf("payload schema count = %d events = %d, want 19", len(strictPayloadJSONFields), len(eventTypes))
		}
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
		reencoded, err := encodeStrictEventBatch(decoded)
		if err != nil {
			t.Fatalf("re-encodeStrictEventBatch: %v", err)
		}
		if !bytes.Equal(encoded, reencoded) {
			t.Fatal("strict batch encoding is not deterministic after round trip")
		}
		if len(decoded.Events) != len(eventTypes) {
			t.Fatalf("decoded events = %d, want %d", len(decoded.Events), len(eventTypes))
		}
		for i, eventType := range eventTypes {
			event := decoded.Events[i]
			if event.Type != eventType || event.Data.EventType != eventType {
				t.Fatalf("event %d type = %s/%s, want %s", i, event.Type, event.Data.EventType, eventType)
			}
			scope, market := strictScopeForEventType(eventType)
			if event.Data.Scope != scope || event.Data.Market != market {
				t.Fatalf("event %s scope/market = %s/%q, want %s/%q", eventType, event.Data.Scope, event.Data.Market, scope, market)
			}
			if event.Data.EventSequence != uint64(i+1) || event.Data.Timestamp != int64(100+i) {
				t.Fatalf("event %s sequence/timestamp = %d/%d", eventType, event.Data.EventSequence, event.Data.Timestamp)
			}
			gotType, ok := strictPayloadEventType(event.Data.Payload)
			if !ok || gotType != eventType {
				t.Fatalf("event %s decoded payload type = %q/%t", eventType, gotType, ok)
			}
			allowed := strictPayloadJSONFields[eventType]
			wantFields, err := decodeStrictObject([]byte(strictValidPayloadJSON(eventType)), allowed...)
			if err != nil {
				t.Fatalf("event %s want payload: %v", eventType, err)
			}
			gotJSON, err := json.Marshal(event.Data.Payload)
			if err != nil {
				t.Fatalf("event %s marshal payload: %v", eventType, err)
			}
			gotFields, err := decodeStrictObject(gotJSON, allowed...)
			if err != nil {
				t.Fatalf("event %s got payload: %v", eventType, err)
			}
			if !reflect.DeepEqual(wantFields, gotFields) {
				t.Fatalf("event %s payload changed: want %v got %v", eventType, wantFields, gotFields)
			}
		}
	})

	t.Run("preserves_large_fixed_point_integers", func(t *testing.T) {
		batch := strictEventBatchDTO()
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
		matches := []MatchSummary{{MakerOrderID: 9007199254741001, Price: 9007199254740993, Size: 9007199254740995}}
		batch.IdempotencyResult.MatchesSummary = &matches

		encoded, err := encodeStrictEventBatch(batch)
		if err != nil {
			t.Fatalf("encodeStrictEventBatch: %v", err)
		}
		if !bytes.Contains(encoded, []byte("9007199254740993")) || !bytes.Contains(encoded, []byte("9007199254740995")) {
			t.Fatalf("encoded payload lost exact integers: %s", encoded)
		}
		decoded, err := decodeStrictEventBatch(encoded)
		if err != nil {
			t.Fatalf("decodeStrictEventBatch: %v", err)
		}
		accepted, ok := decoded.Events[0].Data.Payload.(*OrderAcceptedPayload)
		if !ok {
			t.Fatalf("payload type = %T", decoded.Events[0].Data.Payload)
		}
		if accepted.Price != 9007199254740993 || accepted.OriginalSize != 9007199254740995 ||
			accepted.OrderID != 9007199254740997 || accepted.ReservationID != 9007199254740999 {
			t.Fatalf("fixed-point values changed: %+v", accepted)
		}
		if decoded.IdempotencyResult == nil || decoded.IdempotencyResult.OrderID == nil ||
			*decoded.IdempotencyResult.OrderID != 9007199254740997 {
			t.Fatalf("idempotency OrderID lost: %+v", decoded.IdempotencyResult)
		}
		if decoded.IdempotencyResult.MatchesSummary == nil || len(*decoded.IdempotencyResult.MatchesSummary) != 1 ||
			(*decoded.IdempotencyResult.MatchesSummary)[0].Price != 9007199254740993 {
			t.Fatalf("MatchesSummary lost precision: %+v", decoded.IdempotencyResult.MatchesSummary)
		}
		if decoded.IdempotencyResult.ExpiresAt != nil || decoded.IdempotencyResult.RetentionPolicy != RetentionPolicyPermanent {
			t.Fatalf("idempotency retention changed: %+v", decoded.IdempotencyResult)
		}
	})

	t.Run("rejects_strict_schema_violations", func(t *testing.T) {
		cases := []struct {
			name  string
			input string
			want  error
		}{
			{"unknown_field", strings.Replace(strictBatchJSON(), `{"walSequence":1`, `{"unknown":1,"walSequence":1`, 1), ErrUnknownJSONField},
			{"missing_field", strings.Replace(strictBatchJSON(), `"requestId":"req-1",`, "", 1), ErrInvalidPayload},
			{"null_integer", strings.Replace(strictBatchJSON(), `"walSequence":1,`, `"walSequence":null,`, 1), ErrInvalidJSONInteger},
			{"duplicate_field", strings.Replace(strictBatchJSON(), `"walSequence":1,`, `"walSequence":1,"walSequence":1,`, 1), ErrDuplicateJSONField},
			{"wrong_type", strings.Replace(strictBatchJSON(), `"commandType":"PLACE_LIMIT"`, `"commandType":7`, 1), ErrInvalidPayload},
			{"invalid_enum", strings.Replace(strictBatchJSON(), `"commandType":"PLACE_LIMIT"`, `"commandType":"UNKNOWN"`, 1), ErrInvalidPayload},
			{"empty_events", `{"walSequence":1,"commandSequence":2,"commandType":"PLACE_LIMIT","requestId":"req-1","idempotencyKey":"key-1","events":[],"createdAt":100,"idempotencyResult":null,"accountVersionChanges":[]}`, ErrInvalidPayload},
			{"malformed_json", `{"walSequence":1`, ErrInvalidPayload},
			{"uint64_overflow", strings.Replace(strictBatchJSON(), `"walSequence":1,`, `"walSequence":18446744073709551616,`, 1), ErrInvalidJSONInteger},
			{"decimal_integer", strings.Replace(strictBatchJSON(), `"walSequence":1,`, `"walSequence":1.0,`, 1), ErrInvalidJSONInteger},
			{"negative_created_at", strings.Replace(strictBatchJSON(), `"createdAt":100,`, `"createdAt":-1,`, 1), ErrInvalidPayload},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if tc.input == strictBatchJSON() {
					t.Fatal("fixture mutation did not apply")
				}
				if _, err := decodeStrictEventBatch([]byte(tc.input)); !errors.Is(err, tc.want) {
					t.Fatalf("error = %v, want %v", err, tc.want)
				}
			})
		}
	})
}

// TestStage36FZ01IdentifierLimitsRejected verifies identifier bounds and
// visible-ASCII (0x21..0x7E) validation on both strict encode and strict
// decode paths: clientId 1..64, requestId/idempotencyKey/key 1..128,
// clientOrderId 1..64, boundary '!'/'~' accepted, and empty/over-limit/
// whitespace/control/DEL/non-ASCII rejected with ErrInvalidPayload. It prevents
// accepting ambiguous identifiers or bypassing limits on one codec direction.
func TestStage36FZ01IdentifierLimitsRejected(t *testing.T) {
	type identifierField struct {
		name           string
		jsonName       string
		maxLen         int
		decodeTarget   string
		pairedTarget   string
		pairedJSONName string
		mutate         func(*EventBatch, string)
		read           func(*EventBatch) string
	}
	fields := []identifierField{
		{
			name:         "client_id",
			jsonName:     "clientId",
			maxLen:       64,
			decodeTarget: `"clientId":"client-1"`,
			mutate:       func(b *EventBatch, v string) { b.IdempotencyResult.ClientID = v },
			read:         func(b *EventBatch) string { return b.IdempotencyResult.ClientID },
		},
		{
			name:         "request_id",
			jsonName:     "requestId",
			maxLen:       128,
			decodeTarget: `"requestId":"req-1"`,
			mutate:       func(b *EventBatch, v string) { b.RequestID = v },
			read:         func(b *EventBatch) string { return b.RequestID },
		},
		{
			name:           "idempotency_key",
			jsonName:       "idempotencyKey",
			maxLen:         128,
			decodeTarget:   `"idempotencyKey":"key-1"`,
			pairedTarget:   `"key":"key-1"`,
			pairedJSONName: "key",
			mutate: func(b *EventBatch, v string) {
				b.IdempotencyKey = &v
				b.IdempotencyResult.Key = v
			},
			read: func(b *EventBatch) string {
				if b.IdempotencyKey == nil {
					return ""
				}
				return *b.IdempotencyKey
			},
		},
		{
			name:           "key",
			jsonName:       "key",
			maxLen:         128,
			decodeTarget:   `"key":"key-1"`,
			pairedTarget:   `"idempotencyKey":"key-1"`,
			pairedJSONName: "idempotencyKey",
			mutate: func(b *EventBatch, v string) {
				b.IdempotencyKey = &v
				b.IdempotencyResult.Key = v
			},
			read: func(b *EventBatch) string { return b.IdempotencyResult.Key },
		},
		{
			name:         "client_order_id",
			jsonName:     "clientOrderId",
			maxLen:       64,
			decodeTarget: `"clientOrderId":"client-1"`,
			mutate: func(b *EventBatch, v string) {
				b.Events[0].Data.Payload.(*OrderAcceptedPayload).ClientOrderID = v
			},
			read: func(b *EventBatch) string {
				return b.Events[0].Data.Payload.(*OrderAcceptedPayload).ClientOrderID
			},
		},
	}

	t.Run("accepts_visible_ascii_boundaries", func(t *testing.T) {
		for _, field := range fields {
			validValues := []string{"!", "~", "!~", strings.Repeat("a", field.maxLen)}
			for i, value := range validValues {
				batch := strictEventBatchDTO()
				field.mutate(&batch, value)
				encoded, err := encodeStrictEventBatch(batch)
				if err != nil {
					t.Fatalf("%s valid[%d] len=%d encode: %v", field.name, i, len(value), err)
				}
				decoded, err := decodeStrictEventBatch(encoded)
				if err != nil {
					t.Fatalf("%s valid[%d] len=%d decode: %v", field.name, i, len(value), err)
				}
				if got := field.read(&decoded); got != value {
					t.Fatalf("%s round-trip = %q want %q", field.name, got, value)
				}
				quoted, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				mutated := strings.Replace(strictBatchJSON(), field.decodeTarget, `"`+field.jsonName+`":`+string(quoted), 1)
				if field.pairedTarget != "" {
					mutated = strings.Replace(mutated, field.pairedTarget, `"`+field.pairedJSONName+`":`+string(quoted), 1)
				}
				if mutated == strictBatchJSON() {
					t.Fatalf("%s decode mutation did not apply", field.name)
				}
				decodedFromJSON, err := decodeStrictEventBatch([]byte(mutated))
				if err != nil {
					t.Fatalf("%s valid[%d] decode from JSON: %v", field.name, i, err)
				}
				if got := field.read(&decodedFromJSON); got != value {
					t.Fatalf("%s decode from JSON = %q want %q", field.name, got, value)
				}
			}
		}
	})

	t.Run("rejects_invalid_lengths_and_characters", func(t *testing.T) {
		for _, field := range fields {
			invalidValues := []struct {
				name  string
				value string
			}{
				{"empty", ""},
				{"over_max", strings.Repeat("a", field.maxLen+1)},
				{"space", "a b"},
				{"newline", "a\nb"},
				{"del_0x7f", "a\x7fb"},
				{"non_ascii", "中"},
			}
			for _, tc := range invalidValues {
				t.Run(field.name+"/"+tc.name, func(t *testing.T) {
					batch := strictEventBatchDTO()
					field.mutate(&batch, tc.value)
					if _, err := encodeStrictEventBatch(batch); !errors.Is(err, ErrInvalidPayload) {
						t.Fatalf("encode error = %v, want %v", err, ErrInvalidPayload)
					}
					quoted, err := json.Marshal(tc.value)
					if err != nil {
						t.Fatal(err)
					}
					mutated := strings.Replace(strictBatchJSON(), field.decodeTarget, `"`+field.jsonName+`":`+string(quoted), 1)
					if mutated == strictBatchJSON() {
						t.Fatal("decode mutation did not apply")
					}
					if _, err := decodeStrictEventBatch([]byte(mutated)); !errors.Is(err, ErrInvalidPayload) {
						t.Fatalf("decode error = %v, want %v", err, ErrInvalidPayload)
					}
				})
			}
		}
	})

	t.Run("valid_client_order_id_helper", func(t *testing.T) {
		for _, value := range []string{"!", "~", "a", strings.Repeat("a", MaxClientOrderIDLength)} {
			if !ValidClientOrderID(value) {
				t.Errorf("ValidClientOrderID(%q) = false, want true", value)
			}
		}
		for _, value := range []string{"", strings.Repeat("a", MaxClientOrderIDLength+1), "a b", "a\x7fb", "中"} {
			if ValidClientOrderID(value) {
				t.Errorf("ValidClientOrderID(%q) = true, want false", value)
			}
		}
	})
}

// TestStage36FZ08ZeroValuePreservation verifies FZ-08 strict codec separates
// absent, null and explicit zero values: zero settlement/reservation fields
// round-trip as explicit JSON 0 (not omitted), while missing, null, negative
// or illegally non-zero values are rejected. It guards against zero-value
// omission ambiguity in WAL encoding and decoding.
func TestStage36FZ08ZeroValuePreservation(t *testing.T) {
	t.Run("trade_settled_explicit_zero_round_trip", func(t *testing.T) {
		raw := strictValidPayloadJSON(EventTradeSettled)
		payload, err := decodeStrictPayload(EventTradeSettled, json.RawMessage(raw))
		if err != nil {
			t.Fatalf("decodeStrictPayload: %v", err)
		}
		settled, ok := payload.(*TradeSettledPayload)
		if !ok {
			t.Fatalf("payload type = %T", payload)
		}
		if settled.BuyerReleasedQuote != 0 || settled.SellerBaseReleased != 0 {
			t.Fatalf("zero values not decoded: %+v", settled)
		}
		encoded, err := encodeStrictPayload(EventTradeSettled, settled)
		if err != nil {
			t.Fatalf("encodeStrictPayload: %v", err)
		}
		fields, err := decodeStrictObject(encoded, strictPayloadJSONFields[EventTradeSettled]...)
		if err != nil {
			t.Fatalf("decodeStrictObject: %v", err)
		}
		for _, name := range []string{"buyerReleasedQuote", "sellerBaseReleased"} {
			value, ok := fields[name]
			if !ok {
				t.Fatalf("explicit zero field %s omitted from encoded payload: %s", name, encoded)
			}
			if string(bytes.TrimSpace(value)) != "0" {
				t.Fatalf("field %s = %s, want explicit 0", name, value)
			}
		}
		roundTripped, err := decodeStrictPayload(EventTradeSettled, encoded)
		if err != nil {
			t.Fatalf("re-decode: %v", err)
		}
		if !reflect.DeepEqual(settled, roundTripped) {
			t.Fatalf("round-trip changed zero fields: want %+v got %+v", settled, roundTripped)
		}
	})

	t.Run("reservation_created_explicit_zero_round_trip", func(t *testing.T) {
		raw := strictValidPayloadJSON(EventReservationCreated)
		payload, err := decodeStrictPayload(EventReservationCreated, json.RawMessage(raw))
		if err != nil {
			t.Fatalf("decodeStrictPayload: %v", err)
		}
		created := payload.(*ReservationCreatedPayload)
		if created.ConsumedAmount != 0 || created.ReleasedAmount != 0 {
			t.Fatalf("zero values not decoded: %+v", created)
		}
		encoded, err := encodeStrictPayload(EventReservationCreated, created)
		if err != nil {
			t.Fatalf("encodeStrictPayload: %v", err)
		}
		fields, err := decodeStrictObject(encoded, strictPayloadJSONFields[EventReservationCreated]...)
		if err != nil {
			t.Fatalf("decodeStrictObject: %v", err)
		}
		for _, name := range []string{"consumedAmount", "releasedAmount"} {
			value, ok := fields[name]
			if !ok || string(bytes.TrimSpace(value)) != "0" {
				t.Fatalf("explicit zero field %s missing or changed: %s", name, encoded)
			}
		}
	})

	t.Run("rejects_missing_null_negative_and_non_zero_values", func(t *testing.T) {
		tradeRaw := strictValidPayloadJSON(EventTradeSettled)
		createdRaw := strictValidPayloadJSON(EventReservationCreated)
		cases := []struct {
			name      string
			eventType EventType
			input     string
		}{
			{"buyer_released_missing", EventTradeSettled, strings.Replace(tradeRaw, `"buyerReleasedQuote":0,`, ``, 1)},
			{"buyer_released_null", EventTradeSettled, strings.Replace(tradeRaw, `"buyerReleasedQuote":0`, `"buyerReleasedQuote":null`, 1)},
			{"buyer_released_negative", EventTradeSettled, strings.Replace(tradeRaw, `"buyerReleasedQuote":0`, `"buyerReleasedQuote":-1`, 1)},
			{"seller_released_missing", EventTradeSettled, strings.Replace(tradeRaw, `,"sellerBaseReleased":0`, ``, 1)},
			{"seller_released_null", EventTradeSettled, strings.Replace(tradeRaw, `"sellerBaseReleased":0`, `"sellerBaseReleased":null`, 1)},
			{"seller_released_non_zero", EventTradeSettled, strings.Replace(tradeRaw, `"sellerBaseReleased":0`, `"sellerBaseReleased":1`, 1)},
			{"consumed_missing", EventReservationCreated, strings.Replace(createdRaw, `"consumedAmount":0,`, ``, 1)},
			{"consumed_null", EventReservationCreated, strings.Replace(createdRaw, `"consumedAmount":0`, `"consumedAmount":null`, 1)},
			{"released_missing", EventReservationCreated, strings.Replace(createdRaw, `,"releasedAmount":0`, ``, 1)},
			{"released_null", EventReservationCreated, strings.Replace(createdRaw, `"releasedAmount":0`, `"releasedAmount":null`, 1)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if tc.input == strictValidPayloadJSON(tc.eventType) {
					t.Fatal("fixture mutation did not apply")
				}
				if err := validateStrictPayload(tc.eventType, json.RawMessage(tc.input)); err == nil {
					t.Fatal("expected strict payload rejection")
				}
				if _, err := decodeStrictPayload(tc.eventType, json.RawMessage(tc.input)); err == nil {
					t.Fatal("expected strict payload decode rejection")
				}
			})
		}
		// A positive buyer price-improvement release remains valid.
		positive := strings.Replace(tradeRaw, `"buyerReleasedQuote":0`, `"buyerReleasedQuote":5`, 1)
		if err := validateStrictPayload(EventTradeSettled, json.RawMessage(positive)); err != nil {
			t.Fatalf("positive buyerReleasedQuote rejected: %v", err)
		}
	})

	t.Run("batch_round_trip_preserves_explicit_zero", func(t *testing.T) {
		payload, err := decodeStrictPayload(EventTradeSettled, json.RawMessage(strictValidPayloadJSON(EventTradeSettled)))
		if err != nil {
			t.Fatalf("decode payload: %v", err)
		}
		batch := strictEventBatchDTO()
		batch.Events = []Event{{
			Type: EventTradeSettled,
			Data: EventEnvelope{
				EventSequence: 1, EventType: EventTradeSettled, Scope: ScopeMarket, Market: "BTCUSDT",
				Timestamp: 100, Payload: payload,
			},
		}}
		batch.IdempotencyResult.EventSequenceStart = 1
		batch.IdempotencyResult.EventSequenceEnd = 1
		encoded, err := encodeStrictEventBatch(batch)
		if err != nil {
			t.Fatalf("encodeStrictEventBatch: %v", err)
		}
		if !bytes.Contains(encoded, []byte(`"buyerReleasedQuote":0`)) ||
			!bytes.Contains(encoded, []byte(`"sellerBaseReleased":0`)) {
			t.Fatalf("batch encoding lost explicit zero fields: %s", encoded)
		}
		decoded, err := decodeStrictEventBatch(encoded)
		if err != nil {
			t.Fatalf("decodeStrictEventBatch: %v", err)
		}
		settled := decoded.Events[0].Data.Payload.(*TradeSettledPayload)
		if settled.BuyerReleasedQuote != 0 || settled.SellerBaseReleased != 0 {
			t.Fatalf("decoded batch zero fields changed: %+v", settled)
		}
	})
}

// TestStage36FZ04ResultSequenceHashMatch verifies the strict codec half of
// FZ-04: every ResultKind round-trips only its own Union branch, WAL/Command
// sequence and RequestHash values are preserved and mismatches rejected, and
// unknown/mismatched scope/resultKind or injected non-applicable branch fields
// fail strict encoding or decoding.
func TestStage36FZ04ResultSequenceHashMatch(t *testing.T) {
	kinds := []ResultKind{
		ResultOrder, ResultAccountCreated, ResultAccountStatusChanged,
		ResultAssetCreated, ResultAssetStatusChanged, ResultCreditApplied,
		ResultFundsModePrepared, ResultFundsTradingActivated,
	}
	for _, kind := range kinds {
		t.Run(string(kind), func(t *testing.T) {
			batch := strictManagementBatchDTO()
			command := strictCommandForResultKind(kind)
			batch.CommandType = command
			batch.IdempotencyResult.Scope = command
			batch.IdempotencyResult.ResultKind = kind
			batch.IdempotencyResult.OrderID = nil
			batch.IdempotencyResult.MatchesSummary = nil
			batch.IdempotencyResult.ManagementResult = nil
			hash := [32]byte{}
			for i := range hash {
				hash[i] = byte(i + 1)
			}
			batch.IdempotencyResult.RequestHash = hash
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
			if decoded.IdempotencyResult.ResultKind != kind ||
				decoded.IdempotencyResult.RequestHash != hash ||
				decoded.IdempotencyResult.WALSequence != batch.WALSequence ||
				decoded.IdempotencyResult.CommandSequence != batch.CommandSequence {
				t.Fatalf("result metadata changed: %+v", decoded.IdempotencyResult)
			}
			if kind == ResultOrder {
				if decoded.IdempotencyResult.OrderID == nil || *decoded.IdempotencyResult.OrderID != 7 ||
					decoded.IdempotencyResult.MatchesSummary == nil ||
					decoded.IdempotencyResult.ManagementResult != nil {
					t.Fatalf("ORDER union changed: %+v", decoded.IdempotencyResult)
				}
			} else if decoded.IdempotencyResult.ManagementResult == nil ||
				decoded.IdempotencyResult.OrderID != nil || decoded.IdempotencyResult.MatchesSummary != nil {
				t.Fatalf("management union changed: %+v", decoded.IdempotencyResult)
			}
		})
	}

	t.Run("encode_rejects_sequence_and_branch_mismatch", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func(*EventBatch)
		}{
			{"wal_sequence_mismatch", func(b *EventBatch) { b.IdempotencyResult.WALSequence++ }},
			{"command_sequence_mismatch", func(b *EventBatch) { b.IdempotencyResult.CommandSequence++ }},
			{"scope_mismatch", func(b *EventBatch) { b.IdempotencyResult.Scope = CommandCancel }},
			{"result_kind_mismatch", func(b *EventBatch) { b.IdempotencyResult.ResultKind = ResultAccountCreated }},
			{"order_id_missing", func(b *EventBatch) { b.IdempotencyResult.OrderID = nil }},
			{"matches_missing", func(b *EventBatch) { b.IdempotencyResult.MatchesSummary = nil }},
			{"order_management_present", func(b *EventBatch) {
				id := uint64(5)
				typ := AccountUser
				b.IdempotencyResult.ManagementResult = &ManagementResult{AccountID: &id, AccountType: &typ}
			}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				zero := uint64(0)
				_ = zero
				batch := strictEventBatchDTO()
				if batch.IdempotencyResult.OrderID != nil {
					id := *batch.IdempotencyResult.OrderID
					batch.IdempotencyResult.OrderID = &id
				}
				tc.mutate(&batch)
				if _, err := encodeStrictEventBatch(batch); !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("error = %v, want ErrInvalidPayload", err)
				}
			})
		}
		mgmtCases := []struct {
			name   string
			mutate func(*EventBatch)
		}{
			{"management_order_id_present", func(b *EventBatch) {
				id := uint64(7)
				b.IdempotencyResult.OrderID = &id
			}},
			{"management_matches_present", func(b *EventBatch) {
				matches := []MatchSummary{}
				b.IdempotencyResult.MatchesSummary = &matches
			}},
			{"management_extra_branch", func(b *EventBatch) {
				scale := uint8(2)
				b.IdempotencyResult.ManagementResult.Scale = &scale
			}},
		}
		for _, tc := range mgmtCases {
			t.Run(tc.name, func(t *testing.T) {
				batch := strictManagementBatchDTO()
				tc.mutate(&batch)
				if _, err := encodeStrictEventBatch(batch); !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("error = %v, want ErrInvalidPayload", err)
				}
			})
		}
	})

	t.Run("decode_rejects_unknown_or_mismatched_json", func(t *testing.T) {
		base := strictBatchJSON()
		cases := []struct {
			name  string
			input string
		}{
			{"unknown_result_kind", strings.Replace(base, `"resultKind":"ORDER"`, `"resultKind":"UNKNOWN"`, 1)},
			{"result_wal_sequence_mismatch", strings.Replace(base, `"matchesSummary":[],"walSequence":1`, `"matchesSummary":[],"walSequence":2`, 1)},
			{"result_command_sequence_mismatch", strings.Replace(base, `"eventSequenceEnd":1,"commandSequence":2`, `"eventSequenceEnd":1,"commandSequence":3`, 1)},
			{"result_scope_mismatch", strings.Replace(base, `"scope":"PLACE_LIMIT"`, `"scope":"CANCEL"`, 1)},
			{"management_result_injected_for_order", strings.Replace(base, `"orderId":1,"matchesSummary":[]`, `"managementResult":{"accountId":1,"accountType":"USER"}`, 1)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if tc.input == base {
					t.Fatal("fixture mutation did not apply")
				}
				if _, err := decodeStrictEventBatch([]byte(tc.input)); !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("error = %v, want ErrInvalidPayload", err)
				}
			})
		}
	})
}
