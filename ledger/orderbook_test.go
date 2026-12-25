package ledger

import (
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func TestRebuildAndValidateOrderbooks(t *testing.T) {
	markets := map[string]MarketBinding{
		"BTCUSDT": {Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT", PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1},
	}
	orders := map[uint64]Order{
		1: {OrderID: 1, Market: "BTCUSDT", Side: wal.SideBid, OrderType: wal.OrderLimit, Price: 100, Status: OrderOpen, OriginalSize: 5, RemainingSize: 5, PlacementSeq: 2},
		2: {OrderID: 2, Market: "BTCUSDT", Side: wal.SideBid, OrderType: wal.OrderLimit, Price: 101, Status: OrderOpen, OriginalSize: 3, RemainingSize: 3, PlacementSeq: 1},
		3: {OrderID: 3, Market: "BTCUSDT", Side: wal.SideBid, OrderType: wal.OrderLimit, Price: 100, Status: OrderPartiallyFilled, OriginalSize: 4, RemainingSize: 2, PlacementSeq: 3},
		4: {OrderID: 4, Market: "BTCUSDT", Side: wal.SideAsk, OrderType: wal.OrderLimit, Price: 102, Status: OrderOpen, OriginalSize: 7, RemainingSize: 7, PlacementSeq: 4},
		5: {OrderID: 5, Market: "BTCUSDT", Side: wal.SideAsk, OrderType: wal.OrderLimit, Price: 102, Status: OrderFilled, OriginalSize: 1, RemainingSize: 0, PlacementSeq: 5},
	}
	books := rebuildOrderbooks(orders, markets)
	book := books["BTCUSDT"]
	if len(book.Bids) != 2 || book.Bids[0].Price != 101 || book.Bids[1].Price != 100 ||
		book.Bids[1].TotalVolume != 7 || len(book.Bids[1].OrderIDs) != 2 ||
		book.Bids[1].OrderIDs[0] != 1 || book.Bids[1].OrderIDs[1] != 3 {
		t.Fatalf("bids = %+v", book.Bids)
	}
	if len(book.Asks) != 1 || book.Asks[0].Price != 102 || book.Asks[0].TotalVolume != 7 {
		t.Fatalf("asks = %+v", book.Asks)
	}
	state := NewStateStore()
	state.Markets = markets
	state.Orders = orders
	state.Orderbooks = books
	if err := validateOrderbooks(state); err != nil {
		t.Fatalf("validateOrderbooks: %v", err)
	}
	book.Bids[0].TotalVolume = 1
	if err := validateOrderbooks(state); err == nil {
		t.Fatal("expected orderbook mismatch error")
	}
}
