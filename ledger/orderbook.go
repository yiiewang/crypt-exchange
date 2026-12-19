package ledger

import (
	"fmt"
	"reflect"
	"sort"
)

type PriceLevel struct {
	Price       int64
	OrderIDs    []uint64
	TotalVolume int64
}

type Orderbook struct {
	Market string
	Bids   []PriceLevel
	Asks   []PriceLevel
}

func orderActive(order Order) bool {
	return order.Status == OrderOpen || order.Status == OrderPartiallyFilled
}

func rebuildOrderbooks(orders map[uint64]Order, markets map[string]MarketBinding) map[string]*Orderbook {
	books := make(map[string]*Orderbook, len(markets))
	for market := range markets {
		books[market] = &Orderbook{Market: market, Bids: []PriceLevel{}, Asks: []PriceLevel{}}
	}
	byMarketSidePrice := make(map[string]map[int64]map[uint64]Order)
	for _, order := range orders {
		if !orderActive(order) || order.OrderType != "LIMIT" {
			continue
		}
		if _, ok := markets[order.Market]; !ok {
			continue
		}
		if byMarketSidePrice[order.Market] == nil {
			byMarketSidePrice[order.Market] = make(map[int64]map[uint64]Order)
		}
		key := order.Price
		if order.Side == "BID" {
			key = -key
		}
		if byMarketSidePrice[order.Market][key] == nil {
			byMarketSidePrice[order.Market][key] = make(map[uint64]Order)
		}
		byMarketSidePrice[order.Market][key][order.OrderID] = order
	}
	for market, keyed := range byMarketSidePrice {
		book := books[market]
		if book == nil {
			book = &Orderbook{Market: market, Bids: []PriceLevel{}, Asks: []PriceLevel{}}
			books[market] = book
		}
		keys := make([]int64, 0, len(keyed))
		for k := range keyed {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		for _, key := range keys {
			ordersAt := make([]Order, 0, len(keyed[key]))
			for _, order := range keyed[key] {
				ordersAt = append(ordersAt, order)
			}
			sort.Slice(ordersAt, func(i, j int) bool {
				if ordersAt[i].PlacementSeq != ordersAt[j].PlacementSeq {
					return ordersAt[i].PlacementSeq < ordersAt[j].PlacementSeq
				}
				return ordersAt[i].OrderID < ordersAt[j].OrderID
			})
			level := PriceLevel{Price: ordersAt[0].Price, OrderIDs: make([]uint64, 0, len(ordersAt))}
			for _, order := range ordersAt {
				level.OrderIDs = append(level.OrderIDs, order.OrderID)
				level.TotalVolume += order.RemainingSize
			}
			if ordersAt[0].Side == "BID" {
				book.Bids = append(book.Bids, level)
			} else {
				book.Asks = append(book.Asks, level)
			}
		}
	}
	return books
}

func (s *StateStore) rebuildOrderbooks() {
	s.Orderbooks = rebuildOrderbooks(s.Orders, s.Markets)
}

func validateOrderbooks(state *StateStore) error {
	if len(state.Orderbooks) != len(state.Markets) {
		return fmt.Errorf("%w: orderbook market count mismatch", ErrInvalidState)
	}
	expected := rebuildOrderbooks(state.Orders, state.Markets)
	for market, want := range expected {
		got, ok := state.Orderbooks[market]
		if !ok || got == nil {
			return fmt.Errorf("%w: orderbook %q missing", ErrInvalidState, market)
		}
		if got.Market != market {
			return fmt.Errorf("%w: orderbook key %q != market %q", ErrInvalidState, market, got.Market)
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("%w: orderbook %q does not match orders", ErrInvalidState, market)
		}
	}
	for market := range state.Orderbooks {
		if _, ok := state.Markets[market]; !ok {
			return fmt.Errorf("%w: orderbook for unknown market %q", ErrInvalidState, market)
		}
	}
	return nil
}
