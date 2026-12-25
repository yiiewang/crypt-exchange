package matching

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

var (
	ErrInvalidCommandMeta  = errors.New("matching: invalid command metadata")
	ErrRequestHashMismatch = errors.New("matching: request hash mismatch")
	ErrCursorMismatch      = errors.New("matching: cursor mismatch")
)

// CommandMeta is the single source of idempotency metadata for Engine-issued
// order commands. The Engine constructs and owns it; Planner only validates it
// read-only and never fills a zero RequestHash or invents identifiers.
type CommandMeta struct {
	ClientID       string
	IdempotencyKey string
	Scope          wal.CommandType
	RequestID      string
	RequestHash    [32]byte
	AccountID      uint64
}

type PlaceInput struct {
	Meta               CommandMeta
	Market             string
	Side               wal.Side
	Price              int64
	Quantity           int64
	ClientOrderID      string
	OrderID            uint64
	ReservationID      uint64
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	FirstTradeID       uint64
	FirstJournalID     uint64
	CreatedAt          int64
}

type CancelInput struct {
	Meta               CommandMeta
	Market             string
	OrderID            uint64
	WALSequence        uint64
	CommandSequence    uint64
	FirstEventSequence uint64
	FirstJournalID     uint64
	CreatedAt          int64
}

func validateCommandMetaIdentity(clientID, key, requestID string) error {
	if !ledger.ValidVisibleASCII(clientID, ledger.MaxClientIDLength) {
		return fmt.Errorf("%w: invalid clientId", ErrInvalidCommandMeta)
	}
	if !ledger.ValidVisibleASCII(key, ledger.MaxKeyLength) {
		return fmt.Errorf("%w: invalid idempotencyKey", ErrInvalidCommandMeta)
	}
	if !ledger.ValidVisibleASCII(requestID, ledger.MaxRequestIDLen) {
		return fmt.Errorf("%w: invalid requestId", ErrInvalidCommandMeta)
	}
	return nil
}

func validateCommandMeta(meta CommandMeta, expectedScope wal.CommandType) error {
	if meta.Scope != expectedScope {
		return fmt.Errorf("%w: scope %q != %q", ErrInvalidCommandMeta, meta.Scope, expectedScope)
	}
	if meta.AccountID == 0 {
		return fmt.Errorf("%w: accountId must be >=1", ErrInvalidCommandMeta)
	}
	if err := validateCommandMetaIdentity(meta.ClientID, meta.IdempotencyKey, meta.RequestID); err != nil {
		return err
	}
	if meta.RequestHash == ([32]byte{}) {
		return fmt.Errorf("%w: requestHash must be non-zero", ErrInvalidCommandMeta)
	}
	return nil
}

func requestHashMeta(meta CommandMeta) ledger.RequestHashMeta {
	return ledger.RequestHashMeta{
		ClientID:       meta.ClientID,
		IdempotencyKey: meta.IdempotencyKey,
		RequestID:      meta.RequestID,
	}
}

func verifyPlaceRequestHash(meta CommandMeta, market string, side wal.Side, price, quantity int64, clientOrderID string, orderType wal.OrderType) error {
	var computed [32]byte
	if orderType == wal.OrderLimit {
		computed = ledger.PlaceLimitRequestHash(requestHashMeta(meta), market, meta.AccountID, side, price, quantity, clientOrderID)
	} else {
		computed = ledger.PlaceMarketRequestHash(requestHashMeta(meta), market, meta.AccountID, side, quantity, clientOrderID)
	}
	if meta.RequestHash != computed {
		return fmt.Errorf("%w: place requestHash does not match command fields", ErrRequestHashMismatch)
	}
	return nil
}

func verifyCancelRequestHash(meta CommandMeta, market string, orderID uint64) error {
	computed := ledger.CancelRequestHash(requestHashMeta(meta), market, meta.AccountID, orderID)
	if meta.RequestHash != computed {
		return fmt.Errorf("%w: cancel requestHash does not match command fields", ErrRequestHashMismatch)
	}
	return nil
}

func validateBaseCursorInputs(state *ledger.StateStore, walSequence, commandSequence, firstEventSequence uint64) error {
	if err := state.Cursors.ValidateState(state); err != nil {
		return fmt.Errorf("%w: %v", ErrCursorMismatch, err)
	}
	if state.Cursors.LastAppliedWALSequence == math.MaxUint64 ||
		walSequence != state.Cursors.LastAppliedWALSequence+1 {
		return fmt.Errorf("%w: walSequence %d does not follow cursor %d",
			ErrCursorMismatch, walSequence, state.Cursors.LastAppliedWALSequence)
	}
	if state.Cursors.LastAppliedCommandSequence == math.MaxUint64 ||
		commandSequence != state.Cursors.LastAppliedCommandSequence+1 {
		return fmt.Errorf("%w: commandSequence %d does not follow cursor %d",
			ErrCursorMismatch, commandSequence, state.Cursors.LastAppliedCommandSequence)
	}
	if state.Cursors.LastAppliedEventSequence == math.MaxUint64 ||
		firstEventSequence != state.Cursors.LastAppliedEventSequence+1 {
		return fmt.Errorf("%w: firstEventSequence %d does not follow cursor %d",
			ErrCursorMismatch, firstEventSequence, state.Cursors.LastAppliedEventSequence)
	}
	return nil
}

func validatePlaceCursorInputs(state *ledger.StateStore, in PlaceInput) error {
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return err
	}
	if in.OrderID != state.Cursors.NextOrderID {
		return fmt.Errorf("%w: orderId %d != nextOrderId %d", ErrCursorMismatch, in.OrderID, state.Cursors.NextOrderID)
	}
	if in.ReservationID != state.Cursors.NextReservationID {
		return fmt.Errorf("%w: reservationId %d != nextReservationId %d", ErrCursorMismatch, in.ReservationID, state.Cursors.NextReservationID)
	}
	if in.FirstTradeID != state.Cursors.NextTradeID {
		return fmt.Errorf("%w: firstTradeId %d != nextTradeId %d", ErrCursorMismatch, in.FirstTradeID, state.Cursors.NextTradeID)
	}
	if in.FirstJournalID != state.Cursors.NextJournalID {
		return fmt.Errorf("%w: firstJournalId %d != nextJournalId %d", ErrCursorMismatch, in.FirstJournalID, state.Cursors.NextJournalID)
	}
	return nil
}

func validateCancelCursorInputs(state *ledger.StateStore, in CancelInput) error {
	if err := validateBaseCursorInputs(state, in.WALSequence, in.CommandSequence, in.FirstEventSequence); err != nil {
		return err
	}
	if in.FirstJournalID != state.Cursors.NextJournalID {
		return fmt.Errorf("%w: firstJournalId %d != nextJournalId %d", ErrCursorMismatch, in.FirstJournalID, state.Cursors.NextJournalID)
	}
	return nil
}

func calcF(price, qty, quoteScale, priceScale, qtyScale int64) (int64, error) {
	if price <= 0 || qty < 0 || quoteScale <= 0 || priceScale <= 0 || qtyScale <= 0 {
		return 0, fmt.Errorf("matching: invalid F inputs")
	}
	if qty == 0 {
		return 0, nil
	}
	num := big.NewInt(price)
	num.Mul(num, big.NewInt(qty))
	num.Mul(num, big.NewInt(quoteScale))
	den := big.NewInt(priceScale)
	den.Mul(den, big.NewInt(qtyScale))
	q := new(big.Int).Quo(num, den)
	if !q.IsInt64() {
		return 0, fmt.Errorf("matching: F overflow")
	}
	return q.Int64(), nil
}

func addInt64(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, false
	}
	return a + b, true
}

func quoteScale(asset ledger.Asset) int64 {
	scale := int64(1)
	for i := uint8(0); i < asset.Scale; i++ {
		scale *= 10
	}
	return scale
}

func validatePlace(state *ledger.StateStore, in PlaceInput, orderType wal.OrderType) (*ledger.MarketBinding, *ledger.Account, error) {
	if state == nil {
		return nil, nil, fmt.Errorf("matching: nil state")
	}
	if !state.Control.FundsTradingEnabled {
		return nil, nil, fmt.Errorf("matching: funds trading disabled")
	}
	if in.Market == "" || !wal.ValidClientOrderID(in.ClientOrderID) || in.CreatedAt < 0 || in.Quantity <= 0 {
		return nil, nil, fmt.Errorf("matching: invalid input")
	}
	binding, ok := state.Markets[in.Market]
	if !ok {
		return nil, nil, fmt.Errorf("matching: market %q not configured", in.Market)
	}
	account, ok := state.Accounts[in.Meta.AccountID]
	if !ok || account.Type != wal.AccountUser || account.Status != wal.AccountActive {
		return nil, nil, fmt.Errorf("matching: account %d must be ACTIVE USER", in.Meta.AccountID)
	}
	for _, assetID := range []string{binding.BaseAssetID, binding.QuoteAssetID} {
		asset, ok := state.Assets[assetID]
		if !ok || asset.Status != wal.AssetActive {
			return nil, nil, fmt.Errorf("matching: asset %q must be ACTIVE", assetID)
		}
	}
	if in.Side != wal.SideBid && in.Side != wal.SideAsk {
		return nil, nil, fmt.Errorf("matching: invalid side")
	}
	if in.Quantity%binding.LotSize != 0 {
		return nil, nil, fmt.Errorf("matching: quantity lot size")
	}
	switch orderType {
	case wal.OrderLimit:
		if in.Price <= 0 || in.Price%binding.TickSize != 0 {
			return nil, nil, fmt.Errorf("matching: limit price tick")
		}
	case wal.OrderMarket:
		if in.Price != 0 {
			return nil, nil, fmt.Errorf("matching: market price must be 0")
		}
	default:
		return nil, nil, fmt.Errorf("matching: order type")
	}
	for _, order := range state.Orders {
		if order.OrderID == in.OrderID {
			return nil, nil, fmt.Errorf("matching: order %d already exists", in.OrderID)
		}
	}
	for _, reservation := range state.Reservations {
		if reservation.ReservationID == in.ReservationID {
			return nil, nil, fmt.Errorf("matching: reservation %d already exists", in.ReservationID)
		}
	}
	for journalID := range state.Journals {
		if journalID == in.FirstJournalID {
			return nil, nil, fmt.Errorf("matching: journal %d already exists", in.FirstJournalID)
		}
	}
	return &binding, &account, nil
}

type eventBuilder struct {
	events       []wal.Event
	nextEventSeq uint64
	market       string
	timestamp    int64
}

func (b *eventBuilder) add(eventType wal.EventType, payload wal.EventPayload) error {
	if b.nextEventSeq == 0 {
		return fmt.Errorf("matching: event sequence exhausted")
	}
	event := wal.Event{
		Type: eventType,
		Data: wal.EventEnvelope{
			EventSequence: b.nextEventSeq,
			EventType:     eventType,
			Scope:         wal.ScopeMarket,
			Market:        b.market,
			Timestamp:     b.timestamp,
			Payload:       payload,
		},
	}
	b.events = append(b.events, event)
	b.nextEventSeq++
	return nil
}

type localOrder struct {
	order     ledger.Order
	remaining int64
	filled    int64
	version   uint64
}

type plannedMatch struct {
	maker                  ledger.Order
	makerRemainingBefore   int64
	makerRemainingAfter    int64
	makerFilledAfter       int64
	makerVersionBefore     uint64
	makerVersionAfter      uint64
	makerReservationBefore int64
	makerReservationAfter  int64

	tradeID                       uint64
	price                         int64
	qty                           int64
	quote                         int64
	released                      int64
	quoteJournal                  uint64
	baseJournal                   uint64
	takerBefore                   int64
	takerAfter                    int64
	takerFilled                   int64
	takerVersionBefore            uint64
	takerVersionAfter             uint64
	buyerReservationBefore        int64
	buyerReservationConsumedAfter int64
	buyerReservationAfter         int64
	sellerReservationBefore       int64
	sellerReservationAfter        int64
	buyerAccountID                uint64
	sellerAccountID               uint64
	buyerReservationID            uint64
	sellerReservationID           uint64
}

type batchMeta struct {
	command        wal.CommandType
	requestID      string
	clientID       string
	idempotencyKey string
	requestHash    [32]byte
	walSeq         uint64
	cmdSeq         uint64
	createdAt      int64
}

func buildBatch(meta batchMeta, events []wal.Event, orderID uint64, matches []wal.MatchSummary,
	status wal.ExecutionStatus, affectedAccounts []uint64, accounts map[uint64]ledger.Account) (wal.EventBatch, error) {
	if len(events) == 0 {
		return wal.EventBatch{}, fmt.Errorf("matching: no events")
	}
	if err := validateCommandMetaIdentity(meta.clientID, meta.idempotencyKey, meta.requestID); err != nil {
		return wal.EventBatch{}, err
	}
	if meta.requestHash == ([32]byte{}) {
		return wal.EventBatch{}, fmt.Errorf("%w: requestHash must be non-zero", ErrInvalidCommandMeta)
	}
	start := events[0].Data.EventSequence
	end := events[len(events)-1].Data.EventSequence
	orderIDCopy := orderID
	matchesCopy := make([]wal.MatchSummary, 0, len(matches))
	matchesCopy = append(matchesCopy, matches...)
	changes := make([]wal.AccountVersionChange, 0, len(affectedAccounts))
	seen := make(map[uint64]bool)
	sorted := append([]uint64(nil), affectedAccounts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	for _, accountID := range sorted {
		if seen[accountID] {
			continue
		}
		seen[accountID] = true
		account, ok := accounts[accountID]
		if !ok {
			return wal.EventBatch{}, fmt.Errorf("matching: affected account %d missing", accountID)
		}
		changes = append(changes, wal.AccountVersionChange{
			AccountID: accountID, ExpectedSequence: account.Sequence, NewSequence: account.Sequence + 1,
		})
	}
	key := meta.idempotencyKey
	summary := wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""}
	if status == wal.ExecutionRejected {
		summary = wal.ResponseSummary{HTTPStatus: 400, Outcome: "REJECTED", Message: string(wal.OrderRejectedInsufficientLiquidity)}
	}
	resultKind, _ := resultKindForCommand(meta.command)
	return wal.EventBatch{
		WALSequence:     meta.walSeq,
		CommandSequence: meta.cmdSeq,
		CommandType:     meta.command,
		RequestID:       meta.requestID,
		IdempotencyKey:  &key,
		Events:          events,
		CreatedAt:       meta.createdAt,
		IdempotencyResult: &wal.IdempotencyResult{
			ClientID:                meta.clientID,
			Key:                     key,
			Scope:                   meta.command,
			RequestHash:             meta.requestHash,
			ExecutionStatus:         status,
			OriginalResponseSummary: summary,
			OrderID:                 &orderIDCopy,
			MatchesSummary:          &matchesCopy,
			WALSequence:             meta.walSeq,
			EventSequenceStart:      start,
			EventSequenceEnd:        end,
			CommandSequence:         meta.cmdSeq,
			CreatedAt:               meta.createdAt,
			RetentionPolicy:         wal.RetentionPolicyPermanent,
			ResultKind:              resultKind,
		},
		AccountVersionChanges: changes,
	}, nil
}

func resultKindForCommand(command wal.CommandType) (wal.ResultKind, bool) {
	switch command {
	case wal.CommandPlaceLimit, wal.CommandPlaceMarket, wal.CommandCancel:
		return wal.ResultOrder, true
	default:
		return "", false
	}
}

func planOrder(state *ledger.StateStore, in PlaceInput, orderType wal.OrderType) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if !state.Control.FundsTradingEnabled {
		return wal.EventBatch{}, fmt.Errorf("matching: funds trading disabled")
	}
	command := wal.CommandPlaceLimit
	if orderType == wal.OrderMarket {
		command = wal.CommandPlaceMarket
	}
	if err := validateCommandMeta(in.Meta, command); err != nil {
		return wal.EventBatch{}, err
	}
	if !wal.ValidClientOrderID(in.ClientOrderID) {
		return wal.EventBatch{}, fmt.Errorf("matching: invalid clientOrderId")
	}
	if err := verifyPlaceRequestHash(in.Meta, in.Market, in.Side, in.Price, in.Quantity, in.ClientOrderID, orderType); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validatePlaceCursorInputs(state, in); err != nil {
		return wal.EventBatch{}, err
	}
	binding, _, err := validatePlace(state, in, orderType)
	if err != nil {
		return wal.EventBatch{}, err
	}
	batchMeta := batchMeta{
		command: command, requestID: in.Meta.RequestID, clientID: in.Meta.ClientID,
		idempotencyKey: in.Meta.IdempotencyKey, requestHash: in.Meta.RequestHash,
		walSeq: in.WALSequence, cmdSeq: in.CommandSequence, createdAt: in.CreatedAt,
	}
	quoteAsset := state.Assets[binding.QuoteAssetID]
	qScale := quoteScale(quoteAsset)
	initialAsset := binding.BaseAssetID
	initialReserve := in.Quantity
	takerRemaining := in.Quantity
	takerFilled := int64(0)
	takerVersion := uint64(1)
	if in.Side == wal.SideBid {
		initialAsset = binding.QuoteAssetID
		if orderType == wal.OrderLimit {
			value, err := calcF(in.Price, in.Quantity, qScale, binding.PriceScale, binding.QtyScale)
			if err != nil || value <= 0 {
				return wal.EventBatch{}, fmt.Errorf("matching: initial quote budget invalid")
			}
			initialReserve = value
		} else {
			initialReserve = 0
		}
	}

	// Gather resting contra orders in price/FIFO order.
	var contraIDs []uint64
	book := state.Orderbooks[in.Market]
	if book != nil {
		if in.Side == wal.SideBid {
			for _, level := range book.Asks {
				if orderType == wal.OrderLimit && level.Price > in.Price {
					break
				}
				contraIDs = append(contraIDs, level.OrderIDs...)
			}
		} else {
			for _, level := range book.Bids {
				if orderType == wal.OrderLimit && level.Price < in.Price {
					break
				}
				contraIDs = append(contraIDs, level.OrderIDs...)
			}
		}
	}
	var totalLiquidity int64
	for _, id := range contraIDs {
		maker, ok := state.Orders[id]
		if !ok || !(maker.Status == ledger.OrderOpen || maker.Status == ledger.OrderPartiallyFilled) {
			return wal.EventBatch{}, fmt.Errorf("matching: invalid resting order %d", id)
		}
		next, ok := addInt64(totalLiquidity, maker.RemainingSize)
		if !ok {
			return wal.EventBatch{}, fmt.Errorf("matching: liquidity overflow")
		}
		totalLiquidity = next
	}
	if orderType == wal.OrderMarket && totalLiquidity < in.Quantity {
		return planRejectedMarket(state, in)
	}

	// Pre-plan matches.
	localOrders := make(map[uint64]*localOrder)
	localReservations := make(map[uint64]int64)
	var matches []plannedMatch
	tradeID := in.FirstTradeID
	if len(contraIDs) > 0 && tradeID == 0 {
		return wal.EventBatch{}, fmt.Errorf("matching: firstTradeId must be >=1")
	}
	var affectedAccounts []uint64
	affectedAccounts = append(affectedAccounts, in.Meta.AccountID)
	for _, makerID := range contraIDs {
		if takerRemaining == 0 {
			break
		}
		maker, ok := state.Orders[makerID]
		if !ok {
			return wal.EventBatch{}, fmt.Errorf("matching: maker %d missing", makerID)
		}
		if maker.AccountID == in.Meta.AccountID {
			return wal.EventBatch{}, fmt.Errorf("matching: self trade rejected")
		}
		lo, ok := localOrders[makerID]
		if !ok {
			lo = &localOrder{order: maker, remaining: maker.RemainingSize, filled: maker.FilledSize, version: maker.Version}
			localOrders[makerID] = lo
		}
		if lo.remaining <= 0 {
			continue
		}
		matchQty := takerRemaining
		if lo.remaining < matchQty {
			matchQty = lo.remaining
		}
		price := maker.Price
		if orderType == wal.OrderLimit {
			if in.Side == wal.SideBid && price > in.Price {
				break
			}
			if in.Side == wal.SideAsk && price < in.Price {
				break
			}
		}
		quote, err := calcF(price, matchQty, qScale, binding.PriceScale, binding.QtyScale)
		if err != nil || quote <= 0 {
			return wal.EventBatch{}, fmt.Errorf("matching: zero trade quote")
		}
		var buyerOrderType wal.OrderType
		var buyerLimitPrice int64
		var buyerRemainingBefore, buyerRemainingAfter int64
		if in.Side == wal.SideBid {
			buyerRemainingBefore = takerRemaining
			buyerRemainingAfter = takerRemaining - matchQty
			if orderType == wal.OrderMarket {
				buyerOrderType = wal.OrderMarket
				nextReserve, ok := addInt64(initialReserve, quote)
				if !ok {
					return wal.EventBatch{}, fmt.Errorf("matching: market buy reserve overflow")
				}
				initialReserve = nextReserve
			} else {
				buyerOrderType = wal.OrderLimit
				buyerLimitPrice = in.Price
			}
		} else {
			buyerRemainingBefore = lo.remaining
			buyerRemainingAfter = lo.remaining - matchQty
			buyerOrderType = maker.OrderType
			buyerLimitPrice = maker.Price
		}
		var released int64
		if buyerOrderType == wal.OrderLimit {
			fBefore, err := calcF(buyerLimitPrice, buyerRemainingBefore, qScale, binding.PriceScale, binding.QtyScale)
			if err != nil {
				return wal.EventBatch{}, err
			}
			fAfter, err := calcF(buyerLimitPrice, buyerRemainingAfter, qScale, binding.PriceScale, binding.QtyScale)
			if err != nil {
				return wal.EventBatch{}, err
			}
			if fBefore < fAfter || fBefore-fAfter < quote {
				return wal.EventBatch{}, fmt.Errorf("matching: negative released")
			}
			released = fBefore - fAfter - quote
		}
		var buyerReservationID, sellerReservationID, buyerAccountID, sellerAccountID uint64
		var buyerResBefore, buyerResAfterConsumed, buyerResAfter, sellerResBefore, sellerResAfter int64
		if in.Side == wal.SideBid {
			buyerReservationID = in.ReservationID
			buyerAccountID = in.Meta.AccountID
			sellerReservationID = maker.ReservationID
			sellerAccountID = maker.AccountID
			sellerResBefore = localReservations[sellerReservationID]
			if sellerResBefore == 0 {
				res := state.Reservations[sellerReservationID]
				sellerResBefore = res.RemainingAmount
			}
			if sellerResBefore < matchQty {
				return wal.EventBatch{}, fmt.Errorf("matching: maker base reservation insufficient")
			}
			sellerResAfter = sellerResBefore - matchQty
			localReservations[sellerReservationID] = sellerResAfter
			buyerResBefore = 0 // filled after full pre-plan for new reservation
		} else {
			buyerReservationID = maker.ReservationID
			buyerAccountID = maker.AccountID
			sellerReservationID = in.ReservationID
			sellerAccountID = in.Meta.AccountID
			buyerResBefore = localReservations[buyerReservationID]
			if buyerResBefore == 0 {
				res := state.Reservations[buyerReservationID]
				buyerResBefore = res.RemainingAmount
			}
			total := quote + released
			if buyerResBefore < total {
				return wal.EventBatch{}, fmt.Errorf("matching: maker quote reservation insufficient")
			}
			buyerResAfterConsumed = buyerResBefore - quote
			buyerResAfter = buyerResAfterConsumed - released
			localReservations[buyerReservationID] = buyerResAfter
			sellerResAfter = takerRemaining - matchQty // for new taker sell reservation
		}
		pm := plannedMatch{
			maker: maker, makerRemainingBefore: lo.remaining, makerRemainingAfter: lo.remaining - matchQty,
			makerFilledAfter: lo.filled + matchQty, makerVersionBefore: lo.version, makerVersionAfter: lo.version + 1,
			makerReservationBefore: 0, makerReservationAfter: 0,
			tradeID: tradeID, price: price, qty: matchQty, quote: quote, released: released,
			takerBefore: takerRemaining, takerAfter: takerRemaining - matchQty,
			takerFilled: takerFilled + matchQty, takerVersionBefore: takerVersion, takerVersionAfter: takerVersion + 1,
			buyerAccountID: buyerAccountID, sellerAccountID: sellerAccountID,
			buyerReservationID: buyerReservationID, sellerReservationID: sellerReservationID,
			buyerReservationBefore: buyerResBefore, buyerReservationConsumedAfter: buyerResAfterConsumed,
			buyerReservationAfter: buyerResAfter, sellerReservationBefore: sellerResBefore, sellerReservationAfter: sellerResAfter,
		}
		matches = append(matches, pm)
		takerRemaining -= matchQty
		takerFilled += matchQty
		takerVersion++
		lo.remaining -= matchQty
		lo.filled += matchQty
		lo.version++
		if maker.AccountID != in.Meta.AccountID {
			affectedAccounts = append(affectedAccounts, maker.AccountID)
		}
		tradeID++
		if tradeID == 0 {
			return wal.EventBatch{}, fmt.Errorf("matching: trade id overflow")
		}
	}
	if orderType == wal.OrderMarket && takerRemaining != 0 {
		return planRejectedMarket(state, in)
	}
	if orderType == wal.OrderMarket && in.Side == wal.SideBid {
		initialReserve = 0
		for _, m := range matches {
			initialReserve, _ = addInt64(initialReserve, m.quote)
		}
	}

	// Fill new taker reservation remaining before/after chains.
	if in.Side == wal.SideBid {
		remaining := initialReserve
		// For limit buy, release/consume chain uses local values derived from full initial reserve.
		for i := range matches {
			m := &matches[i]
			if in.Side == wal.SideBid && m.buyerReservationID == in.ReservationID {
				m.buyerReservationBefore = remaining
				m.buyerReservationConsumedAfter = remaining - m.quote
				if m.buyerReservationConsumedAfter < 0 {
					return wal.EventBatch{}, fmt.Errorf("matching: buyer reservation insufficient")
				}
				m.buyerReservationAfter = m.buyerReservationConsumedAfter - m.released
				if m.buyerReservationAfter < 0 {
					return wal.EventBatch{}, fmt.Errorf("matching: buyer reservation insufficient")
				}
				remaining = m.buyerReservationAfter
			}
		}
	} else {
		remaining := initialReserve
		for i := range matches {
			m := &matches[i]
			if m.sellerReservationID == in.ReservationID {
				m.sellerReservationBefore = remaining
				m.sellerReservationAfter = remaining - m.qty
				if m.sellerReservationAfter < 0 {
					return wal.EventBatch{}, fmt.Errorf("matching: seller reservation insufficient")
				}
				remaining = m.sellerReservationAfter
			}
		}
	}
	// For maker reservations, chain values were computed one match at a time; for
	// buyer maker quote reservations set before/after per match.
	if in.Side == wal.SideAsk {
		// Rebuild buyer maker reservation before/after chain in match order per reservation.
		last := make(map[uint64]int64)
		for i := range matches {
			m := &matches[i]
			if m.buyerReservationID != in.ReservationID {
				if _, ok := last[m.buyerReservationID]; !ok {
					last[m.buyerReservationID] = state.Reservations[m.buyerReservationID].RemainingAmount
				}
				m.buyerReservationBefore = last[m.buyerReservationID]
				m.buyerReservationConsumedAfter = m.buyerReservationBefore - m.quote
				m.buyerReservationAfter = m.buyerReservationConsumedAfter - m.released
				if m.buyerReservationAfter < 0 {
					return wal.EventBatch{}, fmt.Errorf("matching: buyer reservation insufficient")
				}
				last[m.buyerReservationID] = m.buyerReservationAfter
			}
		}
	}
	for i := range matches {
		m := &matches[i]
		m.makerReservationBefore = state.Reservations[m.maker.ReservationID].RemainingAmount
		m.makerReservationAfter = m.makerReservationBefore
	}

	// Check available balance.
	key := ledger.BalanceKey{AccountID: in.Meta.AccountID, AssetID: initialAsset}
	if state.Balances[key].Available < initialReserve {
		return wal.EventBatch{}, fmt.Errorf("matching: insufficient available balance")
	}

	// Build events.
	events := &eventBuilder{nextEventSeq: in.FirstEventSequence, market: in.Market, timestamp: in.CreatedAt}
	if err := events.add(wal.EventOrderAccepted, &wal.OrderAcceptedPayload{
		OrderID: in.OrderID, ClientOrderID: in.ClientOrderID, RequestID: in.Meta.RequestID,
		AccountID: in.Meta.AccountID, ReservationID: in.ReservationID, Side: in.Side,
		OrderType: orderType, Price: in.Price, OriginalSize: in.Quantity, OrderVersion: 1,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	if err := events.add(wal.EventReservationCreated, &wal.ReservationCreatedPayload{
		ReservationID: in.ReservationID, AccountID: in.Meta.AccountID, OrderID: in.OrderID,
		AssetID: initialAsset, InitialAmount: initialReserve, RemainingAmount: initialReserve,
		ConsumedAmount: 0, ReleasedAmount: 0, Status: wal.ReservationActive, Version: 1,
		FundingJournalID: in.FirstJournalID, SourceOrdinal: 1,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	if err := events.add(wal.EventJournalPosted, &wal.JournalPostedPayload{
		JournalID: in.FirstJournalID, SourceType: wal.JournalOrderFunding, SourceID: in.OrderID,
		SourceOrdinal: 1, AssetID: initialAsset, ReservationID: in.ReservationID,
		Postings: []wal.Posting{
			{AccountID: in.Meta.AccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: initialAsset, Direction: wal.DirectionDebit, Amount: initialReserve},
			{AccountID: in.Meta.AccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: initialAsset, Direction: wal.DirectionCredit, Amount: initialReserve},
		},
	}); err != nil {
		return wal.EventBatch{}, err
	}
	nextJournalID := in.FirstJournalID + 1
	var matchSummaries []wal.MatchSummary
	for i := range matches {
		m := &matches[i]
		m.quoteJournal = nextJournalID
		m.baseJournal = nextJournalID + 1
		nextJournalID += 2
		if err := events.add(wal.EventTradeExecuted, &wal.TradeExecutedPayload{
			TradeID: m.tradeID, TakerOrderID: in.OrderID, MakerOrderID: m.maker.OrderID,
			Price: m.price, Quantity: m.qty, TakerSide: in.Side, MakerSide: m.maker.Side,
			ExpectedTakerVersion: m.takerVersionBefore, ExpectedMakerVersion: m.makerVersionBefore,
			CommandSequence: in.CommandSequence, RequestID: in.Meta.RequestID,
			TakerClientOrderID: in.ClientOrderID, MakerClientOrderID: m.maker.ClientOrderID,
		}); err != nil {
			return wal.EventBatch{}, err
		}
		if m.makerRemainingAfter == 0 {
			if err := events.add(wal.EventOrderFilled, &wal.OrderFilledPayload{
				OrderID: m.maker.OrderID, ClientOrderID: m.maker.ClientOrderID,
				AccountID: m.maker.AccountID, ReservationID: m.maker.ReservationID, TradeID: m.tradeID,
				FillSize: m.qty, CumulativeFilledSize: m.makerFilledAfter, RemainingSize: 0,
				OrderVersion: m.makerVersionAfter, ExecutedPrice: m.price,
			}); err != nil {
				return wal.EventBatch{}, err
			}
		} else if err := events.add(wal.EventOrderPartiallyFilled, &wal.OrderPartiallyFilledPayload{
			OrderID: m.maker.OrderID, ClientOrderID: m.maker.ClientOrderID,
			AccountID: m.maker.AccountID, ReservationID: m.maker.ReservationID, TradeID: m.tradeID,
			FillSize: m.qty, CumulativeFilledSize: m.makerFilledAfter, RemainingSize: m.makerRemainingAfter,
			OrderVersion: m.makerVersionAfter, ExecutedPrice: m.price,
		}); err != nil {
			return wal.EventBatch{}, err
		}
		if m.takerAfter == 0 {
			if err := events.add(wal.EventOrderFilled, &wal.OrderFilledPayload{
				OrderID: in.OrderID, ClientOrderID: in.ClientOrderID, AccountID: in.Meta.AccountID,
				ReservationID: in.ReservationID, TradeID: m.tradeID, FillSize: m.qty,
				CumulativeFilledSize: m.takerFilled, RemainingSize: 0, OrderVersion: m.takerVersionAfter,
				ExecutedPrice: m.price,
			}); err != nil {
				return wal.EventBatch{}, err
			}
		} else if err := events.add(wal.EventOrderPartiallyFilled, &wal.OrderPartiallyFilledPayload{
			OrderID: in.OrderID, ClientOrderID: in.ClientOrderID, AccountID: in.Meta.AccountID,
			ReservationID: in.ReservationID, TradeID: m.tradeID, FillSize: m.qty,
			CumulativeFilledSize: m.takerFilled, RemainingSize: m.takerAfter, OrderVersion: m.takerVersionAfter,
			ExecutedPrice: m.price,
		}); err != nil {
			return wal.EventBatch{}, err
		}
		quotePostings := []wal.Posting{
			{AccountID: m.buyerAccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: binding.QuoteAssetID, Direction: wal.DirectionDebit, Amount: m.quote + m.released},
			{AccountID: m.sellerAccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.QuoteAssetID, Direction: wal.DirectionCredit, Amount: m.quote},
		}
		if m.released > 0 {
			quotePostings = append(quotePostings, wal.Posting{AccountID: m.buyerAccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.QuoteAssetID, Direction: wal.DirectionCredit, Amount: m.released})
		}
		if err := events.add(wal.EventJournalPosted, &wal.JournalPostedPayload{
			JournalID: m.quoteJournal, SourceType: wal.JournalTradeSettlement, SourceID: m.tradeID,
			SourceOrdinal: 1, AssetID: binding.QuoteAssetID, ReservationID: m.buyerReservationID,
			Postings: quotePostings,
		}); err != nil {
			return wal.EventBatch{}, err
		}
		if err := events.add(wal.EventJournalPosted, &wal.JournalPostedPayload{
			JournalID: m.baseJournal, SourceType: wal.JournalTradeSettlement, SourceID: m.tradeID,
			SourceOrdinal: 2, AssetID: binding.BaseAssetID, ReservationID: m.sellerReservationID,
			Postings: []wal.Posting{
				{AccountID: m.sellerAccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: binding.BaseAssetID, Direction: wal.DirectionDebit, Amount: m.qty},
				{AccountID: m.buyerAccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: binding.BaseAssetID, Direction: wal.DirectionCredit, Amount: m.qty},
			},
		}); err != nil {
			return wal.EventBatch{}, err
		}
		if err := events.add(wal.EventReservationConsumed, &wal.ReservationConsumedPayload{
			ReservationID: m.buyerReservationID, SourceType: wal.ReservationTradeSettlement,
			SourceID: m.tradeID, SourceOrdinal: 1, Amount: m.quote,
			RemainingBefore: m.buyerReservationBefore, RemainingAfter: m.buyerReservationConsumedAfter,
			JournalID: m.quoteJournal, Reason: wal.ReservationReasonTradeSettlement,
		}); err != nil {
			return wal.EventBatch{}, err
		}
		if m.released > 0 {
			if err := events.add(wal.EventReservationReleased, &wal.ReservationReleasedPayload{
				ReservationID: m.buyerReservationID, SourceType: wal.ReservationTradeSettlement,
				SourceID: m.tradeID, SourceOrdinal: 2, Amount: m.released,
				RemainingBefore: m.buyerReservationConsumedAfter, RemainingAfter: m.buyerReservationAfter,
				JournalID: m.quoteJournal, Reason: wal.ReservationReasonPriceImprovement,
			}); err != nil {
				return wal.EventBatch{}, err
			}
		}
		if err := events.add(wal.EventReservationConsumed, &wal.ReservationConsumedPayload{
			ReservationID: m.sellerReservationID, SourceType: wal.ReservationTradeSettlement,
			SourceID: m.tradeID, SourceOrdinal: 1, Amount: m.qty,
			RemainingBefore: m.sellerReservationBefore, RemainingAfter: m.sellerReservationAfter,
			JournalID: m.baseJournal, Reason: wal.ReservationReasonTradeSettlement,
		}); err != nil {
			return wal.EventBatch{}, err
		}
		if err := events.add(wal.EventTradeSettled, &wal.TradeSettledPayload{
			TradeID: m.tradeID, SettlementGroupID: m.tradeID,
			BuyerAccountID: m.buyerAccountID, SellerAccountID: m.sellerAccountID,
			BuyerReservationID: m.buyerReservationID, SellerReservationID: m.sellerReservationID,
			BaseAssetID: binding.BaseAssetID, QuoteAssetID: binding.QuoteAssetID,
			BaseAmount: m.qty, QuoteAmount: m.quote, BuyerConsumedQuote: m.quote,
			BuyerReleasedQuote: m.released, SellerConsumedBase: m.qty, SellerBaseReleased: 0,
			QuoteJournalID: m.quoteJournal, BaseJournalID: m.baseJournal,
		}); err != nil {
			return wal.EventBatch{}, err
		}
		matchSummaries = append(matchSummaries, wal.MatchSummary{MakerOrderID: m.maker.OrderID, Price: m.price, Size: m.qty})
	}
	if orderType == wal.OrderLimit && takerRemaining > 0 {
		if err := events.add(wal.EventOrderOpened, &wal.OrderOpenedPayload{
			OrderID: in.OrderID, ClientOrderID: in.ClientOrderID, AccountID: in.Meta.AccountID,
			ReservationID: in.ReservationID, Side: in.Side, Price: in.Price,
			RemainingSize: takerRemaining, OrderVersion: takerVersion + 1,
			PlacementSeq: state.LastPlacementSeq + 1,
		}); err != nil {
			return wal.EventBatch{}, err
		}
	}
	return buildBatch(batchMeta, events.events, in.OrderID, matchSummaries, wal.ExecutionSucceeded, affectedAccounts, state.Accounts)
}

func planRejectedMarket(state *ledger.StateStore, in PlaceInput) (wal.EventBatch, error) {
	if err := validateCommandMeta(in.Meta, wal.CommandPlaceMarket); err != nil {
		return wal.EventBatch{}, err
	}
	if !wal.ValidClientOrderID(in.ClientOrderID) {
		return wal.EventBatch{}, fmt.Errorf("matching: invalid clientOrderId")
	}
	if err := verifyPlaceRequestHash(in.Meta, in.Market, in.Side, in.Price, in.Quantity, in.ClientOrderID, wal.OrderMarket); err != nil {
		return wal.EventBatch{}, err
	}
	batchMeta := batchMeta{
		command: wal.CommandPlaceMarket, requestID: in.Meta.RequestID, clientID: in.Meta.ClientID,
		idempotencyKey: in.Meta.IdempotencyKey, requestHash: in.Meta.RequestHash,
		walSeq: in.WALSequence, cmdSeq: in.CommandSequence, createdAt: in.CreatedAt,
	}
	events := &eventBuilder{nextEventSeq: in.FirstEventSequence, market: in.Market, timestamp: in.CreatedAt}
	if err := events.add(wal.EventOrderRejected, &wal.OrderRejectedPayload{
		OrderID: in.OrderID, ClientOrderID: in.ClientOrderID, RequestID: in.Meta.RequestID,
		AccountID: in.Meta.AccountID, ReservationID: 0, Side: in.Side, OrderType: wal.OrderMarket,
		Price: 0, OriginalSize: in.Quantity, Reason: wal.OrderRejectedInsufficientLiquidity, OrderVersion: 1,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	return buildBatch(batchMeta, events.events, in.OrderID, nil, wal.ExecutionRejected, nil, state.Accounts)
}

func PlanLimit(state *ledger.StateStore, in PlaceInput) (wal.EventBatch, error) {
	return planOrder(state, in, wal.OrderLimit)
}

func PlanMarket(state *ledger.StateStore, in PlaceInput) (wal.EventBatch, error) {
	return planOrder(state, in, wal.OrderMarket)
}

func PlanCancel(state *ledger.StateStore, in CancelInput) (wal.EventBatch, error) {
	if state == nil {
		return wal.EventBatch{}, fmt.Errorf("matching: nil state")
	}
	if !state.Control.FundsTradingEnabled {
		return wal.EventBatch{}, fmt.Errorf("matching: funds trading disabled")
	}
	if err := validateCommandMeta(in.Meta, wal.CommandCancel); err != nil {
		return wal.EventBatch{}, err
	}
	if err := verifyCancelRequestHash(in.Meta, in.Market, in.OrderID); err != nil {
		return wal.EventBatch{}, err
	}
	if err := validateCancelCursorInputs(state, in); err != nil {
		return wal.EventBatch{}, err
	}
	if in.Market == "" || in.OrderID == 0 || in.CreatedAt < 0 {
		return wal.EventBatch{}, fmt.Errorf("matching: invalid cancel input")
	}
	if _, ok := state.Markets[in.Market]; !ok {
		return wal.EventBatch{}, fmt.Errorf("matching: market %q not configured", in.Market)
	}
	order, ok := state.Orders[in.OrderID]
	if !ok {
		return wal.EventBatch{}, fmt.Errorf("matching: order %d missing", in.OrderID)
	}
	if order.Market != in.Market || order.OrderType != wal.OrderLimit ||
		(order.Status != ledger.OrderOpen && order.Status != ledger.OrderPartiallyFilled) {
		return wal.EventBatch{}, fmt.Errorf("matching: order %d cannot cancel", in.OrderID)
	}
	if order.AccountID != in.Meta.AccountID {
		return wal.EventBatch{}, fmt.Errorf("matching: cancel account mismatch")
	}
	reservation, ok := state.Reservations[order.ReservationID]
	if !ok || reservation.Status != wal.ReservationActive || reservation.RemainingAmount <= 0 {
		return wal.EventBatch{}, fmt.Errorf("matching: cancel reservation invalid")
	}
	for journalID := range state.Journals {
		if journalID == in.FirstJournalID {
			return wal.EventBatch{}, fmt.Errorf("matching: journal %d already exists", in.FirstJournalID)
		}
	}
	events := &eventBuilder{nextEventSeq: in.FirstEventSequence, market: in.Market, timestamp: in.CreatedAt}
	canceledSize := order.RemainingSize
	releaseAmount := reservation.RemainingAmount
	if err := events.add(wal.EventOrderCanceled, &wal.OrderCanceledPayload{
		OrderID: order.OrderID, ClientOrderID: order.ClientOrderID, RequestID: in.Meta.RequestID,
		AccountID: order.AccountID, ReservationID: order.ReservationID,
		CanceledSize: canceledSize, CumulativeFilledSize: order.FilledSize, RemainingSize: 0,
		OrderVersion: order.Version + 1, Reason: wal.OrderCanceledByClient,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	if err := events.add(wal.EventJournalPosted, &wal.JournalPostedPayload{
		JournalID: in.FirstJournalID, SourceType: wal.JournalOrderCancellation, SourceID: order.OrderID,
		SourceOrdinal: 1, AssetID: reservation.AssetID, ReservationID: order.ReservationID,
		Postings: []wal.Posting{
			{AccountID: reservation.AccountID, LedgerAccountCode: wal.LedgerUserReserved, AssetID: reservation.AssetID, Direction: wal.DirectionDebit, Amount: releaseAmount},
			{AccountID: reservation.AccountID, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: reservation.AssetID, Direction: wal.DirectionCredit, Amount: releaseAmount},
		},
	}); err != nil {
		return wal.EventBatch{}, err
	}
	if err := events.add(wal.EventReservationReleased, &wal.ReservationReleasedPayload{
		ReservationID: order.ReservationID, SourceType: wal.ReservationOrderCancellation,
		SourceID: order.OrderID, SourceOrdinal: 1, Amount: releaseAmount,
		RemainingBefore: releaseAmount, RemainingAfter: 0,
		JournalID: in.FirstJournalID, Reason: wal.ReservationReasonOrderCancellation,
	}); err != nil {
		return wal.EventBatch{}, err
	}
	batchMeta := batchMeta{
		command: wal.CommandCancel, requestID: in.Meta.RequestID, clientID: in.Meta.ClientID,
		idempotencyKey: in.Meta.IdempotencyKey, requestHash: in.Meta.RequestHash,
		walSeq: in.WALSequence, cmdSeq: in.CommandSequence, createdAt: in.CreatedAt,
	}
	return buildBatch(batchMeta, events.events, order.OrderID, nil, wal.ExecutionSucceeded, []uint64{order.AccountID}, state.Accounts)
}
