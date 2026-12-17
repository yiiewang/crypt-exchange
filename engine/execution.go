package engine

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/cloakscn/crypto-exchange/domain"
)

func nextValue(value uint64, name string) (uint64, error) {
	if value == math.MaxUint64 {
		return 0, fmt.Errorf("%w: %s overflow", ErrInternalState, name)
	}
	return value + 1, nil
}

func nextOrderID(state *domain.StateStore) (uint64, error) {
	if state == nil || state.NextOrderID == 0 || state.NextOrderID == math.MaxUint64 {
		return 0, fmt.Errorf("%w: order id allocator invalid or exhausted", ErrInternalState)
	}
	return state.NextOrderID, nil
}

func nextPlacementSeq(state *domain.StateStore) (uint64, error) {
	if state == nil || state.LastPlacementSeq == math.MaxUint64 {
		return 0, fmt.Errorf("%w: placement sequence exhausted", ErrInternalState)
	}
	return state.LastPlacementSeq + 1, nil
}

func checkedAddQty(a, b domain.QtyUnits) (domain.QtyUnits, error) {
	if a < 0 || b < 0 {
		return 0, fmt.Errorf("%w: negative quantity", ErrInternalState)
	}
	if b > domain.QtyUnits(math.MaxInt64)-a {
		return 0, fmt.Errorf("%w: quantity overflow", ErrInternalState)
	}
	return a + b, nil
}

func validateSpec(spec domain.MarketSpec) error {
	if err := spec.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrInternalState, err)
	}
	return nil
}

func validatePriceForSpec(spec domain.MarketSpec, price domain.PriceTicks) error {
	if price <= 0 {
		return fmt.Errorf("%w: price must be positive", ErrInvalidCommand)
	}
	if int64(price)%int64(spec.TickSize) != 0 {
		return fmt.Errorf("%w: price is not a multiple of TickSize", ErrInvalidCommand)
	}
	return nil
}

func validateQtyForSpec(spec domain.MarketSpec, qty domain.QtyUnits) error {
	if qty <= 0 {
		return fmt.Errorf("%w: size must be positive", ErrInvalidCommand)
	}
	if int64(qty)%int64(spec.LotSize) != 0 {
		return fmt.Errorf("%w: size is not a multiple of LotSize", ErrInvalidCommand)
	}
	return nil
}

// floatToScaledInt converts a legacy in-process float64 argument without any
// decimal formatting or rounding: the exact binary rational multiplied by the
// configured scale must be an integer. HTTP callers must use UseNumber/raw
// decimal parsing instead; this adapter exists only for the stage-1 Go API/tests.
func floatToScaledInt(value float64, scale int64, field string) (int64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("%w: non-finite %s", ErrInvalidCommand, field)
	}
	rat := new(big.Rat).SetFloat64(value)
	if rat == nil {
		return 0, fmt.Errorf("%w: invalid %s", ErrInvalidCommand, field)
	}
	rat.Mul(rat, new(big.Rat).SetInt64(scale))
	if !rat.IsInt() {
		return 0, fmt.Errorf("%w: %s is not exactly representable at scale %d", ErrInvalidCommand, field, scale)
	}
	num := rat.Num()
	if !num.IsInt64() {
		return 0, fmt.Errorf("%w: %s overflows int64", ErrInvalidCommand, field)
	}
	return num.Int64(), nil
}

func resolvePlaceFixed(spec domain.MarketSpec, args PlaceOrderArgs) (domain.PriceTicks, domain.QtyUnits, error) {
	if err := validateSpec(spec); err != nil {
		return 0, 0, err
	}
	var (
		priceTicks domain.PriceTicks
		qtyUnits   domain.QtyUnits
	)
	if args.UseFixedPoint {
		priceTicks = args.PriceTicks
		qtyUnits = args.QtyUnits
	} else {
		size, err := floatToScaledInt(args.Size, spec.QtyScale, "size")
		if err != nil {
			return 0, 0, err
		}
		qtyUnits = domain.QtyUnits(size)
		if args.Type == LimitOrder {
			price, err := floatToScaledInt(args.Price, spec.PriceScale, "price")
			if err != nil {
				return 0, 0, err
			}
			priceTicks = domain.PriceTicks(price)
		}
	}
	if err := validateQtyForSpec(spec, qtyUnits); err != nil {
		return 0, 0, err
	}
	if args.Type == LimitOrder {
		if err := validatePriceForSpec(spec, priceTicks); err != nil {
			return 0, 0, err
		}
	} else {
		priceTicks = 0
	}
	return priceTicks, qtyUnits, nil
}

func ticksToFloat(price domain.PriceTicks, scale int64) float64 {
	return float64(price) / float64(scale)
}

func unitsToFloat(qty domain.QtyUnits, scale int64) float64 {
	return float64(qty) / float64(scale)
}

func orderIDToInt64(id uint64) (int64, error) {
	if id == 0 || id > math.MaxInt64 {
		return 0, fmt.Errorf("%w: order id %d out of int64 range", ErrInternalState, id)
	}
	return int64(id), nil
}

func hashPlaceRequest(scope domain.IdempotencyScope, market Market, side domain.Side, orderType domain.OrderType,
	price domain.PriceTicks, qty domain.QtyUnits, clientOrderID string) [32]byte {
	h := sha256.New()
	fmt.Fprintf(h, "v1|place|%s|%s|%s|%s|%d|%d|%s",
		scope, market, side.String(), orderType.String(), int64(price), int64(qty), clientOrderID)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func hashCancelRequest(scope domain.IdempotencyScope, market Market, orderID uint64) [32]byte {
	h := sha256.New()
	fmt.Fprintf(h, "v1|cancel|%s|%s|%d", scope, market, orderID)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func eventMeta(seq uint64, ts int64, market Market) domain.EventMeta {
	return domain.EventMeta{
		EventSeq:      seq,
		SchemaVersion: domain.SchemaVersionV1,
		Timestamp:     ts,
		Market:        string(market),
	}
}

func makeEventMeta(seq uint64, ts int64, market Market) domain.EventMeta {
	return eventMeta(seq, ts, market)
}

func attachIdempotency(batch *domain.EventBatch, key, clientID string, reqHash [32]byte,
	scope domain.IdempotencyScope, orderID uint64, status domain.IdempotencyStatus,
	response domain.ResponseSummary, matches []domain.MatchSummary, ts int64) {
	if key == "" {
		return
	}
	var copiedMatches []domain.MatchSummary
	if len(matches) > 0 {
		copiedMatches = append([]domain.MatchSummary(nil), matches...)
	}
	batch.IdempotencyKey = key
	batch.IdempotencyResult = &domain.IdempotencyResult{
		ClientID:                clientID,
		Key:                     key,
		Scope:                   scope,
		RequestHash:             reqHash,
		ExecutionStatus:         status,
		OrderID:                 orderID,
		OriginalResponseSummary: response,
		MatchesSummary:          copiedMatches,
		WALSequence:             batch.WALSequence,
		EventSequenceStart:      batch.Events[0].GetEventSeq(),
		EventSequenceEnd:        batch.Events[len(batch.Events)-1].GetEventSeq(),
		CommandSequence:         batch.CommandSequence,
		CreatedAt:               ts,
		RetentionPolicy:         "permanent",
		SchemaVersion:           domain.SchemaVersionV1,
	}
}

func (e *Engine) applyState(state *domain.StateStore, batch domain.EventBatch) (*domain.StateStore, error) {
	if e.applyFn != nil {
		return e.applyFn(state, batch)
	}
	return state.ApplyBatch(batch)
}

// commitBatch is the sole write path for state-changing commands:
// candidate validation -> WAL Append (write+fsync) -> ApplyBatch -> atomic
// StateStore publish. The published StateStore is never modified before the
// WAL record is durable.
func (e *Engine) commitBatch(state *domain.StateStore, batch domain.EventBatch) (*domain.StateStore, error) {
	if err := validateCandidateBatch(state, batch); err != nil {
		return nil, err
	}
	if e.wal == nil {
		return nil, fmt.Errorf("WAL is not configured: %w", ErrInternalState)
	}
	walSeq := e.wal.LastWALSequence()
	if walSeq != state.LastAppliedWALSequence {
		return nil, fmt.Errorf("WAL sequence %d and state WAL sequence %d diverged",
			walSeq, state.LastAppliedWALSequence)
	}
	if err := e.wal.Append(batch); err != nil {
		return nil, fmt.Errorf("WAL append/fsync: %w", err)
	}
	next, err := e.applyState(state, batch)
	if err != nil {
		return nil, fmt.Errorf("apply after WAL success: %w", err)
	}
	if next == nil {
		return nil, errors.New("apply returned nil state")
	}
	e.state.Store(next)
	return next, nil
}

func (e *Engine) replayReply(result domain.IdempotencyResult, spec domain.MarketSpec) Reply {
	reply := Reply{
		CommandSequence:    result.CommandSequence,
		WALSequence:        result.WALSequence,
		EventSequenceStart: result.EventSequenceStart,
		EventSequenceEnd:   result.EventSequenceEnd,
		OrderID:            result.OrderID,
		IdempotentReplay:   true,
	}
	if result.ExecutionStatus == domain.IdempotencyRejected {
		reply.Err = ErrInsufficientLiquidity
		return reply
	}
	if result.Scope == domain.ScopePlaceMarket {
		reply.Matches = make([]MatchedOrder, 0, len(result.MatchesSummary))
		for _, match := range result.MatchesSummary {
			makerID, err := orderIDToInt64(match.MakerOrderID)
			if err != nil {
				reply.Err = err
				return reply
			}
			reply.Matches = append(reply.Matches, MatchedOrder{
				ID:    makerID,
				Price: ticksToFloat(match.Price, spec.PriceScale),
				Size:  unitsToFloat(match.Size, spec.QtyScale),
			})
		}
	}
	return reply
}

func matchesToReply(matches []domain.MatchSummary, spec domain.MarketSpec) ([]MatchedOrder, error) {
	if len(matches) == 0 {
		return nil, nil
	}
	out := make([]MatchedOrder, 0, len(matches))
	for _, match := range matches {
		makerID, err := orderIDToInt64(match.MakerOrderID)
		if err != nil {
			return nil, err
		}
		out = append(out, MatchedOrder{
			ID:    makerID,
			Price: ticksToFloat(match.Price, spec.PriceScale),
			Size:  unitsToFloat(match.Size, spec.QtyScale),
		})
	}
	return out, nil
}

func (e *Engine) executePlaceOrder(cmd Command, args PlaceOrderArgs) Reply {
	state := e.currentState()
	spec, ok := e.markets[args.Market]
	if !ok {
		return Reply{Err: ErrMarketNotFound}
	}
	if args.Type != LimitOrder && args.Type != MarketOrder {
		return Reply{Err: ErrInvalidOrderType}
	}
	priceTicks, qtyUnits, err := resolvePlaceFixed(spec, args)
	if err != nil {
		return e.replyError(err)
	}
	side := domain.SideBid
	if !args.Bid {
		side = domain.SideAsk
	}
	var (
		scope       domain.IdempotencyScope
		orderType   domain.OrderType
		commandType string
	)
	switch args.Type {
	case LimitOrder:
		scope = domain.ScopePlaceLimit
		orderType = domain.OrderTypeLimit
		commandType = domain.CommandTypePlaceLimit
	case MarketOrder:
		scope = domain.ScopePlaceMarket
		orderType = domain.OrderTypeMarket
		commandType = domain.CommandTypePlaceMarket
	}
	reqHash := hashPlaceRequest(scope, args.Market, side, orderType, priceTicks, qtyUnits, args.ClientOrderID)
	if cmd.IdempotencyKey != "" {
		if existing, found := state.LookupIdempotency(cmd.ClientID, scope, cmd.IdempotencyKey); found {
			if existing.RequestHash != reqHash {
				return Reply{Err: ErrIdempotencyConflict}
			}
			reply := e.replayReply(existing, spec)
			if reply.Err != nil && errors.Is(reply.Err, ErrInternalState) {
				reply.Err = e.failStop(reply.Err)
			}
			return reply
		}
	}

	cmdSeq, err := nextValue(state.LastAppliedCommandSequence, "command sequence")
	if err != nil {
		return e.replyError(err)
	}
	walSeq, err := nextValue(state.LastAppliedWALSequence, "wal sequence")
	if err != nil {
		return e.replyError(err)
	}
	eventSeqStart, err := nextValue(state.LastAppliedEventSeq, "event sequence")
	if err != nil {
		return e.replyError(err)
	}
	orderID, err := nextOrderID(state)
	if err != nil {
		return e.replyError(err)
	}
	ts := time.Now().UnixMilli()

	var (
		events     []domain.DomainEvent
		matches    []domain.MatchSummary
		rejected   bool
		status     = domain.IdempotencySucceeded
		response   domain.ResponseSummary
		eventStart = eventSeqStart
	)
	if args.Type == LimitOrder {
		events, err = e.buildLimitEvents(state, args.Market, side, priceTicks, qtyUnits, orderID,
			eventSeqStart, ts, args.ClientOrderID, cmd.RequestID)
		if err != nil {
			return e.replyError(err)
		}
		response = domain.ResponseSummary{HTTPStatus: 200, Outcome: "LIMIT_PLACED", Message: "limit order placed"}
	} else {
		events, matches, rejected, err = e.buildMarketEvents(state, cmd, args, side, priceTicks, qtyUnits,
			orderID, cmdSeq, eventSeqStart, ts)
		if err != nil {
			return e.replyError(err)
		}
		if rejected {
			status = domain.IdempotencyRejected
			response = domain.ResponseSummary{HTTPStatus: 400, Outcome: "ORDER_REJECTED", Message: ErrInsufficientLiquidity.Error()}
		} else {
			response = domain.ResponseSummary{HTTPStatus: 200, Outcome: "MARKET_MATCHED"}
		}
	}
	if len(events) == 0 {
		return e.replyError(fmt.Errorf("%w: empty event plan", ErrInternalState))
	}
	var replyMatches []MatchedOrder
	if args.Type == MarketOrder && !rejected {
		replyMatches, err = matchesToReply(matches, spec)
		if err != nil {
			return e.replyError(err)
		}
	}
	batch := domain.EventBatch{
		SchemaVersion:   domain.SchemaVersionV1,
		WALSequence:     walSeq,
		CommandSequence: cmdSeq,
		CommandType:     commandType,
		RequestID:       cmd.RequestID,
		Events:          events,
		CreatedAt:       ts,
	}
	if cmd.IdempotencyKey != "" {
		attachIdempotency(&batch, cmd.IdempotencyKey, cmd.ClientID, reqHash, scope, orderID,
			status, response, matches, ts)
	}
	if _, err := e.commitBatch(state, batch); err != nil {
		return Reply{Err: e.failStop(err)}
	}
	reply := Reply{
		CommandSequence:    cmdSeq,
		WALSequence:        walSeq,
		EventSequenceStart: eventStart,
		EventSequenceEnd:   events[len(events)-1].GetEventSeq(),
		OrderID:            orderID,
	}
	if rejected {
		reply.Err = ErrInsufficientLiquidity
		return reply
	}
	if args.Type == MarketOrder {
		reply.Matches = replyMatches
	}
	return reply
}

func (e *Engine) buildLimitEvents(state *domain.StateStore, market Market, side domain.Side,
	price domain.PriceTicks, qty domain.QtyUnits, orderID uint64, startSeq uint64, ts int64,
	clientOrderID, requestID string) ([]domain.DomainEvent, error) {
	if startSeq == math.MaxUint64 {
		return nil, fmt.Errorf("%w: event sequence exhausted", ErrInternalState)
	}
	placementSeq, err := nextPlacementSeq(state)
	if err != nil {
		return nil, err
	}
	accepted := &domain.OrderAccepted{
		EventMeta:     makeEventMeta(startSeq, ts, market),
		OrderID:       orderID,
		ClientOrderID: clientOrderID,
		RequestID:     requestID,
		Side:          side,
		OrderType:     domain.OrderTypeLimit,
		Price:         price,
		OriginalSize:  qty,
		OrderVersion:  1,
	}
	if startSeq == math.MaxUint64 {
		return nil, fmt.Errorf("%w: event sequence exhausted", ErrInternalState)
	}
	opened := &domain.OrderOpened{
		EventMeta:     makeEventMeta(startSeq+1, ts, market),
		OrderID:       orderID,
		ClientOrderID: clientOrderID,
		Side:          side,
		Price:         price,
		RemainingSize: qty,
		OrderVersion:  2,
		PlacementSeq:  placementSeq,
	}
	return []domain.DomainEvent{accepted, opened}, nil
}

func (e *Engine) buildMarketEvents(state *domain.StateStore, cmd Command, args PlaceOrderArgs,
	side domain.Side, _ domain.PriceTicks, qty domain.QtyUnits, orderID, cmdSeq uint64,
	startSeq uint64, ts int64) ([]domain.DomainEvent, []domain.MatchSummary, bool, error) {
	book, ok := state.Orderbooks[string(args.Market)]
	if !ok || book == nil {
		return nil, nil, false, fmt.Errorf("%w: market book missing", ErrInternalState)
	}
	var (
		levels    []*domain.Limit
		makerSide domain.Side
	)
	if side == domain.SideBid {
		levels = book.Asks
		makerSide = domain.SideAsk
	} else {
		levels = book.Bids
		makerSide = domain.SideBid
	}

	var totalLiquidity domain.QtyUnits
	for _, level := range levels {
		if level == nil {
			return nil, nil, false, fmt.Errorf("%w: nil book level", ErrInternalState)
		}
		for _, maker := range level.Orders {
			if maker == nil || maker.RemainingSize <= 0 {
				return nil, nil, false, fmt.Errorf("%w: invalid resting order in plan", ErrInternalState)
			}
			next, err := checkedAddQty(totalLiquidity, maker.RemainingSize)
			if err != nil {
				return nil, nil, false, err
			}
			totalLiquidity = next
		}
	}

	if totalLiquidity < qty {
		if startSeq == 0 {
			return nil, nil, false, fmt.Errorf("%w: zero event sequence", ErrInternalState)
		}
		rejected := &domain.OrderRejected{
			EventMeta:     makeEventMeta(startSeq, ts, args.Market),
			OrderID:       orderID,
			ClientOrderID: args.ClientOrderID,
			RequestID:     cmd.RequestID,
			Side:          side,
			OrderType:     domain.OrderTypeMarket,
			Price:         0,
			OriginalSize:  qty,
			Reason:        domain.ReasonInsufficientLiquidity,
			OrderVersion:  1,
		}
		return []domain.DomainEvent{rejected}, nil, true, nil
	}

	if startSeq == math.MaxUint64 {
		return nil, nil, false, fmt.Errorf("%w: event sequence exhausted", ErrInternalState)
	}
	accepted := &domain.OrderAccepted{
		EventMeta:     makeEventMeta(startSeq, ts, args.Market),
		OrderID:       orderID,
		ClientOrderID: args.ClientOrderID,
		RequestID:     cmd.RequestID,
		Side:          side,
		OrderType:     domain.OrderTypeMarket,
		Price:         0,
		OriginalSize:  qty,
		OrderVersion:  1,
	}
	events := []domain.DomainEvent{accepted}
	matches := make([]domain.MatchSummary, 0)
	nextSeq := startSeq
	if nextSeq == math.MaxUint64 {
		return nil, nil, false, fmt.Errorf("%w: event sequence exhausted", ErrInternalState)
	}
	nextSeq++
	takeSeq := func() (uint64, error) {
		if nextSeq == 0 {
			return 0, fmt.Errorf("%w: event sequence exhausted", ErrInternalState)
		}
		seq := nextSeq
		nextSeq++
		return seq, nil
	}

	if state.NextTradeID == 0 || state.NextTradeID == math.MaxUint64 {
		return nil, nil, false, fmt.Errorf("%w: trade id allocator invalid or exhausted", ErrInternalState)
	}
	tradeID := state.NextTradeID
	takerRemaining := qty
	takerFilled := domain.QtyUnits(0)
	takerVersion := uint64(1)

	for _, level := range levels {
		if takerRemaining == 0 {
			break
		}
		if level == nil {
			return nil, nil, false, fmt.Errorf("%w: nil book level", ErrInternalState)
		}
		for _, maker := range level.Orders {
			if takerRemaining == 0 {
				break
			}
			if maker == nil || maker.RemainingSize <= 0 ||
				(maker.Status != domain.StatusOpen && maker.Status != domain.StatusPartiallyFilled) {
				return nil, nil, false, fmt.Errorf("%w: invalid resting maker in plan", ErrInternalState)
			}
			if maker.Side != makerSide {
				return nil, nil, false, fmt.Errorf("%w: maker side mismatch in plan", ErrInternalState)
			}
			matchQty := takerRemaining
			if maker.RemainingSize < matchQty {
				matchQty = maker.RemainingSize
			}
			if matchQty <= 0 {
				return nil, nil, false, fmt.Errorf("%w: zero quantity match", ErrInternalState)
			}
			if tradeID == 0 || tradeID == math.MaxUint64 {
				return nil, nil, false, fmt.Errorf("%w: trade id exhausted", ErrInternalState)
			}
			if takerVersion == math.MaxUint64 || maker.Version == math.MaxUint64 {
				return nil, nil, false, fmt.Errorf("%w: order version exhausted", ErrInternalState)
			}
			makerRemainingAfter := maker.RemainingSize - matchQty
			makerFilledAfter, err := checkedAddQty(maker.FilledSize, matchQty)
			if err != nil {
				return nil, nil, false, err
			}
			takerRemainingAfter := takerRemaining - matchQty
			takerFilledAfter, err := checkedAddQty(takerFilled, matchQty)
			if err != nil {
				return nil, nil, false, err
			}

			tradeSeq, err := takeSeq()
			if err != nil {
				return nil, nil, false, err
			}
			makerSeq, err := takeSeq()
			if err != nil {
				return nil, nil, false, err
			}
			takerSeq, err := takeSeq()
			if err != nil {
				return nil, nil, false, err
			}
			price := level.Price
			makerEventVersion := maker.Version + 1
			takerEventVersion := takerVersion + 1

			events = append(events, &domain.TradeExecuted{
				EventMeta:            makeEventMeta(tradeSeq, ts, args.Market),
				TradeID:              tradeID,
				TakerOrderID:         orderID,
				MakerOrderID:         maker.OrderID,
				Price:                price,
				Quantity:             matchQty,
				TakerSide:            side,
				MakerSide:            makerSide,
				ExpectedTakerVersion: takerVersion,
				ExpectedMakerVersion: maker.Version,
				CommandSequence:      cmdSeq,
				RequestID:            cmd.RequestID,
			})
			if makerRemainingAfter == 0 {
				events = append(events, &domain.OrderFilled{
					EventMeta:            makeEventMeta(makerSeq, ts, args.Market),
					OrderID:              maker.OrderID,
					ClientOrderID:        maker.ClientOrderID,
					TradeID:              tradeID,
					FillSize:             matchQty,
					CumulativeFilledSize: makerFilledAfter,
					RemainingSize:        0,
					OrderVersion:         makerEventVersion,
					ExecutedPrice:        price,
				})
			} else {
				events = append(events, &domain.OrderPartiallyFilled{
					EventMeta:            makeEventMeta(makerSeq, ts, args.Market),
					OrderID:              maker.OrderID,
					ClientOrderID:        maker.ClientOrderID,
					TradeID:              tradeID,
					FillSize:             matchQty,
					CumulativeFilledSize: makerFilledAfter,
					RemainingSize:        makerRemainingAfter,
					OrderVersion:         makerEventVersion,
					ExecutedPrice:        price,
				})
			}
			if takerRemainingAfter == 0 {
				events = append(events, &domain.OrderFilled{
					EventMeta:            makeEventMeta(takerSeq, ts, args.Market),
					OrderID:              orderID,
					ClientOrderID:        args.ClientOrderID,
					TradeID:              tradeID,
					FillSize:             matchQty,
					CumulativeFilledSize: takerFilledAfter,
					RemainingSize:        0,
					OrderVersion:         takerEventVersion,
					ExecutedPrice:        price,
				})
			} else {
				events = append(events, &domain.OrderPartiallyFilled{
					EventMeta:            makeEventMeta(takerSeq, ts, args.Market),
					OrderID:              orderID,
					ClientOrderID:        args.ClientOrderID,
					TradeID:              tradeID,
					FillSize:             matchQty,
					CumulativeFilledSize: takerFilledAfter,
					RemainingSize:        takerRemainingAfter,
					OrderVersion:         takerEventVersion,
					ExecutedPrice:        price,
				})
			}
			matches = append(matches, domain.MatchSummary{
				MakerOrderID: maker.OrderID,
				Price:        price,
				Size:         matchQty,
			})
			takerRemaining = takerRemainingAfter
			takerFilled = takerFilledAfter
			takerVersion = takerEventVersion
			if tradeID == math.MaxUint64-1 {
				tradeID = math.MaxUint64
			} else {
				tradeID++
			}
		}
	}
	if takerRemaining != 0 {
		return nil, nil, false, fmt.Errorf("%w: planned market order not fully filled", ErrInternalState)
	}
	if len(matches) == 0 {
		return nil, nil, false, fmt.Errorf("%w: planned market order produced no matches", ErrInternalState)
	}
	return events, matches, false, nil
}

func (e *Engine) executeCancelOrder(cmd Command, args CancelOrderArgs) Reply {
	state := e.currentState()
	spec, ok := e.markets[args.Market]
	if !ok {
		return Reply{Err: ErrMarketNotFound}
	}
	if args.OrderID <= 0 {
		return Reply{Err: ErrOrderNotFound}
	}
	orderID := uint64(args.OrderID)
	scope := domain.ScopeCancel
	reqHash := hashCancelRequest(scope, args.Market, orderID)
	if cmd.IdempotencyKey != "" {
		if existing, found := state.LookupIdempotency(cmd.ClientID, scope, cmd.IdempotencyKey); found {
			if existing.RequestHash != reqHash {
				return Reply{Err: ErrIdempotencyConflict}
			}
			reply := e.replayReply(existing, spec)
			if reply.Err != nil && errors.Is(reply.Err, ErrInternalState) {
				reply.Err = e.failStop(reply.Err)
			}
			return reply
		}
	}
	order, ok := state.Orders[orderID]
	if !ok || order == nil || order.Market != string(args.Market) ||
		(order.Status != domain.StatusOpen && order.Status != domain.StatusPartiallyFilled) ||
		order.Limit == nil {
		return Reply{Err: ErrOrderNotFound}
	}
	cmdSeq, err := nextValue(state.LastAppliedCommandSequence, "command sequence")
	if err != nil {
		return e.replyError(err)
	}
	walSeq, err := nextValue(state.LastAppliedWALSequence, "wal sequence")
	if err != nil {
		return e.replyError(err)
	}
	eventSeqStart, err := nextValue(state.LastAppliedEventSeq, "event sequence")
	if err != nil {
		return e.replyError(err)
	}
	if order.Version == math.MaxUint64 {
		return e.replyError(fmt.Errorf("%w: order version exhausted", ErrInternalState))
	}
	ts := time.Now().UnixMilli()
	events := []domain.DomainEvent{
		&domain.OrderCanceled{
			EventMeta:            makeEventMeta(eventSeqStart, ts, args.Market),
			OrderID:              orderID,
			ClientOrderID:        order.ClientOrderID,
			RequestID:            cmd.RequestID,
			CanceledSize:         order.RemainingSize,
			CumulativeFilledSize: order.FilledSize,
			RemainingSize:        0,
			OrderVersion:         order.Version + 1,
			Reason:               "CANCELED",
		},
	}
	batch := domain.EventBatch{
		SchemaVersion:   domain.SchemaVersionV1,
		WALSequence:     walSeq,
		CommandSequence: cmdSeq,
		CommandType:     domain.CommandTypeCancel,
		RequestID:       cmd.RequestID,
		Events:          events,
		CreatedAt:       ts,
	}
	if cmd.IdempotencyKey != "" {
		attachIdempotency(&batch, cmd.IdempotencyKey, cmd.ClientID, reqHash, scope, orderID,
			domain.IdempotencySucceeded,
			domain.ResponseSummary{HTTPStatus: 200, Outcome: "CANCELED", Message: "order cancelled"},
			nil, ts)
	}
	if _, err := e.commitBatch(state, batch); err != nil {
		return Reply{Err: e.failStop(err)}
	}
	return Reply{
		CommandSequence:    cmdSeq,
		WALSequence:        walSeq,
		EventSequenceStart: eventSeqStart,
		EventSequenceEnd:   eventSeqStart,
		OrderID:            orderID,
	}
}

func (e *Engine) executeGetBook(args GetBookArgs) Reply {
	state := e.currentState()
	spec, ok := e.markets[args.Market]
	if !ok {
		return Reply{Err: ErrMarketNotFound}
	}
	book, ok := state.Orderbooks[string(args.Market)]
	if !ok || book == nil {
		return Reply{Err: ErrMarketNotFound}
	}
	snapshot := &BookSnapshot{
		Asks: make([]OrderSnapshot, 0),
		Bids: make([]OrderSnapshot, 0),
	}
	var askTotal, bidTotal domain.QtyUnits
	for _, limit := range book.Asks {
		if limit == nil {
			return e.replyError(fmt.Errorf("%w: nil ask limit", ErrInternalState))
		}
		next, err := checkedAddQty(askTotal, limit.TotalVolume)
		if err != nil {
			return e.replyError(err)
		}
		askTotal = next
		for _, order := range limit.Orders {
			if order == nil {
				return e.replyError(fmt.Errorf("%w: nil ask order", ErrInternalState))
			}
			id, err := orderIDToInt64(order.OrderID)
			if err != nil {
				return e.replyError(err)
			}
			snapshot.Asks = append(snapshot.Asks, OrderSnapshot{
				ID:        id,
				Price:     ticksToFloat(order.Price, spec.PriceScale),
				Size:      unitsToFloat(order.RemainingSize, spec.QtyScale),
				Bid:       false,
				Timestamp: order.CreatedAt,
			})
		}
	}
	for _, limit := range book.Bids {
		if limit == nil {
			return e.replyError(fmt.Errorf("%w: nil bid limit", ErrInternalState))
		}
		next, err := checkedAddQty(bidTotal, limit.TotalVolume)
		if err != nil {
			return e.replyError(err)
		}
		bidTotal = next
		for _, order := range limit.Orders {
			if order == nil {
				return e.replyError(fmt.Errorf("%w: nil bid order", ErrInternalState))
			}
			id, err := orderIDToInt64(order.OrderID)
			if err != nil {
				return e.replyError(err)
			}
			snapshot.Bids = append(snapshot.Bids, OrderSnapshot{
				ID:        id,
				Price:     ticksToFloat(order.Price, spec.PriceScale),
				Size:      unitsToFloat(order.RemainingSize, spec.QtyScale),
				Bid:       true,
				Timestamp: order.CreatedAt,
			})
		}
	}
	snapshot.TotalAskVolume = unitsToFloat(askTotal, spec.QtyScale)
	snapshot.TotalBidVolume = unitsToFloat(bidTotal, spec.QtyScale)
	return Reply{Book: snapshot}
}
