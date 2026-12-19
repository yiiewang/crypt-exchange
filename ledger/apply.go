package ledger

import (
	"fmt"
	"math"

	"github.com/cloakscn/crypto-exchange/wal"
)

// ApplyBatch applies one supported EventBatch as a pure candidate
// transformation. It never mutates current and never performs WAL I/O.
func ApplyBatch(current *StateStore, batch wal.EventBatch, expected uint64) (*StateStore, error) {
	if current == nil {
		return nil, ErrNilState
	}
	if err := current.validateInvariants(); err != nil {
		return nil, err
	}
	if expected == 0 {
		return nil, fmt.Errorf("%w: expected must be >=1", ErrInvalidBatch)
	}
	if batch.WALSequence != expected {
		return nil, fmt.Errorf("%w: batch walSequence %d != expected %d", ErrInvalidBatch, batch.WALSequence, expected)
	}
	if batch.AccountVersionChanges == nil {
		return nil, fmt.Errorf("%w: accountVersionChanges missing", ErrInvalidBatch)
	}
	if batch.IdempotencyResult == nil {
		return nil, fmt.Errorf("%w: idempotencyResult missing", ErrInvalidBatch)
	}
	if len(batch.Events) == 0 {
		return nil, fmt.Errorf("%w: events missing", ErrInvalidBatch)
	}
	if err := validateBatchEvents(batch); err != nil {
		return nil, err
	}

	if batch.CommandType == wal.CommandSimulatedCredit {
		return applySimulatedCreditBatch(current, batch)
	}
	switch batch.CommandType {
	case wal.CommandPlaceLimit, wal.CommandPlaceMarket, wal.CommandCancel:
		if isLegacyReservationBatch(batch) {
			return applyReservationBatch(current, batch)
		}
		return applyFundedOrderBatch(current, batch)
	}
	if _, ok := commandEventType(batch.CommandType); !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedCommand, batch.CommandType)
	}
	if len(batch.Events) != 1 {
		return nil, fmt.Errorf("%w: expected exactly one event, got %d", ErrInvalidBatch, len(batch.Events))
	}
	event := batch.Events[0]
	if event.Data.Scope != wal.ScopeGlobal || event.Data.Market != "" {
		return nil, fmt.Errorf("%w: %s must be GLOBAL with empty market", ErrInvalidBatch, event.Type)
	}
	if err := validateCommandEvent(batch.CommandType, event.Type); err != nil {
		return nil, err
	}

	working := current.Clone()
	if working == nil {
		return nil, fmt.Errorf("%w: clone returned nil", ErrInvalidState)
	}
	affected, err := applyManagementEvent(working, event)
	if err != nil {
		return nil, err
	}
	if err := applyAccountVersionChanges(working, batch.AccountVersionChanges, affected); err != nil {
		return nil, err
	}
	if err := working.validateInvariants(); err != nil {
		return nil, err
	}
	return working, nil
}

func validateBatchEvents(batch wal.EventBatch) error {
	firstSequence := batch.Events[0].Data.EventSequence
	if firstSequence == 0 {
		return fmt.Errorf("%w: eventSequence must be >=1", ErrInvalidBatch)
	}
	previous := firstSequence
	for i, event := range batch.Events {
		if event.Type != event.Data.EventType {
			return fmt.Errorf("%w: event type %q != envelope eventType %q", ErrInvalidBatch, event.Type, event.Data.EventType)
		}
		if event.Data.EventSequence == 0 {
			return fmt.Errorf("%w: eventSequence must be >=1", ErrInvalidBatch)
		}
		if i > 0 && event.Data.EventSequence != previous+1 {
			return fmt.Errorf("%w: eventSequence %d is not previous %d + 1",
				ErrInvalidBatch, event.Data.EventSequence, previous)
		}
		previous = event.Data.EventSequence
	}
	if batch.IdempotencyResult.EventSequenceStart != firstSequence ||
		batch.IdempotencyResult.EventSequenceEnd != previous {
		return fmt.Errorf("%w: idempotency event sequence range does not match events", ErrInvalidBatch)
	}
	return nil
}

func buildJournalFromPayload(payload *wal.JournalPostedPayload, eventSequence, commandSequence uint64) Journal {
	postings := make([]Posting, len(payload.Postings))
	for i, posting := range payload.Postings {
		postings[i] = Posting{
			AccountID:         posting.AccountID,
			LedgerAccountCode: posting.LedgerAccountCode,
			AssetID:           posting.AssetID,
			Direction:         posting.Direction,
			Amount:            posting.Amount,
		}
	}
	return Journal{
		JournalID:       payload.JournalID,
		SourceType:      payload.SourceType,
		SourceID:        payload.SourceID,
		SourceOrdinal:   payload.SourceOrdinal,
		AssetID:         payload.AssetID,
		ReservationID:   payload.ReservationID,
		Postings:        postings,
		EventSequence:   eventSequence,
		CommandSequence: commandSequence,
	}
}

func applyReservationBatch(current *StateStore, batch wal.EventBatch) (*StateStore, error) {
	if len(batch.Events) != 2 {
		return nil, fmt.Errorf("%w: reservation batch requires exactly 2 events, got %d", ErrInvalidBatch, len(batch.Events))
	}
	var journalPayload *wal.JournalPostedPayload
	var journalEventSequence uint64
	var reservationEventType wal.EventType
	var reservationPayload wal.EventPayload
	var reservationEventSequence uint64
	var market string
	for _, event := range batch.Events {
		if event.Data.Scope != wal.ScopeMarket || event.Data.Market == "" {
			return nil, fmt.Errorf("%w: %s must be MARKET with non-empty market", ErrInvalidBatch, event.Type)
		}
		if market == "" {
			market = event.Data.Market
		} else if market != event.Data.Market {
			return nil, fmt.Errorf("%w: reservation batch market mismatch", ErrInvalidBatch)
		}
		switch event.Type {
		case wal.EventJournalPosted:
			if journalPayload != nil {
				return nil, fmt.Errorf("%w: duplicate JournalPosted event", ErrInvalidBatch)
			}
			payload, ok := event.Data.Payload.(*wal.JournalPostedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: JournalPosted payload type", ErrInvalidBatch)
			}
			journalPayload = payload
			journalEventSequence = event.Data.EventSequence
		case wal.EventReservationCreated, wal.EventReservationConsumed, wal.EventReservationReleased:
			if reservationPayload != nil {
				return nil, fmt.Errorf("%w: duplicate reservation event", ErrInvalidBatch)
			}
			reservationEventType = event.Type
			reservationPayload = event.Data.Payload
			reservationEventSequence = event.Data.EventSequence
		default:
			return nil, fmt.Errorf("%w: event %q not allowed in reservation batch", ErrInvalidBatch, event.Type)
		}
	}
	if journalPayload == nil || reservationPayload == nil {
		return nil, fmt.Errorf("%w: reservation batch requires JournalPosted and reservation event", ErrInvalidBatch)
	}
	journal := buildJournalFromPayload(journalPayload, journalEventSequence, batch.CommandSequence)
	if err := validateJournalFields(journal); err != nil {
		return nil, err
	}
	if _, exists := current.Journals[journal.JournalID]; exists {
		return nil, fmt.Errorf("%w: %d", ErrDuplicateJournal, journal.JournalID)
	}
	if _, exists := current.JournalSources[journalSourceKey(journal)]; exists {
		return nil, fmt.Errorf("%w: %+v", ErrDuplicateSource, journalSourceKey(journal))
	}

	switch reservationEventType {
	case wal.EventReservationCreated:
		if batch.CommandType != wal.CommandPlaceLimit && batch.CommandType != wal.CommandPlaceMarket {
			return nil, fmt.Errorf("%w: ReservationCreated requires PLACE_LIMIT or PLACE_MARKET", ErrInvalidBatch)
		}
		payload, ok := reservationPayload.(*wal.ReservationCreatedPayload)
		if !ok || payload == nil {
			return nil, fmt.Errorf("%w: ReservationCreated payload type", ErrInvalidBatch)
		}
		return applyReservationCreatedBatch(current, batch, journal, payload, reservationEventSequence)
	case wal.EventReservationConsumed:
		if batch.CommandType != wal.CommandPlaceLimit && batch.CommandType != wal.CommandPlaceMarket {
			return nil, fmt.Errorf("%w: ReservationConsumed requires PLACE_LIMIT or PLACE_MARKET", ErrInvalidBatch)
		}
		payload, ok := reservationPayload.(*wal.ReservationConsumedPayload)
		if !ok || payload == nil {
			return nil, fmt.Errorf("%w: ReservationConsumed payload type", ErrInvalidBatch)
		}
		if journal.SourceType != wal.JournalTradeSettlement {
			return nil, fmt.Errorf("%w: ReservationConsumed requires TRADE_SETTLEMENT journal", ErrInvalidReservation)
		}
		return applyReservationMutationBatch(current, batch, journal, *payload, MutationConsumed, reservationEventSequence)
	case wal.EventReservationReleased:
		payload, ok := reservationPayload.(*wal.ReservationReleasedPayload)
		if !ok || payload == nil {
			return nil, fmt.Errorf("%w: ReservationReleased payload type", ErrInvalidBatch)
		}
		switch payload.SourceType {
		case wal.ReservationOrderCancellation:
			if batch.CommandType != wal.CommandCancel {
				return nil, fmt.Errorf("%w: ORDER_CANCELLATION release requires CANCEL", ErrInvalidBatch)
			}
			if journal.SourceType != wal.JournalOrderCancellation {
				return nil, fmt.Errorf("%w: ORDER_CANCELLATION release requires ORDER_CANCELLATION journal", ErrInvalidReservation)
			}
		case wal.ReservationTradeSettlement:
			if batch.CommandType != wal.CommandPlaceLimit && batch.CommandType != wal.CommandPlaceMarket {
				return nil, fmt.Errorf("%w: TRADE_SETTLEMENT release requires PLACE_LIMIT or PLACE_MARKET", ErrInvalidBatch)
			}
			if journal.SourceType != wal.JournalTradeSettlement {
				return nil, fmt.Errorf("%w: TRADE_SETTLEMENT release requires TRADE_SETTLEMENT journal", ErrInvalidReservation)
			}
		default:
			return nil, fmt.Errorf("%w: ReservationReleased sourceType %q", ErrInvalidReservation, payload.SourceType)
		}
		return applyReservationMutationBatch(current, batch, journal,
			wal.ReservationConsumedPayload(*payload), MutationReleased, reservationEventSequence)
	default:
		return nil, fmt.Errorf("%w: reservation event %q", ErrUnsupportedEvent, reservationEventType)
	}
}

func applyReservationCreatedBatch(current *StateStore, batch wal.EventBatch, journal Journal,
	payload *wal.ReservationCreatedPayload, eventSequence uint64) (*StateStore, error) {
	if payload.ReservationID == 0 || payload.AccountID == 0 || payload.OrderID == 0 ||
		!validAssetID(payload.AssetID) || payload.InitialAmount <= 0 ||
		payload.RemainingAmount != payload.InitialAmount ||
		payload.ConsumedAmount != 0 || payload.ReleasedAmount != 0 ||
		payload.Status != wal.ReservationActive || payload.Version != 1 ||
		payload.FundingJournalID == 0 || payload.SourceOrdinal != 1 {
		return nil, fmt.Errorf("%w: ReservationCreated fields invalid", ErrInvalidReservation)
	}
	account, ok := current.Accounts[payload.AccountID]
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrAccountNotFound, payload.AccountID)
	}
	if account.Type != wal.AccountUser || account.Status != wal.AccountActive {
		return nil, fmt.Errorf("%w: reservation account %d must be ACTIVE USER", ErrInvalidTransition, payload.AccountID)
	}
	asset, ok := current.Assets[payload.AssetID]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrAssetNotFound, payload.AssetID)
	}
	if asset.Status != wal.AssetActive {
		return nil, fmt.Errorf("%w: asset %q is not ACTIVE", ErrInvalidTransition, payload.AssetID)
	}
	if _, exists := current.Reservations[payload.ReservationID]; exists {
		return nil, fmt.Errorf("%w: reservation %d exists", ErrInvalidReservation, payload.ReservationID)
	}
	reservation := Reservation{
		ReservationID:   payload.ReservationID,
		AccountID:       payload.AccountID,
		OrderID:         payload.OrderID,
		AssetID:         payload.AssetID,
		InitialAmount:   payload.InitialAmount,
		RemainingAmount: payload.RemainingAmount,
		ConsumedAmount:  payload.ConsumedAmount,
		ReleasedAmount:  payload.ReleasedAmount,
		Version:         payload.Version,
		Status:          payload.Status,
	}
	if journal.JournalID != payload.FundingJournalID {
		return nil, fmt.Errorf("%w: fundingJournalId mismatch", ErrInvalidReservation)
	}
	if err := validateFundingJournal(journal, reservation, current.Accounts); err != nil {
		return nil, err
	}
	entry := ReservationEntry{
		ReservationID:   payload.ReservationID,
		EventSequence:   eventSequence,
		CommandSequence: batch.CommandSequence,
		SourceType:      wal.ReservationOrderFunding,
		SourceID:        payload.OrderID,
		SourceOrdinal:   1,
		MutationType:    MutationCreated,
		Reason:          reservationReasonOrderFunding,
		Amount:          payload.InitialAmount,
		RemainingBefore: 0,
		RemainingAfter:  payload.InitialAmount,
		JournalID:       payload.FundingJournalID,
	}
	if err := validateReservationEntryFields(entry); err != nil {
		return nil, err
	}
	entryKey := reservationEntryKey(entry)
	if _, exists := current.ReservationEntries[entryKey]; exists {
		return nil, fmt.Errorf("%w: duplicate reservation entry", ErrInvalidReservation)
	}
	sourceKey := reservationEntrySourceKey(entry)
	if _, exists := current.ReservationEntrySources[sourceKey]; exists {
		return nil, fmt.Errorf("%w: duplicate reservation entry source", ErrInvalidReservation)
	}

	working := current.Clone()
	if working == nil {
		return nil, fmt.Errorf("%w: clone returned nil", ErrInvalidState)
	}
	if err := projectJournal(journal, working.Accounts, working.Assets, working.Balances, working.SystemBalances); err != nil {
		return nil, err
	}
	working.Journals[journal.JournalID] = journal
	working.JournalSources[journalSourceKey(journal)] = journal.JournalID
	working.Reservations[reservation.ReservationID] = reservation
	working.ReservationEntries[entryKey] = entry
	working.ReservationEntrySources[sourceKey] = entryKey

	affected := make(map[uint64]uint64, len(journal.Postings))
	for _, posting := range journal.Postings {
		affected[posting.AccountID] = working.Accounts[posting.AccountID].Sequence
	}
	if err := applyAccountVersionChanges(working, batch.AccountVersionChanges, affected); err != nil {
		return nil, err
	}
	if err := working.validateInvariants(); err != nil {
		return nil, err
	}
	return working, nil
}

func applyReservationMutationBatch(current *StateStore, batch wal.EventBatch, journal Journal,
	payload wal.ReservationConsumedPayload, mutation MutationType, eventSequence uint64) (*StateStore, error) {
	if payload.ReservationID == 0 || payload.SourceID == 0 || payload.SourceOrdinal == 0 ||
		payload.JournalID == 0 || payload.Amount <= 0 ||
		payload.RemainingBefore < 0 || payload.RemainingAfter < 0 {
		return nil, fmt.Errorf("%w: reservation mutation fields invalid", ErrInvalidReservation)
	}
	if !validReservationSourceType(payload.SourceType) || !validReservationReason(payload.Reason) {
		return nil, fmt.Errorf("%w: reservation mutation enums invalid", ErrInvalidReservation)
	}
	switch mutation {
	case MutationConsumed:
		if payload.SourceType != wal.ReservationTradeSettlement ||
			payload.Reason != wal.ReservationReasonTradeSettlement {
			return nil, fmt.Errorf("%w: ReservationConsumed source/reason", ErrInvalidReservation)
		}
	case MutationReleased:
		switch payload.SourceType {
		case wal.ReservationOrderCancellation:
			if payload.Reason != wal.ReservationReasonOrderCancellation {
				return nil, fmt.Errorf("%w: ORDER_CANCELLATION release reason", ErrInvalidReservation)
			}
		case wal.ReservationTradeSettlement:
			if payload.Reason != wal.ReservationReasonPriceImprovement {
				return nil, fmt.Errorf("%w: TRADE_SETTLEMENT release reason", ErrInvalidReservation)
			}
		default:
			return nil, fmt.Errorf("%w: ReservationReleased sourceType %q", ErrInvalidReservation, payload.SourceType)
		}
	default:
		return nil, fmt.Errorf("%w: mutation type %q", ErrInvalidReservation, mutation)
	}
	reservation, exists := current.Reservations[payload.ReservationID]
	if !exists {
		return nil, fmt.Errorf("%w: reservation %d not found", ErrInvalidReservation, payload.ReservationID)
	}
	if reservation.Status != wal.ReservationActive || reservation.RemainingAmount <= 0 {
		return nil, fmt.Errorf("%w: reservation %d is not ACTIVE", ErrInvalidReservation, payload.ReservationID)
	}
	if payload.RemainingBefore != reservation.RemainingAmount ||
		payload.Amount > payload.RemainingBefore ||
		payload.RemainingAfter != payload.RemainingBefore-payload.Amount {
		return nil, fmt.Errorf("%w: reservation %d remaining chain invalid", ErrInvalidReservation, payload.ReservationID)
	}
	if journal.JournalID != payload.JournalID ||
		journal.ReservationID != payload.ReservationID ||
		journal.AssetID != reservation.AssetID ||
		journal.SourceType != wal.JournalSourceType(payload.SourceType) ||
		journal.SourceID != payload.SourceID {
		return nil, fmt.Errorf("%w: reservation %d journal link mismatch", ErrInvalidReservation, payload.ReservationID)
	}
	if payload.SourceType == wal.ReservationOrderCancellation {
		if err := validateCancelJournal(journal, reservation, payload.Amount, current.Accounts); err != nil {
			return nil, err
		}
	} else if err := validateTradeSettlementPostings(journal, reservation, payload.Amount, current.Accounts); err != nil {
		return nil, err
	}

	updated := reservation
	updated.RemainingAmount = payload.RemainingAfter
	if mutation == MutationConsumed {
		next, ok := checkedAddInt64(updated.ConsumedAmount, payload.Amount)
		if !ok {
			return nil, fmt.Errorf("%w: reservation %d consumed overflow", ErrInvalidReservation, payload.ReservationID)
		}
		updated.ConsumedAmount = next
	} else {
		next, ok := checkedAddInt64(updated.ReleasedAmount, payload.Amount)
		if !ok {
			return nil, fmt.Errorf("%w: reservation %d released overflow", ErrInvalidReservation, payload.ReservationID)
		}
		updated.ReleasedAmount = next
	}
	if updated.Version == math.MaxUint64 {
		return nil, fmt.Errorf("%w: reservation %d version overflow", ErrInvalidReservation, payload.ReservationID)
	}
	updated.Version++
	if updated.RemainingAmount == 0 {
		updated.Status = wal.ReservationClosed
	} else {
		updated.Status = wal.ReservationActive
	}
	if err := validateReservationRecord(updated, current.Accounts, current.Assets); err != nil {
		return nil, err
	}

	entry := ReservationEntry{
		ReservationID:   payload.ReservationID,
		EventSequence:   eventSequence,
		CommandSequence: batch.CommandSequence,
		SourceType:      payload.SourceType,
		SourceID:        payload.SourceID,
		SourceOrdinal:   payload.SourceOrdinal,
		MutationType:    mutation,
		Reason:          payload.Reason,
		Amount:          payload.Amount,
		RemainingBefore: payload.RemainingBefore,
		RemainingAfter:  payload.RemainingAfter,
		JournalID:       payload.JournalID,
	}
	if err := validateReservationEntryFields(entry); err != nil {
		return nil, err
	}
	entryKey := reservationEntryKey(entry)
	if _, exists := current.ReservationEntries[entryKey]; exists {
		return nil, fmt.Errorf("%w: duplicate reservation entry", ErrInvalidReservation)
	}
	sourceKey := reservationEntrySourceKey(entry)
	if _, exists := current.ReservationEntrySources[sourceKey]; exists {
		return nil, fmt.Errorf("%w: duplicate reservation entry source", ErrInvalidReservation)
	}

	working := current.Clone()
	if working == nil {
		return nil, fmt.Errorf("%w: clone returned nil", ErrInvalidState)
	}
	if err := projectJournal(journal, working.Accounts, working.Assets, working.Balances, working.SystemBalances); err != nil {
		return nil, err
	}
	working.Journals[journal.JournalID] = journal
	working.JournalSources[journalSourceKey(journal)] = journal.JournalID
	working.Reservations[updated.ReservationID] = updated
	working.ReservationEntries[entryKey] = entry
	working.ReservationEntrySources[sourceKey] = entryKey

	affected := make(map[uint64]uint64, len(journal.Postings))
	for _, posting := range journal.Postings {
		affected[posting.AccountID] = working.Accounts[posting.AccountID].Sequence
	}
	if err := applyAccountVersionChanges(working, batch.AccountVersionChanges, affected); err != nil {
		return nil, err
	}
	if err := working.validateInvariants(); err != nil {
		return nil, err
	}
	return working, nil
}

func applySimulatedCreditBatch(current *StateStore, batch wal.EventBatch) (*StateStore, error) {
	if len(batch.Events) != 2 {
		return nil, fmt.Errorf("%w: SIMULATED_CREDIT requires exactly 2 events, got %d", ErrInvalidBatch, len(batch.Events))
	}
	var creditPayload *wal.SimulatedCreditAppliedPayload
	var journalPayload *wal.JournalPostedPayload
	var creditEventSequence uint64
	var journalEventSequence uint64
	for _, event := range batch.Events {
		if event.Data.Scope != wal.ScopeGlobal || event.Data.Market != "" {
			return nil, fmt.Errorf("%w: %s must be GLOBAL with empty market", ErrInvalidBatch, event.Type)
		}
		switch event.Type {
		case wal.EventSimulatedCreditApplied:
			if creditPayload != nil {
				return nil, fmt.Errorf("%w: duplicate SimulatedCreditApplied event", ErrInvalidBatch)
			}
			payload, ok := event.Data.Payload.(*wal.SimulatedCreditAppliedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: SimulatedCreditApplied payload type", ErrInvalidBatch)
			}
			creditPayload = payload
			creditEventSequence = event.Data.EventSequence
		case wal.EventJournalPosted:
			if journalPayload != nil {
				return nil, fmt.Errorf("%w: duplicate JournalPosted event", ErrInvalidBatch)
			}
			payload, ok := event.Data.Payload.(*wal.JournalPostedPayload)
			if !ok || payload == nil {
				return nil, fmt.Errorf("%w: JournalPosted payload type", ErrInvalidBatch)
			}
			journalPayload = payload
			journalEventSequence = event.Data.EventSequence
		default:
			return nil, fmt.Errorf("%w: event %q not allowed in SIMULATED_CREDIT batch", ErrInvalidBatch, event.Type)
		}
	}
	if creditPayload == nil || journalPayload == nil {
		return nil, fmt.Errorf("%w: SIMULATED_CREDIT requires SimulatedCreditApplied and JournalPosted", ErrInvalidBatch)
	}
	if !current.Control.FundsModeEnabled {
		return nil, ErrFundsModeDisabled
	}
	if creditPayload.RequestID == "" || creditPayload.RequestID != batch.RequestID {
		return nil, fmt.Errorf("%w: simulated credit requestId does not match batch", ErrInvalidBatch)
	}
	if creditPayload.CreditID == 0 || creditPayload.AccountID == 0 || creditPayload.JournalID == 0 ||
		creditPayload.SourceID == 0 || creditPayload.SourceOrdinal != 1 ||
		creditPayload.SourceType != wal.JournalSimulatedCredit ||
		!validAssetID(creditPayload.AssetID) || creditPayload.Amount <= 0 {
		return nil, fmt.Errorf("%w: simulated credit fields invalid", ErrInvalidBatch)
	}
	creditAccount, ok := current.Accounts[creditPayload.AccountID]
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrAccountNotFound, creditPayload.AccountID)
	}
	if creditAccount.Type != wal.AccountUser || creditAccount.Status != wal.AccountActive {
		return nil, fmt.Errorf("%w: credit account %d must be ACTIVE USER", ErrInvalidTransition, creditPayload.AccountID)
	}
	creditAsset, ok := current.Assets[creditPayload.AssetID]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrAssetNotFound, creditPayload.AssetID)
	}
	if creditAsset.Status != wal.AssetActive {
		return nil, fmt.Errorf("%w: asset %q is not ACTIVE", ErrInvalidTransition, creditPayload.AssetID)
	}
	if _, exists := current.Credits[creditPayload.CreditID]; exists {
		return nil, fmt.Errorf("%w: %d", ErrDuplicateCredit, creditPayload.CreditID)
	}
	if _, exists := current.Journals[creditPayload.JournalID]; exists {
		return nil, fmt.Errorf("%w: %d", ErrDuplicateJournal, creditPayload.JournalID)
	}
	sourceKey := JournalSourceKey{
		SourceType:    wal.JournalSimulatedCredit,
		SourceID:      creditPayload.SourceID,
		SourceOrdinal: 1,
	}
	if _, exists := current.JournalSources[sourceKey]; exists {
		return nil, fmt.Errorf("%w: %+v", ErrDuplicateSource, sourceKey)
	}

	postings := make([]Posting, len(journalPayload.Postings))
	for i, posting := range journalPayload.Postings {
		postings[i] = Posting{
			AccountID:         posting.AccountID,
			LedgerAccountCode: posting.LedgerAccountCode,
			AssetID:           posting.AssetID,
			Direction:         posting.Direction,
			Amount:            posting.Amount,
		}
	}
	journal := Journal{
		JournalID:       journalPayload.JournalID,
		SourceType:      journalPayload.SourceType,
		SourceID:        journalPayload.SourceID,
		SourceOrdinal:   journalPayload.SourceOrdinal,
		AssetID:         journalPayload.AssetID,
		ReservationID:   journalPayload.ReservationID,
		Postings:        postings,
		EventSequence:   journalEventSequence,
		CommandSequence: batch.CommandSequence,
	}
	credit := Credit{
		CreditID:      creditPayload.CreditID,
		AccountID:     creditPayload.AccountID,
		AssetID:       creditPayload.AssetID,
		Amount:        creditPayload.Amount,
		JournalID:     creditPayload.JournalID,
		SourceType:    creditPayload.SourceType,
		SourceID:      creditPayload.SourceID,
		SourceOrdinal: creditPayload.SourceOrdinal,
		RequestID:     creditPayload.RequestID,
		EventSequence: creditEventSequence,
	}
	if err := validateSimulatedCreditJournal(journal, credit, current.Accounts); err != nil {
		return nil, err
	}
	for _, posting := range journal.Postings {
		account := current.Accounts[posting.AccountID]
		if account.Status != wal.AccountActive {
			return nil, fmt.Errorf("%w: account %d is not ACTIVE", ErrInvalidTransition, posting.AccountID)
		}
	}

	working := current.Clone()
	if working == nil {
		return nil, fmt.Errorf("%w: clone returned nil", ErrInvalidState)
	}
	if err := projectJournal(journal, working.Accounts, working.Assets, working.Balances, working.SystemBalances); err != nil {
		return nil, err
	}
	working.Journals[journal.JournalID] = journal
	working.JournalSources[journalSourceKey(journal)] = journal.JournalID
	working.Credits[credit.CreditID] = credit

	affected := make(map[uint64]uint64, len(journal.Postings))
	for _, posting := range journal.Postings {
		account := working.Accounts[posting.AccountID]
		affected[posting.AccountID] = account.Sequence
	}
	if err := applyAccountVersionChanges(working, batch.AccountVersionChanges, affected); err != nil {
		return nil, err
	}
	if err := working.validateInvariants(); err != nil {
		return nil, err
	}
	return working, nil
}

func validateCommandEvent(command wal.CommandType, eventType wal.EventType) error {
	want, ok := commandEventType(command)
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnsupportedCommand, command)
	}
	if eventType != want {
		return fmt.Errorf("%w: command %q requires %q, got %q", ErrInvalidBatch, command, want, eventType)
	}
	return nil
}

func commandEventType(command wal.CommandType) (wal.EventType, bool) {
	switch command {
	case wal.CommandCreateAccount:
		return wal.EventAccountCreated, true
	case wal.CommandChangeAccountStatus:
		return wal.EventAccountStatusChanged, true
	case wal.CommandCreateAsset:
		return wal.EventAssetCreated, true
	case wal.CommandChangeAssetStatus:
		return wal.EventAssetStatusChanged, true
	case wal.CommandPrepareFundsMode:
		return wal.EventFundsModePrepared, true
	case wal.CommandActivateFundsTrading:
		return wal.EventFundsTradingActivated, true
	default:
		return "", false
	}
}

func applyManagementEvent(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	switch event.Type {
	case wal.EventAccountCreated:
		return applyAccountCreated(state, event)
	case wal.EventAccountStatusChanged:
		return applyAccountStatusChanged(state, event)
	case wal.EventAssetCreated:
		return applyAssetCreated(state, event)
	case wal.EventAssetStatusChanged:
		return applyAssetStatusChanged(state, event)
	case wal.EventFundsModePrepared:
		return applyFundsModePrepared(state, event)
	case wal.EventFundsTradingActivated:
		return applyFundsTradingActivated(state, event)
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedEvent, event.Type)
	}
}

func applyAccountCreated(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.AccountCreatedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: AccountCreated payload type", ErrInvalidBatch)
	}
	if payload.AccountID == 0 {
		return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidBatch)
	}
	if !validAccountType(payload.AccountType) {
		return nil, fmt.Errorf("%w: accountType %q", ErrInvalidBatch, payload.AccountType)
	}
	if payload.Status != wal.AccountActive {
		return nil, fmt.Errorf("%w: AccountCreated status must be ACTIVE", ErrInvalidBatch)
	}
	if payload.CreatedAt < 0 {
		return nil, fmt.Errorf("%w: AccountCreated createdAt negative", ErrInvalidBatch)
	}
	if _, exists := state.Accounts[payload.AccountID]; exists {
		return nil, fmt.Errorf("%w: %d", ErrAccountExists, payload.AccountID)
	}
	state.Accounts[payload.AccountID] = Account{
		AccountID:            payload.AccountID,
		Type:                 payload.AccountType,
		Status:               payload.Status,
		Sequence:             1,
		CreatedEventSequence: event.Data.EventSequence,
	}
	return map[uint64]uint64{}, nil
}

func applyAccountStatusChanged(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.AccountStatusChangedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: AccountStatusChanged payload type", ErrInvalidBatch)
	}
	if payload.AccountID == 0 {
		return nil, fmt.Errorf("%w: accountId must be >=1", ErrInvalidBatch)
	}
	account, exists := state.Accounts[payload.AccountID]
	if !exists {
		return nil, fmt.Errorf("%w: %d", ErrAccountNotFound, payload.AccountID)
	}
	if !validAccountStatus(payload.ExpectedStatus) || !validAccountStatus(payload.NewStatus) {
		return nil, fmt.Errorf("%w: account status enum", ErrInvalidBatch)
	}
	if account.Status != payload.ExpectedStatus {
		return nil, fmt.Errorf("%w: account %d expected status %q got %q",
			ErrInvalidTransition, payload.AccountID, payload.ExpectedStatus, account.Status)
	}
	if payload.NewStatus == payload.ExpectedStatus {
		return nil, fmt.Errorf("%w: account %d status unchanged", ErrInvalidTransition, payload.AccountID)
	}
	if payload.Reason == "" {
		return nil, fmt.Errorf("%w: AccountStatusChanged reason empty", ErrInvalidBatch)
	}
	if !validActor(payload.Actor) {
		return nil, fmt.Errorf("%w: actor %q", ErrInvalidBatch, payload.Actor)
	}
	account.Status = payload.NewStatus
	state.Accounts[payload.AccountID] = account
	return map[uint64]uint64{payload.AccountID: account.Sequence}, nil
}

func applyAssetCreated(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.AssetCreatedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: AssetCreated payload type", ErrInvalidBatch)
	}
	if !validAssetID(payload.AssetID) {
		return nil, fmt.Errorf("%w: assetId %q", ErrInvalidBatch, payload.AssetID)
	}
	if payload.Scale > 18 {
		return nil, fmt.Errorf("%w: asset scale %d", ErrInvalidBatch, payload.Scale)
	}
	if payload.Status != wal.AssetActive {
		return nil, fmt.Errorf("%w: AssetCreated status must be ACTIVE", ErrInvalidBatch)
	}
	if payload.CreatedAt < 0 {
		return nil, fmt.Errorf("%w: AssetCreated createdAt negative", ErrInvalidBatch)
	}
	if _, exists := state.Assets[payload.AssetID]; exists {
		return nil, fmt.Errorf("%w: %q", ErrAssetExists, payload.AssetID)
	}
	state.Assets[payload.AssetID] = Asset{
		AssetID:              payload.AssetID,
		Scale:                payload.Scale,
		Status:               payload.Status,
		CreatedEventSequence: event.Data.EventSequence,
	}
	return map[uint64]uint64{}, nil
}

func applyAssetStatusChanged(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.AssetStatusChangedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: AssetStatusChanged payload type", ErrInvalidBatch)
	}
	if !validAssetID(payload.AssetID) {
		return nil, fmt.Errorf("%w: assetId %q", ErrInvalidBatch, payload.AssetID)
	}
	asset, exists := state.Assets[payload.AssetID]
	if !exists {
		return nil, fmt.Errorf("%w: %q", ErrAssetNotFound, payload.AssetID)
	}
	if !validAssetStatus(payload.ExpectedStatus) || !validAssetStatus(payload.NewStatus) {
		return nil, fmt.Errorf("%w: asset status enum", ErrInvalidBatch)
	}
	if asset.Status != payload.ExpectedStatus {
		return nil, fmt.Errorf("%w: asset %q expected status %q got %q",
			ErrInvalidTransition, payload.AssetID, payload.ExpectedStatus, asset.Status)
	}
	if payload.NewStatus == payload.ExpectedStatus {
		return nil, fmt.Errorf("%w: asset %q status unchanged", ErrInvalidTransition, payload.AssetID)
	}
	if payload.Reason == "" {
		return nil, fmt.Errorf("%w: AssetStatusChanged reason empty", ErrInvalidBatch)
	}
	asset.Status = payload.NewStatus
	state.Assets[payload.AssetID] = asset
	return map[uint64]uint64{}, nil
}

func applyFundsModePrepared(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.FundsModePreparedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: FundsModePrepared payload type", ErrInvalidBatch)
	}
	if payload.Reason == "" {
		return nil, fmt.Errorf("%w: FundsModePrepared reason empty", ErrInvalidBatch)
	}
	if !validActor(payload.Actor) {
		return nil, fmt.Errorf("%w: actor %q", ErrInvalidBatch, payload.Actor)
	}
	currentFlags := wal.Flags{
		FundsModeEnabled:    state.Control.FundsModeEnabled,
		FundsTradingEnabled: state.Control.FundsTradingEnabled,
	}
	wantPrevious := wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false}
	wantNext := wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false}
	if currentFlags != wantPrevious || payload.ExpectedPreviousFlags != wantPrevious || payload.NewFlags != wantNext {
		return nil, fmt.Errorf("%w: FundsModePrepared flags", ErrInvalidTransition)
	}
	if state.Control.ControlVersion == math.MaxUint64 || payload.ControlVersion != state.Control.ControlVersion+1 {
		return nil, fmt.Errorf("%w: FundsModePrepared controlVersion %d current %d",
			ErrInvalidTransition, payload.ControlVersion, state.Control.ControlVersion)
	}
	state.Control.ControlVersion = payload.ControlVersion
	state.Control.FundsModeEnabled = payload.NewFlags.FundsModeEnabled
	state.Control.FundsTradingEnabled = payload.NewFlags.FundsTradingEnabled
	state.Control.ConfigHash = payload.ConfigHash
	return map[uint64]uint64{}, nil
}

func applyFundsTradingActivated(state *StateStore, event wal.Event) (map[uint64]uint64, error) {
	payload, ok := event.Data.Payload.(*wal.FundsTradingActivatedPayload)
	if !ok || payload == nil {
		return nil, fmt.Errorf("%w: FundsTradingActivated payload type", ErrInvalidBatch)
	}
	if payload.Reason == "" {
		return nil, fmt.Errorf("%w: FundsTradingActivated reason empty", ErrInvalidBatch)
	}
	if !validActor(payload.Actor) {
		return nil, fmt.Errorf("%w: actor %q", ErrInvalidBatch, payload.Actor)
	}
	currentFlags := wal.Flags{
		FundsModeEnabled:    state.Control.FundsModeEnabled,
		FundsTradingEnabled: state.Control.FundsTradingEnabled,
	}
	wantPrevious := wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false}
	wantNext := wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true}
	if currentFlags != wantPrevious || payload.ExpectedPreviousFlags != wantPrevious || payload.NewFlags != wantNext {
		return nil, fmt.Errorf("%w: FundsTradingActivated flags", ErrInvalidTransition)
	}
	if state.Control.ControlVersion == math.MaxUint64 || payload.ControlVersion != state.Control.ControlVersion+1 {
		return nil, fmt.Errorf("%w: FundsTradingActivated controlVersion %d current %d",
			ErrInvalidTransition, payload.ControlVersion, state.Control.ControlVersion)
	}
	state.Control.ControlVersion = payload.ControlVersion
	state.Control.FundsModeEnabled = payload.NewFlags.FundsModeEnabled
	state.Control.FundsTradingEnabled = payload.NewFlags.FundsTradingEnabled
	state.Control.ConfigHash = payload.ConfigHash
	return map[uint64]uint64{}, nil
}

// applyAccountVersionChanges validates the exact affected account set and then
// applies sequence increments to the candidate store.
func applyAccountVersionChanges(state *StateStore, changes []wal.AccountVersionChange, affected map[uint64]uint64) error {
	if changes == nil {
		return fmt.Errorf("%w: accountVersionChanges missing", ErrInvalidBatch)
	}
	if len(changes) != len(affected) {
		return fmt.Errorf("%w: accountVersionChanges count %d want %d",
			ErrAccountVersionMismatch, len(changes), len(affected))
	}
	var previousID uint64
	for i, change := range changes {
		if i > 0 && change.AccountID <= previousID {
			return fmt.Errorf("%w: accountVersionChanges not strictly ascending at %d",
				ErrAccountVersionMismatch, i)
		}
		expected, ok := affected[change.AccountID]
		if !ok {
			return fmt.Errorf("%w: account %d not affected", ErrAccountVersionMismatch, change.AccountID)
		}
		account, ok := state.Accounts[change.AccountID]
		if !ok {
			return fmt.Errorf("%w: account %d not found", ErrAccountVersionMismatch, change.AccountID)
		}
		if account.Sequence != expected || change.ExpectedSequence != expected {
			return fmt.Errorf("%w: account %d expectedSequence %d current %d affected %d",
				ErrAccountVersionMismatch, change.AccountID, change.ExpectedSequence, account.Sequence, expected)
		}
		if expected == math.MaxUint64 || change.NewSequence != expected+1 {
			return fmt.Errorf("%w: account %d newSequence %d expected %d+1",
				ErrAccountVersionMismatch, change.AccountID, change.NewSequence, expected)
		}
		previousID = change.AccountID
	}
	for _, change := range changes {
		account := state.Accounts[change.AccountID]
		account.Sequence = change.NewSequence
		state.Accounts[change.AccountID] = account
	}
	return nil
}
