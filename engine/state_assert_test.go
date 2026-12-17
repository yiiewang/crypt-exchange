package engine

import (
	"fmt"
	"math"
	"sort"
	"testing"

	"github.com/cloakscn/crypto-exchange/domain"
)

// This file provides test-only StateStore assertions that are intentionally
// independent of domain.StateStore.ValidateInvariants. They validate the full
// object graph (pointer identities, orderbook indices, cursor values, trade
// ledger totals, and complete idempotency metadata) and compare states
// field-by-field, so recovery tests do not rely solely on ValidateInvariants.

func stateAssertError(format string, args ...any) error {
	return fmt.Errorf("state assertion: "+format, args...)
}

func checkStateGraph(state *domain.StateStore) error {
	if state == nil {
		return stateAssertError("nil StateStore")
	}
	if state.MarketSpecs == nil {
		return stateAssertError("nil MarketSpecs")
	}
	if state.Orderbooks == nil || state.Orders == nil || state.Trades == nil || state.IdempotencyIndex == nil {
		return stateAssertError("nil state maps")
	}
	if state.NextOrderID == 0 || state.NextTradeID == 0 {
		return stateAssertError("NextOrderID=%d NextTradeID=%d must be non-zero", state.NextOrderID, state.NextTradeID)
	}

	markets := make([]string, 0, len(state.MarketSpecs))
	for market, spec := range state.MarketSpecs {
		if market == "" {
			return stateAssertError("empty market key in MarketSpecs")
		}
		if err := spec.Validate(); err != nil {
			return stateAssertError("MarketSpecs[%q] invalid: %v", market, err)
		}
		if _, ok := state.Orderbooks[market]; !ok {
			return stateAssertError("missing Orderbooks entry for market %q", market)
		}
		markets = append(markets, market)
	}
	sort.Strings(markets)

	for market, book := range state.Orderbooks {
		if _, ok := state.MarketSpecs[market]; !ok {
			return stateAssertError("Orderbooks contains market %q without MarketSpecs", market)
		}
		if book == nil {
			return stateAssertError("nil Orderbook for market %q", market)
		}
	}

	orderPtrOwner := make(map[*domain.Order]uint64, len(state.Orders))
	maxOrderID := uint64(0)
	placementOwner := make(map[uint64]uint64, len(state.Orders))
	maxPlacement := uint64(0)
	for id, order := range state.Orders {
		if order == nil {
			return stateAssertError("nil order for id %d", id)
		}
		if id == 0 || order.OrderID != id {
			return stateAssertError("order map key %d != order.OrderID %d", id, order.OrderID)
		}
		if prev, dup := orderPtrOwner[order]; dup {
			return stateAssertError("order pointer for id %d also owned by id %d", id, prev)
		}
		orderPtrOwner[order] = id
		if order.OrderID > maxOrderID {
			maxOrderID = order.OrderID
		}
		if !order.Side.Valid() {
			return stateAssertError("order %d invalid Side %d", id, order.Side)
		}
		if !order.OrderType.Valid() {
			return stateAssertError("order %d invalid OrderType %d", id, order.OrderType)
		}
		if !order.Status.Valid() {
			return stateAssertError("order %d invalid Status %d", id, order.Status)
		}
		if order.OriginalSize <= 0 {
			return stateAssertError("order %d non-positive OriginalSize %d", id, order.OriginalSize)
		}
		if order.RemainingSize < 0 || order.FilledSize < 0 || order.CanceledSize < 0 {
			return stateAssertError("order %d negative Remaining/Filled/Canceled", id)
		}
		if _, ok := state.MarketSpecs[order.Market]; !ok {
			return stateAssertError("order %d references unknown market %q", id, order.Market)
		}
		if order.Status != domain.StatusRejected {
			sum := int64(order.FilledSize) + int64(order.RemainingSize) + int64(order.CanceledSize)
			if sum != int64(order.OriginalSize) {
				return stateAssertError("order %d Filled+Remaining+Canceled=%d != OriginalSize=%d",
					id, sum, order.OriginalSize)
			}
		}
		switch order.Status {
		case domain.StatusNew, domain.StatusRejected:
			if order.PlacementSeq != 0 || order.Limit != nil {
				return stateAssertError("order %d status %s has placement/limit", id, order.Status)
			}
		}
		if order.PlacementSeq > 0 {
			if prev, dup := placementOwner[order.PlacementSeq]; dup {
				return stateAssertError("placement sequence %d shared by orders %d and %d",
					order.PlacementSeq, prev, id)
			}
			placementOwner[order.PlacementSeq] = id
			if order.PlacementSeq > state.LastPlacementSeq {
				return stateAssertError("order %d PlacementSeq %d > LastPlacementSeq %d",
					id, order.PlacementSeq, state.LastPlacementSeq)
			}
			if order.PlacementSeq > maxPlacement {
				maxPlacement = order.PlacementSeq
			}
		}
		if order.LastEventSeq > state.LastAppliedEventSeq {
			return stateAssertError("order %d LastEventSeq %d > LastAppliedEventSeq %d",
				id, order.LastEventSeq, state.LastAppliedEventSeq)
		}
	}

	tradePtrOwner := make(map[*domain.Trade]uint64, len(state.Trades))
	tradeSums := make(map[uint64]int64, len(state.Orders))
	maxTradeID := uint64(0)
	for id, trade := range state.Trades {
		if trade == nil {
			return stateAssertError("nil trade for id %d", id)
		}
		if id == 0 || trade.TradeID != id {
			return stateAssertError("trade map key %d != trade.TradeID %d", id, trade.TradeID)
		}
		if prev, dup := tradePtrOwner[trade]; dup {
			return stateAssertError("trade pointer for id %d also owned by id %d", id, prev)
		}
		tradePtrOwner[trade] = id
		if trade.TradeID > maxTradeID {
			maxTradeID = trade.TradeID
		}
		if _, ok := state.MarketSpecs[trade.Market]; !ok {
			return stateAssertError("trade %d references unknown market %q", id, trade.Market)
		}
		if trade.Price <= 0 || trade.Size <= 0 {
			return stateAssertError("trade %d non-positive Price/Size", id)
		}
		if trade.TakerOrderID == 0 || trade.MakerOrderID == 0 || trade.TakerOrderID == trade.MakerOrderID {
			return stateAssertError("trade %d invalid taker/maker ids %d/%d",
				id, trade.TakerOrderID, trade.MakerOrderID)
		}
		if _, ok := state.Orders[trade.TakerOrderID]; !ok {
			return stateAssertError("trade %d missing taker order %d", id, trade.TakerOrderID)
		}
		if _, ok := state.Orders[trade.MakerOrderID]; !ok {
			return stateAssertError("trade %d missing maker order %d", id, trade.MakerOrderID)
		}
		if !trade.TakerSide.Valid() || !trade.MakerSide.Valid() ||
			trade.TakerSide == trade.MakerSide {
			return stateAssertError("trade %d invalid sides taker=%d maker=%d",
				id, trade.TakerSide, trade.MakerSide)
		}
		if trade.EventSequence == 0 || trade.EventSequence > state.LastAppliedEventSeq {
			return stateAssertError("trade %d EventSequence %d invalid (LastAppliedEventSeq=%d)",
				id, trade.EventSequence, state.LastAppliedEventSeq)
		}
		if trade.CommandSequence == 0 || trade.CommandSequence > state.LastAppliedCommandSequence {
			return stateAssertError("trade %d CommandSequence %d invalid (LastAppliedCommandSequence=%d)",
				id, trade.CommandSequence, state.LastAppliedCommandSequence)
		}
		if trade.TakerVersionBefore == 0 || trade.MakerVersionBefore == 0 {
			return stateAssertError("trade %d zero version before", id)
		}
		for _, orderID := range []uint64{trade.TakerOrderID, trade.MakerOrderID} {
			if int64(trade.Size) > 0 && tradeSums[orderID] > math.MaxInt64-int64(trade.Size) {
				return stateAssertError("trade %d overflows fill sum for order %d", id, orderID)
			}
			tradeSums[orderID] += int64(trade.Size)
		}
	}

	for id, order := range state.Orders {
		if order == nil {
			continue
		}
		if order.FilledSize != domain.QtyUnits(tradeSums[id]) {
			return stateAssertError("order %d FilledSize=%d != trade ledger sum=%d",
				id, order.FilledSize, tradeSums[id])
		}
	}

	seenLimits := make(map[*domain.Limit]string)
	attachedOrders := make(map[*domain.Order]*domain.Limit, len(state.Orders))
	for _, market := range markets {
		book := state.Orderbooks[market]
		if book == nil {
			return stateAssertError("nil Orderbook for market %q", market)
		}
		if book.Market != market {
			return stateAssertError("Orderbook market %q != key %q", book.Market, market)
		}
		if book.AskLimits == nil || book.BidLimits == nil {
			return stateAssertError("Orderbook %q nil AskLimits/BidLimits", market)
		}
		if book.Asks == nil || book.Bids == nil {
			return stateAssertError("Orderbook %q nil Asks/Bids slices", market)
		}

		checkSide := func(side domain.Side, limits []*domain.Limit, index map[domain.PriceTicks]*domain.Limit) error {
			if len(index) != len(limits) {
				return stateAssertError("Orderbook %q side %s index len=%d != slice len=%d",
					market, side, len(index), len(limits))
			}
			for price, limit := range index {
				if limit == nil {
					return stateAssertError("Orderbook %q side %s index price %d has nil Limit", market, side, price)
				}
				if limit.Price != price {
					return stateAssertError("Orderbook %q side %s index key %d != Limit.Price %d",
						market, side, price, limit.Price)
				}
				if limit.Side != side {
					return stateAssertError("Orderbook %q side %s index price %d Limit.Side=%s",
						market, side, price, limit.Side)
				}
			}
			for i, limit := range limits {
				if limit == nil {
					return stateAssertError("Orderbook %q side %s nil Limit at %d", market, side, i)
				}
				if prev, dup := seenLimits[limit]; dup {
					return stateAssertError("Limit pointer reused in %s and %s/%s",
						prev, market, side)
				}
				seenLimits[limit] = fmt.Sprintf("%s/%s/%d", market, side, limit.Price)
				if limit.Side != side {
					return stateAssertError("Orderbook %q side %s Limit %d Side=%s",
						market, side, limit.Price, limit.Side)
				}
				if i > 0 {
					prev := limits[i-1]
					if side == domain.SideAsk && limit.Price <= prev.Price {
						return stateAssertError("Orderbook %q asks not strictly ascending: %d then %d",
							market, prev.Price, limit.Price)
					}
					if side == domain.SideBid && limit.Price >= prev.Price {
						return stateAssertError("Orderbook %q bids not strictly descending: %d then %d",
							market, prev.Price, limit.Price)
					}
				}
				if index[limit.Price] != limit {
					return stateAssertError("Orderbook %q side %s price %d index pointer mismatch",
						market, side, limit.Price)
				}
				if len(limit.Orders) == 0 {
					return stateAssertError("Orderbook %q side %s price %d has empty Limit.Orders",
						market, side, limit.Price)
				}
				var total int64
				var prevPlacement uint64
				for j, order := range limit.Orders {
					if order == nil {
						return stateAssertError("Orderbook %q side %s price %d nil order at %d",
							market, side, limit.Price, j)
					}
					if prev, dup := attachedOrders[order]; dup {
						return stateAssertError("order %d attached to multiple Limits (%s and %s/%s/%d)",
							order.OrderID, prev, market, side, limit.Price)
					}
					attachedOrders[order] = limit
					owner, ok := state.Orders[order.OrderID]
					if !ok {
						return stateAssertError("Limit %s/%s/%d references missing order %d",
							market, side, limit.Price, order.OrderID)
					}
					if owner != order {
						return stateAssertError("Limit %s/%s/%d order %d pointer differs from StateStore.Orders",
							market, side, limit.Price, order.OrderID)
					}
					if order.Limit != limit {
						return stateAssertError("order %d Limit pointer does not point to owning Limit %s/%s/%d",
							order.OrderID, market, side, limit.Price)
					}
					if order.Market != market || order.Side != side || order.Price != limit.Price {
						return stateAssertError("order %d market/side/price mismatch with Limit %s/%s/%d",
							order.OrderID, market, side, limit.Price)
					}
					if order.OrderType != domain.OrderTypeLimit {
						return stateAssertError("order %d non-limit order in Limit %s/%s/%d",
							order.OrderID, market, side, limit.Price)
					}
					if order.Status != domain.StatusOpen && order.Status != domain.StatusPartiallyFilled {
						return stateAssertError("order %d status %s in Limit %s/%s/%d",
							order.OrderID, order.Status, market, side, limit.Price)
					}
					if order.RemainingSize <= 0 {
						return stateAssertError("order %d non-positive RemainingSize in Limit", order.OrderID)
					}
					if order.PlacementSeq == 0 {
						return stateAssertError("order %d zero PlacementSeq in Limit", order.OrderID)
					}
					if j > 0 && order.PlacementSeq <= prevPlacement {
						return stateAssertError("Limit %s/%s/%d order %d PlacementSeq %d not after %d",
							market, side, limit.Price, order.OrderID, order.PlacementSeq, prevPlacement)
					}
					prevPlacement = order.PlacementSeq
					if int64(order.RemainingSize) > math.MaxInt64-total {
						return stateAssertError("Limit %s/%s/%d TotalVolume overflow",
							market, side, limit.Price)
					}
					total += int64(order.RemainingSize)
				}
				if domain.QtyUnits(total) != limit.TotalVolume {
					return stateAssertError("Limit %s/%s/%d TotalVolume=%d != sum(RemainingSize)=%d",
						market, side, limit.Price, limit.TotalVolume, total)
				}
			}
			return nil
		}
		if err := checkSide(domain.SideAsk, book.Asks, book.AskLimits); err != nil {
			return err
		}
		if err := checkSide(domain.SideBid, book.Bids, book.BidLimits); err != nil {
			return err
		}
	}

	for id, order := range state.Orders {
		if order == nil {
			continue
		}
		expectsBook := order.Status == domain.StatusOpen ||
			(order.Status == domain.StatusPartiallyFilled && order.OrderType == domain.OrderTypeLimit)
		_, attached := attachedOrders[order]
		if expectsBook {
			if order.Limit == nil {
				return stateAssertError("order %d status %s expects Limit != nil", id, order.Status)
			}
			if !attached {
				return stateAssertError("order %d status %s Limit is not attached to any Orderbook", id, order.Status)
			}
		} else {
			if order.Limit != nil {
				return stateAssertError("order %d status %s expects Limit == nil", id, order.Status)
			}
			if attached {
				return stateAssertError("order %d status %s is still attached to an Orderbook", id, order.Status)
			}
		}
	}

	if maxPlacement != state.LastPlacementSeq {
		return stateAssertError("max PlacementSeq=%d != LastPlacementSeq=%d", maxPlacement, state.LastPlacementSeq)
	}
	if maxOrderID >= state.NextOrderID {
		return stateAssertError("max OrderID=%d >= NextOrderID=%d", maxOrderID, state.NextOrderID)
	}
	if maxTradeID >= state.NextTradeID {
		return stateAssertError("max TradeID=%d >= NextTradeID=%d", maxTradeID, state.NextTradeID)
	}

	for key, result := range state.IdempotencyIndex {
		if key.Key == "" || result.Key == "" {
			return stateAssertError("idempotency entry %+v has empty key", key)
		}
		if result.ClientID != key.ClientID || result.Scope != key.Scope || result.Key != key.Key {
			return stateAssertError("idempotency result key mismatch: map key=%+v result=%+v", key, result)
		}
		if result.SchemaVersion != domain.SchemaVersionV1 {
			return stateAssertError("idempotency key %+v schema version %d", key, result.SchemaVersion)
		}
		if !result.Scope.Valid() || !result.ExecutionStatus.Valid() {
			return stateAssertError("idempotency key %+v invalid scope/status", key)
		}
		if result.WALSequence == 0 || result.WALSequence > state.LastAppliedWALSequence ||
			result.CommandSequence == 0 || result.CommandSequence > state.LastAppliedCommandSequence ||
			result.EventSequenceStart == 0 || result.EventSequenceEnd < result.EventSequenceStart ||
			result.EventSequenceEnd > state.LastAppliedEventSeq {
			return stateAssertError("idempotency key %+v sequence metadata out of range: %+v", key, result)
		}
		if result.OrderID != 0 {
			if _, ok := state.Orders[result.OrderID]; !ok {
				return stateAssertError("idempotency key %+v references missing order %d", key, result.OrderID)
			}
		}
		for i, match := range result.MatchesSummary {
			if match.MakerOrderID == 0 || match.Price <= 0 || match.Size <= 0 {
				return stateAssertError("idempotency key %+v invalid MatchesSummary[%d]=%+v",
					key, i, match)
			}
		}
	}
	return nil
}

func checkStateEqual(want, got *domain.StateStore) error {
	if err := checkStateGraph(want); err != nil {
		return stateAssertError("want graph invalid: %v", err)
	}
	if err := checkStateGraph(got); err != nil {
		return stateAssertError("got graph invalid: %v", err)
	}
	if len(want.MarketSpecs) != len(got.MarketSpecs) {
		return stateAssertError("MarketSpecs len want=%d got=%d",
			len(want.MarketSpecs), len(got.MarketSpecs))
	}
	for market, wantSpec := range want.MarketSpecs {
		gotSpec, ok := got.MarketSpecs[market]
		if !ok {
			return stateAssertError("MarketSpecs missing market %q", market)
		}
		if wantSpec != gotSpec {
			return stateAssertError("MarketSpecs[%q] want=%+v got=%+v", market, wantSpec, gotSpec)
		}
	}
	if want.LastAppliedEventSeq != got.LastAppliedEventSeq {
		return stateAssertError("LastAppliedEventSeq want=%d got=%d",
			want.LastAppliedEventSeq, got.LastAppliedEventSeq)
	}
	if want.LastAppliedWALSequence != got.LastAppliedWALSequence {
		return stateAssertError("LastAppliedWALSequence want=%d got=%d",
			want.LastAppliedWALSequence, got.LastAppliedWALSequence)
	}
	if want.LastAppliedCommandSequence != got.LastAppliedCommandSequence {
		return stateAssertError("LastAppliedCommandSequence want=%d got=%d",
			want.LastAppliedCommandSequence, got.LastAppliedCommandSequence)
	}
	if want.NextOrderID != got.NextOrderID {
		return stateAssertError("NextOrderID want=%d got=%d", want.NextOrderID, got.NextOrderID)
	}
	if want.NextTradeID != got.NextTradeID {
		return stateAssertError("NextTradeID want=%d got=%d", want.NextTradeID, got.NextTradeID)
	}
	if want.LastPlacementSeq != got.LastPlacementSeq {
		return stateAssertError("LastPlacementSeq want=%d got=%d",
			want.LastPlacementSeq, got.LastPlacementSeq)
	}

	if len(want.Orders) != len(got.Orders) {
		return stateAssertError("Orders len want=%d got=%d", len(want.Orders), len(got.Orders))
	}
	for id, wantOrder := range want.Orders {
		gotOrder, ok := got.Orders[id]
		if !ok {
			return stateAssertError("Orders missing order %d", id)
		}
		if err := compareOrderFields(wantOrder, gotOrder); err != nil {
			return stateAssertError("order %d: %v", id, err)
		}
	}

	if len(want.Trades) != len(got.Trades) {
		return stateAssertError("Trades len want=%d got=%d", len(want.Trades), len(got.Trades))
	}
	for id, wantTrade := range want.Trades {
		gotTrade, ok := got.Trades[id]
		if !ok {
			return stateAssertError("Trades missing trade %d", id)
		}
		if err := compareTradeFields(wantTrade, gotTrade); err != nil {
			return stateAssertError("trade %d: %v", id, err)
		}
	}

	if len(want.Orderbooks) != len(got.Orderbooks) {
		return stateAssertError("Orderbooks len want=%d got=%d",
			len(want.Orderbooks), len(got.Orderbooks))
	}
	for market, wantBook := range want.Orderbooks {
		gotBook, ok := got.Orderbooks[market]
		if !ok {
			return stateAssertError("Orderbooks missing market %q", market)
		}
		if wantBook.Market != gotBook.Market {
			return stateAssertError("Orderbook[%q].Market want=%q got=%q",
				market, wantBook.Market, gotBook.Market)
		}
		if err := compareLevels("asks", wantBook.Asks, gotBook.Asks); err != nil {
			return stateAssertError("Orderbook[%q] %v", market, err)
		}
		if err := compareLevels("bids", wantBook.Bids, gotBook.Bids); err != nil {
			return stateAssertError("Orderbook[%q] %v", market, err)
		}
		if len(wantBook.AskLimits) != len(gotBook.AskLimits) ||
			len(wantBook.BidLimits) != len(gotBook.BidLimits) {
			return stateAssertError("Orderbook[%q] index map sizes differ", market)
		}
		for price, wantLimit := range wantBook.AskLimits {
			gotLimit, ok := gotBook.AskLimits[price]
			if !ok || gotLimit == nil {
				return stateAssertError("Orderbook[%q].AskLimits missing price %d", market, price)
			}
			if wantLimit.Price != gotLimit.Price || wantLimit.Side != gotLimit.Side ||
				wantLimit.TotalVolume != gotLimit.TotalVolume {
				return stateAssertError("Orderbook[%q].AskLimits[%d] mismatch", market, price)
			}
		}
		for price, wantLimit := range wantBook.BidLimits {
			gotLimit, ok := gotBook.BidLimits[price]
			if !ok || gotLimit == nil {
				return stateAssertError("Orderbook[%q].BidLimits missing price %d", market, price)
			}
			if wantLimit.Price != gotLimit.Price || wantLimit.Side != gotLimit.Side ||
				wantLimit.TotalVolume != gotLimit.TotalVolume {
				return stateAssertError("Orderbook[%q].BidLimits[%d] mismatch", market, price)
			}
		}
	}

	if len(want.IdempotencyIndex) != len(got.IdempotencyIndex) {
		return stateAssertError("IdempotencyIndex len want=%d got=%d",
			len(want.IdempotencyIndex), len(got.IdempotencyIndex))
	}
	for key, wantResult := range want.IdempotencyIndex {
		gotResult, ok := got.IdempotencyIndex[key]
		if !ok {
			return stateAssertError("IdempotencyIndex missing key %+v", key)
		}
		if err := compareIdempotencyResult(wantResult, gotResult); err != nil {
			return stateAssertError("IdempotencyIndex[%+v]: %v", key, err)
		}
	}
	return nil
}

func compareOrderFields(want, got *domain.Order) error {
	if want == nil || got == nil {
		return stateAssertError("nil order comparison want=%v got=%v", want, got)
	}
	if want.OrderID != got.OrderID {
		return stateAssertError("OrderID want=%d got=%d", want.OrderID, got.OrderID)
	}
	if want.ClientOrderID != got.ClientOrderID {
		return stateAssertError("ClientOrderID want=%q got=%q", want.ClientOrderID, got.ClientOrderID)
	}
	if want.Market != got.Market {
		return stateAssertError("Market want=%q got=%q", want.Market, got.Market)
	}
	if want.Side != got.Side {
		return stateAssertError("Side want=%s got=%s", want.Side, got.Side)
	}
	if want.OrderType != got.OrderType {
		return stateAssertError("OrderType want=%s got=%s", want.OrderType, got.OrderType)
	}
	if want.Price != got.Price {
		return stateAssertError("Price want=%d got=%d", want.Price, got.Price)
	}
	if want.OriginalSize != got.OriginalSize {
		return stateAssertError("OriginalSize want=%d got=%d", want.OriginalSize, got.OriginalSize)
	}
	if want.RemainingSize != got.RemainingSize {
		return stateAssertError("RemainingSize want=%d got=%d", want.RemainingSize, got.RemainingSize)
	}
	if want.FilledSize != got.FilledSize {
		return stateAssertError("FilledSize want=%d got=%d", want.FilledSize, got.FilledSize)
	}
	if want.CanceledSize != got.CanceledSize {
		return stateAssertError("CanceledSize want=%d got=%d", want.CanceledSize, got.CanceledSize)
	}
	if want.Status != got.Status {
		return stateAssertError("Status want=%s got=%s", want.Status, got.Status)
	}
	if want.Version != got.Version {
		return stateAssertError("Version want=%d got=%d", want.Version, got.Version)
	}
	if want.CreatedAt != got.CreatedAt {
		return stateAssertError("CreatedAt want=%d got=%d", want.CreatedAt, got.CreatedAt)
	}
	if want.UpdatedAt != got.UpdatedAt {
		return stateAssertError("UpdatedAt want=%d got=%d", want.UpdatedAt, got.UpdatedAt)
	}
	if want.PlacementSeq != got.PlacementSeq {
		return stateAssertError("PlacementSeq want=%d got=%d", want.PlacementSeq, got.PlacementSeq)
	}
	if want.LastTradeID != got.LastTradeID {
		return stateAssertError("LastTradeID want=%d got=%d", want.LastTradeID, got.LastTradeID)
	}
	if want.LastEventSeq != got.LastEventSeq {
		return stateAssertError("LastEventSeq want=%d got=%d", want.LastEventSeq, got.LastEventSeq)
	}
	if (want.Limit == nil) != (got.Limit == nil) {
		return stateAssertError("Limit nil presence want=%v got=%v", want.Limit != nil, got.Limit != nil)
	}
	if want.Limit != nil {
		if want.Limit.Price != got.Limit.Price || want.Limit.Side != got.Limit.Side ||
			want.Limit.TotalVolume != got.Limit.TotalVolume {
			return stateAssertError("Limit metadata want=(%d,%s,%d) got=(%d,%s,%d)",
				want.Limit.Price, want.Limit.Side, want.Limit.TotalVolume,
				got.Limit.Price, got.Limit.Side, got.Limit.TotalVolume)
		}
		if len(want.Limit.Orders) != len(got.Limit.Orders) {
			return stateAssertError("Limit.Orders len want=%d got=%d",
				len(want.Limit.Orders), len(got.Limit.Orders))
		}
		for i := range want.Limit.Orders {
			if want.Limit.Orders[i].OrderID != got.Limit.Orders[i].OrderID {
				return stateAssertError("Limit.Orders[%d] order id want=%d got=%d",
					i, want.Limit.Orders[i].OrderID, got.Limit.Orders[i].OrderID)
			}
		}
	}
	return nil
}

func compareTradeFields(want, got *domain.Trade) error {
	if want == nil || got == nil {
		return stateAssertError("nil trade comparison want=%v got=%v", want, got)
	}
	if want.TradeID != got.TradeID {
		return stateAssertError("TradeID want=%d got=%d", want.TradeID, got.TradeID)
	}
	if want.Market != got.Market {
		return stateAssertError("Market want=%q got=%q", want.Market, got.Market)
	}
	if want.TakerOrderID != got.TakerOrderID {
		return stateAssertError("TakerOrderID want=%d got=%d", want.TakerOrderID, got.TakerOrderID)
	}
	if want.MakerOrderID != got.MakerOrderID {
		return stateAssertError("MakerOrderID want=%d got=%d", want.MakerOrderID, got.MakerOrderID)
	}
	if want.Price != got.Price {
		return stateAssertError("Price want=%d got=%d", want.Price, got.Price)
	}
	if want.Size != got.Size {
		return stateAssertError("Size want=%d got=%d", want.Size, got.Size)
	}
	if want.EventSequence != got.EventSequence {
		return stateAssertError("EventSequence want=%d got=%d", want.EventSequence, got.EventSequence)
	}
	if want.Timestamp != got.Timestamp {
		return stateAssertError("Timestamp want=%d got=%d", want.Timestamp, got.Timestamp)
	}
	if want.TakerSide != got.TakerSide {
		return stateAssertError("TakerSide want=%s got=%s", want.TakerSide, got.TakerSide)
	}
	if want.MakerSide != got.MakerSide {
		return stateAssertError("MakerSide want=%s got=%s", want.MakerSide, got.MakerSide)
	}
	if want.TakerVersionBefore != got.TakerVersionBefore {
		return stateAssertError("TakerVersionBefore want=%d got=%d", want.TakerVersionBefore, got.TakerVersionBefore)
	}
	if want.MakerVersionBefore != got.MakerVersionBefore {
		return stateAssertError("MakerVersionBefore want=%d got=%d", want.MakerVersionBefore, got.MakerVersionBefore)
	}
	if want.CommandSequence != got.CommandSequence {
		return stateAssertError("CommandSequence want=%d got=%d", want.CommandSequence, got.CommandSequence)
	}
	return nil
}

func compareLevels(name string, want, got []*domain.Limit) error {
	if len(want) != len(got) {
		return stateAssertError("%s level count want=%d got=%d", name, len(want), len(got))
	}
	for i := range want {
		if want[i] == nil || got[i] == nil {
			return stateAssertError("%s[%d] nil Limit", name, i)
		}
		if want[i].Price != got[i].Price || want[i].Side != got[i].Side ||
			want[i].TotalVolume != got[i].TotalVolume {
			return stateAssertError("%s[%d] metadata want=(%d,%s,%d) got=(%d,%s,%d)",
				name, i,
				want[i].Price, want[i].Side, want[i].TotalVolume,
				got[i].Price, got[i].Side, got[i].TotalVolume)
		}
		if len(want[i].Orders) != len(got[i].Orders) {
			return stateAssertError("%s[%d].Orders len want=%d got=%d",
				name, i, len(want[i].Orders), len(got[i].Orders))
		}
		for j := range want[i].Orders {
			if want[i].Orders[j] == nil || got[i].Orders[j] == nil {
				return stateAssertError("%s[%d].Orders[%d] nil order", name, i, j)
			}
			if want[i].Orders[j].OrderID != got[i].Orders[j].OrderID {
				return stateAssertError("%s[%d].Orders[%d] order id want=%d got=%d",
					name, i, j, want[i].Orders[j].OrderID, got[i].Orders[j].OrderID)
			}
		}
	}
	return nil
}

func compareIdempotencyResult(want, got domain.IdempotencyResult) error {
	if want.SchemaVersion != got.SchemaVersion {
		return stateAssertError("SchemaVersion want=%d got=%d", want.SchemaVersion, got.SchemaVersion)
	}
	if want.ClientID != got.ClientID {
		return stateAssertError("ClientID want=%q got=%q", want.ClientID, got.ClientID)
	}
	if want.Key != got.Key {
		return stateAssertError("Key want=%q got=%q", want.Key, got.Key)
	}
	if want.Scope != got.Scope {
		return stateAssertError("Scope want=%s got=%s", want.Scope, got.Scope)
	}
	if want.RequestHash != got.RequestHash {
		return stateAssertError("RequestHash want=%x got=%x", want.RequestHash, got.RequestHash)
	}
	if want.ExecutionStatus != got.ExecutionStatus {
		return stateAssertError("ExecutionStatus want=%s got=%s", want.ExecutionStatus, got.ExecutionStatus)
	}
	if want.OrderID != got.OrderID {
		return stateAssertError("OrderID want=%d got=%d", want.OrderID, got.OrderID)
	}
	if want.OriginalResponseSummary != got.OriginalResponseSummary {
		return stateAssertError("OriginalResponseSummary want=%+v got=%+v",
			want.OriginalResponseSummary, got.OriginalResponseSummary)
	}
	if len(want.MatchesSummary) != len(got.MatchesSummary) {
		return stateAssertError("MatchesSummary len want=%d got=%d",
			len(want.MatchesSummary), len(got.MatchesSummary))
	}
	for i := range want.MatchesSummary {
		if want.MatchesSummary[i] != got.MatchesSummary[i] {
			return stateAssertError("MatchesSummary[%d] want=%+v got=%+v",
				i, want.MatchesSummary[i], got.MatchesSummary[i])
		}
	}
	if want.WALSequence != got.WALSequence {
		return stateAssertError("WALSequence want=%d got=%d", want.WALSequence, got.WALSequence)
	}
	if want.EventSequenceStart != got.EventSequenceStart ||
		want.EventSequenceEnd != got.EventSequenceEnd {
		return stateAssertError("EventSequence range want=%d..%d got=%d..%d",
			want.EventSequenceStart, want.EventSequenceEnd,
			got.EventSequenceStart, got.EventSequenceEnd)
	}
	if want.CommandSequence != got.CommandSequence {
		return stateAssertError("CommandSequence want=%d got=%d", want.CommandSequence, got.CommandSequence)
	}
	if want.CreatedAt != got.CreatedAt {
		return stateAssertError("CreatedAt want=%d got=%d", want.CreatedAt, got.CreatedAt)
	}
	if (want.ExpiresAt == nil) != (got.ExpiresAt == nil) {
		return stateAssertError("ExpiresAt nil presence want=%v got=%v",
			want.ExpiresAt != nil, got.ExpiresAt != nil)
	}
	if want.ExpiresAt != nil && *want.ExpiresAt != *got.ExpiresAt {
		return stateAssertError("ExpiresAt want=%d got=%d", *want.ExpiresAt, *got.ExpiresAt)
	}
	if want.RetentionPolicy != got.RetentionPolicy {
		return stateAssertError("RetentionPolicy want=%q got=%q", want.RetentionPolicy, got.RetentionPolicy)
	}
	return nil
}

// checkNoRematch verifies that recovery of the same committed state did not
// re-run matching: historical trade count set/content are identical, no new
// TradeIDs appear, trade-related order fields and sequence cursors are
// unchanged, and NextTradeID is unchanged.
func checkNoRematch(want, got *domain.StateStore) error {
	if err := checkStateGraph(want); err != nil {
		return stateAssertError("no-rematch want graph invalid: %v", err)
	}
	if err := checkStateGraph(got); err != nil {
		return stateAssertError("no-rematch got graph invalid: %v", err)
	}
	if len(got.Trades) != len(want.Trades) {
		return stateAssertError("no-rematch trade count changed want=%d got=%d",
			len(want.Trades), len(got.Trades))
	}
	for id, wantTrade := range want.Trades {
		gotTrade, ok := got.Trades[id]
		if !ok {
			return stateAssertError("no-rematch historical trade %d missing", id)
		}
		if err := compareTradeFields(wantTrade, gotTrade); err != nil {
			return stateAssertError("no-rematch trade %d changed: %v", id, err)
		}
	}
	if got.NextTradeID != want.NextTradeID {
		return stateAssertError("no-rematch NextTradeID changed want=%d got=%d",
			want.NextTradeID, got.NextTradeID)
	}
	if got.LastAppliedEventSeq != want.LastAppliedEventSeq ||
		got.LastAppliedWALSequence != want.LastAppliedWALSequence ||
		got.LastAppliedCommandSequence != want.LastAppliedCommandSequence {
		return stateAssertError("no-rematch sequence cursors changed: want=(%d,%d,%d) got=(%d,%d,%d)",
			want.LastAppliedEventSeq, want.LastAppliedWALSequence, want.LastAppliedCommandSequence,
			got.LastAppliedEventSeq, got.LastAppliedWALSequence, got.LastAppliedCommandSequence)
	}
	if len(got.Orders) != len(want.Orders) {
		return stateAssertError("no-rematch order count changed want=%d got=%d",
			len(want.Orders), len(got.Orders))
	}
	for id, wantOrder := range want.Orders {
		gotOrder, ok := got.Orders[id]
		if !ok {
			return stateAssertError("no-rematch historical order %d missing", id)
		}
		if err := compareOrderFields(wantOrder, gotOrder); err != nil {
			return stateAssertError("no-rematch order %d changed: %v", id, err)
		}
	}
	return nil
}

func assertStateGraph(t *testing.T, state *domain.StateStore) {
	t.Helper()
	if err := checkStateGraph(state); err != nil {
		t.Fatal(err)
	}
}

func assertStateEqual(t *testing.T, want, got *domain.StateStore) {
	t.Helper()
	if err := checkStateEqual(want, got); err != nil {
		t.Fatal(err)
	}
}

func assertNoRematch(t *testing.T, want, got *domain.StateStore) {
	t.Helper()
	if err := checkNoRematch(want, got); err != nil {
		t.Fatal(err)
	}
}

func snapshotStateForAssertion(t *testing.T, eng *Engine) *domain.StateStore {
	t.Helper()
	state := eng.StateSnapshot()
	if state == nil {
		t.Fatal("nil StateSnapshot")
	}
	return state
}

// buildStateForAssertion creates a rich state with multiple price levels,
// multiple orders on one level, partial/filled/canceled orders, two trades, and
// idempotency records for limit/market/cancel.
func buildStateForAssertion(t *testing.T) *domain.StateStore {
	t.Helper()
	path := testWALPath(t)
	eng := openTestEngine(t, path)
	defer closeTestEngine(t, eng)

	// id1: ask 10 @ 10000 (keyed)
	testSubmit(t, eng, testWithIdem(testLimitCmd(false, "10000", "10"), "limit-key", "client-a"))
	// id2: ask 10 @ 11000 (will be partially filled)
	testSubmit(t, eng, testLimitCmd(false, "11000", "10"))
	// id3: ask 5 @ 12000 (second ask level)
	testSubmit(t, eng, testLimitCmd(false, "12000", "5"))
	// id4: bid 20 @ 9000
	testSubmit(t, eng, testLimitCmd(true, "9000", "20"))
	// id5 & id6: two bids @ 8000 (same level FIFO)
	testSubmit(t, eng, testLimitCmd(true, "8000", "5"))
	testSubmit(t, eng, testLimitCmd(true, "8000", "6"))
	// id7: market buy 12 (keyed) -> trade1 maker id1 size10, trade2 maker id2 size2
	testSubmit(t, eng, testWithIdem(testMarketCmd(true, "12"), "market-key", "client-m"))
	// cancel id6 (keyed)
	testSubmit(t, eng, testWithIdem(testCancelCmd(6), "cancel-key", "client-c"))
	// id8: bid 2 @ 8000 (same level with id5 to test Limit.Orders ordering)
	testSubmit(t, eng, testLimitCmd(true, "8000", "2"))

	state := snapshotStateForAssertion(t, eng)
	if len(state.Orders) != 8 || len(state.Trades) != 2 || len(state.IdempotencyIndex) != 3 {
		t.Fatalf("test fixture counts: orders=%d trades=%d idem=%d",
			len(state.Orders), len(state.Trades), len(state.IdempotencyIndex))
	}
	return state
}

func TestStateAssertionHelpersValidAndDetectMutations(t *testing.T) {
	base := buildStateForAssertion(t)
	assertStateGraph(t, base)
	assertStateEqual(t, base, base.Clone())

	mutations := []struct {
		name string
		want string
		edit func(*domain.StateStore)
	}{
		{
			name: "market_specs",
			want: "MarketSpecs",
			edit: func(s *domain.StateStore) {
				spec := s.MarketSpecs["ETH"]
				spec.TickSize++
				s.MarketSpecs["ETH"] = spec
			},
		},
		{
			name: "order_status",
			want: "Status",
			edit: func(s *domain.StateStore) {
				s.Orders[2].Status = domain.StatusCanceled
			},
		},
		{
			name: "order_limit_pointer_identity",
			want: "Limit",
			edit: func(s *domain.StateStore) {
				order := *s.Orders[2]
				other := order
				other.Limit = &domain.Limit{
					Price:       order.Price,
					Side:        order.Side,
					Orders:      []*domain.Order{&other},
					TotalVolume: order.RemainingSize,
				}
				s.Orders[2] = &other
			},
		},
		{
			name: "limit_orders_pointer_identity",
			want: "pointer",
			edit: func(s *domain.StateStore) {
				book := s.Orderbooks["ETH"]
				limit := book.Bids[1] // price 8000
				orderCopy := *limit.Orders[0]
				orderCopy.Limit = limit
				limit.Orders[0] = &orderCopy
			},
		},
		{
			name: "ask_index_pointer",
			want: "index pointer mismatch",
			edit: func(s *domain.StateStore) {
				book := s.Orderbooks["ETH"]
				limit := book.Asks[0]
				book.AskLimits[limit.Price] = &domain.Limit{
					Price: limit.Price, Side: limit.Side, TotalVolume: limit.TotalVolume,
				}
			},
		},
		{
			name: "price_order_swapped",
			want: "ascending",
			edit: func(s *domain.StateStore) {
				book := s.Orderbooks["ETH"]
				book.Asks[0], book.Asks[1] = book.Asks[1], book.Asks[0]
			},
		},
		{
			name: "limit_total_volume",
			want: "TotalVolume",
			edit: func(s *domain.StateStore) {
				s.Orderbooks["ETH"].Bids[0].TotalVolume++
			},
		},
		{
			name: "limit_order_fifo_order",
			want: "PlacementSeq",
			edit: func(s *domain.StateStore) {
				limit := s.Orderbooks["ETH"].Bids[1] // price 8000, two orders
				limit.Orders[0], limit.Orders[1] = limit.Orders[1], limit.Orders[0]
			},
		},
		{
			name: "order_filled_vs_trade_ledger",
			want: "trade ledger",
			edit: func(s *domain.StateStore) {
				s.Orders[2].FilledSize++
				s.Orders[2].RemainingSize--
			},
		},
		{
			name: "trade_field",
			want: "Timestamp",
			edit: func(s *domain.StateStore) {
				s.Trades[1].Timestamp++
			},
		},
		{
			name: "next_order_id",
			want: "NextOrderID",
			edit: func(s *domain.StateStore) {
				s.NextOrderID++
			},
		},
		{
			name: "next_trade_id",
			want: "NextTradeID",
			edit: func(s *domain.StateStore) {
				s.NextTradeID++
			},
		},
		{
			name: "last_event_seq",
			want: "LastAppliedEventSeq",
			edit: func(s *domain.StateStore) {
				s.LastAppliedEventSeq++
			},
		},
		{
			name: "placement_seq_cursor",
			want: "LastPlacementSeq",
			edit: func(s *domain.StateStore) {
				s.LastPlacementSeq++
			},
		},
		{
			name: "idempotency_request_hash",
			want: "RequestHash",
			edit: func(s *domain.StateStore) {
				key := domain.IdempotencyIndexKey{ClientID: "client-a", Scope: domain.ScopePlaceLimit, Key: "limit-key"}
				res := s.IdempotencyIndex[key]
				res.RequestHash[0] ^= 0xff
				s.IdempotencyIndex[key] = res
			},
		},
		{
			name: "idempotency_original_response",
			want: "OriginalResponseSummary",
			edit: func(s *domain.StateStore) {
				key := domain.IdempotencyIndexKey{ClientID: "client-m", Scope: domain.ScopePlaceMarket, Key: "market-key"}
				res := s.IdempotencyIndex[key]
				res.OriginalResponseSummary.Message = "changed"
				s.IdempotencyIndex[key] = res
			},
		},
		{
			name: "idempotency_matches_summary",
			want: "MatchesSummary",
			edit: func(s *domain.StateStore) {
				key := domain.IdempotencyIndexKey{ClientID: "client-m", Scope: domain.ScopePlaceMarket, Key: "market-key"}
				res := s.IdempotencyIndex[key]
				res.MatchesSummary[0].Size++
				s.IdempotencyIndex[key] = res
			},
		},
		{
			name: "idempotency_expiry",
			want: "ExpiresAt",
			edit: func(s *domain.StateStore) {
				key := domain.IdempotencyIndexKey{ClientID: "client-c", Scope: domain.ScopeCancel, Key: "cancel-key"}
				res := s.IdempotencyIndex[key]
				expiry := int64(123456)
				res.ExpiresAt = &expiry
				s.IdempotencyIndex[key] = res
			},
		},
	}

	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			mutated := base.Clone()
			tc.edit(mutated)
			err := checkStateEqual(base, mutated)
			if err == nil {
				t.Fatalf("checkStateEqual did not detect mutation %q", tc.name)
			}
			// Some semantic mutations should also be caught by the independent
			// object-graph checker, not only by the equality comparison.
			if tc.name == "limit_total_volume" || tc.name == "limit_order_fifo_order" ||
				tc.name == "order_filled_vs_trade_ledger" || tc.name == "limit_orders_pointer_identity" {
				if graphErr := checkStateGraph(mutated); graphErr == nil {
					t.Fatalf("checkStateGraph did not detect graph mutation %q", tc.name)
				}
			}
			_ = tc.want
		})
	}
}

func TestNoRematchAssertionValidAndDetectsChanges(t *testing.T) {
	base := buildStateForAssertion(t)
	if err := checkNoRematch(base, base.Clone()); err != nil {
		t.Fatalf("baseline no-rematch check failed: %v", err)
	}

	mutations := []struct {
		name string
		edit func(*domain.StateStore)
	}{
		{
			name: "extra_trade",
			edit: func(s *domain.StateStore) {
				extra := *s.Trades[2]
				extra.TradeID = 3
				extra.EventSequence = s.LastAppliedEventSeq
				s.Trades[3] = &extra
			},
		},
		{
			name: "trade_content_changed",
			edit: func(s *domain.StateStore) {
				s.Trades[1].Price++
			},
		},
		{
			name: "trade_id_missing",
			edit: func(s *domain.StateStore) {
				delete(s.Trades, 1)
			},
		},
		{
			name: "next_trade_id_changed",
			edit: func(s *domain.StateStore) {
				s.NextTradeID++
			},
		},
		{
			name: "event_cursor_changed",
			edit: func(s *domain.StateStore) {
				s.LastAppliedEventSeq++
			},
		},
		{
			name: "historical_order_changed",
			edit: func(s *domain.StateStore) {
				s.Orders[2].Version++
			},
		},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			mutated := base.Clone()
			tc.edit(mutated)
			if err := checkNoRematch(base, mutated); err == nil {
				t.Fatalf("checkNoRematch did not detect %q", tc.name)
			}
		})
	}
}
