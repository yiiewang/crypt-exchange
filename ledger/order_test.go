package ledger

import (
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func TestValidateOrderRecordQuantities(t *testing.T) {
	state := NewStateStore()
	state.Accounts[1] = validTestAccount(1, wal.AccountActive, 1)
	state.Assets["BTC"] = validTestAsset("BTC")
	state.Assets["USDT"] = validTestAsset("USDT")
	if err := state.AddMarket(MarketBinding{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}); err != nil {
		t.Fatal(err)
	}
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
