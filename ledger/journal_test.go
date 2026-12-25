package ledger

import (
	"reflect"
	"sort"
	"strconv"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func setupCreditState(t *testing.T) *StateStore {
	t.Helper()
	state := NewStateStore()
	state = mustApplyForTest(t, state,
		testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil), 1)
	state = mustApplyForTest(t, state,
		testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated,
			&wal.AccountCreatedPayload{
				AccountID:   2,
				AccountType: wal.AccountSystem,
				Status:      wal.AccountActive,
				CreatedAt:   10,
			}, 2, nil), 2)
	state = mustApplyForTest(t, state,
		testEventBatch(wal.CommandCreateAsset, wal.EventAssetCreated, assetCreatedPayload("BTC"), 3, nil), 3)
	state = mustApplyForTest(t, state,
		testEventBatch(wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, fundsModePreparedPayload(1, 1), 4, nil), 4)
	return state
}

func setupCreditStateWithoutFundsMode(t *testing.T) *StateStore {
	t.Helper()
	state := NewStateStore()
	state = mustApplyForTest(t, state,
		testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil), 1)
	state = mustApplyForTest(t, state,
		testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated,
			&wal.AccountCreatedPayload{
				AccountID:   2,
				AccountType: wal.AccountSystem,
				Status:      wal.AccountActive,
				CreatedAt:   10,
			}, 2, nil), 2)
	state = mustApplyForTest(t, state,
		testEventBatch(wal.CommandCreateAsset, wal.EventAssetCreated, assetCreatedPayload("BTC"), 3, nil), 3)
	return state
}

func newCreditPayload(accountID uint64, assetID string, amount int64, creditID, journalID, sourceID uint64, requestID string) *wal.SimulatedCreditAppliedPayload {
	return &wal.SimulatedCreditAppliedPayload{
		CreditID:      creditID,
		AccountID:     accountID,
		AssetID:       assetID,
		Amount:        amount,
		JournalID:     journalID,
		SourceType:    wal.JournalSimulatedCredit,
		SourceID:      sourceID,
		SourceOrdinal: 1,
		RequestID:     requestID,
	}
}

func newJournalPayload(systemID, userID uint64, assetID string, amount int64, journalID, sourceID uint64) *wal.JournalPostedPayload {
	return &wal.JournalPostedPayload{
		JournalID:     journalID,
		SourceType:    wal.JournalSimulatedCredit,
		SourceID:      sourceID,
		SourceOrdinal: 1,
		AssetID:       assetID,
		ReservationID: 0,
		Postings: []wal.Posting{
			{
				AccountID:         systemID,
				LedgerAccountCode: wal.LedgerExternalClearing,
				AssetID:           assetID,
				Direction:         wal.DirectionDebit,
				Amount:            amount,
			},
			{
				AccountID:         userID,
				LedgerAccountCode: wal.LedgerUserAvailable,
				AssetID:           assetID,
				Direction:         wal.DirectionCredit,
				Amount:            amount,
			},
		},
	}
}

func creditVersionChanges(userID, systemID, userSeq, systemSeq uint64) []wal.AccountVersionChange {
	changes := []wal.AccountVersionChange{
		{AccountID: userID, ExpectedSequence: userSeq, NewSequence: userSeq + 1},
		{AccountID: systemID, ExpectedSequence: systemSeq, NewSequence: systemSeq + 1},
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].AccountID < changes[j].AccountID })
	return changes
}

func makeSimulatedCreditBatch(seq uint64, credit *wal.SimulatedCreditAppliedPayload, journal *wal.JournalPostedPayload,
	changes []wal.AccountVersionChange, journalFirst bool) wal.EventBatch {
	return makeSimulatedCreditBatchAt(seq, seq, seq, credit, journal, changes, journalFirst)
}

func makeSimulatedCreditBatchAt(walSeq, cmdSeq, firstEventSeq uint64, credit *wal.SimulatedCreditAppliedPayload,
	journal *wal.JournalPostedPayload, changes []wal.AccountVersionChange, journalFirst bool) wal.EventBatch {
	if changes == nil {
		changes = []wal.AccountVersionChange{}
	}
	creditEvent := wal.Event{
		Type: wal.EventSimulatedCreditApplied,
		Data: wal.EventEnvelope{
			EventSequence: firstEventSeq,
			EventType:     wal.EventSimulatedCreditApplied,
			Scope:         wal.ScopeGlobal,
			Market:        "",
			Timestamp:     100,
			Payload:       credit,
		},
	}
	journalEvent := wal.Event{
		Type: wal.EventJournalPosted,
		Data: wal.EventEnvelope{
			EventSequence: firstEventSeq + 1,
			EventType:     wal.EventJournalPosted,
			Scope:         wal.ScopeGlobal,
			Market:        "",
			Timestamp:     100,
			Payload:       journal,
		},
	}
	events := []wal.Event{creditEvent, journalEvent}
	if journalFirst {
		journalEvent.Data.EventSequence = firstEventSeq
		creditEvent.Data.EventSequence = firstEventSeq + 1
		events = []wal.Event{journalEvent, creditEvent}
	}
	batch := wal.EventBatch{
		WALSequence:           walSeq,
		CommandSequence:       cmdSeq,
		CommandType:           wal.CommandSimulatedCredit,
		RequestID:             credit.RequestID,
		Events:                events,
		CreatedAt:             100,
		AccountVersionChanges: changes,
	}
	attachCreditIdempotency(&batch)
	return batch
}

func attachCreditIdempotency(batch *wal.EventBatch) {
	key := "key-" + strconv.FormatUint(batch.WALSequence, 10)
	batch.IdempotencyKey = &key
	kind, _ := resultKindForCommand(batch.CommandType)
	result := &wal.IdempotencyResult{
		ClientID:                "client-1",
		Key:                     key,
		Scope:                   batch.CommandType,
		RequestHash:             [32]byte{1},
		ExecutionStatus:         wal.ExecutionSucceeded,
		OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
		WALSequence:             batch.WALSequence,
		CommandSequence:         batch.CommandSequence,
		EventSequenceStart:      batch.Events[0].Data.EventSequence,
		EventSequenceEnd:        batch.Events[len(batch.Events)-1].Data.EventSequence,
		CreatedAt:               batch.CreatedAt,
		RetentionPolicy:         wal.RetentionPolicyPermanent,
		ResultKind:              kind,
	}
	if management, err := expectedManagementResult(*batch); err == nil {
		result.ManagementResult = management
	}
	batch.IdempotencyResult = result
}

func syncCreditBatchResult(batch *wal.EventBatch) {
	if batch == nil || batch.IdempotencyResult == nil || len(batch.Events) == 0 {
		return
	}
	if management, err := expectedManagementResult(*batch); err == nil {
		batch.IdempotencyResult.ManagementResult = management
	}
}

func TestIndependentLedgerReference(t *testing.T) {
	state := setupCreditState(t)
	credit1 := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit-1")
	journal1 := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
	batch1 := makeSimulatedCreditBatch(5, credit1, journal1, creditVersionChanges(1, 2, 1, 1), false)
	state = mustApplyForTest(t, state, batch1, 5)

	credit2 := newCreditPayload(1, "BTC", 250, 2, 2, 2, "req-credit-2")
	journal2 := newJournalPayload(2, 1, "BTC", 250, 2, 2)
	batch2 := makeSimulatedCreditBatchAt(6, 6, 7, credit2, journal2, creditVersionChanges(1, 2, 2, 2), true)
	state = mustApplyForTest(t, state, batch2, 6)

	if len(state.Journals) != 2 || len(state.JournalSources) != 2 || len(state.Credits) != 2 {
		t.Fatalf("ledger counts = %d/%d/%d", len(state.Journals), len(state.JournalSources), len(state.Credits))
	}
	for _, journal := range state.Journals {
		if journal.ReservationID != 0 {
			t.Fatalf("journal reservationId = %d", journal.ReservationID)
		}
	}

	// Independent Ledger Reference: rebuild balances from all journals/postings
	// without using production projection helpers.
	refUser := make(map[BalanceKey]Balance)
	refSystem := make(map[SystemBalanceKey]SystemBalance)
	for _, journal := range state.Journals {
		for _, posting := range journal.Postings {
			switch posting.LedgerAccountCode {
			case wal.LedgerUserAvailable, wal.LedgerUserReserved:
				key := BalanceKey{AccountID: posting.AccountID, AssetID: posting.AssetID}
				balance := refUser[key]
				if posting.Direction == wal.DirectionCredit {
					if posting.LedgerAccountCode == wal.LedgerUserAvailable {
						balance.Available += posting.Amount
					} else {
						balance.Reserved += posting.Amount
					}
				} else {
					if posting.LedgerAccountCode == wal.LedgerUserAvailable {
						balance.Available -= posting.Amount
					} else {
						balance.Reserved -= posting.Amount
					}
				}
				refUser[key] = balance
			case wal.LedgerExchangeCustody, wal.LedgerExternalClearing:
				key := SystemBalanceKey{
					AccountID:         posting.AccountID,
					AssetID:           posting.AssetID,
					LedgerAccountCode: posting.LedgerAccountCode,
				}
				balance := refSystem[key]
				if posting.Direction == wal.DirectionDebit {
					balance.DebitTotal += posting.Amount
				} else {
					balance.CreditTotal += posting.Amount
				}
				refSystem[key] = balance
			}
		}
	}
	if !reflect.DeepEqual(state.Balances, refUser) {
		t.Fatalf("live user balances = %+v, reference = %+v", state.Balances, refUser)
	}
	if !reflect.DeepEqual(state.SystemBalances, refSystem) {
		t.Fatalf("live system balances = %+v, reference = %+v", state.SystemBalances, refSystem)
	}
	userKey := BalanceKey{AccountID: 1, AssetID: "BTC"}
	if state.Balances[userKey] != (Balance{Available: 1250, Reserved: 0}) {
		t.Fatalf("user balance = %+v", state.Balances[userKey])
	}
	systemKey := SystemBalanceKey{AccountID: 2, AssetID: "BTC", LedgerAccountCode: wal.LedgerExternalClearing}
	if state.SystemBalances[systemKey] != (SystemBalance{DebitTotal: 1250, CreditTotal: 0}) {
		t.Fatalf("system balance = %+v", state.SystemBalances[systemKey])
	}
	if state.Accounts[1].Sequence != 3 || state.Accounts[2].Sequence != 3 {
		t.Fatalf("account sequences = %d/%d", state.Accounts[1].Sequence, state.Accounts[2].Sequence)
	}

	clone := state.Clone()
	journal := clone.Journals[1]
	journal.Postings[0].Amount = 1
	clone.Journals[1] = journal
	if state.Journals[1].Postings[0].Amount != 1000 {
		t.Fatal("clone shared journal postings slice with original")
	}
}

func TestJournalFieldsAndTemplateValidation(t *testing.T) {
	accounts := map[uint64]Account{
		1: validTestAccount(1, wal.AccountActive, 1),
		2: {
			AccountID:            2,
			Type:                 wal.AccountSystem,
			Status:               wal.AccountActive,
			Sequence:             1,
			CreatedEventSequence: 1,
		},
	}
	validCredit := Credit{
		CreditID:      1,
		AccountID:     1,
		AssetID:       "BTC",
		Amount:        100,
		JournalID:     10,
		SourceType:    wal.JournalSimulatedCredit,
		SourceID:      5,
		SourceOrdinal: 1,
		RequestID:     "req-1",
		EventSequence: 1,
	}
	validJournal := Journal{
		JournalID:       10,
		SourceType:      wal.JournalSimulatedCredit,
		SourceID:        5,
		SourceOrdinal:   1,
		AssetID:         "BTC",
		ReservationID:   0,
		EventSequence:   2,
		CommandSequence: 2,
		Postings: []Posting{
			{AccountID: 2, LedgerAccountCode: wal.LedgerExternalClearing, AssetID: "BTC", Direction: wal.DirectionDebit, Amount: 100},
			{AccountID: 1, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: "BTC", Direction: wal.DirectionCredit, Amount: 100},
		},
	}
	if err := validateSimulatedCreditJournal(validJournal, validCredit, accounts); err != nil {
		t.Fatalf("valid template: %v", err)
	}

	badFields := []struct {
		name   string
		mutate func(*Journal)
	}{
		{"zero_journal_id", func(j *Journal) { j.JournalID = 0 }},
		{"wrong_source", func(j *Journal) { j.SourceType = wal.JournalOrderFunding }},
		{"zero_source_id", func(j *Journal) { j.SourceID = 0 }},
		{"wrong_source_ordinal", func(j *Journal) { j.SourceOrdinal = 2 }},
		{"bad_asset", func(j *Journal) { j.AssetID = "btc" }},
		{"reservation_nonzero", func(j *Journal) { j.ReservationID = 1 }},
		{"zero_event_sequence", func(j *Journal) { j.EventSequence = 0 }},
		{"zero_command_sequence", func(j *Journal) { j.CommandSequence = 0 }},
		{"empty_postings", func(j *Journal) { j.Postings = nil }},
		{"cross_asset", func(j *Journal) { j.Postings[1].AssetID = "ETH" }},
		{"zero_amount", func(j *Journal) { j.Postings[0].Amount = 0; j.Postings[1].Amount = 0 }},
		{"unbalanced", func(j *Journal) { j.Postings[1].Amount = 99 }},
		{"fee_revenue", func(j *Journal) { j.Postings[0].LedgerAccountCode = wal.LedgerFeeRevenue }},
	}
	for _, tc := range badFields {
		t.Run("field_"+tc.name, func(t *testing.T) {
			journal := validJournal
			journal.Postings = append([]Posting(nil), validJournal.Postings...)
			tc.mutate(&journal)
			if err := validateJournalFields(journal); err == nil {
				t.Fatal("expected journal validation error")
			}
		})
	}

	badTemplates := []struct {
		name   string
		mutate func(*Journal, *Credit)
	}{
		{"journal_id_mismatch", func(j *Journal, c *Credit) { j.JournalID = 11 }},
		{"source_id_mismatch", func(j *Journal, c *Credit) { j.SourceID = 6 }},
		{"asset_mismatch", func(j *Journal, c *Credit) { c.AssetID = "ETH" }},
		{"credit_account_mismatch", func(j *Journal, c *Credit) { c.AccountID = 3 }},
		{"posting_count", func(j *Journal, c *Credit) { j.Postings = j.Postings[:1] }},
		{"wrong_debit_code", func(j *Journal, c *Credit) { j.Postings[0].LedgerAccountCode = wal.LedgerExchangeCustody }},
		{"wrong_credit_code", func(j *Journal, c *Credit) { j.Postings[1].LedgerAccountCode = wal.LedgerUserReserved }},
		{"wrong_amount", func(j *Journal, c *Credit) { j.Postings[1].Amount = 99 }},
		{"duplicate_direction", func(j *Journal, c *Credit) {
			j.Postings[1] = j.Postings[0]
		}},
	}
	for _, tc := range badTemplates {
		t.Run("template_"+tc.name, func(t *testing.T) {
			journal := validJournal
			journal.Postings = append([]Posting(nil), validJournal.Postings...)
			credit := validCredit
			tc.mutate(&journal, &credit)
			if err := validateSimulatedCreditJournal(journal, credit, accounts); err == nil {
				t.Fatal("expected template validation error")
			}
		})
	}
}
