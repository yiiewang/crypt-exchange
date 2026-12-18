package wal

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

var v2CommandToEvent = map[string]string{
	"PLACE_LIMIT":            "OrderAccepted",
	"PLACE_MARKET":           "OrderAccepted",
	"CANCEL":                 "OrderCanceled",
	"CREATE_ACCOUNT":         "AccountCreated",
	"CHANGE_ACCOUNT_STATUS":  "AccountStatusChanged",
	"CREATE_ASSET":           "AssetCreated",
	"CHANGE_ASSET_STATUS":    "AssetStatusChanged",
	"SIMULATED_CREDIT":       "SimulatedCreditApplied",
	"PREPARE_FUNDS_MODE":     "FundsModePrepared",
	"ACTIVATE_FUNDS_TRADING": "FundsTradingActivated",
}

var v2CommandToResultKind = map[string]string{
	"PLACE_LIMIT":            "ORDER",
	"PLACE_MARKET":           "ORDER",
	"CANCEL":                 "ORDER",
	"CREATE_ACCOUNT":         "ACCOUNT_CREATED",
	"CHANGE_ACCOUNT_STATUS":  "ACCOUNT_STATUS_CHANGED",
	"CREATE_ASSET":           "ASSET_CREATED",
	"CHANGE_ASSET_STATUS":    "ASSET_STATUS_CHANGED",
	"SIMULATED_CREDIT":       "CREDIT_APPLIED",
	"PREPARE_FUNDS_MODE":     "FUNDS_MODE_PREPARED",
	"ACTIVATE_FUNDS_TRADING": "FUNDS_TRADING_ACTIVATED",
}

func v2TestOrderResultMap(scope string) map[string]any {
	return map[string]any{
		"clientId":        "client-1",
		"key":             "idem-key",
		"scope":           scope,
		"requestHash":     v2HashArray(),
		"executionStatus": "SUCCEEDED",
		"originalResponseSummary": map[string]any{
			"httpStatus": json.Number("200"), "outcome": "OK", "message": "done",
		},
		"orderId":            json.Number("10"),
		"matchesSummary":     []any{},
		"walSequence":        json.Number("1"),
		"eventSequenceStart": json.Number("1"),
		"eventSequenceEnd":   json.Number("1"),
		"commandSequence":    json.Number("1"),
		"createdAt":          json.Number("1700000000000"),
		"expiresAt":          nil,
		"retentionPolicy":    "permanent",
		"schemaVersion":      json.Number("2"),
		"resultKind":         "ORDER",
	}
}

func v2TestManagementResult(scope, kind string) map[string]any {
	out := map[string]any{
		"clientId":        "client-1",
		"key":             "idem-key",
		"scope":           scope,
		"requestHash":     v2HashArray(),
		"executionStatus": "SUCCEEDED",
		"originalResponseSummary": map[string]any{
			"httpStatus": json.Number("200"), "outcome": "OK", "message": "done",
		},
		"walSequence":        json.Number("1"),
		"eventSequenceStart": json.Number("1"),
		"eventSequenceEnd":   json.Number("1"),
		"commandSequence":    json.Number("1"),
		"createdAt":          json.Number("1700000000000"),
		"expiresAt":          nil,
		"retentionPolicy":    "permanent",
		"schemaVersion":      json.Number("2"),
		"resultKind":         kind,
	}
	mr := map[string]any{"accountId": json.Number("1"), "accountType": "USER"}
	switch kind {
	case "ACCOUNT_STATUS_CHANGED":
		mr = map[string]any{"accountId": json.Number("1"), "previousStatus": "ACTIVE", "newStatus": "FROZEN"}
	case "ASSET_CREATED":
		mr = map[string]any{"assetId": "USD", "scale": json.Number("2")}
	case "ASSET_STATUS_CHANGED":
		mr = map[string]any{"assetId": "USD", "previousStatus": "ACTIVE", "newStatus": "DISABLED"}
	case "CREDIT_APPLIED":
		mr = map[string]any{"creditId": json.Number("1"), "journalId": json.Number("2"), "accountId": json.Number("3"), "assetId": "USD", "amount": json.Number("100")}
	case "FUNDS_MODE_PREPARED":
		mr = map[string]any{"controlVersion": json.Number("1"), "configHash": v2HashArray(), "fundsModeEnabled": true, "fundsTradingEnabled": false}
	case "FUNDS_TRADING_ACTIVATED":
		mr = map[string]any{"controlVersion": json.Number("2"), "configHash": v2HashArray(), "fundsModeEnabled": true, "fundsTradingEnabled": true}
	}
	out["managementResult"] = mr
	return out
}

func v2TestValidIdemBatch(t *testing.T, commandType string) V2EventBatch {
	t.Helper()
	eventType, ok := v2CommandToEvent[commandType]
	if !ok {
		t.Fatalf("no event for command %s", commandType)
	}
	batch := v2ValidBatchFor(t, eventType)
	batch.CommandType = commandType
	batch.RequestID = "req-compat"
	batch.WALSequence = 1
	batch.CommandSequence = 1
	key := "idem-key"
	batch.IdempotencyKey = &key
	kind := v2CommandToResultKind[commandType]
	var resultMap map[string]any
	if kind == "ORDER" {
		resultMap = v2TestOrderResultMap(commandType)
	} else {
		resultMap = v2TestManagementResult(commandType, kind)
	}
	batch.IdempotencyResult = v2ResultFromMap(t, resultMap)
	return batch
}

func TestV2ManagementCommandsRequireIdempotencyAndRequestID(t *testing.T) {
	for commandType := range v2CommandToResultKind {
		t.Run(commandType, func(t *testing.T) {
			valid := v2TestValidIdemBatch(t, commandType)
			if _, err := encodePayloadV2(valid); err != nil {
				t.Fatalf("valid management batch rejected: %v", err)
			}

			noIdem := valid
			noIdem.IdempotencyKey = nil
			noIdem.IdempotencyResult = nil
			if _, err := encodePayloadV2(noIdem); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("missing idempotency pair error = %v, want ErrInvalidPayload", err)
			}

			emptyRequest := valid
			emptyRequest.RequestID = ""
			if _, err := encodePayloadV2(emptyRequest); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("empty requestId error = %v, want ErrInvalidPayload", err)
			}

			emptyKey := "idem-key"
			badKey := valid
			badKey.IdempotencyKey = &emptyKey
			badKey.IdempotencyKey = new(string)
			if _, err := encodePayloadV2(badKey); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("empty idempotencyKey error = %v, want ErrInvalidPayload", err)
			}
		})
	}
}

func TestV2AllOnlineCommandsRejectEmptyRequestIDAndMissingIdempotency(t *testing.T) {
	for commandType := range v2CommandToResultKind {
		t.Run(commandType, func(t *testing.T) {
			valid := v2TestValidIdemBatch(t, commandType)
			if _, err := encodePayloadV2(valid); err != nil {
				t.Fatalf("valid command batch rejected: %v", err)
			}
			emptyRequest := valid
			emptyRequest.RequestID = ""
			if _, err := encodePayloadV2(emptyRequest); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("empty requestId error = %v, want ErrInvalidPayload", err)
			}
			noIdem := valid
			noIdem.IdempotencyKey = nil
			noIdem.IdempotencyResult = nil
			if _, err := encodePayloadV2(noIdem); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("missing idempotency pair error = %v, want ErrInvalidPayload", err)
			}
		})
	}
}

func TestV2CommandResultMappingRejections(t *testing.T) {
	for _, commandType := range []string{"PLACE_LIMIT", "PLACE_MARKET", "CANCEL"} {
		t.Run(commandType, func(t *testing.T) {
			withIdem := v2TestValidIdemBatch(t, commandType)
			if withIdem.IdempotencyResult == nil {
				t.Fatal("fixture missing idempotency result")
			}
			wrongScope := *withIdem.IdempotencyResult
			wrongScope.Scope = "CANCEL"
			if commandType == "CANCEL" {
				wrongScope.Scope = "PLACE_LIMIT"
			}
			wrongScopeBatch := withIdem
			wrongScopeBatch.IdempotencyResult = &wrongScope
			if _, err := encodePayloadV2(wrongScopeBatch); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("mismatched idempotency scope error = %v, want ErrInvalidPayload", err)
			}
			wrongKind := *withIdem.IdempotencyResult
			wrongKind.ResultKind = "ACCOUNT_CREATED"
			wrongKindBatch := withIdem
			wrongKindBatch.IdempotencyResult = &wrongKind
			if _, err := encodePayloadV2(wrongKindBatch); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("mismatched resultKind error = %v, want ErrInvalidPayload", err)
			}
		})
	}
}

func TestV2MIGRATION_IMPORTRemoved(t *testing.T) {
	batch := v2TestValidIdemBatch(t, "PLACE_LIMIT")
	batch.CommandType = "MIGRATION_IMPORT"
	if _, err := encodePayloadV2(batch); err == nil {
		t.Fatal("MIGRATION_IMPORT accepted after scheme A removal")
	}
}

func TestV2IdempotencyResultFieldRejections(t *testing.T) {
	base := v2TestValidIdemBatch(t, "PLACE_LIMIT")
	raw, err := encodePayloadV2(base)
	if err != nil {
		t.Fatal(err)
	}
	obj := v2RawJSONObject(t, raw)
	resultObj := v2NestedObject(t, obj, "idempotencyResult")
	resultObj["matchesSummary"] = nil
	if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
		t.Fatal("null matchesSummary accepted")
	}

	obj = v2RawJSONObject(t, raw)
	resultObj = v2NestedObject(t, obj, "idempotencyResult")
	resultObj["requestHash"] = []any{1, 2, 3}
	if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
		t.Fatal("short requestHash accepted")
	}

	obj = v2RawJSONObject(t, raw)
	resultObj = v2NestedObject(t, obj, "idempotencyResult")
	resultObj["orderId"] = json.Number("0")
	if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
		t.Fatal("ORDER result with orderId=0 accepted")
	}

	obj = v2RawJSONObject(t, raw)
	resultObj = v2NestedObject(t, obj, "idempotencyResult")
	resultObj["resultKind"] = "ACCOUNT_CREATED"
	if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
		t.Fatal("command/resultKind mismatch accepted")
	}

	obj = v2RawJSONObject(t, raw)
	resultObj = v2NestedObject(t, obj, "idempotencyResult")
	delete(resultObj, "expiresAt")
	if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
		t.Fatal("missing expiresAt accepted")
	}

	obj = v2RawJSONObject(t, raw)
	resultObj = v2NestedObject(t, obj, "idempotencyResult")
	resultObj["expiresAt"] = json.Number("0")
	if _, err := decodePayloadV2(mustMarshalV2(t, obj)); err == nil {
		t.Fatal("non-null expiresAt accepted")
	}

	mgmt := v2TestValidIdemBatch(t, "CREATE_ACCOUNT")
	mgmtRaw, err := encodePayloadV2(mgmt)
	if err != nil {
		t.Fatal(err)
	}
	mobj := v2RawJSONObject(t, mgmtRaw)
	mresult := v2NestedObject(t, mobj, "idempotencyResult")
	mm := v2NestedObject(t, mresult, "managementResult")
	mm["unknownField"] = "x"
	if _, err := decodePayloadV2(mustMarshalV2(t, mobj)); err == nil {
		t.Fatal("unknown managementResult field accepted")
	}
}

func TestV2DuplicateKeyInManagementAndHash(t *testing.T) {
	batch := v2TestValidIdemBatch(t, "CREATE_ACCOUNT")
	raw, err := encodePayloadV2(batch)
	if err != nil {
		t.Fatal(err)
	}
	bad := bytes.Replace(raw, []byte("\"accountType\":\"USER\""), []byte("\"accountType\":\"USER\",\"accountType\":\"SYSTEM\""), 1)
	if bytes.Equal(bad, raw) {
		t.Fatal("fixture did not contain expected accountType token")
	}
	if _, err := decodePayloadV2(bad); err == nil {
		t.Fatal("duplicate managementResult key accepted")
	}
}
