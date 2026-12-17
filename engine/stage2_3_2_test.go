package engine_test

import (
	"context"
	"errors"
	"math"
	"reflect"
	"sync"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
	"github.com/cloakscn/crypto-exchange/engine"
)

func stageSpec() domain.MarketSpec {
	return engine.DefaultMarketSpec()
}

func stagePrice(t *testing.T, text string) domain.PriceTicks {
	t.Helper()
	p, err := domain.ParsePriceTicks(text, stageSpec())
	if err != nil {
		t.Fatalf("parse price %q: %v", text, err)
	}
	return p
}

func stageQty(t *testing.T, text string) domain.QtyUnits {
	t.Helper()
	q, err := domain.ParseQtyUnits(text, stageSpec())
	if err != nil {
		t.Fatalf("parse qty %q: %v", text, err)
	}
	return q
}

func stageSubmit(t *testing.T, eng *engine.Engine, cmd engine.Command) (engine.Reply, error) {
	t.Helper()
	return eng.Submit(context.Background(), cmd)
}

func stageLimitCmd(bid bool, price, size string) engine.Command {
	return engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:          engine.LimitOrder,
			Bid:           bid,
			Market:        engine.MarketETH,
			UseFixedPoint: true,
			PriceTicks:    mustStagePrice(price),
			QtyUnits:      mustStageQty(size),
		},
	}
}

func mustStagePrice(text string) domain.PriceTicks {
	spec := stageSpec()
	p, err := domain.ParsePriceTicks(text, spec)
	if err != nil {
		panic(err)
	}
	return p
}

func mustStageQty(text string) domain.QtyUnits {
	spec := stageSpec()
	q, err := domain.ParseQtyUnits(text, spec)
	if err != nil {
		panic(err)
	}
	return q
}

func stagePlaceLimit(t *testing.T, eng *engine.Engine, bid bool, price, size string) engine.Reply {
	t.Helper()
	reply, err := stageSubmit(t, eng, stageLimitCmd(bid, price, size))
	if err != nil {
		t.Fatalf("place limit failed: %v", err)
	}
	return reply
}

func stagePlaceMarket(t *testing.T, eng *engine.Engine, bid bool, size string) engine.Reply {
	t.Helper()
	reply, err := stageSubmit(t, eng, engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:          engine.MarketOrder,
			Bid:           bid,
			Market:        engine.MarketETH,
			UseFixedPoint: true,
			QtyUnits:      mustStageQty(size),
		},
	})
	if err != nil {
		t.Fatalf("place market failed: %v", err)
	}
	return reply
}

func stageState(t *testing.T, eng *engine.Engine) *domain.StateStore {
	t.Helper()
	state := eng.StateSnapshot()
	if state == nil {
		t.Fatal("nil state snapshot")
	}
	if err := state.ValidateInvariants(); err != nil {
		t.Fatalf("state invariants: %v", err)
	}
	return state
}

func stageBook(t *testing.T, eng *engine.Engine) engine.BookSnapshot {
	t.Helper()
	reply, err := stageSubmit(t, eng, engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
	})
	if err != nil {
		t.Fatalf("get book failed: %v", err)
	}
	if reply.Book == nil {
		t.Fatal("nil book snapshot")
	}
	return *reply.Book
}

func TestStage232LimitOrderAndStateProjection(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()

	reply := stagePlaceLimit(t, eng, true, "10000", "10")
	if reply.OrderID != 1 || reply.CommandSequence != 1 || reply.WALSequence != 1 ||
		reply.EventSequenceStart != 1 || reply.EventSequenceEnd != 2 || reply.IdempotentReplay {
		t.Fatalf("unexpected limit reply: %+v", reply)
	}
	state := stageState(t, eng)
	order := state.Orders[1]
	if order == nil {
		t.Fatal("order 1 missing")
	}
	if order.Status != domain.StatusOpen || order.Version != 2 ||
		order.OriginalSize != mustStageQty("10") || order.RemainingSize != mustStageQty("10") ||
		order.FilledSize != 0 || order.CanceledSize != 0 ||
		order.Price != mustStagePrice("10000") || order.Side != domain.SideBid ||
		order.OrderType != domain.OrderTypeLimit || order.PlacementSeq != 1 || order.Limit == nil {
		t.Fatalf("unexpected order: %+v", order)
	}
	if order.Limit.TotalVolume != mustStageQty("10") || len(order.Limit.Orders) != 1 {
		t.Fatalf("unexpected limit: %+v", order.Limit)
	}
	if state.LastAppliedEventSeq != 2 || state.LastAppliedCommandSequence != 1 ||
		state.LastAppliedWALSequence != 1 || state.NextOrderID != 2 || state.LastPlacementSeq != 1 {
		t.Fatalf("unexpected cursors: %+v", state)
	}
	book := state.Orderbooks[string(engine.MarketETH)]
	if book == nil || len(book.Bids) != 1 || len(book.Asks) != 0 || book.Bids[0].TotalVolume != mustStageQty("10") {
		t.Fatalf("unexpected domain book: %+v", book)
	}
	snap := stageBook(t, eng)
	if len(snap.Bids) != 1 || snap.Bids[0].ID != 1 || snap.Bids[0].Price != 10000 ||
		snap.Bids[0].Size != 10 || !snap.Bids[0].Bid || snap.TotalBidVolume != 10 || snap.TotalAskVolume != 0 {
		t.Fatalf("unexpected book snapshot: %+v", snap)
	}
}

func TestStage232MarketOrderSuccess(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	stagePlaceLimit(t, eng, false, "10000", "10")

	reply, err := stageSubmit(t, eng, engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:          engine.MarketOrder,
			Bid:           true,
			Market:        engine.MarketETH,
			UseFixedPoint: true,
			QtyUnits:      mustStageQty("4"),
		},
	})
	if err != nil {
		t.Fatalf("market failed: %v", err)
	}
	if len(reply.Matches) != 1 || reply.Matches[0].ID != 1 ||
		reply.Matches[0].Price != 10000 || reply.Matches[0].Size != 4 {
		t.Fatalf("unexpected matches: %+v", reply.Matches)
	}
	if reply.OrderID != 2 || reply.CommandSequence != 2 || reply.WALSequence != 2 ||
		reply.EventSequenceStart != 3 || reply.EventSequenceEnd != 6 {
		t.Fatalf("unexpected market reply metadata: %+v", reply)
	}
	state := stageState(t, eng)
	maker := state.Orders[1]
	if maker.Status != domain.StatusPartiallyFilled || maker.Version != 3 ||
		maker.FilledSize != mustStageQty("4") || maker.RemainingSize != mustStageQty("6") ||
		maker.Limit == nil || maker.Limit.TotalVolume != mustStageQty("6") {
		t.Fatalf("unexpected maker: %+v", maker)
	}
	taker := state.Orders[2]
	if taker.Status != domain.StatusFilled || taker.Version != 2 ||
		taker.FilledSize != mustStageQty("4") || taker.RemainingSize != 0 || taker.Limit != nil {
		t.Fatalf("unexpected taker: %+v", taker)
	}
	trade := state.Trades[1]
	if trade == nil || trade.TradeID != 1 || trade.TakerOrderID != 2 || trade.MakerOrderID != 1 ||
		trade.Price != mustStagePrice("10000") || trade.Size != mustStageQty("4") ||
		trade.EventSequence != 4 || trade.TakerSide != domain.SideBid || trade.MakerSide != domain.SideAsk ||
		trade.TakerVersionBefore != 1 || trade.MakerVersionBefore != 2 || trade.CommandSequence != 2 {
		t.Fatalf("unexpected trade: %+v", trade)
	}
	if state.LastAppliedEventSeq != 6 || state.LastAppliedCommandSequence != 2 ||
		state.LastAppliedWALSequence != 2 || state.NextOrderID != 3 || state.NextTradeID != 2 {
		t.Fatalf("unexpected state cursors: %+v", state)
	}
}

func TestStage232MarketOrderCrossMultipleMakers(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	stagePlaceLimit(t, eng, false, "10000", "1")
	stagePlaceLimit(t, eng, false, "11000", "2")

	reply := stagePlaceMarket(t, eng, true, "2.5")
	if len(reply.Matches) != 2 {
		t.Fatalf("matches len = %d, want 2: %+v", len(reply.Matches), reply.Matches)
	}
	if reply.Matches[0].ID != 1 || reply.Matches[0].Price != 10000 || reply.Matches[0].Size != 1 ||
		reply.Matches[1].ID != 2 || reply.Matches[1].Price != 11000 || reply.Matches[1].Size != 1.5 {
		t.Fatalf("unexpected matches: %+v", reply.Matches)
	}
	if reply.OrderID != 3 || reply.CommandSequence != 3 || reply.WALSequence != 3 ||
		reply.EventSequenceStart != 5 || reply.EventSequenceEnd != 11 {
		t.Fatalf("unexpected reply metadata: %+v", reply)
	}
	state := stageState(t, eng)
	if o := state.Orders[1]; o.Status != domain.StatusFilled || o.Version != 3 || o.FilledSize != mustStageQty("1") || o.Limit != nil {
		t.Fatalf("maker A state: %+v", o)
	}
	if o := state.Orders[2]; o.Status != domain.StatusPartiallyFilled || o.Version != 3 ||
		o.FilledSize != mustStageQty("1.5") || o.RemainingSize != mustStageQty("0.5") || o.Limit == nil {
		t.Fatalf("maker B state: %+v", o)
	}
	if o := state.Orders[3]; o.Status != domain.StatusFilled || o.Version != 3 ||
		o.FilledSize != mustStageQty("2.5") || o.RemainingSize != 0 || o.Limit != nil {
		t.Fatalf("taker state: %+v", o)
	}
	if len(state.Trades) != 2 {
		t.Fatalf("trades len = %d, want 2", len(state.Trades))
	}
	if state.Trades[1].Size != mustStageQty("1") || state.Trades[2].Size != mustStageQty("1.5") {
		t.Fatalf("unexpected trade sizes: %+v %+v", state.Trades[1], state.Trades[2])
	}
	book := state.Orderbooks[string(engine.MarketETH)]
	if len(book.Asks) != 1 || book.AskLimits[11000*100] == nil ||
		book.AskLimits[11000*100].TotalVolume != mustStageQty("0.5") || book.AskLimits[10000*100] != nil {
		t.Fatalf("unexpected domain book: %+v", book)
	}
	for _, m := range reply.Matches {
		if m.Size <= 0 {
			t.Fatalf("zero/negative match size: %+v", m)
		}
	}
}

func TestStage232MarketOrderInsufficientLiquidityOrderRejected(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	stagePlaceLimit(t, eng, false, "10000", "1")
	stagePlaceLimit(t, eng, false, "11000", "2")
	beforeBook := stageBook(t, eng)

	reply, err := stageSubmit(t, eng, engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type:          engine.MarketOrder,
			Bid:           true,
			Market:        engine.MarketETH,
			UseFixedPoint: true,
			QtyUnits:      mustStageQty("3.5"),
		},
	})
	if !errors.Is(err, engine.ErrInsufficientLiquidity) {
		t.Fatalf("error = %v, want %v", err, engine.ErrInsufficientLiquidity)
	}
	if len(reply.Matches) != 0 || reply.OrderID != 3 || reply.CommandSequence != 3 ||
		reply.EventSequenceStart != 5 || reply.EventSequenceEnd != 5 {
		t.Fatalf("unexpected rejected reply: %+v", reply)
	}
	state := stageState(t, eng)
	order := state.Orders[3]
	if order == nil || order.Status != domain.StatusRejected || order.Version != 1 ||
		order.OriginalSize != mustStageQty("3.5") || order.FilledSize != 0 ||
		order.RemainingSize != 0 || order.CanceledSize != 0 || order.Limit != nil {
		t.Fatalf("unexpected rejected order: %+v", order)
	}
	if len(state.Orders) != 3 || len(state.Trades) != 0 {
		t.Fatalf("unexpected state after rejection: orders=%d trades=%d", len(state.Orders), len(state.Trades))
	}
	afterBook := stageBook(t, eng)
	if !reflect.DeepEqual(beforeBook, afterBook) {
		t.Fatalf("book changed on insufficient liquidity:\nbefore=%+v\nafter=%+v", beforeBook, afterBook)
	}
	if state.LastAppliedEventSeq != 5 || state.LastAppliedCommandSequence != 3 ||
		state.LastAppliedWALSequence != 3 || state.NextOrderID != 4 {
		t.Fatalf("unexpected cursors after OrderRejected: %+v", state)
	}
}

func TestStage232CancelPartialAndDuplicate(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	stagePlaceLimit(t, eng, true, "9000", "20")
	stagePlaceMarket(t, eng, false, "10")

	reply, err := stageSubmit(t, eng, engine.Command{
		Type: engine.CmdCancelOrder,
		Cancel: &engine.CancelOrderArgs{
			Market:  engine.MarketETH,
			OrderID: 1,
		},
	})
	if err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	if reply.OrderID != 1 || reply.CommandSequence != 3 || reply.WALSequence != 3 ||
		reply.EventSequenceStart != 7 || reply.EventSequenceEnd != 7 {
		t.Fatalf("unexpected cancel reply: %+v", reply)
	}
	state := stageState(t, eng)
	order := state.Orders[1]
	if order.Status != domain.StatusCanceled || order.Version != 4 ||
		order.FilledSize != mustStageQty("10") || order.RemainingSize != 0 ||
		order.CanceledSize != mustStageQty("10") || order.Limit != nil ||
		order.OriginalSize != mustStageQty("20") {
		t.Fatalf("unexpected canceled order: %+v", order)
	}
	book := state.Orderbooks[string(engine.MarketETH)]
	if len(book.Bids) != 0 || len(book.BidLimits) != 0 {
		t.Fatalf("empty bid level was not removed: %+v", book)
	}
	beforeDup := stageState(t, eng)
	_, err = stageSubmit(t, eng, engine.Command{
		Type: engine.CmdCancelOrder,
		Cancel: &engine.CancelOrderArgs{
			Market:  engine.MarketETH,
			OrderID: 1,
		},
	})
	if !errors.Is(err, engine.ErrOrderNotFound) {
		t.Fatalf("duplicate cancel error = %v, want %v", err, engine.ErrOrderNotFound)
	}
	afterDup := stageState(t, eng)
	if !reflect.DeepEqual(beforeDup, afterDup) {
		t.Fatal("duplicate cancel mutated domain state")
	}
}

func TestStage232ZeroVolumePrevention(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	stagePlaceLimit(t, eng, false, "10000", "1")
	stagePlaceLimit(t, eng, false, "11000", "2")

	reply := stagePlaceMarket(t, eng, true, "1")
	if len(reply.Matches) != 1 || reply.Matches[0].Size != 1 || reply.Matches[0].Price != 10000 {
		t.Fatalf("unexpected matches: %+v", reply.Matches)
	}
	state := stageState(t, eng)
	if len(state.Trades) != 1 {
		t.Fatalf("trades len = %d, want 1", len(state.Trades))
	}
	book := state.Orderbooks[string(engine.MarketETH)]
	if len(book.Asks) != 1 || book.AskLimits[11000*100] == nil ||
		book.AskLimits[11000*100].TotalVolume != mustStageQty("2") {
		t.Fatalf("second ask level must be untouched: %+v", book)
	}
	snap := stageBook(t, eng)
	if len(snap.Asks) != 1 || snap.Asks[0].Price != 11000 || snap.Asks[0].Size != 2 {
		t.Fatalf("unexpected book snapshot: %+v", snap)
	}
}

func TestStage232MarketSellCrossMultipleMakers(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	stagePlaceLimit(t, eng, true, "10000", "1")
	stagePlaceLimit(t, eng, true, "9000", "2")

	reply := stagePlaceMarket(t, eng, false, "2.5")
	if len(reply.Matches) != 2 {
		t.Fatalf("matches len = %d, want 2: %+v", len(reply.Matches), reply.Matches)
	}
	if reply.Matches[0].ID != 1 || reply.Matches[0].Price != 10000 || reply.Matches[0].Size != 1 ||
		reply.Matches[1].ID != 2 || reply.Matches[1].Price != 9000 || reply.Matches[1].Size != 1.5 {
		t.Fatalf("unexpected sell matches: %+v", reply.Matches)
	}
	state := stageState(t, eng)
	if len(state.Trades) != 2 {
		t.Fatalf("trades len = %d, want 2", len(state.Trades))
	}
	if o := state.Orders[2]; o.Status != domain.StatusPartiallyFilled || o.RemainingSize != mustStageQty("0.5") || o.Limit == nil {
		t.Fatalf("unexpected remaining bid: %+v", o)
	}
	book := state.Orderbooks[string(engine.MarketETH)]
	if len(book.Bids) != 1 || book.Bids[0].Price != mustStagePrice("9000") || book.Bids[0].TotalVolume != mustStageQty("0.5") {
		t.Fatalf("unexpected domain bid book: %+v", book)
	}
}

func TestStage232CloseDrainsEventBatches(t *testing.T) {
	eng := engine.NewEngine()
	const n = 10
	replies := make([]chan engine.Reply, n)
	for i := 0; i < n; i++ {
		replies[i] = make(chan engine.Reply, 1)
		cmd := stageLimitCmd(true, "10000", "1")
		cmd.Reply = replies[i]
		if err := eng.Enqueue(cmd); err != nil {
			t.Fatalf("enqueue %d: %v", i, err)
		}
	}
	eng.Close()
	for i, ch := range replies {
		select {
		case reply := <-ch:
			if reply.Err != nil {
				t.Fatalf("command %d failed: %v", i, reply.Err)
			}
			if reply.Sequence == 0 || reply.CommandSequence == 0 || reply.EventSequenceEnd == 0 {
				t.Fatalf("command %d missing sequences: %+v", i, reply)
			}
		default:
			t.Fatalf("command %d not drained before Close returned", i)
		}
	}
	state := stageState(t, eng)
	if len(state.Orders) != n || state.LastAppliedCommandSequence != n ||
		state.LastAppliedWALSequence != n || state.LastAppliedEventSeq != uint64(2*n) {
		t.Fatalf("unexpected drained state: orders=%d state=%+v", len(state.Orders), state)
	}
	if _, err := eng.Submit(context.Background(), engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
	}); !errors.Is(err, engine.ErrEngineClosed) {
		t.Fatalf("Submit after Close error = %v, want %v", err, engine.ErrEngineClosed)
	}
}

func TestStage232IdempotencyReplaySuccessAndRejected(t *testing.T) {
	t.Run("limit_replay", func(t *testing.T) {
		eng := engine.NewEngine()
		defer eng.Close()
		cmd := engine.Command{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
				UseFixedPoint: true, PriceTicks: mustStagePrice("10000"), QtyUnits: mustStageQty("10"),
			},
			IdempotencyKey: "limit-key",
			ClientID:       "client-a",
			RequestID:      "req-1",
		}
		first, err := stageSubmit(t, eng, cmd)
		if err != nil {
			t.Fatalf("first submit failed: %v", err)
		}
		if first.OrderID != 1 || first.IdempotentReplay {
			t.Fatalf("unexpected first reply: %+v", first)
		}
		before := stageState(t, eng)
		retry := cmd
		retry.RequestID = "req-2" // non-semantic metadata must not affect request hash
		second, err := stageSubmit(t, eng, retry)
		if err != nil {
			t.Fatalf("replay failed: %v", err)
		}
		if !second.IdempotentReplay || second.OrderID != 1 ||
			second.CommandSequence != 1 || second.WALSequence != 1 ||
			second.EventSequenceStart != 1 || second.EventSequenceEnd != 2 {
			t.Fatalf("unexpected replay reply: %+v", second)
		}
		after := stageState(t, eng)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("idempotent replay mutated domain state")
		}
		res, ok := after.LookupIdempotency("client-a", domain.ScopePlaceLimit, "limit-key")
		if !ok {
			t.Fatal("idempotency result missing")
		}
		if res.RequestHash == ([32]byte{}) || res.OrderID != 1 ||
			res.ExecutionStatus != domain.IdempotencySucceeded ||
			res.OriginalResponseSummary.Outcome != "LIMIT_PLACED" ||
			res.EventSequenceStart != 1 || res.EventSequenceEnd != 2 {
			t.Fatalf("unexpected idempotency result: %+v", res)
		}
	})

	t.Run("market_replay", func(t *testing.T) {
		eng := engine.NewEngine()
		defer eng.Close()
		stagePlaceLimit(t, eng, false, "10000", "10")
		cmd := engine.Command{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.MarketOrder, Bid: true, Market: engine.MarketETH,
				UseFixedPoint: true, QtyUnits: mustStageQty("4"),
			},
			IdempotencyKey: "market-key",
			ClientID:       "client-m",
		}
		first, err := stageSubmit(t, eng, cmd)
		if err != nil {
			t.Fatalf("first market failed: %v", err)
		}
		if first.IdempotentReplay || len(first.Matches) != 1 || first.Matches[0].ID != 1 ||
			first.Matches[0].Price != 10000 || first.Matches[0].Size != 4 {
			t.Fatalf("unexpected first market reply: %+v", first)
		}
		before := stageState(t, eng)
		second, err := stageSubmit(t, eng, cmd)
		if err != nil {
			t.Fatalf("market replay failed: %v", err)
		}
		if !second.IdempotentReplay || !reflect.DeepEqual(first.Matches, second.Matches) ||
			second.OrderID != first.OrderID || second.EventSequenceStart != first.EventSequenceStart ||
			second.EventSequenceEnd != first.EventSequenceEnd {
			t.Fatalf("unexpected market replay: first=%+v second=%+v", first, second)
		}
		after := stageState(t, eng)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("market replay mutated domain state")
		}
		if len(after.Trades) != 1 {
			t.Fatalf("trades len = %d, want 1", len(after.Trades))
		}
	})

	t.Run("rejected_replay", func(t *testing.T) {
		eng := engine.NewEngine()
		defer eng.Close()
		stagePlaceLimit(t, eng, false, "10000", "1")
		cmd := engine.Command{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.MarketOrder, Bid: true, Market: engine.MarketETH,
				UseFixedPoint: true, QtyUnits: mustStageQty("2"),
			},
			IdempotencyKey: "reject-key",
			ClientID:       "client-r",
		}
		first, err := stageSubmit(t, eng, cmd)
		if !errors.Is(err, engine.ErrInsufficientLiquidity) || first.IdempotentReplay {
			t.Fatalf("first rejected submit = reply=%+v err=%v", first, err)
		}
		before := stageState(t, eng)
		if _, ok := before.LookupIdempotency("client-r", domain.ScopePlaceMarket, "reject-key"); !ok {
			t.Fatal("rejected order idempotency result missing")
		}
		second, err := stageSubmit(t, eng, cmd)
		if !errors.Is(err, engine.ErrInsufficientLiquidity) || !second.IdempotentReplay {
			t.Fatalf("rejected replay = reply=%+v err=%v", second, err)
		}
		after := stageState(t, eng)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("rejected replay mutated domain state")
		}
		if len(after.Orders) != 2 {
			t.Fatalf("orders len = %d, want 2 (maker + one rejected order)", len(after.Orders))
		}
	})

	t.Run("cancel_replay", func(t *testing.T) {
		eng := engine.NewEngine()
		defer eng.Close()
		stagePlaceLimit(t, eng, true, "10000", "10")
		cmd := engine.Command{
			Type: engine.CmdCancelOrder,
			Cancel: &engine.CancelOrderArgs{
				Market: engine.MarketETH, OrderID: 1,
			},
			IdempotencyKey: "cancel-key",
			ClientID:       "client-c",
		}
		first, err := stageSubmit(t, eng, cmd)
		if err != nil {
			t.Fatalf("first cancel failed: %v", err)
		}
		before := stageState(t, eng)
		second, err := stageSubmit(t, eng, cmd)
		if err != nil {
			t.Fatalf("cancel replay failed: %v", err)
		}
		if !second.IdempotentReplay || second.OrderID != first.OrderID ||
			second.EventSequenceStart != first.EventSequenceStart {
			t.Fatalf("unexpected cancel replay: first=%+v second=%+v", first, second)
		}
		after := stageState(t, eng)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("cancel replay mutated domain state")
		}
	})
}

func TestStage232IdempotencyConflictDifferentRequest(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	cmd := engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
			UseFixedPoint: true, PriceTicks: mustStagePrice("10000"), QtyUnits: mustStageQty("10"),
		},
		IdempotencyKey: "conflict-key",
		ClientID:       "client-x",
	}
	if _, err := stageSubmit(t, eng, cmd); err != nil {
		t.Fatalf("first submit failed: %v", err)
	}
	before := stageState(t, eng)
	conflict := cmd
	conflict.Place = &engine.PlaceOrderArgs{
		Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
		UseFixedPoint: true, PriceTicks: mustStagePrice("10001"), QtyUnits: mustStageQty("10"),
	}
	if _, err := stageSubmit(t, eng, conflict); !errors.Is(err, engine.ErrIdempotencyConflict) {
		t.Fatalf("conflict error = %v, want %v", err, engine.ErrIdempotencyConflict)
	}
	after := stageState(t, eng)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("idempotency conflict mutated domain state")
	}
	book := stageBook(t, eng)
	if len(book.Bids) != 1 || book.Bids[0].Price != 10000 || book.TotalBidVolume != 10 {
		t.Fatalf("book changed on conflict: %+v", book)
	}
}

func TestStage232FailedCommandsDoNotConsumeIDsSequences(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	before := stageState(t, eng)

	commands := []engine.Command{
		{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.OrderType("STOP"), Bid: true, Market: engine.MarketETH,
				UseFixedPoint: true, PriceTicks: mustStagePrice("10000"), QtyUnits: mustStageQty("1"),
			},
		},
		{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
				UseFixedPoint: true, PriceTicks: 0, QtyUnits: mustStageQty("1"),
			},
		},
		{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
				UseFixedPoint: true, PriceTicks: mustStagePrice("10000"), QtyUnits: 0,
			},
		},
		{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.LimitOrder, Bid: true, Market: engine.Market("UNKNOWN"),
				UseFixedPoint: true, PriceTicks: mustStagePrice("10000"), QtyUnits: mustStageQty("1"),
			},
		},
		{
			Type:   engine.CmdCancelOrder,
			Cancel: &engine.CancelOrderArgs{Market: engine.MarketETH, OrderID: 1},
		},
	}
	for i, cmd := range commands {
		reply, err := stageSubmit(t, eng, cmd)
		if err == nil {
			t.Fatalf("command %d unexpectedly succeeded: %+v", i, reply)
		}
		after := stageState(t, eng)
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("failed command %d mutated domain state (err=%v)", i, err)
		}
	}
	state := stageState(t, eng)
	if state.NextOrderID != 1 || state.NextTradeID != 1 || state.LastPlacementSeq != 0 ||
		state.LastAppliedEventSeq != 0 || state.LastAppliedCommandSequence != 0 ||
		state.LastAppliedWALSequence != 0 || len(state.Orders) != 0 || len(state.Trades) != 0 {
		t.Fatalf("unexpected post-failure state: %+v", state)
	}
	// Business rejections must not stop the Engine; the next valid command uses
	// the original first ID/sequence.
	next := stagePlaceLimit(t, eng, true, "10000", "1")
	if next.OrderID != 1 || next.CommandSequence != 1 || next.EventSequenceStart != 1 || next.EventSequenceEnd != 2 {
		t.Fatalf("business rejection consumed ID/sequence or stopped engine: %+v", next)
	}
	stageState(t, eng)
}

func TestStage232GetBookDoesNotMutateStateOrConsumeEvents(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	// Query on empty state also must not consume domain sequences.
	emptyReply, err := stageSubmit(t, eng, engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
	})
	if err != nil {
		t.Fatalf("empty get book failed: %v", err)
	}
	if emptyReply.CommandSequence != 0 || emptyReply.WALSequence != 0 ||
		emptyReply.EventSequenceStart != 0 || emptyReply.EventSequenceEnd != 0 || emptyReply.Book == nil {
		t.Fatalf("unexpected empty get book reply: %+v", emptyReply)
	}
	if state := stageState(t, eng); state.LastAppliedEventSeq != 0 ||
		state.LastAppliedCommandSequence != 0 || state.LastAppliedWALSequence != 0 ||
		state.NextOrderID != 1 || state.NextTradeID != 1 || state.LastPlacementSeq != 0 {
		t.Fatalf("empty query consumed state cursors: %+v", state)
	}

	stagePlaceLimit(t, eng, false, "10000", "5")
	before := stageState(t, eng)
	reply, err := stageSubmit(t, eng, engine.Command{
		Type:    engine.CmdGetBook,
		GetBook: &engine.GetBookArgs{Market: engine.MarketETH},
	})
	if err != nil {
		t.Fatalf("get book failed: %v", err)
	}
	if reply.CommandSequence != 0 || reply.WALSequence != 0 ||
		reply.EventSequenceStart != 0 || reply.EventSequenceEnd != 0 || reply.Book == nil {
		t.Fatalf("unexpected get book reply metadata: %+v", reply)
	}
	if len(reply.Book.Asks) != 1 || reply.Book.Asks[0].Price != 10000 || reply.Book.Asks[0].Size != 5 {
		t.Fatalf("unexpected book reply: %+v", reply.Book)
	}
	after := stageState(t, eng)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("GET /book mutated domain state")
	}
}

func TestStage232ConcurrentPlaceAndCancelAndIdempotency(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	const n = 20
	for i := 0; i < n; i++ {
		stagePlaceLimit(t, eng, true, "9000", "1")
	}
	var wg sync.WaitGroup
	errs := make(chan error, n)
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		id := int64(i + 1)
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if i%2 == 0 {
				_, err := stageSubmit(t, eng, engine.Command{
					Type:   engine.CmdCancelOrder,
					Cancel: &engine.CancelOrderArgs{Market: engine.MarketETH, OrderID: id},
				})
				if err != nil {
					errs <- err
				}
				return
			}
			_, err := stageSubmit(t, eng, engine.Command{
				Type: engine.CmdPlaceOrder,
				Place: &engine.PlaceOrderArgs{
					Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
					UseFixedPoint: true, PriceTicks: mustStagePrice("9100"), QtyUnits: mustStageQty("2"),
				},
			})
			if err != nil {
				errs <- err
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent command failed: %v", err)
	}
	state := stageState(t, eng)
	if len(state.Orders) != n+n/2 || len(state.Trades) != 0 {
		t.Fatalf("unexpected concurrent state: orders=%d trades=%d", len(state.Orders), len(state.Trades))
	}
	for i := 1; i <= n; i++ {
		status := state.Orders[uint64(i)].Status
		if i%2 == 1 && status != domain.StatusCanceled {
			t.Fatalf("order %d status = %s, want CANCELED", i, status)
		}
		if i%2 == 0 && status != domain.StatusOpen {
			t.Fatalf("order %d status = %s, want OPEN", i, status)
		}
	}

	// Concurrent same-key retries execute exactly once and replay thereafter.
	keyCmd := func() engine.Command {
		return engine.Command{
			Type: engine.CmdPlaceOrder,
			Place: &engine.PlaceOrderArgs{
				Type: engine.LimitOrder, Bid: false, Market: engine.MarketETH,
				UseFixedPoint: true, PriceTicks: mustStagePrice("12000"), QtyUnits: mustStageQty("3"),
			},
			IdempotencyKey: "concurrent-key",
			ClientID:       "client-z",
		}
	}
	const retries = 10
	replies := make([]engine.Reply, retries)
	errs2 := make(chan error, retries)
	start2 := make(chan struct{})
	for i := 0; i < retries; i++ {
		idx := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start2
			reply, err := stageSubmit(t, eng, keyCmd())
			if err != nil {
				errs2 <- err
				return
			}
			replies[idx] = reply
		}()
	}
	close(start2)
	wg.Wait()
	close(errs2)
	for err := range errs2 {
		t.Fatalf("concurrent idempotent submit failed: %v", err)
	}
	originalCount := 0
	var orderID uint64
	for _, reply := range replies {
		if reply.IdempotentReplay {
			continue
		}
		originalCount++
		orderID = reply.OrderID
	}
	if originalCount != 1 {
		t.Fatalf("original executions = %d, want 1", originalCount)
	}
	for _, reply := range replies {
		if reply.OrderID != orderID {
			t.Fatalf("unexpected replay order id: %+v", reply)
		}
	}
	stateAfter := stageState(t, eng)
	if stateAfter.Orders[orderID] == nil || stateAfter.Orders[orderID].Status != domain.StatusOpen {
		t.Fatalf("idempotent order missing/incorrect: %+v", stateAfter.Orders[orderID])
	}
	if _, ok := stateAfter.LookupIdempotency("client-z", domain.ScopePlaceLimit, "concurrent-key"); !ok {
		t.Fatal("concurrent idempotency record missing")
	}
	// Only one ask limit event batch (2 events) should have been appended for the keyed command.
	var askCount int
	for _, o := range stateAfter.Orders {
		if o.Status == domain.StatusOpen && o.Side == domain.SideAsk && o.Price == mustStagePrice("12000") {
			askCount++
		}
	}
	if askCount != 1 {
		t.Fatalf("keyed ask orders = %d, want 1", askCount)
	}
}

func TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish(t *testing.T) {
	eng := engine.NewEngine()
	defer eng.Close()
	// Occupy the full QtyUnits capacity at one level.
	maxQty := domain.QtyUnits(math.MaxInt64)
	first, err := stageSubmit(t, eng, engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
			UseFixedPoint: true, PriceTicks: mustStagePrice("10000"), QtyUnits: maxQty,
		},
	})
	if err != nil {
		t.Fatalf("first huge limit failed: %v", err)
	}
	if first.OrderID != 1 {
		t.Fatalf("first order id = %d, want 1", first.OrderID)
	}
	before := stageState(t, eng)
	if len(before.Orders) != 1 || before.NextOrderID != 2 || before.LastAppliedEventSeq != 2 {
		t.Fatalf("unexpected initial huge-order state: %+v", before)
	}

	// This batch is planned then rejected inside ApplyBatch (Limit.TotalVolume overflow).
	_, err = stageSubmit(t, eng, engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
			UseFixedPoint: true, PriceTicks: mustStagePrice("10000"), QtyUnits: mustStageQty("1"),
		},
		IdempotencyKey: "overflow-key",
		ClientID:       "client-overflow",
	})
	if !errors.Is(err, engine.ErrInternalState) {
		t.Fatalf("overflow error = %v, want %v", err, engine.ErrInternalState)
	}
	if errors.Is(err, engine.ErrInvalidCommand) || errors.Is(err, engine.ErrInsufficientLiquidity) {
		t.Fatalf("internal error was wrapped as business rejection: %v", err)
	}
	after := stageState(t, eng)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("failed ApplyBatch published partial state")
	}
	if _, ok := after.LookupIdempotency("client-overflow", domain.ScopePlaceLimit, "overflow-key"); ok {
		t.Fatal("failed batch wrote idempotency record")
	}

	// Stage 2.3.4: a WAL-success/ApplyBatch failure is a fail-stop condition.
	if eng.Failure() == nil {
		t.Fatal("engine did not enter fail-stop after ApplyBatch failure")
	}
	_, err = stageSubmit(t, eng, engine.Command{
		Type: engine.CmdPlaceOrder,
		Place: &engine.PlaceOrderArgs{
			Type: engine.LimitOrder, Bid: true, Market: engine.MarketETH,
			UseFixedPoint: true, PriceTicks: mustStagePrice("9900"), QtyUnits: mustStageQty("1"),
		},
	})
	if !errors.Is(err, engine.ErrEngineFailed) || !errors.Is(err, engine.ErrInternalState) {
		t.Fatalf("write after fail-stop error = %v, want fail-stop internal error", err)
	}
	afterFailStop := stageState(t, eng)
	if !reflect.DeepEqual(before, afterFailStop) {
		t.Fatal("fail-stop mutated published state")
	}
}
