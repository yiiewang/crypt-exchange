package engine

import (
	"errors"
	"fmt"
	"math"
	"math/big"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/matching"
	"github.com/cloakscn/crypto-exchange/wal"
)

type preparedCommand struct {
	commandType wal.CommandType
	meta        matching.CommandMeta
	binding     ledger.MarketBinding
	hasBinding  bool
	createdAt   int64
	plan        func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error)
}

func validateCommandIdentity(cmd Command) error {
	if !ledger.ValidVisibleASCII(cmd.ClientID, ledger.MaxClientIDLength) {
		return fmt.Errorf("%w: invalid clientId", ErrInvalidCommand)
	}
	if !ledger.ValidVisibleASCII(cmd.IdempotencyKey, ledger.MaxKeyLength) {
		return fmt.Errorf("%w: invalid idempotencyKey", ErrInvalidCommand)
	}
	if !ledger.ValidVisibleASCII(cmd.RequestID, ledger.MaxRequestIDLen) {
		return fmt.Errorf("%w: invalid requestId", ErrInvalidCommand)
	}
	return nil
}

func requestHashMeta(cmd Command) ledger.RequestHashMeta {
	return ledger.RequestHashMeta{
		ClientID:       cmd.ClientID,
		IdempotencyKey: cmd.IdempotencyKey,
		RequestID:      cmd.RequestID,
	}
}

func orderIDToInt64(id uint64) (int64, error) {
	if id == 0 || id > math.MaxInt64 {
		return 0, fmt.Errorf("%w: order id %d out of int64 range", ErrInternalState, id)
	}
	return int64(id), nil
}

func ticksToFloat(price int64, scale int64) float64 {
	return float64(price) / float64(scale)
}

func unitsToFloat(qty int64, scale int64) float64 {
	return float64(qty) / float64(scale)
}

// floatToScaledInt converts a legacy in-process float64 argument without any
// decimal formatting or rounding: the exact binary rational multiplied by the
// configured scale must be an integer. HTTP callers must use UseNumber/raw
// decimal parsing instead; this adapter exists only for legacy Go callers.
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

func resolvePlaceFixed(binding ledger.MarketBinding, args PlaceOrderArgs) (int64, int64, error) {
	if binding.PriceScale <= 0 || binding.QtyScale <= 0 || binding.TickSize <= 0 || binding.LotSize <= 0 {
		return 0, 0, fmt.Errorf("%w: invalid market binding", ErrInternalState)
	}
	var (
		priceTicks int64
		qtyUnits   int64
	)
	if args.UseFixedPoint {
		priceTicks = int64(args.PriceTicks)
		qtyUnits = int64(args.QtyUnits)
	} else {
		size, err := floatToScaledInt(args.Size, binding.QtyScale, "size")
		if err != nil {
			return 0, 0, err
		}
		qtyUnits = size
		if args.Type == LimitOrder {
			price, err := floatToScaledInt(args.Price, binding.PriceScale, "price")
			if err != nil {
				return 0, 0, err
			}
			priceTicks = price
		}
	}
	if qtyUnits <= 0 {
		return 0, 0, fmt.Errorf("%w: size must be positive", ErrInvalidCommand)
	}
	if qtyUnits%binding.LotSize != 0 {
		return 0, 0, fmt.Errorf("%w: size is not a multiple of LotSize", ErrInvalidCommand)
	}
	if args.Type == LimitOrder {
		if priceTicks <= 0 {
			return 0, 0, fmt.Errorf("%w: price must be positive", ErrInvalidCommand)
		}
		if priceTicks%binding.TickSize != 0 {
			return 0, 0, fmt.Errorf("%w: price is not a multiple of TickSize", ErrInvalidCommand)
		}
	} else {
		priceTicks = 0
	}
	return priceTicks, qtyUnits, nil
}

func (e *Engine) applyState(state *ledger.StateStore, batch wal.EventBatch, expected uint64) (*ledger.StateStore, error) {
	if e.applyFn != nil {
		return e.applyFn(state, batch, expected)
	}
	return ledger.ApplyBatch(state, batch, expected)
}

func isInternalApplyError(err error) bool {
	return errors.Is(err, ledger.ErrInvalidState) ||
		errors.Is(err, ledger.ErrInvalidBatch) ||
		errors.Is(err, ledger.ErrInvalidIdempotency) ||
		errors.Is(err, ledger.ErrNilState) ||
		errors.Is(err, ledger.ErrUnsupportedCommand) ||
		errors.Is(err, ledger.ErrUnsupportedEvent) ||
		errors.Is(err, ledger.ErrInvalidOrder) ||
		errors.Is(err, ledger.ErrInvalidJournal) ||
		errors.Is(err, ledger.ErrInvalidReservation) ||
		errors.Is(err, ledger.ErrAccountVersionMismatch)
}

func validatePlannedBatch(batch wal.EventBatch, meta matching.CommandMeta, expected, commandSequence, firstEventSequence uint64, createdAt int64) error {
	if batch.WALSequence != expected {
		return fmt.Errorf("%w: planned batch WALSequence %d != expected %d", ErrInternalState, batch.WALSequence, expected)
	}
	if batch.CommandSequence != commandSequence {
		return fmt.Errorf("%w: planned batch CommandSequence %d != expected %d", ErrInternalState, batch.CommandSequence, commandSequence)
	}
	if batch.CommandType != meta.Scope {
		return fmt.Errorf("%w: planned batch CommandType %q != scope %q", ErrInternalState, batch.CommandType, meta.Scope)
	}
	if batch.RequestID != meta.RequestID {
		return fmt.Errorf("%w: planned batch requestId mismatch", ErrInternalState)
	}
	if batch.IdempotencyKey == nil || *batch.IdempotencyKey != meta.IdempotencyKey {
		return fmt.Errorf("%w: planned batch idempotency key mismatch", ErrInternalState)
	}
	if batch.CreatedAt != createdAt || batch.CreatedAt < 0 {
		return fmt.Errorf("%w: planned batch createdAt %d does not match command timestamp %d", ErrInternalState, batch.CreatedAt, createdAt)
	}
	if batch.AccountVersionChanges == nil {
		return fmt.Errorf("%w: planned batch accountVersionChanges missing", ErrInternalState)
	}
	if len(batch.Events) == 0 {
		return fmt.Errorf("%w: planned batch has no events", ErrInternalState)
	}
	if batch.Events[0].Data.EventSequence != firstEventSequence {
		return fmt.Errorf("%w: planned first event sequence %d != expected %d", ErrInternalState, batch.Events[0].Data.EventSequence, firstEventSequence)
	}
	prev := uint64(0)
	for i, event := range batch.Events {
		if event.Type != event.Data.EventType {
			return fmt.Errorf("%w: planned event %d type mismatch", ErrInternalState, i)
		}
		if event.Data.EventSequence == 0 {
			return fmt.Errorf("%w: planned event %d has zero sequence", ErrInternalState, i)
		}
		if i > 0 && event.Data.EventSequence != prev+1 {
			return fmt.Errorf("%w: planned event %d sequence %d does not follow %d", ErrInternalState, i, event.Data.EventSequence, prev)
		}
		prev = event.Data.EventSequence
	}
	result := batch.IdempotencyResult
	if result == nil {
		return fmt.Errorf("%w: planned batch idempotency result missing", ErrInternalState)
	}
	if result.ClientID != meta.ClientID || result.Key != meta.IdempotencyKey || result.Scope != meta.Scope || result.RequestHash != meta.RequestHash {
		return fmt.Errorf("%w: planned idempotency result metadata mismatch", ErrInternalState)
	}
	if result.RequestHash == ([32]byte{}) {
		return fmt.Errorf("%w: planned idempotency result has zero request hash", ErrInternalState)
	}
	if result.WALSequence != expected || result.CommandSequence != commandSequence ||
		result.EventSequenceStart != batch.Events[0].Data.EventSequence ||
		result.EventSequenceEnd != batch.Events[len(batch.Events)-1].Data.EventSequence {
		return fmt.Errorf("%w: planned idempotency result sequence mismatch", ErrInternalState)
	}
	if result.CreatedAt != createdAt {
		return fmt.Errorf("%w: planned idempotency result createdAt mismatch", ErrInternalState)
	}
	if result.ExpiresAt != nil || result.RetentionPolicy != wal.RetentionPolicyPermanent {
		return fmt.Errorf("%w: planned idempotency result retention invalid", ErrInternalState)
	}
	return nil
}

func verifyCandidateRecord(record ledger.IdempotencyRecord, meta matching.CommandMeta, expected, commandSequence uint64) error {
	if record.RequestHash != meta.RequestHash {
		return fmt.Errorf("%w: candidate idempotency hash mismatch", ErrInternalState)
	}
	result := record.Result
	if result.ClientID != meta.ClientID || result.Key != meta.IdempotencyKey || result.Scope != meta.Scope || result.RequestHash != meta.RequestHash {
		return fmt.Errorf("%w: candidate idempotency result metadata mismatch", ErrInternalState)
	}
	if result.WALSequence != expected || result.CommandSequence != commandSequence {
		return fmt.Errorf("%w: candidate idempotency result sequence mismatch", ErrInternalState)
	}
	return nil
}

func (e *Engine) buildReplyFromRecord(key ledger.IdempotencyKey, record ledger.IdempotencyRecord, replay bool, binding *ledger.MarketBinding) (Reply, error) {
	result := record.Result
	if record.RequestHash != result.RequestHash {
		return Reply{}, fmt.Errorf("%w: idempotency record hash does not match result", ErrInternalState)
	}
	if result.ClientID != key.ClientID || result.Scope != key.Scope || result.Key != key.Key {
		return Reply{}, fmt.Errorf("%w: idempotency record key does not match result", ErrInternalState)
	}
	if result.ResultKind == "" || result.OriginalResponseSummary.Outcome == "" {
		return Reply{}, fmt.Errorf("%w: idempotency result is incomplete", ErrInternalState)
	}
	reply := Reply{
		CommandSequence:    result.CommandSequence,
		WALSequence:        result.WALSequence,
		EventSequenceStart: result.EventSequenceStart,
		EventSequenceEnd:   result.EventSequenceEnd,
		IdempotentReplay:   replay,
	}
	if result.OrderID != nil {
		reply.OrderID = *result.OrderID
	}
	summary := result.OriginalResponseSummary
	reply.OriginalResponseSummary = &summary
	if result.ManagementResult != nil {
		reply.ManagementResult = cloneManagementResult(result.ManagementResult)
	}
	if result.MatchesSummary != nil {
		matches := make([]wal.MatchSummary, len(*result.MatchesSummary))
		copy(matches, *result.MatchesSummary)
		reply.MatchesSummary = matches
	}
	switch result.ExecutionStatus {
	case wal.ExecutionRejected:
		if result.MatchesSummary == nil {
			return Reply{}, fmt.Errorf("%w: rejected order result missing matchesSummary", ErrInternalState)
		}
		reply.Err = ErrInsufficientLiquidity
		return reply, nil
	case wal.ExecutionSucceeded:
		if key.Scope == wal.CommandPlaceMarket {
			if result.MatchesSummary == nil {
				return Reply{}, fmt.Errorf("%w: market order result missing matchesSummary", ErrInternalState)
			}
			if binding == nil {
				return Reply{}, fmt.Errorf("%w: market binding missing for market order reply", ErrInternalState)
			}
			matches := make([]MatchedOrder, 0, len(*result.MatchesSummary))
			for _, match := range *result.MatchesSummary {
				makerID, err := orderIDToInt64(match.MakerOrderID)
				if err != nil {
					return Reply{}, err
				}
				matches = append(matches, MatchedOrder{
					ID:    makerID,
					Price: ticksToFloat(match.Price, binding.PriceScale),
					Size:  unitsToFloat(match.Size, binding.QtyScale),
				})
			}
			reply.Matches = matches
		}
		return reply, nil
	default:
		return Reply{}, fmt.Errorf("%w: invalid execution status %q", ErrInternalState, result.ExecutionStatus)
	}
}

func (e *Engine) commitPrepared(prep preparedCommand) Reply {
	state := e.state.Load()
	if state == nil {
		return Reply{Err: e.failStop(fmt.Errorf("%w: nil published state", ErrInternalState))}
	}
	key := ledger.IdempotencyKey{ClientID: prep.meta.ClientID, Scope: prep.commandType, Key: prep.meta.IdempotencyKey}
	if record, ok := state.IdempotencyIndex[key]; ok {
		if record.RequestHash != prep.meta.RequestHash {
			return Reply{Err: ErrIdempotencyConflict}
		}
		var binding *ledger.MarketBinding
		if prep.hasBinding {
			b := prep.binding
			binding = &b
		}
		reply, err := e.buildReplyFromRecord(key, record, true, binding)
		if err != nil {
			return Reply{Err: e.failStop(err)}
		}
		return reply
	}

	if state.Cursors.LastAppliedWALSequence == math.MaxUint64 {
		return Reply{Err: e.failStop(fmt.Errorf("%w: WAL sequence cursor exhausted", ErrInternalState))}
	}
	expected := state.Cursors.LastAppliedWALSequence + 1
	if e.wal == nil {
		return Reply{Err: e.failStop(fmt.Errorf("%w: WAL is not configured", ErrInternalState))}
	}
	lastWAL := e.wal.LastWALSequence()
	if state.Cursors.LastAppliedWALSequence != lastWAL {
		return Reply{Err: e.failStop(fmt.Errorf("%w: state WAL sequence %d != WAL last sequence %d",
			ErrInternalState, state.Cursors.LastAppliedWALSequence, lastWAL))}
	}
	nextSeq, err := e.wal.NextSequence()
	if err != nil {
		return Reply{Err: e.failStop(fmt.Errorf("wal next sequence: %w", err))}
	}
	if nextSeq != expected {
		return Reply{Err: e.failStop(fmt.Errorf("%w: WAL next sequence %d != expected %d", ErrInternalState, nextSeq, expected))}
	}
	if uint64(len(state.IdempotencyIndex)) >= state.MaxIdempotencyEntries {
		return Reply{Err: fmt.Errorf("%w: idempotency index capacity reached", ledger.ErrResourceLimit)}
	}
	if state.Cursors.LastAppliedCommandSequence == math.MaxUint64 || state.Cursors.LastAppliedEventSequence == math.MaxUint64 {
		return Reply{Err: e.failStop(fmt.Errorf("%w: command or event sequence cursor exhausted", ErrInternalState))}
	}
	commandSequence := state.Cursors.LastAppliedCommandSequence + 1
	firstEventSequence := state.Cursors.LastAppliedEventSequence + 1

	batch, err := prep.plan(state, expected, commandSequence, firstEventSequence)
	if err != nil {
		return Reply{Err: err}
	}
	if err := validatePlannedBatch(batch, prep.meta, expected, commandSequence, firstEventSequence, prep.createdAt); err != nil {
		return Reply{Err: e.failStop(err)}
	}
	candidate, err := e.applyState(state, batch, expected)
	if err != nil {
		if isInternalApplyError(err) {
			return Reply{Err: e.failStop(fmt.Errorf("apply batch: %w", err))}
		}
		return Reply{Err: err}
	}
	if candidate == nil {
		return Reply{Err: e.failStop(fmt.Errorf("%w: apply returned nil state", ErrInternalState))}
	}
	record, ok := candidate.IdempotencyIndex[key]
	if !ok {
		return Reply{Err: e.failStop(fmt.Errorf("%w: candidate missing idempotency record", ErrInternalState))}
	}
	if err := verifyCandidateRecord(record, prep.meta, expected, commandSequence); err != nil {
		return Reply{Err: e.failStop(err)}
	}
	var binding *ledger.MarketBinding
	if prep.hasBinding {
		b := prep.binding
		binding = &b
	}
	reply, err := e.buildReplyFromRecord(key, record, false, binding)
	if err != nil {
		return Reply{Err: e.failStop(err)}
	}

	seq, err := e.wal.AppendExpected(expected, batch)
	if err != nil {
		return Reply{Err: e.failStop(fmt.Errorf("wal append/fsync: %w", err))}
	}
	if seq != expected {
		return Reply{Err: e.failStop(fmt.Errorf("%w: WAL returned sequence %d != expected %d", ErrInternalState, seq, expected))}
	}
	e.state.Store(candidate)
	return reply
}

func (e *Engine) preparePlaceOrder(cmd Command, args PlaceOrderArgs) (preparedCommand, error) {
	if args.Type != LimitOrder && args.Type != MarketOrder {
		return preparedCommand{}, ErrInvalidOrderType
	}
	binding, ok := e.markets[args.Market]
	if !ok {
		return preparedCommand{}, ErrMarketNotFound
	}
	if args.AccountID == 0 {
		return preparedCommand{}, fmt.Errorf("%w: accountId must be >=1", ErrInvalidCommand)
	}
	if !wal.ValidClientOrderID(args.ClientOrderID) {
		return preparedCommand{}, fmt.Errorf("%w: invalid clientOrderId", ErrInvalidCommand)
	}
	priceTicks, qtyUnits, err := resolvePlaceFixed(binding, args)
	if err != nil {
		return preparedCommand{}, err
	}
	if err := validateCommandIdentity(cmd); err != nil {
		return preparedCommand{}, err
	}
	side := wal.SideAsk
	if args.Bid {
		side = wal.SideBid
	}
	scope := wal.CommandPlaceLimit
	if args.Type == MarketOrder {
		scope = wal.CommandPlaceMarket
	}
	meta := matching.CommandMeta{
		ClientID:       cmd.ClientID,
		IdempotencyKey: cmd.IdempotencyKey,
		Scope:          scope,
		RequestID:      cmd.RequestID,
		AccountID:      args.AccountID,
	}
	hashMeta := requestHashMeta(cmd)
	if args.Type == LimitOrder {
		meta.RequestHash = ledger.PlaceLimitRequestHash(hashMeta, string(args.Market), args.AccountID, side, priceTicks, qtyUnits, args.ClientOrderID)
	} else {
		meta.RequestHash = ledger.PlaceMarketRequestHash(hashMeta, string(args.Market), args.AccountID, side, qtyUnits, args.ClientOrderID)
	}
	createdAt := e.now()
	market := args.Market
	clientOrderID := args.ClientOrderID
	orderType := args.Type
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		in := matching.PlaceInput{
			Meta:               meta,
			Market:             string(market),
			Side:               side,
			Price:              priceTicks,
			Quantity:           qtyUnits,
			ClientOrderID:      clientOrderID,
			OrderID:            state.Cursors.NextOrderID,
			ReservationID:      state.Cursors.NextReservationID,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			FirstTradeID:       state.Cursors.NextTradeID,
			FirstJournalID:     state.Cursors.NextJournalID,
			CreatedAt:          createdAt,
		}
		if orderType == LimitOrder {
			return matching.PlanLimit(state, in)
		}
		return matching.PlanMarket(state, in)
	}
	return preparedCommand{
		commandType: scope,
		meta:        meta,
		binding:     binding,
		hasBinding:  true,
		createdAt:   createdAt,
		plan:        plan,
	}, nil
}

func (e *Engine) prepareCancelOrder(cmd Command, args CancelOrderArgs) (preparedCommand, error) {
	binding, ok := e.markets[args.Market]
	if !ok {
		return preparedCommand{}, ErrMarketNotFound
	}
	if args.OrderID == 0 {
		return preparedCommand{}, ErrOrderNotFound
	}
	if args.AccountID == 0 {
		return preparedCommand{}, fmt.Errorf("%w: accountId must be >=1", ErrInvalidCommand)
	}
	if err := validateCommandIdentity(cmd); err != nil {
		return preparedCommand{}, err
	}
	meta := matching.CommandMeta{
		ClientID:       cmd.ClientID,
		IdempotencyKey: cmd.IdempotencyKey,
		Scope:          wal.CommandCancel,
		RequestID:      cmd.RequestID,
		AccountID:      args.AccountID,
	}
	meta.RequestHash = ledger.CancelRequestHash(requestHashMeta(cmd), string(args.Market), args.AccountID, args.OrderID)
	createdAt := e.now()
	market := args.Market
	orderID := args.OrderID
	plan := func(state *ledger.StateStore, expected, commandSequence, firstEventSequence uint64) (wal.EventBatch, error) {
		batch, err := matching.PlanCancel(state, matching.CancelInput{
			Meta:               meta,
			Market:             string(market),
			OrderID:            orderID,
			WALSequence:        expected,
			CommandSequence:    commandSequence,
			FirstEventSequence: firstEventSequence,
			FirstJournalID:     state.Cursors.NextJournalID,
			CreatedAt:          createdAt,
		})
		if err != nil {
			if errors.Is(err, matching.ErrInvalidCommandMeta) || errors.Is(err, matching.ErrRequestHashMismatch) || errors.Is(err, matching.ErrCursorMismatch) {
				return wal.EventBatch{}, err
			}
			return wal.EventBatch{}, fmt.Errorf("%w: %v", ErrOrderNotFound, err)
		}
		return batch, nil
	}
	return preparedCommand{
		commandType: wal.CommandCancel,
		meta:        meta,
		binding:     binding,
		hasBinding:  true,
		createdAt:   createdAt,
		plan:        plan,
	}, nil
}

func (e *Engine) executePlaceOrder(cmd Command, args PlaceOrderArgs) Reply {
	prep, err := e.preparePlaceOrder(cmd, args)
	if err != nil {
		return Reply{Err: err}
	}
	return e.commitPrepared(prep)
}

func (e *Engine) executeCancelOrder(cmd Command, args CancelOrderArgs) Reply {
	prep, err := e.prepareCancelOrder(cmd, args)
	if err != nil {
		return Reply{Err: err}
	}
	return e.commitPrepared(prep)
}

func addInt64Strict(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, false
	}
	return a + b, true
}

// executeGetBook is a strictly read-only query: it never writes WAL, never
// allocates IDs, never modifies state and never triggers fail-stop. It returns
// a fresh BookSnapshot copied from the currently published state.
func (e *Engine) executeGetBook(args GetBookArgs) Reply {
	state := e.state.Load()
	if state == nil {
		return Reply{Err: fmt.Errorf("%w: nil published state", ErrInternalState)}
	}
	binding, ok := e.markets[args.Market]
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
	var askTotal, bidTotal int64
	buildSide := func(levels []ledger.PriceLevel, bid bool) (int64, error) {
		var total int64
		for _, level := range levels {
			if level.TotalVolume < 0 {
				return 0, fmt.Errorf("%w: negative book level volume", ErrInternalState)
			}
			next, ok := addInt64Strict(total, level.TotalVolume)
			if !ok {
				return 0, fmt.Errorf("%w: book volume overflow", ErrInternalState)
			}
			total = next
			for _, id := range level.OrderIDs {
				order, ok := state.Orders[id]
				if !ok {
					return 0, fmt.Errorf("%w: book references missing order %d", ErrInternalState, id)
				}
				intID, err := orderIDToInt64(order.OrderID)
				if err != nil {
					return 0, err
				}
				item := OrderSnapshot{
					ID:    intID,
					Price: ticksToFloat(order.Price, binding.PriceScale),
					Size:  unitsToFloat(order.RemainingSize, binding.QtyScale),
					Bid:   bid,
				}
				if bid {
					snapshot.Bids = append(snapshot.Bids, item)
				} else {
					snapshot.Asks = append(snapshot.Asks, item)
				}
			}
		}
		return total, nil
	}
	var err error
	askTotal, err = buildSide(book.Asks, false)
	if err != nil {
		return Reply{Err: err}
	}
	bidTotal, err = buildSide(book.Bids, true)
	if err != nil {
		return Reply{Err: err}
	}
	snapshot.TotalAskVolume = unitsToFloat(askTotal, binding.QtyScale)
	snapshot.TotalBidVolume = unitsToFloat(bidTotal, binding.QtyScale)
	return Reply{Book: snapshot}
}
