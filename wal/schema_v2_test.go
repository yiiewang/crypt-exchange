package wal

import (
	"encoding/json"
	"testing"
)

func TestV2SchemaJSONKeysAndTags(t *testing.T) {
	batch := V2EventBatch{
		SchemaVersion:   2,
		WALSequence:     1,
		CommandSequence: 1,
		CommandType:     "PLACE_LIMIT",
		RequestID:       "req-schema",
		Events: []V2Event{{
			Type: "AccountCreated",
			Data: V2EventEnvelope{
				EventSequence:  1,
				SchemaVersion:  2,
				EventType:      "AccountCreated",
				PayloadVersion: 1,
				Scope:          "GLOBAL",
				Market:         "",
				Timestamp:      1,
				Payload:        json.RawMessage("{}"),
			},
		}},
		CreatedAt:             1,
		AccountVersionChanges: []AccountVersionChange{{AccountID: 7, ExpectedSequence: 2, NewSequence: 3}},
	}
	raw, err := json.Marshal(batch)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	for _, key := range []string{
		"schemaVersion", "walSequence", "commandSequence", "commandType",
		"requestId", "events", "createdAt", "accountVersionChanges",
	} {
		if _, ok := obj[key]; !ok {
			t.Fatalf("V2EventBatch JSON missing key %q: %s", key, raw)
		}
	}
	var changes []map[string]json.RawMessage
	if err := json.Unmarshal(obj["accountVersionChanges"], &changes); err != nil {
		t.Fatalf("accountVersionChanges: %v", err)
	}
	if len(changes) != 1 {
		t.Fatalf("accountVersionChanges len = %d want 1", len(changes))
	}
	if _, ok := changes[0]["accountId"]; !ok {
		t.Fatalf("accountVersionChanges missing accountId: %s", raw)
	}
	if _, ok := changes[0]["accountID"]; ok {
		t.Fatalf("accountVersionChanges accidentally emitted accountID: %s", raw)
	}
}

func TestV2ResultDTOBranchJSONShape(t *testing.T) {
	accountID := uint64(1)
	accountType := "USER"
	management := &V2ManagementResult{AccountID: &accountID, AccountType: &accountType}
	result := V2IdempotencyResult{
		ClientID:                "client",
		Key:                     "idem-key",
		Scope:                   "CREATE_ACCOUNT",
		RequestHash:             [32]byte{1, 2, 3},
		ExecutionStatus:         "SUCCEEDED",
		OriginalResponseSummary: V2ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: "created"},
		ManagementResult:        management,
		WALSequence:             1,
		EventSequenceStart:      1,
		EventSequenceEnd:        1,
		CommandSequence:         1,
		CreatedAt:               1,
		RetentionPolicy:         "permanent",
		SchemaVersion:           2,
		ResultKind:              "ACCOUNT_CREATED",
	}
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if _, ok := obj["orderId"]; ok {
		t.Fatalf("management result emitted orderId: %s", raw)
	}
	if _, ok := obj["matchesSummary"]; ok {
		t.Fatalf("management result emitted matchesSummary: %s", raw)
	}
	if _, ok := obj["managementResult"]; !ok {
		t.Fatalf("management result missing managementResult: %s", raw)
	}
	if _, ok := obj["expiresAt"]; !ok || string(obj["expiresAt"]) != "null" {
		t.Fatalf("expiresAt must be present and null: %s", raw)
	}
	var managementObj map[string]json.RawMessage
	if err := json.Unmarshal(obj["managementResult"], &managementObj); err != nil {
		t.Fatalf("managementResult: %v", err)
	}
	if len(managementObj) != 2 {
		t.Fatalf("ACCOUNT_CREATED managementResult keys = %d want 2: %s", len(managementObj), raw)
	}
}

func TestV2PayloadStructJSONKeys(t *testing.T) {
	payload := V2OrderAcceptedPayload{
		OrderID:       10,
		ClientOrderID: "client-order",
		RequestID:     "req",
		Origin:        "FUNDED",
		AccountID:     1,
		ReservationID: 2,
		Side:          "BID",
		OrderType:     "LIMIT",
		Price:         100,
		OriginalSize:  10,
		OrderVersion:  1,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	for _, key := range []string{
		"orderId", "clientOrderId", "requestId", "origin", "accountId",
		"reservationId", "side", "orderType", "price", "originalSize", "orderVersion",
	} {
		if _, ok := obj[key]; !ok {
			t.Fatalf("V2OrderAcceptedPayload missing key %q: %s", key, raw)
		}
	}
	if _, ok := obj["accountID"]; ok {
		t.Fatalf("V2OrderAcceptedPayload emitted accountID: %s", raw)
	}
}
