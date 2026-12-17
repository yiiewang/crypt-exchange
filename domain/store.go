package domain

import (
	"fmt"
	"math"
)

// IdempotencyIndexKey is the unique key of the persisted idempotency index.
type IdempotencyIndexKey struct {
	ClientID string
	Scope    IdempotencyScope
	Key      string
}

// StateStore is an independent, cloneable state container. It owns orders,
// trades, per-market orderbook projections, ID/sequence cursors, and the
// idempotency index. ApplyBatch never mutates the receiver.
type StateStore struct {
	MarketSpecs map[string]MarketSpec
	Orderbooks  map[string]*Orderbook
	Orders      map[uint64]*Order
	Trades      map[uint64]*Trade

	IdempotencyIndex map[IdempotencyIndexKey]IdempotencyResult

	LastAppliedEventSeq        uint64
	LastAppliedWALSequence     uint64
	LastAppliedCommandSequence uint64
	NextOrderID                uint64
	NextTradeID                uint64
	LastPlacementSeq           uint64
}

// NewStateStore creates an empty state store with optional market specs.
// Multiple spec maps are merged; duplicate keys use the later value.
func NewStateStore(marketSpecs ...map[string]MarketSpec) *StateStore {
	s := &StateStore{
		MarketSpecs:      make(map[string]MarketSpec),
		Orderbooks:       make(map[string]*Orderbook),
		Orders:           make(map[uint64]*Order),
		Trades:           make(map[uint64]*Trade),
		IdempotencyIndex: make(map[IdempotencyIndexKey]IdempotencyResult),
		NextOrderID:      1,
		NextTradeID:      1,
	}
	for _, specs := range marketSpecs {
		for market, spec := range specs {
			s.MarketSpecs[market] = spec
			if _, ok := s.Orderbooks[market]; !ok {
				s.Orderbooks[market] = newOrderbook(market)
			}
		}
	}
	return s
}

func newOrderbook(market string) *Orderbook {
	return &Orderbook{
		Market:    market,
		Asks:      []*Limit{},
		Bids:      []*Limit{},
		AskLimits: make(map[PriceTicks]*Limit),
		BidLimits: make(map[PriceTicks]*Limit),
	}
}

func (s *StateStore) marketSpec(market string) (MarketSpec, error) {
	if s == nil {
		return MarketSpec{}, fmt.Errorf("%w: nil state store", ErrInvalidState)
	}
	if market == "" {
		return MarketSpec{}, fmt.Errorf("%w: empty market", ErrMarketNotFound)
	}
	spec, ok := s.MarketSpecs[market]
	if !ok {
		return MarketSpec{}, fmt.Errorf("%w: %s", ErrMarketNotFound, market)
	}
	if err := spec.Validate(); err != nil {
		return MarketSpec{}, err
	}
	return spec, nil
}

func (s *StateStore) bookForMarket(market string) (*Orderbook, error) {
	if s == nil {
		return nil, fmt.Errorf("%w: nil state store", ErrInvalidState)
	}
	book, ok := s.Orderbooks[market]
	if !ok || book == nil {
		return nil, fmt.Errorf("%w: %s", ErrMarketNotFound, market)
	}
	if book.Market != market {
		return nil, fmt.Errorf("%w: book market mismatch for %s", ErrInvalidBookIndex, market)
	}
	return book, nil
}

// Clone returns a deep, independent copy of the state store.
func (s *StateStore) Clone() *StateStore {
	if s == nil {
		return nil
	}
	c := &StateStore{
		MarketSpecs:                make(map[string]MarketSpec, len(s.MarketSpecs)),
		Orderbooks:                 make(map[string]*Orderbook, len(s.Orderbooks)),
		Orders:                     make(map[uint64]*Order, len(s.Orders)),
		Trades:                     make(map[uint64]*Trade, len(s.Trades)),
		IdempotencyIndex:           make(map[IdempotencyIndexKey]IdempotencyResult, len(s.IdempotencyIndex)),
		LastAppliedEventSeq:        s.LastAppliedEventSeq,
		LastAppliedWALSequence:     s.LastAppliedWALSequence,
		LastAppliedCommandSequence: s.LastAppliedCommandSequence,
		NextOrderID:                s.NextOrderID,
		NextTradeID:                s.NextTradeID,
		LastPlacementSeq:           s.LastPlacementSeq,
	}
	for k, v := range s.MarketSpecs {
		c.MarketSpecs[k] = v
	}
	for id, o := range s.Orders {
		if o == nil {
			c.Orders[id] = nil
			continue
		}
		oc := *o
		oc.Limit = nil
		c.Orders[id] = &oc
	}
	for id, t := range s.Trades {
		if t == nil {
			c.Trades[id] = nil
			continue
		}
		tc := *t
		c.Trades[id] = &tc
	}

	limitClones := make(map[*Limit]*Limit)
	var cloneLimit func(old *Limit) *Limit
	cloneLimit = func(old *Limit) *Limit {
		if old == nil {
			return nil
		}
		if nl, ok := limitClones[old]; ok {
			return nl
		}
		nl := &Limit{
			Price:       old.Price,
			Side:        old.Side,
			TotalVolume: old.TotalVolume,
			Orders:      make([]*Order, 0, len(old.Orders)),
		}
		limitClones[old] = nl
		for _, oo := range old.Orders {
			if oo == nil {
				nl.Orders = append(nl.Orders, nil)
				continue
			}
			no := c.Orders[oo.OrderID]
			if no == nil {
				cp := *oo
				cp.Limit = nil
				no = &cp
			}
			nl.Orders = append(nl.Orders, no)
			no.Limit = nl
		}
		return nl
	}

	for market, book := range s.Orderbooks {
		if book == nil {
			c.Orderbooks[market] = nil
			continue
		}
		nb := &Orderbook{
			Market:    book.Market,
			Asks:      make([]*Limit, 0, len(book.Asks)),
			Bids:      make([]*Limit, 0, len(book.Bids)),
			AskLimits: make(map[PriceTicks]*Limit, len(book.AskLimits)),
			BidLimits: make(map[PriceTicks]*Limit, len(book.BidLimits)),
		}
		for _, l := range book.Asks {
			nb.Asks = append(nb.Asks, cloneLimit(l))
		}
		for _, l := range book.Bids {
			nb.Bids = append(nb.Bids, cloneLimit(l))
		}
		for price, l := range book.AskLimits {
			nb.AskLimits[price] = cloneLimit(l)
		}
		for price, l := range book.BidLimits {
			nb.BidLimits[price] = cloneLimit(l)
		}
		c.Orderbooks[market] = nb
	}

	for k, v := range s.IdempotencyIndex {
		c.IdempotencyIndex[k] = copyIdempotencyResult(v)
	}
	return c
}

func copyIdempotencyResult(v IdempotencyResult) IdempotencyResult {
	out := v
	if v.MatchesSummary != nil {
		out.MatchesSummary = append([]MatchSummary(nil), v.MatchesSummary...)
	}
	if v.ExpiresAt != nil {
		exp := *v.ExpiresAt
		out.ExpiresAt = &exp
	}
	return out
}

func checkedAddInt64(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, fmt.Errorf("%w: %d + %d", ErrOverflow, a, b)
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, fmt.Errorf("%w: %d + %d", ErrOverflow, a, b)
	}
	return a + b, nil
}

// checkedAddQty adds non-negative quantity units and reports Limit.TotalVolume
// overflow via ErrVolumeOverflow.
func checkedAddQty(a, b QtyUnits) (QtyUnits, error) {
	if a < 0 || b < 0 {
		return 0, fmt.Errorf("%w: %d + %d", ErrInvalidQuantity, a, b)
	}
	if b > QtyUnits(math.MaxInt64)-a {
		return 0, fmt.Errorf("%w: %d + %d", ErrVolumeOverflow, a, b)
	}
	return a + b, nil
}

// checkedSubQty subtracts a non-negative amount from non-negative volume and
// reports underflow via ErrVolumeUnderflow.
func checkedSubQty(a, b QtyUnits) (QtyUnits, error) {
	if a < 0 || b < 0 {
		return 0, fmt.Errorf("%w: %d - %d", ErrInvalidQuantity, a, b)
	}
	if b > a {
		return 0, fmt.Errorf("%w: %d - %d", ErrVolumeUnderflow, a, b)
	}
	return a - b, nil
}

func (b *Orderbook) limitSlice(side Side) []*Limit {
	if side == SideBid {
		return b.Bids
	}
	return b.Asks
}

func (b *Orderbook) setLimitSlice(side Side, limits []*Limit) {
	if side == SideBid {
		b.Bids = limits
	} else {
		b.Asks = limits
	}
}

func (b *Orderbook) limitMap(side Side) map[PriceTicks]*Limit {
	if side == SideBid {
		return b.BidLimits
	}
	return b.AskLimits
}

func (b *Orderbook) containsLimitPointer(side Side, l *Limit) int {
	count := 0
	for _, cur := range b.limitSlice(side) {
		if cur == l {
			count++
		}
	}
	return count
}

// insertLimit inserts a new price level into the canonical side order:
// Asks ascending by price, Bids descending by price.
func insertLimit(book *Orderbook, l *Limit) error {
	if book == nil || l == nil {
		return fmt.Errorf("%w: nil book or limit", ErrInvalidBookIndex)
	}
	if !l.Side.Valid() || l.Price <= 0 || len(l.Orders) != 0 || l.TotalVolume != 0 {
		return fmt.Errorf("%w: invalid new limit", ErrInvalidBookIndex)
	}
	limits := book.limitSlice(l.Side)
	m := book.limitMap(l.Side)
	if m == nil {
		return fmt.Errorf("%w: nil side map", ErrInvalidBookIndex)
	}
	if _, exists := m[l.Price]; exists {
		return fmt.Errorf("%w: price level %d already exists", ErrDuplicateBookIndex, l.Price)
	}
	// The same Limit pointer must never belong to both sides or twice to a side.
	if book.containsLimitPointer(l.Side.Opposite(), l) > 0 || book.containsLimitPointer(l.Side, l) > 0 {
		return fmt.Errorf("%w: limit pointer already indexed", ErrDuplicateBookIndex)
	}
	if opp := book.limitMap(l.Side.Opposite()); opp != nil {
		for _, other := range opp {
			if other == l {
				return fmt.Errorf("%w: limit pointer indexed on opposite side", ErrDuplicateBookIndex)
			}
		}
	}
	for _, existing := range limits {
		if existing == nil {
			return fmt.Errorf("%w: nil existing limit", ErrInvalidBookIndex)
		}
		if existing.Price == l.Price {
			return fmt.Errorf("%w: duplicate price in side slice", ErrDuplicateBookIndex)
		}
	}
	idx := len(limits)
	for i, existing := range limits {
		if l.Side == SideAsk {
			if l.Price < existing.Price {
				idx = i
				break
			}
		} else {
			if l.Price > existing.Price {
				idx = i
				break
			}
		}
	}
	limits = append(limits, nil)
	copy(limits[idx+1:], limits[idx:])
	limits[idx] = l
	book.setLimitSlice(l.Side, limits)
	m[l.Price] = l
	return nil
}

func removeLimit(book *Orderbook, l *Limit) error {
	if book == nil || l == nil {
		return fmt.Errorf("%w: nil book or limit", ErrInvalidBookIndex)
	}
	if !l.Side.Valid() {
		return fmt.Errorf("%w: invalid limit side", ErrInvalidBookIndex)
	}
	limits := book.limitSlice(l.Side)
	m := book.limitMap(l.Side)
	if m == nil {
		return fmt.Errorf("%w: nil side map", ErrInvalidBookIndex)
	}
	idx := -1
	for i, cur := range limits {
		if cur == l {
			if idx >= 0 {
				return fmt.Errorf("%w: duplicate limit pointer", ErrDuplicateBookIndex)
			}
			idx = i
		}
	}
	if idx < 0 {
		return fmt.Errorf("%w: limit not in side slice", ErrInvalidBookIndex)
	}
	if m[l.Price] != l {
		return fmt.Errorf("%w: limit map mismatch", ErrInvalidBookIndex)
	}
	limits = append(limits[:idx], limits[idx+1:]...)
	book.setLimitSlice(l.Side, limits)
	delete(m, l.Price)
	return nil
}

func insertOrderIntoLimit(l *Limit, o *Order) error {
	if l == nil || o == nil {
		return fmt.Errorf("%w: nil limit or order", ErrInvalidBookIndex)
	}
	if o.PlacementSeq == 0 {
		return fmt.Errorf("%w: zero placement sequence", ErrInvalidBookIndex)
	}
	for _, existing := range l.Orders {
		if existing == nil {
			return fmt.Errorf("%w: nil order in limit", ErrInvalidBookIndex)
		}
		if existing == o {
			return fmt.Errorf("%w: duplicate order pointer in limit", ErrDuplicateBookIndex)
		}
		if existing.PlacementSeq == o.PlacementSeq {
			return fmt.Errorf("%w: placement sequence %d already used", ErrDuplicatePlacement, o.PlacementSeq)
		}
	}
	idx := len(l.Orders)
	for i, existing := range l.Orders {
		if o.PlacementSeq < existing.PlacementSeq {
			idx = i
			break
		}
	}
	l.Orders = append(l.Orders, nil)
	copy(l.Orders[idx+1:], l.Orders[idx:])
	l.Orders[idx] = o
	o.Limit = l
	return nil
}

func removeOrderFromLimit(l *Limit, o *Order) error {
	if l == nil || o == nil {
		return fmt.Errorf("%w: nil limit or order", ErrInvalidBookIndex)
	}
	idx := -1
	for i, existing := range l.Orders {
		if existing == o {
			if idx >= 0 {
				return fmt.Errorf("%w: duplicate order pointer in limit", ErrDuplicateBookIndex)
			}
			idx = i
		}
	}
	if idx < 0 {
		return fmt.Errorf("%w: order %d not in limit %d", ErrInvalidBookIndex, o.OrderID, l.Price)
	}
	l.Orders = append(l.Orders[:idx], l.Orders[idx+1:]...)
	return nil
}

func (s *StateStore) validateLimitMembership(o *Order) error {
	if o == nil {
		return fmt.Errorf("%w: nil order", ErrInvalidBookIndex)
	}
	if o.Limit == nil {
		if o.Status == StatusOpen || (o.Status == StatusPartiallyFilled && o.OrderType == OrderTypeLimit) {
			return fmt.Errorf("%w: active limit order %d has nil Limit", ErrInvalidBookIndex, o.OrderID)
		}
		return nil
	}
	if o.Status != StatusOpen && o.Status != StatusPartiallyFilled {
		return fmt.Errorf("%w: non-active order %d has Limit", ErrInvalidBookIndex, o.OrderID)
	}
	if o.OrderType != OrderTypeLimit {
		return fmt.Errorf("%w: non-limit order %d in book", ErrInvalidBookIndex, o.OrderID)
	}
	book, err := s.bookForMarket(o.Market)
	if err != nil {
		return err
	}
	l := o.Limit
	if l.Price != o.Price || l.Side != o.Side {
		return fmt.Errorf("%w: order/limit price or side mismatch for %d", ErrInvalidBookIndex, o.OrderID)
	}
	m := book.limitMap(o.Side)
	if m == nil || m[l.Price] != l {
		return fmt.Errorf("%w: order %d limit not indexed in side map", ErrInvalidBookIndex, o.OrderID)
	}
	refCount := book.containsLimitPointer(o.Side, l)
	if refCount == 0 {
		return fmt.Errorf("%w: order %d limit not referenced by side slice", ErrInvalidBookIndex, o.OrderID)
	}
	if refCount > 1 {
		return fmt.Errorf("%w: order %d limit referenced %d times in side slice", ErrDuplicateBookIndex, o.OrderID, refCount)
	}
	if book.containsLimitPointer(o.Side.Opposite(), l) != 0 {
		return fmt.Errorf("%w: limit referenced on opposite side", ErrInvalidBookIndex)
	}
	if opp := book.limitMap(o.Side.Opposite()); opp != nil {
		for _, other := range opp {
			if other == l {
				return fmt.Errorf("%w: limit indexed on opposite side", ErrInvalidBookIndex)
			}
		}
	}
	count := 0
	for _, oo := range l.Orders {
		if oo == o {
			count++
		}
	}
	if count == 0 {
		return fmt.Errorf("%w: order %d not in limit %d.Orders", ErrInvalidBookIndex, o.OrderID, l.Price)
	}
	if count > 1 {
		return fmt.Errorf("%w: duplicate order reference for %d", ErrDuplicateBookIndex, o.OrderID)
	}
	return nil
}

// LookupIdempotency returns a deep copy of a stored idempotency result.
// It is a read-only lookup and never mutates the state store. A missing key or
// empty key returns (zero, false).
func (s *StateStore) LookupIdempotency(clientID string, scope IdempotencyScope, key string) (IdempotencyResult, bool) {
	if s == nil || key == "" || s.IdempotencyIndex == nil {
		return IdempotencyResult{}, false
	}
	res, ok := s.IdempotencyIndex[IdempotencyIndexKey{ClientID: clientID, Scope: scope, Key: key}]
	if !ok {
		return IdempotencyResult{}, false
	}
	return copyIdempotencyResult(res), true
}

// ValidateInvariants validates all orders, the trade ledger, both book
// projections, sequence/allocation cursors, and the idempotency index.
func (s *StateStore) ValidateInvariants() error {
	return s.validateInvariants()
}

func (s *StateStore) validateInvariants() error {
	if s == nil {
		return fmt.Errorf("%w: nil state store", ErrInvalidState)
	}
	if s.MarketSpecs == nil {
		return fmt.Errorf("%w: nil market specs", ErrInvalidState)
	}
	if s.Orderbooks == nil || s.Orders == nil || s.Trades == nil || s.IdempotencyIndex == nil {
		return fmt.Errorf("%w: nil state maps", ErrInvalidState)
	}
	if s.NextOrderID == 0 || s.NextTradeID == 0 {
		return fmt.Errorf("%w: invalid ID allocators", ErrInvalidState)
	}
	for market, spec := range s.MarketSpecs {
		if market == "" {
			return fmt.Errorf("%w: empty market key", ErrInvalidState)
		}
		if err := spec.Validate(); err != nil {
			return fmt.Errorf("%w: market %s: %v", ErrInvalidState, market, err)
		}
		if _, ok := s.Orderbooks[market]; !ok {
			return fmt.Errorf("%w: missing orderbook for %s", ErrInvalidState, market)
		}
	}
	for market := range s.Orderbooks {
		if _, ok := s.MarketSpecs[market]; !ok {
			return fmt.Errorf("%w: %s", ErrMarketNotFound, market)
		}
	}

	var maxTradeID uint64
	tradeSums := make(map[uint64]QtyUnits)
	for id, t := range s.Trades {
		if t == nil {
			return fmt.Errorf("%w: nil trade %d", ErrInvalidState, id)
		}
		if id == 0 || id != t.TradeID {
			return fmt.Errorf("%w: trade map/id mismatch %d", ErrInvalidState, id)
		}
		if t.TradeID > maxTradeID {
			maxTradeID = t.TradeID
		}
		spec, err := s.marketSpec(t.Market)
		if err != nil {
			return err
		}
		if t.TakerOrderID == 0 || t.MakerOrderID == 0 || t.TakerOrderID == t.MakerOrderID {
			return fmt.Errorf("%w: invalid trade order ids", ErrTradeValidation)
		}
		taker, ok := s.Orders[t.TakerOrderID]
		if !ok {
			return fmt.Errorf("%w: taker %d", ErrOrderNotFound, t.TakerOrderID)
		}
		maker, ok := s.Orders[t.MakerOrderID]
		if !ok {
			return fmt.Errorf("%w: maker %d", ErrOrderNotFound, t.MakerOrderID)
		}
		if taker.Market != t.Market || maker.Market != t.Market {
			return fmt.Errorf("%w: trade market mismatch", ErrTradeValidation)
		}
		if !t.TakerSide.Valid() || !t.MakerSide.Valid() || t.TakerSide == t.MakerSide {
			return fmt.Errorf("%w: invalid trade sides", ErrTradeValidation)
		}
		if taker.Side != t.TakerSide || maker.Side != t.MakerSide || taker.Side == maker.Side {
			return fmt.Errorf("%w: trade side/order mismatch", ErrTradeValidation)
		}
		if err := spec.validatePrice(t.Price); err != nil {
			return fmt.Errorf("%w: trade %d price: %v", ErrTradeValidation, t.TradeID, err)
		}
		if maker.Price != t.Price {
			return fmt.Errorf("%w: trade price must equal maker price", ErrTradeValidation)
		}
		if err := spec.validateQty(t.Size); err != nil {
			return fmt.Errorf("%w: trade %d size: %v", ErrTradeValidation, t.TradeID, err)
		}
		if t.EventSequence == 0 || t.EventSequence > s.LastAppliedEventSeq {
			return fmt.Errorf("%w: trade event sequence", ErrInvalidSequence)
		}
		if t.TakerVersionBefore == 0 || t.MakerVersionBefore == 0 ||
			t.TakerVersionBefore > taker.Version || t.MakerVersionBefore > maker.Version {
			return fmt.Errorf("%w: trade version precondition mismatch", ErrTradeValidation)
		}
		if t.CommandSequence > s.LastAppliedCommandSequence {
			return fmt.Errorf("%w: trade command sequence", ErrInvalidSequence)
		}
		for _, oid := range []uint64{t.TakerOrderID, t.MakerOrderID} {
			sum, err := checkedAddInt64(int64(tradeSums[oid]), int64(t.Size))
			if err != nil {
				return fmt.Errorf("%w: trade sum overflow for order %d", ErrConservation, oid)
			}
			tradeSums[oid] = QtyUnits(sum)
		}
	}

	seenPlacement := make(map[uint64]uint64)
	var maxOrderID uint64
	var maxPlacement uint64
	for id, o := range s.Orders {
		if o == nil {
			return fmt.Errorf("%w: nil order %d", ErrInvalidState, id)
		}
		if id == 0 || id != o.OrderID {
			return fmt.Errorf("%w: order map/id mismatch %d", ErrInvalidState, id)
		}
		if o.OrderID > maxOrderID {
			maxOrderID = o.OrderID
		}
		spec, err := s.marketSpec(o.Market)
		if err != nil {
			return err
		}
		if !o.Side.Valid() {
			return fmt.Errorf("%w: invalid side for order %d", ErrInvalidState, o.OrderID)
		}
		if !o.OrderType.Valid() {
			return fmt.Errorf("%w: invalid type for order %d", ErrInvalidState, o.OrderID)
		}
		if o.OriginalSize <= 0 {
			return fmt.Errorf("%w: order %d OriginalSize", ErrInvalidQuantity, o.OrderID)
		}
		if err := spec.validateQty(o.OriginalSize); err != nil {
			return fmt.Errorf("%w: order %d original size: %v", ErrInvalidQuantity, o.OrderID, err)
		}
		if o.FilledSize < 0 || o.RemainingSize < 0 || o.CanceledSize < 0 {
			return fmt.Errorf("%w: order %d negative quantity", ErrConservation, o.OrderID)
		}
		switch o.OrderType {
		case OrderTypeLimit:
			if err := spec.validatePrice(o.Price); err != nil {
				return fmt.Errorf("%w: order %d price: %v", ErrInvalidPrice, o.OrderID, err)
			}
		case OrderTypeMarket:
			if o.Price != 0 {
				return fmt.Errorf("%w: market order %d must have zero price", ErrInvalidPrice, o.OrderID)
			}
		}
		if !o.Status.Valid() {
			return fmt.Errorf("%w: order %d invalid status", ErrInvalidState, o.OrderID)
		}
		if o.Version == 0 {
			return fmt.Errorf("%w: order %d zero version", ErrInvalidState, o.OrderID)
		}
		switch o.Status {
		case StatusNew:
			if o.Version != 1 || o.FilledSize != 0 || o.RemainingSize != o.OriginalSize || o.CanceledSize != 0 || o.Limit != nil || o.PlacementSeq != 0 {
				return fmt.Errorf("%w: invalid NEW order %d", ErrConservation, o.OrderID)
			}
		case StatusOpen:
			if o.OrderType != OrderTypeLimit || o.FilledSize != 0 || o.RemainingSize != o.OriginalSize || o.CanceledSize != 0 || o.PlacementSeq == 0 {
				return fmt.Errorf("%w: invalid OPEN order %d", ErrConservation, o.OrderID)
			}
		case StatusPartiallyFilled:
			if o.FilledSize <= 0 || o.RemainingSize <= 0 || o.CanceledSize != 0 {
				return fmt.Errorf("%w: invalid PARTIALLY_FILLED order %d", ErrConservation, o.OrderID)
			}
			sum, err := checkedAddInt64(int64(o.FilledSize), int64(o.RemainingSize))
			if err != nil || QtyUnits(sum) != o.OriginalSize {
				return fmt.Errorf("%w: order %d conservation", ErrConservation, o.OrderID)
			}
			if err := spec.validateQty(o.RemainingSize); err != nil {
				return fmt.Errorf("%w: order %d remaining size: %v", ErrInvalidQuantity, o.OrderID, err)
			}
			if o.OrderType == OrderTypeLimit && o.PlacementSeq == 0 {
				return fmt.Errorf("%w: partial limit order %d missing placement seq", ErrInvalidBookIndex, o.OrderID)
			}
		case StatusFilled:
			if o.FilledSize != o.OriginalSize || o.RemainingSize != 0 || o.CanceledSize != 0 {
				return fmt.Errorf("%w: invalid FILLED order %d", ErrConservation, o.OrderID)
			}
		case StatusCanceled:
			if o.OrderType != OrderTypeLimit || o.RemainingSize != 0 || o.CanceledSize <= 0 || o.PlacementSeq == 0 {
				return fmt.Errorf("%w: invalid CANCELED order %d", ErrConservation, o.OrderID)
			}
			sum, err := checkedAddInt64(int64(o.FilledSize), int64(o.CanceledSize))
			if err != nil || QtyUnits(sum) != o.OriginalSize {
				return fmt.Errorf("%w: order %d conservation", ErrConservation, o.OrderID)
			}
		case StatusRejected:
			if o.Version != 1 || o.FilledSize != 0 || o.RemainingSize != 0 || o.CanceledSize != 0 || o.PlacementSeq != 0 || o.Limit != nil {
				return fmt.Errorf("%w: invalid REJECTED order %d", ErrConservation, o.OrderID)
			}
		}
		if o.Limit != nil || o.Status == StatusOpen || (o.Status == StatusPartiallyFilled && o.OrderType == OrderTypeLimit) {
			if err := s.validateLimitMembership(o); err != nil {
				return err
			}
		}
		if o.Limit != nil && o.OrderType != OrderTypeLimit {
			return fmt.Errorf("%w: non-limit order %d in book", ErrInvalidBookIndex, o.OrderID)
		}
		if o.PlacementSeq > 0 {
			if o.Status == StatusNew || o.Status == StatusRejected {
				return fmt.Errorf("%w: unopened order %d has placement seq", ErrInvalidBookIndex, o.OrderID)
			}
			if prev, exists := seenPlacement[o.PlacementSeq]; exists {
				return fmt.Errorf("%w: placement seq %d used by %d and %d", ErrDuplicatePlacement, o.PlacementSeq, prev, o.OrderID)
			}
			seenPlacement[o.PlacementSeq] = o.OrderID
			if o.PlacementSeq > maxPlacement {
				maxPlacement = o.PlacementSeq
			}
			if o.PlacementSeq > s.LastPlacementSeq {
				return fmt.Errorf("%w: placement seq %d exceeds cursor %d", ErrInvalidBookIndex, o.PlacementSeq, s.LastPlacementSeq)
			}
		}
		if o.LastEventSeq > s.LastAppliedEventSeq {
			return fmt.Errorf("%w: order %d last event seq", ErrInvalidSequence, o.OrderID)
		}
		sum := tradeSums[o.OrderID]
		if o.FilledSize != sum {
			return fmt.Errorf("%w: order %d FilledSize=%d trade sum=%d", ErrConservation, o.OrderID, o.FilledSize, sum)
		}
	}
	if maxPlacement != s.LastPlacementSeq {
		return fmt.Errorf("%w: LastPlacementSeq=%d max placement=%d", ErrInvalidBookIndex, s.LastPlacementSeq, maxPlacement)
	}
	if maxOrderID >= s.NextOrderID {
		return fmt.Errorf("%w: NextOrderID=%d max order id=%d", ErrInvalidState, s.NextOrderID, maxOrderID)
	}
	if maxTradeID >= s.NextTradeID {
		return fmt.Errorf("%w: NextTradeID=%d max trade id=%d", ErrInvalidState, s.NextTradeID, maxTradeID)
	}

	for market, book := range s.Orderbooks {
		spec := s.MarketSpecs[market]
		if err := validateBookInvariants(book, market, s, spec); err != nil {
			return err
		}
	}

	for key, res := range s.IdempotencyIndex {
		if res.Key == "" || res.ClientID != key.ClientID || res.Scope != key.Scope || res.Key != key.Key {
			return fmt.Errorf("%w: index key mismatch", ErrInvalidIdempotency)
		}
		if res.SchemaVersion != SchemaVersionV1 || !res.Scope.Valid() || !res.ExecutionStatus.Valid() {
			return fmt.Errorf("%w: invalid schema/scope/status", ErrInvalidIdempotency)
		}
		if res.WALSequence == 0 || res.WALSequence > s.LastAppliedWALSequence ||
			res.CommandSequence == 0 || res.CommandSequence > s.LastAppliedCommandSequence ||
			res.EventSequenceStart == 0 || res.EventSequenceEnd < res.EventSequenceStart ||
			res.EventSequenceEnd > s.LastAppliedEventSeq {
			return fmt.Errorf("%w: sequence metadata mismatch", ErrInvalidIdempotency)
		}
		if res.OrderID != 0 {
			if _, ok := s.Orders[res.OrderID]; !ok {
				return fmt.Errorf("%w: idempotency order not found", ErrInvalidIdempotency)
			}
		}
		for _, m := range res.MatchesSummary {
			if m.MakerOrderID == 0 || m.Price <= 0 || m.Size <= 0 {
				return fmt.Errorf("%w: invalid match summary", ErrInvalidIdempotency)
			}
		}
	}
	return nil
}

func validateBookInvariants(book *Orderbook, market string, s *StateStore, spec MarketSpec) error {
	if book == nil {
		return fmt.Errorf("%w: nil orderbook %s", ErrInvalidState, market)
	}
	if book.Market != market {
		return fmt.Errorf("%w: book market mismatch", ErrInvalidBookIndex)
	}
	if book.AskLimits == nil || book.BidLimits == nil {
		return fmt.Errorf("%w: nil limit maps", ErrInvalidBookIndex)
	}
	seenLimits := make(map[*Limit]bool)
	validateSide := func(side Side, limits []*Limit, index map[PriceTicks]*Limit) error {
		seenPrices := make(map[PriceTicks]bool)
		sideLimits := make(map[*Limit]bool)
		for i, l := range limits {
			if l == nil {
				return fmt.Errorf("%w: nil limit in %s side", ErrInvalidBookIndex, side)
			}
			if seenLimits[l] {
				return fmt.Errorf("%w: limit pointer referenced more than once", ErrDuplicateBookIndex)
			}
			seenLimits[l] = true
			sideLimits[l] = true
			if l.Side != side {
				return fmt.Errorf("%w: limit side mismatch", ErrInvalidBookIndex)
			}
			if err := spec.validatePrice(l.Price); err != nil {
				return fmt.Errorf("%w: limit price: %v", ErrInvalidBookIndex, err)
			}
			if seenPrices[l.Price] {
				return fmt.Errorf("%w: duplicate price level %d", ErrDuplicateBookIndex, l.Price)
			}
			seenPrices[l.Price] = true
			if i > 0 {
				prev := limits[i-1]
				if side == SideAsk && l.Price <= prev.Price {
					return fmt.Errorf("%w: asks not strictly ascending", ErrInvalidBookIndex)
				}
				if side == SideBid && l.Price >= prev.Price {
					return fmt.Errorf("%w: bids not strictly descending", ErrInvalidBookIndex)
				}
			}
			if len(l.Orders) == 0 {
				return fmt.Errorf("%w: empty limit at %d", ErrInvalidBookIndex, l.Price)
			}
			if l.TotalVolume < 0 {
				return fmt.Errorf("%w: negative limit volume", ErrConservation)
			}
			if index[l.Price] != l {
				return fmt.Errorf("%w: limit map mismatch at %d", ErrInvalidBookIndex, l.Price)
			}
			var total QtyUnits
			seenOrders := make(map[*Order]bool)
			var prevSeq uint64
			for j, o := range l.Orders {
				if o == nil {
					return fmt.Errorf("%w: nil order in limit", ErrInvalidBookIndex)
				}
				if seenOrders[o] {
					return fmt.Errorf("%w: duplicate order %d in limit", ErrDuplicateBookIndex, o.OrderID)
				}
				seenOrders[o] = true
				if o.Limit != l {
					return fmt.Errorf("%w: order %d Limit pointer mismatch", ErrInvalidBookIndex, o.OrderID)
				}
				if o.Market != market || o.Side != side || o.Price != l.Price {
					return fmt.Errorf("%w: order %d book placement mismatch", ErrInvalidBookIndex, o.OrderID)
				}
				if o.OrderType != OrderTypeLimit {
					return fmt.Errorf("%w: market order %d in book", ErrInvalidBookIndex, o.OrderID)
				}
				if o.Status != StatusOpen && o.Status != StatusPartiallyFilled {
					return fmt.Errorf("%w: order %d invalid status in book", ErrIllegalTransition, o.OrderID)
				}
				if o.RemainingSize <= 0 {
					return fmt.Errorf("%w: order %d non-positive remaining in book", ErrConservation, o.OrderID)
				}
				if o.PlacementSeq == 0 || (j > 0 && o.PlacementSeq <= prevSeq) {
					return fmt.Errorf("%w: order %d placement ordering", ErrInvalidBookIndex, o.OrderID)
				}
				prevSeq = o.PlacementSeq
				if s.Orders[o.OrderID] != o {
					return fmt.Errorf("%w: order %d pointer not owned by store", ErrInvalidBookIndex, o.OrderID)
				}
				next, err := checkedAddQty(total, o.RemainingSize)
				if err != nil {
					return err
				}
				total = next
			}
			if l.TotalVolume != total {
				return fmt.Errorf("%w: limit %d TotalVolume=%d sum=%d", ErrConservation, l.Price, l.TotalVolume, total)
			}
		}
		if len(index) != len(limits) {
			return fmt.Errorf("%w: limit map/slice count mismatch", ErrDuplicateBookIndex)
		}
		for price, l := range index {
			if l == nil || l.Price != price || l.Side != side {
				return fmt.Errorf("%w: limit index entry mismatch", ErrInvalidBookIndex)
			}
			if !sideLimits[l] {
				return fmt.Errorf("%w: indexed limit not in side slice", ErrInvalidBookIndex)
			}
		}
		return nil
	}
	if err := validateSide(SideAsk, book.Asks, book.AskLimits); err != nil {
		return err
	}
	if err := validateSide(SideBid, book.Bids, book.BidLimits); err != nil {
		return err
	}
	return nil
}
