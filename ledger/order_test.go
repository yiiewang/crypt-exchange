package ledger

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func TestValidateOrderRecordQuantities(t *testing.T) {
	state, err := NewGenesisState([]MarketBinding{testGenesisMarketBinding()}, 10)
	if err != nil {
		t.Fatal(err)
	}
	state.Accounts[1] = validTestAccount(1, wal.AccountActive, 1)
	state.Assets["BTC"] = validTestAsset("BTC")
	state.Assets["USDT"] = validTestAsset("USDT")
	state.Reservations[1] = Reservation{
		ReservationID: 1, AccountID: 1, OrderID: 1, AssetID: "USDT", InitialAmount: 1000,
		RemainingAmount: 1000, Status: wal.ReservationActive, Version: 1,
	}
	order := Order{
		OrderID: 1, ClientOrderID: "c1", Market: "BTCUSDT", AccountID: 1, ReservationID: 1,
		Side: wal.SideBid, OrderType: wal.OrderLimit, Price: 100, OriginalSize: 10,
		RemainingSize: 10, Status: OrderOpen, Version: 2, PlacementSeq: 1,
	}
	if err := validateOrderRecord(order, state); err != nil {
		t.Fatalf("valid open order: %v", err)
	}
	bad := order
	bad.RemainingSize = 9
	if err := validateOrderRecord(bad, state); err == nil {
		t.Fatal("expected open quantity error")
	}
	bad = order
	bad.Status = OrderPartiallyFilled
	bad.FilledSize = 4
	bad.RemainingSize = 6
	if err := validateOrderRecord(bad, state); err != nil {
		t.Fatalf("valid partial order: %v", err)
	}
	bad.RemainingSize = 10
	if err := validateOrderRecord(bad, state); err == nil {
		t.Fatal("expected partial quantity error")
	}
	rejected := Order{
		OrderID: 2, ClientOrderID: "r1", Market: "BTCUSDT", AccountID: 1,
		Side: wal.SideBid, OrderType: wal.OrderMarket, OriginalSize: 5,
		Status: OrderRejected, Version: 1,
	}
	if err := validateOrderRecord(rejected, state); err != nil {
		t.Fatalf("valid rejected order: %v", err)
	}
	rejected.ReservationID = 1
	if err := validateOrderRecord(rejected, state); err == nil {
		t.Fatal("expected rejected reservation error")
	}
}

func testOrderEvent(eventType wal.EventType, seq uint64, market string, payload wal.EventPayload) wal.Event {
	scope := wal.ScopeMarket
	if market == "" {
		scope = wal.ScopeGlobal
	}
	return wal.Event{
		Type: eventType,
		Data: wal.EventEnvelope{
			EventSequence: seq, EventType: eventType, Scope: scope,
			Market: market, Timestamp: 100, Payload: payload,
		},
	}
}

func applyManagementForTest(t *testing.T, state *StateStore, command wal.CommandType, eventType wal.EventType, payload wal.EventPayload) *StateStore {
	t.Helper()
	walSeq := state.Cursors.LastAppliedWALSequence + 1
	cmdSeq := state.Cursors.LastAppliedCommandSequence + 1
	eventSeq := state.Cursors.LastAppliedEventSequence + 1
	key := fmt.Sprintf("key-%d", walSeq)
	batch := wal.EventBatch{
		WALSequence: walSeq, CommandSequence: cmdSeq, CommandType: command,
		RequestID: "req-setup", IdempotencyKey: &key, CreatedAt: 100,
		Events: []wal.Event{{
			Type: eventType,
			Data: wal.EventEnvelope{
				EventSequence: eventSeq, EventType: eventType, Scope: wal.ScopeGlobal,
				Market: "", Timestamp: 100, Payload: payload,
			},
		}},
		AccountVersionChanges: []wal.AccountVersionChange{},
	}
	result := &wal.IdempotencyResult{
		ClientID: "setup-client", Key: key, Scope: command, RequestHash: [32]byte{1},
		ExecutionStatus:         wal.ExecutionSucceeded,
		OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
		WALSequence:             walSeq, CommandSequence: cmdSeq,
		EventSequenceStart: eventSeq, EventSequenceEnd: eventSeq,
		CreatedAt: 100, RetentionPolicy: wal.RetentionPolicyPermanent,
	}
	switch command {
	case wal.CommandCreateAccount:
		result.ResultKind = wal.ResultAccountCreated
		p := payload.(*wal.AccountCreatedPayload)
		id, at := p.AccountID, p.AccountType
		result.ManagementResult = &wal.ManagementResult{AccountID: &id, AccountType: &at}
	case wal.CommandCreateAsset:
		result.ResultKind = wal.ResultAssetCreated
		p := payload.(*wal.AssetCreatedPayload)
		id, scale := p.AssetID, p.Scale
		result.ManagementResult = &wal.ManagementResult{AssetID: &id, Scale: &scale}
	case wal.CommandPrepareFundsMode:
		result.ResultKind = wal.ResultFundsModePrepared
		p := payload.(*wal.FundsModePreparedPayload)
		v, h, mode, trading := p.ControlVersion, p.ConfigHash, true, false
		result.ManagementResult = &wal.ManagementResult{ControlVersion: &v, ConfigHash: &h, FundsModeEnabled: &mode, FundsTradingEnabled: &trading}
	case wal.CommandActivateFundsTrading:
		result.ResultKind = wal.ResultFundsTradingActivated
		p := payload.(*wal.FundsTradingActivatedPayload)
		v, h, mode, trading := p.ControlVersion, p.ConfigHash, true, true
		result.ManagementResult = &wal.ManagementResult{ControlVersion: &v, ConfigHash: &h, FundsModeEnabled: &mode, FundsTradingEnabled: &trading}
	case wal.CommandChangeAssetStatus:
		result.ResultKind = wal.ResultAssetStatusChanged
		p := payload.(*wal.AssetStatusChangedPayload)
		id, prev, next := p.AssetID, string(p.ExpectedStatus), string(p.NewStatus)
		result.ManagementResult = &wal.ManagementResult{AssetID: &id, PreviousStatus: &prev, NewStatus: &next}
	default:
		t.Fatalf("unsupported management command %q", command)
	}
	batch.IdempotencyResult = result
	next, err := ApplyBatch(state, batch, walSeq)
	if err != nil {
		t.Fatalf("apply management seq %d: %v", walSeq, err)
	}
	return next
}

// setupFundedOrderState builds a valid state with accounts, active BTC/USDT
// assets, funds mode/trading enabled and simulated credits.
func setupFundedOrderState(t *testing.T) *StateStore {
	t.Helper()
	state, err := NewGenesisState([]MarketBinding{testGenesisMarketBinding()}, 100)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	state = applyManagementForTest(t, state, wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1))
	state = applyManagementForTest(t, state, wal.CommandCreateAccount, wal.EventAccountCreated,
		&wal.AccountCreatedPayload{AccountID: 2, AccountType: wal.AccountUser, Status: wal.AccountActive, CreatedAt: 10})
	state = applyManagementForTest(t, state, wal.CommandCreateAccount, wal.EventAccountCreated,
		&wal.AccountCreatedPayload{AccountID: 3, AccountType: wal.AccountSystem, Status: wal.AccountActive, CreatedAt: 10})
	state = applyManagementForTest(t, state, wal.CommandCreateAsset, wal.EventAssetCreated, assetCreatedPayload("BTC"))
	state = applyManagementForTest(t, state, wal.CommandCreateAsset, wal.EventAssetCreated, assetCreatedPayload("USDT"))
	state = applyManagementForTest(t, state, wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, &wal.FundsModePreparedPayload{
		ControlVersion:        1,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		ConfigHash:            state.Control.ConfigHash, Reason: "prepare", Actor: wal.ActorSystem,
	})
	state = applyManagementForTest(t, state, wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, &wal.FundsTradingActivatedPayload{
		ControlVersion:        2,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
		ConfigHash:            state.Control.ConfigHash, Reason: "activate", Actor: wal.ActorSystem,
	})

	credit := func(walSeq, cmdSeq, firstEventSeq uint64, accountID uint64, assetID string, amount int64, creditID, journalID, sourceID uint64, requestID string, userSeq, systemSeq uint64) {
		t.Helper()
		creditPayload := newCreditPayload(accountID, assetID, amount, creditID, journalID, sourceID, requestID)
		journalPayload := newJournalPayload(3, accountID, assetID, amount, journalID, sourceID)
		batch := makeSimulatedCreditBatchAt(walSeq, cmdSeq, firstEventSeq, creditPayload, journalPayload,
			creditVersionChanges(accountID, 3, userSeq, systemSeq), false)
		next, err := ApplyBatch(state, batch, walSeq)
		if err != nil {
			t.Fatalf("credit apply walSeq %d: %v", walSeq, err)
		}
		state = next
	}
	// setup cursors: WAL=7, Command=7, Event=7, NextJournalID=1, NextCreditID=1.
	credit(8, 8, 8, 1, "USDT", 100000, 1, 1, 1, "req-credit-1", 1, 1)
	credit(9, 9, 10, 2, "BTC", 1000, 2, 2, 2, "req-credit-2", 1, 2)
	return state
}

func makeRestingLimitBatch(t *testing.T, state *StateStore, accountID uint64, side wal.Side, price, qty int64, clientOrderID, requestID string) wal.EventBatch {
	t.Helper()
	binding, ok := state.Markets["BTCUSDT"]
	if !ok {
		t.Fatal("market BTCUSDT missing")
	}
	walSeq := state.Cursors.LastAppliedWALSequence + 1
	cmdSeq := state.Cursors.LastAppliedCommandSequence + 1
	firstEvent := state.Cursors.LastAppliedEventSequence + 1
	orderID := state.Cursors.NextOrderID
	reservationID := state.Cursors.NextReservationID
	journalID := state.Cursors.NextJournalID
	assetID := binding.BaseAssetID
	reserve := qty
	if side == wal.SideBid {
		assetID = binding.QuoteAssetID
		reserve = price * qty
	}
	key := fmt.Sprintf("key-%d", walSeq)
	matches := []wal.MatchSummary{}
	orderIDCopy := orderID
	events := []wal.Event{
		testOrderEvent(wal.EventOrderAccepted, firstEvent, "BTCUSDT", &wal.OrderAcceptedPayload{
			OrderID: orderID, ClientOrderID: clientOrderID, RequestID: requestID,
			AccountID: accountID, ReservationID: reservationID, Side: side, OrderType: wal.OrderLimit,
			Price: price, OriginalSize: qty, OrderVersion: 1,
		}),
		testOrderEvent(wal.EventReservationCreated, firstEvent+1, "BTCUSDT", &wal.ReservationCreatedPayload{
			ReservationID: reservationID, AccountID: accountID, OrderID: orderID, AssetID: assetID,
			InitialAmount: reserve, RemainingAmount: reserve, Status: wal.ReservationActive,
			Version: 1, FundingJournalID: journalID, SourceOrdinal: 1,
		}),
		testOrderEvent(wal.EventJournalPosted, firstEvent+2, "BTCUSDT", &wal.JournalPostedPayload{
			JournalID: journalID, SourceType: wal.JournalOrderFunding, SourceID: orderID,
			SourceOrdinal: 1, AssetID: assetID, ReservationID: reservationID,
			Postings: []wal.Posting{
				{AccountID: accountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: assetID, Direction: wal.DirectionDebit, Amount: reserve},
				{AccountID: accountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: assetID, Direction: wal.DirectionCredit, Amount: reserve},
			},
		}),
		testOrderEvent(wal.EventOrderOpened, firstEvent+3, "BTCUSDT", &wal.OrderOpenedPayload{
			OrderID: orderID, ClientOrderID: clientOrderID, AccountID: accountID,
			ReservationID: reservationID, Side: side, Price: price, RemainingSize: qty,
			OrderVersion: 2, PlacementSeq: state.LastPlacementSeq + 1,
		}),
	}
	accountSeq := state.Accounts[accountID].Sequence
	return wal.EventBatch{
		WALSequence: walSeq, CommandSequence: cmdSeq, CommandType: wal.CommandPlaceLimit,
		RequestID: requestID, IdempotencyKey: &key, Events: events, CreatedAt: 100,
		IdempotencyResult: &wal.IdempotencyResult{
			ClientID: "client-1", Key: key, Scope: wal.CommandPlaceLimit, RequestHash: [32]byte{1},
			ExecutionStatus:         wal.ExecutionSucceeded,
			OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
			OrderID:                 &orderIDCopy, MatchesSummary: &matches,
			WALSequence: walSeq, EventSequenceStart: firstEvent, EventSequenceEnd: firstEvent + 3,
			CommandSequence: cmdSeq, CreatedAt: 100,
			RetentionPolicy: wal.RetentionPolicyPermanent, ResultKind: wal.ResultOrder,
		},
		AccountVersionChanges: []wal.AccountVersionChange{
			{AccountID: accountID, ExpectedSequence: accountSeq, NewSequence: accountSeq + 1},
		},
	}
}

func makeCancelBatch(t *testing.T, state *StateStore, orderID uint64, requestID string) wal.EventBatch {
	t.Helper()
	order, ok := state.Orders[orderID]
	if !ok {
		t.Fatalf("order %d missing", orderID)
	}
	reservation, ok := state.Reservations[order.ReservationID]
	if !ok {
		t.Fatalf("reservation %d missing", order.ReservationID)
	}
	walSeq := state.Cursors.LastAppliedWALSequence + 1
	cmdSeq := state.Cursors.LastAppliedCommandSequence + 1
	firstEvent := state.Cursors.LastAppliedEventSequence + 1
	journalID := state.Cursors.NextJournalID
	key := fmt.Sprintf("key-%d", walSeq)
	releaseAmount := reservation.RemainingAmount
	matches := []wal.MatchSummary{}
	orderIDCopy := order.OrderID
	events := []wal.Event{
		testOrderEvent(wal.EventOrderCanceled, firstEvent, order.Market, &wal.OrderCanceledPayload{
			OrderID: order.OrderID, ClientOrderID: order.ClientOrderID, RequestID: requestID,
			AccountID: order.AccountID, ReservationID: order.ReservationID,
			CanceledSize: order.RemainingSize, CumulativeFilledSize: order.FilledSize,
			RemainingSize: 0, OrderVersion: order.Version + 1, Reason: wal.OrderCanceledByClient,
		}),
		testOrderEvent(wal.EventJournalPosted, firstEvent+1, order.Market, &wal.JournalPostedPayload{
			JournalID: journalID, SourceType: wal.JournalOrderCancellation, SourceID: order.OrderID,
			SourceOrdinal: 1, AssetID: reservation.AssetID, ReservationID: order.ReservationID,
			Postings: []wal.Posting{
				{AccountID: reservation.AccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: reservation.AssetID, Direction: wal.DirectionDebit, Amount: releaseAmount},
				{AccountID: reservation.AccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: reservation.AssetID, Direction: wal.DirectionCredit, Amount: releaseAmount},
			},
		}),
		testOrderEvent(wal.EventReservationReleased, firstEvent+2, order.Market, &wal.ReservationReleasedPayload{
			ReservationID: order.ReservationID, SourceType: wal.ReservationOrderCancellation,
			SourceID: order.OrderID, SourceOrdinal: 1, Amount: releaseAmount,
			RemainingBefore: releaseAmount, RemainingAfter: 0,
			JournalID: journalID, Reason: wal.ReservationReasonOrderCancellation,
		}),
	}
	accountSeq := state.Accounts[order.AccountID].Sequence
	return wal.EventBatch{
		WALSequence: walSeq, CommandSequence: cmdSeq, CommandType: wal.CommandCancel,
		RequestID: requestID, IdempotencyKey: &key, Events: events, CreatedAt: 100,
		IdempotencyResult: &wal.IdempotencyResult{
			ClientID: "client-1", Key: key, Scope: wal.CommandCancel, RequestHash: [32]byte{2},
			ExecutionStatus:         wal.ExecutionSucceeded,
			OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
			OrderID:                 &orderIDCopy, MatchesSummary: &matches,
			WALSequence: walSeq, EventSequenceStart: firstEvent, EventSequenceEnd: firstEvent + 2,
			CommandSequence: cmdSeq, CreatedAt: 100,
			RetentionPolicy: wal.RetentionPolicyPermanent, ResultKind: wal.ResultOrder,
		},
		AccountVersionChanges: []wal.AccountVersionChange{
			{AccountID: order.AccountID, ExpectedSequence: accountSeq, NewSequence: accountSeq + 1},
		},
	}
}

func makeMarketRejectedBatch(t *testing.T, state *StateStore, clientOrderID, requestID string) wal.EventBatch {
	t.Helper()
	walSeq := state.Cursors.LastAppliedWALSequence + 1
	cmdSeq := state.Cursors.LastAppliedCommandSequence + 1
	firstEvent := state.Cursors.LastAppliedEventSequence + 1
	orderID := state.Cursors.NextOrderID
	key := fmt.Sprintf("key-%d", walSeq)
	matches := []wal.MatchSummary{}
	orderIDCopy := orderID
	events := []wal.Event{
		testOrderEvent(wal.EventOrderRejected, firstEvent, "BTCUSDT", &wal.OrderRejectedPayload{
			OrderID: orderID, ClientOrderID: clientOrderID, RequestID: requestID,
			AccountID: 1, ReservationID: 0, Side: wal.SideBid, OrderType: wal.OrderMarket,
			Price: 0, OriginalSize: 5, Reason: wal.OrderRejectedInsufficientLiquidity, OrderVersion: 1,
		}),
	}
	return wal.EventBatch{
		WALSequence: walSeq, CommandSequence: cmdSeq, CommandType: wal.CommandPlaceMarket,
		RequestID: requestID, IdempotencyKey: &key, Events: events, CreatedAt: 100,
		IdempotencyResult: &wal.IdempotencyResult{
			ClientID: "client-1", Key: key, Scope: wal.CommandPlaceMarket, RequestHash: [32]byte{3},
			ExecutionStatus:         wal.ExecutionRejected,
			OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 400, Outcome: "REJECTED", Message: string(wal.OrderRejectedInsufficientLiquidity)},
			OrderID:                 &orderIDCopy, MatchesSummary: &matches,
			WALSequence: walSeq, EventSequenceStart: firstEvent, EventSequenceEnd: firstEvent,
			CommandSequence: cmdSeq, CreatedAt: 100,
			RetentionPolicy: wal.RetentionPolicyPermanent, ResultKind: wal.ResultOrder,
		},
		AccountVersionChanges: []wal.AccountVersionChange{},
	}
}

func makeCrossingLimitBatch(t *testing.T, state *StateStore, takerAccountID, makerOrderID uint64, qty int64, takerClientOrderID, makerClientOrderID, requestID string) wal.EventBatch {
	t.Helper()
	binding, ok := state.Markets["BTCUSDT"]
	if !ok {
		t.Fatal("market BTCUSDT missing")
	}
	maker, ok := state.Orders[makerOrderID]
	if !ok {
		t.Fatalf("maker order %d missing", makerOrderID)
	}
	makerReservation, ok := state.Reservations[maker.ReservationID]
	if !ok {
		t.Fatalf("maker reservation %d missing", maker.ReservationID)
	}
	if maker.Side != wal.SideAsk {
		t.Fatalf("maker side = %s, want ASK", maker.Side)
	}
	walSeq := state.Cursors.LastAppliedWALSequence + 1
	cmdSeq := state.Cursors.LastAppliedCommandSequence + 1
	firstEvent := state.Cursors.LastAppliedEventSequence + 1
	orderID := state.Cursors.NextOrderID
	reservationID := state.Cursors.NextReservationID
	tradeID := state.Cursors.NextTradeID
	fundingJournalID := state.Cursors.NextJournalID
	quoteJournalID := fundingJournalID + 1
	baseJournalID := fundingJournalID + 2
	price := maker.Price
	quoteAmount := price * qty
	reserve := quoteAmount
	makerRemainingAfter := maker.RemainingSize - qty
	makerCumulative := maker.FilledSize + qty
	key := fmt.Sprintf("key-%d", walSeq)
	orderIDCopy := orderID
	matches := []wal.MatchSummary{{MakerOrderID: maker.OrderID, Price: price, Size: qty}}
	events := []wal.Event{
		testOrderEvent(wal.EventOrderAccepted, firstEvent, "BTCUSDT", &wal.OrderAcceptedPayload{
			OrderID: orderID, ClientOrderID: takerClientOrderID, RequestID: requestID,
			AccountID: takerAccountID, ReservationID: reservationID, Side: wal.SideBid, OrderType: wal.OrderLimit,
			Price: price, OriginalSize: qty, OrderVersion: 1,
		}),
		testOrderEvent(wal.EventReservationCreated, firstEvent+1, "BTCUSDT", &wal.ReservationCreatedPayload{
			ReservationID: reservationID, AccountID: takerAccountID, OrderID: orderID, AssetID: binding.QuoteAssetID,
			InitialAmount: reserve, RemainingAmount: reserve, Status: wal.ReservationActive,
			Version: 1, FundingJournalID: fundingJournalID, SourceOrdinal: 1,
		}),
		testOrderEvent(wal.EventJournalPosted, firstEvent+2, "BTCUSDT", &wal.JournalPostedPayload{
			JournalID: fundingJournalID, SourceType: wal.JournalOrderFunding, SourceID: orderID,
			SourceOrdinal: 1, AssetID: binding.QuoteAssetID, ReservationID: reservationID,
			Postings: []wal.Posting{
				{AccountID: takerAccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.QuoteAssetID, Direction: wal.DirectionDebit, Amount: reserve},
				{AccountID: takerAccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: binding.QuoteAssetID, Direction: wal.DirectionCredit, Amount: reserve},
			},
		}),
		testOrderEvent(wal.EventTradeExecuted, firstEvent+3, "BTCUSDT", &wal.TradeExecutedPayload{
			TradeID: tradeID, TakerOrderID: orderID, MakerOrderID: maker.OrderID,
			Price: price, Quantity: qty, TakerSide: wal.SideBid, MakerSide: maker.Side,
			ExpectedTakerVersion: 1, ExpectedMakerVersion: maker.Version,
			CommandSequence: cmdSeq, RequestID: requestID,
			TakerClientOrderID: takerClientOrderID, MakerClientOrderID: makerClientOrderID,
		}),
	}
	if makerRemainingAfter == 0 {
		events = append(events, testOrderEvent(wal.EventOrderFilled, firstEvent+4, "BTCUSDT", &wal.OrderFilledPayload{
			OrderID: maker.OrderID, ClientOrderID: makerClientOrderID, AccountID: maker.AccountID,
			ReservationID: maker.ReservationID, TradeID: tradeID, FillSize: qty,
			CumulativeFilledSize: makerCumulative, RemainingSize: 0, OrderVersion: maker.Version + 1,
			ExecutedPrice: price,
		}))
	} else {
		events = append(events, testOrderEvent(wal.EventOrderPartiallyFilled, firstEvent+4, "BTCUSDT", &wal.OrderPartiallyFilledPayload{
			OrderID: maker.OrderID, ClientOrderID: makerClientOrderID, AccountID: maker.AccountID,
			ReservationID: maker.ReservationID, TradeID: tradeID, FillSize: qty,
			CumulativeFilledSize: makerCumulative, RemainingSize: makerRemainingAfter, OrderVersion: maker.Version + 1,
			ExecutedPrice: price,
		}))
	}
	events = append(events,
		testOrderEvent(wal.EventOrderFilled, firstEvent+5, "BTCUSDT", &wal.OrderFilledPayload{
			OrderID: orderID, ClientOrderID: takerClientOrderID, AccountID: takerAccountID,
			ReservationID: reservationID, TradeID: tradeID, FillSize: qty,
			CumulativeFilledSize: qty, RemainingSize: 0, OrderVersion: 2, ExecutedPrice: price,
		}),
		testOrderEvent(wal.EventJournalPosted, firstEvent+6, "BTCUSDT", &wal.JournalPostedPayload{
			JournalID: quoteJournalID, SourceType: wal.JournalTradeSettlement, SourceID: tradeID,
			SourceOrdinal: 1, AssetID: binding.QuoteAssetID, ReservationID: reservationID,
			Postings: []wal.Posting{
				{AccountID: takerAccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: binding.QuoteAssetID, Direction: wal.DirectionDebit, Amount: quoteAmount},
				{AccountID: maker.AccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.QuoteAssetID, Direction: wal.DirectionCredit, Amount: quoteAmount},
			},
		}),
		testOrderEvent(wal.EventJournalPosted, firstEvent+7, "BTCUSDT", &wal.JournalPostedPayload{
			JournalID: baseJournalID, SourceType: wal.JournalTradeSettlement, SourceID: tradeID,
			SourceOrdinal: 2, AssetID: binding.BaseAssetID, ReservationID: maker.ReservationID,
			Postings: []wal.Posting{
				{AccountID: maker.AccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: binding.BaseAssetID, Direction: wal.DirectionDebit, Amount: qty},
				{AccountID: takerAccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.BaseAssetID, Direction: wal.DirectionCredit, Amount: qty},
			},
		}),
		testOrderEvent(wal.EventReservationConsumed, firstEvent+8, "BTCUSDT", &wal.ReservationConsumedPayload{
			ReservationID: reservationID, SourceType: wal.ReservationTradeSettlement,
			SourceID: tradeID, SourceOrdinal: 1, Amount: quoteAmount,
			RemainingBefore: reserve, RemainingAfter: 0, JournalID: quoteJournalID,
			Reason: wal.ReservationReasonTradeSettlement,
		}),
		testOrderEvent(wal.EventReservationConsumed, firstEvent+9, "BTCUSDT", &wal.ReservationConsumedPayload{
			ReservationID: maker.ReservationID, SourceType: wal.ReservationTradeSettlement,
			SourceID: tradeID, SourceOrdinal: 1, Amount: qty,
			RemainingBefore: makerReservation.RemainingAmount, RemainingAfter: makerRemainingAfter,
			JournalID: baseJournalID, Reason: wal.ReservationReasonTradeSettlement,
		}),
		testOrderEvent(wal.EventTradeSettled, firstEvent+10, "BTCUSDT", &wal.TradeSettledPayload{
			TradeID: tradeID, SettlementGroupID: tradeID,
			BuyerAccountID: takerAccountID, SellerAccountID: maker.AccountID,
			BuyerReservationID: reservationID, SellerReservationID: maker.ReservationID,
			BaseAssetID: binding.BaseAssetID, QuoteAssetID: binding.QuoteAssetID,
			BaseAmount: qty, QuoteAmount: quoteAmount, BuyerConsumedQuote: quoteAmount,
			BuyerReleasedQuote: 0, SellerConsumedBase: qty, SellerBaseReleased: 0,
			QuoteJournalID: quoteJournalID, BaseJournalID: baseJournalID,
		}),
	)
	ids := []uint64{takerAccountID, maker.AccountID}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	changes := make([]wal.AccountVersionChange, 0, len(ids))
	for _, id := range ids {
		if len(changes) > 0 && changes[len(changes)-1].AccountID == id {
			continue
		}
		seq := state.Accounts[id].Sequence
		changes = append(changes, wal.AccountVersionChange{AccountID: id, ExpectedSequence: seq, NewSequence: seq + 1})
	}
	return wal.EventBatch{
		WALSequence: walSeq, CommandSequence: cmdSeq, CommandType: wal.CommandPlaceLimit,
		RequestID: requestID, IdempotencyKey: &key, Events: events, CreatedAt: 100,
		IdempotencyResult: &wal.IdempotencyResult{
			ClientID: "client-1", Key: key, Scope: wal.CommandPlaceLimit, RequestHash: [32]byte{4},
			ExecutionStatus:         wal.ExecutionSucceeded,
			OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
			OrderID:                 &orderIDCopy, MatchesSummary: &matches,
			WALSequence: walSeq, EventSequenceStart: firstEvent, EventSequenceEnd: firstEvent + 10,
			CommandSequence: cmdSeq, CreatedAt: 100,
			RetentionPolicy: wal.RetentionPolicyPermanent, ResultKind: wal.ResultOrder,
		},
		AccountVersionChanges: changes,
	}
}

func setEventClientOrderID(t *testing.T, batch *wal.EventBatch, eventType wal.EventType, field, invalid string) {
	t.Helper()
	found := false
	for i := range batch.Events {
		if batch.Events[i].Type != eventType {
			continue
		}
		found = true
		switch p := batch.Events[i].Data.Payload.(type) {
		case *wal.OrderAcceptedPayload:
			p.ClientOrderID = invalid
		case *wal.OrderRejectedPayload:
			p.ClientOrderID = invalid
		case *wal.OrderOpenedPayload:
			p.ClientOrderID = invalid
		case *wal.TradeExecutedPayload:
			if field == "maker" {
				p.MakerClientOrderID = invalid
			} else {
				p.TakerClientOrderID = invalid
			}
		case *wal.OrderPartiallyFilledPayload:
			p.ClientOrderID = invalid
		case *wal.OrderFilledPayload:
			p.ClientOrderID = invalid
		case *wal.OrderCanceledPayload:
			p.ClientOrderID = invalid
		default:
			t.Fatalf("unexpected payload type %T for %s", batch.Events[i].Data.Payload, eventType)
		}
	}
	if !found {
		t.Fatalf("event %s not found in batch", eventType)
	}
}

func TestApplyRejectsInvalidClientOrderID(t *testing.T) {
	invalidValues := []string{"", "bad id", strings.Repeat("a", 65), "bad\x7f", "中"}
	restingAskState := func(t *testing.T) *StateStore {
		t.Helper()
		state := setupFundedOrderState(t)
		batch := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 5, "maker-1", "req-maker")
		return mustApplyForTest(t, state, batch, batch.WALSequence)
	}
	cases := []struct {
		name      string
		eventType wal.EventType
		field     string
		build     func(t *testing.T) (*StateStore, wal.EventBatch)
	}{
		{"order_accepted", wal.EventOrderAccepted, "client", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := setupFundedOrderState(t)
			return state, makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
		}},
		{"order_opened", wal.EventOrderOpened, "client", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := setupFundedOrderState(t)
			return state, makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
		}},
		{"order_rejected", wal.EventOrderRejected, "client", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := setupFundedOrderState(t)
			return state, makeMarketRejectedBatch(t, state, "c1", "req-reject")
		}},
		{"order_canceled", wal.EventOrderCanceled, "client", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := setupFundedOrderState(t)
			batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
			state = mustApplyForTest(t, state, batch, batch.WALSequence)
			return state, makeCancelBatch(t, state, 1, "req-cancel")
		}},
		{"trade_executed_taker", wal.EventTradeExecuted, "taker", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := restingAskState(t)
			return state, makeCrossingLimitBatch(t, state, 1, 1, 5, "taker-1", "maker-1", "req-cross")
		}},
		{"trade_executed_maker", wal.EventTradeExecuted, "maker", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := restingAskState(t)
			return state, makeCrossingLimitBatch(t, state, 1, 1, 5, "taker-1", "maker-1", "req-cross")
		}},
		{"order_partially_filled", wal.EventOrderPartiallyFilled, "client", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := restingAskState(t)
			return state, makeCrossingLimitBatch(t, state, 1, 1, 3, "taker-1", "maker-1", "req-cross")
		}},
		{"order_filled_maker", wal.EventOrderFilled, "client", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := restingAskState(t)
			batch := makeCrossingLimitBatch(t, state, 1, 1, 5, "taker-1", "maker-1", "req-cross")
			// Mutate only the maker OrderFilled (the first OrderFilled event).
			return state, batch
		}},
		{"order_filled_taker", wal.EventOrderFilled, "client", func(t *testing.T) (*StateStore, wal.EventBatch) {
			state := restingAskState(t)
			return state, makeCrossingLimitBatch(t, state, 1, 1, 5, "taker-1", "maker-1", "req-cross")
		}},
	}
	for _, tc := range cases {
		for _, invalid := range invalidValues {
			name := fmt.Sprintf("%s/%q", tc.name, invalid)
			t.Run(name, func(t *testing.T) {
				state, batch := tc.build(t)
				base := state.Clone()
				beforeBatch := batch
				setEventClientOrderID(t, &batch, tc.eventType, tc.field, invalid)
				_ = beforeBatch
				if _, err := ApplyBatch(state, batch, batch.WALSequence); !errors.Is(err, ErrInvalidOrder) {
					t.Fatalf("error = %v, want ErrInvalidOrder", err)
				}
				if !reflect.DeepEqual(state, base) {
					t.Fatal("rejected batch mutated current state")
				}
			})
		}
	}
}

func TestValidateOrderRecordRejectsInvalidClientOrderID(t *testing.T) {
	state := setupFundedOrderState(t)
	batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
	state = mustApplyForTest(t, state, batch, batch.WALSequence)
	order := state.Orders[1]
	if err := validateOrderRecord(order, state); err != nil {
		t.Fatalf("valid order record: %v", err)
	}
	for _, invalid := range []string{"", "bad id", strings.Repeat("a", 65), "bad\x7f", "中"} {
		bad := order
		bad.ClientOrderID = invalid
		if err := validateOrderRecord(bad, state); !errors.Is(err, ErrInvalidOrder) {
			t.Fatalf("invalid clientOrderId %q error = %v, want ErrInvalidOrder", invalid, err)
		}
		clone := state.Clone()
		clone.Orders[1] = bad
		if err := clone.validateInvariants(); !errors.Is(err, ErrInvalidState) {
			t.Fatalf("validateInvariants invalid clientOrderId %q error = %v, want ErrInvalidState", invalid, err)
		}
	}
}

func TestGenesisEmptyAssetsAllowedAndRuntimeRejectsTrading(t *testing.T) {
	state, err := NewGenesisState([]MarketBinding{testGenesisMarketBinding()}, 10)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	if err := state.validateInvariants(); err != nil {
		t.Fatalf("genesis without assets must satisfy static invariants: %v", err)
	}
	state = applyManagementForTest(t, state, wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1))
	// Static invariants still allow missing assets.
	if err := state.validateInvariants(); err != nil {
		t.Fatalf("account without assets invariants: %v", err)
	}
	state = applyManagementForTest(t, state, wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, &wal.FundsModePreparedPayload{
		ControlVersion:        1,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		ConfigHash:            state.Control.ConfigHash, Reason: "prepare", Actor: wal.ActorSystem,
	})
	state = applyManagementForTest(t, state, wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, &wal.FundsTradingActivatedPayload{
		ControlVersion:        2,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
		ConfigHash:            state.Control.ConfigHash, Reason: "activate", Actor: wal.ActorSystem,
	})
	base := state.Clone()
	orderBatch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
	if _, err := ApplyBatch(state, orderBatch, orderBatch.WALSequence); !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("order apply missing asset error = %v, want ErrAssetNotFound", err)
	}
	if !reflect.DeepEqual(state, base) {
		t.Fatal("rejected order mutated state")
	}
	creditPayload := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit")
	journalPayload := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
	creditBatch := makeSimulatedCreditBatchAt(
		state.Cursors.LastAppliedWALSequence+1,
		state.Cursors.LastAppliedCommandSequence+1,
		state.Cursors.LastAppliedEventSequence+1,
		creditPayload, journalPayload,
		creditVersionChanges(1, 2, state.Accounts[1].Sequence, 1), false)
	if _, err := ApplyBatch(state, creditBatch, creditBatch.WALSequence); !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("credit apply missing asset error = %v, want ErrAssetNotFound", err)
	}
	if !reflect.DeepEqual(state, base) {
		t.Fatal("rejected credit mutated state")
	}
}

func TestMarketAssetDisabledRejectsNewTradingButKeepsHistory(t *testing.T) {
	state := setupFundedOrderState(t)
	resting := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
	state = mustApplyForTest(t, state, resting, resting.WALSequence)

	disabled := state.Clone()
	for _, assetID := range []string{"BTC", "USDT"} {
		asset := disabled.Assets[assetID]
		asset.Status = wal.AssetDisabled
		disabled.Assets[assetID] = asset
	}
	if err := disabled.validateInvariants(); err != nil {
		t.Fatalf("disabled assets with history must satisfy static invariants: %v", err)
	}
	record, err := EncodeSnapshotRecord(disabled)
	if err != nil {
		t.Fatalf("encode disabled-asset snapshot: %v", err)
	}
	if _, err := DecodeSnapshotRecord(record, []MarketBinding{testGenesisMarketBinding()}, 100); err != nil {
		t.Fatalf("decode disabled-asset snapshot: %v", err)
	}

	base := disabled.Clone()
	orderBatch := makeRestingLimitBatch(t, disabled, 2, wal.SideAsk, 100, 5, "maker-1", "req-maker")
	if _, err := ApplyBatch(disabled, orderBatch, orderBatch.WALSequence); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("disabled asset order error = %v, want ErrInvalidTransition", err)
	}
	if !reflect.DeepEqual(disabled, base) {
		t.Fatal("rejected order mutated disabled-asset state")
	}
	creditPayload := newCreditPayload(1, "USDT", 500, 3, 4, 3, "req-credit")
	journalPayload := newJournalPayload(3, 1, "USDT", 500, 4, 3)
	creditBatch := makeSimulatedCreditBatchAt(
		disabled.Cursors.LastAppliedWALSequence+1,
		disabled.Cursors.LastAppliedCommandSequence+1,
		disabled.Cursors.LastAppliedEventSequence+1,
		creditPayload, journalPayload,
		creditVersionChanges(1, 3, disabled.Accounts[1].Sequence, disabled.Accounts[3].Sequence), false)
	if _, err := ApplyBatch(disabled, creditBatch, creditBatch.WALSequence); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("disabled asset credit error = %v, want ErrInvalidTransition", err)
	}
	if !reflect.DeepEqual(disabled, base) {
		t.Fatal("rejected credit mutated disabled-asset state")
	}

	// Removing an asset referenced by history has no event and must fail static invariants.
	deleted := state.Clone()
	delete(deleted.Assets, "BTC")
	if err := deleted.validateInvariants(); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("deleted historical asset invariants error = %v, want ErrInvalidState", err)
	}
}

// setupFZScaleZeroFundedState builds a funded trading state whose assets use
// scale 0 so quoteAmount == price*qty for crossing-order fixtures (the generic
// setupFundedOrderState uses scale 8 for USDT). It uses real ApplyBatch steps.
func setupFZScaleZeroFundedState(t *testing.T) *StateStore {
	t.Helper()
	state, err := NewGenesisState([]MarketBinding{testGenesisMarketBinding()}, 100)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	state = applyManagementForTest(t, state, wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1))
	state = applyManagementForTest(t, state, wal.CommandCreateAccount, wal.EventAccountCreated,
		&wal.AccountCreatedPayload{AccountID: 2, AccountType: wal.AccountUser, Status: wal.AccountActive, CreatedAt: 10})
	state = applyManagementForTest(t, state, wal.CommandCreateAccount, wal.EventAccountCreated,
		&wal.AccountCreatedPayload{AccountID: 3, AccountType: wal.AccountSystem, Status: wal.AccountActive, CreatedAt: 10})
	state = applyManagementForTest(t, state, wal.CommandCreateAsset, wal.EventAssetCreated,
		&wal.AssetCreatedPayload{AssetID: "BTC", Scale: 0, Status: wal.AssetActive, CreatedAt: 10})
	state = applyManagementForTest(t, state, wal.CommandCreateAsset, wal.EventAssetCreated,
		&wal.AssetCreatedPayload{AssetID: "USDT", Scale: 0, Status: wal.AssetActive, CreatedAt: 10})
	state = applyManagementForTest(t, state, wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, &wal.FundsModePreparedPayload{
		ControlVersion:        1,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		ConfigHash:            state.Control.ConfigHash, Reason: "prepare", Actor: wal.ActorSystem,
	})
	state = applyManagementForTest(t, state, wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, &wal.FundsTradingActivatedPayload{
		ControlVersion:        2,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
		ConfigHash:            state.Control.ConfigHash, Reason: "activate", Actor: wal.ActorSystem,
	})
	applyCredit := func(walSeq, cmdSeq, firstEventSeq uint64, accountID uint64, assetID string, amount int64, creditID, journalID, sourceID uint64, requestID string, userSeq, systemSeq uint64) {
		t.Helper()
		credit := newCreditPayload(accountID, assetID, amount, creditID, journalID, sourceID, requestID)
		journal := newJournalPayload(3, accountID, assetID, amount, journalID, sourceID)
		batch := makeSimulatedCreditBatchAt(walSeq, cmdSeq, firstEventSeq, credit, journal,
			creditVersionChanges(accountID, 3, userSeq, systemSeq), false)
		next, err := ApplyBatch(state, batch, walSeq)
		if err != nil {
			t.Fatalf("credit apply walSeq %d: %v", walSeq, err)
		}
		state = next
	}
	applyCredit(8, 8, 8, 1, "USDT", 100000, 1, 1, 1, "req-credit-1", 1, 1)
	applyCredit(9, 9, 10, 2, "BTC", 1000, 2, 2, 2, "req-credit-2", 1, 2)
	return state
}

func fz07RestingBidState(t *testing.T) (*StateStore, *StateStore) {
	t.Helper()
	state := setupFundedOrderState(t)
	base := state.Clone()
	return state, base
}

// TestStage36FZ07FundingCreatedUniqueAndBalanced verifies FZ-07 that a funded
// order creates exactly one CREATED reservation entry with frozen fields,
// Version=1, SourceOrdinal=1, amount/remaining chain and FundingJournalID, and
// that the funding journal is linked bidirectionally to the reservation with
// balanced debit/credit postings.
func TestStage36FZ07FundingCreatedUniqueAndBalanced(t *testing.T) {
	state := setupFundedOrderState(t)
	base := state.Clone()
	beforePlacement := state.LastPlacementSeq
	batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "fz07-bid", "req-fz07")
	next := mustApplyForTest(t, state, batch, batch.WALSequence)
	if !reflect.DeepEqual(state, base) {
		t.Fatal("funded order ApplyBatch mutated current state")
	}
	if beforePlacement != 0 || next.LastPlacementSeq != 1 {
		t.Fatalf("placement seq before=%d after=%d, want 0/1", beforePlacement, next.LastPlacementSeq)
	}

	order, ok := next.Orders[1]
	if !ok {
		t.Fatal("order 1 missing")
	}
	reservation, ok := next.Reservations[1]
	if !ok {
		t.Fatal("reservation 1 missing")
	}
	if order.ReservationID != 1 || reservation.OrderID != 1 || reservation.AccountID != 1 ||
		reservation.AssetID != "USDT" || reservation.InitialAmount != 1000 ||
		reservation.RemainingAmount != 1000 || reservation.ConsumedAmount != 0 ||
		reservation.ReleasedAmount != 0 || reservation.Version != 1 ||
		reservation.Status != wal.ReservationActive {
		t.Fatalf("unexpected reservation: %+v (order=%+v)", reservation, order)
	}

	var entries []ReservationEntry
	for _, entry := range next.ReservationEntries {
		if entry.ReservationID == reservation.ReservationID {
			entries = append(entries, entry)
		}
	}
	if len(entries) != 1 {
		t.Fatalf("reservation %d entries = %d, want exactly one CREATED", reservation.ReservationID, len(entries))
	}
	entry := entries[0]
	reservationCreated := batch.Events[1].Data.Payload.(*wal.ReservationCreatedPayload)
	fundingJournalID := reservationCreated.FundingJournalID
	if entry.MutationType != MutationCreated ||
		entry.SourceType != wal.ReservationOrderFunding ||
		entry.Reason != reservationReasonOrderFunding ||
		entry.SourceID != order.OrderID ||
		entry.SourceOrdinal != 1 ||
		entry.Amount != 1000 ||
		entry.RemainingBefore != 0 ||
		entry.RemainingAfter != 1000 ||
		entry.JournalID != fundingJournalID ||
		entry.EventSequence != batch.Events[1].Data.EventSequence ||
		entry.CommandSequence != batch.CommandSequence {
		t.Fatalf("CREATED entry = %+v", entry)
	}
	if reservation.Version != uint64(len(entries)) {
		t.Fatalf("reservation version = %d, entries = %d", reservation.Version, len(entries))
	}
	entryKey := reservationEntryKey(entry)
	if _, ok := next.ReservationEntries[entryKey]; !ok {
		t.Fatalf("entry key %+v missing", entryKey)
	}
	sourceKey := ReservationEntrySourceKey{
		ReservationID: reservation.ReservationID,
		SourceType:    wal.ReservationOrderFunding,
		SourceID:      order.OrderID,
		SourceOrdinal: 1,
	}
	if next.ReservationEntrySources[sourceKey] != entryKey {
		t.Fatalf("entry source mapping = %+v, want %+v", next.ReservationEntrySources[sourceKey], entryKey)
	}

	journal, ok := next.Journals[fundingJournalID]
	if !ok {
		t.Fatalf("funding journal %d missing", fundingJournalID)
	}
	if journal.SourceType != wal.JournalOrderFunding || journal.SourceID != order.OrderID ||
		journal.SourceOrdinal != 1 || journal.AssetID != reservation.AssetID ||
		journal.ReservationID != reservation.ReservationID || len(journal.Postings) != 2 {
		t.Fatalf("funding journal = %+v", journal)
	}
	if next.JournalSources[journalSourceKey(journal)] != fundingJournalID {
		t.Fatalf("funding journal source index mismatch")
	}
	if err := validateJournalFields(journal); err != nil {
		t.Fatalf("funding journal fields invalid: %v", err)
	}
	var debits, credits int64
	for _, posting := range journal.Postings {
		if posting.Amount <= 0 || posting.AssetID != reservation.AssetID || posting.AccountID != reservation.AccountID {
			t.Fatalf("funding posting = %+v", posting)
		}
		switch posting.Direction {
		case wal.DirectionDebit:
			debits += posting.Amount
		case wal.DirectionCredit:
			credits += posting.Amount
		}
	}
	if debits != reservation.InitialAmount || credits != reservation.InitialAmount || debits != credits {
		t.Fatalf("funding postings not balanced: debits=%d credits=%d initial=%d", debits, credits, reservation.InitialAmount)
	}
	if got := next.Balances[BalanceKey{AccountID: 1, AssetID: "USDT"}]; got != (Balance{Available: 99000, Reserved: 1000}) {
		t.Fatalf("balance after funding = %+v", got)
	}
	if err := next.validateInvariants(); err != nil {
		t.Fatalf("state invariants invalid after funding: %v", err)
	}
}

// TestStage36FZ07RejectDuplicateMissingMisboundFunding verifies FZ-07 rejects
// duplicate, missing and misbound reservation/funding journal combinations
// (including duplicate funding source keys and duplicate/missing CREATED
// entries) without mutating current state.
func TestStage36FZ07RejectDuplicateMissingMisboundFunding(t *testing.T) {
	rejectBatch := func(t *testing.T, state *StateStore, mutate func(*wal.EventBatch), want error) {
		t.Helper()
		base := state.Clone()
		batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "fz07-mut", "req-fz07-mut")
		mutate(&batch)
		got, err := ApplyBatch(state, batch, batch.WALSequence)
		if got != nil {
			t.Fatal("rejected batch returned state")
		}
		if !errors.Is(err, want) {
			t.Fatalf("error = %v, want %v", err, want)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("rejected batch mutated current state")
		}
	}

	t.Run("duplicate_reservation_created_event", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			dup := b.Events[1]
			dup.Data.EventSequence = b.Events[len(b.Events)-1].Data.EventSequence + 1
			b.Events = append(b.Events, dup)
			b.IdempotencyResult.EventSequenceEnd = dup.Data.EventSequence
		}, ErrInvalidBatch)
	})

	t.Run("duplicate_funding_journal_event", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			dup := b.Events[2]
			dup.Data.EventSequence = b.Events[len(b.Events)-1].Data.EventSequence + 1
			b.Events = append(b.Events, dup)
			b.IdempotencyResult.EventSequenceEnd = dup.Data.EventSequence
		}, ErrDuplicateJournal)
	})

	t.Run("duplicate_funding_source_key", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			second := b.Events[2]
			second.Data.EventSequence = b.Events[len(b.Events)-1].Data.EventSequence + 1
			payload := *second.Data.Payload.(*wal.JournalPostedPayload)
			payload.JournalID = 4
			second.Data.Payload = &payload
			b.Events = append(b.Events, second)
			b.IdempotencyResult.EventSequenceEnd = second.Data.EventSequence
		}, ErrDuplicateSource)
	})

	t.Run("missing_reservation_created", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			events := append([]wal.Event{}, b.Events[:1]...)
			events = append(events, b.Events[2:]...)
			for i := range events {
				events[i].Data.EventSequence = b.Events[0].Data.EventSequence + uint64(i)
			}
			b.Events = events
			b.IdempotencyResult.EventSequenceStart = events[0].Data.EventSequence
			b.IdempotencyResult.EventSequenceEnd = events[len(events)-1].Data.EventSequence
		}, ErrInvalidBatch)
	})

	t.Run("missing_funding_journal", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			events := append([]wal.Event{}, b.Events[:2]...)
			events = append(events, b.Events[3:]...)
			for i := range events {
				events[i].Data.EventSequence = b.Events[0].Data.EventSequence + uint64(i)
			}
			b.Events = events
			b.IdempotencyResult.EventSequenceStart = events[0].Data.EventSequence
			b.IdempotencyResult.EventSequenceEnd = events[len(events)-1].Data.EventSequence
			b.AccountVersionChanges = []wal.AccountVersionChange{}
		}, ErrInvalidState)
	})

	t.Run("misbound_journal_source_id", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			b.Events[2].Data.Payload.(*wal.JournalPostedPayload).SourceID = 2
		}, ErrInvalidState)
	})

	t.Run("misbound_journal_reservation_id", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			b.Events[2].Data.Payload.(*wal.JournalPostedPayload).ReservationID = 2
		}, ErrInvalidState)
	})

	t.Run("misbound_journal_postings_amount", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			journal := b.Events[2].Data.Payload.(*wal.JournalPostedPayload)
			journal.Postings[0].Amount = 999
			journal.Postings[1].Amount = 999
		}, ErrInvalidState)
	})

	t.Run("misbound_journal_postings_template", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			journal := b.Events[2].Data.Payload.(*wal.JournalPostedPayload)
			journal.Postings[0].LedgerAccountCode = wal.LedgerUserAvailable
			journal.Postings[1].LedgerAccountCode = wal.LedgerUserAvailable
		}, ErrInvalidState)
	})

	t.Run("misbound_reservation_funding_journal_zero", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).FundingJournalID = 0
		}, ErrInvalidReservation)
	})

	t.Run("misbound_reservation_source_ordinal", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).SourceOrdinal = 2
		}, ErrInvalidReservation)
	})

	t.Run("misbound_reservation_amount", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).RemainingAmount = 999
		}, ErrInvalidReservation)
	})

	t.Run("misbound_reservation_asset", func(t *testing.T) {
		state := setupFundedOrderState(t)
		rejectBatch(t, state, func(b *wal.EventBatch) {
			b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).AssetID = "BTC"
		}, ErrInvalidReservation)
	})

	t.Run("state_duplicate_created_entry_rejected", func(t *testing.T) {
		state := setupFundedOrderState(t)
		batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "fz07-dup", "req-fz07-dup")
		next := mustApplyForTest(t, state, batch, batch.WALSequence)
		corrupt := next.Clone()
		var entry ReservationEntry
		for _, e := range corrupt.ReservationEntries {
			if e.ReservationID == 1 {
				entry = e
				break
			}
		}
		if entry.ReservationID == 0 {
			t.Fatal("CREATED entry missing")
		}
		dup := entry
		dup.EventSequence += 100
		corrupt.ReservationEntries[reservationEntryKey(dup)] = dup
		if err := corrupt.validateInvariants(); !errors.Is(err, ErrInvalidState) {
			t.Fatalf("duplicate CREATED entry error = %v, want ErrInvalidState", err)
		}
	})

	t.Run("state_missing_created_entry_rejected", func(t *testing.T) {
		state := setupFundedOrderState(t)
		batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "fz07-missing", "req-fz07-missing")
		next := mustApplyForTest(t, state, batch, batch.WALSequence)
		corrupt := next.Clone()
		for key, entry := range corrupt.ReservationEntries {
			if entry.ReservationID == 1 {
				delete(corrupt.ReservationEntries, key)
				delete(corrupt.ReservationEntrySources, reservationEntrySourceKey(entry))
			}
		}
		if err := corrupt.validateInvariants(); !errors.Is(err, ErrInvalidState) {
			t.Fatalf("missing CREATED entry error = %v, want ErrInvalidState", err)
		}
	})
}

// TestStage36FZ08ZeroValuePreservation verifies FZ-08 zero-value preservation
// in Apply and CXS3 Snapshot payloads: a zero-fee crossing trade explicitly
// records BuyerReleasedQuote=0 and SellerBaseReleased=0, creates no zero-amount
// posting/entry, and Snapshot encode/decode preserves the explicit zero fields
// while rejecting null/missing/non-zero tampering.
func TestStage36FZ08ZeroValuePreservation(t *testing.T) {
	state := setupFZScaleZeroFundedState(t)
	maker := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 10, "makes-ask", "req-maker")
	state = mustApplyForTest(t, state, maker, maker.WALSequence)
	crossing := makeCrossingLimitBatch(t, state, 1, 1, 4, "takes-bid", "makes-ask", "req-cross")
	next := mustApplyForTest(t, state, crossing, crossing.WALSequence)

	trade, ok := next.Trades[1]
	if !ok || trade.Settlement == nil {
		t.Fatalf("trade 1 / settlement missing: %+v", trade)
	}
	settlement := trade.Settlement
	if settlement.BuyerReleasedQuote != 0 || settlement.SellerBaseReleased != 0 {
		t.Fatalf("zero settlement fields not preserved: %+v", settlement)
	}
	if settlement.BuyerConsumedQuote != 400 || settlement.QuoteAmount != 400 ||
		settlement.BaseAmount != 4 || settlement.SellerConsumedBase != 4 {
		t.Fatalf("unexpected settlement amounts: %+v", settlement)
	}
	for id, journal := range next.Journals {
		for i, posting := range journal.Postings {
			if posting.Amount <= 0 {
				t.Fatalf("journal %d posting %d has non-positive amount: %+v", id, i, posting)
			}
		}
	}
	for _, entry := range next.ReservationEntries {
		if entry.Amount <= 0 {
			t.Fatalf("reservation entry has non-positive amount: %+v", entry)
		}
	}

	payload, err := EncodeSnapshotPayload(next)
	if err != nil {
		t.Fatalf("EncodeSnapshotPayload: %v", err)
	}
	if !bytes.Contains(payload, []byte(`"buyerReleasedQuote":0`)) {
		t.Fatalf("snapshot payload lost explicit buyerReleasedQuote=0: %s", payload)
	}
	if !bytes.Contains(payload, []byte(`"sellerBaseReleased":0`)) {
		t.Fatalf("snapshot payload lost explicit sellerBaseReleased=0: %s", payload)
	}
	decoded, err := DecodeSnapshotPayload(payload, []MarketBinding{testGenesisMarketBinding()}, 100)
	if err != nil {
		t.Fatalf("DecodeSnapshotPayload: %v", err)
	}
	if !reflect.DeepEqual(next, decoded) {
		t.Fatal("snapshot payload round-trip changed state")
	}
	if decoded.Trades[1].Settlement.BuyerReleasedQuote != 0 || decoded.Trades[1].Settlement.SellerBaseReleased != 0 {
		t.Fatalf("decoded zero fields lost: %+v", decoded.Trades[1].Settlement)
	}

	badPayloads := []struct {
		name string
		data []byte
	}{
		{"null_buyer_released", bytes.Replace(payload, []byte(`"buyerReleasedQuote":0`), []byte(`"buyerReleasedQuote":null`), 1)},
		{"missing_buyer_released", bytes.Replace(payload, []byte(`"buyerReleasedQuote":0,`), []byte(``), 1)},
		{"null_seller_released", bytes.Replace(payload, []byte(`"sellerBaseReleased":0`), []byte(`"sellerBaseReleased":null`), 1)},
		{"non_zero_seller_released", bytes.Replace(payload, []byte(`"sellerBaseReleased":0`), []byte(`"sellerBaseReleased":1`), 1)},
		{"negative_buyer_released", bytes.Replace(payload, []byte(`"buyerReleasedQuote":0`), []byte(`"buyerReleasedQuote":-1`), 1)},
	}
	for _, tc := range badPayloads {
		t.Run(tc.name, func(t *testing.T) {
			if bytes.Equal(tc.data, payload) {
				t.Fatal("payload mutation did not apply")
			}
			if _, err := DecodeSnapshotPayload(tc.data, []MarketBinding{testGenesisMarketBinding()}, 100); err == nil {
				t.Fatal("tampered zero field accepted")
			}
		})
	}
}

func fz09CrossingBase(t *testing.T) (*StateStore, wal.EventBatch, wal.EventBatch) {
	t.Helper()
	state := setupFZScaleZeroFundedState(t)
	makerBatch := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 10, "fz09-maker", "req-maker")
	state = mustApplyForTest(t, state, makerBatch, makerBatch.WALSequence)
	crossing := makeCrossingLimitBatch(t, state, 1, 1, 4, "fz09-taker", "fz09-maker", "req-cross")
	return state, makerBatch, crossing
}

// TestStage36FZ09FundedOrderFieldsFrozen verifies FZ-09 funded order event
// fields are frozen across order acceptance, reservation funding, opening,
// trades/fills/settlement and cancellation: tampering AccountID/ReservationID/
// Side/Type/Price/Size/Version/PlacementSeq or settlement links is rejected
// without mutating state.
func TestStage36FZ09FundedOrderFieldsFrozen(t *testing.T) {
	assertRejected := func(t *testing.T, state *StateStore, batch wal.EventBatch, want error) {
		t.Helper()
		base := state.Clone()
		got, err := ApplyBatch(state, batch, batch.WALSequence)
		if got != nil {
			t.Fatal("rejected batch returned state")
		}
		if !errors.Is(err, want) {
			t.Fatalf("error = %v, want %v", err, want)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("rejected batch mutated current state")
		}
	}

	t.Run("resting_limit_fields", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func(*wal.EventBatch)
			want   error
		}{
			{"accepted_account_id", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderAcceptedPayload).AccountID = 2
			}, ErrInvalidReservation},
			{"accepted_reservation_id", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderAcceptedPayload).ReservationID = 2
			}, ErrInvalidReservation},
			{"accepted_side", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderAcceptedPayload).Side = wal.SideAsk
			}, ErrInvalidReservation},
			{"accepted_order_type", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderAcceptedPayload).OrderType = wal.OrderMarket
			}, ErrInvalidOrder},
			{"accepted_price", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderAcceptedPayload).Price = 101
			}, ErrInvalidOrder},
			{"accepted_original_size", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderAcceptedPayload).OriginalSize = 11
			}, ErrInvalidOrder},
			{"accepted_order_version", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderAcceptedPayload).OrderVersion = 2
			}, ErrInvalidOrder},
			{"reservation_account_id", func(b *wal.EventBatch) {
				b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).AccountID = 2
			}, ErrInvalidReservation},
			{"reservation_order_id", func(b *wal.EventBatch) {
				b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).OrderID = 2
			}, ErrInvalidReservation},
			{"reservation_id", func(b *wal.EventBatch) {
				b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).ReservationID = 2
			}, ErrInvalidReservation},
			{"reservation_status", func(b *wal.EventBatch) {
				b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).Status = wal.ReservationClosed
			}, ErrInvalidReservation},
			{"reservation_version", func(b *wal.EventBatch) {
				b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).Version = 2
			}, ErrInvalidReservation},
			{"reservation_consumed_nonzero", func(b *wal.EventBatch) {
				b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).ConsumedAmount = 1
			}, ErrInvalidReservation},
			{"reservation_released_nonzero", func(b *wal.EventBatch) {
				b.Events[1].Data.Payload.(*wal.ReservationCreatedPayload).ReleasedAmount = 1
			}, ErrInvalidReservation},
			{"opened_order_id", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).OrderID = 2
			}, ErrInvalidOrder},
			{"opened_client_order_id", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).ClientOrderID = "other"
			}, ErrInvalidOrder},
			{"opened_account_id", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).AccountID = 2
			}, ErrInvalidOrder},
			{"opened_reservation_id", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).ReservationID = 2
			}, ErrInvalidOrder},
			{"opened_side", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).Side = wal.SideAsk
			}, ErrInvalidOrder},
			{"opened_price", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).Price = 101
			}, ErrInvalidOrder},
			{"opened_remaining_size", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).RemainingSize = 9
			}, ErrInvalidOrder},
			{"opened_order_version", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).OrderVersion = 3
			}, ErrInvalidOrder},
			{"opened_placement_seq", func(b *wal.EventBatch) {
				b.Events[3].Data.Payload.(*wal.OrderOpenedPayload).PlacementSeq = 2
			}, ErrInvalidOrder},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				state := setupFundedOrderState(t)
				batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "fz09-bid", "req-fz09")
				tc.mutate(&batch)
				assertRejected(t, state, batch, tc.want)
			})
		}
	})

	t.Run("crossing_trade_fill_settlement_fields", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func(*wal.EventBatch)
			want   error
		}{
			{"trade_taker_side", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventTradeExecuted)
				e.Data.Payload.(*wal.TradeExecutedPayload).TakerSide = wal.SideAsk
			}, ErrInvalidOrder},
			{"trade_price", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventTradeExecuted)
				e.Data.Payload.(*wal.TradeExecutedPayload).Price = 101
				(*b.IdempotencyResult.MatchesSummary)[0].Price = 101
			}, ErrInvalidOrder},
			{"trade_quantity", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventTradeExecuted)
				e.Data.Payload.(*wal.TradeExecutedPayload).Quantity = 5
				(*b.IdempotencyResult.MatchesSummary)[0].Size = 5
			}, ErrInvalidOrder},
			{"partial_fill_size", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventOrderPartiallyFilled)
				e.Data.Payload.(*wal.OrderPartiallyFilledPayload).FillSize = 5
			}, ErrInvalidOrder},
			{"partial_fill_account_id", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventOrderPartiallyFilled)
				e.Data.Payload.(*wal.OrderPartiallyFilledPayload).AccountID = 1
			}, ErrInvalidOrder},
			{"filled_order_version", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventOrderFilled)
				e.Data.Payload.(*wal.OrderFilledPayload).OrderVersion = 3
			}, ErrInvalidOrder},
			{"settled_buyer_account_id", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventTradeSettled)
				e.Data.Payload.(*wal.TradeSettledPayload).BuyerAccountID = 3
			}, ErrInvalidOrder},
			{"settled_seller_reservation_id", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventTradeSettled)
				e.Data.Payload.(*wal.TradeSettledPayload).SellerReservationID = 99
			}, ErrInvalidOrder},
			{"settled_base_amount", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventTradeSettled)
				e.Data.Payload.(*wal.TradeSettledPayload).BaseAmount = 3
			}, ErrInvalidOrder},
			{"settled_seller_base_released", func(b *wal.EventBatch) {
				e := findBatchEvent(b, wal.EventTradeSettled)
				e.Data.Payload.(*wal.TradeSettledPayload).SellerBaseReleased = 1
			}, ErrInvalidOrder},
			{"consumed_remaining_after", func(b *wal.EventBatch) {
				for i := range b.Events {
					if b.Events[i].Type == wal.EventReservationConsumed {
						p := b.Events[i].Data.Payload.(*wal.ReservationConsumedPayload)
						if p.ReservationID == 1 {
							p.RemainingAfter = 5
							return
						}
					}
				}
			}, ErrInvalidReservation},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				state, _, crossing := fz09CrossingBase(t)
				tc.mutate(&crossing)
				assertRejected(t, state, crossing, tc.want)
			})
		}
	})

	t.Run("cancel_fields", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func(*wal.EventBatch)
			want   error
		}{
			{"canceled_order_id", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderCanceledPayload).OrderID = 99
				id := uint64(99)
				b.IdempotencyResult.OrderID = &id
			}, ErrInvalidOrder},
			{"canceled_account_id", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderCanceledPayload).AccountID = 2
			}, ErrInvalidOrder},
			{"canceled_reservation_id", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderCanceledPayload).ReservationID = 2
			}, ErrInvalidOrder},
			{"canceled_size", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderCanceledPayload).CanceledSize = 9
			}, ErrInvalidOrder},
			{"canceled_version", func(b *wal.EventBatch) {
				b.Events[0].Data.Payload.(*wal.OrderCanceledPayload).OrderVersion = 4
			}, ErrInvalidOrder},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				state := setupFundedOrderState(t)
				resting := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "fz09-cancel", "req-rest")
				state = mustApplyForTest(t, state, resting, resting.WALSequence)
				cancel := makeCancelBatch(t, state, 1, "req-cancel")
				tc.mutate(&cancel)
				assertRejected(t, state, cancel, tc.want)
			})
		}
	})
}

// TestStage36FZ09RejectedOrderNoFundingFacts verifies FZ-09 a rejected market
// order carries only OrderID and creates no reservation, journal, entry,
// balance movement, placement sequence or orderbook entry; forged funding or
// extra events in a rejected order batch are rejected with state unchanged.
func TestStage36FZ09RejectedOrderNoFundingFacts(t *testing.T) {
	state := setupFundedOrderState(t)
	base := state.Clone()
	batch := makeMarketRejectedBatch(t, state, "rej-cid", "req-rej")
	next := mustApplyForTest(t, state, batch, batch.WALSequence)
	if !reflect.DeepEqual(state, base) {
		t.Fatal("rejected order ApplyBatch mutated current state")
	}
	order, ok := next.Orders[1]
	if !ok {
		t.Fatal("rejected order 1 missing")
	}
	if order.Status != OrderRejected || order.ReservationID != 0 || order.Price != 0 ||
		order.RemainingSize != 0 || order.FilledSize != 0 || order.CanceledSize != 0 ||
		order.Version != 1 || order.PlacementSeq != 0 {
		t.Fatalf("unexpected rejected order: %+v", order)
	}
	if len(next.Reservations) != len(base.Reservations) ||
		len(next.ReservationEntries) != len(base.ReservationEntries) ||
		len(next.ReservationEntrySources) != len(base.ReservationEntrySources) {
		t.Fatalf("rejected order created reservation facts")
	}
	if len(next.Journals) != len(base.Journals) || len(next.JournalSources) != len(base.JournalSources) ||
		len(next.Credits) != len(base.Credits) {
		t.Fatalf("rejected order created journal/credit facts")
	}
	if !reflect.DeepEqual(next.Balances, base.Balances) || !reflect.DeepEqual(next.SystemBalances, base.SystemBalances) {
		t.Fatal("rejected order moved balances")
	}
	if next.LastPlacementSeq != base.LastPlacementSeq {
		t.Fatalf("rejected order changed LastPlacementSeq: %d -> %d", base.LastPlacementSeq, next.LastPlacementSeq)
	}
	if next.Cursors.NextOrderID != base.Cursors.NextOrderID+1 ||
		next.Cursors.NextReservationID != base.Cursors.NextReservationID ||
		next.Cursors.NextTradeID != base.Cursors.NextTradeID ||
		next.Cursors.NextJournalID != base.Cursors.NextJournalID ||
		next.Cursors.NextCreditID != base.Cursors.NextCreditID {
		t.Fatalf("unexpected cursors after rejected order: before=%+v after=%+v", base.Cursors, next.Cursors)
	}
	book := next.Orderbooks["BTCUSDT"]
	if book == nil || len(book.Bids) != 0 || len(book.Asks) != 0 {
		t.Fatalf("rejected order entered orderbook: %+v", book)
	}
	if err := next.validateInvariants(); err != nil {
		t.Fatalf("state invariants invalid after rejected order: %v", err)
	}

	reject := func(t *testing.T, mutate func(*wal.EventBatch), want error) {
		t.Helper()
		bad := makeMarketRejectedBatch(t, state, "rej-cid", "req-rej")
		mutate(&bad)
		got, err := ApplyBatch(state, bad, bad.WALSequence)
		if got != nil {
			t.Fatal("rejected order mutation returned state")
		}
		if !errors.Is(err, want) {
			t.Fatalf("error = %v, want %v", err, want)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("rejected order mutation changed state")
		}
	}
	reservationID := uint64(1)
	extraEvents := []struct {
		name   string
		event  wal.Event
		mutate func(*wal.EventBatch)
	}{
		{"forged_reservation_event", testOrderEvent(wal.EventReservationCreated, batch.Events[0].Data.EventSequence+1, "BTCUSDT",
			&wal.ReservationCreatedPayload{
				ReservationID: 1, AccountID: 1, OrderID: 1, AssetID: "USDT",
				InitialAmount: 100, RemainingAmount: 100, Status: wal.ReservationActive,
				Version: 1, FundingJournalID: 1, SourceOrdinal: 1,
			}), nil},
		{"forged_journal_event", testOrderEvent(wal.EventJournalPosted, batch.Events[0].Data.EventSequence+1, "BTCUSDT",
			&wal.JournalPostedPayload{
				JournalID: 1, SourceType: wal.JournalOrderFunding, SourceID: 1, SourceOrdinal: 1,
				AssetID: "USDT", ReservationID: 1,
				Postings: []wal.Posting{
					{AccountID: 1, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: "USDT", Direction: wal.DirectionDebit, Amount: 100},
					{AccountID: 1, LedgerAccountCode: wal.LedgerUserReserved, AssetID: "USDT", Direction: wal.DirectionCredit, Amount: 100},
				},
			}), nil},
	}
	for _, tc := range extraEvents {
		t.Run(tc.name, func(t *testing.T) {
			reject(t, func(b *wal.EventBatch) {
				b.Events = append(b.Events, tc.event)
				b.IdempotencyResult.EventSequenceEnd = tc.event.Data.EventSequence
			}, ErrInvalidBatch)
		})
	}

	cases := []struct {
		name   string
		mutate func(*wal.OrderRejectedPayload)
		want   error
	}{
		{"rejected_reservation_nonzero", func(p *wal.OrderRejectedPayload) { p.ReservationID = reservationID }, ErrInvalidOrder},
		{"rejected_price_nonzero", func(p *wal.OrderRejectedPayload) { p.Price = 100 }, ErrInvalidOrder},
		{"rejected_order_type_limit", func(p *wal.OrderRejectedPayload) { p.OrderType = wal.OrderLimit }, ErrInvalidOrder},
		{"rejected_order_version", func(p *wal.OrderRejectedPayload) { p.OrderVersion = 2 }, ErrInvalidOrder},
		{"rejected_reason_unknown", func(p *wal.OrderRejectedPayload) { p.Reason = "" }, ErrInvalidOrder},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reject(t, func(b *wal.EventBatch) {
				tc.mutate(b.Events[0].Data.Payload.(*wal.OrderRejectedPayload))
				if tc.name == "rejected_reason_unknown" {
					b.IdempotencyResult.OriginalResponseSummary.Message = ""
				}
			}, tc.want)
		})
	}
}

// TestStage36PlacementSeqInvariant verifies the LastPlacementSeq invariant:
// it increments by exactly one only when a batch contains OrderOpened,
// OrderOpened.placementSeq must equal previous+1, non-opening batches leave it
// unchanged, the static invariant LastPlacementSeq == max(Order.PlacementSeq)
// holds after Genesis/Apply/Tamper, and tampering PlacementSeq or
// LastPlacementSeq is rejected.
func TestStage36PlacementSeqInvariant(t *testing.T) {
	genesis, err := NewGenesisState([]MarketBinding{testGenesisMarketBinding()}, 100)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	if genesis.LastPlacementSeq != 0 {
		t.Fatalf("genesis LastPlacementSeq = %d, want 0", genesis.LastPlacementSeq)
	}

	state := setupFundedOrderState(t)
	resting := makeRestingLimitBatch(t, state, 1, wal.SideBid, 90, 10, "ps-bid", "req-ps-bid")
	next := mustApplyForTest(t, state, resting, resting.WALSequence)
	if next.LastPlacementSeq != 1 || next.Orders[1].PlacementSeq != 1 {
		t.Fatalf("first open placement: last=%d order=%d", next.LastPlacementSeq, next.Orders[1].PlacementSeq)
	}

	next = applyManagementForTest(t, next, wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(20))
	if next.LastPlacementSeq != 1 {
		t.Fatalf("management batch changed LastPlacementSeq: %d", next.LastPlacementSeq)
	}

	rejected := makeMarketRejectedBatch(t, next, "ps-reject", "req-ps-reject")
	next = mustApplyForTest(t, next, rejected, rejected.WALSequence)
	if next.LastPlacementSeq != 1 {
		t.Fatalf("rejected order changed LastPlacementSeq: %d", next.LastPlacementSeq)
	}

	secondOrderID := next.Cursors.NextOrderID
	second := makeRestingLimitBatch(t, next, 2, wal.SideAsk, 110, 5, "ps-ask", "req-ps-ask")
	if got := second.Events[3].Data.Payload.(*wal.OrderOpenedPayload).PlacementSeq; got != 2 {
		t.Fatalf("second OrderOpened placementSeq = %d, want 2", got)
	}
	next = mustApplyForTest(t, next, second, second.WALSequence)
	if next.LastPlacementSeq != 2 || next.Orders[secondOrderID].PlacementSeq != 2 {
		t.Fatalf("second open placement: last=%d order=%d", next.LastPlacementSeq, next.Orders[secondOrderID].PlacementSeq)
	}

	cancel := makeCancelBatch(t, next, 1, "req-ps-cancel")
	next = mustApplyForTest(t, next, cancel, cancel.WALSequence)
	if next.LastPlacementSeq != 2 {
		t.Fatalf("cancel changed LastPlacementSeq: %d", next.LastPlacementSeq)
	}
	if err := next.validateInvariants(); err != nil {
		t.Fatalf("state invariants invalid after sequence: %v", err)
	}

	bad := makeRestingLimitBatch(t, next, 2, wal.SideAsk, 120, 5, "ps-bad", "req-ps-bad")
	bad.Events[3].Data.Payload.(*wal.OrderOpenedPayload).PlacementSeq = 4
	base := next.Clone()
	if _, err := ApplyBatch(next, bad, bad.WALSequence); !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("out-of-order placementSeq error = %v, want ErrInvalidOrder", err)
	}
	if !reflect.DeepEqual(next, base) {
		t.Fatal("rejected placementSeq batch mutated state")
	}

	tamperLast := next.Clone()
	tamperLast.LastPlacementSeq = 99
	if err := tamperLast.validateInvariants(); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("tampered LastPlacementSeq error = %v, want ErrInvalidState", err)
	}
	tamperOrder := next.Clone()
	order := tamperOrder.Orders[1]
	order.PlacementSeq = 99
	tamperOrder.Orders[1] = order
	if err := tamperOrder.validateInvariants(); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("tampered Order.PlacementSeq error = %v, want ErrInvalidState", err)
	}
}
