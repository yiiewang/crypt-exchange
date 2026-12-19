package ledger

import (
	"errors"
	"math"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func testEventBatch(command wal.CommandType, eventType wal.EventType, payload wal.EventPayload, seq uint64, changes []wal.AccountVersionChange) wal.EventBatch {
	if changes == nil {
		changes = []wal.AccountVersionChange{}
	}
	return wal.EventBatch{
		WALSequence:     seq,
		CommandSequence: seq,
		CommandType:     command,
		RequestID:       "req-1",
		Events: []wal.Event{
			{
				Type: eventType,
				Data: wal.EventEnvelope{
					EventSequence: seq,
					EventType:     eventType,
					Scope:         wal.ScopeGlobal,
					Market:        "",
					Timestamp:     100,
					Payload:       payload,
				},
			},
		},
		CreatedAt:             100,
		IdempotencyResult:     &wal.IdempotencyResult{EventSequenceStart: seq, EventSequenceEnd: seq},
		AccountVersionChanges: changes,
	}
}

func accountCreatedPayload(id uint64) *wal.AccountCreatedPayload {
	return &wal.AccountCreatedPayload{
		AccountID:   id,
		AccountType: wal.AccountUser,
		Status:      wal.AccountActive,
		CreatedAt:   10,
	}
}

func assetCreatedPayload(id string) *wal.AssetCreatedPayload {
	return &wal.AssetCreatedPayload{
		AssetID:   id,
		Scale:     8,
		Status:    wal.AssetActive,
		CreatedAt: 10,
	}
}

func fundsModePreparedPayload(version uint64, hash byte) *wal.FundsModePreparedPayload {
	return &wal.FundsModePreparedPayload{
		ControlVersion: version,
		ExpectedPreviousFlags: wal.Flags{
			FundsModeEnabled:    false,
			FundsTradingEnabled: false,
		},
		NewFlags: wal.Flags{
			FundsModeEnabled:    true,
			FundsTradingEnabled: false,
		},
		ConfigHash: [32]byte{hash},
		Reason:     "prepare",
		Actor:      wal.ActorSystem,
	}
}

func fundsTradingActivatedPayload(version uint64, hash byte) *wal.FundsTradingActivatedPayload {
	return &wal.FundsTradingActivatedPayload{
		ControlVersion: version,
		ExpectedPreviousFlags: wal.Flags{
			FundsModeEnabled:    true,
			FundsTradingEnabled: false,
		},
		NewFlags: wal.Flags{
			FundsModeEnabled:    true,
			FundsTradingEnabled: true,
		},
		ConfigHash: [32]byte{hash},
		Reason:     "activate",
		Actor:      wal.ActorSystem,
	}
}

func cloneTestBatch(batch wal.EventBatch) wal.EventBatch {
	out := batch
	out.Events = append([]wal.Event(nil), batch.Events...)
	if batch.IdempotencyResult != nil {
		result := *batch.IdempotencyResult
		out.IdempotencyResult = &result
	}
	if batch.AccountVersionChanges != nil {
		out.AccountVersionChanges = append([]wal.AccountVersionChange{}, batch.AccountVersionChanges...)
	}
	return out
}

func mustApplyForTest(t *testing.T, state *StateStore, batch wal.EventBatch, expected uint64) *StateStore {
	t.Helper()
	next, err := ApplyBatch(state, batch, expected)
	if err != nil {
		t.Fatalf("ApplyBatch: %v", err)
	}
	return next
}

func TestApplyBatchAccountCreated(t *testing.T) {
	state := NewStateStore()
	batch := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil)
	next := mustApplyForTest(t, state, batch, 1)
	account, ok := next.Accounts[1]
	if !ok {
		t.Fatal("account not created")
	}
	if account.AccountID != 1 || account.Type != wal.AccountUser || account.Status != wal.AccountActive ||
		account.Sequence != 1 || account.CreatedEventSequence != 1 {
		t.Fatalf("account = %+v", account)
	}
	if len(state.Accounts) != 0 {
		t.Fatal("ApplyBatch mutated current accounts")
	}
	if len(next.Balances) != 0 {
		t.Fatal("3.2 must not create balance entries")
	}
	if _, err := ApplyBatch(next, batch, 1); !errors.Is(err, ErrAccountExists) {
		t.Fatalf("duplicate account error = %v, want %v", err, ErrAccountExists)
	}
	badPayload := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, &wal.OrderAcceptedPayload{}, 1, nil)
	if _, err := ApplyBatch(NewStateStore(), badPayload, 1); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("payload mismatch error = %v, want %v", err, ErrInvalidBatch)
	}
}

func TestApplyBatchAccountStatusChanged(t *testing.T) {
	created := mustApplyForTest(t, NewStateStore(),
		testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil), 1)
	change := testEventBatch(wal.CommandChangeAccountStatus, wal.EventAccountStatusChanged,
		&wal.AccountStatusChangedPayload{
			AccountID:      1,
			ExpectedStatus: wal.AccountActive,
			NewStatus:      wal.AccountFrozen,
			Reason:         "freeze",
			Actor:          wal.ActorSystem,
		}, 2, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}})
	changed := mustApplyForTest(t, created, change, 2)
	if changed.Accounts[1].Status != wal.AccountFrozen || changed.Accounts[1].Sequence != 2 {
		t.Fatalf("changed account = %+v", changed.Accounts[1])
	}
	if created.Accounts[1].Status != wal.AccountActive || created.Accounts[1].Sequence != 1 {
		t.Fatal("ApplyBatch mutated current on success")
	}
	if len(changed.Balances) != 0 {
		t.Fatal("3.2 must not create balance entries")
	}

	basePayload := wal.AccountStatusChangedPayload{
		AccountID:      1,
		ExpectedStatus: wal.AccountActive,
		NewStatus:      wal.AccountFrozen,
		Reason:         "freeze",
		Actor:          wal.ActorSystem,
	}
	badCases := []struct {
		name    string
		mutate  func(*wal.AccountStatusChangedPayload)
		changes []wal.AccountVersionChange
		want    error
	}{
		{"missing_change", func(p *wal.AccountStatusChangedPayload) {}, []wal.AccountVersionChange{}, ErrAccountVersionMismatch},
		{"extra_change", func(p *wal.AccountStatusChangedPayload) {}, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}, {AccountID: 2, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
		{"wrong_expected_sequence", func(p *wal.AccountStatusChangedPayload) {}, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 2, NewSequence: 3}}, ErrAccountVersionMismatch},
		{"wrong_new_sequence", func(p *wal.AccountStatusChangedPayload) {}, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 3}}, ErrAccountVersionMismatch},
		{"expected_status_mismatch", func(p *wal.AccountStatusChangedPayload) { p.ExpectedStatus = wal.AccountFrozen }, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}}, ErrInvalidTransition},
		{"same_status", func(p *wal.AccountStatusChangedPayload) { p.NewStatus = wal.AccountActive }, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}}, ErrInvalidTransition},
		{"empty_reason", func(p *wal.AccountStatusChangedPayload) { p.Reason = "" }, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}}, ErrInvalidBatch},
		{"invalid_actor", func(p *wal.AccountStatusChangedPayload) { p.Actor = "OTHER" }, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}}, ErrInvalidBatch},
		{"missing_account", func(p *wal.AccountStatusChangedPayload) { p.AccountID = 99 }, []wal.AccountVersionChange{{AccountID: 99, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountNotFound},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			payload := basePayload
			tc.mutate(&payload)
			batch := testEventBatch(wal.CommandChangeAccountStatus, wal.EventAccountStatusChanged, &payload, 2, tc.changes)
			if _, err := ApplyBatch(created, batch, 2); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
	if created.Accounts[1].Status != wal.AccountActive || created.Accounts[1].Sequence != 1 {
		t.Fatal("failed ApplyBatch mutated current")
	}
}

func TestApplyBatchAssetLifecycle(t *testing.T) {
	state := NewStateStore()
	created := mustApplyForTest(t, state,
		testEventBatch(wal.CommandCreateAsset, wal.EventAssetCreated, assetCreatedPayload("BTC"), 1, nil), 1)
	asset := created.Assets["BTC"]
	if asset.AssetID != "BTC" || asset.Scale != 8 || asset.Status != wal.AssetActive || asset.CreatedEventSequence != 1 {
		t.Fatalf("asset = %+v", asset)
	}
	if len(state.Assets) != 0 {
		t.Fatal("ApplyBatch mutated current assets")
	}

	badCreateCases := []struct {
		name    string
		payload *wal.AssetCreatedPayload
		want    error
	}{
		{"duplicate", assetCreatedPayload("BTC"), ErrAssetExists},
		{"lowercase_asset_id", assetCreatedPayload("btc"), ErrInvalidBatch},
		{"empty_asset_id", assetCreatedPayload(""), ErrInvalidBatch},
		{"scale_too_large", func() *wal.AssetCreatedPayload { p := assetCreatedPayload("ETH"); p.Scale = 19; return p }(), ErrInvalidBatch},
		{"status_not_active", func() *wal.AssetCreatedPayload {
			p := assetCreatedPayload("ETH")
			p.Status = wal.AssetDisabled
			return p
		}(), ErrInvalidBatch},
		{"negative_created_at", func() *wal.AssetCreatedPayload { p := assetCreatedPayload("ETH"); p.CreatedAt = -1; return p }(), ErrInvalidBatch},
	}
	for _, tc := range badCreateCases {
		t.Run("create_"+tc.name, func(t *testing.T) {
			base := created
			if tc.name == "duplicate" {
				base = created
			} else {
				base = NewStateStore()
			}
			batch := testEventBatch(wal.CommandCreateAsset, wal.EventAssetCreated, tc.payload, 1, nil)
			if _, err := ApplyBatch(base, batch, 1); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}

	change := testEventBatch(wal.CommandChangeAssetStatus, wal.EventAssetStatusChanged,
		&wal.AssetStatusChangedPayload{
			AssetID:        "BTC",
			ExpectedStatus: wal.AssetActive,
			NewStatus:      wal.AssetDisabled,
			Reason:         "disable",
		}, 2, nil)
	changed := mustApplyForTest(t, created, change, 2)
	if changed.Assets["BTC"].Status != wal.AssetDisabled || changed.Assets["BTC"].Scale != 8 {
		t.Fatalf("changed asset = %+v", changed.Assets["BTC"])
	}
	if created.Assets["BTC"].Status != wal.AssetActive {
		t.Fatal("ApplyBatch mutated current on asset status change")
	}

	badChangeCases := []struct {
		name    string
		payload wal.AssetStatusChangedPayload
		changes []wal.AccountVersionChange
		want    error
	}{
		{"expected_status_mismatch", wal.AssetStatusChangedPayload{AssetID: "BTC", ExpectedStatus: wal.AssetDisabled, NewStatus: wal.AssetActive, Reason: "enable"}, nil, ErrInvalidTransition},
		{"same_status", wal.AssetStatusChangedPayload{AssetID: "BTC", ExpectedStatus: wal.AssetActive, NewStatus: wal.AssetActive, Reason: "noop"}, nil, ErrInvalidTransition},
		{"missing_asset", wal.AssetStatusChangedPayload{AssetID: "ETH", ExpectedStatus: wal.AssetActive, NewStatus: wal.AssetDisabled, Reason: "disable"}, nil, ErrAssetNotFound},
		{"empty_reason", wal.AssetStatusChangedPayload{AssetID: "BTC", ExpectedStatus: wal.AssetActive, NewStatus: wal.AssetDisabled, Reason: ""}, nil, ErrInvalidBatch},
		{"nonempty_changes", wal.AssetStatusChangedPayload{AssetID: "BTC", ExpectedStatus: wal.AssetActive, NewStatus: wal.AssetDisabled, Reason: "disable"}, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
	}
	for _, tc := range badChangeCases {
		t.Run("change_"+tc.name, func(t *testing.T) {
			payload := tc.payload
			batch := testEventBatch(wal.CommandChangeAssetStatus, wal.EventAssetStatusChanged, &payload, 2, tc.changes)
			if _, err := ApplyBatch(created, batch, 2); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestApplyBatchSystemControl(t *testing.T) {
	state := NewStateStore()
	prepared := mustApplyForTest(t, state,
		testEventBatch(wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, fundsModePreparedPayload(1, 10), 1, nil), 1)
	if prepared.Control.ControlVersion != 1 ||
		prepared.Control.FundsModeEnabled != true ||
		prepared.Control.FundsTradingEnabled != false ||
		prepared.Control.ConfigHash != [32]byte{10} {
		t.Fatalf("prepared control = %+v", prepared.Control)
	}
	activated := mustApplyForTest(t, prepared,
		testEventBatch(wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, fundsTradingActivatedPayload(2, 20), 2, nil), 2)
	if activated.Control.ControlVersion != 2 ||
		activated.Control.FundsModeEnabled != true ||
		activated.Control.FundsTradingEnabled != true ||
		activated.Control.ConfigHash != [32]byte{20} {
		t.Fatalf("activated control = %+v", activated.Control)
	}
	if state.Control != (SystemControl{}) {
		t.Fatal("ApplyBatch mutated initial control")
	}

	badCases := []struct {
		name    string
		base    *StateStore
		command wal.CommandType
		event   wal.EventType
		payload wal.EventPayload
		seq     uint64
		want    error
	}{
		{"activate_first", NewStateStore(), wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, fundsTradingActivatedPayload(1, 2), 1, ErrInvalidTransition},
		{"prepare_with_wrong_version", NewStateStore(), wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, fundsModePreparedPayload(2, 10), 1, ErrInvalidTransition},
		{"prepare_twice", prepared, wal.CommandPrepareFundsMode, wal.EventFundsModePrepared, fundsModePreparedPayload(2, 10), 2, ErrInvalidTransition},
		{"activate_twice", activated, wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, fundsTradingActivatedPayload(3, 30), 3, ErrInvalidTransition},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			batch := testEventBatch(tc.command, tc.event, tc.payload, tc.seq, nil)
			if _, err := ApplyBatch(tc.base, batch, tc.seq); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestApplyBatchValidationErrors(t *testing.T) {
	state := NewStateStore()
	valid := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil)

	if _, err := ApplyBatch(nil, valid, 1); !errors.Is(err, ErrNilState) {
		t.Fatalf("nil state error = %v", err)
	}
	if _, err := ApplyBatch(state, valid, 0); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("zero expected error = %v", err)
	}
	if _, err := ApplyBatch(state, valid, 2); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("expected mismatch error = %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*wal.EventBatch)
		want   error
	}{
		{"nil_changes", func(b *wal.EventBatch) { b.AccountVersionChanges = nil }, ErrInvalidBatch},
		{"zero_events", func(b *wal.EventBatch) { b.Events = nil }, ErrInvalidBatch},
		{"two_events", func(b *wal.EventBatch) { b.Events = append(b.Events, b.Events[0]) }, ErrInvalidBatch},
		{"nil_idempotency", func(b *wal.EventBatch) { b.IdempotencyResult = nil }, ErrInvalidBatch},
		{"event_type_mismatch", func(b *wal.EventBatch) { b.Events[0].Type = wal.EventAssetCreated }, ErrInvalidBatch},
		{"envelope_type_mismatch", func(b *wal.EventBatch) { b.Events[0].Data.EventType = wal.EventAssetCreated }, ErrInvalidBatch},
		{"zero_event_sequence", func(b *wal.EventBatch) {
			b.Events[0].Data.EventSequence = 0
			b.IdempotencyResult.EventSequenceStart = 0
			b.IdempotencyResult.EventSequenceEnd = 0
		}, ErrInvalidBatch},
		{"idempotency_range_mismatch", func(b *wal.EventBatch) { b.IdempotencyResult.EventSequenceEnd = 2 }, ErrInvalidBatch},
		{"scope_market", func(b *wal.EventBatch) { b.Events[0].Data.Scope = wal.ScopeMarket }, ErrInvalidBatch},
		{"market_nonempty", func(b *wal.EventBatch) { b.Events[0].Data.Market = "ETH" }, ErrInvalidBatch},
		{"unsupported_command", func(b *wal.EventBatch) { b.CommandType = wal.CommandType("UNKNOWN") }, ErrUnsupportedCommand},
		{"command_event_mismatch", func(b *wal.EventBatch) {
			b.CommandType = wal.CommandCreateAsset
		}, ErrInvalidBatch},
		{"nil_payload", func(b *wal.EventBatch) { b.Events[0].Data.Payload = nil }, ErrInvalidBatch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			batch := cloneTestBatch(valid)
			tc.mutate(&batch)
			if _, err := ApplyBatch(state, batch, 1); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
	if len(state.Accounts) != 0 || len(state.Balances) != 0 {
		t.Fatal("failed ApplyBatch mutated state")
	}

	event := wal.Event{
		Type: wal.EventJournalPosted,
		Data: wal.EventEnvelope{
			EventSequence: 1,
			EventType:     wal.EventJournalPosted,
			Scope:         wal.ScopeGlobal,
			Payload:       &wal.JournalPostedPayload{},
		},
	}
	if _, err := applyManagementEvent(NewStateStore(), event); !errors.Is(err, ErrUnsupportedEvent) {
		t.Fatalf("unsupported event error = %v, want %v", err, ErrUnsupportedEvent)
	}
}

func findBatchEvent(batch *wal.EventBatch, eventType wal.EventType) *wal.Event {
	for i := range batch.Events {
		if batch.Events[i].Type == eventType {
			return &batch.Events[i]
		}
	}
	return nil
}

func TestApplyBatchSimulatedCredit(t *testing.T) {
	state := setupCreditState(t)
	credit := newCreditPayload(1, "BTC", 1000, 1, 10, 1, "req-credit")
	journal := newJournalPayload(2, 1, "BTC", 1000, 10, 1)
	batch := makeSimulatedCreditBatch(5, credit, journal, creditVersionChanges(1, 2, 1, 1), false)
	next := mustApplyForTest(t, state, batch, 5)

	if len(state.Credits) != 0 || len(state.Journals) != 0 || len(state.Balances) != 0 || len(state.SystemBalances) != 0 {
		t.Fatal("ApplyBatch mutated current ledger state")
	}
	if len(next.Credits) != 1 || len(next.Journals) != 1 || len(next.JournalSources) != 1 {
		t.Fatalf("ledger counts = %d/%d/%d", len(next.Credits), len(next.Journals), len(next.JournalSources))
	}
	storedCredit, ok := next.Credits[1]
	if !ok || storedCredit.AccountID != 1 || storedCredit.AssetID != "BTC" || storedCredit.Amount != 1000 ||
		storedCredit.JournalID != 10 || storedCredit.SourceID != 1 || storedCredit.RequestID != "req-credit" {
		t.Fatalf("stored credit = %+v", storedCredit)
	}
	storedJournal, ok := next.Journals[10]
	if !ok || storedJournal.ReservationID != 0 || storedJournal.SourceType != wal.JournalSimulatedCredit ||
		len(storedJournal.Postings) != 2 {
		t.Fatalf("stored journal = %+v", storedJournal)
	}
	sourceKey := JournalSourceKey{SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1}
	if next.JournalSources[sourceKey] != 10 {
		t.Fatalf("journal source = %d", next.JournalSources[sourceKey])
	}
	userKey := BalanceKey{AccountID: 1, AssetID: "BTC"}
	if next.Balances[userKey] != (Balance{Available: 1000, Reserved: 0}) {
		t.Fatalf("user balance = %+v", next.Balances[userKey])
	}
	systemKey := SystemBalanceKey{AccountID: 2, AssetID: "BTC", LedgerAccountCode: wal.LedgerExternalClearing}
	if next.SystemBalances[systemKey] != (SystemBalance{DebitTotal: 1000, CreditTotal: 0}) {
		t.Fatalf("system balance = %+v", next.SystemBalances[systemKey])
	}
	if next.Accounts[1].Sequence != 2 || next.Accounts[2].Sequence != 2 {
		t.Fatalf("account sequences = %d/%d", next.Accounts[1].Sequence, next.Accounts[2].Sequence)
	}
}

func TestApplyBatchSimulatedCreditRejectsInvalid(t *testing.T) {
	cases := []struct {
		name    string
		noFunds bool
		want    error
		mutate  func(*testing.T, *StateStore, *wal.EventBatch, *wal.SimulatedCreditAppliedPayload, *wal.JournalPostedPayload)
	}{
		{"funds_mode_disabled", true, ErrFundsModeDisabled, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
		}},
		{"request_id_mismatch", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.RequestID = "other"
		}},
		{"empty_request_id", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			c.RequestID = ""
			b.RequestID = ""
		}},
		{"missing_credit_event", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.Events = b.Events[1:]
		}},
		{"missing_journal_event", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.Events = b.Events[:1]
		}},
		{"wrong_event_type", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			event := findBatchEvent(b, wal.EventSimulatedCreditApplied)
			event.Type = wal.EventAssetCreated
			event.Data.EventType = wal.EventAssetCreated
			event.Data.Payload = assetCreatedPayload("BTC")
		}},
		{"wrong_credit_payload_type", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			findBatchEvent(b, wal.EventSimulatedCreditApplied).Data.Payload = &wal.AssetCreatedPayload{}
		}},
		{"event_sequence_gap", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.Events[1].Data.EventSequence = 7
			b.IdempotencyResult.EventSequenceEnd = 7
		}},
		{"idempotency_range_mismatch", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.IdempotencyResult.EventSequenceEnd = 7
		}},
		{"credit_scope_market", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			findBatchEvent(b, wal.EventSimulatedCreditApplied).Data.Scope = wal.ScopeMarket
		}},
		{"journal_market_nonempty", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			findBatchEvent(b, wal.EventJournalPosted).Data.Market = "BTCUSDT"
		}},
		{"credit_id_zero", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			c.CreditID = 0
		}},
		{"credit_source_ordinal", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			c.SourceOrdinal = 2
		}},
		{"credit_amount_zero", false, ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			c.Amount = 0
		}},
		{"credit_account_missing", false, ErrAccountNotFound, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			c.AccountID = 99
		}},
		{"credit_account_system", false, ErrInvalidTransition, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			c.AccountID = 2
		}},
		{"credit_asset_missing", false, ErrAssetNotFound, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			c.AssetID = "ETH"
		}},
		{"user_account_frozen", false, ErrInvalidTransition, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			account := s.Accounts[1]
			account.Status = wal.AccountFrozen
			s.Accounts[1] = account
		}},
		{"system_account_frozen", false, ErrInvalidTransition, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			account := s.Accounts[2]
			account.Status = wal.AccountFrozen
			s.Accounts[2] = account
		}},
		{"asset_disabled", false, ErrInvalidTransition, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			asset := s.Assets["BTC"]
			asset.Status = wal.AssetDisabled
			s.Assets["BTC"] = asset
		}},
		{"journal_id_mismatch", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.JournalID = 11
		}},
		{"journal_source_id_mismatch", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.SourceID = 2
		}},
		{"journal_source_type", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.SourceType = wal.JournalTradeSettlement
		}},
		{"journal_source_ordinal", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.SourceOrdinal = 2
		}},
		{"journal_reservation_nonzero", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.ReservationID = 1
		}},
		{"journal_amount_mismatch", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.Postings[1].Amount = 999
		}},
		{"journal_wrong_debit_account_type", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.Postings[0].AccountID = 1
		}},
		{"journal_fee_revenue", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.Postings[0].LedgerAccountCode = wal.LedgerFeeRevenue
		}},
		{"journal_direction_swap", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.Postings[0].Direction = wal.DirectionCredit
			j.Postings[1].Direction = wal.DirectionDebit
		}},
		{"journal_only_one_posting", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.Postings = j.Postings[:1]
		}},
		{"journal_extra_posting", false, ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			j.Postings = append(j.Postings, wal.Posting{
				AccountID:         2,
				LedgerAccountCode: wal.LedgerExternalClearing,
				AssetID:           "BTC",
				Direction:         wal.DirectionCredit,
				Amount:            1,
			})
		}},
		{"missing_account_changes", false, ErrAccountVersionMismatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.AccountVersionChanges = []wal.AccountVersionChange{}
		}},
		{"extra_account_change", false, ErrAccountVersionMismatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.AccountVersionChanges = append(b.AccountVersionChanges, wal.AccountVersionChange{AccountID: 3, ExpectedSequence: 1, NewSequence: 2})
		}},
		{"unsorted_account_changes", false, ErrAccountVersionMismatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.AccountVersionChanges[0], b.AccountVersionChanges[1] = b.AccountVersionChanges[1], b.AccountVersionChanges[0]
		}},
		{"wrong_account_sequence", false, ErrAccountVersionMismatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.SimulatedCreditAppliedPayload, j *wal.JournalPostedPayload) {
			b.AccountVersionChanges[0].NewSequence = 3
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := setupCreditState(t)
			if tc.noFunds {
				state = setupCreditStateWithoutFundsMode(t)
			}
			credit := newCreditPayload(1, "BTC", 1000, 1, 10, 1, "req-credit")
			journal := newJournalPayload(2, 1, "BTC", 1000, 10, 1)
			changes := creditVersionChanges(1, 2, 1, 1)
			batch := makeSimulatedCreditBatch(5, credit, journal, changes, false)
			tc.mutate(t, state, &batch, credit, journal)
			if _, err := ApplyBatch(state, batch, 5); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if len(state.Credits) != 0 || len(state.Journals) != 0 || len(state.Balances) != 0 || len(state.SystemBalances) != 0 {
				t.Fatal("failed ApplyBatch mutated current state")
			}
			if state.Accounts[1].Sequence != 1 || state.Accounts[2].Sequence != 1 {
				t.Fatal("failed ApplyBatch mutated current account sequences")
			}
		})
	}
}

func TestApplyBatchSimulatedCreditRejectsDuplicates(t *testing.T) {
	base := setupCreditState(t)
	firstCredit := newCreditPayload(1, "BTC", 1000, 1, 10, 1, "req-credit-1")
	firstJournal := newJournalPayload(2, 1, "BTC", 1000, 10, 1)
	firstBatch := makeSimulatedCreditBatch(5, firstCredit, firstJournal, creditVersionChanges(1, 2, 1, 1), false)
	applied := mustApplyForTest(t, base, firstBatch, 5)

	cases := []struct {
		name      string
		creditID  uint64
		journalID uint64
		sourceID  uint64
		want      error
	}{
		{"duplicate_credit_id", 1, 11, 2, ErrDuplicateCredit},
		{"duplicate_journal_id", 2, 10, 2, ErrDuplicateJournal},
		{"duplicate_source", 2, 11, 1, ErrDuplicateSource},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			credit := newCreditPayload(1, "BTC", 500, tc.creditID, tc.journalID, tc.sourceID, "req-credit-2")
			journal := newJournalPayload(2, 1, "BTC", 500, tc.journalID, tc.sourceID)
			batch := makeSimulatedCreditBatch(6, credit, journal, creditVersionChanges(1, 2, 2, 2), false)
			if _, err := ApplyBatch(applied, batch, 6); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestApplyReservationCreatedRejectsInvalid(t *testing.T) {
	cases := []struct {
		name   string
		want   error
		mutate func(*testing.T, *StateStore, *wal.EventBatch, *wal.ReservationCreatedPayload, *wal.JournalPostedPayload)
	}{
		{"account_frozen", ErrInvalidTransition, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			a := s.Accounts[1]
			a.Status = wal.AccountFrozen
			s.Accounts[1] = a
		}},
		{"asset_disabled", ErrInvalidTransition, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			a := s.Assets["BTC"]
			a.Status = wal.AssetDisabled
			s.Assets["BTC"] = a
		}},
		{"account_missing", ErrAccountNotFound, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			c.AccountID = 99
		}},
		{"account_system", ErrInvalidTransition, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			c.AccountID = 2
		}},
		{"asset_missing", ErrAssetNotFound, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			c.AssetID = "ETH"
		}},
		{"remaining_mismatch", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			c.RemainingAmount = 299
		}},
		{"version_not_one", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			c.Version = 2
		}},
		{"status_closed", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			c.Status = wal.ReservationClosed
		}},
		{"funding_journal_id_mismatch", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			c.FundingJournalID = 21
		}},
		{"journal_source_type", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			j.SourceType = wal.JournalOrderCancellation
		}},
		{"journal_source_id", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			j.SourceID = 701
		}},
		{"journal_ordinal", ErrInvalidJournal, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			j.SourceOrdinal = 2
		}},
		{"journal_reservation_mismatch", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			j.ReservationID = 2
		}},
		{"posting_amount", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			j.Postings[0].Amount = 250
			j.Postings[1].Amount = 250
		}},
		{"posting_direction_swap", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			j.Postings[0].Direction = wal.DirectionCredit
			j.Postings[1].Direction = wal.DirectionDebit
		}},
		{"posting_account", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			j.Postings[0].AccountID = 3
			j.Postings[1].AccountID = 3
		}},
		{"command_cancel", ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			b.CommandType = wal.CommandCancel
		}},
		{"scope_market_required", ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			findBatchEvent(b, wal.EventReservationCreated).Data.Scope = wal.ScopeGlobal
		}},
		{"market_mismatch", ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			findBatchEvent(b, wal.EventJournalPosted).Data.Market = "ETHUSDT"
		}},
		{"changes_missing", ErrAccountVersionMismatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			b.AccountVersionChanges = []wal.AccountVersionChange{}
		}},
		{"changes_wrong_sequence", ErrAccountVersionMismatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			b.AccountVersionChanges[0].NewSequence = 4
		}},
		{"event_sequence_gap", ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationCreatedPayload, j *wal.JournalPostedPayload) {
			b.Events[1].Data.EventSequence = 9
			b.IdempotencyResult.EventSequenceEnd = 9
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := setupReservationState(t)
			payload := fundingReservationPayload(1, 1, 700, "BTC", 300, 20)
			journal := fundingJournalPayload(700, 1, 1, "BTC", 300, 20)
			batch := makeReservationEventBatch(7, wal.CommandPlaceLimit, wal.EventReservationCreated,
				payload, journal, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 2, NewSequence: 3}}, false)
			tc.mutate(t, state, &batch, payload, journal)
			if _, err := ApplyBatch(state, batch, 7); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if len(state.Reservations) != 0 || len(state.ReservationEntries) != 0 || state.Balances[BalanceKey{AccountID: 1, AssetID: "BTC"}].Available != 1000 {
				t.Fatal("failed ApplyBatch mutated current state")
			}
		})
	}
}

func TestApplyReservationCreatedRejectsDuplicates(t *testing.T) {
	base := setupReservationState(t)
	payload := fundingReservationPayload(1, 1, 700, "BTC", 300, 20)
	journal := fundingJournalPayload(700, 1, 1, "BTC", 300, 20)
	batch := makeReservationEventBatch(7, wal.CommandPlaceLimit, wal.EventReservationCreated,
		payload, journal, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 2, NewSequence: 3}}, false)
	applied := mustApplyForTest(t, base, batch, 7)

	cases := []struct {
		name      string
		resID     uint64
		orderID   uint64
		journalID uint64
		want      error
	}{
		{"duplicate_reservation", 1, 701, 21, ErrInvalidReservation},
		{"duplicate_journal", 2, 701, 20, ErrDuplicateJournal},
		{"duplicate_source", 2, 700, 21, ErrDuplicateSource},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := fundingReservationPayload(tc.resID, 1, tc.orderID, "BTC", 100, tc.journalID)
			j := fundingJournalPayload(tc.orderID, tc.resID, 1, "BTC", 100, tc.journalID)
			b := makeReservationEventBatch(8, wal.CommandPlaceLimit, wal.EventReservationCreated,
				p, j, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 3, NewSequence: 4}}, false)
			if _, err := ApplyBatch(applied, b, 8); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestApplyReservationMutationRejectsInvalid(t *testing.T) {
	cases := []struct {
		name   string
		want   error
		mutate func(*testing.T, *StateStore, *wal.EventBatch, *wal.ReservationConsumedPayload, *wal.JournalPostedPayload)
	}{
		{"reservation_missing", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			c.ReservationID = 99
			j.ReservationID = 99
		}},
		{"before_mismatch", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			c.RemainingBefore = 299
		}},
		{"after_mismatch", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			c.RemainingAfter = 201
		}},
		{"amount_exceeds", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			c.Amount = 301
			c.RemainingAfter = 0
		}},
		{"consumed_source_type", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			c.SourceType = wal.ReservationOrderCancellation
			c.Reason = wal.ReservationReasonOrderCancellation
		}},
		{"consumed_reason", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			c.Reason = wal.ReservationReasonPriceImprovement
		}},
		{"journal_source_id", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			j.SourceID = 556
		}},
		{"journal_reservation", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			j.ReservationID = 2
		}},
		{"trade_missing_reserved_debit", ErrInvalidReservation, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			j.Postings[0].LedgerAccountCode = wal.LedgerUserAvailable
			j.Postings[0].Direction = wal.DirectionDebit
		}},
		{"changes_missing", ErrAccountVersionMismatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			b.AccountVersionChanges = []wal.AccountVersionChange{}
		}},
		{"changes_wrong_sequence", ErrAccountVersionMismatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			b.AccountVersionChanges[0].NewSequence = 5
		}},
		{"command_cancel", ErrInvalidBatch, func(t *testing.T, s *StateStore, b *wal.EventBatch, c *wal.ReservationConsumedPayload, j *wal.JournalPostedPayload) {
			b.CommandType = wal.CommandCancel
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := fundedReservationState(t)
			payload := &wal.ReservationConsumedPayload{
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
			journal := reservationMutationJournal(0, 1, 1, 3, "BTC", wal.JournalTradeSettlement, 555, 1, 100, 30)
			batch := makeReservationEventBatch(8, wal.CommandPlaceLimit, wal.EventReservationConsumed,
				payload, journal, []wal.AccountVersionChange{
					{AccountID: 1, ExpectedSequence: 3, NewSequence: 4},
					{AccountID: 3, ExpectedSequence: 1, NewSequence: 2},
				}, false)
			tc.mutate(t, state, &batch, payload, journal)
			if _, err := ApplyBatch(state, batch, 8); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if state.Reservations[1].RemainingAmount != 300 || state.Reservations[1].Version != 1 ||
				len(state.ReservationEntries) != 1 {
				t.Fatal("failed ApplyBatch mutated current reservation state")
			}
		})
	}
}

func TestApplyReservationMutationRejectsClosed(t *testing.T) {
	state := fundedReservationState(t)
	cancelJournal := reservationMutationJournal(700, 1, 1, 1, "BTC", wal.JournalOrderCancellation, 700, 1, 300, 30)
	cancelPayload := &wal.ReservationReleasedPayload{
		ReservationID: 1, SourceType: wal.ReservationOrderCancellation, SourceID: 700,
		SourceOrdinal: 1, Amount: 300, RemainingBefore: 300, RemainingAfter: 0,
		JournalID: 30, Reason: wal.ReservationReasonOrderCancellation,
	}
	cancelBatch := makeReservationEventBatch(8, wal.CommandCancel, wal.EventReservationReleased,
		cancelPayload, cancelJournal, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 3, NewSequence: 4}}, false)
	closed := mustApplyForTest(t, state, cancelBatch, 8)

	journal := reservationMutationJournal(0, 1, 1, 3, "BTC", wal.JournalTradeSettlement, 556, 1, 1, 31)
	payload := &wal.ReservationConsumedPayload{
		ReservationID: 1, SourceType: wal.ReservationTradeSettlement, SourceID: 556,
		SourceOrdinal: 1, Amount: 1, RemainingBefore: 0, RemainingAfter: 0,
		JournalID: 31, Reason: wal.ReservationReasonTradeSettlement,
	}
	batch := makeReservationEventBatch(9, wal.CommandPlaceLimit, wal.EventReservationConsumed,
		payload, journal, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 4, NewSequence: 5}, {AccountID: 3, ExpectedSequence: 1, NewSequence: 2}}, false)
	if _, err := ApplyBatch(closed, batch, 9); !errors.Is(err, ErrInvalidReservation) {
		t.Fatalf("closed reservation error = %v, want %v", err, ErrInvalidReservation)
	}
}

func TestApplyReservationMutationRejectsDuplicateSource(t *testing.T) {
	state := fundedReservationState(t)
	firstJournal := reservationMutationJournal(0, 1, 1, 3, "BTC", wal.JournalTradeSettlement, 555, 1, 100, 30)
	firstPayload := &wal.ReservationConsumedPayload{
		ReservationID: 1, SourceType: wal.ReservationTradeSettlement, SourceID: 555,
		SourceOrdinal: 1, Amount: 100, RemainingBefore: 300, RemainingAfter: 200,
		JournalID: 30, Reason: wal.ReservationReasonTradeSettlement,
	}
	first := makeReservationEventBatch(8, wal.CommandPlaceLimit, wal.EventReservationConsumed,
		firstPayload, firstJournal, []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 3, NewSequence: 4},
			{AccountID: 3, ExpectedSequence: 1, NewSequence: 2},
		}, false)
	state = mustApplyForTest(t, state, first, 8)

	// Same entry source key, new journal id/source ordinal.
	journal := reservationMutationJournal(0, 1, 1, 3, "BTC", wal.JournalTradeSettlement, 555, 2, 50, 31)
	payload := &wal.ReservationConsumedPayload{
		ReservationID: 1, SourceType: wal.ReservationTradeSettlement, SourceID: 555,
		SourceOrdinal: 1, Amount: 50, RemainingBefore: 200, RemainingAfter: 150,
		JournalID: 31, Reason: wal.ReservationReasonTradeSettlement,
	}
	batch := makeReservationEventBatch(9, wal.CommandPlaceLimit, wal.EventReservationConsumed,
		payload, journal, []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 4, NewSequence: 5},
			{AccountID: 3, ExpectedSequence: 2, NewSequence: 3},
		}, false)
	if _, err := ApplyBatch(state, batch, 9); !errors.Is(err, ErrInvalidReservation) {
		t.Fatalf("duplicate source error = %v, want %v", err, ErrInvalidReservation)
	}
}

func TestApplyAccountVersionChangesValidation(t *testing.T) {
	newState := func() *StateStore {
		s := NewStateStore()
		s.Accounts[1] = validTestAccount(1, wal.AccountActive, 1)
		s.Accounts[2] = validTestAccount(2, wal.AccountActive, 1)
		return s
	}
	affected := map[uint64]uint64{1: 1, 2: 1}

	state := newState()
	if err := applyAccountVersionChanges(state, []wal.AccountVersionChange{
		{AccountID: 1, ExpectedSequence: 1, NewSequence: 2},
		{AccountID: 2, ExpectedSequence: 1, NewSequence: 2},
	}, affected); err != nil {
		t.Fatalf("valid account changes: %v", err)
	}
	if state.Accounts[1].Sequence != 2 || state.Accounts[2].Sequence != 2 {
		t.Fatalf("sequences = %d/%d", state.Accounts[1].Sequence, state.Accounts[2].Sequence)
	}

	badCases := []struct {
		name     string
		state    *StateStore
		affected map[uint64]uint64
		changes  []wal.AccountVersionChange
		want     error
	}{
		{"nil_changes", newState(), affected, nil, ErrInvalidBatch},
		{"count_mismatch", newState(), affected, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
		{"unsorted", newState(), affected, []wal.AccountVersionChange{{AccountID: 2, ExpectedSequence: 1, NewSequence: 2}, {AccountID: 1, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
		{"duplicate", newState(), affected, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}, {AccountID: 1, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
		{"unaffected_account", newState(), affected, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}, {AccountID: 3, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
		{"missing_account", newState(), affected, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 2}, {AccountID: 2, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
		{"wrong_expected", newState(), affected, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 2, NewSequence: 3}, {AccountID: 2, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
		{"wrong_new", newState(), affected, []wal.AccountVersionChange{{AccountID: 1, ExpectedSequence: 1, NewSequence: 3}, {AccountID: 2, ExpectedSequence: 1, NewSequence: 2}}, ErrAccountVersionMismatch},
	}
	// Remove the account from the state for the missing_account case only.
	for i := range badCases {
		if badCases[i].name == "missing_account" {
			delete(badCases[i].state.Accounts, 2)
		}
		delete(badCases[i].state.Accounts, 3)
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := applyAccountVersionChanges(tc.state, tc.changes, tc.affected); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}

	overflow := NewStateStore()
	overflow.Accounts[1] = validTestAccount(1, wal.AccountActive, math.MaxUint64)
	if err := applyAccountVersionChanges(overflow, []wal.AccountVersionChange{
		{AccountID: 1, ExpectedSequence: math.MaxUint64, NewSequence: 0},
	}, map[uint64]uint64{1: math.MaxUint64}); !errors.Is(err, ErrAccountVersionMismatch) {
		t.Fatalf("overflow error = %v, want %v", err, ErrAccountVersionMismatch)
	}
}
