package ledger

import (
	"errors"
	"fmt"
	"math"

	"github.com/cloakscn/crypto-exchange/wal"
)

var ErrInvalidOrder = errors.New("ledger: invalid order")

type OrderStatus string

const (
	OrderNew             OrderStatus = "NEW"
	OrderOpen            OrderStatus = "OPEN"
	OrderPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
	OrderFilled          OrderStatus = "FILLED"
	OrderCanceled        OrderStatus = "CANCELED"
	OrderRejected        OrderStatus = "REJECTED"
)

type Order struct {
	OrderID       uint64
	ClientOrderID string
	Market        string
	AccountID     uint64
	ReservationID uint64
	Side          wal.Side
	OrderType     wal.OrderType
	Price         int64
	OriginalSize  int64
	RemainingSize int64
	FilledSize    int64
	CanceledSize  int64
	Status        OrderStatus
	Version       uint64
	PlacementSeq  uint64
	LastTradeID   uint64
	LastEventSeq  uint64
}

func validOrderStatus(value OrderStatus) bool {
	switch value {
	case OrderNew, OrderOpen, OrderPartiallyFilled, OrderFilled, OrderCanceled, OrderRejected:
		return true
	default:
		return false
	}
}

func validateOrderRecord(order Order, state *StateStore) error {
	if order.OrderID == 0 || order.Market == "" || order.AccountID == 0 || order.Version == 0 ||
		order.OriginalSize <= 0 || !validOrderStatus(order.Status) {
		return fmt.Errorf("%w: order %d fields invalid", ErrInvalidOrder, order.OrderID)
	}
	if order.Side != wal.SideBid && order.Side != wal.SideAsk {
		return fmt.Errorf("%w: order %d side %q", ErrInvalidOrder, order.OrderID, order.Side)
	}
	if order.OrderType != wal.OrderLimit && order.OrderType != wal.OrderMarket {
		return fmt.Errorf("%w: order %d type %q", ErrInvalidOrder, order.OrderID, order.OrderType)
	}
	binding, ok := state.Markets[order.Market]
	if !ok {
		return fmt.Errorf("%w: order %d market %q missing", ErrInvalidOrder, order.OrderID, order.Market)
	}
	if order.RemainingSize < 0 || order.FilledSize < 0 || order.CanceledSize < 0 {
		return fmt.Errorf("%w: order %d negative quantity", ErrInvalidOrder, order.OrderID)
	}
	if order.OriginalSize%binding.LotSize != 0 || order.RemainingSize%binding.LotSize != 0 ||
		order.FilledSize%binding.LotSize != 0 || order.CanceledSize%binding.LotSize != 0 {
		return fmt.Errorf("%w: order %d lot size", ErrInvalidOrder, order.OrderID)
	}
	if order.OrderType == wal.OrderLimit {
		if order.Price <= 0 || order.Price%binding.TickSize != 0 {
			return fmt.Errorf("%w: order %d limit price", ErrInvalidOrder, order.OrderID)
		}
	} else if order.Price != 0 {
		return fmt.Errorf("%w: order %d market price must be 0", ErrInvalidOrder, order.OrderID)
	}
	sum, okAdd := checkedAddInt64(order.RemainingSize, order.FilledSize)
	if !okAdd {
		return fmt.Errorf("%w: order %d quantity overflow", ErrInvalidOrder, order.OrderID)
	}
	switch order.Status {
	case OrderRejected:
		if order.ReservationID != 0 || order.RemainingSize != 0 || order.FilledSize != 0 ||
			order.CanceledSize != 0 || order.Price != 0 || order.OrderType != wal.OrderMarket {
			return fmt.Errorf("%w: rejected order %d fields invalid", ErrInvalidOrder, order.OrderID)
		}
		for _, reservation := range state.Reservations {
			if reservation.OrderID == order.OrderID {
				return fmt.Errorf("%w: rejected order %d has reservation", ErrInvalidOrder, order.OrderID)
			}
		}
		return nil
	case OrderNew:
		return fmt.Errorf("%w: order %d still NEW after batch", ErrInvalidOrder, order.OrderID)
	case OrderOpen:
		if order.FilledSize != 0 || order.CanceledSize != 0 || order.RemainingSize != order.OriginalSize {
			return fmt.Errorf("%w: open order %d quantities invalid", ErrInvalidOrder, order.OrderID)
		}
	case OrderPartiallyFilled:
		if order.RemainingSize <= 0 || order.CanceledSize != 0 || order.FilledSize <= 0 || sum != order.OriginalSize {
			return fmt.Errorf("%w: partially filled order %d quantities invalid", ErrInvalidOrder, order.OrderID)
		}
	case OrderFilled:
		if order.RemainingSize != 0 || order.CanceledSize != 0 || order.FilledSize != order.OriginalSize {
			return fmt.Errorf("%w: filled order %d quantities invalid", ErrInvalidOrder, order.OrderID)
		}
	case OrderCanceled:
		if order.RemainingSize != 0 || order.CanceledSize <= 0 || order.FilledSize+order.CanceledSize != order.OriginalSize {
			return fmt.Errorf("%w: canceled order %d quantities invalid", ErrInvalidOrder, order.OrderID)
		}
	}
	if order.ReservationID == 0 {
		return fmt.Errorf("%w: order %d missing reservation", ErrInvalidOrder, order.OrderID)
	}
	account, ok := state.Accounts[order.AccountID]
	if !ok || account.Type != wal.AccountUser {
		return fmt.Errorf("%w: order %d account %d invalid", ErrInvalidOrder, order.OrderID, order.AccountID)
	}
	reservation, ok := state.Reservations[order.ReservationID]
	if !ok || reservation.AccountID != order.AccountID || reservation.OrderID != order.OrderID {
		return fmt.Errorf("%w: order %d reservation %d mismatch", ErrInvalidOrder, order.OrderID, order.ReservationID)
	}
	expectedAsset := binding.BaseAssetID
	if order.Side == wal.SideBid {
		expectedAsset = binding.QuoteAssetID
	}
	if reservation.AssetID != expectedAsset {
		return fmt.Errorf("%w: order %d reservation asset mismatch", ErrInvalidOrder, order.OrderID)
	}
	if orderActive(order) {
		if reservation.Status != wal.ReservationActive || reservation.RemainingAmount <= 0 {
			return fmt.Errorf("%w: active order %d reservation not active", ErrInvalidOrder, order.OrderID)
		}
	} else if reservation.Status != wal.ReservationClosed || reservation.RemainingAmount != 0 {
		return fmt.Errorf("%w: terminal order %d reservation not closed", ErrInvalidOrder, order.OrderID)
	}
	return nil
}

func validateTradingInvariants(state *StateStore) error {
	for market, binding := range state.Markets {
		if binding.Market != market {
			return fmt.Errorf("%w: market map key %q != %q", ErrInvalidState, market, binding.Market)
		}
		if err := validateMarketBinding(binding, state.Assets); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidState, err)
		}
	}
	if len(state.Orderbooks) != len(state.Markets) {
		return fmt.Errorf("%w: orderbook count mismatch", ErrInvalidState)
	}
	var maxPlacement uint64
	for id, order := range state.Orders {
		if order.OrderID != id {
			return fmt.Errorf("%w: order map key %d != orderId %d", ErrInvalidState, id, order.OrderID)
		}
		if err := validateOrderRecord(order, state); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidState, err)
		}
		if order.PlacementSeq > maxPlacement {
			maxPlacement = order.PlacementSeq
		}
	}
	if state.LastPlacementSeq != maxPlacement {
		return fmt.Errorf("%w: lastPlacementSeq %d != max %d", ErrInvalidState, state.LastPlacementSeq, maxPlacement)
	}
	filledByOrder := make(map[uint64]int64)
	for id, trade := range state.Trades {
		if trade.TradeID != id {
			return fmt.Errorf("%w: trade map key %d != tradeId %d", ErrInvalidState, id, trade.TradeID)
		}
		if err := validateTradeSettlementRecord(state, trade); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidState, err)
		}
		if trade.TakerRemainingBefore-trade.TakerRemainingAfter != trade.Quantity ||
			trade.MakerRemainingBefore-trade.MakerRemainingAfter != trade.Quantity {
			return fmt.Errorf("%w: trade %d remaining before/after invalid", ErrInvalidState, id)
		}
		next, ok := checkedAddInt64(filledByOrder[trade.TakerOrderID], trade.Quantity)
		if !ok {
			return fmt.Errorf("%w: trade %d fill overflow", ErrInvalidState, id)
		}
		filledByOrder[trade.TakerOrderID] = next
		next, ok = checkedAddInt64(filledByOrder[trade.MakerOrderID], trade.Quantity)
		if !ok {
			return fmt.Errorf("%w: trade %d fill overflow", ErrInvalidState, id)
		}
		filledByOrder[trade.MakerOrderID] = next
	}
	for id, order := range state.Orders {
		if filledByOrder[id] != order.FilledSize {
			return fmt.Errorf("%w: order %d filled size %d != trades %d", ErrInvalidState, id, order.FilledSize, filledByOrder[id])
		}
	}
	return validateOrderbooks(state)
}

type fundedApplyContext struct {
	batch         wal.EventBatch
	market        string
	binding       MarketBinding
	affected      map[uint64]uint64
	processedFill map[fillKey]bool
	acceptedID    uint64
	rejectedID    uint64
	canceledID    uint64
}

type fillKey struct {
	TradeID uint64
	OrderID uint64
}

func isLegacyReservationBatch(batch wal.EventBatch) bool {
	if len(batch.Events) != 2 {
		return false
	}
	var journal, reservation bool
	for _, event := range batch.Events {
		switch event.Type {
		case wal.EventJournalPosted:
			journal = true
		case wal.EventReservationCreated, wal.EventReservationConsumed, wal.EventReservationReleased:
			reservation = true
		default:
			return false
		}
	}
	return journal && reservation
}

func applyFundedOrderBatch(current *StateStore, batch wal.EventBatch) (*StateStore, error) {
	if !current.Control.FundsTradingEnabled {
		return nil, fmt.Errorf("%w: funds trading disabled", ErrInvalidTransition)
	}
	if len(batch.Events) == 0 {
		return nil, fmt.Errorf("%w: events missing", ErrInvalidBatch)
	}
	var market string
	counts := make(map[wal.EventType]int)
	for _, event := range batch.Events {
		if event.Data.Scope != wal.ScopeMarket || event.Data.Market == "" {
			return nil, fmt.Errorf("%w: %s must be MARKET with non-empty market", ErrInvalidBatch, event.Type)
		}
		if market == "" {
			market = event.Data.Market
		} else if market != event.Data.Market {
			return nil, fmt.Errorf("%w: batch market mismatch", ErrInvalidBatch)
		}
		counts[event.Type]++
	}
	binding, ok := current.Markets[market]
	if !ok {
		return nil, fmt.Errorf("%w: market %q not configured", ErrMarket, market)
	}
	if counts[wal.EventOrderRejected] > 0 {
		if batch.CommandType != wal.CommandPlaceMarket || len(batch.Events) != 1 {
			return nil, fmt.Errorf("%w: OrderRejected must be the only event in a PLACE_MARKET batch", ErrInvalidBatch)
		}
		payload, ok := batch.Events[0].Data.Payload.(*wal.OrderRejectedPayload)
		if !ok || payload == nil {
			return nil, fmt.Errorf("%w: OrderRejected payload type", ErrInvalidBatch)
		}
		working := current.Clone()
		ctx := &fundedApplyContext{batch: batch, market: market, binding: binding, affected: map[uint64]uint64{}, processedFill: map[fillKey]bool{}}
		if err := applyOrderRejected(working, ctx, payload); err != nil {
			return nil, err
		}
		if err := applyAccountVersionChanges(working, batch.AccountVersionChanges, ctx.affected); err != nil {
			return nil, err
		}
		if err := working.validateInvariants(); err != nil {
			return nil, err
		}
		return working, nil
	}
	allowed := map[wal.EventType]bool{
		wal.EventOrderAccepted: true, wal.EventOrderOpened: true, wal.EventTradeExecuted: true,
		wal.EventOrderPartiallyFilled: true, wal.EventOrderFilled: true, wal.EventTradeSettled: true,
		wal.EventReservationCreated: true, wal.EventReservationConsumed: true, wal.EventReservationReleased: true,
		wal.EventJournalPosted: true,
	}
	switch batch.CommandType {
	case wal.CommandPlaceLimit:
		if counts[wal.EventOrderAccepted] != 1 || counts[wal.EventReservationCreated] != 1 {
			return nil, fmt.Errorf("%w: PLACE_LIMIT requires OrderAccepted and ReservationCreated", ErrInvalidBatch)
		}
	case wal.CommandPlaceMarket:
		allowed[wal.EventOrderOpened] = false
		if counts[wal.EventOrderAccepted] != 1 || counts[wal.EventReservationCreated] != 1 {
			return nil, fmt.Errorf("%w: PLACE_MARKET requires OrderAccepted and ReservationCreated", ErrInvalidBatch)
		}
	case wal.CommandCancel:
		allowed = map[wal.EventType]bool{
			wal.EventOrderCanceled: true, wal.EventReservationReleased: true, wal.EventJournalPosted: true,
		}
		if counts[wal.EventOrderCanceled] != 1 || counts[wal.EventReservationReleased] != 1 || counts[wal.EventJournalPosted] != 1 {
			return nil, fmt.Errorf("%w: CANCEL requires OrderCanceled, ReservationReleased, and JournalPosted", ErrInvalidBatch)
		}
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedCommand, batch.CommandType)
	}
	for eventType := range counts {
		if !allowed[eventType] {
			return nil, fmt.Errorf("%w: event %q not allowed in %s batch", ErrInvalidBatch, eventType, batch.CommandType)
		}
	}

	working := current.Clone()
	ctx := &fundedApplyContext{
		batch: batch, market: market, binding: binding,
		affected: map[uint64]uint64{}, processedFill: map[fillKey]bool{},
	}
	for _, event := range batch.Events {
		sequence := event.Data.EventSequence
		switch event.Type {
		case wal.EventOrderAccepted:
			payload, ok := event.Data.Payload.(*wal.OrderAcceptedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: OrderAccepted payload type", ErrInvalidBatch)
			}
			if err := applyOrderAccepted(working, ctx, payload, sequence); err != nil {
				return nil, err
			}
		case wal.EventOrderOpened:
			payload, ok := event.Data.Payload.(*wal.OrderOpenedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: OrderOpened payload type", ErrInvalidBatch)
			}
			if err := applyOrderOpened(working, ctx, payload, sequence); err != nil {
				return nil, err
			}
		case wal.EventTradeExecuted:
			payload, ok := event.Data.Payload.(*wal.TradeExecutedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: TradeExecuted payload type", ErrInvalidBatch)
			}
			if err := applyTradeExecuted(working, ctx, payload, sequence); err != nil {
				return nil, err
			}
		case wal.EventOrderPartiallyFilled:
			payload, ok := event.Data.Payload.(*wal.OrderPartiallyFilledPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: OrderPartiallyFilled payload type", ErrInvalidBatch)
			}
			if err := applyOrderFill(working, ctx, payload.OrderID, payload.ClientOrderID, payload.AccountID, payload.ReservationID,
				payload.TradeID, payload.FillSize, payload.CumulativeFilledSize, payload.RemainingSize, payload.OrderVersion,
				payload.ExecutedPrice, false, sequence); err != nil {
				return nil, err
			}
		case wal.EventOrderFilled:
			payload, ok := event.Data.Payload.(*wal.OrderFilledPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: OrderFilled payload type", ErrInvalidBatch)
			}
			if err := applyOrderFill(working, ctx, payload.OrderID, payload.ClientOrderID, payload.AccountID, payload.ReservationID,
				payload.TradeID, payload.FillSize, payload.CumulativeFilledSize, payload.RemainingSize, payload.OrderVersion,
				payload.ExecutedPrice, true, sequence); err != nil {
				return nil, err
			}
		case wal.EventTradeSettled:
			payload, ok := event.Data.Payload.(*wal.TradeSettledPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: TradeSettled payload type", ErrInvalidBatch)
			}
			if err := applyTradeSettled(working, ctx, payload); err != nil {
				return nil, err
			}
		case wal.EventReservationCreated:
			payload, ok := event.Data.Payload.(*wal.ReservationCreatedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: ReservationCreated payload type", ErrInvalidBatch)
			}
			if err := applyReservationCreatedInBatch(working, ctx, payload, sequence); err != nil {
				return nil, err
			}
		case wal.EventReservationConsumed:
			payload, ok := event.Data.Payload.(*wal.ReservationConsumedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: ReservationConsumed payload type", ErrInvalidBatch)
			}
			if err := applyReservationMutationInBatch(working, ctx, *payload, MutationConsumed, sequence); err != nil {
				return nil, err
			}
		case wal.EventReservationReleased:
			payload, ok := event.Data.Payload.(*wal.ReservationReleasedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: ReservationReleased payload type", ErrInvalidBatch)
			}
			if err := applyReservationMutationInBatch(working, ctx, wal.ReservationConsumedPayload(*payload), MutationReleased, sequence); err != nil {
				return nil, err
			}
		case wal.EventJournalPosted:
			payload, ok := event.Data.Payload.(*wal.JournalPostedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: JournalPosted payload type", ErrInvalidBatch)
			}
			if err := applyOrderJournalPosted(working, ctx, payload, sequence); err != nil {
				return nil, err
			}
		case wal.EventOrderCanceled:
			payload, ok := event.Data.Payload.(*wal.OrderCanceledPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: OrderCanceled payload type", ErrInvalidBatch)
			}
			if err := applyOrderCanceled(working, ctx, payload, sequence); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("%w: event %q", ErrUnsupportedEvent, event.Type)
		}
	}

	targetID := ctx.acceptedID
	if batch.CommandType == wal.CommandCancel {
		targetID = ctx.canceledID
	}
	target, ok := working.Orders[targetID]
	if !ok {
		return nil, fmt.Errorf("%w: target order missing", ErrInvalidOrder)
	}
	if batch.CommandType == wal.CommandPlaceMarket && target.Status != OrderFilled {
		return nil, fmt.Errorf("%w: market order %d not fully filled", ErrInvalidOrder, targetID)
	}
	if batch.CommandType == wal.CommandCancel && target.Status != OrderCanceled {
		return nil, fmt.Errorf("%w: cancel target %d not canceled", ErrInvalidOrder, targetID)
	}
	if batch.CommandType == wal.CommandPlaceLimit && target.Status != OrderOpen &&
		target.Status != OrderPartiallyFilled && target.Status != OrderFilled {
		return nil, fmt.Errorf("%w: limit order %d terminal status %s", ErrInvalidOrder, targetID, target.Status)
	}
	working.rebuildOrderbooks()
	if err := applyAccountVersionChanges(working, batch.AccountVersionChanges, ctx.affected); err != nil {
		return nil, err
	}
	if err := working.validateInvariants(); err != nil {
		return nil, err
	}
	return working, nil
}

func noteAffected(ctx *fundedApplyContext, working *StateStore, accountID uint64) {
	if _, exists := ctx.affected[accountID]; !exists {
		ctx.affected[accountID] = working.Accounts[accountID].Sequence
	}
}

func applyOrderAccepted(working *StateStore, ctx *fundedApplyContext, p *wal.OrderAcceptedPayload, seq uint64) error {
	if ctx.acceptedID != 0 {
		return fmt.Errorf("%w: duplicate OrderAccepted", ErrInvalidOrder)
	}
	if p.OrderID == 0 || p.ReservationID == 0 || p.RequestID == "" || p.RequestID != ctx.batch.RequestID ||
		p.ClientOrderID == "" || p.OrderVersion != 1 || p.OriginalSize <= 0 {
		return fmt.Errorf("%w: OrderAccepted fields invalid", ErrInvalidOrder)
	}
	if _, exists := working.Orders[p.OrderID]; exists {
		return fmt.Errorf("%w: order %d exists", ErrInvalidOrder, p.OrderID)
	}
	if _, exists := working.Reservations[p.ReservationID]; exists {
		return fmt.Errorf("%w: reservation %d exists", ErrInvalidOrder, p.ReservationID)
	}
	if err := validateMarketActive(ctx.binding, working.Accounts, working.Assets, p.AccountID); err != nil {
		return err
	}
	if p.OrderType == wal.OrderLimit {
		if err := validatePriceQty(ctx.binding, p.Price, p.OriginalSize); err != nil {
			return err
		}
	} else if p.OrderType == wal.OrderMarket {
		if p.Price != 0 || p.OriginalSize <= 0 || p.OriginalSize%ctx.binding.LotSize != 0 {
			return fmt.Errorf("%w: OrderAccepted market order price/qty", ErrInvalidOrder)
		}
	} else {
		return fmt.Errorf("%w: OrderAccepted order type", ErrInvalidOrder)
	}
	if p.Side != wal.SideBid && p.Side != wal.SideAsk {
		return fmt.Errorf("%w: OrderAccepted side", ErrInvalidOrder)
	}
	order := Order{
		OrderID: p.OrderID, ClientOrderID: p.ClientOrderID, Market: ctx.market,
		AccountID: p.AccountID, ReservationID: p.ReservationID, Side: p.Side, OrderType: p.OrderType,
		Price: p.Price, OriginalSize: p.OriginalSize, RemainingSize: p.OriginalSize,
		Status: OrderNew, Version: 1, LastEventSeq: seq,
	}
	working.Orders[p.OrderID] = order
	ctx.acceptedID = p.OrderID
	return nil
}

func applyOrderRejected(working *StateStore, ctx *fundedApplyContext, p *wal.OrderRejectedPayload) error {
	if p.OrderID == 0 || p.ReservationID != 0 || p.RequestID == "" || p.RequestID != ctx.batch.RequestID ||
		p.ClientOrderID == "" || p.OrderVersion != 1 || p.OriginalSize <= 0 ||
		p.Reason != wal.OrderRejectedInsufficientLiquidity || p.OrderType != wal.OrderMarket || p.Price != 0 {
		return fmt.Errorf("%w: OrderRejected fields invalid", ErrInvalidOrder)
	}
	if _, exists := working.Orders[p.OrderID]; exists {
		return fmt.Errorf("%w: order %d exists", ErrInvalidOrder, p.OrderID)
	}
	if _, ok := working.Accounts[p.AccountID]; !ok {
		return fmt.Errorf("%w: %d", ErrAccountNotFound, p.AccountID)
	}
	if p.OriginalSize%ctx.binding.LotSize != 0 {
		return fmt.Errorf("%w: OrderRejected quantity", ErrInvalidOrder)
	}
	working.Orders[p.OrderID] = Order{
		OrderID: p.OrderID, ClientOrderID: p.ClientOrderID, Market: ctx.market,
		AccountID: p.AccountID, ReservationID: 0, Side: p.Side, OrderType: p.OrderType,
		Price: 0, OriginalSize: p.OriginalSize, RemainingSize: 0, FilledSize: 0, CanceledSize: 0,
		Status: OrderRejected, Version: 1,
	}
	ctx.rejectedID = p.OrderID
	return nil
}

func applyOrderOpened(working *StateStore, ctx *fundedApplyContext, p *wal.OrderOpenedPayload, seq uint64) error {
	order, ok := working.Orders[p.OrderID]
	if !ok {
		return fmt.Errorf("%w: order %d missing", ErrInvalidOrder, p.OrderID)
	}
	if order.Market != ctx.market || order.OrderType != wal.OrderLimit {
		return fmt.Errorf("%w: OrderOpened market/type mismatch", ErrInvalidOrder)
	}
	if order.Status != OrderNew && order.Status != OrderPartiallyFilled {
		return fmt.Errorf("%w: order %d status %s cannot open", ErrInvalidOrder, order.OrderID, order.Status)
	}
	if order.PlacementSeq != 0 || p.RemainingSize <= 0 || p.RemainingSize != order.RemainingSize ||
		p.Side != order.Side || p.Price != order.Price || p.AccountID != order.AccountID ||
		p.ReservationID != order.ReservationID || p.ClientOrderID != order.ClientOrderID {
		return fmt.Errorf("%w: OrderOpened fields mismatch", ErrInvalidOrder)
	}
	if order.Version == math.MaxUint64 || p.OrderVersion != order.Version+1 ||
		p.PlacementSeq != working.LastPlacementSeq+1 {
		return fmt.Errorf("%w: OrderOpened version/placement", ErrInvalidOrder)
	}
	working.LastPlacementSeq = p.PlacementSeq
	order.Version = p.OrderVersion
	order.PlacementSeq = p.PlacementSeq
	if order.FilledSize == 0 {
		order.Status = OrderOpen
	} else {
		order.Status = OrderPartiallyFilled
	}
	order.LastEventSeq = seq
	working.Orders[order.OrderID] = order
	return nil
}

func applyTradeExecuted(working *StateStore, ctx *fundedApplyContext, p *wal.TradeExecutedPayload, seq uint64) error {
	if p.TradeID == 0 || p.TakerOrderID == 0 || p.MakerOrderID == 0 || p.TakerOrderID == p.MakerOrderID ||
		p.Price <= 0 || p.Quantity <= 0 || p.RequestID == "" || p.RequestID != ctx.batch.RequestID ||
		p.CommandSequence != ctx.batch.CommandSequence || p.TakerSide == p.MakerSide {
		return fmt.Errorf("%w: TradeExecuted fields invalid", ErrInvalidOrder)
	}
	if _, exists := working.Trades[p.TradeID]; exists {
		return fmt.Errorf("%w: trade %d exists", ErrInvalidOrder, p.TradeID)
	}
	taker, ok := working.Orders[p.TakerOrderID]
	if !ok {
		return fmt.Errorf("%w: taker order missing", ErrInvalidOrder)
	}
	maker, ok := working.Orders[p.MakerOrderID]
	if !ok {
		return fmt.Errorf("%w: maker order missing", ErrInvalidOrder)
	}
	if taker.Market != ctx.market || maker.Market != ctx.market || taker.Market != maker.Market {
		return fmt.Errorf("%w: trade market mismatch", ErrInvalidOrder)
	}
	if taker.Side != p.TakerSide || maker.Side != p.MakerSide || maker.OrderType != wal.OrderLimit {
		return fmt.Errorf("%w: trade side/type mismatch", ErrInvalidOrder)
	}
	if taker.Status != OrderNew && taker.Status != OrderPartiallyFilled {
		return fmt.Errorf("%w: taker order status %s", ErrInvalidOrder, taker.Status)
	}
	if maker.Status != OrderOpen && maker.Status != OrderPartiallyFilled {
		return fmt.Errorf("%w: maker order status %s", ErrInvalidOrder, maker.Status)
	}
	if p.ExpectedTakerVersion != taker.Version || p.ExpectedMakerVersion != maker.Version {
		return fmt.Errorf("%w: trade expected versions", ErrInvalidOrder)
	}
	if p.TakerClientOrderID != taker.ClientOrderID || p.MakerClientOrderID != maker.ClientOrderID {
		return fmt.Errorf("%w: trade client order ids", ErrInvalidOrder)
	}
	if p.Price != maker.Price {
		return fmt.Errorf("%w: trade price must equal maker price", ErrInvalidOrder)
	}
	if err := validatePriceQty(ctx.binding, p.Price, p.Quantity); err != nil {
		return err
	}
	if taker.OrderType == wal.OrderLimit {
		if taker.Side == wal.SideBid && p.Price > taker.Price {
			return fmt.Errorf("%w: limit buy price cross", ErrInvalidOrder)
		}
		if taker.Side == wal.SideAsk && p.Price < taker.Price {
			return fmt.Errorf("%w: limit sell price cross", ErrInvalidOrder)
		}
	}
	if p.Quantity > taker.RemainingSize || p.Quantity > maker.RemainingSize {
		return fmt.Errorf("%w: trade quantity exceeds remaining", ErrInvalidOrder)
	}
	if taker.AccountID == maker.AccountID {
		return fmt.Errorf("%w: self trade rejected", ErrInvalidOrder)
	}
	if _, ok := working.Reservations[taker.ReservationID]; !ok {
		return fmt.Errorf("%w: taker reservation missing", ErrInvalidOrder)
	}
	if _, ok := working.Reservations[maker.ReservationID]; !ok {
		return fmt.Errorf("%w: maker reservation missing", ErrInvalidOrder)
	}
	working.Trades[p.TradeID] = Trade{
		TradeID: p.TradeID, Market: ctx.market, TakerOrderID: p.TakerOrderID, MakerOrderID: p.MakerOrderID,
		Price: p.Price, Quantity: p.Quantity, TakerSide: p.TakerSide, MakerSide: p.MakerSide,
		EventSequence: seq, CommandSequence: ctx.batch.CommandSequence,
		TakerRemainingBefore: taker.RemainingSize, TakerRemainingAfter: taker.RemainingSize - p.Quantity,
		MakerRemainingBefore: maker.RemainingSize, MakerRemainingAfter: maker.RemainingSize - p.Quantity,
	}
	return nil
}

func applyOrderFill(working *StateStore, ctx *fundedApplyContext, orderID uint64, clientOrderID string, accountID, reservationID, tradeID uint64,
	fillSize, cumulative, remaining int64, version uint64, executedPrice int64, filled bool, seq uint64) error {
	order, ok := working.Orders[orderID]
	if !ok {
		return fmt.Errorf("%w: fill order %d missing", ErrInvalidOrder, orderID)
	}
	trade, ok := working.Trades[tradeID]
	if !ok {
		return fmt.Errorf("%w: fill trade %d missing", ErrInvalidOrder, tradeID)
	}
	if order.Market != ctx.market || order.OrderID != trade.TakerOrderID && order.OrderID != trade.MakerOrderID ||
		order.ClientOrderID != clientOrderID || order.AccountID != accountID || order.ReservationID != reservationID {
		return fmt.Errorf("%w: fill order linkage mismatch", ErrInvalidOrder)
	}
	if fillSize != trade.Quantity || executedPrice != trade.Price {
		return fmt.Errorf("%w: fill trade quantity/price mismatch", ErrInvalidOrder)
	}
	if order.Status != OrderNew && order.Status != OrderOpen && order.Status != OrderPartiallyFilled {
		return fmt.Errorf("%w: fill order %d status %s", ErrInvalidOrder, orderID, order.Status)
	}
	key := fillKey{TradeID: tradeID, OrderID: orderID}
	if ctx.processedFill[key] {
		return fmt.Errorf("%w: duplicate fill for trade %d order %d", ErrInvalidOrder, tradeID, orderID)
	}
	if fillSize <= 0 || order.RemainingSize < fillSize || order.FilledSize+fillSize != cumulative ||
		order.RemainingSize-fillSize != remaining || order.Version == math.MaxUint64 || version != order.Version+1 {
		return fmt.Errorf("%w: fill quantities/version invalid", ErrInvalidOrder)
	}
	if filled {
		if remaining != 0 {
			return fmt.Errorf("%w: OrderFilled remaining must be 0", ErrInvalidOrder)
		}
		order.Status = OrderFilled
	} else {
		if remaining <= 0 {
			return fmt.Errorf("%w: OrderPartiallyFilled remaining must be >0", ErrInvalidOrder)
		}
		order.Status = OrderPartiallyFilled
	}
	order.FilledSize = cumulative
	order.RemainingSize = remaining
	order.Version = version
	order.LastTradeID = tradeID
	order.LastEventSeq = seq
	ctx.processedFill[key] = true
	working.Orders[orderID] = order
	return nil
}

func applyTradeSettled(working *StateStore, ctx *fundedApplyContext, p *wal.TradeSettledPayload) error {
	if p.TradeID == 0 || p.SettlementGroupID != p.TradeID || p.BuyerAccountID == 0 || p.SellerAccountID == 0 ||
		p.BuyerReservationID == 0 || p.SellerReservationID == 0 || p.BaseAmount <= 0 || p.QuoteAmount <= 0 ||
		p.BuyerConsumedQuote <= 0 || p.BuyerReleasedQuote < 0 || p.SellerConsumedBase <= 0 ||
		p.SellerBaseReleased != 0 || p.QuoteJournalID == 0 || p.BaseJournalID == 0 {
		return fmt.Errorf("%w: TradeSettled fields invalid", ErrInvalidOrder)
	}
	trade, ok := working.Trades[p.TradeID]
	if !ok {
		return fmt.Errorf("%w: TradeSettled trade %d missing", ErrInvalidOrder, p.TradeID)
	}
	if trade.Settlement != nil {
		return fmt.Errorf("%w: TradeSettled duplicate", ErrInvalidOrder)
	}
	taker := working.Orders[trade.TakerOrderID]
	maker := working.Orders[trade.MakerOrderID]
	var buyer, seller Order
	if trade.TakerSide == wal.SideBid {
		buyer, seller = taker, maker
	} else {
		buyer, seller = maker, taker
	}
	if p.BuyerAccountID != buyer.AccountID || p.SellerAccountID != seller.AccountID ||
		p.BuyerReservationID != buyer.ReservationID || p.SellerReservationID != seller.ReservationID ||
		p.BaseAssetID != ctx.binding.BaseAssetID || p.QuoteAssetID != ctx.binding.QuoteAssetID {
		return fmt.Errorf("%w: TradeSettled link mismatch", ErrInvalidOrder)
	}
	quoteAsset := working.Assets[ctx.binding.QuoteAssetID]
	quote, err := quoteAmount(ctx.binding, quoteAsset, trade.Price, trade.Quantity)
	if err != nil || quote <= 0 {
		return fmt.Errorf("%w: TradeSettled quote amount", ErrInvalidOrder)
	}
	if p.BaseAmount != trade.Quantity || p.QuoteAmount != quote || p.BuyerConsumedQuote != quote ||
		p.SellerConsumedBase != trade.Quantity {
		return fmt.Errorf("%w: TradeSettled amounts mismatch", ErrInvalidOrder)
	}
	settlement := &TradeSettlement{
		TradeID: p.TradeID, SettlementGroupID: p.SettlementGroupID,
		BuyerAccountID: p.BuyerAccountID, SellerAccountID: p.SellerAccountID,
		BuyerReservationID: p.BuyerReservationID, SellerReservationID: p.SellerReservationID,
		BaseAssetID: p.BaseAssetID, QuoteAssetID: p.QuoteAssetID,
		BaseAmount: p.BaseAmount, QuoteAmount: p.QuoteAmount,
		BuyerConsumedQuote: p.BuyerConsumedQuote, BuyerReleasedQuote: p.BuyerReleasedQuote,
		SellerConsumedBase: p.SellerConsumedBase, SellerBaseReleased: p.SellerBaseReleased,
		QuoteJournalID: p.QuoteJournalID, BaseJournalID: p.BaseJournalID,
	}
	trade.Settlement = settlement
	working.Trades[trade.TradeID] = trade
	return nil
}

func applyOrderCanceled(working *StateStore, ctx *fundedApplyContext, p *wal.OrderCanceledPayload, seq uint64) error {
	if ctx.canceledID != 0 || p.OrderID == 0 || p.RequestID == "" || p.RequestID != ctx.batch.RequestID ||
		p.ClientOrderID == "" || p.ReservationID == 0 || p.CanceledSize <= 0 || p.CumulativeFilledSize < 0 ||
		p.RemainingSize != 0 || p.OrderVersion < 2 || p.Reason != wal.OrderCanceledByClient {
		return fmt.Errorf("%w: OrderCanceled fields invalid", ErrInvalidOrder)
	}
	order, ok := working.Orders[p.OrderID]
	if !ok {
		return fmt.Errorf("%w: cancel order %d missing", ErrInvalidOrder, p.OrderID)
	}
	if order.Market != ctx.market || order.AccountID != p.AccountID || order.ReservationID != p.ReservationID ||
		order.ClientOrderID != p.ClientOrderID || order.Status != OrderOpen && order.Status != OrderPartiallyFilled ||
		order.RemainingSize != p.CanceledSize || order.FilledSize != p.CumulativeFilledSize ||
		order.Version == math.MaxUint64 || p.OrderVersion != order.Version+1 {
		return fmt.Errorf("%w: OrderCanceled state mismatch", ErrInvalidOrder)
	}
	order.CanceledSize = p.CanceledSize
	order.RemainingSize = 0
	order.Status = OrderCanceled
	order.Version = p.OrderVersion
	order.LastEventSeq = seq
	working.Orders[order.OrderID] = order
	ctx.canceledID = order.OrderID
	return nil
}

func applyOrderJournalPosted(working *StateStore, ctx *fundedApplyContext, payload *wal.JournalPostedPayload, seq uint64) error {
	journal := buildJournalFromPayload(payload, seq, ctx.batch.CommandSequence)
	if journal.SourceType == wal.JournalSimulatedCredit {
		return fmt.Errorf("%w: simulated credit not allowed in order batch", ErrInvalidJournal)
	}
	if err := validateJournalFields(journal); err != nil {
		return err
	}
	if _, exists := working.Journals[journal.JournalID]; exists {
		return fmt.Errorf("%w: %d", ErrDuplicateJournal, journal.JournalID)
	}
	sourceKey := journalSourceKey(journal)
	if _, exists := working.JournalSources[sourceKey]; exists {
		return fmt.Errorf("%w: %+v", ErrDuplicateSource, sourceKey)
	}
	if err := projectJournal(journal, working.Accounts, working.Assets, working.Balances, working.SystemBalances); err != nil {
		return err
	}
	working.Journals[journal.JournalID] = journal
	working.JournalSources[sourceKey] = journal.JournalID
	for _, posting := range journal.Postings {
		noteAffected(ctx, working, posting.AccountID)
	}
	return nil
}

func applyReservationCreatedInBatch(working *StateStore, ctx *fundedApplyContext, p *wal.ReservationCreatedPayload, seq uint64) error {
	if p.ReservationID == 0 || p.AccountID == 0 || p.OrderID == 0 || !validAssetID(p.AssetID) ||
		p.InitialAmount <= 0 || p.RemainingAmount != p.InitialAmount || p.ConsumedAmount != 0 ||
		p.ReleasedAmount != 0 || p.Status != wal.ReservationActive || p.Version != 1 ||
		p.FundingJournalID == 0 || p.SourceOrdinal != 1 {
		return fmt.Errorf("%w: ReservationCreated fields invalid", ErrInvalidReservation)
	}
	order, ok := working.Orders[p.OrderID]
	if !ok || order.Market != ctx.market || order.AccountID != p.AccountID || order.ReservationID != p.ReservationID ||
		order.Status != OrderNew {
		return fmt.Errorf("%w: ReservationCreated order linkage mismatch", ErrInvalidReservation)
	}
	if err := validateMarketActive(ctx.binding, working.Accounts, working.Assets, p.AccountID); err != nil {
		return err
	}
	if _, exists := working.Reservations[p.ReservationID]; exists {
		return fmt.Errorf("%w: reservation %d exists", ErrInvalidReservation, p.ReservationID)
	}
	expectedAsset := ctx.binding.BaseAssetID
	if order.Side == wal.SideBid {
		expectedAsset = ctx.binding.QuoteAssetID
	}
	if p.AssetID != expectedAsset {
		return fmt.Errorf("%w: ReservationCreated asset mismatch", ErrInvalidReservation)
	}
	reservation := Reservation{
		ReservationID: p.ReservationID, AccountID: p.AccountID, OrderID: p.OrderID, AssetID: p.AssetID,
		InitialAmount: p.InitialAmount, RemainingAmount: p.RemainingAmount,
		ConsumedAmount: p.ConsumedAmount, ReleasedAmount: p.ReleasedAmount,
		Version: p.Version, Status: p.Status,
	}
	if journal, exists := working.Journals[p.FundingJournalID]; exists {
		if err := validateFundingJournal(journal, reservation, working.Accounts); err != nil {
			return err
		}
	}
	entry := ReservationEntry{
		ReservationID: p.ReservationID, EventSequence: seq, CommandSequence: ctx.batch.CommandSequence,
		SourceType: wal.ReservationOrderFunding, SourceID: p.OrderID, SourceOrdinal: 1,
		MutationType: MutationCreated, Reason: reservationReasonOrderFunding,
		Amount: p.InitialAmount, RemainingBefore: 0, RemainingAfter: p.InitialAmount, JournalID: p.FundingJournalID,
	}
	entryKey := reservationEntryKey(entry)
	if _, exists := working.ReservationEntries[entryKey]; exists {
		return fmt.Errorf("%w: duplicate reservation entry", ErrInvalidReservation)
	}
	sourceKey := reservationEntrySourceKey(entry)
	if _, exists := working.ReservationEntrySources[sourceKey]; exists {
		return fmt.Errorf("%w: duplicate reservation entry source", ErrInvalidReservation)
	}
	working.Reservations[p.ReservationID] = reservation
	working.ReservationEntries[entryKey] = entry
	working.ReservationEntrySources[sourceKey] = entryKey
	return nil
}

func applyReservationMutationInBatch(working *StateStore, ctx *fundedApplyContext, p wal.ReservationConsumedPayload, mutation MutationType, seq uint64) error {
	if p.ReservationID == 0 || p.SourceID == 0 || p.SourceOrdinal == 0 || p.JournalID == 0 ||
		p.Amount <= 0 || p.RemainingBefore < 0 || p.RemainingAfter < 0 {
		return fmt.Errorf("%w: reservation mutation fields invalid", ErrInvalidReservation)
	}
	if !validReservationSourceType(p.SourceType) || !validReservationReason(p.Reason) {
		return fmt.Errorf("%w: reservation mutation enums invalid", ErrInvalidReservation)
	}
	reservation, exists := working.Reservations[p.ReservationID]
	if !exists || reservation.Status != wal.ReservationActive || reservation.RemainingAmount <= 0 {
		return fmt.Errorf("%w: reservation %d not active", ErrInvalidReservation, p.ReservationID)
	}
	if p.RemainingBefore != reservation.RemainingAmount || p.Amount > p.RemainingBefore ||
		p.RemainingAfter != p.RemainingBefore-p.Amount {
		return fmt.Errorf("%w: reservation %d remaining chain invalid", ErrInvalidReservation, p.ReservationID)
	}
	if mutation == MutationConsumed {
		if p.SourceType != wal.ReservationTradeSettlement || p.Reason != wal.ReservationReasonTradeSettlement {
			return fmt.Errorf("%w: consumed source/reason", ErrInvalidReservation)
		}
	} else if mutation == MutationReleased {
		if p.SourceType == wal.ReservationOrderCancellation {
			if p.Reason != wal.ReservationReasonOrderCancellation {
				return fmt.Errorf("%w: cancel release reason", ErrInvalidReservation)
			}
		} else if p.SourceType == wal.ReservationTradeSettlement {
			if p.Reason != wal.ReservationReasonPriceImprovement {
				return fmt.Errorf("%w: trade release reason", ErrInvalidReservation)
			}
		} else {
			return fmt.Errorf("%w: release source type", ErrInvalidReservation)
		}
	} else {
		return fmt.Errorf("%w: mutation type", ErrInvalidReservation)
	}
	if journal, ok := working.Journals[p.JournalID]; ok {
		if journal.ReservationID != p.ReservationID || journal.AssetID != reservation.AssetID ||
			journal.SourceType != wal.JournalSourceType(p.SourceType) || journal.SourceID != p.SourceID {
			return fmt.Errorf("%w: reservation %d journal link mismatch", ErrInvalidReservation, p.ReservationID)
		}
		if p.SourceType == wal.ReservationOrderCancellation {
			if err := validateCancelJournal(journal, reservation, p.Amount, working.Accounts); err != nil {
				return err
			}
		}
	}
	updated := reservation
	updated.RemainingAmount = p.RemainingAfter
	if mutation == MutationConsumed {
		next, ok := checkedAddInt64(updated.ConsumedAmount, p.Amount)
		if !ok {
			return fmt.Errorf("%w: consumed overflow", ErrInvalidReservation)
		}
		updated.ConsumedAmount = next
	} else {
		next, ok := checkedAddInt64(updated.ReleasedAmount, p.Amount)
		if !ok {
			return fmt.Errorf("%w: released overflow", ErrInvalidReservation)
		}
		updated.ReleasedAmount = next
	}
	if updated.Version == math.MaxUint64 {
		return fmt.Errorf("%w: reservation version overflow", ErrInvalidReservation)
	}
	updated.Version++
	if updated.RemainingAmount == 0 {
		updated.Status = wal.ReservationClosed
	} else {
		updated.Status = wal.ReservationActive
	}
	if err := validateReservationRecord(updated, working.Accounts, working.Assets); err != nil {
		return err
	}
	entry := ReservationEntry{
		ReservationID: p.ReservationID, EventSequence: seq, CommandSequence: ctx.batch.CommandSequence,
		SourceType: p.SourceType, SourceID: p.SourceID, SourceOrdinal: p.SourceOrdinal,
		MutationType: mutation, Reason: p.Reason, Amount: p.Amount,
		RemainingBefore: p.RemainingBefore, RemainingAfter: p.RemainingAfter, JournalID: p.JournalID,
	}
	if err := validateReservationEntryFields(entry); err != nil {
		return err
	}
	entryKey := reservationEntryKey(entry)
	if _, exists := working.ReservationEntries[entryKey]; exists {
		return fmt.Errorf("%w: duplicate reservation entry", ErrInvalidReservation)
	}
	sourceKey := reservationEntrySourceKey(entry)
	if _, exists := working.ReservationEntrySources[sourceKey]; exists {
		return fmt.Errorf("%w: duplicate reservation entry source", ErrInvalidReservation)
	}
	working.Reservations[updated.ReservationID] = updated
	working.ReservationEntries[entryKey] = entry
	working.ReservationEntrySources[sourceKey] = entryKey
	return nil
}
