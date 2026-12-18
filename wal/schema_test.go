package wal

import (
	"reflect"
	"testing"
)

func schemaJSONKeys(t *testing.T, v any) []string {
	t.Helper()
	typ := reflect.TypeOf(v)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	keys := make([]string, 0, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		tag, ok := typ.Field(i).Tag.Lookup("json")
		if !ok {
			t.Fatalf("%s.%s missing json tag", typ.Name(), typ.Field(i).Name)
		}
		name := tag
		if comma := len(name); comma > 0 {
			for i, c := range name {
				if c == ',' {
					name = name[:i]
					break
				}
			}
		}
		keys = append(keys, name)
	}
	return keys
}

func assertJSONKeys(t *testing.T, name string, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s JSON keys = %v want %v", name, got, want)
	}
}

func TestSchemaEventBatchAndEnvelopeKeys(t *testing.T) {
	assertJSONKeys(t, "EventBatch", schemaJSONKeys(t, EventBatch{}), []string{
		"walSequence", "commandSequence", "commandType", "requestId",
		"idempotencyKey", "events", "createdAt", "idempotencyResult",
		"accountVersionChanges",
	})
	assertJSONKeys(t, "Event", schemaJSONKeys(t, Event{}), []string{"type", "data"})
	assertJSONKeys(t, "EventEnvelope", schemaJSONKeys(t, EventEnvelope{}), []string{
		"eventSequence", "eventType", "scope", "market", "timestamp", "payload",
	})
	assertJSONKeys(t, "AccountVersionChange", schemaJSONKeys(t, AccountVersionChange{}), []string{
		"accountId", "expectedSequence", "newSequence",
	})
}

func TestSchemaNoVersionOrOriginKeys(t *testing.T) {
	for name, v := range map[string]any{
		"EventBatch":        EventBatch{},
		"EventEnvelope":     EventEnvelope{},
		"OrderAccepted":     OrderAcceptedPayload{},
		"OrderRejected":     OrderRejectedPayload{},
		"TradeExecuted":     TradeExecutedPayload{},
		"JournalPosted":     JournalPostedPayload{},
		"TradeSettled":      TradeSettledPayload{},
		"IdempotencyResult": IdempotencyResult{},
	} {
		for _, key := range schemaJSONKeys(t, v) {
			switch key {
			case "schemaVersion", "payloadVersion", "origin":
				t.Fatalf("%s has removed key %q", name, key)
			}
		}
	}
}

func TestSchemaEventTypeConstants(t *testing.T) {
	want := []EventType{
		"AccountCreated", "AccountStatusChanged",
		"AssetCreated", "AssetStatusChanged",
		"FundsModePrepared", "FundsTradingActivated",
		"SimulatedCreditApplied", "JournalPosted",
		"ReservationCreated", "ReservationConsumed", "ReservationReleased",
		"TradeSettled",
		"OrderAccepted", "OrderRejected", "OrderOpened", "TradeExecuted",
		"OrderPartiallyFilled", "OrderFilled", "OrderCanceled",
	}
	got := []EventType{
		EventAccountCreated, EventAccountStatusChanged,
		EventAssetCreated, EventAssetStatusChanged,
		EventFundsModePrepared, EventFundsTradingActivated,
		EventSimulatedCreditApplied, EventJournalPosted,
		EventReservationCreated, EventReservationConsumed, EventReservationReleased,
		EventTradeSettled,
		EventOrderAccepted, EventOrderRejected, EventOrderOpened, EventTradeExecuted,
		EventOrderPartiallyFilled, EventOrderFilled, EventOrderCanceled,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event types = %v want %v", got, want)
	}
}

func TestSchemaCommandAndResultConstants(t *testing.T) {
	commands := []CommandType{
		CommandPlaceLimit, CommandPlaceMarket, CommandCancel,
		CommandCreateAccount, CommandChangeAccountStatus,
		CommandCreateAsset, CommandChangeAssetStatus,
		CommandSimulatedCredit, CommandPrepareFundsMode, CommandActivateFundsTrading,
	}
	wantCommands := []CommandType{
		"PLACE_LIMIT", "PLACE_MARKET", "CANCEL",
		"CREATE_ACCOUNT", "CHANGE_ACCOUNT_STATUS",
		"CREATE_ASSET", "CHANGE_ASSET_STATUS",
		"SIMULATED_CREDIT", "PREPARE_FUNDS_MODE", "ACTIVATE_FUNDS_TRADING",
	}
	if !reflect.DeepEqual(commands, wantCommands) {
		t.Fatalf("command types = %v want %v", commands, wantCommands)
	}
	kinds := []ResultKind{
		ResultOrder, ResultAccountCreated, ResultAccountStatusChanged,
		ResultAssetCreated, ResultAssetStatusChanged, ResultCreditApplied,
		ResultFundsModePrepared, ResultFundsTradingActivated,
	}
	wantKinds := []ResultKind{
		"ORDER", "ACCOUNT_CREATED", "ACCOUNT_STATUS_CHANGED",
		"ASSET_CREATED", "ASSET_STATUS_CHANGED", "CREDIT_APPLIED",
		"FUNDS_MODE_PREPARED", "FUNDS_TRADING_ACTIVATED",
	}
	if !reflect.DeepEqual(kinds, wantKinds) {
		t.Fatalf("result kinds = %v want %v", kinds, wantKinds)
	}
	if RetentionPolicyPermanent != "permanent" {
		t.Fatalf("retention policy = %q", RetentionPolicyPermanent)
	}
}

func TestSchemaPayloadKeys(t *testing.T) {
	cases := map[string]struct {
		value any
		want  []string
	}{
		"OrderAccepted": {OrderAcceptedPayload{}, []string{
			"orderId", "clientOrderId", "requestId", "accountId", "reservationId",
			"side", "orderType", "price", "originalSize", "orderVersion",
		}},
		"OrderRejected": {OrderRejectedPayload{}, []string{
			"orderId", "clientOrderId", "requestId", "accountId", "reservationId",
			"side", "orderType", "price", "originalSize", "reason", "orderVersion",
		}},
		"OrderOpened": {OrderOpenedPayload{}, []string{
			"orderId", "clientOrderId", "accountId", "reservationId", "side",
			"price", "remainingSize", "orderVersion", "placementSeq",
		}},
		"TradeExecuted": {TradeExecutedPayload{}, []string{
			"tradeId", "takerOrderId", "makerOrderId", "price", "quantity",
			"takerSide", "makerSide", "expectedTakerVersion", "expectedMakerVersion",
			"commandSequence", "requestId", "takerClientOrderId", "makerClientOrderId",
		}},
		"OrderPartiallyFilled": {OrderPartiallyFilledPayload{}, []string{
			"orderId", "clientOrderId", "accountId", "reservationId", "tradeId",
			"fillSize", "cumulativeFilledSize", "remainingSize", "orderVersion", "executedPrice",
		}},
		"OrderFilled": {OrderFilledPayload{}, []string{
			"orderId", "clientOrderId", "accountId", "reservationId", "tradeId",
			"fillSize", "cumulativeFilledSize", "remainingSize", "orderVersion", "executedPrice",
		}},
		"OrderCanceled": {OrderCanceledPayload{}, []string{
			"orderId", "clientOrderId", "requestId", "accountId", "reservationId",
			"canceledSize", "cumulativeFilledSize", "remainingSize", "orderVersion", "reason",
		}},
		"AccountCreated": {AccountCreatedPayload{}, []string{
			"accountId", "accountType", "status", "createdAt",
		}},
		"AccountStatusChanged": {AccountStatusChangedPayload{}, []string{
			"accountId", "expectedStatus", "newStatus", "reason", "actor",
		}},
		"AssetCreated": {AssetCreatedPayload{}, []string{
			"assetId", "scale", "status", "createdAt",
		}},
		"AssetStatusChanged": {AssetStatusChangedPayload{}, []string{
			"assetId", "expectedStatus", "newStatus", "reason",
		}},
		"FundsModePrepared": {FundsModePreparedPayload{}, []string{
			"controlVersion", "expectedPreviousFlags", "newFlags", "configHash", "reason", "actor",
		}},
		"FundsTradingActivated": {FundsTradingActivatedPayload{}, []string{
			"controlVersion", "expectedPreviousFlags", "newFlags", "configHash", "reason", "actor",
		}},
		"SimulatedCreditApplied": {SimulatedCreditAppliedPayload{}, []string{
			"creditId", "accountId", "assetId", "amount", "journalId",
			"sourceType", "sourceId", "sourceOrdinal", "requestId",
		}},
		"JournalPosted": {JournalPostedPayload{}, []string{
			"journalId", "sourceType", "sourceId", "sourceOrdinal",
			"assetId", "reservationId", "postings",
		}},
		"ReservationCreated": {ReservationCreatedPayload{}, []string{
			"reservationId", "accountId", "orderId", "assetId", "initialAmount",
			"remainingAmount", "consumedAmount", "releasedAmount", "status",
			"version", "fundingJournalId", "sourceOrdinal",
		}},
		"ReservationConsumed": {ReservationConsumedPayload{}, []string{
			"reservationId", "sourceType", "sourceId", "sourceOrdinal",
			"amount", "remainingBefore", "remainingAfter", "journalId", "reason",
		}},
		"ReservationReleased": {ReservationReleasedPayload{}, []string{
			"reservationId", "sourceType", "sourceId", "sourceOrdinal",
			"amount", "remainingBefore", "remainingAfter", "journalId", "reason",
		}},
		"TradeSettled": {TradeSettledPayload{}, []string{
			"tradeId", "settlementGroupId", "buyerAccountId", "sellerAccountId",
			"buyerReservationId", "sellerReservationId", "baseAssetId", "quoteAssetId",
			"baseAmount", "quoteAmount", "buyerConsumedQuote", "buyerReleasedQuote",
			"sellerConsumedBase", "sellerBaseReleased", "quoteJournalId", "baseJournalId",
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assertJSONKeys(t, name, schemaJSONKeys(t, tc.value), tc.want)
		})
	}
}
