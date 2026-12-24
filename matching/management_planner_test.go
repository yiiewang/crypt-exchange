package matching

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/cloakscn/crypto-exchange/ledger"
	"github.com/cloakscn/crypto-exchange/wal"
)

const testManagementTimestamp int64 = 100

func ptrUint64(v uint64) *uint64 { return &v }
func ptrUint8(v uint8) *uint8    { return &v }
func ptrString(v string) *string { return &v }
func ptrBool(v bool) *bool       { return &v }

func newManagementGenesisState(t *testing.T) *ledger.StateStore {
	t.Helper()
	state, err := ledger.NewGenesisState([]ledger.MarketBinding{{
		Market: "BTCUSDT", BaseAssetID: "BTC", QuoteAssetID: "USDT",
		PriceScale: 1, QtyScale: 1, TickSize: 1, LotSize: 1,
	}}, ledger.DefaultMaxIdempotencyEntries)
	if err != nil {
		t.Fatalf("genesis: %v", err)
	}
	return state
}

func testHashMeta(meta CommandMeta) ledger.RequestHashMeta {
	return ledger.RequestHashMeta{
		ClientID: meta.ClientID, IdempotencyKey: meta.IdempotencyKey, RequestID: meta.RequestID,
	}
}

func defaultManagementTestMeta(command wal.CommandType, accountID uint64) CommandMeta {
	return CommandMeta{
		ClientID: "client-1", IdempotencyKey: "key-1", Scope: command,
		RequestID: "req-1", AccountID: accountID,
	}
}

func setupManagementEventBatch(state *ledger.StateStore, command wal.CommandType, eventType wal.EventType,
	payload wal.EventPayload, managementResult *wal.ManagementResult, changes []wal.AccountVersionChange,
	resultKind wal.ResultKind) wal.EventBatch {
	walSequence := state.Cursors.LastAppliedWALSequence + 1
	commandSequence := state.Cursors.LastAppliedCommandSequence + 1
	eventSequence := state.Cursors.LastAppliedEventSequence + 1
	key := fmt.Sprintf("setup-key-%d", walSequence)
	requestID := fmt.Sprintf("setup-req-%d", walSequence)
	if changes == nil {
		changes = []wal.AccountVersionChange{}
	}
	return wal.EventBatch{
		WALSequence: walSequence, CommandSequence: commandSequence, CommandType: command,
		RequestID: requestID, IdempotencyKey: &key,
		Events: []wal.Event{{
			Type: eventType,
			Data: wal.EventEnvelope{
				EventSequence: eventSequence, EventType: eventType, Scope: wal.ScopeGlobal, Market: "",
				Timestamp: testManagementTimestamp, Payload: payload,
			},
		}},
		CreatedAt: testManagementTimestamp,
		IdempotencyResult: &wal.IdempotencyResult{
			ClientID: "setup-client", Key: key, Scope: command, RequestHash: [32]byte{1},
			ExecutionStatus:         wal.ExecutionSucceeded,
			OriginalResponseSummary: wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""},
			ManagementResult:        managementResult,
			WALSequence:             walSequence, CommandSequence: commandSequence,
			EventSequenceStart: eventSequence, EventSequenceEnd: eventSequence,
			CreatedAt: testManagementTimestamp, RetentionPolicy: wal.RetentionPolicyPermanent,
			ResultKind: resultKind,
		},
		AccountVersionChanges: changes,
	}
}

func applySetupManagementBatch(t *testing.T, state *ledger.StateStore, batch wal.EventBatch) *ledger.StateStore {
	t.Helper()
	next, err := ledger.ApplyBatch(state, batch, batch.WALSequence)
	if err != nil {
		t.Fatalf("setup apply %s seq %d: %v", batch.CommandType, batch.WALSequence, err)
	}
	return next
}

func setupManagementAccount(t *testing.T, state *ledger.StateStore, accountID uint64, accountType wal.AccountType) *ledger.StateStore {
	t.Helper()
	payload := &wal.AccountCreatedPayload{
		AccountID: accountID, AccountType: accountType, Status: wal.AccountActive, CreatedAt: testManagementTimestamp,
	}
	batch := setupManagementEventBatch(state, wal.CommandCreateAccount, wal.EventAccountCreated, payload,
		&wal.ManagementResult{AccountID: ptrUint64(accountID), AccountType: &accountType},
		nil, wal.ResultAccountCreated)
	return applySetupManagementBatch(t, state, batch)
}

func setupManagementAccountStatus(t *testing.T, state *ledger.StateStore, accountID uint64,
	expected, next wal.AccountStatus) *ledger.StateStore {
	t.Helper()
	account, ok := state.Accounts[accountID]
	if !ok {
		t.Fatalf("setup account %d missing", accountID)
	}
	if account.Sequence == math.MaxUint64 {
		t.Fatalf("setup account %d sequence exhausted", accountID)
	}
	payload := &wal.AccountStatusChangedPayload{
		AccountID: accountID, ExpectedStatus: expected, NewStatus: next,
		Reason: "setup status", Actor: wal.ActorSystem,
	}
	changes := []wal.AccountVersionChange{{
		AccountID: accountID, ExpectedSequence: account.Sequence, NewSequence: account.Sequence + 1,
	}}
	result := &wal.ManagementResult{
		AccountID: ptrUint64(accountID), PreviousStatus: ptrString(string(expected)), NewStatus: ptrString(string(next)),
	}
	batch := setupManagementEventBatch(state, wal.CommandChangeAccountStatus, wal.EventAccountStatusChanged,
		payload, result, changes, wal.ResultAccountStatusChanged)
	return applySetupManagementBatch(t, state, batch)
}

func setupManagementAsset(t *testing.T, state *ledger.StateStore, assetID string, scale uint8) *ledger.StateStore {
	t.Helper()
	payload := &wal.AssetCreatedPayload{
		AssetID: assetID, Scale: scale, Status: wal.AssetActive, CreatedAt: testManagementTimestamp,
	}
	batch := setupManagementEventBatch(state, wal.CommandCreateAsset, wal.EventAssetCreated, payload,
		&wal.ManagementResult{AssetID: ptrString(assetID), Scale: ptrUint8(scale)},
		nil, wal.ResultAssetCreated)
	return applySetupManagementBatch(t, state, batch)
}

func setupManagementAssetStatus(t *testing.T, state *ledger.StateStore, assetID string,
	expected, next wal.AssetStatus) *ledger.StateStore {
	t.Helper()
	payload := &wal.AssetStatusChangedPayload{
		AssetID: assetID, ExpectedStatus: expected, NewStatus: next, Reason: "setup asset status",
	}
	result := &wal.ManagementResult{
		AssetID: ptrString(assetID), PreviousStatus: ptrString(string(expected)), NewStatus: ptrString(string(next)),
	}
	batch := setupManagementEventBatch(state, wal.CommandChangeAssetStatus, wal.EventAssetStatusChanged,
		payload, result, nil, wal.ResultAssetStatusChanged)
	return applySetupManagementBatch(t, state, batch)
}

func setupManagementPrepare(t *testing.T, state *ledger.StateStore) *ledger.StateStore {
	t.Helper()
	if state.Control.ControlVersion == math.MaxUint64 ||
		state.Control.FundsModeEnabled || state.Control.FundsTradingEnabled {
		t.Fatalf("setup prepare requires clean control state: %+v", state.Control)
	}
	version := state.Control.ControlVersion + 1
	configHash := state.Control.ConfigHash
	payload := &wal.FundsModePreparedPayload{
		ControlVersion:        version,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		ConfigHash:            configHash, Reason: "setup prepare", Actor: wal.ActorSystem,
	}
	result := &wal.ManagementResult{
		ControlVersion: ptrUint64(version), ConfigHash: &configHash,
		FundsModeEnabled: ptrBool(true), FundsTradingEnabled: ptrBool(false),
	}
	batch := setupManagementEventBatch(state, wal.CommandPrepareFundsMode, wal.EventFundsModePrepared,
		payload, result, nil, wal.ResultFundsModePrepared)
	return applySetupManagementBatch(t, state, batch)
}

func setupManagementActivate(t *testing.T, state *ledger.StateStore) *ledger.StateStore {
	t.Helper()
	if state.Control.ControlVersion == math.MaxUint64 ||
		!state.Control.FundsModeEnabled || state.Control.FundsTradingEnabled {
		t.Fatalf("setup activate requires prepared control state: %+v", state.Control)
	}
	version := state.Control.ControlVersion + 1
	configHash := state.Control.ConfigHash
	payload := &wal.FundsTradingActivatedPayload{
		ControlVersion:        version,
		ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
		NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
		ConfigHash:            configHash, Reason: "setup activate", Actor: wal.ActorSystem,
	}
	result := &wal.ManagementResult{
		ControlVersion: ptrUint64(version), ConfigHash: &configHash,
		FundsModeEnabled: ptrBool(true), FundsTradingEnabled: ptrBool(true),
	}
	batch := setupManagementEventBatch(state, wal.CommandActivateFundsTrading, wal.EventFundsTradingActivated,
		payload, result, nil, wal.ResultFundsTradingActivated)
	return applySetupManagementBatch(t, state, batch)
}

func newManagementCreditState(t *testing.T) *ledger.StateStore {
	t.Helper()
	state := newManagementGenesisState(t)
	state = setupManagementAccount(t, state, 1, wal.AccountSystem)
	state = setupManagementAccount(t, state, 2, wal.AccountUser)
	state = setupManagementAsset(t, state, "USDT", 6)
	state = setupManagementPrepare(t, state)
	return state
}

func newManagementMultiSystemState(t *testing.T) *ledger.StateStore {
	t.Helper()
	state := newManagementGenesisState(t)
	state = setupManagementAccount(t, state, 7, wal.AccountSystem)
	state = setupManagementAccount(t, state, 2, wal.AccountUser)
	state = setupManagementAccount(t, state, 3, wal.AccountSystem)
	state = setupManagementAccount(t, state, 9, wal.AccountSystem)
	state = setupManagementAsset(t, state, "USDT", 6)
	state = setupManagementPrepare(t, state)
	return state
}

type managementPlanOptions struct {
	meta               CommandMeta
	createdAt          int64
	walSequence        *uint64
	commandSequence    *uint64
	firstEventSequence *uint64
	firstCreditID      *uint64
	firstJournalID     *uint64
	overrideHash       func(*[32]byte)
}

type managementPlanHarness struct {
	name          string
	command       wal.CommandType
	accountTarget uint64
	newState      func(t *testing.T) *ledger.StateStore
	plan          func(state *ledger.StateStore, opts managementPlanOptions) (wal.EventBatch, error)
}

func managementCursorValues(state *ledger.StateStore, opts managementPlanOptions) (uint64, uint64, uint64) {
	walSequence := state.Cursors.LastAppliedWALSequence + 1
	commandSequence := state.Cursors.LastAppliedCommandSequence + 1
	eventSequence := state.Cursors.LastAppliedEventSequence + 1
	if opts.walSequence != nil {
		walSequence = *opts.walSequence
	}
	if opts.commandSequence != nil {
		commandSequence = *opts.commandSequence
	}
	if opts.firstEventSequence != nil {
		eventSequence = *opts.firstEventSequence
	}
	return walSequence, commandSequence, eventSequence
}

func applyManagementHashOverride(meta *CommandMeta, override func(*[32]byte)) {
	if override != nil {
		override(&meta.RequestHash)
	}
}

func managementPlannerHarnesses() []managementPlanHarness {
	return []managementPlanHarness{
		{
			name: "create_account", command: wal.CommandCreateAccount, accountTarget: 10,
			newState: newManagementGenesisState,
			plan: func(state *ledger.StateStore, opts managementPlanOptions) (wal.EventBatch, error) {
				walSequence, commandSequence, eventSequence := managementCursorValues(state, opts)
				in := CreateAccountInput{
					Meta: opts.meta, WALSequence: walSequence, CommandSequence: commandSequence,
					FirstEventSequence: eventSequence, CreatedAt: opts.createdAt,
					AccountID: 10, AccountType: wal.AccountUser,
				}
				in.Meta.RequestHash = ledger.CreateAccountRequestHash(testHashMeta(in.Meta), in.AccountID, in.AccountType)
				applyManagementHashOverride(&in.Meta, opts.overrideHash)
				return PlanCreateAccount(state, in)
			},
		},
		{
			name: "change_account_status", command: wal.CommandChangeAccountStatus, accountTarget: 10,
			newState: func(t *testing.T) *ledger.StateStore {
				return setupManagementAccount(t, newManagementGenesisState(t), 10, wal.AccountUser)
			},
			plan: func(state *ledger.StateStore, opts managementPlanOptions) (wal.EventBatch, error) {
				walSequence, commandSequence, eventSequence := managementCursorValues(state, opts)
				in := ChangeAccountStatusInput{
					Meta: opts.meta, WALSequence: walSequence, CommandSequence: commandSequence,
					FirstEventSequence: eventSequence, CreatedAt: opts.createdAt,
					AccountID: 10, ExpectedStatus: "ACTIVE", NewStatus: "FROZEN",
					Reason: "risk control", Actor: wal.ActorClient,
				}
				in.Meta.RequestHash = ledger.ChangeAccountStatusRequestHash(testHashMeta(in.Meta),
					in.AccountID, in.ExpectedStatus, in.NewStatus, in.Reason, in.Actor)
				applyManagementHashOverride(&in.Meta, opts.overrideHash)
				return PlanChangeAccountStatus(state, in)
			},
		},
		{
			name: "create_asset", command: wal.CommandCreateAsset, accountTarget: 0,
			newState: newManagementGenesisState,
			plan: func(state *ledger.StateStore, opts managementPlanOptions) (wal.EventBatch, error) {
				walSequence, commandSequence, eventSequence := managementCursorValues(state, opts)
				in := CreateAssetInput{
					Meta: opts.meta, WALSequence: walSequence, CommandSequence: commandSequence,
					FirstEventSequence: eventSequence, CreatedAt: opts.createdAt,
					AssetID: "BTC", Scale: 8,
				}
				in.Meta.RequestHash = ledger.CreateAssetRequestHash(testHashMeta(in.Meta), in.AssetID, in.Scale)
				applyManagementHashOverride(&in.Meta, opts.overrideHash)
				return PlanCreateAsset(state, in)
			},
		},
		{
			name: "change_asset_status", command: wal.CommandChangeAssetStatus, accountTarget: 0,
			newState: func(t *testing.T) *ledger.StateStore {
				return setupManagementAsset(t, newManagementGenesisState(t), "BTC", 8)
			},
			plan: func(state *ledger.StateStore, opts managementPlanOptions) (wal.EventBatch, error) {
				walSequence, commandSequence, eventSequence := managementCursorValues(state, opts)
				in := ChangeAssetStatusInput{
					Meta: opts.meta, WALSequence: walSequence, CommandSequence: commandSequence,
					FirstEventSequence: eventSequence, CreatedAt: opts.createdAt,
					AssetID: "BTC", ExpectedStatus: "ACTIVE", NewStatus: "DISABLED", Reason: "maintenance",
				}
				in.Meta.RequestHash = ledger.ChangeAssetStatusRequestHash(testHashMeta(in.Meta),
					in.AssetID, in.ExpectedStatus, in.NewStatus, in.Reason)
				applyManagementHashOverride(&in.Meta, opts.overrideHash)
				return PlanChangeAssetStatus(state, in)
			},
		},
		{
			name: "prepare_funds_mode", command: wal.CommandPrepareFundsMode, accountTarget: 0,
			newState: newManagementGenesisState,
			plan: func(state *ledger.StateStore, opts managementPlanOptions) (wal.EventBatch, error) {
				walSequence, commandSequence, eventSequence := managementCursorValues(state, opts)
				in := PrepareFundsModeInput{
					Meta: opts.meta, WALSequence: walSequence, CommandSequence: commandSequence,
					FirstEventSequence: eventSequence, CreatedAt: opts.createdAt,
					Reason: "prepare funds", Actor: wal.ActorSystem,
				}
				in.Meta.RequestHash = ledger.PrepareFundsModeRequestHash(testHashMeta(in.Meta), in.Reason, in.Actor)
				applyManagementHashOverride(&in.Meta, opts.overrideHash)
				return PlanPrepareFundsMode(state, in)
			},
		},
		{
			name: "activate_funds_trading", command: wal.CommandActivateFundsTrading, accountTarget: 0,
			newState: func(t *testing.T) *ledger.StateStore {
				return setupManagementPrepare(t, newManagementGenesisState(t))
			},
			plan: func(state *ledger.StateStore, opts managementPlanOptions) (wal.EventBatch, error) {
				walSequence, commandSequence, eventSequence := managementCursorValues(state, opts)
				in := ActivateFundsTradingInput{
					Meta: opts.meta, WALSequence: walSequence, CommandSequence: commandSequence,
					FirstEventSequence: eventSequence, CreatedAt: opts.createdAt,
					Reason: "activate trading", Actor: wal.ActorClient,
				}
				in.Meta.RequestHash = ledger.ActivateFundsTradingRequestHash(testHashMeta(in.Meta), in.Reason, in.Actor)
				applyManagementHashOverride(&in.Meta, opts.overrideHash)
				return PlanActivateFundsTrading(state, in)
			},
		},
		{
			name: "simulated_credit", command: wal.CommandSimulatedCredit, accountTarget: 2,
			newState: newManagementCreditState,
			plan: func(state *ledger.StateStore, opts managementPlanOptions) (wal.EventBatch, error) {
				walSequence, commandSequence, eventSequence := managementCursorValues(state, opts)
				firstCreditID := state.Cursors.NextCreditID
				firstJournalID := state.Cursors.NextJournalID
				if opts.firstCreditID != nil {
					firstCreditID = *opts.firstCreditID
				}
				if opts.firstJournalID != nil {
					firstJournalID = *opts.firstJournalID
				}
				in := SimulatedCreditInput{
					Meta: opts.meta, WALSequence: walSequence, CommandSequence: commandSequence,
					FirstEventSequence: eventSequence, CreatedAt: opts.createdAt,
					AccountID: 2, AssetID: "USDT", Amount: 1000,
					FirstCreditID: firstCreditID, FirstJournalID: firstJournalID,
				}
				in.Meta.RequestHash = ledger.SimulatedCreditRequestHash(testHashMeta(in.Meta),
					in.AccountID, in.AssetID, in.Amount)
				applyManagementHashOverride(&in.Meta, opts.overrideHash)
				return PlanSimulatedCredit(state, in)
			},
		},
	}
}

func harnessByName(t *testing.T, name string) managementPlanHarness {
	t.Helper()
	for _, h := range managementPlannerHarnesses() {
		if h.name == name {
			return h
		}
	}
	t.Fatalf("unknown management harness %q", name)
	return managementPlanHarness{}
}

func baseManagementPlanOptions(h managementPlanHarness) managementPlanOptions {
	return managementPlanOptions{
		meta: defaultManagementTestMeta(h.command, h.accountTarget), createdAt: testManagementTimestamp,
	}
}

func expectManagementPlanRejected(t *testing.T, state *ledger.StateStore,
	plan func() (wal.EventBatch, error), want error) {
	t.Helper()
	before := state.Clone()
	batch, err := plan()
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want errors.Is %v", err, want)
	}
	if !reflect.DeepEqual(batch, wal.EventBatch{}) {
		t.Fatalf("rejected plan returned partial batch: %+v", batch)
	}
	if !reflect.DeepEqual(state, before) {
		t.Fatal("rejected plan mutated state")
	}
}

func applyAndCheckManagementIdempotency(t *testing.T, current *ledger.StateStore, batch wal.EventBatch) *ledger.StateStore {
	t.Helper()
	currentBefore := current.Clone()
	next, err := ledger.ApplyBatch(current, batch, batch.WALSequence)
	if err != nil {
		t.Fatalf("ApplyBatch: %v", err)
	}
	if !reflect.DeepEqual(current, currentBefore) {
		t.Fatal("ApplyBatch mutated input state")
	}
	key := ledger.IdempotencyKey{
		ClientID: batch.IdempotencyResult.ClientID, Scope: batch.IdempotencyResult.Scope, Key: batch.IdempotencyResult.Key,
	}
	record, ok := next.IdempotencyIndex[key]
	if !ok {
		t.Fatalf("idempotency record missing for %+v", key)
	}
	if record.RequestHash != batch.IdempotencyResult.RequestHash {
		t.Fatal("idempotency record requestHash mismatch")
	}
	if !reflect.DeepEqual(record.Result, *batch.IdempotencyResult) {
		t.Fatalf("idempotency record result = %+v, want %+v", record.Result, *batch.IdempotencyResult)
	}
	return next
}

func assertManagementBatchEnvelope(t *testing.T, batch wal.EventBatch, command wal.CommandType, meta CommandMeta,
	walSequence, commandSequence, firstEventSequence uint64, createdAt int64,
	eventTypes []wal.EventType, resultKind wal.ResultKind, managementResult *wal.ManagementResult) {
	t.Helper()
	if batch.WALSequence != walSequence || batch.CommandSequence != commandSequence ||
		batch.CommandType != command || batch.RequestID != meta.RequestID || batch.CreatedAt != createdAt {
		t.Fatalf("batch header mismatch: %+v", batch)
	}
	if batch.IdempotencyKey == nil || *batch.IdempotencyKey != meta.IdempotencyKey {
		t.Fatalf("idempotencyKey = %v, want %q", batch.IdempotencyKey, meta.IdempotencyKey)
	}
	if batch.AccountVersionChanges == nil {
		t.Fatal("accountVersionChanges must be non-nil")
	}
	if len(batch.Events) != len(eventTypes) {
		t.Fatalf("events count %d, want %d", len(batch.Events), len(eventTypes))
	}
	for i, eventType := range eventTypes {
		event := batch.Events[i]
		if event.Type != eventType || event.Data.EventType != eventType ||
			event.Data.Scope != wal.ScopeGlobal || event.Data.Market != "" ||
			event.Data.EventSequence != firstEventSequence+uint64(i) ||
			event.Data.Timestamp != createdAt || event.Data.Payload == nil {
			t.Fatalf("event %d mismatch: %+v", i, event)
		}
	}
	result := batch.IdempotencyResult
	if result == nil {
		t.Fatal("idempotencyResult missing")
	}
	if result.ClientID != meta.ClientID || result.Key != meta.IdempotencyKey ||
		result.Scope != command || result.RequestHash != meta.RequestHash ||
		result.ExecutionStatus != wal.ExecutionSucceeded ||
		result.OriginalResponseSummary != (wal.ResponseSummary{HTTPStatus: 200, Outcome: "OK", Message: ""}) {
		t.Fatalf("idempotency result header mismatch: %+v", result)
	}
	if result.OrderID != nil || result.MatchesSummary != nil {
		t.Fatalf("management order fields must be nil: %+v", result)
	}
	if result.WALSequence != walSequence || result.CommandSequence != commandSequence ||
		result.EventSequenceStart != firstEventSequence ||
		result.EventSequenceEnd != firstEventSequence+uint64(len(eventTypes)-1) ||
		result.CreatedAt != createdAt || result.ExpiresAt != nil ||
		result.RetentionPolicy != wal.RetentionPolicyPermanent || result.ResultKind != resultKind {
		t.Fatalf("idempotency result fields mismatch: %+v", result)
	}
	if !reflect.DeepEqual(result.ManagementResult, managementResult) {
		t.Fatalf("managementResult = %+v, want %+v", result.ManagementResult, managementResult)
	}
}

func validCreateAccountInput(state *ledger.StateStore, accountID uint64, accountType wal.AccountType) CreateAccountInput {
	in := CreateAccountInput{
		Meta:               defaultManagementTestMeta(wal.CommandCreateAccount, accountID),
		WALSequence:        state.Cursors.LastAppliedWALSequence + 1,
		CommandSequence:    state.Cursors.LastAppliedCommandSequence + 1,
		FirstEventSequence: state.Cursors.LastAppliedEventSequence + 1,
		CreatedAt:          testManagementTimestamp, AccountID: accountID, AccountType: accountType,
	}
	return refreshCreateAccountHash(in)
}

func refreshCreateAccountHash(in CreateAccountInput) CreateAccountInput {
	in.Meta.RequestHash = ledger.CreateAccountRequestHash(testHashMeta(in.Meta), in.AccountID, in.AccountType)
	return in
}

func validChangeAccountStatusInput(state *ledger.StateStore, accountID uint64, expectedStatus, newStatus,
	reason string, actor wal.Actor) ChangeAccountStatusInput {
	in := ChangeAccountStatusInput{
		Meta:               defaultManagementTestMeta(wal.CommandChangeAccountStatus, accountID),
		WALSequence:        state.Cursors.LastAppliedWALSequence + 1,
		CommandSequence:    state.Cursors.LastAppliedCommandSequence + 1,
		FirstEventSequence: state.Cursors.LastAppliedEventSequence + 1,
		CreatedAt:          testManagementTimestamp, AccountID: accountID,
		ExpectedStatus: expectedStatus, NewStatus: newStatus, Reason: reason, Actor: actor,
	}
	return refreshChangeAccountStatusHash(in)
}

func refreshChangeAccountStatusHash(in ChangeAccountStatusInput) ChangeAccountStatusInput {
	in.Meta.RequestHash = ledger.ChangeAccountStatusRequestHash(testHashMeta(in.Meta),
		in.AccountID, in.ExpectedStatus, in.NewStatus, in.Reason, in.Actor)
	return in
}

func validCreateAssetInput(state *ledger.StateStore, assetID string, scale uint8) CreateAssetInput {
	in := CreateAssetInput{
		Meta:               defaultManagementTestMeta(wal.CommandCreateAsset, 0),
		WALSequence:        state.Cursors.LastAppliedWALSequence + 1,
		CommandSequence:    state.Cursors.LastAppliedCommandSequence + 1,
		FirstEventSequence: state.Cursors.LastAppliedEventSequence + 1,
		CreatedAt:          testManagementTimestamp, AssetID: assetID, Scale: scale,
	}
	return refreshCreateAssetHash(in)
}

func refreshCreateAssetHash(in CreateAssetInput) CreateAssetInput {
	in.Meta.RequestHash = ledger.CreateAssetRequestHash(testHashMeta(in.Meta), in.AssetID, in.Scale)
	return in
}

func validChangeAssetStatusInput(state *ledger.StateStore, assetID, expectedStatus, newStatus, reason string) ChangeAssetStatusInput {
	in := ChangeAssetStatusInput{
		Meta:               defaultManagementTestMeta(wal.CommandChangeAssetStatus, 0),
		WALSequence:        state.Cursors.LastAppliedWALSequence + 1,
		CommandSequence:    state.Cursors.LastAppliedCommandSequence + 1,
		FirstEventSequence: state.Cursors.LastAppliedEventSequence + 1,
		CreatedAt:          testManagementTimestamp, AssetID: assetID,
		ExpectedStatus: expectedStatus, NewStatus: newStatus, Reason: reason,
	}
	return refreshChangeAssetStatusHash(in)
}

func refreshChangeAssetStatusHash(in ChangeAssetStatusInput) ChangeAssetStatusInput {
	in.Meta.RequestHash = ledger.ChangeAssetStatusRequestHash(testHashMeta(in.Meta),
		in.AssetID, in.ExpectedStatus, in.NewStatus, in.Reason)
	return in
}

func validPrepareFundsModeInput(state *ledger.StateStore, reason string, actor wal.Actor) PrepareFundsModeInput {
	in := PrepareFundsModeInput{
		Meta:               defaultManagementTestMeta(wal.CommandPrepareFundsMode, 0),
		WALSequence:        state.Cursors.LastAppliedWALSequence + 1,
		CommandSequence:    state.Cursors.LastAppliedCommandSequence + 1,
		FirstEventSequence: state.Cursors.LastAppliedEventSequence + 1,
		CreatedAt:          testManagementTimestamp, Reason: reason, Actor: actor,
	}
	return refreshPrepareFundsModeHash(in)
}

func refreshPrepareFundsModeHash(in PrepareFundsModeInput) PrepareFundsModeInput {
	in.Meta.RequestHash = ledger.PrepareFundsModeRequestHash(testHashMeta(in.Meta), in.Reason, in.Actor)
	return in
}

func validActivateFundsTradingInput(state *ledger.StateStore, reason string, actor wal.Actor) ActivateFundsTradingInput {
	in := ActivateFundsTradingInput{
		Meta:               defaultManagementTestMeta(wal.CommandActivateFundsTrading, 0),
		WALSequence:        state.Cursors.LastAppliedWALSequence + 1,
		CommandSequence:    state.Cursors.LastAppliedCommandSequence + 1,
		FirstEventSequence: state.Cursors.LastAppliedEventSequence + 1,
		CreatedAt:          testManagementTimestamp, Reason: reason, Actor: actor,
	}
	return refreshActivateFundsTradingHash(in)
}

func refreshActivateFundsTradingHash(in ActivateFundsTradingInput) ActivateFundsTradingInput {
	in.Meta.RequestHash = ledger.ActivateFundsTradingRequestHash(testHashMeta(in.Meta), in.Reason, in.Actor)
	return in
}

func validSimulatedCreditInput(state *ledger.StateStore, accountID uint64, assetID string, amount int64) SimulatedCreditInput {
	in := SimulatedCreditInput{
		Meta:               defaultManagementTestMeta(wal.CommandSimulatedCredit, accountID),
		WALSequence:        state.Cursors.LastAppliedWALSequence + 1,
		CommandSequence:    state.Cursors.LastAppliedCommandSequence + 1,
		FirstEventSequence: state.Cursors.LastAppliedEventSequence + 1,
		CreatedAt:          testManagementTimestamp, AccountID: accountID, AssetID: assetID, Amount: amount,
		FirstCreditID: state.Cursors.NextCreditID, FirstJournalID: state.Cursors.NextJournalID,
	}
	return refreshSimulatedCreditHash(in)
}

func refreshSimulatedCreditHash(in SimulatedCreditInput) SimulatedCreditInput {
	in.Meta.RequestHash = ledger.SimulatedCreditRequestHash(testHashMeta(in.Meta), in.AccountID, in.AssetID, in.Amount)
	return in
}

func TestStage36PlanManagementCommands(t *testing.T) {
	t.Run("create_account", func(t *testing.T) {
		state := newManagementGenesisState(t)
		before := state.Clone()
		in := validCreateAccountInput(state, 10, wal.AccountUser)
		batch, err := PlanCreateAccount(state, in)
		if err != nil {
			t.Fatalf("PlanCreateAccount: %v", err)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("PlanCreateAccount mutated state")
		}
		assertManagementBatchEnvelope(t, batch, wal.CommandCreateAccount, in.Meta,
			in.WALSequence, in.CommandSequence, in.FirstEventSequence, in.CreatedAt,
			[]wal.EventType{wal.EventAccountCreated}, wal.ResultAccountCreated,
			&wal.ManagementResult{AccountID: ptrUint64(10), AccountType: ptrAccountType(wal.AccountUser)})
		if len(batch.AccountVersionChanges) != 0 {
			t.Fatalf("accountVersionChanges = %+v, want empty", batch.AccountVersionChanges)
		}
		payload, ok := batch.Events[0].Data.Payload.(*wal.AccountCreatedPayload)
		if !ok {
			t.Fatalf("payload type %T", batch.Events[0].Data.Payload)
		}
		wantPayload := &wal.AccountCreatedPayload{
			AccountID: 10, AccountType: wal.AccountUser, Status: wal.AccountActive, CreatedAt: in.CreatedAt,
		}
		if !reflect.DeepEqual(payload, wantPayload) {
			t.Fatalf("payload = %+v, want %+v", payload, wantPayload)
		}
		next := applyAndCheckManagementIdempotency(t, state, batch)
		wantAccount := ledger.Account{
			AccountID: 10, Type: wal.AccountUser, Status: wal.AccountActive,
			Sequence: 1, CreatedEventSequence: in.FirstEventSequence,
		}
		if next.Accounts[10] != wantAccount {
			t.Fatalf("account = %+v, want %+v", next.Accounts[10], wantAccount)
		}
		if next.Cursors.LastAppliedWALSequence != in.WALSequence ||
			next.Cursors.LastAppliedCommandSequence != in.CommandSequence ||
			next.Cursors.LastAppliedEventSequence != in.FirstEventSequence ||
			next.Cursors.NextOrderID != 1 || next.Cursors.NextTradeID != 1 ||
			next.Cursors.NextReservationID != 1 || next.Cursors.NextJournalID != 1 ||
			next.Cursors.NextCreditID != 1 {
			t.Fatalf("cursors = %+v", next.Cursors)
		}
	})

	t.Run("change_account_status", func(t *testing.T) {
		state := setupManagementAccount(t, newManagementGenesisState(t), 10, wal.AccountUser)
		before := state.Clone()
		in := validChangeAccountStatusInput(state, 10, "ACTIVE", "FROZEN", "risk control", wal.ActorClient)
		batch, err := PlanChangeAccountStatus(state, in)
		if err != nil {
			t.Fatalf("PlanChangeAccountStatus: %v", err)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("PlanChangeAccountStatus mutated state")
		}
		assertManagementBatchEnvelope(t, batch, wal.CommandChangeAccountStatus, in.Meta,
			in.WALSequence, in.CommandSequence, in.FirstEventSequence, in.CreatedAt,
			[]wal.EventType{wal.EventAccountStatusChanged}, wal.ResultAccountStatusChanged,
			&wal.ManagementResult{
				AccountID: ptrUint64(10), PreviousStatus: ptrString("ACTIVE"), NewStatus: ptrString("FROZEN"),
			})
		wantChanges := []wal.AccountVersionChange{{AccountID: 10, ExpectedSequence: 1, NewSequence: 2}}
		if !reflect.DeepEqual(batch.AccountVersionChanges, wantChanges) {
			t.Fatalf("accountVersionChanges = %+v, want %+v", batch.AccountVersionChanges, wantChanges)
		}
		payload, ok := batch.Events[0].Data.Payload.(*wal.AccountStatusChangedPayload)
		if !ok {
			t.Fatalf("payload type %T", batch.Events[0].Data.Payload)
		}
		wantPayload := &wal.AccountStatusChangedPayload{
			AccountID: 10, ExpectedStatus: wal.AccountActive, NewStatus: wal.AccountFrozen,
			Reason: "risk control", Actor: wal.ActorClient,
		}
		if !reflect.DeepEqual(payload, wantPayload) {
			t.Fatalf("payload = %+v, want %+v", payload, wantPayload)
		}
		next := applyAndCheckManagementIdempotency(t, state, batch)
		account := next.Accounts[10]
		if account.Status != wal.AccountFrozen || account.Sequence != 2 {
			t.Fatalf("account after apply = %+v", account)
		}
		if next.Cursors.LastAppliedWALSequence != in.WALSequence ||
			next.Cursors.LastAppliedCommandSequence != in.CommandSequence ||
			next.Cursors.LastAppliedEventSequence != in.FirstEventSequence {
			t.Fatalf("cursors after apply = %+v", next.Cursors)
		}
	})

	t.Run("create_asset", func(t *testing.T) {
		state := newManagementGenesisState(t)
		before := state.Clone()
		in := validCreateAssetInput(state, "BTC", 8)
		batch, err := PlanCreateAsset(state, in)
		if err != nil {
			t.Fatalf("PlanCreateAsset: %v", err)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("PlanCreateAsset mutated state")
		}
		assertManagementBatchEnvelope(t, batch, wal.CommandCreateAsset, in.Meta,
			in.WALSequence, in.CommandSequence, in.FirstEventSequence, in.CreatedAt,
			[]wal.EventType{wal.EventAssetCreated}, wal.ResultAssetCreated,
			&wal.ManagementResult{AssetID: ptrString("BTC"), Scale: ptrUint8(8)})
		if len(batch.AccountVersionChanges) != 0 {
			t.Fatalf("accountVersionChanges = %+v, want empty", batch.AccountVersionChanges)
		}
		payload, ok := batch.Events[0].Data.Payload.(*wal.AssetCreatedPayload)
		if !ok {
			t.Fatalf("payload type %T", batch.Events[0].Data.Payload)
		}
		wantPayload := &wal.AssetCreatedPayload{
			AssetID: "BTC", Scale: 8, Status: wal.AssetActive, CreatedAt: in.CreatedAt,
		}
		if !reflect.DeepEqual(payload, wantPayload) {
			t.Fatalf("payload = %+v, want %+v", payload, wantPayload)
		}
		next := applyAndCheckManagementIdempotency(t, state, batch)
		wantAsset := ledger.Asset{
			AssetID: "BTC", Scale: 8, Status: wal.AssetActive, CreatedEventSequence: in.FirstEventSequence,
		}
		if next.Assets["BTC"] != wantAsset {
			t.Fatalf("asset = %+v, want %+v", next.Assets["BTC"], wantAsset)
		}
		if next.Cursors.LastAppliedWALSequence != in.WALSequence ||
			next.Cursors.LastAppliedEventSequence != in.FirstEventSequence {
			t.Fatalf("cursors after apply = %+v", next.Cursors)
		}
	})

	t.Run("change_asset_status", func(t *testing.T) {
		state := setupManagementAsset(t, newManagementGenesisState(t), "BTC", 8)
		before := state.Clone()
		in := validChangeAssetStatusInput(state, "BTC", "ACTIVE", "DISABLED", "maintenance")
		batch, err := PlanChangeAssetStatus(state, in)
		if err != nil {
			t.Fatalf("PlanChangeAssetStatus: %v", err)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("PlanChangeAssetStatus mutated state")
		}
		assertManagementBatchEnvelope(t, batch, wal.CommandChangeAssetStatus, in.Meta,
			in.WALSequence, in.CommandSequence, in.FirstEventSequence, in.CreatedAt,
			[]wal.EventType{wal.EventAssetStatusChanged}, wal.ResultAssetStatusChanged,
			&wal.ManagementResult{
				AssetID: ptrString("BTC"), PreviousStatus: ptrString("ACTIVE"), NewStatus: ptrString("DISABLED"),
			})
		if len(batch.AccountVersionChanges) != 0 {
			t.Fatalf("accountVersionChanges = %+v, want empty", batch.AccountVersionChanges)
		}
		payload, ok := batch.Events[0].Data.Payload.(*wal.AssetStatusChangedPayload)
		if !ok {
			t.Fatalf("payload type %T", batch.Events[0].Data.Payload)
		}
		wantPayload := &wal.AssetStatusChangedPayload{
			AssetID: "BTC", ExpectedStatus: wal.AssetActive, NewStatus: wal.AssetDisabled, Reason: "maintenance",
		}
		if !reflect.DeepEqual(payload, wantPayload) {
			t.Fatalf("payload = %+v, want %+v", payload, wantPayload)
		}
		next := applyAndCheckManagementIdempotency(t, state, batch)
		asset := next.Assets["BTC"]
		if asset.Status != wal.AssetDisabled || asset.CreatedEventSequence != 1 {
			t.Fatalf("asset after apply = %+v", asset)
		}
	})

	t.Run("prepare_funds_mode", func(t *testing.T) {
		state := newManagementGenesisState(t)
		before := state.Clone()
		in := validPrepareFundsModeInput(state, "prepare funds", wal.ActorSystem)
		batch, err := PlanPrepareFundsMode(state, in)
		if err != nil {
			t.Fatalf("PlanPrepareFundsMode: %v", err)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("PlanPrepareFundsMode mutated state")
		}
		wantVersion := state.Control.ControlVersion + 1
		wantHash := state.Control.ConfigHash
		assertManagementBatchEnvelope(t, batch, wal.CommandPrepareFundsMode, in.Meta,
			in.WALSequence, in.CommandSequence, in.FirstEventSequence, in.CreatedAt,
			[]wal.EventType{wal.EventFundsModePrepared}, wal.ResultFundsModePrepared,
			&wal.ManagementResult{
				ControlVersion: ptrUint64(wantVersion), ConfigHash: &wantHash,
				FundsModeEnabled: ptrBool(true), FundsTradingEnabled: ptrBool(false),
			})
		if len(batch.AccountVersionChanges) != 0 {
			t.Fatalf("accountVersionChanges = %+v, want empty", batch.AccountVersionChanges)
		}
		payload, ok := batch.Events[0].Data.Payload.(*wal.FundsModePreparedPayload)
		if !ok {
			t.Fatalf("payload type %T", batch.Events[0].Data.Payload)
		}
		wantPayload := &wal.FundsModePreparedPayload{
			ControlVersion:        wantVersion,
			ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: false, FundsTradingEnabled: false},
			NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
			ConfigHash:            wantHash, Reason: "prepare funds", Actor: wal.ActorSystem,
		}
		if !reflect.DeepEqual(payload, wantPayload) {
			t.Fatalf("payload = %+v, want %+v", payload, wantPayload)
		}
		next := applyAndCheckManagementIdempotency(t, state, batch)
		if next.Control.ControlVersion != wantVersion || !next.Control.FundsModeEnabled ||
			next.Control.FundsTradingEnabled || next.Control.ConfigHash != wantHash {
			t.Fatalf("control after apply = %+v", next.Control)
		}
	})

	t.Run("activate_funds_trading", func(t *testing.T) {
		state := setupManagementPrepare(t, newManagementGenesisState(t))
		before := state.Clone()
		in := validActivateFundsTradingInput(state, "activate trading", wal.ActorClient)
		batch, err := PlanActivateFundsTrading(state, in)
		if err != nil {
			t.Fatalf("PlanActivateFundsTrading: %v", err)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("PlanActivateFundsTrading mutated state")
		}
		wantVersion := state.Control.ControlVersion + 1
		wantHash := state.Control.ConfigHash
		assertManagementBatchEnvelope(t, batch, wal.CommandActivateFundsTrading, in.Meta,
			in.WALSequence, in.CommandSequence, in.FirstEventSequence, in.CreatedAt,
			[]wal.EventType{wal.EventFundsTradingActivated}, wal.ResultFundsTradingActivated,
			&wal.ManagementResult{
				ControlVersion: ptrUint64(wantVersion), ConfigHash: &wantHash,
				FundsModeEnabled: ptrBool(true), FundsTradingEnabled: ptrBool(true),
			})
		if len(batch.AccountVersionChanges) != 0 {
			t.Fatalf("accountVersionChanges = %+v, want empty", batch.AccountVersionChanges)
		}
		payload, ok := batch.Events[0].Data.Payload.(*wal.FundsTradingActivatedPayload)
		if !ok {
			t.Fatalf("payload type %T", batch.Events[0].Data.Payload)
		}
		wantPayload := &wal.FundsTradingActivatedPayload{
			ControlVersion:        wantVersion,
			ExpectedPreviousFlags: wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: false},
			NewFlags:              wal.Flags{FundsModeEnabled: true, FundsTradingEnabled: true},
			ConfigHash:            wantHash, Reason: "activate trading", Actor: wal.ActorClient,
		}
		if !reflect.DeepEqual(payload, wantPayload) {
			t.Fatalf("payload = %+v, want %+v", payload, wantPayload)
		}
		next := applyAndCheckManagementIdempotency(t, state, batch)
		if next.Control.ControlVersion != wantVersion || !next.Control.FundsModeEnabled ||
			!next.Control.FundsTradingEnabled || next.Control.ConfigHash != wantHash {
			t.Fatalf("control after apply = %+v", next.Control)
		}
	})

	t.Run("simulated_credit", func(t *testing.T) {
		state := newManagementCreditState(t)
		before := state.Clone()
		in := validSimulatedCreditInput(state, 2, "USDT", 1000)
		batch, err := PlanSimulatedCredit(state, in)
		if err != nil {
			t.Fatalf("PlanSimulatedCredit: %v", err)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("PlanSimulatedCredit mutated state")
		}
		assertManagementBatchEnvelope(t, batch, wal.CommandSimulatedCredit, in.Meta,
			in.WALSequence, in.CommandSequence, in.FirstEventSequence, in.CreatedAt,
			[]wal.EventType{wal.EventSimulatedCreditApplied, wal.EventJournalPosted}, wal.ResultCreditApplied,
			&wal.ManagementResult{
				CreditID: ptrUint64(1), JournalID: ptrUint64(1), AccountID: ptrUint64(2),
				AssetID: ptrString("USDT"), Amount: ptrInt64(1000),
			})
		wantChanges := []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 1, NewSequence: 2},
			{AccountID: 2, ExpectedSequence: 1, NewSequence: 2},
		}
		if !reflect.DeepEqual(batch.AccountVersionChanges, wantChanges) {
			t.Fatalf("accountVersionChanges = %+v, want %+v", batch.AccountVersionChanges, wantChanges)
		}
		creditPayload, ok := batch.Events[0].Data.Payload.(*wal.SimulatedCreditAppliedPayload)
		if !ok {
			t.Fatalf("credit payload type %T", batch.Events[0].Data.Payload)
		}
		wantCreditPayload := &wal.SimulatedCreditAppliedPayload{
			CreditID: 1, AccountID: 2, AssetID: "USDT", Amount: 1000, JournalID: 1,
			SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1, RequestID: in.Meta.RequestID,
		}
		if !reflect.DeepEqual(creditPayload, wantCreditPayload) {
			t.Fatalf("credit payload = %+v, want %+v", creditPayload, wantCreditPayload)
		}
		journalPayload, ok := batch.Events[1].Data.Payload.(*wal.JournalPostedPayload)
		if !ok {
			t.Fatalf("journal payload type %T", batch.Events[1].Data.Payload)
		}
		wantJournalPayload := &wal.JournalPostedPayload{
			JournalID: 1, SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1,
			AssetID: "USDT", ReservationID: 0,
			Postings: []wal.Posting{
				{
					AccountID: 1, LedgerAccountCode: wal.LedgerExternalClearing,
					AssetID: "USDT", Direction: wal.DirectionDebit, Amount: 1000,
				},
				{
					AccountID: 2, LedgerAccountCode: wal.LedgerUserAvailable,
					AssetID: "USDT", Direction: wal.DirectionCredit, Amount: 1000,
				},
			},
		}
		if !reflect.DeepEqual(journalPayload, wantJournalPayload) {
			t.Fatalf("journal payload = %+v, want %+v", journalPayload, wantJournalPayload)
		}
		next := applyAndCheckManagementIdempotency(t, state, batch)
		if next.Accounts[1].Sequence != 2 || next.Accounts[2].Sequence != 2 {
			t.Fatalf("account sequences = %+v", next.Accounts)
		}
		if next.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}] != (ledger.Balance{Available: 1000}) {
			t.Fatalf("user balance = %+v", next.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}])
		}
		systemKey := ledger.SystemBalanceKey{
			AccountID: 1, AssetID: "USDT", LedgerAccountCode: wal.LedgerExternalClearing,
		}
		if next.SystemBalances[systemKey] != (ledger.SystemBalance{DebitTotal: 1000}) {
			t.Fatalf("system balance = %+v", next.SystemBalances[systemKey])
		}
		wantCredit := ledger.Credit{
			CreditID: 1, AccountID: 2, AssetID: "USDT", Amount: 1000, JournalID: 1,
			SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1,
			RequestID: in.Meta.RequestID, EventSequence: in.FirstEventSequence,
		}
		if next.Credits[1] != wantCredit {
			t.Fatalf("credit = %+v, want %+v", next.Credits[1], wantCredit)
		}
		journal, ok := next.Journals[1]
		if !ok {
			t.Fatal("journal missing after apply")
		}
		if journal.JournalID != 1 || journal.SourceType != wal.JournalSimulatedCredit ||
			journal.SourceID != 1 || journal.SourceOrdinal != 1 || journal.AssetID != "USDT" ||
			journal.ReservationID != 0 || journal.EventSequence != in.FirstEventSequence+1 ||
			journal.CommandSequence != in.CommandSequence || len(journal.Postings) != 2 {
			t.Fatalf("journal = %+v", journal)
		}
		if next.JournalSources[ledger.JournalSourceKey{
			SourceType: wal.JournalSimulatedCredit, SourceID: 1, SourceOrdinal: 1,
		}] != 1 {
			t.Fatalf("journal source index = %+v", next.JournalSources)
		}
		if len(next.Reservations) != 0 || len(next.ReservationEntries) != 0 {
			t.Fatalf("simulated credit created reservations: %d entries: %d",
				len(next.Reservations), len(next.ReservationEntries))
		}
		if next.Cursors.NextCreditID != 2 || next.Cursors.NextJournalID != 2 ||
			next.Cursors.NextOrderID != 1 || next.Cursors.NextTradeID != 1 ||
			next.Cursors.NextReservationID != 1 ||
			next.Cursors.LastAppliedWALSequence != in.WALSequence ||
			next.Cursors.LastAppliedCommandSequence != in.CommandSequence ||
			next.Cursors.LastAppliedEventSequence != in.FirstEventSequence+1 {
			t.Fatalf("cursors after credit = %+v", next.Cursors)
		}
		// A second credit uses the advanced CreditID/JournalID cursors.
		in2 := validSimulatedCreditInput(next, 2, "USDT", 250)
		in2.Meta.IdempotencyKey = "key-2"
		in2.Meta.RequestID = "req-2"
		in2 = refreshSimulatedCreditHash(in2)
		if in2.FirstCreditID != 2 || in2.FirstJournalID != 2 {
			t.Fatalf("second credit cursor ids = %d/%d", in2.FirstCreditID, in2.FirstJournalID)
		}
		batch2, err := PlanSimulatedCredit(next, in2)
		if err != nil {
			t.Fatalf("second PlanSimulatedCredit: %v", err)
		}
		assertManagementBatchEnvelope(t, batch2, wal.CommandSimulatedCredit, in2.Meta,
			in2.WALSequence, in2.CommandSequence, in2.FirstEventSequence, in2.CreatedAt,
			[]wal.EventType{wal.EventSimulatedCreditApplied, wal.EventJournalPosted}, wal.ResultCreditApplied,
			&wal.ManagementResult{
				CreditID: ptrUint64(2), JournalID: ptrUint64(2), AccountID: ptrUint64(2),
				AssetID: ptrString("USDT"), Amount: ptrInt64(250),
			})
		next2 := applyAndCheckManagementIdempotency(t, next, batch2)
		if next2.Cursors.NextCreditID != 3 || next2.Cursors.NextJournalID != 3 ||
			next2.Cursors.LastAppliedEventSequence != in2.FirstEventSequence+1 {
			t.Fatalf("cursors after second credit = %+v", next2.Cursors)
		}
		if next2.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}].Available != 1250 {
			t.Fatalf("balance after second credit = %+v", next2.Balances[ledger.BalanceKey{AccountID: 2, AssetID: "USDT"}])
		}
	})
}

func ptrAccountType(v wal.AccountType) *wal.AccountType { return &v }
func ptrInt64(v int64) *int64                           { return &v }

func TestStage36ManagementPlanRejectsNegativeCreatedAt(t *testing.T) {
	for _, h := range managementPlannerHarnesses() {
		t.Run(h.name, func(t *testing.T) {
			state := h.newState(t)
			before := state.Clone()
			base := baseManagementPlanOptions(h)

			negative := base
			negative.createdAt = -1
			expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
				return h.plan(state, negative)
			}, ErrInvalidCommandMeta)

			zero := base
			zero.createdAt = 0
			batch, err := h.plan(state, zero)
			if err != nil {
				t.Fatalf("createdAt=0 rejected: %v", err)
			}
			if !reflect.DeepEqual(state, before) {
				t.Fatal("createdAt=0 plan mutated state")
			}
			if batch.CreatedAt != 0 || batch.IdempotencyResult.CreatedAt != 0 {
				t.Fatalf("createdAt=0 not preserved: %+v", batch)
			}
			for i, event := range batch.Events {
				if event.Data.Timestamp != 0 {
					t.Fatalf("event %d timestamp = %d, want 0", i, event.Data.Timestamp)
				}
			}
			next, err := ledger.ApplyBatch(state, batch, batch.WALSequence)
			if err != nil {
				t.Fatalf("apply createdAt=0 batch: %v", err)
			}
			// Fresh state must remain untouched; applying again must succeed
			// identically because ApplyBatch is pure.
			if !reflect.DeepEqual(state, before) {
				t.Fatal("ApplyBatch mutated input state")
			}
			again, err := ledger.ApplyBatch(state, batch, batch.WALSequence)
			if err != nil || !reflect.DeepEqual(next, again) {
				t.Fatalf("createdAt=0 apply not deterministic: %v", err)
			}
		})
	}
}

func TestStage36ManagementPlannerMetaAndHashValidation(t *testing.T) {
	for _, h := range managementPlannerHarnesses() {
		t.Run(h.name, func(t *testing.T) {
			state := h.newState(t)
			base := baseManagementPlanOptions(h)

			expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
				opts := base
				opts.overrideHash = func(hash *[32]byte) { *hash = [32]byte{} }
				return h.plan(state, opts)
			}, ErrInvalidCommandMeta)
			expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
				opts := base
				opts.overrideHash = func(hash *[32]byte) { hash[0] ^= 0xff }
				return h.plan(state, opts)
			}, ErrRequestHashMismatch)
			expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
				opts := base
				opts.meta.Scope = differentManagementScope(h.command)
				return h.plan(state, opts)
			}, ErrInvalidCommandMeta)

			if h.accountTarget != 0 {
				expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
					opts := base
					opts.meta.AccountID = 0
					return h.plan(state, opts)
				}, ErrInvalidCommandMeta)
				expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
					opts := base
					opts.meta.AccountID = h.accountTarget + 1
					return h.plan(state, opts)
				}, ErrInvalidCommandMeta)
			} else {
				expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
					opts := base
					opts.meta.AccountID = 1
					return h.plan(state, opts)
				}, ErrInvalidCommandMeta)
			}

			for _, invalid := range []string{"", "bad id", strings.Repeat("a", 65), "客户"} {
				expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
					opts := base
					opts.meta.ClientID = invalid
					return h.plan(state, opts)
				}, ErrInvalidCommandMeta)
			}
			for _, invalid := range []string{"", "bad key", strings.Repeat("a", 129), "键"} {
				expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
					opts := base
					opts.meta.IdempotencyKey = invalid
					return h.plan(state, opts)
				}, ErrInvalidCommandMeta)
			}
			for _, invalid := range []string{"", "bad id", strings.Repeat("a", 129), "号"} {
				expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
					opts := base
					opts.meta.RequestID = invalid
					return h.plan(state, opts)
				}, ErrInvalidCommandMeta)
			}

			// Valid identifier upper bounds and visible ASCII boundaries.
			opts := base
			opts.meta.ClientID = "!" + strings.Repeat("~", 63)
			opts.meta.IdempotencyKey = strings.Repeat("a", 128)
			opts.meta.RequestID = strings.Repeat("b", 128)
			before := state.Clone()
			batch, err := h.plan(state, opts)
			if err != nil {
				t.Fatalf("valid boundary metadata rejected: %v", err)
			}
			if len(batch.Events) == 0 || !reflect.DeepEqual(state, before) {
				t.Fatal("valid boundary metadata plan failed or mutated state")
			}
			if batch.IdempotencyResult.ClientID != opts.meta.ClientID ||
				batch.IdempotencyResult.Key != opts.meta.IdempotencyKey ||
				batch.RequestID != opts.meta.RequestID {
				t.Fatalf("boundary metadata not copied to batch: %+v", batch)
			}
		})
	}
}

func differentManagementScope(command wal.CommandType) wal.CommandType {
	if command != wal.CommandCreateAccount {
		return wal.CommandCreateAccount
	}
	return wal.CommandPrepareFundsMode
}

func TestStage36ManagementPlannerCursorValidation(t *testing.T) {
	for _, h := range managementPlannerHarnesses() {
		t.Run(h.name, func(t *testing.T) {
			state := h.newState(t)
			base := baseManagementPlanOptions(h)
			walSequence := state.Cursors.LastAppliedWALSequence
			commandSequence := state.Cursors.LastAppliedCommandSequence
			eventSequence := state.Cursors.LastAppliedEventSequence

			cases := []struct {
				name   string
				mutate func(*managementPlanOptions)
			}{
				{"wal_minus_one", func(o *managementPlanOptions) { o.walSequence = ptrUint64(walSequence) }},
				{"wal_plus_one", func(o *managementPlanOptions) { o.walSequence = ptrUint64(walSequence + 2) }},
				{"wal_zero", func(o *managementPlanOptions) { o.walSequence = ptrUint64(0) }},
				{"wal_max", func(o *managementPlanOptions) { o.walSequence = ptrUint64(math.MaxUint64) }},
				{"command_minus_one", func(o *managementPlanOptions) { o.commandSequence = ptrUint64(commandSequence) }},
				{"command_plus_one", func(o *managementPlanOptions) { o.commandSequence = ptrUint64(commandSequence + 2) }},
				{"command_zero", func(o *managementPlanOptions) { o.commandSequence = ptrUint64(0) }},
				{"command_max", func(o *managementPlanOptions) { o.commandSequence = ptrUint64(math.MaxUint64) }},
				{"event_minus_one", func(o *managementPlanOptions) { o.firstEventSequence = ptrUint64(eventSequence) }},
				{"event_plus_one", func(o *managementPlanOptions) { o.firstEventSequence = ptrUint64(eventSequence + 2) }},
				{"event_zero", func(o *managementPlanOptions) { o.firstEventSequence = ptrUint64(0) }},
				{"event_max", func(o *managementPlanOptions) { o.firstEventSequence = ptrUint64(math.MaxUint64) }},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					opts := base
					tc.mutate(&opts)
					expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
						return h.plan(state, opts)
					}, ErrCursorMismatch)
				})
			}

			t.Run("inconsistent_state_cursors", func(t *testing.T) {
				bad := state.Clone()
				bad.Cursors.NextOrderID = 99
				expectManagementPlanRejected(t, bad, func() (wal.EventBatch, error) {
					return h.plan(bad, base)
				}, ErrCursorMismatch)
			})
			t.Run("wal_cursor_exhausted", func(t *testing.T) {
				bad := state.Clone()
				bad.Cursors.LastAppliedWALSequence = math.MaxUint64
				expectManagementPlanRejected(t, bad, func() (wal.EventBatch, error) {
					return h.plan(bad, base)
				}, ErrCursorMismatch)
			})
			t.Run("command_cursor_exhausted", func(t *testing.T) {
				bad := state.Clone()
				bad.Cursors.LastAppliedCommandSequence = math.MaxUint64
				expectManagementPlanRejected(t, bad, func() (wal.EventBatch, error) {
					return h.plan(bad, base)
				}, ErrCursorMismatch)
			})
			t.Run("event_cursor_exhausted", func(t *testing.T) {
				bad := state.Clone()
				bad.Cursors.LastAppliedEventSequence = math.MaxUint64
				expectManagementPlanRejected(t, bad, func() (wal.EventBatch, error) {
					return h.plan(bad, base)
				}, ErrCursorMismatch)
			})

			if h.command == wal.CommandSimulatedCredit {
				nextCredit := state.Cursors.NextCreditID
				nextJournal := state.Cursors.NextJournalID
				for _, value := range []uint64{0, nextCredit - 1, nextCredit + 1, math.MaxUint64} {
					t.Run(fmt.Sprintf("firstCreditID_%d", value), func(t *testing.T) {
						opts := base
						opts.firstCreditID = ptrUint64(value)
						expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
							return h.plan(state, opts)
						}, ErrCursorMismatch)
					})
				}
				for _, value := range []uint64{0, nextJournal - 1, nextJournal + 1, math.MaxUint64} {
					t.Run(fmt.Sprintf("firstJournalID_%d", value), func(t *testing.T) {
						opts := base
						opts.firstJournalID = ptrUint64(value)
						expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
							return h.plan(state, opts)
						}, ErrCursorMismatch)
					})
				}
				t.Run("two_event_sequence_overflow_guard", func(t *testing.T) {
					bad := state.Clone()
					bad.Cursors.LastAppliedEventSequence = math.MaxUint64 - 1
					expectManagementPlanRejected(t, bad, func() (wal.EventBatch, error) {
						return h.plan(bad, base)
					}, ErrCursorMismatch)
				})
			}
		})
	}
}

func TestStage36ManagementPlannerBusinessPreconditions(t *testing.T) {
	t.Run("create_account", func(t *testing.T) {
		state := newManagementGenesisState(t)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validCreateAccountInput(state, 0, wal.AccountUser)
			return PlanCreateAccount(state, in)
		}, ErrInvalidCommandMeta)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validCreateAccountInput(state, 10, wal.AccountType("ADMIN"))
			return PlanCreateAccount(state, in)
		}, ledger.ErrInvalidBatch)
		existing := setupManagementAccount(t, newManagementGenesisState(t), 10, wal.AccountUser)
		expectManagementPlanRejected(t, existing, func() (wal.EventBatch, error) {
			in := validCreateAccountInput(existing, 10, wal.AccountUser)
			return PlanCreateAccount(existing, in)
		}, ledger.ErrAccountExists)
	})

	t.Run("change_account_status", func(t *testing.T) {
		state := setupManagementAccount(t, newManagementGenesisState(t), 10, wal.AccountUser)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAccountStatusInput(state, 99, "ACTIVE", "FROZEN", "risk", wal.ActorClient)
			return PlanChangeAccountStatus(state, in)
		}, ledger.ErrAccountNotFound)
		for _, mutate := range []func(*ChangeAccountStatusInput){
			func(in *ChangeAccountStatusInput) { in.ExpectedStatus = "BOGUS" },
			func(in *ChangeAccountStatusInput) { in.NewStatus = "BOGUS" },
		} {
			expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
				in := validChangeAccountStatusInput(state, 10, "ACTIVE", "FROZEN", "risk", wal.ActorClient)
				mutate(&in)
				in = refreshChangeAccountStatusHash(in)
				return PlanChangeAccountStatus(state, in)
			}, ledger.ErrInvalidBatch)
		}
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAccountStatusInput(state, 10, "ACTIVE", "ACTIVE", "risk", wal.ActorClient)
			return PlanChangeAccountStatus(state, in)
		}, ledger.ErrInvalidTransition)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAccountStatusInput(state, 10, "FROZEN", "ACTIVE", "risk", wal.ActorClient)
			return PlanChangeAccountStatus(state, in)
		}, ledger.ErrInvalidTransition)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAccountStatusInput(state, 10, "ACTIVE", "FROZEN", "", wal.ActorClient)
			return PlanChangeAccountStatus(state, in)
		}, ledger.ErrInvalidBatch)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAccountStatusInput(state, 10, "ACTIVE", "FROZEN", "risk", wal.Actor("ROOT"))
			return PlanChangeAccountStatus(state, in)
		}, ledger.ErrInvalidBatch)
		overflow := state.Clone()
		account := overflow.Accounts[10]
		account.Sequence = math.MaxUint64
		overflow.Accounts[10] = account
		expectManagementPlanRejected(t, overflow, func() (wal.EventBatch, error) {
			in := validChangeAccountStatusInput(overflow, 10, "ACTIVE", "FROZEN", "risk", wal.ActorClient)
			return PlanChangeAccountStatus(overflow, in)
		}, ledger.ErrAccountVersionMismatch)
	})

	t.Run("create_asset", func(t *testing.T) {
		state := newManagementGenesisState(t)
		for _, scale := range []uint8{19, 255} {
			expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
				in := validCreateAssetInput(state, "BTC", scale)
				return PlanCreateAsset(state, in)
			}, ledger.ErrInvalidBatch)
		}
		before := state.Clone()
		in := validCreateAssetInput(state, "BTC", 18)
		if _, err := PlanCreateAsset(state, in); err != nil {
			t.Fatalf("scale=18 rejected: %v", err)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("create asset plan mutated state")
		}
		existing := setupManagementAsset(t, newManagementGenesisState(t), "BTC", 8)
		expectManagementPlanRejected(t, existing, func() (wal.EventBatch, error) {
			in := validCreateAssetInput(existing, "BTC", 8)
			return PlanCreateAsset(existing, in)
		}, ledger.ErrAssetExists)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validCreateAssetInput(state, "BTC", 8)
			in.Meta.AccountID = 1
			in = refreshCreateAssetHash(in)
			return PlanCreateAsset(state, in)
		}, ErrInvalidCommandMeta)
	})

	t.Run("change_asset_status", func(t *testing.T) {
		state := setupManagementAsset(t, newManagementGenesisState(t), "BTC", 8)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAssetStatusInput(state, "ETH", "ACTIVE", "DISABLED", "maint")
			return PlanChangeAssetStatus(state, in)
		}, ledger.ErrAssetNotFound)
		for _, mutate := range []func(*ChangeAssetStatusInput){
			func(in *ChangeAssetStatusInput) { in.ExpectedStatus = "BOGUS" },
			func(in *ChangeAssetStatusInput) { in.NewStatus = "BOGUS" },
		} {
			expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
				in := validChangeAssetStatusInput(state, "BTC", "ACTIVE", "DISABLED", "maint")
				mutate(&in)
				in = refreshChangeAssetStatusHash(in)
				return PlanChangeAssetStatus(state, in)
			}, ledger.ErrInvalidBatch)
		}
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAssetStatusInput(state, "BTC", "ACTIVE", "ACTIVE", "maint")
			return PlanChangeAssetStatus(state, in)
		}, ledger.ErrInvalidTransition)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAssetStatusInput(state, "BTC", "DISABLED", "ACTIVE", "maint")
			return PlanChangeAssetStatus(state, in)
		}, ledger.ErrInvalidTransition)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validChangeAssetStatusInput(state, "BTC", "ACTIVE", "DISABLED", "")
			return PlanChangeAssetStatus(state, in)
		}, ledger.ErrInvalidBatch)
	})

	t.Run("prepare_funds_mode", func(t *testing.T) {
		state := newManagementGenesisState(t)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validPrepareFundsModeInput(state, "", wal.ActorSystem)
			return PlanPrepareFundsMode(state, in)
		}, ledger.ErrInvalidBatch)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validPrepareFundsModeInput(state, "prepare", wal.Actor("ROOT"))
			return PlanPrepareFundsMode(state, in)
		}, ledger.ErrInvalidBatch)
		prepared := setupManagementPrepare(t, newManagementGenesisState(t))
		expectManagementPlanRejected(t, prepared, func() (wal.EventBatch, error) {
			in := validPrepareFundsModeInput(prepared, "prepare again", wal.ActorSystem)
			return PlanPrepareFundsMode(prepared, in)
		}, ledger.ErrInvalidTransition)
		activated := setupManagementActivate(t, setupManagementPrepare(t, newManagementGenesisState(t)))
		expectManagementPlanRejected(t, activated, func() (wal.EventBatch, error) {
			in := validPrepareFundsModeInput(activated, "prepare after activate", wal.ActorSystem)
			return PlanPrepareFundsMode(activated, in)
		}, ledger.ErrInvalidTransition)
		overflow := state.Clone()
		overflow.Control.ControlVersion = math.MaxUint64
		expectManagementPlanRejected(t, overflow, func() (wal.EventBatch, error) {
			in := validPrepareFundsModeInput(overflow, "prepare", wal.ActorSystem)
			return PlanPrepareFundsMode(overflow, in)
		}, ledger.ErrInvalidTransition)
		badHash := state.Clone()
		badHash.Control.ConfigHash = [32]byte{9}
		expectManagementPlanRejected(t, badHash, func() (wal.EventBatch, error) {
			in := validPrepareFundsModeInput(badHash, "prepare", wal.ActorSystem)
			return PlanPrepareFundsMode(badHash, in)
		}, ledger.ErrInvalidState)
	})

	t.Run("activate_funds_trading", func(t *testing.T) {
		prepared := setupManagementPrepare(t, newManagementGenesisState(t))
		expectManagementPlanRejected(t, prepared, func() (wal.EventBatch, error) {
			in := validActivateFundsTradingInput(prepared, "", wal.ActorClient)
			return PlanActivateFundsTrading(prepared, in)
		}, ledger.ErrInvalidBatch)
		expectManagementPlanRejected(t, prepared, func() (wal.EventBatch, error) {
			in := validActivateFundsTradingInput(prepared, "activate", wal.Actor("ROOT"))
			return PlanActivateFundsTrading(prepared, in)
		}, ledger.ErrInvalidBatch)
		fresh := newManagementGenesisState(t)
		expectManagementPlanRejected(t, fresh, func() (wal.EventBatch, error) {
			in := validActivateFundsTradingInput(fresh, "activate", wal.ActorClient)
			return PlanActivateFundsTrading(fresh, in)
		}, ledger.ErrInvalidTransition)
		activated := setupManagementActivate(t, setupManagementPrepare(t, newManagementGenesisState(t)))
		expectManagementPlanRejected(t, activated, func() (wal.EventBatch, error) {
			in := validActivateFundsTradingInput(activated, "activate again", wal.ActorClient)
			return PlanActivateFundsTrading(activated, in)
		}, ledger.ErrInvalidTransition)
		overflow := prepared.Clone()
		overflow.Control.ControlVersion = math.MaxUint64
		expectManagementPlanRejected(t, overflow, func() (wal.EventBatch, error) {
			in := validActivateFundsTradingInput(overflow, "activate", wal.ActorClient)
			return PlanActivateFundsTrading(overflow, in)
		}, ledger.ErrInvalidTransition)
		badHash := prepared.Clone()
		badHash.Control.ConfigHash = [32]byte{9}
		expectManagementPlanRejected(t, badHash, func() (wal.EventBatch, error) {
			in := validActivateFundsTradingInput(badHash, "activate", wal.ActorClient)
			return PlanActivateFundsTrading(badHash, in)
		}, ledger.ErrInvalidState)
	})

	t.Run("simulated_credit", func(t *testing.T) {
		state := newManagementCreditState(t)
		for _, amount := range []int64{0, -1, -1000} {
			expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
				in := validSimulatedCreditInput(state, 2, "USDT", amount)
				return PlanSimulatedCredit(state, in)
			}, ledger.ErrInvalidBatch)
		}
		noFunds := newManagementGenesisState(t)
		noFunds = setupManagementAccount(t, noFunds, 1, wal.AccountSystem)
		noFunds = setupManagementAccount(t, noFunds, 2, wal.AccountUser)
		noFunds = setupManagementAsset(t, noFunds, "USDT", 6)
		expectManagementPlanRejected(t, noFunds, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(noFunds, 2, "USDT", 100)
			return PlanSimulatedCredit(noFunds, in)
		}, ledger.ErrFundsModeDisabled)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(state, 99, "USDT", 100)
			return PlanSimulatedCredit(state, in)
		}, ledger.ErrAccountNotFound)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(state, 1, "USDT", 100)
			return PlanSimulatedCredit(state, in)
		}, ledger.ErrInvalidTransition)
		frozenUser := setupManagementAccountStatus(t, newManagementMultiSystemState(t), 2, wal.AccountActive, wal.AccountFrozen)
		expectManagementPlanRejected(t, frozenUser, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(frozenUser, 2, "USDT", 100)
			return PlanSimulatedCredit(frozenUser, in)
		}, ledger.ErrInvalidTransition)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(state, 2, "ETH", 100)
			return PlanSimulatedCredit(state, in)
		}, ledger.ErrAssetNotFound)
		disabledAsset := setupManagementAssetStatus(t, newManagementMultiSystemState(t), "USDT", wal.AssetActive, wal.AssetDisabled)
		expectManagementPlanRejected(t, disabledAsset, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(disabledAsset, 2, "USDT", 100)
			return PlanSimulatedCredit(disabledAsset, in)
		}, ledger.ErrInvalidTransition)
		userOverflow := state.Clone()
		userAccount := userOverflow.Accounts[2]
		userAccount.Sequence = math.MaxUint64
		userOverflow.Accounts[2] = userAccount
		expectManagementPlanRejected(t, userOverflow, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(userOverflow, 2, "USDT", 100)
			return PlanSimulatedCredit(userOverflow, in)
		}, ledger.ErrAccountVersionMismatch)
		systemOverflow := state.Clone()
		systemAccount := systemOverflow.Accounts[1]
		systemAccount.Sequence = math.MaxUint64
		systemOverflow.Accounts[1] = systemAccount
		expectManagementPlanRejected(t, systemOverflow, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(systemOverflow, 2, "USDT", 100)
			return PlanSimulatedCredit(systemOverflow, in)
		}, ledger.ErrAccountVersionMismatch)
	})
}

func TestStage36SimulatedCreditPlannerDeterministicSystemAccount(t *testing.T) {
	t.Run("no_system_account", func(t *testing.T) {
		state := newManagementGenesisState(t)
		state = setupManagementAccount(t, state, 2, wal.AccountUser)
		state = setupManagementAccount(t, state, 4, wal.AccountUser)
		state = setupManagementAsset(t, state, "USDT", 6)
		state = setupManagementPrepare(t, state)
		before := state.Clone()
		in := validSimulatedCreditInput(state, 2, "USDT", 100)
		batch, err := PlanSimulatedCredit(state, in)
		if !errors.Is(err, ErrNoActiveSystemAccount) {
			t.Fatalf("error = %v, want ErrNoActiveSystemAccount", err)
		}
		if !reflect.DeepEqual(batch, wal.EventBatch{}) {
			t.Fatalf("rejected plan returned batch: %+v", batch)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("rejected plan mutated state")
		}
		if !strings.Contains(err.Error(), "SYSTEM") || !strings.Contains(err.Error(), "ACTIVE") {
			t.Fatalf("error message %q must describe SYSTEM+ACTIVE filter", err.Error())
		}
	})

	t.Run("only_frozen_system_account", func(t *testing.T) {
		state := newManagementGenesisState(t)
		state = setupManagementAccount(t, state, 1, wal.AccountSystem)
		state = setupManagementAccountStatus(t, state, 1, wal.AccountActive, wal.AccountFrozen)
		state = setupManagementAccount(t, state, 2, wal.AccountUser)
		state = setupManagementAsset(t, state, "USDT", 6)
		state = setupManagementPrepare(t, state)
		expectManagementPlanRejected(t, state, func() (wal.EventBatch, error) {
			in := validSimulatedCreditInput(state, 2, "USDT", 100)
			return PlanSimulatedCredit(state, in)
		}, ErrNoActiveSystemAccount)
	})

	t.Run("single_active_system_account", func(t *testing.T) {
		state := newManagementGenesisState(t)
		state = setupManagementAccount(t, state, 1, wal.AccountSystem)
		state = setupManagementAccount(t, state, 2, wal.AccountUser)
		state = setupManagementAsset(t, state, "USDT", 6)
		state = setupManagementPrepare(t, state)
		in := validSimulatedCreditInput(state, 2, "USDT", 100)
		batch, err := PlanSimulatedCredit(state, in)
		if err != nil {
			t.Fatalf("PlanSimulatedCredit: %v", err)
		}
		journal := batch.Events[1].Data.Payload.(*wal.JournalPostedPayload)
		if journal.Postings[0].AccountID != 1 || journal.Postings[0].LedgerAccountCode != wal.LedgerExternalClearing ||
			journal.Postings[0].Direction != wal.DirectionDebit {
			t.Fatalf("debit posting = %+v", journal.Postings[0])
		}
		if journal.Postings[1].AccountID != 2 || journal.Postings[1].LedgerAccountCode != wal.LedgerUserAvailable ||
			journal.Postings[1].Direction != wal.DirectionCredit {
			t.Fatalf("credit posting = %+v", journal.Postings[1])
		}
		wantChanges := []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 1, NewSequence: 2},
			{AccountID: 2, ExpectedSequence: 1, NewSequence: 2},
		}
		if !reflect.DeepEqual(batch.AccountVersionChanges, wantChanges) {
			t.Fatalf("accountVersionChanges = %+v, want %+v", batch.AccountVersionChanges, wantChanges)
		}
		if _, err := ledger.ApplyBatch(state, batch, batch.WALSequence); err != nil {
			t.Fatalf("apply single system credit: %v", err)
		}
	})

	t.Run("multiple_active_systems_pick_smallest", func(t *testing.T) {
		state := newManagementMultiSystemState(t)
		in := validSimulatedCreditInput(state, 2, "USDT", 1000)
		batch, err := PlanSimulatedCredit(state, in)
		if err != nil {
			t.Fatalf("PlanSimulatedCredit: %v", err)
		}
		journal := batch.Events[1].Data.Payload.(*wal.JournalPostedPayload)
		if journal.Postings[0].AccountID != 3 {
			t.Fatalf("debit account = %d, want smallest active system 3", journal.Postings[0].AccountID)
		}
		wantChanges := []wal.AccountVersionChange{
			{AccountID: 2, ExpectedSequence: 1, NewSequence: 2},
			{AccountID: 3, ExpectedSequence: 1, NewSequence: 2},
		}
		if !reflect.DeepEqual(batch.AccountVersionChanges, wantChanges) {
			t.Fatalf("accountVersionChanges = %+v, want %+v", batch.AccountVersionChanges, wantChanges)
		}
		if _, err := ledger.ApplyBatch(state, batch, batch.WALSequence); err != nil {
			t.Fatalf("apply multi system credit: %v", err)
		}
	})

	t.Run("smallest_frozen_picks_next_smallest", func(t *testing.T) {
		state := newManagementMultiSystemState(t)
		state = setupManagementAccountStatus(t, state, 3, wal.AccountActive, wal.AccountFrozen)
		in := validSimulatedCreditInput(state, 2, "USDT", 1000)
		batch, err := PlanSimulatedCredit(state, in)
		if err != nil {
			t.Fatalf("PlanSimulatedCredit: %v", err)
		}
		journal := batch.Events[1].Data.Payload.(*wal.JournalPostedPayload)
		if journal.Postings[0].AccountID != 7 {
			t.Fatalf("debit account = %d, want next smallest active system 7", journal.Postings[0].AccountID)
		}
		wantChanges := []wal.AccountVersionChange{
			{AccountID: 2, ExpectedSequence: 1, NewSequence: 2},
			{AccountID: 7, ExpectedSequence: 1, NewSequence: 2},
		}
		if !reflect.DeepEqual(batch.AccountVersionChanges, wantChanges) {
			t.Fatalf("accountVersionChanges = %+v, want %+v", batch.AccountVersionChanges, wantChanges)
		}
		if _, err := ledger.ApplyBatch(state, batch, batch.WALSequence); err != nil {
			t.Fatalf("apply frozen-min credit: %v", err)
		}
	})

	t.Run("order_sorted_when_user_id_below_system_id", func(t *testing.T) {
		state := newManagementGenesisState(t)
		state = setupManagementAccount(t, state, 1, wal.AccountUser)
		state = setupManagementAccount(t, state, 2, wal.AccountSystem)
		state = setupManagementAsset(t, state, "USDT", 6)
		state = setupManagementPrepare(t, state)
		in := validSimulatedCreditInput(state, 1, "USDT", 500)
		batch, err := PlanSimulatedCredit(state, in)
		if err != nil {
			t.Fatalf("PlanSimulatedCredit: %v", err)
		}
		wantChanges := []wal.AccountVersionChange{
			{AccountID: 1, ExpectedSequence: 1, NewSequence: 2},
			{AccountID: 2, ExpectedSequence: 1, NewSequence: 2},
		}
		if !reflect.DeepEqual(batch.AccountVersionChanges, wantChanges) {
			t.Fatalf("accountVersionChanges = %+v, want %+v", batch.AccountVersionChanges, wantChanges)
		}
		if _, err := ledger.ApplyBatch(state, batch, batch.WALSequence); err != nil {
			t.Fatalf("apply user id below system id credit: %v", err)
		}
	})

	t.Run("deterministic_repeated_200_times", func(t *testing.T) {
		state := newManagementMultiSystemState(t)
		before := state.Clone()
		wantChanges := []wal.AccountVersionChange{
			{AccountID: 2, ExpectedSequence: 1, NewSequence: 2},
			{AccountID: 3, ExpectedSequence: 1, NewSequence: 2},
		}
		for i := 0; i < 200; i++ {
			in := validSimulatedCreditInput(state, 2, "USDT", 1000)
			batch, err := PlanSimulatedCredit(state, in)
			if err != nil {
				t.Fatalf("iteration %d: %v", i, err)
			}
			journal := batch.Events[1].Data.Payload.(*wal.JournalPostedPayload)
			if journal.Postings[0].AccountID != 3 || journal.Postings[1].AccountID != 2 {
				t.Fatalf("iteration %d: postings = %+v", i, journal.Postings)
			}
			if !reflect.DeepEqual(batch.AccountVersionChanges, wantChanges) {
				t.Fatalf("iteration %d: changes = %+v, want %+v", i, batch.AccountVersionChanges, wantChanges)
			}
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatal("repeated planning mutated state")
		}
	})
}

func TestStage36CreateAssetRejectsInvalidAssetID(t *testing.T) {
	cases := []struct {
		value string
		valid bool
	}{
		{"A", true},
		{"BTC", true},
		{"USDT", true},
		{"A-Z_0.9", true},
		{"0", true},
		{"_", true},
		{"-", true},
		{".", true},
		{strings.Repeat("A", 32), true},
		{"ABCDEFGHIJKLMNOPQRSTUVWXYZ012345", true},
		{"", false},
		{"btc", false},
		{"BTC/USD", false},
		{"BTC USD", false},
		{"БTC", false},
		{strings.Repeat("A", 33), false},
		{"BTC+USD", false},
		{"BTC@USD", false},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%q", tc.value), func(t *testing.T) {
			if got := ledger.ValidAssetID(tc.value); got != tc.valid {
				t.Fatalf("ledger.ValidAssetID(%q) = %v, want %v", tc.value, got, tc.valid)
			}
			state := newManagementGenesisState(t)
			before := state.Clone()
			in := validCreateAssetInput(state, tc.value, 8)
			batch, err := PlanCreateAsset(state, in)
			if tc.valid {
				if err != nil {
					t.Fatalf("PlanCreateAsset(%q): %v", tc.value, err)
				}
				if !reflect.DeepEqual(state, before) {
					t.Fatal("valid create asset plan mutated state")
				}
				payload := batch.Events[0].Data.Payload.(*wal.AssetCreatedPayload)
				if payload.AssetID != tc.value {
					t.Fatalf("payload assetId = %q, want %q", payload.AssetID, tc.value)
				}
				if _, err := ledger.ApplyBatch(state, batch, batch.WALSequence); err != nil {
					t.Fatalf("apply valid assetId %q: %v", tc.value, err)
				}
				return
			}
			if !errors.Is(err, ErrInvalidCommandMeta) {
				t.Fatalf("PlanCreateAsset(%q) error = %v, want ErrInvalidCommandMeta", tc.value, err)
			}
			if !reflect.DeepEqual(batch, wal.EventBatch{}) {
				t.Fatalf("invalid assetId (%q) returned partial batch: %+v", tc.value, batch)
			}
			if !reflect.DeepEqual(state, before) {
				t.Fatal("invalid create asset plan mutated state")
			}
			// Apply must reject the same invalid AssetID.
			baseState := newManagementGenesisState(t)
			baseBatch, err := PlanCreateAsset(baseState, validCreateAssetInput(baseState, "BASE", 8))
			if err != nil {
				t.Fatalf("plan base asset batch: %v", err)
			}
			badBatch := mutateCreateAssetBatchAssetID(baseBatch, tc.value)
			if _, err := ledger.ApplyBatch(baseState, badBatch, badBatch.WALSequence); !errors.Is(err, ledger.ErrInvalidBatch) {
				t.Fatalf("ApplyBatch invalid assetId %q error = %v, want ErrInvalidBatch", tc.value, err)
			}

			// ChangeAssetStatus rejects the same invalid AssetID.
			changeState := setupManagementAsset(t, newManagementGenesisState(t), "BTC", 8)
			expectManagementPlanRejected(t, changeState, func() (wal.EventBatch, error) {
				changeIn := validChangeAssetStatusInput(changeState, tc.value, "ACTIVE", "DISABLED", "maint")
				return PlanChangeAssetStatus(changeState, changeIn)
			}, ErrInvalidCommandMeta)

			// SimulatedCredit rejects the same invalid AssetID.
			creditState := newManagementCreditState(t)
			expectManagementPlanRejected(t, creditState, func() (wal.EventBatch, error) {
				creditIn := validSimulatedCreditInput(creditState, 2, tc.value, 100)
				return PlanSimulatedCredit(creditState, creditIn)
			}, ErrInvalidCommandMeta)
		})
	}
}

func mutateCreateAssetBatchAssetID(batch wal.EventBatch, assetID string) wal.EventBatch {
	mutated := batch
	events := append([]wal.Event(nil), batch.Events...)
	original := events[0].Data.Payload.(*wal.AssetCreatedPayload)
	payload := *original
	payload.AssetID = assetID
	events[0].Data.Payload = &payload
	mutated.Events = events

	result := *batch.IdempotencyResult
	management := *result.ManagementResult
	management.AssetID = ptrString(assetID)
	result.ManagementResult = &management
	mutated.IdempotencyResult = &result
	return mutated
}

func TestManagementPlannerRejectsNilState(t *testing.T) {
	genesis := newManagementGenesisState(t)
	withAccount := setupManagementAccount(t, newManagementGenesisState(t), 10, wal.AccountUser)
	withAsset := setupManagementAsset(t, newManagementGenesisState(t), "BTC", 8)
	prepared := setupManagementPrepare(t, newManagementGenesisState(t))
	creditState := newManagementCreditState(t)
	cases := []struct {
		name string
		plan func() (wal.EventBatch, error)
	}{
		{
			name: "create_account",
			plan: func() (wal.EventBatch, error) {
				return PlanCreateAccount(nil, validCreateAccountInput(genesis, 10, wal.AccountUser))
			},
		},
		{
			name: "change_account_status",
			plan: func() (wal.EventBatch, error) {
				return PlanChangeAccountStatus(nil, validChangeAccountStatusInput(withAccount, 10, "ACTIVE", "FROZEN", "risk", wal.ActorClient))
			},
		},
		{
			name: "create_asset",
			plan: func() (wal.EventBatch, error) {
				return PlanCreateAsset(nil, validCreateAssetInput(genesis, "BTC", 8))
			},
		},
		{
			name: "change_asset_status",
			plan: func() (wal.EventBatch, error) {
				return PlanChangeAssetStatus(nil, validChangeAssetStatusInput(withAsset, "BTC", "ACTIVE", "DISABLED", "maint"))
			},
		},
		{
			name: "prepare_funds_mode",
			plan: func() (wal.EventBatch, error) {
				return PlanPrepareFundsMode(nil, validPrepareFundsModeInput(genesis, "prepare", wal.ActorSystem))
			},
		},
		{
			name: "activate_funds_trading",
			plan: func() (wal.EventBatch, error) {
				return PlanActivateFundsTrading(nil, validActivateFundsTradingInput(prepared, "activate", wal.ActorClient))
			},
		},
		{
			name: "simulated_credit",
			plan: func() (wal.EventBatch, error) {
				return PlanSimulatedCredit(nil, validSimulatedCreditInput(creditState, 2, "USDT", 100))
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			batch, err := tc.plan()
			if err == nil {
				t.Fatal("nil state returned nil error")
			}
			if !reflect.DeepEqual(batch, wal.EventBatch{}) {
				t.Fatalf("nil state returned partial batch: %+v", batch)
			}
		})
	}
}

func TestManagementPlannerPureAndIndependentBatches(t *testing.T) {
	for _, h := range managementPlannerHarnesses() {
		t.Run(h.name, func(t *testing.T) {
			state := h.newState(t)
			before := state.Clone()
			opts := baseManagementPlanOptions(h)
			first, err := h.plan(state, opts)
			if err != nil {
				t.Fatalf("first plan: %v", err)
			}
			second, err := h.plan(state, opts)
			if err != nil {
				t.Fatalf("second plan: %v", err)
			}
			if !reflect.DeepEqual(state, before) {
				t.Fatal("planning mutated state")
			}
			if !reflect.DeepEqual(first, second) {
				t.Fatal("Planner output is not deterministic")
			}
			if first.Events[0].Data.Payload == second.Events[0].Data.Payload {
				t.Fatal("payload pointers shared between batches")
			}
			if first.IdempotencyResult == second.IdempotencyResult {
				t.Fatal("idempotency results shared between batches")
			}
			if first.IdempotencyResult.ManagementResult == second.IdempotencyResult.ManagementResult {
				t.Fatal("management results shared between batches")
			}
			if first.IdempotencyKey == second.IdempotencyKey {
				t.Fatal("idempotency key pointers shared between batches")
			}
			if len(first.AccountVersionChanges) > 0 {
				first.AccountVersionChanges[0].NewSequence = 999
				if reflect.DeepEqual(first.AccountVersionChanges, second.AccountVersionChanges) {
					t.Fatal("accountVersionChanges slice shared between batches")
				}
			}
			if !reflect.DeepEqual(state, before) {
				t.Fatal("mutating returned batch affected state")
			}
		})
	}
}
