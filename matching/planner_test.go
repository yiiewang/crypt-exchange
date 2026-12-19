package matching

import (
	"testing"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

func managementBatch(command wal.CommandType, eventType wal.EventType, payload wal.EventPayload, seq uint64, changes []wal.AccountVersionChange) wal.EventBatch {
	if changes == nil {
		changes = []wal.AccountVersionChange{}
	}
	return wal.EventBatch{
		WALSequence: seq, CommandSequence: seq, CommandType: command, RequestID: "req-setup",
		Events: []wal.Event{{
			Type: eventType,
			Data: wal.EventEnvelope{
				EventSequence: seq, EventType: eventType, Scope: wal.ScopeGlobal, Market: "",
				Timestamp: 100, Payload: payload,
			},
		}},
		CreatedAt: 100,
		IdempotencyResult: &wal.IdempotencyResult{
			EventSequenceStart: seq, EventSequenceEnd: seq,
		},
		AccountVersionChanges: changes,
	}
}

func setupTradingState(t *testing.T) *ledger.StateStore {
	t.Helper()
	state := ledger.NewStateStore()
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
		ConfigHash:            [32]byte{1}, Reason: "prepare", Actor: wal.ActorSystem,
	}, 6, nil))
	apply(managementBatch(wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, &wal.FundsTradingActivatedPayload{
		ControlVersion:        2,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
		ConfigHash:            [32]byte{2}, Reason: "activate", Actor: wal.ActorSystem,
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
		next, err := ledger.ApplyBatch(state, wal.EventBatch{
			WALSequence: seq, CommandSequence: seq, CommandType: wal.CommandSimulatedCredit, RequestID: requestID,
			Events: []wal.Event{
				{Type: wal.EventSimulatedCreditApplied, Data: wal.EventEnvelope{EventSequence: seq, EventType: wal.EventSimulatedCreditApplied, Scope: wal.ScopeGlobal, Market: "", Timestamp: 100, Payload: creditPayload}},
				{Type: wal.EventJournalPosted, Data: wal.EventEnvelope{EventSequence: seq + 1, EventType: wal.EventJournalPosted, Scope: wal.ScopeGlobal, Market: "", Timestamp: 100, Payload: journalPayload}},
			},
			CreatedAt: 100,
			IdempotencyResult: &wal.IdempotencyResult{
				EventSequenceStart: seq, EventSequenceEnd: seq + 1,
			},
			AccountVersionChanges: changes,
		}, seq)
		if err != nil {
			t.Fatalf("credit apply: %v", err)
		}
		state = next
	}
	credit(8, 1, "USDT", 100000, 1, 10, 1, "req-credit-1", 1, 1)
	credit(9, 2, "BTC", 1000, 2, 11, 2, "req-credit-2", 1, 2)
	credit(10, 2, "USDT", 100000, 3, 12, 3, "req-credit-3", 2, 3)
	if err := state.AddMarket(ledger.MarketBinding{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}); err != nil {
		t.Fatalf("add market: %v", err)
	}
	return state
}

func applyPlan(t *testing.T, state *ledger.StateStore, batch wal.EventBatch) *ledger.StateStore {
	t.Helper()
	next, err := ledger.ApplyBatch(state, batch, batch.WALSequence)
	if err != nil {
		t.Fatalf("apply plan seq %d: %v", batch.WALSequence, err)
	}
	return next
}

func TestLimitRestingAndCancelFlow(t *testing.T) {
	state := setupTradingState(t)
	// User 1 places resting bid 100 x 10 (freezes 1000 USDT).
	bidBatch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 1, Side: wal.SideBid, Price: 100, Quantity: 10,
		ClientOrderID: "c1", RequestID: "req-1", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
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
	cancelBatch, err := PlanCancel(state, CancelInput{
		Market: "BTCUSDT", AccountID: 1, OrderID: 1, RequestID: "req-cancel-1",
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 200, FirstJournalID: 31, CreatedAt: 100,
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
	if _, err := PlanCancel(state, CancelInput{
		Market: "BTCUSDT", AccountID: 1, OrderID: 1, RequestID: "req-cancel-2",
		WALSequence: 22, CommandSequence: 22, FirstEventSequence: 210, FirstJournalID: 32, CreatedAt: 100,
	}); err == nil {
		t.Fatal("expected cancel of canceled order to fail")
	}
}

func TestLimitCrossingSettlementPriceImprovement(t *testing.T) {
	state := setupTradingState(t)
	// Maker user2 asks 90 x 5.
	askBatch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 2, Side: wal.SideAsk, Price: 90, Quantity: 5,
		ClientOrderID: "maker-1", RequestID: "req-maker", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
	})
	if err != nil {
		t.Fatalf("plan ask: %v", err)
	}
	state = applyPlan(t, state, askBatch)

	// Taker user1 bids 100 x 8: trades 5 @ 90, remaining 3 opens.
	takerBatch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 1, Side: wal.SideBid, Price: 100, Quantity: 8,
		ClientOrderID: "taker-1", RequestID: "req-taker", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 200, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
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
	rejectBatch, err := PlanMarket(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 1, Side: wal.SideBid, Quantity: 5,
		ClientOrderID: "mkt-reject", RequestID: "req-mkt-reject", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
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
	askBatch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 2, Side: wal.SideAsk, Price: 100, Quantity: 5,
		ClientOrderID: "maker-mkt", RequestID: "req-maker-mkt", OrderID: 2, ReservationID: 11,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 110, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
	})
	if err != nil {
		t.Fatalf("plan ask: %v", err)
	}
	state = applyPlan(t, state, askBatch)
	fillBatch, err := PlanMarket(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 1, Side: wal.SideBid, Quantity: 5,
		ClientOrderID: "mkt-fill", RequestID: "req-mkt-fill", OrderID: 3, ReservationID: 12,
		WALSequence: 22, CommandSequence: 22, FirstEventSequence: 120, FirstTradeID: 1, FirstJournalID: 50, CreatedAt: 100,
	})
	if err != nil {
		t.Fatalf("plan market fill: %v", err)
	}
	state = applyPlan(t, state, fillBatch)
	if state.Orders[3].Status != ledger.OrderFilled || state.Orders[3].ReservationID != 12 {
		t.Fatalf("market order = %+v", state.Orders[3])
	}
	if state.Trades[1].Settlement == nil || state.Trades[1].Settlement.BuyerReleasedQuote != 0 ||
		state.Trades[1].Settlement.QuoteAmount != 500 {
		t.Fatalf("market trade = %+v", state.Trades[1])
	}
	if state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}] != (ledger.Balance{Available: 99500, Reserved: 0}) {
		t.Fatalf("buyer USDT = %+v", state.Balances[ledger.BalanceKey{AccountID: 1, AssetID: "USDT"}])
	}
	if state.Reservations[12].Status != wal.ReservationClosed {
		t.Fatalf("market reservation = %+v", state.Reservations[12])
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
		batch, err := PlanLimit(state, PlaceInput{
			Market: "BTCUSDT", AccountID: 2, Side: wal.SideAsk, Price: ask.price, Quantity: ask.qty,
			ClientOrderID: "a" + string(rune('1'+i)), RequestID: "req-a" + string(rune('1'+i)),
			OrderID: ask.order, ReservationID: ask.res, WALSequence: ask.wal, CommandSequence: ask.wal,
			FirstEventSequence: ask.ev, FirstTradeID: 1, FirstJournalID: ask.jid, CreatedAt: 100,
		})
		if err != nil {
			t.Fatalf("plan ask %d: %v", i, err)
		}
		state = applyPlan(t, state, batch)
	}
	batch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 1, Side: wal.SideBid, Price: 101, Quantity: 6,
		ClientOrderID: "taker-fifo", RequestID: "req-taker-fifo", OrderID: 4, ReservationID: 4,
		WALSequence: 23, CommandSequence: 23, FirstEventSequence: 200, FirstTradeID: 1, FirstJournalID: 60, CreatedAt: 100,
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
	askBatch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 2, Side: wal.SideAsk, Price: 100, Quantity: 5,
		ClientOrderID: "self-ask", RequestID: "req-self-ask", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
	})
	if err != nil {
		t.Fatalf("plan ask: %v", err)
	}
	state = applyPlan(t, state, askBatch)
	if _, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 2, Side: wal.SideBid, Price: 100, Quantity: 5,
		ClientOrderID: "self-bid", RequestID: "req-self-bid", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 110, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
	}); err == nil {
		t.Fatal("expected self trade rejection")
	}
	if _, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 1, Side: wal.SideBid, Price: 100, Quantity: 2000,
		ClientOrderID: "too-big", RequestID: "req-too-big", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 110, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
	}); err == nil {
		t.Fatal("expected insufficient funds rejection")
	}
}

func TestLimitSellAgainstMakerBid(t *testing.T) {
	state := setupTradingState(t)
	bidBatch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 1, Side: wal.SideBid, Price: 100, Quantity: 5,
		ClientOrderID: "maker-bid", RequestID: "req-maker-bid", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
	})
	if err != nil {
		t.Fatalf("plan bid: %v", err)
	}
	state = applyPlan(t, state, bidBatch)
	askBatch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 2, Side: wal.SideAsk, Price: 90, Quantity: 6,
		ClientOrderID: "taker-ask", RequestID: "req-taker-ask", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 200, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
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
	bidBatch, err := PlanLimit(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 1, Side: wal.SideBid, Price: 100, Quantity: 5,
		ClientOrderID: "maker-bid", RequestID: "req-maker-bid", OrderID: 1, ReservationID: 1,
		WALSequence: 20, CommandSequence: 20, FirstEventSequence: 100, FirstTradeID: 1, FirstJournalID: 30, CreatedAt: 100,
	})
	if err != nil {
		t.Fatalf("plan bid: %v", err)
	}
	state = applyPlan(t, state, bidBatch)
	sellBatch, err := PlanMarket(state, PlaceInput{
		Market: "BTCUSDT", AccountID: 2, Side: wal.SideAsk, Quantity: 5,
		ClientOrderID: "market-sell", RequestID: "req-market-sell", OrderID: 2, ReservationID: 2,
		WALSequence: 21, CommandSequence: 21, FirstEventSequence: 200, FirstTradeID: 1, FirstJournalID: 40, CreatedAt: 100,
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
