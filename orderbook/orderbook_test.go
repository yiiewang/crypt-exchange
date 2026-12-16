package orderbook

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// of course i'm opinionated although i write
// a lot of rust myself

func assert(t *testing.T, a, b interface{}) {
	if !reflect.DeepEqual(a, b) {
		t.Errorf("%+v != %+v", a, b)
	}
}

func TestLimit(t *testing.T) {
	l := NewLimit(10_000)
	buyOrderA := NewOrder(true, 5)
	buyOrderB := NewOrder(true, 8)
	buyOrderC := NewOrder(true, 10)

	l.AddOrder(buyOrderA)
	l.AddOrder(buyOrderB)
	l.AddOrder(buyOrderC)
	fmt.Println(l)
	l.DeleteOrder(buyOrderA)
	fmt.Println(l)
	l.DeleteOrder(buyOrderB)
	fmt.Println(l)
}

func TestPlaceLimitOrder(t *testing.T) {
	ob := NewOrderbook()

	sellOrderA := NewOrder(false, 10)
	sellOrderB := NewOrder(false, 5)
	ob.PlaceLimitOrder(10_000, sellOrderA)
	ob.PlaceLimitOrder(11_000, sellOrderB)

	assert(t, len(ob.Orders), 2)
	assert(t, ob.Orders[sellOrderA.Id], sellOrderA)
	assert(t, len(ob.asks), 2)
}

func TestPlaceMarketOrder(t *testing.T) {
	ob := NewOrderbook()

	sellOrder := NewOrder(false, 20)
	ob.PlaceLimitOrder(10_000, sellOrder)

	buyOrder := NewOrder(true, 10)
	matches := ob.PlaceMarketOrder(buyOrder)

	assert(t, len(matches), 1)
	assert(t, len(ob.asks), 1)
	assert(t, ob.AskTotalVolume(), 10.0)
	assert(t, matches[0].Ask, sellOrder)
	assert(t, matches[0].Bid, buyOrder)
	assert(t, matches[0].SizeFilled, 10.0)
	assert(t, matches[0].Price, 10_000.0)
	assert(t, buyOrder.IsFilled(), true)

	fmt.Printf("%+v", matches)
}

func TestPlaceMarketOrderMultiFill(t *testing.T) {
	ob := NewOrderbook()

	buyOrderA := NewOrder(true, 10)
	buyOrderB := NewOrder(true, 20)
	buyOrderC := NewOrder(true, 30)
	buyOrderD := NewOrder(true, 1)

	ob.PlaceLimitOrder(5_000, buyOrderC)
	ob.PlaceLimitOrder(5_000, buyOrderD)
	ob.PlaceLimitOrder(9_000, buyOrderB)
	ob.PlaceLimitOrder(10_000, buyOrderA)

	assert(t, ob.BitTotalVolume(), 61.0)

	// what the hell is this?
	sellOrderA := NewOrder(false, 50)
	matches := ob.PlaceMarketOrder(sellOrderA)

	assert(t, ob.BitTotalVolume(), 11.0)
	assert(t, len(matches), 3)
	assert(t, len(ob.bids), 1)

	fmt.Printf("%+v", matches)
}

type marketTestLevel struct {
	price float64
	sizes []float64
}

type marketTestMatch struct {
	price float64
	size  float64
}

type marketTestCase struct {
	name          string
	takerBid      bool
	levels        []marketTestLevel
	takerSize     float64
	wantMatches   []marketTestMatch
	wantRemaining []marketTestLevel
}

func marketTestBaseLevels(prices []float64) []marketTestLevel {
	return []marketTestLevel{
		{price: prices[0], sizes: []float64{1}},
		{price: prices[1], sizes: []float64{0.5, 1.5}},
		{price: prices[2], sizes: []float64{1, 2}},
		{price: prices[3], sizes: []float64{4}},
	}
}

func TestPlaceMarketOrderStopsWhenTakerFilled(t *testing.T) {
	buyLevels := marketTestBaseLevels([]float64{10_000, 11_000, 12_000, 13_000})
	sellLevels := marketTestBaseLevels([]float64{10_000, 9_000, 8_000, 7_000})

	cases := []marketTestCase{
		{
			name:      "buy_exact_first_level",
			takerBid:  true,
			levels:    buyLevels,
			takerSize: 1,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 1},
			},
			wantRemaining: []marketTestLevel{
				buyLevels[1], buyLevels[2], buyLevels[3],
			},
		},
		{
			name:      "buy_exact_middle_level",
			takerBid:  true,
			levels:    buyLevels,
			takerSize: 3,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 1},
				{price: 11_000, size: 0.5},
				{price: 11_000, size: 1.5},
			},
			wantRemaining: []marketTestLevel{
				buyLevels[2], buyLevels[3],
			},
		},
		{
			name:      "buy_cross_multiple_levels_finish_at_last",
			takerBid:  true,
			levels:    buyLevels,
			takerSize: 10,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 1},
				{price: 11_000, size: 0.5},
				{price: 11_000, size: 1.5},
				{price: 12_000, size: 1},
				{price: 12_000, size: 2},
				{price: 13_000, size: 4},
			},
			wantRemaining: nil,
		},
		{
			name:      "buy_partial_fill_in_last_level",
			takerBid:  true,
			levels:    buyLevels,
			takerSize: 4.5,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 1},
				{price: 11_000, size: 0.5},
				{price: 11_000, size: 1.5},
				{price: 12_000, size: 1},
				{price: 12_000, size: 0.5},
			},
			wantRemaining: []marketTestLevel{
				{price: 12_000, sizes: []float64{1.5}},
				buyLevels[3],
			},
		},
		{
			name:     "buy_partial_resting_order_sufficient_liquidity",
			takerBid: true,
			levels: []marketTestLevel{
				{price: 10_000, sizes: []float64{10}},
				{price: 11_000, sizes: []float64{5}},
			},
			takerSize: 3,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 3},
			},
			wantRemaining: []marketTestLevel{
				{price: 10_000, sizes: []float64{7}},
				{price: 11_000, sizes: []float64{5}},
			},
		},
		{
			name:      "sell_exact_first_level",
			takerBid:  false,
			levels:    sellLevels,
			takerSize: 1,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 1},
			},
			wantRemaining: []marketTestLevel{
				sellLevels[1], sellLevels[2], sellLevels[3],
			},
		},
		{
			name:      "sell_exact_middle_level",
			takerBid:  false,
			levels:    sellLevels,
			takerSize: 3,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 1},
				{price: 9_000, size: 0.5},
				{price: 9_000, size: 1.5},
			},
			wantRemaining: []marketTestLevel{
				sellLevels[2], sellLevels[3],
			},
		},
		{
			name:      "sell_cross_multiple_levels_finish_at_last",
			takerBid:  false,
			levels:    sellLevels,
			takerSize: 10,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 1},
				{price: 9_000, size: 0.5},
				{price: 9_000, size: 1.5},
				{price: 8_000, size: 1},
				{price: 8_000, size: 2},
				{price: 7_000, size: 4},
			},
			wantRemaining: nil,
		},
		{
			name:      "sell_partial_fill_in_last_level",
			takerBid:  false,
			levels:    sellLevels,
			takerSize: 4.5,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 1},
				{price: 9_000, size: 0.5},
				{price: 9_000, size: 1.5},
				{price: 8_000, size: 1},
				{price: 8_000, size: 0.5},
			},
			wantRemaining: []marketTestLevel{
				{price: 8_000, sizes: []float64{1.5}},
				sellLevels[3],
			},
		},
		{
			name:     "sell_partial_resting_order_sufficient_liquidity",
			takerBid: false,
			levels: []marketTestLevel{
				{price: 10_000, sizes: []float64{10}},
				{price: 9_000, sizes: []float64{5}},
			},
			takerSize: 3,
			wantMatches: []marketTestMatch{
				{price: 10_000, size: 3},
			},
			wantRemaining: []marketTestLevel{
				{price: 10_000, sizes: []float64{7}},
				{price: 9_000, sizes: []float64{5}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ob := NewOrderbook()
			restingBid := !tc.takerBid
			totalLiquidity := 0.0
			for _, level := range tc.levels {
				for _, size := range level.sizes {
					ob.PlaceLimitOrder(level.price, NewOrder(restingBid, size))
					totalLiquidity += size
				}
			}
			if totalLiquidity < tc.takerSize {
				t.Fatalf("invalid test setup: liquidity %v < taker size %v", totalLiquidity, tc.takerSize)
			}

			taker := NewOrder(tc.takerBid, tc.takerSize)
			matches := ob.PlaceMarketOrder(taker)

			if len(matches) != len(tc.wantMatches) {
				t.Fatalf("matches len = %d, want %d; matches=%+v", len(matches), len(tc.wantMatches), matches)
			}
			for i, match := range matches {
				if match.SizeFilled <= 0 {
					t.Fatalf("matches[%d] has non-positive size: %+v", i, match)
				}
				if match.Ask == nil || match.Bid == nil {
					t.Fatalf("matches[%d] missing side: %+v", i, match)
				}
				if tc.takerBid && match.Bid != taker {
					t.Fatalf("matches[%d] bid side is not taker", i)
				}
				if !tc.takerBid && match.Ask != taker {
					t.Fatalf("matches[%d] ask side is not taker", i)
				}
				want := tc.wantMatches[i]
				if match.Price != want.price || match.SizeFilled != want.size {
					t.Fatalf("matches[%d] = {price:%v size:%v}, want {price:%v size:%v}",
						i, match.Price, match.SizeFilled, want.price, want.size)
				}
			}
			if !taker.IsFilled() {
				t.Fatalf("taker remaining size = %v, want fully filled", taker.Size)
			}

			var (
				remainingLevels []*Limit
				limits          map[float64]*Limit
				sideVolume      float64
			)
			if tc.takerBid {
				if len(ob.Bids()) != 0 || ob.BitTotalVolume() != 0 {
					t.Fatalf("unexpected bid side state: len=%d volume=%v", len(ob.bids), ob.BitTotalVolume())
				}
				remainingLevels = ob.Asks()
				limits = ob.AskLimits
				sideVolume = ob.AskTotalVolume()
			} else {
				if len(ob.Asks()) != 0 || ob.AskTotalVolume() != 0 {
					t.Fatalf("unexpected ask side state: len=%d volume=%v", len(ob.asks), ob.AskTotalVolume())
				}
				remainingLevels = ob.Bids()
				limits = ob.BidLimits
				sideVolume = ob.BitTotalVolume()
			}

			if len(remainingLevels) != len(tc.wantRemaining) {
				t.Fatalf("remaining levels len = %d, want %d", len(remainingLevels), len(tc.wantRemaining))
			}
			if len(limits) != len(tc.wantRemaining) {
				t.Fatalf("remaining limits map len = %d, want %d", len(limits), len(tc.wantRemaining))
			}

			wantTotalVolume := 0.0
			for i, wantLevel := range tc.wantRemaining {
				level := remainingLevels[i]
				if level.Price != wantLevel.price {
					t.Fatalf("remaining level[%d] price = %v, want %v", i, level.Price, wantLevel.price)
				}
				if limits[wantLevel.price] != level {
					t.Fatalf("limits map missing expected level %v", wantLevel.price)
				}
				if len(level.Orders) != len(wantLevel.sizes) {
					t.Fatalf("level %v order count = %d, want %d", wantLevel.price, len(level.Orders), len(wantLevel.sizes))
				}

				wantLevelVolume := 0.0
				wantSizes := append([]float64(nil), wantLevel.sizes...)
				for _, size := range wantSizes {
					wantLevelVolume += size
				}
				sort.Float64s(wantSizes)

				gotSizes := make([]float64, 0, len(level.Orders))
				for _, order := range level.Orders {
					if order.Size <= 0 {
						t.Fatalf("level %v has non-positive resting order size: %v", level.Price, order.Size)
					}
					gotSizes = append(gotSizes, order.Size)
				}
				sort.Float64s(gotSizes)
				if !reflect.DeepEqual(gotSizes, wantSizes) {
					t.Fatalf("level %v order sizes = %v, want %v", level.Price, gotSizes, wantSizes)
				}
				if level.TotalVolume != wantLevelVolume {
					t.Fatalf("level %v TotalVolume = %v, want %v", level.Price, level.TotalVolume, wantLevelVolume)
				}
				wantTotalVolume += wantLevelVolume
			}
			if sideVolume != wantTotalVolume {
				t.Fatalf("side total volume = %v, want %v", sideVolume, wantTotalVolume)
			}
		})
	}
}

func TestOrderMethods(t *testing.T) {
	order := NewOrder(true, 10)
	assert(t, order.IsFilled(), false)
	assert(t, order.String(), "size: 10.00")

	order.Size = 0
	assert(t, order.IsFilled(), true)
}

func TestLimitFill(t *testing.T) {
	l := NewLimit(10_000)
	buyOrder := NewOrder(true, 10)
	sellOrder := NewOrder(false, 5)

	l.AddOrder(buyOrder)
	matches := l.Fill(sellOrder)

	assert(t, len(matches), 1)
	assert(t, matches[0].SizeFilled, 5.0)
	assert(t, buyOrder.Size, 5.0)
	assert(t, sellOrder.IsFilled(), true)
}

func TestOrderbookTotals(t *testing.T) {
	ob := NewOrderbook()

	// Test empty orderbook
	assert(t, ob.BitTotalVolume(), 0.0)
	assert(t, ob.AskTotalVolume(), 0.0)

	// Add orders
	buyOrder := NewOrder(true, 10)
	sellOrder := NewOrder(false, 5)
	ob.PlaceLimitOrder(10_000, buyOrder)
	ob.PlaceLimitOrder(11_000, sellOrder)

	assert(t, ob.BitTotalVolume(), 10.0)
	assert(t, ob.AskTotalVolume(), 5.0)
}

func TestOrderSorting(t *testing.T) {
	ob := NewOrderbook()

	buyOrderA := NewOrder(true, 10)
	buyOrderB := NewOrder(true, 20)
	sellOrderA := NewOrder(false, 5)
	sellOrderB := NewOrder(false, 15)

	ob.PlaceLimitOrder(10_000, buyOrderA)
	ob.PlaceLimitOrder(9_000, buyOrderB)
	ob.PlaceLimitOrder(11_000, sellOrderA)
	ob.PlaceLimitOrder(12_000, sellOrderB)

	// Test bid sorting (highest first)
	bids := ob.Bids()
	assert(t, bids[0].Price, 10_000.0)
	assert(t, bids[1].Price, 9_000.0)

	// Test ask sorting (lowest first)
	asks := ob.Asks()
	assert(t, asks[0].Price, 11_000.0)
	assert(t, asks[1].Price, 12_000.0)
}

func TestCancelOrder(t *testing.T) {
	ob := NewOrderbook()
	buyOrder := NewOrder(true, 10)
	ob.PlaceLimitOrder(10_000, buyOrder)

	assert(t, ob.BitTotalVolume(), 10.0)
	fmt.Println("cancel befor: ob.bids=", ob.bids[0])

	ob.CancelOrder(buyOrder)

	assert(t, ob.BitTotalVolume(), 0.0)
	fmt.Println("cancel after: ob.bids=", ob.bids[0])

	_, ok := ob.Orders[buyOrder.Id]
	assert(t, ok, false)
}

// func TestMarketOrderErrors(t *testing.T) {
// 	ob := NewOrderbook()
// 	assert(t, len(ob.bids), 1)
// }

func TestProgress(t *testing.T) {
	for i := 0; i < 100; i++ {
		fmt.Printf("\r[%-100s]\t percent %d\t%d|%d",
			strings.Repeat("#", i), i, i, 100)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println()
}
