package ledger

import "testing"

func TestMarketBindingConfigHashAndAddMarket(t *testing.T) {
	state := NewStateStore()
	state.Assets["BTC"] = validTestAsset("BTC")
	state.Assets["USDT"] = validTestAsset("USDT")
	binding := MarketBinding{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 100, QtyScale: 100, TickSize: 1, LotSize: 1,
	}
	h1 := binding.ConfigHash()
	h2 := binding.ConfigHash()
	if h1 != h2 {
		t.Fatal("ConfigHash is not deterministic")
	}
	binding.TickSize = 2
	if binding.ConfigHash() == h1 {
		t.Fatal("ConfigHash did not change")
	}
	binding.TickSize = 1
	if err := state.AddMarket(binding); err != nil {
		t.Fatalf("AddMarket: %v", err)
	}
	if state.Markets["BTCUSDT"] != binding || state.Orderbooks["BTCUSDT"] == nil {
		t.Fatal("market/book not stored")
	}
	if err := state.AddMarket(binding); err == nil {
		t.Fatal("expected duplicate market error")
	}
	bad := binding
	bad.Market = "BAD"
	bad.QuoteAssetID = "BTC"
	if err := state.AddMarket(bad); err == nil {
		t.Fatal("expected identical base/quote error")
	}
	bad = binding
	bad.Market = "BAD2"
	bad.PriceScale = 0
	if err := state.AddMarket(bad); err == nil {
		t.Fatal("expected invalid precision error")
	}
}
