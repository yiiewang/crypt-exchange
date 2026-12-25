package ledger

import (
	"fmt"
	"math"
	"reflect"

	"github.com/cloakscn/crypto-exchange/wal"
)

func validateApplyEnvelope(current *StateStore, batch wal.EventBatch, expected uint64) error {
	if expected == 0 {
		return fmt.Errorf("%w: expected must be >=1", ErrInvalidBatch)
	}
	if batch.WALSequence != expected {
		return fmt.Errorf("%w: batch walSequence %d != expected %d", ErrInvalidBatch, batch.WALSequence, expected)
	}
	if batch.CreatedAt < 0 {
		return fmt.Errorf("%w: createdAt negative", ErrInvalidBatch)
	}
	if !validCommandType(batch.CommandType) {
		return fmt.Errorf("%w: %q", ErrUnsupportedCommand, batch.CommandType)
	}
	if !ValidVisibleASCII(batch.RequestID, MaxRequestIDLen) {
		return fmt.Errorf("%w: requestId invalid", ErrInvalidBatch)
	}
	if batch.IdempotencyKey == nil || !ValidVisibleASCII(*batch.IdempotencyKey, MaxKeyLength) {
		return fmt.Errorf("%w: idempotencyKey invalid", ErrInvalidIdempotency)
	}
	if batch.IdempotencyResult == nil {
		return fmt.Errorf("%w: idempotencyResult missing", ErrInvalidIdempotency)
	}
	result := batch.IdempotencyResult
	if result.Key != *batch.IdempotencyKey {
		return fmt.Errorf("%w: idempotencyKey mismatch", ErrInvalidIdempotency)
	}
	if result.Scope != batch.CommandType {
		return fmt.Errorf("%w: scope %q != commandType %q", ErrInvalidIdempotency, result.Scope, batch.CommandType)
	}
	if result.WALSequence != batch.WALSequence || result.CommandSequence != batch.CommandSequence ||
		result.CreatedAt != batch.CreatedAt {
		return fmt.Errorf("%w: idempotency result sequence/time mismatch", ErrInvalidIdempotency)
	}
	if len(batch.Events) == 0 {
		return fmt.Errorf("%w: events missing", ErrInvalidBatch)
	}
	if result.EventSequenceStart != batch.Events[0].Data.EventSequence ||
		result.EventSequenceEnd != batch.Events[len(batch.Events)-1].Data.EventSequence {
		return fmt.Errorf("%w: idempotency event range mismatch", ErrInvalidBatch)
	}
	if err := validateIdempotencyResultFields(*result, batch.CommandType, batch.WALSequence, batch.CommandSequence); err != nil {
		return err
	}
	if current.Cursors.LastAppliedWALSequence == math.MaxUint64 ||
		batch.WALSequence != current.Cursors.LastAppliedWALSequence+1 {
		return fmt.Errorf("%w: WAL sequence %d does not follow cursor %d",
			ErrInvalidBatch, batch.WALSequence, current.Cursors.LastAppliedWALSequence)
	}
	if current.Cursors.LastAppliedCommandSequence == math.MaxUint64 ||
		batch.CommandSequence != current.Cursors.LastAppliedCommandSequence+1 {
		return fmt.Errorf("%w: command sequence %d does not follow cursor %d",
			ErrInvalidBatch, batch.CommandSequence, current.Cursors.LastAppliedCommandSequence)
	}
	firstEventSeq := batch.Events[0].Data.EventSequence
	if current.Cursors.LastAppliedEventSequence == math.MaxUint64 ||
		firstEventSeq != current.Cursors.LastAppliedEventSequence+1 {
		return fmt.Errorf("%w: event sequence %d does not follow cursor %d",
			ErrInvalidBatch, firstEventSeq, current.Cursors.LastAppliedEventSequence)
	}
	key := IdempotencyKey{ClientID: result.ClientID, Scope: result.Scope, Key: result.Key}
	if err := ValidateIdempotencyKey(key); err != nil {
		return err
	}
	if _, exists := current.IdempotencyIndex[key]; exists {
		return fmt.Errorf("%w: duplicate idempotency key", ErrInvalidIdempotency)
	}
	if uint64(len(current.IdempotencyIndex)) >= current.MaxIdempotencyEntries {
		return fmt.Errorf("%w: idempotency index limit %d reached", ErrResourceLimit, current.MaxIdempotencyEntries)
	}
	if err := validateOrderCommandEventSet(batch); err != nil {
		return err
	}
	if err := validateResultAgainstEvents(batch, result); err != nil {
		return err
	}
	return nil
}

// validateOrderCommandEventSet validates the command-level event set for
// funded order commands before result/event matching. Legacy two-event
// reservation carriers are rejected with ErrLegacyReservationCarrier.
func validateOrderCommandEventSet(batch wal.EventBatch) error {
	switch batch.CommandType {
	case wal.CommandPlaceLimit, wal.CommandPlaceMarket, wal.CommandCancel:
	default:
		return nil
	}
	counts := make(map[wal.EventType]int, len(batch.Events))
	types := make([]wal.EventType, 0, len(batch.Events))
	for _, event := range batch.Events {
		if counts[event.Type] == 0 {
			types = append(types, event.Type)
		}
		counts[event.Type]++
	}
	hasJournal := counts[wal.EventJournalPosted] > 0
	hasReservation := counts[wal.EventReservationCreated] > 0 ||
		counts[wal.EventReservationConsumed] > 0 || counts[wal.EventReservationReleased] > 0
	legacy := false
	if hasJournal && hasReservation {
		switch batch.CommandType {
		case wal.CommandPlaceLimit, wal.CommandPlaceMarket:
			legacy = counts[wal.EventOrderAccepted] == 0
		case wal.CommandCancel:
			legacy = counts[wal.EventOrderCanceled] == 0
		}
	}
	if legacy {
		return fmt.Errorf("%w: %s events %v", ErrLegacyReservationCarrier, batch.CommandType, types)
	}
	if batch.CommandType == wal.CommandPlaceMarket && len(batch.Events) == 1 &&
		batch.Events[0].Type == wal.EventOrderRejected {
		return nil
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
			return fmt.Errorf("%w: PLACE_LIMIT requires OrderAccepted and ReservationCreated", ErrInvalidBatch)
		}
	case wal.CommandPlaceMarket:
		allowed[wal.EventOrderOpened] = false
		if counts[wal.EventOrderAccepted] != 1 || counts[wal.EventReservationCreated] != 1 {
			return fmt.Errorf("%w: PLACE_MARKET requires OrderAccepted and ReservationCreated", ErrInvalidBatch)
		}
	case wal.CommandCancel:
		allowed = map[wal.EventType]bool{
			wal.EventOrderCanceled: true, wal.EventReservationReleased: true, wal.EventJournalPosted: true,
		}
		if counts[wal.EventOrderCanceled] != 1 || counts[wal.EventReservationReleased] != 1 || counts[wal.EventJournalPosted] != 1 {
			return fmt.Errorf("%w: CANCEL requires OrderCanceled, ReservationReleased, and JournalPosted", ErrInvalidBatch)
		}
	}
	for _, eventType := range types {
		if !allowed[eventType] {
			return fmt.Errorf("%w: event %q not allowed in %s batch", ErrInvalidBatch, eventType, batch.CommandType)
		}
	}
	return nil
}

func validateResultAgainstEvents(batch wal.EventBatch, result *wal.IdempotencyResult) error {
	switch result.ResultKind {
	case wal.ResultOrder:
		var orderID uint64
		var rejected bool
		var rejectedReason wal.OrderRejectedReason
		var canceled bool
		var accepted bool
		matches := make([]wal.MatchSummary, 0)
		for _, event := range batch.Events {
			switch event.Type {
			case wal.EventOrderAccepted:
				p, ok := event.Data.Payload.(*wal.OrderAcceptedPayload)
				if !ok || p == nil {
					return fmt.Errorf("%w: OrderAccepted payload type", ErrInvalidBatch)
				}
				orderID = p.OrderID
				accepted = true
			case wal.EventOrderRejected:
				p, ok := event.Data.Payload.(*wal.OrderRejectedPayload)
				if !ok || p == nil {
					return fmt.Errorf("%w: OrderRejected payload type", ErrInvalidBatch)
				}
				orderID = p.OrderID
				rejected = true
				rejectedReason = p.Reason
			case wal.EventOrderCanceled:
				p, ok := event.Data.Payload.(*wal.OrderCanceledPayload)
				if !ok || p == nil {
					return fmt.Errorf("%w: OrderCanceled payload type", ErrInvalidBatch)
				}
				orderID = p.OrderID
				canceled = true
			case wal.EventTradeExecuted:
				p, ok := event.Data.Payload.(*wal.TradeExecutedPayload)
				if !ok || p == nil {
					return fmt.Errorf("%w: TradeExecuted payload type", ErrInvalidBatch)
				}
				matches = append(matches, wal.MatchSummary{MakerOrderID: p.MakerOrderID, Price: p.Price, Size: p.Quantity})
			}
		}
		if orderID == 0 || result.OrderID == nil || *result.OrderID != orderID {
			return fmt.Errorf("%w: result orderId mismatch", ErrInvalidIdempotency)
		}
		if result.MatchesSummary == nil || !matchSummariesEqual(*result.MatchesSummary, matches) {
			return fmt.Errorf("%w: result matchesSummary mismatch", ErrInvalidIdempotency)
		}
		switch batch.CommandType {
		case wal.CommandPlaceLimit:
			if !accepted && !rejected {
				return fmt.Errorf("%w: PLACE_LIMIT result requires OrderAccepted", ErrInvalidIdempotency)
			}
		case wal.CommandPlaceMarket:
			if !accepted && !rejected {
				return fmt.Errorf("%w: PLACE_MARKET result requires OrderAccepted/OrderRejected", ErrInvalidIdempotency)
			}
		case wal.CommandCancel:
			if !canceled || accepted || rejected {
				return fmt.Errorf("%w: CANCEL result requires OrderCanceled", ErrInvalidIdempotency)
			}
		}
		if canceled && len(matches) != 0 {
			return fmt.Errorf("%w: CANCEL result requires empty matchesSummary", ErrInvalidIdempotency)
		}
		if rejected {
			if batch.CommandType != wal.CommandPlaceMarket || len(batch.Events) != 1 {
				return fmt.Errorf("%w: OrderRejected must be only event in PLACE_MARKET", ErrInvalidIdempotency)
			}
			if result.ExecutionStatus != wal.ExecutionRejected {
				return fmt.Errorf("%w: OrderRejected requires REJECTED status", ErrInvalidIdempotency)
			}
			wantSummary := wal.ResponseSummary{HTTPStatus: 400, Outcome: "REJECTED", Message: string(rejectedReason)}
			if result.OriginalResponseSummary != wantSummary {
				return fmt.Errorf("%w: rejected response summary mismatch", ErrInvalidIdempotency)
			}
		} else {
			if result.ExecutionStatus != wal.ExecutionSucceeded {
				return fmt.Errorf("%w: succeeded order result requires SUCCEEDED status", ErrInvalidIdempotency)
			}
			if result.OriginalResponseSummary != (wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""}) {
				return fmt.Errorf("%w: order response summary mismatch", ErrInvalidIdempotency)
			}
		}
	default:
		if result.ExecutionStatus != wal.ExecutionSucceeded {
			return fmt.Errorf("%w: management result requires SUCCEEDED status", ErrInvalidIdempotency)
		}
		if result.OriginalResponseSummary != (wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""}) {
			return fmt.Errorf("%w: management response summary mismatch", ErrInvalidIdempotency)
		}
		expected, err := expectedManagementResult(batch)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(result.ManagementResult, expected) {
			return fmt.Errorf("%w: managementResult does not match event payload", ErrInvalidIdempotency)
		}
	}
	return nil
}

func matchSummariesEqual(got, want []wal.MatchSummary) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func expectedManagementResult(batch wal.EventBatch) (*wal.ManagementResult, error) {
	if batch.CommandType != wal.CommandSimulatedCredit && len(batch.Events) != 1 {
		return nil, fmt.Errorf("%w: management batch requires one event", ErrInvalidBatch)
	}
	event := batch.Events[0]
	switch batch.CommandType {
	case wal.CommandCreateAccount:
		p, ok := event.Data.Payload.(*wal.AccountCreatedPayload)
		if !ok || p == nil {
			return nil, fmt.Errorf("%w: AccountCreated payload type", ErrInvalidBatch)
		}
		accountID := p.AccountID
		accountType := p.AccountType
		return &wal.ManagementResult{AccountID: &accountID, AccountType: &accountType}, nil
	case wal.CommandChangeAccountStatus:
		p, ok := event.Data.Payload.(*wal.AccountStatusChangedPayload)
		if !ok || p == nil {
			return nil, fmt.Errorf("%w: AccountStatusChanged payload type", ErrInvalidBatch)
		}
		accountID := p.AccountID
		previous := string(p.ExpectedStatus)
		next := string(p.NewStatus)
		return &wal.ManagementResult{AccountID: &accountID, PreviousStatus: &previous, NewStatus: &next}, nil
	case wal.CommandCreateAsset:
		p, ok := event.Data.Payload.(*wal.AssetCreatedPayload)
		if !ok || p == nil {
			return nil, fmt.Errorf("%w: AssetCreated payload type", ErrInvalidBatch)
		}
		assetID := p.AssetID
		scale := p.Scale
		return &wal.ManagementResult{AssetID: &assetID, Scale: &scale}, nil
	case wal.CommandChangeAssetStatus:
		p, ok := event.Data.Payload.(*wal.AssetStatusChangedPayload)
		if !ok || p == nil {
			return nil, fmt.Errorf("%w: AssetStatusChanged payload type", ErrInvalidBatch)
		}
		assetID := p.AssetID
		previous := string(p.ExpectedStatus)
		next := string(p.NewStatus)
		return &wal.ManagementResult{AssetID: &assetID, PreviousStatus: &previous, NewStatus: &next}, nil
	case wal.CommandSimulatedCredit:
		var p *wal.SimulatedCreditAppliedPayload
		for _, event := range batch.Events {
			if event.Type == wal.EventSimulatedCreditApplied {
				payload, ok := event.Data.Payload.(*wal.SimulatedCreditAppliedPayload)
				if !ok || payload == nil {
					return nil, fmt.Errorf("%w: SimulatedCreditApplied payload type", ErrInvalidBatch)
				}
				p = payload
			}
		}
		if p == nil {
			return nil, fmt.Errorf("%w: SimulatedCreditApplied event missing", ErrInvalidBatch)
		}
		creditID := p.CreditID
		journalID := p.JournalID
		accountID := p.AccountID
		assetID := p.AssetID
		amount := p.Amount
		return &wal.ManagementResult{
			CreditID: &creditID, JournalID: &journalID, AccountID: &accountID,
			AssetID: &assetID, Amount: &amount,
		}, nil
	case wal.CommandPrepareFundsMode, wal.CommandActivateFundsTrading:
		var p *wal.FundsModePreparedPayload
		if batch.CommandType == wal.CommandPrepareFundsMode {
			payload, ok := event.Data.Payload.(*wal.FundsModePreparedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: FundsModePrepared payload type", ErrInvalidBatch)
			}
			p = payload
		} else {
			payload, ok := event.Data.Payload.(*wal.FundsTradingActivatedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: FundsTradingActivated payload type", ErrInvalidBatch)
			}
			converted := wal.FundsModePreparedPayload(*payload)
			p = &converted
		}
		version := p.ControlVersion
		configHash := p.ConfigHash
		mode := true
		trading := batch.CommandType == wal.CommandActivateFundsTrading
		return &wal.ManagementResult{
			ControlVersion: &version, ConfigHash: &configHash,
			FundsModeEnabled: &mode, FundsTradingEnabled: &trading,
		}, nil
	default:
		return nil, fmt.Errorf("%w: unsupported management command %q", ErrInvalidBatch, batch.CommandType)
	}
}

func collectConsumedIDs(batch wal.EventBatch) (map[string][]uint64, error) {
	ids := map[string][]uint64{
		"order": {}, "trade": {}, "reservation": {}, "journal": {}, "credit": {},
	}
	for _, event := range batch.Events {
		switch event.Type {
		case wal.EventOrderAccepted:
			p, ok := event.Data.Payload.(*wal.OrderAcceptedPayload)
			if !ok || p == nil {
				return nil, fmt.Errorf("%w: OrderAccepted payload type", ErrInvalidBatch)
			}
			ids["order"] = append(ids["order"], p.OrderID)
		case wal.EventOrderRejected:
			p, ok := event.Data.Payload.(*wal.OrderRejectedPayload)
			if !ok || p == nil {
				return nil, fmt.Errorf("%w: OrderRejected payload type", ErrInvalidBatch)
			}
			ids["order"] = append(ids["order"], p.OrderID)
		case wal.EventReservationCreated:
			p, ok := event.Data.Payload.(*wal.ReservationCreatedPayload)
			if !ok || p == nil {
				return nil, fmt.Errorf("%w: ReservationCreated payload type", ErrInvalidBatch)
			}
			ids["reservation"] = append(ids["reservation"], p.ReservationID)
		case wal.EventTradeExecuted:
			p, ok := event.Data.Payload.(*wal.TradeExecutedPayload)
			if !ok || p == nil {
				return nil, fmt.Errorf("%w: TradeExecuted payload type", ErrInvalidBatch)
			}
			ids["trade"] = append(ids["trade"], p.TradeID)
		case wal.EventJournalPosted:
			p, ok := event.Data.Payload.(*wal.JournalPostedPayload)
			if !ok || p == nil {
				return nil, fmt.Errorf("%w: JournalPosted payload type", ErrInvalidBatch)
			}
			ids["journal"] = append(ids["journal"], p.JournalID)
		case wal.EventSimulatedCreditApplied:
			p, ok := event.Data.Payload.(*wal.SimulatedCreditAppliedPayload)
			if !ok || p == nil {
				return nil, fmt.Errorf("%w: SimulatedCreditApplied payload type", ErrInvalidBatch)
			}
			ids["credit"] = append(ids["credit"], p.CreditID)
		}
	}
	return ids, nil
}

func checkCursorIDs(name string, next uint64, ids []uint64) error {
	cursor := next
	for _, id := range ids {
		if cursor == math.MaxUint64 {
			return fmt.Errorf("%w: %s cursor exhausted", ErrInvalidBatch, name)
		}
		if id != cursor {
			return fmt.Errorf("%w: %s id %d does not follow cursor %d", ErrInvalidBatch, name, id, cursor)
		}
		cursor++
	}
	return nil
}

func finishApply(current, working *StateStore, batch wal.EventBatch) (*StateStore, error) {
	consumed, err := collectConsumedIDs(batch)
	if err != nil {
		return nil, err
	}
	if err := checkCursorIDs("NextOrderID", current.Cursors.NextOrderID, consumed["order"]); err != nil {
		return nil, err
	}
	if err := checkCursorIDs("NextTradeID", current.Cursors.NextTradeID, consumed["trade"]); err != nil {
		return nil, err
	}
	if err := checkCursorIDs("NextReservationID", current.Cursors.NextReservationID, consumed["reservation"]); err != nil {
		return nil, err
	}
	if err := checkCursorIDs("NextJournalID", current.Cursors.NextJournalID, consumed["journal"]); err != nil {
		return nil, err
	}
	if err := checkCursorIDs("NextCreditID", current.Cursors.NextCreditID, consumed["credit"]); err != nil {
		return nil, err
	}
	nextCursors, err := AdvanceCursors(current.Cursors, map[string]int{
		"order": len(consumed["order"]), "trade": len(consumed["trade"]),
		"reservation": len(consumed["reservation"]), "journal": len(consumed["journal"]),
		"credit": len(consumed["credit"]),
	})
	if err != nil {
		return nil, err
	}
	nextCursors.LastAppliedWALSequence = batch.WALSequence
	nextCursors.LastAppliedCommandSequence = batch.CommandSequence
	nextCursors.LastAppliedEventSequence = batch.Events[len(batch.Events)-1].Data.EventSequence
	working.Cursors = nextCursors

	result := batch.IdempotencyResult
	key := IdempotencyKey{ClientID: result.ClientID, Scope: result.Scope, Key: result.Key}
	working.IdempotencyIndex[key] = IdempotencyRecord{
		RequestHash: result.RequestHash,
		Result:      cloneIdempotencyResult(*result),
	}
	if err := working.validateInvariants(); err != nil {
		return nil, err
	}
	return working, nil
}
