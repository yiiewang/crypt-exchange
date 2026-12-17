package domain

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

const testMarket = "ETH"

var testMarketSpec = MarketSpec{
	PriceScale: 100,
	QtyScale:   100,
	TickSize:   1,
	LotSize:    1,
}

type testEnv struct {
	t     *testing.T
	store *StateStore
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	return &testEnv{
		t:     t,
		store: NewStateStore(map[string]MarketSpec{testMarket: testMarketSpec}),
	}
}

func setEventMeta(raw DomainEvent, meta EventMeta) {
	switch e := raw.(type) {
	case *OrderAccepted:
		e.EventMeta = meta
	case *OrderRejected:
		e.EventMeta = meta
	case *OrderOpened:
		e.EventMeta = meta
	case *TradeExecuted:
		e.EventMeta = meta
	case *OrderPartiallyFilled:
		e.EventMeta = meta
	case *OrderFilled:
		e.EventMeta = meta
	case *OrderCanceled:
		e.EventMeta = meta
	}
}

func prepareBatchFor(store *StateStore, cmdType string, events ...DomainEvent) EventBatch {
	walSeq := store.LastAppliedWALSequence + 1
	cmdSeq := store.LastAppliedCommandSequence + 1
	seq := store.LastAppliedEventSeq
	for _, raw := range events {
		seq++
		setEventMeta(raw, EventMeta{
			EventSeq:      seq,
			SchemaVersion: SchemaVersionV1,
			Timestamp:     int64(1000 + seq),
			Market:        testMarket,
		})
	}
	return EventBatch{
		SchemaVersion:   SchemaVersionV1,
		WALSequence:     walSeq,
		CommandSequence: cmdSeq,
		CommandType:     cmdType,
		Events:          events,
		CreatedAt:       2000,
	}
}

func (e *testEnv) prepareBatch(cmdType string, events ...DomainEvent) EventBatch {
	return prepareBatchFor(e.store, cmdType, events...)
}

func (e *testEnv) applyRaw(cmdType string, events ...DomainEvent) (*StateStore, error) {
	batch := e.prepareBatch(cmdType, events...)
	return e.store.ApplyBatch(batch)
}

func (e *testEnv) applyOK(cmdType string, events ...DomainEvent) *StateStore {
	e.t.Helper()
	next, err := e.applyRaw(cmdType, events...)
	if err != nil {
		e.t.Fatalf("ApplyBatch failed: %v", err)
	}
	if err := next.ValidateInvariants(); err != nil {
		e.t.Fatalf("ValidateInvariants failed: %v", err)
	}
	e.store = next
	return next
}

func (e *testEnv) applyFail(cmdType string, events ...DomainEvent) error {
	e.t.Helper()
	before := e.store.Clone()
	next, err := e.applyRaw(cmdType, events...)
	if err == nil {
		e.t.Fatalf("ApplyBatch unexpectedly succeeded")
	}
	if next != nil {
		e.t.Fatalf("failed ApplyBatch returned non-nil state")
	}
	if !reflect.DeepEqual(e.store, before) {
		e.t.Fatalf("failed ApplyBatch mutated receiver state")
	}
	return err
}

func (e *testEnv) openMaker(id uint64, side Side, price PriceTicks, size QtyUnits, placementSeq uint64) {
	e.t.Helper()
	e.applyOK(CommandTypePlaceLimit,
		evAccepted(id, side, OrderTypeLimit, price, size),
		evOpened(id, side, price, size, 2, placementSeq),
	)
}

func (e *testEnv) acceptMarketTaker(id uint64, side Side, size QtyUnits) {
	e.t.Helper()
	e.applyOK(CommandTypePlaceMarket, evAccepted(id, side, OrderTypeMarket, 0, size))
}

func (e *testEnv) setupMakerAndTaker(askPrice PriceTicks, makerSize, takerSize QtyUnits) (makerID, takerID uint64) {
	e.t.Helper()
	e.openMaker(1, SideAsk, askPrice, makerSize, 1)
	e.acceptMarketTaker(2, SideBid, takerSize)
	return 1, 2
}

func evAccepted(id uint64, side Side, typ OrderType, price PriceTicks, size QtyUnits) *OrderAccepted {
	return &OrderAccepted{
		OrderID:      id,
		Side:         side,
		OrderType:    typ,
		Price:        price,
		OriginalSize: size,
		OrderVersion: 1,
	}
}

func evRejected(id uint64, side Side, typ OrderType, price PriceTicks, size QtyUnits) *OrderRejected {
	return &OrderRejected{
		OrderID:      id,
		Side:         side,
		OrderType:    typ,
		Price:        price,
		OriginalSize: size,
		Reason:       ReasonInsufficientLiquidity,
		OrderVersion: 1,
	}
}

func evOpened(id uint64, side Side, price PriceTicks, remaining QtyUnits, version, placementSeq uint64) *OrderOpened {
	return &OrderOpened{
		OrderID:       id,
		Side:          side,
		Price:         price,
		RemainingSize: remaining,
		OrderVersion:  version,
		PlacementSeq:  placementSeq,
	}
}

func evTrade(tradeID, takerID, makerID uint64, price PriceTicks, qty QtyUnits,
	takerSide, makerSide Side, expectedTakerVersion, expectedMakerVersion uint64) *TradeExecuted {
	return &TradeExecuted{
		TradeID:              tradeID,
		TakerOrderID:         takerID,
		MakerOrderID:         makerID,
		Price:                price,
		Quantity:             qty,
		TakerSide:            takerSide,
		MakerSide:            makerSide,
		ExpectedTakerVersion: expectedTakerVersion,
		ExpectedMakerVersion: expectedMakerVersion,
	}
}

func evPartial(orderID, tradeID uint64, fill, cumulative, remaining QtyUnits, version uint64) *OrderPartiallyFilled {
	return &OrderPartiallyFilled{
		OrderID:              orderID,
		TradeID:              tradeID,
		FillSize:             fill,
		CumulativeFilledSize: cumulative,
		RemainingSize:        remaining,
		OrderVersion:         version,
	}
}

func evFilled(orderID, tradeID uint64, fill, cumulative QtyUnits, version uint64) *OrderFilled {
	return &OrderFilled{
		OrderID:              orderID,
		TradeID:              tradeID,
		FillSize:             fill,
		CumulativeFilledSize: cumulative,
		RemainingSize:        0,
		OrderVersion:         version,
	}
}

func evCanceled(orderID uint64, canceled, cumulative QtyUnits, version uint64) *OrderCanceled {
	return &OrderCanceled{
		OrderID:              orderID,
		CanceledSize:         canceled,
		CumulativeFilledSize: cumulative,
		RemainingSize:        0,
		OrderVersion:         version,
	}
}

func TestApplyOrderAcceptedCreatesOrder(t *testing.T) {
	env := newTestEnv(t)
	original := env.store
	next, err := original.ApplyBatch(env.prepareBatch(CommandTypePlaceLimit,
		evAccepted(1, SideBid, OrderTypeLimit, 10000, 10),
	))
	if err != nil {
		t.Fatalf("ApplyBatch failed: %v", err)
	}
	if err := next.ValidateInvariants(); err != nil {
		t.Fatalf("invariants: %v", err)
	}
	order, ok := next.Orders[1]
	if !ok {
		t.Fatal("order 1 was not created")
	}
	if order.Status != StatusNew || order.Version != 1 {
		t.Fatalf("unexpected status/version: %s/%d", order.Status, order.Version)
	}
	if order.OriginalSize != 10 || order.RemainingSize != 10 || order.FilledSize != 0 || order.CanceledSize != 0 {
		t.Fatalf("unexpected quantities: %+v", order)
	}
	if order.Limit != nil || order.PlacementSeq != 0 {
		t.Fatalf("NEW order must not be in book: limit=%v placement=%d", order.Limit, order.PlacementSeq)
	}
	if next.NextOrderID != 2 || next.LastAppliedEventSeq != 1 || next.LastAppliedWALSequence != 1 || next.LastAppliedCommandSequence != 1 {
		t.Fatalf("unexpected cursors: next=%d ev=%d wal=%d cmd=%d",
			next.NextOrderID, next.LastAppliedEventSeq, next.LastAppliedWALSequence, next.LastAppliedCommandSequence)
	}
	if len(next.Orderbooks[testMarket].Asks) != 0 || len(next.Orderbooks[testMarket].Bids) != 0 {
		t.Fatal("accepted order must not be in book")
	}
	if len(original.Orders) != 0 {
		t.Fatal("receiver was mutated")
	}
}

func TestApplyBatchRejectsMalformedBatch(t *testing.T) {
	env := newTestEnv(t)

	t.Run("empty_batch", func(t *testing.T) {
		batch := EventBatch{
			SchemaVersion:   SchemaVersionV1,
			WALSequence:     1,
			CommandSequence: 1,
			CommandType:     CommandTypePlaceLimit,
			CreatedAt:       1000,
		}
		if _, err := env.store.ApplyBatch(batch); !errors.Is(err, ErrEmptyBatch) {
			t.Fatalf("error = %v, want %v", err, ErrEmptyBatch)
		}
	})

	t.Run("schema_mismatch", func(t *testing.T) {
		batch := env.prepareBatch(CommandTypePlaceLimit,
			evAccepted(1, SideBid, OrderTypeLimit, 10000, 10),
		)
		batch.SchemaVersion = 2
		if _, err := env.store.ApplyBatch(batch); !errors.Is(err, ErrInvalidSchema) {
			t.Fatalf("error = %v, want %v", err, ErrInvalidSchema)
		}
	})

	t.Run("event_sequence_gap", func(t *testing.T) {
		batch := env.prepareBatch(CommandTypePlaceLimit,
			evAccepted(1, SideBid, OrderTypeLimit, 10000, 10),
			evOpened(1, SideBid, 10000, 10, 2, 1),
		)
		batch.Events[1].(*OrderOpened).EventSeq += 1
		if _, err := env.store.ApplyBatch(batch); !errors.Is(err, ErrInvalidSequence) {
			t.Fatalf("error = %v, want %v", err, ErrInvalidSequence)
		}
	})

	t.Run("command_sequence_gap", func(t *testing.T) {
		batch := env.prepareBatch(CommandTypePlaceLimit,
			evAccepted(1, SideBid, OrderTypeLimit, 10000, 10),
		)
		batch.CommandSequence += 1
		if _, err := env.store.ApplyBatch(batch); !errors.Is(err, ErrInvalidSequence) {
			t.Fatalf("error = %v, want %v", err, ErrInvalidSequence)
		}
	})

	t.Run("wal_sequence_gap", func(t *testing.T) {
		batch := env.prepareBatch(CommandTypePlaceLimit,
			evAccepted(1, SideBid, OrderTypeLimit, 10000, 10),
		)
		batch.WALSequence += 1
		if _, err := env.store.ApplyBatch(batch); !errors.Is(err, ErrInvalidSequence) {
			t.Fatalf("error = %v, want %v", err, ErrInvalidSequence)
		}
	})

	t.Run("unknown_command_type", func(t *testing.T) {
		batch := env.prepareBatch(CommandTypePlaceLimit,
			evAccepted(1, SideBid, OrderTypeLimit, 10000, 10),
		)
		batch.CommandType = "UNKNOWN"
		if _, err := env.store.ApplyBatch(batch); !errors.Is(err, ErrInvalidCommandType) {
			t.Fatalf("error = %v, want %v", err, ErrInvalidCommandType)
		}
	})
}

func TestApplyOrderRejectedCreatesRejectedOrder(t *testing.T) {
	env := newTestEnv(t)
	next := env.applyOK(CommandTypePlaceMarket,
		evRejected(5, SideBid, OrderTypeMarket, 0, 10),
	)
	order, ok := next.Orders[5]
	if !ok {
		t.Fatal("rejected order missing")
	}
	if order.Status != StatusRejected || order.Version != 1 {
		t.Fatalf("unexpected status/version: %s/%d", order.Status, order.Version)
	}
	if order.OriginalSize != 10 || order.FilledSize != 0 || order.RemainingSize != 0 || order.CanceledSize != 0 {
		t.Fatalf("unexpected rejected quantities: %+v", order)
	}
	if order.Limit != nil || order.PlacementSeq != 0 {
		t.Fatal("rejected order must not be in book")
	}
	if next.NextOrderID != 6 {
		t.Fatalf("NextOrderID = %d, want 6", next.NextOrderID)
	}
	if len(next.Trades) != 0 || len(next.Orderbooks[testMarket].Asks) != 0 || len(next.Orderbooks[testMarket].Bids) != 0 {
		t.Fatal("rejected order must not create trades/book entries")
	}
}

func TestApplyOrderOpenedSetsLimitAndValidatesBook(t *testing.T) {
	env := newTestEnv(t)
	next := env.applyOK(CommandTypePlaceLimit,
		evAccepted(1, SideAsk, OrderTypeLimit, 10000, 10),
		evOpened(1, SideAsk, 10000, 10, 2, 1),
	)
	order := next.Orders[1]
	if order.Status != StatusOpen || order.Version != 2 || order.PlacementSeq != 1 {
		t.Fatalf("unexpected opened order: %+v", order)
	}
	if order.Limit == nil || order.Limit.Price != 10000 || order.Limit.Side != SideAsk {
		t.Fatalf("order.Limit not set correctly: %+v", order.Limit)
	}
	book := next.Orderbooks[testMarket]
	if book.AskLimits[10000] != order.Limit || len(book.Asks) != 1 || book.Asks[0] != order.Limit {
		t.Fatalf("book index mismatch: map=%p asks=%v order.Limit=%p",
			book.AskLimits[10000], book.Asks, order.Limit)
	}
	if order.Limit.TotalVolume != 10 || len(order.Limit.Orders) != 1 || order.Limit.Orders[0] != order {
		t.Fatalf("unexpected level state: %+v", order.Limit)
	}

	env2 := newTestEnv(t)
	err := env2.applyFail(CommandTypePlaceLimit,
		evAccepted(1, SideAsk, OrderTypeLimit, 10000, 10),
		evOpened(1, SideAsk, 10001, 10, 2, 1),
	)
	if !errors.Is(err, ErrInvalidPrice) {
		t.Fatalf("price mismatch error = %v, want %v", err, ErrInvalidPrice)
	}
}

func TestApplyDuplicateOrderIDRejected(t *testing.T) {
	env := newTestEnv(t)
	env.applyOK(CommandTypePlaceLimit, evAccepted(1, SideBid, OrderTypeLimit, 10000, 10))

	err := env.applyFail(CommandTypePlaceLimit, evAccepted(1, SideBid, OrderTypeLimit, 10000, 5))
	if !errors.Is(err, ErrDuplicateOrderID) {
		t.Fatalf("error = %v, want %v", err, ErrDuplicateOrderID)
	}
}

func TestApplyTradeExecutedAndPartialFill(t *testing.T) {
	env := newTestEnv(t)
	makerID, takerID := env.setupMakerAndTaker(10000, 10, 4)

	next := env.applyOK(CommandTypePlaceMarket,
		evTrade(1, takerID, makerID, 10000, 3, SideBid, SideAsk, 1, 2),
		evPartial(makerID, 1, 3, 3, 7, 3),
		evPartial(takerID, 1, 3, 3, 1, 2),
	)

	maker := next.Orders[makerID]
	if maker.Status != StatusPartiallyFilled || maker.Version != 3 || maker.FilledSize != 3 || maker.RemainingSize != 7 {
		t.Fatalf("unexpected maker state: %+v", maker)
	}
	if maker.Limit == nil || maker.Limit.TotalVolume != 7 || len(maker.Limit.Orders) != 1 {
		t.Fatalf("unexpected maker book state: %+v", maker.Limit)
	}
	taker := next.Orders[takerID]
	if taker.Status != StatusPartiallyFilled || taker.Version != 2 || taker.FilledSize != 3 || taker.RemainingSize != 1 {
		t.Fatalf("unexpected taker state: %+v", taker)
	}
	if taker.Limit != nil {
		t.Fatal("market taker must not be in book")
	}
	trade, ok := next.Trades[1]
	if !ok {
		t.Fatal("trade 1 missing")
	}
	if trade.TradeID != 1 || trade.Market != testMarket ||
		trade.TakerOrderID != takerID || trade.MakerOrderID != makerID ||
		trade.Price != 10000 || trade.Size != 3 || trade.EventSequence != 4 ||
		trade.TakerSide != SideBid || trade.MakerSide != SideAsk ||
		trade.TakerVersionBefore != 1 || trade.MakerVersionBefore != 2 ||
		trade.CommandSequence != 3 || trade.Timestamp != 1004 {
		t.Fatalf("unexpected trade mapping: %+v", trade)
	}
	if err := next.ValidateInvariants(); err != nil {
		t.Fatalf("invariants: %v", err)
	}
}

func TestApplyTradeVersionPreconditions(t *testing.T) {
	t.Run("taker_version_mismatch", func(t *testing.T) {
		env := newTestEnv(t)
		makerID, takerID := env.setupMakerAndTaker(10000, 10, 4)
		err := env.applyFail(CommandTypePlaceMarket,
			evTrade(1, takerID, makerID, 10000, 2, SideBid, SideAsk, 2, 2),
			evPartial(makerID, 1, 2, 2, 8, 3),
			evPartial(takerID, 1, 2, 2, 2, 2),
		)
		if !errors.Is(err, ErrVersionMismatch) {
			t.Fatalf("error = %v, want %v", err, ErrVersionMismatch)
		}
	})
	t.Run("maker_version_mismatch", func(t *testing.T) {
		env := newTestEnv(t)
		makerID, takerID := env.setupMakerAndTaker(10000, 10, 4)
		err := env.applyFail(CommandTypePlaceMarket,
			evTrade(1, takerID, makerID, 10000, 2, SideBid, SideAsk, 1, 3),
			evPartial(makerID, 1, 2, 2, 8, 3),
			evPartial(takerID, 1, 2, 2, 2, 2),
		)
		if !errors.Is(err, ErrVersionMismatch) {
			t.Fatalf("error = %v, want %v", err, ErrVersionMismatch)
		}
	})
}

func TestApplyDuplicateTradeIDRejected(t *testing.T) {
	env := newTestEnv(t)
	makerID, takerID := env.setupMakerAndTaker(10000, 10, 5)
	env.applyOK(CommandTypePlaceMarket,
		evTrade(1, takerID, makerID, 10000, 2, SideBid, SideAsk, 1, 2),
		evPartial(makerID, 1, 2, 2, 8, 3),
		evPartial(takerID, 1, 2, 2, 3, 2),
	)
	err := env.applyFail(CommandTypePlaceMarket,
		evTrade(1, takerID, makerID, 10000, 1, SideBid, SideAsk, 2, 3),
		evPartial(makerID, 1, 1, 3, 7, 4),
		evPartial(takerID, 1, 1, 3, 2, 3),
	)
	if !errors.Is(err, ErrDuplicateTradeID) {
		t.Fatalf("error = %v, want %v", err, ErrDuplicateTradeID)
	}
}

func TestApplyOrderFilledRemovesOrder(t *testing.T) {
	env := newTestEnv(t)
	makerID, takerID := env.setupMakerAndTaker(10000, 10, 10)
	next := env.applyOK(CommandTypePlaceMarket,
		evTrade(1, takerID, makerID, 10000, 10, SideBid, SideAsk, 1, 2),
		evFilled(makerID, 1, 10, 10, 3),
		evFilled(takerID, 1, 10, 10, 2),
	)
	maker := next.Orders[makerID]
	if maker.Status != StatusFilled || maker.Version != 3 || maker.FilledSize != 10 || maker.RemainingSize != 0 || maker.CanceledSize != 0 {
		t.Fatalf("unexpected maker: %+v", maker)
	}
	if maker.Limit != nil {
		t.Fatal("filled maker must have Limit nil")
	}
	taker := next.Orders[takerID]
	if taker.Status != StatusFilled || taker.Version != 2 || taker.FilledSize != 10 || taker.RemainingSize != 0 {
		t.Fatalf("unexpected taker: %+v", taker)
	}
	book := next.Orderbooks[testMarket]
	if len(book.Asks) != 0 || len(book.AskLimits) != 0 {
		t.Fatalf("empty ask level was not removed: asks=%d map=%d", len(book.Asks), len(book.AskLimits))
	}
	if len(next.Trades) != 1 || next.Trades[1].Size != 10 {
		t.Fatalf("unexpected trades: %+v", next.Trades)
	}
}

func TestApplyOrderCanceledUpdatesBookTotalVolume(t *testing.T) {
	t.Run("partial_fill_then_cancel", func(t *testing.T) {
		env := newTestEnv(t)
		makerID, takerID := env.setupMakerAndTaker(10000, 10, 3)
		env.applyOK(CommandTypePlaceMarket,
			evTrade(1, takerID, makerID, 10000, 3, SideBid, SideAsk, 1, 2),
			evPartial(makerID, 1, 3, 3, 7, 3),
			evFilled(takerID, 1, 3, 3, 2),
		)
		next := env.applyOK(CommandTypeCancel, evCanceled(makerID, 7, 3, 4))
		maker := next.Orders[makerID]
		if maker.Status != StatusCanceled || maker.Version != 4 || maker.FilledSize != 3 ||
			maker.RemainingSize != 0 || maker.CanceledSize != 7 || maker.Limit != nil {
			t.Fatalf("unexpected canceled order: %+v", maker)
		}
		if len(next.Trades) != 1 {
			t.Fatal("cancel must not create a trade")
		}
		book := next.Orderbooks[testMarket]
		if len(book.Asks) != 0 || len(book.AskLimits) != 0 {
			t.Fatal("empty ask level was not removed after cancel")
		}
	})

	t.Run("cancel_keeps_other_order_at_level", func(t *testing.T) {
		env := newTestEnv(t)
		env.openMaker(1, SideAsk, 10000, 4, 1)
		env.applyOK(CommandTypePlaceLimit,
			evAccepted(2, SideAsk, OrderTypeLimit, 10000, 6),
			evOpened(2, SideAsk, 10000, 6, 2, 2),
		)
		next := env.applyOK(CommandTypeCancel, evCanceled(1, 4, 0, 3))
		book := next.Orderbooks[testMarket]
		limit := book.AskLimits[10000]
		if limit == nil {
			t.Fatal("level should remain")
		}
		if limit.TotalVolume != 6 || len(limit.Orders) != 1 || limit.Orders[0].OrderID != 2 {
			t.Fatalf("unexpected level state: %+v", limit)
		}
		if next.Orders[1].Status != StatusCanceled || next.Orders[1].Limit != nil {
			t.Fatalf("unexpected canceled order: %+v", next.Orders[1])
		}
		if next.Orders[2].Limit != limit {
			t.Fatal("remaining order must keep Limit pointer")
		}
	})
}

func TestApplyMultiplePartialFillsCumulative(t *testing.T) {
	env := newTestEnv(t)
	env.openMaker(1, SideAsk, 10000, 10, 1)
	env.acceptMarketTaker(2, SideBid, 3)
	next := env.applyOK(CommandTypePlaceMarket,
		evTrade(1, 2, 1, 10000, 3, SideBid, SideAsk, 1, 2),
		evPartial(1, 1, 3, 3, 7, 3),
		evFilled(2, 1, 3, 3, 2),
	)
	env.store = next
	env.acceptMarketTaker(3, SideBid, 2)
	next = env.applyOK(CommandTypePlaceMarket,
		evTrade(2, 3, 1, 10000, 2, SideBid, SideAsk, 1, 3),
		evPartial(1, 2, 2, 5, 5, 4),
		evFilled(3, 2, 2, 2, 2),
	)
	maker := next.Orders[1]
	if maker.Status != StatusPartiallyFilled || maker.Version != 4 || maker.FilledSize != 5 || maker.RemainingSize != 5 {
		t.Fatalf("second partial fill state: %+v", maker)
	}
	if next.Trades[2].Size != 2 {
		t.Fatalf("Trade.Size = %d, want 2", next.Trades[2].Size)
	}
	env.store = next
	env.acceptMarketTaker(4, SideBid, 5)
	next = env.applyOK(CommandTypePlaceMarket,
		evTrade(3, 4, 1, 10000, 5, SideBid, SideAsk, 1, 4),
		evFilled(1, 3, 5, 10, 5),
		evFilled(4, 3, 5, 5, 2),
	)
	maker = next.Orders[1]
	if maker.Status != StatusFilled || maker.Version != 5 || maker.FilledSize != 10 || maker.RemainingSize != 0 || maker.Limit != nil {
		t.Fatalf("final maker state: %+v", maker)
	}
	if len(next.Orderbooks[testMarket].Asks) != 0 {
		t.Fatal("fully filled maker level should be removed")
	}
	if len(next.Trades) != 3 || next.Trades[1].Size != 3 || next.Trades[2].Size != 2 || next.Trades[3].Size != 5 {
		t.Fatalf("unexpected trades: %+v", next.Trades)
	}
}

func TestApplyCrossMultipleMakersCompleteBatch(t *testing.T) {
	env := newTestEnv(t)
	// Quantities are in fixed-point units: 100 = 1.00, 150 = 1.50, 250 = 2.50.
	env.openMaker(1, SideAsk, 10000, 100, 1)
	env.openMaker(2, SideAsk, 11000, 200, 2)

	old := env.store
	before := old.Clone()
	// Design example scaled to units: taker buys 250, fills 100 + 150.
	batch := prepareBatchFor(old, CommandTypePlaceMarket,
		evAccepted(3, SideBid, OrderTypeMarket, 0, 250),
		evTrade(1, 3, 1, 10000, 100, SideBid, SideAsk, 1, 2),
		evFilled(1, 1, 100, 100, 3),
		evPartial(3, 1, 100, 100, 150, 2),
		evTrade(2, 3, 2, 11000, 150, SideBid, SideAsk, 2, 2),
		evPartial(2, 2, 150, 150, 50, 3),
		evFilled(3, 2, 150, 250, 3),
	)
	next, err := old.ApplyBatch(batch)
	if err != nil {
		t.Fatalf("ApplyBatch failed: %v", err)
	}
	if err := next.ValidateInvariants(); err != nil {
		t.Fatalf("invariants: %v", err)
	}
	if !reflect.DeepEqual(old, before) {
		t.Fatal("ApplyBatch mutated receiver")
	}

	if o := next.Orders[1]; o.Status != StatusFilled || o.Version != 3 || o.FilledSize != 100 || o.RemainingSize != 0 || o.Limit != nil {
		t.Fatalf("maker A state: %+v", o)
	}
	if o := next.Orders[2]; o.Status != StatusPartiallyFilled || o.Version != 3 || o.FilledSize != 150 || o.RemainingSize != 50 || o.Limit == nil {
		t.Fatalf("maker B state: %+v", o)
	}
	if o := next.Orders[3]; o.Status != StatusFilled || o.Version != 3 || o.FilledSize != 250 || o.RemainingSize != 0 || o.Limit != nil {
		t.Fatalf("taker state: %+v", o)
	}
	book := next.Orderbooks[testMarket]
	if book.AskLimits[10000] != nil {
		t.Fatal("10000 level must be removed")
	}
	level := book.AskLimits[11000]
	if level == nil || level.TotalVolume != 50 || len(level.Orders) != 1 || level.Orders[0].OrderID != 2 {
		t.Fatalf("unexpected 11000 level: %+v", level)
	}
	if len(next.Trades) != 2 || next.Trades[1].Size != 100 || next.Trades[2].Size != 150 {
		t.Fatalf("unexpected trades: %+v", next.Trades)
	}
	if next.Trades[1].EventSequence != 6 || next.Trades[2].EventSequence != 9 {
		t.Fatalf("unexpected trade event sequences: %d, %d", next.Trades[1].EventSequence, next.Trades[2].EventSequence)
	}
	if next.Trades[1].TakerVersionBefore != 1 || next.Trades[1].MakerVersionBefore != 2 ||
		next.Trades[2].TakerVersionBefore != 2 || next.Trades[2].MakerVersionBefore != 2 {
		t.Fatalf("unexpected trade version mapping: %+v %+v", next.Trades[1], next.Trades[2])
	}
}

func TestApplyIncompleteBatchRejected(t *testing.T) {
	t.Run("missing_taker_state_event", func(t *testing.T) {
		env := newTestEnv(t)
		makerID, takerID := env.setupMakerAndTaker(10000, 10, 4)
		err := env.applyFail(CommandTypePlaceMarket,
			evTrade(1, takerID, makerID, 10000, 3, SideBid, SideAsk, 1, 2),
			evPartial(makerID, 1, 3, 3, 7, 3),
		)
		if !errors.Is(err, ErrIncompleteBatch) {
			t.Fatalf("error = %v, want %v", err, ErrIncompleteBatch)
		}
	})

	t.Run("trade_without_state_events", func(t *testing.T) {
		env := newTestEnv(t)
		makerID, takerID := env.setupMakerAndTaker(10000, 10, 4)
		err := env.applyFail(CommandTypePlaceMarket,
			evTrade(1, takerID, makerID, 10000, 3, SideBid, SideAsk, 1, 2),
		)
		if !errors.Is(err, ErrIncompleteBatch) {
			t.Fatalf("error = %v, want %v", err, ErrIncompleteBatch)
		}
	})

	t.Run("taker_before_maker", func(t *testing.T) {
		env := newTestEnv(t)
		makerID, takerID := env.setupMakerAndTaker(10000, 10, 4)
		err := env.applyFail(CommandTypePlaceMarket,
			evTrade(1, takerID, makerID, 10000, 3, SideBid, SideAsk, 1, 2),
			evPartial(takerID, 1, 3, 3, 1, 2),
			evPartial(makerID, 1, 3, 3, 7, 3),
		)
		if !errors.Is(err, ErrTradeValidation) {
			t.Fatalf("error = %v, want %v", err, ErrTradeValidation)
		}
	})

	t.Run("state_event_without_trade", func(t *testing.T) {
		env := newTestEnv(t)
		makerID, _ := env.setupMakerAndTaker(10000, 10, 4)
		err := env.applyFail(CommandTypePlaceMarket, evPartial(makerID, 1, 3, 3, 7, 3))
		if !errors.Is(err, ErrIncompleteBatch) {
			t.Fatalf("error = %v, want %v", err, ErrIncompleteBatch)
		}
	})
}

func TestApplyPartialFillQuantityConservation(t *testing.T) {
	env := newTestEnv(t)
	makerID, takerID := env.setupMakerAndTaker(10000, 10, 4)
	err := env.applyFail(CommandTypePlaceMarket,
		evTrade(1, takerID, makerID, 10000, 3, SideBid, SideAsk, 1, 2),
		evPartial(makerID, 1, 3, 4, 7, 3), // cumulative 4 != order.FilledSize 3
		evPartial(takerID, 1, 3, 3, 1, 2),
	)
	if !errors.Is(err, ErrConservation) {
		t.Fatalf("error = %v, want %v", err, ErrConservation)
	}
}

func TestApplyBookAndOrderInvariantsDetection(t *testing.T) {
	env := newTestEnv(t)
	makerID, takerID := env.setupMakerAndTaker(10000, 10, 4)
	next := env.applyOK(CommandTypePlaceMarket,
		evTrade(1, takerID, makerID, 10000, 3, SideBid, SideAsk, 1, 2),
		evPartial(makerID, 1, 3, 3, 7, 3),
		evPartial(takerID, 1, 3, 3, 1, 2),
	)

	t.Run("order_conservation_corruption", func(t *testing.T) {
		clone := next.Clone()
		clone.Orders[makerID].RemainingSize = 6
		if err := clone.ValidateInvariants(); !errors.Is(err, ErrConservation) {
			t.Fatalf("error = %v, want %v", err, ErrConservation)
		}
	})

	t.Run("total_volume_corruption", func(t *testing.T) {
		clone := next.Clone()
		clone.Orderbooks[testMarket].AskLimits[10000].TotalVolume = 6
		if err := clone.ValidateInvariants(); !errors.Is(err, ErrConservation) {
			t.Fatalf("error = %v, want %v", err, ErrConservation)
		}
	})

	t.Run("duplicate_limit_index_reference", func(t *testing.T) {
		clone := next.Clone()
		book := clone.Orderbooks[testMarket]
		book.Asks = append(book.Asks, book.Asks[0])
		if err := clone.ValidateInvariants(); !errors.Is(err, ErrDuplicateBookIndex) {
			t.Fatalf("error = %v, want %v", err, ErrDuplicateBookIndex)
		}
	})

	t.Run("duplicate_order_in_limit", func(t *testing.T) {
		clone := next.Clone()
		limit := clone.Orders[makerID].Limit
		limit.Orders = append(limit.Orders, limit.Orders[0])
		if err := clone.ValidateInvariants(); !errors.Is(err, ErrDuplicateBookIndex) {
			t.Fatalf("error = %v, want %v", err, ErrDuplicateBookIndex)
		}
	})

	t.Run("dangling_order_limit_pointer", func(t *testing.T) {
		clone := next.Clone()
		clone.Orders[makerID].Limit = nil
		if err := clone.ValidateInvariants(); !errors.Is(err, ErrInvalidBookIndex) {
			t.Fatalf("error = %v, want %v", err, ErrInvalidBookIndex)
		}
	})

	t.Run("trade_sum_vs_filled_size", func(t *testing.T) {
		clone := next.Clone()
		// Keep OriginalSize == FilledSize + RemainingSize but make the trade
		// ledger sum disagree with FilledSize.
		clone.Orders[makerID].FilledSize = 4
		clone.Orders[makerID].RemainingSize = 6
		if err := clone.ValidateInvariants(); !errors.Is(err, ErrConservation) {
			t.Fatalf("error = %v, want %v", err, ErrConservation)
		}
	})
}

func TestApplyLimitTotalVolumeOverflowAndUnderflow(t *testing.T) {
	t.Run("overflow", func(t *testing.T) {
		env := newTestEnv(t)
		maxQty := QtyUnits(math.MaxInt64)
		env.applyOK(CommandTypePlaceLimit,
			evAccepted(1, SideAsk, OrderTypeLimit, 10000, maxQty),
			evOpened(1, SideAsk, 10000, maxQty, 2, 1),
		)
		err := env.applyFail(CommandTypePlaceLimit,
			evAccepted(2, SideAsk, OrderTypeLimit, 10000, 1),
			evOpened(2, SideAsk, 10000, 1, 2, 2),
		)
		if !errors.Is(err, ErrVolumeOverflow) {
			t.Fatalf("error = %v, want %v", err, ErrVolumeOverflow)
		}
	})

	t.Run("underflow", func(t *testing.T) {
		env := newTestEnv(t)
		makerID, takerID := env.setupMakerAndTaker(10000, 10, 5)
		corrupted := env.store.Clone()
		corrupted.Orders[makerID].Limit.TotalVolume = 0
		before := corrupted.Clone()
		batch := prepareBatchFor(corrupted, CommandTypePlaceMarket,
			evTrade(1, takerID, makerID, 10000, 1, SideBid, SideAsk, 1, 2),
			evPartial(makerID, 1, 1, 1, 9, 3),
			evPartial(takerID, 1, 1, 1, 4, 2),
		)
		next, err := corrupted.ApplyBatch(batch)
		if !errors.Is(err, ErrVolumeUnderflow) {
			t.Fatalf("error = %v, want %v", err, ErrVolumeUnderflow)
		}
		if next != nil {
			t.Fatal("failed ApplyBatch returned non-nil state")
		}
		if !reflect.DeepEqual(corrupted, before) {
			t.Fatal("failed ApplyBatch mutated receiver")
		}
	})

	t.Run("checked_helpers", func(t *testing.T) {
		if _, err := checkedAddQty(QtyUnits(math.MaxInt64), 1); !errors.Is(err, ErrVolumeOverflow) {
			t.Fatalf("checkedAddQty overflow error = %v", err)
		}
		if _, err := checkedSubQty(0, 1); !errors.Is(err, ErrVolumeUnderflow) {
			t.Fatalf("checkedSubQty underflow error = %v", err)
		}
	})
}

func TestApplyBatchMidwayFailureLeavesOriginalUnchanged(t *testing.T) {
	env := newTestEnv(t)
	before := env.store.Clone()
	next, err := env.store.ApplyBatch(env.prepareBatch(CommandTypePlaceLimit,
		evAccepted(1, SideBid, OrderTypeLimit, 10000, 10),
		evRejected(1, SideBid, OrderTypeLimit, 10000, 10), // duplicate order id after first event
	))
	if !errors.Is(err, ErrDuplicateOrderID) {
		t.Fatalf("error = %v, want %v", err, ErrDuplicateOrderID)
	}
	if next != nil {
		t.Fatal("failed batch returned non-nil state")
	}
	if !reflect.DeepEqual(env.store, before) {
		t.Fatal("receiver mutated despite mid-batch failure")
	}
	if len(env.store.Orders) != 0 || env.store.LastAppliedEventSeq != 0 {
		t.Fatalf("unexpected receiver state: orders=%d seq=%d", len(env.store.Orders), env.store.LastAppliedEventSeq)
	}
}

func TestApplyBatchAtomicPublication(t *testing.T) {
	env := newTestEnv(t)
	env.openMaker(1, SideAsk, 10000, 10, 1)
	original := env.store
	originalBefore := original.Clone()

	next, err := original.ApplyBatch(env.prepareBatch(CommandTypePlaceLimit,
		evAccepted(2, SideBid, OrderTypeLimit, 9900, 5),
	))
	if err != nil {
		t.Fatalf("ApplyBatch failed: %v", err)
	}
	if !reflect.DeepEqual(original, originalBefore) {
		t.Fatal("receiver mutated on successful ApplyBatch")
	}
	if next == original {
		t.Fatal("ApplyBatch must return a new StateStore")
	}
	if _, ok := original.Orders[2]; ok {
		t.Fatal("new order leaked into original state")
	}
	if _, ok := next.Orders[2]; !ok {
		t.Fatal("new order missing from published state")
	}
	if next.LastAppliedEventSeq != originalBefore.LastAppliedEventSeq+1 {
		t.Fatalf("published seq = %d, want %d", next.LastAppliedEventSeq, originalBefore.LastAppliedEventSeq+1)
	}

	next.Orders[1].Version = 999
	if original.Orders[1].Version != 2 {
		t.Fatalf("published state aliases original order: version=%d", original.Orders[1].Version)
	}
}

func TestApplyTradeSumMatchesFinalFilledSize(t *testing.T) {
	env := newTestEnv(t)
	env.openMaker(1, SideAsk, 10000, 10, 1)
	env.acceptMarketTaker(2, SideBid, 3)
	next := env.applyOK(CommandTypePlaceMarket,
		evTrade(1, 2, 1, 10000, 3, SideBid, SideAsk, 1, 2),
		evPartial(1, 1, 3, 3, 7, 3),
		evFilled(2, 1, 3, 3, 2),
	)
	env.store = next
	env.acceptMarketTaker(3, SideBid, 2)
	next = env.applyOK(CommandTypePlaceMarket,
		evTrade(2, 3, 1, 10000, 2, SideBid, SideAsk, 1, 3),
		evPartial(1, 2, 2, 5, 5, 4),
		evFilled(3, 2, 2, 2, 2),
	)
	maker := next.Orders[1]
	var sum QtyUnits
	for _, tr := range next.Trades {
		if tr.TakerOrderID == maker.OrderID || tr.MakerOrderID == maker.OrderID {
			sum += tr.Size
		}
	}
	if maker.FilledSize != 5 || sum != 5 || maker.FilledSize != sum {
		t.Fatalf("maker filled=%d trade sum=%d", maker.FilledSize, sum)
	}
	if err := next.ValidateInvariants(); err != nil {
		t.Fatalf("invariants: %v", err)
	}
}

func TestApplyIdempotencyResultPersistedWithBatch(t *testing.T) {
	env := newTestEnv(t)
	batch := env.prepareBatch(CommandTypePlaceMarket,
		evRejected(1, SideBid, OrderTypeMarket, 0, 10),
	)
	batch.IdempotencyKey = "key-1"
	batch.IdempotencyResult = &IdempotencyResult{
		ClientID:        "client-1",
		Key:             "key-1",
		Scope:           ScopePlaceMarket,
		ExecutionStatus: IdempotencyRejected,
		OrderID:         1,
		OriginalResponseSummary: ResponseSummary{
			HTTPStatus: 400,
			Outcome:    "ORDER_REJECTED",
			Message:    ReasonInsufficientLiquidity,
		},
		WALSequence:        batch.WALSequence,
		CommandSequence:    batch.CommandSequence,
		EventSequenceStart: batch.Events[0].GetEventSeq(),
		EventSequenceEnd:   batch.Events[len(batch.Events)-1].GetEventSeq(),
		CreatedAt:          batch.CreatedAt,
		RetentionPolicy:    "permanent",
		SchemaVersion:      SchemaVersionV1,
	}
	next, err := env.store.ApplyBatch(batch)
	if err != nil {
		t.Fatalf("ApplyBatch failed: %v", err)
	}
	key := IdempotencyIndexKey{ClientID: "client-1", Scope: ScopePlaceMarket, Key: "key-1"}
	got, ok := next.IdempotencyIndex[key]
	if !ok {
		t.Fatal("idempotency index entry missing")
	}
	if got.WALSequence != batch.WALSequence || got.CommandSequence != batch.CommandSequence ||
		got.OrderID != 1 || got.ExecutionStatus != IdempotencyRejected {
		t.Fatalf("unexpected idempotency result: %+v", got)
	}

	// Reusing the same key in a later batch is rejected and leaves the
	// receiver unchanged.
	env.store = next
	before := env.store.Clone()
	dupBatch := env.prepareBatch(CommandTypePlaceMarket,
		evRejected(2, SideBid, OrderTypeMarket, 0, 5),
	)
	dupBatch.IdempotencyKey = "key-1"
	dupBatch.IdempotencyResult = &IdempotencyResult{
		ClientID:           "client-1",
		Key:                "key-1",
		Scope:              ScopePlaceMarket,
		ExecutionStatus:    IdempotencyRejected,
		OrderID:            2,
		WALSequence:        dupBatch.WALSequence,
		CommandSequence:    dupBatch.CommandSequence,
		EventSequenceStart: dupBatch.Events[0].GetEventSeq(),
		EventSequenceEnd:   dupBatch.Events[len(dupBatch.Events)-1].GetEventSeq(),
		CreatedAt:          dupBatch.CreatedAt,
		RetentionPolicy:    "permanent",
		SchemaVersion:      SchemaVersionV1,
	}
	dupNext, err := env.store.ApplyBatch(dupBatch)
	if !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("duplicate idempotency key error = %v, want %v", err, ErrIdempotencyConflict)
	}
	if dupNext != nil || !reflect.DeepEqual(env.store, before) {
		t.Fatal("idempotency conflict mutated receiver")
	}
}
