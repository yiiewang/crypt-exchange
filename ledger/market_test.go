package ledger

import (
	"errors"
	"strings"
	"testing"
)

func testGenesisMarketBinding() MarketBinding {
	return MarketBinding{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}
}

func TestMarketBindingConfigHashAndGenesis(t *testing.T) {
	binding := testGenesisMarketBinding()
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

	state, err := NewGenesisState([]MarketBinding{binding}, 10)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	if state.Markets["BTCUSDT"] != binding || state.Orderbooks["BTCUSDT"] == nil {
		t.Fatal("market/book not stored")
	}
	if state.Control.ConfigHash != MarketsConfigHash(state.Markets) {
		t.Fatal("genesis config hash mismatch")
	}
	if state.Cursors.NextOrderID != 1 || state.Cursors.NextTradeID != 1 ||
		state.Cursors.NextReservationID != 1 || state.Cursors.NextJournalID != 1 ||
		state.Cursors.NextCreditID != 1 {
		t.Fatalf("genesis cursors = %+v", state.Cursors)
	}

	second := MarketBinding{
		Market: "ETHUSDT", BaseAssetID: "ETH", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}
	multi, err := NewGenesisState([]MarketBinding{binding, second}, 5)
	if err != nil {
		t.Fatalf("multi-market genesis: %v", err)
	}
	if len(multi.Markets) != 2 || len(multi.Orderbooks) != 2 ||
		multi.Control.ConfigHash != MarketsConfigHash(multi.Markets) {
		t.Fatalf("multi genesis = markets %d orderbooks %d hash %x",
			len(multi.Markets), len(multi.Orderbooks), multi.Control.ConfigHash)
	}
}

func TestNewGenesisStateRequiresExplicitNonEmptyConfig(t *testing.T) {
	valid := testGenesisMarketBinding()
	if _, err := NewGenesisState(nil, 10); !errors.Is(err, ErrMarket) {
		t.Fatalf("nil markets error = %v, want ErrMarket", err)
	}
	if _, err := NewGenesisState([]MarketBinding{}, 10); !errors.Is(err, ErrMarket) {
		t.Fatalf("empty markets error = %v, want ErrMarket", err)
	}
	if _, err := NewGenesisState([]MarketBinding{valid}, 0); !errors.Is(err, ErrInvalidIdempotency) {
		t.Fatalf("zero max error = %v, want ErrInvalidIdempotency", err)
	}
	if _, err := NewGenesisState([]MarketBinding{valid, valid}, 10); !errors.Is(err, ErrMarket) {
		t.Fatalf("duplicate market error = %v, want ErrMarket", err)
	}
	badCases := []struct {
		name   string
		mutate func(*MarketBinding)
	}{
		{"empty_market", func(b *MarketBinding) { b.Market = "" }},
		{"identical_assets", func(b *MarketBinding) { b.QuoteAssetID = b.BaseAssetID }},
		{"bad_base_asset", func(b *MarketBinding) { b.BaseAssetID = "btc" }},
		{"bad_quote_asset", func(b *MarketBinding) { b.QuoteAssetID = "" }},
		{"zero_price_scale", func(b *MarketBinding) { b.PriceScale = 0 }},
		{"negative_qty_scale", func(b *MarketBinding) { b.QtyScale = -1 }},
		{"zero_tick_size", func(b *MarketBinding) { b.TickSize = 0 }},
		{"zero_lot_size", func(b *MarketBinding) { b.LotSize = 0 }},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			binding := valid
			tc.mutate(&binding)
			if _, err := NewGenesisState([]MarketBinding{binding}, 10); !errors.Is(err, ErrMarket) {
				t.Fatalf("error = %v, want ErrMarket", err)
			}
		})
	}
}

func TestValidAssetIDExported(t *testing.T) {
	valid := []string{
		"A", "0", "_", "-", ".",
		"BTC", "USDT", "A-Z_0.9",
		strings.Repeat("A", 32),
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ012345",
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ01234_",
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ01234-",
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ01234.",
	}
	for _, value := range valid {
		if !ValidAssetID(value) {
			t.Errorf("ValidAssetID(%q) = false, want true", value)
		}
		if ValidAssetID(value) != validAssetID(value) {
			t.Errorf("ValidAssetID(%q) differs from validAssetID", value)
		}
	}
	invalid := []string{
		"", "btc", "Btc", "BTC/USD", "BTC USD", "БTC",
		"BTC\tUSD", "BTC\nUSD", " BTC", "BTC ",
		"BTC+USD", "BTC@USD", "BTC$USD", "BTC%USD",
		strings.Repeat("A", 33), strings.Repeat("A", 64),
	}
	for _, value := range invalid {
		if ValidAssetID(value) {
			t.Errorf("ValidAssetID(%q) = true, want false", value)
		}
		if ValidAssetID(value) != validAssetID(value) {
			t.Errorf("ValidAssetID(%q) differs from validAssetID", value)
		}
	}
}
