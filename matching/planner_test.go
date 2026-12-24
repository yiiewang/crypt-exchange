package matching

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

func managementBatch(command wal.CommandType, eventType wal.EventType, payload wal.EventPayload, seq uint64, changes []wal.AccountVersionChange) wal.EventBatch {
	if changes == nil {
		changes = []wal.AccountVersionChange{}
	}
	batch := wal.EventBatch{
		WALSequence: seq, CommandSequence: seq, CommandType: command, RequestID: "req-setup",
		Events: []wal.Event{{
			Type: eventType,
			Data: wal.EventEnvelope{
				EventSequence: seq, EventType: eventType, Scope: wal.ScopeGlobal, Market: "",
				Timestamp: 100, Payload: payload,
			},
		}},
		CreatedAt:             100,
		AccountVersionChanges: changes,
	}
	key := fmt.Sprintf("setup-key-%d", seq)
	batch.IdempotencyKey = &key
	result := &wal.IdempotencyResult{
		ClientID: "setup-client", Key: key, Scope: command, RequestHash: [32]byte{1},
		ExecutionStatus:         wal.ExecutionSucceeded,
		OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
		WALSequence:             seq, CommandSequence: seq, EventSequenceStart: seq, EventSequenceEnd: seq,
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
	}
	batch.IdempotencyResult = result
	return batch
}

func setupTradingState(t *testing.T) *ledger.StateStore {
	t.Helper()
	state, err := ledger.NewGenesisState([]ledger.MarketBinding{{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}}, ledger.DefaultMaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	apply := func(batch wal.EventBatch) {
		t.Helper()
		next, err := ledger.ApplyBatch(state, batch, batch.WALSequence)
		if err != nil {
			t.Fatalf("setup apply seq %d: %v", batch.WALSequence, err)
		}
		state = next
	}
	user := func(id uint64) *wal.AccountCreatedPayload {
		return &wal.AccountCreatedPayload{AccountID: id, AccountType: wal.AccountUser, Status: wal.AccountActive, CreatedAt: 10}
	}
	apply(managementBatch(wal.CommandCreateAccount, wal.EventAccountCreated, user(1), 1, nil))
	apply(managementBatch(wal.CommandCreateAccount, wal.EventAccountCreated, user(2), 2, nil))
	apply(managementBatch(wal.CommandCreateAccount, wal.EventAccountCreated,
		&wal.AccountCreatedPayload{AccountID: 3, AccountType: wal.AccountSystem, Status: wal.AccountActive, CreatedAt: 10}, 3, nil))
	asset := func(id string) *wal.AssetCreatedPayload {
		return &wal.AssetCreatedPayload{AssetID: id, Scale: 0, Status: wal.AssetActive, CreatedAt: 10}
	}
	apply(managementBatch(wal.CommandCreateAsset, wal.EventAssetCreated, asset("BTC"), 4, nil))
	apply(managementBatch(wal.CommandCreateAsset, wal.EventAssetCreated, asset("USDT"), 5, nil))
	apply(managementBatch(wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, &wal.FundsModePreparedPayload{
		ControlVersion:        1,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		ConfigHash:            state.Control.ConfigHash, Reason: "prepare", Actor: wal.ActorSystem,
	}, 6, nil))
	apply(managementBatch(wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, &wal.FundsTradingActivatedPayload{
		ControlVersion:        2,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
		ConfigHash:            state.Control.ConfigHash, Reason: "activate", Actor: wal.ActorSystem,
	}, 7, nil))
	credit := func(seq, userID uint64, assetID string, amount int64, creditID, journalID, sourceID uint64, requestID string, userSeq, systemSeq uint64) {
		t.Helper()
		creditPayload := &wal.SimulatedCreditAppliedPayload{
			CreditID: creditID, AccountID: userID, AssetID: assetID, Amount: amount,
			JournalID: journalID, SourceType: wal.JournalSimulatedCredit, SourceID: sourceID,
			SourceOrdinal: 1, RequestID: requestID,
		}
		journalPayload := &wal.JournalPostedPayload{
			JournalID: journalID, SourceType: wal.JournalSimulatedCredit, SourceID: sourceID,
			SourceOrdinal: 1, AssetID: assetID, ReservationID: 0,
			Postings: []wal.Posting{
				{AccountID: 3, LedgerAccountCode: wal.LedgerExternalClearing, AssetID: assetID, Direction: wal.DirectionDebit, Amount: amount},
				{AccountID: userID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: assetID, Direction: wal.DirectionCredit, Amount: amount},
			},
		}
		changes := []wal.AccountVersionChange{
			{AccountID: userID, ExpectedSequence: userSeq, NewSequence: userSeq + 1},
			{AccountID: 3, ExpectedSequence: systemSeq, NewSequence: systemSeq + 1},
		}
		if changes[0].AccountID > changes[1].AccountID {
			changes[0], changes[1] = changes[1], changes[0]
		}
		firstEvent := state.Cursors.LastAppliedEventSequence + 1
		key := fmt.Sprintf("setup-key-%d", seq)
		creditIDCopy, journalIDCopy, accountIDCopy, assetIDCopy, amountCopy := creditID, journalID, userID, assetID, amount
		batch := wal.EventBatch{
			WALSequence: seq, CommandSequence: seq, CommandType: wal.CommandSimulatedCredit, RequestID: requestID,
			IdempotencyKey: &key,
			Events: []wal.Event{
				{Type: wal.EventSimulatedCreditApplied, Data: wal.EventEnvelope{EventSequence: firstEvent, EventType: wal.EventSimulatedCreditApplied, Scope: wal.ScopeGlobal, Market: "", Timestamp: 100, Payload: creditPayload}},
				{Type: wal.EventJournalPosted, Data: wal.EventEnvelope{EventSequence: firstEvent + 1, EventType: wal.EventJournalPosted, Scope: wal.ScopeGlobal, Market: "", Timestamp: 100, Payload: journalPayload}},
			},
			CreatedAt: 100,
			IdempotencyResult: &wal.IdempotencyResult{
				ClientID: "setup-client", Key: key, Scope: wal.CommandSimulatedCredit, RequestHash: [32]byte{1},
				ExecutionStatus:         wal.ExecutionSucceeded,
				OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
				ManagementResult: &wal.ManagementResult{
					CreditID: &creditIDCopy, JournalID: &journalIDCopy, AccountID: &accountIDCopy,
					AssetID: &assetIDCopy, Amount: &amountCopy,
				},
				WALSequence: seq, CommandSequence: seq, EventSequenceStart: firstEvent, EventSequenceEnd: firstEvent + 1,
				CreatedAt: 100, RetentionPolicy: wal.RetentionPolicyPermanent, ResultKind: wal.ResultCreditApplied,
			},
			AccountVersionChanges: changes,
		}
		next, err := ledger.ApplyBatch(state, batch, seq)
		if err != nil {
			t.Fatalf("credit apply: %v", err)
		}
		state = next
	}
	credit(8, 1, "USDT", 100000, 1, 1, 1, "req-credit-1", 1, 1)
	credit(9, 2, "BTC", 1000, 2, 2, 2, "req-credit-2", 1, 2)
	credit(10, 2, "USDT", 100000, 3, 3, 3, "req-credit-3", 2, 3)
	return state
}

func normalizePlaceInput(state *ledger.StateStore, in PlaceInput, scope wal.CommandType) PlaceInput {
	in.WALSequence = state.Cursors.LastAppliedWALSequence + 1
	in.CommandSequence = state.Cursors.LastAppliedCommandSequence + 1
	in.FirstEventSequence = state.Cursors.LastAppliedEventSequence + 1
	in.OrderID = state.Cursors.NextOrderID
	in.ReservationID = state.Cursors.NextReservationID
	in.FirstTradeID = state.Cursors.NextTradeID
	in.FirstJournalID = state.Cursors.NextJournalID
	if in.Meta.ClientID == "" {
		in.Meta.ClientID = "client-1"
	}
	if in.Meta.IdempotencyKey == "" {
		in.Meta.IdempotencyKey = fmt.Sprintf("key-%d", in.WALSequence)
	}
	in.Meta.Scope = scope
	if in.Meta.RequestHash == ([32]byte{}) {
		hashMeta := ledger.RequestHashMeta{
			ClientID: in.Meta.ClientID, IdempotencyKey: in.Meta.IdempotencyKey, RequestID: in.Meta.RequestID,
		}
		if scope == wal.CommandPlaceLimit {
			in.Meta.RequestHash = ledger.PlaceLimitRequestHash(hashMeta, in.Market, in.Meta.AccountID, in.Side, in.Price, in.Quantity, in.ClientOrderID)
		} else {
			in.Meta.RequestHash = ledger.PlaceMarketRequestHash(hashMeta, in.Market, in.Meta.AccountID, in.Side, in.Quantity, in.ClientOrderID)
		}
	}
	return in
}

func normalizeCancelInput(state *ledger.StateStore, in CancelInput) CancelInput {
	in.WALSequence = state.Cursors.LastAppliedWALSequence + 1
	in.CommandSequence = state.Cursors.LastAppliedCommandSequence + 1
	in.FirstEventSequence = state.Cursors.LastAppliedEventSequence + 1
	in.FirstJournalID = state.Cursors.NextJournalID
	if in.Meta.ClientID == "" {
		in.Meta.ClientID = "client-1"
	}
	if in.Meta.IdempotencyKey == "" {
		in.Meta.IdempotencyKey = fmt.Sprintf("key-%d", in.WALSequence)
	}
	in.Meta.Scope = wal.CommandCancel
	if in.Meta.RequestHash == ([32]byte{}) {
		in.Meta.RequestHash = ledger.CancelRequestHash(ledger.RequestHashMeta{
			ClientID: in.Meta.ClientID, IdempotencyKey: in.Meta.IdempotencyKey, RequestID: in.Meta.RequestID,
		}, in.Market, in.Meta.AccountID, in.OrderID)
	}
	return in
}

func planLimitForTest(t *testing.T, state *ledger.StateStore, in PlaceInput) (wal.EventBatch, error) {
	t.Helper()
	return PlanLimit(state, normalizePlaceInput(state, in, wal.CommandPlaceLimit))
}

func planMarketForTest(t *testing.T, state *ledger.StateStore, in PlaceInput) (wal.EventBatch, error) {
	t.Helper()
	return PlanMarket(state, normalizePlaceInput(state, in, wal.CommandPlaceMarket))
}

func planCancelForTest(t *testing.T, state *ledger.StateStore, in CancelInput) (wal.EventBatch, error) {
	t.Helper()
	return PlanCancel(state, normalizeCancelInput(state, in))
}

func applyPlan(t *testing.T, state *ledger.StateStore, batch wal.EventBatch) *ledger.StateStore {
	t.Helper()
	next, err := ledger.ApplyBatch(state, batch, batch.WALSequence)
	if err != nil {
		t.Fatalf("apply plan seq %d: %v", batch.WALSequence, err)
	}
	return next
}

func testPlaceLimitInput(state *ledger.StateStore, accountID uint64, side wal.Side, price, qty int64, clientOrderID, requestID string) PlaceInput {
	return normalizePlaceInput(state, PlaceInput{
		Market: "BTCUSDT", Side: side, Price: price, Quantity: qty,
		ClientOrderID: clientOrderID, CreatedAt: 100,
		Meta: CommandMeta{AccountID: accountID, RequestID: requestID},
	}, wal.CommandPlaceLimit)
}

func testPlaceMarketInput(state *ledger.StateStore, accountID uint64, side wal.Side, qty int64, clientOrderID, requestID string) PlaceInput {
	return normalizePlaceInput(state, PlaceInput{
		Market: "BTCUSDT", Side: side, Price: 0, Quantity: qty,
		ClientOrderID: clientOrderID, CreatedAt: 100,
		Meta: CommandMeta{AccountID: accountID, RequestID: requestID},
	}, wal.CommandPlaceMarket)
}

func testCancelInput(state *ledger.StateStore, accountID, orderID uint64, requestID string) CancelInput {
	return normalizeCancelInput(state, CancelInput{
		Market: "BTCUSDT", OrderID: orderID, CreatedAt: 100,
		Meta: CommandMeta{AccountID: accountID, RequestID: requestID},
	})
}

func TestLimitRestingAndCancelFlow(t *testing.T) {
	state := setupTradingState(t)
	// User 1 places resting bid 100 x 10 (freezes 1000 USDT).
	bidBatch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Price: 100, Quantity: 10,
		ClientOrderID: "c1", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-1"},
	})
	if err != nil {
		t.Fatalf("plan bid: %v", err)
	}
	state = applyPlan(t, state, bidBatch)
	bid := state.Orders[1]
	if bid.Status != ledger.OrderOpen || bid.RemainingSize != 10 || bid.PlacementSeq != 1 ||
		bid.ReservationID != 1 || bid.Version != 2 {
		t.Fatalf("resting bid = %+v", bid)
	}
	if state.Reservations[1].Status != wal.ReservationActive || state.Reservations[1].RemainingAmount != 1000 {
		t.Fatalf("reservation = %+v", state.Reservations[1])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}] != (ledger.Balance{Available: 99000, Reserved: 1000}) {
		t.Fatalf("user1 USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}])
	}
	if len(state.Orderbooks["BTCUSDT"].Bids) != 1 || state.Orderbooks["BTCUSDT"].Bids[0].OrderIDs[0] != 1 {
		t.Fatalf("book bids = %+v", state.Orderbooks["BTCUSDT"].Bids)
	}

	// Cancel resting bid releases 1000 USDT.
	cancelBatch, err := planCancelForTest(t, state, CancelInput{
		Market: "BTCUSDT", OrderID: 1, WALSequence: 21, CommandSequence: 21, FirstEventSequence: 200, FirstJournalID: 31, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-cancel-1"},
	})
	if err != nil {
		t.Fatalf("plan cancel: %v", err)
	}
	state = applyPlan(t, state, cancelBatch)
	if state.Orders[1].Status != ledger.OrderCanceled || state.Orders[1].RemainingSize != 0 ||
		state.Orders[1].CanceledSize != 10 || state.Orders[1].Version != 3 {
		t.Fatalf("canceled order = %+v", state.Orders[1])
	}
	if state.Reservations[1].Status != wal.ReservationClosed || state.Reservations[1].RemainingAmount != 0 {
		t.Fatalf("closed reservation = %+v", state.Reservations[1])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}] != (ledger.Balance{Available: 100000, Reserved: 0}) {
		t.Fatalf("user1 USDT after cancel = %+v", state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}])
	}
	if len(state.Orderbooks["BTCUSDT"].Bids) != 0 {
		t.Fatalf("book bids after cancel = %+v", state.Orderbooks["BTCUSDT"].Bids)
	}
	if _, err := planCancelForTest(t, state, CancelInput{
		Market: "BTCUSDT", OrderID: 1, WALSequence: 22, CommandSequence: 22, FirstEventSequence: 210, FirstJournalID: 32, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-cancel-2"},
	}); err == nil {
		t.Fatal("expected cancel of canceled order to fail")
	}
}

func TestLimitCrossingSettlementPriceImprovement(t *testing.T) {
	state := setupTradingState(t)
	// Maker user2 asks 90 x 5.
	askBatch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideAsk, Price: 90, Quantity: 5,
		ClientOrderID: "maker-1", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 2, RequestID: "req-maker"},
	})
	if err != nil {
		t.Fatalf("plan ask: %v", err)
	}
	state = applyPlan(t, state, askBatch)

	// Taker user1 bids 100 x 8: trades 5 @ 90, remaining 3 opens.
	takerBatch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Price: 100, Quantity: 8,
		ClientOrderID: "taker-1", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 200, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-taker"},
	})
	if err != nil {
		t.Fatalf("plan crossing bid: %v", err)
	}
	state = applyPlan(t, state, takerBatch)

	maker := state.Orders[1]
	taker := state.Orders[2]
	if maker.Status != ledger.OrderFilled || maker.FilledSize != 5 || maker.RemainingSize != 0 {
		t.Fatalf("maker = %+v", maker)
	}
	if taker.Status != ledger.OrderPartiallyFilled || taker.FilledSize != 5 || taker.RemainingSize != 3 || taker.PlacementSeq != 2 {
		t.Fatalf("taker = %+v", taker)
	}
	if len(state.Trades) != 1 {
		t.Fatalf("trades = %d", len(state.Trades))
	}
	trade := state.Trades[1]
	if trade.Price != 90 || trade.Quantity != 5 || trade.Settlement == nil ||
		trade.Settlement.QuoteAmount != 450 || trade.Settlement.BuyerConsumedQuote != 450 ||
		trade.Settlement.BuyerReleasedQuote != 50 || trade.Settlement.SellerConsumedBase != 5 ||
		trade.Settlement.SellerBaseReleased != 0 {
		t.Fatalf("trade = %+v settlement = %+v", trade, trade.Settlement)
	}
	if state.Reservations[1].Status != wal.ReservationClosed {
		t.Fatalf("maker reservation = %+v", state.Reservations[1])
	}
	if state.Reservations[2].RemainingAmount != 300 || state.Reservations[2].Status != wal.ReservationActive {
		t.Fatalf("taker reservation = %+v", state.Reservations[2])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}] != (ledger.Balance{Available: 99250, Reserved: 300}) {
		t.Fatalf("user1 USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}] != (ledger.Balance{Available: 100450, Reserved: 0}) {
		t.Fatalf("user2 USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}])
	}
	if len(state.Orderbooks["BTCUSDT"].Bids) != 1 || state.Orderbooks["BTCUSDT"].Bids[0].Price != 100 ||
		state.Orderbooks["BTCUSDT"].Bids[0].TotalVolume != 3 {
		t.Fatalf("book bids = %+v", state.Orderbooks["BTCUSDT"].Bids)
	}
}

func TestMarketOrderRejectAndFill(t *testing.T) {
	state := setupTradingState(t)
	// No liquidity: market buy rejected without funds facts.
	rejectBatch, err := planMarketForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Quantity: 5,
		ClientOrderID: "mkt-reject", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-mkt-reject"},
	})
	if err != nil {
		t.Fatalf("plan rejected market: %v", err)
	}
	state = applyPlan(t, state, rejectBatch)
	if state.Orders[1].Status != ledger.OrderRejected || len(state.Reservations) != 0 || len(state.Trades) != 0 {
		t.Fatalf("rejected market state = order=%+v reservations=%d trades=%d", state.Orders[1], len(state.Reservations), len(state.Trades))
	}
	if state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}] != (ledger.Balance{Available: 100000, Reserved: 0}) {
		t.Fatalf("reject changed balance = %+v", state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}])
	}

	// Maker ask 100 x 5; market buy 5 fills completely.
	askBatch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideAsk, Price: 100, Quantity: 5,
		ClientOrderID: "maker-mkt", OrderID: 2, ReservationID: 11,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 110, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 2, RequestID: "req-maker-mkt"},
	})
	if err != nil {
		t.Fatalf("plan ask: %v", err)
	}
	state = applyPlan(t, state, askBatch)
	fillBatch, err := planMarketForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Quantity: 5,
		ClientOrderID: "mkt-fill", OrderID: 3, ReservationID: 12,
		WALSequence: 22, CommandSequence: 22, FirstEventSequence: 120, FirstTradeID: 1, FirstJournalID: 50, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-mkt-fill"},
	})
	if err != nil {
		t.Fatalf("plan market fill: %v", err)
	}
	state = applyPlan(t, state, fillBatch)
	if state.Orders[3].Status != ledger.OrderFilled || state.Orders[3].ReservationID != 2 {
		t.Fatalf("market order = %+v", state.Orders[3])
	}
	if state.Trades[1].Settlement == nil || state.Trades[1].Settlement.BuyerReleasedQuote != 0 ||
		state.Trades[1].Settlement.QuoteAmount != 500 {
		t.Fatalf("market trade = %+v", state.Trades[1])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}] != (ledger.Balance{Available: 99500, Reserved: 0}) {
		t.Fatalf("buyer USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}])
	}
	if state.Reservations[2].Status != wal.ReservationClosed {
		t.Fatalf("market reservation = %+v", state.Reservations[2])
	}
}

func TestLimitPricePriorityAndFIFO(t *testing.T) {
	state := setupTradingState(t)
	asks := []struct {
		price int64
		qty   int64
		order uint64
		res   uint64
		wal   uint64
		ev    uint64
		jid   uint64
	}{
		{100, 2, 1, 1, 20, 100, 30},
		{100, 3, 2, 2, 21, 110, 40},
		{101, 4, 3, 3, 22, 120, 50},
	}
	for i, ask := range asks {
		batch, err := planLimitForTest(t, state, PlaceInput{
			Market: "BTCUSDT", Side: wal.SideAsk, Price: ask.price, Quantity: ask.qty,
			ClientOrderID: "a" + string(rune('1'+i)),
			OrderID:       ask.order, ReservationID: ask.res, WALSequence: ask.wal, CommandSequence: ask.wal,
			FirstEventSequence: ask.ev, FirstTradeID: 1, FirstJournalID: ask.jid, CreatedAt: 100,
			Meta: CommandMeta{AccountID: 2, RequestID: "req-a" + string(rune('1'+i))},
		})
		if err != nil {
			t.Fatalf("plan ask %d: %v", i, err)
		}
		state = applyPlan(t, state, batch)
	}
	batch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Price: 101, Quantity: 6,
		ClientOrderID: "taker-fifo", OrderID: 4, ReservationID: 4,
		WALSequence: 23, CommandSequence: 23, FirstEventSequence: 200, FirstTradeID: 1, FirstJournalID: 60, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-taker-fifo"},
	})
	if err != nil {
		t.Fatalf("plan taker: %v", err)
	}
	state = applyPlan(t, state, batch)
	if len(state.Trades) != 3 {
		t.Fatalf("trades = %d", len(state.Trades))
	}
	if state.Trades[1].MakerOrderID != 1 || state.Trades[1].Quantity != 2 ||
		state.Trades[1].Price != 100 || state.Trades[2].MakerOrderID != 2 ||
		state.Trades[2].Quantity != 3 || state.Trades[3].MakerOrderID != 3 ||
		state.Trades[3].Quantity != 1 || state.Trades[3].Price != 101 {
		t.Fatalf("trade order = %+v / %+v / %+v", state.Trades[1], state.Trades[2], state.Trades[3])
	}
	if state.Orders[4].Status != ledger.OrderFilled || state.Orders[4].FilledSize != 6 {
		t.Fatalf("taker = %+v", state.Orders[4])
	}
	if state.Orders[3].Status != ledger.OrderPartiallyFilled || state.Orders[3].RemainingSize != 3 {
		t.Fatalf("ask3 = %+v", state.Orders[3])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}].Available != 100601 {
		t.Fatalf("seller USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}].Available != 99399 ||
		state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}].Reserved != 0 {
		t.Fatalf("buyer USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}])
	}
}

func TestPlanRejectsSelfTradeAndInsufficientFunds(t *testing.T) {
	state := setupTradingState(t)
	askBatch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideAsk, Price: 100, Quantity: 5,
		ClientOrderID: "self-ask", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 2, RequestID: "req-self-ask"},
	})
	if err != nil {
		t.Fatalf("plan ask: %v", err)
	}
	state = applyPlan(t, state, askBatch)
	if _, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Price: 100, Quantity: 5,
		ClientOrderID: "self-bid", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 110, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 2, RequestID: "req-self-bid"},
	}); err == nil {
		t.Fatal("expected self trade rejection")
	}
	if _, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Price: 100, Quantity: 2000,
		ClientOrderID: "too-big", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 110, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-too-big"},
	}); err == nil {
		t.Fatal("expected insufficient funds rejection")
	}
}

func TestLimitSellAgainstMakerBid(t *testing.T) {
	state := setupTradingState(t)
	bidBatch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Price: 100, Quantity: 5,
		ClientOrderID: "maker-bid", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-maker-bid"},
	})
	if err != nil {
		t.Fatalf("plan bid: %v", err)
	}
	state = applyPlan(t, state, bidBatch)
	askBatch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideAsk, Price: 90, Quantity: 6,
		ClientOrderID: "taker-ask", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 200, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 2, RequestID: "req-taker-ask"},
	})
	if err != nil {
		t.Fatalf("plan crossing ask: %v", err)
	}
	state = applyPlan(t, state, askBatch)
	if state.Orders[1].Status != ledger.OrderFilled || state.Orders[2].Status != ledger.OrderPartiallyFilled ||
		state.Orders[2].FilledSize != 5 || state.Orders[2].RemainingSize != 1 {
		t.Fatalf("orders = %+v / %+v", state.Orders[1], state.Orders[2])
	}
	trade := state.Trades[1]
	if trade.Price != 100 || trade.Quantity != 5 || trade.Settlement == nil ||
		trade.Settlement.BuyerConsumedQuote != 500 || trade.Settlement.BuyerReleasedQuote != 0 ||
		trade.Settlement.SellerConsumedBase != 5 {
		t.Fatalf("trade = %+v settlement = %+v", trade, trade.Settlement)
	}
	if state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}] != (ledger.Balance{Available: 99500, Reserved: 0}) {
		t.Fatalf("buyer USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "BTC"}] != (ledger.Balance{Available: 994, Reserved: 1}) {
		t.Fatalf("seller BTC = %+v", state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "BTC"}])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}].Available != 100500 {
		t.Fatalf("seller USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}])
	}
	if len(state.Orderbooks["BTCUSDT"].Asks) != 1 || state.Orderbooks["BTCUSDT"].Asks[0].Price != 90 ||
		state.Orderbooks["BTCUSDT"].Asks[0].TotalVolume != 1 {
		t.Fatalf("asks = %+v", state.Orderbooks["BTCUSDT"].Asks)
	}
}

func TestMarketSellAgainstMakerBid(t *testing.T) {
	state := setupTradingState(t)
	bidBatch, err := planLimitForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideBid, Price: 100, Quantity: 5,
		ClientOrderID: "maker-bid", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 1, RequestID: "req-maker-bid"},
	})
	if err != nil {
		t.Fatalf("plan bid: %v", err)
	}
	state = applyPlan(t, state, bidBatch)
	sellBatch, err := planMarketForTest(t, state, PlaceInput{
		Market: "BTCUSDT", Side: wal.SideAsk, Quantity: 5,
		ClientOrderID: "market-sell", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 200, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
		Meta: CommandMeta{AccountID: 2, RequestID: "req-market-sell"},
	})
	if err != nil {
		t.Fatalf("plan market sell: %v", err)
	}
	state = applyPlan(t, state, sellBatch)
	if state.Orders[1].Status != ledger.OrderFilled || state.Orders[2].Status != ledger.OrderFilled {
		t.Fatalf("orders = %+v / %+v", state.Orders[1], state.Orders[2])
	}
	if state.Trades[1].Settlement == nil || state.Trades[1].Settlement.QuoteAmount != 500 ||
		state.Trades[1].Settlement.SellerConsumedBase != 5 {
		t.Fatalf("trade = %+v", state.Trades[1])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "BTC"}] != (ledger.Balance{Available: 995, Reserved: 0}) ||
		state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}].Available != 100500 {
		t.Fatalf("seller balances = %+v / %+v", state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "BTC"}], state.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}])
	}
}

func TestPlannerRejectsZeroAndMismatchedRequestHash(t *testing.T) {
	state := setupTradingState(t)
	stateBefore := state.Clone()

	limitBase := testPlaceLimitInput(state, 1, wal.SideBid, 100, 10, "c1", "req-hash-limit")
	marketBase := testPlaceMarketInput(state, 1, wal.SideBid, 5, "c1", "req-hash-market")
	limitBatch, err := PlanLimit(state, limitBase)
	if err != nil {
		t.Fatalf("valid limit plan: %v", err)
	}
	openState := applyPlan(t, state, limitBatch)
	openBefore := openState.Clone()
	cancelBase := testCancelInput(openState, 1, 1, "req-hash-cancel")

	t.Run("limit", func(t *testing.T) {
		t.Run("zero_hash", func(t *testing.T) {
			in := limitBase
			in.Meta.RequestHash = [32]byte{}
			if _, err := PlanLimit(state, in); !errors.Is(err, ErrInvalidCommandMeta) {
				t.Fatalf("error = %v, want ErrInvalidCommandMeta", err)
			}
		})
		t.Run("tampered_hash", func(t *testing.T) {
			in := limitBase
			in.Meta.RequestHash[0] ^= 0xff
			if _, err := PlanLimit(state, in); !errors.Is(err, ErrRequestHashMismatch) {
				t.Fatalf("error = %v, want ErrRequestHashMismatch", err)
			}
		})
		fieldCases := []struct {
			name   string
			mutate func(*PlaceInput)
		}{
			{"price_changed", func(in *PlaceInput) { in.Price = 101 }},
			{"quantity_changed", func(in *PlaceInput) { in.Quantity = 11 }},
			{"account_changed", func(in *PlaceInput) { in.Meta.AccountID = 2 }},
			{"client_order_id_changed", func(in *PlaceInput) { in.ClientOrderID = "c2" }},
			{"market_changed", func(in *PlaceInput) { in.Market = "ETHUSDT" }},
		}
		for _, fc := range fieldCases {
			t.Run(fc.name, func(t *testing.T) {
				in := limitBase
				fc.mutate(&in)
				if _, err := PlanLimit(state, in); !errors.Is(err, ErrRequestHashMismatch) {
					t.Fatalf("error = %v, want ErrRequestHashMismatch", err)
				}
			})
		}
	})
	t.Run("market", func(t *testing.T) {
		t.Run("zero_hash", func(t *testing.T) {
			in := marketBase
			in.Meta.RequestHash = [32]byte{}
			if _, err := PlanMarket(state, in); !errors.Is(err, ErrInvalidCommandMeta) {
				t.Fatalf("error = %v, want ErrInvalidCommandMeta", err)
			}
		})
		t.Run("tampered_hash", func(t *testing.T) {
			in := marketBase
			in.Meta.RequestHash[0] ^= 0xff
			if _, err := PlanMarket(state, in); !errors.Is(err, ErrRequestHashMismatch) {
				t.Fatalf("error = %v, want ErrRequestHashMismatch", err)
			}
		})
		fieldCases := []struct {
			name   string
			mutate func(*PlaceInput)
		}{
			{"quantity_changed", func(in *PlaceInput) { in.Quantity = 6 }},
			{"account_changed", func(in *PlaceInput) { in.Meta.AccountID = 2 }},
			{"client_order_id_changed", func(in *PlaceInput) { in.ClientOrderID = "c2" }},
			{"market_changed", func(in *PlaceInput) { in.Market = "ETHUSDT" }},
		}
		for _, fc := range fieldCases {
			t.Run(fc.name, func(t *testing.T) {
				in := marketBase
				fc.mutate(&in)
				if _, err := PlanMarket(state, in); !errors.Is(err, ErrRequestHashMismatch) {
					t.Fatalf("error = %v, want ErrRequestHashMismatch", err)
				}
			})
		}
	})
	t.Run("cancel", func(t *testing.T) {
		t.Run("zero_hash", func(t *testing.T) {
			in := cancelBase
			in.Meta.RequestHash = [32]byte{}
			if _, err := PlanCancel(openState, in); !errors.Is(err, ErrInvalidCommandMeta) {
				t.Fatalf("error = %v, want ErrInvalidCommandMeta", err)
			}
		})
		t.Run("tampered_hash", func(t *testing.T) {
			in := cancelBase
			in.Meta.RequestHash[0] ^= 0xff
			if _, err := PlanCancel(openState, in); !errors.Is(err, ErrRequestHashMismatch) {
				t.Fatalf("error = %v, want ErrRequestHashMismatch", err)
			}
		})
		fieldCases := []struct {
			name   string
			mutate func(*CancelInput)
		}{
			{"order_changed", func(in *CancelInput) { in.OrderID = 2 }},
			{"market_changed", func(in *CancelInput) { in.Market = "ETHUSDT" }},
			{"account_changed", func(in *CancelInput) { in.Meta.AccountID = 2 }},
		}
		for _, fc := range fieldCases {
			t.Run(fc.name, func(t *testing.T) {
				in := cancelBase
				fc.mutate(&in)
				if _, err := PlanCancel(openState, in); !errors.Is(err, ErrRequestHashMismatch) {
					t.Fatalf("error = %v, want ErrRequestHashMismatch", err)
				}
			})
		}
	})
	if !reflect.DeepEqual(state, stateBefore) {
		t.Fatal("rejected plans mutated state")
	}
	if !reflect.DeepEqual(openState, openBefore) {
		t.Fatal("rejected cancel plans mutated state")
	}
}

func TestPlannerAcceptsExplicitCommandMeta(t *testing.T) {
	state := setupTradingState(t)
	nextSequences := func(s *ledger.StateStore) (walSeq, cmdSeq, eventSeq uint64) {
		return s.Cursors.LastAppliedWALSequence + 1,
			s.Cursors.LastAppliedCommandSequence + 1,
			s.Cursors.LastAppliedEventSequence + 1
	}
	// Resting limit ask by user 2 with fully explicit metadata and hash.
	walSeq, cmdSeq, eventSeq := nextSequences(state)
	askMeta := CommandMeta{
		ClientID: "client-1", IdempotencyKey: "key-explicit-ask", Scope: wal.CommandPlaceLimit,
		RequestID: "req-explicit-ask", AccountID: 2,
	}
	askMeta.RequestHash = ledger.PlaceLimitRequestHash(ledger.RequestHashMeta{
		ClientID: askMeta.ClientID, IdempotencyKey: askMeta.IdempotencyKey, RequestID: askMeta.RequestID,
	}, "BTCUSDT", askMeta.AccountID, wal.SideAsk, 100, 6, "maker-1")
	askInput := PlaceInput{
		Meta: askMeta, Market: "BTCUSDT", Side: wal.SideAsk, Price: 100, Quantity: 6,
		ClientOrderID: "maker-1", OrderID: state.Cursors.NextOrderID,
		ReservationID: state.Cursors.NextReservationID, WALSequence: walSeq,
		CommandSequence: cmdSeq, FirstEventSequence: eventSeq,
		FirstTradeID: state.Cursors.NextTradeID, FirstJournalID: state.Cursors.NextJournalID,
		CreatedAt: 123,
	}
	askBatch, err := PlanLimit(state, askInput)
	if err != nil {
		t.Fatalf("explicit PlanLimit: %v", err)
	}
	assertBatchMeta := func(t *testing.T, batch wal.EventBatch, meta CommandMeta, createdAt int64, orderID uint64, status wal.ExecutionStatus, summary wal.ResponseSummary) {
		t.Helper()
		if batch.RequestID != meta.RequestID || batch.WALSequence == 0 || batch.CommandSequence == 0 ||
			batch.CreatedAt != createdAt || batch.IdempotencyKey == nil || *batch.IdempotencyKey != meta.IdempotencyKey {
			t.Fatalf("batch envelope mismatch: %+v", batch)
		}
		result := batch.IdempotencyResult
		if result == nil || result.ClientID != meta.ClientID || result.Key != meta.IdempotencyKey ||
			result.Scope != meta.Scope || result.RequestHash != meta.RequestHash ||
			result.ExecutionStatus != status || result.OriginalResponseSummary != summary ||
			result.OrderID == nil || *result.OrderID != orderID || result.ResultKind != wal.ResultOrder ||
			result.CreatedAt != createdAt || result.MatchesSummary == nil {
			t.Fatalf("idempotency result mismatch: %+v", result)
		}
	}
	assertBatchMeta(t, askBatch, askMeta, 123, 1, wal.ExecutionSucceeded, wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""})
	state = applyPlan(t, state, askBatch)

	// Market buy fill by user 1 with explicit metadata.
	walSeq, cmdSeq, eventSeq = nextSequences(state)
	buyMeta := CommandMeta{
		ClientID: "client-1", IdempotencyKey: "key-explicit-buy", Scope: wal.CommandPlaceMarket,
		RequestID: "req-explicit-buy", AccountID: 1,
	}
	buyMeta.RequestHash = ledger.PlaceMarketRequestHash(ledger.RequestHashMeta{
		ClientID: buyMeta.ClientID, IdempotencyKey: buyMeta.IdempotencyKey, RequestID: buyMeta.RequestID,
	}, "BTCUSDT", buyMeta.AccountID, wal.SideBid, 5, "taker-1")
	buyInput := PlaceInput{
		Meta: buyMeta, Market: "BTCUSDT", Side: wal.SideBid, Quantity: 5,
		ClientOrderID: "taker-1", OrderID: state.Cursors.NextOrderID,
		ReservationID: state.Cursors.NextReservationID, WALSequence: walSeq,
		CommandSequence: cmdSeq, FirstEventSequence: eventSeq,
		FirstTradeID: state.Cursors.NextTradeID, FirstJournalID: state.Cursors.NextJournalID,
		CreatedAt: 456,
	}
	buyBatch, err := PlanMarket(state, buyInput)
	if err != nil {
		t.Fatalf("explicit PlanMarket: %v", err)
	}
	assertBatchMeta(t, buyBatch, buyMeta, 456, 2, wal.ExecutionSucceeded, wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""})
	if *buyBatch.IdempotencyResult.MatchesSummary == nil || len(*buyBatch.IdempotencyResult.MatchesSummary) != 1 {
		t.Fatalf("matches summary = %+v", buyBatch.IdempotencyResult.MatchesSummary)
	}
	state = applyPlan(t, state, buyBatch)

	// Market rejected with explicit metadata.
	rejectState := setupTradingState(t)
	walSeq, cmdSeq, eventSeq = nextSequences(rejectState)
	rejectMeta := CommandMeta{
		ClientID: "client-1", IdempotencyKey: "key-explicit-reject", Scope: wal.CommandPlaceMarket,
		RequestID: "req-explicit-reject", AccountID: 1,
	}
	rejectMeta.RequestHash = ledger.PlaceMarketRequestHash(ledger.RequestHashMeta{
		ClientID: rejectMeta.ClientID, IdempotencyKey: rejectMeta.IdempotencyKey, RequestID: rejectMeta.RequestID,
	}, "BTCUSDT", rejectMeta.AccountID, wal.SideBid, 5, "mkt-reject")
	rejectInput := PlaceInput{
		Meta: rejectMeta, Market: "BTCUSDT", Side: wal.SideBid, Quantity: 5,
		ClientOrderID: "mkt-reject", OrderID: rejectState.Cursors.NextOrderID,
		ReservationID: rejectState.Cursors.NextReservationID, WALSequence: walSeq,
		CommandSequence: cmdSeq, FirstEventSequence: eventSeq,
		FirstTradeID: rejectState.Cursors.NextTradeID, FirstJournalID: rejectState.Cursors.NextJournalID,
		CreatedAt: 789,
	}
	rejectBatch, err := PlanMarket(rejectState, rejectInput)
	if err != nil {
		t.Fatalf("explicit PlanMarket reject: %v", err)
	}
	assertBatchMeta(t, rejectBatch, rejectMeta, 789, 1, wal.ExecutionRejected,
		wal.ResponseSummary{HTTPStatus: 400, Outcome: "REJECTED", Message: string(wal.OrderRejectedInsufficientLiquidity)})
	if len(*rejectBatch.IdempotencyResult.MatchesSummary) != 0 || rejectBatch.Events[0].Type != wal.EventOrderRejected {
		t.Fatalf("rejected market batch = %+v", rejectBatch)
	}

	// Cancel resting limit with explicit metadata.
	walSeq, cmdSeq, eventSeq = nextSequences(state)
	cancelMeta := CommandMeta{
		ClientID: "client-1", IdempotencyKey: "key-explicit-cancel", Scope: wal.CommandCancel,
		RequestID: "req-explicit-cancel", AccountID: 2,
	}
	cancelMeta.RequestHash = ledger.CancelRequestHash(ledger.RequestHashMeta{
		ClientID: cancelMeta.ClientID, IdempotencyKey: cancelMeta.IdempotencyKey, RequestID: cancelMeta.RequestID,
	}, "BTCUSDT", cancelMeta.AccountID, 1)
	cancelInput := CancelInput{
		Meta: cancelMeta, Market: "BTCUSDT", OrderID: 1, WALSequence: walSeq,
		CommandSequence: cmdSeq, FirstEventSequence: eventSeq,
		FirstJournalID: state.Cursors.NextJournalID, CreatedAt: 321,
	}
	cancelBatch, err := PlanCancel(state, cancelInput)
	if err != nil {
		t.Fatalf("explicit PlanCancel: %v", err)
	}
	assertBatchMeta(t, cancelBatch, cancelMeta, 321, 1, wal.ExecutionSucceeded, wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""})
}

func TestPlannerRejectsInvalidCommandMeta(t *testing.T) {
	state := setupTradingState(t)
	base := testPlaceLimitInput(state, 1, wal.SideBid, 100, 10, "c1", "req-meta")
	invalidIdentity := []struct {
		name   string
		mutate func(*CommandMeta)
	}{
		{"empty_client_id", func(m *CommandMeta) { m.ClientID = "" }},
		{"space_client_id", func(m *CommandMeta) { m.ClientID = "bad id" }},
		{"long_client_id", func(m *CommandMeta) { m.ClientID = strings.Repeat("a", 65) }},
		{"non_ascii_client_id", func(m *CommandMeta) { m.ClientID = "中" }},
		{"empty_key", func(m *CommandMeta) { m.IdempotencyKey = "" }},
		{"space_key", func(m *CommandMeta) { m.IdempotencyKey = "bad key" }},
		{"long_key", func(m *CommandMeta) { m.IdempotencyKey = strings.Repeat("k", 129) }},
		{"empty_request_id", func(m *CommandMeta) { m.RequestID = "" }},
		{"space_request_id", func(m *CommandMeta) { m.RequestID = "bad req" }},
		{"long_request_id", func(m *CommandMeta) { m.RequestID = strings.Repeat("r", 129) }},
		{"zero_account_id", func(m *CommandMeta) { m.AccountID = 0 }},
		{"wrong_scope", func(m *CommandMeta) { m.Scope = wal.CommandCancel }},
	}
	for _, tc := range invalidIdentity {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			tc.mutate(&in.Meta)
			if _, err := PlanLimit(state, in); !errors.Is(err, ErrInvalidCommandMeta) {
				t.Fatalf("error = %v, want ErrInvalidCommandMeta", err)
			}
		})
	}
	marketBase := testPlaceMarketInput(state, 1, wal.SideBid, 5, "c1", "req-meta-mkt")
	marketBase.Meta.Scope = wal.CommandPlaceLimit
	if _, err := PlanMarket(state, marketBase); !errors.Is(err, ErrInvalidCommandMeta) {
		t.Fatalf("wrong market scope error = %v, want ErrInvalidCommandMeta", err)
	}
	limitBatch, err := PlanLimit(state, base)
	if err != nil {
		t.Fatalf("plan limit: %v", err)
	}
	openState := applyPlan(t, state, limitBatch)
	cancelBase := testCancelInput(openState, 1, 1, "req-meta-cancel")
	for _, mutate := range []func(*CancelInput){
		func(in *CancelInput) { in.Meta.AccountID = 0 },
		func(in *CancelInput) { in.Meta.RequestID = "" },
		func(in *CancelInput) { in.Meta.Scope = wal.CommandPlaceLimit },
	} {
		in := cancelBase
		mutate(&in)
		if _, err := PlanCancel(openState, in); !errors.Is(err, ErrInvalidCommandMeta) {
			t.Fatalf("cancel meta error = %v, want ErrInvalidCommandMeta", err)
		}
	}
	for _, invalid := range []string{"", "bad id", strings.Repeat("a", 65), "中"} {
		in := base
		in.ClientOrderID = invalid
		_, err := PlanLimit(state, in)
		if err == nil || !strings.Contains(err.Error(), "clientOrderId") || errors.Is(err, ErrInvalidCommandMeta) {
			t.Fatalf("invalid clientOrderId %q error = %v, want explicit clientOrderId error", invalid, err)
		}
	}
}

func TestPlannerValidatesCursorsReadOnly(t *testing.T) {
	state := setupTradingState(t)
	stateBefore := state.Clone()
	base := testPlaceLimitInput(state, 1, wal.SideBid, 100, 10, "c1", "req-cursor")
	limitBatch, err := PlanLimit(state, base)
	if err != nil {
		t.Fatalf("valid cursor plan limit: %v", err)
	}
	openState := applyPlan(t, state, limitBatch)
	openBefore := openState.Clone()
	cancelBase := testCancelInput(openState, 1, 1, "req-cursor-cancel")
	if _, err := PlanCancel(openState, cancelBase); err != nil {
		t.Fatalf("valid cursor cancel: %v", err)
	}

	placeCases := []struct {
		name   string
		mutate func(*PlaceInput)
	}{
		{"wal_minus_one", func(in *PlaceInput) { in.WALSequence = state.Cursors.LastAppliedWALSequence }},
		{"wal_plus_one", func(in *PlaceInput) { in.WALSequence += 2 }},
		{"wal_zero", func(in *PlaceInput) { in.WALSequence = 0 }},
		{"wal_max", func(in *PlaceInput) { in.WALSequence = math.MaxUint64 }},
		{"command_minus_one", func(in *PlaceInput) { in.CommandSequence = state.Cursors.LastAppliedCommandSequence }},
		{"command_plus_one", func(in *PlaceInput) { in.CommandSequence += 2 }},
		{"command_zero", func(in *PlaceInput) { in.CommandSequence = 0 }},
		{"command_max", func(in *PlaceInput) { in.CommandSequence = math.MaxUint64 }},
		{"event_minus_one", func(in *PlaceInput) { in.FirstEventSequence = state.Cursors.LastAppliedEventSequence }},
		{"event_plus_one", func(in *PlaceInput) { in.FirstEventSequence += 2 }},
		{"event_zero", func(in *PlaceInput) { in.FirstEventSequence = 0 }},
		{"event_max", func(in *PlaceInput) { in.FirstEventSequence = math.MaxUint64 }},
		{"order_zero", func(in *PlaceInput) { in.OrderID = 0 }},
		{"order_plus_one", func(in *PlaceInput) { in.OrderID += 1 }},
		{"order_max", func(in *PlaceInput) { in.OrderID = math.MaxUint64 }},
		{"reservation_zero", func(in *PlaceInput) { in.ReservationID = 0 }},
		{"reservation_plus_one", func(in *PlaceInput) { in.ReservationID += 1 }},
		{"reservation_max", func(in *PlaceInput) { in.ReservationID = math.MaxUint64 }},
		{"trade_zero", func(in *PlaceInput) { in.FirstTradeID = 0 }},
		{"trade_plus_one", func(in *PlaceInput) { in.FirstTradeID += 1 }},
		{"trade_max", func(in *PlaceInput) { in.FirstTradeID = math.MaxUint64 }},
		{"journal_zero", func(in *PlaceInput) { in.FirstJournalID = 0 }},
		{"journal_minus_one", func(in *PlaceInput) { in.FirstJournalID -= 1 }},
		{"journal_plus_one", func(in *PlaceInput) { in.FirstJournalID += 1 }},
		{"journal_max", func(in *PlaceInput) { in.FirstJournalID = math.MaxUint64 }},
	}
	for _, tc := range placeCases {
		t.Run("place_"+tc.name, func(t *testing.T) {
			in := base
			tc.mutate(&in)
			if _, err := PlanLimit(state, in); !errors.Is(err, ErrCursorMismatch) {
				t.Fatalf("error = %v, want ErrCursorMismatch", err)
			}
		})
	}
	t.Run("place_state_cursors_inconsistent", func(t *testing.T) {
		bad := state.Clone()
		bad.Cursors.NextOrderID = 5
		in := testPlaceLimitInput(bad, 1, wal.SideBid, 100, 10, "c1", "req-cursor-bad-state")
		if _, err := PlanLimit(bad, in); !errors.Is(err, ErrCursorMismatch) {
			t.Fatalf("error = %v, want ErrCursorMismatch", err)
		}
	})
	t.Run("place_overflow_guard", func(t *testing.T) {
		overflow := state.Clone()
		overflow.Cursors.LastAppliedWALSequence = math.MaxUint64
		in := base
		in.WALSequence = 0
		if _, err := PlanLimit(overflow, in); !errors.Is(err, ErrCursorMismatch) {
			t.Fatalf("error = %v, want ErrCursorMismatch", err)
		}
	})

	cancelCases := []struct {
		name   string
		mutate func(*CancelInput)
	}{
		{"wal_minus_one", func(in *CancelInput) { in.WALSequence = openState.Cursors.LastAppliedWALSequence }},
		{"wal_plus_one", func(in *CancelInput) { in.WALSequence += 2 }},
		{"wal_zero", func(in *CancelInput) { in.WALSequence = 0 }},
		{"wal_max", func(in *CancelInput) { in.WALSequence = math.MaxUint64 }},
		{"command_minus_one", func(in *CancelInput) { in.CommandSequence = openState.Cursors.LastAppliedCommandSequence }},
		{"command_plus_one", func(in *CancelInput) { in.CommandSequence += 2 }},
		{"command_zero", func(in *CancelInput) { in.CommandSequence = 0 }},
		{"event_minus_one", func(in *CancelInput) { in.FirstEventSequence = openState.Cursors.LastAppliedEventSequence }},
		{"event_plus_one", func(in *CancelInput) { in.FirstEventSequence += 2 }},
		{"event_zero", func(in *CancelInput) { in.FirstEventSequence = 0 }},
		{"journal_zero", func(in *CancelInput) { in.FirstJournalID = 0 }},
		{"journal_plus_one", func(in *CancelInput) { in.FirstJournalID += 1 }},
		{"journal_max", func(in *CancelInput) { in.FirstJournalID = math.MaxUint64 }},
	}
	for _, tc := range cancelCases {
		t.Run("cancel_"+tc.name, func(t *testing.T) {
			in := cancelBase
			tc.mutate(&in)
			if _, err := PlanCancel(openState, in); !errors.Is(err, ErrCursorMismatch) {
				t.Fatalf("error = %v, want ErrCursorMismatch", err)
			}
		})
	}
	t.Run("cancel_account_mismatch", func(t *testing.T) {
		in := cancelBase
		in.Meta.AccountID = 2
		in.Meta.RequestHash = ledger.CancelRequestHash(ledger.RequestHashMeta{
			ClientID: in.Meta.ClientID, IdempotencyKey: in.Meta.IdempotencyKey, RequestID: in.Meta.RequestID,
		}, in.Market, in.Meta.AccountID, in.OrderID)
		_, err := PlanCancel(openState, in)
		if err == nil || !strings.Contains(err.Error(), "cancel account mismatch") {
			t.Fatalf("error = %v, want cancel account mismatch", err)
		}
	})
	if !reflect.DeepEqual(state, stateBefore) {
		t.Fatal("cursor validation mutated state")
	}
	if !reflect.DeepEqual(openState, openBefore) {
		t.Fatal("cancel cursor validation mutated state")
	}
}

func TestPlannerDoesNotMutateStateOrInput(t *testing.T) {
	state := setupTradingState(t)
	stateBefore := state.Clone()
	in := testPlaceLimitInput(state, 1, wal.SideBid, 100, 10, "c1", "req-no-mutation")
	inBefore := in
	batch, err := PlanLimit(state, in)
	if err != nil {
		t.Fatalf("PlanLimit: %v", err)
	}
	if !reflect.DeepEqual(state, stateBefore) {
		t.Fatal("Planner mutated state")
	}
	if in != inBefore {
		t.Fatal("Planner mutated input")
	}
	expectedMeta := in.Meta
	in.Meta.ClientID = "mutated"
	in.Meta.RequestHash = [32]byte{}
	in.ClientOrderID = "mutated"
	if batch.RequestID != expectedMeta.RequestID || batch.IdempotencyResult.ClientID != expectedMeta.ClientID ||
		batch.IdempotencyResult.RequestHash != expectedMeta.RequestHash {
		t.Fatal("batch metadata aliased to input")
	}
	if len(batch.AccountVersionChanges) == 0 {
		t.Fatal("expected account version changes")
	}
	batch.AccountVersionChanges[0].NewSequence = 99
	if !reflect.DeepEqual(state, stateBefore) {
		t.Fatal("mutating batch affected state")
	}
}
