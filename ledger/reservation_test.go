package ledger

import (
	"sort"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func setupReservationState(t *testing.T) *StateStore {
	t.Helper()
	state := setupCreditState(t)
	credit := newCreditPayload(1, "BTC", 1000, 1, 10, 1, "req-credit")
	journal := newJournalPayload(2, 1, "BTC", 1000, 10, 1)
	state = mustApplyForTest(t, state,
		makeSimulatedCreditBatch(5, credit, journal, creditVersionChanges(1, 2, 1, 1), false), 5)
	state = mustApplyForTest(t, state,
		testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated,
			&wal.AccountCreatedPayload{
				AccountID:   3,
				AccountType: wal.AccountUser,
				Status:      wal.AccountActive,
				CreatedAt:   10,
			}, 6, nil), 6)
	return state
}

func fundingJournalPayload(orderID, reservationID, accountID uint64, assetID string, amount int64, journalID uint64) *wal.JournalPostedPayload {
	return &wal.JournalPostedPayload{
		JournalID:     journalID,
		SourceType:    wal.JournalOrderFunding,
		SourceID:      orderID,
		SourceOrdinal: 1,
		AssetID:       assetID,
		ReservationID: reservationID,
		Postings: []wal.Posting{
			{
				AccountID:         accountID,
				LedgerAccountCode: wal.LedgerUserAvailable,
				AssetID:           assetID,
				Direction:         wal.DirectionDebit,
				Amount:            amount,
			},
			{
				AccountID:         accountID,
				LedgerAccountCode: wal.LedgerUserReserved,
				AssetID:           assetID,
				Direction:         wal.DirectionCredit,
				Amount:            amount,
			},
		},
	}
}

func fundingReservationPayload(reservationID, accountID, orderID uint64, assetID string, amount int64, journalID uint64) *wal.ReservationCreatedPayload {
	return &wal.ReservationCreatedPayload{
		ReservationID:    reservationID,
		AccountID:        accountID,
		OrderID:          orderID,
		AssetID:          assetID,
		InitialAmount:    amount,
		RemainingAmount:  amount,
		ConsumedAmount:   0,
		ReleasedAmount:   0,
		Status:           wal.ReservationActive,
		Version:          1,
		FundingJournalID: journalID,
		SourceOrdinal:    1,
	}
}

func reservationMutationJournal(orderID, reservationID, accountID, counterAccountID uint64, assetID string,
	sourceType wal.JournalSourceType, sourceID uint64, sourceOrdinal uint32, amount int64, journalID uint64) *wal.JournalPostedPayload {
	postings := []wal.Posting{
		{
			AccountID:         accountID,
			LedgerAccountCode: wal.LedgerUserReserved,
			AssetID:           assetID,
			Direction:         wal.DirectionDebit,
			Amount:            amount,
		},
	}
	if sourceType == wal.JournalOrderCancellation {
		postings = append(postings, wal.Posting{
			AccountID:         accountID,
			LedgerAccountCode: wal.LedgerUserAvailable,
			AssetID:           assetID,
			Direction:         wal.DirectionCredit,
			Amount:            amount,
		})
	} else if counterAccountID == accountID {
		postings = append(postings, wal.Posting{
			AccountID:         accountID,
			LedgerAccountCode: wal.LedgerUserAvailable,
			AssetID:           assetID,
			Direction:         wal.DirectionCredit,
			Amount:            amount,
		})
	} else {
		postings = append(postings, wal.Posting{
			AccountID:         counterAccountID,
			LedgerAccountCode: wal.LedgerUserAvailable,
			AssetID:           assetID,
			Direction:         wal.DirectionCredit,
			Amount:            amount,
		})
	}
	return &wal.JournalPostedPayload{
		JournalID:     journalID,
		SourceType:    sourceType,
		SourceID:      sourceID,
		SourceOrdinal: sourceOrdinal,
		AssetID:       assetID,
		ReservationID: reservationID,
		Postings:      postings,
	}
}

func makeReservationEventBatch(seq uint64, command wal.CommandType, eventType wal.EventType,
	eventPayload wal.EventPayload, journal *wal.JournalPostedPayload, changes []wal.AccountVersionChange, journalFirst bool) wal.EventBatch {
	if changes == nil {
		changes = []wal.AccountVersionChange{}
	}
	event := wal.Event{
		Type: eventType,
		Data: wal.EventEnvelope{
			EventSequence: seq,
			EventType:     eventType,
			Scope:         wal.ScopeMarket,
			Market:        "BTCUSDT",
			Timestamp:     100,
			Payload:       eventPayload,
		},
	}
	journalEvent := wal.Event{
		Type: wal.EventJournalPosted,
		Data: wal.EventEnvelope{
			EventSequence: seq + 1,
			EventType:     wal.EventJournalPosted,
			Scope:         wal.ScopeMarket,
			Market:        "BTCUSDT",
			Timestamp:     100,
			Payload:       journal,
		},
	}
	events := []wal.Event{event, journalEvent}
	if journalFirst {
		journalEvent.Data.EventSequence = seq
		event.Data.EventSequence = seq + 1
		events = []wal.Event{journalEvent, event}
	}
	return wal.EventBatch{
		WALSequence:     seq,
		CommandSequence: seq,
		CommandType:     command,
		RequestID:       "req-res",
		Events:          events,
		CreatedAt:       100,
		IdempotencyResult: &wal.IdempotencyResult{
			EventSequenceStart: seq,
			EventSequenceEnd:   seq + 1,
		},
		AccountVersionChanges: changes,
	}
}

func fundedReservationState(t *testing.T) *StateStore {
	t.Helper()
	state := setupReservationState(t)
	journal := fundingJournalPayload(700, 1, 1, "BTC", 300, 20)
	payload := fundingReservationPayload(1, 1, 700, "BTC", 300, 20)
	batch := makeReservationEventBatch(7, wal.CommandPlaceLimit, wal.EventReservationCreated,
		payload, journal, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 2, NewSequence: 3}}, false)
	return mustApplyForTest(t, state, batch, 7)
}

func TestApplyReservationCreatedAndReference(t *testing.T) {
	state := setupReservationState(t)
	journal := fundingJournalPayload(700, 1, 1, "BTC", 300, 20)
	payload := fundingReservationPayload(1, 1, 700, "BTC", 300, 20)
	batch := makeReservationEventBatch(7, wal.CommandPlaceLimit, wal.EventReservationCreated,
		payload, journal, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 2, NewSequence: 3}}, false)
	next := mustApplyForTest(t, state, batch, 7)

	if len(state.Reservations) != 0 || len(state.ReservationEntries) != 0 {
		t.Fatal("ApplyBatch mutated current reservation state")
	}
	reservation, ok := next.Reservations[1]
	if !ok || reservation.AccountID != 1 || reservation.OrderID != 700 || reservation.AssetID != "BTC" ||
		reservation.InitialAmount != 300 || reservation.RemainingAmount != 300 ||
		reservation.ConsumedAmount != 0 || reservation.ReleasedAmount != 0 ||
		reservation.Version != 1 || reservation.Status != wal.ReservationActive {
		t.Fatalf("reservation = %+v", reservation)
	}
	entry, ok := next.ReservationEntries[ReservationEntryKey{ReservationID: 1, EventSequence: 7}]
	if !ok || entry.SourceType != wal.ReservationOrderFunding || entry.SourceID != 700 ||
		entry.SourceOrdinal != 1 || entry.MutationType != MutationCreated ||
		entry.Reason != reservationReasonOrderFunding || entry.Amount != 300 ||
		entry.RemainingBefore != 0 || entry.RemainingAfter != 300 || entry.JournalID != 20 {
		t.Fatalf("entry = %+v", entry)
	}
	sourceKey := ReservationEntrySourceKey{
		ReservationID: 1, SourceType: wal.ReservationOrderFunding, SourceID: 700, SourceOrdinal: 1,
	}
	if next.ReservationEntrySources[sourceKey] != (ReservationEntryKey{ReservationID: 1, EventSequence: 7}) {
		t.Fatalf("entry source index = %+v", next.ReservationEntrySources)
	}
	userKey := BalanceKey{AccountID: 1, AssetID: "BTC"}
	if next.Balances[userKey] != (Balance{Available: 700, Reserved: 300}) {
		t.Fatalf("user balance = %+v", next.Balances[userKey])
	}
	if next.Accounts[1].Sequence != 3 {
		t.Fatalf("user sequence = %d", next.Accounts[1].Sequence)
	}
	journalKey := JournalSourceKey{SourceType: wal.JournalOrderFunding, SourceID: 700, SourceOrdinal: 1}
	if next.JournalSources[journalKey] != 20 {
		t.Fatalf("journal source index = %d", next.JournalSources[journalKey])
	}

	// Independent Reservation Reference: rebuild from entries and compare.
	entries := make([]ReservationEntry, 0)
	for _, e := range next.ReservationEntries {
		if e.ReservationID == 1 {
			entries = append(entries, e)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].EventSequence < entries[j].EventSequence })
	var remaining, consumed, released int64
	for i, e := range entries {
		if i == 0 && e.MutationType != MutationCreated {
			t.Fatal("first entry is not CREATED")
		}
		if e.RemainingBefore != remaining {
			t.Fatalf("entry chain before = %d want %d", e.RemainingBefore, remaining)
		}
		remaining = e.RemainingAfter
		switch e.MutationType {
		case MutationConsumed:
			consumed += e.Amount
		case MutationReleased:
			released += e.Amount
		}
	}
	if remaining != reservation.RemainingAmount || consumed != reservation.ConsumedAmount || released != reservation.ReleasedAmount {
		t.Fatalf("reference mismatch = %d/%d/%d vs %+v", remaining, consumed, released, reservation)
	}

	// Journal-first ordering produces the same result.
	secondJournal := fundingJournalPayload(701, 2, 1, "BTC", 200, 21)
	secondPayload := fundingReservationPayload(2, 1, 701, "BTC", 200, 21)
	secondBatch := makeReservationEventBatch(9, wal.CommandPlaceLimit, wal.EventReservationCreated,
		secondPayload, secondJournal, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 3, NewSequence: 4}}, true)
	next = mustApplyForTest(t, next, secondBatch, 9)
	if next.Balances[userKey] != (Balance{Available: 500, Reserved: 500}) {
		t.Fatalf("user balance after second reservation = %+v", next.Balances[userKey])
	}
	if len(next.Reservations) != 2 || len(next.ReservationEntries) != 2 || len(next.ReservationEntrySources) != 2 {
		t.Fatalf("reservation counts = %d/%d/%d", len(next.Reservations), len(next.ReservationEntries), len(next.ReservationEntrySources))
	}
}

func TestApplyReservationConsumedReleasedAndCancel(t *testing.T) {
	state := fundedReservationState(t)
	userKey := BalanceKey{AccountID: 1, AssetID: "BTC"}

	// Consume 100 against counterparty user 3; same trade source key for later.
	consumeJournal := reservationMutationJournal(0, 1, 1, 3, "BTC", wal.JournalTradeSettlement, 555, 1, 100, 30)
	consumePayload := &wal.ReservationConsumedPayload{
		ReservationID:   1,
		SourceType:      wal.ReservationTradeSettlement,
		SourceID:        555,
		SourceOrdinal:   1,
		Amount:          100,
		RemainingBefore: 300,
		RemainingAfter:  200,
		JournalID:       30,
		Reason:          wal.ReservationReasonTradeSettlement,
	}
	consumeBatch := makeReservationEventBatch(8, wal.CommandPlaceLimit, wal.EventReservationConsumed,
		consumePayload, consumeJournal, []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 3, NewSequence: 4},
			{AccountID: 3, ExpectedSequence: 1, NewSequence: 2},
		}, false)
	state = mustApplyForTest(t, state, consumeBatch, 8)
	if state.Reservations[1].RemainingAmount != 200 || state.Reservations[1].ConsumedAmount != 100 ||
		state.Reservations[1].ReleasedAmount != 0 || state.Reservations[1].Version != 2 ||
		state.Reservations[1].Status != wal.ReservationActive {
		t.Fatalf("consumed reservation = %+v", state.Reservations[1])
	}
	if state.Balances[userKey] != (Balance{Available: 700, Reserved: 200}) {
		t.Fatalf("user balance after consume = %+v", state.Balances[userKey])
	}
	if state.Balances[BalanceKey{AccountID: 3, AssetID: "BTC"}].Available != 100 {
		t.Fatalf("counterparty balance = %+v", state.Balances[BalanceKey{AccountID: 3, AssetID: "BTC"}])
	}

	// Release 50 via trade price improvement.
	releaseTradeJournal := reservationMutationJournal(0, 1, 1, 1, "BTC", wal.JournalTradeSettlement, 556, 1, 50, 31)
	releaseTradePayload := &wal.ReservationReleasedPayload{
		ReservationID:   1,
		SourceType:      wal.ReservationTradeSettlement,
		SourceID:        556,
		SourceOrdinal:   1,
		Amount:          50,
		RemainingBefore: 200,
		RemainingAfter:  150,
		JournalID:       31,
		Reason:          wal.ReservationReasonPriceImprovement,
	}
	releaseTradeBatch := makeReservationEventBatch(10, wal.CommandPlaceLimit, wal.EventReservationReleased,
		releaseTradePayload, releaseTradeJournal, []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 4, NewSequence: 5},
		}, true)
	state = mustApplyForTest(t, state, releaseTradeBatch, 10)
	if state.Reservations[1].RemainingAmount != 150 || state.Reservations[1].ConsumedAmount != 100 ||
		state.Reservations[1].ReleasedAmount != 50 || state.Reservations[1].Version != 3 {
		t.Fatalf("released reservation = %+v", state.Reservations[1])
	}

	// Cancel releases remaining 150.
	cancelJournal := reservationMutationJournal(700, 1, 1, 1, "BTC", wal.JournalOrderCancellation, 700, 1, 150, 32)
	cancelPayload := &wal.ReservationReleasedPayload{
		ReservationID:   1,
		SourceType:      wal.ReservationOrderCancellation,
		SourceID:        700,
		SourceOrdinal:   1,
		Amount:          150,
		RemainingBefore: 150,
		RemainingAfter:  0,
		JournalID:       32,
		Reason:          wal.ReservationReasonOrderCancellation,
	}
	cancelBatch := makeReservationEventBatch(12, wal.CommandCancel, wal.EventReservationReleased,
		cancelPayload, cancelJournal, []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 5, NewSequence: 6},
		}, false)
	state = mustApplyForTest(t, state, cancelBatch, 12)
	final := state.Reservations[1]
	if final.RemainingAmount != 0 || final.ConsumedAmount != 100 || final.ReleasedAmount != 200 ||
		final.Version != 4 || final.Status != wal.ReservationClosed {
		t.Fatalf("closed reservation = %+v", final)
	}
	if state.Balances[userKey] != (Balance{Available: 900, Reserved: 0}) {
		t.Fatalf("final user balance = %+v", state.Balances[userKey])
	}
	if len(state.ReservationEntries) != 4 || len(state.ReservationEntrySources) != 4 {
		t.Fatalf("entry counts = %d/%d", len(state.ReservationEntries), len(state.ReservationEntrySources))
	}

	// Independent reference: reservation entries reconstruct the closed state.
	entries := make([]ReservationEntry, 0)
	for _, e := range state.ReservationEntries {
		if e.ReservationID == 1 {
			entries = append(entries, e)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].EventSequence < entries[j].EventSequence })
	var remaining, consumed, released int64
	var version uint64
	for _, e := range entries {
		remaining = e.RemainingAfter
		version++
		switch e.MutationType {
		case MutationConsumed:
			consumed += e.Amount
		case MutationReleased:
			released += e.Amount
		}
	}
	if remaining != final.RemainingAmount || consumed != final.ConsumedAmount ||
		released != final.ReleasedAmount || version != final.Version {
		t.Fatalf("reference mismatch: %d/%d/%d/%d vs %+v", remaining, consumed, released, version, final)
	}
}

func TestReservationSourceKeysIncludeReservationID(t *testing.T) {
	state := fundedReservationState(t)
	// Fund a second reservation for user 1 (200 available left).
	journal2 := fundingJournalPayload(701, 2, 1, "BTC", 200, 21)
	payload2 := fundingReservationPayload(2, 1, 701, "BTC", 200, 21)
	batch2 := makeReservationEventBatch(8, wal.CommandPlaceLimit, wal.EventReservationCreated,
		payload2, journal2, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 3, NewSequence: 4}}, false)
	state = mustApplyForTest(t, state, batch2, 8)

	consume := func(seq, reservationID uint64, before, after int64, userSeq, counterSeq uint64) {
		t.Helper()
		journal := reservationMutationJournal(0, reservationID, 1, 3, "BTC",
			wal.JournalTradeSettlement, 555, uint32(reservationID), 100, 40+reservationID)
		payload := &wal.ReservationConsumedPayload{
			ReservationID:   reservationID,
			SourceType:      wal.ReservationTradeSettlement,
			SourceID:        555,
			SourceOrdinal:   1,
			Amount:          100,
			RemainingBefore: before,
			RemainingAfter:  after,
			JournalID:       40 + reservationID,
			Reason:          wal.ReservationReasonTradeSettlement,
		}
		batch := makeReservationEventBatch(seq, wal.CommandPlaceLimit, wal.EventReservationConsumed,
			payload, journal, []wal.AccountVersionChange{
				{AccountID: 1, ExpectedSequence: userSeq, NewSequence: userSeq + 1},
				{AccountID: 3, ExpectedSequence: counterSeq, NewSequence: counterSeq + 1},
			}, false)
		state = mustApplyForTest(t, state, batch, seq)
	}
	consume(9, 1, 300, 200, 4, 1)
	consume(10, 2, 200, 100, 5, 2)
	if state.Reservations[1].RemainingAmount != 200 || state.Reservations[2].RemainingAmount != 100 {
		t.Fatalf("reservations = %+v / %+v", state.Reservations[1], state.Reservations[2])
	}
	if len(state.ReservationEntrySources) != 4 {
		t.Fatalf("source entries = %d", len(state.ReservationEntrySources))
	}
}
