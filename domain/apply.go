package domain

import (
	"fmt"
	"math"
)

type applyContext struct {
	working *StateStore
	batch   *EventBatch

	tradeEvents map[uint64]*TradeExecuted
	seenTrades  map[uint64]bool

	pendingTradeID uint64
	pendingStage   uint8 // 1 = expect maker state event, 2 = expect taker state event

	lastEventSeq uint64
}

func nextSequence(last uint64, name string) (uint64, error) {
	if last == math.MaxUint64 {
		return 0, fmt.Errorf("%w: %s overflow", ErrInvalidSequence, name)
	}
	return last + 1, nil
}

func prepareApplyContext(s *StateStore, batch EventBatch) (*applyContext, error) {
	if s == nil {
		return nil, fmt.Errorf("%w: nil state store", ErrInvalidState)
	}
	if batch.SchemaVersion != SchemaVersionV1 {
		return nil, fmt.Errorf("%w: got %d", ErrInvalidSchema, batch.SchemaVersion)
	}
	if len(batch.Events) == 0 {
		return nil, ErrEmptyBatch
	}
	switch batch.CommandType {
	case CommandTypePlaceLimit, CommandTypePlaceMarket, CommandTypeCancel:
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidCommandType, batch.CommandType)
	}
	if batch.CreatedAt < 0 {
		return nil, fmt.Errorf("%w: negative CreatedAt", ErrInvalidEvent)
	}
	expectedCommand, err := nextSequence(s.LastAppliedCommandSequence, "command sequence")
	if err != nil {
		return nil, err
	}
	if batch.CommandSequence != expectedCommand {
		return nil, fmt.Errorf("%w: command sequence got %d want %d", ErrInvalidSequence, batch.CommandSequence, expectedCommand)
	}
	expectedWAL, err := nextSequence(s.LastAppliedWALSequence, "wal sequence")
	if err != nil {
		return nil, err
	}
	if batch.WALSequence != expectedWAL {
		return nil, fmt.Errorf("%w: wal sequence got %d want %d", ErrInvalidSequence, batch.WALSequence, expectedWAL)
	}

	if batch.IdempotencyKey == "" && batch.IdempotencyResult == nil {
		// no idempotency metadata
	} else if batch.IdempotencyKey == "" || batch.IdempotencyResult == nil {
		return nil, fmt.Errorf("%w: IdempotencyKey and IdempotencyResult must be provided together", ErrInvalidIdempotency)
	} else if batch.IdempotencyResult.Key != batch.IdempotencyKey {
		return nil, fmt.Errorf("%w: IdempotencyResult.Key mismatch", ErrInvalidIdempotency)
	}

	ctx := &applyContext{
		working:     s,
		batch:       &batch,
		tradeEvents: make(map[uint64]*TradeExecuted),
		seenTrades:  make(map[uint64]bool),
	}

	expectedEventSeq := s.LastAppliedEventSeq
	for _, raw := range batch.Events {
		var meta EventMeta
		switch e := raw.(type) {
		case *OrderAccepted:
			if e == nil {
				return nil, fmt.Errorf("%w: nil OrderAccepted", ErrInvalidEvent)
			}
			meta = e.EventMeta
		case *OrderRejected:
			if e == nil {
				return nil, fmt.Errorf("%w: nil OrderRejected", ErrInvalidEvent)
			}
			meta = e.EventMeta
		case *OrderOpened:
			if e == nil {
				return nil, fmt.Errorf("%w: nil OrderOpened", ErrInvalidEvent)
			}
			meta = e.EventMeta
		case *TradeExecuted:
			if e == nil {
				return nil, fmt.Errorf("%w: nil TradeExecuted", ErrInvalidEvent)
			}
			meta = e.EventMeta
			if _, dup := ctx.tradeEvents[e.TradeID]; dup {
				return nil, fmt.Errorf("%w: %d appears twice in one batch", ErrDuplicateTradeID, e.TradeID)
			}
			ctx.tradeEvents[e.TradeID] = e
		case *OrderPartiallyFilled:
			if e == nil {
				return nil, fmt.Errorf("%w: nil OrderPartiallyFilled", ErrInvalidEvent)
			}
			meta = e.EventMeta
		case *OrderFilled:
			if e == nil {
				return nil, fmt.Errorf("%w: nil OrderFilled", ErrInvalidEvent)
			}
			meta = e.EventMeta
		case *OrderCanceled:
			if e == nil {
				return nil, fmt.Errorf("%w: nil OrderCanceled", ErrInvalidEvent)
			}
			meta = e.EventMeta
		default:
			return nil, fmt.Errorf("%w: unsupported event type %T", ErrInvalidEvent, raw)
		}
		next, err := nextSequence(expectedEventSeq, "event sequence")
		if err != nil {
			return nil, err
		}
		if meta.EventSeq != next {
			return nil, fmt.Errorf("%w: event sequence got %d want %d", ErrInvalidSequence, meta.EventSeq, next)
		}
		if meta.SchemaVersion != batch.SchemaVersion {
			return nil, fmt.Errorf("%w: event schema got %d want %d", ErrInvalidSchema, meta.SchemaVersion, batch.SchemaVersion)
		}
		if meta.Market == "" {
			return nil, fmt.Errorf("%w: empty event market", ErrMarketNotFound)
		}
		if _, err := s.marketSpec(meta.Market); err != nil {
			return nil, err
		}
		if meta.Timestamp < 0 {
			return nil, fmt.Errorf("%w: negative event timestamp", ErrInvalidEvent)
		}
		expectedEventSeq = meta.EventSeq
	}
	ctx.lastEventSeq = expectedEventSeq
	return ctx, nil
}

// ApplyBatch applies an entire EventBatch against a deep clone of the receiver.
// The receiver is never mutated. On success a new StateStore is returned.
func (s *StateStore) ApplyBatch(batch EventBatch) (*StateStore, error) {
	ctx, err := prepareApplyContext(s, batch)
	if err != nil {
		return nil, err
	}
	working := s.Clone()
	if working == nil {
		return nil, fmt.Errorf("%w: clone returned nil", ErrInvalidState)
	}
	ctx.working = working

	for _, raw := range batch.Events {
		if err := applyEvent(ctx, raw); err != nil {
			return nil, err
		}
	}
	if ctx.pendingTradeID != 0 {
		return nil, fmt.Errorf("%w: trade %d missing maker/taker state event", ErrIncompleteBatch, ctx.pendingTradeID)
	}

	working.LastAppliedEventSeq = ctx.lastEventSeq
	working.LastAppliedWALSequence = batch.WALSequence
	working.LastAppliedCommandSequence = batch.CommandSequence

	if err := validateAndApplyIdempotency(ctx, batch); err != nil {
		return nil, err
	}
	if err := working.validateInvariants(); err != nil {
		return nil, err
	}
	return working, nil
}

func applyEvent(ctx *applyContext, raw DomainEvent) error {
	switch e := raw.(type) {
	case *OrderAccepted:
		if ctx.pendingTradeID != 0 {
			return fmt.Errorf("%w: trade %d requires state events before %s", ErrIncompleteBatch, ctx.pendingTradeID, e.EventType())
		}
		return applyOrderAccepted(ctx, e)
	case *OrderRejected:
		if ctx.pendingTradeID != 0 {
			return fmt.Errorf("%w: trade %d requires state events before %s", ErrIncompleteBatch, ctx.pendingTradeID, e.EventType())
		}
		return applyOrderRejected(ctx, e)
	case *OrderOpened:
		if ctx.pendingTradeID != 0 {
			return fmt.Errorf("%w: trade %d requires state events before %s", ErrIncompleteBatch, ctx.pendingTradeID, e.EventType())
		}
		return applyOrderOpened(ctx, e)
	case *TradeExecuted:
		if ctx.pendingTradeID != 0 {
			return fmt.Errorf("%w: trade %d missing state events before next trade", ErrIncompleteBatch, ctx.pendingTradeID)
		}
		return applyTradeExecuted(ctx, e)
	case *OrderPartiallyFilled:
		return applyOrderFillState(ctx, e.OrderID, e.ClientOrderID, e.TradeID, e.FillSize, e.CumulativeFilledSize, e.RemainingSize, e.OrderVersion, e.ExecutedPrice, false, e.EventMeta)
	case *OrderFilled:
		return applyOrderFillState(ctx, e.OrderID, e.ClientOrderID, e.TradeID, e.FillSize, e.CumulativeFilledSize, e.RemainingSize, e.OrderVersion, e.ExecutedPrice, true, e.EventMeta)
	case *OrderCanceled:
		if ctx.pendingTradeID != 0 {
			return fmt.Errorf("%w: trade %d requires state events before %s", ErrIncompleteBatch, ctx.pendingTradeID, e.EventType())
		}
		return applyOrderCanceled(ctx, e)
	default:
		return fmt.Errorf("%w: unsupported event type %T", ErrInvalidEvent, raw)
	}
}

func applyOrderAccepted(ctx *applyContext, e *OrderAccepted) error {
	if e.OrderID == 0 || e.OrderID == math.MaxUint64 {
		return fmt.Errorf("%w: invalid order id %d", ErrInvalidEvent, e.OrderID)
	}
	working := ctx.working
	if _, exists := working.Orders[e.OrderID]; exists {
		return fmt.Errorf("%w: %d", ErrDuplicateOrderID, e.OrderID)
	}
	spec, err := working.marketSpec(e.Market)
	if err != nil {
		return err
	}
	if !e.Side.Valid() || !e.OrderType.Valid() {
		return fmt.Errorf("%w: invalid side/type", ErrInvalidEvent)
	}
	if e.OrderVersion != 1 {
		return fmt.Errorf("%w: order version got %d want 1", ErrVersionMismatch, e.OrderVersion)
	}
	if e.OriginalSize <= 0 {
		return fmt.Errorf("%w: original size", ErrInvalidQuantity)
	}
	if err := spec.validateQty(e.OriginalSize); err != nil {
		return err
	}
	switch e.OrderType {
	case OrderTypeLimit:
		if err := spec.validatePrice(e.Price); err != nil {
			return err
		}
	case OrderTypeMarket:
		if e.Price != 0 {
			return fmt.Errorf("%w: market order price must be 0", ErrInvalidPrice)
		}
	}
	order := &Order{
		OrderID:       e.OrderID,
		ClientOrderID: e.ClientOrderID,
		Market:        e.Market,
		Side:          e.Side,
		OrderType:     e.OrderType,
		Price:         e.Price,
		OriginalSize:  e.OriginalSize,
		RemainingSize: e.OriginalSize,
		Status:        StatusNew,
		Version:       e.OrderVersion,
		CreatedAt:     e.Timestamp,
		UpdatedAt:     e.Timestamp,
		LastEventSeq:  e.EventSeq,
	}
	working.Orders[e.OrderID] = order
	if e.OrderID >= working.NextOrderID {
		working.NextOrderID = e.OrderID + 1
	}
	return nil
}

func applyOrderRejected(ctx *applyContext, e *OrderRejected) error {
	if e.OrderID == 0 || e.OrderID == math.MaxUint64 {
		return fmt.Errorf("%w: invalid order id %d", ErrInvalidEvent, e.OrderID)
	}
	working := ctx.working
	if _, exists := working.Orders[e.OrderID]; exists {
		return fmt.Errorf("%w: %d", ErrDuplicateOrderID, e.OrderID)
	}
	spec, err := working.marketSpec(e.Market)
	if err != nil {
		return err
	}
	if !e.Side.Valid() || !e.OrderType.Valid() {
		return fmt.Errorf("%w: invalid side/type", ErrInvalidEvent)
	}
	if e.OrderVersion != 1 {
		return fmt.Errorf("%w: order version got %d want 1", ErrVersionMismatch, e.OrderVersion)
	}
	if e.OriginalSize <= 0 {
		return fmt.Errorf("%w: original size", ErrInvalidQuantity)
	}
	if err := spec.validateQty(e.OriginalSize); err != nil {
		return err
	}
	if e.Reason == "" {
		return fmt.Errorf("%w: rejected order missing reason", ErrInvalidEvent)
	}
	switch e.OrderType {
	case OrderTypeLimit:
		if err := spec.validatePrice(e.Price); err != nil {
			return err
		}
	case OrderTypeMarket:
		if e.Price != 0 {
			return fmt.Errorf("%w: market order price must be 0", ErrInvalidPrice)
		}
	}
	order := &Order{
		OrderID:       e.OrderID,
		ClientOrderID: e.ClientOrderID,
		Market:        e.Market,
		Side:          e.Side,
		OrderType:     e.OrderType,
		Price:         e.Price,
		OriginalSize:  e.OriginalSize,
		Status:        StatusRejected,
		Version:       e.OrderVersion,
		CreatedAt:     e.Timestamp,
		UpdatedAt:     e.Timestamp,
		LastEventSeq:  e.EventSeq,
	}
	working.Orders[e.OrderID] = order
	if e.OrderID >= working.NextOrderID {
		working.NextOrderID = e.OrderID + 1
	}
	return nil
}

func applyOrderOpened(ctx *applyContext, e *OrderOpened) error {
	working := ctx.working
	order, ok := working.Orders[e.OrderID]
	if !ok {
		return fmt.Errorf("%w: %d", ErrOrderNotFound, e.OrderID)
	}
	if order.Market != e.Market {
		return fmt.Errorf("%w: order/open market mismatch", ErrInvalidEvent)
	}
	if order.Status != StatusNew {
		return fmt.Errorf("%w: order %d status %s cannot open", ErrIllegalTransition, order.OrderID, order.Status)
	}
	if order.OrderType != OrderTypeLimit {
		return fmt.Errorf("%w: market order cannot be opened", ErrIllegalTransition)
	}
	if order.Version == math.MaxUint64 || e.OrderVersion != order.Version+1 {
		return fmt.Errorf("%w: order version got %d current %d", ErrVersionMismatch, e.OrderVersion, order.Version)
	}
	if order.Side != e.Side {
		return fmt.Errorf("%w: open side mismatch", ErrTradeValidation)
	}
	if order.Price != e.Price {
		return fmt.Errorf("%w: open price mismatch order=%d event=%d", ErrInvalidPrice, order.Price, e.Price)
	}
	spec, err := working.marketSpec(order.Market)
	if err != nil {
		return err
	}
	if err := spec.validatePrice(order.Price); err != nil {
		return err
	}
	if err := spec.validateQty(order.RemainingSize); err != nil {
		return err
	}
	if e.RemainingSize <= 0 || e.RemainingSize != order.RemainingSize {
		return fmt.Errorf("%w: open remaining mismatch", ErrConservation)
	}
	if order.Limit != nil || order.PlacementSeq != 0 {
		return fmt.Errorf("%w: order %d already associated with book", ErrDuplicateBookIndex, order.OrderID)
	}
	if e.PlacementSeq == 0 || e.PlacementSeq <= working.LastPlacementSeq {
		return fmt.Errorf("%w: placement seq %d last %d", ErrDuplicatePlacement, e.PlacementSeq, working.LastPlacementSeq)
	}
	book, err := working.bookForMarket(order.Market)
	if err != nil {
		return err
	}
	side := order.Side
	m := book.limitMap(side)
	if m == nil {
		return fmt.Errorf("%w: nil limit map", ErrInvalidBookIndex)
	}
	var limit *Limit
	if existing := m[order.Price]; existing != nil {
		if existing.Price != order.Price || existing.Side != side {
			return fmt.Errorf("%w: existing limit price/side mismatch", ErrInvalidBookIndex)
		}
		if ref := book.containsLimitPointer(side, existing); ref != 1 {
			if ref > 1 {
				return fmt.Errorf("%w: existing limit slice reference count %d", ErrDuplicateBookIndex, ref)
			}
			return fmt.Errorf("%w: existing limit slice reference count != 1", ErrInvalidBookIndex)
		}
		if book.containsLimitPointer(side.Opposite(), existing) != 0 {
			return fmt.Errorf("%w: existing limit referenced on opposite side", ErrDuplicateBookIndex)
		}
		if opp := book.limitMap(side.Opposite()); opp != nil {
			for _, other := range opp {
				if other == existing {
					return fmt.Errorf("%w: existing limit indexed on opposite side", ErrDuplicateBookIndex)
				}
			}
		}
		limit = existing
	} else {
		limit = &Limit{Price: order.Price, Side: side}
		if err := insertLimit(book, limit); err != nil {
			return err
		}
	}
	newVolume, err := checkedAddQty(limit.TotalVolume, order.RemainingSize)
	if err != nil {
		return err
	}
	order.PlacementSeq = e.PlacementSeq
	if err := insertOrderIntoLimit(limit, order); err != nil {
		return err
	}
	limit.TotalVolume = newVolume
	order.Status = StatusOpen
	order.Version = e.OrderVersion
	order.UpdatedAt = e.Timestamp
	order.LastEventSeq = e.EventSeq
	working.LastPlacementSeq = e.PlacementSeq
	return nil
}

func applyTradeExecuted(ctx *applyContext, e *TradeExecuted) error {
	working := ctx.working
	if e.TradeID == 0 || e.TradeID == math.MaxUint64 {
		return fmt.Errorf("%w: invalid trade id %d", ErrInvalidEvent, e.TradeID)
	}
	if _, exists := working.Trades[e.TradeID]; exists {
		return fmt.Errorf("%w: %d", ErrDuplicateTradeID, e.TradeID)
	}
	if e.TakerOrderID == 0 || e.MakerOrderID == 0 || e.TakerOrderID == e.MakerOrderID {
		return fmt.Errorf("%w: identical or zero trade order ids", ErrTradeValidation)
	}
	taker, ok := working.Orders[e.TakerOrderID]
	if !ok {
		return fmt.Errorf("%w: taker %d", ErrOrderNotFound, e.TakerOrderID)
	}
	maker, ok := working.Orders[e.MakerOrderID]
	if !ok {
		return fmt.Errorf("%w: maker %d", ErrOrderNotFound, e.MakerOrderID)
	}
	if taker.Market != e.Market || maker.Market != e.Market {
		return fmt.Errorf("%w: market mismatch taker=%s maker=%s event=%s", ErrTradeValidation, taker.Market, maker.Market, e.Market)
	}
	if !e.TakerSide.Valid() || !e.MakerSide.Valid() || e.TakerSide == e.MakerSide {
		return fmt.Errorf("%w: invalid trade sides", ErrTradeValidation)
	}
	if e.TakerSide != taker.Side || e.MakerSide != maker.Side || taker.Side == maker.Side {
		return fmt.Errorf("%w: trade side does not match orders", ErrTradeValidation)
	}
	spec, err := working.marketSpec(e.Market)
	if err != nil {
		return err
	}
	if err := spec.validatePrice(e.Price); err != nil {
		return fmt.Errorf("%w: %v", ErrTradeValidation, err)
	}
	if err := spec.validateQty(e.Quantity); err != nil {
		return fmt.Errorf("%w: %v", ErrTradeValidation, err)
	}
	if e.Price != maker.Price {
		return fmt.Errorf("%w: trade price %d != maker price %d", ErrTradeValidation, e.Price, maker.Price)
	}
	if taker.Status != StatusNew && taker.Status != StatusPartiallyFilled {
		return fmt.Errorf("%w: taker status %s", ErrIllegalTransition, taker.Status)
	}
	if taker.Limit != nil {
		return fmt.Errorf("%w: taker order must not be resting in book", ErrTradeValidation)
	}
	if taker.OrderType == OrderTypeMarket && taker.Price != 0 {
		return fmt.Errorf("%w: market taker price", ErrInvalidPrice)
	}
	if maker.Status != StatusOpen && maker.Status != StatusPartiallyFilled {
		return fmt.Errorf("%w: maker status %s", ErrIllegalTransition, maker.Status)
	}
	if maker.Limit == nil {
		return fmt.Errorf("%w: maker %d not in book", ErrTradeValidation, maker.OrderID)
	}
	if maker.Limit.Price != e.Price || maker.Price != e.Price || maker.Limit.Side != maker.Side {
		return fmt.Errorf("%w: maker book price/side mismatch", ErrTradeValidation)
	}
	if err := working.validateLimitMembership(maker); err != nil {
		return fmt.Errorf("%w: maker book index: %v", ErrTradeValidation, err)
	}
	if e.ExpectedTakerVersion != taker.Version {
		return fmt.Errorf("%w: taker version got %d want %d", ErrVersionMismatch, e.ExpectedTakerVersion, taker.Version)
	}
	if e.ExpectedMakerVersion != maker.Version {
		return fmt.Errorf("%w: maker version got %d want %d", ErrVersionMismatch, e.ExpectedMakerVersion, maker.Version)
	}
	if e.Quantity <= 0 || e.Quantity > taker.RemainingSize || e.Quantity > maker.RemainingSize {
		return fmt.Errorf("%w: trade quantity %d takerRem=%d makerRem=%d", ErrInvalidQuantity, e.Quantity, taker.RemainingSize, maker.RemainingSize)
	}
	if e.CommandSequence != 0 && e.CommandSequence != ctx.batch.CommandSequence {
		return fmt.Errorf("%w: trade command sequence mismatch", ErrInvalidSequence)
	}
	if e.TakerClientOrderID != "" && taker.ClientOrderID != "" && e.TakerClientOrderID != taker.ClientOrderID {
		return fmt.Errorf("%w: taker client order id mismatch", ErrTradeValidation)
	}
	if e.MakerClientOrderID != "" && maker.ClientOrderID != "" && e.MakerClientOrderID != maker.ClientOrderID {
		return fmt.Errorf("%w: maker client order id mismatch", ErrTradeValidation)
	}

	newTakerFilled, err := checkedAddInt64(int64(taker.FilledSize), int64(e.Quantity))
	if err != nil {
		return err
	}
	newTakerRemaining := taker.RemainingSize - e.Quantity
	if newTakerRemaining < 0 {
		return fmt.Errorf("%w: taker remaining underflow", ErrConservation)
	}
	if sum, err := checkedAddInt64(newTakerFilled, int64(newTakerRemaining)); err != nil || QtyUnits(sum) != taker.OriginalSize {
		return fmt.Errorf("%w: taker conservation", ErrConservation)
	}
	newMakerFilled, err := checkedAddInt64(int64(maker.FilledSize), int64(e.Quantity))
	if err != nil {
		return err
	}
	newMakerRemaining := maker.RemainingSize - e.Quantity
	if newMakerRemaining < 0 {
		return fmt.Errorf("%w: maker remaining underflow", ErrConservation)
	}
	if sum, err := checkedAddInt64(newMakerFilled, int64(newMakerRemaining)); err != nil || QtyUnits(sum) != maker.OriginalSize {
		return fmt.Errorf("%w: maker conservation", ErrConservation)
	}
	newVolume, err := checkedSubQty(maker.Limit.TotalVolume, e.Quantity)
	if err != nil {
		return err
	}

	// All validation passed; mutate the cloned working state.
	taker.RemainingSize = QtyUnits(newTakerRemaining)
	taker.FilledSize = QtyUnits(newTakerFilled)
	taker.UpdatedAt = e.Timestamp
	taker.LastTradeID = e.TradeID
	taker.LastEventSeq = e.EventSeq
	maker.RemainingSize = QtyUnits(newMakerRemaining)
	maker.FilledSize = QtyUnits(newMakerFilled)
	maker.UpdatedAt = e.Timestamp
	maker.LastTradeID = e.TradeID
	maker.LastEventSeq = e.EventSeq
	maker.Limit.TotalVolume = newVolume

	trade := &Trade{
		TradeID:            e.TradeID,
		Market:             e.Market,
		TakerOrderID:       e.TakerOrderID,
		MakerOrderID:       e.MakerOrderID,
		Price:              e.Price,
		Size:               e.Quantity,
		EventSequence:      e.EventSeq,
		Timestamp:          e.Timestamp,
		TakerSide:          e.TakerSide,
		MakerSide:          e.MakerSide,
		TakerVersionBefore: e.ExpectedTakerVersion,
		MakerVersionBefore: e.ExpectedMakerVersion,
		CommandSequence:    ctx.batch.CommandSequence,
	}
	working.Trades[e.TradeID] = trade
	if e.TradeID >= working.NextTradeID {
		working.NextTradeID = e.TradeID + 1
	}
	ctx.seenTrades[e.TradeID] = true
	ctx.pendingTradeID = e.TradeID
	ctx.pendingStage = 1 // next: maker state event
	return nil
}

func applyOrderFillState(ctx *applyContext, orderID uint64, clientOrderID string, tradeID uint64,
	fillSize, cumulativeFilledSize, remainingSize QtyUnits, orderVersion uint64,
	executedPrice PriceTicks, isFilled bool, meta EventMeta) error {
	if ctx.pendingTradeID == 0 {
		return fmt.Errorf("%w: %s without preceding TradeExecuted", ErrIncompleteBatch, meta.Market)
	}
	if ctx.pendingTradeID != tradeID {
		return fmt.Errorf("%w: state event trade %d does not match pending trade %d", ErrIncompleteBatch, tradeID, ctx.pendingTradeID)
	}
	te, ok := ctx.tradeEvents[tradeID]
	if !ok || !ctx.seenTrades[tradeID] {
		return fmt.Errorf("%w: trade %d has not been executed", ErrTradeValidation, tradeID)
	}
	switch ctx.pendingStage {
	case 1:
		if orderID != te.MakerOrderID {
			return fmt.Errorf("%w: expected maker %d state event for trade %d", ErrTradeValidation, te.MakerOrderID, tradeID)
		}
	case 2:
		if orderID != te.TakerOrderID {
			return fmt.Errorf("%w: expected taker %d state event for trade %d", ErrTradeValidation, te.TakerOrderID, tradeID)
		}
	default:
		return fmt.Errorf("%w: invalid pending trade stage", ErrInvalidState)
	}
	working := ctx.working
	order, ok := working.Orders[orderID]
	if !ok {
		return fmt.Errorf("%w: %d", ErrOrderNotFound, orderID)
	}
	if order.Market != meta.Market {
		return fmt.Errorf("%w: event market mismatch", ErrTradeValidation)
	}
	trade, ok := working.Trades[tradeID]
	if !ok {
		return fmt.Errorf("%w: %d", ErrTradeValidation, tradeID)
	}
	if fillSize <= 0 || fillSize != te.Quantity || fillSize != trade.Size {
		return fmt.Errorf("%w: fillSize=%d trade.Quantity=%d trade.Size=%d", ErrConservation, fillSize, te.Quantity, trade.Size)
	}
	if orderID != trade.TakerOrderID && orderID != trade.MakerOrderID {
		return fmt.Errorf("%w: order %d not part of trade %d", ErrTradeValidation, orderID, tradeID)
	}
	if clientOrderID != "" && order.ClientOrderID != "" && clientOrderID != order.ClientOrderID {
		return fmt.Errorf("%w: fill event client order id mismatch", ErrTradeValidation)
	}
	if order.Version == math.MaxUint64 || orderVersion != order.Version+1 {
		return fmt.Errorf("%w: order %d version got %d current %d", ErrVersionMismatch, orderID, orderVersion, order.Version)
	}
	if order.Status != StatusNew && order.Status != StatusOpen && order.Status != StatusPartiallyFilled {
		return fmt.Errorf("%w: order %d status %s", ErrIllegalTransition, orderID, order.Status)
	}
	spec, err := working.marketSpec(order.Market)
	if err != nil {
		return err
	}
	if executedPrice != 0 && executedPrice != trade.Price {
		return fmt.Errorf("%w: executed price %d != trade price %d", ErrTradeValidation, executedPrice, trade.Price)
	}
	if isFilled {
		if remainingSize != 0 || order.RemainingSize != 0 {
			return fmt.Errorf("%w: filled event remaining=%d orderRemaining=%d", ErrConservation, remainingSize, order.RemainingSize)
		}
		if cumulativeFilledSize != order.FilledSize || order.FilledSize != order.OriginalSize {
			return fmt.Errorf("%w: filled cumulative=%d orderFilled=%d original=%d", ErrConservation, cumulativeFilledSize, order.FilledSize, order.OriginalSize)
		}
		if cumulativeFilledSize != order.OriginalSize {
			return fmt.Errorf("%w: filled cumulative != original", ErrConservation)
		}
	} else {
		if remainingSize <= 0 || order.RemainingSize <= 0 {
			return fmt.Errorf("%w: partial remaining", ErrConservation)
		}
		if cumulativeFilledSize != order.FilledSize {
			return fmt.Errorf("%w: partial cumulative=%d orderFilled=%d", ErrConservation, cumulativeFilledSize, order.FilledSize)
		}
		if remainingSize != order.RemainingSize {
			return fmt.Errorf("%w: partial remaining=%d orderRemaining=%d", ErrConservation, remainingSize, order.RemainingSize)
		}
		if err := spec.validateQty(remainingSize); err != nil {
			return fmt.Errorf("%w: partial remaining size: %v", ErrInvalidQuantity, err)
		}
		sum, err := checkedAddInt64(int64(cumulativeFilledSize), int64(remainingSize))
		if err != nil || QtyUnits(sum) != order.OriginalSize {
			return fmt.Errorf("%w: partial order conservation", ErrConservation)
		}
	}

	if isFilled && order.Limit != nil {
		if err := working.validateLimitMembership(order); err != nil {
			return err
		}
	}
	if isFilled && order.Limit != nil {
		book, err := working.bookForMarket(order.Market)
		if err != nil {
			return err
		}
		limit := order.Limit
		if err := removeOrderFromLimit(limit, order); err != nil {
			return err
		}
		order.Limit = nil
		if len(limit.Orders) == 0 {
			if limit.TotalVolume != 0 {
				return fmt.Errorf("%w: empty limit %d total volume=%d", ErrConservation, limit.Price, limit.TotalVolume)
			}
			if err := removeLimit(book, limit); err != nil {
				return err
			}
		} else if limit.TotalVolume < 0 {
			return fmt.Errorf("%w: negative limit volume", ErrConservation)
		}
	}

	if isFilled {
		order.Status = StatusFilled
	} else {
		order.Status = StatusPartiallyFilled
	}
	order.Version = orderVersion
	order.UpdatedAt = meta.Timestamp
	order.LastTradeID = tradeID
	order.LastEventSeq = meta.EventSeq

	if ctx.pendingStage == 1 {
		ctx.pendingStage = 2
	} else {
		ctx.pendingTradeID = 0
		ctx.pendingStage = 0
	}
	return nil
}

func applyOrderCanceled(ctx *applyContext, e *OrderCanceled) error {
	working := ctx.working
	order, ok := working.Orders[e.OrderID]
	if !ok {
		return fmt.Errorf("%w: %d", ErrOrderNotFound, e.OrderID)
	}
	if order.Market != e.Market {
		return fmt.Errorf("%w: cancel market mismatch", ErrInvalidEvent)
	}
	if order.Status != StatusOpen && order.Status != StatusPartiallyFilled {
		return fmt.Errorf("%w: order %d status %s cannot cancel", ErrIllegalTransition, e.OrderID, order.Status)
	}
	if order.OrderType != OrderTypeLimit {
		return fmt.Errorf("%w: market order cannot be canceled", ErrIllegalTransition)
	}
	if order.Version == math.MaxUint64 || e.OrderVersion != order.Version+1 {
		return fmt.Errorf("%w: order %d version got %d current %d", ErrVersionMismatch, e.OrderID, e.OrderVersion, order.Version)
	}
	spec, err := working.marketSpec(order.Market)
	if err != nil {
		return err
	}
	if e.CanceledSize <= 0 || e.CanceledSize != order.RemainingSize {
		return fmt.Errorf("%w: canceled size=%d remaining=%d", ErrConservation, e.CanceledSize, order.RemainingSize)
	}
	if err := spec.validateQty(e.CanceledSize); err != nil {
		return fmt.Errorf("%w: canceled size: %v", ErrInvalidQuantity, err)
	}
	if e.RemainingSize != 0 {
		return fmt.Errorf("%w: cancel remaining size must be 0", ErrConservation)
	}
	if e.CumulativeFilledSize != order.FilledSize {
		return fmt.Errorf("%w: cancel cumulative=%d orderFilled=%d", ErrConservation, e.CumulativeFilledSize, order.FilledSize)
	}
	sum, err := checkedAddInt64(int64(e.CumulativeFilledSize), int64(e.CanceledSize))
	if err != nil || QtyUnits(sum) != order.OriginalSize {
		return fmt.Errorf("%w: cancel order conservation", ErrConservation)
	}
	if e.ClientOrderID != "" && order.ClientOrderID != "" && e.ClientOrderID != order.ClientOrderID {
		return fmt.Errorf("%w: cancel client order id mismatch", ErrTradeValidation)
	}
	if order.Limit == nil {
		return fmt.Errorf("%w: cancel order %d not in book", ErrInvalidBookIndex, e.OrderID)
	}
	if err := working.validateLimitMembership(order); err != nil {
		return err
	}
	book, err := working.bookForMarket(order.Market)
	if err != nil {
		return err
	}
	limit := order.Limit
	newVolume, err := checkedSubQty(limit.TotalVolume, e.CanceledSize)
	if err != nil {
		return err
	}
	if err := removeOrderFromLimit(limit, order); err != nil {
		return err
	}
	limit.TotalVolume = newVolume
	order.Limit = nil
	if len(limit.Orders) == 0 {
		if limit.TotalVolume != 0 {
			return fmt.Errorf("%w: empty limit %d total volume=%d", ErrConservation, limit.Price, limit.TotalVolume)
		}
		if err := removeLimit(book, limit); err != nil {
			return err
		}
	} else if limit.TotalVolume < 0 {
		return fmt.Errorf("%w: negative limit volume", ErrConservation)
	}
	order.Status = StatusCanceled
	order.RemainingSize = 0
	order.CanceledSize = e.CanceledSize
	order.Version = e.OrderVersion
	order.UpdatedAt = e.Timestamp
	order.LastEventSeq = e.EventSeq
	return nil
}

func validateAndApplyIdempotency(ctx *applyContext, batch EventBatch) error {
	if batch.IdempotencyKey == "" && batch.IdempotencyResult == nil {
		return nil
	}
	if batch.IdempotencyKey == "" || batch.IdempotencyResult == nil {
		return fmt.Errorf("%w: missing idempotency metadata", ErrInvalidIdempotency)
	}
	res := *batch.IdempotencyResult
	if res.Key == "" || res.Key != batch.IdempotencyKey {
		return fmt.Errorf("%w: key mismatch", ErrInvalidIdempotency)
	}
	if res.SchemaVersion != SchemaVersionV1 {
		return fmt.Errorf("%w: schema version %d", ErrInvalidIdempotency, res.SchemaVersion)
	}
	if !res.Scope.Valid() {
		return fmt.Errorf("%w: invalid scope %q", ErrInvalidIdempotency, res.Scope)
	}
	if !res.ExecutionStatus.Valid() {
		return fmt.Errorf("%w: invalid execution status %q", ErrInvalidIdempotency, res.ExecutionStatus)
	}
	if res.WALSequence != batch.WALSequence || res.CommandSequence != batch.CommandSequence {
		return fmt.Errorf("%w: batch sequence mismatch", ErrInvalidIdempotency)
	}
	firstSeq := batch.Events[0].GetEventSeq()
	lastSeq := batch.Events[len(batch.Events)-1].GetEventSeq()
	if res.EventSequenceStart != firstSeq || res.EventSequenceEnd != lastSeq {
		return fmt.Errorf("%w: event sequence range mismatch", ErrInvalidIdempotency)
	}
	if res.OrderID != 0 {
		if _, ok := ctx.working.Orders[res.OrderID]; !ok {
			return fmt.Errorf("%w: referenced order %d not found", ErrInvalidIdempotency, res.OrderID)
		}
	}
	for _, m := range res.MatchesSummary {
		if m.MakerOrderID == 0 || m.Price <= 0 || m.Size <= 0 {
			return fmt.Errorf("%w: invalid matches summary", ErrInvalidIdempotency)
		}
	}
	key := IdempotencyIndexKey{ClientID: res.ClientID, Scope: res.Scope, Key: res.Key}
	if _, exists := ctx.working.IdempotencyIndex[key]; exists {
		return fmt.Errorf("%w: %s/%s/%s", ErrIdempotencyConflict, res.ClientID, res.Scope, res.Key)
	}
	res = copyIdempotencyResult(res)
	ctx.working.IdempotencyIndex[key] = res
	return nil
}
