package wal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

type v2EventCase struct {
	eventType string
	scope     string
	market    string
	payload   map[string]any
}

func v2HashArray() []int {
	h := make([]int, 32)
	for i := range h {
		h[i] = i
	}
	return h
}

func v2EventCases() []v2EventCase {
	cases := []v2EventCase{
		{"OrderAccepted", "MARKET", "ETH", map[string]any{"orderId": json.Number("10"), "clientOrderId": "client", "requestId": "req", "origin": "FUNDED", "accountId": json.Number("1"), "reservationId": json.Number("2"), "side": "BID", "orderType": "LIMIT", "price": json.Number("100"), "originalSize": json.Number("10"), "orderVersion": json.Number("1")}},
		{"OrderRejected", "MARKET", "ETH", map[string]any{"orderId": json.Number("10"), "clientOrderId": "client", "requestId": "req", "origin": "FUNDED", "accountId": json.Number("1"), "reservationId": json.Number("0"), "side": "ASK", "orderType": "MARKET", "price": json.Number("0"), "originalSize": json.Number("10"), "reason": "INSUFFICIENT_LIQUIDITY", "orderVersion": json.Number("1")}},
		{"OrderOpened", "MARKET", "ETH", map[string]any{"orderId": json.Number("10"), "clientOrderId": "client", "origin": "FUNDED", "accountId": json.Number("1"), "reservationId": json.Number("2"), "side": "BID", "price": json.Number("100"), "remainingSize": json.Number("5"), "orderVersion": json.Number("2"), "placementSeq": json.Number("3")}},
		{"TradeExecuted", "MARKET", "ETH", map[string]any{"tradeId": json.Number("20"), "origin": "FUNDED", "takerOrderId": json.Number("10"), "makerOrderId": json.Number("11"), "price": json.Number("100"), "quantity": json.Number("5"), "takerSide": "BID", "makerSide": "ASK", "expectedTakerVersion": json.Number("1"), "expectedMakerVersion": json.Number("2"), "commandSequence": json.Number("3"), "requestId": "req", "takerClientOrderId": "taker", "makerClientOrderId": "maker"}},
		{"OrderPartiallyFilled", "MARKET", "ETH", map[string]any{"orderId": json.Number("10"), "clientOrderId": "client", "origin": "FUNDED", "accountId": json.Number("1"), "reservationId": json.Number("2"), "tradeId": json.Number("20"), "fillSize": json.Number("5"), "cumulativeFilledSize": json.Number("5"), "remainingSize": json.Number("5"), "orderVersion": json.Number("3"), "executedPrice": json.Number("100")}},
		{"OrderFilled", "MARKET", "ETH", map[string]any{"orderId": json.Number("10"), "clientOrderId": "client", "origin": "FUNDED", "accountId": json.Number("1"), "reservationId": json.Number("2"), "tradeId": json.Number("20"), "fillSize": json.Number("5"), "cumulativeFilledSize": json.Number("10"), "remainingSize": json.Number("0"), "orderVersion": json.Number("4"), "executedPrice": json.Number("100")}},
		{"OrderCanceled", "MARKET", "ETH", map[string]any{"orderId": json.Number("10"), "clientOrderId": "client", "requestId": "req", "origin": "FUNDED", "accountId": json.Number("1"), "reservationId": json.Number("2"), "canceledSize": json.Number("5"), "cumulativeFilledSize": json.Number("5"), "remainingSize": json.Number("0"), "orderVersion": json.Number("5"), "reason": "CANCELED"}},
		{"AccountCreated", "GLOBAL", "", map[string]any{"accountId": json.Number("1"), "accountType": "USER", "status": "ACTIVE", "createdAt": json.Number("1000")}},
		{"AccountStatusChanged", "GLOBAL", "", map[string]any{"accountId": json.Number("1"), "expectedStatus": "ACTIVE", "newStatus": "FROZEN", "reason": "risk review", "actor": "SYSTEM"}},
		{"AssetCreated", "GLOBAL", "", map[string]any{"assetId": "USD", "scale": json.Number("2"), "status": "ACTIVE", "createdAt": json.Number("1000")}},
		{"AssetStatusChanged", "GLOBAL", "", map[string]any{"assetId": "USD", "expectedStatus": "ACTIVE", "newStatus": "DISABLED", "reason": "delist"}},
		{"FundsModePrepared", "GLOBAL", "", map[string]any{"controlVersion": json.Number("1"), "expectedPreviousFlags": map[string]any{"fundsModeEnabled": false, "fundsTradingEnabled": false}, "newFlags": map[string]any{"fundsModeEnabled": true, "fundsTradingEnabled": false}, "configHash": v2HashArray(), "reason": "prepare", "actor": "SYSTEM"}},
		{"FundsTradingActivated", "GLOBAL", "", map[string]any{"controlVersion": json.Number("2"), "expectedPreviousFlags": map[string]any{"fundsModeEnabled": true, "fundsTradingEnabled": false}, "newFlags": map[string]any{"fundsModeEnabled": true, "fundsTradingEnabled": true}, "configHash": v2HashArray(), "reason": "activate", "actor": "SYSTEM"}},
		{"SimulatedCreditApplied", "GLOBAL", "", map[string]any{"creditId": json.Number("1"), "accountId": json.Number("2"), "assetId": "USD", "amount": json.Number("1000"), "journalId": json.Number("3"), "sourceType": "SIMULATED_CREDIT", "sourceId": json.Number("1"), "sourceOrdinal": json.Number("1"), "requestId": "req-credit"}},
		{"JournalPosted", "GLOBAL", "", map[string]any{"journalId": json.Number("3"), "sourceType": "SIMULATED_CREDIT", "sourceId": json.Number("1"), "sourceOrdinal": json.Number("1"), "assetId": "USD", "reservationId": json.Number("0"), "postings": []any{map[string]any{"accountId": json.Number("1"), "ledgerAccountCode": "EXTERNAL_CLEARING", "assetId": "USD", "direction": "DEBIT", "amount": json.Number("1000")}, map[string]any{"accountId": json.Number("2"), "ledgerAccountCode": "USER_AVAILABLE", "assetId": "USD", "direction": "CREDIT", "amount": json.Number("1000")}}}},
		{"ReservationCreated", "MARKET", "ETH", map[string]any{"reservationId": json.Number("5"), "accountId": json.Number("2"), "orderId": json.Number("10"), "assetId": "USD", "initialAmount": json.Number("1000"), "remainingAmount": json.Number("1000"), "consumedAmount": json.Number("0"), "releasedAmount": json.Number("0"), "status": "ACTIVE", "version": json.Number("1"), "fundingJournalId": json.Number("6"), "sourceOrdinal": json.Number("1")}},
		{"ReservationConsumed", "MARKET", "ETH", map[string]any{"reservationId": json.Number("5"), "sourceType": "TRADE_SETTLEMENT", "sourceId": json.Number("20"), "sourceOrdinal": json.Number("1"), "amount": json.Number("300"), "remainingBefore": json.Number("1000"), "remainingAfter": json.Number("700"), "journalId": json.Number("7"), "reason": "TRADE_SETTLEMENT"}},
		{"ReservationReleased", "MARKET", "ETH", map[string]any{"reservationId": json.Number("5"), "sourceType": "ORDER_CANCELLATION", "sourceId": json.Number("10"), "sourceOrdinal": json.Number("1"), "amount": json.Number("700"), "remainingBefore": json.Number("700"), "remainingAfter": json.Number("0"), "journalId": json.Number("8"), "reason": "ORDER_CANCELLATION"}},
		{"TradeSettled", "MARKET", "ETH", map[string]any{"tradeId": json.Number("20"), "settlementGroupId": json.Number("20"), "buyerAccountId": json.Number("2"), "sellerAccountId": json.Number("3"), "buyerReservationId": json.Number("5"), "sellerReservationId": json.Number("6"), "baseAssetId": "BTC", "quoteAssetId": "USD", "baseAmount": json.Number("100"), "quoteAmount": json.Number("1000"), "buyerConsumedQuote": json.Number("1000"), "buyerReleasedQuote": json.Number("0"), "sellerConsumedBase": json.Number("100"), "sellerBaseReleased": json.Number("0"), "quoteJournalId": json.Number("7"), "baseJournalId": json.Number("8")}},
	}
	return cases
}

func v2EventCaseByName(t *testing.T, eventType string) v2EventCase {
	t.Helper()
	for _, tc := range v2EventCases() {
		if tc.eventType == eventType {
			return tc
		}
	}
	t.Fatalf("no V2 event case for %s", eventType)
	return v2EventCase{}
}

func mustMarshalV2(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return b
}

func v2ValidBatchFor(t *testing.T, eventType string) V2EventBatch {
	t.Helper()
	tc := v2EventCaseByName(t, eventType)
	commandType, resultKind := v2CommandForEventType(eventType)
	key := "idem-key"
	return V2EventBatch{
		SchemaVersion:   2,
		WALSequence:     1,
		CommandSequence: 1,
		CommandType:     commandType,
		RequestID:       "req-v2",
		IdempotencyKey:  &key,
		Events: []V2Event{{
			Type: eventType,
			Data: V2EventEnvelope{
				EventSequence:  1,
				SchemaVersion:  2,
				EventType:      eventType,
				PayloadVersion: 1,
				Scope:          tc.scope,
				Market:         tc.market,
				Timestamp:      1700000000000,
				Payload:        mustMarshalV2(t, tc.payload),
			},
		}},
		CreatedAt:             1700000000000,
		IdempotencyResult:     v2TestResultForKind(t, commandType, resultKind),
		AccountVersionChanges: []AccountVersionChange{},
	}
}

func v2ValidBatchAt(t *testing.T, eventType string, walSeq, cmdSeq uint64) V2EventBatch {
	t.Helper()
	b := v2ValidBatchFor(t, eventType)
	b.WALSequence = walSeq
	b.CommandSequence = cmdSeq
	if b.IdempotencyResult != nil {
		b.IdempotencyResult.WALSequence = walSeq
		b.IdempotencyResult.CommandSequence = cmdSeq
	}
	return b
}

func v2CommandForEventType(eventType string) (string, string) {
	switch eventType {
	case "OrderAccepted", "OrderOpened", "TradeExecuted", "OrderPartiallyFilled", "OrderFilled":
		return "PLACE_LIMIT", "ORDER"
	case "OrderRejected":
		return "PLACE_LIMIT", "ORDER"
	case "OrderCanceled":
		return "CANCEL", "ORDER"
	case "AccountCreated":
		return "CREATE_ACCOUNT", "ACCOUNT_CREATED"
	case "AccountStatusChanged":
		return "CHANGE_ACCOUNT_STATUS", "ACCOUNT_STATUS_CHANGED"
	case "AssetCreated":
		return "CREATE_ASSET", "ASSET_CREATED"
	case "AssetStatusChanged":
		return "CHANGE_ASSET_STATUS", "ASSET_STATUS_CHANGED"
	case "SimulatedCreditApplied":
		return "SIMULATED_CREDIT", "CREDIT_APPLIED"
	case "FundsModePrepared":
		return "PREPARE_FUNDS_MODE", "FUNDS_MODE_PREPARED"
	case "FundsTradingActivated":
		return "ACTIVATE_FUNDS_TRADING", "FUNDS_TRADING_ACTIVATED"
	default:
		// JournalPosted/Reservation*/TradeSettled are multi-event settlement
		// inputs; use PLACE_LIMIT as a structurally valid carrier for this
		// single-event Codec test fixture.
		return "PLACE_LIMIT", "ORDER"
	}
}

func v2TestResultForKind(t *testing.T, commandType, resultKind string) *V2IdempotencyResult {
	t.Helper()
	key := "idem-key"
	result := &V2IdempotencyResult{
		ClientID:                "client-1",
		Key:                     key,
		Scope:                   commandType,
		RequestHash:             [32]byte{1, 2, 3},
		ExecutionStatus:         "SUCCEEDED",
		OriginalResponseSummary: V2ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: "done"},
		WALSequence:             1,
		EventSequenceStart:      1,
		EventSequenceEnd:        1,
		CommandSequence:         1,
		CreatedAt:               1700000000000,
		RetentionPolicy:         "permanent",
		SchemaVersion:           2,
		ResultKind:              resultKind,
	}
	if resultKind == "ORDER" {
		orderID := uint64(10)
		matches := []V2MatchSummary{}
		result.OrderID = &orderID
		result.MatchesSummary = &matches
		return result
	}
	mr := &V2ManagementResult{}
	switch resultKind {
	case "ACCOUNT_CREATED":
		id := uint64(1)
		at := "USER"
		mr.AccountID = &id
		mr.AccountType = &at
	case "ACCOUNT_STATUS_CHANGED":
		id := uint64(1)
		prev := "ACTIVE"
		next := "FROZEN"
		mr.AccountID = &id
		mr.PreviousStatus = &prev
		mr.NewStatus = &next
	case "ASSET_CREATED":
		aid := "USD"
		scale := uint8(2)
		mr.AssetID = &aid
		mr.Scale = &scale
	case "ASSET_STATUS_CHANGED":
		aid := "USD"
		prev := "ACTIVE"
		next := "DISABLED"
		mr.AssetID = &aid
		mr.PreviousStatus = &prev
		mr.NewStatus = &next
	case "CREDIT_APPLIED":
		creditID := uint64(1)
		journalID := uint64(2)
		accountID := uint64(3)
		assetID := "USD"
		amount := int64(100)
		mr.CreditID = &creditID
		mr.JournalID = &journalID
		mr.AccountID = &accountID
		mr.AssetID = &assetID
		mr.Amount = &amount
	case "FUNDS_MODE_PREPARED", "FUNDS_TRADING_ACTIVATED":
		version := uint64(1)
		hash := [32]byte{1, 2, 3}
		mode := true
		trading := resultKind == "FUNDS_TRADING_ACTIVATED"
		mr.ControlVersion = &version
		mr.ConfigHash = &hash
		mr.FundsModeEnabled = &mode
		mr.FundsTradingEnabled = &trading
	}
	result.ManagementResult = mr
	return result
}

func v2RawJSONObject(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		t.Fatalf("decode raw V2 object: %v", err)
	}
	return obj
}

func v2NestedObject(t *testing.T, obj map[string]any, key string) map[string]any {
	t.Helper()
	v, ok := obj[key]
	if !ok {
		t.Fatalf("missing nested key %q", key)
	}
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("nested key %q type = %T", key, v)
	}
	return m
}

func v2NestedArray(t *testing.T, obj map[string]any, key string) []any {
	t.Helper()
	v, ok := obj[key]
	if !ok {
		t.Fatalf("missing array key %q", key)
	}
	arr, ok := v.([]any)
	if !ok {
		t.Fatalf("array key %q type = %T", key, v)
	}
	return arr
}

func TestV2StrictDecodeRejectsUnsafeJSON(t *testing.T) {
	base := v2ValidBatchFor(t, "AccountCreated")
	raw, err := encodePayloadV2(base)
	if err != nil {
		t.Fatalf("encodePayloadV2: %v", err)
	}
	if _, err := decodePayloadV2(raw); err != nil {
		t.Fatalf("valid batch rejected: %v", err)
	}

	t.Run("duplicate_top_level_key", func(t *testing.T) {
		bad := append([]byte(nil), raw[:len(raw)-1]...)
		bad = append(bad, []byte(",\"createdAt\":1700000000000}")...)
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("duplicate top-level key accepted")
		} else if !errors.Is(err, ErrInvalidPayload) {
			t.Fatalf("error = %v, want ErrInvalidPayload", err)
		}
	})

	t.Run("duplicate_nested_payload_key", func(t *testing.T) {
		bad := bytes.Replace(raw, []byte("\"accountId\":1"), []byte("\"accountId\":1,\"accountId\":2"), 1)
		if bytes.Equal(bad, raw) {
			t.Fatal("fixture did not contain expected accountId token")
		}
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("duplicate nested key accepted")
		}
	})

	t.Run("unknown_top_level_field", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		obj["unknownField"] = json.Number("1")
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("unknown top-level field accepted")
		}
	})

	t.Run("unknown_envelope_field", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		events := v2NestedArray(t, obj, "events")
		data := v2NestedObject(t, events[0].(map[string]any), "data")
		data["unknownField"] = "x"
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("unknown envelope field accepted")
		}
	})

	t.Run("unknown_payload_field", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		events := v2NestedArray(t, obj, "events")
		data := v2NestedObject(t, events[0].(map[string]any), "data")
		payload := v2NestedObject(t, data, "payload")
		payload["unknownField"] = "x"
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("unknown payload field accepted")
		}
	})

	t.Run("missing_required_top_level_field", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		delete(obj, "requestId")
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("missing requestId accepted")
		}
	})

	t.Run("null_not_allowed", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		obj["accountVersionChanges"] = nil
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("null accountVersionChanges accepted")
		}
		obj = v2RawJSONObject(t, raw)
		obj["events"] = nil
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("null events accepted")
		}
	})

	t.Run("empty_events", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		obj["events"] = []any{}
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("empty events accepted")
		}
	})

	t.Run("invalid_integer_tokens", func(t *testing.T) {
		for _, token := range []string{"1.5", "1e3"} {
			obj := v2RawJSONObject(t, raw)
			obj["createdAt"] = json.Number(token)
			if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
				t.Fatalf("integer token %s accepted", token)
			}
		}
	})

	t.Run("integer_overflow", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		obj["createdAt"] = json.Number("9223372036854775808")
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("int64 overflow accepted")
		}
		obj = v2RawJSONObject(t, raw)
		obj["walSequence"] = json.Number("18446744073709551616")
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("uint64 overflow accepted")
		}
	})

	t.Run("unknown_schema_version", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		obj["schemaVersion"] = json.Number("3")
		_, err := decodePayloadV2(mustMarshalV2(t, obj))
		if !errors.Is(err, ErrUnsupportedSchemaVersion) {
			t.Fatalf("error = %v, want ErrUnsupportedSchemaVersion", err)
		}
	})

	t.Run("trailing_data", func(t *testing.T) {
		bad := append(append([]byte(nil), raw...), []byte(" trailing")...)
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("trailing data accepted")
		}
	})
}

func TestV2EnvelopeAndIdentityRules(t *testing.T) {
	baseRaw, err := encodePayloadV2(v2ValidBatchFor(t, "AccountCreated"))
	if err != nil {
		t.Fatal(err)
	}
	mutate := func(fn func(map[string]any)) []byte {
		obj := v2RawJSONObject(t, baseRaw)
		fn(obj)
		return mustMarshalV2(t, obj)
	}
	eventsOf := func(obj map[string]any) (map[string]any, map[string]any) {
		events := v2NestedArray(t, obj, "events")
		event := events[0].(map[string]any)
		return event, v2NestedObject(t, event, "data")
	}

	t.Run("mismatched_type_dispatch", func(t *testing.T) {
		bad := mutate(func(obj map[string]any) {
			event, _ := eventsOf(obj)
			event["type"] = "AssetCreated"
		})
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("type/data.eventType mismatch accepted")
		}
	})

	t.Run("wrong_payload_version", func(t *testing.T) {
		bad := mutate(func(obj map[string]any) {
			_, data := eventsOf(obj)
			data["payloadVersion"] = json.Number("2")
		})
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("payloadVersion=2 accepted")
		}
	})

	t.Run("scope_market_rules", func(t *testing.T) {
		bad := mutate(func(obj map[string]any) {
			_, data := eventsOf(obj)
			data["market"] = "ETH"
		})
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("GLOBAL event with non-empty market accepted")
		}
		bad = mutate(func(obj map[string]any) {
			_, data := eventsOf(obj)
			data["scope"] = "MARKET"
			data["market"] = ""
		})
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("MARKET event with empty market accepted")
		}
		bad = mutate(func(obj map[string]any) {
			_, data := eventsOf(obj)
			delete(data, "market")
		})
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("missing market key accepted")
		}
		bad = mutate(func(obj map[string]any) {
			_, data := eventsOf(obj)
			data["scope"] = "OTHER"
		})
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("unknown scope accepted")
		}
	})

	t.Run("event_sequence_and_timestamp", func(t *testing.T) {
		bad := mutate(func(obj map[string]any) {
			_, data := eventsOf(obj)
			data["eventSequence"] = json.Number("0")
		})
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("eventSequence=0 accepted")
		}
		bad = mutate(func(obj map[string]any) {
			_, data := eventsOf(obj)
			data["timestamp"] = json.Number("-1")
		})
		if _, err := decodePayloadV2(bad); err == nil {
			t.Fatal("negative timestamp accepted")
		}
	})
}

func TestV2AllEventPayloadsRoundTrip(t *testing.T) {
	for _, tc := range v2EventCases() {
		t.Run(tc.eventType, func(t *testing.T) {
			batch := v2ValidBatchFor(t, tc.eventType)
			raw, err := encodePayloadV2(batch)
			if err != nil {
				t.Fatalf("encodePayloadV2: %v", err)
			}
			got, err := decodePayloadV2(raw)
			if err != nil {
				t.Fatalf("decodePayloadV2: %v", err)
			}
			if len(got.Events) != 1 || got.Events[0].Type != tc.eventType {
				t.Fatalf("decoded event mismatch: %+v", got.Events)
			}
			if got.Events[0].Data.EventType != tc.eventType {
				t.Fatalf("eventType = %q want %q", got.Events[0].Data.EventType, tc.eventType)
			}
			if got.Events[0].Data.Scope != tc.scope || got.Events[0].Data.Market != tc.market {
				t.Fatalf("scope/market = %s/%q want %s/%q", got.Events[0].Data.Scope, got.Events[0].Data.Market, tc.scope, tc.market)
			}
			if _, err := encodePayloadV2(got); err != nil {
				t.Fatalf("decoded batch did not re-encode: %v", err)
			}
		})
	}
}

func TestV2EventPayloadRejections(t *testing.T) {
	reject := func(t *testing.T, eventType string, payload map[string]any) {
		t.Helper()
		tc := v2EventCaseByName(t, eventType)
		batch := v2ValidBatchFor(t, eventType)
		batch.Events[0].Data.Payload = mustMarshalV2(t, payload)
		if _, err := encodePayloadV2(batch); err == nil {
			t.Fatalf("%s invalid payload accepted (scope=%s market=%q)", eventType, tc.scope, tc.market)
		}
	}
	t.Run("order_rules", func(t *testing.T) {
		p := v2EventCaseByName(t, "OrderAccepted").payload
		p["side"] = "UNKNOWN"
		reject(t, "OrderAccepted", p)
		p = v2EventCaseByName(t, "OrderAccepted").payload
		p["orderType"] = "LIMIT"
		p["price"] = json.Number("0")
		reject(t, "OrderAccepted", p)
		p = v2EventCaseByName(t, "OrderAccepted").payload
		p["orderType"] = "MARKET"
		reject(t, "OrderAccepted", p)
		p = v2EventCaseByName(t, "OrderAccepted").payload
		p["origin"] = "FUNDED"
		p["accountId"] = json.Number("0")
		reject(t, "OrderAccepted", p)
		p = v2EventCaseByName(t, "OrderAccepted").payload
		p["origin"] = "LEGACY"
		p["accountId"] = json.Number("0")
		p["reservationId"] = json.Number("0")
		reject(t, "OrderAccepted", p)
		p = v2EventCaseByName(t, "OrderAccepted").payload
		p["reservationId"] = json.Number("0")
		reject(t, "OrderAccepted", p)
		p = v2EventCaseByName(t, "OrderRejected").payload
		p["reservationId"] = json.Number("2")
		reject(t, "OrderRejected", p)
		p = v2EventCaseByName(t, "OrderRejected").payload
		p["reason"] = "UNKNOWN"
		reject(t, "OrderRejected", p)
		p = v2EventCaseByName(t, "OrderPartiallyFilled").payload
		p["remainingSize"] = json.Number("0")
		reject(t, "OrderPartiallyFilled", p)
		p = v2EventCaseByName(t, "OrderFilled").payload
		p["remainingSize"] = json.Number("1")
		reject(t, "OrderFilled", p)
		p = v2EventCaseByName(t, "OrderCanceled").payload
		p["reason"] = "OTHER"
		reject(t, "OrderCanceled", p)
		p = v2EventCaseByName(t, "TradeExecuted").payload
		p["takerOrderId"] = json.Number("11")
		reject(t, "TradeExecuted", p)
		p = v2EventCaseByName(t, "TradeExecuted").payload
		p["takerSide"] = "ASK"
		reject(t, "TradeExecuted", p)
	})

	t.Run("management_rules", func(t *testing.T) {
		p := v2EventCaseByName(t, "AccountStatusChanged").payload
		p["newStatus"] = "ACTIVE"
		reject(t, "AccountStatusChanged", p)
		p = v2EventCaseByName(t, "AccountStatusChanged").payload
		p["actor"] = "UNKNOWN"
		reject(t, "AccountStatusChanged", p)
		p = v2EventCaseByName(t, "AssetCreated").payload
		p["scale"] = json.Number("19")
		reject(t, "AssetCreated", p)
		p = v2EventCaseByName(t, "AssetCreated").payload
		p["assetId"] = "usd"
		reject(t, "AssetCreated", p)
		p = v2EventCaseByName(t, "FundsModePrepared").payload
		p["newFlags"] = map[string]any{"fundsModeEnabled": true, "fundsTradingEnabled": true}
		reject(t, "FundsModePrepared", p)
		p = v2EventCaseByName(t, "SimulatedCreditApplied").payload
		p["sourceId"] = json.Number("9")
		reject(t, "SimulatedCreditApplied", p)
		p = v2EventCaseByName(t, "SimulatedCreditApplied").payload
		p["requestId"] = ""
		reject(t, "SimulatedCreditApplied", p)
		p = v2EventCaseByName(t, "ReservationCreated").payload
		p["remainingAmount"] = json.Number("999")
		reject(t, "ReservationCreated", p)
		p = v2EventCaseByName(t, "ReservationCreated").payload
		p["sourceOrdinal"] = json.Number("2")
		reject(t, "ReservationCreated", p)
		p = v2EventCaseByName(t, "ReservationConsumed").payload
		p["remainingAfter"] = json.Number("1001")
		reject(t, "ReservationConsumed", p)
		p = v2EventCaseByName(t, "ReservationReleased").payload
		p["reason"] = "PRICE_IMPROVEMENT"
		reject(t, "ReservationReleased", p)
		p = v2EventCaseByName(t, "TradeSettled").payload
		p["settlementGroupId"] = json.Number("21")
		reject(t, "TradeSettled", p)
		p = v2EventCaseByName(t, "TradeSettled").payload
		p["sellerBaseReleased"] = json.Number("1")
		reject(t, "TradeSettled", p)
		p = v2EventCaseByName(t, "JournalPosted").payload
		p["postings"] = []any{}
		reject(t, "JournalPosted", p)
		p = v2EventCaseByName(t, "JournalPosted").payload
		p["reservationId"] = json.Number("1")
		reject(t, "JournalPosted", p)
	})
}

func TestV2LegacyOriginRejected(t *testing.T) {
	for _, eventType := range []string{"OrderAccepted", "OrderRejected", "OrderOpened", "TradeExecuted", "OrderPartiallyFilled", "OrderFilled", "OrderCanceled"} {
		t.Run(eventType, func(t *testing.T) {
			tc := v2EventCaseByName(t, eventType)
			if _, ok := tc.payload["origin"]; !ok {
				t.Fatalf("%s fixture lacks origin", eventType)
			}
			tc.payload["origin"] = "LEGACY"
			if _, ok := tc.payload["accountId"]; ok {
				tc.payload["accountId"] = json.Number("0")
			}
			if _, ok := tc.payload["reservationId"]; ok {
				tc.payload["reservationId"] = json.Number("0")
			}
			batch := v2ValidBatchFor(t, eventType)
			batch.Events[0].Data.Payload = mustMarshalV2(t, tc.payload)
			if _, err := encodePayloadV2(batch); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("LEGACY %s error = %v, want ErrInvalidPayload", eventType, err)
			}
		})
	}
}

func TestV2BatchPresenceAndVersionDispatch(t *testing.T) {
	base := v2ValidBatchFor(t, "AccountCreated")
	raw, err := encodePayloadV2(base)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("account_version_changes_ordering", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		obj["accountVersionChanges"] = []any{
			map[string]any{"accountId": json.Number("2"), "expectedSequence": json.Number("1"), "newSequence": json.Number("2")},
			map[string]any{"accountId": json.Number("2"), "expectedSequence": json.Number("2"), "newSequence": json.Number("3")},
		}
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("duplicate/same-order accountVersionChanges accepted")
		}
		obj = v2RawJSONObject(t, raw)
		obj["accountVersionChanges"] = []any{map[string]any{"accountId": json.Number("2"), "expectedSequence": json.Number("1"), "newSequence": json.Number("3")}}
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("newSequence != expectedSequence+1 accepted")
		}
		obj = v2RawJSONObject(t, raw)
		obj["accountVersionChanges"] = []any{map[string]any{"accountId": json.Number("2"), "expectedSequence": json.Number("18446744073709551615"), "newSequence": json.Number("0")}}
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("uint64 overflow in accountVersionChanges accepted")
		}
	})

	t.Run("idempotency_pair_presence", func(t *testing.T) {
		obj := v2RawJSONObject(t, raw)
		obj["idempotencyKey"] = "key"
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("idempotencyKey without idempotencyResult accepted")
		}
		obj = v2RawJSONObject(t, raw)
		obj["idempotencyResult"] = nil
		if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
			t.Fatal("idempotencyResult null accepted")
		}
	})

	t.Run("v1_v2_dispatch", func(t *testing.T) {
		v1Raw, err := encodePayload(simpleBatch(1))
		if err != nil {
			t.Fatal(err)
		}
		rec, err := decodeVersionedPayload(v1Raw)
		if err != nil || rec.V1 == nil || rec.V2 != nil || rec.SchemaVersion != 1 {
			t.Fatalf("V1 dispatch = %+v err=%v", rec, err)
		}
		v2Raw, err := encodePayloadV2(base)
		if err != nil {
			t.Fatal(err)
		}
		rec, err = decodeVersionedPayload(v2Raw)
		if err != nil || rec.V2 == nil || rec.V1 != nil || rec.SchemaVersion != 2 {
			t.Fatalf("V2 dispatch = %+v err=%v", rec, err)
		}
		unknown := []byte("{\"schemaVersion\":3}")
		if _, err := decodeVersionedPayload(unknown); !errors.Is(err, ErrUnsupportedSchemaVersion) {
			t.Fatalf("unknown schema version error = %v", err)
		}
	})
}

func TestV2EncoderRejectsSchemaMismatchAndInvalidPayload(t *testing.T) {
	valid := v2ValidBatchFor(t, "AccountCreated")
	badSchema := valid
	badSchema.SchemaVersion = 1
	if _, err := encodePayloadV2(badSchema); !errors.Is(err, ErrBatchSchemaMismatch) {
		t.Fatalf("schema mismatch error = %v, want ErrBatchSchemaMismatch", err)
	}
	badPayload := valid
	badPayload.Events = append([]V2Event(nil), valid.Events...)
	badPayload.Events[0].Data.Payload = json.RawMessage("{\"accountId\":0,\"accountType\":\"USER\",\"status\":\"ACTIVE\",\"createdAt\":0}")
	if _, err := encodePayloadV2(badPayload); err == nil {
		t.Fatal("invalid V2 payload encoded")
	}
}

func TestV2IdempotencyResultMatrix(t *testing.T) {
	hash := v2HashArray()
	common := func(scope, resultKind string, schemaVersion int) map[string]any {
		return map[string]any{
			"clientId":                "client-1",
			"key":                     "idem-key",
			"scope":                   scope,
			"requestHash":             hash,
			"executionStatus":         "SUCCEEDED",
			"originalResponseSummary": map[string]any{"httpStatus": json.Number("200"), "outcome": "OK", "message": "done"},
			"walSequence":             json.Number("1"),
			"eventSequenceStart":      json.Number("1"),
			"eventSequenceEnd":        json.Number("1"),
			"commandSequence":         json.Number("1"),
			"createdAt":               json.Number("1700000000000"),
			"expiresAt":               nil,
			"retentionPolicy":         "permanent",
			"schemaVersion":           json.Number(fmt.Sprintf("%d", schemaVersion)),
			"resultKind":              resultKind,
		}
	}
	order := common("PLACE_LIMIT", "ORDER", 2)
	order["orderId"] = json.Number("10")
	order["matchesSummary"] = []any{map[string]any{"makerOrderId": json.Number("11"), "price": json.Number("100"), "size": json.Number("5")}}
	management := map[string]map[string]any{
		"ACCOUNT_CREATED":         {"accountId": json.Number("1"), "accountType": "USER"},
		"ACCOUNT_STATUS_CHANGED":  {"accountId": json.Number("1"), "previousStatus": "ACTIVE", "newStatus": "FROZEN"},
		"ASSET_CREATED":           {"assetId": "USD", "scale": json.Number("2")},
		"ASSET_STATUS_CHANGED":    {"assetId": "USD", "previousStatus": "ACTIVE", "newStatus": "DISABLED"},
		"CREDIT_APPLIED":          {"creditId": json.Number("1"), "journalId": json.Number("2"), "accountId": json.Number("3"), "assetId": "USD", "amount": json.Number("100")},
		"FUNDS_MODE_PREPARED":     {"controlVersion": json.Number("1"), "configHash": hash, "fundsModeEnabled": true, "fundsTradingEnabled": false},
		"FUNDS_TRADING_ACTIVATED": {"controlVersion": json.Number("2"), "configHash": hash, "fundsModeEnabled": true, "fundsTradingEnabled": true},
	}
	commandForKind := map[string]string{
		"ORDER": "PLACE_LIMIT", "ACCOUNT_CREATED": "CREATE_ACCOUNT", "ACCOUNT_STATUS_CHANGED": "CHANGE_ACCOUNT_STATUS",
		"ASSET_CREATED": "CREATE_ASSET", "ASSET_STATUS_CHANGED": "CHANGE_ASSET_STATUS", "CREDIT_APPLIED": "SIMULATED_CREDIT",
		"FUNDS_MODE_PREPARED": "PREPARE_FUNDS_MODE", "FUNDS_TRADING_ACTIVATED": "ACTIVATE_FUNDS_TRADING",
	}
	eventForCommand := map[string]string{
		"PLACE_LIMIT": "OrderAccepted", "CREATE_ACCOUNT": "AccountCreated", "CHANGE_ACCOUNT_STATUS": "AccountStatusChanged",
		"CREATE_ASSET": "AssetCreated", "CHANGE_ASSET_STATUS": "AssetStatusChanged", "SIMULATED_CREDIT": "SimulatedCreditApplied",
		"PREPARE_FUNDS_MODE": "FundsModePrepared", "ACTIVATE_FUNDS_TRADING": "FundsTradingActivated",
	}
	validBatch := func(commandType string, result map[string]any) V2EventBatch {
		tc := v2EventCaseByName(t, eventForCommand[commandType])
		key := "idem-key"
		return V2EventBatch{
			SchemaVersion: 2, WALSequence: 1, CommandSequence: 1,
			CommandType: commandType, RequestID: "req-1", IdempotencyKey: &key,
			Events:    []V2Event{{Type: tc.eventType, Data: V2EventEnvelope{EventSequence: 1, SchemaVersion: 2, EventType: tc.eventType, PayloadVersion: 1, Scope: tc.scope, Market: tc.market, Timestamp: 1700000000000, Payload: mustMarshalV2(t, tc.payload)}}},
			CreatedAt: 1700000000000, IdempotencyResult: v2ResultFromMap(t, result), AccountVersionChanges: []AccountVersionChange{},
		}
	}
	t.Run("all_result_kinds_are_valid", func(t *testing.T) {
		for kind, commandType := range commandForKind {
			var result map[string]any
			if kind == "ORDER" {
				result = order
			} else {
				result = common(commandType, kind, 2)
				result["managementResult"] = management[kind]
			}
			batch := validBatch(commandType, result)
			raw, err := encodePayloadV2(batch)
			if err != nil {
				t.Fatalf("%s valid result rejected: %v", kind, err)
			}
			if _, err := decodePayloadV2(raw); err != nil {
				t.Fatalf("%s round trip: %v", kind, err)
			}
		}
	})
	t.Run("branch_field_rejections", func(t *testing.T) {
		bad := map[string]any{}
		for k, v := range order {
			bad[k] = v
		}
		bad["managementResult"] = management["ACCOUNT_CREATED"]
		if _, err := encodePayloadV2(validBatch("PLACE_LIMIT", bad)); err == nil {
			t.Fatal("ORDER result with managementResult accepted")
		}
		bad = map[string]any{}
		for k, v := range order {
			bad[k] = v
		}
		delete(bad, "matchesSummary")
		if _, err := encodePayloadV2(validBatch("PLACE_LIMIT", bad)); err == nil {
			t.Fatal("ORDER result without matchesSummary accepted")
		}
		bad = common("CREATE_ACCOUNT", "ACCOUNT_CREATED", 2)
		bad["managementResult"] = management["ACCOUNT_CREATED"]
		bad["orderId"] = json.Number("1")
		if _, err := encodePayloadV2(validBatch("CREATE_ACCOUNT", bad)); err == nil {
			t.Fatal("management result with orderId accepted")
		}
		bad = common("CREATE_ACCOUNT", "ACCOUNT_CREATED", 1)
		bad["managementResult"] = management["ACCOUNT_CREATED"]
		if _, err := encodePayloadV2(validBatch("CREATE_ACCOUNT", bad)); err == nil {
			t.Fatal("management result schemaVersion=1 accepted")
		}
	})
	t.Run("empty_matches_and_schema_v2", func(t *testing.T) {
		hist := map[string]any{}
		for k, v := range order {
			hist[k] = v
		}
		hist["matchesSummary"] = []any{}
		if _, err := encodePayloadV2(validBatch("PLACE_LIMIT", hist)); err != nil {
			t.Fatalf("empty matchesSummary result rejected: %v", err)
		}
	})
}

func v2ResultFromMap(t *testing.T, m map[string]any) *V2IdempotencyResult {
	t.Helper()
	// Build the result DTO directly from the same map fields.
	hash, ok := m["requestHash"].([]int)
	if !ok || len(hash) != 32 {
		t.Fatalf("fixture requestHash invalid")
	}
	var reqHash [32]byte
	for i := range hash {
		reqHash[i] = byte(hash[i])
	}
	result := &V2IdempotencyResult{
		ClientID: m["clientId"].(string), Key: m["key"].(string), Scope: m["scope"].(string),
		RequestHash: reqHash, ExecutionStatus: m["executionStatus"].(string),
		OriginalResponseSummary: V2ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: "done"},
		WALSequence:             1, EventSequenceStart: 1, EventSequenceEnd: 1, CommandSequence: 1,
		CreatedAt: 1700000000000, RetentionPolicy: "permanent", SchemaVersion: 2, ResultKind: m["resultKind"].(string),
	}
	if v, ok := m["schemaVersion"].(json.Number); ok {
		n, _ := v.Int64()
		result.SchemaVersion = uint8(n)
	}
	if v, ok := m["orderId"].(json.Number); ok {
		n, _ := v.Int64()
		u := uint64(n)
		result.OrderID = &u
	}
	if ms, ok := m["matchesSummary"].([]any); ok {
		out := make([]V2MatchSummary, 0, len(ms))
		for _, item := range ms {
			mm := item.(map[string]any)
			maker, _ := mm["makerOrderId"].(json.Number).Int64()
			price, _ := mm["price"].(json.Number).Int64()
			size, _ := mm["size"].(json.Number).Int64()
			out = append(out, V2MatchSummary{MakerOrderID: uint64(maker), Price: price, Size: size})
		}
		result.MatchesSummary = &out
	}
	if mr, ok := m["managementResult"].(map[string]any); ok {
		result.ManagementResult = v2ManagementFromMap(t, mr)
	}
	return result
}

func v2ManagementFromMap(t *testing.T, m map[string]any) *V2ManagementResult {
	t.Helper()
	out := &V2ManagementResult{}
	u := func(key string) *uint64 {
		if v, ok := m[key].(json.Number); ok {
			n64, _ := v.Int64()
			n := uint64(n64)
			return &n
		}
		return nil
	}
	s := func(key string) *string {
		if v, ok := m[key].(string); ok {
			return &v
		}
		return nil
	}
	b := func(key string) *bool {
		if v, ok := m[key].(bool); ok {
			return &v
		}
		return nil
	}
	out.AccountID = u("accountId")
	out.AccountType = s("accountType")
	out.PreviousStatus = s("previousStatus")
	out.NewStatus = s("newStatus")
	out.AssetID = s("assetId")
	if v, ok := m["scale"].(json.Number); ok {
		n64, _ := v.Int64()
		n := uint8(n64)
		out.Scale = &n
	}
	out.CreditID = u("creditId")
	out.JournalID = u("journalId")
	if v, ok := m["amount"].(json.Number); ok {
		n, _ := v.Int64()
		out.Amount = &n
	}
	out.ControlVersion = u("controlVersion")
	if v, ok := m["configHash"].([]int); ok {
		var h [32]byte
		for i := range v {
			h[i] = byte(v[i])
		}
		out.ConfigHash = &h
	}
	out.FundsModeEnabled = b("fundsModeEnabled")
	out.FundsTradingEnabled = b("fundsTradingEnabled")
	return out
}
