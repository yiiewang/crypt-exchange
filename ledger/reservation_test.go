package ledger

import (
	"errors"
	"reflect"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func TestLegacyReservationApplyPathRemoved(t *testing.T) {
	cases := []struct {
		name    string
		command wal.CommandType
		variant wal.EventType
	}{
		{"place_limit_created", wal.CommandPlaceLimit, wal.EventReservationCreated},
		{"place_market_consumed", wal.CommandPlaceMarket, wal.EventReservationConsumed},
		{"cancel_released", wal.CommandCancel, wal.EventReservationReleased},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := setupCreditState(t)
			base := state.Clone()
			batch := legacyReservationCarrierBatch(t, state, tc.command, tc.variant)
			_, err := ApplyBatch(state, batch, batch.WALSequence)
			if err == nil {
				t.Fatal("expected legacy reservation batch rejection")
			}
			if !errors.Is(err, ErrLegacyReservationCarrier) {
				t.Fatalf("error = %v, want ErrLegacyReservationCarrier", err)
			}
			if !errors.Is(err, ErrInvalidBatch) {
				t.Fatalf("error = %v, want ErrInvalidBatch", err)
			}
			if errors.Is(err, ErrInvalidIdempotency) {
				t.Fatalf("error = %v, must not fail in idempotency envelope validation", err)
			}
			if !reflect.DeepEqual(state, base) {
				t.Fatal("rejected batch mutated state")
			}
		})
	}
}

func TestReservationSourceKeysIncludeReservationID(t *testing.T) {
	entry := ReservationEntry{
		ReservationID: 1, SourceType: wal.ReservationTradeSettlement,
		SourceID: 555, SourceOrdinal: 1,
	}
	other := entry
	other.ReservationID = 2
	if reservationEntrySourceKey(entry) == reservationEntrySourceKey(other) {
		t.Fatal("reservation source key must include reservationId")
	}
	if entryKey := reservationEntryKey(entry); entryKey.ReservationID != 1 || entryKey.EventSequence != entry.EventSequence {
		t.Fatalf("entry key = %+v", entryKey)
	}
}

// TestStage36FZ11SourceTypeUniqueness verifies FZ-11 journal and reservation
// entry source-type validation stay separated and the journal source unique key
// (sourceType, sourceId, sourceOrdinal) rejects duplicates without changing
// state.
func TestStage36FZ11SourceTypeUniqueness(t *testing.T) {
	t.Run("journal_and_reservation_source_type_separation", func(t *testing.T) {
		simJournal := Journal{
			JournalID: 1, SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1,
			AssetID: "BTC", ReservationID: 0, EventSequence: 1, CommandSequence: 1,
			Postings: []Posting{
				{AccountID: 2, LedgerAccountCode: wal.LedgerExternalClearing, AssetID: "BTC", Direction: wal.DirectionDebit, Amount: 10},
				{AccountID: 1, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: "BTC", Direction: wal.DirectionCredit, Amount: 10},
			},
		}
		if err := validateJournalFields(simJournal); err != nil {
			t.Fatalf("valid simulated credit journal rejected: %v", err)
		}
		withReservation := simJournal
		withReservation.ReservationID = 1
		if err := validateJournalFields(withReservation); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("simulated credit with reservationId error = %v, want ErrInvalidJournal", err)
		}

		fundingJournal := Journal{
			JournalID: 2, SourceType: wal.JournalOrderFunding, SourceID: 1, SourceOrdinal: 1,
			AssetID: "USDT", ReservationID: 1, EventSequence: 1, CommandSequence: 1,
			Postings: []Posting{
				{AccountID: 1, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: "USDT", Direction: wal.DirectionDebit, Amount: 10},
				{AccountID: 1, LedgerAccountCode: wal.LedgerUserReserved, AssetID: "USDT", Direction: wal.DirectionCredit, Amount: 10},
			},
		}
		if err := validateJournalFields(fundingJournal); err != nil {
			t.Fatalf("valid order funding journal rejected: %v", err)
		}
		noReservation := fundingJournal
		noReservation.ReservationID = 0
		if err := validateJournalFields(noReservation); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("order funding without reservationId error = %v, want ErrInvalidJournal", err)
		}
		badOrdinal := fundingJournal
		badOrdinal.SourceOrdinal = 2
		if err := validateJournalFields(badOrdinal); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("order funding sourceOrdinal=2 error = %v, want ErrInvalidJournal", err)
		}

		tradeJournal := fundingJournal
		tradeJournal.SourceType = wal.JournalTradeSettlement
		tradeJournal.SourceOrdinal = 1
		if err := validateJournalFields(tradeJournal); err != nil {
			t.Fatalf("valid trade settlement journal rejected: %v", err)
		}
		badTrade := tradeJournal
		badTrade.SourceOrdinal = 0
		if err := validateJournalFields(badTrade); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("trade settlement sourceOrdinal=0 error = %v, want ErrInvalidJournal", err)
		}

		entry := ReservationEntry{
			ReservationID: 1, EventSequence: 2, CommandSequence: 2,
			SourceType: wal.ReservationTradeSettlement, SourceID: 1, SourceOrdinal: 1,
			MutationType: MutationConsumed, Reason: wal.ReservationReasonTradeSettlement,
			Amount: 10, RemainingBefore: 10, RemainingAfter: 0, JournalID: 2,
		}
		if err := validateReservationEntryFields(entry); err != nil {
			t.Fatalf("valid reservation entry rejected: %v", err)
		}
		simEntry := entry
		// Journal-only source type must not be accepted for entry validation.
		simEntry.SourceType = wal.ReservationSourceType("SIMULATED_CREDIT")
		if err := validateReservationEntryFields(simEntry); !errors.Is(err, ErrInvalidReservation) {
			t.Fatalf("simulated-credit entry sourceType error = %v, want ErrInvalidReservation", err)
		}
	})

	t.Run("duplicate_journal_source_key_rejected", func(t *testing.T) {
		state := setupFZScaleZeroFundedState(t)
		maker := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 10, "src-maker", "req-maker")
		state = mustApplyForTest(t, state, maker, maker.WALSequence)
		base := state.Clone()
		crossing := makeCrossingLimitBatch(t, state, 1, 1, 4, "src-taker", "src-maker", "req-cross")
		// Replace the base journal's SourceOrdinal 2 with 1 so it collides with
		// the quote journal key (TRADE_SETTLEMENT, tradeId=1, ordinal=1).
		var mutated bool
		for i := range crossing.Events {
			if crossing.Events[i].Type != wal.EventJournalPosted {
				continue
			}
			payload := crossing.Events[i].Data.Payload.(*wal.JournalPostedPayload)
			if payload.SourceOrdinal == 2 {
				payload.SourceOrdinal = 1
				mutated = true
			}
		}
		if !mutated {
			t.Fatal("base settlement journal not found")
		}
		got, err := ApplyBatch(state, crossing, crossing.WALSequence)
		if got != nil {
			t.Fatal("duplicate journal source batch returned state")
		}
		if !errors.Is(err, ErrDuplicateSource) {
			t.Fatalf("error = %v, want ErrDuplicateSource", err)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("duplicate journal source batch mutated state")
		}
	})

	t.Run("order_batch_rejects_simulated_credit_journal_type", func(t *testing.T) {
		state := setupFZScaleZeroFundedState(t)
		maker := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 10, "src-maker", "req-maker")
		state = mustApplyForTest(t, state, maker, maker.WALSequence)
		base := state.Clone()
		crossing := makeCrossingLimitBatch(t, state, 1, 1, 4, "src-taker", "src-maker", "req-cross")
		found := false
		for i := range crossing.Events {
			if crossing.Events[i].Type != wal.EventJournalPosted {
				continue
			}
			payload := crossing.Events[i].Data.Payload.(*wal.JournalPostedPayload)
			if payload.SourceOrdinal == 1 {
				payload.SourceType = wal.JournalSimulatedCredit
				found = true
				break
			}
		}
		if !found {
			t.Fatal("quote journal event not found")
		}
		if _, err := ApplyBatch(state, crossing, crossing.WALSequence); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("error = %v, want ErrInvalidJournal", err)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("simulated credit journal in order batch mutated state")
		}
	})
}

func duplicateMakerConsumedSourceBatch(t *testing.T, crossing wal.EventBatch) wal.EventBatch {
	t.Helper()
	batch := cloneTestBatch(crossing)
	events := append([]wal.Event{}, batch.Events...)
	idx := -1
	for i := range events {
		if events[i].Type != wal.EventReservationConsumed {
			continue
		}
		p := events[i].Data.Payload.(*wal.ReservationConsumedPayload)
		if p.ReservationID == 1 {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("maker reservation consumed event not found")
	}
	dupPayload := *events[idx].Data.Payload.(*wal.ReservationConsumedPayload)
	dupPayload.Amount = 2
	dupPayload.RemainingBefore = 6
	dupPayload.RemainingAfter = 4
	dup := events[idx]
	dup.Data.Payload = &dupPayload
	newEvents := make([]wal.Event, 0, len(events)+1)
	newEvents = append(newEvents, events[:idx+1]...)
	newEvents = append(newEvents, dup)
	newEvents = append(newEvents, events[idx+1:]...)
	first := newEvents[0].Data.EventSequence
	for i := range newEvents {
		newEvents[i].Data.EventSequence = first + uint64(i)
	}
	batch.Events = newEvents
	batch.IdempotencyResult.EventSequenceStart = first
	batch.IdempotencyResult.EventSequenceEnd = first + uint64(len(newEvents)-1)
	return batch
}

// TestStage36FZ11EntrySourceIncludesReservationID verifies FZ-11 reservation
// entry primary key (reservationId, eventSequence) and source key
// (reservationId, sourceType, sourceId, sourceOrdinal): the same source tuple
// under different reservations does not conflict, while a duplicate source
// tuple under the same reservation is rejected without state mutation.
func TestStage36FZ11EntrySourceIncludesReservationID(t *testing.T) {
	state := setupFZScaleZeroFundedState(t)
	maker := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 10, "srcid-maker", "req-maker")
	state = mustApplyForTest(t, state, maker, maker.WALSequence)
	crossing := makeCrossingLimitBatch(t, state, 1, 1, 4, "srcid-taker", "srcid-maker", "req-cross")
	next := mustApplyForTest(t, state, crossing, crossing.WALSequence)

	var consumed []ReservationEntry
	for _, entry := range next.ReservationEntries {
		if entry.MutationType == MutationConsumed {
			consumed = append(consumed, entry)
		}
	}
	if len(consumed) != 2 {
		t.Fatalf("consumed entries = %d, want 2", len(consumed))
	}
	sourceTypes := map[uint64]ReservationEntry{}
	for _, entry := range consumed {
		sourceTypes[entry.ReservationID] = entry
	}
	if len(sourceTypes) != 2 {
		t.Fatalf("consumed entries are not isolated by reservationId: %+v", consumed)
	}
	for reservationID, entry := range sourceTypes {
		if entry.SourceType != wal.ReservationTradeSettlement || entry.SourceID != 1 || entry.SourceOrdinal != 1 {
			t.Fatalf("unexpected consumed source tuple: %+v", entry)
		}
		sourceKey := ReservationEntrySourceKey{
			ReservationID: reservationID,
			SourceType:    entry.SourceType,
			SourceID:      entry.SourceID,
			SourceOrdinal: entry.SourceOrdinal,
		}
		entryKey, ok := next.ReservationEntrySources[sourceKey]
		if !ok || entryKey != reservationEntryKey(entry) {
			t.Fatalf("source key %+v maps to %+v, want %+v", sourceKey, entryKey, reservationEntryKey(entry))
		}
	}
	keyA := ReservationEntrySourceKey{ReservationID: 1, SourceType: wal.ReservationTradeSettlement, SourceID: 1, SourceOrdinal: 1}
	keyB := ReservationEntrySourceKey{ReservationID: 2, SourceType: wal.ReservationTradeSettlement, SourceID: 1, SourceOrdinal: 1}
	if keyA == keyB {
		t.Fatal("source key equality must include reservationId")
	}
	if next.ReservationEntrySources[keyA] == next.ReservationEntrySources[keyB] {
		t.Fatal("different reservations with same source tuple share entry key")
	}
	if err := next.validateInvariants(); err != nil {
		t.Fatalf("crossing state invariants invalid: %v", err)
	}

	base := state.Clone()
	dupBatch := duplicateMakerConsumedSourceBatch(t, crossing)
	got, err := ApplyBatch(state, dupBatch, dupBatch.WALSequence)
	if got != nil {
		t.Fatal("duplicate entry source batch returned state")
	}
	if !errors.Is(err, ErrInvalidReservation) {
		t.Fatalf("error = %v, want ErrInvalidReservation", err)
	}
	if !reflect.DeepEqual(state, base) {
		t.Fatal("duplicate entry source batch mutated state")
	}

	// State-level duplicate source mapping must also fail invariants.
	corrupt := next.Clone()
	delete(corrupt.ReservationEntrySources, keyB)
	corrupt.ReservationEntrySources[keyA] = reservationEntryKey(sourceTypes[2])
	if err := corrupt.validateInvariants(); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("corrupted entry source index error = %v, want ErrInvalidState", err)
	}
}
