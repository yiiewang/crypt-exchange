package ledger

import (
	"errors"
	"math"
	"reflect"
	"strconv"
	"testing"

	"github.com/cloakscn/crypto-exchange/wal"
)

func testEventBatch(command wal.CommandType, eventType wal.EventType, payload wal.EventPayload, seq uint64, changes []wal.AccountVersionChange) wal.EventBatch {
	if changes == nil {
		changes = []wal.AccountVersionChange{}
	}
	batch := wal.EventBatch{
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
		AccountVersionChanges: changes,
	}
	attachManagementIdempotency(&batch)
	return batch
}

func attachManagementIdempotency(batch *wal.EventBatch) {
	key := "key-" + strconv.FormatUint(batch.WALSequence, 10)
	batch.IdempotencyKey = &key
	kind, ok := resultKindForCommand(batch.CommandType)
	if !ok {
		return
	}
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
		ConfigHash: MarketsConfigHash(nil),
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
		ConfigHash: MarketsConfigHash(nil),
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
	duplicateBatch := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 2, nil)
	if _, err := ApplyBatch(next, duplicateBatch, 2); !errors.Is(err, ErrAccountExists) {
		t.Fatalf("duplicate account error = %v, want %v", err, ErrAccountExists)
	}
	badPayload := testEventBatch(wal.CommandCreateAccount, wal.EventAccountCreated, accountCreatedPayload(1), 1, nil)
	badPayload.Events[0].Data.Payload = &wal.OrderAcceptedPayload{}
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
			seq := uint64(1)
			if tc.name == "duplicate" {
				seq = 2
			}
			batch := testEventBatch(wal.CommandCreateAsset, wal.EventAssetCreated, tc.payload, seq, nil)
			if _, err := ApplyBatch(base, batch, seq); !errors.Is(err, tc.want) {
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
		prepared.Control.ConfigHash != MarketsConfigHash(nil) {
		t.Fatalf("prepared control = %+v", prepared.Control)
	}
	activated := mustApplyForTest(t, prepared,
		testEventBatch(wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated, fundsTradingActivatedPayload(2, 20), 2, nil), 2)
	if activated.Control.ControlVersion != 2 ||
		activated.Control.FundsModeEnabled != true ||
		activated.Control.FundsTradingEnabled != true ||
		activated.Control.ConfigHash != MarketsConfigHash(nil) {
		t.Fatalf("activated control = %+v", activated.Control)
	}
	if state.Control != (SystemControl{ConfigHash: MarketsConfigHash(nil)}) {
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
		}, ErrInvalidIdempotency},
		{"idempotency_range_mismatch", func(b *wal.EventBatch) { b.IdempotencyResult.EventSequenceEnd = 2 }, ErrInvalidBatch},
		{"scope_market", func(b *wal.EventBatch) { b.Events[0].Data.Scope = wal.ScopeMarket }, ErrInvalidBatch},
		{"market_nonempty", func(b *wal.EventBatch) { b.Events[0].Data.Market = "ETH" }, ErrInvalidBatch},
		{"unsupported_command", func(b *wal.EventBatch) { b.CommandType = wal.CommandType("UNKNOWN") }, ErrUnsupportedCommand},
		{"command_event_mismatch", func(b *wal.EventBatch) {
			b.CommandType = wal.CommandCreateAsset
		}, ErrInvalidIdempotency},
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
	credit := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit")
	journal := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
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
		storedCredit.JournalID != 1 || storedCredit.SourceID != 1 || storedCredit.RequestID != "req-credit" {
		t.Fatalf("stored credit = %+v", storedCredit)
	}
	storedJournal, ok := next.Journals[1]
	if !ok || storedJournal.ReservationID != 0 || storedJournal.SourceType != wal.JournalSimulatedCredit ||
		len(storedJournal.Postings) != 2 {
		t.Fatalf("stored journal = %+v", storedJournal)
	}
	sourceKey := JournalSourceKey{SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1}
	if next.JournalSources[sourceKey] != 1 {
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
			credit := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit")
			journal := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
			changes := creditVersionChanges(1, 2, 1, 1)
			seq := uint64(5)
			if tc.noFunds {
				seq = 4
			}
			batch := makeSimulatedCreditBatch(seq, credit, journal, changes, false)
			tc.mutate(t, state, &batch, credit, journal)
			syncCreditBatchResult(&batch)
			if _, err := ApplyBatch(state, batch, seq); !errors.Is(err, tc.want) {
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
	firstCredit := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit-1")
	firstJournal := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
	firstBatch := makeSimulatedCreditBatch(5, firstCredit, firstJournal, creditVersionChanges(1, 2, 1, 1), false)
	applied := mustApplyForTest(t, base, firstBatch, 5)

	cases := []struct {
		name      string
		creditID  uint64
		journalID uint64
		sourceID  uint64
		want      error
	}{
		{"duplicate_credit_id", 1, 2, 1, ErrDuplicateCredit},
		{"duplicate_journal_id", 2, 1, 2, ErrDuplicateJournal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			credit := newCreditPayload(1, "BTC", 500, tc.creditID, tc.journalID, tc.sourceID, "req-credit-2")
			journal := newJournalPayload(2, 1, "BTC", 500, tc.journalID, tc.sourceID)
			batch := makeSimulatedCreditBatchAt(6, 6, 7, credit, journal, creditVersionChanges(1, 2, 2, 2), false)
			syncCreditBatchResult(&batch)
			if _, err := ApplyBatch(applied, batch, 6); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func legacyReservationCarrierBatch(t *testing.T, state *StateStore, command wal.CommandType, variant wal.EventType) wal.EventBatch {
	t.Helper()
	walSeq := state.Cursors.LastAppliedWALSequence + 1
	cmdSeq := state.Cursors.LastAppliedCommandSequence + 1
	firstEvent := state.Cursors.LastAppliedEventSequence + 1
	key := "key-" + strconv.FormatUint(walSeq, 10)
	journal := &wal.JournalPostedPayload{
		JournalID: 1, SourceType: wal.JournalOrderFunding, SourceID: 700, SourceOrdinal: 1,
		AssetID: "BTC", ReservationID: 1,
		Postings: []wal.Posting{
			{AccountID: 1, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: "BTC", Direction: wal.DirectionDebit, Amount: 300},
			{AccountID: 1, LedgerAccountCode: wal.LedgerUserReserved, AssetID: "BTC", Direction: wal.DirectionCredit, Amount: 300},
		},
	}
	var payload wal.EventPayload
	switch variant {
	case wal.EventReservationCreated:
		payload = &wal.ReservationCreatedPayload{
			ReservationID: 1, AccountID: 1, OrderID: 700, AssetID: "BTC",
			InitialAmount: 300, RemainingAmount: 300, Status: wal.ReservationActive,
			Version: 1, FundingJournalID: 1, SourceOrdinal: 1,
		}
	case wal.EventReservationConsumed:
		payload = &wal.ReservationConsumedPayload{
			ReservationID: 1, SourceType: wal.ReservationTradeSettlement, SourceID: 700,
			SourceOrdinal: 1, Amount: 100, RemainingBefore: 300, RemainingAfter: 200,
			JournalID: 1, Reason: wal.ReservationReasonTradeSettlement,
		}
	case wal.EventReservationReleased:
		payload = &wal.ReservationReleasedPayload{
			ReservationID: 1, SourceType: wal.ReservationOrderCancellation, SourceID: 700,
			SourceOrdinal: 1, Amount: 300, RemainingBefore: 300, RemainingAfter: 0,
			JournalID: 1, Reason: wal.ReservationReasonOrderCancellation,
		}
	default:
		t.Fatalf("unsupported legacy reservation variant %s", variant)
	}
	orderID := uint64(700)
	matches := []wal.MatchSummary{}
	events := []wal.Event{
		{Type: wal.EventJournalPosted, Data: wal.EventEnvelope{
			EventSequence: firstEvent, EventType: wal.EventJournalPosted, Scope: wal.ScopeMarket,
			Market: "BTCUSDT", Timestamp: 100, Payload: journal,
		}},
		{Type: variant, Data: wal.EventEnvelope{
			EventSequence: firstEvent + 1, EventType: variant, Scope: wal.ScopeMarket,
			Market: "BTCUSDT", Timestamp: 100, Payload: payload,
		}},
	}
	return wal.EventBatch{
		WALSequence: walSeq, CommandSequence: cmdSeq, CommandType: command,
		RequestID: "req-legacy", IdempotencyKey: &key, Events: events, CreatedAt: 100,
		IdempotencyResult: &wal.IdempotencyResult{
			ClientID: "client-1", Key: key, Scope: command, RequestHash: [32]byte{1},
			ExecutionStatus:         wal.ExecutionSucceeded,
			OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
			OrderID:                 &orderID, MatchesSummary: &matches,
			WALSequence: walSeq, EventSequenceStart: firstEvent, EventSequenceEnd: firstEvent + 1,
			CommandSequence: cmdSeq, CreatedAt: 100,
			RetentionPolicy: wal.RetentionPolicyPermanent, ResultKind: wal.ResultOrder,
		},
		AccountVersionChanges: []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 1, NewSequence: 2},
		},
	}
}

func TestLegacyTwoEventReservationBatchRejected(t *testing.T) {
	for _, variant := range []wal.EventType{
		wal.EventReservationCreated, wal.EventReservationConsumed, wal.EventReservationReleased,
	} {
		t.Run(string(variant), func(t *testing.T) {
			state := setupCreditState(t)
			base := state.Clone()
			batch := legacyReservationCarrierBatch(t, state, wal.CommandPlaceLimit, variant)
			_, err := ApplyBatch(state, batch, batch.WALSequence)
			if err == nil {
				t.Fatal("legacy two-event reservation batch must be rejected")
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
				t.Fatal("rejected legacy batch mutated current state")
			}
		})
	}
}

func TestLegacyReservationCarrierWithIncompleteEnvelopeStillFails(t *testing.T) {
	t.Run("missing_result", func(t *testing.T) {
		state := setupCreditState(t)
		batch := legacyReservationCarrierBatch(t, state, wal.CommandPlaceLimit, wal.EventReservationCreated)
		batch.IdempotencyResult = nil
		_, err := ApplyBatch(state, batch, batch.WALSequence)
		if err == nil || errors.Is(err, ErrLegacyReservationCarrier) {
			t.Fatalf("error = %v, want envelope failure without legacy carrier classification", err)
		}
	})
	t.Run("missing_key", func(t *testing.T) {
		state := setupCreditState(t)
		batch := legacyReservationCarrierBatch(t, state, wal.CommandPlaceLimit, wal.EventReservationCreated)
		batch.IdempotencyKey = nil
		_, err := ApplyBatch(state, batch, batch.WALSequence)
		if err == nil || errors.Is(err, ErrLegacyReservationCarrier) {
			t.Fatalf("error = %v, want envelope failure without legacy carrier classification", err)
		}
	})
}

func TestValidFundedOrderBatchPassesEventSetValidation(t *testing.T) {
	makeBatch := func(command wal.CommandType, eventTypes ...wal.EventType) wal.EventBatch {
		events := make([]wal.Event, len(eventTypes))
		for i, eventType := range eventTypes {
			events[i] = wal.Event{Type: eventType}
		}
		return wal.EventBatch{CommandType: command, Events: events}
	}
	validCases := []struct {
		name  string
		batch wal.EventBatch
	}{
		{"place_limit", makeBatch(wal.CommandPlaceLimit, wal.EventOrderAccepted, wal.EventReservationCreated, wal.EventJournalPosted, wal.EventOrderOpened)},
		{"place_market", makeBatch(wal.CommandPlaceMarket, wal.EventOrderAccepted, wal.EventReservationCreated, wal.EventJournalPosted)},
		{"cancel", makeBatch(wal.CommandCancel, wal.EventOrderCanceled, wal.EventReservationReleased, wal.EventJournalPosted)},
		{"place_market_rejected", makeBatch(wal.CommandPlaceMarket, wal.EventOrderRejected)},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateOrderCommandEventSet(tc.batch); err != nil {
				t.Fatalf("valid event set rejected: %v", err)
			}
		})
	}
	state := setupFundedOrderState(t)
	batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
	next, err := ApplyBatch(state, batch, batch.WALSequence)
	if err != nil {
		t.Fatalf("valid funded order batch rejected: %v", err)
	}
	if next.Orders[1].Status != OrderOpen {
		t.Fatalf("order status = %s, want OPEN", next.Orders[1].Status)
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

// TestStage36FZ06SimulatedCreditNoReservation verifies FZ-06 successful
// simulated credit batches contain only Credit + Journal facts: Journal
// ReservationID is 0, SourceType is SIMULATED_CREDIT, the two postings balance
// between SYSTEM EXTERNAL_CLEARING and USER USER_AVAILABLE, CreditID equals
// SourceID with SourceOrdinal 1, and no Reservation/ReservationEntry is
// created. It guards against simulated credit being routed through reservation
// or order funding paths.
func TestStage36FZ06SimulatedCreditNoReservation(t *testing.T) {
	state := setupCreditState(t)
	base := state.Clone()
	credit := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit")
	journal := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
	batch := makeSimulatedCreditBatch(5, credit, journal, creditVersionChanges(1, 2, 1, 1), false)
	next := mustApplyForTest(t, state, batch, 5)
	if !reflect.DeepEqual(state, base) {
		t.Fatal("simulated credit ApplyBatch mutated current state")
	}

	if len(next.Credits) != 1 || len(next.Journals) != 1 || len(next.JournalSources) != 1 {
		t.Fatalf("ledger counts credits=%d journals=%d sources=%d, want 1/1/1",
			len(next.Credits), len(next.Journals), len(next.JournalSources))
	}
	if len(next.Reservations) != 0 || len(next.ReservationEntries) != 0 || len(next.ReservationEntrySources) != 0 {
		t.Fatalf("simulated credit created reservation facts: reservations=%d entries=%d sources=%d",
			len(next.Reservations), len(next.ReservationEntries), len(next.ReservationEntrySources))
	}
	if len(next.Orders) != 0 || len(next.Trades) != 0 {
		t.Fatalf("simulated credit created order/trade facts: orders=%d trades=%d", len(next.Orders), len(next.Trades))
	}

	storedCredit, ok := next.Credits[1]
	if !ok {
		t.Fatal("credit 1 missing")
	}
	if storedCredit.CreditID != 1 || storedCredit.AccountID != 1 || storedCredit.AssetID != "BTC" ||
		storedCredit.Amount != 1000 || storedCredit.JournalID != 1 ||
		storedCredit.SourceType != wal.JournalSimulatedCredit || storedCredit.SourceID != 1 ||
		storedCredit.SourceID != storedCredit.CreditID || storedCredit.SourceOrdinal != 1 ||
		storedCredit.RequestID != "req-credit" {
		t.Fatalf("stored credit = %+v", storedCredit)
	}

	storedJournal, ok := next.Journals[1]
	if !ok {
		t.Fatal("journal 1 missing")
	}
	if storedJournal.ReservationID != 0 || storedJournal.SourceType != wal.JournalSimulatedCredit ||
		storedJournal.SourceID != storedCredit.CreditID || storedJournal.SourceOrdinal != 1 ||
		storedJournal.AssetID != "BTC" || len(storedJournal.Postings) != 2 {
		t.Fatalf("stored journal = %+v", storedJournal)
	}
	var debits, credits int64
	for _, posting := range storedJournal.Postings {
		if posting.Amount <= 0 || posting.AssetID != "BTC" {
			t.Fatalf("invalid posting = %+v", posting)
		}
		switch posting.Direction {
		case wal.DirectionDebit:
			debits += posting.Amount
		case wal.DirectionCredit:
			credits += posting.Amount
		}
	}
	if debits != 1000 || credits != 1000 || debits != credits {
		t.Fatalf("postings not balanced: debits=%d credits=%d", debits, credits)
	}
	if storedJournal.Postings[0].AccountID != 2 ||
		storedJournal.Postings[0].LedgerAccountCode != wal.LedgerExternalClearing ||
		storedJournal.Postings[0].Direction != wal.DirectionDebit ||
		storedJournal.Postings[1].AccountID != 1 ||
		storedJournal.Postings[1].LedgerAccountCode != wal.LedgerUserAvailable ||
		storedJournal.Postings[1].Direction != wal.DirectionCredit {
		t.Fatalf("unexpected posting template: %+v", storedJournal.Postings)
	}
	sourceKey := JournalSourceKey{SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1}
	if next.JournalSources[sourceKey] != 1 {
		t.Fatalf("journal source mapping = %d, want 1", next.JournalSources[sourceKey])
	}
	if got := next.Balances[BalanceKey{AccountID: 1, AssetID: "BTC"}]; got != (Balance{Available: 1000}) {
		t.Fatalf("user balance = %+v", got)
	}
	if got := next.SystemBalances[SystemBalanceKey{
		AccountID: 2, AssetID: "BTC", LedgerAccountCode: wal.LedgerExternalClearing,
	}]; got != (SystemBalance{DebitTotal: 1000}) {
		t.Fatalf("system balance = %+v", got)
	}
	if err := next.validateInvariants(); err != nil {
		t.Fatalf("state invariants invalid after simulated credit: %v", err)
	}
}

// TestStage36FZ06RejectForgedReservationEntry verifies FZ-06 rejects forged
// simulated credit batches that attempt to smuggle Reservation events,
// reservation-linked journals, order-funding source types, or duplicate/extra
// events, while leaving the current state unchanged.
func TestStage36FZ06RejectForgedReservationEntry(t *testing.T) {
	state := setupCreditState(t)
	base := state.Clone()

	newValidBatch := func() wal.EventBatch {
		credit := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit")
		journal := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
		return makeSimulatedCreditBatch(5, credit, journal, creditVersionChanges(1, 2, 1, 1), false)
	}

	reservationCreated := &wal.ReservationCreatedPayload{
		ReservationID: 1, AccountID: 1, OrderID: 1, AssetID: "BTC",
		InitialAmount: 1000, RemainingAmount: 1000, Status: wal.ReservationActive,
		Version: 1, FundingJournalID: 1, SourceOrdinal: 1,
	}
	reservationConsumed := &wal.ReservationConsumedPayload{
		ReservationID: 1, SourceType: wal.ReservationTradeSettlement, SourceID: 5,
		SourceOrdinal: 1, Amount: 100, RemainingBefore: 1000, RemainingAfter: 900,
		JournalID: 1, Reason: wal.ReservationReasonTradeSettlement,
	}

	cases := []struct {
		name    string
		mutate  func(*wal.EventBatch)
		wantErr error
	}{
		{"forged_reservation_created_event", func(b *wal.EventBatch) {
			b.Events = append(b.Events, wal.Event{
				Type: wal.EventReservationCreated,
				Data: wal.EventEnvelope{
					EventSequence: 7, EventType: wal.EventReservationCreated,
					Scope: wal.ScopeGlobal, Market: "", Timestamp: 100, Payload: reservationCreated,
				},
			})
			b.IdempotencyResult.EventSequenceEnd = 7
		}, ErrInvalidBatch},
		{"forged_reservation_consumed_event", func(b *wal.EventBatch) {
			b.Events = append(b.Events, wal.Event{
				Type: wal.EventReservationConsumed,
				Data: wal.EventEnvelope{
					EventSequence: 7, EventType: wal.EventReservationConsumed,
					Scope: wal.ScopeGlobal, Market: "", Timestamp: 100, Payload: reservationConsumed,
				},
			})
			b.IdempotencyResult.EventSequenceEnd = 7
		}, ErrInvalidBatch},
		{"forged_extra_journal_event", func(b *wal.EventBatch) {
			b.Events = append(b.Events, wal.Event{
				Type: wal.EventJournalPosted,
				Data: wal.EventEnvelope{
					EventSequence: 7, EventType: wal.EventJournalPosted,
					Scope: wal.ScopeGlobal, Market: "", Timestamp: 100,
					Payload: newJournalPayload(2, 1, "BTC", 1000, 2, 2),
				},
			})
			b.IdempotencyResult.EventSequenceEnd = 7
		}, ErrInvalidBatch},
		{"journal_reservation_id_nonzero", func(b *wal.EventBatch) {
			b.Events[1].Data.Payload.(*wal.JournalPostedPayload).ReservationID = 1
		}, ErrInvalidJournal},
		{"credit_source_type_order_funding", func(b *wal.EventBatch) {
			b.Events[0].Data.Payload.(*wal.SimulatedCreditAppliedPayload).SourceType = wal.JournalOrderFunding
		}, ErrInvalidBatch},
		{"journal_source_type_order_funding", func(b *wal.EventBatch) {
			b.Events[1].Data.Payload.(*wal.JournalPostedPayload).SourceType = wal.JournalOrderFunding
		}, ErrInvalidJournal},
		{"credit_source_id_mismatch", func(b *wal.EventBatch) {
			b.Events[0].Data.Payload.(*wal.SimulatedCreditAppliedPayload).SourceID = 2
		}, ErrInvalidBatch},
		{"credit_source_ordinal_two", func(b *wal.EventBatch) {
			b.Events[0].Data.Payload.(*wal.SimulatedCreditAppliedPayload).SourceOrdinal = 2
		}, ErrInvalidBatch},
		{"credit_journal_id_zero", func(b *wal.EventBatch) {
			b.Events[0].Data.Payload.(*wal.SimulatedCreditAppliedPayload).JournalID = 0
			syncCreditBatchResult(b)
		}, ErrInvalidBatch},
		{"journal_user_reserved_posting", func(b *wal.EventBatch) {
			b.Events[1].Data.Payload.(*wal.JournalPostedPayload).Postings[1].LedgerAccountCode = wal.LedgerUserReserved
		}, ErrInvalidJournal},
		{"journal_wrong_debit_account_type", func(b *wal.EventBatch) {
			b.Events[1].Data.Payload.(*wal.JournalPostedPayload).Postings[0].AccountID = 1
		}, ErrInvalidJournal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			batch := newValidBatch()
			tc.mutate(&batch)
			got, err := ApplyBatch(state, batch, 5)
			if got != nil {
				t.Fatalf("rejected forged batch returned state")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(state, base) {
				t.Fatal("rejected forged simulated credit mutated state")
			}
		})
	}
}

// TestStage36FZ08RejectZeroPostingEntryMutation verifies FZ-08 rejects zero
// posting amounts, zero reservation entry amounts/ids and zero/invalid mutation
// types at Apply and field validation boundaries without mutating state.
func TestStage36FZ08RejectZeroPostingEntryMutation(t *testing.T) {
	t.Run("zero_funding_journal_posting", func(t *testing.T) {
		state := setupFundedOrderState(t)
		base := state.Clone()
		batch := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "c1", "req-order")
		journal := batch.Events[2].Data.Payload.(*wal.JournalPostedPayload)
		journal.Postings[0].Amount = 0
		if _, err := ApplyBatch(state, batch, batch.WALSequence); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("error = %v, want ErrInvalidJournal", err)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("zero funding posting mutated state")
		}
	})

	t.Run("zero_simulated_credit_posting", func(t *testing.T) {
		state := setupCreditState(t)
		base := state.Clone()
		credit := newCreditPayload(1, "BTC", 1000, 1, 1, 1, "req-credit")
		journal := newJournalPayload(2, 1, "BTC", 1000, 1, 1)
		batch := makeSimulatedCreditBatch(5, credit, journal, creditVersionChanges(1, 2, 1, 1), false)
		batch.Events[1].Data.Payload.(*wal.JournalPostedPayload).Postings[0].Amount = 0
		if _, err := ApplyBatch(state, batch, 5); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("error = %v, want ErrInvalidJournal", err)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("zero simulated credit posting mutated state")
		}
	})

	t.Run("zero_reservation_consumed_amount", func(t *testing.T) {
		state := setupFundedOrderState(t)
		maker := makeRestingLimitBatch(t, state, 2, wal.SideAsk, 100, 10, "maker-ask", "req-maker")
		state = mustApplyForTest(t, state, maker, maker.WALSequence)
		base := state.Clone()
		crossing := makeCrossingLimitBatch(t, state, 1, 1, 4, "taker-bid", "maker-ask", "req-cross")
		consumed := crossing.Events[8].Data.Payload.(*wal.ReservationConsumedPayload)
		consumed.Amount = 0
		if _, err := ApplyBatch(state, crossing, crossing.WALSequence); !errors.Is(err, ErrInvalidReservation) {
			t.Fatalf("error = %v, want ErrInvalidReservation", err)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("zero consumed entry mutated state")
		}
	})

	t.Run("zero_reservation_released_amount", func(t *testing.T) {
		state := setupFundedOrderState(t)
		resting := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "resting-bid", "req-order")
		state = mustApplyForTest(t, state, resting, resting.WALSequence)
		base := state.Clone()
		cancel := makeCancelBatch(t, state, 1, "req-cancel")
		released := cancel.Events[2].Data.Payload.(*wal.ReservationReleasedPayload)
		released.Amount = 0
		if _, err := ApplyBatch(state, cancel, cancel.WALSequence); !errors.Is(err, ErrInvalidReservation) {
			t.Fatalf("error = %v, want ErrInvalidReservation", err)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("zero released entry mutated state")
		}
	})

	t.Run("zero_cancel_journal_posting", func(t *testing.T) {
		state := setupFundedOrderState(t)
		resting := makeRestingLimitBatch(t, state, 1, wal.SideBid, 100, 10, "cancel-bid", "req-order")
		state = mustApplyForTest(t, state, resting, resting.WALSequence)
		base := state.Clone()
		cancel := makeCancelBatch(t, state, 1, "req-cancel")
		journal := cancel.Events[1].Data.Payload.(*wal.JournalPostedPayload)
		journal.Postings[0].Amount = 0
		if _, err := ApplyBatch(state, cancel, cancel.WALSequence); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("error = %v, want ErrInvalidJournal", err)
		}
		if !reflect.DeepEqual(state, base) {
			t.Fatal("zero cancel posting mutated state")
		}
	})

	t.Run("zero_or_invalid_entry_and_mutation_fields", func(t *testing.T) {
		validEntry := ReservationEntry{
			ReservationID: 1, EventSequence: 2, CommandSequence: 2,
			SourceType: wal.ReservationTradeSettlement, SourceID: 3, SourceOrdinal: 1,
			MutationType: MutationConsumed, Reason: wal.ReservationReasonTradeSettlement,
			Amount: 10, RemainingBefore: 10, RemainingAfter: 0, JournalID: 1,
		}
		if err := validateReservationEntryFields(validEntry); err != nil {
			t.Fatalf("valid entry rejected: %v", err)
		}
		cases := []struct {
			name   string
			mutate func(*ReservationEntry)
		}{
			{"zero_amount", func(e *ReservationEntry) { e.Amount = 0 }},
			{"zero_journal_id", func(e *ReservationEntry) { e.JournalID = 0 }},
			{"zero_event_sequence", func(e *ReservationEntry) { e.EventSequence = 0 }},
			{"zero_command_sequence", func(e *ReservationEntry) { e.CommandSequence = 0 }},
			{"zero_source_id", func(e *ReservationEntry) { e.SourceID = 0 }},
			{"zero_source_ordinal", func(e *ReservationEntry) { e.SourceOrdinal = 0 }},
			{"zero_mutation_type", func(e *ReservationEntry) { e.MutationType = "" }},
			{"unknown_mutation_type", func(e *ReservationEntry) { e.MutationType = "UNKNOWN" }},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				entry := validEntry
				tc.mutate(&entry)
				if err := validateReservationEntryFields(entry); !errors.Is(err, ErrInvalidReservation) {
					t.Fatalf("error = %v, want ErrInvalidReservation", err)
				}
			})
		}

		journal := Journal{
			JournalID: 1, SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1,
			AssetID: "BTC", ReservationID: 0, EventSequence: 1, CommandSequence: 1,
			Postings: []Posting{
				{AccountID: 2, LedgerAccountCode: wal.LedgerExternalClearing, AssetID: "BTC", Direction: wal.DirectionDebit, Amount: 10},
				{AccountID: 1, LedgerAccountCode: wal.LedgerUserAvailable, AssetID: "BTC", Direction: wal.DirectionCredit, Amount: 10},
			},
		}
		if err := validateJournalFields(journal); err != nil {
			t.Fatalf("valid journal rejected: %v", err)
		}
		journal.Postings[0].Amount = 0
		if err := validateJournalFields(journal); !errors.Is(err, ErrInvalidJournal) {
			t.Fatalf("zero posting error = %v, want ErrInvalidJournal", err)
		}
	})
}
